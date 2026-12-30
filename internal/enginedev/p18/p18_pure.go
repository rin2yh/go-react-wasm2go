package p18

import (
	base "github.com/rin2yh/go-react-wasm2go/internal/enginedev/base"
	_ "github.com/rin2yh/go-react-wasm2go/internal/enginedev/p17"
	"unsafe"
)

func Fn225(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var Eb, b, Ec, Ed, bI, c, h9, ia, Ee, ib, ic, Ef, id, ie, Eg, ig int32
	var ih, Eh, Ei, Ej, n, bN, Ek, bO, El, bP, Em, c4, En, ii, Eo, ij int32
	var Ep, Eq, Er, Es, ik, Et, c5, il, im, Eu, in, Ev, c6, io, ip, Ew int32
	var iq, Ex, c7, ir, is, Ey, it, Ez, c8, iu, iv, EA, iw, EB, c9, ix int32
	var iy, EC, iz, ED, da, iA, iB, EE, EF, EG, db, EH, EI, EJ, EK, EL int32
	var EM, EN, EO, EP, EQ, iC, ER, dc, iD, iE, ES, iF, ET, dd, iG, iH int32
	var EU, iI, EV, de, iJ, iK, EW, iL, EX, df, iM, iN, EY, iO, EZ, dg int32
	var iP, iQ, E0, iR, E1, dh, iS, iT, E2, iU, E3, di, iV, iW, E4, E5 int32
	var E6, E7, iX, E8, dj, iY, iZ, E9, i0, Fa, dk, i1, i2, Fb, i3, Fc int32
	var dl, i4, i5, Fd, i6, Fe, dm, i7, i8, Ff, i9, Fg, dn, ja, jb, Fh int32
	var jc, Fi, do, jd, je, Fj, jf, Fk, dp, jg, jh, Fl, Fm, ji, jj, jk int32
	var dq, bQ, Fn, Fo, Fp, o, bR, Fq, jl, Fr, dr, jm, jn, Fs, Ft, jo int32
	var Fu, jp, Fv, ds, jq, jr, Fw, js, Fx, jt, Fy, dt, ju, jv, Fz, jw int32
	var FA, FB, FC, FD, FE, jx, FF, du, jy, jz, FG, jA, FH, dv, jB, jC int32
	var FI, jD, FJ, dw, jE, jF, FK, jG, FL, dx, jH, jI, FM, jJ, FN, dy int32
	var jK, jL, FO, jM, FP, dz, jN, jO, FQ, bS, dA, FR, FS, FT, FU, FV int32
	var FW, FX, FY, FZ, F0, jP, F1, jQ, F2, dB, jR, jS, F3, jT, F4, dC int32
	var jU, jV, F5, jW, F6, dD, jX, jY, F7, jZ, F8, dE, j0, j1, F9, Ga int32
	var Gb, j2, Gc, j3, Gd, dF, j4, j5, Ge, j6, Gf, dG, j7, j8, Gg, j9 int32
	var Gh, dH, ka, kb, Gi, kc, Gj, dI, kd, ke, Gk, Gl, kf, kg, kh, dJ int32
	var bT, Gm, Gn, Go, bk, bl, ki, Gp, Gq, Gr, Gs, kj, Gt, kk, Gu, dK int32
	var kl, km, Gv, kn, Gw, dL, ko, kp, Gx, kq, Gy, dM, kr, ks, Gz, GA int32
	var GB, kt, ku, kv, GC, GD, kw, kx, ky, GE, kz, kA, kB, GF, GG, GH int32
	var GI, GJ, kC, bU, kD, GK, dN, GL, GM, dO, GN, GO, kE, GP, GQ, GR int32
	var GS, GT, GU, GV, GW, bV, dP, GX, dQ, GY, GZ, kF, G1, dR, G2, G3 int32
	var G4, G5, G6, G7, G8, kG, kH, G9, kI, Ha, dS, kJ, kK, Hb, kL, Hc int32
	var dT, kM, kN, Hd, kO, He, dU, kP, kQ, Hf, kR, Hg, dV, kS, kT, Hh int32
	var kU, Hi, dW, kV, kW, Hj, Hk, Hl, kX, kY, Hm, kZ, Hn, dX, k0, k1 int32
	var Ho, k2, Hp, dY, k3, k4, Hq, k5, Hr, dZ, k6, k7, Hs, k8, Ht, d0 int32
	var k9, la, Hu, lb, Hv, d1, lc, ld, Hw, Hx, le, lf, d2, bW, Hy, Hz int32
	var HA, ap, br, lg, HB, HC, HD, HE, lh, li, HF, lj, HG, d3, lk, ll int32
	var HH, lm, HI, d4, ln, lo, HJ, lp, HK, d5, lq, lr, HL, ls, HM, d6 int32
	var lt, lu, HN, HO, HP, bX, lv, HQ, HR, HS, lw, lx, ly, HT, lz, lA int32
	var lB, HU, HV, lC, lD, lE, lF, lG, d7, HW, HX, HY, d8, HZ, H0, H1 int32
	var H2, H3, H4, H5, H6, lH, lI, lJ, H7, H8, bY, lK, H9, bZ, lL, Ia int32
	var d9, Ib, Ic, Id, Ie, If, lM, lN, lO, Ig, Ih, lP, lQ, lR, Ii, Ij int32
	var lS, lT, Ik, lU, lV, lW, Il, Im, In, ea, lX, lY, lZ, Io, Ip, Iq int32
	var Ir, Is, It, Iu, bJ, b0, l5, Iv, Iw, b1, l6, Ix, Iy, Iz, IA, IB int32
	var IC, b2, l7, ID, b3, l8, IE, b4, l9, IF, b5, ma, IG, b6, mb, IH int32
	var II, IJ, IK, IL, IM, IN, mc, md, me, IO, mf, mg, IP, IQ, IR, IS int32
	var mh, mi, mj, IT, mk, ml, mm, mn, eb, mo, IU, ec, IV, IW, mp, mq int32
	var mr, ms, mt, mu, mv, mw, IX, mx, IY, ed, my, mz, IZ, mA, I0, ee int32
	var mB, mC, I1, mD, I2, ef, mE, mF, I3, mG, I4, eg, mH, mI, I5, mJ int32
	var I6, eh, mK, mL, I7, mM, I8, ei, mN, mO, I9, mP, Ja, ej, mQ, mR int32
	var Jb, mS, Jc, ek, mT, mU, Jd, mV, Je, el, mW, mX, Jf, mY, Jg, em int32
	var mZ, m0, Jh, m1, Ji, en, m2, m3, Jj, m4, Jk, eo, m5, m6, Jl, m7 int32
	var Jm, ep, m8, m9, Jn, Jo, na, nb, nc, nd, ne, Jp, nf, Jq, Jr, ng int32
	var Js, nh, eq, ni, Jt, er, Ju, Jv, Jw, Jx, Jy, b7, Jz, nj, JA, es int32
	var nk, nl, b8, JB, nm, JC, et, nn, no, b9, JD, np, JE, eu, nq, nr int32
	var ca, JF, ns, JG, ev, nt, nu, cb, JH, nv, JI, ew, nw, nx, cc, JJ int32
	var ny, JK, ex, nz, nA, cd, JL, nB, JM, ey, nC, nD, ce, JN, nE, JO int32
	var ez, nF, nG, cf, JP, nH, JQ, eA, nI, nJ, cg, JR, nK, JS, eB, nL int32
	var nM, ch, JT, nN, JU, eC, nO, nP, ci, JV, nQ, JW, eD, nR, nS, cj int32
	var JX, nT, JY, eE, nU, nV, ck, JZ, nW, J0, eF, nX, nY, cl, J1, nZ int32
	var J2, eG, n0, n1, J3, J4, cm, J5, n2, J6, eH, n3, n4, cn, J7, n5 int32
	var J8, eI, n6, n7, co, J9, n8, Ka, eJ, n9, oa, cp, Kb, ob, Kc, eK int32
	var oc, od, cq, Kd, oe, Ke, eL, of, og, cr, Kf, oh, Kg, eM, oi, oj int32
	var cs, Kh, ok, Ki, eN, ol, om, ct, Kj, on, Kk, eO, oo, op, cu, Kl int32
	var oq, Km, eP, or, os, cv, Kn, ot, Ko, eQ, ou, ov, cw, Kp, ow, Kq int32
	var eR, ox, oy, cx, Kr, oz, Ks, eS, oA, oB, cy, Kt, oC, Ku, eT, oD int32
	var oE, cz, Kv, oF, Kw, eU, oG, oH, cA, Kx, oI, Ky, eV, oJ, oK, Kz int32
	var oL, oM, oN, oO, oP, oQ, oR, oS, KA, oT, KB, eW, oU, oV, KC, oW int32
	var KD, eX, oX, oY, KE, oZ, KF, eY, o0, o1, KG, o2, KH, eZ, o3, o4 int32
	var KI, o5, KJ, e0, o6, o7, KK, o8, KL, e1, o9, pa, KM, pb, KN, e2 int32
	var pc, pd, KO, pe, KP, e3, pf, pg, KQ, ph, KR, e4, pi, pj, KS, pk int32
	var KT, e5, pl, pm, KU, pn, KV, e6, po, pp, KW, pq, KX, e7, pr, ps int32
	var KY, pt, KZ, e8, pu, pv, K0, pw, px, py, e9, cB, K1, K2, K3, h int32
	var cC, pz, pA, K4, pB, K5, fa, pC, pD, K6, pE, K7, K8, K9, La, Lb int32
	var Lc, Ld, Le int32
	var e, pF, fb, pG, Lf, Lg, Lh, Li, Lj, Lk, pH, pI, cD, Ll, pJ, fc int64
	var Lm, Ln, Lo, Lp, Lq, Lr, Ls, Lt, Lu, Lv, Lw, Lx, Ly, Lz, LA, LB int64
	var LC, LD, LE, LF, LG, fd, fe, pK, pL, pM, LH, LI, pN, LJ, LK, LL int64
	var pO, pP, pQ, pR, pS, pT, pU, pV, ff, LM, LN, pW, pX, pY, pZ, p0 int64
	var fg, LO, LP, p1, p2, p3, p4, p5, fh, LQ, LR, p6, p7, p8, p9, qa int64
	var fi, cE, qb, qc, qd, qe, qf, fj, LS, LT, qg, qh, qi, qj, qk, fk int64
	var LU, LV, LW, LX, LY, LZ, L0, L2, i, ql, qm, L3, L5, qn, L7, L8 int64
	var Ma, Mb, Mc, cF, qo, Md, Me, qp, qq, qr, qs, Mf, Mg, qt, qu, qv int64
	var Mh, Mi, Mj, qw, Mk, Ml, qx, qy, qz, qA, Mm, Mn, fl, fm, Mo, qB int64
	var qC, qD, qE, qF, qG, fn, qH, qI, qJ, qK, qL, qM, qN, fo, Mp, Mq int64
	var qO, qP, qQ, qR, qS, fp, Mr, Ms, qT, qU, qV, qW, qX, fq, Mt, Mu int64
	var qY, qZ, q0, q1, q2, fr, cG, q3, q4, q5, q6, q7, fs, q8, q9, ra int64
	var rb, rc, rd, re, ft, Mv, Mw, Mx, My, Mz, MA, MB, MC, rf, rg, rh int64
	var ri, MD, ME, fu, fv, MF, rj, rk, rl, rm, rn, ro, fw, rp, rq, rr int64
	var rs, rt, ru, rv, fx, MG, MH, rw, rx, ry, rz, rA, fy, MI, MJ, rB int64
	var rC, rD, rE, rF, fz, MK, ML, rG, rH, rI, rJ, rK, fA, cH, rL, rM int64
	var rN, rO, rP, fB, rQ, rR, rS, rT, rU, rV, rW, fC, MM, MN, MO, MP int64
	var MQ, MR, MS, MT, MU, MV, rX, rY, MW, rZ, r0, r1, r2, r3, r4, r5 int64
	var cI, r6, MX, MY, MZ, M0, M1, M2, cJ, r7, r8, r9, sa, sb, cK, sc int64
	var sd, se, sf, sg, sh, si, sj, cL, sk, sl, M3, M4, M5, M6, M7, M8 int64
	var M9, Na, Nb, Nc, Nd, Ne, Nf, Ng, Nh, Ni, Nj, Nk, Nl, fD, fE, sm int64
	var sn, Nm, so, sp, sq, sr, ss, st, su, sv, fF, Nn, No, sw, sx, sy int64
	var sz, sA, fG, Np, Nq, sB, sC, sD, sE, sF, fH, Nr, Ns, sG, sH, sI int64
	var sJ, sK, fI, cM, sL, sM, sN, sO, sP, fJ, sQ, sR, sS, sT, sU, sV int64
	var sW, fK, Nt, Nu, Nv, Nw, Nx, Ny, Nz, NA, sX, cN, NB, NC, ND, NE int64
	var fL, NF, NG, NH, sY, sZ, NI, NJ, NK, NL, NM, NN, NO, NP, s0, NQ int64
	var NR, s1, s2, NS, NT, NU, NV, fM, NW, s3, s4, s5, s6, s7, s8, fN int64
	var s9, ta, tb, fO, tc, td, te, tf, tg, fP, th, ti, tj, fQ, NX, NY int64
	var NZ, N0, N1, N2, tk, tl, N3, N4, N5, N6, fR, N7, tm, tn, to, tp int64
	var tq, tr, fS, ts, tt, tu, fT, tv, tw, tx, ty, tz, fU, tA, tB, tC int64
	var fV, N8, N9, Oa, Ob, Oc, Od, Oe, Of, Og, Oh, Oi, Oj, Ok, Ol, Om int64
	var On, Oo, tD, Op, Oq, Or, Os, Ot, Ou, Ov, Ow, Ox, Oy, Oz, OA, OB int64
	var OC, OD, OE, OF, tE, tF, OG, OH, tG, tH, tI, tJ, tK, fW, tL, tM int64
	var tN, tO, tP, fX, tQ, tR, tS, fY, OI, OJ, OK, OL, OM, ON, OO, OP int64
	var tT, OQ, OR, OS, OT, OU, OV, OW, OX, OY, OZ, O0, O1, O2, O3, O4 int64
	var fZ, O5, O6, O7, O8, O9, Pa, Pb, f0, Pc, Pd, Pe, Pf, Pg, Ph, Pi int64
	var Pj, Pk, tU, tV, Pl, Pm, Pn, Po, Pp, Pq, Pr, Ps, Pt, Pu, tW, Pv int64
	var Pw, Px, Py, Pz, PA, tX, PB, PC, f1, PD, PE, PF, tY, cO, tZ, PG int64
	var PH, PI, PJ, f2, t0, cP, PK, PL, PM, t1, t2, cQ, PN, PO, PP, PQ int64
	var PR, PS, PT, t3, PU, PV, PW, PX, t4, PY, PZ, P0, P1, t5, P2, P3 int64
	var cR, P4, P5, P6, P7, P8, P9, Qa, Qb, f3, Qc, Qd, Qe, Qf, Qg, t6 int64
	var Qh, t7, t8, Qi, Qj, t9, ua, ub, Qk, Ql, Qm, uc, Qn, Qo, ud, ue int64
	var Qp, Qq, Qr, Qs, uf, ug, uh, ui, uj, uk, ul, um, un, f4, uo, up int64
	var uq, f5, ur, us, ut, uu, uv, f6, uw, ux, uy, f7, uz, uA, uB, f8 int64
	var Qt, Qu, Qv, Qw, Qx, Qy, Qz, QA, uC, uD, QB, QC, QD, QE, uE, uF int64
	var uG, uH, uI, uJ, uK, uL, uM, f9, uN, uO, uP, ga, uQ, uR, uS, uT int64
	var uU, gb, uV, uW, uX, gc, uY, uZ, u0, gd, QF, QG, QH, QI, QJ, QK int64
	var QL, QM, QN, QO, QP, QQ, u1, QR, QS, QT, QU, QV, QW, QX, QY, QZ int64
	var Q0, u2, Q1, Q2, Q3, Q4, Q5, Q6, Q7, Q8, Q9, Ra, Rb, Rc, Rd, Re int64
	var Rf, Rg, Rh, Ri, Rj, ge, gf, u3, u4, u5, u6, u7, u8, u9, va, vb int64
	var gg, vc, vd, ve, vf, vg, gh, vh, vi, vj, gi, vk, vl, vm, gj, Rk int64
	var Rl, Rm, Rn, Ro, Rp, Rq, Rr, Rs, Rt, Ru, Rv, vn, vo, Rw, Rx, Ry int64
	var Rz, vp, RA, RB, RC, RD, RE, RF, RG, RH, vq, RI, RJ, RK, RL, RM int64
	var RN, RO, RP, gk, vr, RQ, RR, gl, vs, RS, RT, vt, vu, vv, RU, RV int64
	var RW, RX, RY, RZ, R0, R1, R2, R3, R4, R5, R6, R7, R8, R9, Sa, Sb int64
	var vw, vx, vy, vz, bK, gm, Sc, Sd, Se, Sf, Sg, Sh, vA, vB, Si, Sj int64
	var vC, Sk, Sl, Sm, vD, Sn, So, Sp, Sq, Sr, vE, vF, Ss, St, Su, Sv int64
	var gn, Sw, Sx, Sy, Sz, SA, vG, SB, SC, SD, SE, SF, SG, vH, SH, SI int64
	var vI, vJ, SJ, SK, vK, SL, SM, SN, gp, SO, SP, vL, SQ, SR, SS, vM int64
	var ST, SU, SV, SW, SX, vN, vO, gq, SY, vP, SZ, S0, S1, vQ, S2, S3 int64
	var vR, vS, gr, gs, vT, S4, S5, S6, S7, S8, S9, Ta, vU, vV, gt, gu int64
	var vW, Tb, Tc, Td, Te, Tf, Tg, Th, vX, Ti, Tj, Tk, Tl, Tm, Tn, To int64
	var Tp, Tq, Tr, Ts, Tt, Tu, vY, Tv, Tw, Tx, Ty, vZ, cS, Tz, TA, TB int64
	var v0, TC, TD, TE, TF, TG, TH, v1, v2, v3, TI, TJ, TK, TL, TM, TN int64
	var TO, TP, TQ, TR, v4, v5, TS, TT, v6, v7, v8, v9, TU, TV, TW, TX int64
	var TY, TZ, T0, gv, T1, T2, T3, T4, wa, T5, T6, T7, T8, wb, T9, Ua int64
	var Ub, Uc, wc, Ud, Ue, Uf, Ug, wd, Uh, Ui, Uj, Uk, we, Ul, Um, Un int64
	var wf, Uo, Up, Uq, j, wg, wh, Ur, Us, cT, Ut, Uu, Uv, Uw, Ux, Uy int64
	var wi, wj, wk, Uz, UA, UB, UC, UD, UE, UF, UG, UH, UI, UJ, gw, UK int64
	var UL, wl, UM, UN, wm, wn, UO, UP, UQ, UR, US, UT, UU, wo, UV, UW int64
	var UX, UY, UZ, U0, U1, wp, U2, wq, U3, P, U4, wr, ws, wt, wu, wv int64
	var ww, wx, wy, cU, wz, wA, wB, wC, wD, gx, wE, wF, wG, wH, wI, gy int64
	var wJ, wK, wL, wM, wN, gz, wO, wP, wQ, gA, wR, wS, wT, gB, wU, wV int64
	var wW, gC, wX, wY, wZ, gD, w0, w1, w2, gE, w3, w4, w5, gF, w6, w7 int64
	var w8, gG, w9, xa, xb, xc, xd, gH, xe, xf, xg, xh, gI, xi, xj, xk int64
	var xl, xm, gJ, U5, U6, U7, U8, U9, Va, cV, Vb, Vc, xn, xo, Vd, Ve int64
	var Vf, Vg, xp, Vh, xq, cW, Vi, Vj, Vk, Vl, Vm, Vn, Vo, Vp, xr, Vq int64
	var Vr, Vs, Vt, Vu, Vv, Vw, xs, Vx, Vy, Vz, VA, VB, VC, VD, xt, xu int64
	var xv, xw, VE, VF, VG, gK, xx, VH, VI, VJ, VK, VL, xy, VM, VN, xz int64
	var xA, xB, xC, cX, VO, VP, VQ, VR, VS, VT, VU, VV, cY, xD, xE, xF int64
	var xG, xH, xI, gL, VW, VX, xJ, xK, xL, xM, xN, gM, VY, VZ, xO, xP int64
	var xQ, xR, xS, gN, V0, V1, xT, xU, xV, xW, xX, gO, V2, V3, xY, xZ int64
	var x0, x1, x2, gP, V4, V5, x3, x4, x5, x6, x7, gQ, V6, V7, x8, x9 int64
	var ya, yb, yc, gR, V8, V9, yd, ye, yf, yg, yh, gS, Wa, Wb, yi, yj int64
	var yk, yl, ym, gT, Wc, Wd, yn, yo, yp, yq, yr, gU, We, Wf, ys, yt int64
	var yu, yv, yw, gV, Wg, Wh, yx, yy, yz, yA, yB, gW, yC, yD, yE, yF int64
	var yG, yH, yI, gX, Wi, Wj, yJ, yK, yL, yM, yN, gY, Wk, Wl, yO, yP int64
	var yQ, yR, yS, gZ, Wm, Wn, Wo, Wp, Wq, Wr, Ws, Wt, yT, yU, yV, yW int64
	var Wu, Wv, Ww, Wx, Wy, Wz, WA, WB, cZ, yX, yY, yZ, y0, y1, y2, g0 int64
	var WC, WD, y3, y4, y5, y6, y7, g1, WE, WF, y8, y9, za, zb, zc, g2 int64
	var WG, WH, zd, ze, zf, zg, zh, g3, WI, WJ, zi, zj, zk, zl, zm, g4 int64
	var WK, WL, zn, zo, zp, zq, zr, g5, WM, WN, zs, zt, zu, zv, zw, g6 int64
	var WO, WP, zx, zy, zz, zA, zB, g7, WQ, WR, zC, zD, zE, zF, zG, g8 int64
	var WS, WT, zH, zI, zJ, zK, zL, g9, WU, WV, zM, zN, zO, zP, zQ, ha int64
	var WW, WX, zR, zS, zT, zU, zV, hb, zW, zX, zY, zZ, z0, z1, z2, hc int64
	var WY, WZ, z3, z4, z5, z6, z7, hd, W0, W1, z8, z9, Aa, Ab, Ac, he int64
	var W2, W3, W4, W5, W6, W7, W8, W9, Q, Xa, Ad, Ae, Af, Ag, Ah, Ai int64
	var Aj, Ak, c0, Al, Am, An, Ao, Ap, hf, Aq, Ar, As, At, Au, hg, Av int64
	var Aw, Ax, hh, Ay, Az, AA, hi, AB, AC, AD, hj, AE, AF, AG, AH, hk int64
	var AI, AJ, AK, hl, AL, AM, AN, hm, AO, AP, AQ, hn, AR, AS, AT, ho int64
	var AU, AV, AW, AX, AY, hp, AZ, A0, A1, hq, A2, A3, A4, A5, A6, hr int64
	var Xb, Xc, Xd, Xe, Xf, Xg, bs, Xh, Xi, Xj, Xk, Xl, Xm, Xn, Xo, Xp int64
	var Xq, Xr, Xs, Xt, Xu, Xv, Xw, Xx, Xy, Xz, XA, XB, XC, XD, XE, XF int64
	var XG, XH, XI, XJ, XK, A7, A8, A9, Ba, Bb, Bc, Bd, c1, Be, XL, XM int64
	var XN, XO, Bf, Bg, Bh, XP, XQ, XR, XS, XT, XU, XV, c2, XW, XX, XY int64
	var XZ, X0, X1, X2, X3, X4, X5, X6, X7, X8, X9, Ya, Yb, Bi, k, Bj int64
	var Bk, Yc, Yd int64
	var Bl, d, Bm, Bn, Ye, bm, Bo, hs, Bp, Yf, bn, Bq, ht, Br, Yg, bo float64
	var Bs, hu, Bt, Yh, Yi, Bu, Yj, R, hv, hw, hx, Yk, Bv, Bw, Bx, Yl float64
	var Ym, By, bL, c3, Bz, Yn, Yo, BA, aq, Yp, BB, ar, Yq, BC, as, Yr float64
	var BD, at, Ys, BE, au, Yt, BF, av, Yu, BG, Yv, Yw, BH, BI, BJ, BK float64
	var BL, BM, Yx, aw, Yy, BN, ax, Yz, BO, ay, YA, BP, az, YB, BQ, aA float64
	var YC, BR, aB, YD, BS, aC, YE, BT, YF, aD, YG, BU, aE, YH, BV, aF float64
	var YI, BW, aG, YJ, BX, aH, YK, BY, aI, YL, BZ, aJ, YM, B0, YN, S float64
	var T, U, YO, aK, YP, B1, aL, YQ, B2, aM, YR, B3, aN, YS, B4, aO float64
	var YT, B5, aP, YU, B6, f, YV, B7, B8, B9, Ca, Cb, Cc, p, V, W float64
	var q, X, Y, YW, r, Z, hy, Cd, bt, Ce, hz, Cf, Cg, bM, Ch, bu float64
	var Ci, hA, Cj, bv, Ck, hB, Cl, Cm, Cn, Co, Cp, Cq, hC, Cr, YX, Cs float64
	var Ct, Cu, Cv, Cw, Cx, YY, YZ, Y0, Y1, Cy, Cz, CA, CB, g, hD, CC float64
	var hE, CD, Y2, Y3, CE, CF, hF, CG, Y4, CH, CI, s, t, aa, ab, u float64
	var v, ac, ad, Y5, Y6, w, x, ae, hG, CJ, bw, CK, hH, CL, bx, CM float64
	var hI, CN, by, CO, hJ, CP, bz, CQ, hK, CR, CS, CT, Y7, Y8, Y9, CU float64
	var CV, CW, bA, CX, hL, CY, hM, CZ, hN, C0, hO, C1, C2, C3, bB, C4 float64
	var hP, C5, bC, C6, hQ, C7, C8, Za, bp, C9, hR, Da, bD, Db, hS, Dc float64
	var Dd, Zb, hT, De, Df, Dg, Dh, Zc, Zd, Ze, hU, Di, Zf, hV, Dj, Zg float64
	var Zh, hW, Dk, hX, Dl, hY, Dm, hZ, Dn, h0, Do, Zi, Zj, bE, Dp, h1 float64
	var Dq, h2, Zk, bq, Dr, h3, Ds, Zl, Zm, bF, Dt, h4, Du, Zn, bG, Dv float64
	var h5, Dw, Dx, Zo, Zp, h6, Dy, Zq, Zr, Zs, y, z, A, B, C, D float64
	var E, F, af, ag, ah, ai, aj, bH, Dz, h7, DA, l, DB, DC, Zt, Zu float64
	var Zv, DD, Zw, h8, DE, Zx, Zy, Zz, DF, DG, ZA, ZB, ZC, ZD, ZE, ZF float64
	var ZG, ZH, aQ, ZI, DH, aR, ZJ, DI, aS, ZK, DJ, aT, ZL, DK, aU, ZM float64
	var DL, aV, ZN, DM, aW, ZO, DN, aX, ZP, DO, aY, ZQ, DP, aZ, ZR, DQ float64
	var a0, ZS, DR, a1, ZT, DS, a2, ZU, DT, a3, ZV, DU, a4, ZW, DV, ZX float64
	var ZY, ZZ, Z0, Z1, Z2, Z3, Z4, a5, Z5, DW, a6, Z6, DX, a7, Z7, DY float64
	var a8, Z8, DZ, a9, Z9, D0, ba, aaa, D1, bb, aab, D2, bc, aac, D3, bd float64
	var aad, D4, be, aae, D5, bf, aaf, D6, bg, aag, D7, bh, aah, D8, bi, aai float64
	var D9, bj, aaj, Ea, aak, G, H, I, J, K, L, N, O, ak, al, am float64
	var an, aal, aam, aan, aao, aap, aaq, aar, aas, ao float64
	_ = Ig
	Eb = m.G0
	b = Eb - 11424
	m.G0 = b
	if 33030144 <= uint32(b+9344) {
		goto ak
	}
	Ec = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(Ec-(b+9344)) < 131073 {
		goto ak
	}
	Fn1427(m, b+9344)
	a = m.M
	Ed = m.ExcPending
	if Ed != 0 {
		goto a
	}
ak:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = e
	bI = *(*int32)(unsafe.Add(a, _consts[81]))
	c = bI + l1
	pF = int64(*(*uint8)(unsafe.Add(a, uint32(c)+4064)))
	Bl = *(*float64)(unsafe.Add(a, uint32(c)+4056))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = Bl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = pF
	d = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	fb = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = fb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = fb
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4080)))
	Bm = *(*float64)(unsafe.Add(a, uint32(c)+4072))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = Bm
	pG = 255
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = base.I64_extend_i32_u(h9) & pG
	ia = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[82]))))
	Bn = *(*float64)(unsafe.Add(a, uint32(c)+4088))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = Bn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = base.I64_extend_i32_u(ia) & pG
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = fb
	if pF == 1 {
		bm = Bl
		goto gq
	}
	Lf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = Lf
	Lg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = Lg
	Fn1523(m, b+11408, b+6328)
	a = m.M
	Ee = m.ExcPending
	if Ee != 0 {
		goto a
	}
	Ye = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	bm = Ye
gq:
	if base.F64_lt(base.F64_abs(bm), float64(9.223372036854776e+18)) == 0 {
		goto gr
	}
	ic = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bm))
gs:
	if h9&255 == 1 {
		bn = Bm
		goto gt
	}
	Lh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = Lh
	Li = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = Li
	Fn1523(m, b+11392, b+6312)
	a = m.M
	Ef = m.ExcPending
	if Ef != 0 {
		goto a
	}
	Yf = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	bn = Yf
gt:
	if base.F64_lt(base.F64_abs(bn), float64(9.223372036854776e+18)) == 0 {
		goto gu
	}
	ie = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bn))
gv:
	if ia&255 == 1 {
		bo = Bn
		goto gw
	}
	Lj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = Lj
	Lk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = Lk
	Fn1523(m, b+8688, b+6296)
	a = m.M
	Eg = m.ExcPending
	if Eg != 0 {
		goto a
	}
	Yg = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	bo = Yg
gw:
	if base.F64_lt(base.F64_abs(bo), float64(9.223372036854776e+18)) == 0 {
		goto gx
	}
	ih = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bo))
gy:
	Eh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[92]))))
	if Eh != 1 {
		goto al
	}
	Yh = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[93])))
	if base.F64_ne(Yh, base.F64_convert_i32_s((ih|ie)&ic)) != 0 {
		goto al
	}
	Ei = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[94]))))
	if Ei != 1 {
		goto gz
	}
	Yi = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[95])))
	if base.F64_eq(Yi, float64(0)) != 0 {
		goto b
	}
gz:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	Bu = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[96])))
	pH = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[97]))))
	if pH != 7 {
		goto gA
	}
	if base.I32_trunc_sat_f64_u(Bu) == 0 {
		goto b
	}
gA:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = pH
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = Bu
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	pI = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[98]))))
	Yj = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[99])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = Yj
	cD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = pI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = pI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = cD
	Ll = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = Ll
	Fn2475(m, b+9216, b+6280, b+6264)
	a = m.M
	Ej = m.ExcPending
	if Ej != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	pJ = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = pJ
	R = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[79])))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[78]))))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = pJ
	hv = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[77])))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[76]))))
	fc = base.I64_extend_i32_u(n)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = fc
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = base.I64_extend_i32_u(bN) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = hv
	if n != 1 {
		goto gB
	}
	if bN&255 != 1 {
		goto p
	}
	if base.F64_eq(R, hv) != 0 {
		goto f
	}
p:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = 37
	hw = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[108])))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[109]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = fc
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = base.I64_extend_i32_u(bO) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = hw
	if n != 1 {
		goto gC
	}
	if bO&255 != 1 {
		goto q
	}
	if base.F64_eq(R, hw) != 0 {
		goto f
	}
q:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = 37
	hx = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[110])))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[111]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = fc
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = base.I64_extend_i32_u(bP) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = hx
	if n != 1 {
		goto gD
	}
	if bP&255 != 1 {
		goto r
	}
	if base.F64_eq(R, hx) != 0 {
		goto y
	}
r:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = d
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3008)))
	Yk = *(*float64)(unsafe.Add(a, uint32(c)+3000))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = Yk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = base.I64_extend_i32_u(c4) & 255
	if 1 < uint32((c4+-1)&255) {
		goto gE
	}
	Bv = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	Bw = float64(0)
	if base.F64_gt(Bv, Bw)|base.F64_lt(Bv, Bw) == 1 {
		goto am
	}
b:
	tT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(tT+-1) {
		goto gF
	}
	hy = float64(0)
	Cd = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.F64_gt(Cd, hy)|base.F64_lt(Cd, hy) != 1 {
		goto z
	}
	bM = hy
an:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = bM
	Ch = float64(0)
	if base.F64_gt(bM, Ch)|base.F64_lt(bM, Ch) != 1 {
		goto gG
	}
	OV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = OV
	OW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = OW
	OX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = OX
	OY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = OY
	Fn3806(m, b+9296, b+4472, 148448, 1193552)
	a = m.M
	GC = m.ExcPending
	if GC != 0 {
		goto a
	}
	OZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	if OZ == 1 {
		kw = b + 9312
		goto gH
	}
	O0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = O0
	O1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = O1
	Fn1523(m, b+11408, b+4456)
	a = m.M
	GD = m.ExcPending
	if GD != 0 {
		goto a
	}
	kw = b + 11408
gH:
	bu = *(*float64)(unsafe.Add(a, uint32(kw)))
	if base.F64_lt(base.F64_abs(bu), float64(9.223372036854776e+18)) == 0 {
		goto gI
	}
	ky = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bu))
gJ:
	O2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	if O2 == 1 {
		kz = b + 9296
		goto gK
	}
	O3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = O3
	O4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = O4
	Fn1523(m, b+11392, b+4440)
	a = m.M
	GE = m.ExcPending
	if GE != 0 {
		goto a
	}
	kz = b + 11392
gK:
	bv = *(*float64)(unsafe.Add(a, uint32(kz)))
	if base.F64_lt(base.F64_abs(bv), float64(9.223372036854776e+18)) == 0 {
		goto gL
	}
	kB = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bv))
gM:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = 2
	if kB&ky != 0 {
		goto gN
	}
	Cm = float64(1)
gO:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = Cm
gG:
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = fZ
	O5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = O5
	if 1 < uint64(fZ+-1) {
		goto gP
	}
	Cn = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	Co = float64(0)
	if base.F64_gt(Cn, Co)|base.F64_lt(Cn, Co) != 1 {
		goto A
	}
ao:
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = f0
	Pc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(l4))) = Pc
	if 1 < uint64(f0+-1) {
		goto gQ
	}
	Cp = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	Cq = float64(0)
	if base.F64_gt(Cp, Cq)|base.F64_lt(Cp, Cq) == 1 {
		goto ap
	}
aq:
	tU = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = tU
	tV = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = tV
	Pl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = Pl
	Pm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = Pm
	Pn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = Pn
	Po = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = Po
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = tU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = tV
	Fn256(m, b+11408, l1, b+4328, b+4312, b+4296)
	a = m.M
	GJ = m.ExcPending
	if GJ != 0 {
		goto a
	}
	Pp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Pp
	Pq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = Pq
gR:
	Pr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = Pr
	Ps = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = Ps
	Pt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = Pt
	Pu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = Pu
	kC = int32(*(*uint8)(unsafe.Add(a, _consts[126])))
g:
	hC = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[87])))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[86]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = base.I64_extend_i32_u(bU)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = hC
	Cr = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	tW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	if tW != 1 {
		goto gS
	}
	if bU != 1 {
		goto i
	}
	if base.F64_ne(Cr, hC) != 0 {
		goto i
	}
ar:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[72]))))
	YX = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[73])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = YX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = base.I64_extend_i32_u(dN) & 255
	if 1 < uint32((dN+-1)&255) {
		goto gT
	}
	Cs = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	Ct = float64(0)
	if base.F64_gt(Cs, Ct)|base.F64_lt(Cs, Ct) == 1 {
		goto as
	}
B:
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = f1
	PD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = PD
	if 1 < uint64(f1+-1) {
		goto gU
	}
	Cw = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	Cx = float64(0)
	if base.F64_gt(Cw, Cx)|base.F64_lt(Cw, Cx) == 1 {
		goto at
	}
C:
	f2 = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	kE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[127]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = f2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f2
	YY = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[101])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = d
	t0 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3984)))
	YZ = *(*float64)(unsafe.Add(a, uint32(c)+3976))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = YZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = t0
	cP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = t0
	PK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = PK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = cP
	Fn2475(m, b+11408, b+4136, b+4120)
	a = m.M
	GP = m.ExcPending
	if GP != 0 {
		goto a
	}
	PL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = PL
	PM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = PM
	Y0 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[75]))) = Y0
	t1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[74]))) = uint8(t1)
	if uint32(base.I32_wrap_i64(t1)) < 3 {
		goto gV
	}
	Fn3723(m, l1)
	a = m.M
gV:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[78]))) = uint8(kE)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[79]))) = YY
	if uint32(kE&255) < 3 {
		goto c
	}
	Fn3723(m, l1)
	a = m.M
c:
	Ya = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Ya
	Yb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Yb
	Fn302(m, b+11408, l1, b+168)
	a = m.M
	Lb = m.ExcPending
	if Lb == 0 {
		Bi = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Bi
		*(*int64)(unsafe.Add(a, uint32(l0))) = Bi
		m.G0 = b + 11424
		return
	}
a:
	return
gr:
	if 9218868437227405311 < base.I64_reinterpret_f64(bm)&9223372036854775807 {
		ib = 0
		goto gW
	}
	Bo = float64(4.294967296e+09)
	hs = base.F64_copysign(base.F64_sub(bm, base.F64_mul(base.F64_trunc(base.F64_mul(bm, float64(2.3283064365386963e-10))), Bo)), bm)
	if base.F64_lt(hs, float64(0)) != 0 {
		goto gX
	}
	Bp = hs
gY:
	ib = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(Bp))
gW:
	ic = ib
	goto gs
gX:
	Bp = base.F64_add(hs, Bo)
	goto gY
gu:
	if 9218868437227405311 < base.I64_reinterpret_f64(bn)&9223372036854775807 {
		id = 0
		goto gZ
	}
	Bq = float64(4.294967296e+09)
	ht = base.F64_copysign(base.F64_sub(bn, base.F64_mul(base.F64_trunc(base.F64_mul(bn, float64(2.3283064365386963e-10))), Bq)), bn)
	if base.F64_lt(ht, float64(0)) != 0 {
		goto g0
	}
	Br = ht
g1:
	id = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(Br))
gZ:
	ie = id
	goto gv
g0:
	Br = base.F64_add(ht, Bq)
	goto g1
gx:
	if 9218868437227405311 < base.I64_reinterpret_f64(bo)&9223372036854775807 {
		ig = 0
		goto g2
	}
	Bs = float64(4.294967296e+09)
	hu = base.F64_copysign(base.F64_sub(bo, base.F64_mul(base.F64_trunc(base.F64_mul(bo, float64(2.3283064365386963e-10))), Bs)), bo)
	if base.F64_lt(hu, float64(0)) != 0 {
		goto g3
	}
	Bt = hu
g4:
	ig = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(Bt))
g2:
	ih = ig
	goto gy
g3:
	Bt = base.F64_add(hu, Bs)
	goto g4
f:
	sX = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = sX
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = d
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[74]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = sX
	f = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[75])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = d
	cN = base.I64_extend_i32_u(bS)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = cN
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3008)))
	YV = *(*float64)(unsafe.Add(a, uint32(c)+3000))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = YV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = base.I64_extend_i32_u(dA) & 255
	if 1 < uint32((dA+-1)&255) {
		goto g5
	}
	B7 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	B8 = float64(0)
	if base.F64_gt(B7, B8)|base.F64_lt(B7, B8) == 1 {
		goto au
	}
	goto b
y:
	qn = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = qn
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = d
	L7 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[74]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = qn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = L7
	Yv = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[75])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = Yv
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = d
	db = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3008)))
	Yw = *(*float64)(unsafe.Add(a, uint32(c)+3000))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = Yw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = base.I64_extend_i32_u(db) & 255
	if 1 < uint32((db+-1)&255) {
		goto g6
	}
	BH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	BI = float64(0)
	if base.F64_gt(BH, BI)|base.F64_lt(BH, BI) == 1 {
		goto av
	}
	goto b
al:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = i
	ql = 4684583639348936704
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = ql
	qm = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = qm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = qm
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ql
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	Fn1509(m, b+8672, b+72, b+56, b+40, b+24)
	a = m.M
	EF = m.ExcPending
	if EF != 0 {
		goto a
	}
	L3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = L3
	L5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = L5
	Fn3692(m, b+8)
	a = m.M
	EG = m.ExcPending
	if EG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
gB:
	if n&127 != 67 {
		goto g7
	}
	if bN&127 == 67 {
		goto g8
	}
g7:
	if n != bN&255 {
		goto p
	}
	if base.I32_trunc_sat_f64_u(R) != base.I32_trunc_sat_f64_u(hv) {
		goto p
	}
	goto f
g8:
	Lm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = Lm
	Ln = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138]))) = Ln
	Lo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139]))) = Lo
	Lp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140]))) = Lp
	Ek = Fn3787(m, b+6248, b+6232)
	a = m.M
	if Ek != 0 {
		goto f
	}
	goto p
gC:
	if n&127 != 67 {
		goto g9
	}
	if bO&127 == 67 {
		goto ha
	}
g9:
	if n != bO&255 {
		goto q
	}
	if base.I32_trunc_sat_f64_u(R) == base.I32_trunc_sat_f64_u(hw) {
		goto f
	}
	goto q
ha:
	Lq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[141]))) = Lq
	Lr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142]))) = Lr
	Ls = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = Ls
	Lt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144]))) = Lt
	El = Fn3787(m, b+6216, b+6200)
	a = m.M
	if El != 0 {
		goto f
	}
	goto q
gD:
	if n&127 != 67 {
		goto hb
	}
	if bP&127 == 67 {
		goto hc
	}
hb:
	if n != bP&255 {
		goto r
	}
	if base.I32_trunc_sat_f64_u(R) != base.I32_trunc_sat_f64_u(hx) {
		goto r
	}
	goto y
hc:
	Lu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = Lu
	Lv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = Lv
	Lw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147]))) = Lw
	Lx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148]))) = Lx
	Em = Fn3787(m, b+5656, b+5640)
	a = m.M
	if Em != 0 {
		goto y
	}
	goto r
am:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = d
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[74]))))
	Bx = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[75])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = Bx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = base.I64_extend_i32_u(ii) & 255
	LA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	if LA == 1 {
		ij = b + 9216
		goto hd
	}
	LB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = LB
	LC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = LC
	Fn1523(m, b+11408, b+4712)
	a = m.M
	Eo = m.ExcPending
	if Eo != 0 {
		goto a
	}
	ij = b + 11408
hd:
	Yl = *(*float64)(unsafe.Add(a, uint32(ij)))
	if ii&255 == 1 {
		By = Bx
		goto he
	}
	LD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = LD
	LE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = LE
	Fn1523(m, b+11392, b+4696)
	a = m.M
	Ep = m.ExcPending
	if Ep != 0 {
		goto a
	}
	Ym = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	By = Ym
he:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = 1
	bL = base.F64_sub(Yl, By)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = 2
	if base.F64_lt(bL, float64(3)) != 0 {
		goto hf
	}
	c3 = float64(0)
hg:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c3
	Bz = float64(0)
	if base.F64_gt(c3, Bz)|base.F64_lt(c3, Bz) != 0 {
		goto b
	}
	LF = *(*int64)(unsafe.Add(a, _consts[153]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154]))) = LF
	LG = *(*int64)(unsafe.Add(a, _consts[155]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = LG
	Fn3806(m, b+11408, b+4680, 84560, 1193408)
	a = m.M
	Eq = m.ExcPending
	if Eq != 0 {
		goto a
	}
	fd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = fe
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = fe
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = fd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = fe
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = fd
	Fn3806(m, b+11408, b+4664, 135360, 1193480)
	a = m.M
	Er = m.ExcPending
	if Er != 0 {
		goto a
	}
	pK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = pK
	pL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = pL
	pM = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = pM
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = pK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = pL
	LH = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[74]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = pM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = LH
	Yn = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[75])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = Yn
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = d
	LI = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3120)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = LI
	Yo = *(*float64)(unsafe.Add(a, uint32(c)+3112))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = Yo
	if base.F64_lt(bL, float64(5)) == 0 {
		goto hh
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = 4684585563494285312
hi:
	pO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = pO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = pO
	pP = 4684586937883820032
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = pP
	pQ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = pQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = pP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = pQ
	pR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164])))
	pS = pR + -1
	if 3 < uint64(pS) {
		goto aw
	}
	switch base.I32_wrap_i64(pS) {
	default:
	case 1, 2:
		goto aw
	case 3:
		goto hj
	}
	pT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163])))
	if 18444492273895866367 < uint64(pT) {
		goto hk
	}
	pU = pT
hl:
	ff = pU
ax:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = ff
	LM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = LM
	LN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = LN
	pW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
	pX = pW + -1
	if 3 < uint64(pX) {
		goto ay
	}
	switch base.I32_wrap_i64(pX) {
	default:
	case 1, 2:
		goto ay
	case 3:
		goto hm
	}
	pY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	if 18444492273895866367 < uint64(pY) {
		goto hn
	}
	pZ = pY
ho:
	fg = pZ
az:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = fg
	LO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = LO
	LP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = LP
	p1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170])))
	p2 = p1 + -1
	if 3 < uint64(p2) {
		goto aA
	}
	switch base.I32_wrap_i64(p2) {
	default:
	case 1, 2:
		goto aA
	case 3:
		goto hp
	}
	p3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169])))
	if 18444492273895866367 < uint64(p3) {
		goto hq
	}
	p4 = p3
hr:
	fh = p4
aB:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = fh
	LQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = LQ
	LR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = LR
	p6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	p7 = p6 + -1
	if 3 < uint64(p7) {
		goto aC
	}
	switch base.I32_wrap_i64(p7) {
	default:
	case 1, 2:
		goto aC
	case 3:
		goto hs
	}
	p8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	if 18444492273895866367 < uint64(p8) {
		goto ht
	}
	p9 = p8
hu:
	fi = p9
aD:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = fi
	cE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = cE
	qb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178])))
	qc = qb + -1
	if 3 < uint64(qc) {
		goto aE
	}
	switch base.I32_wrap_i64(qc) {
	default:
	case 1, 2:
		goto aE
	case 3:
		goto hv
	}
	qd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177])))
	if 18444492273895866367 < uint64(qd) {
		goto hw
	}
	qe = qd
hx:
	fj = qe
aF:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179]))) = fj
	LS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[180]))) = LS
	LT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181]))) = LT
	qg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181])))
	qh = qg + -1
	if 3 < uint64(qh) {
		goto aG
	}
	switch base.I32_wrap_i64(qh) {
	default:
	case 1, 2:
		goto aG
	case 3:
		goto hy
	}
	qi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[180])))
	if 18444492273895866367 < uint64(qi) {
		goto hz
	}
	qj = qi
hA:
	fk = qj
aH:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182]))) = fk
	LU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183]))) = LU
	LV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184]))) = LV
	LW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[185]))) = LW
	LX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[186]))) = LX
	LY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[187]))) = LY
	LZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[188]))) = LZ
	Fn2513(m, b+11408, b+4552, b+4536, b+4520, 6, b+7856)
	a = m.M
	EE = m.ExcPending
	if EE != 0 {
		goto a
	}
	L0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = L0
	L2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = L2
	goto b
gE:
	if c4&255 == 0 {
		goto b
	}
	Ly = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[189]))) = Ly
	Lz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[190]))) = Lz
	En = Fn3680(m, b+4728)
	a = m.M
	if En == 0 {
		goto b
	}
	goto am
hf:
	c3 = float64(1)
	goto hg
hh:
	if base.F64_lt(bL, float64(10)) == 0 {
		goto hB
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = 4684079513267601408
hC:
	LK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = LK
	LL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = LL
	goto hi
hB:
	if base.F64_lt(bL, float64(100)) != 0 {
		goto hD
	}
	BA = float64(84576)
hE:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = BA
	pN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = pN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = pN
	LJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = LJ
	goto hC
hD:
	BA = float64(155632)
	goto hE
aI:
	ff = pR<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(BB)) | -2251799813685248
	goto ax
aw:
	Yp = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[163])))
	BB = Yp
	goto aI
hj:
	aq = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[163])))
	if base.F64_ge(aq, float64(0)) == 0 {
		goto hF
	}
	if base.F64_lt(aq, float64(4.294967296e+09)) != 0 {
		BB = aq
		goto aI
	}
hF:
	if base.F64_ge(aq, float64(2.251799813685248e+15)) == 0 {
		goto aJ
	}
	if base.F64_lt(aq, float64(2.251804108652544e+15)) == 0 {
		goto aJ
	}
	im = base.I32_trunc_sat_f64_u(base.F64_add(aq, float64(-2.251799813685248e+15)))
hG:
	ff = base.I64_extend_i32_u(im) | -2212217395085312
	goto ax
hk:
	pU = 9221120237041090560
	goto hl
aJ:
	Es = 0
	ik = Fn3674(m, Es, 4)
	a = m.M
	Et = *(*int32)(unsafe.Add(a, _consts[81]))
	c5 = ik + Et
	pV = base.I64_trunc_sat_f64_u(base.F64_abs(aq))
	*(*int64)(unsafe.Add(a, uint32(c5)+8)) = pV
	*(*int32)(unsafe.Add(a, uint32(c5))) = base.F64_lt(aq, float64(0))
	if uint64(pV) < 4294967296 {
		goto hH
	}
	il = 2
hI:
	*(*int32)(unsafe.Add(a, uint32(c5)+4)) = il
	im = ik
	goto hG
hH:
	il = 1
	goto hI
aK:
	fg = pW<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(BC)) | -2251799813685248
	goto az
ay:
	Yq = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	BC = Yq
	goto aK
hm:
	ar = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	if base.F64_ge(ar, float64(0)) == 0 {
		goto hJ
	}
	if base.F64_lt(ar, float64(4.294967296e+09)) != 0 {
		BC = ar
		goto aK
	}
hJ:
	if base.F64_ge(ar, float64(2.251799813685248e+15)) == 0 {
		goto aL
	}
	if base.F64_lt(ar, float64(2.251804108652544e+15)) == 0 {
		goto aL
	}
	ip = base.I32_trunc_sat_f64_u(base.F64_add(ar, float64(-2.251799813685248e+15)))
hK:
	fg = base.I64_extend_i32_u(ip) | -2212217395085312
	goto az
hn:
	pZ = 9221120237041090560
	goto ho
aL:
	Eu = 0
	in = Fn3674(m, Eu, 4)
	a = m.M
	Ev = *(*int32)(unsafe.Add(a, _consts[81]))
	c6 = in + Ev
	p0 = base.I64_trunc_sat_f64_u(base.F64_abs(ar))
	*(*int64)(unsafe.Add(a, uint32(c6)+8)) = p0
	*(*int32)(unsafe.Add(a, uint32(c6))) = base.F64_lt(ar, float64(0))
	if uint64(p0) < 4294967296 {
		goto hL
	}
	io = 2
hM:
	*(*int32)(unsafe.Add(a, uint32(c6)+4)) = io
	ip = in
	goto hK
hL:
	io = 1
	goto hM
aM:
	fh = p1<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(BD)) | -2251799813685248
	goto aB
aA:
	Yr = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[169])))
	BD = Yr
	goto aM
hp:
	as = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[169])))
	if base.F64_ge(as, float64(0)) == 0 {
		goto hN
	}
	if base.F64_lt(as, float64(4.294967296e+09)) != 0 {
		BD = as
		goto aM
	}
hN:
	if base.F64_ge(as, float64(2.251799813685248e+15)) == 0 {
		goto aN
	}
	if base.F64_lt(as, float64(2.251804108652544e+15)) == 0 {
		goto aN
	}
	is = base.I32_trunc_sat_f64_u(base.F64_add(as, float64(-2.251799813685248e+15)))
hO:
	fh = base.I64_extend_i32_u(is) | -2212217395085312
	goto aB
hq:
	p4 = 9221120237041090560
	goto hr
aN:
	Ew = 0
	iq = Fn3674(m, Ew, 4)
	a = m.M
	Ex = *(*int32)(unsafe.Add(a, _consts[81]))
	c7 = iq + Ex
	p5 = base.I64_trunc_sat_f64_u(base.F64_abs(as))
	*(*int64)(unsafe.Add(a, uint32(c7)+8)) = p5
	*(*int32)(unsafe.Add(a, uint32(c7))) = base.F64_lt(as, float64(0))
	if uint64(p5) < 4294967296 {
		goto hP
	}
	ir = 2
hQ:
	*(*int32)(unsafe.Add(a, uint32(c7)+4)) = ir
	is = iq
	goto hO
hP:
	ir = 1
	goto hQ
aO:
	fi = p6<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(BE)) | -2251799813685248
	goto aD
aC:
	Ys = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	BE = Ys
	goto aO
hs:
	at = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	if base.F64_ge(at, float64(0)) == 0 {
		goto hR
	}
	if base.F64_lt(at, float64(4.294967296e+09)) != 0 {
		BE = at
		goto aO
	}
hR:
	if base.F64_ge(at, float64(2.251799813685248e+15)) == 0 {
		goto aP
	}
	if base.F64_lt(at, float64(2.251804108652544e+15)) == 0 {
		goto aP
	}
	iv = base.I32_trunc_sat_f64_u(base.F64_add(at, float64(-2.251799813685248e+15)))
hS:
	fi = base.I64_extend_i32_u(iv) | -2212217395085312
	goto aD
ht:
	p9 = 9221120237041090560
	goto hu
aP:
	Ey = 0
	it = Fn3674(m, Ey, 4)
	a = m.M
	Ez = *(*int32)(unsafe.Add(a, _consts[81]))
	c8 = it + Ez
	qa = base.I64_trunc_sat_f64_u(base.F64_abs(at))
	*(*int64)(unsafe.Add(a, uint32(c8)+8)) = qa
	*(*int32)(unsafe.Add(a, uint32(c8))) = base.F64_lt(at, float64(0))
	if uint64(qa) < 4294967296 {
		goto hT
	}
	iu = 2
hU:
	*(*int32)(unsafe.Add(a, uint32(c8)+4)) = iu
	iv = it
	goto hS
hT:
	iu = 1
	goto hU
aQ:
	fj = qb<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(BF)) | -2251799813685248
	goto aF
aE:
	Yt = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[177])))
	BF = Yt
	goto aQ
hv:
	au = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[177])))
	if base.F64_ge(au, float64(0)) == 0 {
		goto hV
	}
	if base.F64_lt(au, float64(4.294967296e+09)) != 0 {
		BF = au
		goto aQ
	}
hV:
	if base.F64_ge(au, float64(2.251799813685248e+15)) == 0 {
		goto aR
	}
	if base.F64_lt(au, float64(2.251804108652544e+15)) == 0 {
		goto aR
	}
	iy = base.I32_trunc_sat_f64_u(base.F64_add(au, float64(-2.251799813685248e+15)))
hW:
	fj = base.I64_extend_i32_u(iy) | -2212217395085312
	goto aF
hw:
	qe = 9221120237041090560
	goto hx
aR:
	EA = 0
	iw = Fn3674(m, EA, 4)
	a = m.M
	EB = *(*int32)(unsafe.Add(a, _consts[81]))
	c9 = iw + EB
	qf = base.I64_trunc_sat_f64_u(base.F64_abs(au))
	*(*int64)(unsafe.Add(a, uint32(c9)+8)) = qf
	*(*int32)(unsafe.Add(a, uint32(c9))) = base.F64_lt(au, float64(0))
	if uint64(qf) < 4294967296 {
		goto hX
	}
	ix = 2
hY:
	*(*int32)(unsafe.Add(a, uint32(c9)+4)) = ix
	iy = iw
	goto hW
hX:
	ix = 1
	goto hY
aS:
	fk = qg<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(BG)) | -2251799813685248
	goto aH
aG:
	Yu = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[180])))
	BG = Yu
	goto aS
hy:
	av = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[180])))
	if base.F64_ge(av, float64(0)) == 0 {
		goto hZ
	}
	if base.F64_lt(av, float64(4.294967296e+09)) != 0 {
		BG = av
		goto aS
	}
hZ:
	if base.F64_ge(av, float64(2.251799813685248e+15)) == 0 {
		goto aT
	}
	if base.F64_lt(av, float64(2.251804108652544e+15)) == 0 {
		goto aT
	}
	iB = base.I32_trunc_sat_f64_u(base.F64_add(av, float64(-2.251799813685248e+15)))
h0:
	fk = base.I64_extend_i32_u(iB) | -2212217395085312
	goto aH
hz:
	qj = 9221120237041090560
	goto hA
aT:
	EC = 0
	iz = Fn3674(m, EC, 4)
	a = m.M
	ED = *(*int32)(unsafe.Add(a, _consts[81]))
	da = iz + ED
	qk = base.I64_trunc_sat_f64_u(base.F64_abs(av))
	*(*int64)(unsafe.Add(a, uint32(da)+8)) = qk
	*(*int32)(unsafe.Add(a, uint32(da))) = base.F64_lt(av, float64(0))
	if uint64(qk) < 4294967296 {
		goto h1
	}
	iA = 2
h2:
	*(*int32)(unsafe.Add(a, uint32(da)+4)) = iA
	iB = iz
	goto h0
h1:
	iA = 1
	goto h2
av:
	Mb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191]))) = Mb
	Mc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192]))) = Mc
	Fn3806(m, b+11408, b+5608, 88496, 1192760)
	a = m.M
	EI = m.ExcPending
	if EI != 0 {
		goto a
	}
	cF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = cF
	qo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = qo
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = qo
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = cF
	if 1 < uint64(cF+-1) {
		goto h3
	}
	BJ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	BK = float64(0)
	if base.F64_gt(BJ, BK)|base.F64_lt(BJ, BK) == 1 {
		goto aU
	}
aV:
	Nk = *(*int64)(unsafe.Add(a, _consts[153]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193]))) = Nk
	Nl = *(*int64)(unsafe.Add(a, _consts[155]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[194]))) = Nl
	Fn3806(m, b+11408, b+4904, 84560, 1193264)
	a = m.M
	FC = m.ExcPending
	if FC != 0 {
		goto a
	}
	fD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = fE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = fE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = fD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[195]))) = fE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[196]))) = fD
	Fn3806(m, b+11408, b+4888, 135360, 1193336)
	a = m.M
	FD = m.ExcPending
	if FD != 0 {
		goto a
	}
	sm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = sm
	sn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = sn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = sm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = sn
	Nm = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3120)))
	YO = *(*float64)(unsafe.Add(a, uint32(c)+3112))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = YO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = Nm
	so = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[197]))) = so
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[198]))) = so
	sp = 4684586388128006144
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[199]))) = sp
	sq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[200]))) = sq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[201]))) = sq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[202]))) = sp
	sr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[200])))
	ss = sr + -1
	if 3 < uint64(ss) {
		goto aW
	}
	switch base.I32_wrap_i64(ss) {
	default:
	case 1, 2:
		goto aW
	case 3:
		goto h4
	}
	st = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[199])))
	if 18444492273895866367 < uint64(st) {
		goto h5
	}
	su = st
h6:
	fF = su
aX:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[203]))) = fF
	Nn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = Nn
	No = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = No
	sw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[205])))
	sx = sw + -1
	if 3 < uint64(sx) {
		goto aY
	}
	switch base.I32_wrap_i64(sx) {
	default:
	case 1, 2:
		goto aY
	case 3:
		goto h7
	}
	sy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[204])))
	if 18444492273895866367 < uint64(sy) {
		goto h8
	}
	sz = sy
h9:
	fG = sz
aZ:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = fG
	Np = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[207]))) = Np
	Nq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208]))) = Nq
	sB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	sC = sB + -1
	if 3 < uint64(sC) {
		goto a0
	}
	switch base.I32_wrap_i64(sC) {
	default:
	case 1, 2:
		goto a0
	case 3:
		goto ia
	}
	sD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[207])))
	if 18444492273895866367 < uint64(sD) {
		goto ib
	}
	sE = sD
ic:
	fH = sE
a1:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[209]))) = fH
	Nr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[210]))) = Nr
	Ns = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[211]))) = Ns
	sG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[211])))
	sH = sG + -1
	if 3 < uint64(sH) {
		goto a2
	}
	switch base.I32_wrap_i64(sH) {
	default:
	case 1, 2:
		goto a2
	case 3:
		goto id
	}
	sI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[210])))
	if 18444492273895866367 < uint64(sI) {
		goto ie
	}
	sJ = sI
ig:
	fI = sJ
a3:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[212]))) = fI
	cM = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[213]))) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[214]))) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215]))) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[216]))) = cM
	sL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[216])))
	sM = sL + -1
	if 3 < uint64(sM) {
		goto a4
	}
	switch base.I32_wrap_i64(sM) {
	default:
	case 1, 2:
		goto a4
	case 3:
		goto ih
	}
	sN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215])))
	if 18444492273895866367 < uint64(sN) {
		goto ii
	}
	sO = sN
ij:
	fJ = sO
a5:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[217]))) = fJ
	sQ = 4684585563494285312
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[218]))) = sQ
	sR = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[219]))) = sR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[220]))) = sQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[221]))) = sR
	sS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[221])))
	sT = sS + -1
	if 3 < uint64(sT) {
		goto a6
	}
	switch base.I32_wrap_i64(sT) {
	default:
	case 1, 2:
		goto a6
	case 3:
		goto ik
	}
	sU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[220])))
	if 18444492273895866367 < uint64(sU) {
		goto il
	}
	sV = sU
im:
	fK = sV
a7:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[222]))) = fK
	Nt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[223]))) = Nt
	Nu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[224]))) = Nu
	Nv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[225]))) = Nv
	Nw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[226]))) = Nw
	Nx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = Nx
	Ny = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[198])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = Ny
	Fn2513(m, b+11408, b+4776, b+4760, b+4744, 6, b+7968)
	a = m.M
	FQ = m.ExcPending
	if FQ != 0 {
		goto a
	}
	Nz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = Nz
	NA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = NA
	goto b
g6:
	if db&255 == 0 {
		goto b
	}
	L8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = L8
	Ma = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = Ma
	EH = Fn3680(m, b+5624)
	a = m.M
	if EH == 0 {
		goto b
	}
	goto av
aU:
	qp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = qp
	qq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = qq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = qq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = qp
	Fn3806(m, b+11408, b+5576, 145608, 1192832)
	a = m.M
	EK = m.ExcPending
	if EK != 0 {
		goto a
	}
	qr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = qr
	qs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = qs
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = qs
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = qr
	Mf = *(*int64)(unsafe.Add(a, _consts[153]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = Mf
	Mg = *(*int64)(unsafe.Add(a, _consts[155]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = Mg
	Fn3806(m, b+11408, b+5560, 84560, 1192904)
	a = m.M
	EL = m.ExcPending
	if EL != 0 {
		goto a
	}
	qt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = qt
	qu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = qu
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = qu
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = qt
	Fn3806(m, b+11408, b+5544, 135360, 1192976)
	a = m.M
	EM = m.ExcPending
	if EM != 0 {
		goto a
	}
	qv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = qv
	Mh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = Mh
	if base.I32_wrap_i64(qv) != 6 {
		goto in
	}
	Mi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = Mi
	Mj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = Mj
	Fn1927(m, b+8336, b+5336)
	a = m.M
	qw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[239])))
	if 1 < uint64(qw+-1) {
		goto io
	}
	BL = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[240])))
	BM = float64(0)
	if base.F64_gt(BL, BM)|base.F64_lt(BL, BM) == 1 {
		goto a8
	}
a9:
	MU = *(*int64)(unsafe.Add(a, _consts[153]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = MU
	MV = *(*int64)(unsafe.Add(a, _consts[155]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[242]))) = MV
	Fn3806(m, b+11408, b+5112, 84560, 1193192)
	a = m.M
	Fm = m.ExcPending
	if Fm != 0 {
		goto a
	}
	rX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = rX
	rY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = rY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = rX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = rY
	MW = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3120)))
	YN = *(*float64)(unsafe.Add(a, uint32(c)+3112))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = YN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = MW
	ji = int32(*(*uint8)(unsafe.Add(a, _consts[126])))
	jj = 72
	jk = int32(*(*uint16)(unsafe.Add(a, uint32(ji<<1)+uint32(_consts[243]))))
	dq = ji * 12
	bQ = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[244])))
	Fn = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[245])))
	if uint32(Fn) <= uint32(bQ) {
		goto ip
	}
	*(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[244]))) = bQ + jk
	Fo = *(*int32)(unsafe.Add(a, _consts[246]))
	*(*uint8)(unsafe.Add(a, uint32(Fo+int32(uint32(bQ)>>4)))) = uint8(jj)
	o = bQ
iq:
	bR = bI + o
	*(*int64)(unsafe.Add(a, uint32(bR)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(bR)+4)) = o + 16
	*(*int32)(unsafe.Add(a, uint32(bR))) = 0
	rZ = 4684586388128006144
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[247]))) = rZ
	r0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248]))) = r0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249]))) = r0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[250]))) = rZ
	S = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[250])))
	r1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249])))
	r2 = r1 + -1
	if 3 < uint64(r2) {
		goto D
	}
	switch base.I32_wrap_i64(r2) {
	default:
	case 1, 2:
		goto D
	case 3:
		goto ir
	}
	r3 = base.I64_reinterpret_f64(S)
	if 18444492273895866367 < uint64(r3) {
		goto is
	}
	r4 = r3
it:
	cI = r4
ba:
	Fs = 0
	Ft = *(*int32)(unsafe.Add(a, _consts[81]))
	jo = Ft + o
	*(*int32)(unsafe.Add(a, uint32(jo))) = 1
	if cI == 0 {
		goto iu
	}
	r6 = cI
iv:
	*(*int64)(unsafe.Add(a, uint32(jo+Fs)+16)) = r6
	MX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[251]))) = MX
	MY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[252]))) = MY
	Fn3768(m, o, 1, b+5080)
	a = m.M
	MZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[253]))) = MZ
	M0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[254]))) = M0
	Fn3768(m, o, 2, b+5064)
	a = m.M
	M1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[255]))) = M1
	M2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[256]))) = M2
	Fn3768(m, o, 3, b+5048)
	a = m.M
	cJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[257]))) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258]))) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259]))) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260]))) = cJ
	T = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	r7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	r8 = r7 + -1
	if 3 < uint64(r8) {
		goto E
	}
	switch base.I32_wrap_i64(r8) {
	default:
	case 1, 2:
		goto E
	case 3:
		goto iw
	}
	r9 = base.I64_reinterpret_f64(T)
	if 18444492273895866367 < uint64(r9) {
		goto ix
	}
	sa = r9
iy:
	cK = sa
bb:
	Fw = *(*int32)(unsafe.Add(a, _consts[81]))
	js = Fw + o
	*(*int32)(unsafe.Add(a, uint32(js))) = 5
	if cK == 0 {
		goto iz
	}
	sc = cK
iA:
	*(*int64)(unsafe.Add(a, uint32(js+32)+16)) = sc
	sd = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261]))) = sd
	se = 4684585563494285312
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262]))) = se
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = se
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = sd
	U = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	sf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	sg = sf + -1
	if 3 < uint64(sg) {
		goto F
	}
	switch base.I32_wrap_i64(sg) {
	default:
	case 1, 2:
		goto F
	case 3:
		goto iB
	}
	sh = base.I64_reinterpret_f64(U)
	if 18444492273895866367 < uint64(sh) {
		goto iC
	}
	si = sh
iD:
	cL = si
bc:
	Fz = *(*int32)(unsafe.Add(a, _consts[81]))
	jw = Fz + o
	*(*int32)(unsafe.Add(a, uint32(jw))) = 6
	if cL == 0 {
		goto iE
	}
	sk = cL
iF:
	*(*int64)(unsafe.Add(a, uint32(jw+40)+16)) = sk
	*(*int32)(unsafe.Add(a, uint32(bR))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[263]))) = base.F64_convert_i32_u(o)
	sl = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[264]))) = sl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[265]))) = sl
	M3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[266]))) = M3
	M4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[267]))) = M4
	M5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268]))) = M5
	M6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269]))) = M6
	M7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[263])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[270]))) = M7
	Fn1776(m, b+11408, b+5000, b+4984, b+4968)
	a = m.M
	FA = m.ExcPending
	if FA != 0 {
		goto a
	}
	M8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = M8
	M9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = M9
iG:
	Na = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = Na
	Nb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = Nb
iH:
	Nc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[271]))) = Nc
	Nd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[272]))) = Nd
	Ne = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[273]))) = Ne
	Nf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274]))) = Nf
	Ng = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275]))) = Ng
	Nh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[276]))) = Nh
	Fn2464(m, b+11408, b+4952, b+4936, b+4920)
	a = m.M
	FB = m.ExcPending
	if FB != 0 {
		goto a
	}
	Ni = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = Ni
	Nj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = Nj
	goto b
h3:
	if cF == 0 {
		goto aV
	}
	Md = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[277]))) = Md
	Me = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[278]))) = Me
	EJ = Fn3680(m, b+5592)
	a = m.M
	if EJ == 0 {
		goto aV
	}
	goto aU
in:
	rf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = rf
	rg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = rg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[279]))) = rg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280]))) = rf
	Fn3806(m, b+11408, b+5528, 86128, 1675376)
	a = m.M
	E5 = m.ExcPending
	if E5 != 0 {
		goto a
	}
	rh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = rh
	ri = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = ri
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = ri
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = rh
	MD = *(*int64)(unsafe.Add(a, _consts[153]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281]))) = MD
	ME = *(*int64)(unsafe.Add(a, _consts[155]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[282]))) = ME
	Fn3806(m, b+11408, b+5512, 84560, 1675448)
	a = m.M
	E6 = m.ExcPending
	if E6 != 0 {
		goto a
	}
	fu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = fv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = fv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = fu
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = d
	MF = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3120)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = MF
	YF = *(*float64)(unsafe.Add(a, uint32(c)+3112))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = YF
	rj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[283]))) = rj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[284]))) = rj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[285]))) = fv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286]))) = fu
	rk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286])))
	rl = rk + -1
	if 3 < uint64(rl) {
		goto bd
	}
	switch base.I32_wrap_i64(rl) {
	default:
	case 1, 2:
		goto bd
	case 3:
		goto iI
	}
	rm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[285])))
	if 18444492273895866367 < uint64(rm) {
		goto iJ
	}
	rn = rm
iK:
	fw = rn
be:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287]))) = fw
	rp = 4684586388128006144
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[288]))) = rp
	rq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[289]))) = rq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[290]))) = rp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[291]))) = rq
	rr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[291])))
	rs = rr + -1
	if 3 < uint64(rs) {
		goto bf
	}
	switch base.I32_wrap_i64(rs) {
	default:
	case 1, 2:
		goto bf
	case 3:
		goto iL
	}
	rt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[290])))
	if 18444492273895866367 < uint64(rt) {
		goto iM
	}
	ru = rt
iN:
	fx = ru
bg:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[292]))) = fx
	MG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[293]))) = MG
	MH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[294]))) = MH
	rw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[294])))
	rx = rw + -1
	if 3 < uint64(rx) {
		goto bh
	}
	switch base.I32_wrap_i64(rx) {
	default:
	case 1, 2:
		goto bh
	case 3:
		goto iO
	}
	ry = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[293])))
	if 18444492273895866367 < uint64(ry) {
		goto iP
	}
	rz = ry
iQ:
	fy = rz
bi:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[295]))) = fy
	MI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[296]))) = MI
	MJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[297]))) = MJ
	rB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[297])))
	rC = rB + -1
	if 3 < uint64(rC) {
		goto bj
	}
	switch base.I32_wrap_i64(rC) {
	default:
	case 1, 2:
		goto bj
	case 3:
		goto iR
	}
	rD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[296])))
	if 18444492273895866367 < uint64(rD) {
		goto iS
	}
	rE = rD
iT:
	fz = rE
bk:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[298]))) = fz
	MK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[299]))) = MK
	ML = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[300]))) = ML
	rG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[300])))
	rH = rG + -1
	if 3 < uint64(rH) {
		goto bl
	}
	switch base.I32_wrap_i64(rH) {
	default:
	case 1, 2:
		goto bl
	case 3:
		goto iU
	}
	rI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[299])))
	if 18444492273895866367 < uint64(rI) {
		goto iV
	}
	rJ = rI
iW:
	fA = rJ
bm:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[301]))) = fA
	cH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[302]))) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[303]))) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[304]))) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[305]))) = cH
	rL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[305])))
	rM = rL + -1
	if 3 < uint64(rM) {
		goto bn
	}
	switch base.I32_wrap_i64(rM) {
	default:
	case 1, 2:
		goto bn
	case 3:
		goto iX
	}
	rN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[304])))
	if 18444492273895866367 < uint64(rN) {
		goto iY
	}
	rO = rN
iZ:
	fB = rO
bo:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[306]))) = fB
	rQ = 4684585563494285312
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[307]))) = rQ
	rR = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[308]))) = rR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[309]))) = rQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[310]))) = rR
	rS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[310])))
	rT = rS + -1
	if 3 < uint64(rT) {
		goto bp
	}
	switch base.I32_wrap_i64(rT) {
	default:
	case 1, 2:
		goto bp
	case 3:
		goto i0
	}
	rU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[309])))
	if 18444492273895866367 < uint64(rU) {
		goto i1
	}
	rV = rU
i2:
	fC = rV
bq:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[311]))) = fC
	MM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[312]))) = MM
	MN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[313]))) = MN
	MO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[314]))) = MO
	MP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[315]))) = MP
	MQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[283])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[316]))) = MQ
	MR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[284])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[317]))) = MR
	Fn2513(m, b+11408, b+5384, b+5368, b+5352, 7, b+8080)
	a = m.M
	Fl = m.ExcPending
	if Fl != 0 {
		goto a
	}
	MS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = MS
	MT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = MT
	goto iH
a8:
	qx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = qx
	qy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = qy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[318]))) = qy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319]))) = qx
	Fn3806(m, b+11408, b+5304, 86128, 1193048)
	a = m.M
	EO = m.ExcPending
	if EO != 0 {
		goto a
	}
	qz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = qz
	qA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = qA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = qA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = qz
	Mm = *(*int64)(unsafe.Add(a, _consts[153]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320]))) = Mm
	Mn = *(*int64)(unsafe.Add(a, _consts[155]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[321]))) = Mn
	Fn3806(m, b+11408, b+5288, 84560, 1193120)
	a = m.M
	EP = m.ExcPending
	if EP != 0 {
		goto a
	}
	fl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = fm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = fl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = fm
	Mo = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3120)))
	Yx = *(*float64)(unsafe.Add(a, uint32(c)+3112))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = Yx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = Mo
	qB = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[322]))) = qB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[323]))) = qB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[324]))) = fm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[325]))) = fl
	qC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[325])))
	qD = qC + -1
	if 3 < uint64(qD) {
		goto br
	}
	switch base.I32_wrap_i64(qD) {
	default:
	case 1, 2:
		goto br
	case 3:
		goto i3
	}
	qE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[324])))
	if 18444492273895866367 < uint64(qE) {
		goto i4
	}
	qF = qE
i5:
	fn = qF
bs:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[326]))) = fn
	qH = 4684586388128006144
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[327]))) = qH
	qI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[328]))) = qI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329]))) = qH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330]))) = qI
	qJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	qK = qJ + -1
	if 3 < uint64(qK) {
		goto bt
	}
	switch base.I32_wrap_i64(qK) {
	default:
	case 1, 2:
		goto bt
	case 3:
		goto i6
	}
	qL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	if 18444492273895866367 < uint64(qL) {
		goto i7
	}
	qM = qL
i8:
	fo = qM
bu:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[331]))) = fo
	Mp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[332]))) = Mp
	Mq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[333]))) = Mq
	qO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[333])))
	qP = qO + -1
	if 3 < uint64(qP) {
		goto bv
	}
	switch base.I32_wrap_i64(qP) {
	default:
	case 1, 2:
		goto bv
	case 3:
		goto i9
	}
	qQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[332])))
	if 18444492273895866367 < uint64(qQ) {
		goto ja
	}
	qR = qQ
jb:
	fp = qR
bw:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[334]))) = fp
	Mr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[335]))) = Mr
	Ms = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[336]))) = Ms
	qT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[336])))
	qU = qT + -1
	if 3 < uint64(qU) {
		goto bx
	}
	switch base.I32_wrap_i64(qU) {
	default:
	case 1, 2:
		goto bx
	case 3:
		goto jc
	}
	qV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[335])))
	if 18444492273895866367 < uint64(qV) {
		goto jd
	}
	qW = qV
je:
	fq = qW
by:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[337]))) = fq
	Mt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[338]))) = Mt
	Mu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[339]))) = Mu
	qY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[339])))
	qZ = qY + -1
	if 3 < uint64(qZ) {
		goto bz
	}
	switch base.I32_wrap_i64(qZ) {
	default:
	case 1, 2:
		goto bz
	case 3:
		goto jf
	}
	q0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[338])))
	if 18444492273895866367 < uint64(q0) {
		goto jg
	}
	q1 = q0
jh:
	fr = q1
bA:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[340]))) = fr
	cG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[341]))) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[342]))) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[343]))) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[344]))) = cG
	q3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[344])))
	q4 = q3 + -1
	if 3 < uint64(q4) {
		goto bB
	}
	switch base.I32_wrap_i64(q4) {
	default:
	case 1, 2:
		goto bB
	case 3:
		goto ji
	}
	q5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[343])))
	if 18444492273895866367 < uint64(q5) {
		goto jj
	}
	q6 = q5
jk:
	fs = q6
bC:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = fs
	q8 = 4684585563494285312
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = q8
	q9 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[347]))) = q9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[348]))) = q8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349]))) = q9
	ra = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	rb = ra + -1
	if 3 < uint64(rb) {
		goto bD
	}
	switch base.I32_wrap_i64(rb) {
	default:
	case 1, 2:
		goto bD
	case 3:
		goto jl
	}
	rc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[348])))
	if 18444492273895866367 < uint64(rc) {
		goto jm
	}
	rd = rc
jn:
	ft = rd
bE:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[350]))) = ft
	Mv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351]))) = Mv
	Mw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[352]))) = Mw
	Mx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[353]))) = Mx
	My = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[354]))) = My
	Mz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[322])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[355]))) = Mz
	MA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[323])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[356]))) = MA
	Fn2513(m, b+11408, b+5160, b+5144, b+5128, 7, b+8264)
	a = m.M
	E4 = m.ExcPending
	if E4 != 0 {
		goto a
	}
	MB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = MB
	MC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = MC
	goto iG
io:
	if qw == 0 {
		goto a9
	}
	Mk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[239])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[357]))) = Mk
	Ml = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[240])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[358]))) = Ml
	EN = Fn3680(m, b+5320)
	a = m.M
	if EN == 0 {
		goto a9
	}
	goto a8
bF:
	fn = qC<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(BN)) | -2251799813685248
	goto bs
br:
	Yy = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[324])))
	BN = Yy
	goto bF
i3:
	aw = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[324])))
	if base.F64_ge(aw, float64(0)) == 0 {
		goto jo
	}
	if base.F64_lt(aw, float64(4.294967296e+09)) != 0 {
		BN = aw
		goto bF
	}
jo:
	if base.F64_ge(aw, float64(2.251799813685248e+15)) == 0 {
		goto bG
	}
	if base.F64_lt(aw, float64(2.251804108652544e+15)) == 0 {
		goto bG
	}
	iE = base.I32_trunc_sat_f64_u(base.F64_add(aw, float64(-2.251799813685248e+15)))
jp:
	fn = base.I64_extend_i32_u(iE) | -2212217395085312
	goto bs
i4:
	qF = 9221120237041090560
	goto i5
bG:
	EQ = 0
	iC = Fn3674(m, EQ, 4)
	a = m.M
	ER = *(*int32)(unsafe.Add(a, _consts[81]))
	dc = iC + ER
	qG = base.I64_trunc_sat_f64_u(base.F64_abs(aw))
	*(*int64)(unsafe.Add(a, uint32(dc)+8)) = qG
	*(*int32)(unsafe.Add(a, uint32(dc))) = base.F64_lt(aw, float64(0))
	if uint64(qG) < 4294967296 {
		goto jq
	}
	iD = 2
jr:
	*(*int32)(unsafe.Add(a, uint32(dc)+4)) = iD
	iE = iC
	goto jp
jq:
	iD = 1
	goto jr
bH:
	fo = qJ<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(BO)) | -2251799813685248
	goto bu
bt:
	Yz = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	BO = Yz
	goto bH
i6:
	ax = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	if base.F64_ge(ax, float64(0)) == 0 {
		goto js
	}
	if base.F64_lt(ax, float64(4.294967296e+09)) != 0 {
		BO = ax
		goto bH
	}
js:
	if base.F64_ge(ax, float64(2.251799813685248e+15)) == 0 {
		goto bI
	}
	if base.F64_lt(ax, float64(2.251804108652544e+15)) == 0 {
		goto bI
	}
	iH = base.I32_trunc_sat_f64_u(base.F64_add(ax, float64(-2.251799813685248e+15)))
jt:
	fo = base.I64_extend_i32_u(iH) | -2212217395085312
	goto bu
i7:
	qM = 9221120237041090560
	goto i8
bI:
	ES = 0
	iF = Fn3674(m, ES, 4)
	a = m.M
	ET = *(*int32)(unsafe.Add(a, _consts[81]))
	dd = iF + ET
	qN = base.I64_trunc_sat_f64_u(base.F64_abs(ax))
	*(*int64)(unsafe.Add(a, uint32(dd)+8)) = qN
	*(*int32)(unsafe.Add(a, uint32(dd))) = base.F64_lt(ax, float64(0))
	if uint64(qN) < 4294967296 {
		goto ju
	}
	iG = 2
jv:
	*(*int32)(unsafe.Add(a, uint32(dd)+4)) = iG
	iH = iF
	goto jt
ju:
	iG = 1
	goto jv
bJ:
	fp = qO<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(BP)) | -2251799813685248
	goto bw
bv:
	YA = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[332])))
	BP = YA
	goto bJ
i9:
	ay = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[332])))
	if base.F64_ge(ay, float64(0)) == 0 {
		goto jw
	}
	if base.F64_lt(ay, float64(4.294967296e+09)) != 0 {
		BP = ay
		goto bJ
	}
jw:
	if base.F64_ge(ay, float64(2.251799813685248e+15)) == 0 {
		goto bK
	}
	if base.F64_lt(ay, float64(2.251804108652544e+15)) == 0 {
		goto bK
	}
	iK = base.I32_trunc_sat_f64_u(base.F64_add(ay, float64(-2.251799813685248e+15)))
jx:
	fp = base.I64_extend_i32_u(iK) | -2212217395085312
	goto bw
ja:
	qR = 9221120237041090560
	goto jb
bK:
	EU = 0
	iI = Fn3674(m, EU, 4)
	a = m.M
	EV = *(*int32)(unsafe.Add(a, _consts[81]))
	de = iI + EV
	qS = base.I64_trunc_sat_f64_u(base.F64_abs(ay))
	*(*int64)(unsafe.Add(a, uint32(de)+8)) = qS
	*(*int32)(unsafe.Add(a, uint32(de))) = base.F64_lt(ay, float64(0))
	if uint64(qS) < 4294967296 {
		goto jy
	}
	iJ = 2
jz:
	*(*int32)(unsafe.Add(a, uint32(de)+4)) = iJ
	iK = iI
	goto jx
jy:
	iJ = 1
	goto jz
bL:
	fq = qT<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(BQ)) | -2251799813685248
	goto by
bx:
	YB = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[335])))
	BQ = YB
	goto bL
jc:
	az = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[335])))
	if base.F64_ge(az, float64(0)) == 0 {
		goto jA
	}
	if base.F64_lt(az, float64(4.294967296e+09)) != 0 {
		BQ = az
		goto bL
	}
jA:
	if base.F64_ge(az, float64(2.251799813685248e+15)) == 0 {
		goto bM
	}
	if base.F64_lt(az, float64(2.251804108652544e+15)) == 0 {
		goto bM
	}
	iN = base.I32_trunc_sat_f64_u(base.F64_add(az, float64(-2.251799813685248e+15)))
jB:
	fq = base.I64_extend_i32_u(iN) | -2212217395085312
	goto by
jd:
	qW = 9221120237041090560
	goto je
bM:
	EW = 0
	iL = Fn3674(m, EW, 4)
	a = m.M
	EX = *(*int32)(unsafe.Add(a, _consts[81]))
	df = iL + EX
	qX = base.I64_trunc_sat_f64_u(base.F64_abs(az))
	*(*int64)(unsafe.Add(a, uint32(df)+8)) = qX
	*(*int32)(unsafe.Add(a, uint32(df))) = base.F64_lt(az, float64(0))
	if uint64(qX) < 4294967296 {
		goto jC
	}
	iM = 2
jD:
	*(*int32)(unsafe.Add(a, uint32(df)+4)) = iM
	iN = iL
	goto jB
jC:
	iM = 1
	goto jD
bN:
	fr = qY<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(BR)) | -2251799813685248
	goto bA
bz:
	YC = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[338])))
	BR = YC
	goto bN
jf:
	aA = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[338])))
	if base.F64_ge(aA, float64(0)) == 0 {
		goto jE
	}
	if base.F64_lt(aA, float64(4.294967296e+09)) != 0 {
		BR = aA
		goto bN
	}
jE:
	if base.F64_ge(aA, float64(2.251799813685248e+15)) == 0 {
		goto bO
	}
	if base.F64_lt(aA, float64(2.251804108652544e+15)) == 0 {
		goto bO
	}
	iQ = base.I32_trunc_sat_f64_u(base.F64_add(aA, float64(-2.251799813685248e+15)))
jF:
	fr = base.I64_extend_i32_u(iQ) | -2212217395085312
	goto bA
jg:
	q1 = 9221120237041090560
	goto jh
bO:
	EY = 0
	iO = Fn3674(m, EY, 4)
	a = m.M
	EZ = *(*int32)(unsafe.Add(a, _consts[81]))
	dg = iO + EZ
	q2 = base.I64_trunc_sat_f64_u(base.F64_abs(aA))
	*(*int64)(unsafe.Add(a, uint32(dg)+8)) = q2
	*(*int32)(unsafe.Add(a, uint32(dg))) = base.F64_lt(aA, float64(0))
	if uint64(q2) < 4294967296 {
		goto jG
	}
	iP = 2
jH:
	*(*int32)(unsafe.Add(a, uint32(dg)+4)) = iP
	iQ = iO
	goto jF
jG:
	iP = 1
	goto jH
bP:
	fs = q3<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(BS)) | -2251799813685248
	goto bC
bB:
	YD = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[343])))
	BS = YD
	goto bP
ji:
	aB = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[343])))
	if base.F64_ge(aB, float64(0)) == 0 {
		goto jI
	}
	if base.F64_lt(aB, float64(4.294967296e+09)) != 0 {
		BS = aB
		goto bP
	}
jI:
	if base.F64_ge(aB, float64(2.251799813685248e+15)) == 0 {
		goto bQ
	}
	if base.F64_lt(aB, float64(2.251804108652544e+15)) == 0 {
		goto bQ
	}
	iT = base.I32_trunc_sat_f64_u(base.F64_add(aB, float64(-2.251799813685248e+15)))
jJ:
	fs = base.I64_extend_i32_u(iT) | -2212217395085312
	goto bC
jj:
	q6 = 9221120237041090560
	goto jk
bQ:
	E0 = 0
	iR = Fn3674(m, E0, 4)
	a = m.M
	E1 = *(*int32)(unsafe.Add(a, _consts[81]))
	dh = iR + E1
	q7 = base.I64_trunc_sat_f64_u(base.F64_abs(aB))
	*(*int64)(unsafe.Add(a, uint32(dh)+8)) = q7
	*(*int32)(unsafe.Add(a, uint32(dh))) = base.F64_lt(aB, float64(0))
	if uint64(q7) < 4294967296 {
		goto jK
	}
	iS = 2
jL:
	*(*int32)(unsafe.Add(a, uint32(dh)+4)) = iS
	iT = iR
	goto jJ
jK:
	iS = 1
	goto jL
bR:
	ft = ra<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(BT)) | -2251799813685248
	goto bE
bD:
	YE = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[348])))
	BT = YE
	goto bR
jl:
	aC = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[348])))
	if base.F64_ge(aC, float64(0)) == 0 {
		goto jM
	}
	if base.F64_lt(aC, float64(4.294967296e+09)) != 0 {
		BT = aC
		goto bR
	}
jM:
	if base.F64_ge(aC, float64(2.251799813685248e+15)) == 0 {
		goto bS
	}
	if base.F64_lt(aC, float64(2.251804108652544e+15)) == 0 {
		goto bS
	}
	iW = base.I32_trunc_sat_f64_u(base.F64_add(aC, float64(-2.251799813685248e+15)))
jN:
	ft = base.I64_extend_i32_u(iW) | -2212217395085312
	goto bE
jm:
	rd = 9221120237041090560
	goto jn
bS:
	E2 = 0
	iU = Fn3674(m, E2, 4)
	a = m.M
	E3 = *(*int32)(unsafe.Add(a, _consts[81]))
	di = iU + E3
	re = base.I64_trunc_sat_f64_u(base.F64_abs(aC))
	*(*int64)(unsafe.Add(a, uint32(di)+8)) = re
	*(*int32)(unsafe.Add(a, uint32(di))) = base.F64_lt(aC, float64(0))
	if uint64(re) < 4294967296 {
		goto jO
	}
	iV = 2
jP:
	*(*int32)(unsafe.Add(a, uint32(di)+4)) = iV
	iW = iU
	goto jN
jO:
	iV = 1
	goto jP
bT:
	fw = rk<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(BU)) | -2251799813685248
	goto be
bd:
	YG = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[285])))
	BU = YG
	goto bT
iI:
	aD = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[285])))
	if base.F64_ge(aD, float64(0)) == 0 {
		goto jQ
	}
	if base.F64_lt(aD, float64(4.294967296e+09)) != 0 {
		BU = aD
		goto bT
	}
jQ:
	if base.F64_ge(aD, float64(2.251799813685248e+15)) == 0 {
		goto bU
	}
	if base.F64_lt(aD, float64(2.251804108652544e+15)) == 0 {
		goto bU
	}
	iZ = base.I32_trunc_sat_f64_u(base.F64_add(aD, float64(-2.251799813685248e+15)))
jR:
	fw = base.I64_extend_i32_u(iZ) | -2212217395085312
	goto be
iJ:
	rn = 9221120237041090560
	goto iK
bU:
	E7 = 0
	iX = Fn3674(m, E7, 4)
	a = m.M
	E8 = *(*int32)(unsafe.Add(a, _consts[81]))
	dj = iX + E8
	ro = base.I64_trunc_sat_f64_u(base.F64_abs(aD))
	*(*int64)(unsafe.Add(a, uint32(dj)+8)) = ro
	*(*int32)(unsafe.Add(a, uint32(dj))) = base.F64_lt(aD, float64(0))
	if uint64(ro) < 4294967296 {
		goto jS
	}
	iY = 2
jT:
	*(*int32)(unsafe.Add(a, uint32(dj)+4)) = iY
	iZ = iX
	goto jR
jS:
	iY = 1
	goto jT
bV:
	fx = rr<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(BV)) | -2251799813685248
	goto bg
bf:
	YH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[290])))
	BV = YH
	goto bV
iL:
	aE = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[290])))
	if base.F64_ge(aE, float64(0)) == 0 {
		goto jU
	}
	if base.F64_lt(aE, float64(4.294967296e+09)) != 0 {
		BV = aE
		goto bV
	}
jU:
	if base.F64_ge(aE, float64(2.251799813685248e+15)) == 0 {
		goto bW
	}
	if base.F64_lt(aE, float64(2.251804108652544e+15)) == 0 {
		goto bW
	}
	i2 = base.I32_trunc_sat_f64_u(base.F64_add(aE, float64(-2.251799813685248e+15)))
jV:
	fx = base.I64_extend_i32_u(i2) | -2212217395085312
	goto bg
iM:
	ru = 9221120237041090560
	goto iN
bW:
	E9 = 0
	i0 = Fn3674(m, E9, 4)
	a = m.M
	Fa = *(*int32)(unsafe.Add(a, _consts[81]))
	dk = i0 + Fa
	rv = base.I64_trunc_sat_f64_u(base.F64_abs(aE))
	*(*int64)(unsafe.Add(a, uint32(dk)+8)) = rv
	*(*int32)(unsafe.Add(a, uint32(dk))) = base.F64_lt(aE, float64(0))
	if uint64(rv) < 4294967296 {
		goto jW
	}
	i1 = 2
jX:
	*(*int32)(unsafe.Add(a, uint32(dk)+4)) = i1
	i2 = i0
	goto jV
jW:
	i1 = 1
	goto jX
bX:
	fy = rw<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(BW)) | -2251799813685248
	goto bi
bh:
	YI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[293])))
	BW = YI
	goto bX
iO:
	aF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[293])))
	if base.F64_ge(aF, float64(0)) == 0 {
		goto jY
	}
	if base.F64_lt(aF, float64(4.294967296e+09)) != 0 {
		BW = aF
		goto bX
	}
jY:
	if base.F64_ge(aF, float64(2.251799813685248e+15)) == 0 {
		goto bY
	}
	if base.F64_lt(aF, float64(2.251804108652544e+15)) == 0 {
		goto bY
	}
	i5 = base.I32_trunc_sat_f64_u(base.F64_add(aF, float64(-2.251799813685248e+15)))
jZ:
	fy = base.I64_extend_i32_u(i5) | -2212217395085312
	goto bi
iP:
	rz = 9221120237041090560
	goto iQ
bY:
	Fb = 0
	i3 = Fn3674(m, Fb, 4)
	a = m.M
	Fc = *(*int32)(unsafe.Add(a, _consts[81]))
	dl = i3 + Fc
	rA = base.I64_trunc_sat_f64_u(base.F64_abs(aF))
	*(*int64)(unsafe.Add(a, uint32(dl)+8)) = rA
	*(*int32)(unsafe.Add(a, uint32(dl))) = base.F64_lt(aF, float64(0))
	if uint64(rA) < 4294967296 {
		goto j0
	}
	i4 = 2
j1:
	*(*int32)(unsafe.Add(a, uint32(dl)+4)) = i4
	i5 = i3
	goto jZ
j0:
	i4 = 1
	goto j1
bZ:
	fz = rB<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(BX)) | -2251799813685248
	goto bk
bj:
	YJ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[296])))
	BX = YJ
	goto bZ
iR:
	aG = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[296])))
	if base.F64_ge(aG, float64(0)) == 0 {
		goto j2
	}
	if base.F64_lt(aG, float64(4.294967296e+09)) != 0 {
		BX = aG
		goto bZ
	}
j2:
	if base.F64_ge(aG, float64(2.251799813685248e+15)) == 0 {
		goto b0
	}
	if base.F64_lt(aG, float64(2.251804108652544e+15)) == 0 {
		goto b0
	}
	i8 = base.I32_trunc_sat_f64_u(base.F64_add(aG, float64(-2.251799813685248e+15)))
j3:
	fz = base.I64_extend_i32_u(i8) | -2212217395085312
	goto bk
iS:
	rE = 9221120237041090560
	goto iT
b0:
	Fd = 0
	i6 = Fn3674(m, Fd, 4)
	a = m.M
	Fe = *(*int32)(unsafe.Add(a, _consts[81]))
	dm = i6 + Fe
	rF = base.I64_trunc_sat_f64_u(base.F64_abs(aG))
	*(*int64)(unsafe.Add(a, uint32(dm)+8)) = rF
	*(*int32)(unsafe.Add(a, uint32(dm))) = base.F64_lt(aG, float64(0))
	if uint64(rF) < 4294967296 {
		goto j4
	}
	i7 = 2
j5:
	*(*int32)(unsafe.Add(a, uint32(dm)+4)) = i7
	i8 = i6
	goto j3
j4:
	i7 = 1
	goto j5
b1:
	fA = rG<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(BY)) | -2251799813685248
	goto bm
bl:
	YK = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[299])))
	BY = YK
	goto b1
iU:
	aH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[299])))
	if base.F64_ge(aH, float64(0)) == 0 {
		goto j6
	}
	if base.F64_lt(aH, float64(4.294967296e+09)) != 0 {
		BY = aH
		goto b1
	}
j6:
	if base.F64_ge(aH, float64(2.251799813685248e+15)) == 0 {
		goto b2
	}
	if base.F64_lt(aH, float64(2.251804108652544e+15)) == 0 {
		goto b2
	}
	jb = base.I32_trunc_sat_f64_u(base.F64_add(aH, float64(-2.251799813685248e+15)))
j7:
	fA = base.I64_extend_i32_u(jb) | -2212217395085312
	goto bm
iV:
	rJ = 9221120237041090560
	goto iW
b2:
	Ff = 0
	i9 = Fn3674(m, Ff, 4)
	a = m.M
	Fg = *(*int32)(unsafe.Add(a, _consts[81]))
	dn = i9 + Fg
	rK = base.I64_trunc_sat_f64_u(base.F64_abs(aH))
	*(*int64)(unsafe.Add(a, uint32(dn)+8)) = rK
	*(*int32)(unsafe.Add(a, uint32(dn))) = base.F64_lt(aH, float64(0))
	if uint64(rK) < 4294967296 {
		goto j8
	}
	ja = 2
j9:
	*(*int32)(unsafe.Add(a, uint32(dn)+4)) = ja
	jb = i9
	goto j7
j8:
	ja = 1
	goto j9
b3:
	fB = rL<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(BZ)) | -2251799813685248
	goto bo
bn:
	YL = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[304])))
	BZ = YL
	goto b3
iX:
	aI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[304])))
	if base.F64_ge(aI, float64(0)) == 0 {
		goto ka
	}
	if base.F64_lt(aI, float64(4.294967296e+09)) != 0 {
		BZ = aI
		goto b3
	}
ka:
	if base.F64_ge(aI, float64(2.251799813685248e+15)) == 0 {
		goto b4
	}
	if base.F64_lt(aI, float64(2.251804108652544e+15)) == 0 {
		goto b4
	}
	je = base.I32_trunc_sat_f64_u(base.F64_add(aI, float64(-2.251799813685248e+15)))
kb:
	fB = base.I64_extend_i32_u(je) | -2212217395085312
	goto bo
iY:
	rO = 9221120237041090560
	goto iZ
b4:
	Fh = 0
	jc = Fn3674(m, Fh, 4)
	a = m.M
	Fi = *(*int32)(unsafe.Add(a, _consts[81]))
	do = jc + Fi
	rP = base.I64_trunc_sat_f64_u(base.F64_abs(aI))
	*(*int64)(unsafe.Add(a, uint32(do)+8)) = rP
	*(*int32)(unsafe.Add(a, uint32(do))) = base.F64_lt(aI, float64(0))
	if uint64(rP) < 4294967296 {
		goto kc
	}
	jd = 2
kd:
	*(*int32)(unsafe.Add(a, uint32(do)+4)) = jd
	je = jc
	goto kb
kc:
	jd = 1
	goto kd
b5:
	fC = rS<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(B0)) | -2251799813685248
	goto bq
bp:
	YM = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[309])))
	B0 = YM
	goto b5
i0:
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[309])))
	if base.F64_ge(aJ, float64(0)) == 0 {
		goto ke
	}
	if base.F64_lt(aJ, float64(4.294967296e+09)) != 0 {
		B0 = aJ
		goto b5
	}
ke:
	if base.F64_ge(aJ, float64(2.251799813685248e+15)) == 0 {
		goto b6
	}
	if base.F64_lt(aJ, float64(2.251804108652544e+15)) == 0 {
		goto b6
	}
	jh = base.I32_trunc_sat_f64_u(base.F64_add(aJ, float64(-2.251799813685248e+15)))
kf:
	fC = base.I64_extend_i32_u(jh) | -2212217395085312
	goto bq
i1:
	rV = 9221120237041090560
	goto i2
b6:
	Fj = 0
	jf = Fn3674(m, Fj, 4)
	a = m.M
	Fk = *(*int32)(unsafe.Add(a, _consts[81]))
	dp = jf + Fk
	rW = base.I64_trunc_sat_f64_u(base.F64_abs(aJ))
	*(*int64)(unsafe.Add(a, uint32(dp)+8)) = rW
	*(*int32)(unsafe.Add(a, uint32(dp))) = base.F64_lt(aJ, float64(0))
	if uint64(rW) < 4294967296 {
		goto kg
	}
	jg = 2
kh:
	*(*int32)(unsafe.Add(a, uint32(dp)+4)) = jg
	jh = jf
	goto kf
kg:
	jg = 1
	goto kh
ip:
	Fp = Fn3696(m, jk, jj)
	a = m.M
	o = Fp
	goto iq
D:
	cI = r1<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(S)) | -2251799813685248
	goto ba
ir:
	if base.F64_ge(S, float64(0)) == 0 {
		goto ki
	}
	if base.F64_lt(S, float64(4.294967296e+09)) != 0 {
		goto D
	}
ki:
	if base.F64_ge(S, float64(2.251799813685248e+15)) == 0 {
		goto b7
	}
	if base.F64_lt(S, float64(2.251804108652544e+15)) == 0 {
		goto b7
	}
	jn = base.I32_trunc_sat_f64_u(base.F64_add(S, float64(-2.251799813685248e+15)))
kj:
	cI = base.I64_extend_i32_u(jn) | -2212217395085312
	goto ba
is:
	r4 = 9221120237041090560
	goto it
b7:
	Fq = 0
	jl = Fn3674(m, Fq, 4)
	a = m.M
	Fr = *(*int32)(unsafe.Add(a, _consts[81]))
	dr = jl + Fr
	r5 = base.I64_trunc_sat_f64_u(base.F64_abs(S))
	*(*int64)(unsafe.Add(a, uint32(dr)+8)) = r5
	*(*int32)(unsafe.Add(a, uint32(dr))) = base.F64_lt(S, float64(0))
	if uint64(r5) < 4294967296 {
		goto kk
	}
	jm = 2
kl:
	*(*int32)(unsafe.Add(a, uint32(dr)+4)) = jm
	jn = jl
	goto kj
kk:
	jm = 1
	goto kl
iu:
	r6 = -2243003720663040
	goto iv
E:
	cK = r7<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(T)) | -2251799813685248
	goto bb
iw:
	if base.F64_ge(T, float64(0)) == 0 {
		goto km
	}
	if base.F64_lt(T, float64(4.294967296e+09)) != 0 {
		goto E
	}
km:
	if base.F64_ge(T, float64(2.251799813685248e+15)) == 0 {
		goto b8
	}
	if base.F64_lt(T, float64(2.251804108652544e+15)) == 0 {
		goto b8
	}
	jr = base.I32_trunc_sat_f64_u(base.F64_add(T, float64(-2.251799813685248e+15)))
kn:
	cK = base.I64_extend_i32_u(jr) | -2212217395085312
	goto bb
ix:
	sa = 9221120237041090560
	goto iy
b8:
	Fu = 0
	jp = Fn3674(m, Fu, 4)
	a = m.M
	Fv = *(*int32)(unsafe.Add(a, _consts[81]))
	ds = jp + Fv
	sb = base.I64_trunc_sat_f64_u(base.F64_abs(T))
	*(*int64)(unsafe.Add(a, uint32(ds)+8)) = sb
	*(*int32)(unsafe.Add(a, uint32(ds))) = base.F64_lt(T, float64(0))
	if uint64(sb) < 4294967296 {
		goto ko
	}
	jq = 2
kp:
	*(*int32)(unsafe.Add(a, uint32(ds)+4)) = jq
	jr = jp
	goto kn
ko:
	jq = 1
	goto kp
iz:
	sc = -2243003720663040
	goto iA
F:
	cL = sf<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(U)) | -2251799813685248
	goto bc
iB:
	if base.F64_ge(U, float64(0)) == 0 {
		goto kq
	}
	if base.F64_lt(U, float64(4.294967296e+09)) != 0 {
		goto F
	}
kq:
	if base.F64_ge(U, float64(2.251799813685248e+15)) == 0 {
		goto b9
	}
	if base.F64_lt(U, float64(2.251804108652544e+15)) == 0 {
		goto b9
	}
	jv = base.I32_trunc_sat_f64_u(base.F64_add(U, float64(-2.251799813685248e+15)))
kr:
	cL = base.I64_extend_i32_u(jv) | -2212217395085312
	goto bc
iC:
	si = 9221120237041090560
	goto iD
b9:
	Fx = 0
	jt = Fn3674(m, Fx, 4)
	a = m.M
	Fy = *(*int32)(unsafe.Add(a, _consts[81]))
	dt = jt + Fy
	sj = base.I64_trunc_sat_f64_u(base.F64_abs(U))
	*(*int64)(unsafe.Add(a, uint32(dt)+8)) = sj
	*(*int32)(unsafe.Add(a, uint32(dt))) = base.F64_lt(U, float64(0))
	if uint64(sj) < 4294967296 {
		goto ks
	}
	ju = 2
kt:
	*(*int32)(unsafe.Add(a, uint32(dt)+4)) = ju
	jv = jt
	goto kr
ks:
	ju = 1
	goto kt
iE:
	sk = -2243003720663040
	goto iF
ca:
	fF = sr<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(B1)) | -2251799813685248
	goto aX
aW:
	YP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[199])))
	B1 = YP
	goto ca
h4:
	aK = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[199])))
	if base.F64_ge(aK, float64(0)) == 0 {
		goto ku
	}
	if base.F64_lt(aK, float64(4.294967296e+09)) != 0 {
		B1 = aK
		goto ca
	}
ku:
	if base.F64_ge(aK, float64(2.251799813685248e+15)) == 0 {
		goto cb
	}
	if base.F64_lt(aK, float64(2.251804108652544e+15)) == 0 {
		goto cb
	}
	jz = base.I32_trunc_sat_f64_u(base.F64_add(aK, float64(-2.251799813685248e+15)))
kv:
	fF = base.I64_extend_i32_u(jz) | -2212217395085312
	goto aX
h5:
	su = 9221120237041090560
	goto h6
cb:
	FE = 0
	jx = Fn3674(m, FE, 4)
	a = m.M
	FF = *(*int32)(unsafe.Add(a, _consts[81]))
	du = jx + FF
	sv = base.I64_trunc_sat_f64_u(base.F64_abs(aK))
	*(*int64)(unsafe.Add(a, uint32(du)+8)) = sv
	*(*int32)(unsafe.Add(a, uint32(du))) = base.F64_lt(aK, float64(0))
	if uint64(sv) < 4294967296 {
		goto kw
	}
	jy = 2
kx:
	*(*int32)(unsafe.Add(a, uint32(du)+4)) = jy
	jz = jx
	goto kv
kw:
	jy = 1
	goto kx
cc:
	fG = sw<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(B2)) | -2251799813685248
	goto aZ
aY:
	YQ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[204])))
	B2 = YQ
	goto cc
h7:
	aL = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[204])))
	if base.F64_ge(aL, float64(0)) == 0 {
		goto ky
	}
	if base.F64_lt(aL, float64(4.294967296e+09)) != 0 {
		B2 = aL
		goto cc
	}
ky:
	if base.F64_ge(aL, float64(2.251799813685248e+15)) == 0 {
		goto cd
	}
	if base.F64_lt(aL, float64(2.251804108652544e+15)) == 0 {
		goto cd
	}
	jC = base.I32_trunc_sat_f64_u(base.F64_add(aL, float64(-2.251799813685248e+15)))
kz:
	fG = base.I64_extend_i32_u(jC) | -2212217395085312
	goto aZ
h8:
	sz = 9221120237041090560
	goto h9
cd:
	FG = 0
	jA = Fn3674(m, FG, 4)
	a = m.M
	FH = *(*int32)(unsafe.Add(a, _consts[81]))
	dv = jA + FH
	sA = base.I64_trunc_sat_f64_u(base.F64_abs(aL))
	*(*int64)(unsafe.Add(a, uint32(dv)+8)) = sA
	*(*int32)(unsafe.Add(a, uint32(dv))) = base.F64_lt(aL, float64(0))
	if uint64(sA) < 4294967296 {
		goto kA
	}
	jB = 2
kB:
	*(*int32)(unsafe.Add(a, uint32(dv)+4)) = jB
	jC = jA
	goto kz
kA:
	jB = 1
	goto kB
ce:
	fH = sB<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(B3)) | -2251799813685248
	goto a1
a0:
	YR = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[207])))
	B3 = YR
	goto ce
ia:
	aM = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[207])))
	if base.F64_ge(aM, float64(0)) == 0 {
		goto kC
	}
	if base.F64_lt(aM, float64(4.294967296e+09)) != 0 {
		B3 = aM
		goto ce
	}
kC:
	if base.F64_ge(aM, float64(2.251799813685248e+15)) == 0 {
		goto cf
	}
	if base.F64_lt(aM, float64(2.251804108652544e+15)) == 0 {
		goto cf
	}
	jF = base.I32_trunc_sat_f64_u(base.F64_add(aM, float64(-2.251799813685248e+15)))
kD:
	fH = base.I64_extend_i32_u(jF) | -2212217395085312
	goto a1
ib:
	sE = 9221120237041090560
	goto ic
cf:
	FI = 0
	jD = Fn3674(m, FI, 4)
	a = m.M
	FJ = *(*int32)(unsafe.Add(a, _consts[81]))
	dw = jD + FJ
	sF = base.I64_trunc_sat_f64_u(base.F64_abs(aM))
	*(*int64)(unsafe.Add(a, uint32(dw)+8)) = sF
	*(*int32)(unsafe.Add(a, uint32(dw))) = base.F64_lt(aM, float64(0))
	if uint64(sF) < 4294967296 {
		goto kE
	}
	jE = 2
kF:
	*(*int32)(unsafe.Add(a, uint32(dw)+4)) = jE
	jF = jD
	goto kD
kE:
	jE = 1
	goto kF
cg:
	fI = sG<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(B4)) | -2251799813685248
	goto a3
a2:
	YS = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[210])))
	B4 = YS
	goto cg
id:
	aN = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[210])))
	if base.F64_ge(aN, float64(0)) == 0 {
		goto kG
	}
	if base.F64_lt(aN, float64(4.294967296e+09)) != 0 {
		B4 = aN
		goto cg
	}
kG:
	if base.F64_ge(aN, float64(2.251799813685248e+15)) == 0 {
		goto ch
	}
	if base.F64_lt(aN, float64(2.251804108652544e+15)) == 0 {
		goto ch
	}
	jI = base.I32_trunc_sat_f64_u(base.F64_add(aN, float64(-2.251799813685248e+15)))
kH:
	fI = base.I64_extend_i32_u(jI) | -2212217395085312
	goto a3
ie:
	sJ = 9221120237041090560
	goto ig
ch:
	FK = 0
	jG = Fn3674(m, FK, 4)
	a = m.M
	FL = *(*int32)(unsafe.Add(a, _consts[81]))
	dx = jG + FL
	sK = base.I64_trunc_sat_f64_u(base.F64_abs(aN))
	*(*int64)(unsafe.Add(a, uint32(dx)+8)) = sK
	*(*int32)(unsafe.Add(a, uint32(dx))) = base.F64_lt(aN, float64(0))
	if uint64(sK) < 4294967296 {
		goto kI
	}
	jH = 2
kJ:
	*(*int32)(unsafe.Add(a, uint32(dx)+4)) = jH
	jI = jG
	goto kH
kI:
	jH = 1
	goto kJ
ci:
	fJ = sL<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(B5)) | -2251799813685248
	goto a5
a4:
	YT = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[215])))
	B5 = YT
	goto ci
ih:
	aO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[215])))
	if base.F64_ge(aO, float64(0)) == 0 {
		goto kK
	}
	if base.F64_lt(aO, float64(4.294967296e+09)) != 0 {
		B5 = aO
		goto ci
	}
kK:
	if base.F64_ge(aO, float64(2.251799813685248e+15)) == 0 {
		goto cj
	}
	if base.F64_lt(aO, float64(2.251804108652544e+15)) == 0 {
		goto cj
	}
	jL = base.I32_trunc_sat_f64_u(base.F64_add(aO, float64(-2.251799813685248e+15)))
kL:
	fJ = base.I64_extend_i32_u(jL) | -2212217395085312
	goto a5
ii:
	sO = 9221120237041090560
	goto ij
cj:
	FM = 0
	jJ = Fn3674(m, FM, 4)
	a = m.M
	FN = *(*int32)(unsafe.Add(a, _consts[81]))
	dy = jJ + FN
	sP = base.I64_trunc_sat_f64_u(base.F64_abs(aO))
	*(*int64)(unsafe.Add(a, uint32(dy)+8)) = sP
	*(*int32)(unsafe.Add(a, uint32(dy))) = base.F64_lt(aO, float64(0))
	if uint64(sP) < 4294967296 {
		goto kM
	}
	jK = 2
kN:
	*(*int32)(unsafe.Add(a, uint32(dy)+4)) = jK
	jL = jJ
	goto kL
kM:
	jK = 1
	goto kN
ck:
	fK = sS<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(B6)) | -2251799813685248
	goto a7
a6:
	YU = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[220])))
	B6 = YU
	goto ck
ik:
	aP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[220])))
	if base.F64_ge(aP, float64(0)) == 0 {
		goto kO
	}
	if base.F64_lt(aP, float64(4.294967296e+09)) != 0 {
		B6 = aP
		goto ck
	}
kO:
	if base.F64_ge(aP, float64(2.251799813685248e+15)) == 0 {
		goto cl
	}
	if base.F64_lt(aP, float64(2.251804108652544e+15)) == 0 {
		goto cl
	}
	jO = base.I32_trunc_sat_f64_u(base.F64_add(aP, float64(-2.251799813685248e+15)))
kP:
	fK = base.I64_extend_i32_u(jO) | -2212217395085312
	goto a7
il:
	sV = 9221120237041090560
	goto im
cl:
	FO = 0
	jM = Fn3674(m, FO, 4)
	a = m.M
	FP = *(*int32)(unsafe.Add(a, _consts[81]))
	dz = jM + FP
	sW = base.I64_trunc_sat_f64_u(base.F64_abs(aP))
	*(*int64)(unsafe.Add(a, uint32(dz)+8)) = sW
	*(*int32)(unsafe.Add(a, uint32(dz))) = base.F64_lt(aP, float64(0))
	if uint64(sW) < 4294967296 {
		goto kQ
	}
	jN = 2
kR:
	*(*int32)(unsafe.Add(a, uint32(dz)+4)) = jN
	jO = jM
	goto kP
kQ:
	jN = 1
	goto kR
au:
	ND = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[359]))) = ND
	NE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[360]))) = NE
	Fn3806(m, b+9280, b+6168, 88496, 1192112)
	a = m.M
	FS = m.ExcPending
	if FS != 0 {
		goto a
	}
	fL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = fL
	NF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = NF
	if 1 < uint64(fL+-1) {
		goto kS
	}
	B9 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	Ca = float64(0)
	if base.F64_gt(B9, Ca)|base.F64_lt(B9, Ca) == 1 {
		goto cm
	}
cn:
	OE = *(*int64)(unsafe.Add(a, _consts[155]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[361]))) = OE
	OF = *(*int64)(unsafe.Add(a, _consts[153]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[362]))) = OF
	Fn3806(m, b+9248, b+5736, 84560, 1192616)
	a = m.M
	Gr = m.ExcPending
	if Gr != 0 {
		goto a
	}
	tE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = tE
	tF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = tF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363]))) = tF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364]))) = tE
	Fn3806(m, b+9168, b+5720, 135360, 1192688)
	a = m.M
	Gs = m.ExcPending
	if Gs != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	OG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = OG
	OH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = OH
	kj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3120)))
	r = *(*float64)(unsafe.Add(a, uint32(c)+3112))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = r
	tG = base.I64_extend_i32_u(kj)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = tG
	tH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[365]))) = tH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[366]))) = tH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[367]))) = -536561674199128
	switch bS + -1 {
	case 0:
		goto kT
	default:
	case 3:
		goto kU
	}
kV:
	fW = cN<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
co:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[368]))) = fW
	Z = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	tL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	tM = tL + -1
	if 3 < uint64(tM) {
		goto G
	}
	switch base.I32_wrap_i64(tM) {
	default:
	case 1, 2:
		goto G
	case 3:
		goto kW
	}
	tN = base.I64_reinterpret_f64(Z)
	if 18444492273895866367 < uint64(tN) {
		goto kX
	}
	tO = tN
kY:
	fX = tO
cp:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[369]))) = fX
	switch kj + -1 {
	case 0:
		goto kZ
	default:
	case 3:
		goto k0
	}
k1:
	fY = tG<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(r)) | -2251799813685248
cq:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[370]))) = -536561674199112
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[371]))) = -2251799813685248
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[372]))) = fY
	OI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[373]))) = OI
	OJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[374]))) = OJ
	OK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[375]))) = OK
	OL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[376]))) = OL
	OM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[365])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[377]))) = OM
	ON = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[366])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[378]))) = ON
	Fn2513(m, b+11408, b+5704, b+5688, b+5672, 6, b+8352)
	a = m.M
	Gz = m.ExcPending
	if Gz != 0 {
		goto a
	}
	OO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = OO
	OP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = OP
	goto b
g5:
	if dA&255 == 0 {
		goto b
	}
	NB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[379]))) = NB
	NC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[380]))) = NC
	FR = Fn3680(m, b+6184)
	a = m.M
	if FR == 0 {
		goto b
	}
	goto au
cm:
	sY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = sY
	sZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = sZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[381]))) = sZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[382]))) = sY
	Fn3806(m, b+9184, b+6136, 145608, 1192184)
	a = m.M
	FU = m.ExcPending
	if FU != 0 {
		goto a
	}
	NI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = NI
	NJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = NJ
	NK = *(*int64)(unsafe.Add(a, _consts[153]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[383]))) = NK
	NL = *(*int64)(unsafe.Add(a, _consts[155]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[384]))) = NL
	Fn3806(m, b+9152, b+6120, 84560, 1192256)
	a = m.M
	FV = m.ExcPending
	if FV != 0 {
		goto a
	}
	NM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[385]))) = NM
	NN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[386]))) = NN
	Fn3806(m, b+9136, b+6104, 135360, 1192328)
	a = m.M
	FW = m.ExcPending
	if FW != 0 {
		goto a
	}
	FX = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	if FX != 6 {
		goto k2
	}
	NO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[387]))) = NO
	NP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[388]))) = NP
	Fn1927(m, b+8576, b+6008)
	a = m.M
	s0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[389])))
	if 1 < uint64(s0+-1) {
		goto k3
	}
	Cb = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[390])))
	Cc = float64(0)
	if base.F64_gt(Cb, Cc)|base.F64_lt(Cb, Cc) == 1 {
		goto cr
	}
cs:
	Oe = *(*int64)(unsafe.Add(a, _consts[155]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[391]))) = Oe
	Of = *(*int64)(unsafe.Add(a, _consts[153]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[392]))) = Of
	Fn3806(m, b+9088, b+5896, 84560, 1192544)
	a = m.M
	Gl = m.ExcPending
	if Gl != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = d
	Og = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = Og
	Oh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = Oh
	Oi = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3120)))
	YW = *(*float64)(unsafe.Add(a, uint32(c)+3112))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = YW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = Oi
	kf = int32(*(*uint8)(unsafe.Add(a, _consts[126])))
	kg = 72
	kh = int32(*(*uint16)(unsafe.Add(a, uint32(kf<<1)+uint32(_consts[243]))))
	dJ = kf * 12
	bT = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[244])))
	Gm = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[245])))
	if uint32(Gm) <= uint32(bT) {
		goto k4
	}
	*(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[244]))) = bT + kh
	Gn = *(*int32)(unsafe.Add(a, _consts[246]))
	*(*uint8)(unsafe.Add(a, uint32(Gn+int32(uint32(bT)>>4)))) = uint8(kg)
	bk = bT
k5:
	bl = bI + bk
	*(*int64)(unsafe.Add(a, uint32(bl)+16)) = -536561674199128
	*(*int64)(unsafe.Add(a, uint32(bl)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = bk + 16
	ki = 1
	*(*int32)(unsafe.Add(a, uint32(bl))) = ki
	Oj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[393]))) = Oj
	Ok = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[394]))) = Ok
	Fn3768(m, bk, ki, b+5880)
	a = m.M
	Ol = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[395]))) = Ol
	Om = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[396]))) = Om
	Fn3768(m, bk, 2, b+5864)
	a = m.M
	On = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[397]))) = On
	Oo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[398]))) = Oo
	Fn3768(m, bk, 3, b+5848)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(bl)+56)) = -536561674199112
	*(*int64)(unsafe.Add(a, uint32(bl)+48)) = -2251799813685248
	*(*int32)(unsafe.Add(a, uint32(bl))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[399]))) = base.F64_convert_i32_u(bk)
	tD = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[400]))) = tD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[401]))) = tD
	Op = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[402]))) = Op
	Oq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[403]))) = Oq
	Or = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[404]))) = Or
	Os = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[405]))) = Os
	Ot = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[399])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[406]))) = Ot
	Fn1776(m, b+11408, b+5832, b+5816, b+5800)
	a = m.M
	Gp = m.ExcPending
	if Gp != 0 {
		goto a
	}
	Ou = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = Ou
	Ov = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = Ov
k6:
	Ow = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = Ow
	Ox = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = Ox
k7:
	Oy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[407]))) = Oy
	Oz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[408]))) = Oz
	OA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[409]))) = OA
	OB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[410]))) = OB
	OC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[411]))) = OC
	OD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[412]))) = OD
	Fn2464(m, b+9264, b+5784, b+5768, b+5752)
	a = m.M
	Gq = m.ExcPending
	if Gq != 0 {
		goto a
	}
	goto b
kS:
	if fL == 0 {
		goto cn
	}
	NG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[413]))) = NG
	NH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[414]))) = NH
	FT = Fn3680(m, b+6152)
	a = m.M
	if FT == 0 {
		goto cn
	}
	goto cm
k2:
	tk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = tk
	tl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = tl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[415]))) = tl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[416]))) = tk
	Fn3806(m, b+9008, b+6088, 86128, 1675232)
	a = m.M
	Ga = m.ExcPending
	if Ga != 0 {
		goto a
	}
	N3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = N3
	N4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = N4
	N5 = *(*int64)(unsafe.Add(a, _consts[153]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[417]))) = N5
	N6 = *(*int64)(unsafe.Add(a, _consts[155]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[418]))) = N6
	Fn3806(m, b+8960, b+6072, 84560, 1675304)
	a = m.M
	Gb = m.ExcPending
	if Gb != 0 {
		goto a
	}
	fR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = fR
	N7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = N7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = d
	tm = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[419]))) = tm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[420]))) = tm
	q = *(*float64)(unsafe.Add(a, uint32(c)+3112))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = q
	j2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3120)))
	tn = base.I64_extend_i32_u(j2)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = tn
	X = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	to = fR + -1
	if 3 < uint64(to) {
		goto H
	}
	switch base.I32_wrap_i64(to) {
	default:
	case 1, 2:
		goto H
	case 3:
		goto k8
	}
	tp = base.I64_reinterpret_f64(X)
	if 18444492273895866367 < uint64(tp) {
		goto k9
	}
	tq = tp
la:
	fS = tq
ct:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[421]))) = -536561674199128
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[422]))) = fS
	switch bS + -1 {
	case 0:
		goto lb
	default:
	case 3:
		goto lc
	}
ld:
	fT = cN<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
cu:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[423]))) = fT
	Y = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	tv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	tw = tv + -1
	if 3 < uint64(tw) {
		goto I
	}
	switch base.I32_wrap_i64(tw) {
	default:
	case 1, 2:
		goto I
	case 3:
		goto le
	}
	tx = base.I64_reinterpret_f64(Y)
	if 18444492273895866367 < uint64(tx) {
		goto lf
	}
	ty = tx
lg:
	fU = ty
cv:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[424]))) = fU
	switch j2 + -1 {
	case 0:
		goto lh
	default:
	case 3:
		goto li
	}
lj:
	fV = tn<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(q)) | -2251799813685248
cw:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[425]))) = -536561674199112
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[426]))) = -2251799813685248
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[427]))) = fV
	N8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[428]))) = N8
	N9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429]))) = N9
	Oa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[430]))) = Oa
	Ob = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[431]))) = Ob
	Oc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[419])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432]))) = Oc
	Od = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[420])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[433]))) = Od
	Fn2513(m, b+9120, b+6056, b+6040, b+6024, 7, b+8416)
	a = m.M
	Gk = m.ExcPending
	if Gk != 0 {
		goto a
	}
	goto k7
cr:
	s1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = s1
	s2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = s2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434]))) = s2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435]))) = s1
	Fn3806(m, b+9072, b+5976, 86128, 1192400)
	a = m.M
	FZ = m.ExcPending
	if FZ != 0 {
		goto a
	}
	NS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = NS
	NT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = NT
	NU = *(*int64)(unsafe.Add(a, _consts[153]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[436]))) = NU
	NV = *(*int64)(unsafe.Add(a, _consts[155]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[437]))) = NV
	Fn3806(m, b+9040, b+5960, 84560, 1192472)
	a = m.M
	F0 = m.ExcPending
	if F0 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = d
	fM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = fM
	NW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = NW
	s3 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[438]))) = s3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[439]))) = s3
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3120)))
	p = *(*float64)(unsafe.Add(a, uint32(c)+3112))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = p
	s4 = base.I64_extend_i32_u(jP)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = s4
	V = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	s5 = fM + -1
	if 3 < uint64(s5) {
		goto J
	}
	switch base.I32_wrap_i64(s5) {
	default:
	case 1, 2:
		goto J
	case 3:
		goto lk
	}
	s6 = base.I64_reinterpret_f64(V)
	if 18444492273895866367 < uint64(s6) {
		goto ll
	}
	s7 = s6
lm:
	fN = s7
cx:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[440]))) = -536561674199128
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[441]))) = fN
	switch bS + -1 {
	case 0:
		goto ln
	default:
	case 3:
		goto lo
	}
lp:
	fO = cN<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
cy:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[442]))) = fO
	W = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	tc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	td = tc + -1
	if 3 < uint64(td) {
		goto K
	}
	switch base.I32_wrap_i64(td) {
	default:
	case 1, 2:
		goto K
	case 3:
		goto lq
	}
	te = base.I64_reinterpret_f64(W)
	if 18444492273895866367 < uint64(te) {
		goto lr
	}
	tf = te
ls:
	fP = tf
cz:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[443]))) = fP
	switch jP + -1 {
	case 0:
		goto lt
	default:
	case 3:
		goto lu
	}
lv:
	fQ = s4<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(p)) | -2251799813685248
cA:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[444]))) = -536561674199112
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[445]))) = -2251799813685248
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[446]))) = fQ
	NX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[447]))) = NX
	NY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[448]))) = NY
	NZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[449]))) = NZ
	N0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[450]))) = N0
	N1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[438])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[451]))) = N1
	N2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[439])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[452]))) = N2
	Fn2513(m, b+9104, b+5944, b+5928, b+5912, 7, b+8504)
	a = m.M
	F9 = m.ExcPending
	if F9 != 0 {
		goto a
	}
	goto k6
k3:
	if s0 == 0 {
		goto cs
	}
	NQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[389])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[453]))) = NQ
	NR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[390])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[454]))) = NR
	FY = Fn3680(m, b+5992)
	a = m.M
	if FY == 0 {
		goto cs
	}
	goto cr
J:
	fN = fM<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(V)) | -2251799813685248
	goto cx
lk:
	if base.F64_ge(V, float64(0)) == 0 {
		goto lw
	}
	if base.F64_lt(V, float64(4.294967296e+09)) != 0 {
		goto J
	}
lw:
	if base.F64_ge(V, float64(2.251799813685248e+15)) == 0 {
		goto cB
	}
	if base.F64_lt(V, float64(2.251804108652544e+15)) == 0 {
		goto cB
	}
	jS = base.I32_trunc_sat_f64_u(base.F64_add(V, float64(-2.251799813685248e+15)))
lx:
	fN = base.I64_extend_i32_u(jS) | -2212217395085312
	goto cx
ll:
	s7 = 9221120237041090560
	goto lm
cB:
	F1 = 0
	jQ = Fn3674(m, F1, 4)
	a = m.M
	F2 = *(*int32)(unsafe.Add(a, _consts[81]))
	dB = jQ + F2
	s8 = base.I64_trunc_sat_f64_u(base.F64_abs(V))
	*(*int64)(unsafe.Add(a, uint32(dB)+8)) = s8
	*(*int32)(unsafe.Add(a, uint32(dB))) = base.F64_lt(V, float64(0))
	if uint64(s8) < 4294967296 {
		goto ly
	}
	jR = 2
lz:
	*(*int32)(unsafe.Add(a, uint32(dB)+4)) = jR
	jS = jQ
	goto lx
ly:
	jR = 1
	goto lz
lo:
	if base.F64_ge(f, float64(0)) == 0 {
		goto lA
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto lp
	}
lA:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto cC
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto cC
	}
	jV = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
lB:
	fO = base.I64_extend_i32_u(jV) | -2212217395085312
	goto cy
ln:
	s9 = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(s9) {
		goto lC
	}
	ta = s9
lD:
	fO = ta
	goto cy
lC:
	ta = 9221120237041090560
	goto lD
cC:
	F3 = 0
	jT = Fn3674(m, F3, 4)
	a = m.M
	F4 = *(*int32)(unsafe.Add(a, _consts[81]))
	dC = jT + F4
	tb = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(a, uint32(dC)+8)) = tb
	*(*int32)(unsafe.Add(a, uint32(dC))) = base.F64_lt(f, float64(0))
	if uint64(tb) < 4294967296 {
		goto lE
	}
	jU = 2
lF:
	*(*int32)(unsafe.Add(a, uint32(dC)+4)) = jU
	jV = jT
	goto lB
lE:
	jU = 1
	goto lF
K:
	fP = tc<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(W)) | -2251799813685248
	goto cz
lq:
	if base.F64_ge(W, float64(0)) == 0 {
		goto lG
	}
	if base.F64_lt(W, float64(4.294967296e+09)) != 0 {
		goto K
	}
lG:
	if base.F64_ge(W, float64(2.251799813685248e+15)) == 0 {
		goto cD
	}
	if base.F64_lt(W, float64(2.251804108652544e+15)) == 0 {
		goto cD
	}
	jY = base.I32_trunc_sat_f64_u(base.F64_add(W, float64(-2.251799813685248e+15)))
lH:
	fP = base.I64_extend_i32_u(jY) | -2212217395085312
	goto cz
lr:
	tf = 9221120237041090560
	goto ls
cD:
	F5 = 0
	jW = Fn3674(m, F5, 4)
	a = m.M
	F6 = *(*int32)(unsafe.Add(a, _consts[81]))
	dD = jW + F6
	tg = base.I64_trunc_sat_f64_u(base.F64_abs(W))
	*(*int64)(unsafe.Add(a, uint32(dD)+8)) = tg
	*(*int32)(unsafe.Add(a, uint32(dD))) = base.F64_lt(W, float64(0))
	if uint64(tg) < 4294967296 {
		goto lI
	}
	jX = 2
lJ:
	*(*int32)(unsafe.Add(a, uint32(dD)+4)) = jX
	jY = jW
	goto lH
lI:
	jX = 1
	goto lJ
lu:
	if base.F64_ge(p, float64(0)) == 0 {
		goto lK
	}
	if base.F64_lt(p, float64(4.294967296e+09)) != 0 {
		goto lv
	}
lK:
	if base.F64_ge(p, float64(2.251799813685248e+15)) == 0 {
		goto cE
	}
	if base.F64_lt(p, float64(2.251804108652544e+15)) == 0 {
		goto cE
	}
	j1 = base.I32_trunc_sat_f64_u(base.F64_add(p, float64(-2.251799813685248e+15)))
lL:
	fQ = base.I64_extend_i32_u(j1) | -2212217395085312
	goto cA
lt:
	th = base.I64_reinterpret_f64(p)
	if 18444492273895866367 < uint64(th) {
		goto lM
	}
	ti = th
lN:
	fQ = ti
	goto cA
lM:
	ti = 9221120237041090560
	goto lN
cE:
	F7 = 0
	jZ = Fn3674(m, F7, 4)
	a = m.M
	F8 = *(*int32)(unsafe.Add(a, _consts[81]))
	dE = jZ + F8
	tj = base.I64_trunc_sat_f64_u(base.F64_abs(p))
	*(*int64)(unsafe.Add(a, uint32(dE)+8)) = tj
	*(*int32)(unsafe.Add(a, uint32(dE))) = base.F64_lt(p, float64(0))
	if uint64(tj) < 4294967296 {
		goto lO
	}
	j0 = 2
lP:
	*(*int32)(unsafe.Add(a, uint32(dE)+4)) = j0
	j1 = jZ
	goto lL
lO:
	j0 = 1
	goto lP
H:
	fS = fR<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(X)) | -2251799813685248
	goto ct
k8:
	if base.F64_ge(X, float64(0)) == 0 {
		goto lQ
	}
	if base.F64_lt(X, float64(4.294967296e+09)) != 0 {
		goto H
	}
lQ:
	if base.F64_ge(X, float64(2.251799813685248e+15)) == 0 {
		goto cF
	}
	if base.F64_lt(X, float64(2.251804108652544e+15)) == 0 {
		goto cF
	}
	j5 = base.I32_trunc_sat_f64_u(base.F64_add(X, float64(-2.251799813685248e+15)))
lR:
	fS = base.I64_extend_i32_u(j5) | -2212217395085312
	goto ct
k9:
	tq = 9221120237041090560
	goto la
cF:
	Gc = 0
	j3 = Fn3674(m, Gc, 4)
	a = m.M
	Gd = *(*int32)(unsafe.Add(a, _consts[81]))
	dF = j3 + Gd
	tr = base.I64_trunc_sat_f64_u(base.F64_abs(X))
	*(*int64)(unsafe.Add(a, uint32(dF)+8)) = tr
	*(*int32)(unsafe.Add(a, uint32(dF))) = base.F64_lt(X, float64(0))
	if uint64(tr) < 4294967296 {
		goto lS
	}
	j4 = 2
lT:
	*(*int32)(unsafe.Add(a, uint32(dF)+4)) = j4
	j5 = j3
	goto lR
lS:
	j4 = 1
	goto lT
lc:
	if base.F64_ge(f, float64(0)) == 0 {
		goto lU
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto ld
	}
lU:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto cG
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto cG
	}
	j8 = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
lV:
	fT = base.I64_extend_i32_u(j8) | -2212217395085312
	goto cu
lb:
	ts = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(ts) {
		goto lW
	}
	tt = ts
lX:
	fT = tt
	goto cu
lW:
	tt = 9221120237041090560
	goto lX
cG:
	Ge = 0
	j6 = Fn3674(m, Ge, 4)
	a = m.M
	Gf = *(*int32)(unsafe.Add(a, _consts[81]))
	dG = j6 + Gf
	tu = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(a, uint32(dG)+8)) = tu
	*(*int32)(unsafe.Add(a, uint32(dG))) = base.F64_lt(f, float64(0))
	if uint64(tu) < 4294967296 {
		goto lY
	}
	j7 = 2
lZ:
	*(*int32)(unsafe.Add(a, uint32(dG)+4)) = j7
	j8 = j6
	goto lV
lY:
	j7 = 1
	goto lZ
I:
	fU = tv<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(Y)) | -2251799813685248
	goto cv
le:
	if base.F64_ge(Y, float64(0)) == 0 {
		goto l0
	}
	if base.F64_lt(Y, float64(4.294967296e+09)) != 0 {
		goto I
	}
l0:
	if base.F64_ge(Y, float64(2.251799813685248e+15)) == 0 {
		goto cH
	}
	if base.F64_lt(Y, float64(2.251804108652544e+15)) == 0 {
		goto cH
	}
	kb = base.I32_trunc_sat_f64_u(base.F64_add(Y, float64(-2.251799813685248e+15)))
l1:
	fU = base.I64_extend_i32_u(kb) | -2212217395085312
	goto cv
lf:
	ty = 9221120237041090560
	goto lg
cH:
	Gg = 0
	j9 = Fn3674(m, Gg, 4)
	a = m.M
	Gh = *(*int32)(unsafe.Add(a, _consts[81]))
	dH = j9 + Gh
	tz = base.I64_trunc_sat_f64_u(base.F64_abs(Y))
	*(*int64)(unsafe.Add(a, uint32(dH)+8)) = tz
	*(*int32)(unsafe.Add(a, uint32(dH))) = base.F64_lt(Y, float64(0))
	if uint64(tz) < 4294967296 {
		goto l2
	}
	ka = 2
l3:
	*(*int32)(unsafe.Add(a, uint32(dH)+4)) = ka
	kb = j9
	goto l1
l2:
	ka = 1
	goto l3
li:
	if base.F64_ge(q, float64(0)) == 0 {
		goto l4
	}
	if base.F64_lt(q, float64(4.294967296e+09)) != 0 {
		goto lj
	}
l4:
	if base.F64_ge(q, float64(2.251799813685248e+15)) == 0 {
		goto cI
	}
	if base.F64_lt(q, float64(2.251804108652544e+15)) == 0 {
		goto cI
	}
	ke = base.I32_trunc_sat_f64_u(base.F64_add(q, float64(-2.251799813685248e+15)))
l5:
	fV = base.I64_extend_i32_u(ke) | -2212217395085312
	goto cw
lh:
	tA = base.I64_reinterpret_f64(q)
	if 18444492273895866367 < uint64(tA) {
		goto l6
	}
	tB = tA
l7:
	fV = tB
	goto cw
l6:
	tB = 9221120237041090560
	goto l7
cI:
	Gi = 0
	kc = Fn3674(m, Gi, 4)
	a = m.M
	Gj = *(*int32)(unsafe.Add(a, _consts[81]))
	dI = kc + Gj
	tC = base.I64_trunc_sat_f64_u(base.F64_abs(q))
	*(*int64)(unsafe.Add(a, uint32(dI)+8)) = tC
	*(*int32)(unsafe.Add(a, uint32(dI))) = base.F64_lt(q, float64(0))
	if uint64(tC) < 4294967296 {
		goto l8
	}
	kd = 2
l9:
	*(*int32)(unsafe.Add(a, uint32(dI)+4)) = kd
	ke = kc
	goto l5
l8:
	kd = 1
	goto l9
k4:
	Go = Fn3696(m, kh, kg)
	a = m.M
	bk = Go
	goto k5
kU:
	if base.F64_ge(f, float64(0)) == 0 {
		goto ma
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto kV
	}
ma:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto cJ
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto cJ
	}
	km = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
mb:
	fW = base.I64_extend_i32_u(km) | -2212217395085312
	goto co
kT:
	tI = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(tI) {
		goto mc
	}
	tJ = tI
md:
	fW = tJ
	goto co
mc:
	tJ = 9221120237041090560
	goto md
cJ:
	Gt = 0
	kk = Fn3674(m, Gt, 4)
	a = m.M
	Gu = *(*int32)(unsafe.Add(a, _consts[81]))
	dK = kk + Gu
	tK = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(a, uint32(dK)+8)) = tK
	*(*int32)(unsafe.Add(a, uint32(dK))) = base.F64_lt(f, float64(0))
	if uint64(tK) < 4294967296 {
		goto me
	}
	kl = 2
mf:
	*(*int32)(unsafe.Add(a, uint32(dK)+4)) = kl
	km = kk
	goto mb
me:
	kl = 1
	goto mf
G:
	fX = tL<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(Z)) | -2251799813685248
	goto cp
kW:
	if base.F64_ge(Z, float64(0)) == 0 {
		goto mg
	}
	if base.F64_lt(Z, float64(4.294967296e+09)) != 0 {
		goto G
	}
mg:
	if base.F64_ge(Z, float64(2.251799813685248e+15)) == 0 {
		goto cK
	}
	if base.F64_lt(Z, float64(2.251804108652544e+15)) == 0 {
		goto cK
	}
	kp = base.I32_trunc_sat_f64_u(base.F64_add(Z, float64(-2.251799813685248e+15)))
mh:
	fX = base.I64_extend_i32_u(kp) | -2212217395085312
	goto cp
kX:
	tO = 9221120237041090560
	goto kY
cK:
	Gv = 0
	kn = Fn3674(m, Gv, 4)
	a = m.M
	Gw = *(*int32)(unsafe.Add(a, _consts[81]))
	dL = kn + Gw
	tP = base.I64_trunc_sat_f64_u(base.F64_abs(Z))
	*(*int64)(unsafe.Add(a, uint32(dL)+8)) = tP
	*(*int32)(unsafe.Add(a, uint32(dL))) = base.F64_lt(Z, float64(0))
	if uint64(tP) < 4294967296 {
		goto mi
	}
	ko = 2
mj:
	*(*int32)(unsafe.Add(a, uint32(dL)+4)) = ko
	kp = kn
	goto mh
mi:
	ko = 1
	goto mj
k0:
	if base.F64_ge(r, float64(0)) == 0 {
		goto mk
	}
	if base.F64_lt(r, float64(4.294967296e+09)) != 0 {
		goto k1
	}
mk:
	if base.F64_ge(r, float64(2.251799813685248e+15)) == 0 {
		goto cL
	}
	if base.F64_lt(r, float64(2.251804108652544e+15)) == 0 {
		goto cL
	}
	ks = base.I32_trunc_sat_f64_u(base.F64_add(r, float64(-2.251799813685248e+15)))
ml:
	fY = base.I64_extend_i32_u(ks) | -2212217395085312
	goto cq
kZ:
	tQ = base.I64_reinterpret_f64(r)
	if 18444492273895866367 < uint64(tQ) {
		goto mm
	}
	tR = tQ
mn:
	fY = tR
	goto cq
mm:
	tR = 9221120237041090560
	goto mn
cL:
	Gx = 0
	kq = Fn3674(m, Gx, 4)
	a = m.M
	Gy = *(*int32)(unsafe.Add(a, _consts[81]))
	dM = kq + Gy
	tS = base.I64_trunc_sat_f64_u(base.F64_abs(r))
	*(*int64)(unsafe.Add(a, uint32(dM)+8)) = tS
	*(*int32)(unsafe.Add(a, uint32(dM))) = base.F64_lt(r, float64(0))
	if uint64(tS) < 4294967296 {
		goto mo
	}
	kr = 2
mp:
	*(*int32)(unsafe.Add(a, uint32(dM)+4)) = kr
	ks = kq
	goto ml
mo:
	kr = 1
	goto mp
z:
	OS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if OS == 1 {
		kt = l3
		goto mq
	}
	OT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[455]))) = OT
	OU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[456]))) = OU
	Fn1523(m, b+11408, b+4488)
	a = m.M
	GB = m.ExcPending
	if GB != 0 {
		goto a
	}
	kt = b + 11408
mq:
	bt = *(*float64)(unsafe.Add(a, uint32(kt)))
	if base.F64_lt(base.F64_abs(bt), float64(9.223372036854776e+18)) == 0 {
		goto mr
	}
	kv = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bt))
ms:
	if kv&127 != 0 {
		goto mt
	}
	Cg = float64(1)
mu:
	bM = Cg
	goto an
gF:
	if tT == 0 {
		goto z
	}
	OQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[457]))) = OQ
	OR = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[458]))) = OR
	GA = Fn3680(m, b+4504)
	a = m.M
	if GA != 0 {
		bM = float64(0)
		goto an
	}
	goto z
mr:
	if 9218868437227405311 < base.I64_reinterpret_f64(bt)&9223372036854775807 {
		ku = 0
		goto mv
	}
	Ce = float64(4.294967296e+09)
	hz = base.F64_copysign(base.F64_sub(bt, base.F64_mul(base.F64_trunc(base.F64_mul(bt, float64(2.3283064365386963e-10))), Ce)), bt)
	if base.F64_lt(hz, float64(0)) != 0 {
		goto mw
	}
	Cf = hz
mx:
	ku = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(Cf))
mv:
	kv = ku
	goto ms
mw:
	Cf = base.F64_add(hz, Ce)
	goto mx
mt:
	Cg = float64(0)
	goto mu
gI:
	if 9218868437227405311 < base.I64_reinterpret_f64(bu)&9223372036854775807 {
		kx = 0
		goto my
	}
	Ci = float64(4.294967296e+09)
	hA = base.F64_copysign(base.F64_sub(bu, base.F64_mul(base.F64_trunc(base.F64_mul(bu, float64(2.3283064365386963e-10))), Ci)), bu)
	if base.F64_lt(hA, float64(0)) != 0 {
		goto mz
	}
	Cj = hA
mA:
	kx = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(Cj))
my:
	ky = kx
	goto gJ
mz:
	Cj = base.F64_add(hA, Ci)
	goto mA
gL:
	if 9218868437227405311 < base.I64_reinterpret_f64(bv)&9223372036854775807 {
		kA = 0
		goto mB
	}
	Ck = float64(4.294967296e+09)
	hB = base.F64_copysign(base.F64_sub(bv, base.F64_mul(base.F64_trunc(base.F64_mul(bv, float64(2.3283064365386963e-10))), Ck)), bv)
	if base.F64_lt(hB, float64(0)) != 0 {
		goto mC
	}
	Cl = hB
mD:
	kA = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(Cl))
mB:
	kB = kA
	goto gM
mC:
	Cl = base.F64_add(hB, Ck)
	goto mD
gN:
	Cm = float64(0)
	goto gO
A:
	O8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[459]))) = O8
	O9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[460]))) = O9
	Pa = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[461]))) = Pa
	Pb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[462]))) = Pb
	Fn224(m, b+9312, b+4408, b+4392)
	a = m.M
	GG = m.ExcPending
	if GG != 0 {
		goto a
	}
	goto ao
gP:
	if fZ == 0 {
		goto A
	}
	O6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[463]))) = O6
	O7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[464]))) = O7
	GF = Fn3680(m, b+4424)
	a = m.M
	if GF != 0 {
		goto ao
	}
	goto A
ap:
	Pf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[465]))) = Pf
	Pg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[466]))) = Pg
	Ph = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[467]))) = Ph
	Pi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[468]))) = Pi
	Fn261(m, b+11408, l1, b+4360, b+4344)
	a = m.M
	GI = m.ExcPending
	if GI != 0 {
		goto a
	}
	Pj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Pj
	Pk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = Pk
	goto gR
gQ:
	if f0 == 0 {
		goto aq
	}
	Pd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[469]))) = Pd
	Pe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[470]))) = Pe
	GH = Fn3680(m, b+4376)
	a = m.M
	if GH == 0 {
		goto aq
	}
	goto ap
h:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[471]))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[472]))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[473]))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[474]))) = k
	Bj = 4684589961540796416
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[475]))) = Bj
	Bk = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[476]))) = Bk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[477]))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[478]))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = Bk
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = Bj
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = k
	Fn1509(m, b+7264, b+2024, b+2008, b+1992, b+1976)
	a = m.M
	Ld = m.ExcPending
	if Ld != 0 {
		goto a
	}
	Yc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[479])))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = Yc
	Yd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[480])))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = Yd
	Fn3692(m, b+1960)
	a = m.M
	Le = m.ExcPending
	if Le != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
mE:
	Fn3694(m, 42, 85048)
	a = m.M
	Lc = m.ExcPending
	if Lc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = 37
	hV = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[63])))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[62]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = base.I64_extend_i32_u(b1)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = hV
	Dj = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	v0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	if v0 != 1 {
		goto mF
	}
	if b1 != 1 {
		goto j
	}
	if base.F64_ne(Dj, hV) != 0 {
		goto j
	}
cM:
	TG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = TG
	TH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = TH
	Fn537(m, b+11408, l1, b+2296)
	a = m.M
	Iy = m.ExcPending
	if Iy != 0 {
		goto a
	}
	v1 = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = v1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = d
	v2 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[70]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = v1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = v2
	Zg = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[71])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = Zg
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = d
	v3 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[68]))))
	Zh = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[69])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = Zh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = v3
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = v2
	TI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = TI
	TJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = TJ
	TK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = TK
	TL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = TL
	TM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = TM
	TN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = TN
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = v3
	Fn538(m, b+11408, l1, b+2280, b+2264, b+2248, b+2232)
	a = m.M
	Iz = m.ExcPending
	if Iz != 0 {
		goto a
	}
	TO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = TO
	TP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = TP
	TQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = TQ
	TR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = TR
	Fn889(m, b+11408, l1, b+2216, b+2200)
	a = m.M
	IA = m.ExcPending
	if IA != 0 {
		goto a
	}
	v4 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[481]))) = v4
	v5 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[482]))) = v5
	TS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = TS
	TT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = TT
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = v4
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = v5
	Fn226(m, b+11408, l1, b+2184, b+2168)
	a = m.M
	IB = m.ExcPending
	if IB != 0 {
		goto a
	}
	v6 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[483]))) = v6
	v7 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[484]))) = v7
	v8 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[485]))) = v8
	v9 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[486]))) = v9
	TU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = TU
	TV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = TV
	TW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = TW
	TX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = TX
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = v6
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = v7
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = v8
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = v9
	Fn663(m, b+11408, l1, b+2152, b+2136, b+2120, b+2104)
	a = m.M
	IC = m.ExcPending
	if IC != 0 {
		goto a
	}
	goto c
mG:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	vZ = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[98]))))
	Zf = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[99])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = Zf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = vZ
	cS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[487]))) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[488]))) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = vZ
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = cS
	Tz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = Tz
	Fn2475(m, b+11408, b+2360, b+2344)
	a = m.M
	Iw = m.ExcPending
	if Iw != 0 {
		goto a
	}
	TA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = TA
	TB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = TB
	goto d
i:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	t2 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[98]))))
	Y1 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[99])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = Y1
	cQ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[489]))) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[490]))) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = t2
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = cQ
	PN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = PN
	Fn2475(m, b+9232, b+4104, b+4088)
	a = m.M
	GQ = m.ExcPending
	if GQ != 0 {
		goto a
	}
	PO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = PO
	PP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = PP
	Fn3806(m, b+9328, b+4072, 91560, 1193624)
	a = m.M
	GR = m.ExcPending
	if GR != 0 {
		goto a
	}
	PQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = PQ
	PR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = PR
	Fn3806(m, b+9312, b+4056, 147936, 1193696)
	a = m.M
	GS = m.ExcPending
	if GS != 0 {
		goto a
	}
	PS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = PS
	PT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = PT
	t3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	if 1 < uint64(t3+-1) {
		goto mH
	}
	Cy = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	Cz = float64(0)
	if base.F64_gt(Cy, Cz)|base.F64_lt(Cy, Cz) == 1 {
		goto cN
	}
s:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = 37
	hG = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[491])))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[492]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = base.I64_extend_i32_u(bX)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = hG
	CJ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	vp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	if vp != 1 {
		goto mI
	}
	if bX != 1 {
		goto d
	}
	if base.F64_eq(CJ, hG) != 0 {
		goto L
	}
	goto d
gS:
	kD = base.I32_wrap_i64(tW)
	if kD&-129 != 67 {
		goto mJ
	}
	if bU&127 == 67 {
		goto mK
	}
mJ:
	if kD != bU {
		goto i
	}
	if base.I32_trunc_sat_f64_u(Cr) == base.I32_trunc_sat_f64_u(hC) {
		goto ar
	}
	goto i
mK:
	Pv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[493]))) = Pv
	Pw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[494]))) = Pw
	Px = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[495]))) = Px
	Py = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[496]))) = Py
	GK = Fn3787(m, b+4280, b+4264)
	a = m.M
	if GK == 0 {
		goto i
	}
	goto ar
as:
	tX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(tX+-1) {
		goto mL
	}
	Cu = *(*float64)(unsafe.Add(a, uint32(l4)))
	Cv = float64(0)
	dO = base.F64_gt(Cu, Cv) | base.F64_lt(Cu, Cv) ^ 1
cO:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = base.F64_convert_i32_u(dO)
	goto B
gT:
	if dN&255 == 0 {
		goto B
	}
	Pz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[497]))) = Pz
	PA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[498]))) = PA
	GL = Fn3680(m, b+4248)
	a = m.M
	if GL == 0 {
		goto B
	}
	goto as
mL:
	if base.B2i32(tX == 0) != 0 {
		dO = 1
		goto cO
	}
	PB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[499]))) = PB
	PC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[500]))) = PC
	GM = Fn3680(m, b+4232)
	a = m.M
	dO = base.B2i32(GM == 0)
	goto cO
at:
	tY = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[501]))) = tY
	cO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = cO
	tZ = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = tZ
	PG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = PG
	PH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = PH
	PI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = PI
	PJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = PJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = tY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[511]))) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[512]))) = tZ
	Fn663(m, b+11408, l1, b+4200, b+4184, b+4168, b+4152)
	a = m.M
	GO = m.ExcPending
	if GO != 0 {
		goto a
	}
	goto C
gU:
	if f1 == 0 {
		goto C
	}
	PE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[513]))) = PE
	PF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[514]))) = PF
	GN = Fn3680(m, b+4216)
	a = m.M
	if GN == 0 {
		goto C
	}
	goto at
cN:
	PW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = PW
	PX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = PX
	Fn1039(m, b+7728, l1, b+4024)
	a = m.M
	GU = m.ExcPending
	if GU != 0 {
		goto a
	}
	t4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[515])))
	if 1 < uint64(t4+-1) {
		goto mM
	}
	CA = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[516])))
	CB = float64(0)
	if base.F64_gt(CA, CB)|base.F64_lt(CA, CB) == 1 {
		goto s
	}
cP:
	P0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = P0
	P1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = P1
	Fn537(m, b+11408, l1, b+3992)
	a = m.M
	GW = m.ExcPending
	if GW != 0 {
		goto a
	}
	t5 = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = t5
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[70]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = t5
	g = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[71])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = g
	P2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = P2
	P3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = P3
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	cR = base.I64_extend_i32_u(bV)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = cR
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3008)))
	hD = *(*float64)(unsafe.Add(a, uint32(c)+3000))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = hD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = base.I64_extend_i32_u(dP) & 255
	if 1 < uint32((dP+-1)&255) {
		goto mN
	}
	CC = float64(0)
	dQ = base.F64_gt(hD, CC) | base.F64_lt(hD, CC) ^ 1
cQ:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 2
	hE = base.F64_convert_i32_u(dQ)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = hE
	CD = float64(0)
	if base.F64_gt(hE, CD)|base.F64_lt(hE, CD) != 0 {
		goto mO
	}
	P6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	if P6 != 1 {
		goto cR
	}
	P7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	if P7 != 1 {
		goto cR
	}
	Y2 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	Y3 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	kF = base.F64_le(Y2, Y3)
mP:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = base.F64_convert_i32_u(kF)
mO:
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = f3
	Qc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = Qc
	if 1 < uint64(f3+-1) {
		goto mQ
	}
	CE = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	CF = float64(0)
	if base.F64_gt(CE, CF)|base.F64_lt(CE, CF) != 1 {
		goto M
	}
N:
	Rs = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = Rs
	Rt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = Rt
	Ru = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = Ru
	Rv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = Rv
	Fn889(m, b+11408, l1, b+3400, b+3384)
	a = m.M
	HO = m.ExcPending
	if HO != 0 {
		goto a
	}
	vn = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[517]))) = vn
	vo = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[518]))) = vo
	Rw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = Rw
	Rx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = Rx
	Ry = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	Rz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = vn
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = Rz
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = Ry
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = vo
	Fn256(m, b+9200, l1, b+3368, b+3352, b+3336)
	a = m.M
	HP = m.ExcPending
	if HP != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = 0
	goto g
mH:
	if t3 == 0 {
		goto s
	}
	PU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = PU
	PV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = PV
	GT = Fn3680(m, b+4040)
	a = m.M
	if GT == 0 {
		goto s
	}
	goto cN
mM:
	if t4 == 0 {
		goto cP
	}
	PY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[515])))
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = PY
	PZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[516])))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = PZ
	GV = Fn3680(m, b+4008)
	a = m.M
	if GV != 0 {
		goto s
	}
	goto cP
mN:
	if dP&255 == 0 {
		dQ = 1
		goto cQ
	}
	P4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = P4
	P5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = P5
	GX = Fn3680(m, b+3976)
	a = m.M
	dQ = base.B2i32(GX == 0)
	goto cQ
cR:
	P8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = P8
	P9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = P9
	Qa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = Qa
	Qb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = Qb
	GY = Fn3800(m, b+3960, b+3944)
	a = m.M
	GZ = m.ExcPending
	if GZ != 0 {
		goto a
	}
	kF = base.B2i32(GY < 1)
	goto mP
M:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = d
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[68]))))
	hF = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[69])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = hF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = base.I64_extend_i32_u(dR) & 255
	if 1 < uint32((dR+-1)&255) {
		goto mR
	}
	CG = float64(0)
	if base.F64_gt(hF, CG)|base.F64_lt(hF, CG) == 1 {
		goto cS
	}
cT:
	Ri = *(*int64)(unsafe.Add(a, _consts[153]))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = Ri
	Rj = *(*int64)(unsafe.Add(a, _consts[155]))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = Rj
	Fn3806(m, b+11408, b+3480, 84560, 1194200)
	a = m.M
	HD = m.ExcPending
	if HD != 0 {
		goto a
	}
	ge = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = gf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = gf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = ge
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = gf
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = ge
	Fn3806(m, b+11408, b+3464, 135360, 1194272)
	a = m.M
	HE = m.ExcPending
	if HE != 0 {
		goto a
	}
	u3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = u3
	u4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = u4
	u5 = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = u5
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = u3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = u4
	lh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2992)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = u5
	w = *(*float64)(unsafe.Add(a, uint32(c)+2984))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = w
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = d
	u6 = base.I64_extend_i32_u(lh)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = u6
	li = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3136)))
	x = *(*float64)(unsafe.Add(a, uint32(c)+3128))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = x
	u7 = base.I64_extend_i32_u(li)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = u7
	u8 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[519]))) = u8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[520]))) = u8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[521]))) = -536561674199040
	switch bV + -1 {
	case 0:
		goto mS
	default:
	case 3:
		goto mT
	}
mU:
	gg = cR<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
cU:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[522]))) = gg
	ae = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	vc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	vd = vc + -1
	if 3 < uint64(vd) {
		goto O
	}
	switch base.I32_wrap_i64(vd) {
	default:
	case 1, 2:
		goto O
	case 3:
		goto mV
	}
	ve = base.I64_reinterpret_f64(ae)
	if 18444492273895866367 < uint64(ve) {
		goto mW
	}
	vf = ve
mX:
	gh = vf
cV:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[523]))) = gh
	switch lh + -1 {
	case 0:
		goto mY
	default:
	case 3:
		goto mZ
	}
m0:
	gi = u6<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(w)) | -2251799813685248
cW:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[524]))) = gi
	switch li + -1 {
	case 0:
		goto m1
	default:
	case 3:
		goto m2
	}
m3:
	gj = u7<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(x)) | -2251799813685248
cX:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[525]))) = -536561674270112
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[526]))) = gj
	Rk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = Rk
	Rl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = Rl
	Rm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = Rm
	Rn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = Rn
	Ro = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[520])))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = Ro
	Rp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[519])))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = Rp
	Fn2513(m, b+11408, b+3448, b+3432, b+3416, 6, b+7488)
	a = m.M
	HN = m.ExcPending
	if HN != 0 {
		goto a
	}
	Rq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = Rq
	Rr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = Rr
	goto N
mQ:
	if f3 == 0 {
		goto M
	}
	Qd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = Qd
	Qe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = Qe
	G1 = Fn3680(m, b+3928)
	a = m.M
	if G1 != 0 {
		goto N
	}
	goto M
cS:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = d
	t6 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[68]))))
	Y4 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[69])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = Y4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = t6
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = t6
	Qh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = Qh
	Fn3806(m, b+11408, b+3896, 145608, 1193768)
	a = m.M
	G3 = m.ExcPending
	if G3 != 0 {
		goto a
	}
	t7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = t7
	t8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = t8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = t8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = t7
	Qi = *(*int64)(unsafe.Add(a, _consts[153]))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = Qi
	Qj = *(*int64)(unsafe.Add(a, _consts[155]))
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = Qj
	Fn3806(m, b+11408, b+3880, 84560, 1193840)
	a = m.M
	G4 = m.ExcPending
	if G4 != 0 {
		goto a
	}
	t9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = t9
	ua = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = ua
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = ua
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = t9
	Fn3806(m, b+11408, b+3864, 135360, 1193912)
	a = m.M
	G5 = m.ExcPending
	if G5 != 0 {
		goto a
	}
	ub = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = ub
	Qk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = Qk
	if base.I32_wrap_i64(ub) != 6 {
		goto m4
	}
	Ql = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = Ql
	Qm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = Qm
	Fn1927(m, b+7712, b+3768)
	a = m.M
	uc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[527])))
	if 1 < uint64(uc+-1) {
		goto m5
	}
	CH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[528])))
	CI = float64(0)
	if base.F64_gt(CH, CI)|base.F64_lt(CH, CI) == 1 {
		goto cY
	}
cZ:
	QN = *(*int64)(unsafe.Add(a, _consts[153]))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = QN
	QO = *(*int64)(unsafe.Add(a, _consts[155]))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = QO
	Fn3806(m, b+11408, b+3656, 84560, 1194128)
	a = m.M
	Hx = m.ExcPending
	if Hx != 0 {
		goto a
	}
	QP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = QP
	QQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = QQ
	u1 = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = u1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = d
	QR = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2992)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = u1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = QR
	Y5 = *(*float64)(unsafe.Add(a, uint32(c)+2984))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = Y5
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = d
	QS = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3136)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = QS
	Y6 = *(*float64)(unsafe.Add(a, uint32(c)+3128))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = Y6
	le = 72
	lf = int32(*(*uint16)(unsafe.Add(a, uint32(kC<<1)+uint32(_consts[243]))))
	d2 = kC * 12
	bW = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[244])))
	Hy = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[245])))
	if uint32(Hy) <= uint32(bW) {
		goto m6
	}
	*(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[244]))) = bW + lf
	Hz = *(*int32)(unsafe.Add(a, _consts[246]))
	*(*uint8)(unsafe.Add(a, uint32(Hz+int32(uint32(bW)>>4)))) = uint8(le)
	ap = bW
m7:
	br = bI + ap
	*(*int64)(unsafe.Add(a, uint32(br)+16)) = -536561674199040
	*(*int64)(unsafe.Add(a, uint32(br)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(br)+4)) = ap + 16
	lg = 1
	*(*int32)(unsafe.Add(a, uint32(br))) = lg
	QT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = QT
	QU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = QU
	Fn3768(m, ap, lg, b+3640)
	a = m.M
	QV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = QV
	QW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = QW
	Fn3768(m, ap, 2, b+3624)
	a = m.M
	QX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = QX
	QY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = QY
	Fn3768(m, ap, 3, b+3608)
	a = m.M
	QZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = QZ
	Q0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = Q0
	Fn3768(m, ap, 4, b+3592)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(br))) = 6
	*(*int64)(unsafe.Add(a, uint32(br)+56)) = -536561674270112
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[529]))) = base.F64_convert_i32_u(ap)
	u2 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[530]))) = u2
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = u2
	Q1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = Q1
	Q2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = Q2
	Q3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = Q3
	Q4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = Q4
	Q5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[529])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = Q5
	Fn1776(m, b+11408, b+3576, b+3560, b+3544)
	a = m.M
	HB = m.ExcPending
	if HB != 0 {
		goto a
	}
	Q6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = Q6
	Q7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = Q7
m8:
	Q8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = Q8
	Q9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = Q9
m9:
	Ra = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = Ra
	Rb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = Rb
	Rc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = Rc
	Rd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = Rd
	Re = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = Re
	Rf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = Rf
	Fn2464(m, b+11408, b+3528, b+3512, b+3496)
	a = m.M
	HC = m.ExcPending
	if HC != 0 {
		goto a
	}
	Rg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = Rg
	Rh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = Rh
	goto N
mR:
	if dR&255 == 0 {
		goto cT
	}
	Qf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = Qf
	Qg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = Qg
	G2 = Fn3680(m, b+3912)
	a = m.M
	if G2 == 0 {
		goto cT
	}
	goto cS
m4:
	uC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = uC
	uD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = uD
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = uD
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = uC
	Fn3806(m, b+8992, b+3848, 86128, 1675520)
	a = m.M
	Hk = m.ExcPending
	if Hk != 0 {
		goto a
	}
	QB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = QB
	QC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = QC
	QD = *(*int64)(unsafe.Add(a, _consts[153]))
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = QD
	QE = *(*int64)(unsafe.Add(a, _consts[155]))
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = QE
	Fn3806(m, b+8944, b+3832, 84560, 1675592)
	a = m.M
	Hl = m.ExcPending
	if Hl != 0 {
		goto a
	}
	uE = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = uE
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = uE
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = d
	u = *(*float64)(unsafe.Add(a, uint32(c)+2984))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = u
	v = *(*float64)(unsafe.Add(a, uint32(c)+3128))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = v
	kX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2992)))
	uF = base.I64_extend_i32_u(kX)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = uF
	kY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3136)))
	uG = base.I64_extend_i32_u(kY)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = uG
	uH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[531]))) = uH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[532]))) = uH
	ac = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	uI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	uJ = uI + -1
	if 3 < uint64(uJ) {
		goto P
	}
	switch base.I32_wrap_i64(uJ) {
	default:
	case 1, 2:
		goto P
	case 3:
		goto na
	}
	uK = base.I64_reinterpret_f64(ac)
	if 18444492273895866367 < uint64(uK) {
		goto nb
	}
	uL = uK
nc:
	f9 = uL
c0:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[533]))) = -536561674199040
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[534]))) = f9
	switch bV + -1 {
	case 0:
		goto nd
	default:
	case 3:
		goto ne
	}
nf:
	ga = cR<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
c1:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[535]))) = ga
	ad = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	uQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	uR = uQ + -1
	if 3 < uint64(uR) {
		goto Q
	}
	switch base.I32_wrap_i64(uR) {
	default:
	case 1, 2:
		goto Q
	case 3:
		goto ng
	}
	uS = base.I64_reinterpret_f64(ad)
	if 18444492273895866367 < uint64(uS) {
		goto nh
	}
	uT = uS
ni:
	gb = uT
c2:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[536]))) = gb
	switch kX + -1 {
	case 0:
		goto nj
	default:
	case 3:
		goto nk
	}
nl:
	gc = uF<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(u)) | -2251799813685248
c3:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[537]))) = gc
	switch kY + -1 {
	case 0:
		goto nm
	default:
	case 3:
		goto nn
	}
no:
	gd = uG<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(v)) | -2251799813685248
c4:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[538]))) = -536561674270112
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[539]))) = gd
	QF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = QF
	QG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = QG
	QH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = QH
	QI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = QI
	QJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[531])))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = QJ
	QK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[532])))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = QK
	Fn2513(m, b+11408, b+3816, b+3800, b+3784, 7, b+7552)
	a = m.M
	Hw = m.ExcPending
	if Hw != 0 {
		goto a
	}
	QL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = QL
	QM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = QM
	goto m9
cY:
	ud = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = ud
	ue = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = ue
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = ue
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = ud
	Fn3806(m, b+9056, b+3736, 86128, 1193984)
	a = m.M
	G7 = m.ExcPending
	if G7 != 0 {
		goto a
	}
	Qp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = Qp
	Qq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = Qq
	Qr = *(*int64)(unsafe.Add(a, _consts[153]))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = Qr
	Qs = *(*int64)(unsafe.Add(a, _consts[155]))
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = Qs
	Fn3806(m, b+9024, b+3720, 84560, 1194056)
	a = m.M
	G8 = m.ExcPending
	if G8 != 0 {
		goto a
	}
	uf = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = uf
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = d
	kG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2992)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = uf
	s = *(*float64)(unsafe.Add(a, uint32(c)+2984))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = d
	ug = base.I64_extend_i32_u(kG)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = ug
	kH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3136)))
	t = *(*float64)(unsafe.Add(a, uint32(c)+3128))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = t
	uh = base.I64_extend_i32_u(kH)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = uh
	ui = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[540]))) = ui
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[541]))) = ui
	aa = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	uj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	uk = uj + -1
	if 3 < uint64(uk) {
		goto R
	}
	switch base.I32_wrap_i64(uk) {
	default:
	case 1, 2:
		goto R
	case 3:
		goto np
	}
	ul = base.I64_reinterpret_f64(aa)
	if 18444492273895866367 < uint64(ul) {
		goto nq
	}
	um = ul
nr:
	f4 = um
c5:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = -536561674199040
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = f4
	switch bV + -1 {
	case 0:
		goto ns
	default:
	case 3:
		goto nt
	}
nu:
	f5 = cR<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
c6:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = f5
	ab = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	ur = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	us = ur + -1
	if 3 < uint64(us) {
		goto S
	}
	switch base.I32_wrap_i64(us) {
	default:
	case 1, 2:
		goto S
	case 3:
		goto nv
	}
	ut = base.I64_reinterpret_f64(ab)
	if 18444492273895866367 < uint64(ut) {
		goto nw
	}
	uu = ut
nx:
	f6 = uu
c7:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[545]))) = f6
	switch kG + -1 {
	case 0:
		goto ny
	default:
	case 3:
		goto nz
	}
nA:
	f7 = ug<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(s)) | -2251799813685248
c8:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[546]))) = f7
	switch kH + -1 {
	case 0:
		goto nB
	default:
	case 3:
		goto nC
	}
nD:
	f8 = uh<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(t)) | -2251799813685248
c9:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[547]))) = -536561674270112
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[548]))) = f8
	Qt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = Qt
	Qu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = Qu
	Qv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = Qv
	Qw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = Qw
	Qx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[540])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = Qx
	Qy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[541])))
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = Qy
	Fn2513(m, b+11408, b+3704, b+3688, b+3672, 7, b+7640)
	a = m.M
	Hj = m.ExcPending
	if Hj != 0 {
		goto a
	}
	Qz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = Qz
	QA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = QA
	goto m8
m5:
	if uc == 0 {
		goto cZ
	}
	Qn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[527])))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = Qn
	Qo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[528])))
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = Qo
	G6 = Fn3680(m, b+3752)
	a = m.M
	if G6 == 0 {
		goto cZ
	}
	goto cY
R:
	f4 = uj<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(aa)) | -2251799813685248
	goto c5
np:
	if base.F64_ge(aa, float64(0)) == 0 {
		goto nE
	}
	if base.F64_lt(aa, float64(4.294967296e+09)) != 0 {
		goto R
	}
nE:
	if base.F64_ge(aa, float64(2.251799813685248e+15)) == 0 {
		goto da
	}
	if base.F64_lt(aa, float64(2.251804108652544e+15)) == 0 {
		goto da
	}
	kK = base.I32_trunc_sat_f64_u(base.F64_add(aa, float64(-2.251799813685248e+15)))
nF:
	f4 = base.I64_extend_i32_u(kK) | -2212217395085312
	goto c5
nq:
	um = 9221120237041090560
	goto nr
da:
	G9 = 0
	kI = Fn3674(m, G9, 4)
	a = m.M
	Ha = *(*int32)(unsafe.Add(a, _consts[81]))
	dS = kI + Ha
	un = base.I64_trunc_sat_f64_u(base.F64_abs(aa))
	*(*int64)(unsafe.Add(a, uint32(dS)+8)) = un
	*(*int32)(unsafe.Add(a, uint32(dS))) = base.F64_lt(aa, float64(0))
	if uint64(un) < 4294967296 {
		goto nG
	}
	kJ = 2
nH:
	*(*int32)(unsafe.Add(a, uint32(dS)+4)) = kJ
	kK = kI
	goto nF
nG:
	kJ = 1
	goto nH
nt:
	if base.F64_ge(g, float64(0)) == 0 {
		goto nI
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto nu
	}
nI:
	if base.F64_ge(g, float64(2.251799813685248e+15)) == 0 {
		goto db
	}
	if base.F64_lt(g, float64(2.251804108652544e+15)) == 0 {
		goto db
	}
	kN = base.I32_trunc_sat_f64_u(base.F64_add(g, float64(-2.251799813685248e+15)))
nJ:
	f5 = base.I64_extend_i32_u(kN) | -2212217395085312
	goto c6
ns:
	uo = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(uo) {
		goto nK
	}
	up = uo
nL:
	f5 = up
	goto c6
nK:
	up = 9221120237041090560
	goto nL
db:
	Hb = 0
	kL = Fn3674(m, Hb, 4)
	a = m.M
	Hc = *(*int32)(unsafe.Add(a, _consts[81]))
	dT = kL + Hc
	uq = base.I64_trunc_sat_f64_u(base.F64_abs(g))
	*(*int64)(unsafe.Add(a, uint32(dT)+8)) = uq
	*(*int32)(unsafe.Add(a, uint32(dT))) = base.F64_lt(g, float64(0))
	if uint64(uq) < 4294967296 {
		goto nM
	}
	kM = 2
nN:
	*(*int32)(unsafe.Add(a, uint32(dT)+4)) = kM
	kN = kL
	goto nJ
nM:
	kM = 1
	goto nN
S:
	f6 = ur<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(ab)) | -2251799813685248
	goto c7
nv:
	if base.F64_ge(ab, float64(0)) == 0 {
		goto nO
	}
	if base.F64_lt(ab, float64(4.294967296e+09)) != 0 {
		goto S
	}
nO:
	if base.F64_ge(ab, float64(2.251799813685248e+15)) == 0 {
		goto dc
	}
	if base.F64_lt(ab, float64(2.251804108652544e+15)) == 0 {
		goto dc
	}
	kQ = base.I32_trunc_sat_f64_u(base.F64_add(ab, float64(-2.251799813685248e+15)))
nP:
	f6 = base.I64_extend_i32_u(kQ) | -2212217395085312
	goto c7
nw:
	uu = 9221120237041090560
	goto nx
dc:
	Hd = 0
	kO = Fn3674(m, Hd, 4)
	a = m.M
	He = *(*int32)(unsafe.Add(a, _consts[81]))
	dU = kO + He
	uv = base.I64_trunc_sat_f64_u(base.F64_abs(ab))
	*(*int64)(unsafe.Add(a, uint32(dU)+8)) = uv
	*(*int32)(unsafe.Add(a, uint32(dU))) = base.F64_lt(ab, float64(0))
	if uint64(uv) < 4294967296 {
		goto nQ
	}
	kP = 2
nR:
	*(*int32)(unsafe.Add(a, uint32(dU)+4)) = kP
	kQ = kO
	goto nP
nQ:
	kP = 1
	goto nR
nz:
	if base.F64_ge(s, float64(0)) == 0 {
		goto nS
	}
	if base.F64_lt(s, float64(4.294967296e+09)) != 0 {
		goto nA
	}
nS:
	if base.F64_ge(s, float64(2.251799813685248e+15)) == 0 {
		goto dd
	}
	if base.F64_lt(s, float64(2.251804108652544e+15)) == 0 {
		goto dd
	}
	kT = base.I32_trunc_sat_f64_u(base.F64_add(s, float64(-2.251799813685248e+15)))
nT:
	f7 = base.I64_extend_i32_u(kT) | -2212217395085312
	goto c8
ny:
	uw = base.I64_reinterpret_f64(s)
	if 18444492273895866367 < uint64(uw) {
		goto nU
	}
	ux = uw
nV:
	f7 = ux
	goto c8
nU:
	ux = 9221120237041090560
	goto nV
dd:
	Hf = 0
	kR = Fn3674(m, Hf, 4)
	a = m.M
	Hg = *(*int32)(unsafe.Add(a, _consts[81]))
	dV = kR + Hg
	uy = base.I64_trunc_sat_f64_u(base.F64_abs(s))
	*(*int64)(unsafe.Add(a, uint32(dV)+8)) = uy
	*(*int32)(unsafe.Add(a, uint32(dV))) = base.F64_lt(s, float64(0))
	if uint64(uy) < 4294967296 {
		goto nW
	}
	kS = 2
nX:
	*(*int32)(unsafe.Add(a, uint32(dV)+4)) = kS
	kT = kR
	goto nT
nW:
	kS = 1
	goto nX
nC:
	if base.F64_ge(t, float64(0)) == 0 {
		goto nY
	}
	if base.F64_lt(t, float64(4.294967296e+09)) != 0 {
		goto nD
	}
nY:
	if base.F64_ge(t, float64(2.251799813685248e+15)) == 0 {
		goto de
	}
	if base.F64_lt(t, float64(2.251804108652544e+15)) == 0 {
		goto de
	}
	kW = base.I32_trunc_sat_f64_u(base.F64_add(t, float64(-2.251799813685248e+15)))
nZ:
	f8 = base.I64_extend_i32_u(kW) | -2212217395085312
	goto c9
nB:
	uz = base.I64_reinterpret_f64(t)
	if 18444492273895866367 < uint64(uz) {
		goto n0
	}
	uA = uz
n1:
	f8 = uA
	goto c9
n0:
	uA = 9221120237041090560
	goto n1
de:
	Hh = 0
	kU = Fn3674(m, Hh, 4)
	a = m.M
	Hi = *(*int32)(unsafe.Add(a, _consts[81]))
	dW = kU + Hi
	uB = base.I64_trunc_sat_f64_u(base.F64_abs(t))
	*(*int64)(unsafe.Add(a, uint32(dW)+8)) = uB
	*(*int32)(unsafe.Add(a, uint32(dW))) = base.F64_lt(t, float64(0))
	if uint64(uB) < 4294967296 {
		goto n2
	}
	kV = 2
n3:
	*(*int32)(unsafe.Add(a, uint32(dW)+4)) = kV
	kW = kU
	goto nZ
n2:
	kV = 1
	goto n3
P:
	f9 = uI<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(ac)) | -2251799813685248
	goto c0
na:
	if base.F64_ge(ac, float64(0)) == 0 {
		goto n4
	}
	if base.F64_lt(ac, float64(4.294967296e+09)) != 0 {
		goto P
	}
n4:
	if base.F64_ge(ac, float64(2.251799813685248e+15)) == 0 {
		goto df
	}
	if base.F64_lt(ac, float64(2.251804108652544e+15)) == 0 {
		goto df
	}
	k1 = base.I32_trunc_sat_f64_u(base.F64_add(ac, float64(-2.251799813685248e+15)))
n5:
	f9 = base.I64_extend_i32_u(k1) | -2212217395085312
	goto c0
nb:
	uL = 9221120237041090560
	goto nc
df:
	Hm = 0
	kZ = Fn3674(m, Hm, 4)
	a = m.M
	Hn = *(*int32)(unsafe.Add(a, _consts[81]))
	dX = kZ + Hn
	uM = base.I64_trunc_sat_f64_u(base.F64_abs(ac))
	*(*int64)(unsafe.Add(a, uint32(dX)+8)) = uM
	*(*int32)(unsafe.Add(a, uint32(dX))) = base.F64_lt(ac, float64(0))
	if uint64(uM) < 4294967296 {
		goto n6
	}
	k0 = 2
n7:
	*(*int32)(unsafe.Add(a, uint32(dX)+4)) = k0
	k1 = kZ
	goto n5
n6:
	k0 = 1
	goto n7
ne:
	if base.F64_ge(g, float64(0)) == 0 {
		goto n8
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto nf
	}
n8:
	if base.F64_ge(g, float64(2.251799813685248e+15)) == 0 {
		goto dg
	}
	if base.F64_lt(g, float64(2.251804108652544e+15)) == 0 {
		goto dg
	}
	k4 = base.I32_trunc_sat_f64_u(base.F64_add(g, float64(-2.251799813685248e+15)))
n9:
	ga = base.I64_extend_i32_u(k4) | -2212217395085312
	goto c1
nd:
	uN = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(uN) {
		goto oa
	}
	uO = uN
ob:
	ga = uO
	goto c1
oa:
	uO = 9221120237041090560
	goto ob
dg:
	Ho = 0
	k2 = Fn3674(m, Ho, 4)
	a = m.M
	Hp = *(*int32)(unsafe.Add(a, _consts[81]))
	dY = k2 + Hp
	uP = base.I64_trunc_sat_f64_u(base.F64_abs(g))
	*(*int64)(unsafe.Add(a, uint32(dY)+8)) = uP
	*(*int32)(unsafe.Add(a, uint32(dY))) = base.F64_lt(g, float64(0))
	if uint64(uP) < 4294967296 {
		goto oc
	}
	k3 = 2
od:
	*(*int32)(unsafe.Add(a, uint32(dY)+4)) = k3
	k4 = k2
	goto n9
oc:
	k3 = 1
	goto od
Q:
	gb = uQ<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(ad)) | -2251799813685248
	goto c2
ng:
	if base.F64_ge(ad, float64(0)) == 0 {
		goto oe
	}
	if base.F64_lt(ad, float64(4.294967296e+09)) != 0 {
		goto Q
	}
oe:
	if base.F64_ge(ad, float64(2.251799813685248e+15)) == 0 {
		goto dh
	}
	if base.F64_lt(ad, float64(2.251804108652544e+15)) == 0 {
		goto dh
	}
	k7 = base.I32_trunc_sat_f64_u(base.F64_add(ad, float64(-2.251799813685248e+15)))
of:
	gb = base.I64_extend_i32_u(k7) | -2212217395085312
	goto c2
nh:
	uT = 9221120237041090560
	goto ni
dh:
	Hq = 0
	k5 = Fn3674(m, Hq, 4)
	a = m.M
	Hr = *(*int32)(unsafe.Add(a, _consts[81]))
	dZ = k5 + Hr
	uU = base.I64_trunc_sat_f64_u(base.F64_abs(ad))
	*(*int64)(unsafe.Add(a, uint32(dZ)+8)) = uU
	*(*int32)(unsafe.Add(a, uint32(dZ))) = base.F64_lt(ad, float64(0))
	if uint64(uU) < 4294967296 {
		goto og
	}
	k6 = 2
oh:
	*(*int32)(unsafe.Add(a, uint32(dZ)+4)) = k6
	k7 = k5
	goto of
og:
	k6 = 1
	goto oh
nk:
	if base.F64_ge(u, float64(0)) == 0 {
		goto oi
	}
	if base.F64_lt(u, float64(4.294967296e+09)) != 0 {
		goto nl
	}
oi:
	if base.F64_ge(u, float64(2.251799813685248e+15)) == 0 {
		goto di
	}
	if base.F64_lt(u, float64(2.251804108652544e+15)) == 0 {
		goto di
	}
	la = base.I32_trunc_sat_f64_u(base.F64_add(u, float64(-2.251799813685248e+15)))
oj:
	gc = base.I64_extend_i32_u(la) | -2212217395085312
	goto c3
nj:
	uV = base.I64_reinterpret_f64(u)
	if 18444492273895866367 < uint64(uV) {
		goto ok
	}
	uW = uV
ol:
	gc = uW
	goto c3
ok:
	uW = 9221120237041090560
	goto ol
di:
	Hs = 0
	k8 = Fn3674(m, Hs, 4)
	a = m.M
	Ht = *(*int32)(unsafe.Add(a, _consts[81]))
	d0 = k8 + Ht
	uX = base.I64_trunc_sat_f64_u(base.F64_abs(u))
	*(*int64)(unsafe.Add(a, uint32(d0)+8)) = uX
	*(*int32)(unsafe.Add(a, uint32(d0))) = base.F64_lt(u, float64(0))
	if uint64(uX) < 4294967296 {
		goto om
	}
	k9 = 2
on:
	*(*int32)(unsafe.Add(a, uint32(d0)+4)) = k9
	la = k8
	goto oj
om:
	k9 = 1
	goto on
nn:
	if base.F64_ge(v, float64(0)) == 0 {
		goto oo
	}
	if base.F64_lt(v, float64(4.294967296e+09)) != 0 {
		goto no
	}
oo:
	if base.F64_ge(v, float64(2.251799813685248e+15)) == 0 {
		goto dj
	}
	if base.F64_lt(v, float64(2.251804108652544e+15)) == 0 {
		goto dj
	}
	ld = base.I32_trunc_sat_f64_u(base.F64_add(v, float64(-2.251799813685248e+15)))
op:
	gd = base.I64_extend_i32_u(ld) | -2212217395085312
	goto c4
nm:
	uY = base.I64_reinterpret_f64(v)
	if 18444492273895866367 < uint64(uY) {
		goto oq
	}
	uZ = uY
or:
	gd = uZ
	goto c4
oq:
	uZ = 9221120237041090560
	goto or
dj:
	Hu = 0
	lb = Fn3674(m, Hu, 4)
	a = m.M
	Hv = *(*int32)(unsafe.Add(a, _consts[81]))
	d1 = lb + Hv
	u0 = base.I64_trunc_sat_f64_u(base.F64_abs(v))
	*(*int64)(unsafe.Add(a, uint32(d1)+8)) = u0
	*(*int32)(unsafe.Add(a, uint32(d1))) = base.F64_lt(v, float64(0))
	if uint64(u0) < 4294967296 {
		goto os
	}
	lc = 2
ot:
	*(*int32)(unsafe.Add(a, uint32(d1)+4)) = lc
	ld = lb
	goto op
os:
	lc = 1
	goto ot
m6:
	HA = Fn3696(m, lf, le)
	a = m.M
	ap = HA
	goto m7
mT:
	if base.F64_ge(g, float64(0)) == 0 {
		goto ou
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto mU
	}
ou:
	if base.F64_ge(g, float64(2.251799813685248e+15)) == 0 {
		goto dk
	}
	if base.F64_lt(g, float64(2.251804108652544e+15)) == 0 {
		goto dk
	}
	ll = base.I32_trunc_sat_f64_u(base.F64_add(g, float64(-2.251799813685248e+15)))
ov:
	gg = base.I64_extend_i32_u(ll) | -2212217395085312
	goto cU
mS:
	u9 = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(u9) {
		goto ow
	}
	va = u9
ox:
	gg = va
	goto cU
ow:
	va = 9221120237041090560
	goto ox
dk:
	HF = 0
	lj = Fn3674(m, HF, 4)
	a = m.M
	HG = *(*int32)(unsafe.Add(a, _consts[81]))
	d3 = lj + HG
	vb = base.I64_trunc_sat_f64_u(base.F64_abs(g))
	*(*int64)(unsafe.Add(a, uint32(d3)+8)) = vb
	*(*int32)(unsafe.Add(a, uint32(d3))) = base.F64_lt(g, float64(0))
	if uint64(vb) < 4294967296 {
		goto oy
	}
	lk = 2
oz:
	*(*int32)(unsafe.Add(a, uint32(d3)+4)) = lk
	ll = lj
	goto ov
oy:
	lk = 1
	goto oz
O:
	gh = vc<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(ae)) | -2251799813685248
	goto cV
mV:
	if base.F64_ge(ae, float64(0)) == 0 {
		goto oA
	}
	if base.F64_lt(ae, float64(4.294967296e+09)) != 0 {
		goto O
	}
oA:
	if base.F64_ge(ae, float64(2.251799813685248e+15)) == 0 {
		goto dl
	}
	if base.F64_lt(ae, float64(2.251804108652544e+15)) == 0 {
		goto dl
	}
	lo = base.I32_trunc_sat_f64_u(base.F64_add(ae, float64(-2.251799813685248e+15)))
oB:
	gh = base.I64_extend_i32_u(lo) | -2212217395085312
	goto cV
mW:
	vf = 9221120237041090560
	goto mX
dl:
	HH = 0
	lm = Fn3674(m, HH, 4)
	a = m.M
	HI = *(*int32)(unsafe.Add(a, _consts[81]))
	d4 = lm + HI
	vg = base.I64_trunc_sat_f64_u(base.F64_abs(ae))
	*(*int64)(unsafe.Add(a, uint32(d4)+8)) = vg
	*(*int32)(unsafe.Add(a, uint32(d4))) = base.F64_lt(ae, float64(0))
	if uint64(vg) < 4294967296 {
		goto oC
	}
	ln = 2
oD:
	*(*int32)(unsafe.Add(a, uint32(d4)+4)) = ln
	lo = lm
	goto oB
oC:
	ln = 1
	goto oD
mZ:
	if base.F64_ge(w, float64(0)) == 0 {
		goto oE
	}
	if base.F64_lt(w, float64(4.294967296e+09)) != 0 {
		goto m0
	}
oE:
	if base.F64_ge(w, float64(2.251799813685248e+15)) == 0 {
		goto dm
	}
	if base.F64_lt(w, float64(2.251804108652544e+15)) == 0 {
		goto dm
	}
	lr = base.I32_trunc_sat_f64_u(base.F64_add(w, float64(-2.251799813685248e+15)))
oF:
	gi = base.I64_extend_i32_u(lr) | -2212217395085312
	goto cW
mY:
	vh = base.I64_reinterpret_f64(w)
	if 18444492273895866367 < uint64(vh) {
		goto oG
	}
	vi = vh
oH:
	gi = vi
	goto cW
oG:
	vi = 9221120237041090560
	goto oH
dm:
	HJ = 0
	lp = Fn3674(m, HJ, 4)
	a = m.M
	HK = *(*int32)(unsafe.Add(a, _consts[81]))
	d5 = lp + HK
	vj = base.I64_trunc_sat_f64_u(base.F64_abs(w))
	*(*int64)(unsafe.Add(a, uint32(d5)+8)) = vj
	*(*int32)(unsafe.Add(a, uint32(d5))) = base.F64_lt(w, float64(0))
	if uint64(vj) < 4294967296 {
		goto oI
	}
	lq = 2
oJ:
	*(*int32)(unsafe.Add(a, uint32(d5)+4)) = lq
	lr = lp
	goto oF
oI:
	lq = 1
	goto oJ
m2:
	if base.F64_ge(x, float64(0)) == 0 {
		goto oK
	}
	if base.F64_lt(x, float64(4.294967296e+09)) != 0 {
		goto m3
	}
oK:
	if base.F64_ge(x, float64(2.251799813685248e+15)) == 0 {
		goto dn
	}
	if base.F64_lt(x, float64(2.251804108652544e+15)) == 0 {
		goto dn
	}
	lu = base.I32_trunc_sat_f64_u(base.F64_add(x, float64(-2.251799813685248e+15)))
oL:
	gj = base.I64_extend_i32_u(lu) | -2212217395085312
	goto cX
m1:
	vk = base.I64_reinterpret_f64(x)
	if 18444492273895866367 < uint64(vk) {
		goto oM
	}
	vl = vk
oN:
	gj = vl
	goto cX
oM:
	vl = 9221120237041090560
	goto oN
dn:
	HL = 0
	ls = Fn3674(m, HL, 4)
	a = m.M
	HM = *(*int32)(unsafe.Add(a, _consts[81]))
	d6 = ls + HM
	vm = base.I64_trunc_sat_f64_u(base.F64_abs(x))
	*(*int64)(unsafe.Add(a, uint32(d6)+8)) = vm
	*(*int32)(unsafe.Add(a, uint32(d6))) = base.F64_lt(x, float64(0))
	if uint64(vm) < 4294967296 {
		goto oO
	}
	lt = 2
oP:
	*(*int32)(unsafe.Add(a, uint32(d6)+4)) = lt
	lu = ls
	goto oL
oO:
	lt = 1
	goto oP
L:
	RE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = RE
	RF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = RF
	RG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = RG
	RH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = RH
	Fn3806(m, b+11408, b+3288, 155672, 1194344)
	a = m.M
	HR = m.ExcPending
	if HR != 0 {
		goto a
	}
	vq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = vq
	RI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = RI
	if vq == 1 {
		lw = b + 9312
		goto oQ
	}
	RJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = RJ
	RK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = RK
	Fn1523(m, b+11408, b+3272)
	a = m.M
	HS = m.ExcPending
	if HS != 0 {
		goto a
	}
	lw = b + 11408
oQ:
	bw = *(*float64)(unsafe.Add(a, uint32(lw)))
	if base.F64_lt(base.F64_abs(bw), float64(9.223372036854776e+18)) == 0 {
		goto oR
	}
	ly = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bw))
oS:
	RL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	if RL == 1 {
		lz = b + 8976
		goto oT
	}
	RM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = RM
	RN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = RN
	Fn1523(m, b+11392, b+3256)
	a = m.M
	HT = m.ExcPending
	if HT != 0 {
		goto a
	}
	lz = b + 11392
oT:
	bx = *(*float64)(unsafe.Add(a, uint32(lz)))
	if base.F64_lt(base.F64_abs(bx), float64(9.223372036854776e+18)) == 0 {
		goto oU
	}
	lB = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bx))
oV:
	if lB&ly == 0 {
		goto oW
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = 0
	goto d
mI:
	lv = base.I32_wrap_i64(vp)
	if lv&-129 != 67 {
		goto oX
	}
	if bX&127 == 67 {
		goto oY
	}
oX:
	if lv != bX {
		goto d
	}
	if base.I32_trunc_sat_f64_u(CJ) == base.I32_trunc_sat_f64_u(hG) {
		goto L
	}
	goto d
oY:
	RA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = RA
	RB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = RB
	RC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = RC
	RD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = RD
	HQ = Fn3787(m, b+3320, b+3304)
	a = m.M
	if HQ == 0 {
		goto d
	}
	goto L
oR:
	if 9218868437227405311 < base.I64_reinterpret_f64(bw)&9223372036854775807 {
		lx = 0
		goto oZ
	}
	CK = float64(4.294967296e+09)
	hH = base.F64_copysign(base.F64_sub(bw, base.F64_mul(base.F64_trunc(base.F64_mul(bw, float64(2.3283064365386963e-10))), CK)), bw)
	if base.F64_lt(hH, float64(0)) != 0 {
		goto o0
	}
	CL = hH
o1:
	lx = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(CL))
oZ:
	ly = lx
	goto oS
o0:
	CL = base.F64_add(hH, CK)
	goto o1
oU:
	if 9218868437227405311 < base.I64_reinterpret_f64(bx)&9223372036854775807 {
		lA = 0
		goto o2
	}
	CM = float64(4.294967296e+09)
	hI = base.F64_copysign(base.F64_sub(bx, base.F64_mul(base.F64_trunc(base.F64_mul(bx, float64(2.3283064365386963e-10))), CM)), bx)
	if base.F64_lt(hI, float64(0)) != 0 {
		goto o3
	}
	CN = hI
o4:
	lA = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(CN))
o2:
	lB = lA
	goto oV
o3:
	CN = base.F64_add(hI, CM)
	goto o4
oW:
	RO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = RO
	RP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = RP
	Fn3806(m, b+11408, b+3240, 141608, 1194416)
	a = m.M
	HU = m.ExcPending
	if HU != 0 {
		goto a
	}
	gk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = gk
	vr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = vr
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = vr
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = gk
	if gk == 1 {
		lC = b + 9280
		goto o5
	}
	RQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = RQ
	RR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = RR
	Fn1523(m, b+11408, b+3224)
	a = m.M
	HV = m.ExcPending
	if HV != 0 {
		goto a
	}
	lC = b + 11408
o5:
	by = *(*float64)(unsafe.Add(a, uint32(lC)))
	if base.F64_lt(base.F64_abs(by), float64(9.223372036854776e+18)) == 0 {
		goto o6
	}
	lE = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(by))
o7:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = 1
	lF = lE & -536870913
	bz = base.F64_convert_i32_s(lF)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = bz
	if lF != 0 {
		d7 = b + 8928
		goto o8
	}
	if base.F64_lt(base.F64_abs(bz), float64(9.223372036854776e+18)) != 0 {
		CT = float64(0)
		goto o9
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(bz)&9223372036854775807 {
		lG = 0
		goto pa
	}
	CQ = float64(4.294967296e+09)
	hK = base.F64_copysign(base.F64_sub(bz, base.F64_mul(base.F64_trunc(base.F64_mul(bz, float64(2.3283064365386963e-10))), CQ)), bz)
	if base.F64_lt(hK, float64(0)) != 0 {
		goto pb
	}
	CR = hK
pc:
	lG = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(CR))
pa:
	if lG&536870912 != 0 {
		goto pd
	}
	CS = float64(0)
pe:
	CT = CS
o9:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = CT
	d7 = b + 9248
o8:
	gl = *(*int64)(unsafe.Add(a, uint32(d7)+8))
	vs = *(*int64)(unsafe.Add(a, uint32(d7)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = vs
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = gl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = vs
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = gl
	if gl != 1 {
		goto pf
	}
	Y7 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	if base.F64_eq(Y7, float64(0)) != 0 {
		goto d
	}
pf:
	RS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = RS
	RT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = RT
	Fn537(m, b+11408, l1, b+3208)
	a = m.M
	HW = m.ExcPending
	if HW != 0 {
		goto a
	}
	vt = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = vt
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = d
	vu = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[70]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = vt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = vu
	Y8 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[71])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = Y8
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = d
	vv = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[68]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = vv
	Y9 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[69])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = Y9
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = vu
	RU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = RU
	RV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = RV
	RW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = RW
	RX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	RY = *(*int64)(unsafe.Add(a, uint32(l3)))
	RZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = RZ
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = vv
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = RY
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = RX
	Fn538(m, b+11408, l1, b+3192, b+3176, b+3160, b+3144)
	a = m.M
	HX = m.ExcPending
	if HX != 0 {
		goto a
	}
	R0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = R0
	R1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = R1
	R2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = R2
	R3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = R3
	Fn889(m, b+11408, l1, b+3128, b+3112)
	a = m.M
	HY = m.ExcPending
	if HY != 0 {
		goto a
	}
	R4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = R4
	R5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(l3))) = R5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = d
	R6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = R6
	R7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = R7
	R8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = R8
	R9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = R9
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[549]))))
	CU = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[550])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = CU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = base.I64_extend_i32_u(d8) & 255
	Sa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = Sa
	Sb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = Sb
	Fn3806(m, b+11408, b+3096, 91560, 1194488)
	a = m.M
	HZ = m.ExcPending
	if HZ != 0 {
		goto a
	}
	vw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = vw
	vx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = vx
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = vx
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = vw
	Fn3806(m, b+11408, b+3080, 149152, 1194560)
	a = m.M
	H0 = m.ExcPending
	if H0 != 0 {
		goto a
	}
	vy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = vy
	vz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = vz
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = vz
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = vy
	Fn3806(m, b+11408, b+3064, 155504, 1194632)
	a = m.M
	H1 = m.ExcPending
	if H1 != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = bK
	gm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = gm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = gm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = gm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = bK
	if 1 < uint64(bK+-1) {
		goto pg
	}
	CV = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	CW = float64(0)
	if base.F64_gt(CV, CW)|base.F64_lt(CV, CW) == 1 {
		goto do
	}
T:
	vE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[551]))) = vE
	vF = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[552]))) = vF
	Ss = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = Ss
	St = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = St
	Su = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = Su
	Sv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = Sv
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = vE
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = vF
	Fn256(m, b+11408, l1, b+2920, b+2904, b+2888)
	a = m.M
	H8 = m.ExcPending
	if H8 != 0 {
		goto a
	}
	gn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = gn
	Sw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = Sw
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 37
	hM = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[491])))
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[492]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = base.I64_extend_i32_u(bY)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = hM
	CZ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	if gn != 1 {
		goto ph
	}
	if bY != 1 {
		goto k
	}
	if base.F64_ne(CZ, hM) != 0 {
		goto k
	}
e:
	Tt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = Tt
	Tu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = Tu
pi:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = 0
	hU = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[491])))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[492]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = base.I64_extend_i32_u(b0)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = hU
	Di = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	vY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	if vY != 1 {
		goto pj
	}
	if b0 != 1 {
		goto g
	}
	if base.F64_ne(Di, hU) != 0 {
		goto g
	}
dp:
	goto mG
o6:
	if 9218868437227405311 < base.I64_reinterpret_f64(by)&9223372036854775807 {
		lD = 0
		goto pk
	}
	CO = float64(4.294967296e+09)
	hJ = base.F64_copysign(base.F64_sub(by, base.F64_mul(base.F64_trunc(base.F64_mul(by, float64(2.3283064365386963e-10))), CO)), by)
	if base.F64_lt(hJ, float64(0)) != 0 {
		goto pl
	}
	CP = hJ
pm:
	lD = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(CP))
pk:
	lE = lD
	goto o7
pl:
	CP = base.F64_add(hJ, CO)
	goto pm
pb:
	CR = base.F64_add(hK, CQ)
	goto pc
pd:
	CS = float64(5.36870912e+08)
	goto pe
l:
	vN = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = vN
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3808)))
	hT = *(*float64)(unsafe.Add(a, uint32(c)+3800))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = hT
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*float64)(unsafe.Add(a, uint32(c)+3800)) = CU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = vN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = base.I64_extend_i32_u(ea) & 255
	*(*uint8)(unsafe.Add(a, uint32(c)+3808)) = uint8(d8)
	if uint32(d8&255) < 3 {
		goto pn
	}
	Fn3723(m, l1)
	a = m.M
pn:
	lX = ea & 255
	if lX == 7 {
		goto po
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = 4607182418800017408
pp:
	vO = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = vO
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = d
	gq = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3808)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = vO
	Df = *(*float64)(unsafe.Add(a, uint32(c)+3800))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = d
	if gq != 7 {
		goto dq
	}
	if base.I32_trunc_sat_f64_u(Df) != 0 {
		goto dq
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+3808)) = uint8(ea)
	*(*float64)(unsafe.Add(a, uint32(c)+3800)) = hT
	lZ = b + 9232
	if uint32(lX) < 3 {
		bJ = lZ
		goto U
	}
	Fn3723(m, l1)
	a = m.M
	bJ = lZ
U:
	Tr = *(*int64)(unsafe.Add(a, uint32(bJ)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = Tr
	Ts = *(*int64)(unsafe.Add(a, uint32(bJ)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = Ts
	goto e
pq:
	Fn3694(m, 42, 85048)
	a = m.M
	In = m.ExcPending
	if In != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
pr:
	Fn3694(m, 42, 85048)
	a = m.M
	Im = m.ExcPending
	if Im != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
do:
	Se = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = Se
	Sf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = Sf
	Sg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = Sg
	Sh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = Sh
	Fn226(m, b+9296, l1, b+3032, b+3016)
	a = m.M
	H3 = m.ExcPending
	if H3 != 0 {
		goto a
	}
	H4 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	if H4 == 0 {
		goto pr
	}
	vA = 4676900252094038016
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[553]))) = vA
	vB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[554]))) = vB
	Si = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = Si
	Sj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = Sj
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = vA
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = vB
	Fn1777(m, b+11408, b+3000, b+2984, -1554927784)
	a = m.M
	H5 = m.ExcPending
	if H5 != 0 {
		goto a
	}
	vC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = vC
	Sk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = Sk
	if vC == 1 {
		lH = b + 9008
		goto ps
	}
	Sl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = Sl
	Sm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = Sm
	Fn1523(m, b+11392, b+2968)
	a = m.M
	H6 = m.ExcPending
	if H6 != 0 {
		goto a
	}
	lH = b + 11392
ps:
	bA = *(*float64)(unsafe.Add(a, uint32(lH)))
	if base.F64_lt(base.F64_abs(bA), float64(9.223372036854776e+18)) == 0 {
		goto pt
	}
	lJ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bA))
pu:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[555]))) = base.F64_convert_i32_s(lJ | 256)
	vD = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[556]))) = vD
	Sn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = Sn
	So = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = So
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = vD
	Sp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[555])))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = Sp
	Fn1559(m, b+11408, b+2952, 48512, b+2936, 1194704, 1)
	a = m.M
	H7 = m.ExcPending
	if H7 != 0 {
		goto a
	}
	Sq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = Sq
	Sr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = Sr
	goto T
pg:
	if bK == 0 {
		goto T
	}
	Sc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = Sc
	Sd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = Sd
	H2 = Fn3680(m, b+3048)
	a = m.M
	if H2 == 0 {
		goto T
	}
	goto do
pt:
	if 9218868437227405311 < base.I64_reinterpret_f64(bA)&9223372036854775807 {
		lI = 0
		goto pv
	}
	CX = float64(4.294967296e+09)
	hL = base.F64_copysign(base.F64_sub(bA, base.F64_mul(base.F64_trunc(base.F64_mul(bA, float64(2.3283064365386963e-10))), CX)), bA)
	if base.F64_lt(hL, float64(0)) != 0 {
		goto pw
	}
	CY = hL
px:
	lI = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(CY))
pv:
	lJ = lI
	goto pu
pw:
	CY = base.F64_add(hL, CX)
	goto px
k:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = 37
	hN = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[67])))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[66]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = base.I64_extend_i32_u(bZ)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = hN
	C0 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	vG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	if vG != 1 {
		goto py
	}
	if bZ != 1 {
		goto m
	}
	if base.F64_ne(C0, hN) != 0 {
		goto m
	}
	goto e
ph:
	lK = base.I32_wrap_i64(gn)
	if lK&-129 != 67 {
		goto pz
	}
	if bY&127 == 67 {
		goto pA
	}
pz:
	if lK != bY {
		goto k
	}
	if base.I32_trunc_sat_f64_u(CZ) != base.I32_trunc_sat_f64_u(hM) {
		goto k
	}
	goto e
pA:
	Sx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = Sx
	Sy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = Sy
	Sz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = Sz
	SA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = SA
	H9 = Fn3787(m, b+2872, b+2856)
	a = m.M
	if H9 != 0 {
		goto e
	}
	goto k
m:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[64]))))
	hO = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[65])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = hO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = base.I64_extend_i32_u(d9) & 255
	if 1 < uint32((d9+-1)&255) {
		goto pB
	}
	C1 = float64(0)
	if base.F64_gt(hO, C1)|base.F64_lt(hO, C1) == 1 {
		goto dr
	}
	goto l
py:
	lL = base.I32_wrap_i64(vG)
	if lL&-129 != 67 {
		goto pC
	}
	if bZ&127 == 67 {
		goto pD
	}
pC:
	if lL != bZ {
		goto m
	}
	if base.I32_trunc_sat_f64_u(C0) != base.I32_trunc_sat_f64_u(hN) {
		goto m
	}
	goto e
pD:
	SB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = SB
	SC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = SC
	SD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = SD
	SE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = SE
	Ia = Fn3787(m, b+2840, b+2824)
	a = m.M
	if Ia != 0 {
		goto e
	}
	goto m
dr:
	vH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	if 1 < uint64(vH+-1) {
		goto pE
	}
	C2 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	C3 = float64(0)
	if base.F64_gt(C2, C3)|base.F64_lt(C2, C3) == 1 {
		goto l
	}
ds:
	Id = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	if Id == 0 {
		goto pq
	}
	vI = 4684588862029168640
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[557]))) = vI
	vJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[558]))) = vJ
	SJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = SJ
	SK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = SK
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = vI
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = vJ
	Fn1777(m, b+11408, b+2776, b+2760, 118560404)
	a = m.M
	Ie = m.ExcPending
	if Ie != 0 {
		goto a
	}
	vK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = vK
	SL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = SL
	if vK == 1 {
		lM = b + 9008
		goto pF
	}
	SM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = SM
	SN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = SN
	Fn1523(m, b+11392, b+2744)
	a = m.M
	If = m.ExcPending
	if If != 0 {
		goto a
	}
	lM = b + 11392
pF:
	bB = *(*float64)(unsafe.Add(a, uint32(lM)))
	if base.F64_lt(base.F64_abs(bB), float64(9.223372036854776e+18)) == 0 {
		goto pG
	}
	lO = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bB))
pH:
	gp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	Ig = base.B2i32(gp == 1)
	if gp == 1 {
		lP = b + 9200
		goto pI
	}
	SO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = SO
	SP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = SP
	Fn1523(m, b+8688, b+2728)
	a = m.M
	Ih = m.ExcPending
	if Ih != 0 {
		goto a
	}
	lP = b + 8688
pI:
	bC = *(*float64)(unsafe.Add(a, uint32(lP)))
	if base.F64_lt(base.F64_abs(bC), float64(9.223372036854776e+18)) == 0 {
		goto pJ
	}
	lR = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bC))
pK:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[559]))) = base.F64_convert_i32_s(lR | lO)
	vL = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[560]))) = vL
	SQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = SQ
	SR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = SR
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = vL
	SS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[559])))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = SS
	Fn1559(m, b+11408, b+2712, 155672, b+2696, 1194776, 1)
	a = m.M
	Ii = m.ExcPending
	if Ii != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = d
	vM = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[80]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = vM
	C8 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[561])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = C8
	if vM == 1 {
		bp = C8
		goto pL
	}
	ST = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = ST
	SU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = SU
	Fn1523(m, b+11408, b+2680)
	a = m.M
	Ij = m.ExcPending
	if Ij != 0 {
		goto a
	}
	Za = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	bp = Za
pL:
	if base.F64_lt(base.F64_abs(bp), float64(9.223372036854776e+18)) == 0 {
		goto pM
	}
	lT = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bp))
pN:
	if gp == 1 {
		lU = b + 9200
		goto pO
	}
	SV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = SV
	SW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = SW
	Fn1523(m, b+11392, b+2664)
	a = m.M
	Ik = m.ExcPending
	if Ik != 0 {
		goto a
	}
	lU = b + 11392
pO:
	bD = *(*float64)(unsafe.Add(a, uint32(lU)))
	if base.F64_lt(base.F64_abs(bD), float64(9.223372036854776e+18)) == 0 {
		goto pP
	}
	lW = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bD))
pQ:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = 1
	Dd = base.F64_convert_i32_s(lW | lT)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = Dd
	Il = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[80]))) = uint8(Il)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[561]))) = Dd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = d
	SX = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[562]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = SX
	Zb = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[563])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = Zb
	goto pi
pB:
	if d9&255 == 0 {
		goto l
	}
	SF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = SF
	SG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = SG
	Ib = Fn3680(m, b+2808)
	a = m.M
	if Ib == 0 {
		goto l
	}
	goto dr
pE:
	if vH == 0 {
		goto ds
	}
	SH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = SH
	SI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = SI
	Ic = Fn3680(m, b+2792)
	a = m.M
	if Ic != 0 {
		goto l
	}
	goto ds
pG:
	if 9218868437227405311 < base.I64_reinterpret_f64(bB)&9223372036854775807 {
		lN = 0
		goto pR
	}
	C4 = float64(4.294967296e+09)
	hP = base.F64_copysign(base.F64_sub(bB, base.F64_mul(base.F64_trunc(base.F64_mul(bB, float64(2.3283064365386963e-10))), C4)), bB)
	if base.F64_lt(hP, float64(0)) != 0 {
		goto pS
	}
	C5 = hP
pT:
	lN = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(C5))
pR:
	lO = lN
	goto pH
pS:
	C5 = base.F64_add(hP, C4)
	goto pT
pJ:
	if 9218868437227405311 < base.I64_reinterpret_f64(bC)&9223372036854775807 {
		lQ = 0
		goto pU
	}
	C6 = float64(4.294967296e+09)
	hQ = base.F64_copysign(base.F64_sub(bC, base.F64_mul(base.F64_trunc(base.F64_mul(bC, float64(2.3283064365386963e-10))), C6)), bC)
	if base.F64_lt(hQ, float64(0)) != 0 {
		goto pV
	}
	C7 = hQ
pW:
	lQ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(C7))
pU:
	lR = lQ
	goto pK
pV:
	C7 = base.F64_add(hQ, C6)
	goto pW
pM:
	if 9218868437227405311 < base.I64_reinterpret_f64(bp)&9223372036854775807 {
		lS = 0
		goto pX
	}
	C9 = float64(4.294967296e+09)
	hR = base.F64_copysign(base.F64_sub(bp, base.F64_mul(base.F64_trunc(base.F64_mul(bp, float64(2.3283064365386963e-10))), C9)), bp)
	if base.F64_lt(hR, float64(0)) != 0 {
		goto pY
	}
	Da = hR
pZ:
	lS = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(Da))
pX:
	lT = lS
	goto pN
pY:
	Da = base.F64_add(hR, C9)
	goto pZ
pP:
	if 9218868437227405311 < base.I64_reinterpret_f64(bD)&9223372036854775807 {
		lV = 0
		goto p0
	}
	Db = float64(4.294967296e+09)
	hS = base.F64_copysign(base.F64_sub(bD, base.F64_mul(base.F64_trunc(base.F64_mul(bD, float64(2.3283064365386963e-10))), Db)), bD)
	if base.F64_lt(hS, float64(0)) != 0 {
		goto p1
	}
	Dc = hS
p2:
	lV = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(Dc))
p0:
	lW = lV
	goto pQ
p1:
	Dc = base.F64_add(hS, Db)
	goto p2
po:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = 2
	lY = base.I32_trunc_sat_f64_u(hT)
	if lY != 0 {
		goto p3
	}
	De = float64(0)
p4:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = De
	if lY == 0 {
		goto e
	}
	goto pp
p3:
	De = float64(1)
	goto p4
dq:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = Df
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = gq
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = gq
	SY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = SY
	Fn3806(m, b+11408, b+2648, 88560, 1194848)
	a = m.M
	Io = m.ExcPending
	if Io != 0 {
		goto a
	}
	vP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = vP
	SZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = SZ
	if base.I32_wrap_i64(vP) != 6 {
		goto p5
	}
	S0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = S0
	S1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = S1
	Fn1927(m, b+7376, b+2552)
	a = m.M
	vQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[564])))
	if 1 < uint64(vQ+-1) {
		goto p6
	}
	Dg = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[565])))
	Dh = float64(0)
	if base.F64_gt(Dg, Dh)|base.F64_lt(Dg, Dh) == 1 {
		goto dt
	}
du:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = d
	vX = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3808)))
	Ze = *(*float64)(unsafe.Add(a, uint32(c)+3800))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = Ze
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = vX
	Ti = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = Ti
	Tj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = Tj
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = vX
	Tk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = Tk
	Tl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = Tl
	Tm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = Tm
	Fn1947(m, b+11408, b+2440, b+2424, b+2408)
	a = m.M
	Iu = m.ExcPending
	if Iu != 0 {
		goto a
	}
	Tn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = Tn
	To = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = To
p7:
	Tp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = Tp
	Tq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = Tq
	bJ = b + 9152
	goto U
p5:
	vU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = vU
	vV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = vV
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = vV
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = vU
	Fn3806(m, b+11408, b+2632, 26592, 1675664)
	a = m.M
	Is = m.ExcPending
	if Is != 0 {
		goto a
	}
	gt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = gu
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = gt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = gu
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = 37
	Zd = *(*float64)(unsafe.Add(a, uint32(c)+3800))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = Zd
	vW = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3808)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = vW
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = gt
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = gu
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = vW
	Tb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = Tb
	Tc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = Tc
	Td = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = Td
	Te = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = Te
	Tf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = Tf
	Fn2469(m, b+11408, b+2616, b+2600, b+2584, b+2568)
	a = m.M
	It = m.ExcPending
	if It != 0 {
		goto a
	}
	Tg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = Tg
	Th = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = Th
	bJ = b + 9152
	goto U
dt:
	vR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = vR
	vS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = vS
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = vS
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = vR
	Fn3806(m, b+11408, b+2520, 26592, 1194920)
	a = m.M
	Iq = m.ExcPending
	if Iq != 0 {
		goto a
	}
	gr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = gs
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = gr
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = gs
	vT = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3808)))
	Zc = *(*float64)(unsafe.Add(a, uint32(c)+3800))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = Zc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = vT
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = gs
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = gr
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = vT
	S4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = S4
	S5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = S5
	S6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = S6
	S7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = S7
	S8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = S8
	Fn2469(m, b+11408, b+2504, b+2488, b+2472, b+2456)
	a = m.M
	Ir = m.ExcPending
	if Ir != 0 {
		goto a
	}
	S9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = S9
	Ta = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = Ta
	goto p7
p6:
	if vQ == 0 {
		goto du
	}
	S2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[564])))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = S2
	S3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[565])))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = S3
	Ip = Fn3680(m, b+2536)
	a = m.M
	if Ip == 0 {
		goto du
	}
	goto dt
pj:
	l5 = base.I32_wrap_i64(vY)
	if l5&-129 != 67 {
		goto p8
	}
	if b0&127 == 67 {
		goto p9
	}
p8:
	if l5 != b0 {
		goto g
	}
	if base.I32_trunc_sat_f64_u(Di) != base.I32_trunc_sat_f64_u(hU) {
		goto g
	}
	goto dp
p9:
	Tv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = Tv
	Tw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = Tw
	Tx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = Tx
	Ty = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = Ty
	Iv = Fn3787(m, b+2392, b+2376)
	a = m.M
	if Iv == 0 {
		goto g
	}
	goto dp
j:
	TY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = TY
	TZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l4))) = TZ
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = 37
	T0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = T0
	gv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = gv
	hW = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[87])))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[86]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = base.I64_extend_i32_u(b2)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = hW
	Dk = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	if gv != 1 {
		goto qa
	}
	if b2 != 1 {
		goto t
	}
	if base.F64_eq(Dk, hW) != 0 {
		goto h
	}
t:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 37
	hX = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[63])))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[62]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = base.I64_extend_i32_u(b3)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = hX
	Dl = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	wa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	if wa != 1 {
		goto qb
	}
	if b3 != 1 {
		goto u
	}
	if base.F64_eq(Dl, hX) != 0 {
		goto h
	}
u:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = 37
	hY = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[563])))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[562]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = base.I64_extend_i32_u(b4)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = hY
	Dm = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	wb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	if wb != 1 {
		goto qc
	}
	if b4 != 1 {
		goto v
	}
	if base.F64_eq(Dm, hY) != 0 {
		goto V
	}
v:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = 37
	hZ = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[67])))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[66]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = base.I64_extend_i32_u(b5)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = hZ
	Dn = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	wc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	if wc != 1 {
		goto qd
	}
	if b5 != 1 {
		goto n
	}
	if base.F64_ne(Dn, hZ) != 0 {
		goto n
	}
w:
	Ux = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = Ux
	Uy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = Uy
	Fn537(m, b+11408, l1, b+1848)
	a = m.M
	IP = m.ExcPending
	if IP != 0 {
		goto a
	}
	wi = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = wi
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	wj = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[70]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = wi
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = wj
	Zl = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[71])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = Zl
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	wk = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[68]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = wk
	Zm = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[69])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = Zm
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = wj
	Uz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = Uz
	UA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = UA
	UB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = UB
	UC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	UD = *(*int64)(unsafe.Add(a, uint32(l3)))
	UE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = UE
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = wk
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = UD
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = UC
	Fn1280(m, b+11408, l1, b+1832, b+1816, b+1800, b+1784)
	a = m.M
	IQ = m.ExcPending
	if IQ != 0 {
		goto a
	}
	UF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = UF
	UG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = UG
	UH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = UH
	UI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = UI
	Fn889(m, b+11408, l1, b+1768, b+1752)
	a = m.M
	IR = m.ExcPending
	if IR != 0 {
		goto a
	}
	UJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = UJ
	gw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = gw
	if gw == 1 {
		mh = b + 9216
		goto qe
	}
	UK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = UK
	UL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = UL
	Fn1523(m, b+11408, b+1736)
	a = m.M
	IS = m.ExcPending
	if IS != 0 {
		goto a
	}
	mh = b + 11408
qe:
	bF = *(*float64)(unsafe.Add(a, uint32(mh)))
	if base.F64_lt(base.F64_abs(bF), float64(9.223372036854776e+18)) == 0 {
		goto qf
	}
	mj = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bF))
qg:
	if mj&127 == 0 {
		goto qh
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = d
	Zn = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[61]))) = Zn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 37
	wl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[60]))) = uint8(wl)
	if 2 < uint32(base.I32_wrap_i64(wl)) {
		goto dv
	}
W:
	wn = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = wn
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	UO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = UO
	UP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = UP
	UQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = UQ
	UR = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = UR
	US = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[566]))))
	Zp = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[567])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = Zp
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = US
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = wn
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[56]))))
	h6 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[57])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = h6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = base.I64_extend_i32_u(eb) & 255
	mo = 1
	if uint32(mo) < uint32((eb+-1)&255) {
		goto qi
	}
	Dy = float64(0)
	ec = base.F64_gt(h6, Dy) | base.F64_lt(h6, Dy) ^ 1
dw:
	wo = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = wo
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = base.F64_convert_i32_u(ec)
	UV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = UV
	UW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = UW
	UX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = UX
	UY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = UY
	UZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = UZ
	U0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = U0
	U1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = U1
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = wo
	Fn663(m, b+11408, l1, b+1688, b+1672, b+1656, b+1640)
	a = m.M
	IV = m.ExcPending
	if IV != 0 {
		goto a
	}
	goto c
mF:
	l6 = base.I32_wrap_i64(v0)
	if l6&-129 != 67 {
		goto qj
	}
	if b1&127 == 67 {
		goto qk
	}
qj:
	if l6 != b1 {
		goto j
	}
	if base.I32_trunc_sat_f64_u(Dj) == base.I32_trunc_sat_f64_u(hV) {
		goto cM
	}
	goto j
qk:
	TC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = TC
	TD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = TD
	TE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = TE
	TF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = TF
	Ix = Fn3787(m, b+2328, b+2312)
	a = m.M
	if Ix == 0 {
		goto j
	}
	goto cM
qa:
	l7 = base.I32_wrap_i64(gv)
	if l7&-129 != 67 {
		goto ql
	}
	if b2&127 == 67 {
		goto qm
	}
ql:
	if l7 != b2 {
		goto t
	}
	if base.I32_trunc_sat_f64_u(Dk) != base.I32_trunc_sat_f64_u(hW) {
		goto t
	}
	goto h
qm:
	T1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = T1
	T2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = T2
	T3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = T3
	T4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = T4
	ID = Fn3787(m, b+2088, b+2072)
	a = m.M
	if ID != 0 {
		goto h
	}
	goto t
qb:
	l8 = base.I32_wrap_i64(wa)
	if l8&-129 != 67 {
		goto qn
	}
	if b3&127 == 67 {
		goto qo
	}
qn:
	if l8 != b3 {
		goto u
	}
	if base.I32_trunc_sat_f64_u(Dl) == base.I32_trunc_sat_f64_u(hX) {
		goto h
	}
	goto u
qo:
	T5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = T5
	T6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = T6
	T7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = T7
	T8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = T8
	IE = Fn3787(m, b+2056, b+2040)
	a = m.M
	if IE != 0 {
		goto h
	}
	goto u
o:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	wp = int64(*(*uint8)(unsafe.Add(a, uint32(c)+912)))
	Zq = *(*float64)(unsafe.Add(a, uint32(c)+904))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = Zq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = wp
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = wp
	U2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = U2
	Fn3806(m, b+11408, b+1528, 85768, 1194992)
	a = m.M
	IW = m.ExcPending
	if IW != 0 {
		goto a
	}
	wq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = wq
	U3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = U3
	if base.I32_wrap_i64(wq) != 7 {
		goto qp
	}
	Zr = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	if base.I32_trunc_sat_f64_u(Zr) == 0 {
		goto qq
	}
qp:
	P = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = P
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = d
	U4 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[52]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = U4
	Zs = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[53])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = Zs
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = d
	mp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3808)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = P
	y = *(*float64)(unsafe.Add(a, uint32(c)+3800))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = d
	wr = base.I64_extend_i32_u(mp)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = wr
	mq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[50]))))
	z = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[51])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = z
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = P
	ws = base.I64_extend_i32_u(mq)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = ws
	mr = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[48]))))
	A = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = A
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = d
	wt = base.I64_extend_i32_u(mr)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = wt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = P
	ms = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[566]))))
	B = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[567])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = B
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = d
	wu = base.I64_extend_i32_u(ms)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = wu
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = P
	mt = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[80]))))
	C = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[561])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	wv = base.I64_extend_i32_u(mt)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = wv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = P
	mu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[568]))))
	D = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[569])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = D
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = d
	ww = base.I64_extend_i32_u(mu)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ww
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = P
	mv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[56]))))
	E = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[57])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = E
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = d
	wx = base.I64_extend_i32_u(mv)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = wx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = P
	mw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[70]))))
	F = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[71])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = F
	wy = base.I64_extend_i32_u(mw)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = wy
	cU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[570]))) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[571]))) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[572]))) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = cU
	af = *(*float64)(unsafe.Add(a, uint32(l4)))
	wz = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	wA = wz + -1
	if 3 < uint64(wA) {
		goto X
	}
	switch base.I32_wrap_i64(wA) {
	default:
	case 1, 2:
		goto X
	case 3:
		goto qr
	}
	wB = base.I64_reinterpret_f64(af)
	if 18444492273895866367 < uint64(wB) {
		goto qs
	}
	wC = wB
qt:
	gx = wC
dx:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = gx
	ag = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	wE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	wF = wE + -1
	if 3 < uint64(wF) {
		goto Y
	}
	switch base.I32_wrap_i64(wF) {
	default:
	case 1, 2:
		goto Y
	case 3:
		goto qu
	}
	wG = base.I64_reinterpret_f64(ag)
	if 18444492273895866367 < uint64(wG) {
		goto qv
	}
	wH = wG
qw:
	gy = wH
dy:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[575]))) = gy
	ah = *(*float64)(unsafe.Add(a, uint32(l3)))
	wJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	wK = wJ + -1
	if 3 < uint64(wK) {
		goto Z
	}
	switch base.I32_wrap_i64(wK) {
	default:
	case 1, 2:
		goto Z
	case 3:
		goto qx
	}
	wL = base.I64_reinterpret_f64(ah)
	if 18444492273895866367 < uint64(wL) {
		goto qy
	}
	wM = wL
qz:
	gz = wM
dz:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[576]))) = gz
	switch mp + -1 {
	case 0:
		goto qA
	default:
	case 3:
		goto qB
	}
qC:
	gA = wr<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(y)) | -2251799813685248
dA:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = gA
	switch mq + -1 {
	case 0:
		goto qD
	default:
	case 3:
		goto qE
	}
qF:
	gB = ws<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(z)) | -2251799813685248
dB:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = gB
	switch mr + -1 {
	case 0:
		goto qG
	default:
	case 3:
		goto qH
	}
qI:
	gC = wt<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(A)) | -2251799813685248
dC:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[579]))) = gC
	switch ms + -1 {
	case 0:
		goto qJ
	default:
	case 3:
		goto qK
	}
qL:
	gD = wu<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(B)) | -2251799813685248
dD:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = gD
	switch mt + -1 {
	case 0:
		goto qM
	default:
	case 3:
		goto qN
	}
qO:
	gE = wv<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(C)) | -2251799813685248
dE:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = gE
	switch mu + -1 {
	case 0:
		goto qP
	default:
	case 3:
		goto qQ
	}
qR:
	gF = ww<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(D)) | -2251799813685248
dF:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = gF
	switch mv + -1 {
	case 0:
		goto qS
	default:
	case 3:
		goto qT
	}
qU:
	gG = wx<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(E)) | -2251799813685248
dG:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[581]))) = gG
	ai = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	w9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	xa = w9 + -1
	if 3 < uint64(xa) {
		goto aa
	}
	switch base.I32_wrap_i64(xa) {
	default:
	case 1, 2:
		goto aa
	case 3:
		goto qV
	}
	xb = base.I64_reinterpret_f64(ai)
	if 18444492273895866367 < uint64(xb) {
		goto qW
	}
	xc = xb
qX:
	gH = xc
dH:
	xe = -2190227162529792
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = xe
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = xe
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[584]))) = gH
	switch mw + -1 {
	case 0:
		goto qY
	default:
	case 3:
		goto qZ
	}
q0:
	gI = wy<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(F)) | -2251799813685248
dI:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[585]))) = gI
	aj = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	xi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	xj = xi + -1
	if 3 < uint64(xj) {
		goto ab
	}
	switch base.I32_wrap_i64(xj) {
	default:
	case 1, 2:
		goto ab
	case 3:
		goto q1
	}
	xk = base.I64_reinterpret_f64(aj)
	if 18444492273895866367 < uint64(xk) {
		goto q2
	}
	xl = xk
q3:
	gJ = xl
dJ:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[586]))) = gJ
	U5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = U5
	U6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = U6
	U7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[571])))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = U7
	U8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[570])))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = U8
	U9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[573])))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = U9
	Va = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[572])))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = Va
	Fn2513(m, b+11408, b+1512, b+1496, b+1480, 15, b+6968)
	a = m.M
	Jn = m.ExcPending
	if Jn != 0 {
		goto a
	}
	goto c
V:
	cT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if cT == 1 {
		mc = l3
		goto q4
	}
	Ut = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = Ut
	Uu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = Uu
	Fn1523(m, b+11408, b+1912)
	a = m.M
	IN = m.ExcPending
	if IN != 0 {
		goto a
	}
	mc = b + 11408
q4:
	bE = *(*float64)(unsafe.Add(a, uint32(mc)))
	if base.F64_lt(base.F64_abs(bE), float64(9.223372036854776e+18)) == 0 {
		goto q5
	}
	me = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bE))
q6:
	h2 = *(*float64)(unsafe.Add(a, uint32(l3)))
	if cT != 1 {
		goto q7
	}
	if base.F64_eq(h2, base.F64_convert_i32_u(me&4194048)) != 0 {
		goto w
	}
q7:
	if cT == 1 {
		bq = h2
		goto q8
	}
	Uv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = Uv
	Uw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = Uw
	Fn1523(m, b+11408, b+1896)
	a = m.M
	IO = m.ExcPending
	if IO != 0 {
		goto a
	}
	Zk = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	bq = Zk
q8:
	if base.F64_lt(base.F64_abs(bq), float64(9.223372036854776e+18)) == 0 {
		goto q9
	}
	mg = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bq))
ra:
	if cT != 1 {
		goto o
	}
	if base.F64_ne(h2, base.F64_convert_i32_u(mg&62914560)) != 0 {
		goto o
	}
	goto w
qc:
	l9 = base.I32_wrap_i64(wb)
	if l9&-129 != 67 {
		goto rb
	}
	if b4&127 == 67 {
		goto rc
	}
rb:
	if l9 != b4 {
		goto v
	}
	if base.I32_trunc_sat_f64_u(Dm) != base.I32_trunc_sat_f64_u(hY) {
		goto v
	}
	goto V
rc:
	T9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = T9
	Ua = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = Ua
	Ub = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = Ub
	Uc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = Uc
	IF = Fn3787(m, b+1944, b+1928)
	a = m.M
	if IF != 0 {
		goto V
	}
	goto v
n:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = 37
	h0 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[491])))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[492]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = base.I64_extend_i32_u(b6)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = h0
	Do = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	wd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	if wd != 1 {
		goto rd
	}
	if b6 != 1 {
		goto x
	}
	if base.F64_eq(Do, h0) != 0 {
		goto ac
	}
x:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = 37
	Zi = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[84])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[587]))) = Zi
	we = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[83]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[588]))) = we
	Ul = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = Ul
	Um = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = Um
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = we
	Un = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[587])))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = Un
	II = Fn3804(m, b+1592, b+1576)
	a = m.M
	if II != 0 {
		goto o
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = 37
	Zj = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[55])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[589]))) = Zj
	wf = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[54]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[590]))) = wf
	Uo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = Uo
	Up = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = Up
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = wf
	Uq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[589])))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = Uq
	IJ = Fn3804(m, b+1560, b+1544)
	a = m.M
	if IJ != 0 {
		goto o
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[591]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[592]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[593]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[594]))) = j
	wg = 4684591885686145024
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[595]))) = wg
	wh = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[596]))) = wh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[597]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[598]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = wh
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = wg
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = j
	Fn1509(m, b+7184, b+152, b+136, b+120, b+104)
	a = m.M
	IK = m.ExcPending
	if IK != 0 {
		goto a
	}
	Ur = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[599])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Ur
	Us = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[600])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Us
	Fn3692(m, b+88)
	a = m.M
	IL = m.ExcPending
	if IL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
qd:
	ma = base.I32_wrap_i64(wc)
	if ma&-129 != 67 {
		goto re
	}
	if b5&127 == 67 {
		goto rf
	}
re:
	if ma != b5 {
		goto n
	}
	if base.I32_trunc_sat_f64_u(Dn) != base.I32_trunc_sat_f64_u(hZ) {
		goto n
	}
	goto w
rf:
	Ud = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = Ud
	Ue = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = Ue
	Uf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = Uf
	Ug = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = Ug
	IG = Fn3787(m, b+1880, b+1864)
	a = m.M
	if IG != 0 {
		goto w
	}
	goto n
ac:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	IM = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+3808)) = uint8(IM)
	*(*int64)(unsafe.Add(a, uint32(c)+3800)) = 0
	Fn3723(m, l1)
	a = m.M
	goto o
rd:
	mb = base.I32_wrap_i64(wd)
	if mb&-129 != 67 {
		goto rg
	}
	if b6&127 == 67 {
		goto rh
	}
rg:
	if mb != b6 {
		goto x
	}
	if base.I32_trunc_sat_f64_u(Do) != base.I32_trunc_sat_f64_u(h0) {
		goto x
	}
	goto ac
rh:
	Uh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = Uh
	Ui = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = Ui
	Uj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = Uj
	Uk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = Uk
	IH = Fn3787(m, b+1624, b+1608)
	a = m.M
	if IH != 0 {
		goto ac
	}
	goto x
q5:
	if 9218868437227405311 < base.I64_reinterpret_f64(bE)&9223372036854775807 {
		md = 0
		goto ri
	}
	Dp = float64(4.294967296e+09)
	h1 = base.F64_copysign(base.F64_sub(bE, base.F64_mul(base.F64_trunc(base.F64_mul(bE, float64(2.3283064365386963e-10))), Dp)), bE)
	if base.F64_lt(h1, float64(0)) != 0 {
		goto rj
	}
	Dq = h1
rk:
	md = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(Dq))
ri:
	me = md
	goto q6
rj:
	Dq = base.F64_add(h1, Dp)
	goto rk
q9:
	if 9218868437227405311 < base.I64_reinterpret_f64(bq)&9223372036854775807 {
		mf = 0
		goto rl
	}
	Dr = float64(4.294967296e+09)
	h3 = base.F64_copysign(base.F64_sub(bq, base.F64_mul(base.F64_trunc(base.F64_mul(bq, float64(2.3283064365386963e-10))), Dr)), bq)
	if base.F64_lt(h3, float64(0)) != 0 {
		goto rm
	}
	Ds = h3
rn:
	mf = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(Ds))
rl:
	mg = mf
	goto ra
rm:
	Ds = base.F64_add(h3, Dr)
	goto rn
qf:
	if 9218868437227405311 < base.I64_reinterpret_f64(bF)&9223372036854775807 {
		mi = 0
		goto ro
	}
	Dt = float64(4.294967296e+09)
	h4 = base.F64_copysign(base.F64_sub(bF, base.F64_mul(base.F64_trunc(base.F64_mul(bF, float64(2.3283064365386963e-10))), Dt)), bF)
	if base.F64_lt(h4, float64(0)) != 0 {
		goto rp
	}
	Du = h4
rq:
	mi = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(Du))
ro:
	mj = mi
	goto qg
rp:
	Du = base.F64_add(h4, Dt)
	goto rq
dv:
	Fn3723(m, l1)
	a = m.M
	goto W
qh:
	if gw == 1 {
		mk = b + 9216
		goto rr
	}
	UM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = UM
	UN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = UN
	Fn1523(m, b+11408, b+1720)
	a = m.M
	IT = m.ExcPending
	if IT != 0 {
		goto a
	}
	mk = b + 11408
rr:
	bG = *(*float64)(unsafe.Add(a, uint32(mk)))
	if base.F64_lt(base.F64_abs(bG), float64(9.223372036854776e+18)) == 0 {
		goto rs
	}
	mm = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bG))
rt:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 2
	mn = mm & 4194048
	if mn != 0 {
		goto ru
	}
	Dx = float64(0)
rv:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = Dx
	if mn == 0 {
		goto W
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	Zo = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[59]))) = Zo
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = 37
	wm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[58]))) = uint8(wm)
	if uint32(base.I32_wrap_i64(wm)) < 3 {
		goto W
	}
	goto dv
rs:
	if 9218868437227405311 < base.I64_reinterpret_f64(bG)&9223372036854775807 {
		ml = 0
		goto rw
	}
	Dv = float64(4.294967296e+09)
	h5 = base.F64_copysign(base.F64_sub(bG, base.F64_mul(base.F64_trunc(base.F64_mul(bG, float64(2.3283064365386963e-10))), Dv)), bG)
	if base.F64_lt(h5, float64(0)) != 0 {
		goto rx
	}
	Dw = h5
ry:
	ml = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(Dw))
rw:
	mm = ml
	goto rt
rx:
	Dw = base.F64_add(h5, Dv)
	goto ry
ru:
	Dx = float64(1)
	goto rv
qi:
	if eb&255 == 0 {
		ec = mo
		goto dw
	}
	UT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = UT
	UU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = UU
	IU = Fn3680(m, b+1704)
	a = m.M
	ec = base.B2i32(IU == 0)
	goto dw
qq:
	cV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if cV == 1 {
		na = l3
		goto rz
	}
	Vb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = Vb
	Vc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = Vc
	Fn1523(m, b+11408, b+1464)
	a = m.M
	Jo = m.ExcPending
	if Jo != 0 {
		goto a
	}
	na = b + 11408
rz:
	bH = *(*float64)(unsafe.Add(a, uint32(na)))
	if base.F64_lt(base.F64_abs(bH), float64(9.223372036854776e+18)) == 0 {
		goto rA
	}
	nc = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bH))
rB:
	l = *(*float64)(unsafe.Add(a, uint32(l3)))
	if cV != 1 {
		goto ad
	}
	if base.F64_ne(l, base.F64_convert_i32_u(nc&62914560)) != 0 {
		goto ad
	}
	xn = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = xn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = xn
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	xo = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[367]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = xo
	DB = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[239])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = DB
	nd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[46]))))
	DC = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[47])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = DC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = base.I64_extend_i32_u(nd) & 255
	if xo != 1 {
		goto dK
	}
	ne = 1
	if nd&255 != ne {
		goto dK
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = base.F64_add(DB, DC)
	nf = ne
rC:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = d
	xq = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[98]))))
	Zt = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[99])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = Zt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = xq
	cW = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[601]))) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[602]))) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = xq
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = cW
	Vi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = Vi
	Fn2475(m, b+11408, b+1416, b+1400)
	a = m.M
	Jq = m.ExcPending
	if Jq != 0 {
		goto a
	}
	Vj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = Vj
	Vk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = Vk
	if nf != 0 {
		ng = b + 9168
		goto rD
	}
	Vl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = Vl
	Vm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = Vm
	Fn1523(m, b+11408, b+1384)
	a = m.M
	Jr = m.ExcPending
	if Jr != 0 {
		goto a
	}
	ng = b + 11408
rD:
	Zu = *(*float64)(unsafe.Add(a, uint32(ng)))
	Vn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	if Vn == 1 {
		nh = b + 9120
		goto rE
	}
	Vo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = Vo
	Vp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = Vp
	Fn1523(m, b+11392, b+1368)
	a = m.M
	Js = m.ExcPending
	if Js != 0 {
		goto a
	}
	nh = b + 11392
rE:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = 1
	Zv = *(*float64)(unsafe.Add(a, uint32(nh)))
	DD = base.F64_sub(Zu, Zv)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = DD
	if base.F64_gt(DD, float64(10)) == 0 {
		goto ad
	}
	xr = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = xr
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = d
	Vq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = Vq
	Vr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = Vr
	Vs = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = Vs
	Vt = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = Vt
	Vu = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[566]))))
	Zw = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[567])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = Zw
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = Vu
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = xr
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[56]))))
	h8 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[57])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = h8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = base.I64_extend_i32_u(eq) & 255
	ni = 1
	if uint32(ni) < uint32((eq+-1)&255) {
		goto rF
	}
	DE = float64(0)
	er = base.F64_gt(h8, DE) | base.F64_lt(h8, DE) ^ 1
dL:
	xs = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = xs
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = base.F64_convert_i32_u(er)
	Vx = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = Vx
	Vy = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = Vy
	Vz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = Vz
	VA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = VA
	VB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = VB
	VC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = VC
	VD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = VD
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = xs
	Fn663(m, b+11408, l1, b+1336, b+1320, b+1304, b+1288)
	a = m.M
	Ju = m.ExcPending
	if Ju != 0 {
		goto a
	}
	xt = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[603]))) = xt
	xu = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[604]))) = xu
	xv = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[605]))) = xv
	xw = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[606]))) = xw
	VE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	VF = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = xt
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = VF
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = VE
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = xu
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = xv
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = xw
	Fn1094(m, b+6936, l1, b+1272, b+1256, b+1240)
	a = m.M
	Jv = m.ExcPending
	if Jv != 0 {
		goto a
	}
	VG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[568])))
	if VG != 1 {
		goto c
	}
	Zx = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[569])))
	if base.F64_ne(Zx, float64(0)) != 0 {
		goto c
	}
	gK = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = gK
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = d
	Jw = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[44]))) = uint8(Jw)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[45]))) = l
	xx = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[40]))))
	VH = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[42]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = VH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = xx
	Zy = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[43])))
	Zz = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[41])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = Zz
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = gK
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = Zy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = gK
	VI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = VI
	VJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = VJ
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	if xx != 6 {
		goto rG
	}
	VK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = VK
	VL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = VL
	Fn1927(m, b+6888, b+920)
	a = m.M
	xy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[607])))
	if 1 < uint64(xy+-1) {
		goto rH
	}
	DF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[608])))
	DG = float64(0)
	if base.F64_gt(DF, DG)|base.F64_lt(DF, DG) == 1 {
		goto dM
	}
dN:
	bs = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = bs
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = d
	Xh = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3808)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = Xh
	aal = *(*float64)(unsafe.Add(a, uint32(c)+3800))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aal
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = d
	Xi = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[50]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = Xi
	aam = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[51])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = aam
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = d
	Xj = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[48]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = Xj
	aan = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = aan
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = bs
	Xk = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[566]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = Xk
	aao = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[567])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = aao
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = bs
	aap = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[561])))
	Xl = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[80]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = Xl
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = aap
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = bs
	aaq = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[569])))
	Xm = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[568]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = Xm
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = aaq
	aar = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[57])))
	Xn = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[56]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = Xn
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = aar
	aas = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[71])))
	Xo = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[70]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = Xo
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = aas
	pw = int32(*(*uint8)(unsafe.Add(a, _consts[609])))
	px = 72
	py = int32(*(*uint16)(unsafe.Add(a, uint32(pw<<1)+uint32(_consts[243]))))
	e9 = pw * 12
	cB = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[244])))
	K1 = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[245])))
	if uint32(K1) <= uint32(cB) {
		goto rI
	}
	*(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[244]))) = cB + py
	K2 = *(*int32)(unsafe.Add(a, _consts[246]))
	*(*uint8)(unsafe.Add(a, uint32(K2+int32(uint32(cB)>>4)))) = uint8(px)
	h = cB
rJ:
	cC = bI + h
	*(*int64)(unsafe.Add(a, uint32(cC)+8)) = 14
	*(*int32)(unsafe.Add(a, uint32(cC)+4)) = h + 16
	pz = 0
	*(*int32)(unsafe.Add(a, uint32(cC))) = pz
	Xp = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = Xp
	Xq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = Xq
	Fn3768(m, h, pz, b+584)
	a = m.M
	Xr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = Xr
	Xs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = Xs
	Fn3768(m, h, 1, b+568)
	a = m.M
	Xt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = Xt
	Xu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = Xu
	Fn3768(m, h, 2, b+552)
	a = m.M
	Xv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = Xv
	Xw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = Xw
	Fn3768(m, h, 3, b+536)
	a = m.M
	Xx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = Xx
	Xy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = Xy
	Fn3768(m, h, 4, b+520)
	a = m.M
	Xz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = Xz
	XA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = XA
	Fn3768(m, h, 5, b+504)
	a = m.M
	XB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = XB
	XC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = XC
	Fn3768(m, h, 6, b+488)
	a = m.M
	XD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = XD
	XE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = XE
	Fn3768(m, h, 7, b+472)
	a = m.M
	XF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = XF
	XG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = XG
	Fn3768(m, h, 8, b+456)
	a = m.M
	XH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = XH
	XI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = XI
	Fn3768(m, h, 9, b+440)
	a = m.M
	XJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = XJ
	XK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = XK
	Fn3768(m, h, 10, b+424)
	a = m.M
	A7 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[610]))) = A7
	A8 = 4684592985197772800
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[611]))) = A8
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = A8
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = A7
	pA = b + 408
	ao = *(*float64)(unsafe.Add(a, uint32(pA)))
	A9 = *(*int64)(unsafe.Add(a, uint32(pA)+8))
	Ba = A9 + -1
	if 3 < uint64(Ba) {
		goto ae
	}
	switch base.I32_wrap_i64(Ba) {
	default:
	case 1, 2:
		goto ae
	case 3:
		goto rK
	}
	Bb = base.I64_reinterpret_f64(ao)
	if 18444492273895866367 < uint64(Bb) {
		goto rL
	}
	Bc = Bb
rM:
	c1 = Bc
dO:
	K6 = *(*int32)(unsafe.Add(a, _consts[81]))
	pE = K6 + h
	*(*int32)(unsafe.Add(a, uint32(pE))) = 12
	if c1 == 0 {
		goto rN
	}
	Be = c1
rO:
	*(*int64)(unsafe.Add(a, uint32(pE+88)+16)) = Be
	XL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = XL
	XM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = XM
	Fn3768(m, h, 12, b+392)
	a = m.M
	XN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = XN
	XO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = XO
	Fn3768(m, h, 13, b+376)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cC))) = 14
	Bf = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[612]))) = Bf
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[613]))) = base.F64_convert_i32_u(h)
	Bg = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[614]))) = Bg
	Bh = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[615]))) = Bh
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = Bg
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = Bh
	XP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = XP
	XQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = XQ
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = Bf
	XR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[613])))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = XR
	Fn1776(m, b+11408, b+360, b+344, b+328)
	a = m.M
	K7 = m.ExcPending
	if K7 != 0 {
		goto a
	}
	XS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = XS
	XT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = XT
rP:
	XU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = XU
	XV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = XV
rQ:
	c2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[616]))) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[617]))) = c2
	XW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = XW
	XX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = XX
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c2
	XY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = XY
	XZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = XZ
	X0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = X0
	X1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = X1
	Fn2469(m, b+11408, b+312, b+296, b+280, b+264)
	a = m.M
	K8 = m.ExcPending
	if K8 != 0 {
		goto a
	}
	X2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = X2
	X3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = X3
	K9 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	if K9 == 0 {
		goto mE
	}
	X4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = X4
	X5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = X5
	X6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = X6
	X7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = X7
	Fn1559(m, b+11408, b+248, 148488, b+232, 1195136, 1)
	a = m.M
	La = m.ExcPending
	if La != 0 {
		goto a
	}
	X8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = X8
	X9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = X9
	goto c
X:
	gx = wz<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(af)) | -2251799813685248
	goto dx
qr:
	if base.F64_ge(af, float64(0)) == 0 {
		goto rR
	}
	if base.F64_lt(af, float64(4.294967296e+09)) != 0 {
		goto X
	}
rR:
	if base.F64_ge(af, float64(2.251799813685248e+15)) == 0 {
		goto dP
	}
	if base.F64_lt(af, float64(2.251804108652544e+15)) == 0 {
		goto dP
	}
	mz = base.I32_trunc_sat_f64_u(base.F64_add(af, float64(-2.251799813685248e+15)))
rS:
	gx = base.I64_extend_i32_u(mz) | -2212217395085312
	goto dx
qs:
	wC = 9221120237041090560
	goto qt
dP:
	IX = 0
	mx = Fn3674(m, IX, 4)
	a = m.M
	IY = *(*int32)(unsafe.Add(a, _consts[81]))
	ed = mx + IY
	wD = base.I64_trunc_sat_f64_u(base.F64_abs(af))
	*(*int64)(unsafe.Add(a, uint32(ed)+8)) = wD
	*(*int32)(unsafe.Add(a, uint32(ed))) = base.F64_lt(af, float64(0))
	if uint64(wD) < 4294967296 {
		goto rT
	}
	my = 2
rU:
	*(*int32)(unsafe.Add(a, uint32(ed)+4)) = my
	mz = mx
	goto rS
rT:
	my = 1
	goto rU
Y:
	gy = wE<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(ag)) | -2251799813685248
	goto dy
qu:
	if base.F64_ge(ag, float64(0)) == 0 {
		goto rV
	}
	if base.F64_lt(ag, float64(4.294967296e+09)) != 0 {
		goto Y
	}
rV:
	if base.F64_ge(ag, float64(2.251799813685248e+15)) == 0 {
		goto dQ
	}
	if base.F64_lt(ag, float64(2.251804108652544e+15)) == 0 {
		goto dQ
	}
	mC = base.I32_trunc_sat_f64_u(base.F64_add(ag, float64(-2.251799813685248e+15)))
rW:
	gy = base.I64_extend_i32_u(mC) | -2212217395085312
	goto dy
qv:
	wH = 9221120237041090560
	goto qw
dQ:
	IZ = 0
	mA = Fn3674(m, IZ, 4)
	a = m.M
	I0 = *(*int32)(unsafe.Add(a, _consts[81]))
	ee = mA + I0
	wI = base.I64_trunc_sat_f64_u(base.F64_abs(ag))
	*(*int64)(unsafe.Add(a, uint32(ee)+8)) = wI
	*(*int32)(unsafe.Add(a, uint32(ee))) = base.F64_lt(ag, float64(0))
	if uint64(wI) < 4294967296 {
		goto rX
	}
	mB = 2
rY:
	*(*int32)(unsafe.Add(a, uint32(ee)+4)) = mB
	mC = mA
	goto rW
rX:
	mB = 1
	goto rY
Z:
	gz = wJ<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(ah)) | -2251799813685248
	goto dz
qx:
	if base.F64_ge(ah, float64(0)) == 0 {
		goto rZ
	}
	if base.F64_lt(ah, float64(4.294967296e+09)) != 0 {
		goto Z
	}
rZ:
	if base.F64_ge(ah, float64(2.251799813685248e+15)) == 0 {
		goto dR
	}
	if base.F64_lt(ah, float64(2.251804108652544e+15)) == 0 {
		goto dR
	}
	mF = base.I32_trunc_sat_f64_u(base.F64_add(ah, float64(-2.251799813685248e+15)))
r0:
	gz = base.I64_extend_i32_u(mF) | -2212217395085312
	goto dz
qy:
	wM = 9221120237041090560
	goto qz
dR:
	I1 = 0
	mD = Fn3674(m, I1, 4)
	a = m.M
	I2 = *(*int32)(unsafe.Add(a, _consts[81]))
	ef = mD + I2
	wN = base.I64_trunc_sat_f64_u(base.F64_abs(ah))
	*(*int64)(unsafe.Add(a, uint32(ef)+8)) = wN
	*(*int32)(unsafe.Add(a, uint32(ef))) = base.F64_lt(ah, float64(0))
	if uint64(wN) < 4294967296 {
		goto r1
	}
	mE = 2
r2:
	*(*int32)(unsafe.Add(a, uint32(ef)+4)) = mE
	mF = mD
	goto r0
r1:
	mE = 1
	goto r2
qB:
	if base.F64_ge(y, float64(0)) == 0 {
		goto r3
	}
	if base.F64_lt(y, float64(4.294967296e+09)) != 0 {
		goto qC
	}
r3:
	if base.F64_ge(y, float64(2.251799813685248e+15)) == 0 {
		goto dS
	}
	if base.F64_lt(y, float64(2.251804108652544e+15)) == 0 {
		goto dS
	}
	mI = base.I32_trunc_sat_f64_u(base.F64_add(y, float64(-2.251799813685248e+15)))
r4:
	gA = base.I64_extend_i32_u(mI) | -2212217395085312
	goto dA
qA:
	wO = base.I64_reinterpret_f64(y)
	if 18444492273895866367 < uint64(wO) {
		goto r5
	}
	wP = wO
r6:
	gA = wP
	goto dA
r5:
	wP = 9221120237041090560
	goto r6
dS:
	I3 = 0
	mG = Fn3674(m, I3, 4)
	a = m.M
	I4 = *(*int32)(unsafe.Add(a, _consts[81]))
	eg = mG + I4
	wQ = base.I64_trunc_sat_f64_u(base.F64_abs(y))
	*(*int64)(unsafe.Add(a, uint32(eg)+8)) = wQ
	*(*int32)(unsafe.Add(a, uint32(eg))) = base.F64_lt(y, float64(0))
	if uint64(wQ) < 4294967296 {
		goto r7
	}
	mH = 2
r8:
	*(*int32)(unsafe.Add(a, uint32(eg)+4)) = mH
	mI = mG
	goto r4
r7:
	mH = 1
	goto r8
qE:
	if base.F64_ge(z, float64(0)) == 0 {
		goto r9
	}
	if base.F64_lt(z, float64(4.294967296e+09)) != 0 {
		goto qF
	}
r9:
	if base.F64_ge(z, float64(2.251799813685248e+15)) == 0 {
		goto dT
	}
	if base.F64_lt(z, float64(2.251804108652544e+15)) == 0 {
		goto dT
	}
	mL = base.I32_trunc_sat_f64_u(base.F64_add(z, float64(-2.251799813685248e+15)))
sa:
	gB = base.I64_extend_i32_u(mL) | -2212217395085312
	goto dB
qD:
	wR = base.I64_reinterpret_f64(z)
	if 18444492273895866367 < uint64(wR) {
		goto sb
	}
	wS = wR
sc:
	gB = wS
	goto dB
sb:
	wS = 9221120237041090560
	goto sc
dT:
	I5 = 0
	mJ = Fn3674(m, I5, 4)
	a = m.M
	I6 = *(*int32)(unsafe.Add(a, _consts[81]))
	eh = mJ + I6
	wT = base.I64_trunc_sat_f64_u(base.F64_abs(z))
	*(*int64)(unsafe.Add(a, uint32(eh)+8)) = wT
	*(*int32)(unsafe.Add(a, uint32(eh))) = base.F64_lt(z, float64(0))
	if uint64(wT) < 4294967296 {
		goto sd
	}
	mK = 2
se:
	*(*int32)(unsafe.Add(a, uint32(eh)+4)) = mK
	mL = mJ
	goto sa
sd:
	mK = 1
	goto se
qH:
	if base.F64_ge(A, float64(0)) == 0 {
		goto sf
	}
	if base.F64_lt(A, float64(4.294967296e+09)) != 0 {
		goto qI
	}
sf:
	if base.F64_ge(A, float64(2.251799813685248e+15)) == 0 {
		goto dU
	}
	if base.F64_lt(A, float64(2.251804108652544e+15)) == 0 {
		goto dU
	}
	mO = base.I32_trunc_sat_f64_u(base.F64_add(A, float64(-2.251799813685248e+15)))
sg:
	gC = base.I64_extend_i32_u(mO) | -2212217395085312
	goto dC
qG:
	wU = base.I64_reinterpret_f64(A)
	if 18444492273895866367 < uint64(wU) {
		goto sh
	}
	wV = wU
si:
	gC = wV
	goto dC
sh:
	wV = 9221120237041090560
	goto si
dU:
	I7 = 0
	mM = Fn3674(m, I7, 4)
	a = m.M
	I8 = *(*int32)(unsafe.Add(a, _consts[81]))
	ei = mM + I8
	wW = base.I64_trunc_sat_f64_u(base.F64_abs(A))
	*(*int64)(unsafe.Add(a, uint32(ei)+8)) = wW
	*(*int32)(unsafe.Add(a, uint32(ei))) = base.F64_lt(A, float64(0))
	if uint64(wW) < 4294967296 {
		goto sj
	}
	mN = 2
sk:
	*(*int32)(unsafe.Add(a, uint32(ei)+4)) = mN
	mO = mM
	goto sg
sj:
	mN = 1
	goto sk
qK:
	if base.F64_ge(B, float64(0)) == 0 {
		goto sl
	}
	if base.F64_lt(B, float64(4.294967296e+09)) != 0 {
		goto qL
	}
sl:
	if base.F64_ge(B, float64(2.251799813685248e+15)) == 0 {
		goto dV
	}
	if base.F64_lt(B, float64(2.251804108652544e+15)) == 0 {
		goto dV
	}
	mR = base.I32_trunc_sat_f64_u(base.F64_add(B, float64(-2.251799813685248e+15)))
sm:
	gD = base.I64_extend_i32_u(mR) | -2212217395085312
	goto dD
qJ:
	wX = base.I64_reinterpret_f64(B)
	if 18444492273895866367 < uint64(wX) {
		goto sn
	}
	wY = wX
so:
	gD = wY
	goto dD
sn:
	wY = 9221120237041090560
	goto so
dV:
	I9 = 0
	mP = Fn3674(m, I9, 4)
	a = m.M
	Ja = *(*int32)(unsafe.Add(a, _consts[81]))
	ej = mP + Ja
	wZ = base.I64_trunc_sat_f64_u(base.F64_abs(B))
	*(*int64)(unsafe.Add(a, uint32(ej)+8)) = wZ
	*(*int32)(unsafe.Add(a, uint32(ej))) = base.F64_lt(B, float64(0))
	if uint64(wZ) < 4294967296 {
		goto sp
	}
	mQ = 2
sq:
	*(*int32)(unsafe.Add(a, uint32(ej)+4)) = mQ
	mR = mP
	goto sm
sp:
	mQ = 1
	goto sq
qN:
	if base.F64_ge(C, float64(0)) == 0 {
		goto sr
	}
	if base.F64_lt(C, float64(4.294967296e+09)) != 0 {
		goto qO
	}
sr:
	if base.F64_ge(C, float64(2.251799813685248e+15)) == 0 {
		goto dW
	}
	if base.F64_lt(C, float64(2.251804108652544e+15)) == 0 {
		goto dW
	}
	mU = base.I32_trunc_sat_f64_u(base.F64_add(C, float64(-2.251799813685248e+15)))
ss:
	gE = base.I64_extend_i32_u(mU) | -2212217395085312
	goto dE
qM:
	w0 = base.I64_reinterpret_f64(C)
	if 18444492273895866367 < uint64(w0) {
		goto st
	}
	w1 = w0
su:
	gE = w1
	goto dE
st:
	w1 = 9221120237041090560
	goto su
dW:
	Jb = 0
	mS = Fn3674(m, Jb, 4)
	a = m.M
	Jc = *(*int32)(unsafe.Add(a, _consts[81]))
	ek = mS + Jc
	w2 = base.I64_trunc_sat_f64_u(base.F64_abs(C))
	*(*int64)(unsafe.Add(a, uint32(ek)+8)) = w2
	*(*int32)(unsafe.Add(a, uint32(ek))) = base.F64_lt(C, float64(0))
	if uint64(w2) < 4294967296 {
		goto sv
	}
	mT = 2
sw:
	*(*int32)(unsafe.Add(a, uint32(ek)+4)) = mT
	mU = mS
	goto ss
sv:
	mT = 1
	goto sw
qQ:
	if base.F64_ge(D, float64(0)) == 0 {
		goto sx
	}
	if base.F64_lt(D, float64(4.294967296e+09)) != 0 {
		goto qR
	}
sx:
	if base.F64_ge(D, float64(2.251799813685248e+15)) == 0 {
		goto dX
	}
	if base.F64_lt(D, float64(2.251804108652544e+15)) == 0 {
		goto dX
	}
	mX = base.I32_trunc_sat_f64_u(base.F64_add(D, float64(-2.251799813685248e+15)))
sy:
	gF = base.I64_extend_i32_u(mX) | -2212217395085312
	goto dF
qP:
	w3 = base.I64_reinterpret_f64(D)
	if 18444492273895866367 < uint64(w3) {
		goto sz
	}
	w4 = w3
sA:
	gF = w4
	goto dF
sz:
	w4 = 9221120237041090560
	goto sA
dX:
	Jd = 0
	mV = Fn3674(m, Jd, 4)
	a = m.M
	Je = *(*int32)(unsafe.Add(a, _consts[81]))
	el = mV + Je
	w5 = base.I64_trunc_sat_f64_u(base.F64_abs(D))
	*(*int64)(unsafe.Add(a, uint32(el)+8)) = w5
	*(*int32)(unsafe.Add(a, uint32(el))) = base.F64_lt(D, float64(0))
	if uint64(w5) < 4294967296 {
		goto sB
	}
	mW = 2
sC:
	*(*int32)(unsafe.Add(a, uint32(el)+4)) = mW
	mX = mV
	goto sy
sB:
	mW = 1
	goto sC
qT:
	if base.F64_ge(E, float64(0)) == 0 {
		goto sD
	}
	if base.F64_lt(E, float64(4.294967296e+09)) != 0 {
		goto qU
	}
sD:
	if base.F64_ge(E, float64(2.251799813685248e+15)) == 0 {
		goto dY
	}
	if base.F64_lt(E, float64(2.251804108652544e+15)) == 0 {
		goto dY
	}
	m0 = base.I32_trunc_sat_f64_u(base.F64_add(E, float64(-2.251799813685248e+15)))
sE:
	gG = base.I64_extend_i32_u(m0) | -2212217395085312
	goto dG
qS:
	w6 = base.I64_reinterpret_f64(E)
	if 18444492273895866367 < uint64(w6) {
		goto sF
	}
	w7 = w6
sG:
	gG = w7
	goto dG
sF:
	w7 = 9221120237041090560
	goto sG
dY:
	Jf = 0
	mY = Fn3674(m, Jf, 4)
	a = m.M
	Jg = *(*int32)(unsafe.Add(a, _consts[81]))
	em = mY + Jg
	w8 = base.I64_trunc_sat_f64_u(base.F64_abs(E))
	*(*int64)(unsafe.Add(a, uint32(em)+8)) = w8
	*(*int32)(unsafe.Add(a, uint32(em))) = base.F64_lt(E, float64(0))
	if uint64(w8) < 4294967296 {
		goto sH
	}
	mZ = 2
sI:
	*(*int32)(unsafe.Add(a, uint32(em)+4)) = mZ
	m0 = mY
	goto sE
sH:
	mZ = 1
	goto sI
aa:
	gH = w9<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(ai)) | -2251799813685248
	goto dH
qV:
	if base.F64_ge(ai, float64(0)) == 0 {
		goto sJ
	}
	if base.F64_lt(ai, float64(4.294967296e+09)) != 0 {
		goto aa
	}
sJ:
	if base.F64_ge(ai, float64(2.251799813685248e+15)) == 0 {
		goto dZ
	}
	if base.F64_lt(ai, float64(2.251804108652544e+15)) == 0 {
		goto dZ
	}
	m3 = base.I32_trunc_sat_f64_u(base.F64_add(ai, float64(-2.251799813685248e+15)))
sK:
	gH = base.I64_extend_i32_u(m3) | -2212217395085312
	goto dH
qW:
	xc = 9221120237041090560
	goto qX
dZ:
	Jh = 0
	m1 = Fn3674(m, Jh, 4)
	a = m.M
	Ji = *(*int32)(unsafe.Add(a, _consts[81]))
	en = m1 + Ji
	xd = base.I64_trunc_sat_f64_u(base.F64_abs(ai))
	*(*int64)(unsafe.Add(a, uint32(en)+8)) = xd
	*(*int32)(unsafe.Add(a, uint32(en))) = base.F64_lt(ai, float64(0))
	if uint64(xd) < 4294967296 {
		goto sL
	}
	m2 = 2
sM:
	*(*int32)(unsafe.Add(a, uint32(en)+4)) = m2
	m3 = m1
	goto sK
sL:
	m2 = 1
	goto sM
qZ:
	if base.F64_ge(F, float64(0)) == 0 {
		goto sN
	}
	if base.F64_lt(F, float64(4.294967296e+09)) != 0 {
		goto q0
	}
sN:
	if base.F64_ge(F, float64(2.251799813685248e+15)) == 0 {
		goto d0
	}
	if base.F64_lt(F, float64(2.251804108652544e+15)) == 0 {
		goto d0
	}
	m6 = base.I32_trunc_sat_f64_u(base.F64_add(F, float64(-2.251799813685248e+15)))
sO:
	gI = base.I64_extend_i32_u(m6) | -2212217395085312
	goto dI
qY:
	xf = base.I64_reinterpret_f64(F)
	if 18444492273895866367 < uint64(xf) {
		goto sP
	}
	xg = xf
sQ:
	gI = xg
	goto dI
sP:
	xg = 9221120237041090560
	goto sQ
d0:
	Jj = 0
	m4 = Fn3674(m, Jj, 4)
	a = m.M
	Jk = *(*int32)(unsafe.Add(a, _consts[81]))
	eo = m4 + Jk
	xh = base.I64_trunc_sat_f64_u(base.F64_abs(F))
	*(*int64)(unsafe.Add(a, uint32(eo)+8)) = xh
	*(*int32)(unsafe.Add(a, uint32(eo))) = base.F64_lt(F, float64(0))
	if uint64(xh) < 4294967296 {
		goto sR
	}
	m5 = 2
sS:
	*(*int32)(unsafe.Add(a, uint32(eo)+4)) = m5
	m6 = m4
	goto sO
sR:
	m5 = 1
	goto sS
ab:
	gJ = xi<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(aj)) | -2251799813685248
	goto dJ
q1:
	if base.F64_ge(aj, float64(0)) == 0 {
		goto sT
	}
	if base.F64_lt(aj, float64(4.294967296e+09)) != 0 {
		goto ab
	}
sT:
	if base.F64_ge(aj, float64(2.251799813685248e+15)) == 0 {
		goto d1
	}
	if base.F64_lt(aj, float64(2.251804108652544e+15)) == 0 {
		goto d1
	}
	m9 = base.I32_trunc_sat_f64_u(base.F64_add(aj, float64(-2.251799813685248e+15)))
sU:
	gJ = base.I64_extend_i32_u(m9) | -2212217395085312
	goto dJ
q2:
	xl = 9221120237041090560
	goto q3
d1:
	Jl = 0
	m7 = Fn3674(m, Jl, 4)
	a = m.M
	Jm = *(*int32)(unsafe.Add(a, _consts[81]))
	ep = m7 + Jm
	xm = base.I64_trunc_sat_f64_u(base.F64_abs(aj))
	*(*int64)(unsafe.Add(a, uint32(ep)+8)) = xm
	*(*int32)(unsafe.Add(a, uint32(ep))) = base.F64_lt(aj, float64(0))
	if uint64(xm) < 4294967296 {
		goto sV
	}
	m8 = 2
sW:
	*(*int32)(unsafe.Add(a, uint32(ep)+4)) = m8
	m9 = m7
	goto sU
sV:
	m8 = 1
	goto sW
rA:
	if 9218868437227405311 < base.I64_reinterpret_f64(bH)&9223372036854775807 {
		nb = 0
		goto sX
	}
	Dz = float64(4.294967296e+09)
	h7 = base.F64_copysign(base.F64_sub(bH, base.F64_mul(base.F64_trunc(base.F64_mul(bH, float64(2.3283064365386963e-10))), Dz)), bH)
	if base.F64_lt(h7, float64(0)) != 0 {
		goto sY
	}
	DA = h7
sZ:
	nb = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(DA))
sX:
	nc = nb
	goto rB
sY:
	DA = base.F64_add(h7, Dz)
	goto sZ
ad:
	Q = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = Q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = d
	Xa = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[40]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = Xa
	aak = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[41])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aak
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = d
	oL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3808)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = Q
	G = *(*float64)(unsafe.Add(a, uint32(c)+3800))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = d
	Ad = base.I64_extend_i32_u(oL)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = Ad
	oM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[50]))))
	H = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[51])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = H
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = Q
	Ae = base.I64_extend_i32_u(oM)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = Ae
	oN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[48]))))
	I = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = I
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = d
	Af = base.I64_extend_i32_u(oN)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = Af
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = Q
	oO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[566]))))
	J = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[567])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = J
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = d
	Ag = base.I64_extend_i32_u(oO)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = Ag
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = Q
	oP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[80]))))
	K = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[561])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = K
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	Ah = base.I64_extend_i32_u(oP)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = Ah
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = Q
	oQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[568]))))
	L = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[569])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = L
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = d
	Ai = base.I64_extend_i32_u(oQ)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = Ai
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = Q
	oR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[56]))))
	N = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[57])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = N
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = d
	Aj = base.I64_extend_i32_u(oR)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = Aj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = Q
	oS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[70]))))
	O = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[71])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = O
	Ak = base.I64_extend_i32_u(oS)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = Ak
	c0 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[618]))) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[619]))) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[620]))) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[621]))) = c0
	ak = *(*float64)(unsafe.Add(a, uint32(l4)))
	Al = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	Am = Al + -1
	if 3 < uint64(Am) {
		goto af
	}
	switch base.I32_wrap_i64(Am) {
	default:
	case 1, 2:
		goto af
	case 3:
		goto s0
	}
	An = base.I64_reinterpret_f64(ak)
	if 18444492273895866367 < uint64(An) {
		goto s1
	}
	Ao = An
s2:
	hf = Ao
d2:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[622]))) = hf
	al = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	Aq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	Ar = Aq + -1
	if 3 < uint64(Ar) {
		goto ag
	}
	switch base.I32_wrap_i64(Ar) {
	default:
	case 1, 2:
		goto ag
	case 3:
		goto s3
	}
	As = base.I64_reinterpret_f64(al)
	if 18444492273895866367 < uint64(As) {
		goto s4
	}
	At = As
s5:
	hg = At
d3:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[623]))) = hg
	switch oL + -1 {
	case 0:
		goto s6
	default:
	case 3:
		goto s7
	}
s8:
	hh = Ad<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(G)) | -2251799813685248
d4:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[563]))) = hh
	switch oM + -1 {
	case 0:
		goto s9
	default:
	case 3:
		goto ta
	}
tb:
	hi = Ae<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(H)) | -2251799813685248
d5:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[562]))) = hi
	switch oN + -1 {
	case 0:
		goto tc
	default:
	case 3:
		goto td
	}
te:
	hj = Af<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(I)) | -2251799813685248
d6:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[491]))) = hj
	AE = cV + -1
	if 3 < uint64(AE) {
		goto ah
	}
	switch base.I32_wrap_i64(AE) {
	default:
	case 1, 2:
		goto ah
	case 3:
		goto tf
	}
	AF = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(AF) {
		goto tg
	}
	AG = AF
th:
	hk = AG
d7:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[492]))) = hk
	switch oO + -1 {
	case 0:
		goto ti
	default:
	case 3:
		goto tj
	}
tk:
	hl = Ag<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(J)) | -2251799813685248
d8:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[550]))) = hl
	switch oP + -1 {
	case 0:
		goto tl
	default:
	case 3:
		goto tm
	}
tn:
	hm = Ah<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(K)) | -2251799813685248
d9:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[549]))) = hm
	switch oQ + -1 {
	case 0:
		goto to
	default:
	case 3:
		goto tp
	}
tq:
	hn = Ai<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(L)) | -2251799813685248
ea:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[624]))) = hn
	switch oR + -1 {
	case 0:
		goto tr
	default:
	case 3:
		goto ts
	}
tt:
	ho = Aj<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(N)) | -2251799813685248
eb:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[625]))) = ho
	am = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	AU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	AV = AU + -1
	if 3 < uint64(AV) {
		goto ai
	}
	switch base.I32_wrap_i64(AV) {
	default:
	case 1, 2:
		goto ai
	case 3:
		goto tu
	}
	AW = base.I64_reinterpret_f64(am)
	if 18444492273895866367 < uint64(AW) {
		goto tv
	}
	AX = AW
tw:
	hp = AX
ec:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[626]))) = -2190227162529792
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = hp
	switch oS + -1 {
	case 0:
		goto tx
	default:
	case 3:
		goto ty
	}
tz:
	hq = Ak<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(O)) | -2251799813685248
ed:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = hq
	an = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	A2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	A3 = A2 + -1
	if 3 < uint64(A3) {
		goto aj
	}
	switch base.I32_wrap_i64(A3) {
	default:
	case 1, 2:
		goto aj
	case 3:
		goto tA
	}
	A4 = base.I64_reinterpret_f64(an)
	if 18444492273895866367 < uint64(A4) {
		goto tB
	}
	A5 = A4
tC:
	hr = A5
ee:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = hr
	Xb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Xb
	Xc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = Xc
	Xd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[619])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Xd
	Xe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[618])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Xe
	Xf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[621])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Xf
	Xg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[620])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Xg
	Fn2513(m, b+11408, b+216, b+200, b+184, 14, b+6344)
	a = m.M
	K0 = m.ExcPending
	if K0 != 0 {
		goto a
	}
	goto c
dK:
	Vd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = Vd
	Ve = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = Ve
	Vf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = Vf
	Vg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = Vg
	Fn1974(m, b+11408, b+1448, b+1432)
	a = m.M
	Jp = m.ExcPending
	if Jp != 0 {
		goto a
	}
	xp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = xp
	Vh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = Vh
	nf = base.B2i32(xp == 1)
	goto rC
rF:
	if eq&255 == 0 {
		er = ni
		goto dL
	}
	Vv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = Vv
	Vw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = Vw
	Jt = Fn3680(m, b+1352)
	a = m.M
	er = base.B2i32(Jt == 0)
	goto dL
rG:
	yT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = yT
	yU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = yU
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = yU
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = yT
	Fn3806(m, b+11408, b+1224, 86128, 1675736)
	a = m.M
	J4 = m.ExcPending
	if J4 != 0 {
		goto a
	}
	yV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = yV
	yW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = yW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = yV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = yW
	Wu = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3808)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = Wu
	ZX = *(*float64)(unsafe.Add(a, uint32(c)+3800))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = ZX
	ZY = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[51])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = ZY
	Wv = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[50]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = Wv
	ZZ = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[49])))
	Ww = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[48]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = Ww
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = ZZ
	Z0 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[567])))
	Wx = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[566]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = Wx
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = Z0
	Z1 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[561])))
	Wy = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[80]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = Wy
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = Z1
	Z2 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[569])))
	Wz = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[568]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = Wz
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = Z2
	Z3 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[57])))
	WA = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[56]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = WA
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = Z3
	Z4 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[71])))
	WB = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[70]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = WB
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = Z4
	cZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[631]))) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = cZ
	yX = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = yX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[632]))) = yX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[633]))) = cZ
	cm = b + 1208
	yY = *(*int64)(unsafe.Add(a, uint32(cm)+8))
	yZ = yY + -1
	if 3 < uint64(yZ) {
		goto ef
	}
	switch base.I32_wrap_i64(yZ) {
	default:
	case 1, 2:
		goto ef
	case 3:
		goto tD
	}
	y0 = *(*int64)(unsafe.Add(a, uint32(cm)))
	if 18444492273895866367 < uint64(y0) {
		goto tE
	}
	y1 = y0
tF:
	g0 = y1
eg:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[634]))) = g0
	WC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = WC
	WD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = WD
	cn = b + 1192
	y3 = *(*int64)(unsafe.Add(a, uint32(cn)+8))
	y4 = y3 + -1
	if 3 < uint64(y4) {
		goto eh
	}
	switch base.I32_wrap_i64(y4) {
	default:
	case 1, 2:
		goto eh
	case 3:
		goto tG
	}
	y5 = *(*int64)(unsafe.Add(a, uint32(cn)))
	if 18444492273895866367 < uint64(y5) {
		goto tH
	}
	y6 = y5
tI:
	g1 = y6
ei:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[635]))) = g1
	WE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = WE
	WF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = WF
	co = b + 1176
	y8 = *(*int64)(unsafe.Add(a, uint32(co)+8))
	y9 = y8 + -1
	if 3 < uint64(y9) {
		goto ej
	}
	switch base.I32_wrap_i64(y9) {
	default:
	case 1, 2:
		goto ej
	case 3:
		goto tJ
	}
	za = *(*int64)(unsafe.Add(a, uint32(co)))
	if 18444492273895866367 < uint64(za) {
		goto tK
	}
	zb = za
tL:
	g2 = zb
ek:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[636]))) = g2
	WG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = WG
	WH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = WH
	cp = b + 1160
	zd = *(*int64)(unsafe.Add(a, uint32(cp)+8))
	ze = zd + -1
	if 3 < uint64(ze) {
		goto el
	}
	switch base.I32_wrap_i64(ze) {
	default:
	case 1, 2:
		goto el
	case 3:
		goto tM
	}
	zf = *(*int64)(unsafe.Add(a, uint32(cp)))
	if 18444492273895866367 < uint64(zf) {
		goto tN
	}
	zg = zf
tO:
	g3 = zg
em:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[637]))) = g3
	WI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = WI
	WJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = WJ
	cq = b + 1144
	zi = *(*int64)(unsafe.Add(a, uint32(cq)+8))
	zj = zi + -1
	if 3 < uint64(zj) {
		goto en
	}
	switch base.I32_wrap_i64(zj) {
	default:
	case 1, 2:
		goto en
	case 3:
		goto tP
	}
	zk = *(*int64)(unsafe.Add(a, uint32(cq)))
	if 18444492273895866367 < uint64(zk) {
		goto tQ
	}
	zl = zk
tR:
	g4 = zl
eo:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638]))) = g4
	WK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = WK
	WL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = WL
	cr = b + 1128
	zn = *(*int64)(unsafe.Add(a, uint32(cr)+8))
	zo = zn + -1
	if 3 < uint64(zo) {
		goto ep
	}
	switch base.I32_wrap_i64(zo) {
	default:
	case 1, 2:
		goto ep
	case 3:
		goto tS
	}
	zp = *(*int64)(unsafe.Add(a, uint32(cr)))
	if 18444492273895866367 < uint64(zp) {
		goto tT
	}
	zq = zp
tU:
	g5 = zq
eq:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639]))) = g5
	WM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = WM
	WN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = WN
	cs = b + 1112
	zs = *(*int64)(unsafe.Add(a, uint32(cs)+8))
	zt = zs + -1
	if 3 < uint64(zt) {
		goto er
	}
	switch base.I32_wrap_i64(zt) {
	default:
	case 1, 2:
		goto er
	case 3:
		goto tV
	}
	zu = *(*int64)(unsafe.Add(a, uint32(cs)))
	if 18444492273895866367 < uint64(zu) {
		goto tW
	}
	zv = zu
tX:
	g6 = zv
es:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[640]))) = g6
	WO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = WO
	WP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = WP
	ct = b + 1096
	zx = *(*int64)(unsafe.Add(a, uint32(ct)+8))
	zy = zx + -1
	if 3 < uint64(zy) {
		goto et
	}
	switch base.I32_wrap_i64(zy) {
	default:
	case 1, 2:
		goto et
	case 3:
		goto tY
	}
	zz = *(*int64)(unsafe.Add(a, uint32(ct)))
	if 18444492273895866367 < uint64(zz) {
		goto tZ
	}
	zA = zz
t0:
	g7 = zA
eu:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[641]))) = g7
	WQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = WQ
	WR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = WR
	cu = b + 1080
	zC = *(*int64)(unsafe.Add(a, uint32(cu)+8))
	zD = zC + -1
	if 3 < uint64(zD) {
		goto ev
	}
	switch base.I32_wrap_i64(zD) {
	default:
	case 1, 2:
		goto ev
	case 3:
		goto t1
	}
	zE = *(*int64)(unsafe.Add(a, uint32(cu)))
	if 18444492273895866367 < uint64(zE) {
		goto t2
	}
	zF = zE
t3:
	g8 = zF
ew:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[642]))) = g8
	WS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = WS
	WT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = WT
	cv = b + 1064
	zH = *(*int64)(unsafe.Add(a, uint32(cv)+8))
	zI = zH + -1
	if 3 < uint64(zI) {
		goto ex
	}
	switch base.I32_wrap_i64(zI) {
	default:
	case 1, 2:
		goto ex
	case 3:
		goto t4
	}
	zJ = *(*int64)(unsafe.Add(a, uint32(cv)))
	if 18444492273895866367 < uint64(zJ) {
		goto t5
	}
	zK = zJ
t6:
	g9 = zK
ey:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[643]))) = g9
	WU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = WU
	WV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = WV
	cw = b + 1048
	zM = *(*int64)(unsafe.Add(a, uint32(cw)+8))
	zN = zM + -1
	if 3 < uint64(zN) {
		goto ez
	}
	switch base.I32_wrap_i64(zN) {
	default:
	case 1, 2:
		goto ez
	case 3:
		goto t7
	}
	zO = *(*int64)(unsafe.Add(a, uint32(cw)))
	if 18444492273895866367 < uint64(zO) {
		goto t8
	}
	zP = zO
t9:
	ha = zP
eA:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[644]))) = ha
	WW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = WW
	WX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = WX
	cx = b + 1032
	zR = *(*int64)(unsafe.Add(a, uint32(cx)+8))
	zS = zR + -1
	if 3 < uint64(zS) {
		goto eB
	}
	switch base.I32_wrap_i64(zS) {
	default:
	case 1, 2:
		goto eB
	case 3:
		goto ua
	}
	zT = *(*int64)(unsafe.Add(a, uint32(cx)))
	if 18444492273895866367 < uint64(zT) {
		goto ub
	}
	zU = zT
uc:
	hb = zU
eC:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[645]))) = hb
	zW = 4684592985197772800
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[646]))) = zW
	zX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = zX
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = zW
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = zX
	cy = b + 1016
	zY = *(*int64)(unsafe.Add(a, uint32(cy)+8))
	zZ = zY + -1
	if 3 < uint64(zZ) {
		goto eD
	}
	switch base.I32_wrap_i64(zZ) {
	default:
	case 1, 2:
		goto eD
	case 3:
		goto ud
	}
	z0 = *(*int64)(unsafe.Add(a, uint32(cy)))
	if 18444492273895866367 < uint64(z0) {
		goto ue
	}
	z1 = z0
uf:
	hc = z1
eE:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[648]))) = hc
	WY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = WY
	WZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = WZ
	cz = b + 1000
	z3 = *(*int64)(unsafe.Add(a, uint32(cz)+8))
	z4 = z3 + -1
	if 3 < uint64(z4) {
		goto eF
	}
	switch base.I32_wrap_i64(z4) {
	default:
	case 1, 2:
		goto eF
	case 3:
		goto ug
	}
	z5 = *(*int64)(unsafe.Add(a, uint32(cz)))
	if 18444492273895866367 < uint64(z5) {
		goto uh
	}
	z6 = z5
ui:
	hd = z6
eG:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[649]))) = hd
	W0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = W0
	W1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = W1
	cA = b + 984
	z8 = *(*int64)(unsafe.Add(a, uint32(cA)+8))
	z9 = z8 + -1
	if 3 < uint64(z9) {
		goto eH
	}
	switch base.I32_wrap_i64(z9) {
	default:
	case 1, 2:
		goto eH
	case 3:
		goto uj
	}
	Aa = *(*int64)(unsafe.Add(a, uint32(cA)))
	if 18444492273895866367 < uint64(Aa) {
		goto uk
	}
	Ab = Aa
ul:
	he = Ab
eI:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[650]))) = he
	W2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = W2
	W3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = W3
	W4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = W4
	W5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = W5
	W6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[631])))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = W6
	W7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[630])))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = W7
	Fn2513(m, b+11408, b+968, b+952, b+936, 15, b+6536)
	a = m.M
	Kz = m.ExcPending
	if Kz != 0 {
		goto a
	}
	W8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = W8
	W9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = W9
	goto rQ
dM:
	xz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = xz
	xA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = xA
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = xA
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = xz
	Fn3806(m, b+11408, b+888, 86128, 1195064)
	a = m.M
	Jy = m.ExcPending
	if Jy != 0 {
		goto a
	}
	xB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = xB
	xC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = xC
	cX = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = cX
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = xB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = xC
	VO = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3808)))
	ZA = *(*float64)(unsafe.Add(a, uint32(c)+3800))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = ZA
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = VO
	VP = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[50]))))
	ZB = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[51])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = ZB
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = VP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = cX
	ZC = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[49])))
	VQ = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[48]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = VQ
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = ZC
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = cX
	VR = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[566]))))
	ZD = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[567])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = ZD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = VR
	ZE = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[561])))
	VS = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[80]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = VS
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = ZE
	ZF = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[569])))
	VT = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[568]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = VT
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = ZF
	ZG = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[57])))
	VU = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[56]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = VU
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = ZG
	ZH = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[71])))
	VV = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[70]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = VV
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = ZH
	cY = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[651]))) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[652]))) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cY
	xD = 7
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = xD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[653]))) = xD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[566]))) = cY
	b7 = b + 872
	xE = *(*int64)(unsafe.Add(a, uint32(b7)+8))
	xF = xE + -1
	if 3 < uint64(xF) {
		goto eJ
	}
	switch base.I32_wrap_i64(xF) {
	default:
	case 1, 2:
		goto eJ
	case 3:
		goto um
	}
	xG = *(*int64)(unsafe.Add(a, uint32(b7)))
	if 18444492273895866367 < uint64(xG) {
		goto un
	}
	xH = xG
uo:
	gL = xH
eK:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[654]))) = gL
	VW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = VW
	VX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = VX
	b8 = b + 856
	xJ = *(*int64)(unsafe.Add(a, uint32(b8)+8))
	xK = xJ + -1
	if 3 < uint64(xK) {
		goto eL
	}
	switch base.I32_wrap_i64(xK) {
	default:
	case 1, 2:
		goto eL
	case 3:
		goto up
	}
	xL = *(*int64)(unsafe.Add(a, uint32(b8)))
	if 18444492273895866367 < uint64(xL) {
		goto uq
	}
	xM = xL
ur:
	gM = xM
eM:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[655]))) = gM
	VY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = VY
	VZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = VZ
	b9 = b + 840
	xO = *(*int64)(unsafe.Add(a, uint32(b9)+8))
	xP = xO + -1
	if 3 < uint64(xP) {
		goto eN
	}
	switch base.I32_wrap_i64(xP) {
	default:
	case 1, 2:
		goto eN
	case 3:
		goto us
	}
	xQ = *(*int64)(unsafe.Add(a, uint32(b9)))
	if 18444492273895866367 < uint64(xQ) {
		goto ut
	}
	xR = xQ
uu:
	gN = xR
eO:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[656]))) = gN
	V0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = V0
	V1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = V1
	ca = b + 824
	xT = *(*int64)(unsafe.Add(a, uint32(ca)+8))
	xU = xT + -1
	if 3 < uint64(xU) {
		goto eP
	}
	switch base.I32_wrap_i64(xU) {
	default:
	case 1, 2:
		goto eP
	case 3:
		goto uv
	}
	xV = *(*int64)(unsafe.Add(a, uint32(ca)))
	if 18444492273895866367 < uint64(xV) {
		goto uw
	}
	xW = xV
ux:
	gO = xW
eQ:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = gO
	V2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = V2
	V3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = V3
	cb = b + 808
	xY = *(*int64)(unsafe.Add(a, uint32(cb)+8))
	xZ = xY + -1
	if 3 < uint64(xZ) {
		goto eR
	}
	switch base.I32_wrap_i64(xZ) {
	default:
	case 1, 2:
		goto eR
	case 3:
		goto uy
	}
	x0 = *(*int64)(unsafe.Add(a, uint32(cb)))
	if 18444492273895866367 < uint64(x0) {
		goto uz
	}
	x1 = x0
uA:
	gP = x1
eS:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = gP
	V4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = V4
	V5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = V5
	cc = b + 792
	x3 = *(*int64)(unsafe.Add(a, uint32(cc)+8))
	x4 = x3 + -1
	if 3 < uint64(x4) {
		goto eT
	}
	switch base.I32_wrap_i64(x4) {
	default:
	case 1, 2:
		goto eT
	case 3:
		goto uB
	}
	x5 = *(*int64)(unsafe.Add(a, uint32(cc)))
	if 18444492273895866367 < uint64(x5) {
		goto uC
	}
	x6 = x5
uD:
	gQ = x6
eU:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = gQ
	V6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = V6
	V7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = V7
	cd = b + 776
	x8 = *(*int64)(unsafe.Add(a, uint32(cd)+8))
	x9 = x8 + -1
	if 3 < uint64(x9) {
		goto eV
	}
	switch base.I32_wrap_i64(x9) {
	default:
	case 1, 2:
		goto eV
	case 3:
		goto uE
	}
	ya = *(*int64)(unsafe.Add(a, uint32(cd)))
	if 18444492273895866367 < uint64(ya) {
		goto uF
	}
	yb = ya
uG:
	gR = yb
eW:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = gR
	V8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = V8
	V9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = V9
	ce = b + 760
	yd = *(*int64)(unsafe.Add(a, uint32(ce)+8))
	ye = yd + -1
	if 3 < uint64(ye) {
		goto eX
	}
	switch base.I32_wrap_i64(ye) {
	default:
	case 1, 2:
		goto eX
	case 3:
		goto uH
	}
	yf = *(*int64)(unsafe.Add(a, uint32(ce)))
	if 18444492273895866367 < uint64(yf) {
		goto uI
	}
	yg = yf
uJ:
	gS = yg
eY:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = gS
	Wa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = Wa
	Wb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = Wb
	cf = b + 744
	yi = *(*int64)(unsafe.Add(a, uint32(cf)+8))
	yj = yi + -1
	if 3 < uint64(yj) {
		goto eZ
	}
	switch base.I32_wrap_i64(yj) {
	default:
	case 1, 2:
		goto eZ
	case 3:
		goto uK
	}
	yk = *(*int64)(unsafe.Add(a, uint32(cf)))
	if 18444492273895866367 < uint64(yk) {
		goto uL
	}
	yl = yk
uM:
	gT = yl
e0:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = gT
	Wc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = Wc
	Wd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = Wd
	cg = b + 728
	yn = *(*int64)(unsafe.Add(a, uint32(cg)+8))
	yo = yn + -1
	if 3 < uint64(yo) {
		goto e1
	}
	switch base.I32_wrap_i64(yo) {
	default:
	case 1, 2:
		goto e1
	case 3:
		goto uN
	}
	yp = *(*int64)(unsafe.Add(a, uint32(cg)))
	if 18444492273895866367 < uint64(yp) {
		goto uO
	}
	yq = yp
uP:
	gU = yq
e2:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[663]))) = gU
	We = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = We
	Wf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = Wf
	ch = b + 712
	ys = *(*int64)(unsafe.Add(a, uint32(ch)+8))
	yt = ys + -1
	if 3 < uint64(yt) {
		goto e3
	}
	switch base.I32_wrap_i64(yt) {
	default:
	case 1, 2:
		goto e3
	case 3:
		goto uQ
	}
	yu = *(*int64)(unsafe.Add(a, uint32(ch)))
	if 18444492273895866367 < uint64(yu) {
		goto uR
	}
	yv = yu
uS:
	gV = yv
e4:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[664]))) = gV
	Wg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = Wg
	Wh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = Wh
	ci = b + 696
	yx = *(*int64)(unsafe.Add(a, uint32(ci)+8))
	yy = yx + -1
	if 3 < uint64(yy) {
		goto e5
	}
	switch base.I32_wrap_i64(yy) {
	default:
	case 1, 2:
		goto e5
	case 3:
		goto uT
	}
	yz = *(*int64)(unsafe.Add(a, uint32(ci)))
	if 18444492273895866367 < uint64(yz) {
		goto uU
	}
	yA = yz
uV:
	gW = yA
e6:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[665]))) = gW
	yC = 4684592985197772800
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[666]))) = yC
	yD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[567]))) = yD
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = yC
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = yD
	cj = b + 680
	yE = *(*int64)(unsafe.Add(a, uint32(cj)+8))
	yF = yE + -1
	if 3 < uint64(yF) {
		goto e7
	}
	switch base.I32_wrap_i64(yF) {
	default:
	case 1, 2:
		goto e7
	case 3:
		goto uW
	}
	yG = *(*int64)(unsafe.Add(a, uint32(cj)))
	if 18444492273895866367 < uint64(yG) {
		goto uX
	}
	yH = yG
uY:
	gX = yH
e8:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[667]))) = gX
	Wi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = Wi
	Wj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = Wj
	ck = b + 664
	yJ = *(*int64)(unsafe.Add(a, uint32(ck)+8))
	yK = yJ + -1
	if 3 < uint64(yK) {
		goto e9
	}
	switch base.I32_wrap_i64(yK) {
	default:
	case 1, 2:
		goto e9
	case 3:
		goto uZ
	}
	yL = *(*int64)(unsafe.Add(a, uint32(ck)))
	if 18444492273895866367 < uint64(yL) {
		goto u0
	}
	yM = yL
u1:
	gY = yM
fa:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[668]))) = gY
	Wk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = Wk
	Wl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = Wl
	cl = b + 648
	yO = *(*int64)(unsafe.Add(a, uint32(cl)+8))
	yP = yO + -1
	if 3 < uint64(yP) {
		goto fb
	}
	switch base.I32_wrap_i64(yP) {
	default:
	case 1, 2:
		goto fb
	case 3:
		goto u2
	}
	yQ = *(*int64)(unsafe.Add(a, uint32(cl)))
	if 18444492273895866367 < uint64(yQ) {
		goto u3
	}
	yR = yQ
u4:
	gZ = yR
fc:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[669]))) = gZ
	Wm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = Wm
	Wn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = Wn
	Wo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = Wo
	Wp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = Wp
	Wq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[652])))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = Wq
	Wr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[651])))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = Wr
	Fn2513(m, b+11408, b+632, b+616, b+600, 15, b+6752)
	a = m.M
	J3 = m.ExcPending
	if J3 != 0 {
		goto a
	}
	Ws = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = Ws
	Wt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = Wt
	goto rP
rH:
	if xy == 0 {
		goto dN
	}
	VM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[607])))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = VM
	VN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[608])))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = VN
	Jx = Fn3680(m, b+904)
	a = m.M
	if Jx == 0 {
		goto dN
	}
	goto dM
fd:
	gL = xE<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(DH)) | -2251799813685248
	goto eK
eJ:
	ZI = *(*float64)(unsafe.Add(a, uint32(b7)))
	DH = ZI
	goto fd
um:
	aQ = *(*float64)(unsafe.Add(a, uint32(b7)))
	if base.F64_ge(aQ, float64(0)) == 0 {
		goto u5
	}
	if base.F64_lt(aQ, float64(4.294967296e+09)) != 0 {
		DH = aQ
		goto fd
	}
u5:
	if base.F64_ge(aQ, float64(2.251799813685248e+15)) == 0 {
		goto fe
	}
	if base.F64_lt(aQ, float64(2.251804108652544e+15)) == 0 {
		goto fe
	}
	nl = base.I32_trunc_sat_f64_u(base.F64_add(aQ, float64(-2.251799813685248e+15)))
u6:
	gL = base.I64_extend_i32_u(nl) | -2212217395085312
	goto eK
un:
	xH = 9221120237041090560
	goto uo
fe:
	Jz = 0
	nj = Fn3674(m, Jz, 4)
	a = m.M
	JA = *(*int32)(unsafe.Add(a, _consts[81]))
	es = nj + JA
	xI = base.I64_trunc_sat_f64_u(base.F64_abs(aQ))
	*(*int64)(unsafe.Add(a, uint32(es)+8)) = xI
	*(*int32)(unsafe.Add(a, uint32(es))) = base.F64_lt(aQ, float64(0))
	if uint64(xI) < 4294967296 {
		goto u7
	}
	nk = 2
u8:
	*(*int32)(unsafe.Add(a, uint32(es)+4)) = nk
	nl = nj
	goto u6
u7:
	nk = 1
	goto u8
ff:
	gM = xJ<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(DI)) | -2251799813685248
	goto eM
eL:
	ZJ = *(*float64)(unsafe.Add(a, uint32(b8)))
	DI = ZJ
	goto ff
up:
	aR = *(*float64)(unsafe.Add(a, uint32(b8)))
	if base.F64_ge(aR, float64(0)) == 0 {
		goto u9
	}
	if base.F64_lt(aR, float64(4.294967296e+09)) != 0 {
		DI = aR
		goto ff
	}
u9:
	if base.F64_ge(aR, float64(2.251799813685248e+15)) == 0 {
		goto fg
	}
	if base.F64_lt(aR, float64(2.251804108652544e+15)) == 0 {
		goto fg
	}
	no = base.I32_trunc_sat_f64_u(base.F64_add(aR, float64(-2.251799813685248e+15)))
va:
	gM = base.I64_extend_i32_u(no) | -2212217395085312
	goto eM
uq:
	xM = 9221120237041090560
	goto ur
fg:
	JB = 0
	nm = Fn3674(m, JB, 4)
	a = m.M
	JC = *(*int32)(unsafe.Add(a, _consts[81]))
	et = nm + JC
	xN = base.I64_trunc_sat_f64_u(base.F64_abs(aR))
	*(*int64)(unsafe.Add(a, uint32(et)+8)) = xN
	*(*int32)(unsafe.Add(a, uint32(et))) = base.F64_lt(aR, float64(0))
	if uint64(xN) < 4294967296 {
		goto vb
	}
	nn = 2
vc:
	*(*int32)(unsafe.Add(a, uint32(et)+4)) = nn
	no = nm
	goto va
vb:
	nn = 1
	goto vc
fh:
	gN = xO<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(DJ)) | -2251799813685248
	goto eO
eN:
	ZK = *(*float64)(unsafe.Add(a, uint32(b9)))
	DJ = ZK
	goto fh
us:
	aS = *(*float64)(unsafe.Add(a, uint32(b9)))
	if base.F64_ge(aS, float64(0)) == 0 {
		goto vd
	}
	if base.F64_lt(aS, float64(4.294967296e+09)) != 0 {
		DJ = aS
		goto fh
	}
vd:
	if base.F64_ge(aS, float64(2.251799813685248e+15)) == 0 {
		goto fi
	}
	if base.F64_lt(aS, float64(2.251804108652544e+15)) == 0 {
		goto fi
	}
	nr = base.I32_trunc_sat_f64_u(base.F64_add(aS, float64(-2.251799813685248e+15)))
ve:
	gN = base.I64_extend_i32_u(nr) | -2212217395085312
	goto eO
ut:
	xR = 9221120237041090560
	goto uu
fi:
	JD = 0
	np = Fn3674(m, JD, 4)
	a = m.M
	JE = *(*int32)(unsafe.Add(a, _consts[81]))
	eu = np + JE
	xS = base.I64_trunc_sat_f64_u(base.F64_abs(aS))
	*(*int64)(unsafe.Add(a, uint32(eu)+8)) = xS
	*(*int32)(unsafe.Add(a, uint32(eu))) = base.F64_lt(aS, float64(0))
	if uint64(xS) < 4294967296 {
		goto vf
	}
	nq = 2
vg:
	*(*int32)(unsafe.Add(a, uint32(eu)+4)) = nq
	nr = np
	goto ve
vf:
	nq = 1
	goto vg
fj:
	gO = xT<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(DK)) | -2251799813685248
	goto eQ
eP:
	ZL = *(*float64)(unsafe.Add(a, uint32(ca)))
	DK = ZL
	goto fj
uv:
	aT = *(*float64)(unsafe.Add(a, uint32(ca)))
	if base.F64_ge(aT, float64(0)) == 0 {
		goto vh
	}
	if base.F64_lt(aT, float64(4.294967296e+09)) != 0 {
		DK = aT
		goto fj
	}
vh:
	if base.F64_ge(aT, float64(2.251799813685248e+15)) == 0 {
		goto fk
	}
	if base.F64_lt(aT, float64(2.251804108652544e+15)) == 0 {
		goto fk
	}
	nu = base.I32_trunc_sat_f64_u(base.F64_add(aT, float64(-2.251799813685248e+15)))
vi:
	gO = base.I64_extend_i32_u(nu) | -2212217395085312
	goto eQ
uw:
	xW = 9221120237041090560
	goto ux
fk:
	JF = 0
	ns = Fn3674(m, JF, 4)
	a = m.M
	JG = *(*int32)(unsafe.Add(a, _consts[81]))
	ev = ns + JG
	xX = base.I64_trunc_sat_f64_u(base.F64_abs(aT))
	*(*int64)(unsafe.Add(a, uint32(ev)+8)) = xX
	*(*int32)(unsafe.Add(a, uint32(ev))) = base.F64_lt(aT, float64(0))
	if uint64(xX) < 4294967296 {
		goto vj
	}
	nt = 2
vk:
	*(*int32)(unsafe.Add(a, uint32(ev)+4)) = nt
	nu = ns
	goto vi
vj:
	nt = 1
	goto vk
fl:
	gP = xY<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(DL)) | -2251799813685248
	goto eS
eR:
	ZM = *(*float64)(unsafe.Add(a, uint32(cb)))
	DL = ZM
	goto fl
uy:
	aU = *(*float64)(unsafe.Add(a, uint32(cb)))
	if base.F64_ge(aU, float64(0)) == 0 {
		goto vl
	}
	if base.F64_lt(aU, float64(4.294967296e+09)) != 0 {
		DL = aU
		goto fl
	}
vl:
	if base.F64_ge(aU, float64(2.251799813685248e+15)) == 0 {
		goto fm
	}
	if base.F64_lt(aU, float64(2.251804108652544e+15)) == 0 {
		goto fm
	}
	nx = base.I32_trunc_sat_f64_u(base.F64_add(aU, float64(-2.251799813685248e+15)))
vm:
	gP = base.I64_extend_i32_u(nx) | -2212217395085312
	goto eS
uz:
	x1 = 9221120237041090560
	goto uA
fm:
	JH = 0
	nv = Fn3674(m, JH, 4)
	a = m.M
	JI = *(*int32)(unsafe.Add(a, _consts[81]))
	ew = nv + JI
	x2 = base.I64_trunc_sat_f64_u(base.F64_abs(aU))
	*(*int64)(unsafe.Add(a, uint32(ew)+8)) = x2
	*(*int32)(unsafe.Add(a, uint32(ew))) = base.F64_lt(aU, float64(0))
	if uint64(x2) < 4294967296 {
		goto vn
	}
	nw = 2
vo:
	*(*int32)(unsafe.Add(a, uint32(ew)+4)) = nw
	nx = nv
	goto vm
vn:
	nw = 1
	goto vo
fn:
	gQ = x3<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(DM)) | -2251799813685248
	goto eU
eT:
	ZN = *(*float64)(unsafe.Add(a, uint32(cc)))
	DM = ZN
	goto fn
uB:
	aV = *(*float64)(unsafe.Add(a, uint32(cc)))
	if base.F64_ge(aV, float64(0)) == 0 {
		goto vp
	}
	if base.F64_lt(aV, float64(4.294967296e+09)) != 0 {
		DM = aV
		goto fn
	}
vp:
	if base.F64_ge(aV, float64(2.251799813685248e+15)) == 0 {
		goto fo
	}
	if base.F64_lt(aV, float64(2.251804108652544e+15)) == 0 {
		goto fo
	}
	nA = base.I32_trunc_sat_f64_u(base.F64_add(aV, float64(-2.251799813685248e+15)))
vq:
	gQ = base.I64_extend_i32_u(nA) | -2212217395085312
	goto eU
uC:
	x6 = 9221120237041090560
	goto uD
fo:
	JJ = 0
	ny = Fn3674(m, JJ, 4)
	a = m.M
	JK = *(*int32)(unsafe.Add(a, _consts[81]))
	ex = ny + JK
	x7 = base.I64_trunc_sat_f64_u(base.F64_abs(aV))
	*(*int64)(unsafe.Add(a, uint32(ex)+8)) = x7
	*(*int32)(unsafe.Add(a, uint32(ex))) = base.F64_lt(aV, float64(0))
	if uint64(x7) < 4294967296 {
		goto vr
	}
	nz = 2
vs:
	*(*int32)(unsafe.Add(a, uint32(ex)+4)) = nz
	nA = ny
	goto vq
vr:
	nz = 1
	goto vs
fp:
	gR = x8<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(DN)) | -2251799813685248
	goto eW
eV:
	ZO = *(*float64)(unsafe.Add(a, uint32(cd)))
	DN = ZO
	goto fp
uE:
	aW = *(*float64)(unsafe.Add(a, uint32(cd)))
	if base.F64_ge(aW, float64(0)) == 0 {
		goto vt
	}
	if base.F64_lt(aW, float64(4.294967296e+09)) != 0 {
		DN = aW
		goto fp
	}
vt:
	if base.F64_ge(aW, float64(2.251799813685248e+15)) == 0 {
		goto fq
	}
	if base.F64_lt(aW, float64(2.251804108652544e+15)) == 0 {
		goto fq
	}
	nD = base.I32_trunc_sat_f64_u(base.F64_add(aW, float64(-2.251799813685248e+15)))
vu:
	gR = base.I64_extend_i32_u(nD) | -2212217395085312
	goto eW
uF:
	yb = 9221120237041090560
	goto uG
fq:
	JL = 0
	nB = Fn3674(m, JL, 4)
	a = m.M
	JM = *(*int32)(unsafe.Add(a, _consts[81]))
	ey = nB + JM
	yc = base.I64_trunc_sat_f64_u(base.F64_abs(aW))
	*(*int64)(unsafe.Add(a, uint32(ey)+8)) = yc
	*(*int32)(unsafe.Add(a, uint32(ey))) = base.F64_lt(aW, float64(0))
	if uint64(yc) < 4294967296 {
		goto vv
	}
	nC = 2
vw:
	*(*int32)(unsafe.Add(a, uint32(ey)+4)) = nC
	nD = nB
	goto vu
vv:
	nC = 1
	goto vw
fr:
	gS = yd<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(DO)) | -2251799813685248
	goto eY
eX:
	ZP = *(*float64)(unsafe.Add(a, uint32(ce)))
	DO = ZP
	goto fr
uH:
	aX = *(*float64)(unsafe.Add(a, uint32(ce)))
	if base.F64_ge(aX, float64(0)) == 0 {
		goto vx
	}
	if base.F64_lt(aX, float64(4.294967296e+09)) != 0 {
		DO = aX
		goto fr
	}
vx:
	if base.F64_ge(aX, float64(2.251799813685248e+15)) == 0 {
		goto fs
	}
	if base.F64_lt(aX, float64(2.251804108652544e+15)) == 0 {
		goto fs
	}
	nG = base.I32_trunc_sat_f64_u(base.F64_add(aX, float64(-2.251799813685248e+15)))
vy:
	gS = base.I64_extend_i32_u(nG) | -2212217395085312
	goto eY
uI:
	yg = 9221120237041090560
	goto uJ
fs:
	JN = 0
	nE = Fn3674(m, JN, 4)
	a = m.M
	JO = *(*int32)(unsafe.Add(a, _consts[81]))
	ez = nE + JO
	yh = base.I64_trunc_sat_f64_u(base.F64_abs(aX))
	*(*int64)(unsafe.Add(a, uint32(ez)+8)) = yh
	*(*int32)(unsafe.Add(a, uint32(ez))) = base.F64_lt(aX, float64(0))
	if uint64(yh) < 4294967296 {
		goto vz
	}
	nF = 2
vA:
	*(*int32)(unsafe.Add(a, uint32(ez)+4)) = nF
	nG = nE
	goto vy
vz:
	nF = 1
	goto vA
ft:
	gT = yi<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(DP)) | -2251799813685248
	goto e0
eZ:
	ZQ = *(*float64)(unsafe.Add(a, uint32(cf)))
	DP = ZQ
	goto ft
uK:
	aY = *(*float64)(unsafe.Add(a, uint32(cf)))
	if base.F64_ge(aY, float64(0)) == 0 {
		goto vB
	}
	if base.F64_lt(aY, float64(4.294967296e+09)) != 0 {
		DP = aY
		goto ft
	}
vB:
	if base.F64_ge(aY, float64(2.251799813685248e+15)) == 0 {
		goto fu
	}
	if base.F64_lt(aY, float64(2.251804108652544e+15)) == 0 {
		goto fu
	}
	nJ = base.I32_trunc_sat_f64_u(base.F64_add(aY, float64(-2.251799813685248e+15)))
vC:
	gT = base.I64_extend_i32_u(nJ) | -2212217395085312
	goto e0
uL:
	yl = 9221120237041090560
	goto uM
fu:
	JP = 0
	nH = Fn3674(m, JP, 4)
	a = m.M
	JQ = *(*int32)(unsafe.Add(a, _consts[81]))
	eA = nH + JQ
	ym = base.I64_trunc_sat_f64_u(base.F64_abs(aY))
	*(*int64)(unsafe.Add(a, uint32(eA)+8)) = ym
	*(*int32)(unsafe.Add(a, uint32(eA))) = base.F64_lt(aY, float64(0))
	if uint64(ym) < 4294967296 {
		goto vD
	}
	nI = 2
vE:
	*(*int32)(unsafe.Add(a, uint32(eA)+4)) = nI
	nJ = nH
	goto vC
vD:
	nI = 1
	goto vE
fv:
	gU = yn<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(DQ)) | -2251799813685248
	goto e2
e1:
	ZR = *(*float64)(unsafe.Add(a, uint32(cg)))
	DQ = ZR
	goto fv
uN:
	aZ = *(*float64)(unsafe.Add(a, uint32(cg)))
	if base.F64_ge(aZ, float64(0)) == 0 {
		goto vF
	}
	if base.F64_lt(aZ, float64(4.294967296e+09)) != 0 {
		DQ = aZ
		goto fv
	}
vF:
	if base.F64_ge(aZ, float64(2.251799813685248e+15)) == 0 {
		goto fw
	}
	if base.F64_lt(aZ, float64(2.251804108652544e+15)) == 0 {
		goto fw
	}
	nM = base.I32_trunc_sat_f64_u(base.F64_add(aZ, float64(-2.251799813685248e+15)))
vG:
	gU = base.I64_extend_i32_u(nM) | -2212217395085312
	goto e2
uO:
	yq = 9221120237041090560
	goto uP
fw:
	JR = 0
	nK = Fn3674(m, JR, 4)
	a = m.M
	JS = *(*int32)(unsafe.Add(a, _consts[81]))
	eB = nK + JS
	yr = base.I64_trunc_sat_f64_u(base.F64_abs(aZ))
	*(*int64)(unsafe.Add(a, uint32(eB)+8)) = yr
	*(*int32)(unsafe.Add(a, uint32(eB))) = base.F64_lt(aZ, float64(0))
	if uint64(yr) < 4294967296 {
		goto vH
	}
	nL = 2
vI:
	*(*int32)(unsafe.Add(a, uint32(eB)+4)) = nL
	nM = nK
	goto vG
vH:
	nL = 1
	goto vI
fx:
	gV = ys<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(DR)) | -2251799813685248
	goto e4
e3:
	ZS = *(*float64)(unsafe.Add(a, uint32(ch)))
	DR = ZS
	goto fx
uQ:
	a0 = *(*float64)(unsafe.Add(a, uint32(ch)))
	if base.F64_ge(a0, float64(0)) == 0 {
		goto vJ
	}
	if base.F64_lt(a0, float64(4.294967296e+09)) != 0 {
		DR = a0
		goto fx
	}
vJ:
	if base.F64_ge(a0, float64(2.251799813685248e+15)) == 0 {
		goto fy
	}
	if base.F64_lt(a0, float64(2.251804108652544e+15)) == 0 {
		goto fy
	}
	nP = base.I32_trunc_sat_f64_u(base.F64_add(a0, float64(-2.251799813685248e+15)))
vK:
	gV = base.I64_extend_i32_u(nP) | -2212217395085312
	goto e4
uR:
	yv = 9221120237041090560
	goto uS
fy:
	JT = 0
	nN = Fn3674(m, JT, 4)
	a = m.M
	JU = *(*int32)(unsafe.Add(a, _consts[81]))
	eC = nN + JU
	yw = base.I64_trunc_sat_f64_u(base.F64_abs(a0))
	*(*int64)(unsafe.Add(a, uint32(eC)+8)) = yw
	*(*int32)(unsafe.Add(a, uint32(eC))) = base.F64_lt(a0, float64(0))
	if uint64(yw) < 4294967296 {
		goto vL
	}
	nO = 2
vM:
	*(*int32)(unsafe.Add(a, uint32(eC)+4)) = nO
	nP = nN
	goto vK
vL:
	nO = 1
	goto vM
fz:
	gW = yx<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(DS)) | -2251799813685248
	goto e6
e5:
	ZT = *(*float64)(unsafe.Add(a, uint32(ci)))
	DS = ZT
	goto fz
uT:
	a1 = *(*float64)(unsafe.Add(a, uint32(ci)))
	if base.F64_ge(a1, float64(0)) == 0 {
		goto vN
	}
	if base.F64_lt(a1, float64(4.294967296e+09)) != 0 {
		DS = a1
		goto fz
	}
vN:
	if base.F64_ge(a1, float64(2.251799813685248e+15)) == 0 {
		goto fA
	}
	if base.F64_lt(a1, float64(2.251804108652544e+15)) == 0 {
		goto fA
	}
	nS = base.I32_trunc_sat_f64_u(base.F64_add(a1, float64(-2.251799813685248e+15)))
vO:
	gW = base.I64_extend_i32_u(nS) | -2212217395085312
	goto e6
uU:
	yA = 9221120237041090560
	goto uV
fA:
	JV = 0
	nQ = Fn3674(m, JV, 4)
	a = m.M
	JW = *(*int32)(unsafe.Add(a, _consts[81]))
	eD = nQ + JW
	yB = base.I64_trunc_sat_f64_u(base.F64_abs(a1))
	*(*int64)(unsafe.Add(a, uint32(eD)+8)) = yB
	*(*int32)(unsafe.Add(a, uint32(eD))) = base.F64_lt(a1, float64(0))
	if uint64(yB) < 4294967296 {
		goto vP
	}
	nR = 2
vQ:
	*(*int32)(unsafe.Add(a, uint32(eD)+4)) = nR
	nS = nQ
	goto vO
vP:
	nR = 1
	goto vQ
fB:
	gX = yE<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(DT)) | -2251799813685248
	goto e8
e7:
	ZU = *(*float64)(unsafe.Add(a, uint32(cj)))
	DT = ZU
	goto fB
uW:
	a2 = *(*float64)(unsafe.Add(a, uint32(cj)))
	if base.F64_ge(a2, float64(0)) == 0 {
		goto vR
	}
	if base.F64_lt(a2, float64(4.294967296e+09)) != 0 {
		DT = a2
		goto fB
	}
vR:
	if base.F64_ge(a2, float64(2.251799813685248e+15)) == 0 {
		goto fC
	}
	if base.F64_lt(a2, float64(2.251804108652544e+15)) == 0 {
		goto fC
	}
	nV = base.I32_trunc_sat_f64_u(base.F64_add(a2, float64(-2.251799813685248e+15)))
vS:
	gX = base.I64_extend_i32_u(nV) | -2212217395085312
	goto e8
uX:
	yH = 9221120237041090560
	goto uY
fC:
	JX = 0
	nT = Fn3674(m, JX, 4)
	a = m.M
	JY = *(*int32)(unsafe.Add(a, _consts[81]))
	eE = nT + JY
	yI = base.I64_trunc_sat_f64_u(base.F64_abs(a2))
	*(*int64)(unsafe.Add(a, uint32(eE)+8)) = yI
	*(*int32)(unsafe.Add(a, uint32(eE))) = base.F64_lt(a2, float64(0))
	if uint64(yI) < 4294967296 {
		goto vT
	}
	nU = 2
vU:
	*(*int32)(unsafe.Add(a, uint32(eE)+4)) = nU
	nV = nT
	goto vS
vT:
	nU = 1
	goto vU
fD:
	gY = yJ<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(DU)) | -2251799813685248
	goto fa
e9:
	ZV = *(*float64)(unsafe.Add(a, uint32(ck)))
	DU = ZV
	goto fD
uZ:
	a3 = *(*float64)(unsafe.Add(a, uint32(ck)))
	if base.F64_ge(a3, float64(0)) == 0 {
		goto vV
	}
	if base.F64_lt(a3, float64(4.294967296e+09)) != 0 {
		DU = a3
		goto fD
	}
vV:
	if base.F64_ge(a3, float64(2.251799813685248e+15)) == 0 {
		goto fE
	}
	if base.F64_lt(a3, float64(2.251804108652544e+15)) == 0 {
		goto fE
	}
	nY = base.I32_trunc_sat_f64_u(base.F64_add(a3, float64(-2.251799813685248e+15)))
vW:
	gY = base.I64_extend_i32_u(nY) | -2212217395085312
	goto fa
u0:
	yM = 9221120237041090560
	goto u1
fE:
	JZ = 0
	nW = Fn3674(m, JZ, 4)
	a = m.M
	J0 = *(*int32)(unsafe.Add(a, _consts[81]))
	eF = nW + J0
	yN = base.I64_trunc_sat_f64_u(base.F64_abs(a3))
	*(*int64)(unsafe.Add(a, uint32(eF)+8)) = yN
	*(*int32)(unsafe.Add(a, uint32(eF))) = base.F64_lt(a3, float64(0))
	if uint64(yN) < 4294967296 {
		goto vX
	}
	nX = 2
vY:
	*(*int32)(unsafe.Add(a, uint32(eF)+4)) = nX
	nY = nW
	goto vW
vX:
	nX = 1
	goto vY
fF:
	gZ = yO<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(DV)) | -2251799813685248
	goto fc
fb:
	ZW = *(*float64)(unsafe.Add(a, uint32(cl)))
	DV = ZW
	goto fF
u2:
	a4 = *(*float64)(unsafe.Add(a, uint32(cl)))
	if base.F64_ge(a4, float64(0)) == 0 {
		goto vZ
	}
	if base.F64_lt(a4, float64(4.294967296e+09)) != 0 {
		DV = a4
		goto fF
	}
vZ:
	if base.F64_ge(a4, float64(2.251799813685248e+15)) == 0 {
		goto fG
	}
	if base.F64_lt(a4, float64(2.251804108652544e+15)) == 0 {
		goto fG
	}
	n1 = base.I32_trunc_sat_f64_u(base.F64_add(a4, float64(-2.251799813685248e+15)))
v0:
	gZ = base.I64_extend_i32_u(n1) | -2212217395085312
	goto fc
u3:
	yR = 9221120237041090560
	goto u4
fG:
	J1 = 0
	nZ = Fn3674(m, J1, 4)
	a = m.M
	J2 = *(*int32)(unsafe.Add(a, _consts[81]))
	eG = nZ + J2
	yS = base.I64_trunc_sat_f64_u(base.F64_abs(a4))
	*(*int64)(unsafe.Add(a, uint32(eG)+8)) = yS
	*(*int32)(unsafe.Add(a, uint32(eG))) = base.F64_lt(a4, float64(0))
	if uint64(yS) < 4294967296 {
		goto v1
	}
	n0 = 2
v2:
	*(*int32)(unsafe.Add(a, uint32(eG)+4)) = n0
	n1 = nZ
	goto v0
v1:
	n0 = 1
	goto v2
fH:
	g0 = yY<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(DW)) | -2251799813685248
	goto eg
ef:
	Z5 = *(*float64)(unsafe.Add(a, uint32(cm)))
	DW = Z5
	goto fH
tD:
	a5 = *(*float64)(unsafe.Add(a, uint32(cm)))
	if base.F64_ge(a5, float64(0)) == 0 {
		goto v3
	}
	if base.F64_lt(a5, float64(4.294967296e+09)) != 0 {
		DW = a5
		goto fH
	}
v3:
	if base.F64_ge(a5, float64(2.251799813685248e+15)) == 0 {
		goto fI
	}
	if base.F64_lt(a5, float64(2.251804108652544e+15)) == 0 {
		goto fI
	}
	n4 = base.I32_trunc_sat_f64_u(base.F64_add(a5, float64(-2.251799813685248e+15)))
v4:
	g0 = base.I64_extend_i32_u(n4) | -2212217395085312
	goto eg
tE:
	y1 = 9221120237041090560
	goto tF
fI:
	J5 = 0
	n2 = Fn3674(m, J5, 4)
	a = m.M
	J6 = *(*int32)(unsafe.Add(a, _consts[81]))
	eH = n2 + J6
	y2 = base.I64_trunc_sat_f64_u(base.F64_abs(a5))
	*(*int64)(unsafe.Add(a, uint32(eH)+8)) = y2
	*(*int32)(unsafe.Add(a, uint32(eH))) = base.F64_lt(a5, float64(0))
	if uint64(y2) < 4294967296 {
		goto v5
	}
	n3 = 2
v6:
	*(*int32)(unsafe.Add(a, uint32(eH)+4)) = n3
	n4 = n2
	goto v4
v5:
	n3 = 1
	goto v6
fJ:
	g1 = y3<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(DX)) | -2251799813685248
	goto ei
eh:
	Z6 = *(*float64)(unsafe.Add(a, uint32(cn)))
	DX = Z6
	goto fJ
tG:
	a6 = *(*float64)(unsafe.Add(a, uint32(cn)))
	if base.F64_ge(a6, float64(0)) == 0 {
		goto v7
	}
	if base.F64_lt(a6, float64(4.294967296e+09)) != 0 {
		DX = a6
		goto fJ
	}
v7:
	if base.F64_ge(a6, float64(2.251799813685248e+15)) == 0 {
		goto fK
	}
	if base.F64_lt(a6, float64(2.251804108652544e+15)) == 0 {
		goto fK
	}
	n7 = base.I32_trunc_sat_f64_u(base.F64_add(a6, float64(-2.251799813685248e+15)))
v8:
	g1 = base.I64_extend_i32_u(n7) | -2212217395085312
	goto ei
tH:
	y6 = 9221120237041090560
	goto tI
fK:
	J7 = 0
	n5 = Fn3674(m, J7, 4)
	a = m.M
	J8 = *(*int32)(unsafe.Add(a, _consts[81]))
	eI = n5 + J8
	y7 = base.I64_trunc_sat_f64_u(base.F64_abs(a6))
	*(*int64)(unsafe.Add(a, uint32(eI)+8)) = y7
	*(*int32)(unsafe.Add(a, uint32(eI))) = base.F64_lt(a6, float64(0))
	if uint64(y7) < 4294967296 {
		goto v9
	}
	n6 = 2
wa:
	*(*int32)(unsafe.Add(a, uint32(eI)+4)) = n6
	n7 = n5
	goto v8
v9:
	n6 = 1
	goto wa
fL:
	g2 = y8<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(DY)) | -2251799813685248
	goto ek
ej:
	Z7 = *(*float64)(unsafe.Add(a, uint32(co)))
	DY = Z7
	goto fL
tJ:
	a7 = *(*float64)(unsafe.Add(a, uint32(co)))
	if base.F64_ge(a7, float64(0)) == 0 {
		goto wb
	}
	if base.F64_lt(a7, float64(4.294967296e+09)) != 0 {
		DY = a7
		goto fL
	}
wb:
	if base.F64_ge(a7, float64(2.251799813685248e+15)) == 0 {
		goto fM
	}
	if base.F64_lt(a7, float64(2.251804108652544e+15)) == 0 {
		goto fM
	}
	oa = base.I32_trunc_sat_f64_u(base.F64_add(a7, float64(-2.251799813685248e+15)))
wc:
	g2 = base.I64_extend_i32_u(oa) | -2212217395085312
	goto ek
tK:
	zb = 9221120237041090560
	goto tL
fM:
	J9 = 0
	n8 = Fn3674(m, J9, 4)
	a = m.M
	Ka = *(*int32)(unsafe.Add(a, _consts[81]))
	eJ = n8 + Ka
	zc = base.I64_trunc_sat_f64_u(base.F64_abs(a7))
	*(*int64)(unsafe.Add(a, uint32(eJ)+8)) = zc
	*(*int32)(unsafe.Add(a, uint32(eJ))) = base.F64_lt(a7, float64(0))
	if uint64(zc) < 4294967296 {
		goto wd
	}
	n9 = 2
we:
	*(*int32)(unsafe.Add(a, uint32(eJ)+4)) = n9
	oa = n8
	goto wc
wd:
	n9 = 1
	goto we
fN:
	g3 = zd<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(DZ)) | -2251799813685248
	goto em
el:
	Z8 = *(*float64)(unsafe.Add(a, uint32(cp)))
	DZ = Z8
	goto fN
tM:
	a8 = *(*float64)(unsafe.Add(a, uint32(cp)))
	if base.F64_ge(a8, float64(0)) == 0 {
		goto wf
	}
	if base.F64_lt(a8, float64(4.294967296e+09)) != 0 {
		DZ = a8
		goto fN
	}
wf:
	if base.F64_ge(a8, float64(2.251799813685248e+15)) == 0 {
		goto fO
	}
	if base.F64_lt(a8, float64(2.251804108652544e+15)) == 0 {
		goto fO
	}
	od = base.I32_trunc_sat_f64_u(base.F64_add(a8, float64(-2.251799813685248e+15)))
wg:
	g3 = base.I64_extend_i32_u(od) | -2212217395085312
	goto em
tN:
	zg = 9221120237041090560
	goto tO
fO:
	Kb = 0
	ob = Fn3674(m, Kb, 4)
	a = m.M
	Kc = *(*int32)(unsafe.Add(a, _consts[81]))
	eK = ob + Kc
	zh = base.I64_trunc_sat_f64_u(base.F64_abs(a8))
	*(*int64)(unsafe.Add(a, uint32(eK)+8)) = zh
	*(*int32)(unsafe.Add(a, uint32(eK))) = base.F64_lt(a8, float64(0))
	if uint64(zh) < 4294967296 {
		goto wh
	}
	oc = 2
wi:
	*(*int32)(unsafe.Add(a, uint32(eK)+4)) = oc
	od = ob
	goto wg
wh:
	oc = 1
	goto wi
fP:
	g4 = zi<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(D0)) | -2251799813685248
	goto eo
en:
	Z9 = *(*float64)(unsafe.Add(a, uint32(cq)))
	D0 = Z9
	goto fP
tP:
	a9 = *(*float64)(unsafe.Add(a, uint32(cq)))
	if base.F64_ge(a9, float64(0)) == 0 {
		goto wj
	}
	if base.F64_lt(a9, float64(4.294967296e+09)) != 0 {
		D0 = a9
		goto fP
	}
wj:
	if base.F64_ge(a9, float64(2.251799813685248e+15)) == 0 {
		goto fQ
	}
	if base.F64_lt(a9, float64(2.251804108652544e+15)) == 0 {
		goto fQ
	}
	og = base.I32_trunc_sat_f64_u(base.F64_add(a9, float64(-2.251799813685248e+15)))
wk:
	g4 = base.I64_extend_i32_u(og) | -2212217395085312
	goto eo
tQ:
	zl = 9221120237041090560
	goto tR
fQ:
	Kd = 0
	oe = Fn3674(m, Kd, 4)
	a = m.M
	Ke = *(*int32)(unsafe.Add(a, _consts[81]))
	eL = oe + Ke
	zm = base.I64_trunc_sat_f64_u(base.F64_abs(a9))
	*(*int64)(unsafe.Add(a, uint32(eL)+8)) = zm
	*(*int32)(unsafe.Add(a, uint32(eL))) = base.F64_lt(a9, float64(0))
	if uint64(zm) < 4294967296 {
		goto wl
	}
	of = 2
wm:
	*(*int32)(unsafe.Add(a, uint32(eL)+4)) = of
	og = oe
	goto wk
wl:
	of = 1
	goto wm
fR:
	g5 = zn<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(D1)) | -2251799813685248
	goto eq
ep:
	aaa = *(*float64)(unsafe.Add(a, uint32(cr)))
	D1 = aaa
	goto fR
tS:
	ba = *(*float64)(unsafe.Add(a, uint32(cr)))
	if base.F64_ge(ba, float64(0)) == 0 {
		goto wn
	}
	if base.F64_lt(ba, float64(4.294967296e+09)) != 0 {
		D1 = ba
		goto fR
	}
wn:
	if base.F64_ge(ba, float64(2.251799813685248e+15)) == 0 {
		goto fS
	}
	if base.F64_lt(ba, float64(2.251804108652544e+15)) == 0 {
		goto fS
	}
	oj = base.I32_trunc_sat_f64_u(base.F64_add(ba, float64(-2.251799813685248e+15)))
wo:
	g5 = base.I64_extend_i32_u(oj) | -2212217395085312
	goto eq
tT:
	zq = 9221120237041090560
	goto tU
fS:
	Kf = 0
	oh = Fn3674(m, Kf, 4)
	a = m.M
	Kg = *(*int32)(unsafe.Add(a, _consts[81]))
	eM = oh + Kg
	zr = base.I64_trunc_sat_f64_u(base.F64_abs(ba))
	*(*int64)(unsafe.Add(a, uint32(eM)+8)) = zr
	*(*int32)(unsafe.Add(a, uint32(eM))) = base.F64_lt(ba, float64(0))
	if uint64(zr) < 4294967296 {
		goto wp
	}
	oi = 2
wq:
	*(*int32)(unsafe.Add(a, uint32(eM)+4)) = oi
	oj = oh
	goto wo
wp:
	oi = 1
	goto wq
fT:
	g6 = zs<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(D2)) | -2251799813685248
	goto es
er:
	aab = *(*float64)(unsafe.Add(a, uint32(cs)))
	D2 = aab
	goto fT
tV:
	bb = *(*float64)(unsafe.Add(a, uint32(cs)))
	if base.F64_ge(bb, float64(0)) == 0 {
		goto wr
	}
	if base.F64_lt(bb, float64(4.294967296e+09)) != 0 {
		D2 = bb
		goto fT
	}
wr:
	if base.F64_ge(bb, float64(2.251799813685248e+15)) == 0 {
		goto fU
	}
	if base.F64_lt(bb, float64(2.251804108652544e+15)) == 0 {
		goto fU
	}
	om = base.I32_trunc_sat_f64_u(base.F64_add(bb, float64(-2.251799813685248e+15)))
ws:
	g6 = base.I64_extend_i32_u(om) | -2212217395085312
	goto es
tW:
	zv = 9221120237041090560
	goto tX
fU:
	Kh = 0
	ok = Fn3674(m, Kh, 4)
	a = m.M
	Ki = *(*int32)(unsafe.Add(a, _consts[81]))
	eN = ok + Ki
	zw = base.I64_trunc_sat_f64_u(base.F64_abs(bb))
	*(*int64)(unsafe.Add(a, uint32(eN)+8)) = zw
	*(*int32)(unsafe.Add(a, uint32(eN))) = base.F64_lt(bb, float64(0))
	if uint64(zw) < 4294967296 {
		goto wt
	}
	ol = 2
wu:
	*(*int32)(unsafe.Add(a, uint32(eN)+4)) = ol
	om = ok
	goto ws
wt:
	ol = 1
	goto wu
fV:
	g7 = zx<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(D3)) | -2251799813685248
	goto eu
et:
	aac = *(*float64)(unsafe.Add(a, uint32(ct)))
	D3 = aac
	goto fV
tY:
	bc = *(*float64)(unsafe.Add(a, uint32(ct)))
	if base.F64_ge(bc, float64(0)) == 0 {
		goto wv
	}
	if base.F64_lt(bc, float64(4.294967296e+09)) != 0 {
		D3 = bc
		goto fV
	}
wv:
	if base.F64_ge(bc, float64(2.251799813685248e+15)) == 0 {
		goto fW
	}
	if base.F64_lt(bc, float64(2.251804108652544e+15)) == 0 {
		goto fW
	}
	op = base.I32_trunc_sat_f64_u(base.F64_add(bc, float64(-2.251799813685248e+15)))
ww:
	g7 = base.I64_extend_i32_u(op) | -2212217395085312
	goto eu
tZ:
	zA = 9221120237041090560
	goto t0
fW:
	Kj = 0
	on = Fn3674(m, Kj, 4)
	a = m.M
	Kk = *(*int32)(unsafe.Add(a, _consts[81]))
	eO = on + Kk
	zB = base.I64_trunc_sat_f64_u(base.F64_abs(bc))
	*(*int64)(unsafe.Add(a, uint32(eO)+8)) = zB
	*(*int32)(unsafe.Add(a, uint32(eO))) = base.F64_lt(bc, float64(0))
	if uint64(zB) < 4294967296 {
		goto wx
	}
	oo = 2
wy:
	*(*int32)(unsafe.Add(a, uint32(eO)+4)) = oo
	op = on
	goto ww
wx:
	oo = 1
	goto wy
fX:
	g8 = zC<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(D4)) | -2251799813685248
	goto ew
ev:
	aad = *(*float64)(unsafe.Add(a, uint32(cu)))
	D4 = aad
	goto fX
t1:
	bd = *(*float64)(unsafe.Add(a, uint32(cu)))
	if base.F64_ge(bd, float64(0)) == 0 {
		goto wz
	}
	if base.F64_lt(bd, float64(4.294967296e+09)) != 0 {
		D4 = bd
		goto fX
	}
wz:
	if base.F64_ge(bd, float64(2.251799813685248e+15)) == 0 {
		goto fY
	}
	if base.F64_lt(bd, float64(2.251804108652544e+15)) == 0 {
		goto fY
	}
	os = base.I32_trunc_sat_f64_u(base.F64_add(bd, float64(-2.251799813685248e+15)))
wA:
	g8 = base.I64_extend_i32_u(os) | -2212217395085312
	goto ew
t2:
	zF = 9221120237041090560
	goto t3
fY:
	Kl = 0
	oq = Fn3674(m, Kl, 4)
	a = m.M
	Km = *(*int32)(unsafe.Add(a, _consts[81]))
	eP = oq + Km
	zG = base.I64_trunc_sat_f64_u(base.F64_abs(bd))
	*(*int64)(unsafe.Add(a, uint32(eP)+8)) = zG
	*(*int32)(unsafe.Add(a, uint32(eP))) = base.F64_lt(bd, float64(0))
	if uint64(zG) < 4294967296 {
		goto wB
	}
	or = 2
wC:
	*(*int32)(unsafe.Add(a, uint32(eP)+4)) = or
	os = oq
	goto wA
wB:
	or = 1
	goto wC
fZ:
	g9 = zH<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(D5)) | -2251799813685248
	goto ey
ex:
	aae = *(*float64)(unsafe.Add(a, uint32(cv)))
	D5 = aae
	goto fZ
t4:
	be = *(*float64)(unsafe.Add(a, uint32(cv)))
	if base.F64_ge(be, float64(0)) == 0 {
		goto wD
	}
	if base.F64_lt(be, float64(4.294967296e+09)) != 0 {
		D5 = be
		goto fZ
	}
wD:
	if base.F64_ge(be, float64(2.251799813685248e+15)) == 0 {
		goto f0
	}
	if base.F64_lt(be, float64(2.251804108652544e+15)) == 0 {
		goto f0
	}
	ov = base.I32_trunc_sat_f64_u(base.F64_add(be, float64(-2.251799813685248e+15)))
wE:
	g9 = base.I64_extend_i32_u(ov) | -2212217395085312
	goto ey
t5:
	zK = 9221120237041090560
	goto t6
f0:
	Kn = 0
	ot = Fn3674(m, Kn, 4)
	a = m.M
	Ko = *(*int32)(unsafe.Add(a, _consts[81]))
	eQ = ot + Ko
	zL = base.I64_trunc_sat_f64_u(base.F64_abs(be))
	*(*int64)(unsafe.Add(a, uint32(eQ)+8)) = zL
	*(*int32)(unsafe.Add(a, uint32(eQ))) = base.F64_lt(be, float64(0))
	if uint64(zL) < 4294967296 {
		goto wF
	}
	ou = 2
wG:
	*(*int32)(unsafe.Add(a, uint32(eQ)+4)) = ou
	ov = ot
	goto wE
wF:
	ou = 1
	goto wG
f1:
	ha = zM<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(D6)) | -2251799813685248
	goto eA
ez:
	aaf = *(*float64)(unsafe.Add(a, uint32(cw)))
	D6 = aaf
	goto f1
t7:
	bf = *(*float64)(unsafe.Add(a, uint32(cw)))
	if base.F64_ge(bf, float64(0)) == 0 {
		goto wH
	}
	if base.F64_lt(bf, float64(4.294967296e+09)) != 0 {
		D6 = bf
		goto f1
	}
wH:
	if base.F64_ge(bf, float64(2.251799813685248e+15)) == 0 {
		goto f2
	}
	if base.F64_lt(bf, float64(2.251804108652544e+15)) == 0 {
		goto f2
	}
	oy = base.I32_trunc_sat_f64_u(base.F64_add(bf, float64(-2.251799813685248e+15)))
wI:
	ha = base.I64_extend_i32_u(oy) | -2212217395085312
	goto eA
t8:
	zP = 9221120237041090560
	goto t9
f2:
	Kp = 0
	ow = Fn3674(m, Kp, 4)
	a = m.M
	Kq = *(*int32)(unsafe.Add(a, _consts[81]))
	eR = ow + Kq
	zQ = base.I64_trunc_sat_f64_u(base.F64_abs(bf))
	*(*int64)(unsafe.Add(a, uint32(eR)+8)) = zQ
	*(*int32)(unsafe.Add(a, uint32(eR))) = base.F64_lt(bf, float64(0))
	if uint64(zQ) < 4294967296 {
		goto wJ
	}
	ox = 2
wK:
	*(*int32)(unsafe.Add(a, uint32(eR)+4)) = ox
	oy = ow
	goto wI
wJ:
	ox = 1
	goto wK
f3:
	hb = zR<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(D7)) | -2251799813685248
	goto eC
eB:
	aag = *(*float64)(unsafe.Add(a, uint32(cx)))
	D7 = aag
	goto f3
ua:
	bg = *(*float64)(unsafe.Add(a, uint32(cx)))
	if base.F64_ge(bg, float64(0)) == 0 {
		goto wL
	}
	if base.F64_lt(bg, float64(4.294967296e+09)) != 0 {
		D7 = bg
		goto f3
	}
wL:
	if base.F64_ge(bg, float64(2.251799813685248e+15)) == 0 {
		goto f4
	}
	if base.F64_lt(bg, float64(2.251804108652544e+15)) == 0 {
		goto f4
	}
	oB = base.I32_trunc_sat_f64_u(base.F64_add(bg, float64(-2.251799813685248e+15)))
wM:
	hb = base.I64_extend_i32_u(oB) | -2212217395085312
	goto eC
ub:
	zU = 9221120237041090560
	goto uc
f4:
	Kr = 0
	oz = Fn3674(m, Kr, 4)
	a = m.M
	Ks = *(*int32)(unsafe.Add(a, _consts[81]))
	eS = oz + Ks
	zV = base.I64_trunc_sat_f64_u(base.F64_abs(bg))
	*(*int64)(unsafe.Add(a, uint32(eS)+8)) = zV
	*(*int32)(unsafe.Add(a, uint32(eS))) = base.F64_lt(bg, float64(0))
	if uint64(zV) < 4294967296 {
		goto wN
	}
	oA = 2
wO:
	*(*int32)(unsafe.Add(a, uint32(eS)+4)) = oA
	oB = oz
	goto wM
wN:
	oA = 1
	goto wO
f5:
	hc = zY<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(D8)) | -2251799813685248
	goto eE
eD:
	aah = *(*float64)(unsafe.Add(a, uint32(cy)))
	D8 = aah
	goto f5
ud:
	bh = *(*float64)(unsafe.Add(a, uint32(cy)))
	if base.F64_ge(bh, float64(0)) == 0 {
		goto wP
	}
	if base.F64_lt(bh, float64(4.294967296e+09)) != 0 {
		D8 = bh
		goto f5
	}
wP:
	if base.F64_ge(bh, float64(2.251799813685248e+15)) == 0 {
		goto f6
	}
	if base.F64_lt(bh, float64(2.251804108652544e+15)) == 0 {
		goto f6
	}
	oE = base.I32_trunc_sat_f64_u(base.F64_add(bh, float64(-2.251799813685248e+15)))
wQ:
	hc = base.I64_extend_i32_u(oE) | -2212217395085312
	goto eE
ue:
	z1 = 9221120237041090560
	goto uf
f6:
	Kt = 0
	oC = Fn3674(m, Kt, 4)
	a = m.M
	Ku = *(*int32)(unsafe.Add(a, _consts[81]))
	eT = oC + Ku
	z2 = base.I64_trunc_sat_f64_u(base.F64_abs(bh))
	*(*int64)(unsafe.Add(a, uint32(eT)+8)) = z2
	*(*int32)(unsafe.Add(a, uint32(eT))) = base.F64_lt(bh, float64(0))
	if uint64(z2) < 4294967296 {
		goto wR
	}
	oD = 2
wS:
	*(*int32)(unsafe.Add(a, uint32(eT)+4)) = oD
	oE = oC
	goto wQ
wR:
	oD = 1
	goto wS
f7:
	hd = z3<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(D9)) | -2251799813685248
	goto eG
eF:
	aai = *(*float64)(unsafe.Add(a, uint32(cz)))
	D9 = aai
	goto f7
ug:
	bi = *(*float64)(unsafe.Add(a, uint32(cz)))
	if base.F64_ge(bi, float64(0)) == 0 {
		goto wT
	}
	if base.F64_lt(bi, float64(4.294967296e+09)) != 0 {
		D9 = bi
		goto f7
	}
wT:
	if base.F64_ge(bi, float64(2.251799813685248e+15)) == 0 {
		goto f8
	}
	if base.F64_lt(bi, float64(2.251804108652544e+15)) == 0 {
		goto f8
	}
	oH = base.I32_trunc_sat_f64_u(base.F64_add(bi, float64(-2.251799813685248e+15)))
wU:
	hd = base.I64_extend_i32_u(oH) | -2212217395085312
	goto eG
uh:
	z6 = 9221120237041090560
	goto ui
f8:
	Kv = 0
	oF = Fn3674(m, Kv, 4)
	a = m.M
	Kw = *(*int32)(unsafe.Add(a, _consts[81]))
	eU = oF + Kw
	z7 = base.I64_trunc_sat_f64_u(base.F64_abs(bi))
	*(*int64)(unsafe.Add(a, uint32(eU)+8)) = z7
	*(*int32)(unsafe.Add(a, uint32(eU))) = base.F64_lt(bi, float64(0))
	if uint64(z7) < 4294967296 {
		goto wV
	}
	oG = 2
wW:
	*(*int32)(unsafe.Add(a, uint32(eU)+4)) = oG
	oH = oF
	goto wU
wV:
	oG = 1
	goto wW
f9:
	he = z8<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(Ea)) | -2251799813685248
	goto eI
eH:
	aaj = *(*float64)(unsafe.Add(a, uint32(cA)))
	Ea = aaj
	goto f9
uj:
	bj = *(*float64)(unsafe.Add(a, uint32(cA)))
	if base.F64_ge(bj, float64(0)) == 0 {
		goto wX
	}
	if base.F64_lt(bj, float64(4.294967296e+09)) != 0 {
		Ea = bj
		goto f9
	}
wX:
	if base.F64_ge(bj, float64(2.251799813685248e+15)) == 0 {
		goto ga
	}
	if base.F64_lt(bj, float64(2.251804108652544e+15)) == 0 {
		goto ga
	}
	oK = base.I32_trunc_sat_f64_u(base.F64_add(bj, float64(-2.251799813685248e+15)))
wY:
	he = base.I64_extend_i32_u(oK) | -2212217395085312
	goto eI
uk:
	Ab = 9221120237041090560
	goto ul
ga:
	Kx = 0
	oI = Fn3674(m, Kx, 4)
	a = m.M
	Ky = *(*int32)(unsafe.Add(a, _consts[81]))
	eV = oI + Ky
	Ac = base.I64_trunc_sat_f64_u(base.F64_abs(bj))
	*(*int64)(unsafe.Add(a, uint32(eV)+8)) = Ac
	*(*int32)(unsafe.Add(a, uint32(eV))) = base.F64_lt(bj, float64(0))
	if uint64(Ac) < 4294967296 {
		goto wZ
	}
	oJ = 2
w0:
	*(*int32)(unsafe.Add(a, uint32(eV)+4)) = oJ
	oK = oI
	goto wY
wZ:
	oJ = 1
	goto w0
af:
	hf = Al<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(ak)) | -2251799813685248
	goto d2
s0:
	if base.F64_ge(ak, float64(0)) == 0 {
		goto w1
	}
	if base.F64_lt(ak, float64(4.294967296e+09)) != 0 {
		goto af
	}
w1:
	if base.F64_ge(ak, float64(2.251799813685248e+15)) == 0 {
		goto gb
	}
	if base.F64_lt(ak, float64(2.251804108652544e+15)) == 0 {
		goto gb
	}
	oV = base.I32_trunc_sat_f64_u(base.F64_add(ak, float64(-2.251799813685248e+15)))
w2:
	hf = base.I64_extend_i32_u(oV) | -2212217395085312
	goto d2
s1:
	Ao = 9221120237041090560
	goto s2
gb:
	KA = 0
	oT = Fn3674(m, KA, 4)
	a = m.M
	KB = *(*int32)(unsafe.Add(a, _consts[81]))
	eW = oT + KB
	Ap = base.I64_trunc_sat_f64_u(base.F64_abs(ak))
	*(*int64)(unsafe.Add(a, uint32(eW)+8)) = Ap
	*(*int32)(unsafe.Add(a, uint32(eW))) = base.F64_lt(ak, float64(0))
	if uint64(Ap) < 4294967296 {
		goto w3
	}
	oU = 2
w4:
	*(*int32)(unsafe.Add(a, uint32(eW)+4)) = oU
	oV = oT
	goto w2
w3:
	oU = 1
	goto w4
ag:
	hg = Aq<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(al)) | -2251799813685248
	goto d3
s3:
	if base.F64_ge(al, float64(0)) == 0 {
		goto w5
	}
	if base.F64_lt(al, float64(4.294967296e+09)) != 0 {
		goto ag
	}
w5:
	if base.F64_ge(al, float64(2.251799813685248e+15)) == 0 {
		goto gc
	}
	if base.F64_lt(al, float64(2.251804108652544e+15)) == 0 {
		goto gc
	}
	oY = base.I32_trunc_sat_f64_u(base.F64_add(al, float64(-2.251799813685248e+15)))
w6:
	hg = base.I64_extend_i32_u(oY) | -2212217395085312
	goto d3
s4:
	At = 9221120237041090560
	goto s5
gc:
	KC = 0
	oW = Fn3674(m, KC, 4)
	a = m.M
	KD = *(*int32)(unsafe.Add(a, _consts[81]))
	eX = oW + KD
	Au = base.I64_trunc_sat_f64_u(base.F64_abs(al))
	*(*int64)(unsafe.Add(a, uint32(eX)+8)) = Au
	*(*int32)(unsafe.Add(a, uint32(eX))) = base.F64_lt(al, float64(0))
	if uint64(Au) < 4294967296 {
		goto w7
	}
	oX = 2
w8:
	*(*int32)(unsafe.Add(a, uint32(eX)+4)) = oX
	oY = oW
	goto w6
w7:
	oX = 1
	goto w8
s7:
	if base.F64_ge(G, float64(0)) == 0 {
		goto w9
	}
	if base.F64_lt(G, float64(4.294967296e+09)) != 0 {
		goto s8
	}
w9:
	if base.F64_ge(G, float64(2.251799813685248e+15)) == 0 {
		goto gd
	}
	if base.F64_lt(G, float64(2.251804108652544e+15)) == 0 {
		goto gd
	}
	o1 = base.I32_trunc_sat_f64_u(base.F64_add(G, float64(-2.251799813685248e+15)))
xa:
	hh = base.I64_extend_i32_u(o1) | -2212217395085312
	goto d4
s6:
	Av = base.I64_reinterpret_f64(G)
	if 18444492273895866367 < uint64(Av) {
		goto xb
	}
	Aw = Av
xc:
	hh = Aw
	goto d4
xb:
	Aw = 9221120237041090560
	goto xc
gd:
	KE = 0
	oZ = Fn3674(m, KE, 4)
	a = m.M
	KF = *(*int32)(unsafe.Add(a, _consts[81]))
	eY = oZ + KF
	Ax = base.I64_trunc_sat_f64_u(base.F64_abs(G))
	*(*int64)(unsafe.Add(a, uint32(eY)+8)) = Ax
	*(*int32)(unsafe.Add(a, uint32(eY))) = base.F64_lt(G, float64(0))
	if uint64(Ax) < 4294967296 {
		goto xd
	}
	o0 = 2
xe:
	*(*int32)(unsafe.Add(a, uint32(eY)+4)) = o0
	o1 = oZ
	goto xa
xd:
	o0 = 1
	goto xe
ta:
	if base.F64_ge(H, float64(0)) == 0 {
		goto xf
	}
	if base.F64_lt(H, float64(4.294967296e+09)) != 0 {
		goto tb
	}
xf:
	if base.F64_ge(H, float64(2.251799813685248e+15)) == 0 {
		goto ge
	}
	if base.F64_lt(H, float64(2.251804108652544e+15)) == 0 {
		goto ge
	}
	o4 = base.I32_trunc_sat_f64_u(base.F64_add(H, float64(-2.251799813685248e+15)))
xg:
	hi = base.I64_extend_i32_u(o4) | -2212217395085312
	goto d5
s9:
	Ay = base.I64_reinterpret_f64(H)
	if 18444492273895866367 < uint64(Ay) {
		goto xh
	}
	Az = Ay
xi:
	hi = Az
	goto d5
xh:
	Az = 9221120237041090560
	goto xi
ge:
	KG = 0
	o2 = Fn3674(m, KG, 4)
	a = m.M
	KH = *(*int32)(unsafe.Add(a, _consts[81]))
	eZ = o2 + KH
	AA = base.I64_trunc_sat_f64_u(base.F64_abs(H))
	*(*int64)(unsafe.Add(a, uint32(eZ)+8)) = AA
	*(*int32)(unsafe.Add(a, uint32(eZ))) = base.F64_lt(H, float64(0))
	if uint64(AA) < 4294967296 {
		goto xj
	}
	o3 = 2
xk:
	*(*int32)(unsafe.Add(a, uint32(eZ)+4)) = o3
	o4 = o2
	goto xg
xj:
	o3 = 1
	goto xk
td:
	if base.F64_ge(I, float64(0)) == 0 {
		goto xl
	}
	if base.F64_lt(I, float64(4.294967296e+09)) != 0 {
		goto te
	}
xl:
	if base.F64_ge(I, float64(2.251799813685248e+15)) == 0 {
		goto gf
	}
	if base.F64_lt(I, float64(2.251804108652544e+15)) == 0 {
		goto gf
	}
	o7 = base.I32_trunc_sat_f64_u(base.F64_add(I, float64(-2.251799813685248e+15)))
xm:
	hj = base.I64_extend_i32_u(o7) | -2212217395085312
	goto d6
tc:
	AB = base.I64_reinterpret_f64(I)
	if 18444492273895866367 < uint64(AB) {
		goto xn
	}
	AC = AB
xo:
	hj = AC
	goto d6
xn:
	AC = 9221120237041090560
	goto xo
gf:
	KI = 0
	o5 = Fn3674(m, KI, 4)
	a = m.M
	KJ = *(*int32)(unsafe.Add(a, _consts[81]))
	e0 = o5 + KJ
	AD = base.I64_trunc_sat_f64_u(base.F64_abs(I))
	*(*int64)(unsafe.Add(a, uint32(e0)+8)) = AD
	*(*int32)(unsafe.Add(a, uint32(e0))) = base.F64_lt(I, float64(0))
	if uint64(AD) < 4294967296 {
		goto xp
	}
	o6 = 2
xq:
	*(*int32)(unsafe.Add(a, uint32(e0)+4)) = o6
	o7 = o5
	goto xm
xp:
	o6 = 1
	goto xq
ah:
	hk = cV<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto d7
tf:
	if base.F64_ge(l, float64(0)) == 0 {
		goto xr
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto ah
	}
xr:
	if base.F64_ge(l, float64(2.251799813685248e+15)) == 0 {
		goto gg
	}
	if base.F64_lt(l, float64(2.251804108652544e+15)) == 0 {
		goto gg
	}
	pa = base.I32_trunc_sat_f64_u(base.F64_add(l, float64(-2.251799813685248e+15)))
xs:
	hk = base.I64_extend_i32_u(pa) | -2212217395085312
	goto d7
tg:
	AG = 9221120237041090560
	goto th
gg:
	KK = 0
	o8 = Fn3674(m, KK, 4)
	a = m.M
	KL = *(*int32)(unsafe.Add(a, _consts[81]))
	e1 = o8 + KL
	AH = base.I64_trunc_sat_f64_u(base.F64_abs(l))
	*(*int64)(unsafe.Add(a, uint32(e1)+8)) = AH
	*(*int32)(unsafe.Add(a, uint32(e1))) = base.F64_lt(l, float64(0))
	if uint64(AH) < 4294967296 {
		goto xt
	}
	o9 = 2
xu:
	*(*int32)(unsafe.Add(a, uint32(e1)+4)) = o9
	pa = o8
	goto xs
xt:
	o9 = 1
	goto xu
tj:
	if base.F64_ge(J, float64(0)) == 0 {
		goto xv
	}
	if base.F64_lt(J, float64(4.294967296e+09)) != 0 {
		goto tk
	}
xv:
	if base.F64_ge(J, float64(2.251799813685248e+15)) == 0 {
		goto gh
	}
	if base.F64_lt(J, float64(2.251804108652544e+15)) == 0 {
		goto gh
	}
	pd = base.I32_trunc_sat_f64_u(base.F64_add(J, float64(-2.251799813685248e+15)))
xw:
	hl = base.I64_extend_i32_u(pd) | -2212217395085312
	goto d8
ti:
	AI = base.I64_reinterpret_f64(J)
	if 18444492273895866367 < uint64(AI) {
		goto xx
	}
	AJ = AI
xy:
	hl = AJ
	goto d8
xx:
	AJ = 9221120237041090560
	goto xy
gh:
	KM = 0
	pb = Fn3674(m, KM, 4)
	a = m.M
	KN = *(*int32)(unsafe.Add(a, _consts[81]))
	e2 = pb + KN
	AK = base.I64_trunc_sat_f64_u(base.F64_abs(J))
	*(*int64)(unsafe.Add(a, uint32(e2)+8)) = AK
	*(*int32)(unsafe.Add(a, uint32(e2))) = base.F64_lt(J, float64(0))
	if uint64(AK) < 4294967296 {
		goto xz
	}
	pc = 2
xA:
	*(*int32)(unsafe.Add(a, uint32(e2)+4)) = pc
	pd = pb
	goto xw
xz:
	pc = 1
	goto xA
tm:
	if base.F64_ge(K, float64(0)) == 0 {
		goto xB
	}
	if base.F64_lt(K, float64(4.294967296e+09)) != 0 {
		goto tn
	}
xB:
	if base.F64_ge(K, float64(2.251799813685248e+15)) == 0 {
		goto gi
	}
	if base.F64_lt(K, float64(2.251804108652544e+15)) == 0 {
		goto gi
	}
	pg = base.I32_trunc_sat_f64_u(base.F64_add(K, float64(-2.251799813685248e+15)))
xC:
	hm = base.I64_extend_i32_u(pg) | -2212217395085312
	goto d9
tl:
	AL = base.I64_reinterpret_f64(K)
	if 18444492273895866367 < uint64(AL) {
		goto xD
	}
	AM = AL
xE:
	hm = AM
	goto d9
xD:
	AM = 9221120237041090560
	goto xE
gi:
	KO = 0
	pe = Fn3674(m, KO, 4)
	a = m.M
	KP = *(*int32)(unsafe.Add(a, _consts[81]))
	e3 = pe + KP
	AN = base.I64_trunc_sat_f64_u(base.F64_abs(K))
	*(*int64)(unsafe.Add(a, uint32(e3)+8)) = AN
	*(*int32)(unsafe.Add(a, uint32(e3))) = base.F64_lt(K, float64(0))
	if uint64(AN) < 4294967296 {
		goto xF
	}
	pf = 2
xG:
	*(*int32)(unsafe.Add(a, uint32(e3)+4)) = pf
	pg = pe
	goto xC
xF:
	pf = 1
	goto xG
tp:
	if base.F64_ge(L, float64(0)) == 0 {
		goto xH
	}
	if base.F64_lt(L, float64(4.294967296e+09)) != 0 {
		goto tq
	}
xH:
	if base.F64_ge(L, float64(2.251799813685248e+15)) == 0 {
		goto gj
	}
	if base.F64_lt(L, float64(2.251804108652544e+15)) == 0 {
		goto gj
	}
	pj = base.I32_trunc_sat_f64_u(base.F64_add(L, float64(-2.251799813685248e+15)))
xI:
	hn = base.I64_extend_i32_u(pj) | -2212217395085312
	goto ea
to:
	AO = base.I64_reinterpret_f64(L)
	if 18444492273895866367 < uint64(AO) {
		goto xJ
	}
	AP = AO
xK:
	hn = AP
	goto ea
xJ:
	AP = 9221120237041090560
	goto xK
gj:
	KQ = 0
	ph = Fn3674(m, KQ, 4)
	a = m.M
	KR = *(*int32)(unsafe.Add(a, _consts[81]))
	e4 = ph + KR
	AQ = base.I64_trunc_sat_f64_u(base.F64_abs(L))
	*(*int64)(unsafe.Add(a, uint32(e4)+8)) = AQ
	*(*int32)(unsafe.Add(a, uint32(e4))) = base.F64_lt(L, float64(0))
	if uint64(AQ) < 4294967296 {
		goto xL
	}
	pi = 2
xM:
	*(*int32)(unsafe.Add(a, uint32(e4)+4)) = pi
	pj = ph
	goto xI
xL:
	pi = 1
	goto xM
ts:
	if base.F64_ge(N, float64(0)) == 0 {
		goto xN
	}
	if base.F64_lt(N, float64(4.294967296e+09)) != 0 {
		goto tt
	}
xN:
	if base.F64_ge(N, float64(2.251799813685248e+15)) == 0 {
		goto gk
	}
	if base.F64_lt(N, float64(2.251804108652544e+15)) == 0 {
		goto gk
	}
	pm = base.I32_trunc_sat_f64_u(base.F64_add(N, float64(-2.251799813685248e+15)))
xO:
	ho = base.I64_extend_i32_u(pm) | -2212217395085312
	goto eb
tr:
	AR = base.I64_reinterpret_f64(N)
	if 18444492273895866367 < uint64(AR) {
		goto xP
	}
	AS = AR
xQ:
	ho = AS
	goto eb
xP:
	AS = 9221120237041090560
	goto xQ
gk:
	KS = 0
	pk = Fn3674(m, KS, 4)
	a = m.M
	KT = *(*int32)(unsafe.Add(a, _consts[81]))
	e5 = pk + KT
	AT = base.I64_trunc_sat_f64_u(base.F64_abs(N))
	*(*int64)(unsafe.Add(a, uint32(e5)+8)) = AT
	*(*int32)(unsafe.Add(a, uint32(e5))) = base.F64_lt(N, float64(0))
	if uint64(AT) < 4294967296 {
		goto xR
	}
	pl = 2
xS:
	*(*int32)(unsafe.Add(a, uint32(e5)+4)) = pl
	pm = pk
	goto xO
xR:
	pl = 1
	goto xS
ai:
	hp = AU<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(am)) | -2251799813685248
	goto ec
tu:
	if base.F64_ge(am, float64(0)) == 0 {
		goto xT
	}
	if base.F64_lt(am, float64(4.294967296e+09)) != 0 {
		goto ai
	}
xT:
	if base.F64_ge(am, float64(2.251799813685248e+15)) == 0 {
		goto gl
	}
	if base.F64_lt(am, float64(2.251804108652544e+15)) == 0 {
		goto gl
	}
	pp = base.I32_trunc_sat_f64_u(base.F64_add(am, float64(-2.251799813685248e+15)))
xU:
	hp = base.I64_extend_i32_u(pp) | -2212217395085312
	goto ec
tv:
	AX = 9221120237041090560
	goto tw
gl:
	KU = 0
	pn = Fn3674(m, KU, 4)
	a = m.M
	KV = *(*int32)(unsafe.Add(a, _consts[81]))
	e6 = pn + KV
	AY = base.I64_trunc_sat_f64_u(base.F64_abs(am))
	*(*int64)(unsafe.Add(a, uint32(e6)+8)) = AY
	*(*int32)(unsafe.Add(a, uint32(e6))) = base.F64_lt(am, float64(0))
	if uint64(AY) < 4294967296 {
		goto xV
	}
	po = 2
xW:
	*(*int32)(unsafe.Add(a, uint32(e6)+4)) = po
	pp = pn
	goto xU
xV:
	po = 1
	goto xW
ty:
	if base.F64_ge(O, float64(0)) == 0 {
		goto xX
	}
	if base.F64_lt(O, float64(4.294967296e+09)) != 0 {
		goto tz
	}
xX:
	if base.F64_ge(O, float64(2.251799813685248e+15)) == 0 {
		goto gm
	}
	if base.F64_lt(O, float64(2.251804108652544e+15)) == 0 {
		goto gm
	}
	ps = base.I32_trunc_sat_f64_u(base.F64_add(O, float64(-2.251799813685248e+15)))
xY:
	hq = base.I64_extend_i32_u(ps) | -2212217395085312
	goto ed
tx:
	AZ = base.I64_reinterpret_f64(O)
	if 18444492273895866367 < uint64(AZ) {
		goto xZ
	}
	A0 = AZ
x0:
	hq = A0
	goto ed
xZ:
	A0 = 9221120237041090560
	goto x0
gm:
	KW = 0
	pq = Fn3674(m, KW, 4)
	a = m.M
	KX = *(*int32)(unsafe.Add(a, _consts[81]))
	e7 = pq + KX
	A1 = base.I64_trunc_sat_f64_u(base.F64_abs(O))
	*(*int64)(unsafe.Add(a, uint32(e7)+8)) = A1
	*(*int32)(unsafe.Add(a, uint32(e7))) = base.F64_lt(O, float64(0))
	if uint64(A1) < 4294967296 {
		goto x1
	}
	pr = 2
x2:
	*(*int32)(unsafe.Add(a, uint32(e7)+4)) = pr
	ps = pq
	goto xY
x1:
	pr = 1
	goto x2
aj:
	hr = A2<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(an)) | -2251799813685248
	goto ee
tA:
	if base.F64_ge(an, float64(0)) == 0 {
		goto x3
	}
	if base.F64_lt(an, float64(4.294967296e+09)) != 0 {
		goto aj
	}
x3:
	if base.F64_ge(an, float64(2.251799813685248e+15)) == 0 {
		goto gn
	}
	if base.F64_lt(an, float64(2.251804108652544e+15)) == 0 {
		goto gn
	}
	pv = base.I32_trunc_sat_f64_u(base.F64_add(an, float64(-2.251799813685248e+15)))
x4:
	hr = base.I64_extend_i32_u(pv) | -2212217395085312
	goto ee
tB:
	A5 = 9221120237041090560
	goto tC
gn:
	KY = 0
	pt = Fn3674(m, KY, 4)
	a = m.M
	KZ = *(*int32)(unsafe.Add(a, _consts[81]))
	e8 = pt + KZ
	A6 = base.I64_trunc_sat_f64_u(base.F64_abs(an))
	*(*int64)(unsafe.Add(a, uint32(e8)+8)) = A6
	*(*int32)(unsafe.Add(a, uint32(e8))) = base.F64_lt(an, float64(0))
	if uint64(A6) < 4294967296 {
		goto x5
	}
	pu = 2
x6:
	*(*int32)(unsafe.Add(a, uint32(e8)+4)) = pu
	pv = pt
	goto x4
x5:
	pu = 1
	goto x6
rI:
	K3 = Fn3696(m, py, px)
	a = m.M
	h = K3
	goto rJ
ae:
	c1 = A9<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(ao)) | -2251799813685248
	goto dO
rK:
	if base.F64_ge(ao, float64(0)) == 0 {
		goto x7
	}
	if base.F64_lt(ao, float64(4.294967296e+09)) != 0 {
		goto ae
	}
x7:
	if base.F64_ge(ao, float64(2.251799813685248e+15)) == 0 {
		goto gp
	}
	if base.F64_lt(ao, float64(2.251804108652544e+15)) == 0 {
		goto gp
	}
	pD = base.I32_trunc_sat_f64_u(base.F64_add(ao, float64(-2.251799813685248e+15)))
x8:
	c1 = base.I64_extend_i32_u(pD) | -2212217395085312
	goto dO
rL:
	Bc = 9221120237041090560
	goto rM
gp:
	K4 = 0
	pB = Fn3674(m, K4, 4)
	a = m.M
	K5 = *(*int32)(unsafe.Add(a, _consts[81]))
	fa = pB + K5
	Bd = base.I64_trunc_sat_f64_u(base.F64_abs(ao))
	*(*int64)(unsafe.Add(a, uint32(fa)+8)) = Bd
	*(*int32)(unsafe.Add(a, uint32(fa))) = base.F64_lt(ao, float64(0))
	if uint64(Bd) < 4294967296 {
		goto x9
	}
	pC = 2
ya:
	*(*int32)(unsafe.Add(a, uint32(fa)+4)) = pC
	pD = pB
	goto x8
x9:
	pC = 1
	goto ya
rN:
	Be = -2243003720663040
	goto rO
}
func Fn1220(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var J, b, K, L, N, c, l, n, O, o, p, P, q, r, Q, s int32
	var t, R, S, T, U int32
	var g, u, v, V, W, X, Y, Z, aa, w, x, y, h, ab, ac, ad int64
	var ae, af, z int64
	var A, B, C, ag, d, D, i, E, ah, e, F, j, G, ai, f, H float64
	var k, I, aj, ak, al, am float64
	J = m.G0
	b = J - 2320
	m.G0 = b
	if 33030144 <= uint32(b+272) {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(K-(b+272)) < 131073 {
		goto b
	}
	Fn1427(m, b+272)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
b:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g
	N = *(*int32)(unsafe.Add(a, _consts[81]))
	c = N + l1
	u = int64(*(*uint8)(unsafe.Add(a, uint32(c)+4064)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = u
	A = *(*float64)(unsafe.Add(a, uint32(c)+4056))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = A
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4080)))
	B = *(*float64)(unsafe.Add(a, uint32(c)+4072))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = B
	v = 255
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = base.I64_extend_i32_u(l) & v
	C = *(*float64)(unsafe.Add(a, uint32(c)+4088))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[82]))))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = base.I64_extend_i32_u(n) & v
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = C
	if u == 1 {
		d = A
		goto c
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = W
	Fn1523(m, b+160, b+96)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	ag = *(*float64)(unsafe.Add(a, uint32(b)+160))
	d = ag
c:
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto d
	}
	p = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
e:
	if l&255 == 1 {
		e = B
		goto f
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Fn1523(m, b+144, b+80)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	ah = *(*float64)(unsafe.Add(a, uint32(b)+144))
	e = ah
f:
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto g
	}
	r = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
h:
	if n&255 == 1 {
		f = C
		goto i
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aa
	Fn1523(m, b+128, b+64)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	ai = *(*float64)(unsafe.Add(a, uint32(b)+128))
	f = ai
i:
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto j
	}
	t = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
k:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[92]))))
	if R != 1 {
		goto l
	}
	aj = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[93])))
	if base.F64_eq(aj, base.F64_convert_i32_s((t|r)&p)) != 0 {
		goto m
	}
l:
	ak = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[670])))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = ak
	w = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[671]))))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = w
	x = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[672]))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = x
	al = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[673])))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = al
	y = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[674]))))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = y
	am = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[675])))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = am
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = w
	ab = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	ac = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	ad = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b))) = ad
	Fn2469(m, b+160, b+48, b+32, b+16, b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
n:
	U = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if U == 0 {
		goto o
	}
	ae = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = af
p:
	m.G0 = b + 2320
	return
a:
	return
d:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		o = 0
		goto q
	}
	D = float64(4.294967296e+09)
	i = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), D)), d)
	if base.F64_lt(i, float64(0)) != 0 {
		goto r
	}
	E = i
s:
	o = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(E))
q:
	p = o
	goto e
r:
	E = base.F64_add(i, D)
	goto s
g:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		q = 0
		goto t
	}
	F = float64(4.294967296e+09)
	j = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), F)), e)
	if base.F64_lt(j, float64(0)) != 0 {
		goto u
	}
	G = j
v:
	q = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(G))
t:
	r = q
	goto h
u:
	G = base.F64_add(j, F)
	goto v
j:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		s = 0
		goto w
	}
	H = float64(4.294967296e+09)
	k = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), H)), f)
	if base.F64_lt(k, float64(0)) != 0 {
		goto x
	}
	I = k
y:
	s = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(I))
w:
	t = s
	goto k
x:
	I = base.F64_add(k, H)
	goto y
m:
	Fn1217(m, b+160, l1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto n
o:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
	goto p
}
func Fn2432(m *base.Module) {
	return
}
func Fn2514(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var ki, b, gA, gB, c, kj, bU, dE, bV, gC, bW, bX, gD, kk, gE, gF int32
	var dF, bY, kl, km, kn, ko, d, gG, gH, bZ, gI, gJ, dG, gK, kp, b0 int32
	var dH, b1, gL, b2, b3, gM, kq, gN, gO, dI, b4, kr, ks, kt, ku, e int32
	var gP, gQ, b5, gR, gS, dJ, gT, kv, b6, dK, b7, gU, b8, b9, gV, kw int32
	var gW, gX, dL, ca, kx, ky, kz, kA, f, gY, gZ, cb, g0, g1, dM, g2 int32
	var kB, kC, g3, dN, cc, g4, cd, ce, g5, kD, g6, g7, dO, cf, kE, kF int32
	var kG, kH, g, g8, g9, cg, ha, dP, dQ, hb, ch, dR, ci, hc, cj, ck int32
	var hd, kI, he, hf, dS, cl, kJ, kK, kL, kM, h, hg, hh, cm, hi, hj int32
	var dT, hk, kN, hl, dU, cn, hm, co, cp, hn, kO, ho, hp, dV, cq, kP int32
	var kQ, kR, kS, i, hq, hr, cr, hs, dW, dX, ht, dY, hu, dZ, cs, hv int32
	var ct, cu, hw, kT, hx, hy, d0, cv, kU, kV, kW, kX, j, hz, hA, cw int32
	var hB, hC, d1, hD, hE, d2, cx, hF, cy, cz, hG, kY, hH, hI, d3, cA int32
	var kZ, k0, k1, k2, k, hJ, hK, cB, hL, d4, d5, hM, d6, d7, cC, hN int32
	var cD, cE, hO, k3, hP, hQ, d8, cF, k4, k5, k6, k7, l, hR, hS, cG int32
	var hT, hU, d9, hV, cH, ea, cI, hW, cJ, cK, hX, k8, hY, hZ, eb, cL int32
	var k9, la, lb, lc, n, h0, h1, cM, h2, h3, ec, h4, ld, ed, ee, cN int32
	var h5, cO, cP, h6, le, h7, h8, ef, cQ, lf, lg, lh, li, o, h9, ia int32
	var cR, ib, eg, ic, id, eh, cS, ie, lj, ei, cT, ig, cU, cV, ih, lk int32
	var ii, ij, ej, cW, ll, lm, ln, lo, p, ik, il, cX, im, ek, in, io int32
	var lp, el, em, cY, ip, cZ, c0, iq, lq, ir, is, en, c1, lr, ls, lt int32
	var lu, q, it, iu, c2, iv, eo, iw, ix, iy, ep, c3, iz, c4, c5, iA int32
	var lv, iB, iC, eq, c6, lw, lx, ly, lz, r, iD, iE, c7, iF, er, es int32
	var iG, lA, iH, et, c8, iI, c9, da, iJ, lB, iK, iL, eu, db, lC, lD int32
	var lE, lF, s, iM, iN, dc, iO, ev, ew, iP, iQ, ex, dd, iR, de, df int32
	var iS, lG, iT, iU, ey, dg, lH, lI, lJ, lK, t, iV, iW, dh, iX, ez int32
	var eA, iY, iZ, eB, di, i0, dj, dk, i1, lL, i2, i3, eC, dl, lM, lN int32
	var lO, lP, u, i4, i5, dm, i6, eD, eE, i7, i8, dn, eF, do, i9, dp int32
	var dq, ja, lQ, jb, jc, eG, dr, lR, lS, lT, lU, v, jd, je, ds, jf int32
	var jg, eH, jh, ji, lV, jj, jk, eI, dt, jl, du, dv, jm, lW, jn, jo int32
	var eJ, dw, lX, lY, lZ, l8, w, jp, jq, dx, jr, eK, eL, js, jt, l9 int32
	var ma, X, Y, Z, aa, mb, ju, mc, jv, jw, jx, jy, jz, jA, jB, jC int32
	var md, jD, jE, jF, jG, jH, jI, jJ, jK, jL, jM, me, mf, mg, mh, mi int32
	var mj, mk, ml, mm, mn, mo, mp, mq, mr, ms, mt, mu, mv, mw, mx, my int32
	var mz, jN, eM, dy, jO, dz, dA, jP, mA, jQ, jR, eN, dB, mB, mC, mD int32
	var mE, x, jS, jT, dC, jU, eO, eP, jV, mF, mG, mH, mI, mJ, mK int32
	var y, mL, mM, jW, mN, mO, mP, mQ, mR, z, mS, mT, jX, mU, ab, A int64
	var mV, mW, jY, mX, mY, mZ, m0, m1, ac, ad, m2, m3, m4, m5, B, m6 int64
	var m7, ae, C, m8, m9, jZ, na, nb, nc, D, nd, ne, af, E, nf, ng int64
	var F, nh, ni, ag, G, nj, nk, H, nl, nm, j0, nn, I, no, np, J int64
	var nq, nr, ns, nt, nu, nv, K, nw, nx, ah, ai, aj, ak, al, am, L int64
	var ny, nz, j1, nA, nB, nC, nD, nE, N, nF, nG, an, O, nH, nI, ao int64
	var P, nJ, nK, ap, aq, ar, as, at, au, av, aw, ax, ay, Q, nL, nM int64
	var j2, nN, nO, nP, nQ, nR, nS, nT, az, R, nU, nV, j3, nW, nX, nY int64
	var j4, S, j5, T, j6, U, V, j7, nZ, n0, n1, n2, n3, n4, n5, n6 int64
	var n7, n8, eQ, aA, eR, n9, oa, ob, oc, od, oe, of, og, oh, oi, eS int64
	var aB, eT, aC, eU, aD, eV, aE, eW, aF, eX, aG, eY, aH, eZ, aI, e0 int64
	var oj, ok, ol, om, on, oo, op, oq, or, os, ot, ou, ov, ow, ox, oy int64
	var oz, oA, oB, oC, oD, oE, e1, aJ, e2, aK, e3, aL, e4, aM, e5, aN int64
	var e6, aO, e7, aP, e8, aQ, e9, aR, fa, aS, fb, aT, fc, aU, fd, aV int64
	var fe, aW, ff, oF, oG, oH, oI, oJ, oK, oL, oM, oN, oO, oP, oQ, oR int64
	var oS, oT, oU, oV, oW, oX, oY, oZ, o0, o1, o2, o3, o4, o5, o6, o7 int64
	var o8, o9, pa, pb, pc, fg, aX, fh, aY, fi, aZ, fj, a0, fk, a1, fl int64
	var a2, fm, a3, fn, a4, fo, a5, fp, a6, fq, a7, fr, a8, fs, a9, ft int64
	var pd, pe, pf, pg, ph, pi, pj, pk, pl, pm, pn, po, pp, pq, pr, ps int64
	var pt, pu, pv, pw, px, py, pz, pA, pB, pC, pD, pE, pF, pG, pH, pI int64
	var fu, ba, fv, bb, fw, bc, fx, bd, fy, be, fz, bf, fA, pJ, pK, pL int64
	var pM, pN, pO, pP, pQ, pR, pS, pT, pU, pV, pW, pX, pY, pZ, p0, p1 int64
	var p2, fB, bg, fC, bh, fD, bi, fE, p3, p4, p5, p6, p7, p8, p9, qa int64
	var qb, qc, qd, qe, fF, bj, fG, bk, fH, bl, fI, bm, fJ, qf, qg, qh int64
	var qi, qj, qk, ql, qm, qn, qo, qp, qq, qr, qs, fK, bn, fL, qt, qu int64
	var qv, qw, qx, qy, qz, qA, qB, qC, fM, bo, fN, bp, fO, bq, fP, br int64
	var fQ, bs, fR, qD, qE, qF, qG, qH, qI, qJ, qK, qL, qM, qN, qO, qP int64
	var qQ, qR, qS, qT, qU, fS, bt, fT, bu, fU, bv, fV, qV, qW, qX, qY int64
	var qZ, q0, q1, q2, q3, q4, q5, q6, q7, q8, fW, j8, q9, ra, rb, rc int64
	var rd, re, rf, fX, bw, fY, j9, rg, rh, ri, rj, rk, rl, rm, rn, ro int64
	var fZ, bx, f0, by, f1, ka, rp, rq, rr, rs, rt, ru, rv, rw, rx, ry int64
	var rz, f2, bz, f3, bA, f4, rA, rB, rC, rD, rE, rF, rG, rH, rI, rJ int64
	var rK, rL, f5, bB, f6, rM, rN, rO, rP, rQ, rR, rS, rT, f7, bC, f8 int64
	var bD, f9, bE, ga, bF, gb, rU, rV, rW, rX, rY, rZ, r0, r1, r2, r3 int64
	var r4, r5, r6, r7, r8, r9, gc, sa, sb, sc, sd, se, sf, gd, sg, sh int64
	var si, sj, sk, sl, sm, sn, ge, bG, gf, bH, gg, so, sp, sq, sr, ss int64
	var st, su, sv, sw, sx, bI, gh, kb, sy, sz, sA, sB, sC, sD, sE, bJ int64
	var gi, bK, gj, bL, gk, kc, sF, sG, sH, sI, sJ, sK, sL, bM, gl, kd int64
	var sM, sN, sO, bN, gm, ke, sP, sQ, sR, sS, sT, gn, kf, sU, sV, sW int64
	var sX, sY, W, sZ, s0, bO, gp, bP, gq, dD, s1, s2, s3, s4, s5, s6 int64
	var s7, s8, gr, bQ, gs, kg, s9, ta, tb, tc, td, te, tf, gt, kh, tg int64
	var th, ti, tj, tk, tl, tm, gu, bR, gv, tn, to, tp, tq, tr, ts, tt int64
	var tu, gw, tv, tw, tx, ty, tz, tA, gx, bS, gy, bT, gz, tB, tC, tD int64
	var tE, tF, tG, tH, tI, tJ, tK int64
	var tL float64
	_ = lj
	ki = m.G0
	b = ki - 6064
	m.G0 = b
	gA = 1
	gB = int32(*(*uint16)(unsafe.Add(a, uint32(l1<<(uint(gA)%32))+uint32(_consts[676]))))
	c = *(*int32)(unsafe.Add(a, uint32(gB<<2)+uint32(_consts[677])))
	kj = int32(*(*uint16)(unsafe.Add(a, uint32(gB<<(uint(gA)%32))+uint32(_consts[678]))))
	switch kj + -1 {
	case 0:
		goto dw
	case 1:
		goto dx
	case 2:
		goto dy
	case 3:
		goto dz
	case 4:
		goto dA
	case 5:
		goto dB
	case 6:
		goto dC
	case 7:
		goto dD
	case 8:
		goto dE
	case 9:
		goto dF
	case 10:
		goto dG
	case 11:
		goto dH
	case 12:
		goto dI
	case 13:
		goto dJ
	case 14:
		goto dK
	case 15:
		goto dL
	case 16:
		goto dM
	case 17:
		goto dN
	case 18:
		goto dO
	case 19:
		goto dP
	case 20:
		goto dQ
	case 21:
		goto dR
	case 22:
		goto dS
	case 23:
		goto dT
	case 24:
		goto dU
	case 25:
		goto dV
	case 26:
		goto dW
	case 27:
		goto dX
	case 28:
		goto dY
	case 29:
		goto dZ
	case 30:
		goto d0
	case 31:
		goto d1
	case 32:
		goto d2
	case 33:
		goto d3
	case 34:
		goto d4
	case 35:
		goto d5
	case 36:
		goto d6
	case 37:
		goto d7
	case 38:
		goto d8
	case 39:
		goto d9
	default:
	}
	tL = *(*float64)(unsafe.Add(a, uint32(l2)))
	ma = *(*int32)(unsafe.Add(a, uint32(l1<<2)+uint32(_consts[680])))
	if 0 < l6 {
		goto ea
	}
	j4 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = j4
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = j4
eb:
	j5 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = j5
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = j5
ec:
	j6 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = j6
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = j6
ed:
	j7 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = j7
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = j7
ee:
	nZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = nZ
	n0 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n0
	n1 = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = n1
	n2 = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n2
	n3 = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = n3
	n4 = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n4
	n5 = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n5
	n6 = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n6
	n7 = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b))) = n7
	n8 = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n8
	m.T0[ma].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, l0, base.I64_extend_i32_u(l6)<<32|base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(tL)), b+64, b+48, b+32, b+16, b)
	a = m.M
	mb = m.ExcPending
	if mb != 0 {
		goto a
	}
b:
	m.G0 = b + 6064
	return
c:
	if l6 < 2 {
		gy = -2251799813685248
		goto C
	}
	bS = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	if 18444492273895866367 < uint64(bS) {
		goto ef
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[436]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[448]))) = bS
D:
	if l6 < 3 {
		gz = -2251799813685248
		goto E
	}
	bT = *(*int64)(unsafe.Add(a, uint32(l7)+16))
	if 18444492273895866367 < uint64(bT) {
		goto eg
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[447]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[450]))) = bT
d:
	tB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = tB
	tC = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = tC
	tD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = tD
	tE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = tE
	tF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[437])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = tF
	tG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = tG
	tH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[448])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = tH
	tI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[436])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = tI
	tJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[450])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = tJ
	tK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[447])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = tK
	m.T0[c].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, l0, b+240, b+224, b+208, b+192, b+176)
	a = m.M
	mK = m.ExcPending
	if mK != 0 {
		goto a
	}
	goto b
F:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434]))) = int64(uint64(gx)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[437]))) = base.F64_convert_i32_u(base.I32_wrap_i64(gx))
	goto c
e:
	tv = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = tv
	tw = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = tw
	tx = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = tx
	ty = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ty
	tz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[393])))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = tz
	tA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[392])))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = tA
	m.T0[c].(func(*base.Module, int32, int32, int32, int32))(m, l0, b+352, b+336, b+320)
	a = m.M
	mJ = m.ExcPending
	if mJ != 0 {
		goto a
	}
	goto b
G:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[392]))) = int64(uint64(gw)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[393]))) = base.F64_convert_i32_u(base.I32_wrap_i64(gw))
	goto e
f:
	if l6 < 2 {
		gv = -2251799813685248
		goto H
	}
	bR = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	if 18444492273895866367 < uint64(bR) {
		goto eh
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[396]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[397]))) = bR
I:
	tn = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = tn
	to = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = to
	tp = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = tp
	tq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = tq
	tr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[395])))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = tr
	ts = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[394])))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ts
	tt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[397])))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = tt
	tu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[396])))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = tu
	m.T0[c].(func(*base.Module, int32, int32, int32, int32, int32))(m, l0, b+416, b+400, b+384, b+368)
	a = m.M
	mI = m.ExcPending
	if mI != 0 {
		goto a
	}
	goto b
J:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[394]))) = int64(uint64(gu)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[395]))) = base.F64_convert_i32_u(base.I32_wrap_i64(gu))
	goto f
g:
	kh = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[404]))) = kh
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[401]))) = base.F64_convert_i32_u(g)
	tg = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = tg
	th = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = th
	ti = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ti
	tj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = tj
	tk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[405])))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = tk
	tl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[402])))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = tl
	tm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[401])))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = tm
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = kh
	m.T0[c].(func(*base.Module, int32, int32, int32, int32, int32))(m, l0, b+512, b+496, b+480, b+464)
	a = m.M
	mH = m.ExcPending
	if mH != 0 {
		goto a
	}
	goto b
K:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[402]))) = int64(uint64(gt)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[405]))) = base.F64_convert_i32_u(base.I32_wrap_i64(gt))
	goto g
h:
	if l6 < 2 {
		gs = -2251799813685248
		goto L
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	if 18444492273895866367 < uint64(bQ) {
		goto ei
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[362]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364]))) = bQ
M:
	kg = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363]))) = kg
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[374]))) = base.F64_convert_i32_u(i)
	s9 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = s9
	ta = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ta
	tb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[361])))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = tb
	tc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[411])))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = tc
	td = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364])))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = td
	te = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[362])))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = te
	tf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[374])))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = tf
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = kg
	m.T0[c].(func(*base.Module, int32, int32, int32, int32, int32))(m, l0, b+640, b+624, b+608, b+592)
	a = m.M
	mG = m.ExcPending
	if mG != 0 {
		goto a
	}
	goto b
N:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[411]))) = int64(uint64(gr)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[361]))) = base.F64_convert_i32_u(base.I32_wrap_i64(gr))
	goto h
O:
	jN = 4
	if jN < l6 {
		goto ej
	}
	eM = jN
ek:
	if l6 < eM {
		goto el
	}
	dy = l6
em:
	jO = 4
	if jO < dy {
		goto en
	}
	dz = jO
eo:
	if 16777217 <= dy {
		goto ep
	}
	dA = dz << 3
	jP = dA + 16
	if uint32(jP) < 8193 {
		goto eq
	}
	mA = Fn3696(m, jP, 72)
	a = m.M
	x = mA
P:
	jS = 0
	jT = *(*int32)(unsafe.Add(a, _consts[81]))
	dC = jT + x
	*(*int32)(unsafe.Add(a, uint32(dC)+12)) = jS
	*(*int32)(unsafe.Add(a, uint32(dC)+8)) = dz
	jU = x + 16
	*(*int32)(unsafe.Add(a, uint32(dC)+4)) = jU
	*(*int32)(unsafe.Add(a, uint32(dC))) = l6
	if dA == jS {
		goto er
	}
	base.MemoryFill(m, jT+jU, int32(0), dA)
er:
	if 1 <= l6 {
		goto es
	}
	gp = -2251799813685248
et:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[377]))) = int64(uint64(gp)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = base.F64_convert_i32_u(base.I32_wrap_i64(gp))
Q:
	if l6 < 2 {
		gq = -2251799813685248
		goto R
	}
	bP = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	if 18444492273895866367 < uint64(bP) {
		goto eu
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148]))) = bP
S:
	dD = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147]))) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = dD
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = base.F64_convert_i32_u(j)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[192]))) = base.F64_convert_i32_u(x)
	s1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = s1
	s2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = s2
	s3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = s3
	s4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[377])))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = s4
	s5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = s5
	s6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = s6
	s7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[229])))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = s7
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = dD
	s8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = s8
	m.T0[c].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, l0, b+736, b+720, b+704, b+688, b+672)
	a = m.M
	mF = m.ExcPending
	if mF != 0 {
		goto a
	}
	goto b
i:
	kf = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = kf
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = base.F64_convert_i32_u(k)
	sU = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = sU
	sV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = sV
	sW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232])))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = sW
	sX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[278])))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = sX
	sY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[234])))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = sY
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = kf
	m.T0[c].(func(*base.Module, int32, int32, int32, int32))(m, l0, b+816, b+800, b+784)
	a = m.M
	mz = m.ExcPending
	if mz != 0 {
		goto a
	}
	goto b
T:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[278]))) = int64(uint64(gn)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = base.F64_convert_i32_u(base.I32_wrap_i64(gn))
	goto i
U:
	if 0 < l6 {
		goto ev
	}
	gm = -2251799813685248
ew:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = int64(uint64(gm)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[280]))) = base.F64_convert_i32_u(base.I32_wrap_i64(gm))
V:
	ke = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[279]))) = ke
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[282]))) = base.F64_convert_i32_u(l)
	sP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = sP
	sQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = sQ
	sR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280])))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = sR
	sS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[235])))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = sS
	sT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[282])))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = sT
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ke
	m.T0[c].(func(*base.Module, int32, int32, int32, int32))(m, l0, b+880, b+864, b+848)
	a = m.M
	my = m.ExcPending
	if my != 0 {
		goto a
	}
	goto b
W:
	if 0 < l6 {
		goto ex
	}
	gl = -2251799813685248
ey:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[293]))) = int64(uint64(gl)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[297]))) = base.F64_convert_i32_u(base.I32_wrap_i64(gl))
X:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[300]))) = base.F64_convert_i32_u(o)
	kd = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[296]))) = kd
	sM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[297])))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = sM
	sN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[293])))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = sN
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = kd
	sO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[300])))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = sO
	m.T0[c].(func(*base.Module, int32, int32, int32))(m, l0, b+960, b+944)
	a = m.M
	mx = m.ExcPending
	if mx != 0 {
		goto a
	}
	goto b
Y:
	if 0 < l6 {
		goto ez
	}
	gi = -2251799813685248
eA:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[304]))) = int64(uint64(gi)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[310]))) = base.F64_convert_i32_u(base.I32_wrap_i64(gi))
Z:
	if l6 < 2 {
		gj = -2251799813685248
		goto aa
	}
	bK = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	if 18444492273895866367 < uint64(bK) {
		goto eB
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[309]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[313]))) = bK
ab:
	if l6 < 3 {
		gk = -2251799813685248
		goto ac
	}
	bL = *(*int64)(unsafe.Add(a, uint32(l7)+16))
	if 18444492273895866367 < uint64(bL) {
		goto eC
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[312]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[315]))) = bL
ad:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[317]))) = base.F64_convert_i32_u(p)
	kc = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[314]))) = kc
	sF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[310])))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = sF
	sG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[304])))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = sG
	sH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[313])))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = sH
	sI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[309])))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = sI
	sJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[315])))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = sJ
	sK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[312])))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = sK
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = kc
	sL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[317])))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = sL
	m.T0[c].(func(*base.Module, int32, int32, int32, int32, int32))(m, l0, b+1040, b+1024, b+1008, b+992)
	a = m.M
	mw = m.ExcPending
	if mw != 0 {
		goto a
	}
	goto b
ae:
	if 0 < l6 {
		goto eD
	}
	gh = -2251799813685248
eE:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = int64(uint64(gh)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[357]))) = base.F64_convert_i32_u(base.I32_wrap_i64(gh))
af:
	kb = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[358]))) = kb
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[319]))) = base.F64_convert_i32_u(q)
	sy = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = sy
	sz = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = sz
	sA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = sA
	sB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = sB
	sC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[357])))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = sC
	sD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[238])))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = sD
	sE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = sE
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = kb
	m.T0[c].(func(*base.Module, int32, int32, int32, int32, int32))(m, l0, b+1152, b+1136, b+1120, b+1104)
	a = m.M
	mv = m.ExcPending
	if mv != 0 {
		goto a
	}
	goto b
j:
	if l6 < 2 {
		gf = -2251799813685248
		goto ag
	}
	bG = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	if 18444492273895866367 < uint64(bG) {
		goto eF
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[325]))) = bG
ah:
	if l6 < 3 {
		gg = -2251799813685248
		goto ai
	}
	bH = *(*int64)(unsafe.Add(a, uint32(l7)+16))
	if 18444492273895866367 < uint64(bH) {
		goto eG
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[324]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330]))) = bH
aj:
	so = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = so
	sp = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = sp
	sq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = sq
	sr = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = sr
	ss = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[321])))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = ss
	st = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[318])))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = st
	su = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[325])))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = su
	sv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = sv
	sw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = sw
	sx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[324])))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = sx
	m.T0[c].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32))(m, l0, l3, b+1248, b+1232, b+1216, b+1200, b+1184)
	a = m.M
	mu = m.ExcPending
	if mu != 0 {
		goto a
	}
	goto b
ak:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[318]))) = int64(uint64(ge)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[321]))) = base.F64_convert_i32_u(base.I32_wrap_i64(ge))
	goto j
k:
	sg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = sg
	sh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = sh
	si = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = si
	sj = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = sj
	sk = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = sk
	sl = *(*int64)(unsafe.Add(a, uint32(l4)))
	sm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[333])))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = sm
	sn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = sn
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = sl
	m.T0[c].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, l0, b+1312, l3, b+1296, b+1280, b+1264)
	a = m.M
	mt = m.ExcPending
	if mt != 0 {
		goto a
	}
	goto b
al:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329]))) = int64(uint64(gd)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[333]))) = base.F64_convert_i32_u(base.I32_wrap_i64(gd))
	goto k
l:
	sa = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = sa
	sb = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = sb
	sc = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = sc
	sd = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = sd
	se = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[336])))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = se
	sf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[332])))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = sf
	m.T0[c].(func(*base.Module, int32, int32, int32, int32, int32))(m, l0, l3, b+1360, b+1344, b+1328)
	a = m.M
	ms = m.ExcPending
	if ms != 0 {
		goto a
	}
	goto b
am:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[332]))) = int64(uint64(gc)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[336]))) = base.F64_convert_i32_u(base.I32_wrap_i64(gc))
	goto l
m:
	if l6 < 2 {
		f8 = -2251799813685248
		goto an
	}
	bC = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	if 18444492273895866367 < uint64(bC) {
		goto eH
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[338]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[344]))) = bC
ao:
	if l6 < 3 {
		f9 = -2251799813685248
		goto ap
	}
	bD = *(*int64)(unsafe.Add(a, uint32(l7)+16))
	if 18444492273895866367 < uint64(bD) {
		goto eI
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[343]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349]))) = bD
aq:
	if l6 < 4 {
		ga = -2251799813685248
		goto ar
	}
	bE = *(*int64)(unsafe.Add(a, uint32(l7)+24))
	if 18444492273895866367 < uint64(bE) {
		goto eJ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[348]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[352]))) = bE
as:
	if l6 < 5 {
		gb = -2251799813685248
		goto at
	}
	bF = *(*int64)(unsafe.Add(a, uint32(l7)+32))
	if 18444492273895866367 < uint64(bF) {
		goto eK
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[354]))) = bF
au:
	rU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = rU
	rV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = rV
	rW = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = rW
	rX = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = rX
	rY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = rY
	rZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	r0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[335])))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = r0
	r1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = r1
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = rZ
	r2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = r2
	r3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[344])))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = r3
	r4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[343])))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = r4
	r5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = r5
	r6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[348])))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = r6
	r7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = r7
	r8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = r8
	r9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[354])))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = r9
	m.T0[c].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32))(m, l0, b+1488, l3, b+1472, b+1456, b+1440, b+1424, b+1408, b+1392, b+1376)
	a = m.M
	mr = m.ExcPending
	if mr != 0 {
		goto a
	}
	goto b
av:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[335]))) = int64(uint64(f7)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[339]))) = base.F64_convert_i32_u(base.I32_wrap_i64(f7))
	goto m
n:
	if l6 < 2 {
		f6 = -2251799813685248
		goto aw
	}
	bB = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	if 18444492273895866367 < uint64(bB) {
		goto eL
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[355]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[242]))) = bB
ax:
	rM = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = rM
	rN = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = rN
	rO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = rO
	rP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = rP
	rQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[356])))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = rQ
	rR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[353])))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = rR
	rS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[242])))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = rS
	rT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[355])))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = rT
	m.T0[c].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, l0, l3, b+1552, b+1536, b+1520, b+1504)
	a = m.M
	mq = m.ExcPending
	if mq != 0 {
		goto a
	}
	goto b
ay:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[353]))) = int64(uint64(f5)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[356]))) = base.F64_convert_i32_u(base.I32_wrap_i64(f5))
	goto n
o:
	if l6 < 2 {
		f3 = -2251799813685248
		goto az
	}
	bz = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	if 18444492273895866367 < uint64(bz) {
		goto eM
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[250]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[251]))) = bz
aA:
	if l6 < 3 {
		f4 = -2251799813685248
		goto aB
	}
	bA = *(*int64)(unsafe.Add(a, uint32(l7)+16))
	if 18444492273895866367 < uint64(bA) {
		goto eN
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[252]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[253]))) = bA
aC:
	rA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = rA
	rB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = rB
	rC = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = rC
	rD = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = rD
	rE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = rE
	rF = *(*int64)(unsafe.Add(a, uint32(l4)))
	rG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[241])))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = rG
	rH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249])))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = rH
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = rF
	rI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[250])))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = rI
	rJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[251])))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = rJ
	rK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[252])))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = rK
	rL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[253])))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = rL
	m.T0[c].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32))(m, l0, b+1648, l3, b+1632, b+1616, b+1600, b+1584, b+1568)
	a = m.M
	mp = m.ExcPending
	if mp != 0 {
		goto a
	}
	goto b
aD:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = int64(uint64(f2)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[249]))) = base.F64_convert_i32_u(base.I32_wrap_i64(f2))
	goto o
p:
	if l6 < 2 {
		f0 = -2251799813685248
		goto aE
	}
	bx = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	if 18444492273895866367 < uint64(bx) {
		goto eO
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[266]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269]))) = bx
aF:
	if l6 < 3 {
		f1 = -2251799813685248
		goto aG
	}
	by = *(*int64)(unsafe.Add(a, uint32(l7)+16))
	if 18444492273895866367 < uint64(by) {
		goto eP
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[265]))) = by
aH:
	ka = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[270]))) = ka
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[272]))) = base.F64_convert_i32_u(s)
	rp = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = rp
	rq = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = rq
	rr = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = rr
	rs = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = rs
	rt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[267])))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = rt
	ru = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = ru
	rv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269])))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = rv
	rw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[266])))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = rw
	rx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[265])))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = rx
	ry = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268])))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = ry
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = ka
	rz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[272])))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = rz
	m.T0[c].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32))(m, l0, l3, b+1808, b+1792, b+1776, b+1760, b+1744, b+1728)
	a = m.M
	mo = m.ExcPending
	if mo != 0 {
		goto a
	}
	goto b
aI:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = int64(uint64(fZ)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[267]))) = base.F64_convert_i32_u(base.I32_wrap_i64(fZ))
	goto p
q:
	if l6 < 2 {
		fY = -2251799813685248
		goto aJ
	}
	bw = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	if 18444492273895866367 < uint64(bw) {
		goto eQ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[194]))) = bw
aK:
	j9 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193]))) = j9
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[196]))) = base.F64_convert_i32_u(t)
	rg = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = rg
	rh = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = rh
	ri = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = ri
	rj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = rj
	rk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[276])))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = rk
	rl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[273])))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = rl
	rm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[194])))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = rm
	rn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275])))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = rn
	ro = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = ro
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = j9
	m.T0[c].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32))(m, l0, l3, b+1904, b+1888, b+1872, b+1856, b+1840)
	a = m.M
	mn = m.ExcPending
	if mn != 0 {
		goto a
	}
	goto b
aL:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[273]))) = int64(uint64(fX)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[276]))) = base.F64_convert_i32_u(base.I32_wrap_i64(fX))
	goto q
r:
	j8 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = j8
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[208]))) = base.F64_convert_i32_u(u)
	q9 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = q9
	ra = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = ra
	rb = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = rb
	rc = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = rc
	rd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[205])))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = rd
	re = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[199])))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = re
	rf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = rf
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = j8
	m.T0[c].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, l0, l3, b+1984, b+1968, b+1952, b+1936)
	a = m.M
	mm = m.ExcPending
	if mm != 0 {
		goto a
	}
	goto b
aM:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[199]))) = int64(uint64(fW)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = base.F64_convert_i32_u(base.I32_wrap_i64(fW))
	goto r
s:
	if l6 < 2 {
		fT = -2251799813685248
		goto aN
	}
	bt = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	if 18444492273895866367 < uint64(bt) {
		goto eR
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[210]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[216]))) = bt
aO:
	if l6 < 3 {
		fU = -2251799813685248
		goto aP
	}
	bu = *(*int64)(unsafe.Add(a, uint32(l7)+16))
	if 18444492273895866367 < uint64(bu) {
		goto eS
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[221]))) = bu
aQ:
	if l6 < 4 {
		fV = -2251799813685248
		goto aR
	}
	bv = *(*int64)(unsafe.Add(a, uint32(l7)+24))
	if 18444492273895866367 < uint64(bv) {
		goto eT
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[220]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[224]))) = bv
aS:
	qV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = qV
	qW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = qW
	qX = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = qX
	qY = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = qY
	qZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = qZ
	q0 = *(*int64)(unsafe.Add(a, uint32(l4)))
	q1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[207])))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = q1
	q2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[211])))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = q2
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = q0
	q3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[210])))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = q3
	q4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[216])))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = q4
	q5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = q5
	q6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[221])))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = q6
	q7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[220])))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = q7
	q8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[224])))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = q8
	m.T0[c].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32))(m, l0, b+2112, l3, b+2096, b+2080, b+2064, b+2048, b+2032, b+2016)
	a = m.M
	ml = m.ExcPending
	if ml != 0 {
		goto a
	}
	goto b
aT:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[207]))) = int64(uint64(fS)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[211]))) = base.F64_convert_i32_u(base.I32_wrap_i64(fS))
	goto s
t:
	if l6 < 2 {
		fN = -2251799813685248
		goto aU
	}
	bo = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	if 18444492273895866367 < uint64(bo) {
		goto eU
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[225]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = bo
aV:
	if l6 < 3 {
		fO = -2251799813685248
		goto aW
	}
	bp = *(*int64)(unsafe.Add(a, uint32(l7)+16))
	if 18444492273895866367 < uint64(bp) {
		goto eV
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[189]))) = bp
aX:
	if l6 < 4 {
		fP = -2251799813685248
		goto aY
	}
	bq = *(*int64)(unsafe.Add(a, uint32(l7)+24))
	if 18444492273895866367 < uint64(bq) {
		goto eW
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[190]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = bq
aZ:
	if l6 < 5 {
		fQ = -2251799813685248
		goto a0
	}
	br = *(*int64)(unsafe.Add(a, uint32(l7)+32))
	if 18444492273895866367 < uint64(br) {
		goto eX
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = br
a1:
	if l6 < 6 {
		fR = -2251799813685248
		goto a2
	}
	bs = *(*int64)(unsafe.Add(a, uint32(l7)+40))
	if 18444492273895866367 < uint64(bs) {
		goto eY
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = bs
a3:
	qD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = qD
	qE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = qE
	qF = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = qF
	qG = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = qG
	qH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = qH
	qI = *(*int64)(unsafe.Add(a, uint32(l4)))
	qJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[223])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = qJ
	qK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[226])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = qK
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = qI
	qL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[225])))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = qL
	qM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228])))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = qM
	qN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[227])))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = qN
	qO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[189])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = qO
	qP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[190])))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = qP
	qQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = qQ
	qR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = qR
	qS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = qS
	qT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = qT
	qU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = qU
	m.T0[c].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32))(m, l0, b+2256, l3, b+2240, b+2224, b+2208, b+2192, b+2176, b+2160, b+2144, b+2128)
	a = m.M
	mk = m.ExcPending
	if mk != 0 {
		goto a
	}
	goto b
a4:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[223]))) = int64(uint64(fM)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[226]))) = base.F64_convert_i32_u(base.I32_wrap_i64(fM))
	goto t
u:
	if l6 < 2 {
		fL = -2251799813685248
		goto a5
	}
	bn = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	if 18444492273895866367 < uint64(bn) {
		goto eZ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = bn
a6:
	qt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = qt
	qu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = qu
	qv = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = qv
	qw = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = qw
	qx = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = qx
	qy = *(*int64)(unsafe.Add(a, uint32(l4)))
	qz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = qz
	qA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = qA
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = qy
	qB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = qB
	qC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = qC
	m.T0[c].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32))(m, l0, b+2336, l3, b+2320, b+2304, b+2288, b+2272)
	a = m.M
	mj = m.ExcPending
	if mj != 0 {
		goto a
	}
	goto b
a7:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154]))) = int64(uint64(fK)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = base.F64_convert_i32_u(base.I32_wrap_i64(fK))
	goto u
v:
	if l6 < 2 {
		fG = -2251799813685248
		goto a8
	}
	bj = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	if 18444492273895866367 < uint64(bj) {
		goto e0
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = bj
a9:
	if l6 < 3 {
		fH = -2251799813685248
		goto ba
	}
	bk = *(*int64)(unsafe.Add(a, uint32(l7)+16))
	if 18444492273895866367 < uint64(bk) {
		goto e1
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = bk
bb:
	if l6 < 4 {
		fI = -2251799813685248
		goto bc
	}
	bl = *(*int64)(unsafe.Add(a, uint32(l7)+24))
	if 18444492273895866367 < uint64(bl) {
		goto e2
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = bl
bd:
	if l6 < 5 {
		fJ = -2251799813685248
		goto be
	}
	bm = *(*int64)(unsafe.Add(a, uint32(l7)+32))
	if 18444492273895866367 < uint64(bm) {
		goto e3
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181]))) = bm
bf:
	qf = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = qf
	qg = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = qg
	qh = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = qh
	qi = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = qi
	qj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = qj
	qk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = qk
	ql = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = ql
	qm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = qm
	qn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = qn
	qo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = qo
	qp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = qp
	qq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = qq
	qr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = qr
	qs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = qs
	m.T0[c].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32))(m, l0, l3, b+2448, b+2432, b+2416, b+2400, b+2384, b+2368, b+2352)
	a = m.M
	mi = m.ExcPending
	if mi != 0 {
		goto a
	}
	goto b
bg:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = int64(uint64(fF)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = base.F64_convert_i32_u(base.I32_wrap_i64(fF))
	goto v
w:
	if l6 < 2 {
		fC = -2251799813685248
		goto bh
	}
	bg = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	if 18444492273895866367 < uint64(bg) {
		goto e4
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[186]))) = bg
bi:
	if l6 < 3 {
		fD = -2251799813685248
		goto bj
	}
	bh = *(*int64)(unsafe.Add(a, uint32(l7)+16))
	if 18444492273895866367 < uint64(bh) {
		goto e5
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[185]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[188]))) = bh
bk:
	if l6 < 4 {
		fE = -2251799813685248
		goto bl
	}
	bi = *(*int64)(unsafe.Add(a, uint32(l7)+24))
	if 18444492273895866367 < uint64(bi) {
		goto e6
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[187]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[457]))) = bi
bm:
	p3 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = p3
	p4 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = p4
	p5 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = p5
	p6 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = p6
	p7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184])))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = p7
	p8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[180])))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = p8
	p9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[186])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = p9
	qa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183])))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = qa
	qb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[188])))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = qb
	qc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[185])))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = qc
	qd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[187])))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = qd
	qe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[457])))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = qe
	m.T0[c].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32))(m, l0, l3, b+2544, b+2528, b+2512, b+2496, b+2480, b+2464)
	a = m.M
	mh = m.ExcPending
	if mh != 0 {
		goto a
	}
	goto b
bn:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[180]))) = int64(uint64(fB)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[184]))) = base.F64_convert_i32_u(base.I32_wrap_i64(fB))
	goto w
x:
	if l6 < 2 {
		fv = -2251799813685248
		goto bo
	}
	ba = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	if 18444492273895866367 < uint64(ba) {
		goto e7
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[456]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = ba
bp:
	if l6 < 3 {
		fw = -2251799813685248
		goto bq
	}
	bb = *(*int64)(unsafe.Add(a, uint32(l7)+16))
	if 18444492273895866367 < uint64(bb) {
		goto e8
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = bb
br:
	if l6 < 4 {
		fx = -2251799813685248
		goto bs
	}
	bc = *(*int64)(unsafe.Add(a, uint32(l7)+24))
	if 18444492273895866367 < uint64(bc) {
		goto e9
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = bc
bt:
	if l6 < 5 {
		fy = -2251799813685248
		goto bu
	}
	bd = *(*int64)(unsafe.Add(a, uint32(l7)+32))
	if 18444492273895866367 < uint64(bd) {
		goto fa
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[463]))) = bd
bv:
	if l6 < 6 {
		fz = -2251799813685248
		goto bw
	}
	be = *(*int64)(unsafe.Add(a, uint32(l7)+40))
	if 18444492273895866367 < uint64(be) {
		goto fb
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[464]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[459]))) = be
bx:
	if l6 < 7 {
		fA = -2251799813685248
		goto by
	}
	bf = *(*int64)(unsafe.Add(a, uint32(l7)+48))
	if 18444492273895866367 < uint64(bf) {
		goto fc
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[460]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[462]))) = bf
bz:
	pJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = pJ
	pK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = pK
	pL = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = pL
	pM = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = pM
	pN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = pN
	pO = *(*int64)(unsafe.Add(a, uint32(l4)))
	pP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[458])))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = pP
	pQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[455])))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = pQ
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = pO
	pR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[456])))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = pR
	pS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = pS
	pT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = pT
	pU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = pU
	pV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = pV
	pW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = pW
	pX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = pX
	pY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[463])))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = pY
	pZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[464])))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = pZ
	p0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[459])))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = p0
	p1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[460])))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = p1
	p2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[462])))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = p2
	m.T0[c].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32))(m, l0, b+2704, l3, b+2688, b+2672, b+2656, b+2640, b+2624, b+2608, b+2592, b+2576, b+2560)
	a = m.M
	mg = m.ExcPending
	if mg != 0 {
		goto a
	}
	goto b
bA:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[458]))) = int64(uint64(fu)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[455]))) = base.F64_convert_i32_u(base.I32_wrap_i64(fu))
	goto x
y:
	if l6 < 2 {
		fh = -2251799813685248
		goto bB
	}
	aX = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	if 18444492273895866367 < uint64(aX) {
		goto fd
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[470]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[466]))) = aX
bC:
	if l6 < 3 {
		fi = -2251799813685248
		goto bD
	}
	aY = *(*int64)(unsafe.Add(a, uint32(l7)+16))
	if 18444492273895866367 < uint64(aY) {
		goto fe
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[465]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[468]))) = aY
bE:
	if l6 < 4 {
		fj = -2251799813685248
		goto bF
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(l7)+24))
	if 18444492273895866367 < uint64(aZ) {
		goto ff
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[467]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = aZ
bG:
	if l6 < 5 {
		fk = -2251799813685248
		goto bH
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(l7)+32))
	if 18444492273895866367 < uint64(a0) {
		goto fg
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = a0
bI:
	if l6 < 6 {
		fl = -2251799813685248
		goto bJ
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(l7)+40))
	if 18444492273895866367 < uint64(a1) {
		goto fh
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = a1
bK:
	if l6 < 7 {
		fm = -2251799813685248
		goto bL
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(l7)+48))
	if 18444492273895866367 < uint64(a2) {
		goto fi
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[493]))) = a2
bM:
	if l6 < 8 {
		fn = -2251799813685248
		goto bN
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(l7)+56))
	if 18444492273895866367 < uint64(a3) {
		goto fj
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[494]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[496]))) = a3
bO:
	if l6 < 9 {
		fo = -2251799813685248
		goto bP
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(l7)+64))
	if 18444492273895866367 < uint64(a4) {
		goto fk
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[495]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[497]))) = a4
bQ:
	if l6 < 10 {
		fp = -2251799813685248
		goto bR
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(l7)+72))
	if 18444492273895866367 < uint64(a5) {
		goto fl
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[498]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[499]))) = a5
bS:
	if l6 < 11 {
		fq = -2251799813685248
		goto bT
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(l7)+80))
	if 18444492273895866367 < uint64(a6) {
		goto fm
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[500]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[513]))) = a6
bU:
	if l6 < 12 {
		fr = -2251799813685248
		goto bV
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(l7)+88))
	if 18444492273895866367 < uint64(a7) {
		goto fn
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[514]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = a7
bW:
	if l6 < 13 {
		fs = -2251799813685248
		goto bX
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(l7)+96))
	if 18444492273895866367 < uint64(a8) {
		goto fo
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = a8
bY:
	if l6 < 14 {
		ft = -2251799813685248
		goto bZ
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(l7)+104))
	if 18444492273895866367 < uint64(a9) {
		goto fp
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = a9
b0:
	pd = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = pd
	pe = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = pe
	pf = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = pf
	pg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = pg
	ph = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[469])))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = ph
	pi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[461])))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = pi
	pj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[466])))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = pj
	pk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[470])))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = pk
	pl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[468])))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = pl
	pm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[465])))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = pm
	pn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[467])))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = pn
	po = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = po
	pp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = pp
	pq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = pq
	pr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = pr
	ps = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = ps
	pt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = pt
	pu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = pu
	pv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[494])))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = pv
	pw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[496])))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = pw
	px = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = px
	py = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[497])))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = py
	pz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[498])))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = pz
	pA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[499])))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = pA
	pB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[500])))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = pB
	pC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[513])))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = pC
	pD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[514])))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = pD
	pE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[506])))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = pE
	pF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[505])))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = pF
	pG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[508])))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = pG
	pH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[507])))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = pH
	pI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[510])))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = pI
	m.T0[c].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32))(m, l0, l3, b+2960, b+2944, b+2928, b+2912, b+2896, b+2880, b+2864, b+2848, b+2832, b+2816, b+2800, b+2784, b+2768, b+2752, b+2736, b+2720)
	a = m.M
	mf = m.ExcPending
	if mf != 0 {
		goto a
	}
	goto b
b1:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[461]))) = int64(uint64(fg)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[469]))) = base.F64_convert_i32_u(base.I32_wrap_i64(fg))
	goto y
z:
	if l6 < 2 {
		e2 = -2251799813685248
		goto b2
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	if 18444492273895866367 < uint64(aJ) {
		goto fq
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[511]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = aJ
b3:
	if l6 < 3 {
		e3 = -2251799813685248
		goto b4
	}
	aK = *(*int64)(unsafe.Add(a, uint32(l7)+16))
	if 18444492273895866367 < uint64(aK) {
		goto fr
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = aK
b5:
	if l6 < 4 {
		e4 = -2251799813685248
		goto b6
	}
	aL = *(*int64)(unsafe.Add(a, uint32(l7)+24))
	if 18444492273895866367 < uint64(aL) {
		goto fs
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = aL
b7:
	if l6 < 5 {
		e5 = -2251799813685248
		goto b8
	}
	aM = *(*int64)(unsafe.Add(a, uint32(l7)+32))
	if 18444492273895866367 < uint64(aM) {
		goto ft
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = aM
b9:
	if l6 < 6 {
		e6 = -2251799813685248
		goto ca
	}
	aN = *(*int64)(unsafe.Add(a, uint32(l7)+40))
	if 18444492273895866367 < uint64(aN) {
		goto fu
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = aN
cb:
	if l6 < 7 {
		e7 = -2251799813685248
		goto cc
	}
	aO = *(*int64)(unsafe.Add(a, uint32(l7)+48))
	if 18444492273895866367 < uint64(aO) {
		goto fv
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = aO
cd:
	if l6 < 8 {
		e8 = -2251799813685248
		goto ce
	}
	aP = *(*int64)(unsafe.Add(a, uint32(l7)+56))
	if 18444492273895866367 < uint64(aP) {
		goto fw
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = aP
cf:
	if l6 < 9 {
		e9 = -2251799813685248
		goto cg
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(l7)+64))
	if 18444492273895866367 < uint64(aQ) {
		goto fx
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = aQ
ch:
	if l6 < 10 {
		fa = -2251799813685248
		goto ci
	}
	aR = *(*int64)(unsafe.Add(a, uint32(l7)+72))
	if 18444492273895866367 < uint64(aR) {
		goto fy
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = aR
cj:
	if l6 < 11 {
		fb = -2251799813685248
		goto ck
	}
	aS = *(*int64)(unsafe.Add(a, uint32(l7)+80))
	if 18444492273895866367 < uint64(aS) {
		goto fz
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = aS
cl:
	if l6 < 12 {
		fc = -2251799813685248
		goto cm
	}
	aT = *(*int64)(unsafe.Add(a, uint32(l7)+88))
	if 18444492273895866367 < uint64(aT) {
		goto fA
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = aT
cn:
	if l6 < 13 {
		fd = -2251799813685248
		goto co
	}
	aU = *(*int64)(unsafe.Add(a, uint32(l7)+96))
	if 18444492273895866367 < uint64(aU) {
		goto fB
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = aU
cp:
	if l6 < 14 {
		fe = -2251799813685248
		goto cq
	}
	aV = *(*int64)(unsafe.Add(a, uint32(l7)+104))
	if 18444492273895866367 < uint64(aV) {
		goto fC
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = aV
cr:
	if l6 < 15 {
		ff = -2251799813685248
		goto cs
	}
	aW = *(*int64)(unsafe.Add(a, uint32(l7)+112))
	if 18444492273895866367 < uint64(aW) {
		goto fD
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = aW
ct:
	oF = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = oF
	oG = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = oG
	oH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = oH
	oI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = oI
	oJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[512])))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = oJ
	oK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[509])))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = oK
	oL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = oL
	oM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[511])))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = oM
	oN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = oN
	oO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = oO
	oP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = oP
	oQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = oQ
	oR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = oR
	oS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = oS
	oT = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = oT
	oU = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = oU
	oV = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = oV
	oW = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = oW
	oX = *(*int64)(unsafe.Add(a, uint32(b)+4056))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = oX
	oY = *(*int64)(unsafe.Add(a, uint32(b)+4048))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = oY
	oZ = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = oZ
	o0 = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = o0
	o1 = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = o1
	o2 = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = o2
	o3 = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = o3
	o4 = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = o4
	o5 = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = o5
	o6 = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = o6
	o7 = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = o7
	o8 = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = o8
	o9 = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = o9
	pa = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = pa
	pb = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = pb
	pc = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = pc
	m.T0[c].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32))(m, l0, l3, b+3232, b+3216, b+3200, b+3184, b+3168, b+3152, b+3136, b+3120, b+3104, b+3088, b+3072, b+3056, b+3040, b+3024, b+3008, b+2992, b+2976)
	a = m.M
	me = m.ExcPending
	if me != 0 {
		goto a
	}
	goto b
cu:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = int64(uint64(e1)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[512]))) = base.F64_convert_i32_u(base.I32_wrap_i64(e1))
	goto z
A:
	if l6 < 2 {
		eT = -2251799813685248
		goto cv
	}
	aB = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	if 18444492273895866367 < uint64(aB) {
		goto fE
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = aB
cw:
	if l6 < 3 {
		eU = -2251799813685248
		goto cx
	}
	aC = *(*int64)(unsafe.Add(a, uint32(l7)+16))
	if 18444492273895866367 < uint64(aC) {
		goto fF
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = aC
cy:
	if l6 < 4 {
		eV = -2251799813685248
		goto cz
	}
	aD = *(*int64)(unsafe.Add(a, uint32(l7)+24))
	if 18444492273895866367 < uint64(aD) {
		goto fG
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = aD
cA:
	if l6 < 5 {
		eW = -2251799813685248
		goto cB
	}
	aE = *(*int64)(unsafe.Add(a, uint32(l7)+32))
	if 18444492273895866367 < uint64(aE) {
		goto fH
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = aE
cC:
	if l6 < 6 {
		eX = -2251799813685248
		goto cD
	}
	aF = *(*int64)(unsafe.Add(a, uint32(l7)+40))
	if 18444492273895866367 < uint64(aF) {
		goto fI
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = aF
cE:
	if l6 < 7 {
		eY = -2251799813685248
		goto cF
	}
	aG = *(*int64)(unsafe.Add(a, uint32(l7)+48))
	if 18444492273895866367 < uint64(aG) {
		goto fJ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = aG
cG:
	if l6 < 8 {
		eZ = -2251799813685248
		goto cH
	}
	aH = *(*int64)(unsafe.Add(a, uint32(l7)+56))
	if 18444492273895866367 < uint64(aH) {
		goto fK
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = aH
cI:
	if l6 < 9 {
		e0 = -2251799813685248
		goto cJ
	}
	aI = *(*int64)(unsafe.Add(a, uint32(l7)+64))
	if 18444492273895866367 < uint64(aI) {
		goto fL
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = aI
cK:
	oj = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = oj
	ok = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = ok
	ol = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = ol
	om = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = om
	on = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = on
	oo = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = oo
	op = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = op
	oq = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = oq
	or = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = or
	os = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = os
	ot = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = ot
	ou = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = ou
	ov = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = ov
	ow = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = ow
	ox = *(*int64)(unsafe.Add(a, uint32(b)+3848))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = ox
	oy = *(*int64)(unsafe.Add(a, uint32(b)+3840))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = oy
	oz = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = oz
	oA = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = oA
	oB = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = oB
	oC = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = oC
	oD = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = oD
	oE = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = oE
	m.T0[c].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32))(m, l0, l3, b+3408, b+3392, b+3376, b+3360, b+3344, b+3328, b+3312, b+3296, b+3280, b+3264, b+3248)
	a = m.M
	md = m.ExcPending
	if md != 0 {
		goto a
	}
	goto b
cL:
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = int64(uint64(eS)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3920)) = base.F64_convert_i32_u(base.I32_wrap_i64(eS))
	goto A
B:
	if l6 < 2 {
		eR = -2251799813685248
		goto cM
	}
	aA = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	if 18444492273895866367 < uint64(aA) {
		goto fM
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = aA
cN:
	n9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = n9
	oa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = oa
	ob = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = ob
	oc = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = oc
	od = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = od
	oe = *(*int64)(unsafe.Add(a, uint32(l4)))
	of = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = of
	og = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = og
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = oe
	oh = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = oh
	oi = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = oi
	m.T0[c].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, l0, b+3568, b+3552, b+3536, b+3520, b+3504)
	a = m.M
	mc = m.ExcPending
	if mc != 0 {
		goto a
	}
	goto b
cO:
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = int64(uint64(eQ)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3744)) = base.F64_convert_i32_u(base.I32_wrap_i64(eQ))
	goto B
d9:
	jk = 4
	if jk < l6 {
		goto fN
	}
	eI = jk
fO:
	if l6 < eI {
		goto fP
	}
	dt = l6
fQ:
	jl = 4
	if jl < dt {
		goto fR
	}
	du = jl
fS:
	if 16777217 <= dt {
		goto fT
	}
	dv = du << 3
	jm = dv + 16
	if uint32(jm) < 8193 {
		goto fU
	}
	lW = Fn3696(m, jm, 72)
	a = m.M
	w = lW
cP:
	jp = 0
	jq = *(*int32)(unsafe.Add(a, _consts[81]))
	dx = jq + w
	*(*int32)(unsafe.Add(a, uint32(dx)+12)) = jp
	*(*int32)(unsafe.Add(a, uint32(dx)+8)) = du
	jr = w + 16
	*(*int32)(unsafe.Add(a, uint32(dx)+4)) = jr
	*(*int32)(unsafe.Add(a, uint32(dx))) = l6
	if dv == jp {
		goto fV
	}
	base.MemoryFill(m, jq+jr, int32(0), dv)
fV:
	if l6 < 1 {
		goto fW
	}
	eK = 0
	eL = l7
fX:
	R = *(*int64)(unsafe.Add(a, uint32(eL)))
	if 18444492273895866367 < uint64(R) {
		goto fY
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = R
cQ:
	nU = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = nU
	nV = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = nV
	Fn3771(m, w, eK, b+3616)
	a = m.M
	jt = eK + 1
	if l6 != jt {
		eK = jt
		eL = eL + 8
		goto fX
	}
fW:
	j3 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = j3
	*(*float64)(unsafe.Add(a, uint32(b)+3696)) = base.F64_convert_i32_u(w)
	nW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = nW
	nX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = nX
	nY = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = nY
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = j3
	m.T0[c].(func(*base.Module, int32, int32, int32))(m, l0, b+3600, b+3584)
	a = m.M
	l9 = m.ExcPending
	if l9 != 0 {
		goto a
	}
	goto b
d8:
	if 1 <= l6 {
		goto fZ
	}
	eQ = -2251799813685248
	goto cO
d7:
	dn = 0
	if dn < l6 {
		goto f0
	}
	eF = 4
f1:
	if dn < eF {
		goto f2
	}
	do = dn
f3:
	i9 = 4
	if i9 < do {
		goto f4
	}
	dp = i9
f5:
	if 16777217 <= do {
		goto f6
	}
	dq = dp << 3
	ja = dq + 16
	if uint32(ja) < 8193 {
		goto f7
	}
	lQ = Fn3696(m, ja, 72)
	a = m.M
	v = lQ
cR:
	jd = 0
	je = *(*int32)(unsafe.Add(a, _consts[81]))
	ds = je + v
	*(*int32)(unsafe.Add(a, uint32(ds)+12)) = jd
	*(*int32)(unsafe.Add(a, uint32(ds)+8)) = dp
	jf = v + 16
	*(*int32)(unsafe.Add(a, uint32(ds)+4)) = jf
	*(*int32)(unsafe.Add(a, uint32(ds))) = dn
	if dq == jd {
		goto f8
	}
	base.MemoryFill(m, je+jf, int32(0), dq)
f8:
	if l6 < 1 {
		goto f9
	}
	jg = l6
	eH = l7
ga:
	Q = *(*int64)(unsafe.Add(a, uint32(eH)))
	if 18444492273895866367 < uint64(Q) {
		goto gb
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = Q
cS:
	nL = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = nL
	nM = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = nM
	Fn3779(m, b+6032, v, b+3488)
	a = m.M
	ji = jg + -1
	if ji != 0 {
		jg = ji
		eH = eH + 8
		goto ga
	}
f9:
	j2 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = j2
	*(*float64)(unsafe.Add(a, uint32(b)+3760)) = base.F64_convert_i32_u(v)
	nN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = nN
	nO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = nO
	nP = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = nP
	nQ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = nQ
	nR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = nR
	nS = *(*int64)(unsafe.Add(a, uint32(l4)))
	nT = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = nT
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = j2
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = nS
	m.T0[c].(func(*base.Module, int32, int32, int32, int32, int32))(m, l0, b+3472, b+3456, b+3440, b+3424)
	a = m.M
	lV = m.ExcPending
	if lV != 0 {
		goto a
	}
	goto b
d6:
	if 1 <= l6 {
		goto gc
	}
	eS = -2251799813685248
	goto cL
d5:
	if 1 <= l6 {
		goto gd
	}
	e1 = -2251799813685248
	goto cu
d4:
	if 1 <= l6 {
		goto ge
	}
	fg = -2251799813685248
	goto b1
d3:
	if 1 <= l6 {
		goto gf
	}
	fu = -2251799813685248
	goto bA
d2:
	if 1 <= l6 {
		goto gg
	}
	fB = -2251799813685248
	goto bn
d1:
	if 1 <= l6 {
		goto gh
	}
	fF = -2251799813685248
	goto bg
d0:
	if 1 <= l6 {
		goto gi
	}
	fK = -2251799813685248
	goto a7
dZ:
	if 1 <= l6 {
		goto gj
	}
	fM = -2251799813685248
	goto a4
dY:
	if 1 <= l6 {
		goto gk
	}
	fS = -2251799813685248
	goto aT
dX:
	iZ = 4
	if iZ < l6 {
		goto gl
	}
	eB = iZ
gm:
	if l6 < eB {
		goto gn
	}
	di = l6
gp:
	i0 = 4
	if i0 < di {
		goto gq
	}
	dj = i0
gr:
	if 16777217 <= di {
		goto gs
	}
	dk = dj << 3
	i1 = dk + 16
	if uint32(i1) < 8193 {
		goto gt
	}
	lL = Fn3696(m, i1, 72)
	a = m.M
	u = lL
cT:
	i4 = 0
	i5 = *(*int32)(unsafe.Add(a, _consts[81]))
	dm = i5 + u
	*(*int32)(unsafe.Add(a, uint32(dm)+12)) = i4
	*(*int32)(unsafe.Add(a, uint32(dm)+8)) = dj
	i6 = u + 16
	*(*int32)(unsafe.Add(a, uint32(dm)+4)) = i6
	*(*int32)(unsafe.Add(a, uint32(dm))) = l6
	if dk == i4 {
		goto gu
	}
	base.MemoryFill(m, i5+i6, int32(0), dk)
gu:
	if 1 <= l6 {
		goto gv
	}
	fW = -2251799813685248
	goto aM
dW:
	iQ = 4
	if iQ < l6 {
		goto gw
	}
	ex = iQ
gx:
	if l6 < ex {
		goto gy
	}
	dd = l6
gz:
	iR = 4
	if iR < dd {
		goto gA
	}
	de = iR
gB:
	if 16777217 <= dd {
		goto gC
	}
	df = de << 3
	iS = df + 16
	if uint32(iS) < 8193 {
		goto gD
	}
	lG = Fn3696(m, iS, 72)
	a = m.M
	t = lG
cU:
	iV = 0
	iW = *(*int32)(unsafe.Add(a, _consts[81]))
	dh = iW + t
	*(*int32)(unsafe.Add(a, uint32(dh)+12)) = iV
	*(*int32)(unsafe.Add(a, uint32(dh)+8)) = de
	iX = t + 16
	*(*int32)(unsafe.Add(a, uint32(dh)+4)) = iX
	*(*int32)(unsafe.Add(a, uint32(dh))) = l6
	if df == iV {
		goto gE
	}
	base.MemoryFill(m, iW+iX, int32(0), df)
gE:
	if 1 <= l6 {
		goto gF
	}
	fX = -2251799813685248
	goto aL
dV:
	iH = 4
	if iH < l6 {
		goto gG
	}
	et = iH
gH:
	if l6 < et {
		goto gI
	}
	c8 = l6
gJ:
	iI = 4
	if iI < c8 {
		goto gK
	}
	c9 = iI
gL:
	if 16777217 <= c8 {
		goto gM
	}
	da = c9 << 3
	iJ = da + 16
	if uint32(iJ) < 8193 {
		goto gN
	}
	lB = Fn3696(m, iJ, 72)
	a = m.M
	s = lB
cV:
	iM = 0
	iN = *(*int32)(unsafe.Add(a, _consts[81]))
	dc = iN + s
	*(*int32)(unsafe.Add(a, uint32(dc)+12)) = iM
	*(*int32)(unsafe.Add(a, uint32(dc)+8)) = c9
	iO = s + 16
	*(*int32)(unsafe.Add(a, uint32(dc)+4)) = iO
	*(*int32)(unsafe.Add(a, uint32(dc))) = l6
	if da == iM {
		goto gO
	}
	base.MemoryFill(m, iN+iO, int32(0), da)
gO:
	if 1 <= l6 {
		goto gP
	}
	fZ = -2251799813685248
	goto aI
dU:
	iy = 4
	if iy < l6 {
		goto gQ
	}
	ep = iy
gR:
	if l6 < ep {
		goto gS
	}
	c3 = l6
gT:
	iz = 4
	if iz < c3 {
		goto gU
	}
	c4 = iz
gV:
	if 16777217 <= c3 {
		goto gW
	}
	c5 = c4 << 3
	iA = c5 + 16
	if uint32(iA) < 8193 {
		goto gX
	}
	lv = Fn3696(m, iA, 72)
	a = m.M
	r = lv
cW:
	iD = 0
	iE = *(*int32)(unsafe.Add(a, _consts[81]))
	c7 = iE + r
	*(*int32)(unsafe.Add(a, uint32(c7)+12)) = iD
	*(*int32)(unsafe.Add(a, uint32(c7)+8)) = c4
	iF = r + 16
	*(*int32)(unsafe.Add(a, uint32(c7)+4)) = iF
	*(*int32)(unsafe.Add(a, uint32(c7))) = l6
	if c5 == iD {
		goto gY
	}
	base.MemoryFill(m, iE+iF, int32(0), c5)
gY:
	if l6 < 1 {
		goto gZ
	}
	er = 0
	es = l7
g0:
	L = *(*int64)(unsafe.Add(a, uint32(es)))
	if 18444492273895866367 < uint64(L) {
		goto g1
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[254]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[255]))) = L
cX:
	ny = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[254])))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = ny
	nz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[255])))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = nz
	Fn3771(m, r, er, b+1712)
	a = m.M
	iG = er + 1
	if l6 != iG {
		er = iG
		es = es + 8
		goto g0
	}
gZ:
	j1 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[256]))) = j1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[260]))) = base.F64_convert_i32_u(r)
	nA = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = nA
	nB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = nB
	nC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = nC
	nD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = nD
	nE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = nE
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = j1
	m.T0[c].(func(*base.Module, int32, int32, int32, int32, int32))(m, l0, l3, b+1696, b+1680, b+1664)
	a = m.M
	lA = m.ExcPending
	if lA != 0 {
		goto a
	}
	goto b
dT:
	if 1 <= l6 {
		goto g2
	}
	f2 = -2251799813685248
	goto aD
dS:
	if 1 <= l6 {
		goto g3
	}
	f5 = -2251799813685248
	goto ay
dR:
	if 1 <= l6 {
		goto g4
	}
	f7 = -2251799813685248
	goto av
dQ:
	if 1 <= l6 {
		goto g5
	}
	gc = -2251799813685248
	goto am
dP:
	if 1 <= l6 {
		goto g6
	}
	gd = -2251799813685248
	goto al
dO:
	if 1 <= l6 {
		goto g7
	}
	ge = -2251799813685248
	goto ak
dN:
	el = 0
	if 1 < l6 {
		goto g8
	}
	em = 4
g9:
	if el < em {
		goto ha
	}
	cY = el
hb:
	ip = 4
	if ip < cY {
		goto hc
	}
	cZ = ip
hd:
	if 16777217 <= cY {
		goto he
	}
	c0 = cZ << 3
	iq = c0 + 16
	if uint32(iq) < 8193 {
		goto hf
	}
	lq = Fn3696(m, iq, 72)
	a = m.M
	q = lq
cY:
	it = 0
	iu = *(*int32)(unsafe.Add(a, _consts[81]))
	c2 = iu + q
	*(*int32)(unsafe.Add(a, uint32(c2)+12)) = it
	*(*int32)(unsafe.Add(a, uint32(c2)+8)) = cZ
	iv = q + 16
	*(*int32)(unsafe.Add(a, uint32(c2)+4)) = iv
	*(*int32)(unsafe.Add(a, uint32(c2))) = el
	if c0 == it {
		goto hg
	}
	base.MemoryFill(m, iu+iv, int32(0), c0)
hg:
	if l6 < 2 {
		goto ae
	}
	eo = l7 + 8
	iw = l6 + -1
hh:
	K = *(*int64)(unsafe.Add(a, uint32(eo)))
	if 18444492273895866367 < uint64(K) {
		goto hi
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[316]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = K
cZ:
	nw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[237])))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = nw
	nx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[316])))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = nx
	Fn3779(m, b+6032, q, b+1168)
	a = m.M
	ix = iw + -1
	if ix != 0 {
		eo = eo + 8
		iw = ix
		goto hh
	}
	goto ae
dM:
	ns = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ns
	nt = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = nt
	nu = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = nu
	nv = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = nv
	m.T0[c].(func(*base.Module, int32, int32, int32, int32))(m, l0, l3, b+1088, b+1072)
	a = m.M
	lp = m.ExcPending
	if lp != 0 {
		goto a
	}
	goto b
dL:
	eh = 0
	cS = 4
	ie = l6 + -3
	lj = base.B2i32(l6 < cS)
	if l6 < cS {
		goto hj
	}
	ei = ie
hk:
	if eh < ei {
		goto hl
	}
	cT = eh
hm:
	ig = 4
	if ig < cT {
		goto hn
	}
	cU = ig
ho:
	if 16777217 <= cT {
		goto hp
	}
	cV = cU << 3
	ih = cV + 16
	if uint32(ih) < 8193 {
		goto hq
	}
	lk = Fn3696(m, ih, 72)
	a = m.M
	p = lk
c0:
	ik = 0
	il = *(*int32)(unsafe.Add(a, _consts[81]))
	cX = il + p
	*(*int32)(unsafe.Add(a, uint32(cX)+12)) = ik
	*(*int32)(unsafe.Add(a, uint32(cX)+8)) = cU
	im = p + 16
	*(*int32)(unsafe.Add(a, uint32(cX)+4)) = im
	*(*int32)(unsafe.Add(a, uint32(cX))) = eh
	if cV == ik {
		goto hr
	}
	base.MemoryFill(m, il+im, int32(0), cV)
hr:
	if l6 < cS {
		goto Y
	}
	ek = l7 + 24
	in = ie
hs:
	J = *(*int64)(unsafe.Add(a, uint32(ek)))
	if 18444492273895866367 < uint64(J) {
		goto ht
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[299]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[305]))) = J
c1:
	nq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[305])))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = nq
	nr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = nr
	Fn3779(m, b+6032, p, b+1056)
	a = m.M
	io = in + -1
	if io != 0 {
		ek = ek + 8
		in = io
		goto hs
	}
	goto Y
dK:
	ed = 0
	if 1 < l6 {
		goto hu
	}
	ee = 4
hv:
	if ed < ee {
		goto hw
	}
	cN = ed
hx:
	h5 = 4
	if h5 < cN {
		goto hy
	}
	cO = h5
hz:
	if 16777217 <= cN {
		goto hA
	}
	cP = cO << 3
	h6 = cP + 16
	if uint32(h6) < 8193 {
		goto hB
	}
	le = Fn3696(m, h6, 72)
	a = m.M
	o = le
c2:
	h9 = 0
	ia = *(*int32)(unsafe.Add(a, _consts[81]))
	cR = ia + o
	*(*int32)(unsafe.Add(a, uint32(cR)+12)) = h9
	*(*int32)(unsafe.Add(a, uint32(cR)+8)) = cO
	ib = o + 16
	*(*int32)(unsafe.Add(a, uint32(cR)+4)) = ib
	*(*int32)(unsafe.Add(a, uint32(cR))) = ed
	if cP == h9 {
		goto hC
	}
	base.MemoryFill(m, ia+ib, int32(0), cP)
hC:
	if l6 < 2 {
		goto W
	}
	eg = l7 + 8
	ic = l6 + -1
hD:
	I = *(*int64)(unsafe.Add(a, uint32(eg)))
	if 18444492273895866367 < uint64(I) {
		goto hE
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[290]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[294]))) = I
c3:
	no = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[294])))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = no
	np = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[290])))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = np
	Fn3779(m, b+6032, o, b+976)
	a = m.M
	id = ic + -1
	if id != 0 {
		eg = eg + 8
		ic = id
		goto hD
	}
	goto W
dJ:
	cH = 0
	if cH < l6 {
		goto hF
	}
	ea = 4
hG:
	if cH < ea {
		goto hH
	}
	cI = cH
hI:
	hW = 4
	if hW < cI {
		goto hJ
	}
	cJ = hW
hK:
	if 16777217 <= cI {
		goto hL
	}
	cK = cJ << 3
	hX = cK + 16
	if uint32(hX) < 8193 {
		goto hM
	}
	k8 = Fn3696(m, hX, 72)
	a = m.M
	n = k8
c4:
	h0 = 0
	h1 = *(*int32)(unsafe.Add(a, _consts[81]))
	cM = h1 + n
	*(*int32)(unsafe.Add(a, uint32(cM)+12)) = h0
	*(*int32)(unsafe.Add(a, uint32(cM)+8)) = cJ
	h2 = n + 16
	*(*int32)(unsafe.Add(a, uint32(cM)+4)) = h2
	*(*int32)(unsafe.Add(a, uint32(cM))) = cH
	if cK == h0 {
		goto hN
	}
	base.MemoryFill(m, h1+h2, int32(0), cK)
hN:
	if l6 < 1 {
		goto hO
	}
	h3 = l6
	ec = l7
hP:
	H = *(*int64)(unsafe.Add(a, uint32(ec)))
	if 18444492273895866367 < uint64(H) {
		goto hQ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286]))) = H
c5:
	nl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286])))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = nl
	nm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281])))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = nm
	Fn3779(m, b+6032, n, b+928)
	a = m.M
	h4 = h3 + -1
	if h4 != 0 {
		h3 = h4
		ec = ec + 8
		goto hP
	}
hO:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[291]))) = base.F64_convert_i32_u(n)
	j0 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[285]))) = j0
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = j0
	nn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = nn
	m.T0[c].(func(*base.Module, int32, int32))(m, l0, b+912)
	a = m.M
	ld = m.ExcPending
	if ld != 0 {
		goto a
	}
	goto b
dI:
	d6 = 0
	if 1 < l6 {
		goto hR
	}
	d7 = 4
hS:
	if d6 < d7 {
		goto hT
	}
	cC = d6
hU:
	hN = 4
	if hN < cC {
		goto hV
	}
	cD = hN
hW:
	if 16777217 <= cC {
		goto hX
	}
	cE = cD << 3
	hO = cE + 16
	if uint32(hO) < 8193 {
		goto hY
	}
	k3 = Fn3696(m, hO, 72)
	a = m.M
	l = k3
c6:
	hR = 0
	hS = *(*int32)(unsafe.Add(a, _consts[81]))
	cG = hS + l
	*(*int32)(unsafe.Add(a, uint32(cG)+12)) = hR
	*(*int32)(unsafe.Add(a, uint32(cG)+8)) = cD
	hT = l + 16
	*(*int32)(unsafe.Add(a, uint32(cG)+4)) = hT
	*(*int32)(unsafe.Add(a, uint32(cG))) = d6
	if cE == hR {
		goto hZ
	}
	base.MemoryFill(m, hS+hT, int32(0), cE)
hZ:
	if l6 < 2 {
		goto U
	}
	hU = l6 + -1
	d9 = l7 + 8
h0:
	G = *(*int64)(unsafe.Add(a, uint32(d9)))
	if 18444492273895866367 < uint64(G) {
		goto h1
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = G
c7:
	nj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[236])))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = nj
	nk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[233])))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = nk
	Fn3779(m, b+6032, l, b+896)
	a = m.M
	hV = hU + -1
	if hV != 0 {
		hU = hV
		d9 = d9 + 8
		goto h0
	}
	goto U
dH:
	hE = 4
	if hE < l6 {
		goto h2
	}
	d2 = hE
h3:
	if l6 < d2 {
		goto h4
	}
	cx = l6
h5:
	hF = 4
	if hF < cx {
		goto h6
	}
	cy = hF
h7:
	if 16777217 <= cx {
		goto h8
	}
	cz = cy << 3
	hG = cz + 16
	if uint32(hG) < 8193 {
		goto h9
	}
	kY = Fn3696(m, hG, 72)
	a = m.M
	k = kY
c8:
	hJ = 0
	hK = *(*int32)(unsafe.Add(a, _consts[81]))
	cB = hK + k
	*(*int32)(unsafe.Add(a, uint32(cB)+12)) = hJ
	*(*int32)(unsafe.Add(a, uint32(cB)+8)) = cy
	hL = k + 16
	*(*int32)(unsafe.Add(a, uint32(cB)+4)) = hL
	*(*int32)(unsafe.Add(a, uint32(cB))) = l6
	if cz == hJ {
		goto ia
	}
	base.MemoryFill(m, hK+hL, int32(0), cz)
ia:
	if 1 <= l6 {
		goto ib
	}
	gn = -2251799813685248
	goto T
dG:
	dY = 0
	hu = l6 + -2
	if 2 < l6 {
		goto ic
	}
	dZ = 4
id:
	if dY < dZ {
		goto ie
	}
	cs = dY
ig:
	hv = 4
	if hv < cs {
		goto ih
	}
	ct = hv
ii:
	if 16777217 <= cs {
		goto ij
	}
	cu = ct << 3
	hw = cu + 16
	if uint32(hw) < 8193 {
		goto ik
	}
	kT = Fn3696(m, hw, 72)
	a = m.M
	j = kT
c9:
	hz = 0
	hA = *(*int32)(unsafe.Add(a, _consts[81]))
	cw = hA + j
	*(*int32)(unsafe.Add(a, uint32(cw)+12)) = hz
	*(*int32)(unsafe.Add(a, uint32(cw)+8)) = ct
	hB = j + 16
	*(*int32)(unsafe.Add(a, uint32(cw)+4)) = hB
	*(*int32)(unsafe.Add(a, uint32(cw))) = dY
	if cu == hz {
		goto il
	}
	base.MemoryFill(m, hA+hB, int32(0), cu)
il:
	if l6 < 3 {
		goto O
	}
	hC = hu
	d1 = l7 + 16
im:
	E = *(*int64)(unsafe.Add(a, uint32(d1)))
	if 18444492273895866367 < uint64(E) {
		goto in
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[373]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[376]))) = E
da:
	nf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[376])))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = nf
	ng = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[373])))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ng
	Fn3779(m, b+6032, j, b+768)
	a = m.M
	hD = hC + -1
	if hD != 0 {
		hC = hD
		d1 = d1 + 8
		goto im
	}
	goto O
dF:
	hl = 4
	if hl < l6 {
		goto io
	}
	dU = hl
ip:
	if l6 < dU {
		goto iq
	}
	cn = l6
ir:
	hm = 4
	if hm < cn {
		goto is
	}
	co = hm
it:
	if 16777217 <= cn {
		goto iu
	}
	cp = co << 3
	hn = cp + 16
	if uint32(hn) < 8193 {
		goto iv
	}
	kO = Fn3696(m, hn, 72)
	a = m.M
	i = kO
db:
	hq = 0
	hr = *(*int32)(unsafe.Add(a, _consts[81]))
	cr = hr + i
	*(*int32)(unsafe.Add(a, uint32(cr)+12)) = hq
	*(*int32)(unsafe.Add(a, uint32(cr)+8)) = co
	hs = i + 16
	*(*int32)(unsafe.Add(a, uint32(cr)+4)) = hs
	*(*int32)(unsafe.Add(a, uint32(cr))) = l6
	if cp == hq {
		goto iw
	}
	base.MemoryFill(m, hr+hs, int32(0), cp)
iw:
	if 1 <= l6 {
		goto ix
	}
	gr = -2251799813685248
	goto N
dE:
	ch = 0
	if ch < l6 {
		goto iy
	}
	dR = 4
iz:
	if ch < dR {
		goto iA
	}
	ci = ch
iB:
	hc = 4
	if hc < ci {
		goto iC
	}
	cj = hc
iD:
	if 16777217 <= ci {
		goto iE
	}
	ck = cj << 3
	hd = ck + 16
	if uint32(hd) < 8193 {
		goto iF
	}
	kI = Fn3696(m, hd, 72)
	a = m.M
	h = kI
dc:
	hg = 0
	hh = *(*int32)(unsafe.Add(a, _consts[81]))
	cm = hh + h
	*(*int32)(unsafe.Add(a, uint32(cm)+12)) = hg
	*(*int32)(unsafe.Add(a, uint32(cm)+8)) = cj
	hi = h + 16
	*(*int32)(unsafe.Add(a, uint32(cm)+4)) = hi
	*(*int32)(unsafe.Add(a, uint32(cm))) = ch
	if ck == hg {
		goto iG
	}
	base.MemoryFill(m, hh+hi, int32(0), ck)
iG:
	if l6 < 1 {
		goto iH
	}
	hj = l6
	dT = l7
iI:
	C = *(*int64)(unsafe.Add(a, uint32(dT)))
	if 18444492273895866367 < uint64(C) {
		goto iJ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[406]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[407]))) = C
dd:
	m8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[407])))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = m8
	m9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[406])))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = m9
	Fn3779(m, b+6032, h, b+576)
	a = m.M
	hk = hj + -1
	if hk != 0 {
		hj = hk
		dT = dT + 8
		goto iI
	}
iH:
	jZ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[408]))) = jZ
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[410]))) = base.F64_convert_i32_u(h)
	na = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = na
	nb = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = nb
	nc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[410])))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = nc
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = jZ
	m.T0[c].(func(*base.Module, int32, int32, int32))(m, l0, b+560, b+544)
	a = m.M
	kN = m.ExcPending
	if kN != 0 {
		goto a
	}
	goto b
dD:
	g3 = 4
	if g3 < l6 {
		goto iK
	}
	dN = g3
iL:
	if l6 < dN {
		goto iM
	}
	cc = l6
iN:
	g4 = 4
	if g4 < cc {
		goto iO
	}
	cd = g4
iP:
	if 16777217 <= cc {
		goto iQ
	}
	ce = cd << 3
	g5 = ce + 16
	if uint32(g5) < 8193 {
		goto iR
	}
	kD = Fn3696(m, g5, 72)
	a = m.M
	g = kD
de:
	g8 = 0
	g9 = *(*int32)(unsafe.Add(a, _consts[81]))
	cg = g9 + g
	*(*int32)(unsafe.Add(a, uint32(cg)+12)) = g8
	*(*int32)(unsafe.Add(a, uint32(cg)+8)) = cd
	ha = g + 16
	*(*int32)(unsafe.Add(a, uint32(cg)+4)) = ha
	*(*int32)(unsafe.Add(a, uint32(cg))) = l6
	if ce == g8 {
		goto iS
	}
	base.MemoryFill(m, g9+ha, int32(0), ce)
iS:
	if 1 <= l6 {
		goto iT
	}
	gt = -2251799813685248
	goto K
dC:
	m2 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = m2
	m3 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = m3
	m4 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = m4
	m5 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = m5
	m.T0[c].(func(*base.Module, int32, int32, int32))(m, l0, b+448, b+432)
	a = m.M
	kC = m.ExcPending
	if kC != 0 {
		goto a
	}
	goto b
dB:
	if 1 <= l6 {
		goto iU
	}
	gu = -2251799813685248
	goto J
dA:
	if 1 <= l6 {
		goto iV
	}
	gw = -2251799813685248
	goto G
dz:
	b6 = 0
	if b6 < l6 {
		goto iW
	}
	dK = 4
iX:
	if b6 < dK {
		goto iY
	}
	b7 = b6
iZ:
	gU = 4
	if gU < b7 {
		goto i0
	}
	b8 = gU
i1:
	if 16777217 <= b7 {
		goto i2
	}
	b9 = b8 << 3
	gV = b9 + 16
	if uint32(gV) < 8193 {
		goto i3
	}
	kw = Fn3696(m, gV, 72)
	a = m.M
	f = kw
df:
	gY = 0
	gZ = *(*int32)(unsafe.Add(a, _consts[81]))
	cb = gZ + f
	*(*int32)(unsafe.Add(a, uint32(cb)+12)) = gY
	*(*int32)(unsafe.Add(a, uint32(cb)+8)) = b8
	g0 = f + 16
	*(*int32)(unsafe.Add(a, uint32(cb)+4)) = g0
	*(*int32)(unsafe.Add(a, uint32(cb))) = b6
	if b9 == gY {
		goto i4
	}
	base.MemoryFill(m, gZ+g0, int32(0), b9)
i4:
	if l6 < 1 {
		goto i5
	}
	g1 = l6
	dM = l7
i6:
	A = *(*int64)(unsafe.Add(a, uint32(dM)))
	if 18444492273895866367 < uint64(A) {
		goto i7
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[449]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[452]))) = A
dg:
	mV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[452])))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = mV
	mW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[449])))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = mW
	Fn3779(m, b+6032, f, b+304)
	a = m.M
	g2 = g1 + -1
	if g2 != 0 {
		g1 = g2
		dM = dM + 8
		goto i6
	}
i5:
	jY = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[451]))) = jY
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[391]))) = base.F64_convert_i32_u(f)
	mX = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = mX
	mY = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = mY
	mZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = mZ
	m0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = m0
	m1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[391])))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = m1
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = jY
	m.T0[c].(func(*base.Module, int32, int32, int32, int32))(m, l0, b+288, b+272, b+256)
	a = m.M
	kB = m.ExcPending
	if kB != 0 {
		goto a
	}
	goto b
dy:
	if 1 <= l6 {
		goto i8
	}
	gx = -2251799813685248
	goto F
dx:
	b0 = 0
	if b0 < l6 {
		goto i9
	}
	dH = 4
ja:
	if b0 < dH {
		goto jb
	}
	b1 = b0
jc:
	gL = 4
	if gL < b1 {
		goto jd
	}
	b2 = gL
je:
	if 16777217 <= b1 {
		goto jf
	}
	b3 = b2 << 3
	gM = b3 + 16
	if uint32(gM) < 8193 {
		goto jg
	}
	kq = Fn3696(m, gM, 72)
	a = m.M
	e = kq
dh:
	gP = 0
	gQ = *(*int32)(unsafe.Add(a, _consts[81]))
	b5 = gQ + e
	*(*int32)(unsafe.Add(a, uint32(b5)+12)) = gP
	*(*int32)(unsafe.Add(a, uint32(b5)+8)) = b2
	gR = e + 16
	*(*int32)(unsafe.Add(a, uint32(b5)+4)) = gR
	*(*int32)(unsafe.Add(a, uint32(b5))) = b0
	if b3 == gP {
		goto jh
	}
	base.MemoryFill(m, gQ+gR, int32(0), b3)
jh:
	if l6 < 1 {
		goto ji
	}
	gS = l6
	dJ = l7
jj:
	z = *(*int64)(unsafe.Add(a, uint32(dJ)))
	if 18444492273895866367 < uint64(z) {
		goto jk
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[388]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[453]))) = z
di:
	mS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[453])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = mS
	mT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[388])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = mT
	Fn3779(m, b+6032, e, b+160)
	a = m.M
	gT = gS + -1
	if gT != 0 {
		gS = gT
		dJ = dJ + 8
		goto jj
	}
ji:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[435]))) = base.F64_convert_i32_u(e)
	jX = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[454]))) = jX
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = jX
	mU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = mU
	m.T0[c].(func(*base.Module, int32, int32, int32))(m, l0, l3, b+144)
	a = m.M
	kv = m.ExcPending
	if kv != 0 {
		goto a
	}
	goto b
dw:
	bU = 0
	if bU < l6 {
		goto jl
	}
	dE = 4
jm:
	if bU < dE {
		goto jn
	}
	bV = bU
jo:
	gC = 4
	if gC < bV {
		goto jp
	}
	bW = gC
jq:
	if 16777217 <= bV {
		goto jr
	}
	bX = bW << 3
	gD = bX + 16
	if uint32(gD) < 8193 {
		goto js
	}
	kk = Fn3696(m, gD, 72)
	a = m.M
	d = kk
dj:
	gG = 0
	gH = *(*int32)(unsafe.Add(a, _consts[81]))
	bZ = gH + d
	*(*int32)(unsafe.Add(a, uint32(bZ)+12)) = gG
	*(*int32)(unsafe.Add(a, uint32(bZ)+8)) = bW
	gI = d + 16
	*(*int32)(unsafe.Add(a, uint32(bZ)+4)) = gI
	*(*int32)(unsafe.Add(a, uint32(bZ))) = bU
	if bX == gG {
		goto jt
	}
	base.MemoryFill(m, gH+gI, int32(0), bX)
jt:
	if l6 < 1 {
		goto ju
	}
	gJ = l6
	dG = l7
jv:
	y = *(*int64)(unsafe.Add(a, uint32(dG)))
	if 18444492273895866367 < uint64(y) {
		goto jw
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[428]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[431]))) = y
dk:
	mL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[431])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = mL
	mM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[428])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = mM
	Fn3779(m, b+6032, d, b+128)
	a = m.M
	gK = gJ + -1
	if gK != 0 {
		gJ = gK
		dG = dG + 8
		goto jv
	}
ju:
	jW = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432]))) = jW
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[387]))) = base.F64_convert_i32_u(d)
	mN = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = mN
	mO = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = mO
	mP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = mP
	mQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = mQ
	mR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[387])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = mR
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = jW
	m.T0[c].(func(*base.Module, int32, int32, int32, int32, int32))(m, l0, l3, b+112, b+96, b+80)
	a = m.M
	kp = m.ExcPending
	if kp != 0 {
		goto a
	}
	goto b
jl:
	dE = l6
	goto jm
jn:
	bV = dE
	goto jo
jp:
	bW = bV
	goto jq
jr:
	Fn3764(m, base.I64_extend_i32_u(bW))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
js:
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bX+23)>>3))+uint32(_consts[679]))))
	gF = int32(*(*uint16)(unsafe.Add(a, uint32(gE<<1)+uint32(_consts[243]))))
	dF = gE * 12
	bY = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[244])))
	kl = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[245])))
	if !(uint32(kl) <= uint32(bY)) {
		*(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[244]))) = bY + gF
		km = *(*int32)(unsafe.Add(a, _consts[246]))
		kn = 72
		*(*uint8)(unsafe.Add(a, uint32(km+int32(uint32(bY)>>4)))) = uint8(kn)
		d = bY
		goto dj
	}
	ko = Fn3696(m, gF, 72)
	a = m.M
	d = ko
	goto dj
jw:
	if y&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[428]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[431]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(y)), float64(2.251799813685248e+15))
		goto dk
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[428]))) = int64(uint64(y)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[431]))) = base.F64_convert_i32_u(base.I32_wrap_i64(y))
	goto dk
a:
	return
i9:
	dH = l6
	goto ja
jb:
	b1 = dH
	goto jc
jd:
	b2 = b1
	goto je
jf:
	Fn3764(m, base.I64_extend_i32_u(b2))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
jg:
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(b3+23)>>3))+uint32(_consts[679]))))
	gO = int32(*(*uint16)(unsafe.Add(a, uint32(gN<<1)+uint32(_consts[243]))))
	dI = gN * 12
	b4 = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[244])))
	kr = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[245])))
	if !(uint32(kr) <= uint32(b4)) {
		*(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[244]))) = b4 + gO
		ks = *(*int32)(unsafe.Add(a, _consts[246]))
		kt = 72
		*(*uint8)(unsafe.Add(a, uint32(ks+int32(uint32(b4)>>4)))) = uint8(kt)
		e = b4
		goto dh
	}
	ku = Fn3696(m, gO, 72)
	a = m.M
	e = ku
	goto dh
jk:
	if z&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[388]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[453]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(z)), float64(2.251799813685248e+15))
		goto di
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[388]))) = int64(uint64(z)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[453]))) = base.F64_convert_i32_u(base.I32_wrap_i64(z))
	goto di
i8:
	ab = *(*int64)(unsafe.Add(a, uint32(l7)))
	if !(18444492273895866367 < uint64(ab)) {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434]))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[437]))) = ab
		goto c
	}
	if ab&4398046511104 == 0 {
		gx = ab
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[437]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(ab)), float64(2.251799813685248e+15))
	goto c
iW:
	dK = l6
	goto iX
iY:
	b7 = dK
	goto iZ
i0:
	b8 = b7
	goto i1
i2:
	Fn3764(m, base.I64_extend_i32_u(b8))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i3:
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(b9+23)>>3))+uint32(_consts[679]))))
	gX = int32(*(*uint16)(unsafe.Add(a, uint32(gW<<1)+uint32(_consts[243]))))
	dL = gW * 12
	ca = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[244])))
	kx = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[245])))
	if !(uint32(kx) <= uint32(ca)) {
		*(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[244]))) = ca + gX
		ky = *(*int32)(unsafe.Add(a, _consts[246]))
		kz = 72
		*(*uint8)(unsafe.Add(a, uint32(ky+int32(uint32(ca)>>4)))) = uint8(kz)
		f = ca
		goto df
	}
	kA = Fn3696(m, gX, 72)
	a = m.M
	f = kA
	goto df
i7:
	if A&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[449]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[452]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(A)), float64(2.251799813685248e+15))
		goto dg
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[449]))) = int64(uint64(A)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[452]))) = base.F64_convert_i32_u(base.I32_wrap_i64(A))
	goto dg
iV:
	ac = *(*int64)(unsafe.Add(a, uint32(l7)))
	if !(18444492273895866367 < uint64(ac)) {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[392]))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[393]))) = ac
		goto e
	}
	if ac&4398046511104 == 0 {
		gw = ac
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[392]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[393]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(ac)), float64(2.251799813685248e+15))
	goto e
iU:
	ad = *(*int64)(unsafe.Add(a, uint32(l7)))
	if !(18444492273895866367 < uint64(ad)) {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[394]))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[395]))) = ad
		goto f
	}
	if ad&4398046511104 == 0 {
		gu = ad
		goto J
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[394]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[395]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(ad)), float64(2.251799813685248e+15))
	goto f
iK:
	dN = l6
	goto iL
iM:
	cc = dN
	goto iN
iO:
	cd = cc
	goto iP
iQ:
	Fn3764(m, base.I64_extend_i32_u(cd))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
iR:
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ce+23)>>3))+uint32(_consts[679]))))
	g7 = int32(*(*uint16)(unsafe.Add(a, uint32(g6<<1)+uint32(_consts[243]))))
	dO = g6 * 12
	cf = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[244])))
	kE = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[245])))
	if !(uint32(kE) <= uint32(cf)) {
		*(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[244]))) = cf + g7
		kF = *(*int32)(unsafe.Add(a, _consts[246]))
		kG = 72
		*(*uint8)(unsafe.Add(a, uint32(kF+int32(uint32(cf)>>4)))) = uint8(kG)
		g = cf
		goto de
	}
	kH = Fn3696(m, g7, 72)
	a = m.M
	g = kH
	goto de
iT:
	dP = 0
	dQ = l7
jx:
	B = *(*int64)(unsafe.Add(a, uint32(dQ)))
	if 18444492273895866367 < uint64(B) {
		goto jy
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[398]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[403]))) = B
dl:
	m6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[398])))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = m6
	m7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[403])))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = m7
	Fn3771(m, g, dP, b+528)
	a = m.M
	hb = dP + 1
	if l6 != hb {
		dP = hb
		dQ = dQ + 8
		goto jx
	}
	ae = *(*int64)(unsafe.Add(a, uint32(l7)))
	if 18444492273895866367 < uint64(ae) {
		goto jz
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[402]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[405]))) = ae
	goto g
jy:
	if B&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[398]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[403]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(B)), float64(2.251799813685248e+15))
		goto dl
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[398]))) = int64(uint64(B)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[403]))) = base.F64_convert_i32_u(base.I32_wrap_i64(B))
	goto dl
jz:
	if ae&4398046511104 == 0 {
		gt = ae
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[402]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[405]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(ae)), float64(2.251799813685248e+15))
	goto g
iy:
	dR = l6
	goto iz
iA:
	ci = dR
	goto iB
iC:
	cj = ci
	goto iD
iE:
	Fn3764(m, base.I64_extend_i32_u(cj))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
iF:
	he = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ck+23)>>3))+uint32(_consts[679]))))
	hf = int32(*(*uint16)(unsafe.Add(a, uint32(he<<1)+uint32(_consts[243]))))
	dS = he * 12
	cl = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[244])))
	kJ = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[245])))
	if !(uint32(kJ) <= uint32(cl)) {
		*(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[244]))) = cl + hf
		kK = *(*int32)(unsafe.Add(a, _consts[246]))
		kL = 72
		*(*uint8)(unsafe.Add(a, uint32(kK+int32(uint32(cl)>>4)))) = uint8(kL)
		h = cl
		goto dc
	}
	kM = Fn3696(m, hf, 72)
	a = m.M
	h = kM
	goto dc
iJ:
	if C&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[406]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[407]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(C)), float64(2.251799813685248e+15))
		goto dd
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[406]))) = int64(uint64(C)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[407]))) = base.F64_convert_i32_u(base.I32_wrap_i64(C))
	goto dd
io:
	dU = l6
	goto ip
iq:
	cn = dU
	goto ir
is:
	co = cn
	goto it
iu:
	Fn3764(m, base.I64_extend_i32_u(co))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
iv:
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(cp+23)>>3))+uint32(_consts[679]))))
	hp = int32(*(*uint16)(unsafe.Add(a, uint32(ho<<1)+uint32(_consts[243]))))
	dV = ho * 12
	cq = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[244])))
	kP = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[245])))
	if !(uint32(kP) <= uint32(cq)) {
		*(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[244]))) = cq + hp
		kQ = *(*int32)(unsafe.Add(a, _consts[246]))
		kR = 72
		*(*uint8)(unsafe.Add(a, uint32(kQ+int32(uint32(cq)>>4)))) = uint8(kR)
		i = cq
		goto db
	}
	kS = Fn3696(m, hp, 72)
	a = m.M
	i = kS
	goto db
ix:
	dW = l7
	dX = 0
jA:
	D = *(*int64)(unsafe.Add(a, uint32(dW)))
	if 18444492273895866367 < uint64(D) {
		goto jB
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[409]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[412]))) = D
dm:
	nd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = nd
	ne = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[412])))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ne
	Fn3771(m, i, dX, b+656)
	a = m.M
	ht = dX + 1
	if l6 != ht {
		dW = dW + 8
		dX = ht
		goto jA
	}
	af = *(*int64)(unsafe.Add(a, uint32(l7)))
	if 18444492273895866367 < uint64(af) {
		goto jC
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[411]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[361]))) = af
	goto h
jB:
	if D&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[409]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[412]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(D)), float64(2.251799813685248e+15))
		goto dm
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[409]))) = int64(uint64(D)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[412]))) = base.F64_convert_i32_u(base.I32_wrap_i64(D))
	goto dm
jC:
	if af&4398046511104 == 0 {
		gr = af
		goto N
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[411]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[361]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(af)), float64(2.251799813685248e+15))
	goto h
ic:
	dZ = hu
	goto id
ie:
	cs = dZ
	goto ig
ih:
	ct = cs
	goto ii
ij:
	Fn3764(m, base.I64_extend_i32_u(ct))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ik:
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(cu+23)>>3))+uint32(_consts[679]))))
	hy = int32(*(*uint16)(unsafe.Add(a, uint32(hx<<1)+uint32(_consts[243]))))
	d0 = hx * 12
	cv = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[244])))
	kU = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[245])))
	if !(uint32(kU) <= uint32(cv)) {
		*(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[244]))) = cv + hy
		kV = *(*int32)(unsafe.Add(a, _consts[246]))
		kW = 72
		*(*uint8)(unsafe.Add(a, uint32(kV+int32(uint32(cv)>>4)))) = uint8(kW)
		j = cv
		goto c9
	}
	kX = Fn3696(m, hy, 72)
	a = m.M
	j = kX
	goto c9
in:
	if E&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[373]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[376]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(E)), float64(2.251799813685248e+15))
		goto da
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[373]))) = int64(uint64(E)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[376]))) = base.F64_convert_i32_u(base.I32_wrap_i64(E))
	goto da
h2:
	d2 = l6
	goto h3
h4:
	cx = d2
	goto h5
h6:
	cy = cx
	goto h7
h8:
	Fn3764(m, base.I64_extend_i32_u(cy))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h9:
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(cz+23)>>3))+uint32(_consts[679]))))
	hI = int32(*(*uint16)(unsafe.Add(a, uint32(hH<<1)+uint32(_consts[243]))))
	d3 = hH * 12
	cA = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[244])))
	kZ = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[245])))
	if !(uint32(kZ) <= uint32(cA)) {
		*(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[244]))) = cA + hI
		k0 = *(*int32)(unsafe.Add(a, _consts[246]))
		k1 = 72
		*(*uint8)(unsafe.Add(a, uint32(k0+int32(uint32(cA)>>4)))) = uint8(k1)
		k = cA
		goto c8
	}
	k2 = Fn3696(m, hI, 72)
	a = m.M
	k = k2
	goto c8
ib:
	d4 = l7
	d5 = 0
jD:
	F = *(*int64)(unsafe.Add(a, uint32(d4)))
	if 18444492273895866367 < uint64(F) {
		goto jE
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[277]))) = F
dn:
	nh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = nh
	ni = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[277])))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ni
	Fn3771(m, k, d5, b+832)
	a = m.M
	hM = d5 + 1
	if l6 != hM {
		d4 = d4 + 8
		d5 = hM
		goto jD
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l7)))
	if 18444492273895866367 < uint64(ag) {
		goto jF
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[278]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = ag
	goto i
jE:
	if F&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[277]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(F)), float64(2.251799813685248e+15))
		goto dn
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191]))) = int64(uint64(F)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[277]))) = base.F64_convert_i32_u(base.I32_wrap_i64(F))
	goto dn
jF:
	if ag&4398046511104 == 0 {
		gn = ag
		goto T
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[278]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(ag)), float64(2.251799813685248e+15))
	goto i
hR:
	d7 = l6 + -1
	goto hS
hT:
	cC = d7
	goto hU
hV:
	cD = cC
	goto hW
hX:
	Fn3764(m, base.I64_extend_i32_u(cD))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hY:
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(cE+23)>>3))+uint32(_consts[679]))))
	hQ = int32(*(*uint16)(unsafe.Add(a, uint32(hP<<1)+uint32(_consts[243]))))
	d8 = hP * 12
	cF = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[244])))
	k4 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[245])))
	if !(uint32(k4) <= uint32(cF)) {
		*(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[244]))) = cF + hQ
		k5 = *(*int32)(unsafe.Add(a, _consts[246]))
		k6 = 72
		*(*uint8)(unsafe.Add(a, uint32(k5+int32(uint32(cF)>>4)))) = uint8(k6)
		l = cF
		goto c6
	}
	k7 = Fn3696(m, hQ, 72)
	a = m.M
	l = k7
	goto c6
h1:
	if G&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(G)), float64(2.251799813685248e+15))
		goto c7
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = int64(uint64(G)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = base.F64_convert_i32_u(base.I32_wrap_i64(G))
	goto c7
hF:
	ea = l6
	goto hG
hH:
	cI = ea
	goto hI
hJ:
	cJ = cI
	goto hK
hL:
	Fn3764(m, base.I64_extend_i32_u(cJ))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hM:
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(cK+23)>>3))+uint32(_consts[679]))))
	hZ = int32(*(*uint16)(unsafe.Add(a, uint32(hY<<1)+uint32(_consts[243]))))
	eb = hY * 12
	cL = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[244])))
	k9 = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[245])))
	if !(uint32(k9) <= uint32(cL)) {
		*(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[244]))) = cL + hZ
		la = *(*int32)(unsafe.Add(a, _consts[246]))
		lb = 72
		*(*uint8)(unsafe.Add(a, uint32(la+int32(uint32(cL)>>4)))) = uint8(lb)
		n = cL
		goto c4
	}
	lc = Fn3696(m, hZ, 72)
	a = m.M
	n = lc
	goto c4
hQ:
	if H&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[286]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(H)), float64(2.251799813685248e+15))
		goto c5
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281]))) = int64(uint64(H)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[286]))) = base.F64_convert_i32_u(base.I32_wrap_i64(H))
	goto c5
hu:
	ee = l6 + -1
	goto hv
hw:
	cN = ee
	goto hx
hy:
	cO = cN
	goto hz
hA:
	Fn3764(m, base.I64_extend_i32_u(cO))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hB:
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(cP+23)>>3))+uint32(_consts[679]))))
	h8 = int32(*(*uint16)(unsafe.Add(a, uint32(h7<<1)+uint32(_consts[243]))))
	ef = h7 * 12
	cQ = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[244])))
	lf = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[245])))
	if !(uint32(lf) <= uint32(cQ)) {
		*(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[244]))) = cQ + h8
		lg = *(*int32)(unsafe.Add(a, _consts[246]))
		lh = 72
		*(*uint8)(unsafe.Add(a, uint32(lg+int32(uint32(cQ)>>4)))) = uint8(lh)
		o = cQ
		goto c2
	}
	li = Fn3696(m, h8, 72)
	a = m.M
	o = li
	goto c2
hE:
	if I&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[290]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[294]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(I)), float64(2.251799813685248e+15))
		goto c3
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[290]))) = int64(uint64(I)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[294]))) = base.F64_convert_i32_u(base.I32_wrap_i64(I))
	goto c3
hj:
	ei = cS
	goto hk
hl:
	cT = ei
	goto hm
hn:
	cU = cT
	goto ho
hp:
	Fn3764(m, base.I64_extend_i32_u(cU))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hq:
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(cV+23)>>3))+uint32(_consts[679]))))
	ij = int32(*(*uint16)(unsafe.Add(a, uint32(ii<<1)+uint32(_consts[243]))))
	ej = ii * 12
	cW = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[244])))
	ll = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[245])))
	if !(uint32(ll) <= uint32(cW)) {
		*(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[244]))) = cW + ij
		lm = *(*int32)(unsafe.Add(a, _consts[246]))
		ln = 72
		*(*uint8)(unsafe.Add(a, uint32(lm+int32(uint32(cW)>>4)))) = uint8(ln)
		p = cW
		goto c0
	}
	lo = Fn3696(m, ij, 72)
	a = m.M
	p = lo
	goto c0
ht:
	if J&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[299]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[305]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(J)), float64(2.251799813685248e+15))
		goto c1
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[299]))) = int64(uint64(J)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[305]))) = base.F64_convert_i32_u(base.I32_wrap_i64(J))
	goto c1
g8:
	em = l6 + -1
	goto g9
ha:
	cY = em
	goto hb
hc:
	cZ = cY
	goto hd
he:
	Fn3764(m, base.I64_extend_i32_u(cZ))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hf:
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(c0+23)>>3))+uint32(_consts[679]))))
	is = int32(*(*uint16)(unsafe.Add(a, uint32(ir<<1)+uint32(_consts[243]))))
	en = ir * 12
	c1 = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[244])))
	lr = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[245])))
	if !(uint32(lr) <= uint32(c1)) {
		*(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[244]))) = c1 + is
		ls = *(*int32)(unsafe.Add(a, _consts[246]))
		lt = 72
		*(*uint8)(unsafe.Add(a, uint32(ls+int32(uint32(c1)>>4)))) = uint8(lt)
		q = c1
		goto cY
	}
	lu = Fn3696(m, is, 72)
	a = m.M
	q = lu
	goto cY
hi:
	if K&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[316]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(K)), float64(2.251799813685248e+15))
		goto cZ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[316]))) = int64(uint64(K)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = base.F64_convert_i32_u(base.I32_wrap_i64(K))
	goto cZ
g7:
	ah = *(*int64)(unsafe.Add(a, uint32(l7)))
	if !(18444492273895866367 < uint64(ah)) {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[318]))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[321]))) = ah
		goto j
	}
	if ah&4398046511104 == 0 {
		ge = ah
		goto ak
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[318]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[321]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(ah)), float64(2.251799813685248e+15))
	goto j
g6:
	ai = *(*int64)(unsafe.Add(a, uint32(l7)))
	if !(18444492273895866367 < uint64(ai)) {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329]))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[333]))) = ai
		goto k
	}
	if ai&4398046511104 == 0 {
		gd = ai
		goto al
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[333]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(ai)), float64(2.251799813685248e+15))
	goto k
g5:
	aj = *(*int64)(unsafe.Add(a, uint32(l7)))
	if !(18444492273895866367 < uint64(aj)) {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[332]))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[336]))) = aj
		goto l
	}
	if aj&4398046511104 == 0 {
		gc = aj
		goto am
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[332]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[336]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aj)), float64(2.251799813685248e+15))
	goto l
g4:
	ak = *(*int64)(unsafe.Add(a, uint32(l7)))
	if !(18444492273895866367 < uint64(ak)) {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[335]))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[339]))) = ak
		goto m
	}
	if ak&4398046511104 == 0 {
		f7 = ak
		goto av
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[335]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[339]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(ak)), float64(2.251799813685248e+15))
	goto m
g3:
	al = *(*int64)(unsafe.Add(a, uint32(l7)))
	if !(18444492273895866367 < uint64(al)) {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[353]))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[356]))) = al
		goto n
	}
	if al&4398046511104 == 0 {
		f5 = al
		goto ay
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[353]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[356]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(al)), float64(2.251799813685248e+15))
	goto n
g2:
	am = *(*int64)(unsafe.Add(a, uint32(l7)))
	if !(18444492273895866367 < uint64(am)) {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249]))) = am
		goto o
	}
	if am&4398046511104 == 0 {
		f2 = am
		goto aD
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[249]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(am)), float64(2.251799813685248e+15))
	goto o
gQ:
	ep = l6
	goto gR
gS:
	c3 = ep
	goto gT
gU:
	c4 = c3
	goto gV
gW:
	Fn3764(m, base.I64_extend_i32_u(c4))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gX:
	iB = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(c5+23)>>3))+uint32(_consts[679]))))
	iC = int32(*(*uint16)(unsafe.Add(a, uint32(iB<<1)+uint32(_consts[243]))))
	eq = iB * 12
	c6 = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[244])))
	lw = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[245])))
	if !(uint32(lw) <= uint32(c6)) {
		*(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[244]))) = c6 + iC
		lx = *(*int32)(unsafe.Add(a, _consts[246]))
		ly = 72
		*(*uint8)(unsafe.Add(a, uint32(lx+int32(uint32(c6)>>4)))) = uint8(ly)
		r = c6
		goto cW
	}
	lz = Fn3696(m, iC, 72)
	a = m.M
	r = lz
	goto cW
g1:
	if L&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[254]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[255]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(L)), float64(2.251799813685248e+15))
		goto cX
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[254]))) = int64(uint64(L)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[255]))) = base.F64_convert_i32_u(base.I32_wrap_i64(L))
	goto cX
gG:
	et = l6
	goto gH
gI:
	c8 = et
	goto gJ
gK:
	c9 = c8
	goto gL
gM:
	Fn3764(m, base.I64_extend_i32_u(c9))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gN:
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(da+23)>>3))+uint32(_consts[679]))))
	iL = int32(*(*uint16)(unsafe.Add(a, uint32(iK<<1)+uint32(_consts[243]))))
	eu = iK * 12
	db = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[244])))
	lC = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[245])))
	if !(uint32(lC) <= uint32(db)) {
		*(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[244]))) = db + iL
		lD = *(*int32)(unsafe.Add(a, _consts[246]))
		lE = 72
		*(*uint8)(unsafe.Add(a, uint32(lD+int32(uint32(db)>>4)))) = uint8(lE)
		s = db
		goto cV
	}
	lF = Fn3696(m, iL, 72)
	a = m.M
	s = lF
	goto cV
gP:
	ev = 0
	ew = l7
jG:
	N = *(*int64)(unsafe.Add(a, uint32(ew)))
	if 18444492273895866367 < uint64(N) {
		goto jH
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = N
do:
	nF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = nF
	nG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = nG
	Fn3771(m, s, ev, b+1824)
	a = m.M
	iP = ev + 1
	if l6 != iP {
		ev = iP
		ew = ew + 8
		goto jG
	}
	an = *(*int64)(unsafe.Add(a, uint32(l7)))
	if 18444492273895866367 < uint64(an) {
		goto jI
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[267]))) = an
	goto p
jH:
	if N&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(N)), float64(2.251799813685248e+15))
		goto do
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259]))) = int64(uint64(N)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = base.F64_convert_i32_u(base.I32_wrap_i64(N))
	goto do
jI:
	if an&4398046511104 == 0 {
		fZ = an
		goto aI
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[267]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(an)), float64(2.251799813685248e+15))
	goto p
gw:
	ex = l6
	goto gx
gy:
	dd = ex
	goto gz
gA:
	de = dd
	goto gB
gC:
	Fn3764(m, base.I64_extend_i32_u(de))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gD:
	iT = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(df+23)>>3))+uint32(_consts[679]))))
	iU = int32(*(*uint16)(unsafe.Add(a, uint32(iT<<1)+uint32(_consts[243]))))
	ey = iT * 12
	dg = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[244])))
	lH = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[245])))
	if !(uint32(lH) <= uint32(dg)) {
		*(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[244]))) = dg + iU
		lI = *(*int32)(unsafe.Add(a, _consts[246]))
		lJ = 72
		*(*uint8)(unsafe.Add(a, uint32(lI+int32(uint32(dg)>>4)))) = uint8(lJ)
		t = dg
		goto cU
	}
	lK = Fn3696(m, iU, 72)
	a = m.M
	t = lK
	goto cU
gF:
	ez = 0
	eA = l7
jJ:
	O = *(*int64)(unsafe.Add(a, uint32(eA)))
	if 18444492273895866367 < uint64(O) {
		goto jK
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[271]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274]))) = O
dp:
	nH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[271])))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = nH
	nI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274])))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = nI
	Fn3771(m, t, ez, b+1920)
	a = m.M
	iY = ez + 1
	if l6 != iY {
		ez = iY
		eA = eA + 8
		goto jJ
	}
	ao = *(*int64)(unsafe.Add(a, uint32(l7)))
	if 18444492273895866367 < uint64(ao) {
		goto jL
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[273]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[276]))) = ao
	goto q
jK:
	if O&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[271]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[274]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(O)), float64(2.251799813685248e+15))
		goto dp
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[271]))) = int64(uint64(O)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[274]))) = base.F64_convert_i32_u(base.I32_wrap_i64(O))
	goto dp
jL:
	if ao&4398046511104 == 0 {
		fX = ao
		goto aL
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[273]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[276]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(ao)), float64(2.251799813685248e+15))
	goto q
gl:
	eB = l6
	goto gm
gn:
	di = eB
	goto gp
gq:
	dj = di
	goto gr
gs:
	Fn3764(m, base.I64_extend_i32_u(dj))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gt:
	i2 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(dk+23)>>3))+uint32(_consts[679]))))
	i3 = int32(*(*uint16)(unsafe.Add(a, uint32(i2<<1)+uint32(_consts[243]))))
	eC = i2 * 12
	dl = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[244])))
	lM = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[245])))
	if !(uint32(lM) <= uint32(dl)) {
		*(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[244]))) = dl + i3
		lN = *(*int32)(unsafe.Add(a, _consts[246]))
		lO = 72
		*(*uint8)(unsafe.Add(a, uint32(lN+int32(uint32(dl)>>4)))) = uint8(lO)
		u = dl
		goto cT
	}
	lP = Fn3696(m, i3, 72)
	a = m.M
	u = lP
	goto cT
gv:
	eD = 0
	eE = l7
jM:
	P = *(*int64)(unsafe.Add(a, uint32(eE)))
	if 18444492273895866367 < uint64(P) {
		goto jN
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[195]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[200]))) = P
dq:
	nJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[195])))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = nJ
	nK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[200])))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = nK
	Fn3771(m, u, eD, b+2000)
	a = m.M
	i7 = eD + 1
	if l6 != i7 {
		eD = i7
		eE = eE + 8
		goto jM
	}
	ap = *(*int64)(unsafe.Add(a, uint32(l7)))
	if 18444492273895866367 < uint64(ap) {
		goto jO
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[199]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = ap
	goto r
jN:
	if P&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[195]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[200]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(P)), float64(2.251799813685248e+15))
		goto dq
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[195]))) = int64(uint64(P)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[200]))) = base.F64_convert_i32_u(base.I32_wrap_i64(P))
	goto dq
jO:
	if ap&4398046511104 == 0 {
		fW = ap
		goto aM
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[199]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(ap)), float64(2.251799813685248e+15))
	goto r
gk:
	aq = *(*int64)(unsafe.Add(a, uint32(l7)))
	if !(18444492273895866367 < uint64(aq)) {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[207]))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[211]))) = aq
		goto s
	}
	if aq&4398046511104 == 0 {
		fS = aq
		goto aT
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[207]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[211]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aq)), float64(2.251799813685248e+15))
	goto s
gj:
	ar = *(*int64)(unsafe.Add(a, uint32(l7)))
	if !(18444492273895866367 < uint64(ar)) {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[223]))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[226]))) = ar
		goto t
	}
	if ar&4398046511104 == 0 {
		fM = ar
		goto a4
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[223]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[226]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(ar)), float64(2.251799813685248e+15))
	goto t
gi:
	as = *(*int64)(unsafe.Add(a, uint32(l7)))
	if !(18444492273895866367 < uint64(as)) {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154]))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = as
		goto u
	}
	if as&4398046511104 == 0 {
		fK = as
		goto a7
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(as)), float64(2.251799813685248e+15))
	goto u
gh:
	at = *(*int64)(unsafe.Add(a, uint32(l7)))
	if !(18444492273895866367 < uint64(at)) {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = at
		goto v
	}
	if at&4398046511104 == 0 {
		fF = at
		goto bg
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(at)), float64(2.251799813685248e+15))
	goto v
gg:
	au = *(*int64)(unsafe.Add(a, uint32(l7)))
	if !(18444492273895866367 < uint64(au)) {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[180]))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184]))) = au
		goto w
	}
	if au&4398046511104 == 0 {
		fB = au
		goto bn
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[180]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[184]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(au)), float64(2.251799813685248e+15))
	goto w
gf:
	av = *(*int64)(unsafe.Add(a, uint32(l7)))
	if !(18444492273895866367 < uint64(av)) {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[458]))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[455]))) = av
		goto x
	}
	if av&4398046511104 == 0 {
		fu = av
		goto bA
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[458]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[455]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(av)), float64(2.251799813685248e+15))
	goto x
ge:
	aw = *(*int64)(unsafe.Add(a, uint32(l7)))
	if !(18444492273895866367 < uint64(aw)) {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[461]))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[469]))) = aw
		goto y
	}
	if aw&4398046511104 == 0 {
		fg = aw
		goto b1
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[461]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[469]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aw)), float64(2.251799813685248e+15))
	goto y
gd:
	ax = *(*int64)(unsafe.Add(a, uint32(l7)))
	if !(18444492273895866367 < uint64(ax)) {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[512]))) = ax
		goto z
	}
	if ax&4398046511104 == 0 {
		e1 = ax
		goto cu
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[512]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(ax)), float64(2.251799813685248e+15))
	goto z
gc:
	ay = *(*int64)(unsafe.Add(a, uint32(l7)))
	if !(18444492273895866367 < uint64(ay)) {
		*(*int64)(unsafe.Add(a, uint32(b)+3928)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+3920)) = ay
		goto A
	}
	if ay&4398046511104 == 0 {
		eS = ay
		goto cL
	}
	i8 = b + 3920
	*(*int64)(unsafe.Add(a, uint32(i8)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(i8))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(ay)), float64(2.251799813685248e+15))
	goto A
f0:
	eF = l6
	goto f1
f2:
	do = eF
	goto f3
f4:
	dp = do
	goto f5
f6:
	Fn3764(m, base.I64_extend_i32_u(dp))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f7:
	jb = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(dq+23)>>3))+uint32(_consts[679]))))
	jc = int32(*(*uint16)(unsafe.Add(a, uint32(jb<<1)+uint32(_consts[243]))))
	eG = jb * 12
	dr = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[244])))
	lR = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[245])))
	if !(uint32(lR) <= uint32(dr)) {
		*(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[244]))) = dr + jc
		lS = *(*int32)(unsafe.Add(a, _consts[246]))
		lT = 72
		*(*uint8)(unsafe.Add(a, uint32(lS+int32(uint32(dr)>>4)))) = uint8(lT)
		v = dr
		goto cR
	}
	lU = Fn3696(m, jc, 72)
	a = m.M
	v = lU
	goto cR
gb:
	if Q&4398046511104 != 0 {
		jh = b + 3776
		*(*int64)(unsafe.Add(a, uint32(jh)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(jh))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(Q)), float64(2.251799813685248e+15))
		goto cS
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = int64(uint64(Q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3776)) = base.F64_convert_i32_u(base.I32_wrap_i64(Q))
	goto cS
fZ:
	az = *(*int64)(unsafe.Add(a, uint32(l7)))
	if !(18444492273895866367 < uint64(az)) {
		*(*int64)(unsafe.Add(a, uint32(b)+3752)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+3744)) = az
		goto B
	}
	if az&4398046511104 == 0 {
		eQ = az
		goto cO
	}
	jj = b + 3744
	*(*int64)(unsafe.Add(a, uint32(jj)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(jj))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(az)), float64(2.251799813685248e+15))
	goto B
fN:
	eI = l6
	goto fO
fP:
	dt = eI
	goto fQ
fR:
	du = dt
	goto fS
fT:
	Fn3764(m, base.I64_extend_i32_u(du))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fU:
	jn = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(dv+23)>>3))+uint32(_consts[679]))))
	jo = int32(*(*uint16)(unsafe.Add(a, uint32(jn<<1)+uint32(_consts[243]))))
	eJ = jn * 12
	dw = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[244])))
	lX = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[245])))
	if !(uint32(lX) <= uint32(dw)) {
		*(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[244]))) = dw + jo
		lY = *(*int32)(unsafe.Add(a, _consts[246]))
		lZ = 72
		*(*uint8)(unsafe.Add(a, uint32(lY+int32(uint32(dw)>>4)))) = uint8(lZ)
		w = dw
		goto cP
	}
	l8 = Fn3696(m, jo, 72)
	a = m.M
	w = l8
	goto cP
fY:
	if R&4398046511104 != 0 {
		js = b + 3712
		*(*int64)(unsafe.Add(a, uint32(js)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(js))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(R)), float64(2.251799813685248e+15))
		goto cQ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = int64(uint64(R)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3712)) = base.F64_convert_i32_u(base.I32_wrap_i64(R))
	goto cQ
jP:
	Z = b + 3648
	U = *(*int64)(unsafe.Add(a, uint32(l7)+16))
	if 18444492273895866367 < uint64(U) {
		goto jQ
	}
	*(*int64)(unsafe.Add(a, uint32(Z)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(Z))) = U
dr:
	if l6 == 3 {
		goto ed
	}
	aa = b + 3632
	V = *(*int64)(unsafe.Add(a, uint32(l7)+24))
	if 18444492273895866367 < uint64(V) {
		goto jR
	}
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(aa))) = V
ds:
	goto ee
jS:
	Y = b + 3664
	T = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	if 18444492273895866367 < uint64(T) {
		goto jT
	}
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(Y))) = T
dt:
	if 2 < uint32(l6) {
		goto jP
	}
	goto ec
ea:
	X = b + 3680
	S = *(*int64)(unsafe.Add(a, uint32(l7)))
	if 18444492273895866367 < uint64(S) {
		goto jU
	}
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(X))) = S
du:
	if l6 != 1 {
		goto jS
	}
	goto eb
jU:
	if S&4398046511104 != 0 {
		Fn3675(m, X, S)
		a = m.M
		goto du
	}
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = int64(uint64(S)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(X))) = base.F64_convert_i32_u(base.I32_wrap_i64(S))
	goto du
jT:
	if T&4398046511104 != 0 {
		Fn3675(m, Y, T)
		a = m.M
		goto dt
	}
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = int64(uint64(T)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(Y))) = base.F64_convert_i32_u(base.I32_wrap_i64(T))
	goto dt
jQ:
	if U&4398046511104 != 0 {
		Fn3675(m, Z, U)
		a = m.M
		goto dr
	}
	*(*int64)(unsafe.Add(a, uint32(Z)+8)) = int64(uint64(U)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(Z))) = base.F64_convert_i32_u(base.I32_wrap_i64(U))
	goto dr
jR:
	if V&4398046511104 != 0 {
		Fn3675(m, aa, V)
		a = m.M
		goto ds
	}
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = int64(uint64(V)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(aa))) = base.F64_convert_i32_u(base.I32_wrap_i64(V))
	goto ds
cM:
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = int64(uint64(eR)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3728)) = base.F64_convert_i32_u(base.I32_wrap_i64(eR))
	goto cN
fM:
	if aA&4398046511104 == 0 {
		eR = aA
		goto cM
	}
	ju = b + 3728
	*(*int64)(unsafe.Add(a, uint32(ju)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(ju))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aA)), float64(2.251799813685248e+15))
	goto cN
cv:
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = int64(uint64(eT)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3904)) = base.F64_convert_i32_u(base.I32_wrap_i64(eT))
	goto cw
fE:
	if aB&4398046511104 == 0 {
		eT = aB
		goto cv
	}
	jv = b + 3904
	*(*int64)(unsafe.Add(a, uint32(jv)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(jv))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aB)), float64(2.251799813685248e+15))
	goto cw
cx:
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = int64(uint64(eU)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3888)) = base.F64_convert_i32_u(base.I32_wrap_i64(eU))
	goto cy
fF:
	if aC&4398046511104 == 0 {
		eU = aC
		goto cx
	}
	jw = b + 3888
	*(*int64)(unsafe.Add(a, uint32(jw)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(jw))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aC)), float64(2.251799813685248e+15))
	goto cy
cz:
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = int64(uint64(eV)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3872)) = base.F64_convert_i32_u(base.I32_wrap_i64(eV))
	goto cA
fG:
	if aD&4398046511104 == 0 {
		eV = aD
		goto cz
	}
	jx = b + 3872
	*(*int64)(unsafe.Add(a, uint32(jx)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(jx))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aD)), float64(2.251799813685248e+15))
	goto cA
cB:
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = int64(uint64(eW)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3856)) = base.F64_convert_i32_u(base.I32_wrap_i64(eW))
	goto cC
fH:
	if aE&4398046511104 == 0 {
		eW = aE
		goto cB
	}
	jy = b + 3856
	*(*int64)(unsafe.Add(a, uint32(jy)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(jy))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aE)), float64(2.251799813685248e+15))
	goto cC
cD:
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = int64(uint64(eX)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3840)) = base.F64_convert_i32_u(base.I32_wrap_i64(eX))
	goto cE
fI:
	if aF&4398046511104 == 0 {
		eX = aF
		goto cD
	}
	jz = b + 3840
	*(*int64)(unsafe.Add(a, uint32(jz)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(jz))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aF)), float64(2.251799813685248e+15))
	goto cE
cF:
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = int64(uint64(eY)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3824)) = base.F64_convert_i32_u(base.I32_wrap_i64(eY))
	goto cG
fJ:
	if aG&4398046511104 == 0 {
		eY = aG
		goto cF
	}
	jA = b + 3824
	*(*int64)(unsafe.Add(a, uint32(jA)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(jA))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aG)), float64(2.251799813685248e+15))
	goto cG
cH:
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = int64(uint64(eZ)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3808)) = base.F64_convert_i32_u(base.I32_wrap_i64(eZ))
	goto cI
fK:
	if aH&4398046511104 == 0 {
		eZ = aH
		goto cH
	}
	jB = b + 3808
	*(*int64)(unsafe.Add(a, uint32(jB)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(jB))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aH)), float64(2.251799813685248e+15))
	goto cI
cJ:
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = int64(uint64(e0)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3792)) = base.F64_convert_i32_u(base.I32_wrap_i64(e0))
	goto cK
fL:
	if aI&4398046511104 == 0 {
		e0 = aI
		goto cJ
	}
	jC = b + 3792
	*(*int64)(unsafe.Add(a, uint32(jC)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(jC))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aI)), float64(2.251799813685248e+15))
	goto cK
b2:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[511]))) = int64(uint64(e2)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = base.F64_convert_i32_u(base.I32_wrap_i64(e2))
	goto b3
fq:
	if aJ&4398046511104 == 0 {
		e2 = aJ
		goto b2
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[511]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aJ)), float64(2.251799813685248e+15))
	goto b3
b4:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = int64(uint64(e3)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = base.F64_convert_i32_u(base.I32_wrap_i64(e3))
	goto b5
fr:
	if aK&4398046511104 == 0 {
		e3 = aK
		goto b4
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aK)), float64(2.251799813685248e+15))
	goto b5
b6:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = int64(uint64(e4)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = base.F64_convert_i32_u(base.I32_wrap_i64(e4))
	goto b7
fs:
	if aL&4398046511104 == 0 {
		e4 = aL
		goto b6
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aL)), float64(2.251799813685248e+15))
	goto b7
b8:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = int64(uint64(e5)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = base.F64_convert_i32_u(base.I32_wrap_i64(e5))
	goto b9
ft:
	if aM&4398046511104 == 0 {
		e5 = aM
		goto b8
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aM)), float64(2.251799813685248e+15))
	goto b9
ca:
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = int64(uint64(e6)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = base.F64_convert_i32_u(base.I32_wrap_i64(e6))
	goto cb
fu:
	if aN&4398046511104 == 0 {
		e6 = aN
		goto ca
	}
	jD = b + 4080
	*(*int64)(unsafe.Add(a, uint32(jD)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(jD))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aN)), float64(2.251799813685248e+15))
	goto cb
cc:
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = int64(uint64(e7)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+4064)) = base.F64_convert_i32_u(base.I32_wrap_i64(e7))
	goto cd
fv:
	if aO&4398046511104 == 0 {
		e7 = aO
		goto cc
	}
	jE = b + 4064
	*(*int64)(unsafe.Add(a, uint32(jE)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(jE))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aO)), float64(2.251799813685248e+15))
	goto cd
ce:
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = int64(uint64(e8)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+4048)) = base.F64_convert_i32_u(base.I32_wrap_i64(e8))
	goto cf
fw:
	if aP&4398046511104 == 0 {
		e8 = aP
		goto ce
	}
	jF = b + 4048
	*(*int64)(unsafe.Add(a, uint32(jF)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(jF))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aP)), float64(2.251799813685248e+15))
	goto cf
cg:
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = int64(uint64(e9)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+4032)) = base.F64_convert_i32_u(base.I32_wrap_i64(e9))
	goto ch
fx:
	if aQ&4398046511104 == 0 {
		e9 = aQ
		goto cg
	}
	jG = b + 4032
	*(*int64)(unsafe.Add(a, uint32(jG)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(jG))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aQ)), float64(2.251799813685248e+15))
	goto ch
ci:
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = int64(uint64(fa)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+4016)) = base.F64_convert_i32_u(base.I32_wrap_i64(fa))
	goto cj
fy:
	if aR&4398046511104 == 0 {
		fa = aR
		goto ci
	}
	jH = b + 4016
	*(*int64)(unsafe.Add(a, uint32(jH)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(jH))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aR)), float64(2.251799813685248e+15))
	goto cj
ck:
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = int64(uint64(fb)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+4000)) = base.F64_convert_i32_u(base.I32_wrap_i64(fb))
	goto cl
fz:
	if aS&4398046511104 == 0 {
		fb = aS
		goto ck
	}
	jI = b + 4000
	*(*int64)(unsafe.Add(a, uint32(jI)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(jI))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aS)), float64(2.251799813685248e+15))
	goto cl
cm:
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = int64(uint64(fc)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3984)) = base.F64_convert_i32_u(base.I32_wrap_i64(fc))
	goto cn
fA:
	if aT&4398046511104 == 0 {
		fc = aT
		goto cm
	}
	jJ = b + 3984
	*(*int64)(unsafe.Add(a, uint32(jJ)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(jJ))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aT)), float64(2.251799813685248e+15))
	goto cn
co:
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = int64(uint64(fd)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3968)) = base.F64_convert_i32_u(base.I32_wrap_i64(fd))
	goto cp
fB:
	if aU&4398046511104 == 0 {
		fd = aU
		goto co
	}
	jK = b + 3968
	*(*int64)(unsafe.Add(a, uint32(jK)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(jK))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aU)), float64(2.251799813685248e+15))
	goto cp
cq:
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = int64(uint64(fe)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3952)) = base.F64_convert_i32_u(base.I32_wrap_i64(fe))
	goto cr
fC:
	if aV&4398046511104 == 0 {
		fe = aV
		goto cq
	}
	jL = b + 3952
	*(*int64)(unsafe.Add(a, uint32(jL)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(jL))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aV)), float64(2.251799813685248e+15))
	goto cr
cs:
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = int64(uint64(ff)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3936)) = base.F64_convert_i32_u(base.I32_wrap_i64(ff))
	goto ct
fD:
	if aW&4398046511104 == 0 {
		ff = aW
		goto cs
	}
	jM = b + 3936
	*(*int64)(unsafe.Add(a, uint32(jM)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(jM))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aW)), float64(2.251799813685248e+15))
	goto ct
bB:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[470]))) = int64(uint64(fh)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[466]))) = base.F64_convert_i32_u(base.I32_wrap_i64(fh))
	goto bC
fd:
	if aX&4398046511104 == 0 {
		fh = aX
		goto bB
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[470]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[466]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aX)), float64(2.251799813685248e+15))
	goto bC
bD:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[465]))) = int64(uint64(fi)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[468]))) = base.F64_convert_i32_u(base.I32_wrap_i64(fi))
	goto bE
fe:
	if aY&4398046511104 == 0 {
		fi = aY
		goto bD
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[465]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[468]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aY)), float64(2.251799813685248e+15))
	goto bE
bF:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[467]))) = int64(uint64(fj)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = base.F64_convert_i32_u(base.I32_wrap_i64(fj))
	goto bG
ff:
	if aZ&4398046511104 == 0 {
		fj = aZ
		goto bF
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[467]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aZ)), float64(2.251799813685248e+15))
	goto bG
bH:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = int64(uint64(fk)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = base.F64_convert_i32_u(base.I32_wrap_i64(fk))
	goto bI
fg:
	if a0&4398046511104 == 0 {
		fk = a0
		goto bH
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(a0)), float64(2.251799813685248e+15))
	goto bI
bJ:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = int64(uint64(fl)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = base.F64_convert_i32_u(base.I32_wrap_i64(fl))
	goto bK
fh:
	if a1&4398046511104 == 0 {
		fl = a1
		goto bJ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(a1)), float64(2.251799813685248e+15))
	goto bK
bL:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = int64(uint64(fm)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[493]))) = base.F64_convert_i32_u(base.I32_wrap_i64(fm))
	goto bM
fi:
	if a2&4398046511104 == 0 {
		fm = a2
		goto bL
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[493]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(a2)), float64(2.251799813685248e+15))
	goto bM
bN:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[494]))) = int64(uint64(fn)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[496]))) = base.F64_convert_i32_u(base.I32_wrap_i64(fn))
	goto bO
fj:
	if a3&4398046511104 == 0 {
		fn = a3
		goto bN
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[494]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[496]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(a3)), float64(2.251799813685248e+15))
	goto bO
bP:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[495]))) = int64(uint64(fo)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[497]))) = base.F64_convert_i32_u(base.I32_wrap_i64(fo))
	goto bQ
fk:
	if a4&4398046511104 == 0 {
		fo = a4
		goto bP
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[495]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[497]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(a4)), float64(2.251799813685248e+15))
	goto bQ
bR:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[498]))) = int64(uint64(fp)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[499]))) = base.F64_convert_i32_u(base.I32_wrap_i64(fp))
	goto bS
fl:
	if a5&4398046511104 == 0 {
		fp = a5
		goto bR
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[498]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[499]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(a5)), float64(2.251799813685248e+15))
	goto bS
bT:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[500]))) = int64(uint64(fq)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[513]))) = base.F64_convert_i32_u(base.I32_wrap_i64(fq))
	goto bU
fm:
	if a6&4398046511104 == 0 {
		fq = a6
		goto bT
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[500]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[513]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(a6)), float64(2.251799813685248e+15))
	goto bU
bV:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[514]))) = int64(uint64(fr)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = base.F64_convert_i32_u(base.I32_wrap_i64(fr))
	goto bW
fn:
	if a7&4398046511104 == 0 {
		fr = a7
		goto bV
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[514]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(a7)), float64(2.251799813685248e+15))
	goto bW
bX:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = int64(uint64(fs)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = base.F64_convert_i32_u(base.I32_wrap_i64(fs))
	goto bY
fo:
	if a8&4398046511104 == 0 {
		fs = a8
		goto bX
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(a8)), float64(2.251799813685248e+15))
	goto bY
bZ:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = int64(uint64(ft)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = base.F64_convert_i32_u(base.I32_wrap_i64(ft))
	goto b0
fp:
	if a9&4398046511104 == 0 {
		ft = a9
		goto bZ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(a9)), float64(2.251799813685248e+15))
	goto b0
bo:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[456]))) = int64(uint64(fv)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = base.F64_convert_i32_u(base.I32_wrap_i64(fv))
	goto bp
e7:
	if ba&4398046511104 == 0 {
		fv = ba
		goto bo
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[456]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(ba)), float64(2.251799813685248e+15))
	goto bp
bq:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = int64(uint64(fw)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = base.F64_convert_i32_u(base.I32_wrap_i64(fw))
	goto br
e8:
	if bb&4398046511104 == 0 {
		fw = bb
		goto bq
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bb)), float64(2.251799813685248e+15))
	goto br
bs:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = int64(uint64(fx)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = base.F64_convert_i32_u(base.I32_wrap_i64(fx))
	goto bt
e9:
	if bc&4398046511104 == 0 {
		fx = bc
		goto bs
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bc)), float64(2.251799813685248e+15))
	goto bt
bu:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = int64(uint64(fy)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[463]))) = base.F64_convert_i32_u(base.I32_wrap_i64(fy))
	goto bv
fa:
	if bd&4398046511104 == 0 {
		fy = bd
		goto bu
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[463]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bd)), float64(2.251799813685248e+15))
	goto bv
bw:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[464]))) = int64(uint64(fz)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[459]))) = base.F64_convert_i32_u(base.I32_wrap_i64(fz))
	goto bx
fb:
	if be&4398046511104 == 0 {
		fz = be
		goto bw
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[464]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[459]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(be)), float64(2.251799813685248e+15))
	goto bx
by:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[460]))) = int64(uint64(fA)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[462]))) = base.F64_convert_i32_u(base.I32_wrap_i64(fA))
	goto bz
fc:
	if bf&4398046511104 == 0 {
		fA = bf
		goto by
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[460]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[462]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bf)), float64(2.251799813685248e+15))
	goto bz
bh:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183]))) = int64(uint64(fC)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[186]))) = base.F64_convert_i32_u(base.I32_wrap_i64(fC))
	goto bi
e4:
	if bg&4398046511104 == 0 {
		fC = bg
		goto bh
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[186]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bg)), float64(2.251799813685248e+15))
	goto bi
bj:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[185]))) = int64(uint64(fD)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[188]))) = base.F64_convert_i32_u(base.I32_wrap_i64(fD))
	goto bk
e5:
	if bh&4398046511104 == 0 {
		fD = bh
		goto bj
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[185]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[188]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bh)), float64(2.251799813685248e+15))
	goto bk
bl:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[187]))) = int64(uint64(fE)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[457]))) = base.F64_convert_i32_u(base.I32_wrap_i64(fE))
	goto bm
e6:
	if bi&4398046511104 == 0 {
		fE = bi
		goto bl
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[187]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[457]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bi)), float64(2.251799813685248e+15))
	goto bm
a8:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = int64(uint64(fG)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = base.F64_convert_i32_u(base.I32_wrap_i64(fG))
	goto a9
e0:
	if bj&4398046511104 == 0 {
		fG = bj
		goto a8
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bj)), float64(2.251799813685248e+15))
	goto a9
ba:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = int64(uint64(fH)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = base.F64_convert_i32_u(base.I32_wrap_i64(fH))
	goto bb
e1:
	if bk&4398046511104 == 0 {
		fH = bk
		goto ba
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bk)), float64(2.251799813685248e+15))
	goto bb
bc:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = int64(uint64(fI)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = base.F64_convert_i32_u(base.I32_wrap_i64(fI))
	goto bd
e2:
	if bl&4398046511104 == 0 {
		fI = bl
		goto bc
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bl)), float64(2.251799813685248e+15))
	goto bd
be:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = int64(uint64(fJ)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[181]))) = base.F64_convert_i32_u(base.I32_wrap_i64(fJ))
	goto bf
e3:
	if bm&4398046511104 == 0 {
		fJ = bm
		goto be
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[181]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bm)), float64(2.251799813685248e+15))
	goto bf
a5:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = int64(uint64(fL)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = base.F64_convert_i32_u(base.I32_wrap_i64(fL))
	goto a6
eZ:
	if bn&4398046511104 == 0 {
		fL = bn
		goto a5
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bn)), float64(2.251799813685248e+15))
	goto a6
aU:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[225]))) = int64(uint64(fN)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = base.F64_convert_i32_u(base.I32_wrap_i64(fN))
	goto aV
eU:
	if bo&4398046511104 == 0 {
		fN = bo
		goto aU
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[225]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bo)), float64(2.251799813685248e+15))
	goto aV
aW:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = int64(uint64(fO)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[189]))) = base.F64_convert_i32_u(base.I32_wrap_i64(fO))
	goto aX
eV:
	if bp&4398046511104 == 0 {
		fO = bp
		goto aW
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[189]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bp)), float64(2.251799813685248e+15))
	goto aX
aY:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[190]))) = int64(uint64(fP)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = base.F64_convert_i32_u(base.I32_wrap_i64(fP))
	goto aZ
eW:
	if bq&4398046511104 == 0 {
		fP = bq
		goto aY
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[190]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bq)), float64(2.251799813685248e+15))
	goto aZ
a0:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = int64(uint64(fQ)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = base.F64_convert_i32_u(base.I32_wrap_i64(fQ))
	goto a1
eX:
	if br&4398046511104 == 0 {
		fQ = br
		goto a0
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(br)), float64(2.251799813685248e+15))
	goto a1
a2:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = int64(uint64(fR)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = base.F64_convert_i32_u(base.I32_wrap_i64(fR))
	goto a3
eY:
	if bs&4398046511104 == 0 {
		fR = bs
		goto a2
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bs)), float64(2.251799813685248e+15))
	goto a3
aN:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[210]))) = int64(uint64(fT)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[216]))) = base.F64_convert_i32_u(base.I32_wrap_i64(fT))
	goto aO
eR:
	if bt&4398046511104 == 0 {
		fT = bt
		goto aN
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[210]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[216]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bt)), float64(2.251799813685248e+15))
	goto aO
aP:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215]))) = int64(uint64(fU)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[221]))) = base.F64_convert_i32_u(base.I32_wrap_i64(fU))
	goto aQ
eS:
	if bu&4398046511104 == 0 {
		fU = bu
		goto aP
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[221]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bu)), float64(2.251799813685248e+15))
	goto aQ
aR:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[220]))) = int64(uint64(fV)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[224]))) = base.F64_convert_i32_u(base.I32_wrap_i64(fV))
	goto aS
eT:
	if bv&4398046511104 == 0 {
		fV = bv
		goto aR
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[220]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[224]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bv)), float64(2.251799813685248e+15))
	goto aS
aJ:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275]))) = int64(uint64(fY)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[194]))) = base.F64_convert_i32_u(base.I32_wrap_i64(fY))
	goto aK
eQ:
	if bw&4398046511104 == 0 {
		fY = bw
		goto aJ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[194]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bw)), float64(2.251799813685248e+15))
	goto aK
aE:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[266]))) = int64(uint64(f0)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[269]))) = base.F64_convert_i32_u(base.I32_wrap_i64(f0))
	goto aF
eO:
	if bx&4398046511104 == 0 {
		f0 = bx
		goto aE
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[266]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[269]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bx)), float64(2.251799813685248e+15))
	goto aF
aG:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268]))) = int64(uint64(f1)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[265]))) = base.F64_convert_i32_u(base.I32_wrap_i64(f1))
	goto aH
eP:
	if by&4398046511104 == 0 {
		f1 = by
		goto aG
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[265]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(by)), float64(2.251799813685248e+15))
	goto aH
az:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[250]))) = int64(uint64(f3)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[251]))) = base.F64_convert_i32_u(base.I32_wrap_i64(f3))
	goto aA
eM:
	if bz&4398046511104 == 0 {
		f3 = bz
		goto az
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[250]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[251]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bz)), float64(2.251799813685248e+15))
	goto aA
aB:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[252]))) = int64(uint64(f4)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[253]))) = base.F64_convert_i32_u(base.I32_wrap_i64(f4))
	goto aC
eN:
	if bA&4398046511104 == 0 {
		f4 = bA
		goto aB
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[252]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[253]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bA)), float64(2.251799813685248e+15))
	goto aC
aw:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[355]))) = int64(uint64(f6)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[242]))) = base.F64_convert_i32_u(base.I32_wrap_i64(f6))
	goto ax
eL:
	if bB&4398046511104 == 0 {
		f6 = bB
		goto aw
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[355]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[242]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bB)), float64(2.251799813685248e+15))
	goto ax
an:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[338]))) = int64(uint64(f8)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[344]))) = base.F64_convert_i32_u(base.I32_wrap_i64(f8))
	goto ao
eH:
	if bC&4398046511104 == 0 {
		f8 = bC
		goto an
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[338]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[344]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bC)), float64(2.251799813685248e+15))
	goto ao
ap:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[343]))) = int64(uint64(f9)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[349]))) = base.F64_convert_i32_u(base.I32_wrap_i64(f9))
	goto aq
eI:
	if bD&4398046511104 == 0 {
		f9 = bD
		goto ap
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[343]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[349]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bD)), float64(2.251799813685248e+15))
	goto aq
ar:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[348]))) = int64(uint64(ga)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[352]))) = base.F64_convert_i32_u(base.I32_wrap_i64(ga))
	goto as
eJ:
	if bE&4398046511104 == 0 {
		ga = bE
		goto ar
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[348]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[352]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bE)), float64(2.251799813685248e+15))
	goto as
at:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351]))) = int64(uint64(gb)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[354]))) = base.F64_convert_i32_u(base.I32_wrap_i64(gb))
	goto au
eK:
	if bF&4398046511104 == 0 {
		gb = bF
		goto at
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[354]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bF)), float64(2.251799813685248e+15))
	goto au
ag:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320]))) = int64(uint64(gf)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[325]))) = base.F64_convert_i32_u(base.I32_wrap_i64(gf))
	goto ah
eF:
	if bG&4398046511104 == 0 {
		gf = bG
		goto ag
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[325]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bG)), float64(2.251799813685248e+15))
	goto ah
ai:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[324]))) = int64(uint64(gg)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[330]))) = base.F64_convert_i32_u(base.I32_wrap_i64(gg))
	goto aj
eG:
	if bH&4398046511104 == 0 {
		gg = bH
		goto ai
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[324]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[330]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bH)), float64(2.251799813685248e+15))
	goto aj
eD:
	bI = *(*int64)(unsafe.Add(a, uint32(l7)))
	if !(18444492273895866367 < uint64(bI)) {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[357]))) = bI
		goto af
	}
	if bI&4398046511104 == 0 {
		gh = bI
		goto eE
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[357]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bI)), float64(2.251799813685248e+15))
	goto af
ez:
	bJ = *(*int64)(unsafe.Add(a, uint32(l7)))
	if !(18444492273895866367 < uint64(bJ)) {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[304]))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[310]))) = bJ
		goto Z
	}
	if bJ&4398046511104 == 0 {
		gi = bJ
		goto eA
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[304]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[310]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bJ)), float64(2.251799813685248e+15))
	goto Z
aa:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[309]))) = int64(uint64(gj)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[313]))) = base.F64_convert_i32_u(base.I32_wrap_i64(gj))
	goto ab
eB:
	if bK&4398046511104 == 0 {
		gj = bK
		goto aa
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[309]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[313]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bK)), float64(2.251799813685248e+15))
	goto ab
ac:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[312]))) = int64(uint64(gk)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[315]))) = base.F64_convert_i32_u(base.I32_wrap_i64(gk))
	goto ad
eC:
	if bL&4398046511104 == 0 {
		gk = bL
		goto ac
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[312]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[315]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bL)), float64(2.251799813685248e+15))
	goto ad
ex:
	bM = *(*int64)(unsafe.Add(a, uint32(l7)))
	if !(18444492273895866367 < uint64(bM)) {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[293]))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[297]))) = bM
		goto X
	}
	if bM&4398046511104 == 0 {
		gl = bM
		goto ey
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[293]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[297]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bM)), float64(2.251799813685248e+15))
	goto X
ev:
	bN = *(*int64)(unsafe.Add(a, uint32(l7)))
	if !(18444492273895866367 < uint64(bN)) {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280]))) = bN
		goto V
	}
	if bN&4398046511104 == 0 {
		gm = bN
		goto ew
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[280]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bN)), float64(2.251799813685248e+15))
	goto V
ej:
	eM = l6
	goto ek
el:
	dy = eM
	goto em
en:
	dz = dy
	goto eo
ep:
	Fn3764(m, base.I64_extend_i32_u(dz))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eq:
	jQ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(dA+23)>>3))+uint32(_consts[679]))))
	jR = int32(*(*uint16)(unsafe.Add(a, uint32(jQ<<1)+uint32(_consts[243]))))
	eN = jQ * 12
	dB = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[244])))
	mB = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[245])))
	if !(uint32(mB) <= uint32(dB)) {
		*(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[244]))) = dB + jR
		mC = *(*int32)(unsafe.Add(a, _consts[246]))
		mD = 72
		*(*uint8)(unsafe.Add(a, uint32(mC+int32(uint32(dB)>>4)))) = uint8(mD)
		x = dB
		goto P
	}
	mE = Fn3696(m, jR, 72)
	a = m.M
	x = mE
	goto P
es:
	eO = l7
	eP = 0
jV:
	W = *(*int64)(unsafe.Add(a, uint32(eO)))
	if 18444492273895866367 < uint64(W) {
		goto jW
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[375]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[378]))) = W
dv:
	sZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[375])))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = sZ
	s0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[378])))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = s0
	Fn3771(m, x, eP, b+752)
	a = m.M
	jV = eP + 1
	if l6 != jV {
		eO = eO + 8
		eP = jV
		goto jV
	}
	bO = *(*int64)(unsafe.Add(a, uint32(l7)))
	if 18444492273895866367 < uint64(bO) {
		goto jX
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[377]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = bO
	goto Q
jW:
	if W&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[375]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[378]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(W)), float64(2.251799813685248e+15))
		goto dv
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[375]))) = int64(uint64(W)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[378]))) = base.F64_convert_i32_u(base.I32_wrap_i64(W))
	goto dv
jX:
	if bO&4398046511104 == 0 {
		gp = bO
		goto et
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[377]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bO)), float64(2.251799813685248e+15))
	goto Q
R:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = int64(uint64(gq)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[148]))) = base.F64_convert_i32_u(base.I32_wrap_i64(gq))
	goto S
eu:
	if bP&4398046511104 == 0 {
		gq = bP
		goto R
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[148]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bP)), float64(2.251799813685248e+15))
	goto S
L:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[362]))) = int64(uint64(gs)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[364]))) = base.F64_convert_i32_u(base.I32_wrap_i64(gs))
	goto M
ei:
	if bQ&4398046511104 == 0 {
		gs = bQ
		goto L
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[362]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[364]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bQ)), float64(2.251799813685248e+15))
	goto M
H:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[396]))) = int64(uint64(gv)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[397]))) = base.F64_convert_i32_u(base.I32_wrap_i64(gv))
	goto I
eh:
	if bR&4398046511104 == 0 {
		gv = bR
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[396]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[397]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bR)), float64(2.251799813685248e+15))
	goto I
C:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[436]))) = int64(uint64(gy)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[448]))) = base.F64_convert_i32_u(base.I32_wrap_i64(gy))
	goto D
ef:
	if bS&4398046511104 == 0 {
		gy = bS
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[436]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[448]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bS)), float64(2.251799813685248e+15))
	goto D
E:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[447]))) = int64(uint64(gz)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[450]))) = base.F64_convert_i32_u(base.I32_wrap_i64(gz))
	goto d
eg:
	if bT&4398046511104 == 0 {
		gz = bT
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[447]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[450]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bT)), float64(2.251799813685248e+15))
	goto d
	goto d
}
