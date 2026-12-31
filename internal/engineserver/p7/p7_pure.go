package p7

import (
	base "github.com/rin2yh/goreact/internal/engineserver/base"
	_ "github.com/rin2yh/goreact/internal/engineserver/p6"
	"unsafe"
)

func Fn221(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var H3, b, H4, H5, n, o, c, d1, H6, H7, i2, H8, H9, Ia, Ib, Ic int32
	var d2, Id, Ie, If, Ig, Ih, Ii, Ij, Ik, Il, Im, In, Io, Ip, i3, Iq int32
	var Ir, Is, i4, It, Iu, Iv, Iw, Ix, Iy, Iz, IA, IB, i5, IC, ID, IE int32
	var IF, IG, IH, II, i6, IJ, IK, IL, IM, IN, IO, IP, IQ, i7, IR, IS int32
	var IT, IU, IV, IW, i8, IX, IY, IZ, I0, I1, i9, ja, I2, I3, I4, I5 int32
	var I6, I7, jb, I8, I9, Ja, Jb, Jc, jc, Jd, Je, Jf, jd, Jg, Jh, Ji int32
	var je, Jj, Jk, Jl, Jm, jf, Jn, Jo, Jp, Jq, jg, Jr, Js, Jt, jh, Ju int32
	var Jv, Jw, ji, Jx, Jy, Jz, jj, JA, JB, JC, JD, JE, JF, JG, JH, bX int32
	var d3, JI, JJ, JK, JL, bI, jk, ao, JM, JN, JO, e, jl, d4, JP, JQ int32
	var JR, jm, jn, jo, d5, JS, d6, d7, JT, JU, bE, JV, JW, JX, jp, JY int32
	var JZ, J0, J1, jq, J2, d8, jr, js, J3, jt, J4, d9, ju, jv, J5, jw int32
	var J6, ea, jx, jy, J7, jz, J8, eb, jA, jB, J9, jC, Ka, ec, jD, jE int32
	var Kb, jF, jG, jH, ed, bY, Kc, Kd, Ke, p, bZ, Kf, jI, Kg, ee, jJ int32
	var jK, Kh, Ki, jL, Kj, jM, Kk, ef, jN, jO, Kl, jP, Km, jQ, Kn, eg int32
	var jR, jS, Ko, jT, Kp, jU, Kq, eh, jV, jW, Kr, jX, Ks, jY, Kt, ei int32
	var jZ, j0, Ku, j1, Kv, Kw, Kx, j2, Ky, ej, j3, j4, Kz, j5, KA, ek int32
	var j6, j7, KB, j8, KC, el, j9, ka, KD, kb, KE, em, kc, kd, KF, ke int32
	var KG, en, kf, kg, KH, KI, KJ, KK, KL, bF, KM, KN, f, kh, eo, KO int32
	var KP, KQ, ki, kj, kk, kl, ep, KR, eq, er, KS, KT, bJ, KU, KV, KW int32
	var km, KX, KY, KZ, b0, K0, kn, K1, es, ko, kp, b1, K2, kq, K3, et int32
	var kr, ks, b2, K4, kt, K5, eu, ku, kv, b3, K6, kw, K7, ev, kx, ky int32
	var b4, K8, kz, K9, ew, kA, kB, La, kC, kD, kE, ex, b5, Lb, Lc, Ld int32
	var q, b6, kF, Le, kG, Lf, ey, kH, kI, Lg, Lh, kJ, kK, Li, kL, Lj int32
	var ez, kM, kN, Lk, kO, kP, Ll, kQ, Lm, eA, kR, kS, Ln, kT, kU, Lo int32
	var kV, Lp, eB, kW, kX, Lq, kY, kZ, Lr, k0, Ls, eC, k1, k2, Lt, k3 int32
	var Lu, Lv, b7, Lw, k4, Lx, eD, k5, k6, b8, Ly, k7, Lz, eE, k8, k9 int32
	var b9, LA, la, LB, eF, lb, lc, ca, LC, ld, LD, eG, le, lf, cb, LE int32
	var lg, LF, eH, lh, li, LG, LH, lj, LI, LJ, g, lk, eI, LK, LL, LM int32
	var ll, lm, ln, lo, eJ, LN, eK, eL, LO, LP, bK, lp, eM, LQ, LR, LS int32
	var cc, lq, LT, LU, LV, cd, LW, lr, LX, eN, ls, lt, ce, LY, lu, LZ int32
	var eO, lv, lw, cf, L0, lx, L2, eP, ly, lz, cg, L3, lA, L5, eQ, lB int32
	var lC, ch, L9, lD, Ma, eR, lE, lF, Mb, lG, lH, lI, eS, ci, Mc, Md int32
	var Me, r, cj, lJ, Mf, lK, Mg, eT, lL, lM, Mh, Mi, lN, lO, Mj, lP int32
	var Mk, eU, lQ, lR, Ml, lS, lT, Mm, lU, Mn, eV, lV, lW, Mo, lX, lY int32
	var Mp, lZ, Mq, eW, l5, l6, Mr, l7, l8, Ms, l9, Mt, eX, ma, mb, Mu int32
	var mc, Mv, Mw, Mx, md, My, eY, me, mf, Mz, mg, MA, eZ, mh, mi, MB int32
	var MC, e0, MD, ME, MF, ck, mj, MG, MH, h, mk, e1, MI, MJ, MK, ml int32
	var mm, mn, mo, e2, ML, e3, e4, MM, MN, bL, mp, e5, MO, MP, MQ, cl int32
	var MR, e6, MS, MT, MU, cm, MV, MW, MX, MY, mq, mr, ms, e7, cn, MZ int32
	var M0, M1, bu, co, mt, M2, mu, M3, e8, mv, mw, M4, M5, mx, my, M6 int32
	var mz, M7, e9, mA, mB, M8, mC, mD, M9, mE, Na, fa, mF, mG, Nb, mH int32
	var Nc, Nd, Ne, Nf, bM, bG, Ng, ap, mI, mJ, Nh, cp, Ni, Nj, Nk, Nl int32
	var mK, mL, mM, fb, cq, Nm, Nn, No, bv, cr, mN, Np, mO, Nq, fc, mP int32
	var mQ, Nr, Ns, mR, mS, Nt, mT, Nu, fd, mU, mV, Nv, mW, mX, Nw, mY int32
	var Nx, fe, mZ, m0, Ny, m1, Nz, NA, NB, bN, bH, NC, aq, m2, m3, ND int32
	var bO, m4, NE, NF, i, m5, ff, NG, NH, NI, m6, m7, m8, m9, fg, NJ int32
	var fh, fi, NK, NL, bP, na, fj, NM, NN, NO, cs, NP, fk, NQ, NR, NS int32
	var ct, nb, NT, NU, NV, cu, NW, nc, NX, fl, nd, ne, cv, NY, nf, NZ int32
	var fm, ng, nh, cw, N0, ni, N1, fn, nj, nk, cx, N2, nl, N3, fo, nm int32
	var nn, cy, N4, no, N5, fp, np, nq, N6, nr, ns, nt, fq, cz, N7, N8 int32
	var N9, s, cA, nu, Oa, nv, Ob, fr, nw, nx, Oc, Od, ny, nz, Oe, nA int32
	var Of, fs, nB, nC, Og, nD, nE, Oh, nF, Oi, ft, nG, nH, Oj, nI, nJ int32
	var Ok, nK, Ol, fu, nL, nM, Om, nN, nO, On, nP, Oo, fv, nQ, nR, Op int32
	var nS, Oq, Or, cB, Os, nT, Ot, fw, nU, nV, cC, Ou, nW, Ov, fx, nX int32
	var nY, cD, Ow, nZ, Ox, fy, n0, n1, cE, Oy, n2, Oz, fz, n3, n4, cF int32
	var OA, n5, OB, fA, n6, n7, OC, OD, n8, OE, OF, j, n9, fB, OG, OH int32
	var OI, oa, ob, oc, fC, OJ, fD, fE, OK, OL, bQ, od, OM, ON, OO, cG int32
	var OP, OQ, OR, OS, cH, fF, OT, OU, OV, cI, OW, OX, oe, OY, OZ, O0 int32
	var cJ, of, O1, O2, O3, O4, og, O5, fG, oh, oi, O6, oj, O7, fH, ok int32
	var ol, O8, om, O9, fI, on, oo, Pa, op, Pb, fJ, oq, or, Pc, os, Pd int32
	var fK, ot, ou, Pe, ov, ow, ox, fL, cK, Pf, Pg, Ph, t, cL, Pi, oy int32
	var Pj, fM, oz, oA, Pk, Pl, oB, Pm, oC, Pn, fN, oD, oE, Po, oF, Pp int32
	var oG, Pq, fO, oH, oI, Pr, oJ, Ps, oK, Pt, fP, oL, oM, Pu, oN, Pv int32
	var oO, Pw, fQ, oP, oQ, Px, oR, Py, Pz, PA, oS, PB, fR, oT, oU, PC int32
	var oV, PD, fS, oW, oX, PE, oY, PF, fT, oZ, o0, PG, o1, PH, fU, o2 int32
	var o3, PI, o4, PJ, fV, o5, o6, PK, PL, PM, PN, PO, PP, PQ, PR, PS int32
	var PT, PU, PV, PW, PX, fW, PY, PZ, k, o7, fX, P0, P1, P2, o8, o9 int32
	var pa, fY, P3, fZ, f0, P4, P5, bR, P6, P7, P8, cM, P9, Qa, Qb, Qc int32
	var cN, pb, Qd, Qe, Qf, Qg, pc, Qh, f1, pd, pe, Qi, pf, Qj, f2, pg int32
	var ph, Qk, pi, Ql, f3, pj, pk, Qm, pl, Qn, f4, pm, pn, Qo, po, Qp int32
	var f5, pp, pq, Qq, pr, ps, pt, f6, cO, Qr, Qs, Qt, u, cP, Qu, pu int32
	var Qv, f7, pv, pw, Qw, Qx, px, Qy, py, Qz, f8, pz, pA, QA, pB, QB int32
	var pC, QC, f9, pD, pE, QD, pF, QE, pG, QF, ga, pH, pI, QG, pJ, QH int32
	var pK, QI, gb, pL, pM, QJ, pN, QK, QL, QM, pO, QN, gc, pP, pQ, QO int32
	var pR, QP, gd, pS, pT, QQ, pU, QR, ge, pV, pW, QS, pX, QT, gf, pY int32
	var pZ, QU, p0, QV, gg, p1, p2, QW, QX, QY, QZ, Q0, Q1, Q2, Q3, Q4 int32
	var Q5, Q6, Q7, Q8, Q9, Ra, p3, p4, p5, gh, Rb, p6, p7, Rc, Rd, gi int32
	var gj, gk, p8, p9, qa, qb, gl, cQ, Re, qc, qd, qe, gm, Rf, qf, qg int32
	var Rg, Rh, gn, gp, gq, qh, qi, qj, qk, gr, cR, Ri, ql, qm, qn, gs int32
	var Rj, qo, qp, Rk, Rl, gt, gu, gv, qq, qr, qs, qt, gw, cS, Rm, qu int32
	var qv, qw, gx, Rn, qx, qy, Ro, Rp, gy, gz, gA, qz, qA, qB, qC, gB int32
	var cT, gC, qD, Rq, gD, Rr, Rs, Rt, cU, Ru, gE, Rv, Rw, Rx, cV, qE int32
	var Ry, Rz, l, qF, gF, RA, RB, RC, qG, qH, qI, qJ, gG, RD, gH, gI int32
	var RE, RF, bS, qK, qL, qM, gJ, RG, gK, gL, RH, RI, RJ, RK, RL, RM int32
	var bT, qN, qO, qP, gM, RN, gN, gO, RO, RP, RQ, RR, RS, RT, bU, RU int32
	var RV, qQ, qR, qS, gP, RW, gQ, gR, RX, RY, RZ, R0, R1, R2, bV, qT int32
	var qU, qV, gS, R3, gT, gU, R4, R5, R6, R7, R8, R9, bW, qW, Sa, Sb int32
	var Sc, cW, Sd, qX, Se, gV, qY, qZ, cX, Sf, q0, Sg, gW, q1, q2, cY int32
	var Sh, q3, Si, gX, q4, q5, cZ, Sj, q6, Sk, gY, q7, q8, c0, Sl, q9 int32
	var Sm, gZ, ra, rb, Sn, rc, rd, re, g0, c1, So, Sp, Sq, v, c2, rf int32
	var Sr, rg, Ss, g1, rh, ri, St, Su, rj, rk, Sv, rl, Sw, g2, rm, rn int32
	var Sx, ro, rp, Sy, rq, Sz, g3, rr, rs, SA, rt, ru, SB, rv, SC, g4 int32
	var rw, rx, SD, ry, rz, SE, rA, SF, g5, rB, rC, SG, rD, SH, SI, c3 int32
	var SJ, rE, SK, g6, rF, rG, c4, SL, rH, SM, g7, rI, rJ, c5, SN, rK int32
	var SO, g8, rL, rM, c6, SP, rN, SQ, g9, rO, rP, c7, SR, rQ, SS, ha int32
	var rR, rS, ST, SU int32
	var d, rT, rU, SV, SW, rV, rW, SX, SY, rX, rY, SZ, S0, rZ, r0, S1 int64
	var S2, r1, r2, S3, S4, r3, r4, S5, S6, r5, r6, S7, S8, r7, r8, S9 int64
	var Ta, r9, sa, Tb, Tc, sb, sc, Td, Te, sd, se, Tf, Tg, sf, sg, Th int64
	var Ti, sh, si, Tj, Tk, sj, sk, Tl, Tm, Tn, To, sl, sm, Tp, Tq, sn int64
	var so, Tr, Ts, sp, sq, Tt, Tu, sr, ss, Tv, Tw, st, su, Tx, Ty, sv int64
	var sw, Tz, TA, sx, sy, TB, TC, sz, sA, TD, TE, sB, sC, TF, TG, sD int64
	var sE, TH, TI, sF, sG, TJ, TK, sH, sI, TL, TM, sJ, sK, TN, TO, TP int64
	var TQ, sL, sM, TR, TS, sN, sO, TT, TU, sP, sQ, TV, TW, sR, sS, TX int64
	var TY, sT, sU, TZ, T0, sV, sW, T1, T2, sX, sY, T3, T4, sZ, s0, T5 int64
	var T6, s1, s2, T7, T8, s3, s4, T9, Ua, s5, s6, Ub, Uc, s7, s8, Ud int64
	var Ue, s9, ta, Uf, Ug, tb, tc, Uh, Ui, td, te, Uj, Uk, tf, tg, Ul int64
	var Um, th, ti, Un, Uo, Up, Uq, tj, tk, Ur, Us, tl, tm, Ut, Uu, tn int64
	var to, Uv, Uw, tp, tq, Ux, Uy, tr, ts, Uz, UA, tt, tu, UB, UC, tv int64
	var tw, UD, UE, tx, ty, UF, UG, tz, tA, UH, UI, tB, tC, UJ, UK, tD int64
	var tE, UL, UM, tF, tG, UN, UO, tH, tI, UP, UQ, tJ, tK, UR, US, tL int64
	var tM, UT, UU, UV, UW, tN, tO, UX, UY, UZ, U0, U1, U2, U3, U4, tP int64
	var tQ, U5, U6, U7, U8, U9, Va, tR, tS, Vb, Vc, Vd, Ve, tT, hb, Vf int64
	var Vg, tU, bw, tV, tW, Vh, Vi, Vj, Vk, Vl, tX, Vm, Vn, Vo, Vp, tY int64
	var tZ, Vq, Vr, Vs, Vt, t0, t1, Vu, Vv, Vw, Vx, c8, Vy, Vz, VA, VB int64
	var VC, hc, VD, VE, t2, VF, VG, VH, VI, t3, t4, t5, t6, t7, hd, VJ int64
	var VK, t8, t9, ua, ub, uc, he, VL, VM, ud, ue, uf, ug, uh, hf, VN int64
	var VO, ui, uj, uk, ul, um, hg, VP, VQ, un, uo, up, uq, ur, hh, VR int64
	var VS, VT, VU, VV, VW, VX, VY, us, ut, uu, uv, uw, c9, ux, VZ, V0 int64
	var uy, uz, uA, uB, uC, da, uD, V1, V2, uE, uF, uG, uH, uI, db, uJ int64
	var V3, V4, uK, uL, uM, uN, uO, dc, uP, V5, V6, uQ, uR, uS, uT, uU int64
	var dd, uV, uW, V7, V8, V9, Wa, Wb, Wc, Wd, uX, We, Wf, Wg, Wh, uY int64
	var uZ, u0, u1, u2, hi, Wi, Wj, u3, u4, u5, u6, u7, hj, Wk, Wl, u8 int64
	var u9, va, vb, vc, hk, Wm, Wn, vd, ve, vf, vg, vh, hl, Wo, Wp, vi int64
	var vj, vk, vl, vm, hm, Wq, Wr, Ws, Wt, Wu, Wv, vn, vo, Ww, Wx, Wy int64
	var Wz, WA, WB, WC, WD, WE, WF, WG, WH, vp, vq, WI, WJ, vr, WK, WL int64
	var vs, bx, vt, vu, WM, WN, WO, WP, WQ, vv, WR, WS, WT, WU, vw, vx int64
	var WV, WW, WX, WY, vy, vz, WZ, W0, W1, W2, de, W3, W4, W5, W6, W7 int64
	var df, W8, W9, vA, Xa, Xb, Xc, Xd, vB, vC, vD, vE, vF, hn, Xe, Xf int64
	var vG, vH, vI, vJ, vK, ho, Xg, Xh, vL, vM, vN, vO, vP, hp, Xi, Xj int64
	var vQ, vR, vS, vT, vU, hq, Xk, Xl, vV, vW, vX, vY, vZ, hr, Xm, Xn int64
	var Xo, Xp, Xq, Xr, Xs, Xt, v0, v1, v2, v3, v4, dg, v5, Xu, Xv, v6 int64
	var v7, v8, v9, wa, dh, wb, Xw, Xx, wc, wd, we, wf, wg, di, wh, Xy int64
	var Xz, wi, wj, wk, wl, wm, dj, wn, XA, XB, wo, wp, wq, wr, ws, dk int64
	var wt, wu, XC, XD, XE, XF, XG, XH, XI, wv, XJ, XK, XL, XM, ww, wx int64
	var wy, wz, wA, hs, XN, XO, wB, wC, wD, wE, wF, ht, XP, XQ, wG, wH int64
	var wI, wJ, wK, hu, XR, XS, wL, wM, wN, wO, wP, hv, XT, XU, wQ, wR int64
	var wS, wT, wU, hw, XV, XW, XX, XY, XZ, X0, wV, wW, X1, X2, wX, X3 int64
	var X4, wY, by, wZ, w0, X5, X6, X7, X8, X9, w1, Ya, Yb, Yc, Yd, Ye int64
	var w2, hx, Yf, Yg, Yh, hy, dl, Yi, Yj, Yk, Yl, Ym, hz, Yn, Yo, Yp int64
	var Yq, w3, Yr, Ys, Yt, Yu, w4, w5, w6, w7, w8, hA, Yv, Yw, w9, xa int64
	var xb, xc, xd, hB, Yx, Yy, xe, xf, xg, xh, xi, hC, Yz, YA, xj, xk int64
	var xl, xm, xn, hD, YB, YC, xo, xp, xq, xr, xs, hE, YD, YE, YF, YG int64
	var YH, YI, YJ, YK, xt, xu, xv, xw, xx, dm, xy, YL, YM, xz, xA, xB int64
	var xC, xD, dn, xE, YN, YO, xF, xG, xH, xI, xJ, do, xK, YP, YQ, xL int64
	var xM, xN, xO, xP, dp, xQ, YR, YS, xR, xS, xT, xU, xV, dq, xW, xX int64
	var YT, YU, YV, YW, YX, YY, YZ, xY, xZ, x0, x1, x2, x3, hF, x4, x5 int64
	var x6, x7, x8, hG, Y0, Y1, Y2, Y3, Y4, Y5, x9, ya, Y6, Y7, hH, Y8 int64
	var Y9, Za, hI, Zb, Zc, yb, bz, yc, yd, Zd, Ze, Zf, Zg, Zh, ye, Zi int64
	var Zj, Zk, Zl, yf, Zm, hJ, Zn, Zo, Zp, hK, hL, Zq, Zr, Zs, hM, Zt int64
	var Zu, Zv, Zw, dr, yg, yh, yi, yj, Zx, Zy, Zz, ZA, yk, yl, ym, yn int64
	var yo, yp, yq, yr, ds, ys, ZB, ZC, yt, yu, yv, yw, yx, dt, yy, yz int64
	var yA, yB, yC, yD, yE, yF, du, yG, yH, ZD, ZE, ZF, ZG, ZH, ZI, ZJ int64
	var dv, yI, yJ, ZK, ZL, ZM, ZN, ZO, ZP, yK, yL, ZQ, ZR, yM, yN, ZS int64
	var ZT, yO, ZU, ZV, ZW, ZX, ZY, ZZ, Z0, Z1, Z2, dw, yP, yQ, yR, yS int64
	var Z3, Z4, Z5, Z6, yT, yU, yV, yW, yX, yY, yZ, y0, dx, y1, Z7, Z8 int64
	var y2, y3, y4, y5, y6, dy, y7, y8, y9, za, zb, zc, zd, ze, dz, zf int64
	var zg, Z9, aaa, aab, aac, aad, aae, aaf, aag, aah, dA, zh, zi, aai, aaj, aak int64
	var aal, aam, aan, zj, zk, aao, aap, zl, aaq, aar, aas, aat, aau, aav, aaw, zm int64
	var bA, zn, zo, aax, aay, aaz, aaA, aaB, zp, aaC, aaD, aaE, aaF, zq, aaG, hN int64
	var aaH, aaI, aaJ, hO, hP, aaK, aaL, aaM, hQ, dB, aaN, aaO, aaP, aaQ, aaR, hR int64
	var aaS, aaT, aaU, aaV, zr, aaW, aaX, aaY, aaZ, zs, zt, zu, zv, zw, hS, aa0 int64
	var aa1, zx, zy, zz, zA, zB, hT, aa2, aa3, zC, zD, zE, zF, zG, hU, aa4 int64
	var aa5, zH, zI, zJ, zK, zL, hV, aa6, aa7, zM, zN, zO, zP, zQ, hW, aa8 int64
	var aa9, aba, abb, abc, abd, abe, abf, zR, zS, zT, zU, zV, dC, zW, abg, abh int64
	var zX, zY, zZ, z0, z1, dD, z2, abi, abj, z3, z4, z5, z6, z7, dE, z8 int64
	var abk, abl, z9, Aa, Ab, Ac, Ad, dF, Ae, abm, abn, Af, Ag, Ah, Ai, Aj int64
	var dG, Ak, Al, abo, abp, abq, abr, abs, abt, abu, abv, abw, Am, abx, aby, abz int64
	var abA, An, Ao, Ap, Aq, Ar, hX, abB, abC, As, At, Au, Av, Aw, hY, abD int64
	var abE, Ax, Ay, Az, AA, AB, hZ, abF, abG, AC, AD, AE, AF, AG, h0, abH int64
	var abI, AH, AI, AJ, AK, AL, h1, abJ, abK, abL, abM, abN, abO, abP, abQ, AM int64
	var AN, abR, abS, AO, abT, abU, AP, bB, AQ, AR, abV, abW, abX, abY, abZ, AS int64
	var ab0, ab1, ab2, ab3, ab4, AT, h2, ab5, ab6, ab7, h3, ab8, ab9, AU, aca, acb int64
	var h4, h5, acc, acd, ace, h6, AV, acf, acg, ach, aci, acj, h7, ack, acl, acm int64
	var h8, dH, acn, aco, acp, acq, acr, h9, acs, act, acu, acv, AW, acw, acx, AX int64
	var AY, AZ, A0, A1, ia, acy, acz, A2, A3, A4, A5, A6, ib, acA, acB, A7 int64
	var A8, A9, Ba, Bb, ic, acC, acD, Bc, Bd, Be, Bf, Bg, id, acE, acF, Bh int64
	var Bi, Bj, Bk, Bl, ie, acG, acH, acI, acJ, acK, acL, acM, acN, Bm, Bn, Bo int64
	var Bp, Bq, dI, Br, acO, acP, Bs, Bt, Bu, Bv, Bw, dJ, Bx, acQ, acR, By int64
	var Bz, BA, BB, BC, dK, BD, acS, acT, BE, BF, BG, BH, BI, dL, BJ, acU int64
	var acV, BK, BL, BM, BN, BO, dM, BP, BQ, acW, acX, acY, acZ, ac0, BR, ac1 int64
	var ac2, BS, BT, BU, BV, BW, ig, ac3, ac4, BX, BY, BZ, B0, B1, ih, ac5 int64
	var ac6, B2, B3, B4, B5, B6, ii, ac7, ac8, B7, B8, B9, Ca, Cb, ij, ac9 int64
	var ada, Cc, Cd, Ce, Cf, Cg, ik, adb, adc, add, ade, adf, adg, Ch, Ci, adh int64
	var adi, Cj, Ck, adj, adk, adl, adm, Cl, Cm, adn, ado, Cn, Co, adp, adq, adr int64
	var ads, Cp, Cq, adt, adu, adv, adw, Cr, Cs, adx, ady, Ct, Cu, adz, adA, adB int64
	var adC, Cv, Cw, adD, adE, adF, adG, Cx, bC, Cy, Cz, adH, adI, adJ, adK, adL int64
	var CA, adM, adN, adO, adP, CB, adQ, il, adR, adS, adT, im, adU, adV, in, adW int64
	var adX, adY, io, dN, adZ, ad0, ad1, ad2, ad3, ip, ad4, ad5, ad6, ad7, CC, ad8 int64
	var ad9, aea, aeb, CD, CE, CF, CG, CH, iq, aec, aed, CI, CJ, CK, CL, CM int64
	var ir, aee, aef, CN, CO, CP, CQ, CR, is, aeg, aeh, CS, CT, CU, CV, CW int64
	var it, aei, aej, CX, CY, CZ, C0, C1, iu, aek, ael, aem, aen, aeo, aep, aeq int64
	var aer, C2, C3, C4, C5, C6, dO, C7, aes, aet, C8, C9, Da, Db, Dc, dP int64
	var Dd, aeu, aev, De, Df, Dg, Dh, Di, dQ, Dj, aew, aex, Dk, Dl, Dm, Dn int64
	var Do, dR, Dp, aey, aez, Dq, Dr, Ds, Dt, Du, dS, Dv, Dw, aeA, aeB, aeC int64
	var aeD, aeE, Dx, aeF, aeG, Dy, Dz, DA, DB, DC, iv, aeH, aeI, DD, DE, DF int64
	var DG, DH, iw, aeJ, aeK, DI, DJ, DK, DL, DM, ix, aeL, aeM, DN, DO, DP int64
	var DQ, DR, iy, aeN, aeO, DS, DT, DU, DV, DW, iz, aeP, aeQ, aeR, aeS, aeT int64
	var aeU, DX, DY, aeV, aeW, DZ, D0, aeX, aeY, D1, D2, aeZ, ae0, D3, D4, ae1 int64
	var ae2, ae3, ae4, D5, D6, ae5, ae6, ae7, ae8, D7, D8, ae9, afa, afb, afc, afd int64
	var afe, D9, aff, afg, afh, afi, afj, Ea, Eb, afk, afl, afm, afn, Ec, Ed, Ee int64
	var afo, afp, afq, afr, Ef, Eg, Eh, afs, aft, afu, afv, Ei, Ej, Ek, afw, afx int64
	var afy, afz, El, Em, afA, afB, afC, En, afD, afE, iA, afF, afG, afH, afI, afJ int64
	var afK, Eo, afL, afM, iB, afN, afO, Ep, bD, Eq, Er, afP, afQ, afR, afS, afT int64
	var Es, afU, afV, afW, afX, afY, afZ, Et, af0, af1, Eu, af2, af3, dT, Ev, Ew int64
	var af4, af5, af6, af7, Ex, af8, af9, Ey, dU, aga, agb, agc, agd, age, iC, agf int64
	var agg, agh, agi, Ez, agj, agk, agl, agm, EA, EB, EC, ED, EE, iD, agn, ago int64
	var EF, EG, EH, EI, EJ, iE, agp, agq, EK, EL, EM, EN, EO, iF, agr, ags int64
	var EP, EQ, ER, ES, ET, iG, agt, agu, EU, EV, EW, EX, EY, iH, agv, agw int64
	var agx, agy, agz, agA, agB, agC, EZ, E0, E1, E2, E3, dV, E4, agD, agE, E5 int64
	var E6, E7, E8, E9, dW, Fa, agF, agG, Fb, Fc, Fd, Fe, Ff, dX, Fg, agH int64
	var agI, Fh, Fi, Fj, Fk, Fl, dY, Fm, agJ, agK, Fn, Fo, Fp, Fq, Fr, dZ int64
	var Fs, Ft, agL, agM, agN, agO, agP, Fu, agQ, agR, Fv, Fw, Fx, Fy, Fz, iI int64
	var agS, agT, FA, FB, FC, FD, FE, iJ, agU, agV, FF, FG, FH, FI, FJ, iK int64
	var agW, agX, FK, FL, FM, FN, FO, iL, agY, agZ, FP, FQ, FR, FS, FT, iM int64
	var ag0, ag1, ag2, ag3, ag4, ag5, FU int64
	var ag6, ag7, ag8, FV, ag9, aha, ahb, ahc, ar, ahd, FW, as, ahe, FX, at, ahf float64
	var FY, au, ahg, FZ, av, ahh, F0, w, x, y, z, A, aw, ahi, F1, ax float64
	var ahj, F2, ay, ahk, F3, az, ahl, F4, aA, ahm, F5, ahn, aho, ahp, F6, iN float64
	var ahq, ahr, aB, ahs, F7, aC, aht, F8, aD, ahu, F9, aE, ahv, Ga, aF, ahw float64
	var Gb, B, C, D, E, F, aG, ahx, Gc, aH, ahy, Gd, aI, ahz, Ge, aJ float64
	var ahA, Gf, aK, ahB, Gg, ahC, ahD, ahE, ahF, Gh, Gi, Gj, Gk, Gl, iO, ahG float64
	var aL, ahH, Gm, aM, ahI, Gn, aN, ahJ, Go, aO, ahK, Gp, aP, ahL, Gq, G float64
	var H, I, J, K, L, N, Gr, Gs, Gt, Gu, iP, ahM, ahN, ahO, Gv, Gw float64
	var Gx, Gy, iQ, Gz, GA, GB, GC, GD, iR, ahP, O, P, Q, ahQ, ahR, ahS float64
	var ahT, ahU, R, S, T, ahV, ahW, ahX, ahY, GE, ahZ, ah0, ah1, GF, GG, GH float64
	var GI, iS, GJ, GK, GL, GM, GN, iT, ah2, aQ, ah3, GO, aR, ah4, GP, aS float64
	var ah5, GQ, aT, ah6, GR, aU, ah7, GS, U, V, W, X, Y, aV, ah8, GT float64
	var aW, ah9, GU, aX, aia, GV, aY, aib, GW, aZ, aic, GX, aid, aie, aif, aig float64
	var GY, GZ, G1, G2, G3, iU, G4, G5, G6, G7, iV, G8, G9, Ha, Hb, iW float64
	var aih, Hc, Hd, He, Hf, iX, aii, a0, aij, Hg, a1, aik, Hh, a2, ail, Hi float64
	var a3, aim, Hj, a4, ain, Hk, Z, aa, ab, ac, ad, a5, aio, Hl, a6, aip float64
	var Hm, a7, aiq, Hn, a8, air, Ho, a9, ais, Hp, ait, aiu, aiv, Hq, d0, Hr float64
	var Hs, Ht, Hu, Hv, Hw, iY, Hx, Hy, Hz, HA, iZ, aiw, ba, aix, HB, bb float64
	var aiy, HC, bc, aiz, HD, bd, aiA, HE, be, aiB, HF, ae, af, ag, ah, ai float64
	var bf, aiC, HG, bg, aiD, HH, bh, aiE, HI, bi, aiF, HJ, bj, aiG, HK, aiH float64
	var aiI, aiJ, aiK, aiL, aiM, aiN, HL, HM, HN, HO, i0, HP, HQ, HR, HS, i1 float64
	var aiO, aiP, aiQ, aiR, aiS, aiT, aiU, aiV, bk, aiW, HT, bl, aiX, HU, bm, aiY float64
	var HV, bn, aiZ, HW, bo, ai0, HX, aj, ak, al, am, an, bp, ai1, HY, bq float64
	var ai2, HZ, br, ai3, H0, bs, ai4, H1, bt, ai5, H2 float64
	_ = JM
	H3 = m.G0
	b = H3 - 12704
	m.G0 = b
	if 33030144 <= uint32(b+10640) {
		goto a6
	}
	H4 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(H4-(b+10640)) < 131073 {
		goto a6
	}
	Fn390(m, b+10640)
	a = m.M
	H5 = m.ExcPending
	if H5 != 0 {
		goto a
	}
a6:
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
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n|128 != 195 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[37]))
	ag6 = *(*float64)(unsafe.Add(a, uint32(l3)))
	c = o + base.I32_trunc_sat_f64_u(ag6)
	d1 = *(*int32)(unsafe.Add(a, uint32(c)))
	switch d1 + -3 {
	case 0:
		goto hk
	case 1:
		goto hl
	case 2:
		goto hm
	case 3:
		goto hn
	case 4:
		goto ho
	case 5:
		goto hp
	case 6:
		goto hq
	case 7:
		goto hr
	case 8:
		goto hs
	case 9:
		goto ht
	case 10:
		goto a7
	case 11:
		goto hu
	case 12:
		goto hv
	default:
	case 18:
		goto D
	case 20:
		goto a8
	case 21:
		goto hw
	case 22:
		goto hx
	case 27:
		goto hy
	}
b:
	Q4 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Q4 != 72 {
		goto hz
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = 1
	Q5 = *(*int32)(unsafe.Add(a, _consts[37]))
	aiH = *(*float64)(unsafe.Add(a, uint32(l3)))
	Q6 = *(*int32)(unsafe.Add(a, uint32(Q5+base.I32_trunc_sat_f64_u(aiH))))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = base.F64_convert_i32_u(Q6)
hA:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = 4611686018427387904
	D9 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = D9
	aff = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	if aff != D9 {
		goto hB
	}
	aiI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	if base.F64_gt(aiI, float64(2)) != 0 {
		goto a9
	}
E:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = base.F64_convert_i32_u(l1)
	gC = *(*int32)(unsafe.Add(a, _consts[37]))
	qD = gC + l1
	Em = int64(*(*uint8)(unsafe.Add(a, uint32(qD)+240)))
	aiN = *(*float64)(unsafe.Add(a, uint32(qD)+232))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aiN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Em
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = Em
	afA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = afA
	afB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = afB
	afC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = afC
	Fn1157(m, b+10576, b+640, b+624)
	a = m.M
	Rq = m.ExcPending
	if Rq != 0 {
		goto a
	}
	En = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	if 1 < uint64(En+-1) {
		goto hC
	}
	HL = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	HM = float64(0)
	if base.F64_gt(HL, HM)|base.F64_lt(HL, HM) != 1 {
		goto F
	}
ba:
	afH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = afH
	afI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(l3))) = afI
	afJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = afJ
	afK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = afK
	Fn215(m, b+7680, l1, b+592)
	a = m.M
	Ru = m.ExcPending
	if Ru != 0 {
		goto a
	}
	Eo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	if 1 < uint64(Eo+-1) {
		goto hD
	}
	HP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	HQ = float64(0)
	if base.F64_gt(HP, HQ)|base.F64_lt(HP, HQ) == 1 {
		goto bb
	}
c:
	FU = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = FU
	*(*int64)(unsafe.Add(a, uint32(l0))) = FU
	m.G0 = b + 12704
	return
a:
	return
bc:
	Fn1758(m, 42, 68032)
	a = m.M
	SU = m.ExcPending
	if SU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
hE:
	DX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = DX
	DY = 4680279601082007552
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = DY
	aeV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = aeV
	aeW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = aeW
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = DY
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = DX
	QY = Fn1850(m, b+1712, b+1696)
	a = m.M
	if QY != 0 {
		goto hF
	}
	DZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = DZ
	D0 = 4680280700593635328
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = D0
	aeX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = aeX
	aeY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = aeY
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = D0
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = DZ
	QZ = Fn1850(m, b+1632, b+1616)
	a = m.M
	if QZ != 0 {
		goto hG
	}
	D1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = D1
	D2 = 4680281800105263104
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = D2
	aeZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = aeZ
	ae0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = ae0
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = D2
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = D1
	Q0 = Fn1850(m, b+1552, b+1536)
	a = m.M
	if Q0 == 0 {
		goto b
	}
	D3 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = D3
	D4 = 4680374708837810176
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = D4
	ae1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = ae1
	ae2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = ae2
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = D4
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = D3
	ae3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = ae3
	ae4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = ae4
	Fn218(m, b+12688, l1, b+1520, b+1504, b+1488)
	a = m.M
	Q1 = m.ExcPending
	if Q1 != 0 {
		goto a
	}
	goto c
bd:
	fW = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if fW != 33 {
		goto hH
	}
	adF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = adF
	adG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = adG
	PY = 0
	PZ = m.G0
	k = PZ - 48
	m.G0 = k
	o7 = *(*int32)(unsafe.Add(a, _consts[37]))
	ait = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	fX = o7 + base.I32_trunc_sat_f64_u(ait)
	P0 = *(*int32)(unsafe.Add(a, uint32(fX)))
	if P0 == PY {
		goto hI
	}
	P1 = *(*int32)(unsafe.Add(a, uint32(fX)+8))
	if P1 != 0 {
		goto hJ
	}
hI:
	Cx = 0
	*(*int64)(unsafe.Add(a, uint32(k)+40)) = Cx
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = Cx
h:
	Cz = *(*int64)(unsafe.Add(a, uint32(k)+40))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = Cz
	adH = *(*int64)(unsafe.Add(a, uint32(k)+32))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = adH
	o8 = base.I32_wrap_i64(Cz)
	if o8 == 33 {
		goto hK
	}
	if o8 != 6 {
		goto hL
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = 4665131079630323712
be:
	m.G0 = k + 48
	adK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = adK
	adL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = adL
	o9 = 7648
	pa = 8
	CA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	if CA&-129 == 67 {
		goto hM
	}
	bR = 0
i:
	d0 = base.F64_convert_i32_s(bR)
hN:
	CB = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = CB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = CB
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d0
	adQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = adQ
	Hr = float64(0)
	if base.F64_gt(d0, Hr)|base.F64_lt(d0, Hr) != 0 {
		goto hO
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 2
	if fW == 5 {
		goto hP
	}
	Hs = float64(0)
hQ:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = Hs
hO:
	il = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = il
	adR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = adR
	if 1 < uint64(il+-1) {
		goto hR
	}
	Ht = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	Hu = float64(0)
	if base.F64_gt(Ht, Hu)|base.F64_lt(Ht, Hu) != 1 {
		goto G
	}
bf:
	in = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = in
	adW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = adW
	if 1 < uint64(in+-1) {
		goto hS
	}
	Hx = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	Hy = float64(0)
	if base.F64_gt(Hx, Hy)|base.F64_lt(Hx, Hy) != 1 {
		goto H
	}
	goto c
hT:
	Cv = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = Cv
	Cw = 4680312586430840832
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = Cw
	adD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = adD
	adE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = adE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = Cw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = Cv
	PX = Fn1850(m, b+6368, b+6352)
	a = m.M
	if PX == 0 {
		goto b
	}
	goto bd
hU:
	Ct = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = Ct
	Cu = 4680353818116882432
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = Cu
	adz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = adz
	adA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = adA
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = Cu
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = Ct
	adB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = adB
	adC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = adC
	Fn218(m, b+12688, l1, b+928, b+912, b+896)
	a = m.M
	PW = m.ExcPending
	if PW != 0 {
		goto a
	}
	goto c
bg:
	Fn1758(m, 42, 68032)
	a = m.M
	PV = m.ExcPending
	if PV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	Fn1758(m, 42, 68032)
	a = m.M
	PU = m.ExcPending
	if PU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	Fn1758(m, 42, 68032)
	a = m.M
	PT = m.ExcPending
	if PT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	Fn1758(m, 42, 68032)
	a = m.M
	PS = m.ExcPending
	if PS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	Fn1758(m, 42, 68032)
	a = m.M
	PR = m.ExcPending
	if PR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
hV:
	Cr = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = Cr
	Cs = 4680271904500613120
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = Cs
	adx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = adx
	ady = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ady
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = Cs
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = Cr
	PQ = Fn1850(m, b+960, b+944)
	a = m.M
	if PQ != 0 {
		goto hU
	}
	goto b
hW:
	Cp = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = Cp
	Cq = 4680375808349437952
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = Cq
	adt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = adt
	adu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = adu
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = Cq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = Cp
	adv = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = adv
	adw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = adw
	Fn218(m, b+12688, l1, b+6272, b+6256, b+6240)
	a = m.M
	PP = m.ExcPending
	if PP != 0 {
		goto a
	}
	goto c
hX:
	Cl = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = Cl
	Cm = 4680320283012235264
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = Cm
	adn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = adn
	ado = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = ado
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = Cm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = Cl
	PN = Fn1850(m, b+6896, b+6880)
	a = m.M
	if PN == 0 {
		goto b
	}
	Cn = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = Cn
	Co = 4680373609326182400
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = Co
	adp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = adp
	adq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = adq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = Co
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = Cn
	adr = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = adr
	ads = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = ads
	Fn218(m, b+12688, l1, b+6864, b+6848, b+6832)
	a = m.M
	PO = m.ExcPending
	if PO != 0 {
		goto a
	}
	goto c
hY:
	Cj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = Cj
	Ck = 4680368111768043520
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = Ck
	adj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = adj
	adk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = adk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = Ck
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = Cj
	adl = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = adl
	adm = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = adm
	Fn218(m, b+12688, l1, b+7056, b+7040, b+7024)
	a = m.M
	PM = m.ExcPending
	if PM != 0 {
		goto a
	}
	goto c
hZ:
	Ch = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = Ch
	Ci = 4680303790337818624
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = Ci
	adh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = adh
	adi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = adi
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = Ci
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = Ch
	PL = Fn1850(m, b+6144, b+6128)
	a = m.M
	if PL == 0 {
		goto b
	}
	goto bd
j:
	AO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	n8 = base.I32_wrap_i64(AO)
	if n8 != 33 {
		goto h0
	}
	abT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = abT
	abU = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = abU
	OE = 0
	OF = m.G0
	j = OF - 48
	m.G0 = j
	n9 = *(*int32)(unsafe.Add(a, _consts[37]))
	aid = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	fB = n9 + base.I32_trunc_sat_f64_u(aid)
	OG = *(*int32)(unsafe.Add(a, uint32(fB)))
	if OG == OE {
		goto h1
	}
	OH = *(*int32)(unsafe.Add(a, uint32(fB)+8))
	if OH != 0 {
		goto h2
	}
h1:
	AP = 0
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = AP
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = AP
k:
	AR = *(*int64)(unsafe.Add(a, uint32(j)+40))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = AR
	abV = *(*int64)(unsafe.Add(a, uint32(j)+32))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = abV
	oa = base.I32_wrap_i64(AR)
	if oa == 33 {
		goto h3
	}
	if oa != 6 {
		goto h4
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = 4665131079630323712
bl:
	m.G0 = j + 48
	abY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = abY
	abZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = abZ
	ob = 7648
	oc = 8
	AS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
	if AS&-129 == 67 {
		goto h5
	}
	bQ = 0
l:
	od = base.B2i32(bQ == 0)
h6:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = base.F64_convert_i32_u(od)
	ab4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ab4
	AT = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = AT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = AT
	aig = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	if base.F64_eq(aig, float64(0)) != 0 {
		goto h7
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 2
	if AO&4294967295 != 5 {
		goto h8
	}
	GY = float64(0)
h9:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = GY
h7:
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = h2
	ab5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = ab5
	if 1 < uint64(h2+-1) {
		goto ia
	}
	GZ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	G1 = float64(0)
	if base.F64_gt(GZ, G1)|base.F64_lt(GZ, G1) == 1 {
		goto bm
	}
I:
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h5
	acc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = acc
	if 1 < uint64(h5+-1) {
		goto ib
	}
	G8 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	G9 = float64(0)
	if base.F64_gt(G8, G9)|base.F64_lt(G8, G9) == 1 {
		goto bn
	}
J:
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = h7
	ack = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ack
	if 1 < uint64(h7+-1) {
		goto ic
	}
	Hc = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	Hd = float64(0)
	if base.F64_gt(Hc, Hd)|base.F64_lt(Hc, Hd) == 1 {
		goto bo
	}
	goto c
id:
	AM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = AM
	AN = 4680299392291307520
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = AN
	abR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = abR
	abS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = abS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = AN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = AM
	OD = Fn1850(m, b+5456, b+5440)
	a = m.M
	if OD == 0 {
		goto b
	}
	goto j
bp:
	yM = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = yM
	yN = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = yN
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = yN
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = yM
	ZS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = ZS
	ZT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = ZT
	bM = b + 3792
	bG = b + 3776
	Ng = m.G0
	ap = Ng - 32
	m.G0 = ap
	yO = *(*int64)(unsafe.Add(a, uint32(bM)+8))
	if yO != 1 {
		goto ie
	}
	ZU = *(*int64)(unsafe.Add(a, uint32(bG)+8))
	ahQ = *(*float64)(unsafe.Add(a, uint32(bM)))
	ahR = *(*float64)(unsafe.Add(a, uint32(bG)))
	cp = base.B2i32(ZU == 1) & base.F64_eq(ahQ, ahR)
K:
	m.G0 = ap + 32
	if cp == 0 {
		goto ig
	}
	Ni = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if Ni != 72 {
		goto ih
	}
	ahU = *(*float64)(unsafe.Add(a, uint32(l2)))
	Nj = *(*int32)(unsafe.Add(a, uint32(o+base.I32_trunc_sat_f64_u(ahU))+12))
	if Nj == 0 {
		goto ii
	}
	ZZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ZZ
	Z0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = Z0
	Z1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = Z1
	Z2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = Z2
	Fn1867(m, b+10560, b+3664, 68168, 1087752)
	a = m.M
	Nk = m.ExcPending
	if Nk != 0 {
		goto a
	}
	dw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = dw
	yP = 4680366462500601856
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = yP
	yQ = 4679787019872763904
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = yQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = dw
	yR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = yR
	yS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = yS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = yR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = yS
	Z3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	Z4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = yQ
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = Z4
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = Z3
	Z5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = Z5
	Z6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = Z6
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = yP
	Fn1696(m, b+10592, b+3648, b+3632, b+3616, b+3600, b+3584)
	a = m.M
	Nl = m.ExcPending
	if Nl != 0 {
		goto a
	}
ij:
	aac = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aac
	aad = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = aad
	goto c
ik:
	yK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = yK
	yL = 4680302690826190848
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = yL
	ZQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = ZQ
	ZR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = ZR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = yL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = yK
	Nf = Fn1850(m, b+5616, b+5600)
	a = m.M
	if Nf == 0 {
		goto b
	}
	goto bp
d:
	hH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = hH
	Y8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = Y8
	if 1 < uint64(hH+-1) {
		goto il
	}
	Gr = *(*float64)(unsafe.Add(a, uint32(l4)))
	Gs = float64(0)
	if base.F64_gt(Gr, Gs)|base.F64_lt(Gr, Gs) == 1 {
		goto bq
	}
L:
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = hJ
	Zn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = Zn
	if 1 < uint64(hJ+-1) {
		goto im
	}
	Gv = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	Gw = float64(0)
	if base.F64_gt(Gv, Gw)|base.F64_lt(Gv, Gw) == 1 {
		goto br
	}
M:
	hL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = hL
	Zq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = Zq
	if 1 < uint64(hL+-1) {
		goto in
	}
	GA = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	GB = float64(0)
	if base.F64_gt(GA, GB)|base.F64_lt(GA, GB) == 1 {
		goto bs
	}
	goto c
io:
	x9 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = x9
	ya = 4680285098640146432
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = ya
	Y6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = Y6
	Y7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = Y7
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = ya
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = x9
	MC = Fn1850(m, b+2864, b+2848)
	a = m.M
	if MC == 0 {
		goto b
	}
	goto d
e:
	wX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	lj = base.I32_wrap_i64(wX)
	if lj != 33 {
		goto ip
	}
	X3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = X3
	X4 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = X4
	LI = 0
	LJ = m.G0
	g = LJ - 48
	m.G0 = g
	lk = *(*int32)(unsafe.Add(a, _consts[37]))
	ahC = *(*float64)(unsafe.Add(a, uint32(b+2656)))
	eI = lk + base.I32_trunc_sat_f64_u(ahC)
	LK = *(*int32)(unsafe.Add(a, uint32(eI)))
	if LK == LI {
		goto iq
	}
	LL = *(*int32)(unsafe.Add(a, uint32(eI)+8))
	if LL != 0 {
		goto ir
	}
iq:
	wY = 0
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = wY
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = wY
m:
	w0 = *(*int64)(unsafe.Add(a, uint32(g)+40))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = w0
	X5 = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = X5
	ll = base.I32_wrap_i64(w0)
	if ll == 33 {
		goto is
	}
	if ll != 6 {
		goto it
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = 4665131079630323712
bt:
	m.G0 = g + 48
	X8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = X8
	X9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = X9
	lm = b + 2640
	ln = 7648
	lo = 8
	w1 = *(*int64)(unsafe.Add(a, uint32(lm)+8))
	if w1&-129 == 67 {
		goto iu
	}
	bK = 0
n:
	lp = base.B2i32(bK == 0)
iv:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = base.F64_convert_i32_u(lp)
	Ye = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = Ye
	w2 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = w2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = w2
	ahF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	if base.F64_eq(ahF, float64(0)) != 0 {
		goto iw
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 2
	if wX&4294967295 != 5 {
		goto ix
	}
	Gh = float64(0)
iy:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = Gh
iw:
	hx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = hx
	Yf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = Yf
	if 1 < uint64(hx+-1) {
		goto iz
	}
	Gi = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	Gj = float64(0)
	if base.F64_gt(Gi, Gj)|base.F64_lt(Gi, Gj) == 1 {
		goto bu
	}
	goto c
iA:
	wV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = wV
	wW = 4680276302547124224
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = wW
	X1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = X1
	X2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = X2
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = wW
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = wV
	LH = Fn1850(m, b+2688, b+2672)
	a = m.M
	if LH == 0 {
		goto b
	}
	goto e
iB:
	vp = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = vp
	vq = 4680275203035496448
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = vq
	WI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = WI
	WJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = WJ
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = vq
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = vp
	KL = Fn1850(m, b+2272, b+2256)
	a = m.M
	if KL == 0 {
		goto hE
	}
	vr = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	bF = base.I32_wrap_i64(vr)
	if bF != 33 {
		goto iC
	}
	WK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = WK
	WL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = WL
	KM = 0
	KN = m.G0
	f = KN - 48
	m.G0 = f
	kh = *(*int32)(unsafe.Add(a, _consts[37]))
	ahn = *(*float64)(unsafe.Add(a, uint32(b+2240)))
	eo = kh + base.I32_trunc_sat_f64_u(ahn)
	KO = *(*int32)(unsafe.Add(a, uint32(eo)))
	if KO == KM {
		goto iD
	}
	KP = *(*int32)(unsafe.Add(a, uint32(eo)+8))
	if KP != 0 {
		goto iE
	}
iD:
	vs = 0
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = vs
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = vs
o:
	vu = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = vu
	WM = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = WM
	ki = base.I32_wrap_i64(vu)
	if ki == 33 {
		goto iF
	}
	if ki != 6 {
		goto iG
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = 4665131079630323712
bv:
	m.G0 = f + 48
	WP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = WP
	WQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = WQ
	kj = b + 2224
	kk = 7648
	kl = 8
	vv = *(*int64)(unsafe.Add(a, uint32(kj)+8))
	if vv&-129 == 67 {
		goto iH
	}
	bJ = 0
p:
	iN = base.F64_convert_i32_s(bJ)
iI:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = iN
	if base.F64_ne(iN, float64(0)) != 0 {
		goto c
	}
	if vr&4294967295 == 5 {
		goto c
	}
	if bF == 2 {
		goto c
	}
	if bF < 6 {
		goto N
	}
	ahq = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.B2i32(bF == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ahq) == 0) != 0 {
		goto N
	}
	if bF|128 == 195 {
		goto N
	}
	vw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = vw
	vx = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = vx
	WV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = WV
	WW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = WW
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = vx
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = vw
	Fn795(m, b+10624, b+2208, b+2192)
	a = m.M
	KU = m.ExcPending
	if KU != 0 {
		goto a
	}
iJ:
	vy = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138]))) = vy
	vz = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139]))) = vz
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = vz
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = vy
	WZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = WZ
	W0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = W0
	Fn740(m, b+10608, b+2176, b+2160)
	a = m.M
	KV = m.ExcPending
	if KV != 0 {
		goto a
	}
	W1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = W1
	W2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = W2
	Fn216(m, l4, l1, b+2144)
	a = m.M
	KW = m.ExcPending
	if KW != 0 {
		goto a
	}
	de = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = de
	W3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = W3
	if de == 0 {
		goto bj
	}
	ahr = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	km = base.I32_trunc_sat_f64_u(ahr)
	if de != 7 {
		goto iK
	}
	if km == 0 {
		goto bj
	}
iK:
	W4 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = W4
	W5 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = W5
	Fn252(m, b+12688, l1, b+2128)
	a = m.M
	KX = m.ExcPending
	if KX != 0 {
		goto a
	}
	W6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = W6
	W7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = W7
	df = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = df
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = 4679787019872763904
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = df
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = 4680367012256415744
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = df
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = 4680348320558743552
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = df
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = 4680353268361068544
	if base.I32_wrap_i64(de) != 72 {
		goto iL
	}
	KY = *(*int32)(unsafe.Add(a, uint32(o+km)+12))
	if KY == 0 {
		goto iM
	}
	W8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = W8
	W9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = W9
	Fn1867(m, b+10480, b+1968, 68168, 1087536)
	a = m.M
	KZ = m.ExcPending
	if KZ != 0 {
		goto a
	}
	vA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140]))) = vA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[141]))) = vA
	Xa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = Xa
	Xb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = Xb
	Xc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = Xc
	Xd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = Xd
	b0 = b + 1952
	vB = *(*int64)(unsafe.Add(a, uint32(b0)+8))
	vC = vB + -1
	if 3 < uint64(vC) {
		goto bw
	}
	switch base.I32_wrap_i64(vC) {
	default:
	case 1, 2:
		goto bw
	case 3:
		goto iN
	}
	vD = *(*int64)(unsafe.Add(a, uint32(b0)))
	if 18444492273895866367 < uint64(vD) {
		goto iO
	}
	vE = vD
iP:
	hn = vE
bx:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142]))) = hn
	Xe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = Xe
	Xf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = Xf
	b1 = b + 1936
	vG = *(*int64)(unsafe.Add(a, uint32(b1)+8))
	vH = vG + -1
	if 3 < uint64(vH) {
		goto by
	}
	switch base.I32_wrap_i64(vH) {
	default:
	case 1, 2:
		goto by
	case 3:
		goto iQ
	}
	vI = *(*int64)(unsafe.Add(a, uint32(b1)))
	if 18444492273895866367 < uint64(vI) {
		goto iR
	}
	vJ = vI
iS:
	ho = vJ
bz:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = ho
	Xg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = Xg
	Xh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = Xh
	b2 = b + 1920
	vL = *(*int64)(unsafe.Add(a, uint32(b2)+8))
	vM = vL + -1
	if 3 < uint64(vM) {
		goto bA
	}
	switch base.I32_wrap_i64(vM) {
	default:
	case 1, 2:
		goto bA
	case 3:
		goto iT
	}
	vN = *(*int64)(unsafe.Add(a, uint32(b2)))
	if 18444492273895866367 < uint64(vN) {
		goto iU
	}
	vO = vN
iV:
	hp = vO
bB:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144]))) = hp
	Xi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = Xi
	Xj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = Xj
	b3 = b + 1904
	vQ = *(*int64)(unsafe.Add(a, uint32(b3)+8))
	vR = vQ + -1
	if 3 < uint64(vR) {
		goto bC
	}
	switch base.I32_wrap_i64(vR) {
	default:
	case 1, 2:
		goto bC
	case 3:
		goto iW
	}
	vS = *(*int64)(unsafe.Add(a, uint32(b3)))
	if 18444492273895866367 < uint64(vS) {
		goto iX
	}
	vT = vS
iY:
	hq = vT
bD:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = hq
	Xk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = Xk
	Xl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = Xl
	b4 = b + 1888
	vV = *(*int64)(unsafe.Add(a, uint32(b4)+8))
	vW = vV + -1
	if 3 < uint64(vW) {
		goto bE
	}
	switch base.I32_wrap_i64(vW) {
	default:
	case 1, 2:
		goto bE
	case 3:
		goto iZ
	}
	vX = *(*int64)(unsafe.Add(a, uint32(b4)))
	if 18444492273895866367 < uint64(vX) {
		goto i0
	}
	vY = vX
i1:
	hr = vY
bF:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = hr
	Xm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = Xm
	Xn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = Xn
	Xo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	Xp = *(*int64)(unsafe.Add(a, uint32(l2)))
	Xq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = Xq
	Xr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = Xr
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = Xp
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = Xo
	Fn1195(m, b+10512, b+1872, b+1856, b+1840, 5, b+8904)
	a = m.M
	La = m.ExcPending
	if La != 0 {
		goto a
	}
	goto c
O:
	Wy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = Wy
	Wz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = Wz
	WA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = WA
	WB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = WB
	Fn1178(m, b+10608, b+1440)
	a = m.M
	KJ = m.ExcPending
	if KJ != 0 {
		goto a
	}
	WC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = WC
	WD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = WD
	WE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = WE
	WF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = WF
	WG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = WG
	WH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = WH
	Fn219(m, b+12688, b+1424, b+1408, b+1392)
	a = m.M
	KK = m.ExcPending
	if KK != 0 {
		goto a
	}
	goto c
i2:
	vn = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147]))) = vn
	vo = 4680274103523868672
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148]))) = vo
	Ww = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = Ww
	Wx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = Wx
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = vo
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = vn
	KI = Fn1850(m, b+1472, b+1456)
	a = m.M
	if KI == 0 {
		goto b
	}
	goto O
P:
	hb = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if hb == 0 {
		goto c
	}
	ag8 = *(*float64)(unsafe.Add(a, uint32(l4)))
	jk = base.I32_trunc_sat_f64_u(ag8)
	if hb != 7 {
		goto i3
	}
	if jk == 0 {
		goto c
	}
i3:
	ao = base.I32_wrap_i64(hb)
	if ao == 33 {
		goto i4
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = 2
	JM = base.B2i32(ao == 6)
	if ao == 6 {
		goto i5
	}
	FV = float64(0)
i6:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = FV
	if ao == 6 {
		goto c
	}
	switch ao + -2 {
	case 0, 3:
		goto c
	default:
	}
	if ao < 6 {
		goto Q
	}
	if jk != 0 {
		goto i7
	}
	if ao == 7 {
		goto Q
	}
i7:
	if ao|128 == 195 {
		goto Q
	}
i8:
	tY = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = tY
	tZ = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = tZ
	Vq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = Vq
	Vr = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = Vr
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153]))) = tZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154]))) = tY
	Fn795(m, b+10624, b+4592, b+4576)
	a = m.M
	JV = m.ExcPending
	if JV != 0 {
		goto a
	}
i9:
	t0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = t0
	t1 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = t1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = t1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = t0
	Vu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = Vu
	Vv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = Vv
	Fn740(m, b+10608, b+4560, b+4544)
	a = m.M
	JW = m.ExcPending
	if JW != 0 {
		goto a
	}
	Vw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = Vw
	Vx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = Vx
	Fn216(m, l4, l1, b+4528)
	a = m.M
	JX = m.ExcPending
	if JX != 0 {
		goto a
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c8
	Vy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = Vy
	if c8 == 0 {
		goto bk
	}
	ahc = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	jp = base.I32_trunc_sat_f64_u(ahc)
	if c8 != 7 {
		goto ja
	}
	if jp == 0 {
		goto bk
	}
ja:
	Vz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = Vz
	VA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = VA
	VB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = VB
	VC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = VC
	Fn252(m, b+10592, l1, b+4512)
	a = m.M
	JY = m.ExcPending
	if JY != 0 {
		goto a
	}
	hc = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = hc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = 4679787019872763904
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = hc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = 4680348320558743552
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = hc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = 4680353268361068544
	if base.I32_wrap_i64(c8) != 72 {
		goto jb
	}
	JZ = *(*int32)(unsafe.Add(a, uint32(o+jp)+12))
	if JZ == 0 {
		goto jc
	}
	VD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = VD
	VE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = VE
	Fn1867(m, b+10480, b+4352, 68168, 1087392)
	a = m.M
	J0 = m.ExcPending
	if J0 != 0 {
		goto a
	}
	t2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = t2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = t2
	VF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = VF
	VG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = VG
	VH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = VH
	VI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = VI
	t3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170])))
	t4 = t3 + -1
	if 3 < uint64(t4) {
		goto bG
	}
	switch base.I32_wrap_i64(t4) {
	default:
	case 1, 2:
		goto bG
	case 3:
		goto jd
	}
	t5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169])))
	if 18444492273895866367 < uint64(t5) {
		goto je
	}
	t6 = t5
jf:
	hd = t6
bH:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = hd
	VJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = VJ
	VK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = VK
	t8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	t9 = t8 + -1
	if 3 < uint64(t9) {
		goto bI
	}
	switch base.I32_wrap_i64(t9) {
	default:
	case 1, 2:
		goto bI
	case 3:
		goto jg
	}
	ua = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	if 18444492273895866367 < uint64(ua) {
		goto jh
	}
	ub = ua
ji:
	he = ub
bJ:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = he
	VL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = VL
	VM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = VM
	ud = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	ue = ud + -1
	if 3 < uint64(ue) {
		goto bK
	}
	switch base.I32_wrap_i64(ue) {
	default:
	case 1, 2:
		goto bK
	case 3:
		goto jj
	}
	uf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	if 18444492273895866367 < uint64(uf) {
		goto jk
	}
	ug = uf
jl:
	hf = ug
bL:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = hf
	VN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = VN
	VO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179]))) = VO
	ui = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179])))
	uj = ui + -1
	if 3 < uint64(uj) {
		goto bM
	}
	switch base.I32_wrap_i64(uj) {
	default:
	case 1, 2:
		goto bM
	case 3:
		goto jm
	}
	uk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178])))
	if 18444492273895866367 < uint64(uk) {
		goto jn
	}
	ul = uk
jo:
	hg = ul
bN:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[180]))) = hg
	VP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181]))) = VP
	VQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182]))) = VQ
	un = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182])))
	uo = un + -1
	if 3 < uint64(uo) {
		goto bO
	}
	switch base.I32_wrap_i64(uo) {
	default:
	case 1, 2:
		goto bO
	case 3:
		goto jp
	}
	up = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181])))
	if 18444492273895866367 < uint64(up) {
		goto jq
	}
	uq = up
jr:
	hh = uq
bP:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183]))) = hh
	VR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184]))) = VR
	VS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[185]))) = VS
	VT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	VU = *(*int64)(unsafe.Add(a, uint32(l2)))
	VV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[186]))) = VV
	VW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[187]))) = VW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[188]))) = VU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[189]))) = VT
	Fn1195(m, b+10512, b+4256, b+4240, b+4224, 5, b+9080)
	a = m.M
	Kb = m.ExcPending
	if Kb != 0 {
		goto a
	}
	goto c
bQ:
	Vd = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[190]))) = Vd
	Ve = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191]))) = Ve
	bX = 0
	tT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[190])))
	if tT&-129 == 67 {
		goto js
	}
	bI = 0
q:
	if bI != 0 {
		goto c
	}
	goto P
jt:
	tR = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192]))) = tR
	tS = 4680296643512238080
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193]))) = tS
	Vb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[194]))) = Vb
	Vc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[195]))) = Vc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[196]))) = tS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[197]))) = tR
	JH = Fn1850(m, b+4672, b+4656)
	a = m.M
	if JH == 0 {
		goto b
	}
	goto bQ
ju:
	tP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[198]))) = tP
	tQ = 4679635837023944704
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[199]))) = tQ
	U5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[200]))) = U5
	U6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[201]))) = U6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[202]))) = tQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[203]))) = tP
	JF = Fn1850(m, b+6432, b+6416)
	a = m.M
	if JF == 0 {
		goto hT
	}
	U7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = U7
	U8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = U8
	U9 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = U9
	Va = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[207]))) = Va
	Fn46(m, b+12688, l1, b+6400, b+6384)
	a = m.M
	JG = m.ExcPending
	if JG != 0 {
		goto a
	}
	goto c
g:
	UZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = UZ
	U0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = U0
	U1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = U1
	U2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = U2
	U3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = U3
	U4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = U4
	Fn218(m, b+12688, l1, b+4064, b+4048, b+4032)
	a = m.M
	JE = m.ExcPending
	if JE != 0 {
		goto a
	}
	goto c
jv:
	tN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208]))) = tN
	tO = 4680296093756424192
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[209]))) = tO
	UX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[210]))) = UX
	UY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[211]))) = UY
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = tO
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = tN
	JD = Fn1850(m, b+4096, b+4080)
	a = m.M
	if JD == 0 {
		goto b
	}
	goto g
jw:
	tJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[212]))) = tJ
	tK = 4680282899616890880
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[213]))) = tK
	UR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = UR
	US = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = US
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = tK
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = tJ
	JB = Fn1850(m, b+2800, b+2784)
	a = m.M
	if JB == 0 {
		goto b
	}
	tL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[214]))) = tL
	tM = 4680354917628510208
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215]))) = tM
	UT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = UT
	UU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = UU
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = tM
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = tL
	UV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = UV
	UW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = UW
	Fn218(m, b+12688, l1, b+2768, b+2752, b+2736)
	a = m.M
	JC = m.ExcPending
	if JC != 0 {
		goto a
	}
	goto c
D:
	if n != 195 {
		goto jx
	}
	Jy = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	jj = Jy
jy:
	if jj != 100 {
		goto b
	}
	tH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[216]))) = tH
	tI = 4680346121535488000
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[217]))) = tI
	UP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[218]))) = UP
	UQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[219]))) = UQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[220]))) = tI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[221]))) = tH
	JA = Fn1850(m, b+7440, b+7424)
	a = m.M
	if JA != 0 {
		goto d
	}
	goto b
a8:
	if n != 195 {
		goto jz
	}
	Jv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	ji = Jv
jA:
	if ji != 100 {
		goto jB
	}
	tF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[222]))) = tF
	tG = 4680343922512232448
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[223]))) = tG
	UN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[224]))) = UN
	UO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[225]))) = UO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[226]))) = tG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = tF
	Jx = Fn1850(m, b+7472, b+7456)
	a = m.M
	if Jx != 0 {
		goto d
	}
jB:
	if d1 != 21 {
		goto b
	}
	goto D
a7:
	if n != 195 {
		goto jC
	}
	Js = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	jh = Js
jD:
	if jh != 112 {
		goto b
	}
	tD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = tD
	tE = 4680342273244790784
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = tE
	UL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = UL
	UM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = UM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = tE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = tD
	Ju = Fn1850(m, b+7408, b+7392)
	a = m.M
	if Ju != 0 {
		goto e
	}
	goto b
hx:
	if n != 195 {
		goto jE
	}
	Jp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	jg = Jp
jF:
	if jg != 101 {
		goto jG
	}
	tB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = tB
	tC = 4680340074221535232
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = tC
	UJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = UJ
	UK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = UK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = tC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = tB
	Jr = Fn1850(m, b+7504, b+7488)
	a = m.M
	if Jr != 0 {
		goto e
	}
jG:
	switch d1 + -13 {
	case 0:
		goto a7
	default:
		goto b
	case 8:
		goto D
	case 10:
		goto a8
	}
hs:
	if n != 195 {
		goto jH
	}
	Jl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	jf = Jl
jI:
	switch jf&65535 + -97 {
	case 0:
		goto jJ
	default:
		goto b
	case 15:
		goto jK
	}
hv:
	if n != 195 {
		goto jL
	}
	Jh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	je = Jh
jM:
	switch je&65535 + -97 {
	case 0:
		goto jN
	default:
		goto b
	case 2:
		goto jO
	}
hw:
	if n != 195 {
		goto jP
	}
	Je = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	jd = Je
jQ:
	if jd != 115 {
		goto b
	}
	tr = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = tr
	ts = 4680332377640140800
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = ts
	Uz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[242]))) = Uz
	UA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[243]))) = UA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[244]))) = ts
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[245]))) = tr
	Jg = Fn1850(m, b+7248, b+7232)
	a = m.M
	if Jg == 0 {
		goto b
	}
	goto c
hy:
	if n != 195 {
		goto jR
	}
	Jb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	jc = Jb
jS:
	if jc != 115 {
		goto b
	}
	tp = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[246]))) = tp
	tq = 4680329628861071360
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[247]))) = tq
	Ux = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248]))) = Ux
	Uy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249]))) = Uy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[250]))) = tq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[251]))) = tp
	Jd = Fn1850(m, b+7216, b+7200)
	a = m.M
	if Jd == 0 {
		goto b
	}
	goto c
hu:
	if n != 195 {
		goto jT
	}
	I6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	jb = I6
jU:
	switch jb&65535 + -99 {
	case 0:
		goto jV
	case 1:
		goto jW
	default:
		goto b
	case 3:
		goto jX
	}
ht:
	if n != 195 {
		goto jY
	}
	I0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	i9 = I0
jZ:
	ja = i9 & 65535
	if ja == 120 {
		goto j0
	}
	if ja != 100 {
		goto b
	}
	tb = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[252]))) = tb
	tc = 4680321382523863040
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[253]))) = tc
	Uh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[254]))) = Uh
	Ui = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[255]))) = Ui
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[256]))) = tc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[257]))) = tb
	I2 = Fn1850(m, b+6928, b+6912)
	a = m.M
	if I2 == 0 {
		goto b
	}
	goto c
hr:
	if n != 195 {
		goto j1
	}
	IV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	i8 = IV
j2:
	switch i8&65535 + -102 {
	case 0:
		goto j3
	default:
		goto b
	case 8:
		goto j4
	case 13:
		goto j5
	case 18:
		goto hX
	}
hn:
	if n != 195 {
		goto j6
	}
	IP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	i7 = IP
j7:
	switch i7&65535 + -97 {
	case 0:
		goto j8
	default:
		goto b
	case 7:
		goto j9
	case 18:
		goto ka
	}
hm:
	if n != 195 {
		goto kb
	}
	IH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	i6 = IH
kc:
	switch i6&65535 + -97 {
	case 0:
		goto kd
	default:
		goto b
	case 3:
		goto ke
	case 8:
		goto kf
	case 12:
		goto kg
	case 18:
		goto ju
	case 21:
		goto kh
	case 22:
		goto ki
	}
ho:
	if n != 195 {
		goto kj
	}
	IA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	i5 = IA
kk:
	switch i5&65535 + -99 {
	case 0:
		goto ik
	case 1:
		goto kl
	default:
		goto b
	case 15:
		goto hZ
	case 19:
		goto km
	case 21:
		goto kn
	}
hl:
	if n != 195 {
		goto ko
	}
	Ir = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	i4 = Ir
kp:
	switch i4&65535 + -99 {
	case 0:
		goto id
	default:
		goto b
	case 5:
		goto kq
	case 9:
		goto kr
	case 12:
		goto ks
	case 15:
		goto kt
	case 16:
		goto ku
	}
hk:
	if n != 195 {
		goto kv
	}
	Io = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	i3 = Io
kw:
	switch i3&65535 + -100 {
	case 0:
		goto jv
	default:
		goto b
	case 14:
		goto kx
	case 15:
		goto jt
	}
hp:
	if n != 195 {
		goto ky
	}
	Ib = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	d2 = Ib
kz:
	switch d2 + -97 {
	case 0:
		goto io
	default:
		goto b
	case 2:
		goto kA
	case 3:
		goto kB
	case 12:
		goto kC
	case 13:
		goto kD
	case 17:
		goto kE
	case 18:
		goto kF
	case 19:
		goto jw
	case 23:
		goto bR
	}
hq:
	if n != 195 {
		goto kG
	}
	H6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	i2 = H6
kH:
	switch i2&65535 + -97 {
	case 0:
		goto i2
	default:
		goto b
	case 2:
		goto hV
	case 3:
		goto iA
	case 5:
		goto kI
	case 8:
		goto kJ
	case 23:
		goto iB
	}
kG:
	H7 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	i2 = H7
	goto kH
kJ:
	rV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258]))) = rV
	rW = 4680273004012240896
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259]))) = rW
	SX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = SX
	SY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = SY
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = rW
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = rV
	H9 = Fn1850(m, b+1376, b+1360)
	a = m.M
	if H9 != 0 {
		goto c
	}
	rX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260]))) = rX
	rY = 4680278501570379776
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261]))) = rY
	SZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = SZ
	S0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = S0
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = rY
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = rX
	Ia = Fn1850(m, b+1344, b+1328)
	a = m.M
	if Ia != 0 {
		goto d
	}
	goto b
kI:
	rT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262]))) = rT
	rU = 4680277402058752000
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[263]))) = rU
	SV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = SV
	SW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = SW
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = rU
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = rT
	H8 = Fn1850(m, b+2720, b+2704)
	a = m.M
	if H8 != 0 {
		goto e
	}
	goto b
ky:
	Ic = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	d2 = Ic
	goto kz
bR:
	sh = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[264]))) = sh
	si = 4680294994244796416
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[265]))) = si
	Tj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = Tj
	Tk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = Tk
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = si
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = sh
	Im = Fn1850(m, b+2976, b+2960)
	a = m.M
	if Im == 0 {
		goto b
	}
	sj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[266]))) = sj
	sk = 4680378007372693504
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[267]))) = sk
	Tl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = Tl
	Tm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = Tm
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = sk
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = sj
	Tn = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = Tn
	To = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = To
	Fn218(m, b+12688, l1, b+2944, b+2928, b+2912)
	a = m.M
	In = m.ExcPending
	if In != 0 {
		goto a
	}
	goto c
bS:
	if d2 != 120 {
		goto b
	}
	goto bR
kB:
	sd = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268]))) = sd
	se = 4680287297663401984
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269]))) = se
	Tf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = Tf
	Tg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = Tg
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = se
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = sd
	Ik = Fn1850(m, b+3856, b+3840)
	a = m.M
	if Ik != 0 {
		goto d
	}
	sf = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[270]))) = sf
	sg = 4680293894733168640
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[271]))) = sg
	Th = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = Th
	Ti = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = Ti
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = sg
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = sf
	Il = Fn1850(m, b+3824, b+3808)
	a = m.M
	if Il != 0 {
		goto bp
	}
	goto bS
kF:
	sb = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[272]))) = sb
	sc = 4680292795221540864
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[273]))) = sc
	Td = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = Td
	Te = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = Te
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = sc
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = sb
	Ij = Fn1850(m, b+4016, b+4000)
	a = m.M
	if Ij == 0 {
		goto bS
	}
	goto d
kE:
	r5 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274]))) = r5
	r6 = 4680289496686657536
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275]))) = r6
	S7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = S7
	S8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = S8
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = r6
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = r5
	Ig = Fn1850(m, b+3984, b+3968)
	a = m.M
	if Ig != 0 {
		goto d
	}
	r7 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[276]))) = r7
	r8 = 4680290596198285312
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[277]))) = r8
	S9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = S9
	Ta = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = Ta
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = r8
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = r7
	Ih = Fn1850(m, b+3952, b+3936)
	a = m.M
	if Ih != 0 {
		goto d
	}
	r9 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[278]))) = r9
	sa = 4680291695709913088
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[279]))) = sa
	Tb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = Tb
	Tc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = Tc
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = sa
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = r9
	Ii = Fn1850(m, b+3920, b+3904)
	a = m.M
	if Ii != 0 {
		goto d
	}
	goto b
kD:
	r3 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280]))) = r3
	r4 = 4680288397175029760
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281]))) = r4
	S5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = S5
	S6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = S6
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = r4
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = r3
	If = Fn1850(m, b+3888, b+3872)
	a = m.M
	if If != 0 {
		goto d
	}
	goto b
kA:
	r1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[282]))) = r1
	r2 = 4680286198151774208
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[283]))) = r2
	S3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = S3
	S4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = S4
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = r2
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = r1
	Ie = Fn1850(m, b+2896, b+2880)
	a = m.M
	if Ie != 0 {
		goto d
	}
	goto b
kC:
	rZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[284]))) = rZ
	r0 = 4680283999128518656
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[285]))) = r0
	S1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = S1
	S2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = S2
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = r0
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = rZ
	Id = Fn1850(m, b+2832, b+2816)
	a = m.M
	if Id != 0 {
		goto O
	}
	goto b
kv:
	Ip = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	i3 = Ip
	goto kw
kx:
	sl = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286]))) = sl
	sm = 4679415934698389504
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287]))) = sm
	Tp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[288]))) = Tp
	Tq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[289]))) = Tq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[290]))) = sm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[291]))) = sl
	Iq = Fn1850(m, b+4704, b+4688)
	a = m.M
	if Iq == 0 {
		goto b
	}
	goto c
ko:
	Is = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	i4 = Is
	goto kp
ku:
	sx = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[292]))) = sx
	sy = 4680300491802935296
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[293]))) = sy
	TB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[294]))) = TB
	TC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[295]))) = TC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[296]))) = sy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[297]))) = sx
	Iy = Fn1850(m, b+5520, b+5504)
	a = m.M
	if Iy != 0 {
		goto j
	}
	sz = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[298]))) = sz
	sA = 4680301041558749184
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[299]))) = sA
	TD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[300]))) = TD
	TE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[301]))) = TE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[302]))) = sA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[303]))) = sz
	Iz = Fn1850(m, b+5488, b+5472)
	a = m.M
	if Iz != 0 {
		goto j
	}
	goto b
kt:
	st = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[304]))) = st
	su = 4680297193268051968
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[305]))) = su
	Tx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[306]))) = Tx
	Ty = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[307]))) = Ty
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[308]))) = su
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[309]))) = st
	Iw = Fn1850(m, b+5328, b+5312)
	a = m.M
	if Iw != 0 {
		goto g
	}
	sv = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[310]))) = sv
	sw = 4680299942047121408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[311]))) = sw
	Tz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[312]))) = Tz
	TA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[313]))) = TA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[314]))) = sw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[315]))) = sv
	Ix = Fn1850(m, b+5296, b+5280)
	a = m.M
	if Ix != 0 {
		goto j
	}
	goto b
ks:
	sr = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[316]))) = sr
	ss = 4680298842535493632
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[317]))) = ss
	Tv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[318]))) = Tv
	Tw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319]))) = Tw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320]))) = ss
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[321]))) = sr
	Iv = Fn1850(m, b+5424, b+5408)
	a = m.M
	if Iv != 0 {
		goto d
	}
	goto b
kr:
	sp = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[322]))) = sp
	sq = 4680298292779679744
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[323]))) = sq
	Tt = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[324]))) = Tt
	Tu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[325]))) = Tu
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[326]))) = sq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[327]))) = sp
	Iu = Fn1850(m, b+5392, b+5376)
	a = m.M
	if Iu != 0 {
		goto d
	}
	goto b
kq:
	sn = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[328]))) = sn
	so = 4680297743023865856
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329]))) = so
	Tr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330]))) = Tr
	Ts = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[331]))) = Ts
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[332]))) = so
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[333]))) = sn
	It = Fn1850(m, b+5360, b+5344)
	a = m.M
	if It != 0 {
		goto bQ
	}
	goto b
kj:
	IB = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	i5 = IB
	goto kk
kn:
	sF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[334]))) = sF
	sG = 4680304889849446400
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[335]))) = sG
	TJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[336]))) = TJ
	TK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[337]))) = TK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[338]))) = sG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[339]))) = sF
	IE = Fn1850(m, b+6304, b+6288)
	a = m.M
	if IE != 0 {
		goto hW
	}
	sH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[340]))) = sH
	sI = 4680305989361074176
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[341]))) = sI
	TL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[342]))) = TL
	TM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[343]))) = TM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[344]))) = sI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = sH
	IF = Fn1850(m, b+6224, b+6208)
	a = m.M
	if IF == 0 {
		goto b
	}
	sJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = sJ
	sK = 4680376907861065728
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[347]))) = sK
	TN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[348]))) = TN
	TO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349]))) = TO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[350]))) = sK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351]))) = sJ
	TP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[352]))) = TP
	TQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[353]))) = TQ
	Fn218(m, b+12688, l1, b+6192, b+6176, b+6160)
	a = m.M
	IG = m.ExcPending
	if IG != 0 {
		goto a
	}
	goto c
kl:
	sD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[354]))) = sD
	sE = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[355]))) = sE
	TH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[356]))) = TH
	TI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[357]))) = TI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[358]))) = sE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[359]))) = sD
	ID = Fn1850(m, b+5584, b+5568)
	a = m.M
	if ID != 0 {
		goto d
	}
	goto b
km:
	sB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[360]))) = sB
	sC = 4680301591314563072
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[361]))) = sC
	TF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[362]))) = TF
	TG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363]))) = TG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364]))) = sC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[365]))) = sB
	IC = Fn1850(m, b+5552, b+5536)
	a = m.M
	if IC != 0 {
		goto g
	}
	goto b
kb:
	II = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	i6 = II
	goto kc
ke:
	sV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[366]))) = sV
	sW = 4680311486919213056
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[367]))) = sW
	T1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[368]))) = T1
	T2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[369]))) = T2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[370]))) = sW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[371]))) = sV
	IO = Fn1850(m, b+6592, b+6576)
	a = m.M
	if IO != 0 {
		goto d
	}
	goto b
kd:
	sT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[372]))) = sT
	sU = 4680310387407585280
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[373]))) = sU
	TZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[374]))) = TZ
	T0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[375]))) = T0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[376]))) = sU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[377]))) = sT
	IN = Fn1850(m, b+6560, b+6544)
	a = m.M
	if IN != 0 {
		goto d
	}
	goto b
kf:
	sR = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[378]))) = sR
	sS = 4680309287895957504
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[379]))) = sS
	TX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[380]))) = TX
	TY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[381]))) = TY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[382]))) = sS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[383]))) = sR
	IM = Fn1850(m, b+6528, b+6512)
	a = m.M
	if IM != 0 {
		goto d
	}
	goto b
kh:
	sP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[384]))) = sP
	sQ = 4661551069770285056
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[385]))) = sQ
	TV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[386]))) = TV
	TW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[387]))) = TW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[388]))) = sQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[389]))) = sP
	IL = Fn1850(m, b+6496, b+6480)
	a = m.M
	if IL != 0 {
		goto e
	}
	goto b
kg:
	sN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[390]))) = sN
	sO = 4680308188384329728
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[391]))) = sO
	TT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[392]))) = TT
	TU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[393]))) = TU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[394]))) = sO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[395]))) = sN
	IK = Fn1850(m, b+6464, b+6448)
	a = m.M
	if IK != 0 {
		goto O
	}
	goto b
ki:
	sL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[396]))) = sL
	sM = 4680307088872701952
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[397]))) = sM
	TR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[398]))) = TR
	TS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[399]))) = TS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[400]))) = sM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[401]))) = sL
	IJ = Fn1850(m, b+6336, b+6320)
	a = m.M
	if IJ != 0 {
		goto g
	}
	goto b
j6:
	IQ = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	i7 = IQ
	goto j7
ka:
	s3 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[402]))) = s3
	s4 = 4680315884965724160
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[403]))) = s4
	T9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[404]))) = T9
	Ua = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[405]))) = Ua
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[406]))) = s4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[407]))) = s3
	IU = Fn1850(m, b+6720, b+6704)
	a = m.M
	if IU != 0 {
		goto d
	}
	goto b
j9:
	sZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[408]))) = sZ
	s0 = 4680313685942468608
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[409]))) = s0
	T5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[410]))) = T5
	T6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[411]))) = T6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[412]))) = s0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[413]))) = sZ
	IS = Fn1850(m, b+6656, b+6640)
	a = m.M
	if IS != 0 {
		goto g
	}
	s1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[414]))) = s1
	s2 = 4680314785454096384
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[415]))) = s2
	T7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[416]))) = T7
	T8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[417]))) = T8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[418]))) = s2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[419]))) = s1
	IT = Fn1850(m, b+6624, b+6608)
	a = m.M
	if IT != 0 {
		goto d
	}
	goto b
j8:
	sX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[420]))) = sX
	sY = 4680237269884338176
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[421]))) = sY
	T3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[422]))) = T3
	T4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[423]))) = T4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[424]))) = sY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[425]))) = sX
	IR = Fn1850(m, b+6688, b+6672)
	a = m.M
	if IR != 0 {
		goto P
	}
	goto b
j1:
	IW = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	i8 = IW
	goto j2
j4:
	s9 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[426]))) = s9
	ta = 4680319183500607488
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[427]))) = ta
	Uf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[428]))) = Uf
	Ug = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429]))) = Ug
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[430]))) = ta
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[431]))) = s9
	IZ = Fn1850(m, b+6816, b+6800)
	a = m.M
	if IZ != 0 {
		goto d
	}
	goto b
j5:
	s7 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432]))) = s7
	s8 = 4680318083988979712
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[433]))) = s8
	Ud = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434]))) = Ud
	Ue = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435]))) = Ue
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[436]))) = s8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[437]))) = s7
	IY = Fn1850(m, b+6784, b+6768)
	a = m.M
	if IY != 0 {
		goto e
	}
	goto b
j3:
	s5 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[438]))) = s5
	s6 = 4680316984477351936
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[439]))) = s6
	Ub = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[440]))) = Ub
	Uc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[441]))) = Uc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[442]))) = s6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[443]))) = s5
	IX = Fn1850(m, b+6752, b+6736)
	a = m.M
	if IX != 0 {
		goto P
	}
	goto b
jY:
	I1 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	i9 = I1
	goto jZ
j0:
	td = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[444]))) = td
	te = 4680322482035490816
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[445]))) = te
	Uj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[446]))) = Uj
	Uk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[447]))) = Uk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[448]))) = te
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[449]))) = td
	I3 = Fn1850(m, b+7088, b+7072)
	a = m.M
	if I3 != 0 {
		goto hY
	}
	tf = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[450]))) = tf
	tg = 4680323581547118592
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[451]))) = tg
	Ul = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[452]))) = Ul
	Um = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[453]))) = Um
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[454]))) = tg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[455]))) = tf
	I4 = Fn1850(m, b+7008, b+6992)
	a = m.M
	if I4 == 0 {
		goto b
	}
	th = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[456]))) = th
	ti = 4680369761035485184
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[457]))) = ti
	Un = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[458]))) = Un
	Uo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[459]))) = Uo
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[460]))) = ti
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[461]))) = th
	Up = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[462]))) = Up
	Uq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[463]))) = Uq
	Fn218(m, b+12688, l1, b+6976, b+6960, b+6944)
	a = m.M
	I5 = m.ExcPending
	if I5 != 0 {
		goto a
	}
	goto c
jT:
	I7 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	jb = I7
	goto jU
jX:
	tn = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[464]))) = tn
	to = 4680327979593629696
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[465]))) = to
	Uv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[466]))) = Uv
	Uw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[467]))) = Uw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[468]))) = to
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[469]))) = tn
	Ja = Fn1850(m, b+7184, b+7168)
	a = m.M
	if Ja != 0 {
		goto d
	}
	goto b
jV:
	tl = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[470]))) = tl
	tm = 4680326330326188032
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[471]))) = tm
	Ut = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[472]))) = Ut
	Uu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[473]))) = Uu
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[474]))) = tm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[475]))) = tl
	I9 = Fn1850(m, b+7152, b+7136)
	a = m.M
	if I9 != 0 {
		goto d
	}
	goto b
jW:
	tj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[476]))) = tj
	tk = 4680324681058746368
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[477]))) = tk
	Ur = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[478]))) = Ur
	Us = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[479]))) = Us
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[480]))) = tk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[481]))) = tj
	I8 = Fn1850(m, b+7120, b+7104)
	a = m.M
	if I8 == 0 {
		goto b
	}
	goto c
jR:
	Jc = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	jc = Jc
	goto jS
jP:
	Jf = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	jd = Jf
	goto jQ
jL:
	Ji = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	je = Ji
	goto jM
jN:
	tv = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[482]))) = tv
	tw = 4680336225930838016
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[483]))) = tw
	UD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[484]))) = UD
	UE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[485]))) = UE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[486]))) = tw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[487]))) = tv
	Jk = Fn1850(m, b+7312, b+7296)
	a = m.M
	if Jk != 0 {
		goto d
	}
	goto b
jO:
	tt = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[488]))) = tt
	tu = 4680334576663396352
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[489]))) = tu
	UB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[490]))) = UB
	UC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[491]))) = UC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[492]))) = tu
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[493]))) = tt
	Jj = Fn1850(m, b+7280, b+7264)
	a = m.M
	if Jj != 0 {
		goto e
	}
	goto b
jH:
	Jm = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	jf = Jm
	goto jI
jK:
	tz = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[494]))) = tz
	tA = 4680338974709907456
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[495]))) = tA
	UH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[496]))) = UH
	UI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[497]))) = UI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[498]))) = tA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[499]))) = tz
	Jo = Fn1850(m, b+7376, b+7360)
	a = m.M
	if Jo != 0 {
		goto d
	}
	goto b
jJ:
	tx = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[500]))) = tx
	ty = 4680337875198279680
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[501]))) = ty
	UF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = UF
	UG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = UG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = ty
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = tx
	Jn = Fn1850(m, b+7344, b+7328)
	a = m.M
	if Jn != 0 {
		goto e
	}
	goto b
jE:
	Jq = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	jg = Jq
	goto jF
jC:
	Jt = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	jh = Jt
	goto jD
jz:
	Jw = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	ji = Jw
	goto jA
jx:
	Jz = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	jj = Jz
	goto jy
js:
	ag7 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[191])))
	d3 = base.I32_trunc_sat_f64_u(ag7)
	if bX == d3 {
		bI = 1
		goto q
	}
	JI = 0
	JJ = *(*int32)(unsafe.Add(a, _consts[37]))
	JK = *(*int32)(unsafe.Add(a, uint32(JJ+d3)))
	if JK != bX {
		goto kK
	}
	if tT == 195 {
		goto kL
	}
	JL = Fn1848(m, bX, d3, bX)
	a = m.M
	bI = JL
	goto q
kK:
	bI = JI
	goto q
kL:
	bI = 1
	goto q
Q:
	Vs = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = Vs
	Vt = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = Vt
	goto i9
i4:
	Vf = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = Vf
	Vg = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = Vg
	JN = 0
	JO = m.G0
	e = JO - 48
	m.G0 = e
	jl = *(*int32)(unsafe.Add(a, _consts[37]))
	ag9 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[507])))
	d4 = jl + base.I32_trunc_sat_f64_u(ag9)
	JP = *(*int32)(unsafe.Add(a, uint32(d4)))
	if JP == JN {
		goto kM
	}
	JQ = *(*int32)(unsafe.Add(a, uint32(d4)+8))
	if JQ != 0 {
		goto kN
	}
kM:
	tU = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = tU
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = tU
r:
	tW = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = tW
	Vh = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = Vh
	jm = base.I32_wrap_i64(tW)
	if jm == 33 {
		goto kO
	}
	if jm != 6 {
		goto kP
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = 4665131079630323712
bT:
	m.G0 = e + 48
	Vk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[508])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = Vk
	Vl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[509])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[511]))) = Vl
	jn = 7648
	jo = 8
	tX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[510])))
	if tX&-129 == 67 {
		goto kQ
	}
	bE = 0
s:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = base.F64_convert_i32_s(bE)
	if bE == 0 {
		goto i8
	}
	goto c
i5:
	FV = float64(1)
	goto i6
kN:
	JR = *(*int32)(unsafe.Add(a, uint32(d4)+4))
	bw = *(*int64)(unsafe.Add(a, uint32(jl+JR)))
	if bw == 0 {
		tV = 0
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = tV
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = tV
		goto r
	}
	if !(18444492273895866367 < uint64(bw)) {
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = bw
		goto r
	}
	if bw&4398046511104 != 0 {
		Fn1739(m, e+32, bw)
		a = m.M
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = int64(uint64(bw)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(bw))
	goto r
kP:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = 4665148671816368128
	goto bT
kO:
	Vi = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = Vi
	Vj = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = Vj
	Fn732(m, e+32, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = 195
	aha = *(*float64)(unsafe.Add(a, uint32(e)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(aha))
	goto bT
kQ:
	ahb = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[511])))
	d5 = base.I32_trunc_sat_f64_u(ahb)
	if jn == d5 {
		bE = 1
		goto s
	}
	JS = 0
	d6 = *(*int32)(unsafe.Add(a, _consts[37]))
	d7 = d6 + d5
	JT = *(*int32)(unsafe.Add(a, uint32(d7)))
	if JT != jo {
		goto kR
	}
	if tX == 195 {
		goto kS
	}
	JU = Fn1848(m, jn, d5, jo)
	a = m.M
	bE = JU
	goto s
kR:
	bE = JS
	goto s
kS:
	Vm = *(*int64)(unsafe.Add(a, uint32(d7+4)))
	Vn = *(*int64)(unsafe.Add(a, uint32(d6)+uint32(_consts[512])))
	Vo = *(*int64)(unsafe.Add(a, uint32(d7+4)))
	Vp = *(*int64)(unsafe.Add(a, uint32(d6)+uint32(_consts[512])))
	bE = base.B2i32(Vm == Vn) & base.B2i32(Vo == Vp)
	goto s
jb:
	Wa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = Wa
	Wb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = Wb
	Wc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[513]))) = Wc
	Wd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[514]))) = Wd
	Fn1867(m, b+10448, b+4496, 68168, 1256304)
	a = m.M
	Kw = m.ExcPending
	if Kw != 0 {
		goto a
	}
	uX = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[515]))) = uX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[516]))) = uX
	We = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = We
	Wf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = Wf
	Wg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[517]))) = Wg
	Wh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[518]))) = Wh
	uY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[518])))
	uZ = uY + -1
	if 3 < uint64(uZ) {
		goto bU
	}
	switch base.I32_wrap_i64(uZ) {
	default:
	case 1, 2:
		goto bU
	case 3:
		goto kT
	}
	u0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[517])))
	if 18444492273895866367 < uint64(u0) {
		goto kU
	}
	u1 = u0
kV:
	hi = u1
bV:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[519]))) = hi
	Wi = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[520]))) = Wi
	Wj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[521]))) = Wj
	u3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[521])))
	u4 = u3 + -1
	if 3 < uint64(u4) {
		goto bW
	}
	switch base.I32_wrap_i64(u4) {
	default:
	case 1, 2:
		goto bW
	case 3:
		goto kW
	}
	u5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[520])))
	if 18444492273895866367 < uint64(u5) {
		goto kX
	}
	u6 = u5
kY:
	hj = u6
bX:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[522]))) = hj
	Wk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[523]))) = Wk
	Wl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[524]))) = Wl
	u8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[524])))
	u9 = u8 + -1
	if 3 < uint64(u9) {
		goto bY
	}
	switch base.I32_wrap_i64(u9) {
	default:
	case 1, 2:
		goto bY
	case 3:
		goto kZ
	}
	va = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[523])))
	if 18444492273895866367 < uint64(va) {
		goto k0
	}
	vb = va
k1:
	hk = vb
bZ:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[525]))) = hk
	Wm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[526]))) = Wm
	Wn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[527]))) = Wn
	vd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[527])))
	ve = vd + -1
	if 3 < uint64(ve) {
		goto b0
	}
	switch base.I32_wrap_i64(ve) {
	default:
	case 1, 2:
		goto b0
	case 3:
		goto k2
	}
	vf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[526])))
	if 18444492273895866367 < uint64(vf) {
		goto k3
	}
	vg = vf
k4:
	hl = vg
b1:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[528]))) = hl
	Wo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[529]))) = Wo
	Wp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[530]))) = Wp
	vi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[530])))
	vj = vi + -1
	if 3 < uint64(vj) {
		goto b2
	}
	switch base.I32_wrap_i64(vj) {
	default:
	case 1, 2:
		goto b2
	case 3:
		goto k5
	}
	vk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[529])))
	if 18444492273895866367 < uint64(vk) {
		goto k6
	}
	vl = vk
k7:
	hm = vl
b3:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[531]))) = hm
	Wq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[532]))) = Wq
	Wr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[533]))) = Wr
	Ws = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	Wt = *(*int64)(unsafe.Add(a, uint32(l2)))
	Wu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[515])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[534]))) = Wu
	Wv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[516])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[535]))) = Wv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[536]))) = Wt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[537]))) = Ws
	Fn1195(m, b+10528, b+4400, b+4384, b+4368, 5, b+9008)
	a = m.M
	KH = m.ExcPending
	if KH != 0 {
		goto a
	}
	goto c
jc:
	jF = int32(*(*uint8)(unsafe.Add(a, _consts[538])))
	jG = 72
	jH = int32(*(*uint16)(unsafe.Add(a, uint32(jF<<1)+uint32(_consts[539]))))
	ed = jF * 12
	bY = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[540])))
	Kc = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[541])))
	if uint32(Kc) <= uint32(bY) {
		goto k8
	}
	*(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[540]))) = bY + jH
	Kd = *(*int32)(unsafe.Add(a, _consts[542]))
	*(*uint8)(unsafe.Add(a, uint32(Kd+int32(uint32(bY)>>4)))) = uint8(jG)
	p = bY
k9:
	bZ = o + p
	*(*int64)(unsafe.Add(a, uint32(bZ)+8)) = 5
	*(*int32)(unsafe.Add(a, uint32(bZ)+4)) = p + 16
	*(*int32)(unsafe.Add(a, uint32(bZ))) = 0
	VX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = VX
	VY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = VY
	w = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[544])))
	us = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[543])))
	ut = us + -1
	if 3 < uint64(ut) {
		goto R
	}
	switch base.I32_wrap_i64(ut) {
	default:
	case 1, 2:
		goto R
	case 3:
		goto la
	}
	uu = base.I64_reinterpret_f64(w)
	if 18444492273895866367 < uint64(uu) {
		goto lb
	}
	uv = uu
lc:
	c9 = uv
b4:
	Kh = 0
	Ki = *(*int32)(unsafe.Add(a, _consts[37]))
	jL = Ki + p
	*(*int32)(unsafe.Add(a, uint32(jL))) = 1
	if c9 == 0 {
		goto ld
	}
	ux = c9
le:
	*(*int64)(unsafe.Add(a, uint32(jL+Kh)+16)) = ux
	VZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[545]))) = VZ
	V0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[546]))) = V0
	x = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[546])))
	uy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[545])))
	uz = uy + -1
	if 3 < uint64(uz) {
		goto S
	}
	switch base.I32_wrap_i64(uz) {
	default:
	case 1, 2:
		goto S
	case 3:
		goto lf
	}
	uA = base.I64_reinterpret_f64(x)
	if 18444492273895866367 < uint64(uA) {
		goto lg
	}
	uB = uA
lh:
	da = uB
b5:
	Kl = *(*int32)(unsafe.Add(a, _consts[37]))
	jP = Kl + p
	*(*int32)(unsafe.Add(a, uint32(jP))) = 2
	if da == 0 {
		goto li
	}
	uD = da
lj:
	*(*int64)(unsafe.Add(a, uint32(jP+8)+16)) = uD
	V1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[547]))) = V1
	V2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[548]))) = V2
	y = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[548])))
	uE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[547])))
	uF = uE + -1
	if 3 < uint64(uF) {
		goto T
	}
	switch base.I32_wrap_i64(uF) {
	default:
	case 1, 2:
		goto T
	case 3:
		goto lk
	}
	uG = base.I64_reinterpret_f64(y)
	if 18444492273895866367 < uint64(uG) {
		goto ll
	}
	uH = uG
lm:
	db = uH
b6:
	Ko = *(*int32)(unsafe.Add(a, _consts[37]))
	jT = Ko + p
	*(*int32)(unsafe.Add(a, uint32(jT))) = 3
	if db == 0 {
		goto ln
	}
	uJ = db
lo:
	*(*int64)(unsafe.Add(a, uint32(jT+16)+16)) = uJ
	V3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[549]))) = V3
	V4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[550]))) = V4
	z = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[550])))
	uK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[549])))
	uL = uK + -1
	if 3 < uint64(uL) {
		goto U
	}
	switch base.I32_wrap_i64(uL) {
	default:
	case 1, 2:
		goto U
	case 3:
		goto lp
	}
	uM = base.I64_reinterpret_f64(z)
	if 18444492273895866367 < uint64(uM) {
		goto lq
	}
	uN = uM
lr:
	dc = uN
b7:
	Kr = *(*int32)(unsafe.Add(a, _consts[37]))
	jX = Kr + p
	*(*int32)(unsafe.Add(a, uint32(jX))) = 4
	if dc == 0 {
		goto ls
	}
	uP = dc
lt:
	*(*int64)(unsafe.Add(a, uint32(jX+24)+16)) = uP
	V5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[551]))) = V5
	V6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[552]))) = V6
	A = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[552])))
	uQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[551])))
	uR = uQ + -1
	if 3 < uint64(uR) {
		goto V
	}
	switch base.I32_wrap_i64(uR) {
	default:
	case 1, 2:
		goto V
	case 3:
		goto lu
	}
	uS = base.I64_reinterpret_f64(A)
	if 18444492273895866367 < uint64(uS) {
		goto lv
	}
	uT = uS
lw:
	dd = uT
b8:
	Ku = *(*int32)(unsafe.Add(a, _consts[37]))
	j1 = Ku + p
	*(*int32)(unsafe.Add(a, uint32(j1))) = 5
	if dd == 0 {
		goto lx
	}
	uV = dd
ly:
	*(*int64)(unsafe.Add(a, uint32(j1+32)+16)) = uV
	*(*int32)(unsafe.Add(a, uint32(bZ))) = 5
	uW = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[553]))) = uW
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[554]))) = base.F64_convert_i32_u(p)
	V7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	V8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	V9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[554])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[555]))) = V9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[556]))) = uW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[557]))) = V8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[558]))) = V7
	Fn804(m, b+10512, b+4128, b+4112)
	a = m.M
	Kv = m.ExcPending
	if Kv != 0 {
		goto a
	}
	goto c
b9:
	hd = t3<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(FW)) | -2251799813685248
	goto bH
bG:
	ahd = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[169])))
	FW = ahd
	goto b9
jd:
	ar = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[169])))
	if base.F64_ge(ar, float64(0)) == 0 {
		goto lz
	}
	if base.F64_lt(ar, float64(4.294967296e+09)) != 0 {
		FW = ar
		goto b9
	}
lz:
	if base.F64_ge(ar, float64(2.251799813685248e+15)) == 0 {
		goto ca
	}
	if base.F64_lt(ar, float64(2.251804108652544e+15)) == 0 {
		goto ca
	}
	js = base.I32_trunc_sat_f64_u(base.F64_add(ar, float64(-2.251799813685248e+15)))
lA:
	hd = base.I64_extend_i32_u(js) | -2212217395085312
	goto bH
je:
	t6 = 9221120237041090560
	goto jf
ca:
	J1 = 0
	jq = Fn1738(m, J1, 4)
	a = m.M
	J2 = *(*int32)(unsafe.Add(a, _consts[37]))
	d8 = jq + J2
	t7 = base.I64_trunc_sat_f64_u(base.F64_abs(ar))
	*(*int64)(unsafe.Add(a, uint32(d8)+8)) = t7
	*(*int32)(unsafe.Add(a, uint32(d8))) = base.F64_lt(ar, float64(0))
	if uint64(t7) < 4294967296 {
		goto lB
	}
	jr = 2
lC:
	*(*int32)(unsafe.Add(a, uint32(d8)+4)) = jr
	js = jq
	goto lA
lB:
	jr = 1
	goto lC
cb:
	he = t8<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(FX)) | -2251799813685248
	goto bJ
bI:
	ahe = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	FX = ahe
	goto cb
jg:
	as = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	if base.F64_ge(as, float64(0)) == 0 {
		goto lD
	}
	if base.F64_lt(as, float64(4.294967296e+09)) != 0 {
		FX = as
		goto cb
	}
lD:
	if base.F64_ge(as, float64(2.251799813685248e+15)) == 0 {
		goto cc
	}
	if base.F64_lt(as, float64(2.251804108652544e+15)) == 0 {
		goto cc
	}
	jv = base.I32_trunc_sat_f64_u(base.F64_add(as, float64(-2.251799813685248e+15)))
lE:
	he = base.I64_extend_i32_u(jv) | -2212217395085312
	goto bJ
jh:
	ub = 9221120237041090560
	goto ji
cc:
	J3 = 0
	jt = Fn1738(m, J3, 4)
	a = m.M
	J4 = *(*int32)(unsafe.Add(a, _consts[37]))
	d9 = jt + J4
	uc = base.I64_trunc_sat_f64_u(base.F64_abs(as))
	*(*int64)(unsafe.Add(a, uint32(d9)+8)) = uc
	*(*int32)(unsafe.Add(a, uint32(d9))) = base.F64_lt(as, float64(0))
	if uint64(uc) < 4294967296 {
		goto lF
	}
	ju = 2
lG:
	*(*int32)(unsafe.Add(a, uint32(d9)+4)) = ju
	jv = jt
	goto lE
lF:
	ju = 1
	goto lG
cd:
	hf = ud<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(FY)) | -2251799813685248
	goto bL
bK:
	ahf = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	FY = ahf
	goto cd
jj:
	at = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	if base.F64_ge(at, float64(0)) == 0 {
		goto lH
	}
	if base.F64_lt(at, float64(4.294967296e+09)) != 0 {
		FY = at
		goto cd
	}
lH:
	if base.F64_ge(at, float64(2.251799813685248e+15)) == 0 {
		goto ce
	}
	if base.F64_lt(at, float64(2.251804108652544e+15)) == 0 {
		goto ce
	}
	jy = base.I32_trunc_sat_f64_u(base.F64_add(at, float64(-2.251799813685248e+15)))
lI:
	hf = base.I64_extend_i32_u(jy) | -2212217395085312
	goto bL
jk:
	ug = 9221120237041090560
	goto jl
ce:
	J5 = 0
	jw = Fn1738(m, J5, 4)
	a = m.M
	J6 = *(*int32)(unsafe.Add(a, _consts[37]))
	ea = jw + J6
	uh = base.I64_trunc_sat_f64_u(base.F64_abs(at))
	*(*int64)(unsafe.Add(a, uint32(ea)+8)) = uh
	*(*int32)(unsafe.Add(a, uint32(ea))) = base.F64_lt(at, float64(0))
	if uint64(uh) < 4294967296 {
		goto lJ
	}
	jx = 2
lK:
	*(*int32)(unsafe.Add(a, uint32(ea)+4)) = jx
	jy = jw
	goto lI
lJ:
	jx = 1
	goto lK
cf:
	hg = ui<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(FZ)) | -2251799813685248
	goto bN
bM:
	ahg = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[178])))
	FZ = ahg
	goto cf
jm:
	au = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[178])))
	if base.F64_ge(au, float64(0)) == 0 {
		goto lL
	}
	if base.F64_lt(au, float64(4.294967296e+09)) != 0 {
		FZ = au
		goto cf
	}
lL:
	if base.F64_ge(au, float64(2.251799813685248e+15)) == 0 {
		goto cg
	}
	if base.F64_lt(au, float64(2.251804108652544e+15)) == 0 {
		goto cg
	}
	jB = base.I32_trunc_sat_f64_u(base.F64_add(au, float64(-2.251799813685248e+15)))
lM:
	hg = base.I64_extend_i32_u(jB) | -2212217395085312
	goto bN
jn:
	ul = 9221120237041090560
	goto jo
cg:
	J7 = 0
	jz = Fn1738(m, J7, 4)
	a = m.M
	J8 = *(*int32)(unsafe.Add(a, _consts[37]))
	eb = jz + J8
	um = base.I64_trunc_sat_f64_u(base.F64_abs(au))
	*(*int64)(unsafe.Add(a, uint32(eb)+8)) = um
	*(*int32)(unsafe.Add(a, uint32(eb))) = base.F64_lt(au, float64(0))
	if uint64(um) < 4294967296 {
		goto lN
	}
	jA = 2
lO:
	*(*int32)(unsafe.Add(a, uint32(eb)+4)) = jA
	jB = jz
	goto lM
lN:
	jA = 1
	goto lO
ch:
	hh = un<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(F0)) | -2251799813685248
	goto bP
bO:
	ahh = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[181])))
	F0 = ahh
	goto ch
jp:
	av = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[181])))
	if base.F64_ge(av, float64(0)) == 0 {
		goto lP
	}
	if base.F64_lt(av, float64(4.294967296e+09)) != 0 {
		F0 = av
		goto ch
	}
lP:
	if base.F64_ge(av, float64(2.251799813685248e+15)) == 0 {
		goto ci
	}
	if base.F64_lt(av, float64(2.251804108652544e+15)) == 0 {
		goto ci
	}
	jE = base.I32_trunc_sat_f64_u(base.F64_add(av, float64(-2.251799813685248e+15)))
lQ:
	hh = base.I64_extend_i32_u(jE) | -2212217395085312
	goto bP
jq:
	uq = 9221120237041090560
	goto jr
ci:
	J9 = 0
	jC = Fn1738(m, J9, 4)
	a = m.M
	Ka = *(*int32)(unsafe.Add(a, _consts[37]))
	ec = jC + Ka
	ur = base.I64_trunc_sat_f64_u(base.F64_abs(av))
	*(*int64)(unsafe.Add(a, uint32(ec)+8)) = ur
	*(*int32)(unsafe.Add(a, uint32(ec))) = base.F64_lt(av, float64(0))
	if uint64(ur) < 4294967296 {
		goto lR
	}
	jD = 2
lS:
	*(*int32)(unsafe.Add(a, uint32(ec)+4)) = jD
	jE = jC
	goto lQ
lR:
	jD = 1
	goto lS
k8:
	Ke = Fn1760(m, jH, jG)
	a = m.M
	p = Ke
	goto k9
R:
	c9 = us<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(w)) | -2251799813685248
	goto b4
la:
	if base.F64_ge(w, float64(0)) == 0 {
		goto lT
	}
	if base.F64_lt(w, float64(4.294967296e+09)) != 0 {
		goto R
	}
lT:
	if base.F64_ge(w, float64(2.251799813685248e+15)) == 0 {
		goto cj
	}
	if base.F64_lt(w, float64(2.251804108652544e+15)) == 0 {
		goto cj
	}
	jK = base.I32_trunc_sat_f64_u(base.F64_add(w, float64(-2.251799813685248e+15)))
lU:
	c9 = base.I64_extend_i32_u(jK) | -2212217395085312
	goto b4
lb:
	uv = 9221120237041090560
	goto lc
cj:
	Kf = 0
	jI = Fn1738(m, Kf, 4)
	a = m.M
	Kg = *(*int32)(unsafe.Add(a, _consts[37]))
	ee = jI + Kg
	uw = base.I64_trunc_sat_f64_u(base.F64_abs(w))
	*(*int64)(unsafe.Add(a, uint32(ee)+8)) = uw
	*(*int32)(unsafe.Add(a, uint32(ee))) = base.F64_lt(w, float64(0))
	if uint64(uw) < 4294967296 {
		goto lV
	}
	jJ = 2
lW:
	*(*int32)(unsafe.Add(a, uint32(ee)+4)) = jJ
	jK = jI
	goto lU
lV:
	jJ = 1
	goto lW
ld:
	ux = -2243003720663040
	goto le
S:
	da = uy<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(x)) | -2251799813685248
	goto b5
lf:
	if base.F64_ge(x, float64(0)) == 0 {
		goto lX
	}
	if base.F64_lt(x, float64(4.294967296e+09)) != 0 {
		goto S
	}
lX:
	if base.F64_ge(x, float64(2.251799813685248e+15)) == 0 {
		goto ck
	}
	if base.F64_lt(x, float64(2.251804108652544e+15)) == 0 {
		goto ck
	}
	jO = base.I32_trunc_sat_f64_u(base.F64_add(x, float64(-2.251799813685248e+15)))
lY:
	da = base.I64_extend_i32_u(jO) | -2212217395085312
	goto b5
lg:
	uB = 9221120237041090560
	goto lh
ck:
	Kj = 0
	jM = Fn1738(m, Kj, 4)
	a = m.M
	Kk = *(*int32)(unsafe.Add(a, _consts[37]))
	ef = jM + Kk
	uC = base.I64_trunc_sat_f64_u(base.F64_abs(x))
	*(*int64)(unsafe.Add(a, uint32(ef)+8)) = uC
	*(*int32)(unsafe.Add(a, uint32(ef))) = base.F64_lt(x, float64(0))
	if uint64(uC) < 4294967296 {
		goto lZ
	}
	jN = 2
l0:
	*(*int32)(unsafe.Add(a, uint32(ef)+4)) = jN
	jO = jM
	goto lY
lZ:
	jN = 1
	goto l0
li:
	uD = -2243003720663040
	goto lj
T:
	db = uE<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(y)) | -2251799813685248
	goto b6
lk:
	if base.F64_ge(y, float64(0)) == 0 {
		goto l1
	}
	if base.F64_lt(y, float64(4.294967296e+09)) != 0 {
		goto T
	}
l1:
	if base.F64_ge(y, float64(2.251799813685248e+15)) == 0 {
		goto cl
	}
	if base.F64_lt(y, float64(2.251804108652544e+15)) == 0 {
		goto cl
	}
	jS = base.I32_trunc_sat_f64_u(base.F64_add(y, float64(-2.251799813685248e+15)))
l2:
	db = base.I64_extend_i32_u(jS) | -2212217395085312
	goto b6
ll:
	uH = 9221120237041090560
	goto lm
cl:
	Km = 0
	jQ = Fn1738(m, Km, 4)
	a = m.M
	Kn = *(*int32)(unsafe.Add(a, _consts[37]))
	eg = jQ + Kn
	uI = base.I64_trunc_sat_f64_u(base.F64_abs(y))
	*(*int64)(unsafe.Add(a, uint32(eg)+8)) = uI
	*(*int32)(unsafe.Add(a, uint32(eg))) = base.F64_lt(y, float64(0))
	if uint64(uI) < 4294967296 {
		goto l3
	}
	jR = 2
l4:
	*(*int32)(unsafe.Add(a, uint32(eg)+4)) = jR
	jS = jQ
	goto l2
l3:
	jR = 1
	goto l4
ln:
	uJ = -2243003720663040
	goto lo
U:
	dc = uK<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(z)) | -2251799813685248
	goto b7
lp:
	if base.F64_ge(z, float64(0)) == 0 {
		goto l5
	}
	if base.F64_lt(z, float64(4.294967296e+09)) != 0 {
		goto U
	}
l5:
	if base.F64_ge(z, float64(2.251799813685248e+15)) == 0 {
		goto cm
	}
	if base.F64_lt(z, float64(2.251804108652544e+15)) == 0 {
		goto cm
	}
	jW = base.I32_trunc_sat_f64_u(base.F64_add(z, float64(-2.251799813685248e+15)))
l6:
	dc = base.I64_extend_i32_u(jW) | -2212217395085312
	goto b7
lq:
	uN = 9221120237041090560
	goto lr
cm:
	Kp = 0
	jU = Fn1738(m, Kp, 4)
	a = m.M
	Kq = *(*int32)(unsafe.Add(a, _consts[37]))
	eh = jU + Kq
	uO = base.I64_trunc_sat_f64_u(base.F64_abs(z))
	*(*int64)(unsafe.Add(a, uint32(eh)+8)) = uO
	*(*int32)(unsafe.Add(a, uint32(eh))) = base.F64_lt(z, float64(0))
	if uint64(uO) < 4294967296 {
		goto l7
	}
	jV = 2
l8:
	*(*int32)(unsafe.Add(a, uint32(eh)+4)) = jV
	jW = jU
	goto l6
l7:
	jV = 1
	goto l8
ls:
	uP = -2243003720663040
	goto lt
V:
	dd = uQ<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(A)) | -2251799813685248
	goto b8
lu:
	if base.F64_ge(A, float64(0)) == 0 {
		goto l9
	}
	if base.F64_lt(A, float64(4.294967296e+09)) != 0 {
		goto V
	}
l9:
	if base.F64_ge(A, float64(2.251799813685248e+15)) == 0 {
		goto cn
	}
	if base.F64_lt(A, float64(2.251804108652544e+15)) == 0 {
		goto cn
	}
	j0 = base.I32_trunc_sat_f64_u(base.F64_add(A, float64(-2.251799813685248e+15)))
ma:
	dd = base.I64_extend_i32_u(j0) | -2212217395085312
	goto b8
lv:
	uT = 9221120237041090560
	goto lw
cn:
	Ks = 0
	jY = Fn1738(m, Ks, 4)
	a = m.M
	Kt = *(*int32)(unsafe.Add(a, _consts[37]))
	ei = jY + Kt
	uU = base.I64_trunc_sat_f64_u(base.F64_abs(A))
	*(*int64)(unsafe.Add(a, uint32(ei)+8)) = uU
	*(*int32)(unsafe.Add(a, uint32(ei))) = base.F64_lt(A, float64(0))
	if uint64(uU) < 4294967296 {
		goto mb
	}
	jZ = 2
mc:
	*(*int32)(unsafe.Add(a, uint32(ei)+4)) = jZ
	j0 = jY
	goto ma
mb:
	jZ = 1
	goto mc
lx:
	uV = -2243003720663040
	goto ly
co:
	hi = uY<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(F1)) | -2251799813685248
	goto bV
bU:
	ahi = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[517])))
	F1 = ahi
	goto co
kT:
	aw = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[517])))
	if base.F64_ge(aw, float64(0)) == 0 {
		goto md
	}
	if base.F64_lt(aw, float64(4.294967296e+09)) != 0 {
		F1 = aw
		goto co
	}
md:
	if base.F64_ge(aw, float64(2.251799813685248e+15)) == 0 {
		goto cp
	}
	if base.F64_lt(aw, float64(2.251804108652544e+15)) == 0 {
		goto cp
	}
	j4 = base.I32_trunc_sat_f64_u(base.F64_add(aw, float64(-2.251799813685248e+15)))
me:
	hi = base.I64_extend_i32_u(j4) | -2212217395085312
	goto bV
kU:
	u1 = 9221120237041090560
	goto kV
cp:
	Kx = 0
	j2 = Fn1738(m, Kx, 4)
	a = m.M
	Ky = *(*int32)(unsafe.Add(a, _consts[37]))
	ej = j2 + Ky
	u2 = base.I64_trunc_sat_f64_u(base.F64_abs(aw))
	*(*int64)(unsafe.Add(a, uint32(ej)+8)) = u2
	*(*int32)(unsafe.Add(a, uint32(ej))) = base.F64_lt(aw, float64(0))
	if uint64(u2) < 4294967296 {
		goto mf
	}
	j3 = 2
mg:
	*(*int32)(unsafe.Add(a, uint32(ej)+4)) = j3
	j4 = j2
	goto me
mf:
	j3 = 1
	goto mg
cq:
	hj = u3<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(F2)) | -2251799813685248
	goto bX
bW:
	ahj = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[520])))
	F2 = ahj
	goto cq
kW:
	ax = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[520])))
	if base.F64_ge(ax, float64(0)) == 0 {
		goto mh
	}
	if base.F64_lt(ax, float64(4.294967296e+09)) != 0 {
		F2 = ax
		goto cq
	}
mh:
	if base.F64_ge(ax, float64(2.251799813685248e+15)) == 0 {
		goto cr
	}
	if base.F64_lt(ax, float64(2.251804108652544e+15)) == 0 {
		goto cr
	}
	j7 = base.I32_trunc_sat_f64_u(base.F64_add(ax, float64(-2.251799813685248e+15)))
mi:
	hj = base.I64_extend_i32_u(j7) | -2212217395085312
	goto bX
kX:
	u6 = 9221120237041090560
	goto kY
cr:
	Kz = 0
	j5 = Fn1738(m, Kz, 4)
	a = m.M
	KA = *(*int32)(unsafe.Add(a, _consts[37]))
	ek = j5 + KA
	u7 = base.I64_trunc_sat_f64_u(base.F64_abs(ax))
	*(*int64)(unsafe.Add(a, uint32(ek)+8)) = u7
	*(*int32)(unsafe.Add(a, uint32(ek))) = base.F64_lt(ax, float64(0))
	if uint64(u7) < 4294967296 {
		goto mj
	}
	j6 = 2
mk:
	*(*int32)(unsafe.Add(a, uint32(ek)+4)) = j6
	j7 = j5
	goto mi
mj:
	j6 = 1
	goto mk
cs:
	hk = u8<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(F3)) | -2251799813685248
	goto bZ
bY:
	ahk = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[523])))
	F3 = ahk
	goto cs
kZ:
	ay = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[523])))
	if base.F64_ge(ay, float64(0)) == 0 {
		goto ml
	}
	if base.F64_lt(ay, float64(4.294967296e+09)) != 0 {
		F3 = ay
		goto cs
	}
ml:
	if base.F64_ge(ay, float64(2.251799813685248e+15)) == 0 {
		goto ct
	}
	if base.F64_lt(ay, float64(2.251804108652544e+15)) == 0 {
		goto ct
	}
	ka = base.I32_trunc_sat_f64_u(base.F64_add(ay, float64(-2.251799813685248e+15)))
mm:
	hk = base.I64_extend_i32_u(ka) | -2212217395085312
	goto bZ
k0:
	vb = 9221120237041090560
	goto k1
ct:
	KB = 0
	j8 = Fn1738(m, KB, 4)
	a = m.M
	KC = *(*int32)(unsafe.Add(a, _consts[37]))
	el = j8 + KC
	vc = base.I64_trunc_sat_f64_u(base.F64_abs(ay))
	*(*int64)(unsafe.Add(a, uint32(el)+8)) = vc
	*(*int32)(unsafe.Add(a, uint32(el))) = base.F64_lt(ay, float64(0))
	if uint64(vc) < 4294967296 {
		goto mn
	}
	j9 = 2
mo:
	*(*int32)(unsafe.Add(a, uint32(el)+4)) = j9
	ka = j8
	goto mm
mn:
	j9 = 1
	goto mo
cu:
	hl = vd<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(F4)) | -2251799813685248
	goto b1
b0:
	ahl = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[526])))
	F4 = ahl
	goto cu
k2:
	az = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[526])))
	if base.F64_ge(az, float64(0)) == 0 {
		goto mp
	}
	if base.F64_lt(az, float64(4.294967296e+09)) != 0 {
		F4 = az
		goto cu
	}
mp:
	if base.F64_ge(az, float64(2.251799813685248e+15)) == 0 {
		goto cv
	}
	if base.F64_lt(az, float64(2.251804108652544e+15)) == 0 {
		goto cv
	}
	kd = base.I32_trunc_sat_f64_u(base.F64_add(az, float64(-2.251799813685248e+15)))
mq:
	hl = base.I64_extend_i32_u(kd) | -2212217395085312
	goto b1
k3:
	vg = 9221120237041090560
	goto k4
cv:
	KD = 0
	kb = Fn1738(m, KD, 4)
	a = m.M
	KE = *(*int32)(unsafe.Add(a, _consts[37]))
	em = kb + KE
	vh = base.I64_trunc_sat_f64_u(base.F64_abs(az))
	*(*int64)(unsafe.Add(a, uint32(em)+8)) = vh
	*(*int32)(unsafe.Add(a, uint32(em))) = base.F64_lt(az, float64(0))
	if uint64(vh) < 4294967296 {
		goto mr
	}
	kc = 2
ms:
	*(*int32)(unsafe.Add(a, uint32(em)+4)) = kc
	kd = kb
	goto mq
mr:
	kc = 1
	goto ms
cw:
	hm = vi<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(F5)) | -2251799813685248
	goto b3
b2:
	ahm = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[529])))
	F5 = ahm
	goto cw
k5:
	aA = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[529])))
	if base.F64_ge(aA, float64(0)) == 0 {
		goto mt
	}
	if base.F64_lt(aA, float64(4.294967296e+09)) != 0 {
		F5 = aA
		goto cw
	}
mt:
	if base.F64_ge(aA, float64(2.251799813685248e+15)) == 0 {
		goto cx
	}
	if base.F64_lt(aA, float64(2.251804108652544e+15)) == 0 {
		goto cx
	}
	kg = base.I32_trunc_sat_f64_u(base.F64_add(aA, float64(-2.251799813685248e+15)))
mu:
	hm = base.I64_extend_i32_u(kg) | -2212217395085312
	goto b3
k6:
	vl = 9221120237041090560
	goto k7
cx:
	KF = 0
	ke = Fn1738(m, KF, 4)
	a = m.M
	KG = *(*int32)(unsafe.Add(a, _consts[37]))
	en = ke + KG
	vm = base.I64_trunc_sat_f64_u(base.F64_abs(aA))
	*(*int64)(unsafe.Add(a, uint32(en)+8)) = vm
	*(*int32)(unsafe.Add(a, uint32(en))) = base.F64_lt(aA, float64(0))
	if uint64(vm) < 4294967296 {
		goto mv
	}
	kf = 2
mw:
	*(*int32)(unsafe.Add(a, uint32(en)+4)) = kf
	kg = ke
	goto mu
mv:
	kf = 1
	goto mw
iC:
	if bF == 6 {
		goto mx
	}
	F6 = float64(0)
my:
	iN = F6
	goto iI
iE:
	KQ = *(*int32)(unsafe.Add(a, uint32(eo)+4))
	bx = *(*int64)(unsafe.Add(a, uint32(kh+KQ)))
	if bx == 0 {
		vt = 0
		*(*int64)(unsafe.Add(a, uint32(f)+40)) = vt
		*(*int64)(unsafe.Add(a, uint32(f)+32)) = vt
		goto o
	}
	if !(18444492273895866367 < uint64(bx)) {
		*(*int64)(unsafe.Add(a, uint32(f)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(f)+32)) = bx
		goto o
	}
	if bx&4398046511104 != 0 {
		Fn1739(m, f+32, bx)
		a = m.M
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = int64(uint64(bx)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(bx))
	goto o
iG:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = 4665148671816368128
	goto bv
iF:
	WN = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(f))) = WN
	WO = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = WO
	Fn732(m, f+32, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = 195
	aho = *(*float64)(unsafe.Add(a, uint32(f)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(aho))
	goto bv
iH:
	ahp = *(*float64)(unsafe.Add(a, uint32(kj)))
	ep = base.I32_trunc_sat_f64_u(ahp)
	if kk == ep {
		bJ = 1
		goto p
	}
	KR = 0
	eq = *(*int32)(unsafe.Add(a, _consts[37]))
	er = eq + ep
	KS = *(*int32)(unsafe.Add(a, uint32(er)))
	if KS != kl {
		goto mz
	}
	if vv == 195 {
		goto mA
	}
	KT = Fn1848(m, kk, ep, kl)
	a = m.M
	bJ = KT
	goto p
mz:
	bJ = KR
	goto p
mA:
	WR = *(*int64)(unsafe.Add(a, uint32(er+4)))
	WS = *(*int64)(unsafe.Add(a, uint32(eq)+uint32(_consts[512])))
	WT = *(*int64)(unsafe.Add(a, uint32(er+4)))
	WU = *(*int64)(unsafe.Add(a, uint32(eq)+uint32(_consts[512])))
	bJ = base.B2i32(WR == WS) & base.B2i32(WT == WU)
	goto p
mx:
	F6 = float64(1)
	goto my
N:
	WX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = WX
	WY = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = WY
	goto iJ
iL:
	XF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = XF
	XG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = XG
	XH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = XH
	XI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = XI
	Fn1867(m, b+10448, b+2112, 68168, 1256448)
	a = m.M
	Lv = m.ExcPending
	if Lv != 0 {
		goto a
	}
	wv = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[559]))) = wv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[560]))) = wv
	XJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = XJ
	XK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = XK
	XL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = XL
	XM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = XM
	b7 = b + 2096
	ww = *(*int64)(unsafe.Add(a, uint32(b7)+8))
	wx = ww + -1
	if 3 < uint64(wx) {
		goto cy
	}
	switch base.I32_wrap_i64(wx) {
	default:
	case 1, 2:
		goto cy
	case 3:
		goto mB
	}
	wy = *(*int64)(unsafe.Add(a, uint32(b7)))
	if 18444492273895866367 < uint64(wy) {
		goto mC
	}
	wz = wy
mD:
	hs = wz
cz:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[561]))) = hs
	XN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = XN
	XO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = XO
	b8 = b + 2080
	wB = *(*int64)(unsafe.Add(a, uint32(b8)+8))
	wC = wB + -1
	if 3 < uint64(wC) {
		goto cA
	}
	switch base.I32_wrap_i64(wC) {
	default:
	case 1, 2:
		goto cA
	case 3:
		goto mE
	}
	wD = *(*int64)(unsafe.Add(a, uint32(b8)))
	if 18444492273895866367 < uint64(wD) {
		goto mF
	}
	wE = wD
mG:
	ht = wE
cB:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[562]))) = ht
	XP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = XP
	XQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = XQ
	b9 = b + 2064
	wG = *(*int64)(unsafe.Add(a, uint32(b9)+8))
	wH = wG + -1
	if 3 < uint64(wH) {
		goto cC
	}
	switch base.I32_wrap_i64(wH) {
	default:
	case 1, 2:
		goto cC
	case 3:
		goto mH
	}
	wI = *(*int64)(unsafe.Add(a, uint32(b9)))
	if 18444492273895866367 < uint64(wI) {
		goto mI
	}
	wJ = wI
mJ:
	hu = wJ
cD:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[563]))) = hu
	XR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = XR
	XS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = XS
	ca = b + 2048
	wL = *(*int64)(unsafe.Add(a, uint32(ca)+8))
	wM = wL + -1
	if 3 < uint64(wM) {
		goto cE
	}
	switch base.I32_wrap_i64(wM) {
	default:
	case 1, 2:
		goto cE
	case 3:
		goto mK
	}
	wN = *(*int64)(unsafe.Add(a, uint32(ca)))
	if 18444492273895866367 < uint64(wN) {
		goto mL
	}
	wO = wN
mM:
	hv = wO
cF:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[564]))) = hv
	XT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = XT
	XU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = XU
	cb = b + 2032
	wQ = *(*int64)(unsafe.Add(a, uint32(cb)+8))
	wR = wQ + -1
	if 3 < uint64(wR) {
		goto cG
	}
	switch base.I32_wrap_i64(wR) {
	default:
	case 1, 2:
		goto cG
	case 3:
		goto mN
	}
	wS = *(*int64)(unsafe.Add(a, uint32(cb)))
	if 18444492273895866367 < uint64(wS) {
		goto mO
	}
	wT = wS
mP:
	hw = wT
cH:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[565]))) = hw
	XV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = XV
	XW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = XW
	XX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	XY = *(*int64)(unsafe.Add(a, uint32(l2)))
	XZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[559])))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = XZ
	X0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[560])))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = X0
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = XY
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = XX
	Fn1195(m, b+10528, b+2016, b+2000, b+1984, 5, b+8832)
	a = m.M
	LG = m.ExcPending
	if LG != 0 {
		goto a
	}
	goto c
iM:
	kC = int32(*(*uint8)(unsafe.Add(a, _consts[538])))
	kD = 72
	kE = int32(*(*uint16)(unsafe.Add(a, uint32(kC<<1)+uint32(_consts[539]))))
	ex = kC * 12
	b5 = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[540])))
	Lb = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[541])))
	if uint32(Lb) <= uint32(b5) {
		goto mQ
	}
	*(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[540]))) = b5 + kE
	Lc = *(*int32)(unsafe.Add(a, _consts[542]))
	*(*uint8)(unsafe.Add(a, uint32(Lc+int32(uint32(b5)>>4)))) = uint8(kD)
	q = b5
mR:
	b6 = o + q
	*(*int64)(unsafe.Add(a, uint32(b6)+8)) = 5
	*(*int32)(unsafe.Add(a, uint32(b6)+4)) = q + 16
	*(*int32)(unsafe.Add(a, uint32(b6))) = 0
	Xs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = Xs
	Xt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = Xt
	kF = b + 1824
	B = *(*float64)(unsafe.Add(a, uint32(kF)))
	v0 = *(*int64)(unsafe.Add(a, uint32(kF)+8))
	v1 = v0 + -1
	if 3 < uint64(v1) {
		goto W
	}
	switch base.I32_wrap_i64(v1) {
	default:
	case 1, 2:
		goto W
	case 3:
		goto mS
	}
	v2 = base.I64_reinterpret_f64(B)
	if 18444492273895866367 < uint64(v2) {
		goto mT
	}
	v3 = v2
mU:
	dg = v3
cI:
	Lg = 0
	Lh = *(*int32)(unsafe.Add(a, _consts[37]))
	kJ = Lh + q
	*(*int32)(unsafe.Add(a, uint32(kJ))) = 1
	if dg == 0 {
		goto mV
	}
	v5 = dg
mW:
	*(*int64)(unsafe.Add(a, uint32(kJ+Lg)+16)) = v5
	Xu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = Xu
	Xv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = Xv
	kK = b + 1808
	C = *(*float64)(unsafe.Add(a, uint32(kK)))
	v6 = *(*int64)(unsafe.Add(a, uint32(kK)+8))
	v7 = v6 + -1
	if 3 < uint64(v7) {
		goto X
	}
	switch base.I32_wrap_i64(v7) {
	default:
	case 1, 2:
		goto X
	case 3:
		goto mX
	}
	v8 = base.I64_reinterpret_f64(C)
	if 18444492273895866367 < uint64(v8) {
		goto mY
	}
	v9 = v8
mZ:
	dh = v9
cJ:
	Lk = *(*int32)(unsafe.Add(a, _consts[37]))
	kO = Lk + q
	*(*int32)(unsafe.Add(a, uint32(kO))) = 2
	if dh == 0 {
		goto m0
	}
	wb = dh
m1:
	*(*int64)(unsafe.Add(a, uint32(kO+8)+16)) = wb
	Xw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = Xw
	Xx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = Xx
	kP = b + 1792
	D = *(*float64)(unsafe.Add(a, uint32(kP)))
	wc = *(*int64)(unsafe.Add(a, uint32(kP)+8))
	wd = wc + -1
	if 3 < uint64(wd) {
		goto Y
	}
	switch base.I32_wrap_i64(wd) {
	default:
	case 1, 2:
		goto Y
	case 3:
		goto m2
	}
	we = base.I64_reinterpret_f64(D)
	if 18444492273895866367 < uint64(we) {
		goto m3
	}
	wf = we
m4:
	di = wf
cK:
	Ln = *(*int32)(unsafe.Add(a, _consts[37]))
	kT = Ln + q
	*(*int32)(unsafe.Add(a, uint32(kT))) = 3
	if di == 0 {
		goto m5
	}
	wh = di
m6:
	*(*int64)(unsafe.Add(a, uint32(kT+16)+16)) = wh
	Xy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = Xy
	Xz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = Xz
	kU = b + 1776
	E = *(*float64)(unsafe.Add(a, uint32(kU)))
	wi = *(*int64)(unsafe.Add(a, uint32(kU)+8))
	wj = wi + -1
	if 3 < uint64(wj) {
		goto Z
	}
	switch base.I32_wrap_i64(wj) {
	default:
	case 1, 2:
		goto Z
	case 3:
		goto m7
	}
	wk = base.I64_reinterpret_f64(E)
	if 18444492273895866367 < uint64(wk) {
		goto m8
	}
	wl = wk
m9:
	dj = wl
cL:
	Lq = *(*int32)(unsafe.Add(a, _consts[37]))
	kY = Lq + q
	*(*int32)(unsafe.Add(a, uint32(kY))) = 4
	if dj == 0 {
		goto na
	}
	wn = dj
nb:
	*(*int64)(unsafe.Add(a, uint32(kY+24)+16)) = wn
	XA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = XA
	XB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = XB
	kZ = b + 1760
	F = *(*float64)(unsafe.Add(a, uint32(kZ)))
	wo = *(*int64)(unsafe.Add(a, uint32(kZ)+8))
	wp = wo + -1
	if 3 < uint64(wp) {
		goto aa
	}
	switch base.I32_wrap_i64(wp) {
	default:
	case 1, 2:
		goto aa
	case 3:
		goto nc
	}
	wq = base.I64_reinterpret_f64(F)
	if 18444492273895866367 < uint64(wq) {
		goto nd
	}
	wr = wq
ne:
	dk = wr
cM:
	Lt = *(*int32)(unsafe.Add(a, _consts[37]))
	k3 = Lt + q
	*(*int32)(unsafe.Add(a, uint32(k3))) = 5
	if dk == 0 {
		goto nf
	}
	wt = dk
ng:
	*(*int64)(unsafe.Add(a, uint32(k3+32)+16)) = wt
	*(*int32)(unsafe.Add(a, uint32(b6))) = 5
	wu = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[566]))) = wu
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[567]))) = base.F64_convert_i32_u(q)
	XC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	XD = *(*int64)(unsafe.Add(a, uint32(l2)))
	XE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[567])))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = XE
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = wu
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = XD
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = XC
	Fn804(m, b+10512, b+1744, b+1728)
	a = m.M
	Lu = m.ExcPending
	if Lu != 0 {
		goto a
	}
	goto c
cN:
	hn = vB<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(F7)) | -2251799813685248
	goto bx
bw:
	ahs = *(*float64)(unsafe.Add(a, uint32(b0)))
	F7 = ahs
	goto cN
iN:
	aB = *(*float64)(unsafe.Add(a, uint32(b0)))
	if base.F64_ge(aB, float64(0)) == 0 {
		goto nh
	}
	if base.F64_lt(aB, float64(4.294967296e+09)) != 0 {
		F7 = aB
		goto cN
	}
nh:
	if base.F64_ge(aB, float64(2.251799813685248e+15)) == 0 {
		goto cO
	}
	if base.F64_lt(aB, float64(2.251804108652544e+15)) == 0 {
		goto cO
	}
	kp = base.I32_trunc_sat_f64_u(base.F64_add(aB, float64(-2.251799813685248e+15)))
ni:
	hn = base.I64_extend_i32_u(kp) | -2212217395085312
	goto bx
iO:
	vE = 9221120237041090560
	goto iP
cO:
	K0 = 0
	kn = Fn1738(m, K0, 4)
	a = m.M
	K1 = *(*int32)(unsafe.Add(a, _consts[37]))
	es = kn + K1
	vF = base.I64_trunc_sat_f64_u(base.F64_abs(aB))
	*(*int64)(unsafe.Add(a, uint32(es)+8)) = vF
	*(*int32)(unsafe.Add(a, uint32(es))) = base.F64_lt(aB, float64(0))
	if uint64(vF) < 4294967296 {
		goto nj
	}
	ko = 2
nk:
	*(*int32)(unsafe.Add(a, uint32(es)+4)) = ko
	kp = kn
	goto ni
nj:
	ko = 1
	goto nk
cP:
	ho = vG<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(F8)) | -2251799813685248
	goto bz
by:
	aht = *(*float64)(unsafe.Add(a, uint32(b1)))
	F8 = aht
	goto cP
iQ:
	aC = *(*float64)(unsafe.Add(a, uint32(b1)))
	if base.F64_ge(aC, float64(0)) == 0 {
		goto nl
	}
	if base.F64_lt(aC, float64(4.294967296e+09)) != 0 {
		F8 = aC
		goto cP
	}
nl:
	if base.F64_ge(aC, float64(2.251799813685248e+15)) == 0 {
		goto cQ
	}
	if base.F64_lt(aC, float64(2.251804108652544e+15)) == 0 {
		goto cQ
	}
	ks = base.I32_trunc_sat_f64_u(base.F64_add(aC, float64(-2.251799813685248e+15)))
nm:
	ho = base.I64_extend_i32_u(ks) | -2212217395085312
	goto bz
iR:
	vJ = 9221120237041090560
	goto iS
cQ:
	K2 = 0
	kq = Fn1738(m, K2, 4)
	a = m.M
	K3 = *(*int32)(unsafe.Add(a, _consts[37]))
	et = kq + K3
	vK = base.I64_trunc_sat_f64_u(base.F64_abs(aC))
	*(*int64)(unsafe.Add(a, uint32(et)+8)) = vK
	*(*int32)(unsafe.Add(a, uint32(et))) = base.F64_lt(aC, float64(0))
	if uint64(vK) < 4294967296 {
		goto nn
	}
	kr = 2
no:
	*(*int32)(unsafe.Add(a, uint32(et)+4)) = kr
	ks = kq
	goto nm
nn:
	kr = 1
	goto no
cR:
	hp = vL<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(F9)) | -2251799813685248
	goto bB
bA:
	ahu = *(*float64)(unsafe.Add(a, uint32(b2)))
	F9 = ahu
	goto cR
iT:
	aD = *(*float64)(unsafe.Add(a, uint32(b2)))
	if base.F64_ge(aD, float64(0)) == 0 {
		goto np
	}
	if base.F64_lt(aD, float64(4.294967296e+09)) != 0 {
		F9 = aD
		goto cR
	}
np:
	if base.F64_ge(aD, float64(2.251799813685248e+15)) == 0 {
		goto cS
	}
	if base.F64_lt(aD, float64(2.251804108652544e+15)) == 0 {
		goto cS
	}
	kv = base.I32_trunc_sat_f64_u(base.F64_add(aD, float64(-2.251799813685248e+15)))
nq:
	hp = base.I64_extend_i32_u(kv) | -2212217395085312
	goto bB
iU:
	vO = 9221120237041090560
	goto iV
cS:
	K4 = 0
	kt = Fn1738(m, K4, 4)
	a = m.M
	K5 = *(*int32)(unsafe.Add(a, _consts[37]))
	eu = kt + K5
	vP = base.I64_trunc_sat_f64_u(base.F64_abs(aD))
	*(*int64)(unsafe.Add(a, uint32(eu)+8)) = vP
	*(*int32)(unsafe.Add(a, uint32(eu))) = base.F64_lt(aD, float64(0))
	if uint64(vP) < 4294967296 {
		goto nr
	}
	ku = 2
ns:
	*(*int32)(unsafe.Add(a, uint32(eu)+4)) = ku
	kv = kt
	goto nq
nr:
	ku = 1
	goto ns
cT:
	hq = vQ<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(Ga)) | -2251799813685248
	goto bD
bC:
	ahv = *(*float64)(unsafe.Add(a, uint32(b3)))
	Ga = ahv
	goto cT
iW:
	aE = *(*float64)(unsafe.Add(a, uint32(b3)))
	if base.F64_ge(aE, float64(0)) == 0 {
		goto nt
	}
	if base.F64_lt(aE, float64(4.294967296e+09)) != 0 {
		Ga = aE
		goto cT
	}
nt:
	if base.F64_ge(aE, float64(2.251799813685248e+15)) == 0 {
		goto cU
	}
	if base.F64_lt(aE, float64(2.251804108652544e+15)) == 0 {
		goto cU
	}
	ky = base.I32_trunc_sat_f64_u(base.F64_add(aE, float64(-2.251799813685248e+15)))
nu:
	hq = base.I64_extend_i32_u(ky) | -2212217395085312
	goto bD
iX:
	vT = 9221120237041090560
	goto iY
cU:
	K6 = 0
	kw = Fn1738(m, K6, 4)
	a = m.M
	K7 = *(*int32)(unsafe.Add(a, _consts[37]))
	ev = kw + K7
	vU = base.I64_trunc_sat_f64_u(base.F64_abs(aE))
	*(*int64)(unsafe.Add(a, uint32(ev)+8)) = vU
	*(*int32)(unsafe.Add(a, uint32(ev))) = base.F64_lt(aE, float64(0))
	if uint64(vU) < 4294967296 {
		goto nv
	}
	kx = 2
nw:
	*(*int32)(unsafe.Add(a, uint32(ev)+4)) = kx
	ky = kw
	goto nu
nv:
	kx = 1
	goto nw
cV:
	hr = vV<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(Gb)) | -2251799813685248
	goto bF
bE:
	ahw = *(*float64)(unsafe.Add(a, uint32(b4)))
	Gb = ahw
	goto cV
iZ:
	aF = *(*float64)(unsafe.Add(a, uint32(b4)))
	if base.F64_ge(aF, float64(0)) == 0 {
		goto nx
	}
	if base.F64_lt(aF, float64(4.294967296e+09)) != 0 {
		Gb = aF
		goto cV
	}
nx:
	if base.F64_ge(aF, float64(2.251799813685248e+15)) == 0 {
		goto cW
	}
	if base.F64_lt(aF, float64(2.251804108652544e+15)) == 0 {
		goto cW
	}
	kB = base.I32_trunc_sat_f64_u(base.F64_add(aF, float64(-2.251799813685248e+15)))
ny:
	hr = base.I64_extend_i32_u(kB) | -2212217395085312
	goto bF
i0:
	vY = 9221120237041090560
	goto i1
cW:
	K8 = 0
	kz = Fn1738(m, K8, 4)
	a = m.M
	K9 = *(*int32)(unsafe.Add(a, _consts[37]))
	ew = kz + K9
	vZ = base.I64_trunc_sat_f64_u(base.F64_abs(aF))
	*(*int64)(unsafe.Add(a, uint32(ew)+8)) = vZ
	*(*int32)(unsafe.Add(a, uint32(ew))) = base.F64_lt(aF, float64(0))
	if uint64(vZ) < 4294967296 {
		goto nz
	}
	kA = 2
nA:
	*(*int32)(unsafe.Add(a, uint32(ew)+4)) = kA
	kB = kz
	goto ny
nz:
	kA = 1
	goto nA
mQ:
	Ld = Fn1760(m, kE, kD)
	a = m.M
	q = Ld
	goto mR
W:
	dg = v0<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(B)) | -2251799813685248
	goto cI
mS:
	if base.F64_ge(B, float64(0)) == 0 {
		goto nB
	}
	if base.F64_lt(B, float64(4.294967296e+09)) != 0 {
		goto W
	}
nB:
	if base.F64_ge(B, float64(2.251799813685248e+15)) == 0 {
		goto cX
	}
	if base.F64_lt(B, float64(2.251804108652544e+15)) == 0 {
		goto cX
	}
	kI = base.I32_trunc_sat_f64_u(base.F64_add(B, float64(-2.251799813685248e+15)))
nC:
	dg = base.I64_extend_i32_u(kI) | -2212217395085312
	goto cI
mT:
	v3 = 9221120237041090560
	goto mU
cX:
	Le = 0
	kG = Fn1738(m, Le, 4)
	a = m.M
	Lf = *(*int32)(unsafe.Add(a, _consts[37]))
	ey = kG + Lf
	v4 = base.I64_trunc_sat_f64_u(base.F64_abs(B))
	*(*int64)(unsafe.Add(a, uint32(ey)+8)) = v4
	*(*int32)(unsafe.Add(a, uint32(ey))) = base.F64_lt(B, float64(0))
	if uint64(v4) < 4294967296 {
		goto nD
	}
	kH = 2
nE:
	*(*int32)(unsafe.Add(a, uint32(ey)+4)) = kH
	kI = kG
	goto nC
nD:
	kH = 1
	goto nE
mV:
	v5 = -2243003720663040
	goto mW
X:
	dh = v6<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(C)) | -2251799813685248
	goto cJ
mX:
	if base.F64_ge(C, float64(0)) == 0 {
		goto nF
	}
	if base.F64_lt(C, float64(4.294967296e+09)) != 0 {
		goto X
	}
nF:
	if base.F64_ge(C, float64(2.251799813685248e+15)) == 0 {
		goto cY
	}
	if base.F64_lt(C, float64(2.251804108652544e+15)) == 0 {
		goto cY
	}
	kN = base.I32_trunc_sat_f64_u(base.F64_add(C, float64(-2.251799813685248e+15)))
nG:
	dh = base.I64_extend_i32_u(kN) | -2212217395085312
	goto cJ
mY:
	v9 = 9221120237041090560
	goto mZ
cY:
	Li = 0
	kL = Fn1738(m, Li, 4)
	a = m.M
	Lj = *(*int32)(unsafe.Add(a, _consts[37]))
	ez = kL + Lj
	wa = base.I64_trunc_sat_f64_u(base.F64_abs(C))
	*(*int64)(unsafe.Add(a, uint32(ez)+8)) = wa
	*(*int32)(unsafe.Add(a, uint32(ez))) = base.F64_lt(C, float64(0))
	if uint64(wa) < 4294967296 {
		goto nH
	}
	kM = 2
nI:
	*(*int32)(unsafe.Add(a, uint32(ez)+4)) = kM
	kN = kL
	goto nG
nH:
	kM = 1
	goto nI
m0:
	wb = -2243003720663040
	goto m1
Y:
	di = wc<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(D)) | -2251799813685248
	goto cK
m2:
	if base.F64_ge(D, float64(0)) == 0 {
		goto nJ
	}
	if base.F64_lt(D, float64(4.294967296e+09)) != 0 {
		goto Y
	}
nJ:
	if base.F64_ge(D, float64(2.251799813685248e+15)) == 0 {
		goto cZ
	}
	if base.F64_lt(D, float64(2.251804108652544e+15)) == 0 {
		goto cZ
	}
	kS = base.I32_trunc_sat_f64_u(base.F64_add(D, float64(-2.251799813685248e+15)))
nK:
	di = base.I64_extend_i32_u(kS) | -2212217395085312
	goto cK
m3:
	wf = 9221120237041090560
	goto m4
cZ:
	Ll = 0
	kQ = Fn1738(m, Ll, 4)
	a = m.M
	Lm = *(*int32)(unsafe.Add(a, _consts[37]))
	eA = kQ + Lm
	wg = base.I64_trunc_sat_f64_u(base.F64_abs(D))
	*(*int64)(unsafe.Add(a, uint32(eA)+8)) = wg
	*(*int32)(unsafe.Add(a, uint32(eA))) = base.F64_lt(D, float64(0))
	if uint64(wg) < 4294967296 {
		goto nL
	}
	kR = 2
nM:
	*(*int32)(unsafe.Add(a, uint32(eA)+4)) = kR
	kS = kQ
	goto nK
nL:
	kR = 1
	goto nM
m5:
	wh = -2243003720663040
	goto m6
Z:
	dj = wi<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(E)) | -2251799813685248
	goto cL
m7:
	if base.F64_ge(E, float64(0)) == 0 {
		goto nN
	}
	if base.F64_lt(E, float64(4.294967296e+09)) != 0 {
		goto Z
	}
nN:
	if base.F64_ge(E, float64(2.251799813685248e+15)) == 0 {
		goto c0
	}
	if base.F64_lt(E, float64(2.251804108652544e+15)) == 0 {
		goto c0
	}
	kX = base.I32_trunc_sat_f64_u(base.F64_add(E, float64(-2.251799813685248e+15)))
nO:
	dj = base.I64_extend_i32_u(kX) | -2212217395085312
	goto cL
m8:
	wl = 9221120237041090560
	goto m9
c0:
	Lo = 0
	kV = Fn1738(m, Lo, 4)
	a = m.M
	Lp = *(*int32)(unsafe.Add(a, _consts[37]))
	eB = kV + Lp
	wm = base.I64_trunc_sat_f64_u(base.F64_abs(E))
	*(*int64)(unsafe.Add(a, uint32(eB)+8)) = wm
	*(*int32)(unsafe.Add(a, uint32(eB))) = base.F64_lt(E, float64(0))
	if uint64(wm) < 4294967296 {
		goto nP
	}
	kW = 2
nQ:
	*(*int32)(unsafe.Add(a, uint32(eB)+4)) = kW
	kX = kV
	goto nO
nP:
	kW = 1
	goto nQ
na:
	wn = -2243003720663040
	goto nb
aa:
	dk = wo<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(F)) | -2251799813685248
	goto cM
nc:
	if base.F64_ge(F, float64(0)) == 0 {
		goto nR
	}
	if base.F64_lt(F, float64(4.294967296e+09)) != 0 {
		goto aa
	}
nR:
	if base.F64_ge(F, float64(2.251799813685248e+15)) == 0 {
		goto c1
	}
	if base.F64_lt(F, float64(2.251804108652544e+15)) == 0 {
		goto c1
	}
	k2 = base.I32_trunc_sat_f64_u(base.F64_add(F, float64(-2.251799813685248e+15)))
nS:
	dk = base.I64_extend_i32_u(k2) | -2212217395085312
	goto cM
nd:
	wr = 9221120237041090560
	goto ne
c1:
	Lr = 0
	k0 = Fn1738(m, Lr, 4)
	a = m.M
	Ls = *(*int32)(unsafe.Add(a, _consts[37]))
	eC = k0 + Ls
	ws = base.I64_trunc_sat_f64_u(base.F64_abs(F))
	*(*int64)(unsafe.Add(a, uint32(eC)+8)) = ws
	*(*int32)(unsafe.Add(a, uint32(eC))) = base.F64_lt(F, float64(0))
	if uint64(ws) < 4294967296 {
		goto nT
	}
	k1 = 2
nU:
	*(*int32)(unsafe.Add(a, uint32(eC)+4)) = k1
	k2 = k0
	goto nS
nT:
	k1 = 1
	goto nU
nf:
	wt = -2243003720663040
	goto ng
c2:
	hs = ww<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(Gc)) | -2251799813685248
	goto cz
cy:
	ahx = *(*float64)(unsafe.Add(a, uint32(b7)))
	Gc = ahx
	goto c2
mB:
	aG = *(*float64)(unsafe.Add(a, uint32(b7)))
	if base.F64_ge(aG, float64(0)) == 0 {
		goto nV
	}
	if base.F64_lt(aG, float64(4.294967296e+09)) != 0 {
		Gc = aG
		goto c2
	}
nV:
	if base.F64_ge(aG, float64(2.251799813685248e+15)) == 0 {
		goto c3
	}
	if base.F64_lt(aG, float64(2.251804108652544e+15)) == 0 {
		goto c3
	}
	k6 = base.I32_trunc_sat_f64_u(base.F64_add(aG, float64(-2.251799813685248e+15)))
nW:
	hs = base.I64_extend_i32_u(k6) | -2212217395085312
	goto cz
mC:
	wz = 9221120237041090560
	goto mD
c3:
	Lw = 0
	k4 = Fn1738(m, Lw, 4)
	a = m.M
	Lx = *(*int32)(unsafe.Add(a, _consts[37]))
	eD = k4 + Lx
	wA = base.I64_trunc_sat_f64_u(base.F64_abs(aG))
	*(*int64)(unsafe.Add(a, uint32(eD)+8)) = wA
	*(*int32)(unsafe.Add(a, uint32(eD))) = base.F64_lt(aG, float64(0))
	if uint64(wA) < 4294967296 {
		goto nX
	}
	k5 = 2
nY:
	*(*int32)(unsafe.Add(a, uint32(eD)+4)) = k5
	k6 = k4
	goto nW
nX:
	k5 = 1
	goto nY
c4:
	ht = wB<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(Gd)) | -2251799813685248
	goto cB
cA:
	ahy = *(*float64)(unsafe.Add(a, uint32(b8)))
	Gd = ahy
	goto c4
mE:
	aH = *(*float64)(unsafe.Add(a, uint32(b8)))
	if base.F64_ge(aH, float64(0)) == 0 {
		goto nZ
	}
	if base.F64_lt(aH, float64(4.294967296e+09)) != 0 {
		Gd = aH
		goto c4
	}
nZ:
	if base.F64_ge(aH, float64(2.251799813685248e+15)) == 0 {
		goto c5
	}
	if base.F64_lt(aH, float64(2.251804108652544e+15)) == 0 {
		goto c5
	}
	k9 = base.I32_trunc_sat_f64_u(base.F64_add(aH, float64(-2.251799813685248e+15)))
n0:
	ht = base.I64_extend_i32_u(k9) | -2212217395085312
	goto cB
mF:
	wE = 9221120237041090560
	goto mG
c5:
	Ly = 0
	k7 = Fn1738(m, Ly, 4)
	a = m.M
	Lz = *(*int32)(unsafe.Add(a, _consts[37]))
	eE = k7 + Lz
	wF = base.I64_trunc_sat_f64_u(base.F64_abs(aH))
	*(*int64)(unsafe.Add(a, uint32(eE)+8)) = wF
	*(*int32)(unsafe.Add(a, uint32(eE))) = base.F64_lt(aH, float64(0))
	if uint64(wF) < 4294967296 {
		goto n1
	}
	k8 = 2
n2:
	*(*int32)(unsafe.Add(a, uint32(eE)+4)) = k8
	k9 = k7
	goto n0
n1:
	k8 = 1
	goto n2
c6:
	hu = wG<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(Ge)) | -2251799813685248
	goto cD
cC:
	ahz = *(*float64)(unsafe.Add(a, uint32(b9)))
	Ge = ahz
	goto c6
mH:
	aI = *(*float64)(unsafe.Add(a, uint32(b9)))
	if base.F64_ge(aI, float64(0)) == 0 {
		goto n3
	}
	if base.F64_lt(aI, float64(4.294967296e+09)) != 0 {
		Ge = aI
		goto c6
	}
n3:
	if base.F64_ge(aI, float64(2.251799813685248e+15)) == 0 {
		goto c7
	}
	if base.F64_lt(aI, float64(2.251804108652544e+15)) == 0 {
		goto c7
	}
	lc = base.I32_trunc_sat_f64_u(base.F64_add(aI, float64(-2.251799813685248e+15)))
n4:
	hu = base.I64_extend_i32_u(lc) | -2212217395085312
	goto cD
mI:
	wJ = 9221120237041090560
	goto mJ
c7:
	LA = 0
	la = Fn1738(m, LA, 4)
	a = m.M
	LB = *(*int32)(unsafe.Add(a, _consts[37]))
	eF = la + LB
	wK = base.I64_trunc_sat_f64_u(base.F64_abs(aI))
	*(*int64)(unsafe.Add(a, uint32(eF)+8)) = wK
	*(*int32)(unsafe.Add(a, uint32(eF))) = base.F64_lt(aI, float64(0))
	if uint64(wK) < 4294967296 {
		goto n5
	}
	lb = 2
n6:
	*(*int32)(unsafe.Add(a, uint32(eF)+4)) = lb
	lc = la
	goto n4
n5:
	lb = 1
	goto n6
c8:
	hv = wL<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(Gf)) | -2251799813685248
	goto cF
cE:
	ahA = *(*float64)(unsafe.Add(a, uint32(ca)))
	Gf = ahA
	goto c8
mK:
	aJ = *(*float64)(unsafe.Add(a, uint32(ca)))
	if base.F64_ge(aJ, float64(0)) == 0 {
		goto n7
	}
	if base.F64_lt(aJ, float64(4.294967296e+09)) != 0 {
		Gf = aJ
		goto c8
	}
n7:
	if base.F64_ge(aJ, float64(2.251799813685248e+15)) == 0 {
		goto c9
	}
	if base.F64_lt(aJ, float64(2.251804108652544e+15)) == 0 {
		goto c9
	}
	lf = base.I32_trunc_sat_f64_u(base.F64_add(aJ, float64(-2.251799813685248e+15)))
n8:
	hv = base.I64_extend_i32_u(lf) | -2212217395085312
	goto cF
mL:
	wO = 9221120237041090560
	goto mM
c9:
	LC = 0
	ld = Fn1738(m, LC, 4)
	a = m.M
	LD = *(*int32)(unsafe.Add(a, _consts[37]))
	eG = ld + LD
	wP = base.I64_trunc_sat_f64_u(base.F64_abs(aJ))
	*(*int64)(unsafe.Add(a, uint32(eG)+8)) = wP
	*(*int32)(unsafe.Add(a, uint32(eG))) = base.F64_lt(aJ, float64(0))
	if uint64(wP) < 4294967296 {
		goto n9
	}
	le = 2
oa:
	*(*int32)(unsafe.Add(a, uint32(eG)+4)) = le
	lf = ld
	goto n8
n9:
	le = 1
	goto oa
da:
	hw = wQ<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(Gg)) | -2251799813685248
	goto cH
cG:
	ahB = *(*float64)(unsafe.Add(a, uint32(cb)))
	Gg = ahB
	goto da
mN:
	aK = *(*float64)(unsafe.Add(a, uint32(cb)))
	if base.F64_ge(aK, float64(0)) == 0 {
		goto ob
	}
	if base.F64_lt(aK, float64(4.294967296e+09)) != 0 {
		Gg = aK
		goto da
	}
ob:
	if base.F64_ge(aK, float64(2.251799813685248e+15)) == 0 {
		goto db
	}
	if base.F64_lt(aK, float64(2.251804108652544e+15)) == 0 {
		goto db
	}
	li = base.I32_trunc_sat_f64_u(base.F64_add(aK, float64(-2.251799813685248e+15)))
oc:
	hw = base.I64_extend_i32_u(li) | -2212217395085312
	goto cH
mO:
	wT = 9221120237041090560
	goto mP
db:
	LE = 0
	lg = Fn1738(m, LE, 4)
	a = m.M
	LF = *(*int32)(unsafe.Add(a, _consts[37]))
	eH = lg + LF
	wU = base.I64_trunc_sat_f64_u(base.F64_abs(aK))
	*(*int64)(unsafe.Add(a, uint32(eH)+8)) = wU
	*(*int32)(unsafe.Add(a, uint32(eH))) = base.F64_lt(aK, float64(0))
	if uint64(wU) < 4294967296 {
		goto od
	}
	lh = 2
oe:
	*(*int32)(unsafe.Add(a, uint32(eH)+4)) = lh
	li = lg
	goto oc
od:
	lh = 1
	goto oe
ip:
	lp = base.B2i32(lj != 6)
	goto iv
ir:
	LM = *(*int32)(unsafe.Add(a, uint32(eI)+4))
	by = *(*int64)(unsafe.Add(a, uint32(lk+LM)))
	if by == 0 {
		wZ = 0
		*(*int64)(unsafe.Add(a, uint32(g)+40)) = wZ
		*(*int64)(unsafe.Add(a, uint32(g)+32)) = wZ
		goto m
	}
	if !(18444492273895866367 < uint64(by)) {
		*(*int64)(unsafe.Add(a, uint32(g)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(g)+32)) = by
		goto m
	}
	if by&4398046511104 != 0 {
		Fn1739(m, g+32, by)
		a = m.M
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = int64(uint64(by)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(by))
	goto m
it:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = 4665148671816368128
	goto bt
is:
	X6 = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(g))) = X6
	X7 = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = X7
	Fn732(m, g+32, g)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = 195
	ahD = *(*float64)(unsafe.Add(a, uint32(g)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(ahD))
	goto bt
iu:
	ahE = *(*float64)(unsafe.Add(a, uint32(lm)))
	eJ = base.I32_trunc_sat_f64_u(ahE)
	if ln == eJ {
		bK = 1
		goto n
	}
	LN = 0
	eK = *(*int32)(unsafe.Add(a, _consts[37]))
	eL = eK + eJ
	LO = *(*int32)(unsafe.Add(a, uint32(eL)))
	if LO != lo {
		goto of
	}
	if w1 == 195 {
		goto og
	}
	LP = Fn1848(m, ln, eJ, lo)
	a = m.M
	bK = LP
	goto n
of:
	bK = LN
	goto n
og:
	Ya = *(*int64)(unsafe.Add(a, uint32(eL+4)))
	Yb = *(*int64)(unsafe.Add(a, uint32(eK)+uint32(_consts[512])))
	Yc = *(*int64)(unsafe.Add(a, uint32(eL+4)))
	Yd = *(*int64)(unsafe.Add(a, uint32(eK)+uint32(_consts[512])))
	bK = base.B2i32(Ya == Yb) & base.B2i32(Yc == Yd)
	goto n
ix:
	Gh = float64(1)
	goto iy
bu:
	dl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = dl
	Yi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = Yi
	if dl == 0 {
		goto bi
	}
	ahG = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	lq = base.I32_trunc_sat_f64_u(ahG)
	if dl != 7 {
		goto oh
	}
	if lq == 0 {
		goto bi
	}
oh:
	Yj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = Yj
	Yk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = Yk
	Yl = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = Yl
	Ym = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = Ym
	Fn252(m, b+10544, l1, b+2608)
	a = m.M
	LT = m.ExcPending
	if LT != 0 {
		goto a
	}
	hz = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = hz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = 4679787019872763904
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = hz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = 4680348320558743552
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = hz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = 4680353268361068544
	if base.I32_wrap_i64(dl) != 72 {
		goto oi
	}
	LU = *(*int32)(unsafe.Add(a, uint32(o+lq)+12))
	if LU == 0 {
		goto oj
	}
	Yn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = Yn
	Yo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = Yo
	Yp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = Yp
	Yq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = Yq
	Fn1867(m, b+10432, b+2528, 68168, 1087608)
	a = m.M
	LV = m.ExcPending
	if LV != 0 {
		goto a
	}
	w3 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[568]))) = w3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[569]))) = w3
	Yr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = Yr
	Ys = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = Ys
	Yt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = Yt
	Yu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = Yu
	cd = b + 2512
	w4 = *(*int64)(unsafe.Add(a, uint32(cd)+8))
	w5 = w4 + -1
	if 3 < uint64(w5) {
		goto dc
	}
	switch base.I32_wrap_i64(w5) {
	default:
	case 1, 2:
		goto dc
	case 3:
		goto ok
	}
	w6 = *(*int64)(unsafe.Add(a, uint32(cd)))
	if 18444492273895866367 < uint64(w6) {
		goto ol
	}
	w7 = w6
om:
	hA = w7
dd:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[570]))) = hA
	Yv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = Yv
	Yw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = Yw
	ce = b + 2496
	w9 = *(*int64)(unsafe.Add(a, uint32(ce)+8))
	xa = w9 + -1
	if 3 < uint64(xa) {
		goto de
	}
	switch base.I32_wrap_i64(xa) {
	default:
	case 1, 2:
		goto de
	case 3:
		goto on
	}
	xb = *(*int64)(unsafe.Add(a, uint32(ce)))
	if 18444492273895866367 < uint64(xb) {
		goto oo
	}
	xc = xb
op:
	hB = xc
df:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[571]))) = hB
	Yx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = Yx
	Yy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = Yy
	cf = b + 2480
	xe = *(*int64)(unsafe.Add(a, uint32(cf)+8))
	xf = xe + -1
	if 3 < uint64(xf) {
		goto dg
	}
	switch base.I32_wrap_i64(xf) {
	default:
	case 1, 2:
		goto dg
	case 3:
		goto oq
	}
	xg = *(*int64)(unsafe.Add(a, uint32(cf)))
	if 18444492273895866367 < uint64(xg) {
		goto or
	}
	xh = xg
os:
	hC = xh
dh:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[572]))) = hC
	Yz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = Yz
	YA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = YA
	cg = b + 2464
	xj = *(*int64)(unsafe.Add(a, uint32(cg)+8))
	xk = xj + -1
	if 3 < uint64(xk) {
		goto di
	}
	switch base.I32_wrap_i64(xk) {
	default:
	case 1, 2:
		goto di
	case 3:
		goto ot
	}
	xl = *(*int64)(unsafe.Add(a, uint32(cg)))
	if 18444492273895866367 < uint64(xl) {
		goto ou
	}
	xm = xl
ov:
	hD = xm
dj:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = hD
	YB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = YB
	YC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = YC
	ch = b + 2448
	xo = *(*int64)(unsafe.Add(a, uint32(ch)+8))
	xp = xo + -1
	if 3 < uint64(xp) {
		goto dk
	}
	switch base.I32_wrap_i64(xp) {
	default:
	case 1, 2:
		goto dk
	case 3:
		goto ow
	}
	xq = *(*int64)(unsafe.Add(a, uint32(ch)))
	if 18444492273895866367 < uint64(xq) {
		goto ox
	}
	xr = xq
oy:
	hE = xr
dl:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = hE
	YD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = YD
	YE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = YE
	YF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	YG = *(*int64)(unsafe.Add(a, uint32(l2)))
	YH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[568])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = YH
	YI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[569])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = YI
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = YG
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = YF
	Fn1195(m, b+10464, b+2432, b+2416, b+2400, 5, b+8760)
	a = m.M
	Mb = m.ExcPending
	if Mb != 0 {
		goto a
	}
	goto c
iz:
	if hx == 0 {
		goto c
	}
	Yg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = Yg
	Yh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = Yh
	eM = b + 2624
	hy = *(*int64)(unsafe.Add(a, uint32(eM)+8))
	if hy != 1 {
		goto oz
	}
	Gk = *(*float64)(unsafe.Add(a, uint32(eM)))
	Gl = float64(0)
	cc = base.F64_gt(Gk, Gl) | base.F64_lt(Gk, Gl)
ab:
	if cc == 0 {
		goto c
	}
	goto bu
oz:
	iO = *(*float64)(unsafe.Add(a, uint32(eM)))
	if hy&-129 == 67 {
		LQ = 0
		LR = *(*int32)(unsafe.Add(a, _consts[37]))
		LS = *(*int32)(unsafe.Add(a, uint32(LR+base.I32_trunc_sat_f64_u(iO))))
		cc = base.B2i32(LS != LQ)
		goto ab
	}
	if hy == 4 {
		cc = base.F64_ne(iO, float64(0))
		goto ab
	}
	cc = base.B2i32(base.I32_trunc_sat_f64_u(iO) != 0)
	goto ab
oi:
	YW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = YW
	YX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = YX
	YY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = YY
	YZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = YZ
	Fn1867(m, b+10400, b+2592, 68168, 1256520)
	a = m.M
	Mw = m.ExcPending
	if Mw != 0 {
		goto a
	}
	xY = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[575]))) = xY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[576]))) = xY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = -536561674281192
	L = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	xZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	x0 = xZ + -1
	if 3 < uint64(x0) {
		goto ac
	}
	switch base.I32_wrap_i64(x0) {
	default:
	case 1, 2:
		goto ac
	case 3:
		goto oA
	}
	x1 = base.I64_reinterpret_f64(L)
	if 18444492273895866367 < uint64(x1) {
		goto oB
	}
	x2 = x1
oC:
	hF = x2
dm:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = -536561674273024
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[579]))) = hF
	N = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	x4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	x5 = x4 + -1
	if 3 < uint64(x5) {
		goto ad
	}
	switch base.I32_wrap_i64(x5) {
	default:
	case 1, 2:
		goto ad
	case 3:
		goto oD
	}
	x6 = base.I64_reinterpret_f64(N)
	if 18444492273895866367 < uint64(x6) {
		goto oE
	}
	x7 = x6
oF:
	hG = x7
dn:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = -536561674272952
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[581]))) = hG
	Y0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = Y0
	Y1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = Y1
	Y2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	Y3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	Y4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[576])))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = Y4
	Y5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[575])))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = Y5
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = Y3
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = Y2
	Fn1195(m, b+10480, b+2576, b+2560, b+2544, 5, b+8688)
	a = m.M
	MB = m.ExcPending
	if MB != 0 {
		goto a
	}
	goto c
oj:
	lG = int32(*(*uint8)(unsafe.Add(a, _consts[538])))
	lH = 72
	lI = int32(*(*uint16)(unsafe.Add(a, uint32(lG<<1)+uint32(_consts[539]))))
	eS = lG * 12
	ci = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[540])))
	Mc = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[541])))
	if uint32(Mc) <= uint32(ci) {
		goto oG
	}
	*(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[540]))) = ci + lI
	Md = *(*int32)(unsafe.Add(a, _consts[542]))
	*(*uint8)(unsafe.Add(a, uint32(Md+int32(uint32(ci)>>4)))) = uint8(lH)
	r = ci
oH:
	cj = o + r
	*(*int64)(unsafe.Add(a, uint32(cj)+8)) = 5
	*(*int32)(unsafe.Add(a, uint32(cj)+4)) = r + 16
	*(*int32)(unsafe.Add(a, uint32(cj))) = 0
	YJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = YJ
	YK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = YK
	lJ = b + 2384
	G = *(*float64)(unsafe.Add(a, uint32(lJ)))
	xt = *(*int64)(unsafe.Add(a, uint32(lJ)+8))
	xu = xt + -1
	if 3 < uint64(xu) {
		goto ae
	}
	switch base.I32_wrap_i64(xu) {
	default:
	case 1, 2:
		goto ae
	case 3:
		goto oI
	}
	xv = base.I64_reinterpret_f64(G)
	if 18444492273895866367 < uint64(xv) {
		goto oJ
	}
	xw = xv
oK:
	dm = xw
do:
	Mh = 0
	Mi = *(*int32)(unsafe.Add(a, _consts[37]))
	lN = Mi + r
	*(*int32)(unsafe.Add(a, uint32(lN))) = 1
	if dm == 0 {
		goto oL
	}
	xy = dm
oM:
	*(*int64)(unsafe.Add(a, uint32(lN+Mh)+16)) = xy
	YL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = YL
	YM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = YM
	lO = b + 2368
	H = *(*float64)(unsafe.Add(a, uint32(lO)))
	xz = *(*int64)(unsafe.Add(a, uint32(lO)+8))
	xA = xz + -1
	if 3 < uint64(xA) {
		goto af
	}
	switch base.I32_wrap_i64(xA) {
	default:
	case 1, 2:
		goto af
	case 3:
		goto oN
	}
	xB = base.I64_reinterpret_f64(H)
	if 18444492273895866367 < uint64(xB) {
		goto oO
	}
	xC = xB
oP:
	dn = xC
dp:
	Ml = *(*int32)(unsafe.Add(a, _consts[37]))
	lS = Ml + r
	*(*int32)(unsafe.Add(a, uint32(lS))) = 2
	if dn == 0 {
		goto oQ
	}
	xE = dn
oR:
	*(*int64)(unsafe.Add(a, uint32(lS+8)+16)) = xE
	YN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = YN
	YO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = YO
	lT = b + 2352
	I = *(*float64)(unsafe.Add(a, uint32(lT)))
	xF = *(*int64)(unsafe.Add(a, uint32(lT)+8))
	xG = xF + -1
	if 3 < uint64(xG) {
		goto ag
	}
	switch base.I32_wrap_i64(xG) {
	default:
	case 1, 2:
		goto ag
	case 3:
		goto oS
	}
	xH = base.I64_reinterpret_f64(I)
	if 18444492273895866367 < uint64(xH) {
		goto oT
	}
	xI = xH
oU:
	do = xI
dq:
	Mo = *(*int32)(unsafe.Add(a, _consts[37]))
	lX = Mo + r
	*(*int32)(unsafe.Add(a, uint32(lX))) = 3
	if do == 0 {
		goto oV
	}
	xK = do
oW:
	*(*int64)(unsafe.Add(a, uint32(lX+16)+16)) = xK
	YP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = YP
	YQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = YQ
	lY = b + 2336
	J = *(*float64)(unsafe.Add(a, uint32(lY)))
	xL = *(*int64)(unsafe.Add(a, uint32(lY)+8))
	xM = xL + -1
	if 3 < uint64(xM) {
		goto ah
	}
	switch base.I32_wrap_i64(xM) {
	default:
	case 1, 2:
		goto ah
	case 3:
		goto oX
	}
	xN = base.I64_reinterpret_f64(J)
	if 18444492273895866367 < uint64(xN) {
		goto oY
	}
	xO = xN
oZ:
	dp = xO
dr:
	Mr = *(*int32)(unsafe.Add(a, _consts[37]))
	l7 = Mr + r
	*(*int32)(unsafe.Add(a, uint32(l7))) = 4
	if dp == 0 {
		goto o0
	}
	xQ = dp
o1:
	*(*int64)(unsafe.Add(a, uint32(l7+24)+16)) = xQ
	YR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = YR
	YS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = YS
	l8 = b + 2320
	K = *(*float64)(unsafe.Add(a, uint32(l8)))
	xR = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	xS = xR + -1
	if 3 < uint64(xS) {
		goto ai
	}
	switch base.I32_wrap_i64(xS) {
	default:
	case 1, 2:
		goto ai
	case 3:
		goto o2
	}
	xT = base.I64_reinterpret_f64(K)
	if 18444492273895866367 < uint64(xT) {
		goto o3
	}
	xU = xT
o4:
	dq = xU
ds:
	Mu = *(*int32)(unsafe.Add(a, _consts[37]))
	mc = Mu + r
	*(*int32)(unsafe.Add(a, uint32(mc))) = 5
	if dq == 0 {
		goto o5
	}
	xW = dq
o6:
	*(*int64)(unsafe.Add(a, uint32(mc+32)+16)) = xW
	*(*int32)(unsafe.Add(a, uint32(cj))) = 5
	xX = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = xX
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = base.F64_convert_i32_u(r)
	YT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	YU = *(*int64)(unsafe.Add(a, uint32(l2)))
	YV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[583])))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = YV
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = xX
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = YU
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = YT
	Fn804(m, b+10464, b+2304, b+2288)
	a = m.M
	Mv = m.ExcPending
	if Mv != 0 {
		goto a
	}
	goto c
dt:
	hA = w4<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(Gm)) | -2251799813685248
	goto dd
dc:
	ahH = *(*float64)(unsafe.Add(a, uint32(cd)))
	Gm = ahH
	goto dt
ok:
	aL = *(*float64)(unsafe.Add(a, uint32(cd)))
	if base.F64_ge(aL, float64(0)) == 0 {
		goto o7
	}
	if base.F64_lt(aL, float64(4.294967296e+09)) != 0 {
		Gm = aL
		goto dt
	}
o7:
	if base.F64_ge(aL, float64(2.251799813685248e+15)) == 0 {
		goto du
	}
	if base.F64_lt(aL, float64(2.251804108652544e+15)) == 0 {
		goto du
	}
	lt = base.I32_trunc_sat_f64_u(base.F64_add(aL, float64(-2.251799813685248e+15)))
o8:
	hA = base.I64_extend_i32_u(lt) | -2212217395085312
	goto dd
ol:
	w7 = 9221120237041090560
	goto om
du:
	LW = 0
	lr = Fn1738(m, LW, 4)
	a = m.M
	LX = *(*int32)(unsafe.Add(a, _consts[37]))
	eN = lr + LX
	w8 = base.I64_trunc_sat_f64_u(base.F64_abs(aL))
	*(*int64)(unsafe.Add(a, uint32(eN)+8)) = w8
	*(*int32)(unsafe.Add(a, uint32(eN))) = base.F64_lt(aL, float64(0))
	if uint64(w8) < 4294967296 {
		goto o9
	}
	ls = 2
pa:
	*(*int32)(unsafe.Add(a, uint32(eN)+4)) = ls
	lt = lr
	goto o8
o9:
	ls = 1
	goto pa
dv:
	hB = w9<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(Gn)) | -2251799813685248
	goto df
de:
	ahI = *(*float64)(unsafe.Add(a, uint32(ce)))
	Gn = ahI
	goto dv
on:
	aM = *(*float64)(unsafe.Add(a, uint32(ce)))
	if base.F64_ge(aM, float64(0)) == 0 {
		goto pb
	}
	if base.F64_lt(aM, float64(4.294967296e+09)) != 0 {
		Gn = aM
		goto dv
	}
pb:
	if base.F64_ge(aM, float64(2.251799813685248e+15)) == 0 {
		goto dw
	}
	if base.F64_lt(aM, float64(2.251804108652544e+15)) == 0 {
		goto dw
	}
	lw = base.I32_trunc_sat_f64_u(base.F64_add(aM, float64(-2.251799813685248e+15)))
pc:
	hB = base.I64_extend_i32_u(lw) | -2212217395085312
	goto df
oo:
	xc = 9221120237041090560
	goto op
dw:
	LY = 0
	lu = Fn1738(m, LY, 4)
	a = m.M
	LZ = *(*int32)(unsafe.Add(a, _consts[37]))
	eO = lu + LZ
	xd = base.I64_trunc_sat_f64_u(base.F64_abs(aM))
	*(*int64)(unsafe.Add(a, uint32(eO)+8)) = xd
	*(*int32)(unsafe.Add(a, uint32(eO))) = base.F64_lt(aM, float64(0))
	if uint64(xd) < 4294967296 {
		goto pd
	}
	lv = 2
pe:
	*(*int32)(unsafe.Add(a, uint32(eO)+4)) = lv
	lw = lu
	goto pc
pd:
	lv = 1
	goto pe
dx:
	hC = xe<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(Go)) | -2251799813685248
	goto dh
dg:
	ahJ = *(*float64)(unsafe.Add(a, uint32(cf)))
	Go = ahJ
	goto dx
oq:
	aN = *(*float64)(unsafe.Add(a, uint32(cf)))
	if base.F64_ge(aN, float64(0)) == 0 {
		goto pf
	}
	if base.F64_lt(aN, float64(4.294967296e+09)) != 0 {
		Go = aN
		goto dx
	}
pf:
	if base.F64_ge(aN, float64(2.251799813685248e+15)) == 0 {
		goto dy
	}
	if base.F64_lt(aN, float64(2.251804108652544e+15)) == 0 {
		goto dy
	}
	lz = base.I32_trunc_sat_f64_u(base.F64_add(aN, float64(-2.251799813685248e+15)))
pg:
	hC = base.I64_extend_i32_u(lz) | -2212217395085312
	goto dh
or:
	xh = 9221120237041090560
	goto os
dy:
	L0 = 0
	lx = Fn1738(m, L0, 4)
	a = m.M
	L2 = *(*int32)(unsafe.Add(a, _consts[37]))
	eP = lx + L2
	xi = base.I64_trunc_sat_f64_u(base.F64_abs(aN))
	*(*int64)(unsafe.Add(a, uint32(eP)+8)) = xi
	*(*int32)(unsafe.Add(a, uint32(eP))) = base.F64_lt(aN, float64(0))
	if uint64(xi) < 4294967296 {
		goto ph
	}
	ly = 2
pi:
	*(*int32)(unsafe.Add(a, uint32(eP)+4)) = ly
	lz = lx
	goto pg
ph:
	ly = 1
	goto pi
dz:
	hD = xj<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(Gp)) | -2251799813685248
	goto dj
di:
	ahK = *(*float64)(unsafe.Add(a, uint32(cg)))
	Gp = ahK
	goto dz
ot:
	aO = *(*float64)(unsafe.Add(a, uint32(cg)))
	if base.F64_ge(aO, float64(0)) == 0 {
		goto pj
	}
	if base.F64_lt(aO, float64(4.294967296e+09)) != 0 {
		Gp = aO
		goto dz
	}
pj:
	if base.F64_ge(aO, float64(2.251799813685248e+15)) == 0 {
		goto dA
	}
	if base.F64_lt(aO, float64(2.251804108652544e+15)) == 0 {
		goto dA
	}
	lC = base.I32_trunc_sat_f64_u(base.F64_add(aO, float64(-2.251799813685248e+15)))
pk:
	hD = base.I64_extend_i32_u(lC) | -2212217395085312
	goto dj
ou:
	xm = 9221120237041090560
	goto ov
dA:
	L3 = 0
	lA = Fn1738(m, L3, 4)
	a = m.M
	L5 = *(*int32)(unsafe.Add(a, _consts[37]))
	eQ = lA + L5
	xn = base.I64_trunc_sat_f64_u(base.F64_abs(aO))
	*(*int64)(unsafe.Add(a, uint32(eQ)+8)) = xn
	*(*int32)(unsafe.Add(a, uint32(eQ))) = base.F64_lt(aO, float64(0))
	if uint64(xn) < 4294967296 {
		goto pl
	}
	lB = 2
pm:
	*(*int32)(unsafe.Add(a, uint32(eQ)+4)) = lB
	lC = lA
	goto pk
pl:
	lB = 1
	goto pm
dB:
	hE = xo<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(Gq)) | -2251799813685248
	goto dl
dk:
	ahL = *(*float64)(unsafe.Add(a, uint32(ch)))
	Gq = ahL
	goto dB
ow:
	aP = *(*float64)(unsafe.Add(a, uint32(ch)))
	if base.F64_ge(aP, float64(0)) == 0 {
		goto pn
	}
	if base.F64_lt(aP, float64(4.294967296e+09)) != 0 {
		Gq = aP
		goto dB
	}
pn:
	if base.F64_ge(aP, float64(2.251799813685248e+15)) == 0 {
		goto dC
	}
	if base.F64_lt(aP, float64(2.251804108652544e+15)) == 0 {
		goto dC
	}
	lF = base.I32_trunc_sat_f64_u(base.F64_add(aP, float64(-2.251799813685248e+15)))
po:
	hE = base.I64_extend_i32_u(lF) | -2212217395085312
	goto dl
ox:
	xr = 9221120237041090560
	goto oy
dC:
	L9 = 0
	lD = Fn1738(m, L9, 4)
	a = m.M
	Ma = *(*int32)(unsafe.Add(a, _consts[37]))
	eR = lD + Ma
	xs = base.I64_trunc_sat_f64_u(base.F64_abs(aP))
	*(*int64)(unsafe.Add(a, uint32(eR)+8)) = xs
	*(*int32)(unsafe.Add(a, uint32(eR))) = base.F64_lt(aP, float64(0))
	if uint64(xs) < 4294967296 {
		goto pp
	}
	lE = 2
pq:
	*(*int32)(unsafe.Add(a, uint32(eR)+4)) = lE
	lF = lD
	goto po
pp:
	lE = 1
	goto pq
oG:
	Me = Fn1760(m, lI, lH)
	a = m.M
	r = Me
	goto oH
ae:
	dm = xt<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(G)) | -2251799813685248
	goto do
oI:
	if base.F64_ge(G, float64(0)) == 0 {
		goto pr
	}
	if base.F64_lt(G, float64(4.294967296e+09)) != 0 {
		goto ae
	}
pr:
	if base.F64_ge(G, float64(2.251799813685248e+15)) == 0 {
		goto dD
	}
	if base.F64_lt(G, float64(2.251804108652544e+15)) == 0 {
		goto dD
	}
	lM = base.I32_trunc_sat_f64_u(base.F64_add(G, float64(-2.251799813685248e+15)))
ps:
	dm = base.I64_extend_i32_u(lM) | -2212217395085312
	goto do
oJ:
	xw = 9221120237041090560
	goto oK
dD:
	Mf = 0
	lK = Fn1738(m, Mf, 4)
	a = m.M
	Mg = *(*int32)(unsafe.Add(a, _consts[37]))
	eT = lK + Mg
	xx = base.I64_trunc_sat_f64_u(base.F64_abs(G))
	*(*int64)(unsafe.Add(a, uint32(eT)+8)) = xx
	*(*int32)(unsafe.Add(a, uint32(eT))) = base.F64_lt(G, float64(0))
	if uint64(xx) < 4294967296 {
		goto pt
	}
	lL = 2
pu:
	*(*int32)(unsafe.Add(a, uint32(eT)+4)) = lL
	lM = lK
	goto ps
pt:
	lL = 1
	goto pu
oL:
	xy = -2243003720663040
	goto oM
af:
	dn = xz<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(H)) | -2251799813685248
	goto dp
oN:
	if base.F64_ge(H, float64(0)) == 0 {
		goto pv
	}
	if base.F64_lt(H, float64(4.294967296e+09)) != 0 {
		goto af
	}
pv:
	if base.F64_ge(H, float64(2.251799813685248e+15)) == 0 {
		goto dE
	}
	if base.F64_lt(H, float64(2.251804108652544e+15)) == 0 {
		goto dE
	}
	lR = base.I32_trunc_sat_f64_u(base.F64_add(H, float64(-2.251799813685248e+15)))
pw:
	dn = base.I64_extend_i32_u(lR) | -2212217395085312
	goto dp
oO:
	xC = 9221120237041090560
	goto oP
dE:
	Mj = 0
	lP = Fn1738(m, Mj, 4)
	a = m.M
	Mk = *(*int32)(unsafe.Add(a, _consts[37]))
	eU = lP + Mk
	xD = base.I64_trunc_sat_f64_u(base.F64_abs(H))
	*(*int64)(unsafe.Add(a, uint32(eU)+8)) = xD
	*(*int32)(unsafe.Add(a, uint32(eU))) = base.F64_lt(H, float64(0))
	if uint64(xD) < 4294967296 {
		goto px
	}
	lQ = 2
py:
	*(*int32)(unsafe.Add(a, uint32(eU)+4)) = lQ
	lR = lP
	goto pw
px:
	lQ = 1
	goto py
oQ:
	xE = -2243003720663040
	goto oR
ag:
	do = xF<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(I)) | -2251799813685248
	goto dq
oS:
	if base.F64_ge(I, float64(0)) == 0 {
		goto pz
	}
	if base.F64_lt(I, float64(4.294967296e+09)) != 0 {
		goto ag
	}
pz:
	if base.F64_ge(I, float64(2.251799813685248e+15)) == 0 {
		goto dF
	}
	if base.F64_lt(I, float64(2.251804108652544e+15)) == 0 {
		goto dF
	}
	lW = base.I32_trunc_sat_f64_u(base.F64_add(I, float64(-2.251799813685248e+15)))
pA:
	do = base.I64_extend_i32_u(lW) | -2212217395085312
	goto dq
oT:
	xI = 9221120237041090560
	goto oU
dF:
	Mm = 0
	lU = Fn1738(m, Mm, 4)
	a = m.M
	Mn = *(*int32)(unsafe.Add(a, _consts[37]))
	eV = lU + Mn
	xJ = base.I64_trunc_sat_f64_u(base.F64_abs(I))
	*(*int64)(unsafe.Add(a, uint32(eV)+8)) = xJ
	*(*int32)(unsafe.Add(a, uint32(eV))) = base.F64_lt(I, float64(0))
	if uint64(xJ) < 4294967296 {
		goto pB
	}
	lV = 2
pC:
	*(*int32)(unsafe.Add(a, uint32(eV)+4)) = lV
	lW = lU
	goto pA
pB:
	lV = 1
	goto pC
oV:
	xK = -2243003720663040
	goto oW
ah:
	dp = xL<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(J)) | -2251799813685248
	goto dr
oX:
	if base.F64_ge(J, float64(0)) == 0 {
		goto pD
	}
	if base.F64_lt(J, float64(4.294967296e+09)) != 0 {
		goto ah
	}
pD:
	if base.F64_ge(J, float64(2.251799813685248e+15)) == 0 {
		goto dG
	}
	if base.F64_lt(J, float64(2.251804108652544e+15)) == 0 {
		goto dG
	}
	l6 = base.I32_trunc_sat_f64_u(base.F64_add(J, float64(-2.251799813685248e+15)))
pE:
	dp = base.I64_extend_i32_u(l6) | -2212217395085312
	goto dr
oY:
	xO = 9221120237041090560
	goto oZ
dG:
	Mp = 0
	lZ = Fn1738(m, Mp, 4)
	a = m.M
	Mq = *(*int32)(unsafe.Add(a, _consts[37]))
	eW = lZ + Mq
	xP = base.I64_trunc_sat_f64_u(base.F64_abs(J))
	*(*int64)(unsafe.Add(a, uint32(eW)+8)) = xP
	*(*int32)(unsafe.Add(a, uint32(eW))) = base.F64_lt(J, float64(0))
	if uint64(xP) < 4294967296 {
		goto pF
	}
	l5 = 2
pG:
	*(*int32)(unsafe.Add(a, uint32(eW)+4)) = l5
	l6 = lZ
	goto pE
pF:
	l5 = 1
	goto pG
o0:
	xQ = -2243003720663040
	goto o1
ai:
	dq = xR<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(K)) | -2251799813685248
	goto ds
o2:
	if base.F64_ge(K, float64(0)) == 0 {
		goto pH
	}
	if base.F64_lt(K, float64(4.294967296e+09)) != 0 {
		goto ai
	}
pH:
	if base.F64_ge(K, float64(2.251799813685248e+15)) == 0 {
		goto dH
	}
	if base.F64_lt(K, float64(2.251804108652544e+15)) == 0 {
		goto dH
	}
	mb = base.I32_trunc_sat_f64_u(base.F64_add(K, float64(-2.251799813685248e+15)))
pI:
	dq = base.I64_extend_i32_u(mb) | -2212217395085312
	goto ds
o3:
	xU = 9221120237041090560
	goto o4
dH:
	Ms = 0
	l9 = Fn1738(m, Ms, 4)
	a = m.M
	Mt = *(*int32)(unsafe.Add(a, _consts[37]))
	eX = l9 + Mt
	xV = base.I64_trunc_sat_f64_u(base.F64_abs(K))
	*(*int64)(unsafe.Add(a, uint32(eX)+8)) = xV
	*(*int32)(unsafe.Add(a, uint32(eX))) = base.F64_lt(K, float64(0))
	if uint64(xV) < 4294967296 {
		goto pJ
	}
	ma = 2
pK:
	*(*int32)(unsafe.Add(a, uint32(eX)+4)) = ma
	mb = l9
	goto pI
pJ:
	ma = 1
	goto pK
o5:
	xW = -2243003720663040
	goto o6
ac:
	hF = xZ<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(L)) | -2251799813685248
	goto dm
oA:
	if base.F64_ge(L, float64(0)) == 0 {
		goto pL
	}
	if base.F64_lt(L, float64(4.294967296e+09)) != 0 {
		goto ac
	}
pL:
	if base.F64_ge(L, float64(2.251799813685248e+15)) == 0 {
		goto dI
	}
	if base.F64_lt(L, float64(2.251804108652544e+15)) == 0 {
		goto dI
	}
	mf = base.I32_trunc_sat_f64_u(base.F64_add(L, float64(-2.251799813685248e+15)))
pM:
	hF = base.I64_extend_i32_u(mf) | -2212217395085312
	goto dm
oB:
	x2 = 9221120237041090560
	goto oC
dI:
	Mx = 0
	md = Fn1738(m, Mx, 4)
	a = m.M
	My = *(*int32)(unsafe.Add(a, _consts[37]))
	eY = md + My
	x3 = base.I64_trunc_sat_f64_u(base.F64_abs(L))
	*(*int64)(unsafe.Add(a, uint32(eY)+8)) = x3
	*(*int32)(unsafe.Add(a, uint32(eY))) = base.F64_lt(L, float64(0))
	if uint64(x3) < 4294967296 {
		goto pN
	}
	me = 2
pO:
	*(*int32)(unsafe.Add(a, uint32(eY)+4)) = me
	mf = md
	goto pM
pN:
	me = 1
	goto pO
ad:
	hG = x4<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(N)) | -2251799813685248
	goto dn
oD:
	if base.F64_ge(N, float64(0)) == 0 {
		goto pP
	}
	if base.F64_lt(N, float64(4.294967296e+09)) != 0 {
		goto ad
	}
pP:
	if base.F64_ge(N, float64(2.251799813685248e+15)) == 0 {
		goto dJ
	}
	if base.F64_lt(N, float64(2.251804108652544e+15)) == 0 {
		goto dJ
	}
	mi = base.I32_trunc_sat_f64_u(base.F64_add(N, float64(-2.251799813685248e+15)))
pQ:
	hG = base.I64_extend_i32_u(mi) | -2212217395085312
	goto dn
oE:
	x7 = 9221120237041090560
	goto oF
dJ:
	Mz = 0
	mg = Fn1738(m, Mz, 4)
	a = m.M
	MA = *(*int32)(unsafe.Add(a, _consts[37]))
	eZ = mg + MA
	x8 = base.I64_trunc_sat_f64_u(base.F64_abs(N))
	*(*int64)(unsafe.Add(a, uint32(eZ)+8)) = x8
	*(*int32)(unsafe.Add(a, uint32(eZ))) = base.F64_lt(N, float64(0))
	if uint64(x8) < 4294967296 {
		goto pR
	}
	mh = 2
pS:
	*(*int32)(unsafe.Add(a, uint32(eZ)+4)) = mh
	mi = mg
	goto pQ
pR:
	mh = 1
	goto pS
bq:
	mj = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if mj != 33 {
		goto pT
	}
	Zb = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = Zb
	Zc = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = Zc
	MG = 0
	MH = m.G0
	h = MH - 48
	m.G0 = h
	mk = *(*int32)(unsafe.Add(a, _consts[37]))
	ahM = *(*float64)(unsafe.Add(a, uint32(b+1296)))
	e1 = mk + base.I32_trunc_sat_f64_u(ahM)
	MI = *(*int32)(unsafe.Add(a, uint32(e1)))
	if MI == MG {
		goto pU
	}
	MJ = *(*int32)(unsafe.Add(a, uint32(e1)+8))
	if MJ != 0 {
		goto pV
	}
pU:
	yb = 0
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = yb
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = yb
t:
	yd = *(*int64)(unsafe.Add(a, uint32(h)+40))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = yd
	Zd = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = Zd
	ml = base.I32_wrap_i64(yd)
	if ml == 33 {
		goto pW
	}
	if ml != 6 {
		goto pX
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[584]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[585]))) = 4665131079630323712
dK:
	m.G0 = h + 48
	Zg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[584])))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = Zg
	Zh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[585])))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = Zh
	mm = b + 1280
	mn = 7648
	mo = 8
	ye = *(*int64)(unsafe.Add(a, uint32(mm)+8))
	if ye&-129 == 67 {
		goto pY
	}
	bL = 0
u:
	mp = base.B2i32(bL == 0)
pZ:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = base.F64_convert_i32_u(mp)
	yf = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = yf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = yf
	Zm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = Zm
	goto L
il:
	if hH == 0 {
		goto L
	}
	Y9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = Y9
	Za = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = Za
	e0 = b + 1312
	hI = *(*int64)(unsafe.Add(a, uint32(e0)+8))
	if hI != 1 {
		goto p0
	}
	Gt = *(*float64)(unsafe.Add(a, uint32(e0)))
	Gu = float64(0)
	ck = base.F64_gt(Gt, Gu) | base.F64_lt(Gt, Gu)
aj:
	if ck == 0 {
		goto L
	}
	goto bq
p0:
	iP = *(*float64)(unsafe.Add(a, uint32(e0)))
	if hI&-129 == 67 {
		MD = 0
		ME = *(*int32)(unsafe.Add(a, _consts[37]))
		MF = *(*int32)(unsafe.Add(a, uint32(ME+base.I32_trunc_sat_f64_u(iP))))
		ck = base.B2i32(MF != MD)
		goto aj
	}
	if hI == 4 {
		ck = base.F64_ne(iP, float64(0))
		goto aj
	}
	ck = base.B2i32(base.I32_trunc_sat_f64_u(iP) != 0)
	goto aj
pT:
	mp = base.B2i32(mj != 6)
	goto pZ
pV:
	MK = *(*int32)(unsafe.Add(a, uint32(e1)+4))
	bz = *(*int64)(unsafe.Add(a, uint32(mk+MK)))
	if bz == 0 {
		yc = 0
		*(*int64)(unsafe.Add(a, uint32(h)+40)) = yc
		*(*int64)(unsafe.Add(a, uint32(h)+32)) = yc
		goto t
	}
	if !(18444492273895866367 < uint64(bz)) {
		*(*int64)(unsafe.Add(a, uint32(h)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(h)+32)) = bz
		goto t
	}
	if bz&4398046511104 != 0 {
		Fn1739(m, h+32, bz)
		a = m.M
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = int64(uint64(bz)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(bz))
	goto t
pX:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[584]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[585]))) = 4665148671816368128
	goto dK
pW:
	Ze = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(h))) = Ze
	Zf = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = Zf
	Fn732(m, h+32, h)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[584]))) = 195
	ahN = *(*float64)(unsafe.Add(a, uint32(h)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[585]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(ahN))
	goto dK
pY:
	ahO = *(*float64)(unsafe.Add(a, uint32(mm)))
	e2 = base.I32_trunc_sat_f64_u(ahO)
	if mn == e2 {
		bL = 1
		goto u
	}
	ML = 0
	e3 = *(*int32)(unsafe.Add(a, _consts[37]))
	e4 = e3 + e2
	MM = *(*int32)(unsafe.Add(a, uint32(e4)))
	if MM != mo {
		goto p1
	}
	if ye == 195 {
		goto p2
	}
	MN = Fn1848(m, mn, e2, mo)
	a = m.M
	bL = MN
	goto u
p1:
	bL = ML
	goto u
p2:
	Zi = *(*int64)(unsafe.Add(a, uint32(e4+4)))
	Zj = *(*int64)(unsafe.Add(a, uint32(e3)+uint32(_consts[512])))
	Zk = *(*int64)(unsafe.Add(a, uint32(e4+4)))
	Zl = *(*int64)(unsafe.Add(a, uint32(e3)+uint32(_consts[512])))
	bL = base.B2i32(Zi == Zj) & base.B2i32(Zk == Zl)
	goto u
br:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 2
	MR = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if MR != 5 {
		goto p3
	}
	Gz = float64(0)
p4:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = Gz
	goto M
im:
	if hJ == 0 {
		goto M
	}
	Zo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = Zo
	Zp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = Zp
	e5 = b + 1264
	hK = *(*int64)(unsafe.Add(a, uint32(e5)+8))
	if hK != 1 {
		goto p5
	}
	Gx = *(*float64)(unsafe.Add(a, uint32(e5)))
	Gy = float64(0)
	cl = base.F64_gt(Gx, Gy) | base.F64_lt(Gx, Gy)
ak:
	if cl == 0 {
		goto M
	}
	goto br
p5:
	iQ = *(*float64)(unsafe.Add(a, uint32(e5)))
	if hK&-129 == 67 {
		MO = 0
		MP = *(*int32)(unsafe.Add(a, _consts[37]))
		MQ = *(*int32)(unsafe.Add(a, uint32(MP+base.I32_trunc_sat_f64_u(iQ))))
		cl = base.B2i32(MQ != MO)
		goto ak
	}
	if hK == 4 {
		cl = base.F64_ne(iQ, float64(0))
		goto ak
	}
	cl = base.B2i32(base.I32_trunc_sat_f64_u(iQ) != 0)
	goto ak
p3:
	Gz = float64(1)
	goto p4
bs:
	MV = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if MV != 72 {
		goto p6
	}
	ahP = *(*float64)(unsafe.Add(a, uint32(l2)))
	MW = *(*int32)(unsafe.Add(a, uint32(o+base.I32_trunc_sat_f64_u(ahP))+12))
	if MW == 0 {
		goto p7
	}
	Zt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = Zt
	Zu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = Zu
	Zv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = Zv
	Zw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = Zw
	Fn1867(m, b+10528, b+1136, 68168, 1087680)
	a = m.M
	MX = m.ExcPending
	if MX != 0 {
		goto a
	}
	dr = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[586]))) = dr
	yg = 4680366462500601856
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[587]))) = yg
	yh = 4679787019872763904
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[588]))) = yh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[589]))) = dr
	yi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = yi
	yj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = yj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = yi
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = yj
	Zx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	Zy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = yh
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = Zy
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = Zx
	Zz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = Zz
	ZA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ZA
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = yg
	Fn1696(m, b+10560, b+1120, b+1104, b+1088, b+1072, b+1056)
	a = m.M
	MY = m.ExcPending
	if MY != 0 {
		goto a
	}
	goto c
in:
	if hL == 0 {
		goto c
	}
	Zr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = Zr
	Zs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = Zs
	e6 = b + 1248
	hM = *(*int64)(unsafe.Add(a, uint32(e6)+8))
	if hM != 1 {
		goto p8
	}
	GC = *(*float64)(unsafe.Add(a, uint32(e6)))
	GD = float64(0)
	cm = base.F64_gt(GC, GD) | base.F64_lt(GC, GD)
al:
	if cm == 0 {
		goto c
	}
	goto bs
p8:
	iR = *(*float64)(unsafe.Add(a, uint32(e6)))
	if hM&-129 == 67 {
		MS = 0
		MT = *(*int32)(unsafe.Add(a, _consts[37]))
		MU = *(*int32)(unsafe.Add(a, uint32(MT+base.I32_trunc_sat_f64_u(iR))))
		cm = base.B2i32(MU != MS)
		goto al
	}
	if hM == 4 {
		cm = base.F64_ne(iR, float64(0))
		goto al
	}
	cm = base.B2i32(base.I32_trunc_sat_f64_u(iR) != 0)
	goto al
p6:
	ZG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = ZG
	ZH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = ZH
	ZI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = ZI
	ZJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = ZJ
	Fn1867(m, b+10400, b+1232, 68168, 1256592)
	a = m.M
	Nd = m.ExcPending
	if Nd != 0 {
		goto a
	}
	dv = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[590]))) = dv
	yI = 4679787019872763904
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[591]))) = yI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[592]))) = dv
	yJ = 4680366462500601856
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[593]))) = yJ
	ZK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = ZK
	ZL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ZL
	ZM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ZN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = yI
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = ZN
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ZM
	ZO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ZO
	ZP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ZP
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = yJ
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = dv
	Fn1696(m, b+10576, b+1216, b+1200, b+1184, b+1168, b+1152)
	a = m.M
	Ne = m.ExcPending
	if Ne != 0 {
		goto a
	}
	goto c
p7:
	mq = int32(*(*uint8)(unsafe.Add(a, _consts[594])))
	mr = 72
	ms = int32(*(*uint16)(unsafe.Add(a, uint32(mq<<1)+uint32(_consts[539]))))
	e7 = mq * 12
	cn = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[540])))
	MZ = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[541])))
	if uint32(MZ) <= uint32(cn) {
		goto p9
	}
	*(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[540]))) = cn + ms
	M0 = *(*int32)(unsafe.Add(a, _consts[542]))
	*(*uint8)(unsafe.Add(a, uint32(M0+int32(uint32(cn)>>4)))) = uint8(mr)
	bu = cn
qa:
	co = o + bu
	yk = 3
	*(*int64)(unsafe.Add(a, uint32(co)+8)) = yk
	*(*int32)(unsafe.Add(a, uint32(co)+4)) = bu + 16
	*(*int32)(unsafe.Add(a, uint32(co))) = 0
	yl = 4679787019872763904
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[595]))) = yl
	ym = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[596]))) = ym
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ym
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = yl
	mt = b + 1040
	O = *(*float64)(unsafe.Add(a, uint32(mt)))
	yn = *(*int64)(unsafe.Add(a, uint32(mt)+8))
	yo = yn + -1
	if uint64(yk) < uint64(yo) {
		goto am
	}
	switch base.I32_wrap_i64(yo) {
	default:
	case 1, 2:
		goto am
	case 3:
		goto qb
	}
	yp = base.I64_reinterpret_f64(O)
	if 18444492273895866367 < uint64(yp) {
		goto qc
	}
	yq = yp
qd:
	ds = yq
dL:
	M4 = 0
	M5 = *(*int32)(unsafe.Add(a, _consts[37]))
	mx = M5 + bu
	*(*int32)(unsafe.Add(a, uint32(mx))) = 1
	if ds == 0 {
		goto qe
	}
	ys = ds
qf:
	*(*int64)(unsafe.Add(a, uint32(mx+M4)+16)) = ys
	ZB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ZB
	ZC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ZC
	my = b + 1024
	P = *(*float64)(unsafe.Add(a, uint32(my)))
	yt = *(*int64)(unsafe.Add(a, uint32(my)+8))
	yu = yt + -1
	if 3 < uint64(yu) {
		goto an
	}
	switch base.I32_wrap_i64(yu) {
	default:
	case 1, 2:
		goto an
	case 3:
		goto qg
	}
	yv = base.I64_reinterpret_f64(P)
	if 18444492273895866367 < uint64(yv) {
		goto qh
	}
	yw = yv
qi:
	dt = yw
dM:
	M8 = *(*int32)(unsafe.Add(a, _consts[37]))
	mC = M8 + bu
	*(*int32)(unsafe.Add(a, uint32(mC))) = 2
	if dt == 0 {
		goto qj
	}
	yy = dt
qk:
	*(*int64)(unsafe.Add(a, uint32(mC+8)+16)) = yy
	yz = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[597]))) = yz
	yA = 4680366462500601856
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[598]))) = yA
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = yA
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = yz
	mD = b + 1008
	Q = *(*float64)(unsafe.Add(a, uint32(mD)))
	yB = *(*int64)(unsafe.Add(a, uint32(mD)+8))
	yC = yB + -1
	if 3 < uint64(yC) {
		goto ao
	}
	switch base.I32_wrap_i64(yC) {
	default:
	case 1, 2:
		goto ao
	case 3:
		goto ql
	}
	yD = base.I64_reinterpret_f64(Q)
	if 18444492273895866367 < uint64(yD) {
		goto qm
	}
	yE = yD
qn:
	du = yE
dN:
	Nb = *(*int32)(unsafe.Add(a, _consts[37]))
	mH = Nb + bu
	*(*int32)(unsafe.Add(a, uint32(mH))) = 3
	if du == 0 {
		goto qo
	}
	yG = du
qp:
	*(*int64)(unsafe.Add(a, uint32(mH+16)+16)) = yG
	*(*int32)(unsafe.Add(a, uint32(co))) = 3
	yH = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[599]))) = yH
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[600]))) = base.F64_convert_i32_u(bu)
	ZD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ZE = *(*int64)(unsafe.Add(a, uint32(l2)))
	ZF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[600])))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ZF
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = yH
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ZE
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ZD
	Fn804(m, b+10560, b+992, b+976)
	a = m.M
	Nc = m.ExcPending
	if Nc != 0 {
		goto a
	}
	goto c
p9:
	M1 = Fn1760(m, ms, mr)
	a = m.M
	bu = M1
	goto qa
am:
	ds = yn<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(O)) | -2251799813685248
	goto dL
qb:
	if base.F64_ge(O, float64(0)) == 0 {
		goto qq
	}
	if base.F64_lt(O, float64(4.294967296e+09)) != 0 {
		goto am
	}
qq:
	if base.F64_ge(O, float64(2.251799813685248e+15)) == 0 {
		goto dO
	}
	if base.F64_lt(O, float64(2.251804108652544e+15)) == 0 {
		goto dO
	}
	mw = base.I32_trunc_sat_f64_u(base.F64_add(O, float64(-2.251799813685248e+15)))
qr:
	ds = base.I64_extend_i32_u(mw) | -2212217395085312
	goto dL
qc:
	yq = 9221120237041090560
	goto qd
dO:
	M2 = 0
	mu = Fn1738(m, M2, 4)
	a = m.M
	M3 = *(*int32)(unsafe.Add(a, _consts[37]))
	e8 = mu + M3
	yr = base.I64_trunc_sat_f64_u(base.F64_abs(O))
	*(*int64)(unsafe.Add(a, uint32(e8)+8)) = yr
	*(*int32)(unsafe.Add(a, uint32(e8))) = base.F64_lt(O, float64(0))
	if uint64(yr) < 4294967296 {
		goto qs
	}
	mv = 2
qt:
	*(*int32)(unsafe.Add(a, uint32(e8)+4)) = mv
	mw = mu
	goto qr
qs:
	mv = 1
	goto qt
qe:
	ys = -2243003720663040
	goto qf
an:
	dt = yt<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(P)) | -2251799813685248
	goto dM
qg:
	if base.F64_ge(P, float64(0)) == 0 {
		goto qu
	}
	if base.F64_lt(P, float64(4.294967296e+09)) != 0 {
		goto an
	}
qu:
	if base.F64_ge(P, float64(2.251799813685248e+15)) == 0 {
		goto dP
	}
	if base.F64_lt(P, float64(2.251804108652544e+15)) == 0 {
		goto dP
	}
	mB = base.I32_trunc_sat_f64_u(base.F64_add(P, float64(-2.251799813685248e+15)))
qv:
	dt = base.I64_extend_i32_u(mB) | -2212217395085312
	goto dM
qh:
	yw = 9221120237041090560
	goto qi
dP:
	M6 = 0
	mz = Fn1738(m, M6, 4)
	a = m.M
	M7 = *(*int32)(unsafe.Add(a, _consts[37]))
	e9 = mz + M7
	yx = base.I64_trunc_sat_f64_u(base.F64_abs(P))
	*(*int64)(unsafe.Add(a, uint32(e9)+8)) = yx
	*(*int32)(unsafe.Add(a, uint32(e9))) = base.F64_lt(P, float64(0))
	if uint64(yx) < 4294967296 {
		goto qw
	}
	mA = 2
qx:
	*(*int32)(unsafe.Add(a, uint32(e9)+4)) = mA
	mB = mz
	goto qv
qw:
	mA = 1
	goto qx
qj:
	yy = -2243003720663040
	goto qk
ao:
	du = yB<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(Q)) | -2251799813685248
	goto dN
ql:
	if base.F64_ge(Q, float64(0)) == 0 {
		goto qy
	}
	if base.F64_lt(Q, float64(4.294967296e+09)) != 0 {
		goto ao
	}
qy:
	if base.F64_ge(Q, float64(2.251799813685248e+15)) == 0 {
		goto dQ
	}
	if base.F64_lt(Q, float64(2.251804108652544e+15)) == 0 {
		goto dQ
	}
	mG = base.I32_trunc_sat_f64_u(base.F64_add(Q, float64(-2.251799813685248e+15)))
qz:
	du = base.I64_extend_i32_u(mG) | -2212217395085312
	goto dN
qm:
	yE = 9221120237041090560
	goto qn
dQ:
	M9 = 0
	mE = Fn1738(m, M9, 4)
	a = m.M
	Na = *(*int32)(unsafe.Add(a, _consts[37]))
	fa = mE + Na
	yF = base.I64_trunc_sat_f64_u(base.F64_abs(Q))
	*(*int64)(unsafe.Add(a, uint32(fa)+8)) = yF
	*(*int32)(unsafe.Add(a, uint32(fa))) = base.F64_lt(Q, float64(0))
	if uint64(yF) < 4294967296 {
		goto qA
	}
	mF = 2
qB:
	*(*int32)(unsafe.Add(a, uint32(fa)+4)) = mF
	mG = mE
	goto qz
qA:
	mF = 1
	goto qB
qo:
	yG = -2243003720663040
	goto qp
ig:
	zj = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[601]))) = zj
	zk = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[602]))) = zk
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = zk
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = zj
	aao = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = aao
	aap = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = aap
	bN = b + 3488
	bH = b + 3472
	NC = m.G0
	aq = NC - 32
	m.G0 = aq
	zl = *(*int64)(unsafe.Add(a, uint32(bN)+8))
	if zl != 1 {
		goto qC
	}
	aaq = *(*int64)(unsafe.Add(a, uint32(bH)+8))
	ahV = *(*float64)(unsafe.Add(a, uint32(bN)))
	ahW = *(*float64)(unsafe.Add(a, uint32(bH)))
	bO = base.B2i32(aaq == 1) & base.F64_eq(ahV, ahW)
ap:
	m.G0 = aq + 32
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = 2
	if bO != 0 {
		goto qD
	}
	GE = float64(1)
qE:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = GE
	if bO != 0 {
		goto qF
	}
	m4 = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if m4 != 33 {
		goto qG
	}
	aav = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = aav
	aaw = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = aaw
	NE = 0
	NF = m.G0
	i = NF - 48
	m.G0 = i
	m5 = *(*int32)(unsafe.Add(a, _consts[37]))
	ahZ = *(*float64)(unsafe.Add(a, uint32(b+3456)))
	ff = m5 + base.I32_trunc_sat_f64_u(ahZ)
	NG = *(*int32)(unsafe.Add(a, uint32(ff)))
	if NG == NE {
		goto qH
	}
	NH = *(*int32)(unsafe.Add(a, uint32(ff)+8))
	if NH != 0 {
		goto qI
	}
qH:
	zm = 0
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = zm
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = zm
v:
	zo = *(*int64)(unsafe.Add(a, uint32(i)+40))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = zo
	aax = *(*int64)(unsafe.Add(a, uint32(i)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = aax
	m6 = base.I32_wrap_i64(zo)
	if m6 == 33 {
		goto qJ
	}
	if m6 != 6 {
		goto qK
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[603]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[604]))) = 4665131079630323712
dR:
	m.G0 = i + 48
	aaA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[603])))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = aaA
	aaB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[604])))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = aaB
	m7 = b + 3440
	m8 = 7648
	m9 = 8
	zp = *(*int64)(unsafe.Add(a, uint32(m7)+8))
	if zp&-129 == 67 {
		goto qL
	}
	bP = 0
w:
	na = base.B2i32(bP == 0)
qM:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = base.F64_convert_i32_u(na)
	zq = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = zq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = zq
	aaG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = aaG
qF:
	hN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = hN
	aaH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aaH
	if 1 < uint64(hN+-1) {
		goto qN
	}
	GF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	GG = float64(0)
	if base.F64_gt(GF, GG)|base.F64_lt(GF, GG) == 1 {
		goto dS
	}
aq:
	hP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = hP
	aaK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aaK
	if 1 < uint64(hP+-1) {
		goto qO
	}
	GK = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	GL = float64(0)
	if base.F64_gt(GK, GL)|base.F64_lt(GK, GL) == 1 {
		goto dT
	}
	goto c
ie:
	mI = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	mJ = base.I32_wrap_i64(yO)
	if mJ&-129 != 67 {
		goto qP
	}
	if mI&-129 == 67 {
		ZV = *(*int64)(unsafe.Add(a, uint32(bM)+8))
		*(*int64)(unsafe.Add(a, uint32(ap)+24)) = ZV
		ZW = *(*int64)(unsafe.Add(a, uint32(bM)))
		*(*int64)(unsafe.Add(a, uint32(ap)+16)) = ZW
		ZX = *(*int64)(unsafe.Add(a, uint32(bG)))
		*(*int64)(unsafe.Add(a, uint32(ap))) = ZX
		ZY = *(*int64)(unsafe.Add(a, uint32(bG)+8))
		*(*int64)(unsafe.Add(a, uint32(ap)+8)) = ZY
		Nh = Fn1850(m, ap+16, ap)
		a = m.M
		cp = Nh
		goto K
	}
qP:
	if mJ != mI {
		cp = 0
		goto K
	}
	ahS = *(*float64)(unsafe.Add(a, uint32(bM)))
	ahT = *(*float64)(unsafe.Add(a, uint32(bG)))
	cp = base.B2i32(base.I32_trunc_sat_f64_u(ahS) == base.I32_trunc_sat_f64_u(ahT))
	goto K
ih:
	aae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = aae
	aaf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aaf
	aag = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = aag
	aah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = aah
	Fn1867(m, b+10400, b+3760, 68168, 1256664)
	a = m.M
	NA = m.ExcPending
	if NA != 0 {
		goto a
	}
	dA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[605]))) = dA
	zh = 4679787019872763904
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[606]))) = zh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[607]))) = dA
	zi = 4680366462500601856
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[608]))) = zi
	aai = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = aai
	aaj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = aaj
	aak = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aal = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = zh
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = aal
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = aak
	aam = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = aam
	aan = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = aan
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = zi
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = dA
	Fn1696(m, b+10608, b+3744, b+3728, b+3712, b+3696, b+3680)
	a = m.M
	NB = m.ExcPending
	if NB != 0 {
		goto a
	}
	goto c
ii:
	mK = int32(*(*uint8)(unsafe.Add(a, _consts[594])))
	mL = 72
	mM = int32(*(*uint16)(unsafe.Add(a, uint32(mK<<1)+uint32(_consts[539]))))
	fb = mK * 12
	cq = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[540])))
	Nm = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[541])))
	if uint32(Nm) <= uint32(cq) {
		goto qQ
	}
	*(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[540]))) = cq + mM
	Nn = *(*int32)(unsafe.Add(a, _consts[542]))
	*(*uint8)(unsafe.Add(a, uint32(Nn+int32(uint32(cq)>>4)))) = uint8(mL)
	bv = cq
qR:
	cr = o + bv
	yT = 3
	*(*int64)(unsafe.Add(a, uint32(cr)+8)) = yT
	*(*int32)(unsafe.Add(a, uint32(cr)+4)) = bv + 16
	*(*int32)(unsafe.Add(a, uint32(cr))) = 0
	yU = 4679787019872763904
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[609]))) = yU
	yV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[610]))) = yV
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = yV
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = yU
	mN = b + 3568
	R = *(*float64)(unsafe.Add(a, uint32(mN)))
	yW = *(*int64)(unsafe.Add(a, uint32(mN)+8))
	yX = yW + -1
	if uint64(yT) < uint64(yX) {
		goto ar
	}
	switch base.I32_wrap_i64(yX) {
	default:
	case 1, 2:
		goto ar
	case 3:
		goto qS
	}
	yY = base.I64_reinterpret_f64(R)
	if 18444492273895866367 < uint64(yY) {
		goto qT
	}
	yZ = yY
qU:
	dx = yZ
dU:
	Nr = 0
	Ns = *(*int32)(unsafe.Add(a, _consts[37]))
	mR = Ns + bv
	*(*int32)(unsafe.Add(a, uint32(mR))) = 1
	if dx == 0 {
		goto qV
	}
	y1 = dx
qW:
	*(*int64)(unsafe.Add(a, uint32(mR+Nr)+16)) = y1
	Z7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = Z7
	Z8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = Z8
	mS = b + 3552
	S = *(*float64)(unsafe.Add(a, uint32(mS)))
	y2 = *(*int64)(unsafe.Add(a, uint32(mS)+8))
	y3 = y2 + -1
	if 3 < uint64(y3) {
		goto as
	}
	switch base.I32_wrap_i64(y3) {
	default:
	case 1, 2:
		goto as
	case 3:
		goto qX
	}
	y4 = base.I64_reinterpret_f64(S)
	if 18444492273895866367 < uint64(y4) {
		goto qY
	}
	y5 = y4
qZ:
	dy = y5
dV:
	Nv = *(*int32)(unsafe.Add(a, _consts[37]))
	mW = Nv + bv
	*(*int32)(unsafe.Add(a, uint32(mW))) = 2
	if dy == 0 {
		goto q0
	}
	y7 = dy
q1:
	*(*int64)(unsafe.Add(a, uint32(mW+8)+16)) = y7
	y8 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[611]))) = y8
	y9 = 4680366462500601856
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[612]))) = y9
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = y9
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = y8
	mX = b + 3536
	T = *(*float64)(unsafe.Add(a, uint32(mX)))
	za = *(*int64)(unsafe.Add(a, uint32(mX)+8))
	zb = za + -1
	if 3 < uint64(zb) {
		goto at
	}
	switch base.I32_wrap_i64(zb) {
	default:
	case 1, 2:
		goto at
	case 3:
		goto q2
	}
	zc = base.I64_reinterpret_f64(T)
	if 18444492273895866367 < uint64(zc) {
		goto q3
	}
	zd = zc
q4:
	dz = zd
dW:
	Ny = *(*int32)(unsafe.Add(a, _consts[37]))
	m1 = Ny + bv
	*(*int32)(unsafe.Add(a, uint32(m1))) = 3
	if dz == 0 {
		goto q5
	}
	zf = dz
q6:
	*(*int64)(unsafe.Add(a, uint32(m1+16)+16)) = zf
	*(*int32)(unsafe.Add(a, uint32(cr))) = 3
	zg = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[613]))) = zg
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[614]))) = base.F64_convert_i32_u(bv)
	Z9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aaa = *(*int64)(unsafe.Add(a, uint32(l2)))
	aab = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[614])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = aab
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = zg
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = aaa
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = Z9
	Fn804(m, b+10592, b+3520, b+3504)
	a = m.M
	Nz = m.ExcPending
	if Nz != 0 {
		goto a
	}
	goto ij
qQ:
	No = Fn1760(m, mM, mL)
	a = m.M
	bv = No
	goto qR
ar:
	dx = yW<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(R)) | -2251799813685248
	goto dU
qS:
	if base.F64_ge(R, float64(0)) == 0 {
		goto q7
	}
	if base.F64_lt(R, float64(4.294967296e+09)) != 0 {
		goto ar
	}
q7:
	if base.F64_ge(R, float64(2.251799813685248e+15)) == 0 {
		goto dX
	}
	if base.F64_lt(R, float64(2.251804108652544e+15)) == 0 {
		goto dX
	}
	mQ = base.I32_trunc_sat_f64_u(base.F64_add(R, float64(-2.251799813685248e+15)))
q8:
	dx = base.I64_extend_i32_u(mQ) | -2212217395085312
	goto dU
qT:
	yZ = 9221120237041090560
	goto qU
dX:
	Np = 0
	mO = Fn1738(m, Np, 4)
	a = m.M
	Nq = *(*int32)(unsafe.Add(a, _consts[37]))
	fc = mO + Nq
	y0 = base.I64_trunc_sat_f64_u(base.F64_abs(R))
	*(*int64)(unsafe.Add(a, uint32(fc)+8)) = y0
	*(*int32)(unsafe.Add(a, uint32(fc))) = base.F64_lt(R, float64(0))
	if uint64(y0) < 4294967296 {
		goto q9
	}
	mP = 2
ra:
	*(*int32)(unsafe.Add(a, uint32(fc)+4)) = mP
	mQ = mO
	goto q8
q9:
	mP = 1
	goto ra
qV:
	y1 = -2243003720663040
	goto qW
as:
	dy = y2<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(S)) | -2251799813685248
	goto dV
qX:
	if base.F64_ge(S, float64(0)) == 0 {
		goto rb
	}
	if base.F64_lt(S, float64(4.294967296e+09)) != 0 {
		goto as
	}
rb:
	if base.F64_ge(S, float64(2.251799813685248e+15)) == 0 {
		goto dY
	}
	if base.F64_lt(S, float64(2.251804108652544e+15)) == 0 {
		goto dY
	}
	mV = base.I32_trunc_sat_f64_u(base.F64_add(S, float64(-2.251799813685248e+15)))
rc:
	dy = base.I64_extend_i32_u(mV) | -2212217395085312
	goto dV
qY:
	y5 = 9221120237041090560
	goto qZ
dY:
	Nt = 0
	mT = Fn1738(m, Nt, 4)
	a = m.M
	Nu = *(*int32)(unsafe.Add(a, _consts[37]))
	fd = mT + Nu
	y6 = base.I64_trunc_sat_f64_u(base.F64_abs(S))
	*(*int64)(unsafe.Add(a, uint32(fd)+8)) = y6
	*(*int32)(unsafe.Add(a, uint32(fd))) = base.F64_lt(S, float64(0))
	if uint64(y6) < 4294967296 {
		goto rd
	}
	mU = 2
re:
	*(*int32)(unsafe.Add(a, uint32(fd)+4)) = mU
	mV = mT
	goto rc
rd:
	mU = 1
	goto re
q0:
	y7 = -2243003720663040
	goto q1
at:
	dz = za<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(T)) | -2251799813685248
	goto dW
q2:
	if base.F64_ge(T, float64(0)) == 0 {
		goto rf
	}
	if base.F64_lt(T, float64(4.294967296e+09)) != 0 {
		goto at
	}
rf:
	if base.F64_ge(T, float64(2.251799813685248e+15)) == 0 {
		goto dZ
	}
	if base.F64_lt(T, float64(2.251804108652544e+15)) == 0 {
		goto dZ
	}
	m0 = base.I32_trunc_sat_f64_u(base.F64_add(T, float64(-2.251799813685248e+15)))
rg:
	dz = base.I64_extend_i32_u(m0) | -2212217395085312
	goto dW
q3:
	zd = 9221120237041090560
	goto q4
dZ:
	Nw = 0
	mY = Fn1738(m, Nw, 4)
	a = m.M
	Nx = *(*int32)(unsafe.Add(a, _consts[37]))
	fe = mY + Nx
	ze = base.I64_trunc_sat_f64_u(base.F64_abs(T))
	*(*int64)(unsafe.Add(a, uint32(fe)+8)) = ze
	*(*int32)(unsafe.Add(a, uint32(fe))) = base.F64_lt(T, float64(0))
	if uint64(ze) < 4294967296 {
		goto rh
	}
	mZ = 2
ri:
	*(*int32)(unsafe.Add(a, uint32(fe)+4)) = mZ
	m0 = mY
	goto rg
rh:
	mZ = 1
	goto ri
q5:
	zf = -2243003720663040
	goto q6
qC:
	m2 = *(*int32)(unsafe.Add(a, uint32(bH)+8))
	m3 = base.I32_wrap_i64(zl)
	if m3&-129 != 67 {
		goto rj
	}
	if m2&-129 == 67 {
		aar = *(*int64)(unsafe.Add(a, uint32(bN)+8))
		*(*int64)(unsafe.Add(a, uint32(aq)+24)) = aar
		aas = *(*int64)(unsafe.Add(a, uint32(bN)))
		*(*int64)(unsafe.Add(a, uint32(aq)+16)) = aas
		aat = *(*int64)(unsafe.Add(a, uint32(bH)))
		*(*int64)(unsafe.Add(a, uint32(aq))) = aat
		aau = *(*int64)(unsafe.Add(a, uint32(bH)+8))
		*(*int64)(unsafe.Add(a, uint32(aq)+8)) = aau
		ND = Fn1850(m, aq+16, aq)
		a = m.M
		bO = ND
		goto ap
	}
rj:
	if m3 != m2 {
		bO = 0
		goto ap
	}
	ahX = *(*float64)(unsafe.Add(a, uint32(bN)))
	ahY = *(*float64)(unsafe.Add(a, uint32(bH)))
	bO = base.B2i32(base.I32_trunc_sat_f64_u(ahX) == base.I32_trunc_sat_f64_u(ahY))
	goto ap
qD:
	GE = float64(0)
	goto qE
qG:
	na = base.B2i32(m4 != 6)
	goto qM
qI:
	NI = *(*int32)(unsafe.Add(a, uint32(ff)+4))
	bA = *(*int64)(unsafe.Add(a, uint32(m5+NI)))
	if bA == 0 {
		zn = 0
		*(*int64)(unsafe.Add(a, uint32(i)+40)) = zn
		*(*int64)(unsafe.Add(a, uint32(i)+32)) = zn
		goto v
	}
	if !(18444492273895866367 < uint64(bA)) {
		*(*int64)(unsafe.Add(a, uint32(i)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(i)+32)) = bA
		goto v
	}
	if bA&4398046511104 != 0 {
		Fn1739(m, i+32, bA)
		a = m.M
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = int64(uint64(bA)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(bA))
	goto v
qK:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[603]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[604]))) = 4665148671816368128
	goto dR
qJ:
	aay = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(i))) = aay
	aaz = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = aaz
	Fn732(m, i+32, i)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[603]))) = 195
	ah0 = *(*float64)(unsafe.Add(a, uint32(i)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[604]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(ah0))
	goto dR
qL:
	ah1 = *(*float64)(unsafe.Add(a, uint32(m7)))
	fg = base.I32_trunc_sat_f64_u(ah1)
	if m8 == fg {
		bP = 1
		goto w
	}
	NJ = 0
	fh = *(*int32)(unsafe.Add(a, _consts[37]))
	fi = fh + fg
	NK = *(*int32)(unsafe.Add(a, uint32(fi)))
	if NK != m9 {
		goto rk
	}
	if zp == 195 {
		goto rl
	}
	NL = Fn1848(m, m8, fg, m9)
	a = m.M
	bP = NL
	goto w
rk:
	bP = NJ
	goto w
rl:
	aaC = *(*int64)(unsafe.Add(a, uint32(fi+4)))
	aaD = *(*int64)(unsafe.Add(a, uint32(fh)+uint32(_consts[512])))
	aaE = *(*int64)(unsafe.Add(a, uint32(fi+4)))
	aaF = *(*int64)(unsafe.Add(a, uint32(fh)+uint32(_consts[512])))
	bP = base.B2i32(aaC == aaD) & base.B2i32(aaE == aaF)
	goto w
dS:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = 2
	NP = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if NP != 5 {
		goto rm
	}
	GJ = float64(0)
rn:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = GJ
	goto aq
qN:
	if hN == 0 {
		goto aq
	}
	aaI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = aaI
	aaJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = aaJ
	fj = b + 3424
	hO = *(*int64)(unsafe.Add(a, uint32(fj)+8))
	if hO != 1 {
		goto ro
	}
	GH = *(*float64)(unsafe.Add(a, uint32(fj)))
	GI = float64(0)
	cs = base.F64_gt(GH, GI) | base.F64_lt(GH, GI)
au:
	if cs == 0 {
		goto aq
	}
	goto dS
ro:
	iS = *(*float64)(unsafe.Add(a, uint32(fj)))
	if hO&-129 == 67 {
		NM = 0
		NN = *(*int32)(unsafe.Add(a, _consts[37]))
		NO = *(*int32)(unsafe.Add(a, uint32(NN+base.I32_trunc_sat_f64_u(iS))))
		cs = base.B2i32(NO != NM)
		goto au
	}
	if hO == 4 {
		cs = base.F64_ne(iS, float64(0))
		goto au
	}
	cs = base.B2i32(base.I32_trunc_sat_f64_u(iS) != 0)
	goto au
rm:
	GJ = float64(1)
	goto rn
dT:
	dB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = dB
	aaN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aaN
	if dB == 0 {
		goto bh
	}
	ah2 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	nb = base.I32_trunc_sat_f64_u(ah2)
	if dB != 7 {
		goto rp
	}
	if nb == 0 {
		goto bh
	}
rp:
	aaO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aaO
	aaP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aaP
	aaQ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = aaQ
	aaR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = aaR
	Fn252(m, b+10528, l1, b+3392)
	a = m.M
	NT = m.ExcPending
	if NT != 0 {
		goto a
	}
	hR = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = hR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = 4679787019872763904
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = hR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = 4680348320558743552
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = hR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = 4680353268361068544
	if base.I32_wrap_i64(dB) != 72 {
		goto rq
	}
	NU = *(*int32)(unsafe.Add(a, uint32(o+nb)+12))
	if NU == 0 {
		goto rr
	}
	aaS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aaS
	aaT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = aaT
	aaU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = aaU
	aaV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = aaV
	Fn1867(m, b+10416, b+3232, 68168, 1087824)
	a = m.M
	NV = m.ExcPending
	if NV != 0 {
		goto a
	}
	zr = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[615]))) = zr
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[616]))) = zr
	aaW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aaW
	aaX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aaX
	aaY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = aaY
	aaZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = aaZ
	cu = b + 3216
	zs = *(*int64)(unsafe.Add(a, uint32(cu)+8))
	zt = zs + -1
	if 3 < uint64(zt) {
		goto d0
	}
	switch base.I32_wrap_i64(zt) {
	default:
	case 1, 2:
		goto d0
	case 3:
		goto rs
	}
	zu = *(*int64)(unsafe.Add(a, uint32(cu)))
	if 18444492273895866367 < uint64(zu) {
		goto rt
	}
	zv = zu
ru:
	hS = zv
d1:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[617]))) = hS
	aa0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = aa0
	aa1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = aa1
	cv = b + 3200
	zx = *(*int64)(unsafe.Add(a, uint32(cv)+8))
	zy = zx + -1
	if 3 < uint64(zy) {
		goto d2
	}
	switch base.I32_wrap_i64(zy) {
	default:
	case 1, 2:
		goto d2
	case 3:
		goto rv
	}
	zz = *(*int64)(unsafe.Add(a, uint32(cv)))
	if 18444492273895866367 < uint64(zz) {
		goto rw
	}
	zA = zz
rx:
	hT = zA
d3:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[618]))) = hT
	aa2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = aa2
	aa3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = aa3
	cw = b + 3184
	zC = *(*int64)(unsafe.Add(a, uint32(cw)+8))
	zD = zC + -1
	if 3 < uint64(zD) {
		goto d4
	}
	switch base.I32_wrap_i64(zD) {
	default:
	case 1, 2:
		goto d4
	case 3:
		goto ry
	}
	zE = *(*int64)(unsafe.Add(a, uint32(cw)))
	if 18444492273895866367 < uint64(zE) {
		goto rz
	}
	zF = zE
rA:
	hU = zF
d5:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[619]))) = hU
	aa4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = aa4
	aa5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = aa5
	cx = b + 3168
	zH = *(*int64)(unsafe.Add(a, uint32(cx)+8))
	zI = zH + -1
	if 3 < uint64(zI) {
		goto d6
	}
	switch base.I32_wrap_i64(zI) {
	default:
	case 1, 2:
		goto d6
	case 3:
		goto rB
	}
	zJ = *(*int64)(unsafe.Add(a, uint32(cx)))
	if 18444492273895866367 < uint64(zJ) {
		goto rC
	}
	zK = zJ
rD:
	hV = zK
d7:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[620]))) = hV
	aa6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = aa6
	aa7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = aa7
	cy = b + 3152
	zM = *(*int64)(unsafe.Add(a, uint32(cy)+8))
	zN = zM + -1
	if 3 < uint64(zN) {
		goto d8
	}
	switch base.I32_wrap_i64(zN) {
	default:
	case 1, 2:
		goto d8
	case 3:
		goto rE
	}
	zO = *(*int64)(unsafe.Add(a, uint32(cy)))
	if 18444492273895866367 < uint64(zO) {
		goto rF
	}
	zP = zO
rG:
	hW = zP
d9:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[621]))) = hW
	aa8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = aa8
	aa9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = aa9
	aba = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	abb = *(*int64)(unsafe.Add(a, uint32(l2)))
	abc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[615])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = abc
	abd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[616])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = abd
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = abb
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = aba
	Fn1195(m, b+10448, b+3136, b+3120, b+3104, 5, b+8344)
	a = m.M
	N6 = m.ExcPending
	if N6 != 0 {
		goto a
	}
rH:
	abr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = abr
	abs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = abs
rI:
	abP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = abP
	abQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = abQ
	goto c
qO:
	if hP == 0 {
		goto c
	}
	aaL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = aaL
	aaM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = aaM
	fk = b + 3408
	hQ = *(*int64)(unsafe.Add(a, uint32(fk)+8))
	if hQ != 1 {
		goto rJ
	}
	GM = *(*float64)(unsafe.Add(a, uint32(fk)))
	GN = float64(0)
	ct = base.F64_gt(GM, GN) | base.F64_lt(GM, GN)
av:
	if ct == 0 {
		goto c
	}
	goto dT
rJ:
	iT = *(*float64)(unsafe.Add(a, uint32(fk)))
	if hQ&-129 == 67 {
		NQ = 0
		NR = *(*int32)(unsafe.Add(a, _consts[37]))
		NS = *(*int32)(unsafe.Add(a, uint32(NR+base.I32_trunc_sat_f64_u(iT))))
		ct = base.B2i32(NS != NQ)
		goto av
	}
	if hQ == 4 {
		ct = base.F64_ne(iT, float64(0))
		goto av
	}
	ct = base.B2i32(base.I32_trunc_sat_f64_u(iT) != 0)
	goto av
rq:
	abt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = abt
	abu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = abu
	abv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = abv
	abw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = abw
	Fn1867(m, b+10384, b+3376, 68168, 1256736)
	a = m.M
	Or = m.ExcPending
	if Or != 0 {
		goto a
	}
	Am = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[622]))) = Am
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[623]))) = Am
	abx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = abx
	aby = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = aby
	abz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = abz
	abA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = abA
	cB = b + 3360
	An = *(*int64)(unsafe.Add(a, uint32(cB)+8))
	Ao = An + -1
	if 3 < uint64(Ao) {
		goto ea
	}
	switch base.I32_wrap_i64(Ao) {
	default:
	case 1, 2:
		goto ea
	case 3:
		goto rK
	}
	Ap = *(*int64)(unsafe.Add(a, uint32(cB)))
	if 18444492273895866367 < uint64(Ap) {
		goto rL
	}
	Aq = Ap
rM:
	hX = Aq
eb:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[624]))) = hX
	abB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = abB
	abC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = abC
	cC = b + 3344
	As = *(*int64)(unsafe.Add(a, uint32(cC)+8))
	At = As + -1
	if 3 < uint64(At) {
		goto ec
	}
	switch base.I32_wrap_i64(At) {
	default:
	case 1, 2:
		goto ec
	case 3:
		goto rN
	}
	Au = *(*int64)(unsafe.Add(a, uint32(cC)))
	if 18444492273895866367 < uint64(Au) {
		goto rO
	}
	Av = Au
rP:
	hY = Av
ed:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[625]))) = hY
	abD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = abD
	abE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = abE
	cD = b + 3328
	Ax = *(*int64)(unsafe.Add(a, uint32(cD)+8))
	Ay = Ax + -1
	if 3 < uint64(Ay) {
		goto ee
	}
	switch base.I32_wrap_i64(Ay) {
	default:
	case 1, 2:
		goto ee
	case 3:
		goto rQ
	}
	Az = *(*int64)(unsafe.Add(a, uint32(cD)))
	if 18444492273895866367 < uint64(Az) {
		goto rR
	}
	AA = Az
rS:
	hZ = AA
ef:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[626]))) = hZ
	abF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = abF
	abG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = abG
	cE = b + 3312
	AC = *(*int64)(unsafe.Add(a, uint32(cE)+8))
	AD = AC + -1
	if 3 < uint64(AD) {
		goto eg
	}
	switch base.I32_wrap_i64(AD) {
	default:
	case 1, 2:
		goto eg
	case 3:
		goto rT
	}
	AE = *(*int64)(unsafe.Add(a, uint32(cE)))
	if 18444492273895866367 < uint64(AE) {
		goto rU
	}
	AF = AE
rV:
	h0 = AF
eh:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = h0
	abH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = abH
	abI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = abI
	cF = b + 3296
	AH = *(*int64)(unsafe.Add(a, uint32(cF)+8))
	AI = AH + -1
	if 3 < uint64(AI) {
		goto ei
	}
	switch base.I32_wrap_i64(AI) {
	default:
	case 1, 2:
		goto ei
	case 3:
		goto rW
	}
	AJ = *(*int64)(unsafe.Add(a, uint32(cF)))
	if 18444492273895866367 < uint64(AJ) {
		goto rX
	}
	AK = AJ
rY:
	h1 = AK
ej:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = h1
	abJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = abJ
	abK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = abK
	abL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	abM = *(*int64)(unsafe.Add(a, uint32(l2)))
	abN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[622])))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = abN
	abO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[623])))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = abO
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = abM
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = abL
	Fn1195(m, b+10464, b+3280, b+3264, b+3248, 5, b+8272)
	a = m.M
	OC = m.ExcPending
	if OC != 0 {
		goto a
	}
	goto rI
rr:
	nr = int32(*(*uint8)(unsafe.Add(a, _consts[538])))
	ns = 72
	nt = int32(*(*uint16)(unsafe.Add(a, uint32(nr<<1)+uint32(_consts[539]))))
	fq = nr * 12
	cz = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[540])))
	N7 = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[541])))
	if uint32(N7) <= uint32(cz) {
		goto rZ
	}
	*(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[540]))) = cz + nt
	N8 = *(*int32)(unsafe.Add(a, _consts[542]))
	*(*uint8)(unsafe.Add(a, uint32(N8+int32(uint32(cz)>>4)))) = uint8(ns)
	s = cz
r0:
	cA = o + s
	*(*int64)(unsafe.Add(a, uint32(cA)+8)) = 5
	*(*int32)(unsafe.Add(a, uint32(cA)+4)) = s + 16
	*(*int32)(unsafe.Add(a, uint32(cA))) = 0
	abe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = abe
	abf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = abf
	nu = b + 3088
	U = *(*float64)(unsafe.Add(a, uint32(nu)))
	zR = *(*int64)(unsafe.Add(a, uint32(nu)+8))
	zS = zR + -1
	if 3 < uint64(zS) {
		goto aw
	}
	switch base.I32_wrap_i64(zS) {
	default:
	case 1, 2:
		goto aw
	case 3:
		goto r1
	}
	zT = base.I64_reinterpret_f64(U)
	if 18444492273895866367 < uint64(zT) {
		goto r2
	}
	zU = zT
r3:
	dC = zU
ek:
	Oc = 0
	Od = *(*int32)(unsafe.Add(a, _consts[37]))
	ny = Od + s
	*(*int32)(unsafe.Add(a, uint32(ny))) = 1
	if dC == 0 {
		goto r4
	}
	zW = dC
r5:
	*(*int64)(unsafe.Add(a, uint32(ny+Oc)+16)) = zW
	abg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = abg
	abh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = abh
	nz = b + 3072
	V = *(*float64)(unsafe.Add(a, uint32(nz)))
	zX = *(*int64)(unsafe.Add(a, uint32(nz)+8))
	zY = zX + -1
	if 3 < uint64(zY) {
		goto ax
	}
	switch base.I32_wrap_i64(zY) {
	default:
	case 1, 2:
		goto ax
	case 3:
		goto r6
	}
	zZ = base.I64_reinterpret_f64(V)
	if 18444492273895866367 < uint64(zZ) {
		goto r7
	}
	z0 = zZ
r8:
	dD = z0
el:
	Og = *(*int32)(unsafe.Add(a, _consts[37]))
	nD = Og + s
	*(*int32)(unsafe.Add(a, uint32(nD))) = 2
	if dD == 0 {
		goto r9
	}
	z2 = dD
sa:
	*(*int64)(unsafe.Add(a, uint32(nD+8)+16)) = z2
	abi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = abi
	abj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = abj
	nE = b + 3056
	W = *(*float64)(unsafe.Add(a, uint32(nE)))
	z3 = *(*int64)(unsafe.Add(a, uint32(nE)+8))
	z4 = z3 + -1
	if 3 < uint64(z4) {
		goto ay
	}
	switch base.I32_wrap_i64(z4) {
	default:
	case 1, 2:
		goto ay
	case 3:
		goto sb
	}
	z5 = base.I64_reinterpret_f64(W)
	if 18444492273895866367 < uint64(z5) {
		goto sc
	}
	z6 = z5
sd:
	dE = z6
em:
	Oj = *(*int32)(unsafe.Add(a, _consts[37]))
	nI = Oj + s
	*(*int32)(unsafe.Add(a, uint32(nI))) = 3
	if dE == 0 {
		goto se
	}
	z8 = dE
sf:
	*(*int64)(unsafe.Add(a, uint32(nI+16)+16)) = z8
	abk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = abk
	abl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = abl
	nJ = b + 3040
	X = *(*float64)(unsafe.Add(a, uint32(nJ)))
	z9 = *(*int64)(unsafe.Add(a, uint32(nJ)+8))
	Aa = z9 + -1
	if 3 < uint64(Aa) {
		goto az
	}
	switch base.I32_wrap_i64(Aa) {
	default:
	case 1, 2:
		goto az
	case 3:
		goto sg
	}
	Ab = base.I64_reinterpret_f64(X)
	if 18444492273895866367 < uint64(Ab) {
		goto sh
	}
	Ac = Ab
si:
	dF = Ac
en:
	Om = *(*int32)(unsafe.Add(a, _consts[37]))
	nN = Om + s
	*(*int32)(unsafe.Add(a, uint32(nN))) = 4
	if dF == 0 {
		goto sj
	}
	Ae = dF
sk:
	*(*int64)(unsafe.Add(a, uint32(nN+24)+16)) = Ae
	abm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = abm
	abn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = abn
	nO = b + 3024
	Y = *(*float64)(unsafe.Add(a, uint32(nO)))
	Af = *(*int64)(unsafe.Add(a, uint32(nO)+8))
	Ag = Af + -1
	if 3 < uint64(Ag) {
		goto aA
	}
	switch base.I32_wrap_i64(Ag) {
	default:
	case 1, 2:
		goto aA
	case 3:
		goto sl
	}
	Ah = base.I64_reinterpret_f64(Y)
	if 18444492273895866367 < uint64(Ah) {
		goto sm
	}
	Ai = Ah
sn:
	dG = Ai
eo:
	Op = *(*int32)(unsafe.Add(a, _consts[37]))
	nS = Op + s
	*(*int32)(unsafe.Add(a, uint32(nS))) = 5
	if dG == 0 {
		goto so
	}
	Ak = dG
sp:
	*(*int64)(unsafe.Add(a, uint32(nS+32)+16)) = Ak
	*(*int32)(unsafe.Add(a, uint32(cA))) = 5
	Al = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = Al
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = base.F64_convert_i32_u(s)
	abo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	abp = *(*int64)(unsafe.Add(a, uint32(l2)))
	abq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[630])))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = abq
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = Al
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = abp
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = abo
	Fn804(m, b+10448, b+3008, b+2992)
	a = m.M
	Oq = m.ExcPending
	if Oq != 0 {
		goto a
	}
	goto rH
ep:
	hS = zs<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(GO)) | -2251799813685248
	goto d1
d0:
	ah3 = *(*float64)(unsafe.Add(a, uint32(cu)))
	GO = ah3
	goto ep
rs:
	aQ = *(*float64)(unsafe.Add(a, uint32(cu)))
	if base.F64_ge(aQ, float64(0)) == 0 {
		goto sq
	}
	if base.F64_lt(aQ, float64(4.294967296e+09)) != 0 {
		GO = aQ
		goto ep
	}
sq:
	if base.F64_ge(aQ, float64(2.251799813685248e+15)) == 0 {
		goto eq
	}
	if base.F64_lt(aQ, float64(2.251804108652544e+15)) == 0 {
		goto eq
	}
	ne = base.I32_trunc_sat_f64_u(base.F64_add(aQ, float64(-2.251799813685248e+15)))
sr:
	hS = base.I64_extend_i32_u(ne) | -2212217395085312
	goto d1
rt:
	zv = 9221120237041090560
	goto ru
eq:
	NW = 0
	nc = Fn1738(m, NW, 4)
	a = m.M
	NX = *(*int32)(unsafe.Add(a, _consts[37]))
	fl = nc + NX
	zw = base.I64_trunc_sat_f64_u(base.F64_abs(aQ))
	*(*int64)(unsafe.Add(a, uint32(fl)+8)) = zw
	*(*int32)(unsafe.Add(a, uint32(fl))) = base.F64_lt(aQ, float64(0))
	if uint64(zw) < 4294967296 {
		goto ss
	}
	nd = 2
st:
	*(*int32)(unsafe.Add(a, uint32(fl)+4)) = nd
	ne = nc
	goto sr
ss:
	nd = 1
	goto st
er:
	hT = zx<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(GP)) | -2251799813685248
	goto d3
d2:
	ah4 = *(*float64)(unsafe.Add(a, uint32(cv)))
	GP = ah4
	goto er
rv:
	aR = *(*float64)(unsafe.Add(a, uint32(cv)))
	if base.F64_ge(aR, float64(0)) == 0 {
		goto su
	}
	if base.F64_lt(aR, float64(4.294967296e+09)) != 0 {
		GP = aR
		goto er
	}
su:
	if base.F64_ge(aR, float64(2.251799813685248e+15)) == 0 {
		goto es
	}
	if base.F64_lt(aR, float64(2.251804108652544e+15)) == 0 {
		goto es
	}
	nh = base.I32_trunc_sat_f64_u(base.F64_add(aR, float64(-2.251799813685248e+15)))
sv:
	hT = base.I64_extend_i32_u(nh) | -2212217395085312
	goto d3
rw:
	zA = 9221120237041090560
	goto rx
es:
	NY = 0
	nf = Fn1738(m, NY, 4)
	a = m.M
	NZ = *(*int32)(unsafe.Add(a, _consts[37]))
	fm = nf + NZ
	zB = base.I64_trunc_sat_f64_u(base.F64_abs(aR))
	*(*int64)(unsafe.Add(a, uint32(fm)+8)) = zB
	*(*int32)(unsafe.Add(a, uint32(fm))) = base.F64_lt(aR, float64(0))
	if uint64(zB) < 4294967296 {
		goto sw
	}
	ng = 2
sx:
	*(*int32)(unsafe.Add(a, uint32(fm)+4)) = ng
	nh = nf
	goto sv
sw:
	ng = 1
	goto sx
et:
	hU = zC<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(GQ)) | -2251799813685248
	goto d5
d4:
	ah5 = *(*float64)(unsafe.Add(a, uint32(cw)))
	GQ = ah5
	goto et
ry:
	aS = *(*float64)(unsafe.Add(a, uint32(cw)))
	if base.F64_ge(aS, float64(0)) == 0 {
		goto sy
	}
	if base.F64_lt(aS, float64(4.294967296e+09)) != 0 {
		GQ = aS
		goto et
	}
sy:
	if base.F64_ge(aS, float64(2.251799813685248e+15)) == 0 {
		goto eu
	}
	if base.F64_lt(aS, float64(2.251804108652544e+15)) == 0 {
		goto eu
	}
	nk = base.I32_trunc_sat_f64_u(base.F64_add(aS, float64(-2.251799813685248e+15)))
sz:
	hU = base.I64_extend_i32_u(nk) | -2212217395085312
	goto d5
rz:
	zF = 9221120237041090560
	goto rA
eu:
	N0 = 0
	ni = Fn1738(m, N0, 4)
	a = m.M
	N1 = *(*int32)(unsafe.Add(a, _consts[37]))
	fn = ni + N1
	zG = base.I64_trunc_sat_f64_u(base.F64_abs(aS))
	*(*int64)(unsafe.Add(a, uint32(fn)+8)) = zG
	*(*int32)(unsafe.Add(a, uint32(fn))) = base.F64_lt(aS, float64(0))
	if uint64(zG) < 4294967296 {
		goto sA
	}
	nj = 2
sB:
	*(*int32)(unsafe.Add(a, uint32(fn)+4)) = nj
	nk = ni
	goto sz
sA:
	nj = 1
	goto sB
ev:
	hV = zH<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(GR)) | -2251799813685248
	goto d7
d6:
	ah6 = *(*float64)(unsafe.Add(a, uint32(cx)))
	GR = ah6
	goto ev
rB:
	aT = *(*float64)(unsafe.Add(a, uint32(cx)))
	if base.F64_ge(aT, float64(0)) == 0 {
		goto sC
	}
	if base.F64_lt(aT, float64(4.294967296e+09)) != 0 {
		GR = aT
		goto ev
	}
sC:
	if base.F64_ge(aT, float64(2.251799813685248e+15)) == 0 {
		goto ew
	}
	if base.F64_lt(aT, float64(2.251804108652544e+15)) == 0 {
		goto ew
	}
	nn = base.I32_trunc_sat_f64_u(base.F64_add(aT, float64(-2.251799813685248e+15)))
sD:
	hV = base.I64_extend_i32_u(nn) | -2212217395085312
	goto d7
rC:
	zK = 9221120237041090560
	goto rD
ew:
	N2 = 0
	nl = Fn1738(m, N2, 4)
	a = m.M
	N3 = *(*int32)(unsafe.Add(a, _consts[37]))
	fo = nl + N3
	zL = base.I64_trunc_sat_f64_u(base.F64_abs(aT))
	*(*int64)(unsafe.Add(a, uint32(fo)+8)) = zL
	*(*int32)(unsafe.Add(a, uint32(fo))) = base.F64_lt(aT, float64(0))
	if uint64(zL) < 4294967296 {
		goto sE
	}
	nm = 2
sF:
	*(*int32)(unsafe.Add(a, uint32(fo)+4)) = nm
	nn = nl
	goto sD
sE:
	nm = 1
	goto sF
ex:
	hW = zM<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(GS)) | -2251799813685248
	goto d9
d8:
	ah7 = *(*float64)(unsafe.Add(a, uint32(cy)))
	GS = ah7
	goto ex
rE:
	aU = *(*float64)(unsafe.Add(a, uint32(cy)))
	if base.F64_ge(aU, float64(0)) == 0 {
		goto sG
	}
	if base.F64_lt(aU, float64(4.294967296e+09)) != 0 {
		GS = aU
		goto ex
	}
sG:
	if base.F64_ge(aU, float64(2.251799813685248e+15)) == 0 {
		goto ey
	}
	if base.F64_lt(aU, float64(2.251804108652544e+15)) == 0 {
		goto ey
	}
	nq = base.I32_trunc_sat_f64_u(base.F64_add(aU, float64(-2.251799813685248e+15)))
sH:
	hW = base.I64_extend_i32_u(nq) | -2212217395085312
	goto d9
rF:
	zP = 9221120237041090560
	goto rG
ey:
	N4 = 0
	no = Fn1738(m, N4, 4)
	a = m.M
	N5 = *(*int32)(unsafe.Add(a, _consts[37]))
	fp = no + N5
	zQ = base.I64_trunc_sat_f64_u(base.F64_abs(aU))
	*(*int64)(unsafe.Add(a, uint32(fp)+8)) = zQ
	*(*int32)(unsafe.Add(a, uint32(fp))) = base.F64_lt(aU, float64(0))
	if uint64(zQ) < 4294967296 {
		goto sI
	}
	np = 2
sJ:
	*(*int32)(unsafe.Add(a, uint32(fp)+4)) = np
	nq = no
	goto sH
sI:
	np = 1
	goto sJ
rZ:
	N9 = Fn1760(m, nt, ns)
	a = m.M
	s = N9
	goto r0
aw:
	dC = zR<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(U)) | -2251799813685248
	goto ek
r1:
	if base.F64_ge(U, float64(0)) == 0 {
		goto sK
	}
	if base.F64_lt(U, float64(4.294967296e+09)) != 0 {
		goto aw
	}
sK:
	if base.F64_ge(U, float64(2.251799813685248e+15)) == 0 {
		goto ez
	}
	if base.F64_lt(U, float64(2.251804108652544e+15)) == 0 {
		goto ez
	}
	nx = base.I32_trunc_sat_f64_u(base.F64_add(U, float64(-2.251799813685248e+15)))
sL:
	dC = base.I64_extend_i32_u(nx) | -2212217395085312
	goto ek
r2:
	zU = 9221120237041090560
	goto r3
ez:
	Oa = 0
	nv = Fn1738(m, Oa, 4)
	a = m.M
	Ob = *(*int32)(unsafe.Add(a, _consts[37]))
	fr = nv + Ob
	zV = base.I64_trunc_sat_f64_u(base.F64_abs(U))
	*(*int64)(unsafe.Add(a, uint32(fr)+8)) = zV
	*(*int32)(unsafe.Add(a, uint32(fr))) = base.F64_lt(U, float64(0))
	if uint64(zV) < 4294967296 {
		goto sM
	}
	nw = 2
sN:
	*(*int32)(unsafe.Add(a, uint32(fr)+4)) = nw
	nx = nv
	goto sL
sM:
	nw = 1
	goto sN
r4:
	zW = -2243003720663040
	goto r5
ax:
	dD = zX<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(V)) | -2251799813685248
	goto el
r6:
	if base.F64_ge(V, float64(0)) == 0 {
		goto sO
	}
	if base.F64_lt(V, float64(4.294967296e+09)) != 0 {
		goto ax
	}
sO:
	if base.F64_ge(V, float64(2.251799813685248e+15)) == 0 {
		goto eA
	}
	if base.F64_lt(V, float64(2.251804108652544e+15)) == 0 {
		goto eA
	}
	nC = base.I32_trunc_sat_f64_u(base.F64_add(V, float64(-2.251799813685248e+15)))
sP:
	dD = base.I64_extend_i32_u(nC) | -2212217395085312
	goto el
r7:
	z0 = 9221120237041090560
	goto r8
eA:
	Oe = 0
	nA = Fn1738(m, Oe, 4)
	a = m.M
	Of = *(*int32)(unsafe.Add(a, _consts[37]))
	fs = nA + Of
	z1 = base.I64_trunc_sat_f64_u(base.F64_abs(V))
	*(*int64)(unsafe.Add(a, uint32(fs)+8)) = z1
	*(*int32)(unsafe.Add(a, uint32(fs))) = base.F64_lt(V, float64(0))
	if uint64(z1) < 4294967296 {
		goto sQ
	}
	nB = 2
sR:
	*(*int32)(unsafe.Add(a, uint32(fs)+4)) = nB
	nC = nA
	goto sP
sQ:
	nB = 1
	goto sR
r9:
	z2 = -2243003720663040
	goto sa
ay:
	dE = z3<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(W)) | -2251799813685248
	goto em
sb:
	if base.F64_ge(W, float64(0)) == 0 {
		goto sS
	}
	if base.F64_lt(W, float64(4.294967296e+09)) != 0 {
		goto ay
	}
sS:
	if base.F64_ge(W, float64(2.251799813685248e+15)) == 0 {
		goto eB
	}
	if base.F64_lt(W, float64(2.251804108652544e+15)) == 0 {
		goto eB
	}
	nH = base.I32_trunc_sat_f64_u(base.F64_add(W, float64(-2.251799813685248e+15)))
sT:
	dE = base.I64_extend_i32_u(nH) | -2212217395085312
	goto em
sc:
	z6 = 9221120237041090560
	goto sd
eB:
	Oh = 0
	nF = Fn1738(m, Oh, 4)
	a = m.M
	Oi = *(*int32)(unsafe.Add(a, _consts[37]))
	ft = nF + Oi
	z7 = base.I64_trunc_sat_f64_u(base.F64_abs(W))
	*(*int64)(unsafe.Add(a, uint32(ft)+8)) = z7
	*(*int32)(unsafe.Add(a, uint32(ft))) = base.F64_lt(W, float64(0))
	if uint64(z7) < 4294967296 {
		goto sU
	}
	nG = 2
sV:
	*(*int32)(unsafe.Add(a, uint32(ft)+4)) = nG
	nH = nF
	goto sT
sU:
	nG = 1
	goto sV
se:
	z8 = -2243003720663040
	goto sf
az:
	dF = z9<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(X)) | -2251799813685248
	goto en
sg:
	if base.F64_ge(X, float64(0)) == 0 {
		goto sW
	}
	if base.F64_lt(X, float64(4.294967296e+09)) != 0 {
		goto az
	}
sW:
	if base.F64_ge(X, float64(2.251799813685248e+15)) == 0 {
		goto eC
	}
	if base.F64_lt(X, float64(2.251804108652544e+15)) == 0 {
		goto eC
	}
	nM = base.I32_trunc_sat_f64_u(base.F64_add(X, float64(-2.251799813685248e+15)))
sX:
	dF = base.I64_extend_i32_u(nM) | -2212217395085312
	goto en
sh:
	Ac = 9221120237041090560
	goto si
eC:
	Ok = 0
	nK = Fn1738(m, Ok, 4)
	a = m.M
	Ol = *(*int32)(unsafe.Add(a, _consts[37]))
	fu = nK + Ol
	Ad = base.I64_trunc_sat_f64_u(base.F64_abs(X))
	*(*int64)(unsafe.Add(a, uint32(fu)+8)) = Ad
	*(*int32)(unsafe.Add(a, uint32(fu))) = base.F64_lt(X, float64(0))
	if uint64(Ad) < 4294967296 {
		goto sY
	}
	nL = 2
sZ:
	*(*int32)(unsafe.Add(a, uint32(fu)+4)) = nL
	nM = nK
	goto sX
sY:
	nL = 1
	goto sZ
sj:
	Ae = -2243003720663040
	goto sk
aA:
	dG = Af<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(Y)) | -2251799813685248
	goto eo
sl:
	if base.F64_ge(Y, float64(0)) == 0 {
		goto s0
	}
	if base.F64_lt(Y, float64(4.294967296e+09)) != 0 {
		goto aA
	}
s0:
	if base.F64_ge(Y, float64(2.251799813685248e+15)) == 0 {
		goto eD
	}
	if base.F64_lt(Y, float64(2.251804108652544e+15)) == 0 {
		goto eD
	}
	nR = base.I32_trunc_sat_f64_u(base.F64_add(Y, float64(-2.251799813685248e+15)))
s1:
	dG = base.I64_extend_i32_u(nR) | -2212217395085312
	goto eo
sm:
	Ai = 9221120237041090560
	goto sn
eD:
	On = 0
	nP = Fn1738(m, On, 4)
	a = m.M
	Oo = *(*int32)(unsafe.Add(a, _consts[37]))
	fv = nP + Oo
	Aj = base.I64_trunc_sat_f64_u(base.F64_abs(Y))
	*(*int64)(unsafe.Add(a, uint32(fv)+8)) = Aj
	*(*int32)(unsafe.Add(a, uint32(fv))) = base.F64_lt(Y, float64(0))
	if uint64(Aj) < 4294967296 {
		goto s2
	}
	nQ = 2
s3:
	*(*int32)(unsafe.Add(a, uint32(fv)+4)) = nQ
	nR = nP
	goto s1
s2:
	nQ = 1
	goto s3
so:
	Ak = -2243003720663040
	goto sp
eE:
	hX = An<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(GT)) | -2251799813685248
	goto eb
ea:
	ah8 = *(*float64)(unsafe.Add(a, uint32(cB)))
	GT = ah8
	goto eE
rK:
	aV = *(*float64)(unsafe.Add(a, uint32(cB)))
	if base.F64_ge(aV, float64(0)) == 0 {
		goto s4
	}
	if base.F64_lt(aV, float64(4.294967296e+09)) != 0 {
		GT = aV
		goto eE
	}
s4:
	if base.F64_ge(aV, float64(2.251799813685248e+15)) == 0 {
		goto eF
	}
	if base.F64_lt(aV, float64(2.251804108652544e+15)) == 0 {
		goto eF
	}
	nV = base.I32_trunc_sat_f64_u(base.F64_add(aV, float64(-2.251799813685248e+15)))
s5:
	hX = base.I64_extend_i32_u(nV) | -2212217395085312
	goto eb
rL:
	Aq = 9221120237041090560
	goto rM
eF:
	Os = 0
	nT = Fn1738(m, Os, 4)
	a = m.M
	Ot = *(*int32)(unsafe.Add(a, _consts[37]))
	fw = nT + Ot
	Ar = base.I64_trunc_sat_f64_u(base.F64_abs(aV))
	*(*int64)(unsafe.Add(a, uint32(fw)+8)) = Ar
	*(*int32)(unsafe.Add(a, uint32(fw))) = base.F64_lt(aV, float64(0))
	if uint64(Ar) < 4294967296 {
		goto s6
	}
	nU = 2
s7:
	*(*int32)(unsafe.Add(a, uint32(fw)+4)) = nU
	nV = nT
	goto s5
s6:
	nU = 1
	goto s7
eG:
	hY = As<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(GU)) | -2251799813685248
	goto ed
ec:
	ah9 = *(*float64)(unsafe.Add(a, uint32(cC)))
	GU = ah9
	goto eG
rN:
	aW = *(*float64)(unsafe.Add(a, uint32(cC)))
	if base.F64_ge(aW, float64(0)) == 0 {
		goto s8
	}
	if base.F64_lt(aW, float64(4.294967296e+09)) != 0 {
		GU = aW
		goto eG
	}
s8:
	if base.F64_ge(aW, float64(2.251799813685248e+15)) == 0 {
		goto eH
	}
	if base.F64_lt(aW, float64(2.251804108652544e+15)) == 0 {
		goto eH
	}
	nY = base.I32_trunc_sat_f64_u(base.F64_add(aW, float64(-2.251799813685248e+15)))
s9:
	hY = base.I64_extend_i32_u(nY) | -2212217395085312
	goto ed
rO:
	Av = 9221120237041090560
	goto rP
eH:
	Ou = 0
	nW = Fn1738(m, Ou, 4)
	a = m.M
	Ov = *(*int32)(unsafe.Add(a, _consts[37]))
	fx = nW + Ov
	Aw = base.I64_trunc_sat_f64_u(base.F64_abs(aW))
	*(*int64)(unsafe.Add(a, uint32(fx)+8)) = Aw
	*(*int32)(unsafe.Add(a, uint32(fx))) = base.F64_lt(aW, float64(0))
	if uint64(Aw) < 4294967296 {
		goto ta
	}
	nX = 2
tb:
	*(*int32)(unsafe.Add(a, uint32(fx)+4)) = nX
	nY = nW
	goto s9
ta:
	nX = 1
	goto tb
eI:
	hZ = Ax<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(GV)) | -2251799813685248
	goto ef
ee:
	aia = *(*float64)(unsafe.Add(a, uint32(cD)))
	GV = aia
	goto eI
rQ:
	aX = *(*float64)(unsafe.Add(a, uint32(cD)))
	if base.F64_ge(aX, float64(0)) == 0 {
		goto tc
	}
	if base.F64_lt(aX, float64(4.294967296e+09)) != 0 {
		GV = aX
		goto eI
	}
tc:
	if base.F64_ge(aX, float64(2.251799813685248e+15)) == 0 {
		goto eJ
	}
	if base.F64_lt(aX, float64(2.251804108652544e+15)) == 0 {
		goto eJ
	}
	n1 = base.I32_trunc_sat_f64_u(base.F64_add(aX, float64(-2.251799813685248e+15)))
td:
	hZ = base.I64_extend_i32_u(n1) | -2212217395085312
	goto ef
rR:
	AA = 9221120237041090560
	goto rS
eJ:
	Ow = 0
	nZ = Fn1738(m, Ow, 4)
	a = m.M
	Ox = *(*int32)(unsafe.Add(a, _consts[37]))
	fy = nZ + Ox
	AB = base.I64_trunc_sat_f64_u(base.F64_abs(aX))
	*(*int64)(unsafe.Add(a, uint32(fy)+8)) = AB
	*(*int32)(unsafe.Add(a, uint32(fy))) = base.F64_lt(aX, float64(0))
	if uint64(AB) < 4294967296 {
		goto te
	}
	n0 = 2
tf:
	*(*int32)(unsafe.Add(a, uint32(fy)+4)) = n0
	n1 = nZ
	goto td
te:
	n0 = 1
	goto tf
eK:
	h0 = AC<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(GW)) | -2251799813685248
	goto eh
eg:
	aib = *(*float64)(unsafe.Add(a, uint32(cE)))
	GW = aib
	goto eK
rT:
	aY = *(*float64)(unsafe.Add(a, uint32(cE)))
	if base.F64_ge(aY, float64(0)) == 0 {
		goto tg
	}
	if base.F64_lt(aY, float64(4.294967296e+09)) != 0 {
		GW = aY
		goto eK
	}
tg:
	if base.F64_ge(aY, float64(2.251799813685248e+15)) == 0 {
		goto eL
	}
	if base.F64_lt(aY, float64(2.251804108652544e+15)) == 0 {
		goto eL
	}
	n4 = base.I32_trunc_sat_f64_u(base.F64_add(aY, float64(-2.251799813685248e+15)))
th:
	h0 = base.I64_extend_i32_u(n4) | -2212217395085312
	goto eh
rU:
	AF = 9221120237041090560
	goto rV
eL:
	Oy = 0
	n2 = Fn1738(m, Oy, 4)
	a = m.M
	Oz = *(*int32)(unsafe.Add(a, _consts[37]))
	fz = n2 + Oz
	AG = base.I64_trunc_sat_f64_u(base.F64_abs(aY))
	*(*int64)(unsafe.Add(a, uint32(fz)+8)) = AG
	*(*int32)(unsafe.Add(a, uint32(fz))) = base.F64_lt(aY, float64(0))
	if uint64(AG) < 4294967296 {
		goto ti
	}
	n3 = 2
tj:
	*(*int32)(unsafe.Add(a, uint32(fz)+4)) = n3
	n4 = n2
	goto th
ti:
	n3 = 1
	goto tj
eM:
	h1 = AH<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(GX)) | -2251799813685248
	goto ej
ei:
	aic = *(*float64)(unsafe.Add(a, uint32(cF)))
	GX = aic
	goto eM
rW:
	aZ = *(*float64)(unsafe.Add(a, uint32(cF)))
	if base.F64_ge(aZ, float64(0)) == 0 {
		goto tk
	}
	if base.F64_lt(aZ, float64(4.294967296e+09)) != 0 {
		GX = aZ
		goto eM
	}
tk:
	if base.F64_ge(aZ, float64(2.251799813685248e+15)) == 0 {
		goto eN
	}
	if base.F64_lt(aZ, float64(2.251804108652544e+15)) == 0 {
		goto eN
	}
	n7 = base.I32_trunc_sat_f64_u(base.F64_add(aZ, float64(-2.251799813685248e+15)))
tl:
	h1 = base.I64_extend_i32_u(n7) | -2212217395085312
	goto ej
rX:
	AK = 9221120237041090560
	goto rY
eN:
	OA = 0
	n5 = Fn1738(m, OA, 4)
	a = m.M
	OB = *(*int32)(unsafe.Add(a, _consts[37]))
	fA = n5 + OB
	AL = base.I64_trunc_sat_f64_u(base.F64_abs(aZ))
	*(*int64)(unsafe.Add(a, uint32(fA)+8)) = AL
	*(*int32)(unsafe.Add(a, uint32(fA))) = base.F64_lt(aZ, float64(0))
	if uint64(AL) < 4294967296 {
		goto tm
	}
	n6 = 2
tn:
	*(*int32)(unsafe.Add(a, uint32(fA)+4)) = n6
	n7 = n5
	goto tl
tm:
	n6 = 1
	goto tn
h0:
	od = base.B2i32(n8 != 6)
	goto h6
h2:
	OI = *(*int32)(unsafe.Add(a, uint32(fB)+4))
	bB = *(*int64)(unsafe.Add(a, uint32(n9+OI)))
	if bB == 0 {
		AQ = 0
		*(*int64)(unsafe.Add(a, uint32(j)+40)) = AQ
		*(*int64)(unsafe.Add(a, uint32(j)+32)) = AQ
		goto k
	}
	if !(18444492273895866367 < uint64(bB)) {
		*(*int64)(unsafe.Add(a, uint32(j)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(j)+32)) = bB
		goto k
	}
	if bB&4398046511104 != 0 {
		Fn1739(m, j+32, bB)
		a = m.M
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = int64(uint64(bB)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(j)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(bB))
	goto k
h4:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = 4665148671816368128
	goto bl
h3:
	abW = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(j))) = abW
	abX = *(*int64)(unsafe.Add(a, uint32(j)+24))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = abX
	Fn732(m, j+32, j)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = 195
	aie = *(*float64)(unsafe.Add(a, uint32(j)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(aie))
	goto bl
h5:
	aif = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	fC = base.I32_trunc_sat_f64_u(aif)
	if ob == fC {
		bQ = 1
		goto l
	}
	OJ = 0
	fD = *(*int32)(unsafe.Add(a, _consts[37]))
	fE = fD + fC
	OK = *(*int32)(unsafe.Add(a, uint32(fE)))
	if OK != oc {
		goto to
	}
	if AS == 195 {
		goto tp
	}
	OL = Fn1848(m, ob, fC, oc)
	a = m.M
	bQ = OL
	goto l
to:
	bQ = OJ
	goto l
tp:
	ab0 = *(*int64)(unsafe.Add(a, uint32(fE+4)))
	ab1 = *(*int64)(unsafe.Add(a, uint32(fD)+uint32(_consts[512])))
	ab2 = *(*int64)(unsafe.Add(a, uint32(fE+4)))
	ab3 = *(*int64)(unsafe.Add(a, uint32(fD)+uint32(_consts[512])))
	bQ = base.B2i32(ab0 == ab1) & base.B2i32(ab2 == ab3)
	goto l
h8:
	GY = float64(1)
	goto h9
bm:
	ab8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[631]))) = ab8
	ab9 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[632]))) = ab9
	Fn972(m, b+8240, b+5216)
	a = m.M
	OP = m.ExcPending
	if OP != 0 {
		goto a
	}
	AU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[633])))
	if 1 < uint64(AU+-1) {
		goto tq
	}
	G4 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[634])))
	G5 = float64(0)
	fF = base.F64_gt(G4, G5) | base.F64_lt(G4, G5) ^ 1
eO:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = base.F64_convert_i32_u(fF)
	goto I
ia:
	if h2 == 0 {
		goto I
	}
	ab6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[635]))) = ab6
	ab7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[636]))) = ab7
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[635])))
	if h3 != 1 {
		goto tr
	}
	G2 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[636])))
	G3 = float64(0)
	cG = base.F64_gt(G2, G3) | base.F64_lt(G2, G3)
aB:
	if cG == 0 {
		goto I
	}
	goto bm
tr:
	iU = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[636])))
	if h3&-129 == 67 {
		OM = 0
		ON = *(*int32)(unsafe.Add(a, _consts[37]))
		OO = *(*int32)(unsafe.Add(a, uint32(ON+base.I32_trunc_sat_f64_u(iU))))
		cG = base.B2i32(OO != OM)
		goto aB
	}
	if h3 == 4 {
		cG = base.F64_ne(iU, float64(0))
		goto aB
	}
	cG = base.B2i32(base.I32_trunc_sat_f64_u(iU) != 0)
	goto aB
tq:
	if base.B2i32(AU == 0) != 0 {
		fF = 1
		goto eO
	}
	aca = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[633])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[637]))) = aca
	acb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[634])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638]))) = acb
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[637])))
	if h4 != 1 {
		goto ts
	}
	G6 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[638])))
	G7 = float64(0)
	cH = base.F64_gt(G6, G7) | base.F64_lt(G6, G7)
aC:
	fF = base.B2i32(cH == 0)
	goto eO
ts:
	iV = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[638])))
	if h4&-129 == 67 {
		OQ = 0
		OR = *(*int32)(unsafe.Add(a, _consts[37]))
		OS = *(*int32)(unsafe.Add(a, uint32(OR+base.I32_trunc_sat_f64_u(iV))))
		cH = base.B2i32(OS != OQ)
		goto aC
	}
	if h4 == 4 {
		cH = base.F64_ne(iV, float64(0))
		goto aC
	}
	cH = base.B2i32(base.I32_trunc_sat_f64_u(iV) != 0)
	goto aC
bn:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = 4607182418800017408
	AV = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = AV
	acf = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if acf != AV {
		goto tt
	}
	aih = *(*float64)(unsafe.Add(a, uint32(l4)))
	oe = base.F64_ge(aih, float64(1))
tu:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = base.F64_convert_i32_u(oe)
	goto J
ib:
	if h5 == 0 {
		goto J
	}
	acd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639]))) = acd
	ace = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[640]))) = ace
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	if h6 != 1 {
		goto tv
	}
	Ha = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[640])))
	Hb = float64(0)
	cI = base.F64_gt(Ha, Hb) | base.F64_lt(Ha, Hb)
aD:
	if cI == 0 {
		goto J
	}
	goto bn
tv:
	iW = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[640])))
	if h6&-129 == 67 {
		OT = 0
		OU = *(*int32)(unsafe.Add(a, _consts[37]))
		OV = *(*int32)(unsafe.Add(a, uint32(OU+base.I32_trunc_sat_f64_u(iW))))
		cI = base.B2i32(OV != OT)
		goto aD
	}
	if h6 == 4 {
		cI = base.F64_ne(iW, float64(0))
		goto aD
	}
	cI = base.B2i32(base.I32_trunc_sat_f64_u(iW) != 0)
	goto aD
tt:
	acg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[641]))) = acg
	ach = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[642]))) = ach
	aci = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[643]))) = aci
	acj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[644]))) = acj
	OW = Fn1862(m, b+5168, b+5152)
	a = m.M
	OX = m.ExcPending
	if OX != 0 {
		goto a
	}
	oe = base.B2i32(OW < 1)
	goto tu
bo:
	dH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = dH
	acn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = acn
	if dH == 0 {
		goto bg
	}
	aii = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	of = base.I32_trunc_sat_f64_u(aii)
	if dH != 7 {
		goto tw
	}
	if of == 0 {
		goto bg
	}
tw:
	aco = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aco
	acp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = acp
	acq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[645]))) = acq
	acr = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[646]))) = acr
	Fn252(m, b+10512, l1, b+5120)
	a = m.M
	O1 = m.ExcPending
	if O1 != 0 {
		goto a
	}
	h9 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = h9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = 4679787019872763904
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = h9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = 4680348320558743552
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = h9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = 4680353268361068544
	if base.I32_wrap_i64(dH) != 72 {
		goto tx
	}
	O2 = *(*int32)(unsafe.Add(a, uint32(o+of)+12))
	if O2 == 0 {
		goto ty
	}
	acs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = acs
	act = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = act
	acu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = acu
	acv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[648]))) = acv
	Fn1867(m, b+10400, b+4960, 68168, 1087896)
	a = m.M
	O3 = m.ExcPending
	if O3 != 0 {
		goto a
	}
	AW = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[649]))) = AW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[650]))) = AW
	acw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[651]))) = acw
	acx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[652]))) = acx
	AX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[652])))
	AY = AX + -1
	if 3 < uint64(AY) {
		goto eP
	}
	switch base.I32_wrap_i64(AY) {
	default:
	case 1, 2:
		goto eP
	case 3:
		goto tz
	}
	AZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[651])))
	if 18444492273895866367 < uint64(AZ) {
		goto tA
	}
	A0 = AZ
tB:
	ia = A0
eQ:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[653]))) = ia
	acy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[654]))) = acy
	acz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[655]))) = acz
	A2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[655])))
	A3 = A2 + -1
	if 3 < uint64(A3) {
		goto eR
	}
	switch base.I32_wrap_i64(A3) {
	default:
	case 1, 2:
		goto eR
	case 3:
		goto tC
	}
	A4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[654])))
	if 18444492273895866367 < uint64(A4) {
		goto tD
	}
	A5 = A4
tE:
	ib = A5
eS:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[656]))) = ib
	acA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = acA
	acB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = acB
	A7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[658])))
	A8 = A7 + -1
	if 3 < uint64(A8) {
		goto eT
	}
	switch base.I32_wrap_i64(A8) {
	default:
	case 1, 2:
		goto eT
	case 3:
		goto tF
	}
	A9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[657])))
	if 18444492273895866367 < uint64(A9) {
		goto tG
	}
	Ba = A9
tH:
	ic = Ba
eU:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = ic
	acC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = acC
	acD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = acD
	Bc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[661])))
	Bd = Bc + -1
	if 3 < uint64(Bd) {
		goto eV
	}
	switch base.I32_wrap_i64(Bd) {
	default:
	case 1, 2:
		goto eV
	case 3:
		goto tI
	}
	Be = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[660])))
	if 18444492273895866367 < uint64(Be) {
		goto tJ
	}
	Bf = Be
tK:
	id = Bf
eW:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = id
	acE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[663]))) = acE
	acF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[664]))) = acF
	Bh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[664])))
	Bi = Bh + -1
	if 3 < uint64(Bi) {
		goto eX
	}
	switch base.I32_wrap_i64(Bi) {
	default:
	case 1, 2:
		goto eX
	case 3:
		goto tL
	}
	Bj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[663])))
	if 18444492273895866367 < uint64(Bj) {
		goto tM
	}
	Bk = Bj
tN:
	ie = Bk
eY:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[665]))) = ie
	acG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[666]))) = acG
	acH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[667]))) = acH
	acI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	acJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	acK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[650])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[668]))) = acK
	acL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[649])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[669]))) = acL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[670]))) = acJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[671]))) = acI
	Fn1195(m, b+10432, b+4864, b+4848, b+4832, 5, b+8184)
	a = m.M
	Pe = m.ExcPending
	if Pe != 0 {
		goto a
	}
	goto c
ic:
	if h7 == 0 {
		goto c
	}
	acl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[672]))) = acl
	acm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[673]))) = acm
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[672])))
	if h8 != 1 {
		goto tO
	}
	He = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[673])))
	Hf = float64(0)
	cJ = base.F64_gt(He, Hf) | base.F64_lt(He, Hf)
aE:
	if cJ == 0 {
		goto c
	}
	goto bo
tO:
	iX = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[673])))
	if h8&-129 == 67 {
		OY = 0
		OZ = *(*int32)(unsafe.Add(a, _consts[37]))
		O0 = *(*int32)(unsafe.Add(a, uint32(OZ+base.I32_trunc_sat_f64_u(iX))))
		cJ = base.B2i32(O0 != OY)
		goto aE
	}
	if h8 == 4 {
		cJ = base.F64_ne(iX, float64(0))
		goto aE
	}
	cJ = base.B2i32(base.I32_trunc_sat_f64_u(iX) != 0)
	goto aE
tx:
	acZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[674]))) = acZ
	ac0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[675]))) = ac0
	Fn1867(m, b+10352, b+5104, 68168, 1256808)
	a = m.M
	Pz = m.ExcPending
	if Pz != 0 {
		goto a
	}
	BR = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[676]))) = BR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[677]))) = BR
	ac1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[678]))) = ac1
	ac2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[679]))) = ac2
	BS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[679])))
	BT = BS + -1
	if 3 < uint64(BT) {
		goto eZ
	}
	switch base.I32_wrap_i64(BT) {
	default:
	case 1, 2:
		goto eZ
	case 3:
		goto tP
	}
	BU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[678])))
	if 18444492273895866367 < uint64(BU) {
		goto tQ
	}
	BV = BU
tR:
	ig = BV
e0:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[680]))) = ig
	ac3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[681]))) = ac3
	ac4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[682]))) = ac4
	BX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[682])))
	BY = BX + -1
	if 3 < uint64(BY) {
		goto e1
	}
	switch base.I32_wrap_i64(BY) {
	default:
	case 1, 2:
		goto e1
	case 3:
		goto tS
	}
	BZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[681])))
	if 18444492273895866367 < uint64(BZ) {
		goto tT
	}
	B0 = BZ
tU:
	ih = B0
e2:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[683]))) = ih
	ac5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[684]))) = ac5
	ac6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[685]))) = ac6
	B2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[685])))
	B3 = B2 + -1
	if 3 < uint64(B3) {
		goto e3
	}
	switch base.I32_wrap_i64(B3) {
	default:
	case 1, 2:
		goto e3
	case 3:
		goto tV
	}
	B4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[684])))
	if 18444492273895866367 < uint64(B4) {
		goto tW
	}
	B5 = B4
tX:
	ii = B5
e4:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[686]))) = ii
	ac7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[687]))) = ac7
	ac8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = ac8
	B7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[688])))
	B8 = B7 + -1
	if 3 < uint64(B8) {
		goto e5
	}
	switch base.I32_wrap_i64(B8) {
	default:
	case 1, 2:
		goto e5
	case 3:
		goto tY
	}
	B9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[687])))
	if 18444492273895866367 < uint64(B9) {
		goto tZ
	}
	Ca = B9
t0:
	ij = Ca
e6:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = ij
	ac9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = ac9
	ada = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = ada
	Cc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[691])))
	Cd = Cc + -1
	if 3 < uint64(Cd) {
		goto e7
	}
	switch base.I32_wrap_i64(Cd) {
	default:
	case 1, 2:
		goto e7
	case 3:
		goto t1
	}
	Ce = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[690])))
	if 18444492273895866367 < uint64(Ce) {
		goto t2
	}
	Cf = Ce
t3:
	ik = Cf
e8:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = ik
	adb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[693]))) = adb
	adc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[694]))) = adc
	add = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ade = *(*int64)(unsafe.Add(a, uint32(l2)))
	adf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[677])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[695]))) = adf
	adg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[676])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[696]))) = adg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[697]))) = ade
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[698]))) = add
	Fn1195(m, b+10448, b+5008, b+4992, b+4976, 5, b+8112)
	a = m.M
	PK = m.ExcPending
	if PK != 0 {
		goto a
	}
	goto c
ty:
	ov = int32(*(*uint8)(unsafe.Add(a, _consts[538])))
	ow = 72
	ox = int32(*(*uint16)(unsafe.Add(a, uint32(ov<<1)+uint32(_consts[539]))))
	fL = ov * 12
	cK = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[540])))
	Pf = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[541])))
	if uint32(Pf) <= uint32(cK) {
		goto t4
	}
	*(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[540]))) = cK + ox
	Pg = *(*int32)(unsafe.Add(a, _consts[542]))
	*(*uint8)(unsafe.Add(a, uint32(Pg+int32(uint32(cK)>>4)))) = uint8(ow)
	t = cK
t5:
	cL = o + t
	*(*int64)(unsafe.Add(a, uint32(cL)+8)) = 5
	*(*int32)(unsafe.Add(a, uint32(cL)+4)) = t + 16
	*(*int32)(unsafe.Add(a, uint32(cL))) = 0
	acM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[699]))) = acM
	acN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[700]))) = acN
	Z = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[700])))
	Bm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[699])))
	Bn = Bm + -1
	if 3 < uint64(Bn) {
		goto aF
	}
	switch base.I32_wrap_i64(Bn) {
	default:
	case 1, 2:
		goto aF
	case 3:
		goto t6
	}
	Bo = base.I64_reinterpret_f64(Z)
	if 18444492273895866367 < uint64(Bo) {
		goto t7
	}
	Bp = Bo
t8:
	dI = Bp
e9:
	Pk = 0
	Pl = *(*int32)(unsafe.Add(a, _consts[37]))
	oB = Pl + t
	*(*int32)(unsafe.Add(a, uint32(oB))) = 1
	if dI == 0 {
		goto t9
	}
	Br = dI
ua:
	*(*int64)(unsafe.Add(a, uint32(oB+Pk)+16)) = Br
	acO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[701]))) = acO
	acP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[702]))) = acP
	aa = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[702])))
	Bs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[701])))
	Bt = Bs + -1
	if 3 < uint64(Bt) {
		goto aG
	}
	switch base.I32_wrap_i64(Bt) {
	default:
	case 1, 2:
		goto aG
	case 3:
		goto ub
	}
	Bu = base.I64_reinterpret_f64(aa)
	if 18444492273895866367 < uint64(Bu) {
		goto uc
	}
	Bv = Bu
ud:
	dJ = Bv
fa:
	Po = *(*int32)(unsafe.Add(a, _consts[37]))
	oF = Po + t
	*(*int32)(unsafe.Add(a, uint32(oF))) = 2
	if dJ == 0 {
		goto ue
	}
	Bx = dJ
uf:
	*(*int64)(unsafe.Add(a, uint32(oF+8)+16)) = Bx
	acQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[703]))) = acQ
	acR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[704]))) = acR
	ab = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[704])))
	By = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[703])))
	Bz = By + -1
	if 3 < uint64(Bz) {
		goto aH
	}
	switch base.I32_wrap_i64(Bz) {
	default:
	case 1, 2:
		goto aH
	case 3:
		goto ug
	}
	BA = base.I64_reinterpret_f64(ab)
	if 18444492273895866367 < uint64(BA) {
		goto uh
	}
	BB = BA
ui:
	dK = BB
fb:
	Pr = *(*int32)(unsafe.Add(a, _consts[37]))
	oJ = Pr + t
	*(*int32)(unsafe.Add(a, uint32(oJ))) = 3
	if dK == 0 {
		goto uj
	}
	BD = dK
uk:
	*(*int64)(unsafe.Add(a, uint32(oJ+16)+16)) = BD
	acS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = acS
	acT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[706]))) = acT
	ac = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[706])))
	BE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[705])))
	BF = BE + -1
	if 3 < uint64(BF) {
		goto aI
	}
	switch base.I32_wrap_i64(BF) {
	default:
	case 1, 2:
		goto aI
	case 3:
		goto ul
	}
	BG = base.I64_reinterpret_f64(ac)
	if 18444492273895866367 < uint64(BG) {
		goto um
	}
	BH = BG
un:
	dL = BH
fc:
	Pu = *(*int32)(unsafe.Add(a, _consts[37]))
	oN = Pu + t
	*(*int32)(unsafe.Add(a, uint32(oN))) = 4
	if dL == 0 {
		goto uo
	}
	BJ = dL
up:
	*(*int64)(unsafe.Add(a, uint32(oN+24)+16)) = BJ
	acU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[707]))) = acU
	acV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[708]))) = acV
	ad = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[708])))
	BK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[707])))
	BL = BK + -1
	if 3 < uint64(BL) {
		goto aJ
	}
	switch base.I32_wrap_i64(BL) {
	default:
	case 1, 2:
		goto aJ
	case 3:
		goto uq
	}
	BM = base.I64_reinterpret_f64(ad)
	if 18444492273895866367 < uint64(BM) {
		goto ur
	}
	BN = BM
us:
	dM = BN
fd:
	Px = *(*int32)(unsafe.Add(a, _consts[37]))
	oR = Px + t
	*(*int32)(unsafe.Add(a, uint32(oR))) = 5
	if dM == 0 {
		goto ut
	}
	BP = dM
uu:
	*(*int64)(unsafe.Add(a, uint32(oR+32)+16)) = BP
	*(*int32)(unsafe.Add(a, uint32(cL))) = 5
	BQ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[709]))) = BQ
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[710]))) = base.F64_convert_i32_u(t)
	acW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	acX = *(*int64)(unsafe.Add(a, uint32(l2)))
	acY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[710])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[711]))) = acY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[712]))) = BQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[713]))) = acX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[714]))) = acW
	Fn804(m, b+10432, b+4736, b+4720)
	a = m.M
	Py = m.ExcPending
	if Py != 0 {
		goto a
	}
	goto c
fe:
	ia = AX<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(Hg)) | -2251799813685248
	goto eQ
eP:
	aij = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[651])))
	Hg = aij
	goto fe
tz:
	a0 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[651])))
	if base.F64_ge(a0, float64(0)) == 0 {
		goto uv
	}
	if base.F64_lt(a0, float64(4.294967296e+09)) != 0 {
		Hg = a0
		goto fe
	}
uv:
	if base.F64_ge(a0, float64(2.251799813685248e+15)) == 0 {
		goto ff
	}
	if base.F64_lt(a0, float64(2.251804108652544e+15)) == 0 {
		goto ff
	}
	oi = base.I32_trunc_sat_f64_u(base.F64_add(a0, float64(-2.251799813685248e+15)))
uw:
	ia = base.I64_extend_i32_u(oi) | -2212217395085312
	goto eQ
tA:
	A0 = 9221120237041090560
	goto tB
ff:
	O4 = 0
	og = Fn1738(m, O4, 4)
	a = m.M
	O5 = *(*int32)(unsafe.Add(a, _consts[37]))
	fG = og + O5
	A1 = base.I64_trunc_sat_f64_u(base.F64_abs(a0))
	*(*int64)(unsafe.Add(a, uint32(fG)+8)) = A1
	*(*int32)(unsafe.Add(a, uint32(fG))) = base.F64_lt(a0, float64(0))
	if uint64(A1) < 4294967296 {
		goto ux
	}
	oh = 2
uy:
	*(*int32)(unsafe.Add(a, uint32(fG)+4)) = oh
	oi = og
	goto uw
ux:
	oh = 1
	goto uy
fg:
	ib = A2<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(Hh)) | -2251799813685248
	goto eS
eR:
	aik = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[654])))
	Hh = aik
	goto fg
tC:
	a1 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[654])))
	if base.F64_ge(a1, float64(0)) == 0 {
		goto uz
	}
	if base.F64_lt(a1, float64(4.294967296e+09)) != 0 {
		Hh = a1
		goto fg
	}
uz:
	if base.F64_ge(a1, float64(2.251799813685248e+15)) == 0 {
		goto fh
	}
	if base.F64_lt(a1, float64(2.251804108652544e+15)) == 0 {
		goto fh
	}
	ol = base.I32_trunc_sat_f64_u(base.F64_add(a1, float64(-2.251799813685248e+15)))
uA:
	ib = base.I64_extend_i32_u(ol) | -2212217395085312
	goto eS
tD:
	A5 = 9221120237041090560
	goto tE
fh:
	O6 = 0
	oj = Fn1738(m, O6, 4)
	a = m.M
	O7 = *(*int32)(unsafe.Add(a, _consts[37]))
	fH = oj + O7
	A6 = base.I64_trunc_sat_f64_u(base.F64_abs(a1))
	*(*int64)(unsafe.Add(a, uint32(fH)+8)) = A6
	*(*int32)(unsafe.Add(a, uint32(fH))) = base.F64_lt(a1, float64(0))
	if uint64(A6) < 4294967296 {
		goto uB
	}
	ok = 2
uC:
	*(*int32)(unsafe.Add(a, uint32(fH)+4)) = ok
	ol = oj
	goto uA
uB:
	ok = 1
	goto uC
fi:
	ic = A7<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(Hi)) | -2251799813685248
	goto eU
eT:
	ail = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[657])))
	Hi = ail
	goto fi
tF:
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[657])))
	if base.F64_ge(a2, float64(0)) == 0 {
		goto uD
	}
	if base.F64_lt(a2, float64(4.294967296e+09)) != 0 {
		Hi = a2
		goto fi
	}
uD:
	if base.F64_ge(a2, float64(2.251799813685248e+15)) == 0 {
		goto fj
	}
	if base.F64_lt(a2, float64(2.251804108652544e+15)) == 0 {
		goto fj
	}
	oo = base.I32_trunc_sat_f64_u(base.F64_add(a2, float64(-2.251799813685248e+15)))
uE:
	ic = base.I64_extend_i32_u(oo) | -2212217395085312
	goto eU
tG:
	Ba = 9221120237041090560
	goto tH
fj:
	O8 = 0
	om = Fn1738(m, O8, 4)
	a = m.M
	O9 = *(*int32)(unsafe.Add(a, _consts[37]))
	fI = om + O9
	Bb = base.I64_trunc_sat_f64_u(base.F64_abs(a2))
	*(*int64)(unsafe.Add(a, uint32(fI)+8)) = Bb
	*(*int32)(unsafe.Add(a, uint32(fI))) = base.F64_lt(a2, float64(0))
	if uint64(Bb) < 4294967296 {
		goto uF
	}
	on = 2
uG:
	*(*int32)(unsafe.Add(a, uint32(fI)+4)) = on
	oo = om
	goto uE
uF:
	on = 1
	goto uG
fk:
	id = Bc<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(Hj)) | -2251799813685248
	goto eW
eV:
	aim = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[660])))
	Hj = aim
	goto fk
tI:
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[660])))
	if base.F64_ge(a3, float64(0)) == 0 {
		goto uH
	}
	if base.F64_lt(a3, float64(4.294967296e+09)) != 0 {
		Hj = a3
		goto fk
	}
uH:
	if base.F64_ge(a3, float64(2.251799813685248e+15)) == 0 {
		goto fl
	}
	if base.F64_lt(a3, float64(2.251804108652544e+15)) == 0 {
		goto fl
	}
	or = base.I32_trunc_sat_f64_u(base.F64_add(a3, float64(-2.251799813685248e+15)))
uI:
	id = base.I64_extend_i32_u(or) | -2212217395085312
	goto eW
tJ:
	Bf = 9221120237041090560
	goto tK
fl:
	Pa = 0
	op = Fn1738(m, Pa, 4)
	a = m.M
	Pb = *(*int32)(unsafe.Add(a, _consts[37]))
	fJ = op + Pb
	Bg = base.I64_trunc_sat_f64_u(base.F64_abs(a3))
	*(*int64)(unsafe.Add(a, uint32(fJ)+8)) = Bg
	*(*int32)(unsafe.Add(a, uint32(fJ))) = base.F64_lt(a3, float64(0))
	if uint64(Bg) < 4294967296 {
		goto uJ
	}
	oq = 2
uK:
	*(*int32)(unsafe.Add(a, uint32(fJ)+4)) = oq
	or = op
	goto uI
uJ:
	oq = 1
	goto uK
fm:
	ie = Bh<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(Hk)) | -2251799813685248
	goto eY
eX:
	ain = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[663])))
	Hk = ain
	goto fm
tL:
	a4 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[663])))
	if base.F64_ge(a4, float64(0)) == 0 {
		goto uL
	}
	if base.F64_lt(a4, float64(4.294967296e+09)) != 0 {
		Hk = a4
		goto fm
	}
uL:
	if base.F64_ge(a4, float64(2.251799813685248e+15)) == 0 {
		goto fn
	}
	if base.F64_lt(a4, float64(2.251804108652544e+15)) == 0 {
		goto fn
	}
	ou = base.I32_trunc_sat_f64_u(base.F64_add(a4, float64(-2.251799813685248e+15)))
uM:
	ie = base.I64_extend_i32_u(ou) | -2212217395085312
	goto eY
tM:
	Bk = 9221120237041090560
	goto tN
fn:
	Pc = 0
	os = Fn1738(m, Pc, 4)
	a = m.M
	Pd = *(*int32)(unsafe.Add(a, _consts[37]))
	fK = os + Pd
	Bl = base.I64_trunc_sat_f64_u(base.F64_abs(a4))
	*(*int64)(unsafe.Add(a, uint32(fK)+8)) = Bl
	*(*int32)(unsafe.Add(a, uint32(fK))) = base.F64_lt(a4, float64(0))
	if uint64(Bl) < 4294967296 {
		goto uN
	}
	ot = 2
uO:
	*(*int32)(unsafe.Add(a, uint32(fK)+4)) = ot
	ou = os
	goto uM
uN:
	ot = 1
	goto uO
t4:
	Ph = Fn1760(m, ox, ow)
	a = m.M
	t = Ph
	goto t5
aF:
	dI = Bm<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(Z)) | -2251799813685248
	goto e9
t6:
	if base.F64_ge(Z, float64(0)) == 0 {
		goto uP
	}
	if base.F64_lt(Z, float64(4.294967296e+09)) != 0 {
		goto aF
	}
uP:
	if base.F64_ge(Z, float64(2.251799813685248e+15)) == 0 {
		goto fo
	}
	if base.F64_lt(Z, float64(2.251804108652544e+15)) == 0 {
		goto fo
	}
	oA = base.I32_trunc_sat_f64_u(base.F64_add(Z, float64(-2.251799813685248e+15)))
uQ:
	dI = base.I64_extend_i32_u(oA) | -2212217395085312
	goto e9
t7:
	Bp = 9221120237041090560
	goto t8
fo:
	Pi = 0
	oy = Fn1738(m, Pi, 4)
	a = m.M
	Pj = *(*int32)(unsafe.Add(a, _consts[37]))
	fM = oy + Pj
	Bq = base.I64_trunc_sat_f64_u(base.F64_abs(Z))
	*(*int64)(unsafe.Add(a, uint32(fM)+8)) = Bq
	*(*int32)(unsafe.Add(a, uint32(fM))) = base.F64_lt(Z, float64(0))
	if uint64(Bq) < 4294967296 {
		goto uR
	}
	oz = 2
uS:
	*(*int32)(unsafe.Add(a, uint32(fM)+4)) = oz
	oA = oy
	goto uQ
uR:
	oz = 1
	goto uS
t9:
	Br = -2243003720663040
	goto ua
aG:
	dJ = Bs<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(aa)) | -2251799813685248
	goto fa
ub:
	if base.F64_ge(aa, float64(0)) == 0 {
		goto uT
	}
	if base.F64_lt(aa, float64(4.294967296e+09)) != 0 {
		goto aG
	}
uT:
	if base.F64_ge(aa, float64(2.251799813685248e+15)) == 0 {
		goto fp
	}
	if base.F64_lt(aa, float64(2.251804108652544e+15)) == 0 {
		goto fp
	}
	oE = base.I32_trunc_sat_f64_u(base.F64_add(aa, float64(-2.251799813685248e+15)))
uU:
	dJ = base.I64_extend_i32_u(oE) | -2212217395085312
	goto fa
uc:
	Bv = 9221120237041090560
	goto ud
fp:
	Pm = 0
	oC = Fn1738(m, Pm, 4)
	a = m.M
	Pn = *(*int32)(unsafe.Add(a, _consts[37]))
	fN = oC + Pn
	Bw = base.I64_trunc_sat_f64_u(base.F64_abs(aa))
	*(*int64)(unsafe.Add(a, uint32(fN)+8)) = Bw
	*(*int32)(unsafe.Add(a, uint32(fN))) = base.F64_lt(aa, float64(0))
	if uint64(Bw) < 4294967296 {
		goto uV
	}
	oD = 2
uW:
	*(*int32)(unsafe.Add(a, uint32(fN)+4)) = oD
	oE = oC
	goto uU
uV:
	oD = 1
	goto uW
ue:
	Bx = -2243003720663040
	goto uf
aH:
	dK = By<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(ab)) | -2251799813685248
	goto fb
ug:
	if base.F64_ge(ab, float64(0)) == 0 {
		goto uX
	}
	if base.F64_lt(ab, float64(4.294967296e+09)) != 0 {
		goto aH
	}
uX:
	if base.F64_ge(ab, float64(2.251799813685248e+15)) == 0 {
		goto fq
	}
	if base.F64_lt(ab, float64(2.251804108652544e+15)) == 0 {
		goto fq
	}
	oI = base.I32_trunc_sat_f64_u(base.F64_add(ab, float64(-2.251799813685248e+15)))
uY:
	dK = base.I64_extend_i32_u(oI) | -2212217395085312
	goto fb
uh:
	BB = 9221120237041090560
	goto ui
fq:
	Pp = 0
	oG = Fn1738(m, Pp, 4)
	a = m.M
	Pq = *(*int32)(unsafe.Add(a, _consts[37]))
	fO = oG + Pq
	BC = base.I64_trunc_sat_f64_u(base.F64_abs(ab))
	*(*int64)(unsafe.Add(a, uint32(fO)+8)) = BC
	*(*int32)(unsafe.Add(a, uint32(fO))) = base.F64_lt(ab, float64(0))
	if uint64(BC) < 4294967296 {
		goto uZ
	}
	oH = 2
u0:
	*(*int32)(unsafe.Add(a, uint32(fO)+4)) = oH
	oI = oG
	goto uY
uZ:
	oH = 1
	goto u0
uj:
	BD = -2243003720663040
	goto uk
aI:
	dL = BE<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(ac)) | -2251799813685248
	goto fc
ul:
	if base.F64_ge(ac, float64(0)) == 0 {
		goto u1
	}
	if base.F64_lt(ac, float64(4.294967296e+09)) != 0 {
		goto aI
	}
u1:
	if base.F64_ge(ac, float64(2.251799813685248e+15)) == 0 {
		goto fr
	}
	if base.F64_lt(ac, float64(2.251804108652544e+15)) == 0 {
		goto fr
	}
	oM = base.I32_trunc_sat_f64_u(base.F64_add(ac, float64(-2.251799813685248e+15)))
u2:
	dL = base.I64_extend_i32_u(oM) | -2212217395085312
	goto fc
um:
	BH = 9221120237041090560
	goto un
fr:
	Ps = 0
	oK = Fn1738(m, Ps, 4)
	a = m.M
	Pt = *(*int32)(unsafe.Add(a, _consts[37]))
	fP = oK + Pt
	BI = base.I64_trunc_sat_f64_u(base.F64_abs(ac))
	*(*int64)(unsafe.Add(a, uint32(fP)+8)) = BI
	*(*int32)(unsafe.Add(a, uint32(fP))) = base.F64_lt(ac, float64(0))
	if uint64(BI) < 4294967296 {
		goto u3
	}
	oL = 2
u4:
	*(*int32)(unsafe.Add(a, uint32(fP)+4)) = oL
	oM = oK
	goto u2
u3:
	oL = 1
	goto u4
uo:
	BJ = -2243003720663040
	goto up
aJ:
	dM = BK<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(ad)) | -2251799813685248
	goto fd
uq:
	if base.F64_ge(ad, float64(0)) == 0 {
		goto u5
	}
	if base.F64_lt(ad, float64(4.294967296e+09)) != 0 {
		goto aJ
	}
u5:
	if base.F64_ge(ad, float64(2.251799813685248e+15)) == 0 {
		goto fs
	}
	if base.F64_lt(ad, float64(2.251804108652544e+15)) == 0 {
		goto fs
	}
	oQ = base.I32_trunc_sat_f64_u(base.F64_add(ad, float64(-2.251799813685248e+15)))
u6:
	dM = base.I64_extend_i32_u(oQ) | -2212217395085312
	goto fd
ur:
	BN = 9221120237041090560
	goto us
fs:
	Pv = 0
	oO = Fn1738(m, Pv, 4)
	a = m.M
	Pw = *(*int32)(unsafe.Add(a, _consts[37]))
	fQ = oO + Pw
	BO = base.I64_trunc_sat_f64_u(base.F64_abs(ad))
	*(*int64)(unsafe.Add(a, uint32(fQ)+8)) = BO
	*(*int32)(unsafe.Add(a, uint32(fQ))) = base.F64_lt(ad, float64(0))
	if uint64(BO) < 4294967296 {
		goto u7
	}
	oP = 2
u8:
	*(*int32)(unsafe.Add(a, uint32(fQ)+4)) = oP
	oQ = oO
	goto u6
u7:
	oP = 1
	goto u8
ut:
	BP = -2243003720663040
	goto uu
ft:
	ig = BS<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(Hl)) | -2251799813685248
	goto e0
eZ:
	aio = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[678])))
	Hl = aio
	goto ft
tP:
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[678])))
	if base.F64_ge(a5, float64(0)) == 0 {
		goto u9
	}
	if base.F64_lt(a5, float64(4.294967296e+09)) != 0 {
		Hl = a5
		goto ft
	}
u9:
	if base.F64_ge(a5, float64(2.251799813685248e+15)) == 0 {
		goto fu
	}
	if base.F64_lt(a5, float64(2.251804108652544e+15)) == 0 {
		goto fu
	}
	oU = base.I32_trunc_sat_f64_u(base.F64_add(a5, float64(-2.251799813685248e+15)))
va:
	ig = base.I64_extend_i32_u(oU) | -2212217395085312
	goto e0
tQ:
	BV = 9221120237041090560
	goto tR
fu:
	PA = 0
	oS = Fn1738(m, PA, 4)
	a = m.M
	PB = *(*int32)(unsafe.Add(a, _consts[37]))
	fR = oS + PB
	BW = base.I64_trunc_sat_f64_u(base.F64_abs(a5))
	*(*int64)(unsafe.Add(a, uint32(fR)+8)) = BW
	*(*int32)(unsafe.Add(a, uint32(fR))) = base.F64_lt(a5, float64(0))
	if uint64(BW) < 4294967296 {
		goto vb
	}
	oT = 2
vc:
	*(*int32)(unsafe.Add(a, uint32(fR)+4)) = oT
	oU = oS
	goto va
vb:
	oT = 1
	goto vc
fv:
	ih = BX<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(Hm)) | -2251799813685248
	goto e2
e1:
	aip = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[681])))
	Hm = aip
	goto fv
tS:
	a6 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[681])))
	if base.F64_ge(a6, float64(0)) == 0 {
		goto vd
	}
	if base.F64_lt(a6, float64(4.294967296e+09)) != 0 {
		Hm = a6
		goto fv
	}
vd:
	if base.F64_ge(a6, float64(2.251799813685248e+15)) == 0 {
		goto fw
	}
	if base.F64_lt(a6, float64(2.251804108652544e+15)) == 0 {
		goto fw
	}
	oX = base.I32_trunc_sat_f64_u(base.F64_add(a6, float64(-2.251799813685248e+15)))
ve:
	ih = base.I64_extend_i32_u(oX) | -2212217395085312
	goto e2
tT:
	B0 = 9221120237041090560
	goto tU
fw:
	PC = 0
	oV = Fn1738(m, PC, 4)
	a = m.M
	PD = *(*int32)(unsafe.Add(a, _consts[37]))
	fS = oV + PD
	B1 = base.I64_trunc_sat_f64_u(base.F64_abs(a6))
	*(*int64)(unsafe.Add(a, uint32(fS)+8)) = B1
	*(*int32)(unsafe.Add(a, uint32(fS))) = base.F64_lt(a6, float64(0))
	if uint64(B1) < 4294967296 {
		goto vf
	}
	oW = 2
vg:
	*(*int32)(unsafe.Add(a, uint32(fS)+4)) = oW
	oX = oV
	goto ve
vf:
	oW = 1
	goto vg
fx:
	ii = B2<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(Hn)) | -2251799813685248
	goto e4
e3:
	aiq = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[684])))
	Hn = aiq
	goto fx
tV:
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[684])))
	if base.F64_ge(a7, float64(0)) == 0 {
		goto vh
	}
	if base.F64_lt(a7, float64(4.294967296e+09)) != 0 {
		Hn = a7
		goto fx
	}
vh:
	if base.F64_ge(a7, float64(2.251799813685248e+15)) == 0 {
		goto fy
	}
	if base.F64_lt(a7, float64(2.251804108652544e+15)) == 0 {
		goto fy
	}
	o0 = base.I32_trunc_sat_f64_u(base.F64_add(a7, float64(-2.251799813685248e+15)))
vi:
	ii = base.I64_extend_i32_u(o0) | -2212217395085312
	goto e4
tW:
	B5 = 9221120237041090560
	goto tX
fy:
	PE = 0
	oY = Fn1738(m, PE, 4)
	a = m.M
	PF = *(*int32)(unsafe.Add(a, _consts[37]))
	fT = oY + PF
	B6 = base.I64_trunc_sat_f64_u(base.F64_abs(a7))
	*(*int64)(unsafe.Add(a, uint32(fT)+8)) = B6
	*(*int32)(unsafe.Add(a, uint32(fT))) = base.F64_lt(a7, float64(0))
	if uint64(B6) < 4294967296 {
		goto vj
	}
	oZ = 2
vk:
	*(*int32)(unsafe.Add(a, uint32(fT)+4)) = oZ
	o0 = oY
	goto vi
vj:
	oZ = 1
	goto vk
fz:
	ij = B7<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(Ho)) | -2251799813685248
	goto e6
e5:
	air = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[687])))
	Ho = air
	goto fz
tY:
	a8 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[687])))
	if base.F64_ge(a8, float64(0)) == 0 {
		goto vl
	}
	if base.F64_lt(a8, float64(4.294967296e+09)) != 0 {
		Ho = a8
		goto fz
	}
vl:
	if base.F64_ge(a8, float64(2.251799813685248e+15)) == 0 {
		goto fA
	}
	if base.F64_lt(a8, float64(2.251804108652544e+15)) == 0 {
		goto fA
	}
	o3 = base.I32_trunc_sat_f64_u(base.F64_add(a8, float64(-2.251799813685248e+15)))
vm:
	ij = base.I64_extend_i32_u(o3) | -2212217395085312
	goto e6
tZ:
	Ca = 9221120237041090560
	goto t0
fA:
	PG = 0
	o1 = Fn1738(m, PG, 4)
	a = m.M
	PH = *(*int32)(unsafe.Add(a, _consts[37]))
	fU = o1 + PH
	Cb = base.I64_trunc_sat_f64_u(base.F64_abs(a8))
	*(*int64)(unsafe.Add(a, uint32(fU)+8)) = Cb
	*(*int32)(unsafe.Add(a, uint32(fU))) = base.F64_lt(a8, float64(0))
	if uint64(Cb) < 4294967296 {
		goto vn
	}
	o2 = 2
vo:
	*(*int32)(unsafe.Add(a, uint32(fU)+4)) = o2
	o3 = o1
	goto vm
vn:
	o2 = 1
	goto vo
fB:
	ik = Cc<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(Hp)) | -2251799813685248
	goto e8
e7:
	ais = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[690])))
	Hp = ais
	goto fB
t1:
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[690])))
	if base.F64_ge(a9, float64(0)) == 0 {
		goto vp
	}
	if base.F64_lt(a9, float64(4.294967296e+09)) != 0 {
		Hp = a9
		goto fB
	}
vp:
	if base.F64_ge(a9, float64(2.251799813685248e+15)) == 0 {
		goto fC
	}
	if base.F64_lt(a9, float64(2.251804108652544e+15)) == 0 {
		goto fC
	}
	o6 = base.I32_trunc_sat_f64_u(base.F64_add(a9, float64(-2.251799813685248e+15)))
vq:
	ik = base.I64_extend_i32_u(o6) | -2212217395085312
	goto e8
t2:
	Cf = 9221120237041090560
	goto t3
fC:
	PI = 0
	o4 = Fn1738(m, PI, 4)
	a = m.M
	PJ = *(*int32)(unsafe.Add(a, _consts[37]))
	fV = o4 + PJ
	Cg = base.I64_trunc_sat_f64_u(base.F64_abs(a9))
	*(*int64)(unsafe.Add(a, uint32(fV)+8)) = Cg
	*(*int32)(unsafe.Add(a, uint32(fV))) = base.F64_lt(a9, float64(0))
	if uint64(Cg) < 4294967296 {
		goto vr
	}
	o5 = 2
vs:
	*(*int32)(unsafe.Add(a, uint32(fV)+4)) = o5
	o6 = o4
	goto vq
vr:
	o5 = 1
	goto vs
hH:
	if fW == 6 {
		goto vt
	}
	Hq = float64(0)
vu:
	d0 = Hq
	goto hN
hJ:
	P2 = *(*int32)(unsafe.Add(a, uint32(fX)+4))
	bC = *(*int64)(unsafe.Add(a, uint32(o7+P2)))
	if bC == 0 {
		Cy = 0
		*(*int64)(unsafe.Add(a, uint32(k)+40)) = Cy
		*(*int64)(unsafe.Add(a, uint32(k)+32)) = Cy
		goto h
	}
	if !(18444492273895866367 < uint64(bC)) {
		*(*int64)(unsafe.Add(a, uint32(k)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(k)+32)) = bC
		goto h
	}
	if bC&4398046511104 != 0 {
		Fn1739(m, k+32, bC)
		a = m.M
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(k)+40)) = int64(uint64(bC)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(k)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(bC))
	goto h
hL:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = 4665148671816368128
	goto be
hK:
	adI = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(k))) = adI
	adJ = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = adJ
	Fn732(m, k+32, k)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = 195
	aiu = *(*float64)(unsafe.Add(a, uint32(k)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(aiu))
	goto be
hM:
	aiv = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	fY = base.I32_trunc_sat_f64_u(aiv)
	if o9 == fY {
		bR = 1
		goto i
	}
	P3 = 0
	fZ = *(*int32)(unsafe.Add(a, _consts[37]))
	f0 = fZ + fY
	P4 = *(*int32)(unsafe.Add(a, uint32(f0)))
	if P4 != pa {
		goto vv
	}
	if CA == 195 {
		goto vw
	}
	P5 = Fn1848(m, o9, fY, pa)
	a = m.M
	bR = P5
	goto i
vv:
	bR = P3
	goto i
vw:
	adM = *(*int64)(unsafe.Add(a, uint32(f0+4)))
	adN = *(*int64)(unsafe.Add(a, uint32(fZ)+uint32(_consts[512])))
	adO = *(*int64)(unsafe.Add(a, uint32(f0+4)))
	adP = *(*int64)(unsafe.Add(a, uint32(fZ)+uint32(_consts[512])))
	bR = base.B2i32(adM == adN) & base.B2i32(adO == adP)
	goto i
vt:
	Hq = float64(1)
	goto vu
hP:
	Hs = float64(1)
	goto hQ
G:
	adU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[715]))) = adU
	adV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[716]))) = adV
	Fn972(m, b+10592, b+6064)
	a = m.M
	P9 = m.ExcPending
	if P9 != 0 {
		goto a
	}
	goto bf
hR:
	if il == 0 {
		goto G
	}
	adS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[717]))) = adS
	adT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[718]))) = adT
	im = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[717])))
	if im != 1 {
		goto vx
	}
	Hv = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[718])))
	Hw = float64(0)
	cM = base.F64_gt(Hv, Hw) | base.F64_lt(Hv, Hw)
aK:
	if cM != 0 {
		goto bf
	}
	goto G
vx:
	iY = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[718])))
	if im&-129 == 67 {
		P6 = 0
		P7 = *(*int32)(unsafe.Add(a, _consts[37]))
		P8 = *(*int32)(unsafe.Add(a, uint32(P7+base.I32_trunc_sat_f64_u(iY))))
		cM = base.B2i32(P8 != P6)
		goto aK
	}
	if im == 4 {
		cM = base.F64_ne(iY, float64(0))
		goto aK
	}
	cM = base.B2i32(base.I32_trunc_sat_f64_u(iY) != 0)
	goto aK
H:
	dN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = dN
	adZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = adZ
	if dN == 0 {
		goto fD
	}
	aiw = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	pb = base.I32_trunc_sat_f64_u(aiw)
	if dN != 7 {
		goto vy
	}
	if pb == 0 {
		goto fD
	}
vy:
	ad0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ad0
	ad1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ad1
	ad2 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[719]))) = ad2
	ad3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[720]))) = ad3
	Fn252(m, b+10528, l1, b+6032)
	a = m.M
	Qd = m.ExcPending
	if Qd != 0 {
		goto a
	}
	ip = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ip
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = 4679787019872763904
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ip
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = 4680348320558743552
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = ip
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = 4680353268361068544
	if base.I32_wrap_i64(dN) != 72 {
		goto vz
	}
	Qe = *(*int32)(unsafe.Add(a, uint32(o+pb)+12))
	if Qe == 0 {
		goto vA
	}
	ad4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = ad4
	ad5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = ad5
	ad6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[721]))) = ad6
	ad7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[722]))) = ad7
	Fn1867(m, b+10416, b+5872, 68168, 1087968)
	a = m.M
	Qf = m.ExcPending
	if Qf != 0 {
		goto a
	}
	CC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[723]))) = CC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[724]))) = CC
	ad8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = ad8
	ad9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = ad9
	aea = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[725]))) = aea
	aeb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[726]))) = aeb
	CD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[726])))
	CE = CD + -1
	if 3 < uint64(CE) {
		goto fE
	}
	switch base.I32_wrap_i64(CE) {
	default:
	case 1, 2:
		goto fE
	case 3:
		goto vB
	}
	CF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[725])))
	if 18444492273895866367 < uint64(CF) {
		goto vC
	}
	CG = CF
vD:
	iq = CG
fF:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[727]))) = iq
	aec = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[728]))) = aec
	aed = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[729]))) = aed
	CI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[729])))
	CJ = CI + -1
	if 3 < uint64(CJ) {
		goto fG
	}
	switch base.I32_wrap_i64(CJ) {
	default:
	case 1, 2:
		goto fG
	case 3:
		goto vE
	}
	CK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[728])))
	if 18444492273895866367 < uint64(CK) {
		goto vF
	}
	CL = CK
vG:
	ir = CL
fH:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[730]))) = ir
	aee = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[731]))) = aee
	aef = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[732]))) = aef
	CN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[732])))
	CO = CN + -1
	if 3 < uint64(CO) {
		goto fI
	}
	switch base.I32_wrap_i64(CO) {
	default:
	case 1, 2:
		goto fI
	case 3:
		goto vH
	}
	CP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[731])))
	if 18444492273895866367 < uint64(CP) {
		goto vI
	}
	CQ = CP
vJ:
	is = CQ
fJ:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[733]))) = is
	aeg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[734]))) = aeg
	aeh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[735]))) = aeh
	CS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[735])))
	CT = CS + -1
	if 3 < uint64(CT) {
		goto fK
	}
	switch base.I32_wrap_i64(CT) {
	default:
	case 1, 2:
		goto fK
	case 3:
		goto vK
	}
	CU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[734])))
	if 18444492273895866367 < uint64(CU) {
		goto vL
	}
	CV = CU
vM:
	it = CV
fL:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[736]))) = it
	aei = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[737]))) = aei
	aej = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[738]))) = aej
	CX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[738])))
	CY = CX + -1
	if 3 < uint64(CY) {
		goto fM
	}
	switch base.I32_wrap_i64(CY) {
	default:
	case 1, 2:
		goto fM
	case 3:
		goto vN
	}
	CZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[737])))
	if 18444492273895866367 < uint64(CZ) {
		goto vO
	}
	C0 = CZ
vP:
	iu = C0
fN:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[739]))) = iu
	aek = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[740]))) = aek
	ael = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[741]))) = ael
	aem = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aen = *(*int64)(unsafe.Add(a, uint32(l2)))
	aeo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[723])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[742]))) = aeo
	aep = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[724])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[743]))) = aep
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[744]))) = aen
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[745]))) = aem
	Fn1195(m, b+10448, b+5776, b+5760, b+5744, 5, b+8040)
	a = m.M
	Qq = m.ExcPending
	if Qq != 0 {
		goto a
	}
	goto c
hS:
	if in == 0 {
		goto H
	}
	adX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[746]))) = adX
	adY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[747]))) = adY
	io = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[746])))
	if io != 1 {
		goto vQ
	}
	Hz = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[747])))
	HA = float64(0)
	cN = base.F64_gt(Hz, HA) | base.F64_lt(Hz, HA)
aL:
	if cN != 0 {
		goto c
	}
	goto H
vQ:
	iZ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[747])))
	if io&-129 == 67 {
		Qa = 0
		Qb = *(*int32)(unsafe.Add(a, _consts[37]))
		Qc = *(*int32)(unsafe.Add(a, uint32(Qb+base.I32_trunc_sat_f64_u(iZ))))
		cN = base.B2i32(Qc != Qa)
		goto aL
	}
	if io == 4 {
		cN = base.F64_ne(iZ, float64(0))
		goto aL
	}
	cN = base.B2i32(base.I32_trunc_sat_f64_u(iZ) != 0)
	goto aL
fD:
	Fn1758(m, 42, 68032)
	a = m.M
	QX = m.ExcPending
	if QX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
vz:
	aeD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[748]))) = aeD
	aeE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[749]))) = aeE
	Fn1867(m, b+10352, b+6016, 68168, 1256880)
	a = m.M
	QL = m.ExcPending
	if QL != 0 {
		goto a
	}
	Dx = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[750]))) = Dx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[751]))) = Dx
	aeF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[752]))) = aeF
	aeG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[753]))) = aeG
	Dy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[753])))
	Dz = Dy + -1
	if 3 < uint64(Dz) {
		goto fO
	}
	switch base.I32_wrap_i64(Dz) {
	default:
	case 1, 2:
		goto fO
	case 3:
		goto vR
	}
	DA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[752])))
	if 18444492273895866367 < uint64(DA) {
		goto vS
	}
	DB = DA
vT:
	iv = DB
fP:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[754]))) = iv
	aeH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[755]))) = aeH
	aeI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[756]))) = aeI
	DD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[756])))
	DE = DD + -1
	if 3 < uint64(DE) {
		goto fQ
	}
	switch base.I32_wrap_i64(DE) {
	default:
	case 1, 2:
		goto fQ
	case 3:
		goto vU
	}
	DF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[755])))
	if 18444492273895866367 < uint64(DF) {
		goto vV
	}
	DG = DF
vW:
	iw = DG
fR:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[757]))) = iw
	aeJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[758]))) = aeJ
	aeK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[759]))) = aeK
	DI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[759])))
	DJ = DI + -1
	if 3 < uint64(DJ) {
		goto fS
	}
	switch base.I32_wrap_i64(DJ) {
	default:
	case 1, 2:
		goto fS
	case 3:
		goto vX
	}
	DK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[758])))
	if 18444492273895866367 < uint64(DK) {
		goto vY
	}
	DL = DK
vZ:
	ix = DL
fT:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[760]))) = ix
	aeL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[761]))) = aeL
	aeM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[762]))) = aeM
	DN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[762])))
	DO = DN + -1
	if 3 < uint64(DO) {
		goto fU
	}
	switch base.I32_wrap_i64(DO) {
	default:
	case 1, 2:
		goto fU
	case 3:
		goto v0
	}
	DP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[761])))
	if 18444492273895866367 < uint64(DP) {
		goto v1
	}
	DQ = DP
v2:
	iy = DQ
fV:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[763]))) = iy
	aeN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[764]))) = aeN
	aeO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[765]))) = aeO
	DS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[765])))
	DT = DS + -1
	if 3 < uint64(DT) {
		goto fW
	}
	switch base.I32_wrap_i64(DT) {
	default:
	case 1, 2:
		goto fW
	case 3:
		goto v3
	}
	DU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[764])))
	if 18444492273895866367 < uint64(DU) {
		goto v4
	}
	DV = DU
v5:
	iz = DV
fX:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[766]))) = iz
	aeP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[767]))) = aeP
	aeQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[768]))) = aeQ
	aeR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aeS = *(*int64)(unsafe.Add(a, uint32(l2)))
	aeT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[751])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[769]))) = aeT
	aeU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[750])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[770]))) = aeU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[771]))) = aeS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[772]))) = aeR
	Fn1195(m, b+10464, b+5920, b+5904, b+5888, 5, b+7968)
	a = m.M
	QW = m.ExcPending
	if QW != 0 {
		goto a
	}
	goto c
vA:
	pr = int32(*(*uint8)(unsafe.Add(a, _consts[538])))
	ps = 72
	pt = int32(*(*uint16)(unsafe.Add(a, uint32(pr<<1)+uint32(_consts[539]))))
	f6 = pr * 12
	cO = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[540])))
	Qr = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[541])))
	if uint32(Qr) <= uint32(cO) {
		goto v6
	}
	*(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[540]))) = cO + pt
	Qs = *(*int32)(unsafe.Add(a, _consts[542]))
	*(*uint8)(unsafe.Add(a, uint32(Qs+int32(uint32(cO)>>4)))) = uint8(ps)
	u = cO
v7:
	cP = o + u
	*(*int64)(unsafe.Add(a, uint32(cP)+8)) = 5
	*(*int32)(unsafe.Add(a, uint32(cP)+4)) = u + 16
	*(*int32)(unsafe.Add(a, uint32(cP))) = 0
	aeq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[773]))) = aeq
	aer = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[774]))) = aer
	ae = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[774])))
	C2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[773])))
	C3 = C2 + -1
	if 3 < uint64(C3) {
		goto aM
	}
	switch base.I32_wrap_i64(C3) {
	default:
	case 1, 2:
		goto aM
	case 3:
		goto v8
	}
	C4 = base.I64_reinterpret_f64(ae)
	if 18444492273895866367 < uint64(C4) {
		goto v9
	}
	C5 = C4
wa:
	dO = C5
fY:
	Qw = 0
	Qx = *(*int32)(unsafe.Add(a, _consts[37]))
	px = Qx + u
	*(*int32)(unsafe.Add(a, uint32(px))) = 1
	if dO == 0 {
		goto wb
	}
	C7 = dO
wc:
	*(*int64)(unsafe.Add(a, uint32(px+Qw)+16)) = C7
	aes = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[775]))) = aes
	aet = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[776]))) = aet
	af = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[776])))
	C8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[775])))
	C9 = C8 + -1
	if 3 < uint64(C9) {
		goto aN
	}
	switch base.I32_wrap_i64(C9) {
	default:
	case 1, 2:
		goto aN
	case 3:
		goto wd
	}
	Da = base.I64_reinterpret_f64(af)
	if 18444492273895866367 < uint64(Da) {
		goto we
	}
	Db = Da
wf:
	dP = Db
fZ:
	QA = *(*int32)(unsafe.Add(a, _consts[37]))
	pB = QA + u
	*(*int32)(unsafe.Add(a, uint32(pB))) = 2
	if dP == 0 {
		goto wg
	}
	Dd = dP
wh:
	*(*int64)(unsafe.Add(a, uint32(pB+8)+16)) = Dd
	aeu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[777]))) = aeu
	aev = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[778]))) = aev
	ag = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[778])))
	De = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[777])))
	Df = De + -1
	if 3 < uint64(Df) {
		goto aO
	}
	switch base.I32_wrap_i64(Df) {
	default:
	case 1, 2:
		goto aO
	case 3:
		goto wi
	}
	Dg = base.I64_reinterpret_f64(ag)
	if 18444492273895866367 < uint64(Dg) {
		goto wj
	}
	Dh = Dg
wk:
	dQ = Dh
f0:
	QD = *(*int32)(unsafe.Add(a, _consts[37]))
	pF = QD + u
	*(*int32)(unsafe.Add(a, uint32(pF))) = 3
	if dQ == 0 {
		goto wl
	}
	Dj = dQ
wm:
	*(*int64)(unsafe.Add(a, uint32(pF+16)+16)) = Dj
	aew = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[779]))) = aew
	aex = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[780]))) = aex
	ah = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[780])))
	Dk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[779])))
	Dl = Dk + -1
	if 3 < uint64(Dl) {
		goto aP
	}
	switch base.I32_wrap_i64(Dl) {
	default:
	case 1, 2:
		goto aP
	case 3:
		goto wn
	}
	Dm = base.I64_reinterpret_f64(ah)
	if 18444492273895866367 < uint64(Dm) {
		goto wo
	}
	Dn = Dm
wp:
	dR = Dn
f1:
	QG = *(*int32)(unsafe.Add(a, _consts[37]))
	pJ = QG + u
	*(*int32)(unsafe.Add(a, uint32(pJ))) = 4
	if dR == 0 {
		goto wq
	}
	Dp = dR
wr:
	*(*int64)(unsafe.Add(a, uint32(pJ+24)+16)) = Dp
	aey = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[781]))) = aey
	aez = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[782]))) = aez
	ai = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[782])))
	Dq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[781])))
	Dr = Dq + -1
	if 3 < uint64(Dr) {
		goto aQ
	}
	switch base.I32_wrap_i64(Dr) {
	default:
	case 1, 2:
		goto aQ
	case 3:
		goto ws
	}
	Ds = base.I64_reinterpret_f64(ai)
	if 18444492273895866367 < uint64(Ds) {
		goto wt
	}
	Dt = Ds
wu:
	dS = Dt
f2:
	QJ = *(*int32)(unsafe.Add(a, _consts[37]))
	pN = QJ + u
	*(*int32)(unsafe.Add(a, uint32(pN))) = 5
	if dS == 0 {
		goto wv
	}
	Dv = dS
ww:
	*(*int64)(unsafe.Add(a, uint32(pN+32)+16)) = Dv
	*(*int32)(unsafe.Add(a, uint32(cP))) = 5
	Dw = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[783]))) = Dw
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[784]))) = base.F64_convert_i32_u(u)
	aeA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aeB = *(*int64)(unsafe.Add(a, uint32(l2)))
	aeC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[784])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[785]))) = aeC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[786]))) = Dw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[787]))) = aeB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[788]))) = aeA
	Fn804(m, b+10448, b+5648, b+5632)
	a = m.M
	QK = m.ExcPending
	if QK != 0 {
		goto a
	}
	goto c
f3:
	iq = CD<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(HB)) | -2251799813685248
	goto fF
fE:
	aix = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[725])))
	HB = aix
	goto f3
vB:
	ba = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[725])))
	if base.F64_ge(ba, float64(0)) == 0 {
		goto wx
	}
	if base.F64_lt(ba, float64(4.294967296e+09)) != 0 {
		HB = ba
		goto f3
	}
wx:
	if base.F64_ge(ba, float64(2.251799813685248e+15)) == 0 {
		goto f4
	}
	if base.F64_lt(ba, float64(2.251804108652544e+15)) == 0 {
		goto f4
	}
	pe = base.I32_trunc_sat_f64_u(base.F64_add(ba, float64(-2.251799813685248e+15)))
wy:
	iq = base.I64_extend_i32_u(pe) | -2212217395085312
	goto fF
vC:
	CG = 9221120237041090560
	goto vD
f4:
	Qg = 0
	pc = Fn1738(m, Qg, 4)
	a = m.M
	Qh = *(*int32)(unsafe.Add(a, _consts[37]))
	f1 = pc + Qh
	CH = base.I64_trunc_sat_f64_u(base.F64_abs(ba))
	*(*int64)(unsafe.Add(a, uint32(f1)+8)) = CH
	*(*int32)(unsafe.Add(a, uint32(f1))) = base.F64_lt(ba, float64(0))
	if uint64(CH) < 4294967296 {
		goto wz
	}
	pd = 2
wA:
	*(*int32)(unsafe.Add(a, uint32(f1)+4)) = pd
	pe = pc
	goto wy
wz:
	pd = 1
	goto wA
f5:
	ir = CI<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(HC)) | -2251799813685248
	goto fH
fG:
	aiy = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[728])))
	HC = aiy
	goto f5
vE:
	bb = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[728])))
	if base.F64_ge(bb, float64(0)) == 0 {
		goto wB
	}
	if base.F64_lt(bb, float64(4.294967296e+09)) != 0 {
		HC = bb
		goto f5
	}
wB:
	if base.F64_ge(bb, float64(2.251799813685248e+15)) == 0 {
		goto f6
	}
	if base.F64_lt(bb, float64(2.251804108652544e+15)) == 0 {
		goto f6
	}
	ph = base.I32_trunc_sat_f64_u(base.F64_add(bb, float64(-2.251799813685248e+15)))
wC:
	ir = base.I64_extend_i32_u(ph) | -2212217395085312
	goto fH
vF:
	CL = 9221120237041090560
	goto vG
f6:
	Qi = 0
	pf = Fn1738(m, Qi, 4)
	a = m.M
	Qj = *(*int32)(unsafe.Add(a, _consts[37]))
	f2 = pf + Qj
	CM = base.I64_trunc_sat_f64_u(base.F64_abs(bb))
	*(*int64)(unsafe.Add(a, uint32(f2)+8)) = CM
	*(*int32)(unsafe.Add(a, uint32(f2))) = base.F64_lt(bb, float64(0))
	if uint64(CM) < 4294967296 {
		goto wD
	}
	pg = 2
wE:
	*(*int32)(unsafe.Add(a, uint32(f2)+4)) = pg
	ph = pf
	goto wC
wD:
	pg = 1
	goto wE
f7:
	is = CN<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(HD)) | -2251799813685248
	goto fJ
fI:
	aiz = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[731])))
	HD = aiz
	goto f7
vH:
	bc = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[731])))
	if base.F64_ge(bc, float64(0)) == 0 {
		goto wF
	}
	if base.F64_lt(bc, float64(4.294967296e+09)) != 0 {
		HD = bc
		goto f7
	}
wF:
	if base.F64_ge(bc, float64(2.251799813685248e+15)) == 0 {
		goto f8
	}
	if base.F64_lt(bc, float64(2.251804108652544e+15)) == 0 {
		goto f8
	}
	pk = base.I32_trunc_sat_f64_u(base.F64_add(bc, float64(-2.251799813685248e+15)))
wG:
	is = base.I64_extend_i32_u(pk) | -2212217395085312
	goto fJ
vI:
	CQ = 9221120237041090560
	goto vJ
f8:
	Qk = 0
	pi = Fn1738(m, Qk, 4)
	a = m.M
	Ql = *(*int32)(unsafe.Add(a, _consts[37]))
	f3 = pi + Ql
	CR = base.I64_trunc_sat_f64_u(base.F64_abs(bc))
	*(*int64)(unsafe.Add(a, uint32(f3)+8)) = CR
	*(*int32)(unsafe.Add(a, uint32(f3))) = base.F64_lt(bc, float64(0))
	if uint64(CR) < 4294967296 {
		goto wH
	}
	pj = 2
wI:
	*(*int32)(unsafe.Add(a, uint32(f3)+4)) = pj
	pk = pi
	goto wG
wH:
	pj = 1
	goto wI
f9:
	it = CS<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(HE)) | -2251799813685248
	goto fL
fK:
	aiA = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[734])))
	HE = aiA
	goto f9
vK:
	bd = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[734])))
	if base.F64_ge(bd, float64(0)) == 0 {
		goto wJ
	}
	if base.F64_lt(bd, float64(4.294967296e+09)) != 0 {
		HE = bd
		goto f9
	}
wJ:
	if base.F64_ge(bd, float64(2.251799813685248e+15)) == 0 {
		goto ga
	}
	if base.F64_lt(bd, float64(2.251804108652544e+15)) == 0 {
		goto ga
	}
	pn = base.I32_trunc_sat_f64_u(base.F64_add(bd, float64(-2.251799813685248e+15)))
wK:
	it = base.I64_extend_i32_u(pn) | -2212217395085312
	goto fL
vL:
	CV = 9221120237041090560
	goto vM
ga:
	Qm = 0
	pl = Fn1738(m, Qm, 4)
	a = m.M
	Qn = *(*int32)(unsafe.Add(a, _consts[37]))
	f4 = pl + Qn
	CW = base.I64_trunc_sat_f64_u(base.F64_abs(bd))
	*(*int64)(unsafe.Add(a, uint32(f4)+8)) = CW
	*(*int32)(unsafe.Add(a, uint32(f4))) = base.F64_lt(bd, float64(0))
	if uint64(CW) < 4294967296 {
		goto wL
	}
	pm = 2
wM:
	*(*int32)(unsafe.Add(a, uint32(f4)+4)) = pm
	pn = pl
	goto wK
wL:
	pm = 1
	goto wM
gb:
	iu = CX<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(HF)) | -2251799813685248
	goto fN
fM:
	aiB = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[737])))
	HF = aiB
	goto gb
vN:
	be = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[737])))
	if base.F64_ge(be, float64(0)) == 0 {
		goto wN
	}
	if base.F64_lt(be, float64(4.294967296e+09)) != 0 {
		HF = be
		goto gb
	}
wN:
	if base.F64_ge(be, float64(2.251799813685248e+15)) == 0 {
		goto gc
	}
	if base.F64_lt(be, float64(2.251804108652544e+15)) == 0 {
		goto gc
	}
	pq = base.I32_trunc_sat_f64_u(base.F64_add(be, float64(-2.251799813685248e+15)))
wO:
	iu = base.I64_extend_i32_u(pq) | -2212217395085312
	goto fN
vO:
	C0 = 9221120237041090560
	goto vP
gc:
	Qo = 0
	po = Fn1738(m, Qo, 4)
	a = m.M
	Qp = *(*int32)(unsafe.Add(a, _consts[37]))
	f5 = po + Qp
	C1 = base.I64_trunc_sat_f64_u(base.F64_abs(be))
	*(*int64)(unsafe.Add(a, uint32(f5)+8)) = C1
	*(*int32)(unsafe.Add(a, uint32(f5))) = base.F64_lt(be, float64(0))
	if uint64(C1) < 4294967296 {
		goto wP
	}
	pp = 2
wQ:
	*(*int32)(unsafe.Add(a, uint32(f5)+4)) = pp
	pq = po
	goto wO
wP:
	pp = 1
	goto wQ
v6:
	Qt = Fn1760(m, pt, ps)
	a = m.M
	u = Qt
	goto v7
aM:
	dO = C2<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(ae)) | -2251799813685248
	goto fY
v8:
	if base.F64_ge(ae, float64(0)) == 0 {
		goto wR
	}
	if base.F64_lt(ae, float64(4.294967296e+09)) != 0 {
		goto aM
	}
wR:
	if base.F64_ge(ae, float64(2.251799813685248e+15)) == 0 {
		goto gd
	}
	if base.F64_lt(ae, float64(2.251804108652544e+15)) == 0 {
		goto gd
	}
	pw = base.I32_trunc_sat_f64_u(base.F64_add(ae, float64(-2.251799813685248e+15)))
wS:
	dO = base.I64_extend_i32_u(pw) | -2212217395085312
	goto fY
v9:
	C5 = 9221120237041090560
	goto wa
gd:
	Qu = 0
	pu = Fn1738(m, Qu, 4)
	a = m.M
	Qv = *(*int32)(unsafe.Add(a, _consts[37]))
	f7 = pu + Qv
	C6 = base.I64_trunc_sat_f64_u(base.F64_abs(ae))
	*(*int64)(unsafe.Add(a, uint32(f7)+8)) = C6
	*(*int32)(unsafe.Add(a, uint32(f7))) = base.F64_lt(ae, float64(0))
	if uint64(C6) < 4294967296 {
		goto wT
	}
	pv = 2
wU:
	*(*int32)(unsafe.Add(a, uint32(f7)+4)) = pv
	pw = pu
	goto wS
wT:
	pv = 1
	goto wU
wb:
	C7 = -2243003720663040
	goto wc
aN:
	dP = C8<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(af)) | -2251799813685248
	goto fZ
wd:
	if base.F64_ge(af, float64(0)) == 0 {
		goto wV
	}
	if base.F64_lt(af, float64(4.294967296e+09)) != 0 {
		goto aN
	}
wV:
	if base.F64_ge(af, float64(2.251799813685248e+15)) == 0 {
		goto ge
	}
	if base.F64_lt(af, float64(2.251804108652544e+15)) == 0 {
		goto ge
	}
	pA = base.I32_trunc_sat_f64_u(base.F64_add(af, float64(-2.251799813685248e+15)))
wW:
	dP = base.I64_extend_i32_u(pA) | -2212217395085312
	goto fZ
we:
	Db = 9221120237041090560
	goto wf
ge:
	Qy = 0
	py = Fn1738(m, Qy, 4)
	a = m.M
	Qz = *(*int32)(unsafe.Add(a, _consts[37]))
	f8 = py + Qz
	Dc = base.I64_trunc_sat_f64_u(base.F64_abs(af))
	*(*int64)(unsafe.Add(a, uint32(f8)+8)) = Dc
	*(*int32)(unsafe.Add(a, uint32(f8))) = base.F64_lt(af, float64(0))
	if uint64(Dc) < 4294967296 {
		goto wX
	}
	pz = 2
wY:
	*(*int32)(unsafe.Add(a, uint32(f8)+4)) = pz
	pA = py
	goto wW
wX:
	pz = 1
	goto wY
wg:
	Dd = -2243003720663040
	goto wh
aO:
	dQ = De<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(ag)) | -2251799813685248
	goto f0
wi:
	if base.F64_ge(ag, float64(0)) == 0 {
		goto wZ
	}
	if base.F64_lt(ag, float64(4.294967296e+09)) != 0 {
		goto aO
	}
wZ:
	if base.F64_ge(ag, float64(2.251799813685248e+15)) == 0 {
		goto gf
	}
	if base.F64_lt(ag, float64(2.251804108652544e+15)) == 0 {
		goto gf
	}
	pE = base.I32_trunc_sat_f64_u(base.F64_add(ag, float64(-2.251799813685248e+15)))
w0:
	dQ = base.I64_extend_i32_u(pE) | -2212217395085312
	goto f0
wj:
	Dh = 9221120237041090560
	goto wk
gf:
	QB = 0
	pC = Fn1738(m, QB, 4)
	a = m.M
	QC = *(*int32)(unsafe.Add(a, _consts[37]))
	f9 = pC + QC
	Di = base.I64_trunc_sat_f64_u(base.F64_abs(ag))
	*(*int64)(unsafe.Add(a, uint32(f9)+8)) = Di
	*(*int32)(unsafe.Add(a, uint32(f9))) = base.F64_lt(ag, float64(0))
	if uint64(Di) < 4294967296 {
		goto w1
	}
	pD = 2
w2:
	*(*int32)(unsafe.Add(a, uint32(f9)+4)) = pD
	pE = pC
	goto w0
w1:
	pD = 1
	goto w2
wl:
	Dj = -2243003720663040
	goto wm
aP:
	dR = Dk<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(ah)) | -2251799813685248
	goto f1
wn:
	if base.F64_ge(ah, float64(0)) == 0 {
		goto w3
	}
	if base.F64_lt(ah, float64(4.294967296e+09)) != 0 {
		goto aP
	}
w3:
	if base.F64_ge(ah, float64(2.251799813685248e+15)) == 0 {
		goto gg
	}
	if base.F64_lt(ah, float64(2.251804108652544e+15)) == 0 {
		goto gg
	}
	pI = base.I32_trunc_sat_f64_u(base.F64_add(ah, float64(-2.251799813685248e+15)))
w4:
	dR = base.I64_extend_i32_u(pI) | -2212217395085312
	goto f1
wo:
	Dn = 9221120237041090560
	goto wp
gg:
	QE = 0
	pG = Fn1738(m, QE, 4)
	a = m.M
	QF = *(*int32)(unsafe.Add(a, _consts[37]))
	ga = pG + QF
	Do = base.I64_trunc_sat_f64_u(base.F64_abs(ah))
	*(*int64)(unsafe.Add(a, uint32(ga)+8)) = Do
	*(*int32)(unsafe.Add(a, uint32(ga))) = base.F64_lt(ah, float64(0))
	if uint64(Do) < 4294967296 {
		goto w5
	}
	pH = 2
w6:
	*(*int32)(unsafe.Add(a, uint32(ga)+4)) = pH
	pI = pG
	goto w4
w5:
	pH = 1
	goto w6
wq:
	Dp = -2243003720663040
	goto wr
aQ:
	dS = Dq<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(ai)) | -2251799813685248
	goto f2
ws:
	if base.F64_ge(ai, float64(0)) == 0 {
		goto w7
	}
	if base.F64_lt(ai, float64(4.294967296e+09)) != 0 {
		goto aQ
	}
w7:
	if base.F64_ge(ai, float64(2.251799813685248e+15)) == 0 {
		goto gh
	}
	if base.F64_lt(ai, float64(2.251804108652544e+15)) == 0 {
		goto gh
	}
	pM = base.I32_trunc_sat_f64_u(base.F64_add(ai, float64(-2.251799813685248e+15)))
w8:
	dS = base.I64_extend_i32_u(pM) | -2212217395085312
	goto f2
wt:
	Dt = 9221120237041090560
	goto wu
gh:
	QH = 0
	pK = Fn1738(m, QH, 4)
	a = m.M
	QI = *(*int32)(unsafe.Add(a, _consts[37]))
	gb = pK + QI
	Du = base.I64_trunc_sat_f64_u(base.F64_abs(ai))
	*(*int64)(unsafe.Add(a, uint32(gb)+8)) = Du
	*(*int32)(unsafe.Add(a, uint32(gb))) = base.F64_lt(ai, float64(0))
	if uint64(Du) < 4294967296 {
		goto w9
	}
	pL = 2
xa:
	*(*int32)(unsafe.Add(a, uint32(gb)+4)) = pL
	pM = pK
	goto w8
w9:
	pL = 1
	goto xa
wv:
	Dv = -2243003720663040
	goto ww
gi:
	iv = Dy<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(HG)) | -2251799813685248
	goto fP
fO:
	aiC = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[752])))
	HG = aiC
	goto gi
vR:
	bf = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[752])))
	if base.F64_ge(bf, float64(0)) == 0 {
		goto xb
	}
	if base.F64_lt(bf, float64(4.294967296e+09)) != 0 {
		HG = bf
		goto gi
	}
xb:
	if base.F64_ge(bf, float64(2.251799813685248e+15)) == 0 {
		goto gj
	}
	if base.F64_lt(bf, float64(2.251804108652544e+15)) == 0 {
		goto gj
	}
	pQ = base.I32_trunc_sat_f64_u(base.F64_add(bf, float64(-2.251799813685248e+15)))
xc:
	iv = base.I64_extend_i32_u(pQ) | -2212217395085312
	goto fP
vS:
	DB = 9221120237041090560
	goto vT
gj:
	QM = 0
	pO = Fn1738(m, QM, 4)
	a = m.M
	QN = *(*int32)(unsafe.Add(a, _consts[37]))
	gc = pO + QN
	DC = base.I64_trunc_sat_f64_u(base.F64_abs(bf))
	*(*int64)(unsafe.Add(a, uint32(gc)+8)) = DC
	*(*int32)(unsafe.Add(a, uint32(gc))) = base.F64_lt(bf, float64(0))
	if uint64(DC) < 4294967296 {
		goto xd
	}
	pP = 2
xe:
	*(*int32)(unsafe.Add(a, uint32(gc)+4)) = pP
	pQ = pO
	goto xc
xd:
	pP = 1
	goto xe
gk:
	iw = DD<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(HH)) | -2251799813685248
	goto fR
fQ:
	aiD = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[755])))
	HH = aiD
	goto gk
vU:
	bg = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[755])))
	if base.F64_ge(bg, float64(0)) == 0 {
		goto xf
	}
	if base.F64_lt(bg, float64(4.294967296e+09)) != 0 {
		HH = bg
		goto gk
	}
xf:
	if base.F64_ge(bg, float64(2.251799813685248e+15)) == 0 {
		goto gl
	}
	if base.F64_lt(bg, float64(2.251804108652544e+15)) == 0 {
		goto gl
	}
	pT = base.I32_trunc_sat_f64_u(base.F64_add(bg, float64(-2.251799813685248e+15)))
xg:
	iw = base.I64_extend_i32_u(pT) | -2212217395085312
	goto fR
vV:
	DG = 9221120237041090560
	goto vW
gl:
	QO = 0
	pR = Fn1738(m, QO, 4)
	a = m.M
	QP = *(*int32)(unsafe.Add(a, _consts[37]))
	gd = pR + QP
	DH = base.I64_trunc_sat_f64_u(base.F64_abs(bg))
	*(*int64)(unsafe.Add(a, uint32(gd)+8)) = DH
	*(*int32)(unsafe.Add(a, uint32(gd))) = base.F64_lt(bg, float64(0))
	if uint64(DH) < 4294967296 {
		goto xh
	}
	pS = 2
xi:
	*(*int32)(unsafe.Add(a, uint32(gd)+4)) = pS
	pT = pR
	goto xg
xh:
	pS = 1
	goto xi
gm:
	ix = DI<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(HI)) | -2251799813685248
	goto fT
fS:
	aiE = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[758])))
	HI = aiE
	goto gm
vX:
	bh = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[758])))
	if base.F64_ge(bh, float64(0)) == 0 {
		goto xj
	}
	if base.F64_lt(bh, float64(4.294967296e+09)) != 0 {
		HI = bh
		goto gm
	}
xj:
	if base.F64_ge(bh, float64(2.251799813685248e+15)) == 0 {
		goto gn
	}
	if base.F64_lt(bh, float64(2.251804108652544e+15)) == 0 {
		goto gn
	}
	pW = base.I32_trunc_sat_f64_u(base.F64_add(bh, float64(-2.251799813685248e+15)))
xk:
	ix = base.I64_extend_i32_u(pW) | -2212217395085312
	goto fT
vY:
	DL = 9221120237041090560
	goto vZ
gn:
	QQ = 0
	pU = Fn1738(m, QQ, 4)
	a = m.M
	QR = *(*int32)(unsafe.Add(a, _consts[37]))
	ge = pU + QR
	DM = base.I64_trunc_sat_f64_u(base.F64_abs(bh))
	*(*int64)(unsafe.Add(a, uint32(ge)+8)) = DM
	*(*int32)(unsafe.Add(a, uint32(ge))) = base.F64_lt(bh, float64(0))
	if uint64(DM) < 4294967296 {
		goto xl
	}
	pV = 2
xm:
	*(*int32)(unsafe.Add(a, uint32(ge)+4)) = pV
	pW = pU
	goto xk
xl:
	pV = 1
	goto xm
gp:
	iy = DN<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(HJ)) | -2251799813685248
	goto fV
fU:
	aiF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[761])))
	HJ = aiF
	goto gp
v0:
	bi = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[761])))
	if base.F64_ge(bi, float64(0)) == 0 {
		goto xn
	}
	if base.F64_lt(bi, float64(4.294967296e+09)) != 0 {
		HJ = bi
		goto gp
	}
xn:
	if base.F64_ge(bi, float64(2.251799813685248e+15)) == 0 {
		goto gq
	}
	if base.F64_lt(bi, float64(2.251804108652544e+15)) == 0 {
		goto gq
	}
	pZ = base.I32_trunc_sat_f64_u(base.F64_add(bi, float64(-2.251799813685248e+15)))
xo:
	iy = base.I64_extend_i32_u(pZ) | -2212217395085312
	goto fV
v1:
	DQ = 9221120237041090560
	goto v2
gq:
	QS = 0
	pX = Fn1738(m, QS, 4)
	a = m.M
	QT = *(*int32)(unsafe.Add(a, _consts[37]))
	gf = pX + QT
	DR = base.I64_trunc_sat_f64_u(base.F64_abs(bi))
	*(*int64)(unsafe.Add(a, uint32(gf)+8)) = DR
	*(*int32)(unsafe.Add(a, uint32(gf))) = base.F64_lt(bi, float64(0))
	if uint64(DR) < 4294967296 {
		goto xp
	}
	pY = 2
xq:
	*(*int32)(unsafe.Add(a, uint32(gf)+4)) = pY
	pZ = pX
	goto xo
xp:
	pY = 1
	goto xq
gr:
	iz = DS<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(HK)) | -2251799813685248
	goto fX
fW:
	aiG = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[764])))
	HK = aiG
	goto gr
v3:
	bj = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[764])))
	if base.F64_ge(bj, float64(0)) == 0 {
		goto xr
	}
	if base.F64_lt(bj, float64(4.294967296e+09)) != 0 {
		HK = bj
		goto gr
	}
xr:
	if base.F64_ge(bj, float64(2.251799813685248e+15)) == 0 {
		goto gs
	}
	if base.F64_lt(bj, float64(2.251804108652544e+15)) == 0 {
		goto gs
	}
	p2 = base.I32_trunc_sat_f64_u(base.F64_add(bj, float64(-2.251799813685248e+15)))
xs:
	iz = base.I64_extend_i32_u(p2) | -2212217395085312
	goto fX
v4:
	DV = 9221120237041090560
	goto v5
gs:
	QU = 0
	p0 = Fn1738(m, QU, 4)
	a = m.M
	QV = *(*int32)(unsafe.Add(a, _consts[37]))
	gg = p0 + QV
	DW = base.I64_trunc_sat_f64_u(base.F64_abs(bj))
	*(*int64)(unsafe.Add(a, uint32(gg)+8)) = DW
	*(*int32)(unsafe.Add(a, uint32(gg))) = base.F64_lt(bj, float64(0))
	if uint64(DW) < 4294967296 {
		goto xt
	}
	p1 = 2
xu:
	*(*int32)(unsafe.Add(a, uint32(gg)+4)) = p1
	p2 = p0
	goto xs
xt:
	p1 = 1
	goto xu
hG:
	D7 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[789]))) = D7
	D8 = 4680372509814554624
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[790]))) = D8
	ae9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = ae9
	afa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = afa
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = D8
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = D7
	afb = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = afb
	afc = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = afc
	Fn218(m, b+12688, l1, b+1600, b+1584, b+1568)
	a = m.M
	Q3 = m.ExcPending
	if Q3 != 0 {
		goto a
	}
	goto c
hF:
	D5 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[791]))) = D5
	D6 = 4680371410302926848
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[792]))) = D6
	ae5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = ae5
	ae6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = ae6
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = D6
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = D5
	ae7 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = ae7
	ae8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = ae8
	Fn218(m, b+12688, l1, b+1680, b+1664, b+1648)
	a = m.M
	Q2 = m.ExcPending
	if Q2 != 0 {
		goto a
	}
	goto c
hz:
	afd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = afd
	afe = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = afe
	Fn1167(m, b+10624, b+880)
	a = m.M
	Q7 = m.ExcPending
	if Q7 != 0 {
		goto a
	}
	goto hA
a9:
	Ea = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[793]))) = Ea
	Eb = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[794]))) = Eb
	afk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = afk
	afl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = afl
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = Eb
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = Ea
	Fn1160(m, b+7808, b+832, b+816)
	a = m.M
	Ra = m.ExcPending
	if Ra != 0 {
		goto a
	}
	afm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[795])))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = afm
	afn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[796])))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = afn
	p3 = b + 800
	p4 = 82112
	p5 = 1
	Ec = *(*int64)(unsafe.Add(a, uint32(p3)+8))
	if Ec&-129 == 67 {
		goto xv
	}
	cQ = 0
aR:
	if cQ != 0 {
		goto xw
	}
	Ed = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[797]))) = Ed
	Ee = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[798]))) = Ee
	afo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = afo
	afp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = afp
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = Ee
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = Ed
	Fn1160(m, b+7776, b+784, b+768)
	a = m.M
	Re = m.ExcPending
	if Re != 0 {
		goto a
	}
	afq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[799])))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = afq
	afr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[800])))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = afr
	qc = b + 752
	qd = 82120
	qe = 1
	Ef = *(*int64)(unsafe.Add(a, uint32(qc)+8))
	if Ef&-129 == 67 {
		goto xx
	}
	cR = 0
aS:
	if cR == 0 {
		goto E
	}
xw:
	Eg = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[801]))) = Eg
	Eh = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[802]))) = Eh
	afs = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = afs
	aft = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aft
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = Eh
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = Eg
	Fn1160(m, b+7744, b+736, b+720)
	a = m.M
	Ri = m.ExcPending
	if Ri != 0 {
		goto a
	}
	afu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[803])))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = afu
	afv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[804])))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = afv
	ql = b + 704
	qm = 82128
	qn = 1
	Ei = *(*int64)(unsafe.Add(a, uint32(ql)+8))
	if Ei&-129 == 67 {
		goto xy
	}
	cS = 0
aT:
	if cS != 0 {
		goto c
	}
	Ej = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[805]))) = Ej
	Ek = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[806]))) = Ek
	afw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = afw
	afx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = afx
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = Ek
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = Ej
	Fn1160(m, b+7712, b+688, b+672)
	a = m.M
	Rm = m.ExcPending
	if Rm != 0 {
		goto a
	}
	afy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[807])))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = afy
	afz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[808])))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = afz
	qu = b + 656
	qv = 82136
	qw = 1
	El = *(*int64)(unsafe.Add(a, uint32(qu)+8))
	if El&-129 == 67 {
		goto xz
	}
	cT = 0
aU:
	if cT != 0 {
		goto c
	}
	goto E
hB:
	afg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = afg
	afh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = afh
	afi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = afi
	afj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = afj
	Q8 = Fn1862(m, b+864, b+848)
	a = m.M
	Q9 = m.ExcPending
	if Q9 != 0 {
		goto a
	}
	if Q8 != -1 {
		goto E
	}
	goto a9
xv:
	aiJ = *(*float64)(unsafe.Add(a, uint32(p3)))
	gh = base.I32_trunc_sat_f64_u(aiJ)
	if p4 == gh {
		cQ = 1
		goto aR
	}
	Rb = 0
	p6 = *(*int32)(unsafe.Add(a, _consts[37]))
	p7 = p6 + gh
	Rc = *(*int32)(unsafe.Add(a, uint32(p7)))
	if Rc != p5 {
		gl = Rb
		goto aV
	}
	if Ec == 195 {
		goto xA
	}
	Rd = Fn1848(m, p4, gh, p5)
	a = m.M
	cQ = Rd
	goto aR
aV:
	cQ = gl
	goto aR
xA:
	gi = p7 + 4
	gj = p6 + 82116
	gk = 0
xB:
	p8 = int32(*(*uint8)(unsafe.Add(a, uint32(gi))))
	p9 = int32(*(*uint8)(unsafe.Add(a, uint32(gj))))
	qa = base.B2i32(p8 == p9)
	if p8 != p9 {
		gl = qa
		goto aV
	}
	qb = 1
	if gk != 0 {
		gi = gi + qb
		gj = gj + qb
		gk = gk + -1
		goto xB
	}
	gl = qa
	goto aV
xx:
	aiK = *(*float64)(unsafe.Add(a, uint32(qc)))
	gm = base.I32_trunc_sat_f64_u(aiK)
	if qd == gm {
		cR = 1
		goto aS
	}
	Rf = 0
	qf = *(*int32)(unsafe.Add(a, _consts[37]))
	qg = qf + gm
	Rg = *(*int32)(unsafe.Add(a, uint32(qg)))
	if Rg != qe {
		gr = Rf
		goto aW
	}
	if Ef == 195 {
		goto xC
	}
	Rh = Fn1848(m, qd, gm, qe)
	a = m.M
	cR = Rh
	goto aS
aW:
	cR = gr
	goto aS
xC:
	gn = qg + 4
	gp = qf + 82124
	gq = 0
xD:
	qh = int32(*(*uint8)(unsafe.Add(a, uint32(gn))))
	qi = int32(*(*uint8)(unsafe.Add(a, uint32(gp))))
	qj = base.B2i32(qh == qi)
	if qh != qi {
		gr = qj
		goto aW
	}
	qk = 1
	if gq != 0 {
		gn = gn + qk
		gp = gp + qk
		gq = gq + -1
		goto xD
	}
	gr = qj
	goto aW
xy:
	aiL = *(*float64)(unsafe.Add(a, uint32(ql)))
	gs = base.I32_trunc_sat_f64_u(aiL)
	if qm == gs {
		cS = 1
		goto aT
	}
	Rj = 0
	qo = *(*int32)(unsafe.Add(a, _consts[37]))
	qp = qo + gs
	Rk = *(*int32)(unsafe.Add(a, uint32(qp)))
	if Rk != qn {
		gw = Rj
		goto aX
	}
	if Ei == 195 {
		goto xE
	}
	Rl = Fn1848(m, qm, gs, qn)
	a = m.M
	cS = Rl
	goto aT
aX:
	cS = gw
	goto aT
xE:
	gt = qp + 4
	gu = qo + 82132
	gv = 0
xF:
	qq = int32(*(*uint8)(unsafe.Add(a, uint32(gt))))
	qr = int32(*(*uint8)(unsafe.Add(a, uint32(gu))))
	qs = base.B2i32(qq == qr)
	if qq != qr {
		gw = qs
		goto aX
	}
	qt = 1
	if gv != 0 {
		gt = gt + qt
		gu = gu + qt
		gv = gv + -1
		goto xF
	}
	gw = qs
	goto aX
xz:
	aiM = *(*float64)(unsafe.Add(a, uint32(qu)))
	gx = base.I32_trunc_sat_f64_u(aiM)
	if qv == gx {
		cT = 1
		goto aU
	}
	Rn = 0
	qx = *(*int32)(unsafe.Add(a, _consts[37]))
	qy = qx + gx
	Ro = *(*int32)(unsafe.Add(a, uint32(qy)))
	if Ro != qw {
		gB = Rn
		goto aY
	}
	if El == 195 {
		goto xG
	}
	Rp = Fn1848(m, qv, gx, qw)
	a = m.M
	cT = Rp
	goto aU
aY:
	cT = gB
	goto aU
xG:
	gy = qy + 4
	gz = qx + 82140
	gA = 0
xH:
	qz = int32(*(*uint8)(unsafe.Add(a, uint32(gy))))
	qA = int32(*(*uint8)(unsafe.Add(a, uint32(gz))))
	qB = base.B2i32(qz == qA)
	if qz != qA {
		gB = qB
		goto aY
	}
	qC = 1
	if gA != 0 {
		gy = gy + qC
		gz = gz + qC
		gA = gA + -1
		goto xH
	}
	gB = qB
	goto aY
F:
	afF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = afF
	afG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = afG
	goto ba
hC:
	if En == 0 {
		goto F
	}
	afD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = afD
	afE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = afE
	gD = b + 608
	iA = *(*int64)(unsafe.Add(a, uint32(gD)+8))
	if iA != 1 {
		goto xI
	}
	HN = *(*float64)(unsafe.Add(a, uint32(gD)))
	HO = float64(0)
	cU = base.F64_gt(HN, HO) | base.F64_lt(HN, HO)
aZ:
	if cU != 0 {
		goto ba
	}
	goto F
xI:
	i0 = *(*float64)(unsafe.Add(a, uint32(gD)))
	if iA&-129 == 67 {
		Rr = 0
		Rs = *(*int32)(unsafe.Add(a, _consts[37]))
		Rt = *(*int32)(unsafe.Add(a, uint32(Rs+base.I32_trunc_sat_f64_u(i0))))
		cU = base.B2i32(Rt != Rr)
		goto aZ
	}
	if iA == 4 {
		cU = base.F64_ne(i0, float64(0))
		goto aZ
	}
	cU = base.B2i32(base.I32_trunc_sat_f64_u(i0) != 0)
	goto aZ
bb:
	qE = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	switch qE {
	case 0:
		goto xJ
	case 1:
		goto xK
	case 2:
		goto xL
	case 3, 4, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66:
		goto xM
	case 5:
		goto xN
	case 6:
		goto xO
	case 33:
		goto xP
	case 67:
		goto gt
	default:
	}
	if qE == 195 {
		goto gt
	}
xM:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = 4665148671816368128
f:
	afS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = afS
	afT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = afT
	qH = b + 544
	qI = 7648
	qJ = 8
	Es = *(*int64)(unsafe.Add(a, uint32(qH)+8))
	if Es&-129 == 67 {
		goto xQ
	}
	bS = 0
x:
	if bS != 0 {
		goto c
	}
	afY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = afY
	afZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = afZ
	qK = b + 528
	qL = 67632
	qM = 6
	Et = *(*int64)(unsafe.Add(a, uint32(qK)+8))
	if Et&-129 == 67 {
		goto xR
	}
	bT = 0
y:
	if bT != 0 {
		goto c
	}
	af0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = af0
	af1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = af1
	qN = b + 512
	qO = 67616
	qP = 7
	Eu = *(*int64)(unsafe.Add(a, uint32(qN)+8))
	if Eu&-129 == 67 {
		goto xS
	}
	bU = 0
z:
	if bU == 0 {
		goto gu
	}
	af2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = af2
	af3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = af3
	Fn1178(m, b+10544, b+496)
	a = m.M
	RU = m.ExcPending
	if RU != 0 {
		goto a
	}
	dT = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[809]))) = dT
	Ev = 4617315517961601024
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[810]))) = Ev
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[811]))) = dT
	Ew = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[812]))) = Ew
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = Ew
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = Ev
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dT
	af4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = af4
	af5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = af5
	Fn1176(m, b+10368, b+480, b+464, b+448)
	a = m.M
	RV = m.ExcPending
	if RV != 0 {
		goto a
	}
	af6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = af6
	af7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = af7
	qQ = b + 432
	qR = 82144
	qS = 5
	Ex = *(*int64)(unsafe.Add(a, uint32(qQ)+8))
	if Ex&-129 == 67 {
		goto xT
	}
	bV = 0
A:
	if bV != 0 {
		goto gu
	}
	af8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = af8
	af9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = af9
	qT = b + 416
	qU = 82160
	qV = 5
	Ey = *(*int64)(unsafe.Add(a, uint32(qT)+8))
	if Ey&-129 == 67 {
		goto xU
	}
	bW = 0
B:
	if bW == 0 {
		goto c
	}
gu:
	dU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = dU
	aga = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aga
	if dU == 0 {
		goto bc
	}
	aiV = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	qW = base.I32_trunc_sat_f64_u(aiV)
	if dU != 7 {
		goto xV
	}
	if qW == 0 {
		goto bc
	}
xV:
	agb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = agb
	agc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = agc
	agd = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = agd
	age = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = age
	Fn252(m, b+10528, l1, b+400)
	a = m.M
	Sa = m.ExcPending
	if Sa != 0 {
		goto a
	}
	iC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = iC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = 4679787019872763904
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = iC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = 4680348320558743552
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = iC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = 4680353268361068544
	if base.I32_wrap_i64(dU) != 72 {
		goto xW
	}
	Sb = *(*int32)(unsafe.Add(a, uint32(gC+qW)+12))
	if Sb == 0 {
		goto xX
	}
	agf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = agf
	agg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = agg
	agh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = agh
	agi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = agi
	Fn1867(m, b+10416, b+240, 68168, 1088184)
	a = m.M
	Sc = m.ExcPending
	if Sc != 0 {
		goto a
	}
	Ez = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[813]))) = Ez
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[814]))) = Ez
	agj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = agj
	agk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = agk
	agl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = agl
	agm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = agm
	cW = b + 224
	EA = *(*int64)(unsafe.Add(a, uint32(cW)+8))
	EB = EA + -1
	if 3 < uint64(EB) {
		goto gv
	}
	switch base.I32_wrap_i64(EB) {
	default:
	case 1, 2:
		goto gv
	case 3:
		goto xY
	}
	EC = *(*int64)(unsafe.Add(a, uint32(cW)))
	if 18444492273895866367 < uint64(EC) {
		goto xZ
	}
	ED = EC
x0:
	iD = ED
gw:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[815]))) = iD
	agn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = agn
	ago = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ago
	cX = b + 208
	EF = *(*int64)(unsafe.Add(a, uint32(cX)+8))
	EG = EF + -1
	if 3 < uint64(EG) {
		goto gx
	}
	switch base.I32_wrap_i64(EG) {
	default:
	case 1, 2:
		goto gx
	case 3:
		goto x1
	}
	EH = *(*int64)(unsafe.Add(a, uint32(cX)))
	if 18444492273895866367 < uint64(EH) {
		goto x2
	}
	EI = EH
x3:
	iE = EI
gy:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[816]))) = iE
	agp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = agp
	agq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = agq
	cY = b + 192
	EK = *(*int64)(unsafe.Add(a, uint32(cY)+8))
	EL = EK + -1
	if 3 < uint64(EL) {
		goto gz
	}
	switch base.I32_wrap_i64(EL) {
	default:
	case 1, 2:
		goto gz
	case 3:
		goto x4
	}
	EM = *(*int64)(unsafe.Add(a, uint32(cY)))
	if 18444492273895866367 < uint64(EM) {
		goto x5
	}
	EN = EM
x6:
	iF = EN
gA:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[817]))) = iF
	agr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = agr
	ags = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ags
	cZ = b + 176
	EP = *(*int64)(unsafe.Add(a, uint32(cZ)+8))
	EQ = EP + -1
	if 3 < uint64(EQ) {
		goto gB
	}
	switch base.I32_wrap_i64(EQ) {
	default:
	case 1, 2:
		goto gB
	case 3:
		goto x7
	}
	ER = *(*int64)(unsafe.Add(a, uint32(cZ)))
	if 18444492273895866367 < uint64(ER) {
		goto x8
	}
	ES = ER
x9:
	iG = ES
gC:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[818]))) = iG
	agt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = agt
	agu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = agu
	c0 = b + 160
	EU = *(*int64)(unsafe.Add(a, uint32(c0)+8))
	EV = EU + -1
	if 3 < uint64(EV) {
		goto gD
	}
	switch base.I32_wrap_i64(EV) {
	default:
	case 1, 2:
		goto gD
	case 3:
		goto ya
	}
	EW = *(*int64)(unsafe.Add(a, uint32(c0)))
	if 18444492273895866367 < uint64(EW) {
		goto yb
	}
	EX = EW
yc:
	iH = EX
gE:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[819]))) = iH
	agv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = agv
	agw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = agw
	agx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	agy = *(*int64)(unsafe.Add(a, uint32(l2)))
	agz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[813])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = agz
	agA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[814])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = agA
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = agy
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = agx
	Fn1195(m, b+10448, b+144, b+128, b+112, 5, b+7592)
	a = m.M
	Sn = m.ExcPending
	if Sn != 0 {
		goto a
	}
	goto c
hD:
	if Eo == 0 {
		goto c
	}
	afL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = afL
	afM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = afM
	gE = b + 576
	iB = *(*int64)(unsafe.Add(a, uint32(gE)+8))
	if iB != 1 {
		goto yd
	}
	HR = *(*float64)(unsafe.Add(a, uint32(gE)))
	HS = float64(0)
	cV = base.F64_gt(HR, HS) | base.F64_lt(HR, HS)
a0:
	if cV == 0 {
		goto c
	}
	goto bb
yd:
	i1 = *(*float64)(unsafe.Add(a, uint32(gE)))
	if iB&-129 == 67 {
		Rv = 0
		Rw = *(*int32)(unsafe.Add(a, _consts[37]))
		Rx = *(*int32)(unsafe.Add(a, uint32(Rw+base.I32_trunc_sat_f64_u(i1))))
		cV = base.B2i32(Rx != Rv)
		goto a0
	}
	if iB == 4 {
		cV = base.F64_ne(i1, float64(0))
		goto a0
	}
	cV = base.B2i32(base.I32_trunc_sat_f64_u(i1) != 0)
	goto a0
gt:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = 4642648265865560064
	goto f
xP:
	afN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = afN
	afO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = afO
	Ry = 0
	Rz = m.G0
	l = Rz - 48
	m.G0 = l
	qF = *(*int32)(unsafe.Add(a, _consts[37]))
	aiO = *(*float64)(unsafe.Add(a, uint32(b+560)))
	gF = qF + base.I32_trunc_sat_f64_u(aiO)
	RA = *(*int32)(unsafe.Add(a, uint32(gF)))
	if RA == Ry {
		goto ye
	}
	RB = *(*int32)(unsafe.Add(a, uint32(gF)+8))
	if RB != 0 {
		goto yf
	}
ye:
	Ep = 0
	*(*int64)(unsafe.Add(a, uint32(l)+40)) = Ep
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = Ep
C:
	Er = *(*int64)(unsafe.Add(a, uint32(l)+40))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = Er
	afP = *(*int64)(unsafe.Add(a, uint32(l)+32))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = afP
	qG = base.I32_wrap_i64(Er)
	if qG == 33 {
		goto yg
	}
	if qG != 6 {
		goto yh
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = 4665131079630323712
gF:
	m.G0 = l + 48
	goto f
xN:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = 4679384048861184000
	goto f
xO:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = 4665131079630323712
	goto f
xJ:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = 4657900691166068736
	goto f
xL:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = 4679382949349556224
	goto f
xK:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = 4658340495817179136
	goto f
yf:
	RC = *(*int32)(unsafe.Add(a, uint32(gF)+4))
	bD = *(*int64)(unsafe.Add(a, uint32(qF+RC)))
	if bD == 0 {
		Eq = 0
		*(*int64)(unsafe.Add(a, uint32(l)+40)) = Eq
		*(*int64)(unsafe.Add(a, uint32(l)+32)) = Eq
		goto C
	}
	if !(18444492273895866367 < uint64(bD)) {
		*(*int64)(unsafe.Add(a, uint32(l)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(l)+32)) = bD
		goto C
	}
	if bD&4398046511104 != 0 {
		Fn1739(m, l+32, bD)
		a = m.M
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(l)+40)) = int64(uint64(bD)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(l)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(bD))
	goto C
yh:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = 4665148671816368128
	goto gF
yg:
	afQ = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(l))) = afQ
	afR = *(*int64)(unsafe.Add(a, uint32(l)+24))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = afR
	Fn732(m, l+32, l)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = 195
	aiP = *(*float64)(unsafe.Add(a, uint32(l)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(aiP))
	goto gF
xQ:
	aiQ = *(*float64)(unsafe.Add(a, uint32(qH)))
	gG = base.I32_trunc_sat_f64_u(aiQ)
	if qI == gG {
		bS = 1
		goto x
	}
	RD = 0
	gH = *(*int32)(unsafe.Add(a, _consts[37]))
	gI = gH + gG
	RE = *(*int32)(unsafe.Add(a, uint32(gI)))
	if RE != qJ {
		goto yi
	}
	if Es == 195 {
		goto yj
	}
	RF = Fn1848(m, qI, gG, qJ)
	a = m.M
	bS = RF
	goto x
yi:
	bS = RD
	goto x
yj:
	afU = *(*int64)(unsafe.Add(a, uint32(gI+4)))
	afV = *(*int64)(unsafe.Add(a, uint32(gH)+uint32(_consts[512])))
	afW = *(*int64)(unsafe.Add(a, uint32(gI+4)))
	afX = *(*int64)(unsafe.Add(a, uint32(gH)+uint32(_consts[512])))
	bS = base.B2i32(afU == afV) & base.B2i32(afW == afX)
	goto x
xR:
	aiR = *(*float64)(unsafe.Add(a, uint32(qK)))
	gJ = base.I32_trunc_sat_f64_u(aiR)
	if qL == gJ {
		bT = 1
		goto y
	}
	RG = 0
	gK = *(*int32)(unsafe.Add(a, _consts[37]))
	gL = gK + gJ
	RH = *(*int32)(unsafe.Add(a, uint32(gL)))
	if RH != qM {
		goto yk
	}
	if Et == 195 {
		goto yl
	}
	RI = Fn1848(m, qL, gJ, qM)
	a = m.M
	bT = RI
	goto y
yk:
	bT = RG
	goto y
yl:
	RJ = *(*int32)(unsafe.Add(a, uint32(gL+4)))
	RK = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[820])))
	RL = *(*int32)(unsafe.Add(a, uint32(gL+6)))
	RM = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[821])))
	bT = base.B2i32(RJ == RK) & base.B2i32(RL == RM)
	goto y
xS:
	aiS = *(*float64)(unsafe.Add(a, uint32(qN)))
	gM = base.I32_trunc_sat_f64_u(aiS)
	if qO == gM {
		bU = 1
		goto z
	}
	RN = 0
	gN = *(*int32)(unsafe.Add(a, _consts[37]))
	gO = gN + gM
	RO = *(*int32)(unsafe.Add(a, uint32(gO)))
	if RO != qP {
		goto ym
	}
	if Eu == 195 {
		goto yn
	}
	RP = Fn1848(m, qO, gM, qP)
	a = m.M
	bU = RP
	goto z
ym:
	bU = RN
	goto z
yn:
	RQ = *(*int32)(unsafe.Add(a, uint32(gO+4)))
	RR = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[822])))
	RS = *(*int32)(unsafe.Add(a, uint32(gO+7)))
	RT = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[823])))
	bU = base.B2i32(RQ == RR) & base.B2i32(RS == RT)
	goto z
xT:
	aiT = *(*float64)(unsafe.Add(a, uint32(qQ)))
	gP = base.I32_trunc_sat_f64_u(aiT)
	if qR == gP {
		bV = 1
		goto A
	}
	RW = 0
	gQ = *(*int32)(unsafe.Add(a, _consts[37]))
	gR = gQ + gP
	RX = *(*int32)(unsafe.Add(a, uint32(gR)))
	if RX != qS {
		goto yo
	}
	if Ex == 195 {
		goto yp
	}
	RY = Fn1848(m, qR, gP, qS)
	a = m.M
	bV = RY
	goto A
yo:
	bV = RW
	goto A
yp:
	RZ = *(*int32)(unsafe.Add(a, uint32(gR+4)))
	R0 = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[824])))
	R1 = *(*int32)(unsafe.Add(a, uint32(gR+5)))
	R2 = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[825])))
	bV = base.B2i32(RZ == R0) & base.B2i32(R1 == R2)
	goto A
xU:
	aiU = *(*float64)(unsafe.Add(a, uint32(qT)))
	gS = base.I32_trunc_sat_f64_u(aiU)
	if qU == gS {
		bW = 1
		goto B
	}
	R3 = 0
	gT = *(*int32)(unsafe.Add(a, _consts[37]))
	gU = gT + gS
	R4 = *(*int32)(unsafe.Add(a, uint32(gU)))
	if R4 != qV {
		goto yq
	}
	if Ey == 195 {
		goto yr
	}
	R5 = Fn1848(m, qU, gS, qV)
	a = m.M
	bW = R5
	goto B
yq:
	bW = R3
	goto B
yr:
	R6 = *(*int32)(unsafe.Add(a, uint32(gU+4)))
	R7 = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[826])))
	R8 = *(*int32)(unsafe.Add(a, uint32(gU+5)))
	R9 = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[827])))
	bW = base.B2i32(R6 == R7) & base.B2i32(R8 == R9)
	goto B
xW:
	agO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = agO
	agP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = agP
	Fn1867(m, b+10352, b+384, 68168, 1257168)
	a = m.M
	SI = m.ExcPending
	if SI != 0 {
		goto a
	}
	Fu = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[828]))) = Fu
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[829]))) = Fu
	agQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = agQ
	agR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = agR
	c3 = b + 368
	Fv = *(*int64)(unsafe.Add(a, uint32(c3)+8))
	Fw = Fv + -1
	if 3 < uint64(Fw) {
		goto gG
	}
	switch base.I32_wrap_i64(Fw) {
	default:
	case 1, 2:
		goto gG
	case 3:
		goto ys
	}
	Fx = *(*int64)(unsafe.Add(a, uint32(c3)))
	if 18444492273895866367 < uint64(Fx) {
		goto yt
	}
	Fy = Fx
yu:
	iI = Fy
gH:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[830]))) = iI
	agS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = agS
	agT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = agT
	c4 = b + 352
	FA = *(*int64)(unsafe.Add(a, uint32(c4)+8))
	FB = FA + -1
	if 3 < uint64(FB) {
		goto gI
	}
	switch base.I32_wrap_i64(FB) {
	default:
	case 1, 2:
		goto gI
	case 3:
		goto yv
	}
	FC = *(*int64)(unsafe.Add(a, uint32(c4)))
	if 18444492273895866367 < uint64(FC) {
		goto yw
	}
	FD = FC
yx:
	iJ = FD
gJ:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[831]))) = iJ
	agU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = agU
	agV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = agV
	c5 = b + 336
	FF = *(*int64)(unsafe.Add(a, uint32(c5)+8))
	FG = FF + -1
	if 3 < uint64(FG) {
		goto gK
	}
	switch base.I32_wrap_i64(FG) {
	default:
	case 1, 2:
		goto gK
	case 3:
		goto yy
	}
	FH = *(*int64)(unsafe.Add(a, uint32(c5)))
	if 18444492273895866367 < uint64(FH) {
		goto yz
	}
	FI = FH
yA:
	iK = FI
gL:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[832]))) = iK
	agW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = agW
	agX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = agX
	c6 = b + 320
	FK = *(*int64)(unsafe.Add(a, uint32(c6)+8))
	FL = FK + -1
	if 3 < uint64(FL) {
		goto gM
	}
	switch base.I32_wrap_i64(FL) {
	default:
	case 1, 2:
		goto gM
	case 3:
		goto yB
	}
	FM = *(*int64)(unsafe.Add(a, uint32(c6)))
	if 18444492273895866367 < uint64(FM) {
		goto yC
	}
	FN = FM
yD:
	iL = FN
gN:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[833]))) = iL
	agY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = agY
	agZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = agZ
	c7 = b + 304
	FP = *(*int64)(unsafe.Add(a, uint32(c7)+8))
	FQ = FP + -1
	if 3 < uint64(FQ) {
		goto gO
	}
	switch base.I32_wrap_i64(FQ) {
	default:
	case 1, 2:
		goto gO
	case 3:
		goto yE
	}
	FR = *(*int64)(unsafe.Add(a, uint32(c7)))
	if 18444492273895866367 < uint64(FR) {
		goto yF
	}
	FS = FR
yG:
	iM = FS
gP:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[834]))) = iM
	ag0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ag0
	ag1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ag1
	ag2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ag3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	ag4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[829])))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ag4
	ag5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[828])))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ag5
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ag3
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ag2
	Fn1195(m, b+10464, b+288, b+272, b+256, 5, b+7520)
	a = m.M
	ST = m.ExcPending
	if ST != 0 {
		goto a
	}
	goto c
xX:
	rc = int32(*(*uint8)(unsafe.Add(a, _consts[538])))
	rd = 72
	re = int32(*(*uint16)(unsafe.Add(a, uint32(rc<<1)+uint32(_consts[539]))))
	g0 = rc * 12
	c1 = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[540])))
	So = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[541])))
	if uint32(So) <= uint32(c1) {
		goto yH
	}
	*(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[540]))) = c1 + re
	Sp = *(*int32)(unsafe.Add(a, _consts[542]))
	*(*uint8)(unsafe.Add(a, uint32(Sp+int32(uint32(c1)>>4)))) = uint8(rd)
	v = c1
yI:
	c2 = gC + v
	*(*int64)(unsafe.Add(a, uint32(c2)+8)) = 5
	*(*int32)(unsafe.Add(a, uint32(c2)+4)) = v + 16
	*(*int32)(unsafe.Add(a, uint32(c2))) = 0
	agB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = agB
	agC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = agC
	rf = b + 96
	aj = *(*float64)(unsafe.Add(a, uint32(rf)))
	EZ = *(*int64)(unsafe.Add(a, uint32(rf)+8))
	E0 = EZ + -1
	if 3 < uint64(E0) {
		goto a1
	}
	switch base.I32_wrap_i64(E0) {
	default:
	case 1, 2:
		goto a1
	case 3:
		goto yJ
	}
	E1 = base.I64_reinterpret_f64(aj)
	if 18444492273895866367 < uint64(E1) {
		goto yK
	}
	E2 = E1
yL:
	dV = E2
gQ:
	St = 0
	Su = *(*int32)(unsafe.Add(a, _consts[37]))
	rj = Su + v
	*(*int32)(unsafe.Add(a, uint32(rj))) = 1
	if dV == 0 {
		goto yM
	}
	E4 = dV
yN:
	*(*int64)(unsafe.Add(a, uint32(rj+St)+16)) = E4
	agD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = agD
	agE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = agE
	rk = b + 80
	ak = *(*float64)(unsafe.Add(a, uint32(rk)))
	E5 = *(*int64)(unsafe.Add(a, uint32(rk)+8))
	E6 = E5 + -1
	if 3 < uint64(E6) {
		goto a2
	}
	switch base.I32_wrap_i64(E6) {
	default:
	case 1, 2:
		goto a2
	case 3:
		goto yO
	}
	E7 = base.I64_reinterpret_f64(ak)
	if 18444492273895866367 < uint64(E7) {
		goto yP
	}
	E8 = E7
yQ:
	dW = E8
gR:
	Sx = *(*int32)(unsafe.Add(a, _consts[37]))
	ro = Sx + v
	*(*int32)(unsafe.Add(a, uint32(ro))) = 2
	if dW == 0 {
		goto yR
	}
	Fa = dW
yS:
	*(*int64)(unsafe.Add(a, uint32(ro+8)+16)) = Fa
	agF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = agF
	agG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = agG
	rp = b + 64
	al = *(*float64)(unsafe.Add(a, uint32(rp)))
	Fb = *(*int64)(unsafe.Add(a, uint32(rp)+8))
	Fc = Fb + -1
	if 3 < uint64(Fc) {
		goto a3
	}
	switch base.I32_wrap_i64(Fc) {
	default:
	case 1, 2:
		goto a3
	case 3:
		goto yT
	}
	Fd = base.I64_reinterpret_f64(al)
	if 18444492273895866367 < uint64(Fd) {
		goto yU
	}
	Fe = Fd
yV:
	dX = Fe
gS:
	SA = *(*int32)(unsafe.Add(a, _consts[37]))
	rt = SA + v
	*(*int32)(unsafe.Add(a, uint32(rt))) = 3
	if dX == 0 {
		goto yW
	}
	Fg = dX
yX:
	*(*int64)(unsafe.Add(a, uint32(rt+16)+16)) = Fg
	agH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = agH
	agI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = agI
	ru = b + 48
	am = *(*float64)(unsafe.Add(a, uint32(ru)))
	Fh = *(*int64)(unsafe.Add(a, uint32(ru)+8))
	Fi = Fh + -1
	if 3 < uint64(Fi) {
		goto a4
	}
	switch base.I32_wrap_i64(Fi) {
	default:
	case 1, 2:
		goto a4
	case 3:
		goto yY
	}
	Fj = base.I64_reinterpret_f64(am)
	if 18444492273895866367 < uint64(Fj) {
		goto yZ
	}
	Fk = Fj
y0:
	dY = Fk
gT:
	SD = *(*int32)(unsafe.Add(a, _consts[37]))
	ry = SD + v
	*(*int32)(unsafe.Add(a, uint32(ry))) = 4
	if dY == 0 {
		goto y1
	}
	Fm = dY
y2:
	*(*int64)(unsafe.Add(a, uint32(ry+24)+16)) = Fm
	agJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = agJ
	agK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = agK
	rz = b + 32
	an = *(*float64)(unsafe.Add(a, uint32(rz)))
	Fn = *(*int64)(unsafe.Add(a, uint32(rz)+8))
	Fo = Fn + -1
	if 3 < uint64(Fo) {
		goto a5
	}
	switch base.I32_wrap_i64(Fo) {
	default:
	case 1, 2:
		goto a5
	case 3:
		goto y3
	}
	Fp = base.I64_reinterpret_f64(an)
	if 18444492273895866367 < uint64(Fp) {
		goto y4
	}
	Fq = Fp
y5:
	dZ = Fq
gU:
	SG = *(*int32)(unsafe.Add(a, _consts[37]))
	rD = SG + v
	*(*int32)(unsafe.Add(a, uint32(rD))) = 5
	if dZ == 0 {
		goto y6
	}
	Fs = dZ
y7:
	*(*int64)(unsafe.Add(a, uint32(rD+32)+16)) = Fs
	*(*int32)(unsafe.Add(a, uint32(c2))) = 5
	Ft = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[835]))) = Ft
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[836]))) = base.F64_convert_i32_u(v)
	agL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	agM = *(*int64)(unsafe.Add(a, uint32(l2)))
	agN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[836])))
	*(*int64)(unsafe.Add(a, uint32(b))) = agN
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Ft
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = agM
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = agL
	Fn804(m, b+10448, b+16, b)
	a = m.M
	SH = m.ExcPending
	if SH != 0 {
		goto a
	}
	goto c
gV:
	iD = EA<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(HT)) | -2251799813685248
	goto gw
gv:
	aiW = *(*float64)(unsafe.Add(a, uint32(cW)))
	HT = aiW
	goto gV
xY:
	bk = *(*float64)(unsafe.Add(a, uint32(cW)))
	if base.F64_ge(bk, float64(0)) == 0 {
		goto y8
	}
	if base.F64_lt(bk, float64(4.294967296e+09)) != 0 {
		HT = bk
		goto gV
	}
y8:
	if base.F64_ge(bk, float64(2.251799813685248e+15)) == 0 {
		goto gW
	}
	if base.F64_lt(bk, float64(2.251804108652544e+15)) == 0 {
		goto gW
	}
	qZ = base.I32_trunc_sat_f64_u(base.F64_add(bk, float64(-2.251799813685248e+15)))
y9:
	iD = base.I64_extend_i32_u(qZ) | -2212217395085312
	goto gw
xZ:
	ED = 9221120237041090560
	goto x0
gW:
	Sd = 0
	qX = Fn1738(m, Sd, 4)
	a = m.M
	Se = *(*int32)(unsafe.Add(a, _consts[37]))
	gV = qX + Se
	EE = base.I64_trunc_sat_f64_u(base.F64_abs(bk))
	*(*int64)(unsafe.Add(a, uint32(gV)+8)) = EE
	*(*int32)(unsafe.Add(a, uint32(gV))) = base.F64_lt(bk, float64(0))
	if uint64(EE) < 4294967296 {
		goto za
	}
	qY = 2
zb:
	*(*int32)(unsafe.Add(a, uint32(gV)+4)) = qY
	qZ = qX
	goto y9
za:
	qY = 1
	goto zb
gX:
	iE = EF<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(HU)) | -2251799813685248
	goto gy
gx:
	aiX = *(*float64)(unsafe.Add(a, uint32(cX)))
	HU = aiX
	goto gX
x1:
	bl = *(*float64)(unsafe.Add(a, uint32(cX)))
	if base.F64_ge(bl, float64(0)) == 0 {
		goto zc
	}
	if base.F64_lt(bl, float64(4.294967296e+09)) != 0 {
		HU = bl
		goto gX
	}
zc:
	if base.F64_ge(bl, float64(2.251799813685248e+15)) == 0 {
		goto gY
	}
	if base.F64_lt(bl, float64(2.251804108652544e+15)) == 0 {
		goto gY
	}
	q2 = base.I32_trunc_sat_f64_u(base.F64_add(bl, float64(-2.251799813685248e+15)))
zd:
	iE = base.I64_extend_i32_u(q2) | -2212217395085312
	goto gy
x2:
	EI = 9221120237041090560
	goto x3
gY:
	Sf = 0
	q0 = Fn1738(m, Sf, 4)
	a = m.M
	Sg = *(*int32)(unsafe.Add(a, _consts[37]))
	gW = q0 + Sg
	EJ = base.I64_trunc_sat_f64_u(base.F64_abs(bl))
	*(*int64)(unsafe.Add(a, uint32(gW)+8)) = EJ
	*(*int32)(unsafe.Add(a, uint32(gW))) = base.F64_lt(bl, float64(0))
	if uint64(EJ) < 4294967296 {
		goto ze
	}
	q1 = 2
zf:
	*(*int32)(unsafe.Add(a, uint32(gW)+4)) = q1
	q2 = q0
	goto zd
ze:
	q1 = 1
	goto zf
gZ:
	iF = EK<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(HV)) | -2251799813685248
	goto gA
gz:
	aiY = *(*float64)(unsafe.Add(a, uint32(cY)))
	HV = aiY
	goto gZ
x4:
	bm = *(*float64)(unsafe.Add(a, uint32(cY)))
	if base.F64_ge(bm, float64(0)) == 0 {
		goto zg
	}
	if base.F64_lt(bm, float64(4.294967296e+09)) != 0 {
		HV = bm
		goto gZ
	}
zg:
	if base.F64_ge(bm, float64(2.251799813685248e+15)) == 0 {
		goto g0
	}
	if base.F64_lt(bm, float64(2.251804108652544e+15)) == 0 {
		goto g0
	}
	q5 = base.I32_trunc_sat_f64_u(base.F64_add(bm, float64(-2.251799813685248e+15)))
zh:
	iF = base.I64_extend_i32_u(q5) | -2212217395085312
	goto gA
x5:
	EN = 9221120237041090560
	goto x6
g0:
	Sh = 0
	q3 = Fn1738(m, Sh, 4)
	a = m.M
	Si = *(*int32)(unsafe.Add(a, _consts[37]))
	gX = q3 + Si
	EO = base.I64_trunc_sat_f64_u(base.F64_abs(bm))
	*(*int64)(unsafe.Add(a, uint32(gX)+8)) = EO
	*(*int32)(unsafe.Add(a, uint32(gX))) = base.F64_lt(bm, float64(0))
	if uint64(EO) < 4294967296 {
		goto zi
	}
	q4 = 2
zj:
	*(*int32)(unsafe.Add(a, uint32(gX)+4)) = q4
	q5 = q3
	goto zh
zi:
	q4 = 1
	goto zj
g1:
	iG = EP<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(HW)) | -2251799813685248
	goto gC
gB:
	aiZ = *(*float64)(unsafe.Add(a, uint32(cZ)))
	HW = aiZ
	goto g1
x7:
	bn = *(*float64)(unsafe.Add(a, uint32(cZ)))
	if base.F64_ge(bn, float64(0)) == 0 {
		goto zk
	}
	if base.F64_lt(bn, float64(4.294967296e+09)) != 0 {
		HW = bn
		goto g1
	}
zk:
	if base.F64_ge(bn, float64(2.251799813685248e+15)) == 0 {
		goto g2
	}
	if base.F64_lt(bn, float64(2.251804108652544e+15)) == 0 {
		goto g2
	}
	q8 = base.I32_trunc_sat_f64_u(base.F64_add(bn, float64(-2.251799813685248e+15)))
zl:
	iG = base.I64_extend_i32_u(q8) | -2212217395085312
	goto gC
x8:
	ES = 9221120237041090560
	goto x9
g2:
	Sj = 0
	q6 = Fn1738(m, Sj, 4)
	a = m.M
	Sk = *(*int32)(unsafe.Add(a, _consts[37]))
	gY = q6 + Sk
	ET = base.I64_trunc_sat_f64_u(base.F64_abs(bn))
	*(*int64)(unsafe.Add(a, uint32(gY)+8)) = ET
	*(*int32)(unsafe.Add(a, uint32(gY))) = base.F64_lt(bn, float64(0))
	if uint64(ET) < 4294967296 {
		goto zm
	}
	q7 = 2
zn:
	*(*int32)(unsafe.Add(a, uint32(gY)+4)) = q7
	q8 = q6
	goto zl
zm:
	q7 = 1
	goto zn
g3:
	iH = EU<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(HX)) | -2251799813685248
	goto gE
gD:
	ai0 = *(*float64)(unsafe.Add(a, uint32(c0)))
	HX = ai0
	goto g3
ya:
	bo = *(*float64)(unsafe.Add(a, uint32(c0)))
	if base.F64_ge(bo, float64(0)) == 0 {
		goto zo
	}
	if base.F64_lt(bo, float64(4.294967296e+09)) != 0 {
		HX = bo
		goto g3
	}
zo:
	if base.F64_ge(bo, float64(2.251799813685248e+15)) == 0 {
		goto g4
	}
	if base.F64_lt(bo, float64(2.251804108652544e+15)) == 0 {
		goto g4
	}
	rb = base.I32_trunc_sat_f64_u(base.F64_add(bo, float64(-2.251799813685248e+15)))
zp:
	iH = base.I64_extend_i32_u(rb) | -2212217395085312
	goto gE
yb:
	EX = 9221120237041090560
	goto yc
g4:
	Sl = 0
	q9 = Fn1738(m, Sl, 4)
	a = m.M
	Sm = *(*int32)(unsafe.Add(a, _consts[37]))
	gZ = q9 + Sm
	EY = base.I64_trunc_sat_f64_u(base.F64_abs(bo))
	*(*int64)(unsafe.Add(a, uint32(gZ)+8)) = EY
	*(*int32)(unsafe.Add(a, uint32(gZ))) = base.F64_lt(bo, float64(0))
	if uint64(EY) < 4294967296 {
		goto zq
	}
	ra = 2
zr:
	*(*int32)(unsafe.Add(a, uint32(gZ)+4)) = ra
	rb = q9
	goto zp
zq:
	ra = 1
	goto zr
yH:
	Sq = Fn1760(m, re, rd)
	a = m.M
	v = Sq
	goto yI
a1:
	dV = EZ<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(aj)) | -2251799813685248
	goto gQ
yJ:
	if base.F64_ge(aj, float64(0)) == 0 {
		goto zs
	}
	if base.F64_lt(aj, float64(4.294967296e+09)) != 0 {
		goto a1
	}
zs:
	if base.F64_ge(aj, float64(2.251799813685248e+15)) == 0 {
		goto g5
	}
	if base.F64_lt(aj, float64(2.251804108652544e+15)) == 0 {
		goto g5
	}
	ri = base.I32_trunc_sat_f64_u(base.F64_add(aj, float64(-2.251799813685248e+15)))
zt:
	dV = base.I64_extend_i32_u(ri) | -2212217395085312
	goto gQ
yK:
	E2 = 9221120237041090560
	goto yL
g5:
	Sr = 0
	rg = Fn1738(m, Sr, 4)
	a = m.M
	Ss = *(*int32)(unsafe.Add(a, _consts[37]))
	g1 = rg + Ss
	E3 = base.I64_trunc_sat_f64_u(base.F64_abs(aj))
	*(*int64)(unsafe.Add(a, uint32(g1)+8)) = E3
	*(*int32)(unsafe.Add(a, uint32(g1))) = base.F64_lt(aj, float64(0))
	if uint64(E3) < 4294967296 {
		goto zu
	}
	rh = 2
zv:
	*(*int32)(unsafe.Add(a, uint32(g1)+4)) = rh
	ri = rg
	goto zt
zu:
	rh = 1
	goto zv
yM:
	E4 = -2243003720663040
	goto yN
a2:
	dW = E5<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(ak)) | -2251799813685248
	goto gR
yO:
	if base.F64_ge(ak, float64(0)) == 0 {
		goto zw
	}
	if base.F64_lt(ak, float64(4.294967296e+09)) != 0 {
		goto a2
	}
zw:
	if base.F64_ge(ak, float64(2.251799813685248e+15)) == 0 {
		goto g6
	}
	if base.F64_lt(ak, float64(2.251804108652544e+15)) == 0 {
		goto g6
	}
	rn = base.I32_trunc_sat_f64_u(base.F64_add(ak, float64(-2.251799813685248e+15)))
zx:
	dW = base.I64_extend_i32_u(rn) | -2212217395085312
	goto gR
yP:
	E8 = 9221120237041090560
	goto yQ
g6:
	Sv = 0
	rl = Fn1738(m, Sv, 4)
	a = m.M
	Sw = *(*int32)(unsafe.Add(a, _consts[37]))
	g2 = rl + Sw
	E9 = base.I64_trunc_sat_f64_u(base.F64_abs(ak))
	*(*int64)(unsafe.Add(a, uint32(g2)+8)) = E9
	*(*int32)(unsafe.Add(a, uint32(g2))) = base.F64_lt(ak, float64(0))
	if uint64(E9) < 4294967296 {
		goto zy
	}
	rm = 2
zz:
	*(*int32)(unsafe.Add(a, uint32(g2)+4)) = rm
	rn = rl
	goto zx
zy:
	rm = 1
	goto zz
yR:
	Fa = -2243003720663040
	goto yS
a3:
	dX = Fb<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(al)) | -2251799813685248
	goto gS
yT:
	if base.F64_ge(al, float64(0)) == 0 {
		goto zA
	}
	if base.F64_lt(al, float64(4.294967296e+09)) != 0 {
		goto a3
	}
zA:
	if base.F64_ge(al, float64(2.251799813685248e+15)) == 0 {
		goto g7
	}
	if base.F64_lt(al, float64(2.251804108652544e+15)) == 0 {
		goto g7
	}
	rs = base.I32_trunc_sat_f64_u(base.F64_add(al, float64(-2.251799813685248e+15)))
zB:
	dX = base.I64_extend_i32_u(rs) | -2212217395085312
	goto gS
yU:
	Fe = 9221120237041090560
	goto yV
g7:
	Sy = 0
	rq = Fn1738(m, Sy, 4)
	a = m.M
	Sz = *(*int32)(unsafe.Add(a, _consts[37]))
	g3 = rq + Sz
	Ff = base.I64_trunc_sat_f64_u(base.F64_abs(al))
	*(*int64)(unsafe.Add(a, uint32(g3)+8)) = Ff
	*(*int32)(unsafe.Add(a, uint32(g3))) = base.F64_lt(al, float64(0))
	if uint64(Ff) < 4294967296 {
		goto zC
	}
	rr = 2
zD:
	*(*int32)(unsafe.Add(a, uint32(g3)+4)) = rr
	rs = rq
	goto zB
zC:
	rr = 1
	goto zD
yW:
	Fg = -2243003720663040
	goto yX
a4:
	dY = Fh<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(am)) | -2251799813685248
	goto gT
yY:
	if base.F64_ge(am, float64(0)) == 0 {
		goto zE
	}
	if base.F64_lt(am, float64(4.294967296e+09)) != 0 {
		goto a4
	}
zE:
	if base.F64_ge(am, float64(2.251799813685248e+15)) == 0 {
		goto g8
	}
	if base.F64_lt(am, float64(2.251804108652544e+15)) == 0 {
		goto g8
	}
	rx = base.I32_trunc_sat_f64_u(base.F64_add(am, float64(-2.251799813685248e+15)))
zF:
	dY = base.I64_extend_i32_u(rx) | -2212217395085312
	goto gT
yZ:
	Fk = 9221120237041090560
	goto y0
g8:
	SB = 0
	rv = Fn1738(m, SB, 4)
	a = m.M
	SC = *(*int32)(unsafe.Add(a, _consts[37]))
	g4 = rv + SC
	Fl = base.I64_trunc_sat_f64_u(base.F64_abs(am))
	*(*int64)(unsafe.Add(a, uint32(g4)+8)) = Fl
	*(*int32)(unsafe.Add(a, uint32(g4))) = base.F64_lt(am, float64(0))
	if uint64(Fl) < 4294967296 {
		goto zG
	}
	rw = 2
zH:
	*(*int32)(unsafe.Add(a, uint32(g4)+4)) = rw
	rx = rv
	goto zF
zG:
	rw = 1
	goto zH
y1:
	Fm = -2243003720663040
	goto y2
a5:
	dZ = Fn<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(an)) | -2251799813685248
	goto gU
y3:
	if base.F64_ge(an, float64(0)) == 0 {
		goto zI
	}
	if base.F64_lt(an, float64(4.294967296e+09)) != 0 {
		goto a5
	}
zI:
	if base.F64_ge(an, float64(2.251799813685248e+15)) == 0 {
		goto g9
	}
	if base.F64_lt(an, float64(2.251804108652544e+15)) == 0 {
		goto g9
	}
	rC = base.I32_trunc_sat_f64_u(base.F64_add(an, float64(-2.251799813685248e+15)))
zJ:
	dZ = base.I64_extend_i32_u(rC) | -2212217395085312
	goto gU
y4:
	Fq = 9221120237041090560
	goto y5
g9:
	SE = 0
	rA = Fn1738(m, SE, 4)
	a = m.M
	SF = *(*int32)(unsafe.Add(a, _consts[37]))
	g5 = rA + SF
	Fr = base.I64_trunc_sat_f64_u(base.F64_abs(an))
	*(*int64)(unsafe.Add(a, uint32(g5)+8)) = Fr
	*(*int32)(unsafe.Add(a, uint32(g5))) = base.F64_lt(an, float64(0))
	if uint64(Fr) < 4294967296 {
		goto zK
	}
	rB = 2
zL:
	*(*int32)(unsafe.Add(a, uint32(g5)+4)) = rB
	rC = rA
	goto zJ
zK:
	rB = 1
	goto zL
y6:
	Fs = -2243003720663040
	goto y7
ha:
	iI = Fv<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(HY)) | -2251799813685248
	goto gH
gG:
	ai1 = *(*float64)(unsafe.Add(a, uint32(c3)))
	HY = ai1
	goto ha
ys:
	bp = *(*float64)(unsafe.Add(a, uint32(c3)))
	if base.F64_ge(bp, float64(0)) == 0 {
		goto zM
	}
	if base.F64_lt(bp, float64(4.294967296e+09)) != 0 {
		HY = bp
		goto ha
	}
zM:
	if base.F64_ge(bp, float64(2.251799813685248e+15)) == 0 {
		goto hb
	}
	if base.F64_lt(bp, float64(2.251804108652544e+15)) == 0 {
		goto hb
	}
	rG = base.I32_trunc_sat_f64_u(base.F64_add(bp, float64(-2.251799813685248e+15)))
zN:
	iI = base.I64_extend_i32_u(rG) | -2212217395085312
	goto gH
yt:
	Fy = 9221120237041090560
	goto yu
hb:
	SJ = 0
	rE = Fn1738(m, SJ, 4)
	a = m.M
	SK = *(*int32)(unsafe.Add(a, _consts[37]))
	g6 = rE + SK
	Fz = base.I64_trunc_sat_f64_u(base.F64_abs(bp))
	*(*int64)(unsafe.Add(a, uint32(g6)+8)) = Fz
	*(*int32)(unsafe.Add(a, uint32(g6))) = base.F64_lt(bp, float64(0))
	if uint64(Fz) < 4294967296 {
		goto zO
	}
	rF = 2
zP:
	*(*int32)(unsafe.Add(a, uint32(g6)+4)) = rF
	rG = rE
	goto zN
zO:
	rF = 1
	goto zP
hc:
	iJ = FA<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(HZ)) | -2251799813685248
	goto gJ
gI:
	ai2 = *(*float64)(unsafe.Add(a, uint32(c4)))
	HZ = ai2
	goto hc
yv:
	bq = *(*float64)(unsafe.Add(a, uint32(c4)))
	if base.F64_ge(bq, float64(0)) == 0 {
		goto zQ
	}
	if base.F64_lt(bq, float64(4.294967296e+09)) != 0 {
		HZ = bq
		goto hc
	}
zQ:
	if base.F64_ge(bq, float64(2.251799813685248e+15)) == 0 {
		goto hd
	}
	if base.F64_lt(bq, float64(2.251804108652544e+15)) == 0 {
		goto hd
	}
	rJ = base.I32_trunc_sat_f64_u(base.F64_add(bq, float64(-2.251799813685248e+15)))
zR:
	iJ = base.I64_extend_i32_u(rJ) | -2212217395085312
	goto gJ
yw:
	FD = 9221120237041090560
	goto yx
hd:
	SL = 0
	rH = Fn1738(m, SL, 4)
	a = m.M
	SM = *(*int32)(unsafe.Add(a, _consts[37]))
	g7 = rH + SM
	FE = base.I64_trunc_sat_f64_u(base.F64_abs(bq))
	*(*int64)(unsafe.Add(a, uint32(g7)+8)) = FE
	*(*int32)(unsafe.Add(a, uint32(g7))) = base.F64_lt(bq, float64(0))
	if uint64(FE) < 4294967296 {
		goto zS
	}
	rI = 2
zT:
	*(*int32)(unsafe.Add(a, uint32(g7)+4)) = rI
	rJ = rH
	goto zR
zS:
	rI = 1
	goto zT
he:
	iK = FF<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(H0)) | -2251799813685248
	goto gL
gK:
	ai3 = *(*float64)(unsafe.Add(a, uint32(c5)))
	H0 = ai3
	goto he
yy:
	br = *(*float64)(unsafe.Add(a, uint32(c5)))
	if base.F64_ge(br, float64(0)) == 0 {
		goto zU
	}
	if base.F64_lt(br, float64(4.294967296e+09)) != 0 {
		H0 = br
		goto he
	}
zU:
	if base.F64_ge(br, float64(2.251799813685248e+15)) == 0 {
		goto hf
	}
	if base.F64_lt(br, float64(2.251804108652544e+15)) == 0 {
		goto hf
	}
	rM = base.I32_trunc_sat_f64_u(base.F64_add(br, float64(-2.251799813685248e+15)))
zV:
	iK = base.I64_extend_i32_u(rM) | -2212217395085312
	goto gL
yz:
	FI = 9221120237041090560
	goto yA
hf:
	SN = 0
	rK = Fn1738(m, SN, 4)
	a = m.M
	SO = *(*int32)(unsafe.Add(a, _consts[37]))
	g8 = rK + SO
	FJ = base.I64_trunc_sat_f64_u(base.F64_abs(br))
	*(*int64)(unsafe.Add(a, uint32(g8)+8)) = FJ
	*(*int32)(unsafe.Add(a, uint32(g8))) = base.F64_lt(br, float64(0))
	if uint64(FJ) < 4294967296 {
		goto zW
	}
	rL = 2
zX:
	*(*int32)(unsafe.Add(a, uint32(g8)+4)) = rL
	rM = rK
	goto zV
zW:
	rL = 1
	goto zX
hg:
	iL = FK<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(H1)) | -2251799813685248
	goto gN
gM:
	ai4 = *(*float64)(unsafe.Add(a, uint32(c6)))
	H1 = ai4
	goto hg
yB:
	bs = *(*float64)(unsafe.Add(a, uint32(c6)))
	if base.F64_ge(bs, float64(0)) == 0 {
		goto zY
	}
	if base.F64_lt(bs, float64(4.294967296e+09)) != 0 {
		H1 = bs
		goto hg
	}
zY:
	if base.F64_ge(bs, float64(2.251799813685248e+15)) == 0 {
		goto hh
	}
	if base.F64_lt(bs, float64(2.251804108652544e+15)) == 0 {
		goto hh
	}
	rP = base.I32_trunc_sat_f64_u(base.F64_add(bs, float64(-2.251799813685248e+15)))
zZ:
	iL = base.I64_extend_i32_u(rP) | -2212217395085312
	goto gN
yC:
	FN = 9221120237041090560
	goto yD
hh:
	SP = 0
	rN = Fn1738(m, SP, 4)
	a = m.M
	SQ = *(*int32)(unsafe.Add(a, _consts[37]))
	g9 = rN + SQ
	FO = base.I64_trunc_sat_f64_u(base.F64_abs(bs))
	*(*int64)(unsafe.Add(a, uint32(g9)+8)) = FO
	*(*int32)(unsafe.Add(a, uint32(g9))) = base.F64_lt(bs, float64(0))
	if uint64(FO) < 4294967296 {
		goto z0
	}
	rO = 2
z1:
	*(*int32)(unsafe.Add(a, uint32(g9)+4)) = rO
	rP = rN
	goto zZ
z0:
	rO = 1
	goto z1
hi:
	iM = FP<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(H2)) | -2251799813685248
	goto gP
gO:
	ai5 = *(*float64)(unsafe.Add(a, uint32(c7)))
	H2 = ai5
	goto hi
yE:
	bt = *(*float64)(unsafe.Add(a, uint32(c7)))
	if base.F64_ge(bt, float64(0)) == 0 {
		goto z2
	}
	if base.F64_lt(bt, float64(4.294967296e+09)) != 0 {
		H2 = bt
		goto hi
	}
z2:
	if base.F64_ge(bt, float64(2.251799813685248e+15)) == 0 {
		goto hj
	}
	if base.F64_lt(bt, float64(2.251804108652544e+15)) == 0 {
		goto hj
	}
	rS = base.I32_trunc_sat_f64_u(base.F64_add(bt, float64(-2.251799813685248e+15)))
z3:
	iM = base.I64_extend_i32_u(rS) | -2212217395085312
	goto gP
yF:
	FS = 9221120237041090560
	goto yG
hj:
	SR = 0
	rQ = Fn1738(m, SR, 4)
	a = m.M
	SS = *(*int32)(unsafe.Add(a, _consts[37]))
	ha = rQ + SS
	FT = base.I64_trunc_sat_f64_u(base.F64_abs(bt))
	*(*int64)(unsafe.Add(a, uint32(ha)+8)) = FT
	*(*int32)(unsafe.Add(a, uint32(ha))) = base.F64_lt(bt, float64(0))
	if uint64(FT) < 4294967296 {
		goto z4
	}
	rR = 2
z5:
	*(*int32)(unsafe.Add(a, uint32(ha)+4)) = rR
	rS = rQ
	goto z3
z4:
	rR = 1
	goto z5
}
func Fn255(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var p2, b, p3, p4, p5, p6, e, eX, eY, cM, aU, p7, p8, p9, qa, aw int32
	var qb, eZ, aV, e0, cN, qc, qd, qe, e1, qf, qg, qh, e2, e3, e4, cO int32
	var aW, qi, qj, qk, aX, aY, ql, qm, qn, qo, cP, qp, qq, aZ, qr, qs int32
	var cQ, qt, qu, a0, qv, e5, e6, e7, cR, a1, qw, qx, qy, ax, ag, qz int32
	var e8, qA, cS, e9, fa, qB, fb, qC, C, qD, qE, qF, qG, qH, qI, qJ int32
	var qK, qL, qM, qN, qO, qP, qQ, qR, qS, P, qT, qU, D, qV, qW, qX int32
	var qY, qZ, q0, q1, q2, q3, q4, q5, q6, q7, q8, q9, ra, rb, rc, rd int32
	var re, rf, rg, rh, ri, rj, rk, rl, rm, rn, ro, rp, fc, fd, cT, a2 int32
	var rq, rr, rs, rt, a3, ru, rv, a4, fe, ff, fg, g, rw, fh, rx, ry int32
	var E, rz, ay, cU, fi, cV, rA, rB, rC, cW, cX, cY, rD, rE, fj, fk int32
	var rF, cZ, a5, fl, ah, a6, rG, rH, rI, rJ, rK, fm, Q, rL, rM, rN int32
	var rO, rP, rQ, rR, rS, fn, fo, c0, a7, rT, rU, rV, rW, a8, rX, rY int32
	var a9, fp, fq, fr, R, rZ, fs, r0, r1, F, r2, az, c1, ft, c2, r3 int32
	var r4, r5, c3, c4, c5, r6, r7, fu, fv, r8, r9, sa, sb, sc, sd, se int32
	var sf, sg, fw, fx, fy, c6, sh, c7, c8, si, sj, aA, sk, sl, sm, fz int32
	var sn, fA, ba, so, sp, sq, sr, fB, ss, fC, bb, st, su, sv, sw, sx int32
	var bc, fD, fE, c9, bd, sy, sz, sA, sB, aB, sC, fF, be, fG, sD, sE int32
	var aC, sF, sG, sH, sI, sJ, fH, fI, da, bf, sK, sL, sM, S, bg, fJ int32
	var sN, fK, sO, db, fL, fM, sP, sQ, fN, fO, sR, fP, sS, dc, fQ, fR int32
	var sT, fS, fT, sU, fU, sV, dd, fV, fW, sW, fX, sX, sY, sZ, s0, s1 int32
	var s2, s3, fY, fZ, de, bh, s4, s5, s6, T, bi, f0, s7, f1, s8, df int32
	var f2, f3, s9, ta, f4, f5, tb, f6, tc, dg, f7, f8, td, f9, ga, te int32
	var gb, tf, dh, gc, gd, tg, ge, th, ti, tj, tk, tl, tm, tn, gf, gg int32
	var di, bj, to, tp, tq, U, bk, gh, tr, gi, ts, dj, gj, gk, tt, tu int32
	var gl, gm, tv, gn, tw, dk, gp, gq, tx, gr, gs, ty, gt, tz, dl, gu int32
	var gv, tA, gw, tB, tC, tD, tE, tF, tG, gx, gy, dm, bl, tH, tI, tJ int32
	var bm, bn, tK, tL, tM, tN, tO, tP, tQ, tR, dn, bo, gz, ai, bp, tS int32
	var tT, tU, tV, tW, gA, V, tX, tY, tZ, t0, t1, t2, t3, t4, gB, gC int32
	var do, bq, t5, t6, t7, t8, br, t9, ua, bs, gD, gE, gF, W, gG, ub int32
	var gH, uc, ud, G, ue, aD, dp, gI, dq, uf, ug, uh, dr, ds, dt, ui int32
	var uj, gJ, gK, uk, ul, um, un, uo, up, uq, ur, us, gL, gM, gN, du int32
	var ut, dv, dw, uu, uv, aE, uw, ux, uy, gO, uz, gP, bt, uA, uB, uC int32
	var uD, gQ, uE, gR, bu, uF, uG, uH, uI, uJ, bv, gS, gT, dx, bw, uK int32
	var uL, uM, uN, aF, uO, gU, bx, gV, uP, uQ, aG, uR, uS, uT, uU, uV int32
	var gW, gX, dy, by, uW, uX, uY, X, bz, gY, uZ, gZ, u0, dz, g0, g1 int32
	var u1, u2, g2, g3, u3, g4, u4, dA, g5, g6, u5, g7, g8, u6, g9, u7 int32
	var dB, ha, hb, u8, hc, u9, va, vb, vc, vd, ve, vf, hd, he, dC, bA int32
	var vg, vh, vi, Y, bB, hf, vj, hg, vk, dD, hh, hi, vl, vm, hj, hk int32
	var vn, hl, vo, dE, hm, hn, vp, ho, hp, vq, hq, vr, dF, hr, hs, vs int32
	var ht, vt, vu, vv, vw, vx, vy, vz, hu, hv, dG, bC, vA, vB, vC, Z int32
	var bD, hw, vD, hx, vE, dH, hy, hz, vF, vG, hA, hB, vH, hC, vI, dI int32
	var hD, hE, vJ, hF, hG, vK, hH, vL, dJ, hI, hJ, vM, hK, vN, vO, vP int32
	var vQ, vR, vS, vT, hL, hM, dK, bE, vU, vV, vW, bF, bG, vX, vY, vZ int32
	var v0, v1, H, v2, v3, v4, v5, v6, v7, v8, v9, wa, wb, wc, wd, we int32
	var wf, wg, wh, wi, hN, hO, dL, bH, wj, wk, wl, wm, bI, wn, wo, bJ int32
	var hP, hQ, hR, aa, wp, wq, wr, hS, ws, wt, I, wu, aH, dM, hT, dN int32
	var wv, ww, wx, dO, dP, dQ, wy, wz, hU, hV, wA, hW, hX, dR, bK, wB int32
	var wC, wD, wE, aI, wF, hY, bL, hZ, wG, h0, h1, dS, bM, wH, wI, wJ int32
	var wK, bN, wL, wM, bO, h2, h3, h4, wN, h5, h6, dT, bP, wO, wP, wQ int32
	var wR, bQ, wS, wT, bR, h7, h8, h9, wU, ia, ib, dU, bS, wV, wW, wX int32
	var wY, bT, wZ, w0, bU, ic, id, ie, w1, ig, ih, dV, bV, w2, w3, w4 int32
	var w5, bW, w6, w7, bX, ii, ij, ik, w8, il, im, dW, bY, w9, xa, xb int32
	var xc, bZ, xd, xe, b0, in, io, ip, xf, iq, ir, dX, b1, xg, xh, xi int32
	var xj, b2, xk, xl, b3, is, it, iu, J, xm, iv, xn, xo, K, xp, aJ int32
	var dY, iw, dZ, xq, xr, xs, d0, d1, d2, xt, xu, ix, iy, xv, xw, iz int32
	var iA, d3, b4, xx, xy, xz, xA, b5, xB, xC, b6, iB, iC, iD, xD, iE int32
	var iF, d4, b7, xE, xF, xG, xH, b8, xI, xJ, b9, iG, iH, iI, xK, iJ int32
	var iK, d5, ca, xL, xM, xN, xO, cb, xP, xQ, cc, iL, iM, iN, f, xR int32
	var iO, xS, xT, L, xU, aK, d6, iP, d7, xV, xW, xX, d8, d9, ea, xY int32
	var xZ, iQ, iR, x0, iS, iT, eb, cd, x1, x2, x3, x4, aL, x5, iU, ce int32
	var iV, iW, iX, iY, ec, cf, x6, x7, x8, x9, aM, ya, iZ, cg, i0, i1 int32
	var i2, i3, ed, ch, yb, yc, yd, ye, aN, yf, i4, ci, i5, yg, i6, i7 int32
	var ee, cj, yh, yi, yj, yk, ck, yl, ym, cl, i8, i9, ja, aO, yn, yo int32
	var jb, yp, yq, N, yr, aP, ef, jc, eg, ys, yt, yu, eh, ei, ej, yv int32
	var yw, jd, je, yx, yy, jf, jg, ek, cm, yz, yA, yB, yC, cn, yD, yE int32
	var co, jh, ji, jj, d, yF, jk, jl, yG, yH, yI, jm, yJ, yK, O, yL int32
	var aQ, el, jn, em, yM, yN, yO, en, eo, ep, yP, yQ, jo, jp, yR int32
	var c, yS, yT, yU, yV, yW, yX, jq, jr, yY, yZ, js, jt, y0, y1, ju int64
	var jv, eq, jw, jx, jy, jz, jA, jB, y2, y3, y4, y5, jC, y6, y7, y8 int64
	var y9, za, zb, zc, zd, ze, jD, jE, jF, jG, jH, zf, zg, jI, zh, zi int64
	var jJ, jK, zj, zk, jL, jM, jN, zl, zm, zn, zo, cp, jO, jP, zp, zq int64
	var zr, zs, zt, zu, jQ, jR, zv, zw, zx, zy, zz, zA, jS, jT, zB, zC int64
	var jU, jV, jW, jX, jY, zD, zE, jZ, zF, zG, j0, j1, j2, j3, j4, cq int64
	var j5, j6, zH, zI, zJ, zK, zL, aR, j7, j8, j9, zM, zN, zO, zP, zQ int64
	var zR, ka, zS, zT, kb, kc, kd, zU, zV, zW, zX, zY, zZ, ke, z0, z1 int64
	var kf, kg, kh, z2, z3, z4, z5, ki, kj, z6, z7, z8, z9, Aa, Ab, kk int64
	var kl, aj, km, kn, ko, ak, kp, Ac, kq, kr, al, ks, Ad, kt, ku, am int64
	var kv, Ae, kw, kx, an, ky, Af, kz, kA, ao, kB, kC, kD, ap, kE, Ag int64
	var kF, kG, aq, kH, Ah, Ai, Aj, kI, kJ, ar, kK, Ak, Al, kL, kM, as int64
	var kN, Am, An, kO, kP, at, kQ, Ao, Ap, Aq, Ar, As, At, Au, Av, kR int64
	var kS, Aw, kT, Ax, Ay, Az, AA, kU, kV, AB, AC, AD, AE, AF, AG, AH int64
	var AI, AJ, AK, AL, ab, AM, AN, AO, AP, AQ, AR, AS, AT, AU, AV, AW int64
	var AX, AY, AZ, A0, A1, A2, A3, kW, kX, A4, kY, A5, A6, A7, A8, A9 int64
	var Ba, Bb, cr, Bc, Bd, kZ, k0, Be, k1, Bf, Bg, Bh, k2, k3, Bi, k4 int64
	var k5, Bj, Bk, Bl, Bm, Bn, Bo, er, es, Bp, Bq, Br, Bs, Bt, Bu, k6 int64
	var Bv, Bw, Bx, By, Bz, k7, k8, k9, BA, BB, BC, BD, BE, BF, et, BG int64
	var la, BH, BI, BJ, BK, lb, BL, BM, BN, BO, lc, BP, ld, le, BQ, BR int64
	var BS, BT, BU, BV, BW, BX, lf, BY, lg, eu, ev, lh, li, BZ, B0, B1 int64
	var B2, B3, B4, B5, B6, lj, lk, B7, B8, B9, Ca, Cb, Cc, Cd, Ce, Cf int64
	var Cg, ll, Ch, ew, ex, lm, ln, Ci, Cj, Ck, Cl, Cm, Cn, Co, Cp, lo int64
	var lp, Cq, Cr, Cs, Ct, Cu, Cv, lq, lr, Cw, Cx, Cy, Cz, ls, lt, CA int64
	var CB, lu, CC, lv, lw, CD, CE, CF, CG, CH, CI, CJ, CK, lx, CL, CM int64
	var CN, CO, CP, CQ, CR, ac, CS, CT, CU, CV, ly, lz, lA, ey, ez, CW int64
	var CX, CY, CZ, C0, C1, C2, C3, C4, C5, lB, C6, C7, lC, lD, lE, lF int64
	var lG, cs, lH, C8, C9, lI, lJ, lK, lL, lM, ct, lN, Da, Db, lO, lP int64
	var lQ, lR, lS, cu, lT, lU, Dc, Dd, De, Df, Dg, Dh, Di, lV, lW, lX int64
	var lY, Dj, Dk, Dl, Dm, Dn, Do, Dp, Dq, Dr, Ds, Dt, lZ, Du, Dv, Dw int64
	var Dx, l4, l5, l6, eA, eB, Dy, Dz, DA, DB, DC, DD, DE, DF, l7, DG int64
	var DH, l8, l9, ma, mb, mc, cv, md, DI, DJ, me, mf, mg, mh, mi, cw int64
	var mj, DK, DL, mk, ml, mm, mn, mo, cx, mp, mq, DM, DN, DO, DP, DQ int64
	var DR, DS, mr, ms, eC, eD, DT, DU, DV, DW, DX, DY, DZ, D0, D1, D2 int64
	var D3, mt, D4, D5, D6, D7, mu, mv, mw, eE, eF, D8, D9, Ea, Eb, Ec int64
	var Ed, Ee, Ef, Eg, Eh, mx, Ei, Ej, my, mz, mA, mB, mC, cy, mD, Ek int64
	var El, mE, mF, mG, mH, mI, cz, mJ, Em, En, mK, mL, mM, mN, mO, cA int64
	var mP, mQ, Eo, Ep, Eq, Er, Es, Et, Eu, Ev, Ew, Ex, Ey, Ez, EA, EB int64
	var EC, mR, mS, eG, eH, mT, mU, ED, EE, EF, EG, mV, EH, EI, EJ, EK int64
	var EL, mW, mX, mY, mZ, EM, EN, EO, EP, EQ, ER, ES, ET, EU, EV, EW int64
	var EX, EY, EZ, m0, m1, eI, eJ, m2, m3, E0, E1, E2, E3, m4, m5, E4 int64
	var E5, E6, E7, E8, E9, Fa, Fb, Fc, Fd, Fe, ad, Ff, Fg, Fh, Fi, Fj int64
	var Fk, Fl, Fm, Fn, Fo, Fp, Fq, Fr, Fs, Ft, Fu, Fv, Fw, m6, m7, Fx int64
	var m8, Fy, Fz, FA, FB, FC, FD, FE, cB, FF, FG, m9, na, FH, nb, FI int64
	var FJ, FK, nc, nd, FL, ne, nf, FM, FN, FO, FP, FQ, FR, eK, eL, FS int64
	var FT, FU, FV, FW, FX, ng, FY, FZ, F0, nh, ni, nj, nk, nl, F1, F2 int64
	var F3, F4, F5, F6, eM, F7, nm, F8, F9, nn, no, np, Ga, Gb, Gc, Gd int64
	var nq, Ge, nr, ns, Gf, Gg, Gh, Gi, Gj, Gk, Gl, Gm, Gn, Go, nt, Gp int64
	var nu, eN, eO, nv, nw, Gq, Gr, Gs, Gt, Gu, Gv, Gw, Gx, nx, ny, Gy int64
	var Gz, GA, GB, GC, GD, GE, GF, GG, GH, nz, GI, eP, eQ, nA, nB, GJ int64
	var GK, GL, GM, GN, GO, GP, GQ, nC, nD, GR, GS, GT, GU, GV, GW, nE int64
	var GX, GY, GZ, G1, nF, G2, G3, G4, G5, nG, G6, nH, nI, G7, G8, G9 int64
	var Ha, Hb, Hc, Hd, He, nJ, Hf, Hg, Hh, Hi, Hj, Hk, Hl, ae, Hm, Hn int64
	var Ho, Hp, nK, nL, nM, nN, nO, Hq, Hr, Hs, Ht, Hu, Hv, Hw, Hx, Hy int64
	var Hz, nP, HA, HB, nQ, nR, nS, nT, nU, cC, nV, HC, HD, nW, nX, nY int64
	var nZ, n0, cD, n1, HE, HF, n2, n3, n4, n5, n6, cE, n7, n8, HG, HH int64
	var HI, HJ, HK, HL, HM, n9, oa, ob, oc, HN, HO, HP, HQ, HR, HS, HT int64
	var HU, HV, HW, HX, od, HY, HZ, oe, of, og, oh, oi, H0, H1, H2, H3 int64
	var H4, H5, H6, H7, oj, H8, H9, ok, ol, om, on, oo, cF, op, Ia, Ib int64
	var oq, or, os, ot, ou, cG, ov, Ic, Id, ow, ox, oy, oz, oA, cH, oB int64
	var oC, Ie, If, Ig, Ih, Ii, Ij, Ik, oD, oE, oF, oG, Il, Im, In, Io int64
	var Ip, Iq, Ir, Is, It, Iu, Iv, Iw, Ix, oH, Iy, Iz, IA, IB, oI, oJ int64
	var oK, oL, oM, IC, ID, IE, IF, IG, IH, II, IJ, oN, IK, IL, oO, oP int64
	var oQ, oR, oS, cI, oT, IM, IN, oU, oV, oW, oX, oY, cJ, oZ, IO, IP int64
	var o0, o1, o2, o3, o4, cK, o5, o6, IQ, IR, IS, IT, IU, IV, IW, o7 int64
	var o8, IX, IY, IZ, I0, I1, I2, I3, I4, I5, I6, I7, I8, I9, Ja, Jb int64
	var Jc, Jd, Je, o9, pa, eR, eS, pb, pc, Jf, Jg, pd, Jh, Ji, Jj, Jk int64
	var Jl, Jm, Jn, pe, pf, pg, ph, pi, pj, Jo, Jp, Jq, Jr, Js, Jt, Ju int64
	var Jv, Jw, Jx, eT, Jy, Jz, eU, pk, pl, JA, pm, JB, JC, JD, JE, JF int64
	var JG, JH, pn, po, pp, pq, pr, ps, pt, pu, pv, pw, JI, JJ, JK, JL int64
	var JM, px, py, JN, pz, JO, JP, JQ, JR, JS, pA, pB, pC, pD, JT, JU int64
	var JV, JW, JX, JY, JZ, pE, pF, J0, pG, J1, J2, J3, J4, J5, pH, pI int64
	var pJ, J6, pK, J7, J8, J9, Ka, Kb, Kc, Kd, Ke, cL, Kf, pL, pM, Kg int64
	var pN, Kh, Ki, Kj int64
	var eV, pO, pP, Kk, Kl, pQ, Km, Kn, i, af, Ko, Kp, Kq, Kr, Ks, Kt float64
	var pR, Ku, Kv, Kw, Kx, Ky, au, Kz, KA, KB, KC, KD, pS, h, KE, KF float64
	var KG, j, k, l, pT, n, o, p, pU, q, r, s, KH, pV, KI, av float64
	var KJ, KK, KL, KM, KN, pW, KO, aS, KP, aT, KQ, t, u, v, pX, w float64
	var x, y, pY, z, A, B, KR, pZ, eW, KS, p0, KT, KU, KV, KW, KX float64
	var KY, KZ, K0, K1, K2, K3, K4, p1, K5, K6, K7, K8, K9, La float64
	_, _, _, _ = rG, sG, tS, uS
	p2 = m.G0
	b = p2 - 9456
	m.G0 = b
	if 33030144 <= uint32(b+7408) {
		goto I
	}
	p3 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(p3-(b+7408)) < 131073 {
		goto I
	}
	Fn390(m, b+7408)
	a = m.M
	p4 = m.ExcPending
	if p4 != 0 {
		goto a
	}
I:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[487]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[486]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[491]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[490]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[493]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[492]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[243]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[242]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[245]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[244]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[251]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[250]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[467]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[466]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[469]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[468]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[473]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[472]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[475]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[474]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[479]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[478]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[481]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[480]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[447]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[446]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[449]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[448]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[453]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[452]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[455]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[454]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[459]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[458]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[461]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[460]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[463]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[462]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[255]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[254]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[257]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[256]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[428]))) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[431]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[430]))) = c
	yS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[331]))) = yS
	yT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330]))) = yT
	Fn1867(m, b+7376, b+5360, 84384, 1247448)
	a = m.M
	p5 = m.ExcPending
	if p5 != 0 {
		goto a
	}
	yU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[497])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = yU
	yV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[496])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = yV
	p6 = 0
	e = *(*int32)(unsafe.Add(a, _consts[37]))
	eX = int32(*(*uint8)(unsafe.Add(a, _consts[837])))
	eY = int32(*(*uint16)(unsafe.Add(a, uint32(eX<<1)+uint32(_consts[539]))))
	cM = eX * 12
	aU = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[540])))
	p7 = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[541])))
	if uint32(p7) <= uint32(aU) {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[540]))) = aU + eY
	p8 = *(*int32)(unsafe.Add(a, _consts[542]))
	p9 = 72
	*(*uint8)(unsafe.Add(a, uint32(p8+int32(uint32(aU)>>4)))) = uint8(p9)
	aw = aU
a0:
	qb = 0
	eZ = *(*int32)(unsafe.Add(a, _consts[37]))
	aV = eZ + aw
	*(*int32)(unsafe.Add(a, uint32(aV)+12)) = qb
	*(*int32)(unsafe.Add(a, uint32(aV)+8)) = 4
	e0 = aw + 16
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = e0
	*(*int32)(unsafe.Add(a, uint32(aV))) = p6
	base.MemoryFill(m, eZ+e0, int32(0), int32(32))
	cN = e + aw
	*(*int32)(unsafe.Add(a, uint32(cN))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[499]))) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[498]))) = base.F64_convert_i32_u(aw)
	yW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[332]))) = yW
	yX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[333]))) = yX
	Fn1867(m, b+7328, b+5344, 93472, 1247520)
	a = m.M
	qc = m.ExcPending
	if qc != 0 {
		goto a
	}
	jq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[505])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[497]))) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[504])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[496]))) = jr
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = jr
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = jq
	yY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[306]))) = yY
	yZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[307]))) = yZ
	Fn1867(m, b+7312, b+5328, 82744, 1247592)
	a = m.M
	qd = m.ExcPending
	if qd != 0 {
		goto a
	}
	js = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[485])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[497]))) = js
	jt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[484])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[496]))) = jt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = jt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = js
	y0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[308]))) = y0
	y1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[309]))) = y1
	Fn1867(m, b+6784, b+5312, 93504, 1247664)
	a = m.M
	qe = m.ExcPending
	if qe != 0 {
		goto a
	}
	ju = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[497]))) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[496]))) = jv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[484]))) = jv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[485]))) = ju
	eV = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[502])))
	eq = int64(*(*uint32)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))))
	if eq == 0 {
		goto a1
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[497]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[496]))) = 4607182418800017408
a2:
	qf = *(*int32)(unsafe.Add(a, uint32(cN)+12))
	if qf == 0 {
		goto a3
	}
	jw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[499])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[491]))) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[498])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[490]))) = jx
	jy = 4679420882500714496
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[436]))) = jy
	jz = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[437]))) = jz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[312]))) = jx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[313]))) = jw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[314]))) = jy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[315]))) = jz
	Fn807(m, b+7264, b+5296, b+5280, -378767545)
	a = m.M
	qg = m.ExcPending
	if qg != 0 {
		goto a
	}
	jA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[441]))) = jA
	jB = 4681508305326047232
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[440]))) = jB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[636]))) = jB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[635]))) = jA
	y2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[492])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = y2
	y3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = y3
	y4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[498])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = y4
	y5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[499])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = y5
	Fn1159(m, b+7296, b+5264, b+5248, b+5232)
	a = m.M
	qh = m.ExcPending
	if qh != 0 {
		goto a
	}
a4:
	zb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[498])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[640]))) = zb
	zc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[499])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639]))) = zc
	zd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[642]))) = zd
	ze = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[641]))) = ze
	Fn254(m, b+6784, l1, b+5184, b+5168)
	a = m.M
	qm = m.ExcPending
	if qm != 0 {
		goto a
	}
	qn = *(*int32)(unsafe.Add(a, uint32(cN)+12))
	if qn == 0 {
		goto a5
	}
	jD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[499])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[493]))) = jD
	jE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[498])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[492]))) = jE
	jF = 4679420882500714496
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[404]))) = jF
	jG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[405]))) = jG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[643]))) = jE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[644]))) = jD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[673]))) = jF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[672]))) = jG
	Fn807(m, b+7248, b+5152, b+5136, -378767545)
	a = m.M
	qo = m.ExcPending
	if qo != 0 {
		goto a
	}
	cP = base.I32_wrap_i64(eq)
	if cP < 6 {
		goto d
	}
	if base.B2i32(cP == 7)&base.B2i32(base.I32_trunc_sat_f64_u(eV) == 0) != 0 {
		goto d
	}
	if cP|128 == 195 {
		goto d
	}
	jH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[407]))) = jH
	zf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[502])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[645]))) = zf
	zg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[503])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[646]))) = zg
	jI = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[406]))) = jI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[675]))) = jI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[674]))) = jH
	Fn795(m, b+7232, b+5120, b+5104)
	a = m.M
	qp = m.ExcPending
	if qp != 0 {
		goto a
	}
a6:
	jJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[423]))) = jJ
	jK = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[422]))) = jK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[678]))) = jK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[679]))) = jJ
	zj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[244])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[681]))) = zj
	zk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[245])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[682]))) = zk
	Fn740(m, b+7216, b+5088, b+5072)
	a = m.M
	qq = m.ExcPending
	if qq != 0 {
		goto a
	}
	jL = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[251]))) = jL
	pP = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[250]))) = pP
	aZ = e + l1
	jM = int64(*(*uint8)(unsafe.Add(a, uint32(aZ)+272)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[469]))) = jL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[467]))) = jM
	Kk = *(*float64)(unsafe.Add(a, uint32(aZ)+264))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[466]))) = Kk
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[468]))) = pP
	jN = int64(*(*uint8)(unsafe.Add(a, uint32(aZ)+288)))
	Kl = *(*float64)(unsafe.Add(a, uint32(aZ)+280))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[472]))) = Kl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[473]))) = jN
	zl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[684]))) = zl
	zm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[685]))) = zm
	zn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[466])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[687]))) = zn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = jM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = jN
	zo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[472])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = zo
	Fn1171(m, b+7136, b+5056, b+5040, b+5024)
	a = m.M
	qr = m.ExcPending
	if qr != 0 {
		goto a
	}
	cp = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[425]))) = cp
	jO = 4680402196628504576
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[424]))) = jO
	jP = 4680542384361046016
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[410]))) = jP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[411]))) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[695]))) = jO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[696]))) = cp
	zp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[242])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[693]))) = zp
	zq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[243])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[694]))) = zq
	zr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[498])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[697]))) = zr
	zs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[499])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[698]))) = zs
	zt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[474])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = zt
	zu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[475])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[648]))) = zu
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[652]))) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[651]))) = jP
	Fn1696(m, b+7280, b+5008, b+4992, b+4976, b+4960, b+4944)
	a = m.M
	qs = m.ExcPending
	if qs != 0 {
		goto a
	}
J:
	af = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[232])))
	aR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[233])))
	j7 = aR & -129
	if j7 != 67 {
		goto K
	}
	C = base.I32_trunc_sat_f64_u(af)
	qD = *(*int32)(unsafe.Add(a, _consts[838]))
	if qD != C {
		goto a7
	}
	qE = 0
	*(*int32)(unsafe.Add(a, _consts[839])) = qE
a7:
	qF = *(*int32)(unsafe.Add(a, _consts[840]))
	if qF != C {
		goto a8
	}
	qG = 0
	*(*int32)(unsafe.Add(a, _consts[841])) = qG
a8:
	qH = *(*int32)(unsafe.Add(a, _consts[842]))
	if qH != C {
		goto a9
	}
	qI = 0
	*(*int32)(unsafe.Add(a, _consts[843])) = qI
a9:
	qJ = *(*int32)(unsafe.Add(a, _consts[844]))
	if qJ != C {
		goto ba
	}
	qK = 0
	*(*int32)(unsafe.Add(a, _consts[845])) = qK
ba:
	qL = *(*int32)(unsafe.Add(a, _consts[846]))
	if qL != C {
		goto bb
	}
	qM = 0
	*(*int32)(unsafe.Add(a, _consts[847])) = qM
bb:
	qN = *(*int32)(unsafe.Add(a, _consts[848]))
	if qN != C {
		goto bc
	}
	qO = 0
	*(*int32)(unsafe.Add(a, _consts[849])) = qO
bc:
	qP = *(*int32)(unsafe.Add(a, _consts[850]))
	if qP != C {
		goto bd
	}
	qQ = 0
	*(*int32)(unsafe.Add(a, _consts[851])) = qQ
bd:
	qR = *(*int32)(unsafe.Add(a, _consts[852]))
	if qR != C {
		goto K
	}
	qS = 0
	*(*int32)(unsafe.Add(a, _consts[853])) = qS
K:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[496]))) = af
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[497]))) = aR
	P = base.I32_wrap_i64(aR)
	if P < 6 {
		goto e
	}
	if base.B2i32(base.I32_trunc_sat_f64_u(af) == 0)&base.B2i32(P == 7) != 0 {
		goto e
	}
	if P|128 == 195 {
		goto e
	}
	j8 = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[368]))) = j8
	j9 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[369]))) = j9
	zM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[496])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[706]))) = zM
	zN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[497])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = zN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[708]))) = j8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[707]))) = j9
	Fn795(m, b+6784, b+4768, b+4752)
	a = m.M
	qT = m.ExcPending
	if qT != 0 {
		goto a
	}
	zO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[487]))) = zO
	zP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[486]))) = zP
be:
	ka = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[371]))) = ka
	zS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[486])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[713]))) = zS
	zT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[487])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[714]))) = zT
	kb = 4681509404837675008
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[370]))) = kb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[711]))) = kb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[712]))) = ka
	Fn740(m, b+7344, b+4736, b+4720)
	a = m.M
	qU = m.ExcPending
	if qU != 0 {
		goto a
	}
	if j7 != 67 {
		goto bf
	}
	D = base.I32_trunc_sat_f64_u(af)
	qV = *(*int32)(unsafe.Add(a, _consts[838]))
	if qV != D {
		goto bg
	}
	qW = 0
	*(*int32)(unsafe.Add(a, _consts[839])) = qW
bg:
	qX = *(*int32)(unsafe.Add(a, _consts[840]))
	if qX != D {
		goto bh
	}
	qY = 0
	*(*int32)(unsafe.Add(a, _consts[841])) = qY
bh:
	qZ = *(*int32)(unsafe.Add(a, _consts[842]))
	if qZ != D {
		goto bi
	}
	q0 = 0
	*(*int32)(unsafe.Add(a, _consts[843])) = q0
bi:
	q1 = *(*int32)(unsafe.Add(a, _consts[844]))
	if q1 != D {
		goto bj
	}
	q2 = 0
	*(*int32)(unsafe.Add(a, _consts[845])) = q2
bj:
	q3 = *(*int32)(unsafe.Add(a, _consts[846]))
	if q3 != D {
		goto bk
	}
	q4 = 0
	*(*int32)(unsafe.Add(a, _consts[847])) = q4
bk:
	q5 = *(*int32)(unsafe.Add(a, _consts[848]))
	if q5 != D {
		goto bl
	}
	q6 = 0
	*(*int32)(unsafe.Add(a, _consts[849])) = q6
bl:
	q7 = *(*int32)(unsafe.Add(a, _consts[850]))
	if q7 != D {
		goto bm
	}
	q8 = 0
	*(*int32)(unsafe.Add(a, _consts[851])) = q8
bm:
	q9 = *(*int32)(unsafe.Add(a, _consts[852]))
	if q9 != D {
		goto bn
	}
	ra = 0
	*(*int32)(unsafe.Add(a, _consts[853])) = ra
bn:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[497]))) = aR
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[496]))) = af
bo:
	if P|128 == 195 {
		goto f
	}
	kc = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[374]))) = kc
	kd = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[375]))) = kd
	zU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[496])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[288]))) = zU
	zV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[497])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[289]))) = zV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[290]))) = kc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[291]))) = kd
	Fn795(m, b+6784, b+4704, b+4688)
	a = m.M
	rb = m.ExcPending
	if rb != 0 {
		goto a
	}
	zW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[487]))) = zW
	zX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[486]))) = zX
bp:
	ke = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[377]))) = ke
	z0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[486])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[194]))) = z0
	z1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[487])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[195]))) = z1
	kf = 4681509954593488896
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[376]))) = kf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[196]))) = kf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[197]))) = ke
	Fn740(m, b+7120, b+4672, b+4656)
	a = m.M
	rc = m.ExcPending
	if rc != 0 {
		goto a
	}
	if P&-129 != 67 {
		goto bq
	}
	kg = 4681510504349302784
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[380]))) = kg
	kh = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[381]))) = kh
	z2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[511]))) = z2
	z3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[233])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = z3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = kg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = kh
	Fn1843(m, b+6784, b+4608, b+4592)
	a = m.M
	z4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[497]))) = z4
	z5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[496]))) = z5
br:
	Aa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[497])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = Aa
	Ab = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[496])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = Ab
	kk = 4678110814396219392
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[386]))) = kk
	kl = 6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[387]))) = kl
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[388]))) = aj
	km = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[389]))) = km
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[392]))) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[393]))) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153]))) = kk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154]))) = kl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = km
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = aj
	Fn988(m, b+6784, b+4576, b+4560, b+4544)
	a = m.M
	re = m.ExcPending
	if re != 0 {
		goto a
	}
	kn = 4678110814396219392
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[394]))) = kn
	ko = 6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[395]))) = ko
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[200]))) = ak
	kp = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[201]))) = kp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[202]))) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[203]))) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = kn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = ko
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = kp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[514]))) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[513]))) = ak
	Ac = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435])))
	Ko = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[434])))
	Fn988(m, b+6784, b+4528, b+4512, b+4496)
	a = m.M
	rf = m.ExcPending
	if rf != 0 {
		goto a
	}
	kq = 4678110814396219392
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = kq
	kr = 6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = kr
	al = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = al
	ks = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[207]))) = ks
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = al
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = al
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[517]))) = kq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[518]))) = kr
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[520]))) = al
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[521]))) = ks
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[524]))) = al
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[523]))) = al
	Ad = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435])))
	Kp = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[434])))
	Fn988(m, b+6784, b+4480, b+4464, b+4448)
	a = m.M
	rg = m.ExcPending
	if rg != 0 {
		goto a
	}
	kt = 4678102018303197184
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = kt
	ku = 6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = ku
	am = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[398]))) = am
	kv = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[399]))) = kv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[400]))) = am
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[401]))) = am
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[526]))) = kt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[527]))) = ku
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[529]))) = am
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[530]))) = kv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[533]))) = am
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[532]))) = am
	Ae = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435])))
	Kq = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[434])))
	Fn474(m, b+6784, b+4432, b+4416, b+4400)
	a = m.M
	rh = m.ExcPending
	if rh != 0 {
		goto a
	}
	kw = 4678110814396219392
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[336]))) = kw
	kx = 6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[337]))) = kx
	an = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[338]))) = an
	ky = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[339]))) = ky
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = an
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = an
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[536]))) = kw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[537]))) = kx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[534]))) = an
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[535]))) = ky
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = an
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = an
	Af = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435])))
	Kr = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[434])))
	Fn988(m, b+7104, b+4384, b+4368, b+4352)
	a = m.M
	ri = m.ExcPending
	if ri != 0 {
		goto a
	}
	kz = 4678110814396219392
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = kz
	kA = 6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = kA
	ao = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = ao
	kB = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = kB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[342]))) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[343]))) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = kz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = kA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = kB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = ao
	Fn988(m, b+6784, b+4336, b+4320, b+4304)
	a = m.M
	rj = m.ExcPending
	if rj != 0 {
		goto a
	}
	kC = 4678110814396219392
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[344]))) = kC
	kD = 6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = kD
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[348]))) = ap
	kE = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349]))) = kE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[350]))) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351]))) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = kC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179]))) = kD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181]))) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182]))) = kE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[185]))) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184]))) = ap
	Ag = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435])))
	Ks = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[434])))
	Fn988(m, b+6784, b+4288, b+4272, b+4256)
	a = m.M
	rk = m.ExcPending
	if rk != 0 {
		goto a
	}
	kF = 4678102018303197184
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[352]))) = kF
	kG = 6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[353]))) = kG
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = aq
	kH = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = kH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[188]))) = kF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[189]))) = kG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[186]))) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[187]))) = kH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = aq
	Ah = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435])))
	Kt = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[434])))
	Fn474(m, b+6784, b+4240, b+4224, b+4208)
	a = m.M
	rl = m.ExcPending
	if rl != 0 {
		goto a
	}
	Ai = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[497]))) = Ai
	Aj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[496]))) = Aj
	kI = 4678102018303197184
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = kI
	kJ = 6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = kJ
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = ar
	kK = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = kK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[718]))) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[717]))) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[546]))) = kI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[545]))) = kJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[548]))) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[547]))) = kK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[550]))) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[549]))) = ar
	Fn474(m, b+6784, b+4192, b+4176, b+4160)
	a = m.M
	rm = m.ExcPending
	if rm != 0 {
		goto a
	}
	Ak = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[487]))) = Ak
	Al = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[486]))) = Al
	kL = 4678102018303197184
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[716]))) = kL
	kM = 6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[715]))) = kM
	as = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[747]))) = as
	kN = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[746]))) = kN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[719]))) = as
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[720]))) = as
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[552]))) = kL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[551]))) = kM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[557]))) = as
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[558]))) = kN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[555]))) = as
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[556]))) = as
	Fn474(m, b+6784, b+4144, b+4128, b+4112)
	a = m.M
	rn = m.ExcPending
	if rn != 0 {
		goto a
	}
	Am = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[491]))) = Am
	An = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[490]))) = An
	kO = 4678102018303197184
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[749]))) = kO
	kP = 6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[748]))) = kP
	at = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[752]))) = at
	kQ = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[753]))) = kQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[755]))) = at
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[756]))) = at
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[210]))) = kO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[211]))) = kP
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = kQ
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = at
	Fn474(m, b+6784, b+4096, b+4080, b+4064)
	a = m.M
	ro = m.ExcPending
	if ro != 0 {
		goto a
	}
	Ao = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[493]))) = Ao
	Ap = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[492]))) = Ap
	rp = 4
	fc = int32(*(*uint8)(unsafe.Add(a, _consts[538])))
	fd = int32(*(*uint16)(unsafe.Add(a, uint32(fc<<1)+uint32(_consts[539]))))
	cT = fc * 12
	a2 = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[540])))
	rq = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[541])))
	if uint32(rq) <= uint32(a2) {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[540]))) = a2 + fd
	rr = *(*int32)(unsafe.Add(a, _consts[542]))
	rs = 7
	*(*uint8)(unsafe.Add(a, uint32(rr+int32(uint32(a2)>>4)))) = uint8(rs)
	a3 = a2
bt:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[434]))) = base.F64_convert_i32_u(a3)
	ru = 0
	rv = *(*int32)(unsafe.Add(a, _consts[37]))
	a4 = rv + a3
	*(*uint16)(unsafe.Add(a, uint32(a4)+2)) = uint16(rp)
	*(*uint16)(unsafe.Add(a, uint32(a4))) = uint16(ru)
	*(*int64)(unsafe.Add(a, uint32(a4)+4)) = 65536
	fe = a3 + 16
	ff = 2147483647
	if uint32(fe) < uint32(ff) {
		goto bu
	}
	fg = ff
bv:
	*(*int32)(unsafe.Add(a, uint32(a4)+12)) = fg
	Aq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[242]))) = Aq
	Ar = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[243]))) = Ar
	pR = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[242])))
	g = e + base.I32_trunc_sat_f64_u(pR)
	Ku = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[496])))
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = Ku
	As = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[497])))
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(As)
	Kv = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[486])))
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = Kv
	At = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[487])))
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(At)
	Kw = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[490])))
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = Kw
	Au = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[491])))
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(Au)
	Kx = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[492])))
	*(*float64)(unsafe.Add(a, uint32(g)+48)) = Kx
	Av = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[493])))
	*(*uint8)(unsafe.Add(a, uint32(g)+19)) = uint8(Av)
	rw = 4
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(rw)
	fh = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[854])))
	if fh != 0 {
		goto bw
	}
	rx = 0
	ry = m.G0
	E = ry - 32
	m.G0 = E
	rz = *(*int32)(unsafe.Add(a, _consts[37]))
	ay = *(*int32)(unsafe.Add(a, uint32(rz)+uint32(_consts[855])))
	cU = Fn1828(m, ay, ay)
	a = m.M
	fi = ay << 3
	if fi == rx {
		goto bx
	}
	cV = *(*int32)(unsafe.Add(a, _consts[37]))
	rA = *(*int32)(unsafe.Add(a, uint32(cV+cU)+4))
	base.MemoryCopy(m, cV+rA, cV+98600, fi)
bx:
	if ay < 1 {
		goto by
	}
	rB = 0
	rC = *(*int32)(unsafe.Add(a, _consts[37]))
	cW = 98600
	cX = rB
	cY = rC
bz:
	kR = *(*int64)(unsafe.Add(a, uint32(cY+cW)))
	if kR&-8796093022208 != -1618481116086272 {
		fj = cY
		goto bA
	}
	rD = Fn1837(m, base.I32_wrap_i64(kR))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(E)+16)) = base.F64_convert_i32_u(rD)
	kS = 72
	*(*int64)(unsafe.Add(a, uint32(E)+24)) = kS
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = kS
	Aw = *(*int64)(unsafe.Add(a, uint32(E)+16))
	*(*int64)(unsafe.Add(a, uint32(E))) = Aw
	Fn1834(m, cU, cX, E)
	a = m.M
	rE = *(*int32)(unsafe.Add(a, _consts[37]))
	fj = rE
bA:
	fk = cX + 1
	if ay != fk {
		cW = cW + 8
		cX = fk
		cY = fj
		goto bz
	}
by:
	m.G0 = E + 32
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[758]))) = base.F64_convert_i32_u(cU)
	kT = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[759]))) = kT
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = kT
	Ax = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[242])))
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = Ax
	Ay = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[243])))
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = Ay
	Az = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[758])))
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = Az
	Fn721(m, b+6784, b+4048, 1061112, b+4032)
	a = m.M
	rF = m.ExcPending
	if rF != 0 {
		goto a
	}
bB:
	Ky = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[504])))
	cZ = base.I32_trunc_sat_f64_u(Ky)
	AA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[243])))
	kU = int64(*(*uint32)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))))
	if kU != 0 {
		goto bC
	}
	if cZ == 0 {
		goto L
	}
bC:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[446]))) = 0
	a5 = e + cZ
	fl = int32(*(*uint8)(unsafe.Add(a, _consts[856])))
	ah = int32(*(*uint8)(unsafe.Add(a, _consts[594])))
	a6 = base.I32_wrap_i64(kU)
	rG = base.B2i32(a6 != 72)
	au = float64(0)
bD:
	kV = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[447]))) = kV
	AB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[446])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[496]))) = AB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[497]))) = kV
	if a6 != 72 {
		goto bE
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[487]))) = 1
	rH = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[486]))) = base.F64_convert_i32_u(rH)
bF:
	AG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[447])))
	if AG != 1 {
		goto M
	}
	AH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[487])))
	if AH != 1 {
		goto M
	}
	Kz = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[446])))
	KA = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[486])))
	if base.F64_lt(Kz, KA) != 0 {
		goto N
	}
L:
	KI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[484])))
	dn = base.I32_trunc_sat_f64_u(KI)
	m4 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+uint32(_consts[485]))))
	if m4 != 0 {
		goto bG
	}
	if dn == 0 {
		goto O
	}
bG:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = 0
	bo = e + dn
	gz = int32(*(*uint8)(unsafe.Add(a, _consts[856])))
	ai = int32(*(*uint8)(unsafe.Add(a, _consts[594])))
	bp = base.I32_wrap_i64(m4)
	tS = base.B2i32(bp != 72)
	av = float64(0)
bH:
	m5 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = m5
	E4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[504])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[496]))) = E4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[497]))) = m5
	if bp != 72 {
		goto bI
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[487]))) = 1
	tT = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[486]))) = base.F64_convert_i32_u(tT)
bJ:
	E9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[505])))
	if E9 != 1 {
		goto P
	}
	Fa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[487])))
	if Fa != 1 {
		goto P
	}
	KJ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[504])))
	KK = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[486])))
	if base.F64_lt(KJ, KK) != 0 {
		goto Q
	}
O:
	Ju = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[503])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[497]))) = Ju
	Jv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[502])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[496]))) = Jv
	Jw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[478])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[486]))) = Jw
	Jx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[479])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[487]))) = Jx
	eW = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[232])))
	eT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[233])))
	if eT&-129 != 67 {
		goto R
	}
	H = base.I32_trunc_sat_f64_u(eW)
	v2 = *(*int32)(unsafe.Add(a, _consts[838]))
	if v2 != H {
		goto bK
	}
	v3 = 0
	*(*int32)(unsafe.Add(a, _consts[839])) = v3
bK:
	v4 = *(*int32)(unsafe.Add(a, _consts[840]))
	if v4 != H {
		goto bL
	}
	v5 = 0
	*(*int32)(unsafe.Add(a, _consts[841])) = v5
bL:
	v6 = *(*int32)(unsafe.Add(a, _consts[842]))
	if v6 != H {
		goto bM
	}
	v7 = 0
	*(*int32)(unsafe.Add(a, _consts[843])) = v7
bM:
	v8 = *(*int32)(unsafe.Add(a, _consts[844]))
	if v8 != H {
		goto bN
	}
	v9 = 0
	*(*int32)(unsafe.Add(a, _consts[845])) = v9
bN:
	wa = *(*int32)(unsafe.Add(a, _consts[846]))
	if wa != H {
		goto bO
	}
	wb = 0
	*(*int32)(unsafe.Add(a, _consts[847])) = wb
bO:
	wc = *(*int32)(unsafe.Add(a, _consts[848]))
	if wc != H {
		goto bP
	}
	wd = 0
	*(*int32)(unsafe.Add(a, _consts[849])) = wd
bP:
	we = *(*int32)(unsafe.Add(a, _consts[850]))
	if we != H {
		goto bQ
	}
	wf = 0
	*(*int32)(unsafe.Add(a, _consts[851])) = wf
bQ:
	wg = *(*int32)(unsafe.Add(a, _consts[852]))
	if wg != H {
		goto R
	}
	wh = 0
	*(*int32)(unsafe.Add(a, _consts[853])) = wh
R:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[491]))) = eT
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[490]))) = eW
	wi = 3
	hN = int32(*(*uint8)(unsafe.Add(a, _consts[837])))
	hO = int32(*(*uint16)(unsafe.Add(a, uint32(hN<<1)+uint32(_consts[539]))))
	dL = hN * 12
	bH = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[540])))
	wj = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[541])))
	if uint32(wj) <= uint32(bH) {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[540]))) = bH + hO
	wk = *(*int32)(unsafe.Add(a, _consts[542]))
	wl = 7
	*(*uint8)(unsafe.Add(a, uint32(wk+int32(uint32(bH)>>4)))) = uint8(wl)
	bI = bH
bS:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[434]))) = base.F64_convert_i32_u(bI)
	wn = 0
	wo = *(*int32)(unsafe.Add(a, _consts[37]))
	bJ = wo + bI
	*(*uint16)(unsafe.Add(a, uint32(bJ)+2)) = uint16(wi)
	*(*uint16)(unsafe.Add(a, uint32(bJ))) = uint16(wn)
	*(*int64)(unsafe.Add(a, uint32(bJ)+4)) = 65536
	hP = bI + 16
	hQ = 2147483647
	if uint32(hP) < uint32(hQ) {
		goto bT
	}
	hR = hQ
bU:
	*(*int32)(unsafe.Add(a, uint32(bJ)+12)) = hR
	Jy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[492]))) = Jy
	Jz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[493]))) = Jz
	KS = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[492])))
	aa = e + base.I32_trunc_sat_f64_u(KS)
	wp = 7
	*(*uint8)(unsafe.Add(a, uint32(aa)+16)) = uint8(wp)
	wq = 1799
	*(*uint16)(unsafe.Add(a, uint32(aa)+17)) = uint16(wq)
	eU = 0
	*(*int64)(unsafe.Add(a, uint32(aa)+24)) = eU
	*(*int64)(unsafe.Add(a, uint32(aa)+32)) = eU
	*(*int64)(unsafe.Add(a, uint32(aa)+40)) = eU
	wr = 3
	*(*uint16)(unsafe.Add(a, uint32(aa))) = uint16(wr)
	hS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[857])))
	if hS != 0 {
		goto bV
	}
	ws = 0
	wt = m.G0
	I = wt - 32
	m.G0 = I
	wu = *(*int32)(unsafe.Add(a, _consts[37]))
	aH = *(*int32)(unsafe.Add(a, uint32(wu)+uint32(_consts[858])))
	dM = Fn1828(m, aH, aH)
	a = m.M
	hT = aH << 3
	if hT == ws {
		goto bW
	}
	dN = *(*int32)(unsafe.Add(a, _consts[37]))
	wv = *(*int32)(unsafe.Add(a, uint32(dN+dM)+4))
	base.MemoryCopy(m, dN+wv, dN+98872, hT)
bW:
	if aH < 1 {
		goto bX
	}
	ww = 0
	wx = *(*int32)(unsafe.Add(a, _consts[37]))
	dO = 98872
	dP = ww
	dQ = wx
bY:
	pk = *(*int64)(unsafe.Add(a, uint32(dQ+dO)))
	if pk&-8796093022208 != -1618481116086272 {
		hU = dQ
		goto bZ
	}
	wy = Fn1837(m, base.I32_wrap_i64(pk))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(I)+16)) = base.F64_convert_i32_u(wy)
	pl = 72
	*(*int64)(unsafe.Add(a, uint32(I)+24)) = pl
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = pl
	JA = *(*int64)(unsafe.Add(a, uint32(I)+16))
	*(*int64)(unsafe.Add(a, uint32(I))) = JA
	Fn1834(m, dM, dP, I)
	a = m.M
	wz = *(*int32)(unsafe.Add(a, _consts[37]))
	hU = wz
bZ:
	hV = dP + 1
	if aH != hV {
		dO = dO + 8
		dP = hV
		dQ = hU
		goto bY
	}
bX:
	m.G0 = I + 32
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = base.F64_convert_i32_u(dM)
	pm = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = pm
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = pm
	JB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[492])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = JB
	JC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = JC
	JD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = JD
	Fn721(m, b+6784, b+144, 1061904, b+128)
	a = m.M
	wA = m.ExcPending
	if wA != 0 {
		goto a
	}
b0:
	JE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[243]))) = JE
	JF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[492])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[242]))) = JF
	JG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[498])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[244]))) = JG
	JH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[499])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[245]))) = JH
	hW = int32(*(*uint8)(unsafe.Add(a, _consts[837])))
	hX = int32(*(*uint16)(unsafe.Add(a, uint32(hW<<1)+uint32(_consts[539]))))
	dR = hW * 12
	bK = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[540])))
	wB = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[541])))
	if uint32(wB) <= uint32(bK) {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[540]))) = bK + hX
	wC = *(*int32)(unsafe.Add(a, _consts[542]))
	wD = 72
	*(*uint8)(unsafe.Add(a, uint32(wC+int32(uint32(bK)>>4)))) = uint8(wD)
	aI = bK
b2:
	wF = 0
	hY = *(*int32)(unsafe.Add(a, _consts[37]))
	bL = hY + aI
	*(*int32)(unsafe.Add(a, uint32(bL)+12)) = wF
	*(*int32)(unsafe.Add(a, uint32(bL)+8)) = 4
	hZ = aI + 16
	*(*int32)(unsafe.Add(a, uint32(bL)+4)) = hZ
	*(*int32)(unsafe.Add(a, uint32(bL))) = 0
	base.MemoryFill(m, hY+hZ, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(e+aI))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249]))) = 72
	p0 = base.F64_convert_i32_u(aI)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[248]))) = p0
	wG = 2
	h0 = int32(*(*uint8)(unsafe.Add(a, _consts[594])))
	h1 = int32(*(*uint16)(unsafe.Add(a, uint32(h0<<1)+uint32(_consts[539]))))
	dS = h0 * 12
	bM = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[540])))
	wH = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[541])))
	if uint32(wH) <= uint32(bM) {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[540]))) = bM + h1
	wI = *(*int32)(unsafe.Add(a, _consts[542]))
	wJ = 7
	*(*uint8)(unsafe.Add(a, uint32(wI+int32(uint32(bM)>>4)))) = uint8(wJ)
	bN = bM
b4:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[434]))) = base.F64_convert_i32_u(bN)
	wL = 0
	wM = *(*int32)(unsafe.Add(a, _consts[37]))
	bO = wM + bN
	*(*uint16)(unsafe.Add(a, uint32(bO)+2)) = uint16(wG)
	*(*uint16)(unsafe.Add(a, uint32(bO))) = uint16(wL)
	*(*int64)(unsafe.Add(a, uint32(bO)+4)) = 65536
	h2 = bN + 16
	h3 = 2147483647
	if uint32(h2) < uint32(h3) {
		goto b5
	}
	h4 = h3
b6:
	*(*int32)(unsafe.Add(a, uint32(bO)+12)) = h4
	pn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[251]))) = pn
	po = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[250]))) = po
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[466]))) = po
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[467]))) = pn
	wN = 2
	h5 = int32(*(*uint8)(unsafe.Add(a, _consts[594])))
	h6 = int32(*(*uint16)(unsafe.Add(a, uint32(h5<<1)+uint32(_consts[539]))))
	dT = h5 * 12
	bP = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[540])))
	wO = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[541])))
	if uint32(wO) <= uint32(bP) {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[540]))) = bP + h6
	wP = *(*int32)(unsafe.Add(a, _consts[542]))
	wQ = 7
	*(*uint8)(unsafe.Add(a, uint32(wP+int32(uint32(bP)>>4)))) = uint8(wQ)
	bQ = bP
b8:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[434]))) = base.F64_convert_i32_u(bQ)
	wS = 0
	wT = *(*int32)(unsafe.Add(a, _consts[37]))
	bR = wT + bQ
	*(*uint16)(unsafe.Add(a, uint32(bR)+2)) = uint16(wN)
	*(*uint16)(unsafe.Add(a, uint32(bR))) = uint16(wS)
	*(*int64)(unsafe.Add(a, uint32(bR)+4)) = 65536
	h7 = bQ + 16
	h8 = 2147483647
	if uint32(h7) < uint32(h8) {
		goto b9
	}
	h9 = h8
ca:
	*(*int32)(unsafe.Add(a, uint32(bR)+12)) = h9
	pp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[469]))) = pp
	pq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[468]))) = pq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[472]))) = pq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[473]))) = pp
	wU = 2
	ia = int32(*(*uint8)(unsafe.Add(a, _consts[594])))
	ib = int32(*(*uint16)(unsafe.Add(a, uint32(ia<<1)+uint32(_consts[539]))))
	dU = ia * 12
	bS = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[540])))
	wV = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[541])))
	if uint32(wV) <= uint32(bS) {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[540]))) = bS + ib
	wW = *(*int32)(unsafe.Add(a, _consts[542]))
	wX = 7
	*(*uint8)(unsafe.Add(a, uint32(wW+int32(uint32(bS)>>4)))) = uint8(wX)
	bT = bS
cc:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[434]))) = base.F64_convert_i32_u(bT)
	wZ = 0
	w0 = *(*int32)(unsafe.Add(a, _consts[37]))
	bU = w0 + bT
	*(*uint16)(unsafe.Add(a, uint32(bU)+2)) = uint16(wU)
	*(*uint16)(unsafe.Add(a, uint32(bU))) = uint16(wZ)
	*(*int64)(unsafe.Add(a, uint32(bU)+4)) = 65536
	ic = bT + 16
	id = 2147483647
	if uint32(ic) < uint32(id) {
		goto cd
	}
	ie = id
ce:
	*(*int32)(unsafe.Add(a, uint32(bU)+12)) = ie
	pr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[475]))) = pr
	ps = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[474]))) = ps
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[454]))) = ps
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[455]))) = pr
	w1 = 2
	ig = int32(*(*uint8)(unsafe.Add(a, _consts[594])))
	ih = int32(*(*uint16)(unsafe.Add(a, uint32(ig<<1)+uint32(_consts[539]))))
	dV = ig * 12
	bV = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[540])))
	w2 = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[541])))
	if uint32(w2) <= uint32(bV) {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[540]))) = bV + ih
	w3 = *(*int32)(unsafe.Add(a, _consts[542]))
	w4 = 7
	*(*uint8)(unsafe.Add(a, uint32(w3+int32(uint32(bV)>>4)))) = uint8(w4)
	bW = bV
cg:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[434]))) = base.F64_convert_i32_u(bW)
	w6 = 0
	w7 = *(*int32)(unsafe.Add(a, _consts[37]))
	bX = w7 + bW
	*(*uint16)(unsafe.Add(a, uint32(bX)+2)) = uint16(w1)
	*(*uint16)(unsafe.Add(a, uint32(bX))) = uint16(w6)
	*(*int64)(unsafe.Add(a, uint32(bX)+4)) = 65536
	ii = bW + 16
	ij = 2147483647
	if uint32(ii) < uint32(ij) {
		goto ch
	}
	ik = ij
ci:
	*(*int32)(unsafe.Add(a, uint32(bX)+12)) = ik
	pt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[459]))) = pt
	pu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[458]))) = pu
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[460]))) = pu
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[461]))) = pt
	w8 = 2
	il = int32(*(*uint8)(unsafe.Add(a, _consts[594])))
	im = int32(*(*uint16)(unsafe.Add(a, uint32(il<<1)+uint32(_consts[539]))))
	dW = il * 12
	bY = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[540])))
	w9 = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[541])))
	if uint32(w9) <= uint32(bY) {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[540]))) = bY + im
	xa = *(*int32)(unsafe.Add(a, _consts[542]))
	xb = 7
	*(*uint8)(unsafe.Add(a, uint32(xa+int32(uint32(bY)>>4)))) = uint8(xb)
	bZ = bY
ck:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[434]))) = base.F64_convert_i32_u(bZ)
	xd = 0
	xe = *(*int32)(unsafe.Add(a, _consts[37]))
	b0 = xe + bZ
	*(*uint16)(unsafe.Add(a, uint32(b0)+2)) = uint16(w8)
	*(*uint16)(unsafe.Add(a, uint32(b0))) = uint16(xd)
	*(*int64)(unsafe.Add(a, uint32(b0)+4)) = 65536
	in = bZ + 16
	io = 2147483647
	if uint32(in) < uint32(io) {
		goto cl
	}
	ip = io
cm:
	*(*int32)(unsafe.Add(a, uint32(b0)+12)) = ip
	pv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[463]))) = pv
	pw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[462]))) = pw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[254]))) = pw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[255]))) = pv
	xf = 3
	iq = int32(*(*uint8)(unsafe.Add(a, _consts[837])))
	ir = int32(*(*uint16)(unsafe.Add(a, uint32(iq<<1)+uint32(_consts[539]))))
	dX = iq * 12
	b1 = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[540])))
	xg = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[541])))
	if uint32(xg) <= uint32(b1) {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[540]))) = b1 + ir
	xh = *(*int32)(unsafe.Add(a, _consts[542]))
	xi = 7
	*(*uint8)(unsafe.Add(a, uint32(xh+int32(uint32(b1)>>4)))) = uint8(xi)
	b2 = b1
co:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[434]))) = base.F64_convert_i32_u(b2)
	xk = 0
	xl = *(*int32)(unsafe.Add(a, _consts[37]))
	b3 = xl + b2
	*(*uint16)(unsafe.Add(a, uint32(b3)+2)) = uint16(xf)
	*(*uint16)(unsafe.Add(a, uint32(b3))) = uint16(xk)
	*(*int64)(unsafe.Add(a, uint32(b3)+4)) = 65536
	is = b2 + 16
	it = 2147483647
	if uint32(is) < uint32(it) {
		goto cp
	}
	iu = it
cq:
	*(*int32)(unsafe.Add(a, uint32(b3)+12)) = iu
	JI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[256]))) = JI
	JJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[257]))) = JJ
	KT = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[256])))
	J = e + base.I32_trunc_sat_f64_u(KT)
	KU = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[454])))
	*(*float64)(unsafe.Add(a, uint32(J)+24)) = KU
	JK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[455])))
	*(*uint8)(unsafe.Add(a, uint32(J)+16)) = uint8(JK)
	KV = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[460])))
	*(*float64)(unsafe.Add(a, uint32(J)+32)) = KV
	JL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[461])))
	*(*uint8)(unsafe.Add(a, uint32(J)+17)) = uint8(JL)
	KW = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[254])))
	*(*float64)(unsafe.Add(a, uint32(J)+40)) = KW
	JM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[255])))
	*(*uint8)(unsafe.Add(a, uint32(J)+18)) = uint8(JM)
	xm = 3
	*(*uint16)(unsafe.Add(a, uint32(J))) = uint16(xm)
	iv = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[859])))
	if iv != 0 {
		goto cr
	}
	xn = 0
	xo = m.G0
	K = xo - 32
	m.G0 = K
	xp = *(*int32)(unsafe.Add(a, _consts[37]))
	aJ = *(*int32)(unsafe.Add(a, uint32(xp)+uint32(_consts[860])))
	dY = Fn1828(m, aJ, aJ)
	a = m.M
	iw = aJ << 3
	if iw == xn {
		goto cs
	}
	dZ = *(*int32)(unsafe.Add(a, _consts[37]))
	xq = *(*int32)(unsafe.Add(a, uint32(dZ+dY)+4))
	base.MemoryCopy(m, dZ+xq, dZ+98912, iw)
cs:
	if aJ < 1 {
		goto ct
	}
	xr = 0
	xs = *(*int32)(unsafe.Add(a, _consts[37]))
	d0 = 98912
	d1 = xr
	d2 = xs
cu:
	px = *(*int64)(unsafe.Add(a, uint32(d2+d0)))
	if px&-8796093022208 != -1618481116086272 {
		ix = d2
		goto cv
	}
	xt = Fn1837(m, base.I32_wrap_i64(px))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(K)+16)) = base.F64_convert_i32_u(xt)
	py = 72
	*(*int64)(unsafe.Add(a, uint32(K)+24)) = py
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = py
	JN = *(*int64)(unsafe.Add(a, uint32(K)+16))
	*(*int64)(unsafe.Add(a, uint32(K))) = JN
	Fn1834(m, dY, d1, K)
	a = m.M
	xu = *(*int32)(unsafe.Add(a, _consts[37]))
	ix = xu
cv:
	iy = d1 + 1
	if aJ != iy {
		d0 = d0 + 8
		d1 = iy
		d2 = ix
		goto cu
	}
ct:
	m.G0 = K + 32
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[318]))) = base.F64_convert_i32_u(dY)
	pz = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319]))) = pz
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = pz
	JO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[256])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = JO
	JP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[257])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = JP
	JQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[318])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = JQ
	Fn721(m, b+6784, b+112, 1061976, b+96)
	a = m.M
	xv = m.ExcPending
	if xv != 0 {
		goto a
	}
cw:
	JR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[257])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = JR
	JS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[256])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = JS
	xw = 2
	iz = int32(*(*uint8)(unsafe.Add(a, _consts[594])))
	iA = int32(*(*uint16)(unsafe.Add(a, uint32(iz<<1)+uint32(_consts[539]))))
	d3 = iz * 12
	b4 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[540])))
	xx = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[541])))
	if uint32(xx) <= uint32(b4) {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[540]))) = b4 + iA
	xy = *(*int32)(unsafe.Add(a, _consts[542]))
	xz = 7
	*(*uint8)(unsafe.Add(a, uint32(xy+int32(uint32(b4)>>4)))) = uint8(xz)
	b5 = b4
cy:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[434]))) = base.F64_convert_i32_u(b5)
	xB = 0
	xC = *(*int32)(unsafe.Add(a, _consts[37]))
	b6 = xC + b5
	*(*uint16)(unsafe.Add(a, uint32(b6)+2)) = uint16(xw)
	*(*uint16)(unsafe.Add(a, uint32(b6))) = uint16(xB)
	*(*int64)(unsafe.Add(a, uint32(b6)+4)) = 65536
	iB = b5 + 16
	iC = 2147483647
	if uint32(iB) < uint32(iC) {
		goto cz
	}
	iD = iC
cA:
	*(*int32)(unsafe.Add(a, uint32(b6)+12)) = iD
	pA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = pA
	pB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = pB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = pB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = pA
	xD = 2
	iE = int32(*(*uint8)(unsafe.Add(a, _consts[594])))
	iF = int32(*(*uint16)(unsafe.Add(a, uint32(iE<<1)+uint32(_consts[539]))))
	d4 = iE * 12
	b7 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[540])))
	xE = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[541])))
	if uint32(xE) <= uint32(b7) {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[540]))) = b7 + iF
	xF = *(*int32)(unsafe.Add(a, _consts[542]))
	xG = 7
	*(*uint8)(unsafe.Add(a, uint32(xF+int32(uint32(b7)>>4)))) = uint8(xG)
	b8 = b7
cC:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[434]))) = base.F64_convert_i32_u(b8)
	xI = 0
	xJ = *(*int32)(unsafe.Add(a, _consts[37]))
	b9 = xJ + b8
	*(*uint16)(unsafe.Add(a, uint32(b9)+2)) = uint16(xD)
	*(*uint16)(unsafe.Add(a, uint32(b9))) = uint16(xI)
	*(*int64)(unsafe.Add(a, uint32(b9)+4)) = 65536
	iG = b8 + 16
	iH = 2147483647
	if uint32(iG) < uint32(iH) {
		goto cD
	}
	iI = iH
cE:
	*(*int32)(unsafe.Add(a, uint32(b9)+12)) = iI
	pC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = pC
	pD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = pD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = pD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = pC
	xK = 5
	iJ = int32(*(*uint8)(unsafe.Add(a, _consts[861])))
	iK = int32(*(*uint16)(unsafe.Add(a, uint32(iJ<<1)+uint32(_consts[539]))))
	d5 = iJ * 12
	ca = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[540])))
	xL = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[541])))
	if uint32(xL) <= uint32(ca) {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[540]))) = ca + iK
	xM = *(*int32)(unsafe.Add(a, _consts[542]))
	xN = 7
	*(*uint8)(unsafe.Add(a, uint32(xM+int32(uint32(ca)>>4)))) = uint8(xN)
	cb = ca
cG:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[434]))) = base.F64_convert_i32_u(cb)
	xP = 0
	xQ = *(*int32)(unsafe.Add(a, _consts[37]))
	cc = xQ + cb
	*(*uint16)(unsafe.Add(a, uint32(cc)+2)) = uint16(xK)
	*(*uint16)(unsafe.Add(a, uint32(cc))) = uint16(xP)
	*(*int64)(unsafe.Add(a, uint32(cc)+4)) = 65536
	iL = cb + 16
	iM = 2147483647
	if uint32(iL) < uint32(iM) {
		goto cH
	}
	iN = iM
cI:
	*(*int32)(unsafe.Add(a, uint32(cc)+12)) = iN
	JT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[428]))) = JT
	JU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429]))) = JU
	KX = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[428])))
	f = e + base.I32_trunc_sat_f64_u(KX)
	KY = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[466])))
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = KY
	JV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[467])))
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(JV)
	KZ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[472])))
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = KZ
	JW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[473])))
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(JW)
	K0 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = K0
	JX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(JX)
	K1 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	*(*float64)(unsafe.Add(a, uint32(f)+48)) = K1
	JY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(JY)
	K2 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*float64)(unsafe.Add(a, uint32(f)+56)) = K2
	JZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(JZ)
	xR = 5
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(xR)
	iO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[862])))
	if iO != 0 {
		goto cJ
	}
	xS = 0
	xT = m.G0
	L = xT - 32
	m.G0 = L
	xU = *(*int32)(unsafe.Add(a, _consts[37]))
	aK = *(*int32)(unsafe.Add(a, uint32(xU)+uint32(_consts[863])))
	d6 = Fn1828(m, aK, aK)
	a = m.M
	iP = aK << 3
	if iP == xS {
		goto cK
	}
	d7 = *(*int32)(unsafe.Add(a, _consts[37]))
	xV = *(*int32)(unsafe.Add(a, uint32(d7+d6)+4))
	base.MemoryCopy(m, d7+xV, d7+98952, iP)
cK:
	if aK < 1 {
		goto cL
	}
	xW = 0
	xX = *(*int32)(unsafe.Add(a, _consts[37]))
	d8 = 98952
	d9 = xW
	ea = xX
cM:
	pE = *(*int64)(unsafe.Add(a, uint32(ea+d8)))
	if pE&-8796093022208 != -1618481116086272 {
		iQ = ea
		goto cN
	}
	xY = Fn1837(m, base.I32_wrap_i64(pE))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(L)+16)) = base.F64_convert_i32_u(xY)
	pF = 72
	*(*int64)(unsafe.Add(a, uint32(L)+24)) = pF
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = pF
	J0 = *(*int64)(unsafe.Add(a, uint32(L)+16))
	*(*int64)(unsafe.Add(a, uint32(L))) = J0
	Fn1834(m, d6, d9, L)
	a = m.M
	xZ = *(*int32)(unsafe.Add(a, _consts[37]))
	iQ = xZ
cN:
	iR = d9 + 1
	if aK != iR {
		d8 = d8 + 8
		d9 = iR
		ea = iQ
		goto cM
	}
cL:
	m.G0 = L + 32
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[320]))) = base.F64_convert_i32_u(d6)
	pG = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[321]))) = pG
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = pG
	J1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[428])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = J1
	J2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = J2
	J3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = J3
	Fn721(m, b+6784, b+80, 1062048, b+64)
	a = m.M
	x0 = m.ExcPending
	if x0 != 0 {
		goto a
	}
cO:
	J4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429])))
	K3 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[428])))
	iS = int32(*(*uint8)(unsafe.Add(a, _consts[837])))
	iT = int32(*(*uint16)(unsafe.Add(a, uint32(iS<<1)+uint32(_consts[539]))))
	eb = iS * 12
	cd = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[540])))
	x1 = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[541])))
	if uint32(x1) <= uint32(cd) {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[540]))) = cd + iT
	x2 = *(*int32)(unsafe.Add(a, _consts[542]))
	x3 = 72
	*(*uint8)(unsafe.Add(a, uint32(x2+int32(uint32(cd)>>4)))) = uint8(x3)
	aL = cd
cQ:
	x5 = 0
	iU = *(*int32)(unsafe.Add(a, _consts[37]))
	ce = iU + aL
	*(*int32)(unsafe.Add(a, uint32(ce)+12)) = x5
	*(*int32)(unsafe.Add(a, uint32(ce)+8)) = 4
	iV = aL + 16
	*(*int32)(unsafe.Add(a, uint32(ce)+4)) = iV
	*(*int32)(unsafe.Add(a, uint32(ce))) = 0
	base.MemoryFill(m, iU+iV, int32(0), int32(32))
	iW = 0
	*(*int32)(unsafe.Add(a, uint32(e+aL))) = iW
	iX = int32(*(*uint8)(unsafe.Add(a, _consts[837])))
	iY = int32(*(*uint16)(unsafe.Add(a, uint32(iX<<1)+uint32(_consts[539]))))
	ec = iX * 12
	cf = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[540])))
	x6 = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[541])))
	if uint32(x6) <= uint32(cf) {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[540]))) = cf + iY
	x7 = *(*int32)(unsafe.Add(a, _consts[542]))
	x8 = 72
	*(*uint8)(unsafe.Add(a, uint32(x7+int32(uint32(cf)>>4)))) = uint8(x8)
	aM = cf
cS:
	ya = 0
	iZ = *(*int32)(unsafe.Add(a, _consts[37]))
	cg = iZ + aM
	*(*int32)(unsafe.Add(a, uint32(cg)+12)) = ya
	*(*int32)(unsafe.Add(a, uint32(cg)+8)) = 4
	i0 = aM + 16
	*(*int32)(unsafe.Add(a, uint32(cg)+4)) = i0
	*(*int32)(unsafe.Add(a, uint32(cg))) = iW
	base.MemoryFill(m, iZ+i0, int32(0), int32(32))
	i1 = 0
	*(*int32)(unsafe.Add(a, uint32(e+aM))) = i1
	i2 = int32(*(*uint8)(unsafe.Add(a, _consts[837])))
	i3 = int32(*(*uint16)(unsafe.Add(a, uint32(i2<<1)+uint32(_consts[539]))))
	ed = i2 * 12
	ch = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[540])))
	yb = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[541])))
	if uint32(yb) <= uint32(ch) {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[540]))) = ch + i3
	yc = *(*int32)(unsafe.Add(a, _consts[542]))
	yd = 72
	*(*uint8)(unsafe.Add(a, uint32(yc+int32(uint32(ch)>>4)))) = uint8(yd)
	aN = ch
cU:
	yf = 0
	i4 = *(*int32)(unsafe.Add(a, _consts[37]))
	ci = i4 + aN
	*(*int32)(unsafe.Add(a, uint32(ci)+12)) = yf
	*(*int32)(unsafe.Add(a, uint32(ci)+8)) = 4
	i5 = aN + 16
	*(*int32)(unsafe.Add(a, uint32(ci)+4)) = i5
	*(*int32)(unsafe.Add(a, uint32(ci))) = i1
	base.MemoryFill(m, i4+i5, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(e+aN))) = 0
	K4 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[480])))
	J5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[481])))
	yg = 2
	i6 = int32(*(*uint8)(unsafe.Add(a, _consts[594])))
	i7 = int32(*(*uint16)(unsafe.Add(a, uint32(i6<<1)+uint32(_consts[539]))))
	ee = i6 * 12
	cj = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[540])))
	yh = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[541])))
	if uint32(yh) <= uint32(cj) {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[540]))) = cj + i7
	yi = *(*int32)(unsafe.Add(a, _consts[542]))
	yj = 7
	*(*uint8)(unsafe.Add(a, uint32(yi+int32(uint32(cj)>>4)))) = uint8(yj)
	ck = cj
cW:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[431]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[430]))) = base.F64_convert_i32_u(ck)
	yl = 0
	ym = *(*int32)(unsafe.Add(a, _consts[37]))
	cl = ym + ck
	*(*uint16)(unsafe.Add(a, uint32(cl)+2)) = uint16(yg)
	*(*uint16)(unsafe.Add(a, uint32(cl))) = uint16(yl)
	*(*int64)(unsafe.Add(a, uint32(cl)+4)) = 65536
	i8 = ck + 16
	i9 = 2147483647
	if uint32(i8) < uint32(i9) {
		goto cX
	}
	ja = i9
cY:
	*(*int32)(unsafe.Add(a, uint32(cl)+12)) = ja
	p1 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[430])))
	aO = e + base.I32_trunc_sat_f64_u(p1)
	pH = 0
	*(*int64)(unsafe.Add(a, uint32(aO)+24)) = pH
	yn = 0
	*(*uint16)(unsafe.Add(a, uint32(aO)+16)) = uint16(yn)
	*(*int64)(unsafe.Add(a, uint32(aO)+32)) = pH
	yo = 2
	*(*uint16)(unsafe.Add(a, uint32(aO))) = uint16(yo)
	jb = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[864])))
	if jb != 0 {
		goto cZ
	}
	yp = 0
	yq = m.G0
	N = yq - 32
	m.G0 = N
	yr = *(*int32)(unsafe.Add(a, _consts[37]))
	aP = *(*int32)(unsafe.Add(a, uint32(yr)+uint32(_consts[865])))
	ef = Fn1828(m, aP, aP)
	a = m.M
	jc = aP << 3
	if jc == yp {
		goto c0
	}
	eg = *(*int32)(unsafe.Add(a, _consts[37]))
	ys = *(*int32)(unsafe.Add(a, uint32(eg+ef)+4))
	base.MemoryCopy(m, eg+ys, eg+99008, jc)
c0:
	if aP < 1 {
		goto c1
	}
	yt = 0
	yu = *(*int32)(unsafe.Add(a, _consts[37]))
	eh = 99008
	ei = yt
	ej = yu
c2:
	pI = *(*int64)(unsafe.Add(a, uint32(ej+eh)))
	if pI&-8796093022208 != -1618481116086272 {
		jd = ej
		goto c3
	}
	yv = Fn1837(m, base.I32_wrap_i64(pI))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(N)+16)) = base.F64_convert_i32_u(yv)
	pJ = 72
	*(*int64)(unsafe.Add(a, uint32(N)+24)) = pJ
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = pJ
	J6 = *(*int64)(unsafe.Add(a, uint32(N)+16))
	*(*int64)(unsafe.Add(a, uint32(N))) = J6
	Fn1834(m, ef, ei, N)
	a = m.M
	yw = *(*int32)(unsafe.Add(a, _consts[37]))
	jd = yw
c3:
	je = ei + 1
	if aP != je {
		eh = eh + 8
		ei = je
		ej = jd
		goto c2
	}
c1:
	m.G0 = N + 32
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[324]))) = base.F64_convert_i32_u(ef)
	pK = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[325]))) = pK
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = pK
	J7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[430])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = J7
	J8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[431])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = J8
	J9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[324])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = J9
	Fn721(m, b+6784, b+48, 1062120, b+32)
	a = m.M
	yx = m.ExcPending
	if yx != 0 {
		goto a
	}
c4:
	Ka = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	K5 = *(*float64)(unsafe.Add(a, uint32(l3)))
	Kb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[431])))
	yy = 32
	jf = int32(*(*uint8)(unsafe.Add(a, _consts[866])))
	jg = int32(*(*uint16)(unsafe.Add(a, uint32(jf<<1)+uint32(_consts[539]))))
	ek = jf * 12
	cm = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[540])))
	yz = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[541])))
	if uint32(yz) <= uint32(cm) {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[540]))) = cm + jg
	yA = *(*int32)(unsafe.Add(a, _consts[542]))
	yB = 7
	*(*uint8)(unsafe.Add(a, uint32(yA+int32(uint32(cm)>>4)))) = uint8(yB)
	cn = cm
c6:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(cn)
	yD = 0
	yE = *(*int32)(unsafe.Add(a, _consts[37]))
	co = yE + cn
	*(*uint16)(unsafe.Add(a, uint32(co)+2)) = uint16(yy)
	*(*uint16)(unsafe.Add(a, uint32(co))) = uint16(yD)
	*(*int64)(unsafe.Add(a, uint32(co)+4)) = 65536
	jh = cn + 16
	ji = 2147483647
	if uint32(jh) < uint32(ji) {
		goto c7
	}
	jj = ji
c8:
	*(*int32)(unsafe.Add(a, uint32(co)+12)) = jj
	K6 = *(*float64)(unsafe.Add(a, uint32(l0)))
	d = e + base.I32_trunc_sat_f64_u(K6)
	K7 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[496])))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = K7
	Kc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[497])))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(Kc)
	K8 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[486])))
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = K8
	Kd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[487])))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = eW
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(Kd)
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = 4681508305326047232
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(eT)
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = 4681528646291161088
	yF = 50115
	*(*uint16)(unsafe.Add(a, uint32(d)+19)) = uint16(yF)
	K9 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[242])))
	*(*float64)(unsafe.Add(a, uint32(d)+64)) = K9
	Ke = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[243])))
	cL = 0
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = cL
	*(*uint8)(unsafe.Add(a, uint32(d)+21)) = uint8(Ke)
	jk = 7
	*(*uint8)(unsafe.Add(a, uint32(d)+22)) = uint8(jk)
	La = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[244])))
	*(*float64)(unsafe.Add(a, uint32(d)+80)) = La
	Kf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[245])))
	*(*float64)(unsafe.Add(a, uint32(d)+96)) = p0
	*(*uint8)(unsafe.Add(a, uint32(d)+23)) = uint8(Kf)
	*(*int64)(unsafe.Add(a, uint32(d)+104)) = cL
	jl = 72
	*(*uint16)(unsafe.Add(a, uint32(d)+88)) = uint16(jl)
	*(*int64)(unsafe.Add(a, uint32(d)+112)) = cL
	*(*float64)(unsafe.Add(a, uint32(d)+120)) = K3
	*(*uint8)(unsafe.Add(a, uint32(d)+90)) = uint8(jk)
	*(*float64)(unsafe.Add(a, uint32(d)+128)) = base.F64_convert_i32_u(aL)
	*(*uint8)(unsafe.Add(a, uint32(d)+91)) = uint8(J4)
	*(*float64)(unsafe.Add(a, uint32(d)+136)) = base.F64_convert_i32_u(aM)
	*(*uint8)(unsafe.Add(a, uint32(d)+92)) = uint8(jl)
	*(*float64)(unsafe.Add(a, uint32(d)+144)) = base.F64_convert_i32_u(aN)
	*(*float64)(unsafe.Add(a, uint32(d)+152)) = Ko
	yG = 18504
	*(*uint16)(unsafe.Add(a, uint32(d)+93)) = uint16(yG)
	*(*float64)(unsafe.Add(a, uint32(d)+168)) = Kp
	*(*uint8)(unsafe.Add(a, uint32(d)+95)) = uint8(Ac)
	*(*float64)(unsafe.Add(a, uint32(d)+176)) = Kq
	*(*uint8)(unsafe.Add(a, uint32(d)+160)) = uint8(Ad)
	*(*float64)(unsafe.Add(a, uint32(d)+184)) = Kr
	*(*uint8)(unsafe.Add(a, uint32(d)+161)) = uint8(Ae)
	*(*float64)(unsafe.Add(a, uint32(d)+192)) = K4
	*(*uint8)(unsafe.Add(a, uint32(d)+162)) = uint8(Af)
	*(*float64)(unsafe.Add(a, uint32(d)+200)) = Ks
	*(*uint8)(unsafe.Add(a, uint32(d)+163)) = uint8(J5)
	*(*float64)(unsafe.Add(a, uint32(d)+208)) = Kt
	*(*uint8)(unsafe.Add(a, uint32(d)+164)) = uint8(Ag)
	*(*float64)(unsafe.Add(a, uint32(d)+216)) = pR
	*(*uint8)(unsafe.Add(a, uint32(d)+165)) = uint8(Ah)
	*(*float64)(unsafe.Add(a, uint32(d)+224)) = p1
	*(*uint8)(unsafe.Add(a, uint32(d)+166)) = uint8(AA)
	*(*int64)(unsafe.Add(a, uint32(d)+240)) = cL
	*(*uint8)(unsafe.Add(a, uint32(d)+167)) = uint8(Kb)
	*(*float64)(unsafe.Add(a, uint32(d)+248)) = K5
	yH = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+232)) = uint8(yH)
	*(*uint8)(unsafe.Add(a, uint32(d)+233)) = uint8(Ka)
	yI = 26
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(yI)
	jm = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[867])))
	if jm != 0 {
		goto c9
	}
	yJ = 0
	yK = m.G0
	O = yK - 32
	m.G0 = O
	yL = *(*int32)(unsafe.Add(a, _consts[37]))
	aQ = *(*int32)(unsafe.Add(a, uint32(yL)+uint32(_consts[868])))
	el = Fn1828(m, aQ, aQ)
	a = m.M
	jn = aQ << 3
	if jn == yJ {
		goto da
	}
	em = *(*int32)(unsafe.Add(a, _consts[37]))
	yM = *(*int32)(unsafe.Add(a, uint32(em+el)+4))
	base.MemoryCopy(m, em+yM, em+99072, jn)
da:
	if aQ < 1 {
		goto db
	}
	yN = 0
	yO = *(*int32)(unsafe.Add(a, _consts[37]))
	en = 99072
	eo = yN
	ep = yO
dc:
	pL = *(*int64)(unsafe.Add(a, uint32(ep+en)))
	if pL&-8796093022208 != -1618481116086272 {
		jo = ep
		goto dd
	}
	yP = Fn1837(m, base.I32_wrap_i64(pL))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(O)+16)) = base.F64_convert_i32_u(yP)
	pM = 72
	*(*int64)(unsafe.Add(a, uint32(O)+24)) = pM
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = pM
	Kg = *(*int64)(unsafe.Add(a, uint32(O)+16))
	*(*int64)(unsafe.Add(a, uint32(O))) = Kg
	Fn1834(m, el, eo, O)
	a = m.M
	yQ = *(*int32)(unsafe.Add(a, _consts[37]))
	jo = yQ
dd:
	jp = eo + 1
	if aQ != jp {
		en = en + 8
		eo = jp
		ep = jo
		goto dc
	}
db:
	m.G0 = O + 32
	pN = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[327]))) = pN
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[326]))) = base.F64_convert_i32_u(el)
	Kh = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Kh
	Ki = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Ki
	Kj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[326])))
	*(*int64)(unsafe.Add(a, uint32(b))) = Kj
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = pN
	Fn721(m, b+6784, b+16, 1062192, b)
	a = m.M
	yR = m.ExcPending
	if yR != 0 {
		goto a
	}
de:
	m.G0 = b + 9456
	return
a:
	return
aZ:
	qa = Fn1760(m, eY, 72)
	a = m.M
	aw = qa
	goto a0
a1:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[497]))) = 2
	e1 = base.I32_trunc_sat_f64_u(eV)
	if e1 != 0 {
		goto df
	}
	pO = float64(0)
dg:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[496]))) = pO
	if e1 == 0 {
		goto J
	}
	goto a2
df:
	pO = float64(1)
	goto dg
a3:
	e2 = int32(*(*uint8)(unsafe.Add(a, _consts[856])))
	e3 = 72
	e4 = int32(*(*uint16)(unsafe.Add(a, uint32(e2<<1)+uint32(_consts[539]))))
	cO = e2 * 12
	aW = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[540])))
	qi = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[541])))
	if uint32(qi) <= uint32(aW) {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[540]))) = aW + e4
	qj = *(*int32)(unsafe.Add(a, _consts[542]))
	*(*uint8)(unsafe.Add(a, uint32(qj+int32(uint32(aW)>>4)))) = uint8(e3)
	aX = aW
di:
	aY = e + aX
	*(*int64)(unsafe.Add(a, uint32(aY)+16)) = -536561674256144
	*(*int64)(unsafe.Add(a, uint32(aY)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = aX + 16
	*(*int32)(unsafe.Add(a, uint32(aY))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[442]))) = base.F64_convert_i32_u(aX)
	jC = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[443]))) = jC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[637]))) = jC
	y6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[498])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[632]))) = y6
	y7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[499])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[631]))) = y7
	y8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[442])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638]))) = y8
	Fn804(m, b+6784, b+5216, b+5200)
	a = m.M
	ql = m.ExcPending
	if ql != 0 {
		goto a
	}
	y9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[487]))) = y9
	za = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[486]))) = za
	goto a4
dh:
	qk = Fn1760(m, e4, e3)
	a = m.M
	aX = qk
	goto di
a5:
	cQ = base.I32_wrap_i64(eq)
	if cQ < 6 {
		goto g
	}
	if base.B2i32(cQ == 7)&base.B2i32(base.I32_trunc_sat_f64_u(eV) == 0) != 0 {
		goto g
	}
	if cQ|128 == 195 {
		goto g
	}
	jQ = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[412]))) = jQ
	jR = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[413]))) = jR
	zv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[502])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[654]))) = zv
	zw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[503])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[655]))) = zw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = jQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = jR
	Fn795(m, b+6784, b+4928, b+4912)
	a = m.M
	qt = m.ExcPending
	if qt != 0 {
		goto a
	}
	zx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[493]))) = zx
	zy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[492]))) = zy
dj:
	jS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[416]))) = jS
	jT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[417]))) = jT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = jS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = jT
	zB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[492])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[663]))) = zB
	zC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[664]))) = zC
	Fn740(m, b+6784, b+4896, b+4880)
	a = m.M
	qu = m.ExcPending
	if qu != 0 {
		goto a
	}
	jU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[243]))) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[242]))) = jV
	jW = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[245]))) = jW
	pQ = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[244]))) = pQ
	a0 = e + l1
	jX = int64(*(*uint8)(unsafe.Add(a, uint32(a0)+272)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[251]))) = jW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249]))) = jX
	Km = *(*float64)(unsafe.Add(a, uint32(a0)+264))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[248]))) = Km
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[250]))) = pQ
	jY = int64(*(*uint8)(unsafe.Add(a, uint32(a0)+288)))
	Kn = *(*float64)(unsafe.Add(a, uint32(a0)+280))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[466]))) = Kn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[467]))) = jY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[666]))) = jV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[667]))) = jU
	zD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[670]))) = zD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[671]))) = jX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[669]))) = jY
	zE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[466])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[668]))) = zE
	Fn1171(m, b+7168, b+4864, b+4848, b+4832)
	a = m.M
	qv = m.ExcPending
	if qv != 0 {
		goto a
	}
	e5 = int32(*(*uint8)(unsafe.Add(a, _consts[594])))
	e6 = 72
	e7 = int32(*(*uint16)(unsafe.Add(a, uint32(e5<<1)+uint32(_consts[539]))))
	cR = e5 * 12
	a1 = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[540])))
	qw = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[541])))
	if uint32(qw) <= uint32(a1) {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[540]))) = a1 + e7
	qx = *(*int32)(unsafe.Add(a, _consts[542]))
	*(*uint8)(unsafe.Add(a, uint32(qx+int32(uint32(a1)>>4)))) = uint8(e6)
	ax = a1
dl:
	ag = e + ax
	*(*int64)(unsafe.Add(a, uint32(ag)+16)) = -536561674272240
	jZ = 3
	*(*int64)(unsafe.Add(a, uint32(ag)+8)) = jZ
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = ax + 16
	*(*int32)(unsafe.Add(a, uint32(ag))) = 1
	zF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[469])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[699]))) = zF
	zG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[468])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[700]))) = zG
	i = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[700])))
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[699])))
	j1 = j0 + -1
	if uint64(jZ) < uint64(j1) {
		goto h
	}
	switch base.I32_wrap_i64(j1) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto dm
	}
	j2 = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(j2) {
		goto dn
	}
	j3 = j2
do:
	cq = j3
S:
	qB = *(*int32)(unsafe.Add(a, _consts[37]))
	fb = qB + ax
	*(*int32)(unsafe.Add(a, uint32(fb))) = 2
	if cq == 0 {
		goto dp
	}
	j5 = cq
dq:
	*(*int64)(unsafe.Add(a, uint32(fb+8)+16)) = j5
	*(*int32)(unsafe.Add(a, uint32(ag))) = 3
	*(*int64)(unsafe.Add(a, uint32(ag)+32)) = -536561674270200
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[418]))) = base.F64_convert_i32_u(ax)
	j6 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[419]))) = j6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[703]))) = j6
	zH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[498])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[702]))) = zH
	zI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[499])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[701]))) = zI
	zJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[418])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[704]))) = zJ
	Fn804(m, b+6784, b+4800, b+4784)
	a = m.M
	qC = m.ExcPending
	if qC != 0 {
		goto a
	}
	zK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[491]))) = zK
	zL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[490]))) = zL
	goto J
d:
	zh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[503])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[245]))) = zh
	zi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[502])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[244]))) = zi
	goto a6
g:
	zz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[503])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[493]))) = zz
	zA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[502])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[492]))) = zA
	goto dj
dk:
	qy = Fn1760(m, e7, e6)
	a = m.M
	ax = qy
	goto dl
h:
	cq = j0<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto S
dm:
	if base.F64_ge(i, float64(0)) == 0 {
		goto dr
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto h
	}
dr:
	if base.F64_ge(i, float64(2.251799813685248e+15)) == 0 {
		goto T
	}
	if base.F64_lt(i, float64(2.251804108652544e+15)) == 0 {
		goto T
	}
	fa = base.I32_trunc_sat_f64_u(base.F64_add(i, float64(-2.251799813685248e+15)))
ds:
	cq = base.I64_extend_i32_u(fa) | -2212217395085312
	goto S
dn:
	j3 = 9221120237041090560
	goto do
T:
	qz = 0
	e8 = Fn1738(m, qz, 4)
	a = m.M
	qA = *(*int32)(unsafe.Add(a, _consts[37]))
	cS = e8 + qA
	j4 = base.I64_trunc_sat_f64_u(base.F64_abs(i))
	*(*int64)(unsafe.Add(a, uint32(cS)+8)) = j4
	*(*int32)(unsafe.Add(a, uint32(cS))) = base.F64_lt(i, float64(0))
	if uint64(j4) < 4294967296 {
		goto dt
	}
	e9 = 2
du:
	*(*int32)(unsafe.Add(a, uint32(cS)+4)) = e9
	fa = e8
	goto ds
dt:
	e9 = 1
	goto du
dp:
	j5 = -2243003720663040
	goto dq
e:
	zQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[497])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[487]))) = zQ
	zR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[496])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[486]))) = zR
	goto be
f:
	zY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[497])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[487]))) = zY
	zZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[496])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[486]))) = zZ
	goto bp
bf:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[497]))) = aR
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[496]))) = af
	if P < 6 {
		goto f
	}
	if base.B2i32(base.I32_trunc_sat_f64_u(af) == 0)&base.B2i32(P == 7) != 0 {
		goto f
	}
	goto bo
bq:
	ki = 4681510504349302784
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[382]))) = ki
	kj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[383]))) = kj
	z6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191]))) = z6
	z7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[233])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[190]))) = z7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = ki
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = kj
	Fn845(m, b+6784, b+4640, b+4624)
	a = m.M
	rd = m.ExcPending
	if rd != 0 {
		goto a
	}
	z8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[497]))) = z8
	z9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[496]))) = z9
	goto br
bs:
	rt = Fn1760(m, fd, 7)
	a = m.M
	a3 = rt
	goto bt
bu:
	fg = fe
	goto bv
bw:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(fh)
	goto bB
U:
	Fn1758(m, 42, 68032)
	a = m.M
	tR = m.ExcPending
	if tR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dv:
	Fn1758(m, 42, 67216)
	a = m.M
	tQ = m.ExcPending
	if tQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bE:
	AC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[504])))
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = AC
	AD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[505])))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = AD
	Fn1167(m, b+6784, b+4016)
	a = m.M
	rI = m.ExcPending
	if rI != 0 {
		goto a
	}
	AE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[487]))) = AE
	AF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[486]))) = AF
	goto bF
N:
	if a6 != 72 {
		goto dw
	}
	if base.F64_gt(au, float64(-1)) == 0 {
		goto V
	}
	if base.F64_lt(au, float64(4.294967296e+09)) == 0 {
		goto V
	}
	Q = base.I32_trunc_sat_f64_u(au)
dx:
	if 2147483646 < uint32(Q) {
		goto W
	}
	if base.F64_ne(au, base.F64_convert_i32_u(Q)) != 0 {
		goto W
	}
	rL = *(*int32)(unsafe.Add(a, uint32(a5)))
	if uint32(rL) <= uint32(Q) {
		goto i
	}
	rM = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	if uint32(rM) <= uint32(Q) {
		goto i
	}
	rN = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	ab = *(*int64)(unsafe.Add(a, uint32(e+rN+Q<<3)))
	if ab == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(ab) {
		goto dy
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434]))) = ab
j:
	kX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[493]))) = kX
	A4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[492]))) = A4
	if base.I32_wrap_i64(kX) != 0 {
		goto dz
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[761]))) = base.F64_convert_i32_u(cZ)
	kY = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[762]))) = kY
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = kY
	A5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[761])))
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = A5
	Fn1040(m, b+6784, b+3872, Q)
	a = m.M
	rR = m.ExcPending
	if rR != 0 {
		goto a
	}
	A6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[493]))) = A6
	A7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[492]))) = A7
dz:
	A8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[491]))) = A8
	A9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[492])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[490]))) = A9
k:
	Ba = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[491])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[449]))) = Ba
	Bb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[490])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[448]))) = Bb
	cr = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = cr
	rS = 4
	fn = int32(*(*uint8)(unsafe.Add(a, _consts[538])))
	fo = int32(*(*uint16)(unsafe.Add(a, uint32(fn<<1)+uint32(_consts[539]))))
	c0 = fn * 12
	a7 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[540])))
	rT = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[541])))
	if uint32(rT) <= uint32(a7) {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[540]))) = a7 + fo
	rU = *(*int32)(unsafe.Add(a, _consts[542]))
	rV = 7
	*(*uint8)(unsafe.Add(a, uint32(rU+int32(uint32(a7)>>4)))) = uint8(rV)
	a8 = a7
dB:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[434]))) = base.F64_convert_i32_u(a8)
	rX = 0
	rY = *(*int32)(unsafe.Add(a, _consts[37]))
	a9 = rY + a8
	*(*uint16)(unsafe.Add(a, uint32(a9)+2)) = uint16(rS)
	*(*uint16)(unsafe.Add(a, uint32(a9))) = uint16(rX)
	*(*int64)(unsafe.Add(a, uint32(a9)+4)) = 65536
	fp = a8 + 16
	fq = 2147483647
	if uint32(fp) < uint32(fq) {
		goto dC
	}
	fr = fq
dD:
	*(*int32)(unsafe.Add(a, uint32(a9)+12)) = fr
	Bc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[490]))) = Bc
	Bd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[491]))) = Bd
	KB = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[490])))
	R = e + base.I32_trunc_sat_f64_u(KB)
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = 12829635
	*(*int64)(unsafe.Add(a, uint32(R)+32)) = 4679640784826269696
	*(*int64)(unsafe.Add(a, uint32(R)+24)) = 4679651230186733568
	*(*int64)(unsafe.Add(a, uint32(R)+40)) = 4681357122477228032
	*(*int64)(unsafe.Add(a, uint32(R)+48)) = 0
	rZ = 4
	*(*uint16)(unsafe.Add(a, uint32(R))) = uint16(rZ)
	fs = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[869])))
	if fs != 0 {
		goto dE
	}
	r0 = 0
	r1 = m.G0
	F = r1 - 32
	m.G0 = F
	r2 = *(*int32)(unsafe.Add(a, _consts[37]))
	az = *(*int32)(unsafe.Add(a, uint32(r2)+uint32(_consts[870])))
	c1 = Fn1828(m, az, az)
	a = m.M
	ft = az << 3
	if ft == r0 {
		goto dF
	}
	c2 = *(*int32)(unsafe.Add(a, _consts[37]))
	r3 = *(*int32)(unsafe.Add(a, uint32(c2+c1)+4))
	base.MemoryCopy(m, c2+r3, c2+98648, ft)
dF:
	if az < 1 {
		goto dG
	}
	r4 = 0
	r5 = *(*int32)(unsafe.Add(a, _consts[37]))
	c3 = 98648
	c4 = r4
	c5 = r5
dH:
	kZ = *(*int64)(unsafe.Add(a, uint32(c5+c3)))
	if kZ&-8796093022208 != -1618481116086272 {
		fu = c5
		goto dI
	}
	r6 = Fn1837(m, base.I32_wrap_i64(kZ))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(F)+16)) = base.F64_convert_i32_u(r6)
	k0 = 72
	*(*int64)(unsafe.Add(a, uint32(F)+24)) = k0
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = k0
	Be = *(*int64)(unsafe.Add(a, uint32(F)+16))
	*(*int64)(unsafe.Add(a, uint32(F))) = Be
	Fn1834(m, c1, c4, F)
	a = m.M
	r7 = *(*int32)(unsafe.Add(a, _consts[37]))
	fu = r7
dI:
	fv = c4 + 1
	if az != fv {
		c3 = c3 + 8
		c4 = fv
		c5 = fu
		goto dH
	}
dG:
	m.G0 = F + 32
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[764]))) = base.F64_convert_i32_u(c1)
	k1 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[765]))) = k1
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = k1
	Bf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[490])))
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = Bf
	Bg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[491])))
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = Bg
	Bh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[764])))
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = Bh
	Fn721(m, b+6784, b+3856, 1061184, b+3840)
	a = m.M
	r8 = m.ExcPending
	if r8 != 0 {
		goto a
	}
dJ:
	k2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[491])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[453]))) = k2
	k3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[490])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[452]))) = k3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[492]))) = k3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[493]))) = k2
	Bi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[449])))
	if Bi&4294967167 != 67 {
		goto dK
	}
	k4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[449])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = k4
	k5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[448])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = k5
	Bj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[490])))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = Bj
	Bk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[491])))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = Bk
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = k5
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = k4
	Fn529(m, b+6784, b+3632, 80928, b+3616, 1061256, 1)
	a = m.M
	r9 = m.ExcPending
	if r9 != 0 {
		goto a
	}
	Bl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[491]))) = Bl
	Bm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[490]))) = Bm
dL:
	BU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[449]))) = BU
	BV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[448]))) = BV
	h = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	sl = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	BW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = BW
	BX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = BX
	Fn1867(m, b+6784, b+3600, 91592, 1248096)
	a = m.M
	sm = m.ExcPending
	if sm != 0 {
		goto a
	}
	lf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[491]))) = lf
	BY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[490]))) = BY
	lg = lf & 4294967295
	if sl != 1 {
		goto dM
	}
	fz = base.I32_wrap_i64(lg)
	if fz == 72 {
		goto dN
	}
	if fz != 0 {
		goto dO
	}
	Fn1758(m, 42, 67216)
	a = m.M
	sn = m.ExcPending
	if sn != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	AI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[447])))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = AI
	AJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[446])))
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = AJ
	AK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[486])))
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = AK
	AL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[487])))
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = AL
	rJ = Fn1862(m, b+4000, b+3984)
	a = m.M
	rK = m.ExcPending
	if rK != 0 {
		goto a
	}
	if rJ != -1 {
		goto L
	}
	goto N
i:
	kW = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435]))) = kW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434]))) = kW
	goto j
dw:
	if a6&-129 != 67 {
		goto dP
	}
	AS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[504])))
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = AS
	AT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[505])))
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = AT
	AU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[446])))
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = AU
	AV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[447])))
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = AV
	Fn584(m, b+6784, b+3936, b+3920)
	a = m.M
	rP = m.ExcPending
	if rP != 0 {
		goto a
	}
	AW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[491]))) = AW
	AX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[490]))) = AX
	goto k
V:
	if base.F64_gt(au, float64(0)) != 0 {
		goto dQ
	}
	fm = 0
dR:
	Q = fm
	goto dx
dQ:
	fm = -1
	goto dR
W:
	AM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[504])))
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = AM
	AN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[505])))
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = AN
	AO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[446])))
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = AO
	AP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[447])))
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = AP
	Fn1160(m, b+6784, b+3904, b+3888)
	a = m.M
	rO = m.ExcPending
	if rO != 0 {
		goto a
	}
	AQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[491]))) = AQ
	AR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[490]))) = AR
	goto k
dy:
	if ab&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[434]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(ab)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435]))) = int64(uint64(ab)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[434]))) = base.F64_convert_i32_u(base.I32_wrap_i64(ab))
	goto j
dP:
	AY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[504])))
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = AY
	AZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[505])))
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = AZ
	A0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[446])))
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = A0
	A1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[447])))
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = A1
	Fn1160(m, b+6784, b+3968, b+3952)
	a = m.M
	rQ = m.ExcPending
	if rQ != 0 {
		goto a
	}
	A2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[491]))) = A2
	A3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[490]))) = A3
	goto k
dA:
	rW = Fn1760(m, fo, 7)
	a = m.M
	a8 = rW
	goto dB
dC:
	fr = fp
	goto dD
dE:
	*(*uint16)(unsafe.Add(a, uint32(R)+6)) = uint16(fs)
	goto dJ
dK:
	Bn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[448])))
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = Bn
	Bo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[449])))
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = Bo
	Fn1867(m, b+6784, b+3824, 80912, 1247736)
	a = m.M
	sa = m.ExcPending
	if sa != 0 {
		goto a
	}
	er = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[243]))) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[242]))) = es
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = es
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = er
	Bp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[490])))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = Bp
	Bq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[491])))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = Bq
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = es
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = er
	Fn529(m, b+6784, b+3808, 80928, b+3792, 1061328, 1)
	a = m.M
	sb = m.ExcPending
	if sb != 0 {
		goto a
	}
	Br = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[490])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[244]))) = Br
	Bs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[491])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[245]))) = Bs
	Bt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[448])))
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = Bt
	Bu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[449])))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = Bu
	Fn1867(m, b+6784, b+3776, 71256, 1247808)
	a = m.M
	sc = m.ExcPending
	if sc != 0 {
		goto a
	}
	k6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249]))) = k6
	Bv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248]))) = Bv
	if k6&4294967167 != 67 {
		goto dS
	}
	Bw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[449])))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = Bw
	Bx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[448])))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = Bx
	Fn1867(m, b+7184, b+3760, 71256, 1247880)
	a = m.M
	sd = m.ExcPending
	if sd != 0 {
		goto a
	}
	By = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[467])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[251]))) = By
	Bz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[466])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[250]))) = Bz
dT:
	k8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[251])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = k8
	k9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[250])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = k9
	BA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[490])))
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = BA
	BB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[491])))
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = BB
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = k9
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = k8
	Fn529(m, b+6784, b+3744, 71256, b+3728, 1061400, 1)
	a = m.M
	se = m.ExcPending
	if se != 0 {
		goto a
	}
	BC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[490])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[466]))) = BC
	BD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[491])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[467]))) = BD
	BE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[448])))
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = BE
	BF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[449])))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = BF
	Fn1867(m, b+6784, b+3712, 71168, 1247952)
	a = m.M
	sf = m.ExcPending
	if sf != 0 {
		goto a
	}
	et = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[469]))) = et
	BG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[468]))) = BG
	if et == 0 {
		goto dU
	}
	if et != 7 {
		goto X
	}
	KC = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[468])))
	if base.I32_trunc_sat_f64_u(KC) != 0 {
		goto X
	}
dU:
	la = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[469]))) = la
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[468]))) = la
dV:
	ld = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[469])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = ld
	le = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[468])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = le
	BQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[490])))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = BQ
	BR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[491])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = BR
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = le
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = ld
	Fn529(m, b+6784, b+3664, 71168, b+3648, 1061472, 1)
	a = m.M
	sk = m.ExcPending
	if sk != 0 {
		goto a
	}
	BS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[491]))) = BS
	BT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[490]))) = BT
	goto dL
dS:
	k7 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[251]))) = k7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[250]))) = k7
	goto dT
X:
	BH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[449])))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = BH
	BI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[448])))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = BI
	Fn1867(m, b+7152, b+3696, 71168, 1248024)
	a = m.M
	sg = m.ExcPending
	if sg != 0 {
		goto a
	}
	BJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[473])))
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = BJ
	BK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[472])))
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = BK
	fw = b + 3680
	fx = 71184
	fy = 15
	lb = *(*int64)(unsafe.Add(a, uint32(fw)+8))
	if lb&-129 == 67 {
		goto dW
	}
	aA = 0
b:
	if aA != 0 {
		goto dX
	}
	pS = float64(0)
dY:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[474]))) = pS
	lc = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[475]))) = lc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[469]))) = lc
	BP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[474])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[468]))) = BP
	goto dV
dW:
	KD = *(*float64)(unsafe.Add(a, uint32(fw)))
	c6 = base.I32_trunc_sat_f64_u(KD)
	if fx == c6 {
		aA = 1
		goto b
	}
	sh = 0
	c7 = *(*int32)(unsafe.Add(a, _consts[37]))
	c8 = c7 + c6
	si = *(*int32)(unsafe.Add(a, uint32(c8)))
	if si != fy {
		goto dZ
	}
	if lb == 195 {
		goto d0
	}
	sj = Fn1848(m, fx, c6, fy)
	a = m.M
	aA = sj
	goto b
dZ:
	aA = sh
	goto b
d0:
	BL = *(*int64)(unsafe.Add(a, uint32(c8+4)))
	BM = *(*int64)(unsafe.Add(a, uint32(c7)+uint32(_consts[871])))
	BN = *(*int64)(unsafe.Add(a, uint32(c8+11)))
	BO = *(*int64)(unsafe.Add(a, uint32(c7)+uint32(_consts[872])))
	aA = base.B2i32(BL == BM) & base.B2i32(BN == BO)
	goto b
dX:
	pS = float64(71184)
	goto dY
l:
	CJ = *(*int64)(unsafe.Add(a, uint32(bc)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[493]))) = CJ
	CK = *(*int64)(unsafe.Add(a, uint32(bc)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[492]))) = CK
	fD = int32(*(*uint8)(unsafe.Add(a, _consts[837])))
	fE = int32(*(*uint16)(unsafe.Add(a, uint32(fD<<1)+uint32(_consts[539]))))
	c9 = fD * 12
	bd = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[540])))
	sy = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[541])))
	if uint32(sy) <= uint32(bd) {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[540]))) = bd + fE
	sz = *(*int32)(unsafe.Add(a, _consts[542]))
	sA = 72
	*(*uint8)(unsafe.Add(a, uint32(sz+int32(uint32(bd)>>4)))) = uint8(sA)
	aB = bd
d2:
	sC = 0
	fF = *(*int32)(unsafe.Add(a, _consts[37]))
	be = fF + aB
	*(*int32)(unsafe.Add(a, uint32(be)+12)) = sC
	*(*int32)(unsafe.Add(a, uint32(be)+8)) = 4
	fG = aB + 16
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = fG
	*(*int32)(unsafe.Add(a, uint32(be))) = 0
	base.MemoryFill(m, fF+fG, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(e+aB))) = 0
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[448]))) = base.F64_convert_i32_u(aB)
	lx = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[449]))) = lx
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = lx
	CL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[448])))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = CL
	CM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[452])))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = CM
	CN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[453])))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = CN
	Fn222(m, b+6784, l1, b+3232, b+3216)
	a = m.M
	sD = m.ExcPending
	if sD != 0 {
		goto a
	}
	CO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[480])))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = CO
	CP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[481])))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = CP
	CQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[448])))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = CQ
	CR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[449])))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = CR
	Fn1179(m, b+6784, b+3200, b+3184)
	a = m.M
	sE = m.ExcPending
	if sE != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[499])))
	if ac == 0 {
		goto U
	}
	KG = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[498])))
	aC = base.I32_trunc_sat_f64_u(KG)
	if ac != 7 {
		goto d3
	}
	if aC == 0 {
		goto U
	}
d3:
	CS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = CS
	CT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = CT
	Fn252(m, b+6784, l1, b+3168)
	a = m.M
	sF = m.ExcPending
	if sF != 0 {
		goto a
	}
	CU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[491]))) = CU
	CV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[490]))) = CV
	ly = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[493]))) = ly
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[492]))) = 4681517651174883328
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[243]))) = ly
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[242]))) = 4680353268361068544
	sG = base.B2i32(ac&4294967295 != 72)
	if ac&4294967295 != 72 {
		goto d4
	}
	sH = *(*int32)(unsafe.Add(a, uint32(e+aC)+12))
	if sH == 0 {
		goto d5
	}
	lz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[499])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[251]))) = lz
	lA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[498])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[250]))) = lA
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = lA
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = lz
	Fn1867(m, b+6784, b+3056, 68168, 1248240)
	a = m.M
	sI = m.ExcPending
	if sI != 0 {
		goto a
	}
	ey = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[467]))) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[466]))) = ez
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[468]))) = ez
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[469]))) = ey
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = ez
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = ey
	CW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[498])))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = CW
	CX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[499])))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = CX
	CY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = CY
	CZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[492])))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = CZ
	C0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[491])))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = C0
	C1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[490])))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = C1
	C2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[243])))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = C2
	C3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[242])))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = C3
	Fn1696(m, b+6784, b+3040, b+3024, b+3008, b+2992, b+2976)
	a = m.M
	sJ = m.ExcPending
	if sJ != 0 {
		goto a
	}
	C4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249]))) = C4
	C5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248]))) = C5
d6:
	Dh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[245]))) = Dh
	Di = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[244]))) = Di
d7:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[491]))) = 2
	Dt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	lZ = Dt & 4294967167
	if lZ == 67 {
		goto d8
	}
	pT = float64(0)
d9:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[490]))) = pT
	if lZ != 67 {
		goto Y
	}
	Du = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = Du
	Dv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = Dv
	Fn252(m, b+6784, l1, b+2880)
	a = m.M
	s0 = m.ExcPending
	if s0 != 0 {
		goto a
	}
	Dw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[493]))) = Dw
	Dx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[492]))) = Dx
	l4 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[243]))) = l4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[242]))) = 4681519300442324992
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[245]))) = l4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[244]))) = 4680353268361068544
	if ac&4294967295 != 72 {
		goto ea
	}
	s1 = *(*int32)(unsafe.Add(a, uint32(e+aC)+12))
	if s1 == 0 {
		goto eb
	}
	l5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[499])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[467]))) = l5
	l6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[498])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[466]))) = l6
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = l6
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = l5
	Fn1867(m, b+6784, b+2768, 68168, 1248312)
	a = m.M
	s2 = m.ExcPending
	if s2 != 0 {
		goto a
	}
	eA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[469]))) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[468]))) = eB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[472]))) = eB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[473]))) = eA
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = eB
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = eA
	Dy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[498])))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = Dy
	Dz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[499])))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = Dz
	DA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[242])))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = DA
	DB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[243])))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = DB
	DC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[492])))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = DC
	DD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = DD
	DE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[245])))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = DE
	DF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[244])))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = DF
	Fn1696(m, b+7200, b+2752, b+2736, b+2720, b+2704, b+2688)
	a = m.M
	s3 = m.ExcPending
	if s3 != 0 {
		goto a
	}
ec:
	DR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[251])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249]))) = DR
	DS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[250])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248]))) = DS
Y:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[491]))) = 2
	D3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	mt = D3 & 4294967167
	if mt == 67 {
		goto ed
	}
	pU = float64(0)
ee:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[490]))) = pU
	if mt != 67 {
		goto ef
	}
	D4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = D4
	D5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = D5
	Fn252(m, b+6784, l1, b+2560)
	a = m.M
	tk = m.ExcPending
	if tk != 0 {
		goto a
	}
	D6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[493]))) = D6
	D7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[492]))) = D7
	mu = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[243]))) = mu
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[242]))) = 4681520399953952768
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[245]))) = mu
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[244]))) = 4680353268361068544
	if ac&4294967295 != 72 {
		goto eg
	}
	tl = *(*int32)(unsafe.Add(a, uint32(e+aC)+12))
	if tl == 0 {
		goto eh
	}
	mv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[499])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[467]))) = mv
	mw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[498])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[466]))) = mw
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = mw
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = mv
	Fn1867(m, b+6784, b+2352, 68168, 1248384)
	a = m.M
	tm = m.ExcPending
	if tm != 0 {
		goto a
	}
	eE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[469]))) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[468]))) = eF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[472]))) = eF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[473]))) = eE
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = eF
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = eE
	D8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[498])))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = D8
	D9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[499])))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = D9
	Ea = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[243])))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = Ea
	Eb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[242])))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = Eb
	Ec = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = Ec
	Ed = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[492])))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = Ed
	Ee = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[245])))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = Ee
	Ef = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[244])))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = Ef
	Fn1696(m, b+6784, b+2336, b+2320, b+2304, b+2288, b+2272)
	a = m.M
	tn = m.ExcPending
	if tn != 0 {
		goto a
	}
	Eg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[251]))) = Eg
	Eh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[250]))) = Eh
ei:
	Et = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[251])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249]))) = Et
	Eu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[250])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248]))) = Eu
	Ev = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[498])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = Ev
	Ew = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[499])))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = Ew
	Ex = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = Ex
	Ey = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = Ey
	Fn254(m, b+6784, l1, b+2176, b+2160)
	a = m.M
	tC = m.ExcPending
	if tC != 0 {
		goto a
	}
ej:
	tE = *(*int32)(unsafe.Add(a, uint32(e+aC)+12))
	if tE == 0 {
		goto ek
	}
	mR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[499])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[243]))) = mR
	mS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[498])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[242]))) = mS
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = mS
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = mR
	Fn1867(m, b+6784, b+2144, 68168, 1248456)
	a = m.M
	tF = m.ExcPending
	if tF != 0 {
		goto a
	}
	eG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[245]))) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[244]))) = eH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248]))) = eH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249]))) = eG
	mT = 4681522049221394432
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[742]))) = mT
	mU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[743]))) = mU
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = mU
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = mT
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = eH
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = eG
	ED = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[498])))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = ED
	EE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[499])))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = EE
	Fn1159(m, b+6784, b+2128, b+2112, b+2096)
	a = m.M
	tG = m.ExcPending
	if tG != 0 {
		goto a
	}
	EF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[493]))) = EF
	EG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[492]))) = EG
Z:
	E2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[446])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[490]))) = E2
	E3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[447])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[491]))) = E3
	KH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[490])))
	pV = base.F64_add(KH, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[446]))) = pV
	au = pV
	goto bD
el:
	lq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[721]))) = lq
	lr = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[722]))) = lr
	Cw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[490])))
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = Cw
	Cx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[491])))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = Cx
	Cy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = Cy
	Cz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = Cz
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = lq
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = lr
	Fn794(m, b+6784, b+3584, b+3568, b+3552)
	a = m.M
	sv = m.ExcPending
	if sv != 0 {
		goto a
	}
	ls = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[475]))) = ls
	lt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[474]))) = lt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[492]))) = lt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[493]))) = ls
	CA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = CA
	CB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = CB
	Fn1867(m, b+6784, b+3536, 91720, 1248168)
	a = m.M
	sw = m.ExcPending
	if sw != 0 {
		goto a
	}
	lu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[491]))) = lu
	CC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[490]))) = CC
	if base.I32_wrap_i64(lu) == 0 {
		goto dv
	}
	lv = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[734]))) = lv
	lw = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[735]))) = lw
	CD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[490])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = CD
	CE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[491])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = CE
	CF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = CF
	CG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = CG
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = lv
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = lw
	Fn794(m, b+6784, b+3520, b+3504, b+3488)
	a = m.M
	sx = m.ExcPending
	if sx != 0 {
		goto a
	}
	CH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[475]))) = CH
	CI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[474]))) = CI
	bc = b + 7136
	goto l
aa:
	Cd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[243])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[493]))) = Cd
	Ce = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[242])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[492]))) = Ce
	Cf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = Cf
	Cg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = Cg
	Fn1867(m, b+6784, b+3360, 91720, 1248168)
	a = m.M
	sr = m.ExcPending
	if sr != 0 {
		goto a
	}
	ll = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[491]))) = ll
	Ch = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[490]))) = Ch
	fB = base.I32_wrap_i64(ll)
	if fB == 72 {
		goto em
	}
	if fB != 0 {
		goto en
	}
	Fn1758(m, 42, 67216)
	a = m.M
	ss = m.ExcPending
	if ss != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dO:
	lj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[769]))) = lj
	lk = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[770]))) = lk
	B7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[490])))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = B7
	B8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[491])))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = B8
	B9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = B9
	Ca = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = Ca
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = lj
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = lk
	Fn794(m, b+6784, b+3408, b+3392, b+3376)
	a = m.M
	sq = m.ExcPending
	if sq != 0 {
		goto a
	}
	Cb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[243]))) = Cb
	Cc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[242]))) = Cc
	goto aa
dM:
	if lg != 0 {
		goto el
	}
	Fn1758(m, 42, 67216)
	a = m.M
	sp = m.ExcPending
	if sp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dN:
	KE = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[490])))
	if base.F64_gt(h, float64(-1)) == 0 {
		goto ab
	}
	if base.F64_lt(h, float64(4.294967296e+09)) == 0 {
		goto ab
	}
	ba = base.I32_trunc_sat_f64_u(h)
eo:
	if 2147483646 < uint32(ba) {
		goto ac
	}
	if base.F64_ne(h, base.F64_convert_i32_u(ba)) != 0 {
		goto ac
	}
	eu = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[768]))) = eu
	ev = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[767]))) = ev
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = ev
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = eu
	Fn1834(m, base.I32_trunc_sat_f64_u(KE), ba, b+3424)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[245]))) = eu
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[244]))) = ev
ep:
	B5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[245])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[243]))) = B5
	B6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[244])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[242]))) = B6
	goto aa
ab:
	if base.F64_gt(h, float64(0)) != 0 {
		goto eq
	}
	fA = 0
er:
	ba = fA
	goto eo
eq:
	fA = -1
	goto er
ac:
	lh = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[771]))) = lh
	li = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[772]))) = li
	BZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[490])))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = BZ
	B0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[491])))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = B0
	B1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = B1
	B2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = B2
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = lh
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = li
	Fn794(m, b+6784, b+3472, b+3456, b+3440)
	a = m.M
	so = m.ExcPending
	if so != 0 {
		goto a
	}
	B3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[245]))) = B3
	B4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[244]))) = B4
	goto ep
en:
	lo = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[731]))) = lo
	lp = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[732]))) = lp
	Cq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[490])))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = Cq
	Cr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[491])))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = Cr
	Cs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = Cs
	Ct = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = Ct
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = lo
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = lp
	Fn794(m, b+6784, b+3280, b+3264, b+3248)
	a = m.M
	su = m.ExcPending
	if su != 0 {
		goto a
	}
	Cu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[243]))) = Cu
	Cv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[242]))) = Cv
	bc = b + 7248
	goto l
em:
	KF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[490])))
	if base.F64_gt(h, float64(-1)) == 0 {
		goto ad
	}
	if base.F64_lt(h, float64(4.294967296e+09)) == 0 {
		goto ad
	}
	bb = base.I32_trunc_sat_f64_u(h)
es:
	if 2147483646 < uint32(bb) {
		goto ae
	}
	if base.F64_ne(h, base.F64_convert_i32_u(bb)) != 0 {
		goto ae
	}
	ew = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[726]))) = ew
	ex = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[725]))) = ex
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = ex
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = ew
	Fn1834(m, base.I32_trunc_sat_f64_u(KF), bb, b+3296)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[245]))) = ew
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[244]))) = ex
et:
	Co = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[245])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[243]))) = Co
	Cp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[244])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[242]))) = Cp
	bc = b + 7248
	goto l
ad:
	if base.F64_gt(h, float64(0)) != 0 {
		goto eu
	}
	fC = 0
ev:
	bb = fC
	goto es
eu:
	fC = -1
	goto ev
ae:
	lm = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[728]))) = lm
	ln = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[729]))) = ln
	Ci = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[490])))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = Ci
	Cj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[491])))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = Cj
	Ck = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = Ck
	Cl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = Cl
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = lm
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = ln
	Fn794(m, b+6784, b+3344, b+3328, b+3312)
	a = m.M
	st = m.ExcPending
	if st != 0 {
		goto a
	}
	Cm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[245]))) = Cm
	Cn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[244]))) = Cn
	goto et
d1:
	sB = Fn1760(m, fE, 72)
	a = m.M
	aB = sB
	goto d2
d4:
	lV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[499])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[475]))) = lV
	lW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[498])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[474]))) = lW
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = lW
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = lV
	Fn1867(m, b+6992, b+3152, 68168, 1284888)
	a = m.M
	sY = m.ExcPending
	if sY != 0 {
		goto a
	}
	lX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[455])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[459]))) = lX
	lY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[454])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[458]))) = lY
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = lY
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = lX
	Dj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[498])))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = Dj
	Dk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[499])))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = Dk
	Dl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[492])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = Dl
	Dm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = Dm
	Dn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[491])))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = Dn
	Do = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[490])))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = Do
	Dp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[243])))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = Dp
	Dq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[242])))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = Dq
	Fn1696(m, b+6784, b+3136, b+3120, b+3104, b+3088, b+3072)
	a = m.M
	sZ = m.ExcPending
	if sZ != 0 {
		goto a
	}
	Dr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[245]))) = Dr
	Ds = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[244]))) = Ds
	goto d7
d5:
	fH = 72
	fI = int32(*(*uint16)(unsafe.Add(a, uint32(ah<<1)+uint32(_consts[539]))))
	da = ah * 12
	bf = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[540])))
	sK = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[541])))
	if uint32(sK) <= uint32(bf) {
		goto ew
	}
	*(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[540]))) = bf + fI
	sL = *(*int32)(unsafe.Add(a, _consts[542]))
	*(*uint8)(unsafe.Add(a, uint32(sL+int32(uint32(bf)>>4)))) = uint8(fH)
	S = bf
ex:
	bg = e + S
	lB = 3
	*(*int64)(unsafe.Add(a, uint32(bg)+8)) = lB
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = S + 16
	*(*int32)(unsafe.Add(a, uint32(bg))) = 0
	C6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = C6
	C7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[492])))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = C7
	fJ = b + 2960
	j = *(*float64)(unsafe.Add(a, uint32(fJ)))
	lC = *(*int64)(unsafe.Add(a, uint32(fJ)+8))
	lD = lC + -1
	if uint64(lB) < uint64(lD) {
		goto m
	}
	switch base.I32_wrap_i64(lD) {
	default:
	case 1, 2:
		goto m
	case 3:
		goto ey
	}
	lE = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(lE) {
		goto ez
	}
	lF = lE
eA:
	cs = lF
af:
	sP = 0
	sQ = *(*int32)(unsafe.Add(a, _consts[37]))
	fN = sQ + S
	*(*int32)(unsafe.Add(a, uint32(fN))) = 1
	if cs == 0 {
		goto eB
	}
	lH = cs
eC:
	*(*int64)(unsafe.Add(a, uint32(fN+sP)+16)) = lH
	C8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[491])))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = C8
	C9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[490])))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = C9
	fO = b + 2944
	k = *(*float64)(unsafe.Add(a, uint32(fO)))
	lI = *(*int64)(unsafe.Add(a, uint32(fO)+8))
	lJ = lI + -1
	if 3 < uint64(lJ) {
		goto n
	}
	switch base.I32_wrap_i64(lJ) {
	default:
	case 1, 2:
		goto n
	case 3:
		goto eD
	}
	lK = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(lK) {
		goto eE
	}
	lL = lK
eF:
	ct = lL
ag:
	sT = *(*int32)(unsafe.Add(a, _consts[37]))
	fS = sT + S
	*(*int32)(unsafe.Add(a, uint32(fS))) = 2
	if ct == 0 {
		goto eG
	}
	lN = ct
eH:
	*(*int64)(unsafe.Add(a, uint32(fS+8)+16)) = lN
	Da = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[243])))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = Da
	Db = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[242])))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = Db
	fT = b + 2928
	l = *(*float64)(unsafe.Add(a, uint32(fT)))
	lO = *(*int64)(unsafe.Add(a, uint32(fT)+8))
	lP = lO + -1
	if 3 < uint64(lP) {
		goto o
	}
	switch base.I32_wrap_i64(lP) {
	default:
	case 1, 2:
		goto o
	case 3:
		goto eI
	}
	lQ = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(lQ) {
		goto eJ
	}
	lR = lQ
eK:
	cu = lR
ah:
	sW = *(*int32)(unsafe.Add(a, _consts[37]))
	fX = sW + S
	*(*int32)(unsafe.Add(a, uint32(fX))) = 3
	if cu == 0 {
		goto eL
	}
	lT = cu
eM:
	*(*int64)(unsafe.Add(a, uint32(fX+16)+16)) = lT
	*(*int32)(unsafe.Add(a, uint32(bg))) = 3
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[737]))) = base.F64_convert_i32_u(S)
	lU = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[738]))) = lU
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = lU
	Dc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[498])))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = Dc
	Dd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[499])))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = Dd
	De = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[737])))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = De
	Fn804(m, b+6784, b+2912, b+2896)
	a = m.M
	sX = m.ExcPending
	if sX != 0 {
		goto a
	}
	Df = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249]))) = Df
	Dg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248]))) = Dg
	goto d6
ew:
	sM = Fn1760(m, fI, fH)
	a = m.M
	S = sM
	goto ex
m:
	cs = lC<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto af
ey:
	if base.F64_ge(j, float64(0)) == 0 {
		goto eN
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto m
	}
eN:
	if base.F64_ge(j, float64(2.251799813685248e+15)) == 0 {
		goto ai
	}
	if base.F64_lt(j, float64(2.251804108652544e+15)) == 0 {
		goto ai
	}
	fM = base.I32_trunc_sat_f64_u(base.F64_add(j, float64(-2.251799813685248e+15)))
eO:
	cs = base.I64_extend_i32_u(fM) | -2212217395085312
	goto af
ez:
	lF = 9221120237041090560
	goto eA
ai:
	sN = 0
	fK = Fn1738(m, sN, 4)
	a = m.M
	sO = *(*int32)(unsafe.Add(a, _consts[37]))
	db = fK + sO
	lG = base.I64_trunc_sat_f64_u(base.F64_abs(j))
	*(*int64)(unsafe.Add(a, uint32(db)+8)) = lG
	*(*int32)(unsafe.Add(a, uint32(db))) = base.F64_lt(j, float64(0))
	if uint64(lG) < 4294967296 {
		goto eP
	}
	fL = 2
eQ:
	*(*int32)(unsafe.Add(a, uint32(db)+4)) = fL
	fM = fK
	goto eO
eP:
	fL = 1
	goto eQ
eB:
	lH = -2243003720663040
	goto eC
n:
	ct = lI<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto ag
eD:
	if base.F64_ge(k, float64(0)) == 0 {
		goto eR
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto n
	}
eR:
	if base.F64_ge(k, float64(2.251799813685248e+15)) == 0 {
		goto aj
	}
	if base.F64_lt(k, float64(2.251804108652544e+15)) == 0 {
		goto aj
	}
	fR = base.I32_trunc_sat_f64_u(base.F64_add(k, float64(-2.251799813685248e+15)))
eS:
	ct = base.I64_extend_i32_u(fR) | -2212217395085312
	goto ag
eE:
	lL = 9221120237041090560
	goto eF
aj:
	sR = 0
	fP = Fn1738(m, sR, 4)
	a = m.M
	sS = *(*int32)(unsafe.Add(a, _consts[37]))
	dc = fP + sS
	lM = base.I64_trunc_sat_f64_u(base.F64_abs(k))
	*(*int64)(unsafe.Add(a, uint32(dc)+8)) = lM
	*(*int32)(unsafe.Add(a, uint32(dc))) = base.F64_lt(k, float64(0))
	if uint64(lM) < 4294967296 {
		goto eT
	}
	fQ = 2
eU:
	*(*int32)(unsafe.Add(a, uint32(dc)+4)) = fQ
	fR = fP
	goto eS
eT:
	fQ = 1
	goto eU
eG:
	lN = -2243003720663040
	goto eH
o:
	cu = lO<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto ah
eI:
	if base.F64_ge(l, float64(0)) == 0 {
		goto eV
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto o
	}
eV:
	if base.F64_ge(l, float64(2.251799813685248e+15)) == 0 {
		goto ak
	}
	if base.F64_lt(l, float64(2.251804108652544e+15)) == 0 {
		goto ak
	}
	fW = base.I32_trunc_sat_f64_u(base.F64_add(l, float64(-2.251799813685248e+15)))
eW:
	cu = base.I64_extend_i32_u(fW) | -2212217395085312
	goto ah
eJ:
	lR = 9221120237041090560
	goto eK
ak:
	sU = 0
	fU = Fn1738(m, sU, 4)
	a = m.M
	sV = *(*int32)(unsafe.Add(a, _consts[37]))
	dd = fU + sV
	lS = base.I64_trunc_sat_f64_u(base.F64_abs(l))
	*(*int64)(unsafe.Add(a, uint32(dd)+8)) = lS
	*(*int32)(unsafe.Add(a, uint32(dd))) = base.F64_lt(l, float64(0))
	if uint64(lS) < 4294967296 {
		goto eX
	}
	fV = 2
eY:
	*(*int32)(unsafe.Add(a, uint32(dd)+4)) = fV
	fW = fU
	goto eW
eX:
	fV = 1
	goto eY
eL:
	lT = -2243003720663040
	goto eM
d8:
	pT = float64(1)
	goto d9
ea:
	mr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[499])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[475]))) = mr
	ms = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[498])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[474]))) = ms
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = ms
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = mr
	Fn1867(m, b+6784, b+2864, 68168, 1284960)
	a = m.M
	ti = m.ExcPending
	if ti != 0 {
		goto a
	}
	eC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[455]))) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[454]))) = eD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[458]))) = eD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[459]))) = eC
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = eD
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = eC
	DT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[498])))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = DT
	DU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[499])))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = DU
	DV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[243])))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = DV
	DW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[242])))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = DW
	DX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = DX
	DY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[492])))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = DY
	DZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[245])))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = DZ
	D0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[244])))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = D0
	Fn1696(m, b+6784, b+2848, b+2832, b+2816, b+2800, b+2784)
	a = m.M
	tj = m.ExcPending
	if tj != 0 {
		goto a
	}
	D1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249]))) = D1
	D2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248]))) = D2
	goto Y
eb:
	fY = 72
	fZ = int32(*(*uint16)(unsafe.Add(a, uint32(ah<<1)+uint32(_consts[539]))))
	de = ah * 12
	bh = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[540])))
	s4 = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[541])))
	if uint32(s4) <= uint32(bh) {
		goto eZ
	}
	*(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[540]))) = bh + fZ
	s5 = *(*int32)(unsafe.Add(a, _consts[542]))
	*(*uint8)(unsafe.Add(a, uint32(s5+int32(uint32(bh)>>4)))) = uint8(fY)
	T = bh
e0:
	bi = e + T
	l7 = 3
	*(*int64)(unsafe.Add(a, uint32(bi)+8)) = l7
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = T + 16
	*(*int32)(unsafe.Add(a, uint32(bi))) = 0
	DG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[243])))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = DG
	DH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[242])))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = DH
	f0 = b + 2672
	n = *(*float64)(unsafe.Add(a, uint32(f0)))
	l8 = *(*int64)(unsafe.Add(a, uint32(f0)+8))
	l9 = l8 + -1
	if uint64(l7) < uint64(l9) {
		goto p
	}
	switch base.I32_wrap_i64(l9) {
	default:
	case 1, 2:
		goto p
	case 3:
		goto e1
	}
	ma = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(ma) {
		goto e2
	}
	mb = ma
e3:
	cv = mb
al:
	s9 = 0
	ta = *(*int32)(unsafe.Add(a, _consts[37]))
	f4 = ta + T
	*(*int32)(unsafe.Add(a, uint32(f4))) = 1
	if cv == 0 {
		goto e4
	}
	md = cv
e5:
	*(*int64)(unsafe.Add(a, uint32(f4+s9)+16)) = md
	DI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = DI
	DJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[492])))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = DJ
	f5 = b + 2656
	o = *(*float64)(unsafe.Add(a, uint32(f5)))
	me = *(*int64)(unsafe.Add(a, uint32(f5)+8))
	mf = me + -1
	if 3 < uint64(mf) {
		goto q
	}
	switch base.I32_wrap_i64(mf) {
	default:
	case 1, 2:
		goto q
	case 3:
		goto e6
	}
	mg = base.I64_reinterpret_f64(o)
	if 18444492273895866367 < uint64(mg) {
		goto e7
	}
	mh = mg
e8:
	cw = mh
am:
	td = *(*int32)(unsafe.Add(a, _consts[37]))
	f9 = td + T
	*(*int32)(unsafe.Add(a, uint32(f9))) = 2
	if cw == 0 {
		goto e9
	}
	mj = cw
fa:
	*(*int64)(unsafe.Add(a, uint32(f9+8)+16)) = mj
	DK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[245])))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = DK
	DL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[244])))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = DL
	ga = b + 2640
	p = *(*float64)(unsafe.Add(a, uint32(ga)))
	mk = *(*int64)(unsafe.Add(a, uint32(ga)+8))
	ml = mk + -1
	if 3 < uint64(ml) {
		goto r
	}
	switch base.I32_wrap_i64(ml) {
	default:
	case 1, 2:
		goto r
	case 3:
		goto fb
	}
	mm = base.I64_reinterpret_f64(p)
	if 18444492273895866367 < uint64(mm) {
		goto fc
	}
	mn = mm
fd:
	cx = mn
an:
	tg = *(*int32)(unsafe.Add(a, _consts[37]))
	ge = tg + T
	*(*int32)(unsafe.Add(a, uint32(ge))) = 3
	if cx == 0 {
		goto fe
	}
	mp = cx
ff:
	*(*int64)(unsafe.Add(a, uint32(ge+16)+16)) = mp
	*(*int32)(unsafe.Add(a, uint32(bi))) = 3
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[740]))) = base.F64_convert_i32_u(T)
	mq = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[741]))) = mq
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = mq
	DM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[498])))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = DM
	DN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[499])))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = DN
	DO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[740])))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = DO
	Fn804(m, b+6784, b+2624, b+2608)
	a = m.M
	th = m.ExcPending
	if th != 0 {
		goto a
	}
	DP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[251]))) = DP
	DQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[250]))) = DQ
	goto ec
eZ:
	s6 = Fn1760(m, fZ, fY)
	a = m.M
	T = s6
	goto e0
p:
	cv = l8<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
	goto al
e1:
	if base.F64_ge(n, float64(0)) == 0 {
		goto fg
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto p
	}
fg:
	if base.F64_ge(n, float64(2.251799813685248e+15)) == 0 {
		goto ao
	}
	if base.F64_lt(n, float64(2.251804108652544e+15)) == 0 {
		goto ao
	}
	f3 = base.I32_trunc_sat_f64_u(base.F64_add(n, float64(-2.251799813685248e+15)))
fh:
	cv = base.I64_extend_i32_u(f3) | -2212217395085312
	goto al
e2:
	mb = 9221120237041090560
	goto e3
ao:
	s7 = 0
	f1 = Fn1738(m, s7, 4)
	a = m.M
	s8 = *(*int32)(unsafe.Add(a, _consts[37]))
	df = f1 + s8
	mc = base.I64_trunc_sat_f64_u(base.F64_abs(n))
	*(*int64)(unsafe.Add(a, uint32(df)+8)) = mc
	*(*int32)(unsafe.Add(a, uint32(df))) = base.F64_lt(n, float64(0))
	if uint64(mc) < 4294967296 {
		goto fi
	}
	f2 = 2
fj:
	*(*int32)(unsafe.Add(a, uint32(df)+4)) = f2
	f3 = f1
	goto fh
fi:
	f2 = 1
	goto fj
e4:
	md = -2243003720663040
	goto e5
q:
	cw = me<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(o)) | -2251799813685248
	goto am
e6:
	if base.F64_ge(o, float64(0)) == 0 {
		goto fk
	}
	if base.F64_lt(o, float64(4.294967296e+09)) != 0 {
		goto q
	}
fk:
	if base.F64_ge(o, float64(2.251799813685248e+15)) == 0 {
		goto ap
	}
	if base.F64_lt(o, float64(2.251804108652544e+15)) == 0 {
		goto ap
	}
	f8 = base.I32_trunc_sat_f64_u(base.F64_add(o, float64(-2.251799813685248e+15)))
fl:
	cw = base.I64_extend_i32_u(f8) | -2212217395085312
	goto am
e7:
	mh = 9221120237041090560
	goto e8
ap:
	tb = 0
	f6 = Fn1738(m, tb, 4)
	a = m.M
	tc = *(*int32)(unsafe.Add(a, _consts[37]))
	dg = f6 + tc
	mi = base.I64_trunc_sat_f64_u(base.F64_abs(o))
	*(*int64)(unsafe.Add(a, uint32(dg)+8)) = mi
	*(*int32)(unsafe.Add(a, uint32(dg))) = base.F64_lt(o, float64(0))
	if uint64(mi) < 4294967296 {
		goto fm
	}
	f7 = 2
fn:
	*(*int32)(unsafe.Add(a, uint32(dg)+4)) = f7
	f8 = f6
	goto fl
fm:
	f7 = 1
	goto fn
e9:
	mj = -2243003720663040
	goto fa
r:
	cx = mk<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(p)) | -2251799813685248
	goto an
fb:
	if base.F64_ge(p, float64(0)) == 0 {
		goto fo
	}
	if base.F64_lt(p, float64(4.294967296e+09)) != 0 {
		goto r
	}
fo:
	if base.F64_ge(p, float64(2.251799813685248e+15)) == 0 {
		goto aq
	}
	if base.F64_lt(p, float64(2.251804108652544e+15)) == 0 {
		goto aq
	}
	gd = base.I32_trunc_sat_f64_u(base.F64_add(p, float64(-2.251799813685248e+15)))
fp:
	cx = base.I64_extend_i32_u(gd) | -2212217395085312
	goto an
fc:
	mn = 9221120237041090560
	goto fd
aq:
	te = 0
	gb = Fn1738(m, te, 4)
	a = m.M
	tf = *(*int32)(unsafe.Add(a, _consts[37]))
	dh = gb + tf
	mo = base.I64_trunc_sat_f64_u(base.F64_abs(p))
	*(*int64)(unsafe.Add(a, uint32(dh)+8)) = mo
	*(*int32)(unsafe.Add(a, uint32(dh))) = base.F64_lt(p, float64(0))
	if uint64(mo) < 4294967296 {
		goto fq
	}
	gc = 2
fr:
	*(*int32)(unsafe.Add(a, uint32(dh)+4)) = gc
	gd = gb
	goto fp
fq:
	gc = 1
	goto fr
fe:
	mp = -2243003720663040
	goto ff
ed:
	pU = float64(1)
	goto ee
ar:
	m0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[499])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[475]))) = m0
	m1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[498])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[474]))) = m1
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = m1
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = m0
	Fn1867(m, b+6784, b+2416, 68168, 1285104)
	a = m.M
	tO = m.ExcPending
	if tO != 0 {
		goto a
	}
	eI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[455]))) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[454]))) = eJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[458]))) = eJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[459]))) = eI
	m2 = 4681522049221394432
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[776]))) = m2
	m3 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[775]))) = m3
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = m3
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = m2
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = eJ
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = eI
	E0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[498])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = E0
	E1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[499])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = E1
	Fn1159(m, b+6784, b+2400, b+2384, b+2368)
	a = m.M
	tP = m.ExcPending
	if tP != 0 {
		goto a
	}
	goto Z
eg:
	mW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[499])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[475]))) = mW
	mX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[498])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[474]))) = mX
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = mX
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = mW
	Fn1867(m, b+6784, b+2544, 68168, 1285032)
	a = m.M
	tL = m.ExcPending
	if tL != 0 {
		goto a
	}
	mY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[455]))) = mY
	mZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[454]))) = mZ
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = mZ
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = mY
	EM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[498])))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = EM
	EN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[499])))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = EN
	EO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[242])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = EO
	EP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[243])))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = EP
	EQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[492])))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = EQ
	ER = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = ER
	ES = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[245])))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = ES
	ET = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[244])))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = ET
	Fn1696(m, b+6784, b+2528, b+2512, b+2496, b+2480, b+2464)
	a = m.M
	tM = m.ExcPending
	if tM != 0 {
		goto a
	}
	EU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249]))) = EU
	EV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248]))) = EV
	EW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[498])))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = EW
	EX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[499])))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = EX
	EY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = EY
	EZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = EZ
	Fn254(m, b+6784, l1, b+2448, b+2432)
	a = m.M
	tN = m.ExcPending
	if tN != 0 {
		goto a
	}
	goto ar
ef:
	Ez = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[498])))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = Ez
	EA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[499])))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = EA
	EB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = EB
	EC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = EC
	Fn254(m, b+6784, l1, b+2592, b+2576)
	a = m.M
	tD = m.ExcPending
	if tD != 0 {
		goto a
	}
	if ac&4294967295 != 72 {
		goto ar
	}
	goto ej
eh:
	gf = 72
	gg = int32(*(*uint16)(unsafe.Add(a, uint32(ah<<1)+uint32(_consts[539]))))
	di = ah * 12
	bj = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[540])))
	to = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[541])))
	if uint32(to) <= uint32(bj) {
		goto fs
	}
	*(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[540]))) = bj + gg
	tp = *(*int32)(unsafe.Add(a, _consts[542]))
	*(*uint8)(unsafe.Add(a, uint32(tp+int32(uint32(bj)>>4)))) = uint8(gf)
	U = bj
ft:
	bk = e + U
	mx = 3
	*(*int64)(unsafe.Add(a, uint32(bk)+8)) = mx
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = U + 16
	*(*int32)(unsafe.Add(a, uint32(bk))) = 0
	Ei = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[243])))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = Ei
	Ej = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[242])))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = Ej
	gh = b + 2256
	q = *(*float64)(unsafe.Add(a, uint32(gh)))
	my = *(*int64)(unsafe.Add(a, uint32(gh)+8))
	mz = my + -1
	if uint64(mx) < uint64(mz) {
		goto s
	}
	switch base.I32_wrap_i64(mz) {
	default:
	case 1, 2:
		goto s
	case 3:
		goto fu
	}
	mA = base.I64_reinterpret_f64(q)
	if 18444492273895866367 < uint64(mA) {
		goto fv
	}
	mB = mA
fw:
	cy = mB
as:
	tt = 0
	tu = *(*int32)(unsafe.Add(a, _consts[37]))
	gl = tu + U
	*(*int32)(unsafe.Add(a, uint32(gl))) = 1
	if cy == 0 {
		goto fx
	}
	mD = cy
fy:
	*(*int64)(unsafe.Add(a, uint32(gl+tt)+16)) = mD
	Ek = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = Ek
	El = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[492])))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = El
	gm = b + 2240
	r = *(*float64)(unsafe.Add(a, uint32(gm)))
	mE = *(*int64)(unsafe.Add(a, uint32(gm)+8))
	mF = mE + -1
	if 3 < uint64(mF) {
		goto t
	}
	switch base.I32_wrap_i64(mF) {
	default:
	case 1, 2:
		goto t
	case 3:
		goto fz
	}
	mG = base.I64_reinterpret_f64(r)
	if 18444492273895866367 < uint64(mG) {
		goto fA
	}
	mH = mG
fB:
	cz = mH
at:
	tx = *(*int32)(unsafe.Add(a, _consts[37]))
	gr = tx + U
	*(*int32)(unsafe.Add(a, uint32(gr))) = 2
	if cz == 0 {
		goto fC
	}
	mJ = cz
fD:
	*(*int64)(unsafe.Add(a, uint32(gr+8)+16)) = mJ
	Em = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[245])))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = Em
	En = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[244])))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = En
	gs = b + 2224
	s = *(*float64)(unsafe.Add(a, uint32(gs)))
	mK = *(*int64)(unsafe.Add(a, uint32(gs)+8))
	mL = mK + -1
	if 3 < uint64(mL) {
		goto u
	}
	switch base.I32_wrap_i64(mL) {
	default:
	case 1, 2:
		goto u
	case 3:
		goto fE
	}
	mM = base.I64_reinterpret_f64(s)
	if 18444492273895866367 < uint64(mM) {
		goto fF
	}
	mN = mM
fG:
	cA = mN
au:
	tA = *(*int32)(unsafe.Add(a, _consts[37]))
	gw = tA + U
	*(*int32)(unsafe.Add(a, uint32(gw))) = 3
	if cA == 0 {
		goto fH
	}
	mP = cA
fI:
	*(*int64)(unsafe.Add(a, uint32(gw+16)+16)) = mP
	*(*int32)(unsafe.Add(a, uint32(bk))) = 3
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[744]))) = base.F64_convert_i32_u(U)
	mQ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[745]))) = mQ
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = mQ
	Eo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[498])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = Eo
	Ep = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[499])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = Ep
	Eq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[744])))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = Eq
	Fn804(m, b+6784, b+2208, b+2192)
	a = m.M
	tB = m.ExcPending
	if tB != 0 {
		goto a
	}
	Er = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[251]))) = Er
	Es = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[250]))) = Es
	goto ei
fs:
	tq = Fn1760(m, gg, gf)
	a = m.M
	U = tq
	goto ft
s:
	cy = my<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(q)) | -2251799813685248
	goto as
fu:
	if base.F64_ge(q, float64(0)) == 0 {
		goto fJ
	}
	if base.F64_lt(q, float64(4.294967296e+09)) != 0 {
		goto s
	}
fJ:
	if base.F64_ge(q, float64(2.251799813685248e+15)) == 0 {
		goto av
	}
	if base.F64_lt(q, float64(2.251804108652544e+15)) == 0 {
		goto av
	}
	gk = base.I32_trunc_sat_f64_u(base.F64_add(q, float64(-2.251799813685248e+15)))
fK:
	cy = base.I64_extend_i32_u(gk) | -2212217395085312
	goto as
fv:
	mB = 9221120237041090560
	goto fw
av:
	tr = 0
	gi = Fn1738(m, tr, 4)
	a = m.M
	ts = *(*int32)(unsafe.Add(a, _consts[37]))
	dj = gi + ts
	mC = base.I64_trunc_sat_f64_u(base.F64_abs(q))
	*(*int64)(unsafe.Add(a, uint32(dj)+8)) = mC
	*(*int32)(unsafe.Add(a, uint32(dj))) = base.F64_lt(q, float64(0))
	if uint64(mC) < 4294967296 {
		goto fL
	}
	gj = 2
fM:
	*(*int32)(unsafe.Add(a, uint32(dj)+4)) = gj
	gk = gi
	goto fK
fL:
	gj = 1
	goto fM
fx:
	mD = -2243003720663040
	goto fy
t:
	cz = mE<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(r)) | -2251799813685248
	goto at
fz:
	if base.F64_ge(r, float64(0)) == 0 {
		goto fN
	}
	if base.F64_lt(r, float64(4.294967296e+09)) != 0 {
		goto t
	}
fN:
	if base.F64_ge(r, float64(2.251799813685248e+15)) == 0 {
		goto aw
	}
	if base.F64_lt(r, float64(2.251804108652544e+15)) == 0 {
		goto aw
	}
	gq = base.I32_trunc_sat_f64_u(base.F64_add(r, float64(-2.251799813685248e+15)))
fO:
	cz = base.I64_extend_i32_u(gq) | -2212217395085312
	goto at
fA:
	mH = 9221120237041090560
	goto fB
aw:
	tv = 0
	gn = Fn1738(m, tv, 4)
	a = m.M
	tw = *(*int32)(unsafe.Add(a, _consts[37]))
	dk = gn + tw
	mI = base.I64_trunc_sat_f64_u(base.F64_abs(r))
	*(*int64)(unsafe.Add(a, uint32(dk)+8)) = mI
	*(*int32)(unsafe.Add(a, uint32(dk))) = base.F64_lt(r, float64(0))
	if uint64(mI) < 4294967296 {
		goto fP
	}
	gp = 2
fQ:
	*(*int32)(unsafe.Add(a, uint32(dk)+4)) = gp
	gq = gn
	goto fO
fP:
	gp = 1
	goto fQ
fC:
	mJ = -2243003720663040
	goto fD
u:
	cA = mK<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(s)) | -2251799813685248
	goto au
fE:
	if base.F64_ge(s, float64(0)) == 0 {
		goto fR
	}
	if base.F64_lt(s, float64(4.294967296e+09)) != 0 {
		goto u
	}
fR:
	if base.F64_ge(s, float64(2.251799813685248e+15)) == 0 {
		goto ax
	}
	if base.F64_lt(s, float64(2.251804108652544e+15)) == 0 {
		goto ax
	}
	gv = base.I32_trunc_sat_f64_u(base.F64_add(s, float64(-2.251799813685248e+15)))
fS:
	cA = base.I64_extend_i32_u(gv) | -2212217395085312
	goto au
fF:
	mN = 9221120237041090560
	goto fG
ax:
	ty = 0
	gt = Fn1738(m, ty, 4)
	a = m.M
	tz = *(*int32)(unsafe.Add(a, _consts[37]))
	dl = gt + tz
	mO = base.I64_trunc_sat_f64_u(base.F64_abs(s))
	*(*int64)(unsafe.Add(a, uint32(dl)+8)) = mO
	*(*int32)(unsafe.Add(a, uint32(dl))) = base.F64_lt(s, float64(0))
	if uint64(mO) < 4294967296 {
		goto fT
	}
	gu = 2
fU:
	*(*int32)(unsafe.Add(a, uint32(dl)+4)) = gu
	gv = gt
	goto fS
fT:
	gu = 1
	goto fU
fH:
	mP = -2243003720663040
	goto fI
ek:
	gx = 72
	gy = int32(*(*uint16)(unsafe.Add(a, uint32(fl<<1)+uint32(_consts[539]))))
	dm = fl * 12
	bl = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[540])))
	tH = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[541])))
	if uint32(tH) <= uint32(bl) {
		goto fV
	}
	*(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[540]))) = bl + gy
	tI = *(*int32)(unsafe.Add(a, _consts[542]))
	*(*uint8)(unsafe.Add(a, uint32(tI+int32(uint32(bl)>>4)))) = uint8(gx)
	bm = bl
fW:
	bn = e + bm
	*(*int64)(unsafe.Add(a, uint32(bn)+16)) = -536561674255944
	*(*int64)(unsafe.Add(a, uint32(bn)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = bm + 16
	*(*int32)(unsafe.Add(a, uint32(bn))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[774]))) = base.F64_convert_i32_u(bm)
	mV = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[773]))) = mV
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = mV
	EH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[498])))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = EH
	EI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[499])))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = EI
	EJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[774])))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = EJ
	Fn804(m, b+6784, b+2080, b+2064)
	a = m.M
	tK = m.ExcPending
	if tK != 0 {
		goto a
	}
	EK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[493]))) = EK
	EL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[492]))) = EL
	goto Z
fV:
	tJ = Fn1760(m, gy, gx)
	a = m.M
	bm = tJ
	goto fW
ay:
	Fn1758(m, 42, 68032)
	a = m.M
	v1 = m.ExcPending
	if v1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
fX:
	Fn1758(m, 42, 67216)
	a = m.M
	v0 = m.ExcPending
	if v0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bI:
	E5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[484])))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = E5
	E6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[485])))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = E6
	Fn1167(m, b+6784, b+2048)
	a = m.M
	tU = m.ExcPending
	if tU != 0 {
		goto a
	}
	E7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[487]))) = E7
	E8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[486]))) = E8
	goto bJ
Q:
	if bp != 72 {
		goto fY
	}
	if base.F64_gt(av, float64(-1)) == 0 {
		goto az
	}
	if base.F64_lt(av, float64(4.294967296e+09)) == 0 {
		goto az
	}
	V = base.I32_trunc_sat_f64_u(av)
fZ:
	if 2147483646 < uint32(V) {
		goto aA
	}
	if base.F64_ne(av, base.F64_convert_i32_u(V)) != 0 {
		goto aA
	}
	tX = *(*int32)(unsafe.Add(a, uint32(bo)))
	if uint32(tX) <= uint32(V) {
		goto v
	}
	tY = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	if uint32(tY) <= uint32(V) {
		goto v
	}
	tZ = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	ad = *(*int64)(unsafe.Add(a, uint32(e+tZ+V<<3)))
	if ad == 0 {
		goto v
	}
	if 18444492273895866367 < uint64(ad) {
		goto f0
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434]))) = ad
w:
	m7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[493]))) = m7
	Fx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[492]))) = Fx
	if base.I32_wrap_i64(m7) != 0 {
		goto f1
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[778]))) = base.F64_convert_i32_u(dn)
	m8 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[777]))) = m8
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = m8
	Fy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[778])))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = Fy
	Fn1040(m, b+6784, b+1904, V)
	a = m.M
	t3 = m.ExcPending
	if t3 != 0 {
		goto a
	}
	Fz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[493]))) = Fz
	FA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[492]))) = FA
f1:
	FB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[491]))) = FB
	FC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[492])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[490]))) = FC
x:
	FD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[491])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[453]))) = FD
	FE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[490])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[452]))) = FE
	cB = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = cB
	t4 = 3
	gB = int32(*(*uint8)(unsafe.Add(a, _consts[837])))
	gC = int32(*(*uint16)(unsafe.Add(a, uint32(gB<<1)+uint32(_consts[539]))))
	do = gB * 12
	bq = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[540])))
	t5 = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[541])))
	if uint32(t5) <= uint32(bq) {
		goto f2
	}
	*(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[540]))) = bq + gC
	t6 = *(*int32)(unsafe.Add(a, _consts[542]))
	t7 = 7
	*(*uint8)(unsafe.Add(a, uint32(t6+int32(uint32(bq)>>4)))) = uint8(t7)
	br = bq
f3:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[434]))) = base.F64_convert_i32_u(br)
	t9 = 0
	ua = *(*int32)(unsafe.Add(a, _consts[37]))
	bs = ua + br
	*(*uint16)(unsafe.Add(a, uint32(bs)+2)) = uint16(t4)
	*(*uint16)(unsafe.Add(a, uint32(bs))) = uint16(t9)
	*(*int64)(unsafe.Add(a, uint32(bs)+4)) = 65536
	gD = br + 16
	gE = 2147483647
	if uint32(gD) < uint32(gE) {
		goto f4
	}
	gF = gE
f5:
	*(*int32)(unsafe.Add(a, uint32(bs)+12)) = gF
	FF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[492]))) = FF
	FG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[493]))) = FG
	KL = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[492])))
	W = e + base.I32_trunc_sat_f64_u(KL)
	gG = 195
	*(*uint8)(unsafe.Add(a, uint32(W)+16)) = uint8(gG)
	*(*uint16)(unsafe.Add(a, uint32(W)+17)) = uint16(gG)
	*(*int64)(unsafe.Add(a, uint32(W)+24)) = 4681045410930753536
	*(*int64)(unsafe.Add(a, uint32(W)+32)) = 4681357122477228032
	*(*int64)(unsafe.Add(a, uint32(W)+40)) = 0
	ub = 3
	*(*uint16)(unsafe.Add(a, uint32(W))) = uint16(ub)
	gH = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[873])))
	if gH != 0 {
		goto f6
	}
	uc = 0
	ud = m.G0
	G = ud - 32
	m.G0 = G
	ue = *(*int32)(unsafe.Add(a, _consts[37]))
	aD = *(*int32)(unsafe.Add(a, uint32(ue)+uint32(_consts[874])))
	dp = Fn1828(m, aD, aD)
	a = m.M
	gI = aD << 3
	if gI == uc {
		goto f7
	}
	dq = *(*int32)(unsafe.Add(a, _consts[37]))
	uf = *(*int32)(unsafe.Add(a, uint32(dq+dp)+4))
	base.MemoryCopy(m, dq+uf, dq+98784, gI)
f7:
	if aD < 1 {
		goto f8
	}
	ug = 0
	uh = *(*int32)(unsafe.Add(a, _consts[37]))
	dr = 98784
	ds = ug
	dt = uh
f9:
	m9 = *(*int64)(unsafe.Add(a, uint32(dt+dr)))
	if m9&-8796093022208 != -1618481116086272 {
		gJ = dt
		goto ga
	}
	ui = Fn1837(m, base.I32_wrap_i64(m9))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(G)+16)) = base.F64_convert_i32_u(ui)
	na = 72
	*(*int64)(unsafe.Add(a, uint32(G)+24)) = na
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = na
	FH = *(*int64)(unsafe.Add(a, uint32(G)+16))
	*(*int64)(unsafe.Add(a, uint32(G))) = FH
	Fn1834(m, dp, ds, G)
	a = m.M
	uj = *(*int32)(unsafe.Add(a, _consts[37]))
	gJ = uj
ga:
	gK = ds + 1
	if aD != gK {
		dr = dr + 8
		ds = gK
		dt = gJ
		goto f9
	}
f8:
	m.G0 = G + 32
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[780]))) = base.F64_convert_i32_u(dp)
	nb = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[779]))) = nb
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = nb
	FI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[492])))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = FI
	FJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = FJ
	FK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[780])))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = FK
	Fn721(m, b+6784, b+1888, 1061544, b+1872)
	a = m.M
	uk = m.ExcPending
	if uk != 0 {
		goto a
	}
gb:
	nc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = nc
	nd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[492])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = nd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[244]))) = nd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[245]))) = nc
	FL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[453])))
	if FL&4294967167 != 67 {
		goto gc
	}
	ne = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[491])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[447]))) = ne
	nf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[490])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[446]))) = nf
	FM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[492])))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = FM
	FN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = FN
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = nf
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = ne
	Fn529(m, b+6784, b+1664, 80928, b+1648, 1061616, 1)
	a = m.M
	ul = m.ExcPending
	if ul != 0 {
		goto a
	}
	FO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[243]))) = FO
	FP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[242]))) = FP
gd:
	Gj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[446])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[448]))) = Gj
	Gk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[447])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[449]))) = Gk
	Gl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[453]))) = Gl
	Gm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[452]))) = Gm
	Gn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = Gn
	Go = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = Go
	Fn1867(m, b+6784, b+1632, 91592, 1248888)
	a = m.M
	ux = m.ExcPending
	if ux != 0 {
		goto a
	}
	nt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[245]))) = nt
	Gp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[244]))) = Gp
	nu = nt & 4294967295
	uy = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[449])))
	if uy != 1 {
		goto ge
	}
	gO = base.I32_wrap_i64(nu)
	if gO == 72 {
		goto gf
	}
	if gO != 0 {
		goto gg
	}
	Fn1758(m, 42, 67216)
	a = m.M
	uz = m.ExcPending
	if uz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	Fb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[505])))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = Fb
	Fc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[504])))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = Fc
	Fd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[486])))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = Fd
	Fe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[487])))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = Fe
	tV = Fn1862(m, b+2032, b+2016)
	a = m.M
	tW = m.ExcPending
	if tW != 0 {
		goto a
	}
	if tV != -1 {
		goto O
	}
	goto Q
v:
	m6 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435]))) = m6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434]))) = m6
	goto w
fY:
	if bp&-129 != 67 {
		goto gh
	}
	Fl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[484])))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = Fl
	Fm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[485])))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = Fm
	Fn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[504])))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = Fn
	Fo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[505])))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = Fo
	Fn584(m, b+6784, b+1968, b+1952)
	a = m.M
	t1 = m.ExcPending
	if t1 != 0 {
		goto a
	}
	Fp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[491]))) = Fp
	Fq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[490]))) = Fq
	goto x
az:
	if base.F64_gt(av, float64(0)) != 0 {
		goto gi
	}
	gA = 0
gj:
	V = gA
	goto fZ
gi:
	gA = -1
	goto gj
aA:
	Ff = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[484])))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = Ff
	Fg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[485])))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = Fg
	Fh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[504])))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = Fh
	Fi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[505])))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = Fi
	Fn1160(m, b+6784, b+1936, b+1920)
	a = m.M
	t0 = m.ExcPending
	if t0 != 0 {
		goto a
	}
	Fj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[491]))) = Fj
	Fk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[490]))) = Fk
	goto x
f0:
	if ad&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[434]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(ad)), float64(2.251799813685248e+15))
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435]))) = int64(uint64(ad)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[434]))) = base.F64_convert_i32_u(base.I32_wrap_i64(ad))
	goto w
gh:
	Fr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[484])))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = Fr
	Fs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[485])))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = Fs
	Ft = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[504])))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = Ft
	Fu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[505])))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = Fu
	Fn1160(m, b+6784, b+2000, b+1984)
	a = m.M
	t2 = m.ExcPending
	if t2 != 0 {
		goto a
	}
	Fv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[491]))) = Fv
	Fw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[490]))) = Fw
	goto x
f2:
	t8 = Fn1760(m, gC, 7)
	a = m.M
	br = t8
	goto f3
f4:
	gF = gD
	goto f5
f6:
	*(*uint16)(unsafe.Add(a, uint32(W)+6)) = uint16(gH)
	goto gb
gc:
	FQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[490])))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = FQ
	FR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[491])))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = FR
	Fn1867(m, b+6784, b+1856, 80912, 1248528)
	a = m.M
	um = m.ExcPending
	if um != 0 {
		goto a
	}
	eK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249]))) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248]))) = eL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[446]))) = eL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[447]))) = eK
	FS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[492])))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = FS
	FT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = FT
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = eL
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = eK
	Fn529(m, b+6784, b+1840, 80928, b+1824, 1061688, 1)
	a = m.M
	un = m.ExcPending
	if un != 0 {
		goto a
	}
	FU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[492])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[250]))) = FU
	FV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[251]))) = FV
	FW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[490])))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = FW
	FX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[491])))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = FX
	Fn1867(m, b+6784, b+1808, 71256, 1248600)
	a = m.M
	uo = m.ExcPending
	if uo != 0 {
		goto a
	}
	ng = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[467]))) = ng
	FY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[466]))) = FY
	if ng&4294967167 != 67 {
		goto gk
	}
	FZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[490])))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = FZ
	F0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[491])))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = F0
	Fn1867(m, b+6784, b+1792, 71256, 1248672)
	a = m.M
	up = m.ExcPending
	if up != 0 {
		goto a
	}
	nh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[473]))) = nh
	ni = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[472]))) = ni
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[468]))) = ni
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[469]))) = nh
gl:
	nk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[469])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = nk
	nl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[468])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = nl
	F1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[492])))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = F1
	F2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = F2
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = nl
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = nk
	Fn529(m, b+6784, b+1776, 71256, b+1760, 1061760, 1)
	a = m.M
	uq = m.ExcPending
	if uq != 0 {
		goto a
	}
	F3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[492])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[472]))) = F3
	F4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[473]))) = F4
	F5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[490])))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = F5
	F6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[491])))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = F6
	Fn1867(m, b+6784, b+1744, 71168, 1248744)
	a = m.M
	ur = m.ExcPending
	if ur != 0 {
		goto a
	}
	eM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[475]))) = eM
	F7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[474]))) = F7
	if eM == 0 {
		goto gm
	}
	if eM != 7 {
		goto aB
	}
	KM = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[474])))
	if base.I32_trunc_sat_f64_u(KM) != 0 {
		goto aB
	}
gm:
	nm = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[475]))) = nm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[474]))) = nm
gn:
	nr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[475])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = nr
	ns = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[474])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = ns
	Gf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[492])))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = Gf
	Gg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = Gg
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = ns
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = nr
	Fn529(m, b+6784, b+1696, 71168, b+1680, 1061832, 1)
	a = m.M
	uw = m.ExcPending
	if uw != 0 {
		goto a
	}
	Gh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[243]))) = Gh
	Gi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[242]))) = Gi
	goto gd
gk:
	nj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[469]))) = nj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[468]))) = nj
	goto gl
aB:
	F8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[490])))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = F8
	F9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[491])))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = F9
	Fn1867(m, b+6784, b+1728, 71168, 1248816)
	a = m.M
	us = m.ExcPending
	if us != 0 {
		goto a
	}
	nn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[455]))) = nn
	no = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[454]))) = no
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = no
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = nn
	gL = b + 1712
	gM = 71184
	gN = 15
	np = *(*int64)(unsafe.Add(a, uint32(gL)+8))
	if np&-129 == 67 {
		goto gp
	}
	aE = 0
c:
	if aE != 0 {
		goto gq
	}
	pW = float64(0)
gr:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[458]))) = pW
	nq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[459]))) = nq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[475]))) = nq
	Ge = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[458])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[474]))) = Ge
	goto gn
gp:
	KN = *(*float64)(unsafe.Add(a, uint32(gL)))
	du = base.I32_trunc_sat_f64_u(KN)
	if gM == du {
		aE = 1
		goto c
	}
	ut = 0
	dv = *(*int32)(unsafe.Add(a, _consts[37]))
	dw = dv + du
	uu = *(*int32)(unsafe.Add(a, uint32(dw)))
	if uu != gN {
		goto gs
	}
	if np == 195 {
		goto gt
	}
	uv = Fn1848(m, gM, du, gN)
	a = m.M
	aE = uv
	goto c
gs:
	aE = ut
	goto c
gt:
	Ga = *(*int64)(unsafe.Add(a, uint32(dw+4)))
	Gb = *(*int64)(unsafe.Add(a, uint32(dv)+uint32(_consts[871])))
	Gc = *(*int64)(unsafe.Add(a, uint32(dw+11)))
	Gd = *(*int64)(unsafe.Add(a, uint32(dv)+uint32(_consts[872])))
	aE = base.B2i32(Ga == Gb) & base.B2i32(Gc == Gd)
	goto c
gq:
	pW = float64(71184)
	goto gr
y:
	Hd = *(*int64)(unsafe.Add(a, uint32(bv)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[467]))) = Hd
	He = *(*int64)(unsafe.Add(a, uint32(bv)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[466]))) = He
	gS = int32(*(*uint8)(unsafe.Add(a, _consts[837])))
	gT = int32(*(*uint16)(unsafe.Add(a, uint32(gS<<1)+uint32(_consts[539]))))
	dx = gS * 12
	bw = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[540])))
	uK = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[541])))
	if uint32(uK) <= uint32(bw) {
		goto gu
	}
	*(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[540]))) = bw + gT
	uL = *(*int32)(unsafe.Add(a, _consts[542]))
	uM = 72
	*(*uint8)(unsafe.Add(a, uint32(uL+int32(uint32(bw)>>4)))) = uint8(uM)
	aF = bw
gv:
	uO = 0
	gU = *(*int32)(unsafe.Add(a, _consts[37]))
	bx = gU + aF
	*(*int32)(unsafe.Add(a, uint32(bx)+12)) = uO
	*(*int32)(unsafe.Add(a, uint32(bx)+8)) = 4
	gV = aF + 16
	*(*int32)(unsafe.Add(a, uint32(bx)+4)) = gV
	*(*int32)(unsafe.Add(a, uint32(bx))) = 0
	base.MemoryFill(m, gU+gV, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(e+aF))) = 0
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[452]))) = base.F64_convert_i32_u(aF)
	nJ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[453]))) = nJ
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = nJ
	Hf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[452])))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = Hf
	Hg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = Hg
	Hh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = Hh
	Fn222(m, b+6784, l1, b+1264, b+1248)
	a = m.M
	uP = m.ExcPending
	if uP != 0 {
		goto a
	}
	Hi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[480])))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = Hi
	Hj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[481])))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = Hj
	Hk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[452])))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = Hk
	Hl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[453])))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = Hl
	Fn1179(m, b+6784, b+1232, b+1216)
	a = m.M
	uQ = m.ExcPending
	if uQ != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[499])))
	if ae == 0 {
		goto ay
	}
	KQ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[498])))
	aG = base.I32_trunc_sat_f64_u(KQ)
	if ae != 7 {
		goto gw
	}
	if aG == 0 {
		goto ay
	}
gw:
	Hm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[446])))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = Hm
	Hn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[447])))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = Hn
	Fn252(m, b+6784, l1, b+1200)
	a = m.M
	uR = m.ExcPending
	if uR != 0 {
		goto a
	}
	Ho = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[469]))) = Ho
	Hp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[468]))) = Hp
	nK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[473]))) = nK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[472]))) = 4681526447267905536
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[475]))) = nK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[474]))) = 4680353268361068544
	uS = base.B2i32(ae&4294967295 != 72)
	if ae&4294967295 != 72 {
		goto gx
	}
	uT = *(*int32)(unsafe.Add(a, uint32(e+aG)+12))
	if uT == 0 {
		goto gy
	}
	nL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[499])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[461]))) = nL
	nM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[498])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[460]))) = nM
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = nM
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = nL
	Fn1867(m, b+6944, b+1088, 68168, 1249032)
	a = m.M
	uU = m.ExcPending
	if uU != 0 {
		goto a
	}
	nN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[463])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[255]))) = nN
	nO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[462])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[254]))) = nO
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = nO
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = nN
	Hq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[498])))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = Hq
	Hr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[499])))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = Hr
	Hs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[472])))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = Hs
	Ht = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[473])))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = Ht
	Hu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[469])))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = Hu
	Hv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[468])))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = Hv
	Hw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[475])))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = Hw
	Hx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[474])))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = Hx
	Fn1696(m, b+6784, b+1072, b+1056, b+1040, b+1024, b+1008)
	a = m.M
	uV = m.ExcPending
	if uV != 0 {
		goto a
	}
	Hy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[459]))) = Hy
	Hz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[458]))) = Hz
gz:
	HL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[459])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[455]))) = HL
	HM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[458])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[454]))) = HM
gA:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[459]))) = 2
	HX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	od = HX & 4294967167
	if od == 67 {
		goto gB
	}
	pX = float64(0)
gC:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[458]))) = pX
	if od != 67 {
		goto gD
	}
	HY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = HY
	HZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = HZ
	Fn252(m, b+6960, l1, b+912)
	a = m.M
	vc = m.ExcPending
	if vc != 0 {
		goto a
	}
	oe = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[463]))) = oe
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[462]))) = 4681519300442324992
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[255]))) = oe
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[254]))) = 4680353268361068544
	if ae&4294967295 != 72 {
		goto gE
	}
	vd = *(*int32)(unsafe.Add(a, uint32(e+aG)+12))
	if vd == 0 {
		goto gF
	}
	of = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[499])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = of
	og = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[498])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = og
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = og
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = of
	Fn1867(m, b+6864, b+800, 68168, 1249104)
	a = m.M
	ve = m.ExcPending
	if ve != 0 {
		goto a
	}
	oh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = oh
	oi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = oi
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = oi
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = oh
	H0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[498])))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = H0
	H1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[499])))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = H1
	H2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[462])))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = H2
	H3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[463])))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = H3
	H4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[461])))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = H4
	H5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[460])))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = H5
	H6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[255])))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = H6
	H7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[254])))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = H7
	Fn1696(m, b+6896, b+784, b+768, b+752, b+736, b+720)
	a = m.M
	vf = m.ExcPending
	if vf != 0 {
		goto a
	}
gG:
	Ij = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[257]))) = Ij
	Ik = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[256]))) = Ik
gH:
	Iv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[257])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[459]))) = Iv
	Iw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[256])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[458]))) = Iw
gD:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[461]))) = 2
	Ix = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	oH = Ix & 4294967167
	if oH == 67 {
		goto gI
	}
	pY = float64(0)
gJ:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[460]))) = pY
	if oH != 67 {
		goto gK
	}
	Iy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = Iy
	Iz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = Iz
	Fn252(m, b+6784, l1, b+624)
	a = m.M
	vw = m.ExcPending
	if vw != 0 {
		goto a
	}
	IA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[463]))) = IA
	IB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[462]))) = IB
	oI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[255]))) = oI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[254]))) = 4681520399953952768
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[257]))) = oI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[256]))) = 4680353268361068544
	if ae&4294967295 != 72 {
		goto gL
	}
	vx = *(*int32)(unsafe.Add(a, uint32(e+aG)+12))
	if vx == 0 {
		goto gM
	}
	oJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[499])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = oJ
	oK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[498])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = oK
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = oK
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = oJ
	Fn1867(m, b+6848, b+512, 68168, 1249176)
	a = m.M
	vy = m.ExcPending
	if vy != 0 {
		goto a
	}
	oL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = oL
	oM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = oM
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = oM
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = oL
	IC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[498])))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = IC
	ID = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[499])))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ID
	IE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[254])))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = IE
	IF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[255])))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = IF
	IG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[463])))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = IG
	IH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[462])))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = IH
	II = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[257])))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = II
	IJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[256])))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = IJ
	Fn1696(m, b+6880, b+496, b+480, b+464, b+448, b+432)
	a = m.M
	vz = m.ExcPending
	if vz != 0 {
		goto a
	}
gN:
	IV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = IV
	IW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = IW
gO:
	I9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[461]))) = I9
	Ja = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[460]))) = Ja
gK:
	Jb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[498])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = Jb
	Jc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[499])))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = Jc
	Jd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = Jd
	Je = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = Je
	Fn254(m, b+6784, l1, b+336, b+320)
	a = m.M
	vQ = m.ExcPending
	if vQ != 0 {
		goto a
	}
	if ae&4294967295 != 72 {
		goto gP
	}
	vR = *(*int32)(unsafe.Add(a, uint32(e+aG)+12))
	if vR == 0 {
		goto gQ
	}
	o9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[499])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[257]))) = o9
	pa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[498])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[256]))) = pa
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = pa
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = o9
	Fn1867(m, b+6784, b+240, 68168, 1249248)
	a = m.M
	vS = m.ExcPending
	if vS != 0 {
		goto a
	}
	eR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = eS
	pb = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[301]))) = pb
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = pb
	pc = 4681522049221394432
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = pc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[300]))) = pc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = eS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = eR
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eS
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = eR
	Jf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[498])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Jf
	Jg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[499])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Jg
	Fn1159(m, b+6928, b+224, b+208, b+192)
	a = m.M
	vT = m.ExcPending
	if vT != 0 {
		goto a
	}
gR:
	Jm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[255])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[463]))) = Jm
	Jn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[254])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[462]))) = Jn
gS:
	Js = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[504])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[490]))) = Js
	Jt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[505])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[491]))) = Jt
	KR = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[490])))
	pZ = base.F64_add(KR, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = pZ
	av = pZ
	goto bH
gT:
	nE = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = nE
	GX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[244])))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = GX
	GY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[245])))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = GY
	GZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[446])))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = GZ
	G1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[447])))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = G1
	nF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = nF
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = nF
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = nE
	Fn794(m, b+6976, b+1616, b+1600, b+1584)
	a = m.M
	uH = m.ExcPending
	if uH != 0 {
		goto a
	}
	G2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[459])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249]))) = G2
	G3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[458])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248]))) = G3
	G4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = G4
	G5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = G5
	Fn1867(m, b+6784, b+1568, 91720, 1248960)
	a = m.M
	uI = m.ExcPending
	if uI != 0 {
		goto a
	}
	nG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[251]))) = nG
	G6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[250]))) = G6
	if base.I32_wrap_i64(nG) == 0 {
		goto fX
	}
	nH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[362]))) = nH
	nI = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363]))) = nI
	G7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[250])))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = G7
	G8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[251])))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = G8
	G9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[446])))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = G9
	Ha = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[447])))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = Ha
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = nH
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = nI
	Fn794(m, b+6784, b+1552, b+1536, b+1520)
	a = m.M
	uJ = m.ExcPending
	if uJ != 0 {
		goto a
	}
	Hb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[459]))) = Hb
	Hc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[458]))) = Hc
	bv = b + 6976
	goto y
aC:
	GE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[251])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249]))) = GE
	GF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[250])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248]))) = GF
	GG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = GG
	GH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = GH
	Fn1867(m, b+6784, b+1392, 91720, 1248960)
	a = m.M
	uD = m.ExcPending
	if uD != 0 {
		goto a
	}
	nz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[251]))) = nz
	GI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[250]))) = GI
	gQ = base.I32_wrap_i64(nz)
	if gQ == 72 {
		goto gU
	}
	if gQ != 0 {
		goto gV
	}
	Fn1758(m, 42, 67216)
	a = m.M
	uE = m.ExcPending
	if uE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
gg:
	nx = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[785]))) = nx
	ny = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[786]))) = ny
	Gy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[244])))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = Gy
	Gz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[245])))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = Gz
	GA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[446])))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = GA
	GB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[447])))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = GB
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = nx
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = ny
	Fn794(m, b+6784, b+1440, b+1424, b+1408)
	a = m.M
	uC = m.ExcPending
	if uC != 0 {
		goto a
	}
	GC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[251]))) = GC
	GD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[250]))) = GD
	goto aC
ge:
	if nu != 0 {
		goto gT
	}
	Fn1758(m, 42, 67216)
	a = m.M
	uB = m.ExcPending
	if uB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
gf:
	KO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[244])))
	aS = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[448])))
	if base.F64_gt(aS, float64(-1)) == 0 {
		goto aD
	}
	if base.F64_lt(aS, float64(4.294967296e+09)) == 0 {
		goto aD
	}
	bt = base.I32_trunc_sat_f64_u(aS)
gW:
	if 2147483646 < uint32(bt) {
		goto aE
	}
	if base.F64_ne(aS, base.F64_convert_i32_u(bt)) != 0 {
		goto aE
	}
	eN = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[781]))) = eN
	eO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[782]))) = eO
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = eO
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = eN
	Fn1834(m, base.I32_trunc_sat_f64_u(KO), bt, b+1456)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[467]))) = eN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[466]))) = eO
gX:
	Gw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[467])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[251]))) = Gw
	Gx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[466])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[250]))) = Gx
	goto aC
aD:
	if base.F64_gt(aS, float64(0)) != 0 {
		goto gY
	}
	gP = 0
gZ:
	bt = gP
	goto gW
gY:
	gP = -1
	goto gZ
aE:
	nv = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[787]))) = nv
	nw = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[788]))) = nw
	Gq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[244])))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = Gq
	Gr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[245])))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = Gr
	Gs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[446])))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = Gs
	Gt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[447])))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = Gt
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = nv
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = nw
	Fn794(m, b+6784, b+1504, b+1488, b+1472)
	a = m.M
	uA = m.ExcPending
	if uA != 0 {
		goto a
	}
	Gu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[467]))) = Gu
	Gv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[466]))) = Gv
	goto gX
gV:
	nC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[358]))) = nC
	nD = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[359]))) = nD
	GR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[250])))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = GR
	GS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[251])))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = GS
	GT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[446])))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = GT
	GU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[447])))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = GU
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = nC
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = nD
	Fn794(m, b+6784, b+1312, b+1296, b+1280)
	a = m.M
	uG = m.ExcPending
	if uG != 0 {
		goto a
	}
	GV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[469]))) = GV
	GW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[468]))) = GW
	bv = b + 7168
	goto y
gU:
	KP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[250])))
	aT = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[448])))
	if base.F64_gt(aT, float64(-1)) == 0 {
		goto aF
	}
	if base.F64_lt(aT, float64(4.294967296e+09)) == 0 {
		goto aF
	}
	bu = base.I32_trunc_sat_f64_u(aT)
g0:
	if 2147483646 < uint32(bu) {
		goto aG
	}
	if base.F64_ne(aT, base.F64_convert_i32_u(bu)) != 0 {
		goto aG
	}
	eP = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = eP
	eQ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = eQ
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = eQ
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = eP
	Fn1834(m, base.I32_trunc_sat_f64_u(KP), bu, b+1328)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[473]))) = eP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[472]))) = eQ
g1:
	GP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[473])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[469]))) = GP
	GQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[472])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[468]))) = GQ
	bv = b + 7168
	goto y
aF:
	if base.F64_gt(aT, float64(0)) != 0 {
		goto g2
	}
	gR = 0
g3:
	bu = gR
	goto g0
g2:
	gR = -1
	goto g3
aG:
	nA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[356]))) = nA
	nB = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[357]))) = nB
	GJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[250])))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = GJ
	GK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[251])))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = GK
	GL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[446])))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = GL
	GM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[447])))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = GM
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = nA
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = nB
	Fn794(m, b+6784, b+1376, b+1360, b+1344)
	a = m.M
	uF = m.ExcPending
	if uF != 0 {
		goto a
	}
	GN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[473]))) = GN
	GO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[472]))) = GO
	goto g1
gu:
	uN = Fn1760(m, gT, 72)
	a = m.M
	aF = uN
	goto gv
gx:
	n9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[499])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[255]))) = n9
	oa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[498])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[254]))) = oa
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = oa
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = n9
	Fn1867(m, b+6912, b+1184, 68168, 1285176)
	a = m.M
	va = m.ExcPending
	if va != 0 {
		goto a
	}
	ob = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[257])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = ob
	oc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[256])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = oc
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = oc
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ob
	HN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[498])))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = HN
	HO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[499])))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = HO
	HP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[472])))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = HP
	HQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[473])))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = HQ
	HR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[469])))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = HR
	HS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[468])))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = HS
	HT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[475])))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = HT
	HU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[474])))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = HU
	Fn1696(m, b+6784, b+1168, b+1152, b+1136, b+1120, b+1104)
	a = m.M
	vb = m.ExcPending
	if vb != 0 {
		goto a
	}
	HV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[455]))) = HV
	HW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[454]))) = HW
	goto gA
gy:
	gW = 72
	gX = int32(*(*uint16)(unsafe.Add(a, uint32(ai<<1)+uint32(_consts[539]))))
	dy = ai * 12
	by = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[540])))
	uW = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[541])))
	if uint32(uW) <= uint32(by) {
		goto g4
	}
	*(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[540]))) = by + gX
	uX = *(*int32)(unsafe.Add(a, _consts[542]))
	*(*uint8)(unsafe.Add(a, uint32(uX+int32(uint32(by)>>4)))) = uint8(gW)
	X = by
g5:
	bz = e + X
	nP = 3
	*(*int64)(unsafe.Add(a, uint32(bz)+8)) = nP
	*(*int32)(unsafe.Add(a, uint32(bz)+4)) = X + 16
	*(*int32)(unsafe.Add(a, uint32(bz))) = 0
	HA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[473])))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = HA
	HB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[472])))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = HB
	gY = b + 992
	t = *(*float64)(unsafe.Add(a, uint32(gY)))
	nQ = *(*int64)(unsafe.Add(a, uint32(gY)+8))
	nR = nQ + -1
	if uint64(nP) < uint64(nR) {
		goto z
	}
	switch base.I32_wrap_i64(nR) {
	default:
	case 1, 2:
		goto z
	case 3:
		goto g6
	}
	nS = base.I64_reinterpret_f64(t)
	if 18444492273895866367 < uint64(nS) {
		goto g7
	}
	nT = nS
g8:
	cC = nT
aH:
	u1 = 0
	u2 = *(*int32)(unsafe.Add(a, _consts[37]))
	g2 = u2 + X
	*(*int32)(unsafe.Add(a, uint32(g2))) = 1
	if cC == 0 {
		goto g9
	}
	nV = cC
ha:
	*(*int64)(unsafe.Add(a, uint32(g2+u1)+16)) = nV
	HC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[469])))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = HC
	HD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[468])))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = HD
	g3 = b + 976
	u = *(*float64)(unsafe.Add(a, uint32(g3)))
	nW = *(*int64)(unsafe.Add(a, uint32(g3)+8))
	nX = nW + -1
	if 3 < uint64(nX) {
		goto A
	}
	switch base.I32_wrap_i64(nX) {
	default:
	case 1, 2:
		goto A
	case 3:
		goto hb
	}
	nY = base.I64_reinterpret_f64(u)
	if 18444492273895866367 < uint64(nY) {
		goto hc
	}
	nZ = nY
hd:
	cD = nZ
aI:
	u5 = *(*int32)(unsafe.Add(a, _consts[37]))
	g7 = u5 + X
	*(*int32)(unsafe.Add(a, uint32(g7))) = 2
	if cD == 0 {
		goto he
	}
	n1 = cD
hf:
	*(*int64)(unsafe.Add(a, uint32(g7+8)+16)) = n1
	HE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[475])))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = HE
	HF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[474])))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = HF
	g8 = b + 960
	v = *(*float64)(unsafe.Add(a, uint32(g8)))
	n2 = *(*int64)(unsafe.Add(a, uint32(g8)+8))
	n3 = n2 + -1
	if 3 < uint64(n3) {
		goto B
	}
	switch base.I32_wrap_i64(n3) {
	default:
	case 1, 2:
		goto B
	case 3:
		goto hg
	}
	n4 = base.I64_reinterpret_f64(v)
	if 18444492273895866367 < uint64(n4) {
		goto hh
	}
	n5 = n4
hi:
	cE = n5
aJ:
	u8 = *(*int32)(unsafe.Add(a, _consts[37]))
	hc = u8 + X
	*(*int32)(unsafe.Add(a, uint32(hc))) = 3
	if cE == 0 {
		goto hj
	}
	n7 = cE
hk:
	*(*int64)(unsafe.Add(a, uint32(hc+16)+16)) = n7
	*(*int32)(unsafe.Add(a, uint32(bz))) = 3
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[364]))) = base.F64_convert_i32_u(X)
	n8 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[365]))) = n8
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = n8
	HG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[498])))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = HG
	HH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[499])))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = HH
	HI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364])))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = HI
	Fn804(m, b+6784, b+944, b+928)
	a = m.M
	u9 = m.ExcPending
	if u9 != 0 {
		goto a
	}
	HJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[459]))) = HJ
	HK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[458]))) = HK
	goto gz
g4:
	uY = Fn1760(m, gX, gW)
	a = m.M
	X = uY
	goto g5
z:
	cC = nQ<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(t)) | -2251799813685248
	goto aH
g6:
	if base.F64_ge(t, float64(0)) == 0 {
		goto hl
	}
	if base.F64_lt(t, float64(4.294967296e+09)) != 0 {
		goto z
	}
hl:
	if base.F64_ge(t, float64(2.251799813685248e+15)) == 0 {
		goto aK
	}
	if base.F64_lt(t, float64(2.251804108652544e+15)) == 0 {
		goto aK
	}
	g1 = base.I32_trunc_sat_f64_u(base.F64_add(t, float64(-2.251799813685248e+15)))
hm:
	cC = base.I64_extend_i32_u(g1) | -2212217395085312
	goto aH
g7:
	nT = 9221120237041090560
	goto g8
aK:
	uZ = 0
	gZ = Fn1738(m, uZ, 4)
	a = m.M
	u0 = *(*int32)(unsafe.Add(a, _consts[37]))
	dz = gZ + u0
	nU = base.I64_trunc_sat_f64_u(base.F64_abs(t))
	*(*int64)(unsafe.Add(a, uint32(dz)+8)) = nU
	*(*int32)(unsafe.Add(a, uint32(dz))) = base.F64_lt(t, float64(0))
	if uint64(nU) < 4294967296 {
		goto hn
	}
	g0 = 2
ho:
	*(*int32)(unsafe.Add(a, uint32(dz)+4)) = g0
	g1 = gZ
	goto hm
hn:
	g0 = 1
	goto ho
g9:
	nV = -2243003720663040
	goto ha
A:
	cD = nW<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(u)) | -2251799813685248
	goto aI
hb:
	if base.F64_ge(u, float64(0)) == 0 {
		goto hp
	}
	if base.F64_lt(u, float64(4.294967296e+09)) != 0 {
		goto A
	}
hp:
	if base.F64_ge(u, float64(2.251799813685248e+15)) == 0 {
		goto aL
	}
	if base.F64_lt(u, float64(2.251804108652544e+15)) == 0 {
		goto aL
	}
	g6 = base.I32_trunc_sat_f64_u(base.F64_add(u, float64(-2.251799813685248e+15)))
hq:
	cD = base.I64_extend_i32_u(g6) | -2212217395085312
	goto aI
hc:
	nZ = 9221120237041090560
	goto hd
aL:
	u3 = 0
	g4 = Fn1738(m, u3, 4)
	a = m.M
	u4 = *(*int32)(unsafe.Add(a, _consts[37]))
	dA = g4 + u4
	n0 = base.I64_trunc_sat_f64_u(base.F64_abs(u))
	*(*int64)(unsafe.Add(a, uint32(dA)+8)) = n0
	*(*int32)(unsafe.Add(a, uint32(dA))) = base.F64_lt(u, float64(0))
	if uint64(n0) < 4294967296 {
		goto hr
	}
	g5 = 2
hs:
	*(*int32)(unsafe.Add(a, uint32(dA)+4)) = g5
	g6 = g4
	goto hq
hr:
	g5 = 1
	goto hs
he:
	n1 = -2243003720663040
	goto hf
B:
	cE = n2<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(v)) | -2251799813685248
	goto aJ
hg:
	if base.F64_ge(v, float64(0)) == 0 {
		goto ht
	}
	if base.F64_lt(v, float64(4.294967296e+09)) != 0 {
		goto B
	}
ht:
	if base.F64_ge(v, float64(2.251799813685248e+15)) == 0 {
		goto aM
	}
	if base.F64_lt(v, float64(2.251804108652544e+15)) == 0 {
		goto aM
	}
	hb = base.I32_trunc_sat_f64_u(base.F64_add(v, float64(-2.251799813685248e+15)))
hu:
	cE = base.I64_extend_i32_u(hb) | -2212217395085312
	goto aJ
hh:
	n5 = 9221120237041090560
	goto hi
aM:
	u6 = 0
	g9 = Fn1738(m, u6, 4)
	a = m.M
	u7 = *(*int32)(unsafe.Add(a, _consts[37]))
	dB = g9 + u7
	n6 = base.I64_trunc_sat_f64_u(base.F64_abs(v))
	*(*int64)(unsafe.Add(a, uint32(dB)+8)) = n6
	*(*int32)(unsafe.Add(a, uint32(dB))) = base.F64_lt(v, float64(0))
	if uint64(n6) < 4294967296 {
		goto hv
	}
	ha = 2
hw:
	*(*int32)(unsafe.Add(a, uint32(dB)+4)) = ha
	hb = g9
	goto hu
hv:
	ha = 1
	goto hw
hj:
	n7 = -2243003720663040
	goto hk
gB:
	pX = float64(1)
	goto gC
gE:
	oD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[499])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = oD
	oE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[498])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = oE
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = oE
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = oD
	Fn1867(m, b+6832, b+896, 68168, 1285248)
	a = m.M
	vu = m.ExcPending
	if vu != 0 {
		goto a
	}
	oF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429]))) = oF
	oG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[428]))) = oG
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = oG
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = oF
	Il = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[498])))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = Il
	Im = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[499])))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = Im
	In = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[462])))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = In
	Io = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[463])))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = Io
	Ip = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[461])))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = Ip
	Iq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[460])))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = Iq
	Ir = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[255])))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = Ir
	Is = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[254])))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = Is
	Fn1696(m, b+6784, b+880, b+864, b+848, b+832, b+816)
	a = m.M
	vv = m.ExcPending
	if vv != 0 {
		goto a
	}
	It = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[257]))) = It
	Iu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[256]))) = Iu
	goto gH
gF:
	hd = 72
	he = int32(*(*uint16)(unsafe.Add(a, uint32(ai<<1)+uint32(_consts[539]))))
	dC = ai * 12
	bA = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[540])))
	vg = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[541])))
	if uint32(vg) <= uint32(bA) {
		goto hx
	}
	*(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[540]))) = bA + he
	vh = *(*int32)(unsafe.Add(a, _consts[542]))
	*(*uint8)(unsafe.Add(a, uint32(vh+int32(uint32(bA)>>4)))) = uint8(hd)
	Y = bA
hy:
	bB = e + Y
	oj = 3
	*(*int64)(unsafe.Add(a, uint32(bB)+8)) = oj
	*(*int32)(unsafe.Add(a, uint32(bB)+4)) = Y + 16
	*(*int32)(unsafe.Add(a, uint32(bB))) = 0
	H8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[463])))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = H8
	H9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[462])))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = H9
	hf = b + 704
	w = *(*float64)(unsafe.Add(a, uint32(hf)))
	ok = *(*int64)(unsafe.Add(a, uint32(hf)+8))
	ol = ok + -1
	if uint64(oj) < uint64(ol) {
		goto C
	}
	switch base.I32_wrap_i64(ol) {
	default:
	case 1, 2:
		goto C
	case 3:
		goto hz
	}
	om = base.I64_reinterpret_f64(w)
	if 18444492273895866367 < uint64(om) {
		goto hA
	}
	on = om
hB:
	cF = on
aN:
	vl = 0
	vm = *(*int32)(unsafe.Add(a, _consts[37]))
	hj = vm + Y
	*(*int32)(unsafe.Add(a, uint32(hj))) = 1
	if cF == 0 {
		goto hC
	}
	op = cF
hD:
	*(*int64)(unsafe.Add(a, uint32(hj+vl)+16)) = op
	Ia = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[461])))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = Ia
	Ib = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[460])))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = Ib
	hk = b + 688
	x = *(*float64)(unsafe.Add(a, uint32(hk)))
	oq = *(*int64)(unsafe.Add(a, uint32(hk)+8))
	or = oq + -1
	if 3 < uint64(or) {
		goto D
	}
	switch base.I32_wrap_i64(or) {
	default:
	case 1, 2:
		goto D
	case 3:
		goto hE
	}
	os = base.I64_reinterpret_f64(x)
	if 18444492273895866367 < uint64(os) {
		goto hF
	}
	ot = os
hG:
	cG = ot
aO:
	vp = *(*int32)(unsafe.Add(a, _consts[37]))
	ho = vp + Y
	*(*int32)(unsafe.Add(a, uint32(ho))) = 2
	if cG == 0 {
		goto hH
	}
	ov = cG
hI:
	*(*int64)(unsafe.Add(a, uint32(ho+8)+16)) = ov
	Ic = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[255])))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = Ic
	Id = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[254])))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = Id
	hp = b + 672
	y = *(*float64)(unsafe.Add(a, uint32(hp)))
	ow = *(*int64)(unsafe.Add(a, uint32(hp)+8))
	ox = ow + -1
	if 3 < uint64(ox) {
		goto E
	}
	switch base.I32_wrap_i64(ox) {
	default:
	case 1, 2:
		goto E
	case 3:
		goto hJ
	}
	oy = base.I64_reinterpret_f64(y)
	if 18444492273895866367 < uint64(oy) {
		goto hK
	}
	oz = oy
hL:
	cH = oz
aP:
	vs = *(*int32)(unsafe.Add(a, _consts[37]))
	ht = vs + Y
	*(*int32)(unsafe.Add(a, uint32(ht))) = 3
	if cH == 0 {
		goto hM
	}
	oB = cH
hN:
	*(*int64)(unsafe.Add(a, uint32(ht+16)+16)) = oB
	*(*int32)(unsafe.Add(a, uint32(bB))) = 3
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[294]))) = base.F64_convert_i32_u(Y)
	oC = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[295]))) = oC
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = oC
	Ie = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[498])))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = Ie
	If = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[499])))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = If
	Ig = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[294])))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = Ig
	Fn804(m, b+6784, b+656, b+640)
	a = m.M
	vt = m.ExcPending
	if vt != 0 {
		goto a
	}
	Ih = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = Ih
	Ii = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = Ii
	goto gG
hx:
	vi = Fn1760(m, he, hd)
	a = m.M
	Y = vi
	goto hy
C:
	cF = ok<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(w)) | -2251799813685248
	goto aN
hz:
	if base.F64_ge(w, float64(0)) == 0 {
		goto hO
	}
	if base.F64_lt(w, float64(4.294967296e+09)) != 0 {
		goto C
	}
hO:
	if base.F64_ge(w, float64(2.251799813685248e+15)) == 0 {
		goto aQ
	}
	if base.F64_lt(w, float64(2.251804108652544e+15)) == 0 {
		goto aQ
	}
	hi = base.I32_trunc_sat_f64_u(base.F64_add(w, float64(-2.251799813685248e+15)))
hP:
	cF = base.I64_extend_i32_u(hi) | -2212217395085312
	goto aN
hA:
	on = 9221120237041090560
	goto hB
aQ:
	vj = 0
	hg = Fn1738(m, vj, 4)
	a = m.M
	vk = *(*int32)(unsafe.Add(a, _consts[37]))
	dD = hg + vk
	oo = base.I64_trunc_sat_f64_u(base.F64_abs(w))
	*(*int64)(unsafe.Add(a, uint32(dD)+8)) = oo
	*(*int32)(unsafe.Add(a, uint32(dD))) = base.F64_lt(w, float64(0))
	if uint64(oo) < 4294967296 {
		goto hQ
	}
	hh = 2
hR:
	*(*int32)(unsafe.Add(a, uint32(dD)+4)) = hh
	hi = hg
	goto hP
hQ:
	hh = 1
	goto hR
hC:
	op = -2243003720663040
	goto hD
D:
	cG = oq<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(x)) | -2251799813685248
	goto aO
hE:
	if base.F64_ge(x, float64(0)) == 0 {
		goto hS
	}
	if base.F64_lt(x, float64(4.294967296e+09)) != 0 {
		goto D
	}
hS:
	if base.F64_ge(x, float64(2.251799813685248e+15)) == 0 {
		goto aR
	}
	if base.F64_lt(x, float64(2.251804108652544e+15)) == 0 {
		goto aR
	}
	hn = base.I32_trunc_sat_f64_u(base.F64_add(x, float64(-2.251799813685248e+15)))
hT:
	cG = base.I64_extend_i32_u(hn) | -2212217395085312
	goto aO
hF:
	ot = 9221120237041090560
	goto hG
aR:
	vn = 0
	hl = Fn1738(m, vn, 4)
	a = m.M
	vo = *(*int32)(unsafe.Add(a, _consts[37]))
	dE = hl + vo
	ou = base.I64_trunc_sat_f64_u(base.F64_abs(x))
	*(*int64)(unsafe.Add(a, uint32(dE)+8)) = ou
	*(*int32)(unsafe.Add(a, uint32(dE))) = base.F64_lt(x, float64(0))
	if uint64(ou) < 4294967296 {
		goto hU
	}
	hm = 2
hV:
	*(*int32)(unsafe.Add(a, uint32(dE)+4)) = hm
	hn = hl
	goto hT
hU:
	hm = 1
	goto hV
hH:
	ov = -2243003720663040
	goto hI
E:
	cH = ow<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(y)) | -2251799813685248
	goto aP
hJ:
	if base.F64_ge(y, float64(0)) == 0 {
		goto hW
	}
	if base.F64_lt(y, float64(4.294967296e+09)) != 0 {
		goto E
	}
hW:
	if base.F64_ge(y, float64(2.251799813685248e+15)) == 0 {
		goto aS
	}
	if base.F64_lt(y, float64(2.251804108652544e+15)) == 0 {
		goto aS
	}
	hs = base.I32_trunc_sat_f64_u(base.F64_add(y, float64(-2.251799813685248e+15)))
hX:
	cH = base.I64_extend_i32_u(hs) | -2212217395085312
	goto aP
hK:
	oz = 9221120237041090560
	goto hL
aS:
	vq = 0
	hq = Fn1738(m, vq, 4)
	a = m.M
	vr = *(*int32)(unsafe.Add(a, _consts[37]))
	dF = hq + vr
	oA = base.I64_trunc_sat_f64_u(base.F64_abs(y))
	*(*int64)(unsafe.Add(a, uint32(dF)+8)) = oA
	*(*int32)(unsafe.Add(a, uint32(dF))) = base.F64_lt(y, float64(0))
	if uint64(oA) < 4294967296 {
		goto hY
	}
	hr = 2
hZ:
	*(*int32)(unsafe.Add(a, uint32(dF)+4)) = hr
	hs = hq
	goto hX
hY:
	hr = 1
	goto hZ
hM:
	oB = -2243003720663040
	goto hN
gI:
	pY = float64(1)
	goto gJ
gL:
	o7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[499])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = o7
	o8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[498])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = o8
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = o8
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = o7
	Fn1867(m, b+6816, b+608, 68168, 1285320)
	a = m.M
	vO = m.ExcPending
	if vO != 0 {
		goto a
	}
	IX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[428])))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = IX
	IY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = IY
	IZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[498])))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = IZ
	I0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[499])))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = I0
	I1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[254])))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = I1
	I2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[255])))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = I2
	I3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[462])))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = I3
	I4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[463])))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = I4
	I5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[257])))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = I5
	I6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[256])))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = I6
	Fn1696(m, b+6784, b+592, b+576, b+560, b+544, b+528)
	a = m.M
	vP = m.ExcPending
	if vP != 0 {
		goto a
	}
	I7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = I7
	I8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = I8
	goto gO
gM:
	hu = 72
	hv = int32(*(*uint16)(unsafe.Add(a, uint32(ai<<1)+uint32(_consts[539]))))
	dG = ai * 12
	bC = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[540])))
	vA = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[541])))
	if uint32(vA) <= uint32(bC) {
		goto h0
	}
	*(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[540]))) = bC + hv
	vB = *(*int32)(unsafe.Add(a, _consts[542]))
	*(*uint8)(unsafe.Add(a, uint32(vB+int32(uint32(bC)>>4)))) = uint8(hu)
	Z = bC
h1:
	bD = e + Z
	oN = 3
	*(*int64)(unsafe.Add(a, uint32(bD)+8)) = oN
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = Z + 16
	*(*int32)(unsafe.Add(a, uint32(bD))) = 0
	IK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[255])))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = IK
	IL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[254])))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = IL
	hw = b + 416
	z = *(*float64)(unsafe.Add(a, uint32(hw)))
	oO = *(*int64)(unsafe.Add(a, uint32(hw)+8))
	oP = oO + -1
	if uint64(oN) < uint64(oP) {
		goto F
	}
	switch base.I32_wrap_i64(oP) {
	default:
	case 1, 2:
		goto F
	case 3:
		goto h2
	}
	oQ = base.I64_reinterpret_f64(z)
	if 18444492273895866367 < uint64(oQ) {
		goto h3
	}
	oR = oQ
h4:
	cI = oR
aT:
	vF = 0
	vG = *(*int32)(unsafe.Add(a, _consts[37]))
	hA = vG + Z
	*(*int32)(unsafe.Add(a, uint32(hA))) = 1
	if cI == 0 {
		goto h5
	}
	oT = cI
h6:
	*(*int64)(unsafe.Add(a, uint32(hA+vF)+16)) = oT
	IM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[463])))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = IM
	IN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[462])))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = IN
	hB = b + 400
	A = *(*float64)(unsafe.Add(a, uint32(hB)))
	oU = *(*int64)(unsafe.Add(a, uint32(hB)+8))
	oV = oU + -1
	if 3 < uint64(oV) {
		goto G
	}
	switch base.I32_wrap_i64(oV) {
	default:
	case 1, 2:
		goto G
	case 3:
		goto h7
	}
	oW = base.I64_reinterpret_f64(A)
	if 18444492273895866367 < uint64(oW) {
		goto h8
	}
	oX = oW
h9:
	cJ = oX
aU:
	vJ = *(*int32)(unsafe.Add(a, _consts[37]))
	hF = vJ + Z
	*(*int32)(unsafe.Add(a, uint32(hF))) = 2
	if cJ == 0 {
		goto ia
	}
	oZ = cJ
ib:
	*(*int64)(unsafe.Add(a, uint32(hF+8)+16)) = oZ
	IO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[257])))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = IO
	IP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[256])))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = IP
	hG = b + 384
	B = *(*float64)(unsafe.Add(a, uint32(hG)))
	o0 = *(*int64)(unsafe.Add(a, uint32(hG)+8))
	o1 = o0 + -1
	if 3 < uint64(o1) {
		goto H
	}
	switch base.I32_wrap_i64(o1) {
	default:
	case 1, 2:
		goto H
	case 3:
		goto ic
	}
	o2 = base.I64_reinterpret_f64(B)
	if 18444492273895866367 < uint64(o2) {
		goto id
	}
	o3 = o2
ie:
	cK = o3
aV:
	vM = *(*int32)(unsafe.Add(a, _consts[37]))
	hK = vM + Z
	*(*int32)(unsafe.Add(a, uint32(hK))) = 3
	if cK == 0 {
		goto ig
	}
	o5 = cK
ih:
	*(*int64)(unsafe.Add(a, uint32(hK+16)+16)) = o5
	*(*int32)(unsafe.Add(a, uint32(bD))) = 3
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[296]))) = base.F64_convert_i32_u(Z)
	o6 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[297]))) = o6
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = o6
	IQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[498])))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = IQ
	IR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[499])))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = IR
	IS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[296])))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = IS
	Fn804(m, b+6784, b+368, b+352)
	a = m.M
	vN = m.ExcPending
	if vN != 0 {
		goto a
	}
	IT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = IT
	IU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = IU
	goto gN
h0:
	vC = Fn1760(m, hv, hu)
	a = m.M
	Z = vC
	goto h1
F:
	cI = oO<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(z)) | -2251799813685248
	goto aT
h2:
	if base.F64_ge(z, float64(0)) == 0 {
		goto ii
	}
	if base.F64_lt(z, float64(4.294967296e+09)) != 0 {
		goto F
	}
ii:
	if base.F64_ge(z, float64(2.251799813685248e+15)) == 0 {
		goto aW
	}
	if base.F64_lt(z, float64(2.251804108652544e+15)) == 0 {
		goto aW
	}
	hz = base.I32_trunc_sat_f64_u(base.F64_add(z, float64(-2.251799813685248e+15)))
ij:
	cI = base.I64_extend_i32_u(hz) | -2212217395085312
	goto aT
h3:
	oR = 9221120237041090560
	goto h4
aW:
	vD = 0
	hx = Fn1738(m, vD, 4)
	a = m.M
	vE = *(*int32)(unsafe.Add(a, _consts[37]))
	dH = hx + vE
	oS = base.I64_trunc_sat_f64_u(base.F64_abs(z))
	*(*int64)(unsafe.Add(a, uint32(dH)+8)) = oS
	*(*int32)(unsafe.Add(a, uint32(dH))) = base.F64_lt(z, float64(0))
	if uint64(oS) < 4294967296 {
		goto ik
	}
	hy = 2
il:
	*(*int32)(unsafe.Add(a, uint32(dH)+4)) = hy
	hz = hx
	goto ij
ik:
	hy = 1
	goto il
h5:
	oT = -2243003720663040
	goto h6
G:
	cJ = oU<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(A)) | -2251799813685248
	goto aU
h7:
	if base.F64_ge(A, float64(0)) == 0 {
		goto im
	}
	if base.F64_lt(A, float64(4.294967296e+09)) != 0 {
		goto G
	}
im:
	if base.F64_ge(A, float64(2.251799813685248e+15)) == 0 {
		goto aX
	}
	if base.F64_lt(A, float64(2.251804108652544e+15)) == 0 {
		goto aX
	}
	hE = base.I32_trunc_sat_f64_u(base.F64_add(A, float64(-2.251799813685248e+15)))
in:
	cJ = base.I64_extend_i32_u(hE) | -2212217395085312
	goto aU
h8:
	oX = 9221120237041090560
	goto h9
aX:
	vH = 0
	hC = Fn1738(m, vH, 4)
	a = m.M
	vI = *(*int32)(unsafe.Add(a, _consts[37]))
	dI = hC + vI
	oY = base.I64_trunc_sat_f64_u(base.F64_abs(A))
	*(*int64)(unsafe.Add(a, uint32(dI)+8)) = oY
	*(*int32)(unsafe.Add(a, uint32(dI))) = base.F64_lt(A, float64(0))
	if uint64(oY) < 4294967296 {
		goto io
	}
	hD = 2
ip:
	*(*int32)(unsafe.Add(a, uint32(dI)+4)) = hD
	hE = hC
	goto in
io:
	hD = 1
	goto ip
ia:
	oZ = -2243003720663040
	goto ib
H:
	cK = o0<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(B)) | -2251799813685248
	goto aV
ic:
	if base.F64_ge(B, float64(0)) == 0 {
		goto iq
	}
	if base.F64_lt(B, float64(4.294967296e+09)) != 0 {
		goto H
	}
iq:
	if base.F64_ge(B, float64(2.251799813685248e+15)) == 0 {
		goto aY
	}
	if base.F64_lt(B, float64(2.251804108652544e+15)) == 0 {
		goto aY
	}
	hJ = base.I32_trunc_sat_f64_u(base.F64_add(B, float64(-2.251799813685248e+15)))
ir:
	cK = base.I64_extend_i32_u(hJ) | -2212217395085312
	goto aV
id:
	o3 = 9221120237041090560
	goto ie
aY:
	vK = 0
	hH = Fn1738(m, vK, 4)
	a = m.M
	vL = *(*int32)(unsafe.Add(a, _consts[37]))
	dJ = hH + vL
	o4 = base.I64_trunc_sat_f64_u(base.F64_abs(B))
	*(*int64)(unsafe.Add(a, uint32(dJ)+8)) = o4
	*(*int32)(unsafe.Add(a, uint32(dJ))) = base.F64_lt(B, float64(0))
	if uint64(o4) < 4294967296 {
		goto is
	}
	hI = 2
it:
	*(*int32)(unsafe.Add(a, uint32(dJ)+4)) = hI
	hJ = hH
	goto ir
is:
	hI = 1
	goto it
ig:
	o5 = -2243003720663040
	goto ih
gP:
	pe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[499])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = pe
	pf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[498])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = pf
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = pf
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = pe
	Fn1867(m, b+6784, b+304, 68168, 1285392)
	a = m.M
	vY = m.ExcPending
	if vY != 0 {
		goto a
	}
	pg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429]))) = pg
	ph = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[428]))) = ph
	pi = 4681522049221394432
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = pi
	pj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = pj
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = pi
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = pj
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ph
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = pg
	Jo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[498])))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = Jo
	Jp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[499])))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Jp
	Fn1159(m, b+6784, b+288, b+272, b+256)
	a = m.M
	vZ = m.ExcPending
	if vZ != 0 {
		goto a
	}
	Jq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[463]))) = Jq
	Jr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[462]))) = Jr
	goto gS
gQ:
	hL = 72
	hM = int32(*(*uint16)(unsafe.Add(a, uint32(gz<<1)+uint32(_consts[539]))))
	dK = gz * 12
	bE = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[540])))
	vU = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[541])))
	if uint32(vU) <= uint32(bE) {
		goto iu
	}
	*(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[540]))) = bE + hM
	vV = *(*int32)(unsafe.Add(a, _consts[542]))
	*(*uint8)(unsafe.Add(a, uint32(vV+int32(uint32(bE)>>4)))) = uint8(hL)
	bF = bE
iv:
	bG = e + bF
	*(*int64)(unsafe.Add(a, uint32(bG)+16)) = -536561674255944
	*(*int64)(unsafe.Add(a, uint32(bG)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(bG)+4)) = bF + 16
	*(*int32)(unsafe.Add(a, uint32(bG))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[302]))) = base.F64_convert_i32_u(bF)
	pd = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[303]))) = pd
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = pd
	Jh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[498])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Jh
	Ji = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[499])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Ji
	Jj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[302])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Jj
	Fn804(m, b+6784, b+176, b+160)
	a = m.M
	vX = m.ExcPending
	if vX != 0 {
		goto a
	}
	Jk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[255]))) = Jk
	Jl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[254]))) = Jl
	goto gR
iu:
	vW = Fn1760(m, hM, hL)
	a = m.M
	bF = vW
	goto iv
bR:
	wm = Fn1760(m, hO, 7)
	a = m.M
	bI = wm
	goto bS
bT:
	hR = hP
	goto bU
bV:
	*(*uint16)(unsafe.Add(a, uint32(aa)+6)) = uint16(hS)
	goto b0
b1:
	wE = Fn1760(m, hX, 72)
	a = m.M
	aI = wE
	goto b2
b3:
	wK = Fn1760(m, h1, 7)
	a = m.M
	bN = wK
	goto b4
b5:
	h4 = h2
	goto b6
b7:
	wR = Fn1760(m, h6, 7)
	a = m.M
	bQ = wR
	goto b8
b9:
	h9 = h7
	goto ca
cb:
	wY = Fn1760(m, ib, 7)
	a = m.M
	bT = wY
	goto cc
cd:
	ie = ic
	goto ce
cf:
	w5 = Fn1760(m, ih, 7)
	a = m.M
	bW = w5
	goto cg
ch:
	ik = ii
	goto ci
cj:
	xc = Fn1760(m, im, 7)
	a = m.M
	bZ = xc
	goto ck
cl:
	ip = in
	goto cm
cn:
	xj = Fn1760(m, ir, 7)
	a = m.M
	b2 = xj
	goto co
cp:
	iu = is
	goto cq
cr:
	*(*uint16)(unsafe.Add(a, uint32(J)+6)) = uint16(iv)
	goto cw
cx:
	xA = Fn1760(m, iA, 7)
	a = m.M
	b5 = xA
	goto cy
cz:
	iD = iB
	goto cA
cB:
	xH = Fn1760(m, iF, 7)
	a = m.M
	b8 = xH
	goto cC
cD:
	iI = iG
	goto cE
cF:
	xO = Fn1760(m, iK, 7)
	a = m.M
	cb = xO
	goto cG
cH:
	iN = iL
	goto cI
cJ:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(iO)
	goto cO
cP:
	x4 = Fn1760(m, iT, 72)
	a = m.M
	aL = x4
	goto cQ
cR:
	x9 = Fn1760(m, iY, 72)
	a = m.M
	aM = x9
	goto cS
cT:
	ye = Fn1760(m, i3, 72)
	a = m.M
	aN = ye
	goto cU
cV:
	yk = Fn1760(m, i7, 7)
	a = m.M
	ck = yk
	goto cW
cX:
	ja = i8
	goto cY
cZ:
	*(*uint16)(unsafe.Add(a, uint32(aO)+6)) = uint16(jb)
	goto c4
c5:
	yC = Fn1760(m, jg, 7)
	a = m.M
	cn = yC
	goto c6
c7:
	jj = jh
	goto c8
c9:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(jm)
	goto de
}
func Fn367(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var gy, ax, gz, cb, cc, gA, ef, cd, eg, eh, ei, ej, gB, ek, el, em int32
	var en, eo, ep, eq, gC, gD, er, ce, gE, b, k, c, e, L, n, cf int32
	var p, d, i, g, H, I, J, ay, aj, ak, h, a1, gF, cg, es, gG int32
	var gH, gI, gJ, ch, et, oI, gK, ci, gL, gM, gN, gO, oJ, cj, a2, oK int32
	var a3, oL, gP, gQ, oM, gR, oN, gS, gT, oO, gU, oP, gV, gW, oQ, gX int32
	var oR, eu, ev, ck, cl, gY, oS, oT, gZ, g0, g1, g2, g3, g4, ew, g5 int32
	var oU, g6, g7, oV, g8, g9, ha, cm, oW, cn, a4, oX, a5, oY, hb, hc int32
	var oZ, hd, o0, he, hf, o1, hg, o2, hh, hi, o3, hj, o4, ex, hk, co int32
	var hl, hm, o5, hn, o6, ho, cp, hp, hq, hr, hs, cq, ey, o7, ht, cr int32
	var hu, hv, hw, hx, o8, cs, a6, o9, a7, pa, hy, hz, pb, hA, pc, hB int32
	var hC, pd, hD, pe, hE, hF, pf, hG, pg, ez, eA, ct, cu, hH, ph, pi int32
	var hI, hJ, hK, hL, pj, cv, a8, hM, eB, eC, al, hN, hO, eD, cw, hP int32
	var hQ, hR, hS, cx, a9, pk, ba, pl, hT, hU, pm, hV, pn, hW, hX, po int32
	var hY, pp, hZ, h0, pq, h1, pr, eE, h2, cy, h3, h4, ps, h5, pt, h6 int32
	var am, eF, cz, cA, h7, az, V, W, eG, aA, h8, h9, cB, bb, pu, bc int32
	var pv, ia, ib, pw, ic, px, id, ie, py, ig, pz, ih, ii, pA, ij, pB int32
	var eH, eI, cC, cD, ik, pC, pD, eJ, il, X, im, in, pE, pF, io, cE int32
	var bd, pG, be, pH, ip, iq, pI, ir, pJ, is, it, pK, iu, pL, iv, iw int32
	var pM, ix, pN, eK, iy, eL, cF, cG, iz, pO, pP, iA, iB, pQ, eM, cH int32
	var bf, pR, bg, pS, iC, iD, pT, iE, pU, iF, iG, pV, iH, pW, iI, iJ int32
	var pX, iK, pY, eN, eO, cI, cJ, iL, pZ, p0, iM, iN, p1, iO, an, Y int32
	var Z, eP, aB, p2, eQ, cK, bh, p3, bi, p4, iP, iQ, p5, iR, p6, iS int32
	var iT, p7, iU, p8, iV, iW, p9, iX, qa, eR, eS, cL, cM, iY, qb, qc int32
	var iZ, i0, aa, i1, i2, qd, qe, i3, cN, bj, qf, bk, qg, i4, i5, qh int32
	var i6, qi, i7, i8, qj, i9, qk, ja, jb, ql, jc, qm, eT, jd, eU, cO int32
	var cP, je, qn, qo, jf, jg, qp, eV, cQ, bl, qq, bm, qr, jh, ji, qs int32
	var jj, qt, jk, jl, qu, jm, qv, jn, jo, qw, jp, qx, eW, eX, cR, cS int32
	var jq, qy, qz, jr, js, qA, jt, ao, cT, ab, eY, aC, qB, eZ, cU, bn int32
	var qC, bo, qD, ju, jv, qE, jw, qF, jx, jy, qG, jz, qH, jA, jB, qI int32
	var jC, qJ, e0, e1, cV, cW, jD, qK, qL, jE, jF, ac, jG, jH, qM, qN int32
	var jI, jJ, jK, cX, bp, qO, bq, qP, jL, jM, qQ, jN, qR, jO, jP, qS int32
	var jQ, qT, jR, jS, qU, jT, qV, e2, e3, cY, cZ, jU, qW, qX, jV, jW int32
	var qY, e4, c0, br, qZ, bs, q0, jX, jY, q1, jZ, q2, j0, j1, q3, j2 int32
	var q4, j3, j4, q5, j5, q6, e5, j6, q7, j7, e6, c1, c2, j8, q8, q9 int32
	var j9, ka, ad, K, N, ae, aD, ra, e7, c3, bt, rb, bu, rc, kb, kc int32
	var rd, kd, re, ke, kf, rf, kg, rg, kh, ki, rh, kj, ri, e8, e9, c4 int32
	var c5, kk, rj, rk, kl, km, af, kn, ko, rl, rm, kp, c6, bv, rn, bw int32
	var ro, kq, kr, rp, ks, rq, kt, ku, rr, kv, rs, kw, kx, rt, ky, ru int32
	var fa, kz, fb, c7, c8, kA, rv, rw, kB, kC, rx, fc, c9, bx, ry, by int32
	var rz, kD, kE, rA, kF, rB, kG, kH, rC, kI, rD, kJ, kK, rE, kL, rF int32
	var fd, fe, da, db, kM, rG, rH, kN, kO, rI, kP, aE, ff, kQ, kR, dc int32
	var dd, de, bz, rJ, bA, rK, kS, kT, rL, kU, rM, kV, kW, rN, kX, rO int32
	var kY, kZ, rP, k0, rQ, fg, k1, df, k2, k3, rR, k4, rS, k5, k6, k7 int32
	var fh, rT, dg, fi, k8, rU, k9, bB, la, dh, di, fj, dj, dk, rV, lb int32
	var fk, rW, lc, rX, dl, bC, rY, bD, rZ, ld, le, r0, lf, r1, lg, lh int32
	var r2, li, r3, lj, lk, r4, ll, r5, fl, fm, dm, dn, lm, r6, r7, ln int32
	var lo, ap, fn, bE, lp, lq, fo, bF, fp, fq, lr, r8, ls, bG, do, r9 int32
	var lt, dp, bH, sa, bI, sb, lu, lv, sc, lw, sd, lx, ly, se, lz, sf int32
	var lA, lB, sg, lC, sh, fr, fs, dq, dr, lD, si, sj, lE, lF, ft, bJ int32
	var u, ds, bK, sk, bL, sl, lG, lH, sm, lI, sn, lJ, lK, so, lL, sp int32
	var lM, lN, sq, lO, sr, fu, fv, dt, du, lP, ss, st, lQ, lR, bM, lS int32
	var lT, fw, fx, dv, dw, lU, su, fy, fz, fA, sv, fB, aF, bN, lV, lW int32
	var dx, bO, sw, bP, sx, lX, lY, sy, lZ, sz, l4, l5, sA, l6, sB, l7 int32
	var l8, sC, l9, sD, fC, fD, dy, dz, ma, sE, sF, fE, mb, mc, dA, bQ int32
	var sG, bR, sH, md, me, sI, mf, sJ, mg, mh, sK, mi, sL, mj, mk, sM int32
	var ml, sN, fF, fG, dB, dC, mm, sO, sP, mn, mo, dD, dE, dF, ag, fH int32
	var aq, fI, ar, fJ, fK, dG, mp, mq, mr, fL, dH, ms, aG, mt, mu, mv int32
	var dI, mw, mx, my, dJ, dK, fM, mz, sQ, mA, mB, mC, sR, sS, fN, fO int32
	var fP, fQ, sT, dL, aH, O, fR, dM, dN, fS, mD, sU, mE, mF, sV, sW int32
	var fT, fU, fV, fW, sX, aI, aJ, as, bS, aK, at, dO, sY, mG, sZ, mH int32
	var dP, bT, s0, bU, s1, mI, mJ, s2, mK, s3, mL, mM, s4, mN, s5, mO int32
	var mP, s6, mQ, s7, fX, fY, dQ, dR, mR, s8, s9, mS, mT, mU, mV, bV int32
	var mW, mX, aL, mY, fZ, f0, dS, mZ, m0, f1, ta, m1, dT, bW, tb, bX int32
	var tc, m2, m3, td, m4, te, m5, m6, tf, m7, tg, m8, m9, th, na, ti int32
	var f2, nb, dU, nc, nd, tj, ne, tk, nf, ng, f3, f4, nh, dV, ni, f5 int32
	var f6, tl, nj, dW, bY, tm, bZ, tn, nk, nl, to, nm, tp, nn, no, tq int32
	var np, tr, nq, nr, ts, ns, tt, f7, nt, dX, nu, nv, tu, nw, tv, nx int32
	var dY, ny, dZ, b0, tw, b1, tx, nz, nA, ty, nB, tz, nC, nD, tA, nE int32
	var tB, nF, nG, tC, nH, tD, f8, f9, d0, d1, nI, tE, tF, nJ, nK, b2 int32
	var au, aM, nL, ah, ga, ai, tG, tH, nM, nN, nO, nP, nQ, nR, d2, nS int32
	var nT, nU, gb, nV, tI, nW, nX, tJ, nY, aN, av, aO, aP, aQ, aR, b3 int32
	var aS, aT, aU, aV, aW, aX, aY, b4, b5, aZ, aw, nZ, f, P, j, l int32
	var Q, R, v, q, w, x, S, T, U, n0, o, d3, gc, gd, d4, ge int32
	var d5, d6, n1, gf, tK, d7, b6, tL, b7, tM, n2, n3, tN, n4, tO, n5 int32
	var n6, tP, n7, tQ, n8, n9, tR, oa, tS, gg, ob, d8, oc, od, tT, oe int32
	var tU, of, og, oh, gh, tV, gi, b8, gj, gk, tW, gl, tX, oi, oj, d9 int32
	var ea, gm, gn, gp, gq, gr, gs, gt, tY, gu, eb, ec, ed, b9, tZ, ca int32
	var t0, ok, ol, t1, om, t2, on, oo, t3, op, t4, oq, or, t5, os, t6 int32
	var gv, ot, ee, ou, ov, t7, ow, t8, ox, oy, t9, oz, oA, ua, ub, oB int32
	var oC, uc, ud, ue, uf, oD, y, z, A, r, s, B, C, D, E, F int32
	var G, t, gw, a0, ug, uh, ui, uj, uk, ul int32
	var oE, um, gx, oF, oG, oH int64
	_, _ = oW, rX
	gy = m.G0
	ax = (gy - 704) & -64
	m.G0 = ax
	*(*int32)(unsafe.Add(a, uint32(ax)+60)) = l3
	*(*int32)(unsafe.Add(a, uint32(ax)+56)) = 1
	*(*int32)(unsafe.Add(a, uint32(ax)+48)) = l0
	*(*int32)(unsafe.Add(a, uint32(ax)+52)) = l2
	if l1 != 0 {
		goto U
	}
	gz = 0
V:
	cb = 0
	cc = 1
	gA = l2 << (uint(cc) % 32)
	ef = l0
	cd = l1
	eg = l2
	eh = l3
	ei = gy
	ej = ax
	gB = gz
	ek = cb - l2
	el = l2 & 3
	em = l2 & -4
	en = l2 + -1
	eo = gA
	ep = cb - gA
	eq = cb
	gC = cc
	gD = cc
	er = cc
	ce = cb
W:
	gE = cd - ce
	if uint32(gE) < 25 {
		f = ef
		P = cd
		j = eg
		l = eh
		Q = ei
		R = ej
		v = ek
		q = el
		w = em
		x = en
		S = eo
		T = ep
		U = eq
		n0 = er
		o = ce
		goto p
	}
	b = ef
	k = cd
	c = eg
	e = eh
	L = ei
	n = ej
	cf = gB
	p = ek
	d = el
	i = em
	g = en
	H = eo
	I = ep
	J = eq
	ay = gC
	aj = gD
	ak = er
	h = ce
	a1 = gE
X:
	if cf != 0 {
		goto Y
	}
	gF = int32(uint32(a1)>>1) + h
Z:
	cg = gF + -1
	es = cg - h
	if es < 0 {
		goto b
	}
	if c == 0 {
		goto aa
	}
	gG = es
	gH = cg
ab:
	gI = 1
	gJ = gG<<(uint(gI)%32) + h
	ch = gJ + gI
	if uint32(k) <= uint32(ch) {
		goto b
	}
	et = gJ + 2
	if uint32(k) <= uint32(et) {
		ci = ch
		goto ac
	}
	oI = m.T0[e].(func(*base.Module, int32, int32) int32)(m, b+ch*c, b+et*c)
	a = m.M
	if oI < 0 {
		goto ad
	}
	gK = ch
ae:
	ci = gK
ac:
	gL = ci * c
	gM = b + gL
	gN = gH * c
	gO = b + gN
	oJ = m.T0[e].(func(*base.Module, int32, int32) int32)(m, gM, gO)
	a = m.M
	if oJ < 0 {
		goto b
	}
	if uint32(g) < 3 {
		ev = 0
		goto af
	}
	cj = 0
ag:
	a2 = gM + cj
	oK = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	a3 = gO + cj
	oL = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	*(*uint8)(unsafe.Add(a, uint32(a2))) = uint8(oL)
	*(*uint8)(unsafe.Add(a, uint32(a3))) = uint8(oK)
	gP = 1
	gQ = a2 + gP
	oM = int32(*(*uint8)(unsafe.Add(a, uint32(gQ))))
	gR = a3 + gP
	oN = int32(*(*uint8)(unsafe.Add(a, uint32(gR))))
	*(*uint8)(unsafe.Add(a, uint32(gQ))) = uint8(oN)
	*(*uint8)(unsafe.Add(a, uint32(gR))) = uint8(oM)
	gS = 2
	gT = a2 + gS
	oO = int32(*(*uint8)(unsafe.Add(a, uint32(gT))))
	gU = a3 + gS
	oP = int32(*(*uint8)(unsafe.Add(a, uint32(gU))))
	*(*uint8)(unsafe.Add(a, uint32(gT))) = uint8(oP)
	*(*uint8)(unsafe.Add(a, uint32(gU))) = uint8(oO)
	gV = 3
	gW = a2 + gV
	oQ = int32(*(*uint8)(unsafe.Add(a, uint32(gW))))
	gX = a3 + gV
	oR = int32(*(*uint8)(unsafe.Add(a, uint32(gX))))
	*(*uint8)(unsafe.Add(a, uint32(gW))) = uint8(oR)
	*(*uint8)(unsafe.Add(a, uint32(gX))) = uint8(oQ)
	eu = cj + 4
	if i != eu {
		cj = eu
		goto ag
	}
	if d == 0 {
		goto ah
	}
	ev = eu
af:
	ck = b + (ev + gL)
	cl = b + (ev + gN)
	gY = d
ai:
	oS = int32(*(*uint8)(unsafe.Add(a, uint32(ck))))
	oT = int32(*(*uint8)(unsafe.Add(a, uint32(cl))))
	*(*uint8)(unsafe.Add(a, uint32(ck))) = uint8(oT)
	*(*uint8)(unsafe.Add(a, uint32(cl))) = uint8(oS)
	gZ = 1
	g0 = gY + -1
	if g0 != 0 {
		ck = ck + gZ
		cl = cl + gZ
		gY = g0
		goto ai
	}
ah:
	g1 = ci - h
	if -1 < g1 {
		gG = g1
		gH = ci
		goto ab
	}
b:
	if uint32(h) < uint32(cg) {
		gF = cg
		goto Z
	}
	if c == 0 {
		goto aj
	}
	g9 = b + h*c
	ha = k
	cm = b + c*(k+-1)
ak:
	oW = base.B2i32(uint32(g) < 3)
	if uint32(g) < 3 {
		hk = 0
		goto al
	}
	cn = 0
am:
	a4 = g9 + cn
	oX = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	a5 = cm + cn
	oY = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	*(*uint8)(unsafe.Add(a, uint32(a4))) = uint8(oY)
	*(*uint8)(unsafe.Add(a, uint32(a5))) = uint8(oX)
	hb = 1
	hc = a4 + hb
	oZ = int32(*(*uint8)(unsafe.Add(a, uint32(hc))))
	hd = a5 + hb
	o0 = int32(*(*uint8)(unsafe.Add(a, uint32(hd))))
	*(*uint8)(unsafe.Add(a, uint32(hc))) = uint8(o0)
	*(*uint8)(unsafe.Add(a, uint32(hd))) = uint8(oZ)
	he = 2
	hf = a4 + he
	o1 = int32(*(*uint8)(unsafe.Add(a, uint32(hf))))
	hg = a5 + he
	o2 = int32(*(*uint8)(unsafe.Add(a, uint32(hg))))
	*(*uint8)(unsafe.Add(a, uint32(hf))) = uint8(o2)
	*(*uint8)(unsafe.Add(a, uint32(hg))) = uint8(o1)
	hh = 3
	hi = a4 + hh
	o3 = int32(*(*uint8)(unsafe.Add(a, uint32(hi))))
	hj = a5 + hh
	o4 = int32(*(*uint8)(unsafe.Add(a, uint32(hj))))
	*(*uint8)(unsafe.Add(a, uint32(hi))) = uint8(o4)
	*(*uint8)(unsafe.Add(a, uint32(hj))) = uint8(o3)
	ex = cn + 4
	if i != ex {
		cn = ex
		goto am
	}
	if d == 0 {
		goto an
	}
	hk = ex
al:
	co = hk
	hl = d
ao:
	hm = g9 + co
	o5 = int32(*(*uint8)(unsafe.Add(a, uint32(hm))))
	hn = cm + co
	o6 = int32(*(*uint8)(unsafe.Add(a, uint32(hn))))
	*(*uint8)(unsafe.Add(a, uint32(hm))) = uint8(o6)
	*(*uint8)(unsafe.Add(a, uint32(hn))) = uint8(o5)
	ho = hl + -1
	if ho != 0 {
		co = co + 1
		hl = ho
		goto ao
	}
an:
	cp = ha + -1
	hp = 0
	hq = h
ap:
	hr = 1
	hs = hp<<(uint(hr)%32) + h
	cq = hs + hr
	if uint32(cp) <= uint32(cq) {
		goto q
	}
	ey = hs + 2
	if uint32(cp) <= uint32(ey) {
		cr = cq
		goto aq
	}
	o7 = m.T0[e].(func(*base.Module, int32, int32) int32)(m, b+cq*c, b+ey*c)
	a = m.M
	if o7 < 0 {
		goto ar
	}
	ht = cq
as:
	cr = ht
aq:
	hu = cr * c
	hv = b + hu
	hw = hq * c
	hx = b + hw
	o8 = m.T0[e].(func(*base.Module, int32, int32) int32)(m, hv, hx)
	a = m.M
	if o8 < 0 {
		goto q
	}
	if uint32(g) < 3 {
		eA = 0
		goto at
	}
	cs = 0
au:
	a6 = hv + cs
	o9 = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	a7 = hx + cs
	pa = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	*(*uint8)(unsafe.Add(a, uint32(a6))) = uint8(pa)
	*(*uint8)(unsafe.Add(a, uint32(a7))) = uint8(o9)
	hy = 1
	hz = a6 + hy
	pb = int32(*(*uint8)(unsafe.Add(a, uint32(hz))))
	hA = a7 + hy
	pc = int32(*(*uint8)(unsafe.Add(a, uint32(hA))))
	*(*uint8)(unsafe.Add(a, uint32(hz))) = uint8(pc)
	*(*uint8)(unsafe.Add(a, uint32(hA))) = uint8(pb)
	hB = 2
	hC = a6 + hB
	pd = int32(*(*uint8)(unsafe.Add(a, uint32(hC))))
	hD = a7 + hB
	pe = int32(*(*uint8)(unsafe.Add(a, uint32(hD))))
	*(*uint8)(unsafe.Add(a, uint32(hC))) = uint8(pe)
	*(*uint8)(unsafe.Add(a, uint32(hD))) = uint8(pd)
	hE = 3
	hF = a6 + hE
	pf = int32(*(*uint8)(unsafe.Add(a, uint32(hF))))
	hG = a7 + hE
	pg = int32(*(*uint8)(unsafe.Add(a, uint32(hG))))
	*(*uint8)(unsafe.Add(a, uint32(hF))) = uint8(pg)
	*(*uint8)(unsafe.Add(a, uint32(hG))) = uint8(pf)
	ez = cs + 4
	if i != ez {
		cs = ez
		goto au
	}
	if d == 0 {
		goto av
	}
	eA = ez
at:
	ct = b + (eA + hu)
	cu = b + (eA + hw)
	hH = d
aw:
	ph = int32(*(*uint8)(unsafe.Add(a, uint32(ct))))
	pi = int32(*(*uint8)(unsafe.Add(a, uint32(cu))))
	*(*uint8)(unsafe.Add(a, uint32(ct))) = uint8(pi)
	*(*uint8)(unsafe.Add(a, uint32(cu))) = uint8(ph)
	hI = 1
	hJ = hH + -1
	if hJ != 0 {
		ct = ct + hI
		cu = cu + hI
		hH = hJ
		goto aw
	}
av:
	hK = cr - h
	if -1 < hK {
		hp = hK
		hq = cr
		goto ap
	}
q:
	if uint32(h) < uint32(cp) {
		ha = cp
		cm = cm + p
		goto ak
	}
	y = b
	z = c
	A = e
	r = L
	s = n
	B = p
	C = d
	D = i
	E = g
	F = H
	G = I
	t = J
a:
	gw = t + -1
	if uint32(t) < uint32(gw) {
		goto r
	}
	a0 = s + 64 + gw<<4
	ug = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+12)))
	uh = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+13)))
	ui = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+14)))
	uj = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	uk = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	ul = *(*int32)(unsafe.Add(a, uint32(a0)))
	ef = y
	cd = uk
	eg = z
	eh = A
	ei = r
	ej = s
	gB = uj
	ek = B
	el = C
	em = D
	en = E
	eo = F
	ep = G
	eq = gw
	gC = ui
	gD = uh
	er = ug
	ce = ul
	goto W
U:
	gz = base.I32_clz(l1) ^ 31
	goto V
r:
	m.G0 = r
	return
p:
	if n0&1 == 0 {
		goto ax
	}
	d3 = o + 1
	if uint32(P) <= uint32(d3) {
		y = f
		z = j
		A = l
		r = Q
		s = R
		B = v
		C = q
		D = w
		E = x
		F = S
		G = T
		t = U
		goto a
	}
	if j == 0 {
		goto ay
	}
	gc = f + j*o
	gd = f + j*d3
	d4 = d3
az:
	if uint32(d4) <= uint32(o) {
		goto s
	}
	ge = d4
	d5 = gd
	d6 = gc
aA:
	n1 = -1
	gf = ge + n1
	tK = m.T0[l].(func(*base.Module, int32, int32) int32)(m, f+ge*j, f+gf*j)
	a = m.M
	if n1 < tK {
		goto s
	}
	if uint32(x) < 3 {
		ob = 0
		goto aB
	}
	d7 = 0
aC:
	b6 = d5 + d7
	tL = int32(*(*uint8)(unsafe.Add(a, uint32(b6))))
	b7 = d6 + d7
	tM = int32(*(*uint8)(unsafe.Add(a, uint32(b7))))
	*(*uint8)(unsafe.Add(a, uint32(b6))) = uint8(tM)
	*(*uint8)(unsafe.Add(a, uint32(b7))) = uint8(tL)
	n2 = 1
	n3 = b6 + n2
	tN = int32(*(*uint8)(unsafe.Add(a, uint32(n3))))
	n4 = b7 + n2
	tO = int32(*(*uint8)(unsafe.Add(a, uint32(n4))))
	*(*uint8)(unsafe.Add(a, uint32(n3))) = uint8(tO)
	*(*uint8)(unsafe.Add(a, uint32(n4))) = uint8(tN)
	n5 = 2
	n6 = b6 + n5
	tP = int32(*(*uint8)(unsafe.Add(a, uint32(n6))))
	n7 = b7 + n5
	tQ = int32(*(*uint8)(unsafe.Add(a, uint32(n7))))
	*(*uint8)(unsafe.Add(a, uint32(n6))) = uint8(tQ)
	*(*uint8)(unsafe.Add(a, uint32(n7))) = uint8(tP)
	n8 = 3
	n9 = b6 + n8
	tR = int32(*(*uint8)(unsafe.Add(a, uint32(n9))))
	oa = b7 + n8
	tS = int32(*(*uint8)(unsafe.Add(a, uint32(oa))))
	*(*uint8)(unsafe.Add(a, uint32(n9))) = uint8(tS)
	*(*uint8)(unsafe.Add(a, uint32(oa))) = uint8(tR)
	gg = d7 + 4
	if w != gg {
		d7 = gg
		goto aC
	}
	if q == 0 {
		goto aD
	}
	ob = gg
aB:
	d8 = ob
	oc = q
aE:
	od = d5 + d8
	tT = int32(*(*uint8)(unsafe.Add(a, uint32(od))))
	oe = d6 + d8
	tU = int32(*(*uint8)(unsafe.Add(a, uint32(oe))))
	*(*uint8)(unsafe.Add(a, uint32(od))) = uint8(tU)
	*(*uint8)(unsafe.Add(a, uint32(oe))) = uint8(tT)
	of = oc + -1
	if of != 0 {
		d8 = d8 + 1
		oc = of
		goto aE
	}
aD:
	if uint32(o) < uint32(gf) {
		ge = gf
		d5 = d5 + v
		d6 = d6 + v
		goto aA
	}
s:
	og = d4 + 1
	if og != P {
		gc = gc + j
		gd = gd + j
		d4 = og
		goto az
	}
	y = f
	z = j
	A = l
	r = Q
	s = R
	B = v
	C = q
	D = w
	E = x
	F = S
	G = T
	t = U
	goto a
aF:
	f = aN
	P = av
	j = aO
	l = aP
	Q = aQ
	R = aR
	v = aS
	q = aT
	w = aU
	x = aV
	S = aW
	T = aX
	U = aY
	n0 = aZ
	o = aw
	goto p
d:
	nZ = av - aw
	if 24 < uint32(nZ) {
		b = aN
		k = av
		c = aO
		e = aP
		L = aQ
		n = aR
		cf = b3
		p = aS
		d = aT
		i = aU
		g = aV
		H = aW
		I = aX
		J = aY
		ay = b4
		aj = b5
		ak = aZ
		h = aw
		a1 = nZ
		goto X
	}
	goto aF
aG:
	aN = b
	av = k
	aO = c
	aP = e
	aQ = L
	aR = n
	b3 = am
	aS = p
	aT = d
	aU = i
	aV = g
	aW = H
	aX = I
	aY = J
	b4 = ay
	b5 = aj
	aZ = ak
	aw = fj + 1
	goto d
aj:
	nR = k
aH:
	d2 = nR + -1
	nS = 0
aI:
	nT = 1
	nU = nS<<(uint(nT)%32) + h
	gb = nU + nT
	if uint32(d2) <= uint32(gb) {
		goto t
	}
	nV = nU + 2
	if uint32(d2) <= uint32(nV) {
		nX = gb
		goto aJ
	}
	tI = m.T0[e].(func(*base.Module, int32, int32) int32)(m, b, b)
	a = m.M
	if tI < 0 {
		goto aK
	}
	nW = gb
aL:
	nX = nW
aJ:
	tJ = m.T0[e].(func(*base.Module, int32, int32) int32)(m, b, b)
	a = m.M
	if tJ < 0 {
		goto t
	}
	nY = nX - h
	if -1 < nY {
		nS = nY
		goto aI
	}
t:
	if uint32(h) < uint32(d2) {
		nR = d2
		goto aH
	}
	y = b
	z = c
	A = e
	r = L
	s = n
	B = p
	C = d
	D = i
	E = g
	F = H
	G = I
	t = J
	goto a
Y:
	if aj&1 != 0 {
		am = cf
		goto aM
	}
	hL = n + 48
	pj = m.G0
	cv = pj - 16
	m.G0 = cv
	a8 = k - h
	if uint32(a8) <= 7 {
		goto i
	}
	hM = 1
	eB = int32(uint32(a8)>>(uint(hM)%32))&2147483646 + h
	eC = eB + -1
	if uint32(eB+hM) < uint32(eC) {
		goto i
	}
	al = *(*int32)(unsafe.Add(a, uint32(hL)+4))
	hN = *(*int32)(unsafe.Add(a, uint32(hL)))
	oE = base.I64_extend_i32_u(a8)
	Fn1925(m, cv, 1, 0, (64-base.I32_wrap_i64(base.I64_clz(oE+-1)))&65535)
	a = m.M
	if al == 0 {
		goto i
	}
	um = *(*int64)(unsafe.Add(a, uint32(cv)))
	hO = al & 3
	eD = eC
	gx = oE
	cw = hN + al*eC
aN:
	hP = 0
	oF = gx<<13 ^ gx
	oG = int64(uint64(oF)>>7) ^ oF
	oH = oG<<17 ^ oG
	hQ = base.I32_wrap_i64(oH & (um + 4294967295))
	if uint32(hQ) < uint32(a8) {
		goto aO
	}
	hR = a8
aP:
	hS = hN + (h+hQ-hR)*al
	if uint32(al) < 4 {
		h2 = hP
		goto aQ
	}
	cx = 0
aR:
	a9 = cw + cx
	pk = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	ba = hS + cx
	pl = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	*(*uint8)(unsafe.Add(a, uint32(a9))) = uint8(pl)
	*(*uint8)(unsafe.Add(a, uint32(ba))) = uint8(pk)
	hT = 1
	hU = a9 + hT
	pm = int32(*(*uint8)(unsafe.Add(a, uint32(hU))))
	hV = ba + hT
	pn = int32(*(*uint8)(unsafe.Add(a, uint32(hV))))
	*(*uint8)(unsafe.Add(a, uint32(hU))) = uint8(pn)
	*(*uint8)(unsafe.Add(a, uint32(hV))) = uint8(pm)
	hW = 2
	hX = a9 + hW
	po = int32(*(*uint8)(unsafe.Add(a, uint32(hX))))
	hY = ba + hW
	pp = int32(*(*uint8)(unsafe.Add(a, uint32(hY))))
	*(*uint8)(unsafe.Add(a, uint32(hX))) = uint8(pp)
	*(*uint8)(unsafe.Add(a, uint32(hY))) = uint8(po)
	hZ = 3
	h0 = a9 + hZ
	pq = int32(*(*uint8)(unsafe.Add(a, uint32(h0))))
	h1 = ba + hZ
	pr = int32(*(*uint8)(unsafe.Add(a, uint32(h1))))
	*(*uint8)(unsafe.Add(a, uint32(h0))) = uint8(pr)
	*(*uint8)(unsafe.Add(a, uint32(h1))) = uint8(pq)
	eE = cx + 4
	if al&-4 != eE {
		cx = eE
		goto aR
	}
	if hO == 0 {
		goto aS
	}
	h2 = eE
aQ:
	cy = h2
	h3 = hO
aT:
	h4 = cw + cy
	ps = int32(*(*uint8)(unsafe.Add(a, uint32(h4))))
	h5 = hS + cy
	pt = int32(*(*uint8)(unsafe.Add(a, uint32(h5))))
	*(*uint8)(unsafe.Add(a, uint32(h4))) = uint8(pt)
	*(*uint8)(unsafe.Add(a, uint32(h5))) = uint8(ps)
	h6 = h3 + -1
	if h6 != 0 {
		cy = cy + 1
		h3 = h6
		goto aT
	}
aS:
	if base.B2i32(uint32(eB) < uint32(eD)) == 0 {
		eD = eD + 1
		gx = oH
		cw = cw + al
		goto aN
	}
i:
	m.G0 = cv + 16
	am = cf + -1
aM:
	eF = int32(uint32(a1) >> 2)
	cz = eF + h
	cA = eF*3 + h
	h7 = eF << 1
	az = h7 + h
	if 49 < uint32(a1) {
		goto aU
	}
	ad = 0
	K = az * c
	N = cz * c
c:
	ae = b + K
	aD = b + N
	ra = m.T0[e].(func(*base.Module, int32, int32) int32)(m, ae, aD)
	a = m.M
	if 0 <= ra {
		af = ad
		goto j
	}
	e7 = ad + 1
	if c == 0 {
		af = e7
		goto j
	}
	if uint32(g) < 3 {
		e9 = 0
		goto aV
	}
	c3 = 0
aW:
	bt = ae + c3
	rb = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	bu = aD + c3
	rc = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	*(*uint8)(unsafe.Add(a, uint32(bt))) = uint8(rc)
	*(*uint8)(unsafe.Add(a, uint32(bu))) = uint8(rb)
	kb = 1
	kc = bt + kb
	rd = int32(*(*uint8)(unsafe.Add(a, uint32(kc))))
	kd = bu + kb
	re = int32(*(*uint8)(unsafe.Add(a, uint32(kd))))
	*(*uint8)(unsafe.Add(a, uint32(kc))) = uint8(re)
	*(*uint8)(unsafe.Add(a, uint32(kd))) = uint8(rd)
	ke = 2
	kf = bt + ke
	rf = int32(*(*uint8)(unsafe.Add(a, uint32(kf))))
	kg = bu + ke
	rg = int32(*(*uint8)(unsafe.Add(a, uint32(kg))))
	*(*uint8)(unsafe.Add(a, uint32(kf))) = uint8(rg)
	*(*uint8)(unsafe.Add(a, uint32(kg))) = uint8(rf)
	kh = 3
	ki = bt + kh
	rh = int32(*(*uint8)(unsafe.Add(a, uint32(ki))))
	kj = bu + kh
	ri = int32(*(*uint8)(unsafe.Add(a, uint32(kj))))
	*(*uint8)(unsafe.Add(a, uint32(ki))) = uint8(ri)
	*(*uint8)(unsafe.Add(a, uint32(kj))) = uint8(rh)
	e8 = c3 + 4
	if i != e8 {
		c3 = e8
		goto aW
	}
	if d == 0 {
		af = e7
		goto j
	}
	e9 = e8
aV:
	c4 = b + (K + e9)
	c5 = b + (N + e9)
	kk = d
aX:
	rj = int32(*(*uint8)(unsafe.Add(a, uint32(c4))))
	rk = int32(*(*uint8)(unsafe.Add(a, uint32(c5))))
	*(*uint8)(unsafe.Add(a, uint32(c4))) = uint8(rk)
	*(*uint8)(unsafe.Add(a, uint32(c5))) = uint8(rj)
	kl = 1
	km = kk + -1
	if km != 0 {
		c4 = c4 + kl
		c5 = c5 + kl
		kk = km
		goto aX
	}
	af = e7
j:
	kn = cA * c
	ko = b + kn
	rl = m.T0[e].(func(*base.Module, int32, int32) int32)(m, ko, ae)
	a = m.M
	if rl < 0 {
		goto aY
	}
	rm = m.T0[e].(func(*base.Module, int32, int32) int32)(m, ae, aD)
	a = m.M
	if rm < 0 {
		goto aZ
	}
	aE = af
e:
	switch aE {
	case 0:
		fh = az
		goto u
	default:
		dg = az
	case 12:
		goto a0
	}
v:
	if h != 0 {
		goto a1
	}
	ft = dg * c
a2:
	bJ = h * c
	u = b + bJ
	if c == 0 {
		goto w
	}
	if uint32(g) < 3 {
		fv = 0
		goto a3
	}
	ds = 0
a4:
	bK = u + ds
	sk = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	bL = b + ft + ds
	sl = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	*(*uint8)(unsafe.Add(a, uint32(bK))) = uint8(sl)
	*(*uint8)(unsafe.Add(a, uint32(bL))) = uint8(sk)
	lG = 1
	lH = bK + lG
	sm = int32(*(*uint8)(unsafe.Add(a, uint32(lH))))
	lI = bL + lG
	sn = int32(*(*uint8)(unsafe.Add(a, uint32(lI))))
	*(*uint8)(unsafe.Add(a, uint32(lH))) = uint8(sn)
	*(*uint8)(unsafe.Add(a, uint32(lI))) = uint8(sm)
	lJ = 2
	lK = bK + lJ
	so = int32(*(*uint8)(unsafe.Add(a, uint32(lK))))
	lL = bL + lJ
	sp = int32(*(*uint8)(unsafe.Add(a, uint32(lL))))
	*(*uint8)(unsafe.Add(a, uint32(lK))) = uint8(sp)
	*(*uint8)(unsafe.Add(a, uint32(lL))) = uint8(so)
	lM = 3
	lN = bK + lM
	sq = int32(*(*uint8)(unsafe.Add(a, uint32(lN))))
	lO = bL + lM
	sr = int32(*(*uint8)(unsafe.Add(a, uint32(lO))))
	*(*uint8)(unsafe.Add(a, uint32(lN))) = uint8(sr)
	*(*uint8)(unsafe.Add(a, uint32(lO))) = uint8(sq)
	fu = ds + 4
	if i != fu {
		ds = fu
		goto a4
	}
	if d == 0 {
		goto w
	}
	fv = fu
a3:
	dt = b + (fv + bJ)
	du = b + (fv + ft)
	lP = d
a5:
	ss = int32(*(*uint8)(unsafe.Add(a, uint32(dt))))
	st = int32(*(*uint8)(unsafe.Add(a, uint32(du))))
	*(*uint8)(unsafe.Add(a, uint32(dt))) = uint8(st)
	*(*uint8)(unsafe.Add(a, uint32(du))) = uint8(ss)
	lQ = 1
	lR = lP + -1
	if lR != 0 {
		dt = dt + lQ
		du = du + lQ
		lP = lR
		goto a5
	}
w:
	bM = k + -1
	lS = h + 1
	lT = c * lS
	fw = b
	fx = b + lT
	dv = lS
a6:
	if k == dv {
		bN = bM
		goto a7
	}
	dw = dv + 1
	lU = fw + c
	su = m.T0[e].(func(*base.Module, int32, int32) int32)(m, fw+lT, u)
	a = m.M
	if su < 0 {
		fw = lU
		fx = fx + c
		dv = dw
		goto a6
	}
	fy = dv + -1
	if uint32(bM) <= uint32(fy) {
		aF = bM
		goto x
	}
	fz = b + c*bM
	fA = bM
a8:
	sv = m.T0[e].(func(*base.Module, int32, int32) int32)(m, fz, u)
	a = m.M
	if sv < 0 {
		aF = fA
		goto x
	}
	fB = fA + -1
	if uint32(fy) < uint32(fB) {
		fz = fz + p
		fA = fB
		goto a8
	}
	aF = fB
x:
	if uint32(fy) < uint32(aF) {
		goto a9
	}
	bN = aF
a7:
	lV = 1
	if c == 0 {
		b2 = lV
		au = bN
		goto k
	}
	lW = bN * c
	if uint32(g) < 3 {
		fD = 0
		goto ba
	}
	dx = 0
bb:
	bO = b + lW + dx
	sw = int32(*(*uint8)(unsafe.Add(a, uint32(bO))))
	bP = u + dx
	sx = int32(*(*uint8)(unsafe.Add(a, uint32(bP))))
	*(*uint8)(unsafe.Add(a, uint32(bO))) = uint8(sx)
	*(*uint8)(unsafe.Add(a, uint32(bP))) = uint8(sw)
	lX = 1
	lY = bO + lX
	sy = int32(*(*uint8)(unsafe.Add(a, uint32(lY))))
	lZ = bP + lX
	sz = int32(*(*uint8)(unsafe.Add(a, uint32(lZ))))
	*(*uint8)(unsafe.Add(a, uint32(lY))) = uint8(sz)
	*(*uint8)(unsafe.Add(a, uint32(lZ))) = uint8(sy)
	l4 = 2
	l5 = bO + l4
	sA = int32(*(*uint8)(unsafe.Add(a, uint32(l5))))
	l6 = bP + l4
	sB = int32(*(*uint8)(unsafe.Add(a, uint32(l6))))
	*(*uint8)(unsafe.Add(a, uint32(l5))) = uint8(sB)
	*(*uint8)(unsafe.Add(a, uint32(l6))) = uint8(sA)
	l7 = 3
	l8 = bO + l7
	sC = int32(*(*uint8)(unsafe.Add(a, uint32(l8))))
	l9 = bP + l7
	sD = int32(*(*uint8)(unsafe.Add(a, uint32(l9))))
	*(*uint8)(unsafe.Add(a, uint32(l8))) = uint8(sD)
	*(*uint8)(unsafe.Add(a, uint32(l9))) = uint8(sC)
	fC = dx + 4
	if i != fC {
		dx = fC
		goto bb
	}
	if d == 0 {
		b2 = lV
		au = bN
		goto k
	}
	fD = fC
ba:
	dy = b + (fD + lW)
	dz = b + (fD + bJ)
	ma = d
bc:
	sE = int32(*(*uint8)(unsafe.Add(a, uint32(dy))))
	sF = int32(*(*uint8)(unsafe.Add(a, uint32(dz))))
	*(*uint8)(unsafe.Add(a, uint32(dy))) = uint8(sF)
	*(*uint8)(unsafe.Add(a, uint32(dz))) = uint8(sE)
	fE = 1
	mb = ma + -1
	if mb != 0 {
		dy = dy + fE
		dz = dz + fE
		ma = mb
		goto bc
	}
	b2 = fE
	au = bN
k:
	aM = n + 64 + J<<4
	*(*uint8)(unsafe.Add(a, uint32(aM)+14)) = uint8(b2)
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = am
	nL = 1
	ah = au - h
	ga = au + nL
	ai = k - ga
	tG = base.B2i32(uint32(ai) <= uint32(ah)) & ak
	*(*uint8)(unsafe.Add(a, uint32(aM)+12)) = uint8(tG)
	tH = base.B2i32(uint32(ah) < uint32(ai))
	if uint32(ah) < uint32(ai) {
		goto bd
	}
	nM = au
be:
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = nM
	if uint32(ah) < uint32(ai) {
		goto bf
	}
	nN = h
bg:
	*(*int32)(unsafe.Add(a, uint32(aM))) = nN
	if uint32(ah) < uint32(ai) {
		goto bh
	}
	nO = ai
bi:
	*(*uint8)(unsafe.Add(a, uint32(aM)+13)) = uint8(base.B2i32(uint32(int32(uint32(a1)>>3)) <= uint32(nO)))
	if uint32(ah) < uint32(ai) {
		goto bj
	}
	nP = k
bk:
	if uint32(ah) < uint32(ai) {
		goto bl
	}
	nQ = ga
bm:
	aN = b
	av = nP
	aO = c
	aP = e
	aQ = L
	aR = n
	b3 = am
	aS = p
	aT = d
	aU = i
	aV = g
	aW = H
	aX = I
	aY = J + 1
	b4 = b2
	b5 = nL
	aZ = tH & ak
	aw = nQ
	goto d
aa:
	g2 = es
bn:
	g3 = 1
	g4 = g2<<(uint(g3)%32) + h
	ew = g4 + g3
	if uint32(k) <= uint32(ew) {
		goto b
	}
	g5 = g4 + 2
	if uint32(k) <= uint32(g5) {
		g7 = ew
		goto bo
	}
	oU = m.T0[e].(func(*base.Module, int32, int32) int32)(m, b, b)
	a = m.M
	if oU < 0 {
		goto bp
	}
	g6 = ew
bq:
	g7 = g6
bo:
	oV = m.T0[e].(func(*base.Module, int32, int32) int32)(m, b, b)
	a = m.M
	if oV < 0 {
		goto b
	}
	g8 = g7 - h
	if 0 <= g8 {
		g2 = g8
		goto bn
	}
	goto b
ad:
	gK = et
	goto ae
bp:
	g6 = g5
	goto bq
ar:
	ht = ey
	goto as
aO:
	hR = hP
	goto aP
aU:
	V = cz * c
	W = b + V
	eG = (cz + -1) * c
	aA = b + eG
	h8 = m.T0[e].(func(*base.Module, int32, int32) int32)(m, W, aA)
	a = m.M
	h9 = int32(uint32(h8) >> 31)
	if c == 0 {
		X = h9
		goto l
	}
	if -1 < h8 {
		X = h9
		goto l
	}
	if uint32(g) < 3 {
		eI = 0
		goto y
	}
	cB = 0
br:
	bb = W + cB
	pu = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	bc = aA + cB
	pv = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	*(*uint8)(unsafe.Add(a, uint32(bb))) = uint8(pv)
	*(*uint8)(unsafe.Add(a, uint32(bc))) = uint8(pu)
	ia = 1
	ib = bb + ia
	pw = int32(*(*uint8)(unsafe.Add(a, uint32(ib))))
	ic = bc + ia
	px = int32(*(*uint8)(unsafe.Add(a, uint32(ic))))
	*(*uint8)(unsafe.Add(a, uint32(ib))) = uint8(px)
	*(*uint8)(unsafe.Add(a, uint32(ic))) = uint8(pw)
	id = 2
	ie = bb + id
	py = int32(*(*uint8)(unsafe.Add(a, uint32(ie))))
	ig = bc + id
	pz = int32(*(*uint8)(unsafe.Add(a, uint32(ig))))
	*(*uint8)(unsafe.Add(a, uint32(ie))) = uint8(pz)
	*(*uint8)(unsafe.Add(a, uint32(ig))) = uint8(py)
	ih = 3
	ii = bb + ih
	pA = int32(*(*uint8)(unsafe.Add(a, uint32(ii))))
	ij = bc + ih
	pB = int32(*(*uint8)(unsafe.Add(a, uint32(ij))))
	*(*uint8)(unsafe.Add(a, uint32(ii))) = uint8(pB)
	*(*uint8)(unsafe.Add(a, uint32(ij))) = uint8(pA)
	eH = cB + 4
	if i != eH {
		cB = eH
		goto br
	}
	if d != 0 {
		eI = eH
		goto y
	}
	X = 1
l:
	im = (cz + 1) * c
	in = b + im
	pE = m.T0[e].(func(*base.Module, int32, int32) int32)(m, in, W)
	a = m.M
	if pE < 0 {
		goto bs
	}
	pF = m.T0[e].(func(*base.Module, int32, int32) int32)(m, W, aA)
	a = m.M
	if pF < 0 {
		goto bt
	}
	an = X
f:
	Y = az * c
	Z = b + Y
	eP = (az + -1) * c
	aB = b + eP
	p2 = m.T0[e].(func(*base.Module, int32, int32) int32)(m, Z, aB)
	a = m.M
	if 0 <= p2 {
		aa = an
		goto m
	}
	eQ = an + 1
	if c == 0 {
		aa = eQ
		goto m
	}
	if uint32(g) < 3 {
		eS = 0
		goto bu
	}
	cK = 0
bv:
	bh = Z + cK
	p3 = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	bi = aB + cK
	p4 = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	*(*uint8)(unsafe.Add(a, uint32(bh))) = uint8(p4)
	*(*uint8)(unsafe.Add(a, uint32(bi))) = uint8(p3)
	iP = 1
	iQ = bh + iP
	p5 = int32(*(*uint8)(unsafe.Add(a, uint32(iQ))))
	iR = bi + iP
	p6 = int32(*(*uint8)(unsafe.Add(a, uint32(iR))))
	*(*uint8)(unsafe.Add(a, uint32(iQ))) = uint8(p6)
	*(*uint8)(unsafe.Add(a, uint32(iR))) = uint8(p5)
	iS = 2
	iT = bh + iS
	p7 = int32(*(*uint8)(unsafe.Add(a, uint32(iT))))
	iU = bi + iS
	p8 = int32(*(*uint8)(unsafe.Add(a, uint32(iU))))
	*(*uint8)(unsafe.Add(a, uint32(iT))) = uint8(p8)
	*(*uint8)(unsafe.Add(a, uint32(iU))) = uint8(p7)
	iV = 3
	iW = bh + iV
	p9 = int32(*(*uint8)(unsafe.Add(a, uint32(iW))))
	iX = bi + iV
	qa = int32(*(*uint8)(unsafe.Add(a, uint32(iX))))
	*(*uint8)(unsafe.Add(a, uint32(iW))) = uint8(qa)
	*(*uint8)(unsafe.Add(a, uint32(iX))) = uint8(p9)
	eR = cK + 4
	if i != eR {
		cK = eR
		goto bv
	}
	if d == 0 {
		aa = eQ
		goto m
	}
	eS = eR
bu:
	cL = b + (eS + Y)
	cM = b + (eS + eP)
	iY = d
bw:
	qb = int32(*(*uint8)(unsafe.Add(a, uint32(cL))))
	qc = int32(*(*uint8)(unsafe.Add(a, uint32(cM))))
	*(*uint8)(unsafe.Add(a, uint32(cL))) = uint8(qc)
	*(*uint8)(unsafe.Add(a, uint32(cM))) = uint8(qb)
	iZ = 1
	i0 = iY + -1
	if i0 != 0 {
		cL = cL + iZ
		cM = cM + iZ
		iY = i0
		goto bw
	}
	aa = eQ
m:
	i1 = (az + 1) * c
	i2 = b + i1
	qd = m.T0[e].(func(*base.Module, int32, int32) int32)(m, i2, Z)
	a = m.M
	if qd < 0 {
		goto bx
	}
	qe = m.T0[e].(func(*base.Module, int32, int32) int32)(m, Z, aB)
	a = m.M
	if qe < 0 {
		goto by
	}
	ao = aa
g:
	cT = cA * c
	ab = b + cT
	eY = (cA + -1) * c
	aC = b + eY
	qB = m.T0[e].(func(*base.Module, int32, int32) int32)(m, ab, aC)
	a = m.M
	if 0 <= qB {
		ac = ao
		goto n
	}
	eZ = ao + 1
	if c == 0 {
		ac = eZ
		goto n
	}
	if uint32(g) < 3 {
		e1 = 0
		goto bz
	}
	cU = 0
bA:
	bn = ab + cU
	qC = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	bo = aC + cU
	qD = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	*(*uint8)(unsafe.Add(a, uint32(bn))) = uint8(qD)
	*(*uint8)(unsafe.Add(a, uint32(bo))) = uint8(qC)
	ju = 1
	jv = bn + ju
	qE = int32(*(*uint8)(unsafe.Add(a, uint32(jv))))
	jw = bo + ju
	qF = int32(*(*uint8)(unsafe.Add(a, uint32(jw))))
	*(*uint8)(unsafe.Add(a, uint32(jv))) = uint8(qF)
	*(*uint8)(unsafe.Add(a, uint32(jw))) = uint8(qE)
	jx = 2
	jy = bn + jx
	qG = int32(*(*uint8)(unsafe.Add(a, uint32(jy))))
	jz = bo + jx
	qH = int32(*(*uint8)(unsafe.Add(a, uint32(jz))))
	*(*uint8)(unsafe.Add(a, uint32(jy))) = uint8(qH)
	*(*uint8)(unsafe.Add(a, uint32(jz))) = uint8(qG)
	jA = 3
	jB = bn + jA
	qI = int32(*(*uint8)(unsafe.Add(a, uint32(jB))))
	jC = bo + jA
	qJ = int32(*(*uint8)(unsafe.Add(a, uint32(jC))))
	*(*uint8)(unsafe.Add(a, uint32(jB))) = uint8(qJ)
	*(*uint8)(unsafe.Add(a, uint32(jC))) = uint8(qI)
	e0 = cU + 4
	if i != e0 {
		cU = e0
		goto bA
	}
	if d == 0 {
		ac = eZ
		goto n
	}
	e1 = e0
bz:
	cV = b + (e1 + cT)
	cW = b + (e1 + eY)
	jD = d
bB:
	qK = int32(*(*uint8)(unsafe.Add(a, uint32(cV))))
	qL = int32(*(*uint8)(unsafe.Add(a, uint32(cW))))
	*(*uint8)(unsafe.Add(a, uint32(cV))) = uint8(qL)
	*(*uint8)(unsafe.Add(a, uint32(cW))) = uint8(qK)
	jE = 1
	jF = jD + -1
	if jF != 0 {
		cV = cV + jE
		cW = cW + jE
		jD = jF
		goto bB
	}
	ac = eZ
n:
	jG = (cA + 1) * c
	jH = b + jG
	qM = m.T0[e].(func(*base.Module, int32, int32) int32)(m, jH, ab)
	a = m.M
	if qM < 0 {
		goto bC
	}
	qN = m.T0[e].(func(*base.Module, int32, int32) int32)(m, ab, aC)
	a = m.M
	if 0 <= qN {
		ad = ac
		K = Y
		N = V
		goto c
	}
	jI = ac + 1
	if c != 0 {
		e4 = jI
		goto z
	}
	jJ = 0
	ad = jI
	K = jJ
	N = jJ
	goto c
y:
	cC = b + (eI + V)
	cD = b + (eI + eG)
	ik = d
bD:
	pC = int32(*(*uint8)(unsafe.Add(a, uint32(cC))))
	pD = int32(*(*uint8)(unsafe.Add(a, uint32(cD))))
	*(*uint8)(unsafe.Add(a, uint32(cC))) = uint8(pD)
	*(*uint8)(unsafe.Add(a, uint32(cD))) = uint8(pC)
	eJ = 1
	il = ik + -1
	if il != 0 {
		cC = cC + eJ
		cD = cD + eJ
		ik = il
		goto bD
	}
	X = eJ
	goto l
bE:
	p1 = m.T0[e].(func(*base.Module, int32, int32) int32)(m, W, aA)
	a = m.M
	if p1 < 0 {
		goto bF
	}
	iO = io
bG:
	an = iO
	goto f
A:
	if uint32(g) < 3 {
		eO = 0
		goto bH
	}
	cH = 0
bI:
	bf = W + cH
	pR = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	bg = aA + cH
	pS = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	*(*uint8)(unsafe.Add(a, uint32(bf))) = uint8(pS)
	*(*uint8)(unsafe.Add(a, uint32(bg))) = uint8(pR)
	iC = 1
	iD = bf + iC
	pT = int32(*(*uint8)(unsafe.Add(a, uint32(iD))))
	iE = bg + iC
	pU = int32(*(*uint8)(unsafe.Add(a, uint32(iE))))
	*(*uint8)(unsafe.Add(a, uint32(iD))) = uint8(pU)
	*(*uint8)(unsafe.Add(a, uint32(iE))) = uint8(pT)
	iF = 2
	iG = bf + iF
	pV = int32(*(*uint8)(unsafe.Add(a, uint32(iG))))
	iH = bg + iF
	pW = int32(*(*uint8)(unsafe.Add(a, uint32(iH))))
	*(*uint8)(unsafe.Add(a, uint32(iG))) = uint8(pW)
	*(*uint8)(unsafe.Add(a, uint32(iH))) = uint8(pV)
	iI = 3
	iJ = bf + iI
	pX = int32(*(*uint8)(unsafe.Add(a, uint32(iJ))))
	iK = bg + iI
	pY = int32(*(*uint8)(unsafe.Add(a, uint32(iK))))
	*(*uint8)(unsafe.Add(a, uint32(iJ))) = uint8(pY)
	*(*uint8)(unsafe.Add(a, uint32(iK))) = uint8(pX)
	eN = cH + 4
	if i != eN {
		cH = eN
		goto bI
	}
	if d == 0 {
		an = eM
		goto f
	}
	eO = eN
bH:
	cI = b + (eO + V)
	cJ = b + (eO + eG)
	iL = d
bJ:
	pZ = int32(*(*uint8)(unsafe.Add(a, uint32(cI))))
	p0 = int32(*(*uint8)(unsafe.Add(a, uint32(cJ))))
	*(*uint8)(unsafe.Add(a, uint32(cI))) = uint8(p0)
	*(*uint8)(unsafe.Add(a, uint32(cJ))) = uint8(pZ)
	iM = 1
	iN = iL + -1
	if iN != 0 {
		cI = cI + iM
		cJ = cJ + iM
		iL = iN
		goto bJ
	}
	an = eM
	goto f
B:
	pQ = m.T0[e].(func(*base.Module, int32, int32) int32)(m, W, aA)
	a = m.M
	if -1 < pQ {
		an = io
		goto f
	}
	eM = X | 2
	goto A
C:
	cF = b + (eL + im)
	cG = b + (eL + V)
	iz = d
bK:
	pO = int32(*(*uint8)(unsafe.Add(a, uint32(cF))))
	pP = int32(*(*uint8)(unsafe.Add(a, uint32(cG))))
	*(*uint8)(unsafe.Add(a, uint32(cF))) = uint8(pP)
	*(*uint8)(unsafe.Add(a, uint32(cG))) = uint8(pO)
	iA = 1
	iB = iz + -1
	if iB != 0 {
		cF = cF + iA
		cG = cG + iA
		iz = iB
		goto bK
	}
	goto B
bL:
	if d == 0 {
		goto B
	}
	eL = eK
	goto C
bt:
	iy = X + 1
	if c == 0 {
		an = iy
		goto f
	}
	eM = iy
	goto A
bs:
	io = X + 1
	if c == 0 {
		goto bE
	}
	if uint32(g) < 3 {
		eL = 0
		goto C
	}
	cE = 0
bM:
	bd = in + cE
	pG = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	be = W + cE
	pH = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	*(*uint8)(unsafe.Add(a, uint32(bd))) = uint8(pH)
	*(*uint8)(unsafe.Add(a, uint32(be))) = uint8(pG)
	ip = 1
	iq = bd + ip
	pI = int32(*(*uint8)(unsafe.Add(a, uint32(iq))))
	ir = be + ip
	pJ = int32(*(*uint8)(unsafe.Add(a, uint32(ir))))
	*(*uint8)(unsafe.Add(a, uint32(iq))) = uint8(pJ)
	*(*uint8)(unsafe.Add(a, uint32(ir))) = uint8(pI)
	is = 2
	it = bd + is
	pK = int32(*(*uint8)(unsafe.Add(a, uint32(it))))
	iu = be + is
	pL = int32(*(*uint8)(unsafe.Add(a, uint32(iu))))
	*(*uint8)(unsafe.Add(a, uint32(it))) = uint8(pL)
	*(*uint8)(unsafe.Add(a, uint32(iu))) = uint8(pK)
	iv = 3
	iw = bd + iv
	pM = int32(*(*uint8)(unsafe.Add(a, uint32(iw))))
	ix = be + iv
	pN = int32(*(*uint8)(unsafe.Add(a, uint32(ix))))
	*(*uint8)(unsafe.Add(a, uint32(iw))) = uint8(pN)
	*(*uint8)(unsafe.Add(a, uint32(ix))) = uint8(pM)
	eK = cE + 4
	if i != eK {
		cE = eK
		goto bM
	}
	goto bL
bF:
	iO = X | 2
	goto bG
bN:
	qA = m.T0[e].(func(*base.Module, int32, int32) int32)(m, Z, aB)
	a = m.M
	if qA < 0 {
		goto bO
	}
	jt = i3
bP:
	ao = jt
	goto g
D:
	if uint32(g) < 3 {
		eX = 0
		goto bQ
	}
	cQ = 0
bR:
	bl = Z + cQ
	qq = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	bm = aB + cQ
	qr = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	*(*uint8)(unsafe.Add(a, uint32(bl))) = uint8(qr)
	*(*uint8)(unsafe.Add(a, uint32(bm))) = uint8(qq)
	jh = 1
	ji = bl + jh
	qs = int32(*(*uint8)(unsafe.Add(a, uint32(ji))))
	jj = bm + jh
	qt = int32(*(*uint8)(unsafe.Add(a, uint32(jj))))
	*(*uint8)(unsafe.Add(a, uint32(ji))) = uint8(qt)
	*(*uint8)(unsafe.Add(a, uint32(jj))) = uint8(qs)
	jk = 2
	jl = bl + jk
	qu = int32(*(*uint8)(unsafe.Add(a, uint32(jl))))
	jm = bm + jk
	qv = int32(*(*uint8)(unsafe.Add(a, uint32(jm))))
	*(*uint8)(unsafe.Add(a, uint32(jl))) = uint8(qv)
	*(*uint8)(unsafe.Add(a, uint32(jm))) = uint8(qu)
	jn = 3
	jo = bl + jn
	qw = int32(*(*uint8)(unsafe.Add(a, uint32(jo))))
	jp = bm + jn
	qx = int32(*(*uint8)(unsafe.Add(a, uint32(jp))))
	*(*uint8)(unsafe.Add(a, uint32(jo))) = uint8(qx)
	*(*uint8)(unsafe.Add(a, uint32(jp))) = uint8(qw)
	eW = cQ + 4
	if i != eW {
		cQ = eW
		goto bR
	}
	if d == 0 {
		ao = eV
		goto g
	}
	eX = eW
bQ:
	cR = b + (eX + Y)
	cS = b + (eX + eP)
	jq = d
bS:
	qy = int32(*(*uint8)(unsafe.Add(a, uint32(cR))))
	qz = int32(*(*uint8)(unsafe.Add(a, uint32(cS))))
	*(*uint8)(unsafe.Add(a, uint32(cR))) = uint8(qz)
	*(*uint8)(unsafe.Add(a, uint32(cS))) = uint8(qy)
	jr = 1
	js = jq + -1
	if js != 0 {
		cR = cR + jr
		cS = cS + jr
		jq = js
		goto bS
	}
	ao = eV
	goto g
E:
	qp = m.T0[e].(func(*base.Module, int32, int32) int32)(m, Z, aB)
	a = m.M
	if -1 < qp {
		ao = i3
		goto g
	}
	eV = aa + 2
	goto D
F:
	cO = b + (eU + i1)
	cP = b + (eU + Y)
	je = d
bT:
	qn = int32(*(*uint8)(unsafe.Add(a, uint32(cO))))
	qo = int32(*(*uint8)(unsafe.Add(a, uint32(cP))))
	*(*uint8)(unsafe.Add(a, uint32(cO))) = uint8(qo)
	*(*uint8)(unsafe.Add(a, uint32(cP))) = uint8(qn)
	jf = 1
	jg = je + -1
	if jg != 0 {
		cO = cO + jf
		cP = cP + jf
		je = jg
		goto bT
	}
	goto E
bU:
	if d == 0 {
		goto E
	}
	eU = eT
	goto F
by:
	jd = aa + 1
	if c == 0 {
		ao = jd
		goto g
	}
	eV = jd
	goto D
bx:
	i3 = aa + 1
	if c == 0 {
		goto bN
	}
	if uint32(g) < 3 {
		eU = 0
		goto F
	}
	cN = 0
bV:
	bj = i2 + cN
	qf = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	bk = Z + cN
	qg = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	*(*uint8)(unsafe.Add(a, uint32(bj))) = uint8(qg)
	*(*uint8)(unsafe.Add(a, uint32(bk))) = uint8(qf)
	i4 = 1
	i5 = bj + i4
	qh = int32(*(*uint8)(unsafe.Add(a, uint32(i5))))
	i6 = bk + i4
	qi = int32(*(*uint8)(unsafe.Add(a, uint32(i6))))
	*(*uint8)(unsafe.Add(a, uint32(i5))) = uint8(qi)
	*(*uint8)(unsafe.Add(a, uint32(i6))) = uint8(qh)
	i7 = 2
	i8 = bj + i7
	qj = int32(*(*uint8)(unsafe.Add(a, uint32(i8))))
	i9 = bk + i7
	qk = int32(*(*uint8)(unsafe.Add(a, uint32(i9))))
	*(*uint8)(unsafe.Add(a, uint32(i8))) = uint8(qk)
	*(*uint8)(unsafe.Add(a, uint32(i9))) = uint8(qj)
	ja = 3
	jb = bj + ja
	ql = int32(*(*uint8)(unsafe.Add(a, uint32(jb))))
	jc = bk + ja
	qm = int32(*(*uint8)(unsafe.Add(a, uint32(jc))))
	*(*uint8)(unsafe.Add(a, uint32(jb))) = uint8(qm)
	*(*uint8)(unsafe.Add(a, uint32(jc))) = uint8(ql)
	eT = cN + 4
	if i != eT {
		cN = eT
		goto bV
	}
	goto bU
bO:
	jt = aa + 2
	goto bP
G:
	c1 = b + (e6 + cT)
	c2 = b + (e6 + eY)
	j8 = d
bW:
	q8 = int32(*(*uint8)(unsafe.Add(a, uint32(c1))))
	q9 = int32(*(*uint8)(unsafe.Add(a, uint32(c2))))
	*(*uint8)(unsafe.Add(a, uint32(c1))) = uint8(q9)
	*(*uint8)(unsafe.Add(a, uint32(c2))) = uint8(q8)
	j9 = 1
	ka = j8 + -1
	if ka != 0 {
		c1 = c1 + j9
		c2 = c2 + j9
		j8 = ka
		goto bW
	}
	ad = e4
	K = Y
	N = V
	goto c
bX:
	if d == 0 {
		ad = e4
		K = Y
		N = V
		goto c
	}
	e6 = e5
	goto G
bY:
	j6 = 0
	q7 = m.T0[e].(func(*base.Module, int32, int32) int32)(m, ab, aC)
	a = m.M
	if q7 < j6 {
		goto bZ
	}
	j7 = jK
b0:
	ad = j7
	K = 0
	N = j6
	goto c
z:
	if uint32(g) < 3 {
		e6 = 0
		goto G
	}
	c0 = 0
b1:
	br = ab + c0
	qZ = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	bs = aC + c0
	q0 = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	*(*uint8)(unsafe.Add(a, uint32(br))) = uint8(q0)
	*(*uint8)(unsafe.Add(a, uint32(bs))) = uint8(qZ)
	jX = 1
	jY = br + jX
	q1 = int32(*(*uint8)(unsafe.Add(a, uint32(jY))))
	jZ = bs + jX
	q2 = int32(*(*uint8)(unsafe.Add(a, uint32(jZ))))
	*(*uint8)(unsafe.Add(a, uint32(jY))) = uint8(q2)
	*(*uint8)(unsafe.Add(a, uint32(jZ))) = uint8(q1)
	j0 = 2
	j1 = br + j0
	q3 = int32(*(*uint8)(unsafe.Add(a, uint32(j1))))
	j2 = bs + j0
	q4 = int32(*(*uint8)(unsafe.Add(a, uint32(j2))))
	*(*uint8)(unsafe.Add(a, uint32(j1))) = uint8(q4)
	*(*uint8)(unsafe.Add(a, uint32(j2))) = uint8(q3)
	j3 = 3
	j4 = br + j3
	q5 = int32(*(*uint8)(unsafe.Add(a, uint32(j4))))
	j5 = bs + j3
	q6 = int32(*(*uint8)(unsafe.Add(a, uint32(j5))))
	*(*uint8)(unsafe.Add(a, uint32(j4))) = uint8(q6)
	*(*uint8)(unsafe.Add(a, uint32(j5))) = uint8(q5)
	e5 = c0 + 4
	if i != e5 {
		c0 = e5
		goto b1
	}
	goto bX
bC:
	jK = ac + 1
	if c == 0 {
		goto bY
	}
	if uint32(g) < 3 {
		e3 = 0
		goto b2
	}
	cX = 0
b3:
	bp = jH + cX
	qO = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	bq = ab + cX
	qP = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	*(*uint8)(unsafe.Add(a, uint32(bp))) = uint8(qP)
	*(*uint8)(unsafe.Add(a, uint32(bq))) = uint8(qO)
	jL = 1
	jM = bp + jL
	qQ = int32(*(*uint8)(unsafe.Add(a, uint32(jM))))
	jN = bq + jL
	qR = int32(*(*uint8)(unsafe.Add(a, uint32(jN))))
	*(*uint8)(unsafe.Add(a, uint32(jM))) = uint8(qR)
	*(*uint8)(unsafe.Add(a, uint32(jN))) = uint8(qQ)
	jO = 2
	jP = bp + jO
	qS = int32(*(*uint8)(unsafe.Add(a, uint32(jP))))
	jQ = bq + jO
	qT = int32(*(*uint8)(unsafe.Add(a, uint32(jQ))))
	*(*uint8)(unsafe.Add(a, uint32(jP))) = uint8(qT)
	*(*uint8)(unsafe.Add(a, uint32(jQ))) = uint8(qS)
	jR = 3
	jS = bp + jR
	qU = int32(*(*uint8)(unsafe.Add(a, uint32(jS))))
	jT = bq + jR
	qV = int32(*(*uint8)(unsafe.Add(a, uint32(jT))))
	*(*uint8)(unsafe.Add(a, uint32(jS))) = uint8(qV)
	*(*uint8)(unsafe.Add(a, uint32(jT))) = uint8(qU)
	e2 = cX + 4
	if i != e2 {
		cX = e2
		goto b3
	}
	if d == 0 {
		goto b4
	}
	e3 = e2
b2:
	cY = b + (e3 + jG)
	cZ = b + (e3 + cT)
	jU = d
b5:
	qW = int32(*(*uint8)(unsafe.Add(a, uint32(cY))))
	qX = int32(*(*uint8)(unsafe.Add(a, uint32(cZ))))
	*(*uint8)(unsafe.Add(a, uint32(cY))) = uint8(qX)
	*(*uint8)(unsafe.Add(a, uint32(cZ))) = uint8(qW)
	jV = 1
	jW = jU + -1
	if jW != 0 {
		cY = cY + jV
		cZ = cZ + jV
		jU = jW
		goto b5
	}
b4:
	qY = m.T0[e].(func(*base.Module, int32, int32) int32)(m, ab, aC)
	a = m.M
	if !(qY <= -1) {
		ad = jK
		K = Y
		N = V
		goto c
	}
	e4 = ac + 2
	goto z
bZ:
	j7 = ac + 2
	goto b0
b6:
	rI = m.T0[e].(func(*base.Module, int32, int32) int32)(m, ae, aD)
	a = m.M
	if rI < 0 {
		goto b7
	}
	kP = kp
b8:
	aE = kP
	goto e
H:
	if uint32(g) < 3 {
		fe = 0
		goto b9
	}
	c9 = 0
ca:
	bx = ae + c9
	ry = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	by = aD + c9
	rz = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	*(*uint8)(unsafe.Add(a, uint32(bx))) = uint8(rz)
	*(*uint8)(unsafe.Add(a, uint32(by))) = uint8(ry)
	kD = 1
	kE = bx + kD
	rA = int32(*(*uint8)(unsafe.Add(a, uint32(kE))))
	kF = by + kD
	rB = int32(*(*uint8)(unsafe.Add(a, uint32(kF))))
	*(*uint8)(unsafe.Add(a, uint32(kE))) = uint8(rB)
	*(*uint8)(unsafe.Add(a, uint32(kF))) = uint8(rA)
	kG = 2
	kH = bx + kG
	rC = int32(*(*uint8)(unsafe.Add(a, uint32(kH))))
	kI = by + kG
	rD = int32(*(*uint8)(unsafe.Add(a, uint32(kI))))
	*(*uint8)(unsafe.Add(a, uint32(kH))) = uint8(rD)
	*(*uint8)(unsafe.Add(a, uint32(kI))) = uint8(rC)
	kJ = 3
	kK = bx + kJ
	rE = int32(*(*uint8)(unsafe.Add(a, uint32(kK))))
	kL = by + kJ
	rF = int32(*(*uint8)(unsafe.Add(a, uint32(kL))))
	*(*uint8)(unsafe.Add(a, uint32(kK))) = uint8(rF)
	*(*uint8)(unsafe.Add(a, uint32(kL))) = uint8(rE)
	fd = c9 + 4
	if i != fd {
		c9 = fd
		goto ca
	}
	if d == 0 {
		aE = fc
		goto e
	}
	fe = fd
b9:
	da = b + (K + fe)
	db = b + (N + fe)
	kM = d
cb:
	rG = int32(*(*uint8)(unsafe.Add(a, uint32(da))))
	rH = int32(*(*uint8)(unsafe.Add(a, uint32(db))))
	*(*uint8)(unsafe.Add(a, uint32(da))) = uint8(rH)
	*(*uint8)(unsafe.Add(a, uint32(db))) = uint8(rG)
	kN = 1
	kO = kM + -1
	if kO != 0 {
		da = da + kN
		db = db + kN
		kM = kO
		goto cb
	}
	aE = fc
	goto e
I:
	rx = m.T0[e].(func(*base.Module, int32, int32) int32)(m, ae, aD)
	a = m.M
	if -1 < rx {
		aE = kp
		goto e
	}
	fc = af + 2
	goto H
J:
	c7 = b + (fb + kn)
	c8 = b + (K + fb)
	kA = d
cc:
	rv = int32(*(*uint8)(unsafe.Add(a, uint32(c7))))
	rw = int32(*(*uint8)(unsafe.Add(a, uint32(c8))))
	*(*uint8)(unsafe.Add(a, uint32(c7))) = uint8(rw)
	*(*uint8)(unsafe.Add(a, uint32(c8))) = uint8(rv)
	kB = 1
	kC = kA + -1
	if kC != 0 {
		c7 = c7 + kB
		c8 = c8 + kB
		kA = kC
		goto cc
	}
	goto I
cd:
	if d == 0 {
		goto I
	}
	fb = fa
	goto J
aZ:
	kz = af + 1
	if c == 0 {
		aE = kz
		goto e
	}
	fc = kz
	goto H
aY:
	kp = af + 1
	if c == 0 {
		goto b6
	}
	if uint32(g) < 3 {
		fb = 0
		goto J
	}
	c6 = 0
ce:
	bv = ko + c6
	rn = int32(*(*uint8)(unsafe.Add(a, uint32(bv))))
	bw = ae + c6
	ro = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	*(*uint8)(unsafe.Add(a, uint32(bv))) = uint8(ro)
	*(*uint8)(unsafe.Add(a, uint32(bw))) = uint8(rn)
	kq = 1
	kr = bv + kq
	rp = int32(*(*uint8)(unsafe.Add(a, uint32(kr))))
	ks = bw + kq
	rq = int32(*(*uint8)(unsafe.Add(a, uint32(ks))))
	*(*uint8)(unsafe.Add(a, uint32(kr))) = uint8(rq)
	*(*uint8)(unsafe.Add(a, uint32(ks))) = uint8(rp)
	kt = 2
	ku = bv + kt
	rr = int32(*(*uint8)(unsafe.Add(a, uint32(ku))))
	kv = bw + kt
	rs = int32(*(*uint8)(unsafe.Add(a, uint32(kv))))
	*(*uint8)(unsafe.Add(a, uint32(ku))) = uint8(rs)
	*(*uint8)(unsafe.Add(a, uint32(kv))) = uint8(rr)
	kw = 3
	kx = bv + kw
	rt = int32(*(*uint8)(unsafe.Add(a, uint32(kx))))
	ky = bw + kw
	ru = int32(*(*uint8)(unsafe.Add(a, uint32(ky))))
	*(*uint8)(unsafe.Add(a, uint32(kx))) = uint8(ru)
	*(*uint8)(unsafe.Add(a, uint32(ky))) = uint8(rt)
	fa = c6 + 4
	if i != fa {
		c6 = fa
		goto ce
	}
	goto cd
b7:
	kP = af + 2
	goto b8
u:
	if aj&ay&1 == 0 {
		dg = fh
		goto v
	}
	rT = Fn370(m, h, k, n+48)
	a = m.M
	if rT&1 != 0 {
		y = b
		z = c
		A = e
		r = L
		s = n
		B = p
		C = d
		D = i
		E = g
		F = H
		G = I
		t = J
		goto a
	}
	dg = fh
	goto v
a0:
	ff = k + -1
	if c == 0 {
		goto cf
	}
	kQ = ff
	kR = h
	dc = b + c*h
	dd = b + c*ff
cg:
	if uint32(g) < 3 {
		k1 = 0
		goto ch
	}
	de = 0
ci:
	bz = dc + de
	rJ = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	bA = dd + de
	rK = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	*(*uint8)(unsafe.Add(a, uint32(bz))) = uint8(rK)
	*(*uint8)(unsafe.Add(a, uint32(bA))) = uint8(rJ)
	kS = 1
	kT = bz + kS
	rL = int32(*(*uint8)(unsafe.Add(a, uint32(kT))))
	kU = bA + kS
	rM = int32(*(*uint8)(unsafe.Add(a, uint32(kU))))
	*(*uint8)(unsafe.Add(a, uint32(kT))) = uint8(rM)
	*(*uint8)(unsafe.Add(a, uint32(kU))) = uint8(rL)
	kV = 2
	kW = bz + kV
	rN = int32(*(*uint8)(unsafe.Add(a, uint32(kW))))
	kX = bA + kV
	rO = int32(*(*uint8)(unsafe.Add(a, uint32(kX))))
	*(*uint8)(unsafe.Add(a, uint32(kW))) = uint8(rO)
	*(*uint8)(unsafe.Add(a, uint32(kX))) = uint8(rN)
	kY = 3
	kZ = bz + kY
	rP = int32(*(*uint8)(unsafe.Add(a, uint32(kZ))))
	k0 = bA + kY
	rQ = int32(*(*uint8)(unsafe.Add(a, uint32(k0))))
	*(*uint8)(unsafe.Add(a, uint32(kZ))) = uint8(rQ)
	*(*uint8)(unsafe.Add(a, uint32(k0))) = uint8(rP)
	fg = de + 4
	if i != fg {
		de = fg
		goto ci
	}
	if d == 0 {
		goto cj
	}
	k1 = fg
ch:
	df = k1
	k2 = d
ck:
	k3 = dc + df
	rR = int32(*(*uint8)(unsafe.Add(a, uint32(k3))))
	k4 = dd + df
	rS = int32(*(*uint8)(unsafe.Add(a, uint32(k4))))
	*(*uint8)(unsafe.Add(a, uint32(k3))) = uint8(rS)
	*(*uint8)(unsafe.Add(a, uint32(k4))) = uint8(rR)
	k5 = k2 + -1
	if k5 != 0 {
		df = df + 1
		k2 = k5
		goto ck
	}
cj:
	k6 = kR + 1
	k7 = kQ + -1
	if uint32(k6) < uint32(k7) {
		kQ = k7
		kR = k6
		dc = dc + c
		dd = dd + p
		goto cg
	}
cf:
	fh = ff - h7
	goto u
a1:
	fi = dg * c
	k8 = b + fi
	rU = m.T0[e].(func(*base.Module, int32, int32) int32)(m, b+(h+-1)*c, k8)
	a = m.M
	if rU < 0 {
		ft = fi
		goto a2
	}
	k9 = h * c
	bB = b + k9
	if c != 0 {
		goto cl
	}
	la = k
	dh = h
cm:
	di = la + -1
	if uint32(di) < uint32(dh) {
		goto cn
	}
	fj = di
co:
	dj = dh
cp:
	if fj == dj {
		goto aG
	}
	dk = dj + 1
	rV = m.T0[e].(func(*base.Module, int32, int32) int32)(m, bB, b)
	a = m.M
	if -1 < rV {
		dj = dk
		goto cp
	}
	lb = dj + 0
	if uint32(di) <= uint32(lb) {
		aN = b
		av = k
		aO = c
		aP = e
		aQ = L
		aR = n
		b3 = am
		aS = p
		aT = d
		aU = i
		aV = g
		aW = H
		aX = I
		aY = J
		b4 = ay
		b5 = aj
		aZ = ak
		aw = dk
		goto d
	}
	fk = di
cq:
	rW = m.T0[e].(func(*base.Module, int32, int32) int32)(m, bB, b)
	a = m.M
	if -1 < rW {
		la = fk
		dh = dk
		goto cm
	}
	lc = fk + -1
	if uint32(lc) <= uint32(lb) {
		aN = b
		av = k
		aO = c
		aP = e
		aQ = L
		aR = n
		b3 = am
		aS = p
		aT = d
		aU = i
		aV = g
		aW = H
		aX = I
		aY = J
		b4 = ay
		b5 = aj
		aZ = ak
		aw = dk
		goto d
	}
	fk = lc
	goto cq
cl:
	rX = base.B2i32(uint32(g) < 3)
	if uint32(g) < 3 {
		fm = 0
		goto K
	}
	dl = 0
cr:
	bC = bB + dl
	rY = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	bD = k8 + dl
	rZ = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	*(*uint8)(unsafe.Add(a, uint32(bC))) = uint8(rZ)
	*(*uint8)(unsafe.Add(a, uint32(bD))) = uint8(rY)
	ld = 1
	le = bC + ld
	r0 = int32(*(*uint8)(unsafe.Add(a, uint32(le))))
	lf = bD + ld
	r1 = int32(*(*uint8)(unsafe.Add(a, uint32(lf))))
	*(*uint8)(unsafe.Add(a, uint32(le))) = uint8(r1)
	*(*uint8)(unsafe.Add(a, uint32(lf))) = uint8(r0)
	lg = 2
	lh = bC + lg
	r2 = int32(*(*uint8)(unsafe.Add(a, uint32(lh))))
	li = bD + lg
	r3 = int32(*(*uint8)(unsafe.Add(a, uint32(li))))
	*(*uint8)(unsafe.Add(a, uint32(lh))) = uint8(r3)
	*(*uint8)(unsafe.Add(a, uint32(li))) = uint8(r2)
	lj = 3
	lk = bC + lj
	r4 = int32(*(*uint8)(unsafe.Add(a, uint32(lk))))
	ll = bD + lj
	r5 = int32(*(*uint8)(unsafe.Add(a, uint32(ll))))
	*(*uint8)(unsafe.Add(a, uint32(lk))) = uint8(r5)
	*(*uint8)(unsafe.Add(a, uint32(ll))) = uint8(r4)
	fl = dl + 4
	if i != fl {
		dl = fl
		goto cr
	}
	if d != 0 {
		fm = fl
		goto K
	}
cs:
	ap = h
	fn = k
L:
	bE = fn + -1
	if uint32(bE) < uint32(ap) {
		goto ct
	}
	lp = bE
cu:
	lq = c * (ap + 1)
	fo = b
	bF = ap
	fp = b + lq
cv:
	if lp == bF {
		goto M
	}
	fq = bF + 1
	lr = fo + c
	r8 = m.T0[e].(func(*base.Module, int32, int32) int32)(m, bB, fo+lq)
	a = m.M
	if -1 < r8 {
		fo = lr
		bF = fq
		fp = fp + c
		goto cv
	}
	ls = bF + 0
	if uint32(bE) <= uint32(ls) {
		goto M
	}
	bG = b + c*bE
	do = bE
cw:
	r9 = m.T0[e].(func(*base.Module, int32, int32) int32)(m, bB, bG)
	a = m.M
	if 0 <= r9 {
		goto cx
	}
	lt = do + -1
	if uint32(ls) < uint32(lt) {
		bG = bG + p
		do = lt
		goto cw
	}
M:
	aN = b
	av = k
	aO = c
	aP = e
	aQ = L
	aR = n
	b3 = am
	aS = p
	aT = d
	aU = i
	aV = g
	aW = H
	aX = I
	aY = J
	b4 = ay
	b5 = aj
	aZ = ak
	aw = bF + 1
	goto d
cn:
	fj = dh
	goto co
K:
	dm = b + (fm + k9)
	dn = b + (fm + fi)
	lm = d
cy:
	r6 = int32(*(*uint8)(unsafe.Add(a, uint32(dm))))
	r7 = int32(*(*uint8)(unsafe.Add(a, uint32(dn))))
	*(*uint8)(unsafe.Add(a, uint32(dm))) = uint8(r7)
	*(*uint8)(unsafe.Add(a, uint32(dn))) = uint8(r6)
	ln = 1
	lo = lm + -1
	if lo != 0 {
		dm = dm + ln
		dn = dn + ln
		lm = lo
		goto cy
	}
	goto cs
ct:
	lp = ap
	goto cu
cx:
	if uint32(g) < 3 {
		fs = 0
		goto cz
	}
	dp = 0
cA:
	bH = lr + c*ap + dp
	sa = int32(*(*uint8)(unsafe.Add(a, uint32(bH))))
	bI = bG + dp
	sb = int32(*(*uint8)(unsafe.Add(a, uint32(bI))))
	*(*uint8)(unsafe.Add(a, uint32(bH))) = uint8(sb)
	*(*uint8)(unsafe.Add(a, uint32(bI))) = uint8(sa)
	lu = 1
	lv = bH + lu
	sc = int32(*(*uint8)(unsafe.Add(a, uint32(lv))))
	lw = bI + lu
	sd = int32(*(*uint8)(unsafe.Add(a, uint32(lw))))
	*(*uint8)(unsafe.Add(a, uint32(lv))) = uint8(sd)
	*(*uint8)(unsafe.Add(a, uint32(lw))) = uint8(sc)
	lx = 2
	ly = bH + lx
	se = int32(*(*uint8)(unsafe.Add(a, uint32(ly))))
	lz = bI + lx
	sf = int32(*(*uint8)(unsafe.Add(a, uint32(lz))))
	*(*uint8)(unsafe.Add(a, uint32(ly))) = uint8(sf)
	*(*uint8)(unsafe.Add(a, uint32(lz))) = uint8(se)
	lA = 3
	lB = bH + lA
	sg = int32(*(*uint8)(unsafe.Add(a, uint32(lB))))
	lC = bI + lA
	sh = int32(*(*uint8)(unsafe.Add(a, uint32(lC))))
	*(*uint8)(unsafe.Add(a, uint32(lB))) = uint8(sh)
	*(*uint8)(unsafe.Add(a, uint32(lC))) = uint8(sg)
	fr = dp + 4
	if i != fr {
		dp = fr
		goto cA
	}
	if d == 0 {
		ap = fq
		fn = do
		goto L
	}
	fs = fr
cz:
	dq = bG + fs
	dr = fp + fs
	lD = d
cB:
	si = int32(*(*uint8)(unsafe.Add(a, uint32(dr))))
	sj = int32(*(*uint8)(unsafe.Add(a, uint32(dq))))
	*(*uint8)(unsafe.Add(a, uint32(dr))) = uint8(sj)
	*(*uint8)(unsafe.Add(a, uint32(dq))) = uint8(si)
	lE = 1
	lF = lD + -1
	if lF != 0 {
		dq = dq + lE
		dr = dr + lE
		lD = lF
		goto cB
	}
	ap = fq
	fn = do
	goto L
a9:
	if c == 0 {
		goto N
	}
	mc = aF * c
	if uint32(g) < 3 {
		fG = 0
		goto cC
	}
	dA = 0
cD:
	bQ = lU + bJ + dA
	sG = int32(*(*uint8)(unsafe.Add(a, uint32(bQ))))
	bR = b + mc + dA
	sH = int32(*(*uint8)(unsafe.Add(a, uint32(bR))))
	*(*uint8)(unsafe.Add(a, uint32(bQ))) = uint8(sH)
	*(*uint8)(unsafe.Add(a, uint32(bR))) = uint8(sG)
	md = 1
	me = bQ + md
	sI = int32(*(*uint8)(unsafe.Add(a, uint32(me))))
	mf = bR + md
	sJ = int32(*(*uint8)(unsafe.Add(a, uint32(mf))))
	*(*uint8)(unsafe.Add(a, uint32(me))) = uint8(sJ)
	*(*uint8)(unsafe.Add(a, uint32(mf))) = uint8(sI)
	mg = 2
	mh = bQ + mg
	sK = int32(*(*uint8)(unsafe.Add(a, uint32(mh))))
	mi = bR + mg
	sL = int32(*(*uint8)(unsafe.Add(a, uint32(mi))))
	*(*uint8)(unsafe.Add(a, uint32(mh))) = uint8(sL)
	*(*uint8)(unsafe.Add(a, uint32(mi))) = uint8(sK)
	mj = 3
	mk = bQ + mj
	sM = int32(*(*uint8)(unsafe.Add(a, uint32(mk))))
	ml = bR + mj
	sN = int32(*(*uint8)(unsafe.Add(a, uint32(ml))))
	*(*uint8)(unsafe.Add(a, uint32(mk))) = uint8(sN)
	*(*uint8)(unsafe.Add(a, uint32(ml))) = uint8(sM)
	fF = dA + 4
	if i != fF {
		dA = fF
		goto cD
	}
	if d == 0 {
		goto N
	}
	fG = fF
cC:
	dB = fx + fG
	dC = b + (fG + mc)
	mm = d
cE:
	sO = int32(*(*uint8)(unsafe.Add(a, uint32(dB))))
	sP = int32(*(*uint8)(unsafe.Add(a, uint32(dC))))
	*(*uint8)(unsafe.Add(a, uint32(dB))) = uint8(sP)
	*(*uint8)(unsafe.Add(a, uint32(dC))) = uint8(sO)
	mn = 1
	mo = mm + -1
	if mo != 0 {
		dB = dB + mn
		dC = dC + mn
		mm = mo
		goto cE
	}
N:
	dD = aF + -1
	if uint32(dD) < uint32(dw) {
		dY = dD
		goto O
	}
	dE = 0
	dF = dE
	ag = dE
	fH = dD
	aq = dw
	fI = dw
	ar = dD
	fJ = dE
	fK = dE
cF:
	dG = ar - aq + 1
	if dF == 0 {
		goto cG
	}
	mp = 0
	if ag == mp {
		goto cH
	}
	aI = dF
	aJ = ag
	as = aq
	bS = 0
o:
	aK = ar - bS
	if uint32(aI) < uint32(aJ) {
		goto cI
	}
	at = aJ
cJ:
	if at == 0 {
		goto P
	}
	if c == 0 {
		goto P
	}
	dO = 0
cK:
	sY = int32(*(*uint8)(unsafe.Add(a, uint32(n+640+fK+dO))))
	mG = (fH - sY) * c
	sZ = int32(*(*uint8)(unsafe.Add(a, uint32(n+576+fJ+dO))))
	mH = (fI + sZ) * c
	if uint32(g) < 3 {
		fY = 0
		goto cL
	}
	dP = 0
cM:
	bT = b + mH + dP
	s0 = int32(*(*uint8)(unsafe.Add(a, uint32(bT))))
	bU = b + mG + dP
	s1 = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	*(*uint8)(unsafe.Add(a, uint32(bT))) = uint8(s1)
	*(*uint8)(unsafe.Add(a, uint32(bU))) = uint8(s0)
	mI = 1
	mJ = bT + mI
	s2 = int32(*(*uint8)(unsafe.Add(a, uint32(mJ))))
	mK = bU + mI
	s3 = int32(*(*uint8)(unsafe.Add(a, uint32(mK))))
	*(*uint8)(unsafe.Add(a, uint32(mJ))) = uint8(s3)
	*(*uint8)(unsafe.Add(a, uint32(mK))) = uint8(s2)
	mL = 2
	mM = bT + mL
	s4 = int32(*(*uint8)(unsafe.Add(a, uint32(mM))))
	mN = bU + mL
	s5 = int32(*(*uint8)(unsafe.Add(a, uint32(mN))))
	*(*uint8)(unsafe.Add(a, uint32(mM))) = uint8(s5)
	*(*uint8)(unsafe.Add(a, uint32(mN))) = uint8(s4)
	mO = 3
	mP = bT + mO
	s6 = int32(*(*uint8)(unsafe.Add(a, uint32(mP))))
	mQ = bU + mO
	s7 = int32(*(*uint8)(unsafe.Add(a, uint32(mQ))))
	*(*uint8)(unsafe.Add(a, uint32(mP))) = uint8(s7)
	*(*uint8)(unsafe.Add(a, uint32(mQ))) = uint8(s6)
	fX = dP + 4
	if i != fX {
		dP = fX
		goto cM
	}
	if d == 0 {
		goto cN
	}
	fY = fX
cL:
	dQ = b + (fY + mH)
	dR = b + (fY + mG)
	mR = d
cO:
	s8 = int32(*(*uint8)(unsafe.Add(a, uint32(dQ))))
	s9 = int32(*(*uint8)(unsafe.Add(a, uint32(dR))))
	*(*uint8)(unsafe.Add(a, uint32(dQ))) = uint8(s9)
	*(*uint8)(unsafe.Add(a, uint32(dR))) = uint8(s8)
	mS = 1
	mT = mR + -1
	if mT != 0 {
		dQ = dQ + mS
		dR = dR + mS
		mR = mT
		goto cO
	}
cN:
	mU = dO + 1
	if mU != at {
		dO = mU
		goto cK
	}
P:
	mV = at + fK
	bV = aJ - at
	if bV != 0 {
		goto cP
	}
	mW = 0
cQ:
	mX = at + fJ
	aL = aI - at
	if aL != 0 {
		goto cR
	}
	mY = 0
cS:
	if bV != 0 {
		goto cT
	}
	fZ = aK
cU:
	if aL != 0 {
		goto cV
	}
	f0 = as
cW:
	if uint32(as) <= uint32(aK) {
		dF = aL
		ag = bV
		fH = fZ
		aq = as
		fI = f0
		ar = aK
		fJ = mY
		fK = mW
		goto cF
	}
	if aL == 0 {
		f4 = as
		nh = aK
		goto cX
	}
	if c == 0 {
		goto cY
	}
	dS = b + c*(ar-bS)
	mZ = aL
	m0 = aK
cZ:
	f1 = mZ + -1
	ta = int32(*(*uint8)(unsafe.Add(a, uint32(n+576+mX+f1))))
	m1 = b + (f0+ta)*c
	if uint32(g) < 3 {
		nb = 0
		goto c0
	}
	dT = 0
c1:
	bW = m1 + dT
	tb = int32(*(*uint8)(unsafe.Add(a, uint32(bW))))
	bX = dS + dT
	tc = int32(*(*uint8)(unsafe.Add(a, uint32(bX))))
	*(*uint8)(unsafe.Add(a, uint32(bW))) = uint8(tc)
	*(*uint8)(unsafe.Add(a, uint32(bX))) = uint8(tb)
	m2 = 1
	m3 = bW + m2
	td = int32(*(*uint8)(unsafe.Add(a, uint32(m3))))
	m4 = bX + m2
	te = int32(*(*uint8)(unsafe.Add(a, uint32(m4))))
	*(*uint8)(unsafe.Add(a, uint32(m3))) = uint8(te)
	*(*uint8)(unsafe.Add(a, uint32(m4))) = uint8(td)
	m5 = 2
	m6 = bW + m5
	tf = int32(*(*uint8)(unsafe.Add(a, uint32(m6))))
	m7 = bX + m5
	tg = int32(*(*uint8)(unsafe.Add(a, uint32(m7))))
	*(*uint8)(unsafe.Add(a, uint32(m6))) = uint8(tg)
	*(*uint8)(unsafe.Add(a, uint32(m7))) = uint8(tf)
	m8 = 3
	m9 = bW + m8
	th = int32(*(*uint8)(unsafe.Add(a, uint32(m9))))
	na = bX + m8
	ti = int32(*(*uint8)(unsafe.Add(a, uint32(na))))
	*(*uint8)(unsafe.Add(a, uint32(m9))) = uint8(ti)
	*(*uint8)(unsafe.Add(a, uint32(na))) = uint8(th)
	f2 = dT + 4
	if i != f2 {
		dT = f2
		goto c1
	}
	if d == 0 {
		goto c2
	}
	nb = f2
c0:
	dU = nb
	nc = d
c3:
	nd = m1 + dU
	tj = int32(*(*uint8)(unsafe.Add(a, uint32(nd))))
	ne = dS + dU
	tk = int32(*(*uint8)(unsafe.Add(a, uint32(ne))))
	*(*uint8)(unsafe.Add(a, uint32(nd))) = uint8(tk)
	*(*uint8)(unsafe.Add(a, uint32(ne))) = uint8(tj)
	nf = nc + -1
	if nf != 0 {
		dU = dU + 1
		nc = nf
		goto c3
	}
c2:
	ng = m0 + -1
	if f1 != 0 {
		dS = dS + p
		mZ = f1
		m0 = ng
		goto cZ
	}
	f3 = ng
c4:
	f4 = f3 + 1
	nh = f3
cX:
	if bV == 0 {
		dY = nh
		goto O
	}
	dV = b + c*f4
	ni = bV
	f5 = f4
c5:
	f6 = ni + -1
	if c == 0 {
		goto Q
	}
	tl = int32(*(*uint8)(unsafe.Add(a, uint32(n+640+mV+f6))))
	nj = b + (fZ-tl)*c
	if uint32(g) < 3 {
		nt = 0
		goto c6
	}
	dW = 0
c7:
	bY = nj + dW
	tm = int32(*(*uint8)(unsafe.Add(a, uint32(bY))))
	bZ = dV + dW
	tn = int32(*(*uint8)(unsafe.Add(a, uint32(bZ))))
	*(*uint8)(unsafe.Add(a, uint32(bY))) = uint8(tn)
	*(*uint8)(unsafe.Add(a, uint32(bZ))) = uint8(tm)
	nk = 1
	nl = bY + nk
	to = int32(*(*uint8)(unsafe.Add(a, uint32(nl))))
	nm = bZ + nk
	tp = int32(*(*uint8)(unsafe.Add(a, uint32(nm))))
	*(*uint8)(unsafe.Add(a, uint32(nl))) = uint8(tp)
	*(*uint8)(unsafe.Add(a, uint32(nm))) = uint8(to)
	nn = 2
	no = bY + nn
	tq = int32(*(*uint8)(unsafe.Add(a, uint32(no))))
	np = bZ + nn
	tr = int32(*(*uint8)(unsafe.Add(a, uint32(np))))
	*(*uint8)(unsafe.Add(a, uint32(no))) = uint8(tr)
	*(*uint8)(unsafe.Add(a, uint32(np))) = uint8(tq)
	nq = 3
	nr = bY + nq
	ts = int32(*(*uint8)(unsafe.Add(a, uint32(nr))))
	ns = bZ + nq
	tt = int32(*(*uint8)(unsafe.Add(a, uint32(ns))))
	*(*uint8)(unsafe.Add(a, uint32(nr))) = uint8(tt)
	*(*uint8)(unsafe.Add(a, uint32(ns))) = uint8(ts)
	f7 = dW + 4
	if i != f7 {
		dW = f7
		goto c7
	}
	if d == 0 {
		goto Q
	}
	nt = f7
c6:
	dX = nt
	nu = d
c8:
	nv = nj + dX
	tu = int32(*(*uint8)(unsafe.Add(a, uint32(nv))))
	nw = dV + dX
	tv = int32(*(*uint8)(unsafe.Add(a, uint32(nw))))
	*(*uint8)(unsafe.Add(a, uint32(nv))) = uint8(tv)
	*(*uint8)(unsafe.Add(a, uint32(nw))) = uint8(tu)
	nx = nu + -1
	if nx != 0 {
		dX = dX + 1
		nu = nx
		goto c8
	}
Q:
	if f6 != 0 {
		dV = dV + c
		ni = f6
		f5 = f5 + 1
		goto c5
	}
	dY = f5
O:
	ny = dY * c
	if c == 0 {
		goto R
	}
	if uint32(g) < 3 {
		f9 = 0
		goto c9
	}
	dZ = 0
da:
	b0 = b + ny + dZ
	tw = int32(*(*uint8)(unsafe.Add(a, uint32(b0))))
	b1 = u + dZ
	tx = int32(*(*uint8)(unsafe.Add(a, uint32(b1))))
	*(*uint8)(unsafe.Add(a, uint32(b0))) = uint8(tx)
	*(*uint8)(unsafe.Add(a, uint32(b1))) = uint8(tw)
	nz = 1
	nA = b0 + nz
	ty = int32(*(*uint8)(unsafe.Add(a, uint32(nA))))
	nB = b1 + nz
	tz = int32(*(*uint8)(unsafe.Add(a, uint32(nB))))
	*(*uint8)(unsafe.Add(a, uint32(nA))) = uint8(tz)
	*(*uint8)(unsafe.Add(a, uint32(nB))) = uint8(ty)
	nC = 2
	nD = b0 + nC
	tA = int32(*(*uint8)(unsafe.Add(a, uint32(nD))))
	nE = b1 + nC
	tB = int32(*(*uint8)(unsafe.Add(a, uint32(nE))))
	*(*uint8)(unsafe.Add(a, uint32(nD))) = uint8(tB)
	*(*uint8)(unsafe.Add(a, uint32(nE))) = uint8(tA)
	nF = 3
	nG = b0 + nF
	tC = int32(*(*uint8)(unsafe.Add(a, uint32(nG))))
	nH = b1 + nF
	tD = int32(*(*uint8)(unsafe.Add(a, uint32(nH))))
	*(*uint8)(unsafe.Add(a, uint32(nG))) = uint8(tD)
	*(*uint8)(unsafe.Add(a, uint32(nH))) = uint8(tC)
	f8 = dZ + 4
	if i != f8 {
		dZ = f8
		goto da
	}
	if d == 0 {
		goto R
	}
	f9 = f8
c9:
	d0 = b + (ny + f9)
	d1 = b + (f9 + bJ)
	nI = d
db:
	tE = int32(*(*uint8)(unsafe.Add(a, uint32(d0))))
	tF = int32(*(*uint8)(unsafe.Add(a, uint32(d1))))
	*(*uint8)(unsafe.Add(a, uint32(d0))) = uint8(tF)
	*(*uint8)(unsafe.Add(a, uint32(d1))) = uint8(tE)
	nJ = 1
	nK = nI + -1
	if nK != 0 {
		d0 = d0 + nJ
		d1 = d1 + nJ
		nI = nK
		goto db
	}
R:
	b2 = 0
	au = dY
	goto k
h:
	fR = dL + aq
	if O != 0 {
		goto dc
	}
	aI = aH
	aJ = ag
	as = fR
	bS = 0
	goto o
cG:
	fL = 0
	dH = int32(uint32(dG) >> (uint(base.B2i32(ag == fL)) % 32))
	ms = 64
	if uint32(dH) < uint32(ms) {
		goto dd
	}
	aG = ms
de:
	mt = dG - aG
	mu = 64
	if uint32(mt) < uint32(mu) {
		goto df
	}
	mv = mu
dg:
	if ag != 0 {
		goto dh
	}
	dI = mv
di:
	if dH != 0 {
		goto dj
	}
	dL = 0
	aH = fL
	O = dI
	goto h
cH:
	mq = 64
	if uint32(dG) < uint32(mq) {
		goto dk
	}
	mr = mq
dl:
	dL = mp
	aH = dF
	O = mr
	goto h
dk:
	mr = dG
	goto dl
dd:
	aG = dH
	goto de
df:
	mv = mt
	goto dg
dh:
	dI = fL
	goto di
dj:
	mw = 0
	if dH == 1 {
		fP = mw
		fQ = mw
		goto dm
	}
	mx = 1
	my = 0
	dJ = my
	dK = b
	fM = my
dn:
	mz = n + 576
	*(*uint8)(unsafe.Add(a, uint32(mz+fM))) = uint8(dJ)
	sQ = m.T0[e].(func(*base.Module, int32, int32) int32)(m, dK+c*aq, u)
	a = m.M
	mA = -1
	mB = 31
	mC = fM + int32(uint32(sQ^mA)>>(uint(mB)%32))
	sR = dJ + 1
	*(*uint8)(unsafe.Add(a, uint32(mz+mC))) = uint8(sR)
	sS = m.T0[e].(func(*base.Module, int32, int32) int32)(m, dK+c*(aq+mx), u)
	a = m.M
	fN = mC + int32(uint32(sS^mA)>>(uint(mB)%32))
	fO = dJ + 2
	if aG&126 != fO {
		dJ = fO
		dK = dK + H
		fM = fN
		goto dn
	}
	if aG&mx == 0 {
		dL = aG
		aH = fN
		O = dI
		goto h
	}
	fP = fO
	fQ = fN
dm:
	*(*uint8)(unsafe.Add(a, uint32(n+576+fQ))) = uint8(fP)
	sT = m.T0[e].(func(*base.Module, int32, int32) int32)(m, b+(fP+aq)*c, u)
	a = m.M
	dL = aG
	aH = fQ + int32(uint32(sT^-1)>>31)
	O = dI
	goto h
dc:
	if O == 1 {
		fV = 0
		fW = ag
		goto do
	}
	dM = 0
	dN = b
	fS = ag
dp:
	mD = n + 640
	*(*uint8)(unsafe.Add(a, uint32(mD+fS))) = uint8(dM)
	sU = m.T0[e].(func(*base.Module, int32, int32) int32)(m, dN+c*ar, u)
	a = m.M
	mE = 31
	mF = int32(uint32(sU)>>(uint(mE)%32)) + fS
	sV = dM + 1
	*(*uint8)(unsafe.Add(a, uint32(mD+mF))) = uint8(sV)
	sW = m.T0[e].(func(*base.Module, int32, int32) int32)(m, dN+c*(ar+-1), u)
	a = m.M
	fT = int32(uint32(sW)>>(uint(mE)%32)) + mF
	fU = dM + 2
	if O&-2 != fU {
		dM = fU
		dN = dN + I
		fS = fT
		goto dp
	}
	if O&1 == 0 {
		aI = aH
		aJ = fT
		as = fR
		bS = O
		goto o
	}
	fV = fU
	fW = fT
do:
	*(*uint8)(unsafe.Add(a, uint32(n+640+fW))) = uint8(fV)
	sX = m.T0[e].(func(*base.Module, int32, int32) int32)(m, b+(ar-fV)*c, u)
	a = m.M
	aI = aH
	aJ = int32(uint32(sX)>>31) + fW
	as = fR
	bS = O
	goto o
cI:
	at = aI
	goto cJ
cP:
	mW = mV
	goto cQ
cR:
	mY = mX
	goto cS
cT:
	fZ = fH
	goto cU
cV:
	f0 = fI
	goto cW
cY:
	f3 = aK - aL
	goto c4
bd:
	nM = k
	goto be
bf:
	nN = ga
	goto bg
bh:
	nO = ah
	goto bi
bj:
	nP = au
	goto bk
bl:
	nQ = h
	goto bm
aK:
	nW = nV
	goto aL
ax:
	d9 = o + 1
	if uint32(P) <= uint32(d9) {
		y = f
		z = j
		A = l
		r = Q
		s = R
		B = v
		C = q
		D = w
		E = x
		F = S
		G = T
		t = U
		goto a
	}
	if j == 0 {
		goto dq
	}
	gm = d9
	gp = o
	gr = j * o
	gt = j * d9
	ea = gm
	gn = gp
	gq = gr
	gs = gt
dr:
	tY = m.T0[l].(func(*base.Module, int32, int32) int32)(m, f+ea*j, f+gn*j)
	a = m.M
	if -1 < tY {
		goto ds
	}
	gu = gn
	eb = gq
	ec = gs
dt:
	if uint32(x) < 3 {
		ot = 0
		goto du
	}
	ed = 0
dv:
	b9 = f + ec + ed
	tZ = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	ca = f + eb + ed
	t0 = int32(*(*uint8)(unsafe.Add(a, uint32(ca))))
	*(*uint8)(unsafe.Add(a, uint32(b9))) = uint8(t0)
	*(*uint8)(unsafe.Add(a, uint32(ca))) = uint8(tZ)
	ok = 1
	ol = b9 + ok
	t1 = int32(*(*uint8)(unsafe.Add(a, uint32(ol))))
	om = ca + ok
	t2 = int32(*(*uint8)(unsafe.Add(a, uint32(om))))
	*(*uint8)(unsafe.Add(a, uint32(ol))) = uint8(t2)
	*(*uint8)(unsafe.Add(a, uint32(om))) = uint8(t1)
	on = 2
	oo = b9 + on
	t3 = int32(*(*uint8)(unsafe.Add(a, uint32(oo))))
	op = ca + on
	t4 = int32(*(*uint8)(unsafe.Add(a, uint32(op))))
	*(*uint8)(unsafe.Add(a, uint32(oo))) = uint8(t4)
	*(*uint8)(unsafe.Add(a, uint32(op))) = uint8(t3)
	oq = 3
	or = b9 + oq
	t5 = int32(*(*uint8)(unsafe.Add(a, uint32(or))))
	os = ca + oq
	t6 = int32(*(*uint8)(unsafe.Add(a, uint32(os))))
	*(*uint8)(unsafe.Add(a, uint32(or))) = uint8(t6)
	*(*uint8)(unsafe.Add(a, uint32(os))) = uint8(t5)
	gv = ed + 4
	if w != gv {
		ed = gv
		goto dv
	}
	if q == 0 {
		goto dw
	}
	ot = gv
du:
	ee = ot
	ou = q
dx:
	ov = f + ec + ee
	t7 = int32(*(*uint8)(unsafe.Add(a, uint32(ov))))
	ow = f + eb + ee
	t8 = int32(*(*uint8)(unsafe.Add(a, uint32(ow))))
	*(*uint8)(unsafe.Add(a, uint32(ov))) = uint8(t8)
	*(*uint8)(unsafe.Add(a, uint32(ow))) = uint8(t7)
	ox = ou + -1
	if ox != 0 {
		ee = ee + 1
		ou = ox
		goto dx
	}
dw:
	oy = gu + -1
	t9 = m.T0[l].(func(*base.Module, int32, int32) int32)(m, f+gu*j, f+oy*j)
	a = m.M
	if t9 < 0 {
		gu = oy
		eb = eb - j
		ec = ec - j
		goto dt
	}
ds:
	oz = ea + 1
	if oz != P {
		gm = oz
		gp = ea
		gr = gq + j
		gt = gs + j
		ea = gm
		gn = gp
		gq = gr
		gs = gt
		goto dr
	}
	y = f
	z = j
	A = l
	r = Q
	s = R
	B = v
	C = q
	D = w
	E = x
	F = S
	G = T
	t = U
	goto a
ay:
	oh = P + (o ^ -1)
	if oh&1 == 0 {
		gi = d3
		goto dy
	}
	gh = o
dz:
	tV = m.T0[l].(func(*base.Module, int32, int32) int32)(m, f, f)
	a = m.M
	if -1 < tV {
		goto dA
	}
	if uint32(o) < uint32(gh) {
		gh = gh + -1
		goto dz
	}
dA:
	gi = o + 2
dy:
	if oh == 1 {
		y = f
		z = j
		A = l
		r = Q
		s = R
		B = v
		C = q
		D = w
		E = x
		F = S
		G = T
		t = U
		goto a
	}
	b8 = gi
	gj = gi + -1
dB:
	if uint32(b8) <= uint32(o) {
		goto S
	}
	gk = gj
dC:
	tW = m.T0[l].(func(*base.Module, int32, int32) int32)(m, f, f)
	a = m.M
	if -1 < tW {
		goto S
	}
	if uint32(o) < uint32(gk) {
		gk = gk + -1
		goto dC
	}
S:
	if uint32(b8) < uint32(o) {
		goto T
	}
	gl = b8
dD:
	tX = m.T0[l].(func(*base.Module, int32, int32) int32)(m, f, f)
	a = m.M
	if -1 < tX {
		goto T
	}
	if uint32(o) < uint32(gl) {
		gl = gl + -1
		goto dD
	}
T:
	oi = 2
	oj = b8 + oi
	if oj != P {
		b8 = oj
		gj = gj + oi
		goto dB
	}
	y = f
	z = j
	A = l
	r = Q
	s = R
	B = v
	C = q
	D = w
	E = x
	F = S
	G = T
	t = U
	goto a
dq:
	oA = P + (o ^ -1)
	if oA&1 == 0 {
		oB = d9
		goto dE
	}
	ua = m.T0[l].(func(*base.Module, int32, int32) int32)(m, f, f)
	a = m.M
	if -1 < ua {
		goto dF
	}
dG:
	ub = m.T0[l].(func(*base.Module, int32, int32) int32)(m, f, f)
	a = m.M
	if ub < 0 {
		goto dG
	}
dF:
	oB = o + 2
dE:
	if oA == 1 {
		y = f
		z = j
		A = l
		r = Q
		s = R
		B = v
		C = q
		D = w
		E = x
		F = S
		G = T
		t = U
		goto a
	}
	oC = oB
dH:
	uc = m.T0[l].(func(*base.Module, int32, int32) int32)(m, f, f)
	a = m.M
	if -1 < uc {
		goto dI
	}
dJ:
	ud = m.T0[l].(func(*base.Module, int32, int32) int32)(m, f, f)
	a = m.M
	if ud < 0 {
		goto dJ
	}
dI:
	ue = m.T0[l].(func(*base.Module, int32, int32) int32)(m, f, f)
	a = m.M
	if -1 < ue {
		goto dK
	}
dL:
	uf = m.T0[l].(func(*base.Module, int32, int32) int32)(m, f, f)
	a = m.M
	if uf < 0 {
		goto dL
	}
dK:
	oD = oC + 2
	if oD != P {
		oC = oD
		goto dH
	}
	y = f
	z = j
	A = l
	r = Q
	s = R
	B = v
	C = q
	D = w
	E = x
	F = S
	G = T
	t = U
	goto a
	goto r
}
func Fn477(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, j, k, d, l, n, g, h, o, p, q, r, s, t int64
	var u, b, c, i, v, w, x, y, z, A int32
	var B float64
	e = 0
	u = m.G0
	b = u - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	f = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	c = base.I32_wrap_i64(f)
	if c != 1 {
		goto c
	}
	j = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = k
a:
	m.G0 = b + 96
	return
d:
	Fn1758(m, 42, 32)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if c&-2 == 4 {
		goto d
	}
	if c == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0))) = 9221120237041090560
		goto a
	}
	B = *(*float64)(unsafe.Add(a, uint32(l1)))
	i = base.I32_trunc_sat_f64_u(B)
	d = f & 4294967295
	v = base.B2i32(d != 2)
	if v&base.B2i32(d != 7) != 0 {
		goto e
	}
	if i == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0))) = 0
		goto a
	}
e:
	if d != 2 {
		goto f
	}
	if i == 1 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
		goto a
	}
f:
	if c&-129 != 67 {
		goto g
	}
	l = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	Fn637(m, l0, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	goto a
g:
	g = 195
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	h = 4658340495817179136
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = h
	o = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	Fn795(m, b+64, b+48, b+32)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if y != 1 {
		goto h
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = r
	goto a
b:
	return
h:
	s = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	Fn477(m, l0, b+16)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn1730(m *base.Module) {
	return
}
