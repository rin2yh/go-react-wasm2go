package p8

import (
	base "github.com/rin2yh/goreact/internal/engineserver/base"
	_ "github.com/rin2yh/goreact/internal/engineserver/p7"
	"unsafe"
)

func Fn16(m *base.Module) {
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
	e = Fn556(m, c, b+8)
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
	Fn1249(m, 70)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn1249(m, 71)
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
	d = Fn467(m, f+1)
	a = m.M
	if d == 0 {
		goto c
	}
	l = Fn557(m, c, d, f)
	a = m.M
	if l != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(d+n))) = uint8(o)
	p = Fn1251(m, c, d)
	a = m.M
	if p != 0 {
		goto c
	}
	Fn469(m, d)
	a = m.M
f:
	c = c + 1
	goto d
}
func Fn231(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var Bh, b, Bi, Bj, n, o, d, dm, Bk, Bl, hd, Bm, Bn, Bo, Bp, Bq int32
	var dn, Br, Bs, Bt, Bu, Bv, Bw, Bx, By, Bz, BA, BB, BC, BD, he, BE int32
	var BF, BG, hf, BH, BI, BJ, BK, BL, BM, BN, BO, BP, hg, BQ, BR, BS int32
	var BT, BU, BV, BW, hh, BX, BY, BZ, B0, B1, B2, B3, B4, hi, B5, B6 int32
	var B7, B8, B9, Ca, hj, Cb, Cc, Cd, Ce, Cf, hk, hl, Cg, Ch, Ci, Cj int32
	var Ck, Cl, hm, Cm, Cn, Co, Cp, Cq, hn, Cr, Cs, Ct, ho, Cu, Cv, Cw int32
	var hp, Cx, Cy, Cz, CA, hq, CB, CC, CD, CE, hr, CF, CG, CH, hs, CI int32
	var CJ, CK, ht, CL, CM, CN, hu, CO, CP, CQ, CR, CS, CT, CU, CV, bz int32
	var do, CW, CX, CY, CZ, bk, hv, at, C0, C1, C2, e, hw, dp, C3, C4 int32
	var C5, hx, hy, hz, dq, C6, dr, ds, C7, C8, ba, C9, Da, Db, bb, Dc int32
	var Dd, De, hA, hB, hC, dt, bA, Df, Dg, Dh, u, bB, hD, Di, hE, Dj int32
	var du, hF, hG, Dk, Dl, hH, hI, Dm, hJ, Dn, dv, hK, hL, Do, hM, hN int32
	var Dp, hO, Dq, dw, hP, hQ, Dr, hR, hS, Ds, hT, Dt, dx, hU, hV, Du int32
	var hW, hX, Dv, hY, Dw, dy, hZ, h0, Dx, h1, Dy, Dz, bC, DA, h2, DB int32
	var dz, h3, h4, bD, DC, h5, DD, dA, h6, h7, bE, DE, h8, DF, dB, h9 int32
	var ia, bF, DG, ib, DH, dC, ic, id, bG, DI, ie, DJ, dD, ig, ih, DK int32
	var DL, DM, DN, DO, bc, DP, DQ, f, ii, dE, DR, DS, DT, ij, ik, il int32
	var im, dF, DU, dG, dH, DV, DW, bl, DX, DY, DZ, bd, D0, D1, D2, in int32
	var io, ip, dI, bH, D3, D4, D5, v, bI, iq, D6, ir, D7, dJ, is, it int32
	var D8, D9, iu, iv, Ea, iw, Eb, dK, ix, iy, Ec, iz, iA, Ed, iB, Ee int32
	var dL, iC, iD, Ef, iE, iF, Eg, iG, Eh, dM, iH, iI, Ei, iJ, iK, Ej int32
	var iL, Ek, dN, iM, iN, El, iO, Em, En, bJ, Eo, iP, Ep, dO, iQ, iR int32
	var bK, Eq, iS, Er, dP, iT, iU, bL, Es, iV, Et, dQ, iW, iX, bM, Eu int32
	var iY, Ev, dR, iZ, i0, bN, Ew, i1, Ex, dS, i2, i3, Ey, Ez, i4, EA int32
	var EB, g, i5, dT, EC, ED, EE, i6, i7, i8, i9, dU, EF, dV, dW, EG int32
	var EH, bm, ja, dX, EI, EJ, EK, bO, q, jb, EL, EM, EN, EO, EP, jc int32
	var EQ, ER, ES, ET, EU, jd, je, jf, jg, dY, bP, EV, EW, EX, w, bQ int32
	var jh, EY, ji, EZ, dZ, jj, jk, E0, E1, jl, jm, E2, jn, E3, d0, jo int32
	var jp, E4, jq, jr, E5, js, E6, d1, jt, ju, E7, jv, jw, E8, jx, E9 int32
	var d2, jy, jz, Fa, jA, jB, Fb, jC, Fc, d3, jD, jE, Fd, jF, Fe, Ff int32
	var Fg, jG, Fh, d4, jH, jI, Fi, jJ, Fj, d5, jK, jL, Fk, jM, Fl, d6 int32
	var jN, jO, Fm, jP, Fn, d7, jQ, jR, Fo, jS, Fp, d8, jT, jU, Fq, Fr int32
	var d9, Fs, Ft, Fu, bR, jV, Fv, Fw, h, jW, ea, Fx, Fy, Fz, jX, jY int32
	var jZ, j0, eb, FA, ec, ed, FB, FC, bn, j1, ee, FD, FE, FF, bS, FG int32
	var ef, FH, FI, FJ, bT, be, FK, FL, FM, FN, j2, j3, j4, eg, bU, FO int32
	var FP, FQ, a0, bV, j5, FR, j6, FS, eh, j7, j8, FT, FU, j9, ka, FV int32
	var kb, FW, ei, kc, kd, FX, ke, kf, FY, kg, FZ, ej, kh, ki, F0, kj int32
	var F1, F2, F3, F4, bo, bf, F5, au, kk, kl, F6, bW, bX, F7, km, kn int32
	var ko, ek, bY, F8, F9, Ga, a1, bZ, kp, Gb, kq, Gc, el, kr, ks, Gd int32
	var Ge, kt, ku, Gf, kv, Gg, em, kw, kx, Gh, ky, kz, Gi, kA, Gj, en int32
	var kB, kC, Gk, kD, Gl, Gm, Gn, bp, bg, Go, av, kE, kF, Gp, bq, kG int32
	var Gq, Gr, i, kH, eo, Gs, Gt, Gu, kI, kJ, kK, kL, ep, Gv, eq, er int32
	var Gw, Gx, br, kM, es, Gy, Gz, GA, b0, GB, et, GC, GD, GE, b1, bh int32
	var GF, GG, GH, kN, kO, kP, eu, b2, GI, GJ, GK, x, b3, kQ, GL, kR int32
	var GM, ev, kS, kT, GN, GO, kU, kV, GP, kW, GQ, ew, kX, kY, GR, kZ int32
	var k0, GS, k1, GT, ex, k2, k3, GU, k4, k5, GV, k6, GW, ey, k7, k8 int32
	var GX, k9, la, GY, lb, GZ, ez, lc, ld, G1, le, G2, G3, b4, G4, lf int32
	var G5, eA, lg, lh, b5, G6, li, G7, eB, lj, lk, b6, G8, ll, G9, eC int32
	var lm, ln, b7, Ha, lo, Hb, eD, lp, lq, b8, Hc, lr, Hd, eE, ls, lt int32
	var He, Hf, lu, Hg, Hh, j, lv, eF, Hi, Hj, Hk, lw, lx, ly, eG, Hl int32
	var eH, eI, Hm, Hn, bs, lz, Ho, Hp, Hq, b9, Hr, Hs, Ht, Hu, ca, eJ int32
	var Hv, Hw, Hx, cb, Hy, Hz, lA, HA, HB, HC, cc, bi, HD, HE, HF, lB int32
	var lC, lD, eK, cd, HG, HH, HI, y, ce, HJ, lE, HK, eL, lF, lG, HL int32
	var HM, lH, HN, lI, HO, eM, lJ, lK, HP, lL, HQ, lM, HR, eN, lN, lO int32
	var HS, lP, HT, lQ, HU, eO, lR, lS, HV, lT, HW, lU, HX, eP, lV, lW int32
	var HY, lX, HZ, H0, H1, lY, H2, eQ, lZ, l5, H3, l6, H4, eR, l7, l8 int32
	var H5, l9, H6, eS, ma, mb, H7, mc, H8, eT, md, me, H9, mf, Ia, eU int32
	var mg, mh, Ib, Ic, Id, Ie, If, Ig, Ih, Ii, Ij, Ik, Il, Im, In, Io int32
	var Ip, Iq, eV, Ir, Is, k, mi, eW, It, Iu, Iv, mj, mk, ml, eX, Iw int32
	var eY, eZ, Ix, Iy, bt, Iz, IA, IB, cf, IC, ID, IE, IF, cg, bj, IG int32
	var IH, II, mm, mn, mo, e0, ch, IJ, IK, IL, z, ci, IM, mp, IN, e1 int32
	var mq, mr, IO, IP, ms, IQ, mt, IR, e2, mu, mv, IS, mw, IT, mx, IU int32
	var e3, my, mz, IV, mA, IW, mB, IX, e4, mC, mD, IY, mE, IZ, mF, I0 int32
	var e5, mG, mH, I1, mI, I2, I3, I4, mJ, I5, e6, mK, mL, I6, mM, I7 int32
	var e7, mN, mO, I8, mP, I9, e8, mQ, mR, Ja, mS, Jb, e9, mT, mU, Jc int32
	var mV, Jd, fa, mW, mX, Je, Jf, Jg, Jh, Ji, Jj, Jk, Jl, Jm, Jn, Jo int32
	var Jp, Jq, Jr, Js, mY, mZ, m0, fb, Jt, m1, m2, Ju, Jv, fc, fd, fe int32
	var m3, m4, m5, m6, ff, cj, Jw, m7, m8, m9, fg, Jx, na, nb, Jy, Jz int32
	var fh, fi, fj, nc, nd, ne, nf, fk, ck, JA, ng, nh, ni, fl, JB, nj int32
	var nk, JC, JD, fm, fn, fo, nl, nm, nn, no, fp, cl, JE, np, nq, nr int32
	var fq, JF, ns, nt, JG, JH, fr, fs, ft, nu, nv, nw, nx, fu, cm, ny int32
	var p, JI, fv, JJ, JK, JL, cn, JM, fw, JN, JO, JP, co, nz, JQ, JR int32
	var l, nA, fx, JS, JT, JU, nB, nC, nD, nE, fy, JV, fz, fA, JW, JX int32
	var bu, nF, nG, nH, fB, JY, fC, fD, JZ, J0, J1, J2, J3, J4, bv, nI int32
	var nJ, nK, fE, J5, fF, fG, J6, J7, J8, J9, Ka, Kb, bw, Kc, Kd, nL int32
	var nM, nN, fH, Ke, fI, fJ, Kf, Kg, Kh, Ki, Kj, Kk, bx, nO, nP, nQ int32
	var fK, Kl, fL, fM, Km, Kn, Ko, Kp, Kq, Kr, by, Ks, Kt, Ku, Kv, Kw int32
	var Kx, Ky, Kz, KA, KB, nR, nS, nT, fN, cp, KC, KD, KE, A, cq, nU int32
	var KF, nV, KG, fO, nW, nX, KH, KI, nY, nZ, KJ, n0, KK, fP, n1, n2 int32
	var KL, n3, n4, KM, n5, KN, fQ, n6, n7, KO, n8, n9, KP, oa, KQ, fR int32
	var ob, oc, KR, od, oe, KS, of, KT, fS, og, oh, KU, oi, KV, KW, cr int32
	var KX, oj, KY, fT, ok, ol, cs, KZ, om, K0, fU, on, oo, ct, K1, op int32
	var K2, fV, oq, or, cu, K3, os, K4, fW, ot, ou, cv, K5, ov, K6, fX int32
	var ow, ox, K7, K8 int32
	var c, oy, oz, K9, La, oA, oB, Lb, Lc, oC, oD, Ld, Le, oE, oF, Lf int64
	var Lg, oG, oH, Lh, Li, oI, oJ, Lj, Lk, oK, oL, Ll, Lm, oM, oN, Ln int64
	var Lo, oO, oP, Lp, Lq, oQ, oR, Lr, Ls, oS, oT, Lt, Lu, oU, oV, Lv int64
	var Lw, oW, oX, Lx, Ly, oY, oZ, Lz, LA, LB, LC, o0, o1, LD, LE, o2 int64
	var o3, LF, LG, o4, o5, LH, LI, o6, o7, LJ, LK, o8, o9, LL, LM, pa int64
	var pb, LN, LO, pc, pd, LP, LQ, pe, pf, LR, LS, pg, ph, LT, LU, pi int64
	var pj, LV, LW, pk, pl, LX, LY, pm, pn, LZ, L0, po, pp, L2, L3, L5 int64
	var L9, pq, pr, Ma, Mb, ps, pt, Mc, Md, pu, pv, Me, Mf, pw, px, Mg int64
	var Mh, py, pz, Mi, Mj, pA, pB, Mk, Ml, pC, pD, Mm, Mn, pE, pF, Mo int64
	var Mp, pG, pH, Mq, Mr, pI, pJ, Ms, Mt, pK, pL, Mu, Mv, pM, pN, Mw int64
	var Mx, pO, pP, My, Mz, pQ, pR, MA, MB, pS, pT, MC, MD, pU, pV, ME int64
	var MF, pW, pX, MG, MH, MI, MJ, pY, pZ, MK, ML, p0, p1, MM, MN, p2 int64
	var p3, MO, MP, p4, p5, MQ, MR, p6, p7, MS, MT, p8, p9, MU, MV, qa int64
	var qb, MW, MX, qc, qd, MY, MZ, qe, qf, M0, M1, qg, qh, M2, M3, qi int64
	var qj, M4, M5, qk, ql, M6, M7, qm, qn, M8, M9, qo, qp, Na, Nb, qq int64
	var qr, Nc, Nd, Ne, Nf, qs, qt, Ng, Nh, Ni, Nj, Nk, Nl, Nm, Nn, qu int64
	var qv, No, Np, Nq, Nr, Ns, Nt, qw, qx, Nu, Nv, Nw, Nx, qy, fY, Ny int64
	var Nz, qz, a2, qA, qB, NA, NB, NC, ND, NE, qC, NF, NG, NH, NI, qD int64
	var qE, NJ, NK, NL, NM, qF, qG, NN, NO, NP, NQ, cw, NR, NS, NT, NU int64
	var NV, NW, NX, NY, NZ, N0, N1, N2, qH, qI, qJ, qK, qL, cx, qM, N3 int64
	var N4, qN, qO, qP, qQ, qR, cy, qS, N5, N6, qT, qU, qV, qW, qX, cz int64
	var qY, N7, N8, qZ, q0, q1, q2, q3, cA, q4, N9, Oa, q5, q6, q7, q8 int64
	var q9, cB, ra, rb, Ob, Oc, Od, Oe, Of, Og, Oh, rc, Oi, Oj, rd, re int64
	var rf, rg, rh, fZ, Ok, Ol, ri, rj, rk, rl, rm, f0, Om, On, rn, ro int64
	var rp, rq, rr, f1, Oo, Op, rs, rt, ru, rv, rw, f2, Oq, Or, rx, ry int64
	var rz, rA, rB, f3, Os, Ot, Ou, Ov, Ow, Ox, rC, rD, Oy, Oz, OA, OB int64
	var OC, OD, OE, OF, OG, OH, OI, OJ, rE, rF, OK, OL, rG, OM, ON, rH int64
	var a3, rI, rJ, OO, OP, OQ, OR, OS, rK, OT, OU, OV, OW, rL, rM, OX int64
	var OY, OZ, O0, rN, rO, O1, O2, O3, O4, cC, O5, rP, rQ, O6, O7, O8 int64
	var O9, Pa, Pb, Pc, Pd, Pe, rR, rS, rT, rU, rV, cD, rW, Pf, Pg, rX int64
	var rY, rZ, r0, r1, cE, r2, Ph, Pi, r3, r4, r5, r6, r7, cF, r8, Pj int64
	var Pk, r9, sa, sb, sc, sd, cG, se, Pl, Pm, sf, sg, sh, si, sj, cH int64
	var sk, sl, Pn, Po, Pp, Pq, Pr, Ps, Pt, sm, Pu, Pv, sn, so, sp, sq int64
	var sr, f4, Pw, Px, ss, st, su, sv, sw, f5, Py, Pz, sx, sy, sz, sA int64
	var sB, f6, PA, PB, sC, sD, sE, sF, sG, f7, PC, PD, sH, sI, sJ, sK int64
	var sL, f8, PE, PF, PG, PH, PI, PJ, sM, sN, PK, PL, sO, PM, PN, sP int64
	var a4, sQ, sR, PO, PP, PQ, PR, PS, sS, PT, PU, PV, PW, PX, sT, sU int64
	var PY, PZ, f9, cI, P0, sV, sW, P1, P2, P3, P4, P5, P6, P7, sX, P8 int64
	var P9, sY, Qa, Qb, Qc, Qd, Qe, Qf, Qg, sZ, Qh, Qi, s0, s1, s2, s3 int64
	var s4, cJ, s5, Qj, Qk, s6, s7, s8, s9, ta, cK, tb, Ql, Qm, tc, td int64
	var te, tf, tg, cL, th, Qn, Qo, ti, tj, tk, tl, tm, cM, tn, Qp, Qq int64
	var to, tp, tq, tr, ts, cN, tt, tu, Qr, Qs, Qt, Qu, Qv, Qw, Qx, tv int64
	var tw, tx, ty, ga, tz, tA, tB, tC, tD, gb, tE, tF, tG, gc, tH, tI int64
	var tJ, tK, tL, gd, tM, tN, tO, ge, Qy, Qz, QA, QB, QC, QD, tP, tQ int64
	var QE, QF, gf, QG, QH, QI, gg, QJ, QK, tR, a5, tS, tT, QL, QM, QN int64
	var QO, QP, tU, QQ, QR, QS, QT, tV, QU, gh, QV, QW, QX, gi, tW, QY int64
	var QZ, gj, cO, Q0, Q1, tX, Q2, Q3, Q4, Q5, Q6, Q7, Q8, Q9, Ra, Rb int64
	var tY, Rc, Rd, tZ, t0, t1, t2, t3, cP, t4, Re, Rf, t5, t6, t7, t8 int64
	var t9, cQ, ua, Rg, Rh, ub, uc, ud, ue, uf, cR, ug, uh, Ri, Rj, Rk int64
	var Rl, Rm, Rn, Ro, Rp, Rq, Rr, Rs, Rt, Ru, Rv, Rw, Rx, Ry, ui, uj int64
	var Rz, RA, uk, ul, RB, RC, um, RD, RE, RF, RG, RH, cS, RI, RJ, RK int64
	var RL, RM, un, RN, RO, uo, up, uq, ur, us, cT, ut, RP, RQ, uu, uv int64
	var uw, ux, uy, cU, uz, RR, RS, uA, uB, uC, uD, uE, cV, uF, uG, RT int64
	var RU, RV, RW, RX, RY, RZ, R0, R1, R2, R3, R4, R5, R6, R7, R8, R9 int64
	var uH, uI, Sa, Sb, uJ, Sc, Sd, Se, Sf, Sg, Sh, Si, uK, a6, uL, uM int64
	var Sj, Sk, Sl, Sm, Sn, uN, So, Sp, Sq, Sr, uO, Ss, gk, St, Su, Sv int64
	var gl, gm, Sw, Sx, Sy, gn, cW, Sz, SA, SB, SC, SD, SE, SF, SG, SH int64
	var SI, SJ, SK, uP, uQ, uR, uS, uT, cX, uU, SL, SM, uV, uW, uX, uY int64
	var uZ, cY, u0, SN, SO, u1, u2, u3, u4, u5, cZ, u6, SP, SQ, u7, u8 int64
	var u9, va, vb, c0, vc, SR, SS, vd, ve, vf, vg, vh, c1, vi, vj, ST int64
	var SU, SV, SW, SX, SY, SZ, vk, S0, S1, S2, S3, vl, vm, vn, vo, vp int64
	var gp, S4, S5, vq, vr, vs, vt, vu, gq, S6, S7, vv, vw, vx, vy, vz int64
	var gr, S8, S9, vA, vB, vC, vD, vE, gs, Ta, Tb, vF, vG, vH, vI, vJ int64
	var gt, Tc, Td, Te, Tf, Tg, Th, Ti, Tj, vK, vL, Tk, Tl, vM, Tm, Tn int64
	var vN, a7, vO, vP, To, Tp, Tq, Tr, Ts, vQ, Tt, Tu, Tv, Tw, Tx, vR int64
	var gu, Ty, Tz, TA, gv, TB, TC, vS, TD, TE, gw, gx, TF, TG, TH, gy int64
	var vT, TI, TJ, TK, TL, TM, gz, TN, TO, TP, gA, c2, TQ, TR, TS, TT int64
	var TU, TV, TW, TX, TY, TZ, T0, T1, vU, vV, vW, vX, vY, c3, vZ, T2 int64
	var T3, v0, v1, v2, v3, v4, c4, v5, T4, T5, v6, v7, v8, v9, wa, c5 int64
	var wb, T6, T7, wc, wd, we, wf, wg, c6, wh, T8, T9, wi, wj, wk, wl int64
	var wm, c7, wn, wo, Ua, Ub, Uc, Ud, Ue, wp, Uf, Ug, wq, wr, ws, wt int64
	var wu, gB, Uh, Ui, wv, ww, wx, wy, wz, gC, Uj, Uk, wA, wB, wC, wD int64
	var wE, gD, Ul, Um, wF, wG, wH, wI, wJ, gE, Un, Uo, wK, wL, wM, wN int64
	var wO, gF, Up, Uq, Ur, Us, Ut, Uu, wP, wQ, Uv, Uw, wR, wS, Ux, Uy int64
	var Uz, UA, wT, wU, UB, UC, wV, wW, UD, UE, UF, UG, wX, wY, UH, UI int64
	var UJ, UK, wZ, w0, UL, UM, w1, w2, UN, UO, UP, UQ, w3, w4, UR, US int64
	var UT, UU, w5, a8, w6, w7, UV, UW, UX, UY, UZ, w8, U0, U1, U2, U3 int64
	var w9, U4, gG, U5, U6, U7, gH, U8, U9, gI, Va, Vb, Vc, gJ, c8, Vd int64
	var Ve, Vf, Vg, Vh, Vi, Vj, Vk, Vl, Vm, Vn, Vo, xa, xb, xc, xd, xe int64
	var c9, xf, Vp, Vq, xg, xh, xi, xj, xk, da, xl, Vr, Vs, xm, xn, xo int64
	var xp, xq, db, xr, Vt, Vu, xs, xt, xu, xv, xw, dc, xx, Vv, Vw, xy int64
	var xz, xA, xB, xC, dd, xD, xE, Vx, Vy, Vz, VA, VB, xF, VC, VD, xG int64
	var xH, xI, xJ, xK, gK, VE, VF, xL, xM, xN, xO, xP, gL, VG, VH, xQ int64
	var xR, xS, xT, xU, gM, VI, VJ, xV, xW, xX, xY, xZ, gN, VK, VL, x0 int64
	var x1, x2, x3, x4, gO, VM, VN, VO, VP, VQ, VR, x5, x6, VS, VT, x7 int64
	var x8, VU, VV, x9, ya, VW, VX, yb, yc, VY, VZ, V0, V1, yd, ye, V2 int64
	var V3, V4, V5, yf, yg, V6, V7, V8, V9, Wa, Wb, yh, Wc, Wd, We, Wf int64
	var Wg, yi, yj, Wh, Wi, Wj, Wk, yk, yl, ym, Wl, Wm, Wn, Wo, yn, yo int64
	var yp, Wp, Wq, Wr, Ws, yq, yr, ys, Wt, Wu, Wv, Ww, yt, yu, Wx, Wy int64
	var Wz, yv, WA, WB, gP, WC, WD, WE, WF, WG, WH, yw, WI, WJ, gQ, WK int64
	var WL, yx, a9, yy, yz, WM, WN, WO, WP, WQ, yA, WR, WS, WT, WU, WV int64
	var WW, yB, WX, WY, yC, WZ, W0, de, yD, yE, W1, W2, W3, W4, yF, W5 int64
	var W6, yG, df, W7, W8, yH, W9, Xa, Xb, Xc, Xd, Xe, Xf, Xg, Xh, Xi int64
	var yI, Xj, Xk, Xl, Xm, Xn, Xo, Xp, Xq, Xr, Xs, yJ, yK, yL, yM, yN int64
	var dg, yO, Xt, Xu, yP, yQ, yR, yS, yT, dh, yU, Xv, Xw, yV, yW, yX int64
	var yY, yZ, di, y0, Xx, Xy, y1, y2, y3, y4, y5, dj, y6, Xz, XA, y7 int64
	var y8, y9, za, zb, dk, zc, zd, XB, XC, XD, XE, XF, ze, XG, XH, zf int64
	var zg, zh, zi, zj, gR, XI, XJ, zk, zl, zm, zn, zo, gS, XK, XL, zp int64
	var zq, zr, zs, zt, gT, XM, XN, zu, zv, zw, zx, zy, gU, XO, XP, zz int64
	var zA, zB, zC, zD, gV, XQ, XR, XS, XT, XU, XV, zE int64
	var XW, XX, XY, zF, XZ, X0, X1, X2, zG, X3, X4, X5, B, C, D, E float64
	var F, aw, X6, zH, ax, X7, zI, ay, X8, zJ, az, X9, zK, aA, Ya, zL float64
	var Yb, Yc, Yd, zM, gW, Ye, Yf, zN, Yg, Yh, Yi, G, H, I, J, K float64
	var aB, Yj, zO, aC, Yk, zP, aD, Yl, zQ, aE, Ym, zR, aF, Yn, zS, Yo float64
	var Yp, Yq, Yr, zT, zU, zV, zW, zX, gX, Ys, gY, r, Yt, s, Yu, t float64
	var L, N, O, P, Q, R, S, zY, zZ, z0, z1, gZ, Yv, Yw, Yx, z2 float64
	var z3, z4, z5, g0, z6, z7, z8, z9, Aa, g1, Yy, Ab, Yz, YA, YB, T float64
	var U, V, YC, YD, YE, YF, YG, YH, YI, W, X, Y, YJ, YK, YL, YM float64
	var Ac, YN, YO, YP, Ad, Ae, Af, Ag, g2, Ah, Ai, Aj, Ak, Al, g3, YQ float64
	var YR, YS, YT, Z, aa, ab, ac, ad, aG, YU, Am, aH, YV, An, aI, YW float64
	var Ao, aJ, YX, Ap, aK, YY, Aq, YZ, Y0, Y1, Y2, Ar, As, At, Au, Av float64
	var g4, Aw, Ax, Ay, Az, g5, AA, AB, AC, AD, g6, Y3, AE, AF, AG, AH float64
	var g7, Y4, AI, Y5, Y6, Y7, ae, af, ag, ah, ai, aL, Y8, AJ, aM, Y9 float64
	var AK, aN, Za, AL, aO, Zb, AM, aP, Zc, AN, Zd, Ze, Zf, AO, dl, AP float64
	var AQ, AR, AS, AT, AU, g8, AV, AW, AX, AY, g9, Zg, Zh, Zi, Zj, aj float64
	var ak, al, am, an, aQ, Zk, AZ, aR, Zl, A0, aS, Zm, A1, aT, Zn, A2 float64
	var aU, Zo, A3, Zp, Zq, Zr, Zs, Zt, Zu, ha, Zv, A4, A5, A6, A7, hb float64
	var A8, A9, Ba, Bb, hc, Zw, Zx, Zy, Zz, ZA, ZB, ZC, ZD, ZE, ZF, ZG float64
	var ZH, ZI, ao, ap, aq, ar, as, aV, ZJ, Bc, aW, ZK, Bd, aX, ZL, Be float64
	var aY, ZM, Bf, aZ, ZN, Bg float64
	_, _, _ = C0, EL, Ks
	Bh = m.G0
	b = Bh - 13536
	m.G0 = b
	if 33030144 <= uint32(b+9408) {
		goto a6
	}
	Bi = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(Bi-(b+9408)) < 131073 {
		goto a6
	}
	Fn474(m, b+9408)
	a = m.M
	Bj = m.ExcPending
	if Bj != 0 {
		goto a
	}
a6:
	c = 0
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
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n|128 != 195 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[40]))
	XW = *(*float64)(unsafe.Add(a, uint32(l3)))
	d = o + base.I32_trunc_sat_f64_u(XW)
	dm = *(*int32)(unsafe.Add(a, uint32(d)))
	switch dm + -3 {
	case 0:
		goto fg
	case 1:
		goto fh
	case 2:
		goto fi
	case 3:
		goto fj
	case 4:
		goto fk
	case 5:
		goto fl
	case 6:
		goto fm
	case 7:
		goto fn
	case 8:
		goto fo
	case 9:
		goto fp
	case 10:
		goto a7
	case 11:
		goto fq
	case 12:
		goto fr
	default:
	case 18:
		goto D
	case 20:
		goto a8
	case 21:
		goto fs
	case 22:
		goto ft
	case 27:
		goto fu
	}
b:
	Jm = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Jm != 72 {
		goto fv
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = 1
	Jn = *(*int32)(unsafe.Add(a, _consts[40]))
	Zp = *(*float64)(unsafe.Add(a, uint32(l3)))
	Jo = *(*int32)(unsafe.Add(a, uint32(Jn+base.I32_trunc_sat_f64_u(Zp))))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = base.F64_convert_i32_u(Jo)
fw:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = 4611686018427387904
	yh = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = yh
	Wc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	if Wc != yh {
		goto fx
	}
	Zq = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	if base.F64_gt(Zq, float64(2)) != 0 {
		goto a9
	}
E:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = 37
	ha = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = ha
	ny = *(*int32)(unsafe.Add(a, _consts[40]))
	p = ny + l1
	yu = int64(*(*uint8)(unsafe.Add(a, uint32(p)+752)))
	Zv = *(*float64)(unsafe.Add(a, uint32(p)+744))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = Zv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = yu
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = yu
	Wx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = Wx
	Wy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = Wy
	Wz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = Wz
	Fn1298(m, b+9344, b+632, b+616)
	a = m.M
	JI = m.ExcPending
	if JI != 0 {
		goto a
	}
	yv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	if 1 < uint64(yv+-1) {
		goto fy
	}
	A4 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	A5 = float64(0)
	if base.F64_gt(A4, A5)|base.F64_lt(A4, A5) != 1 {
		goto F
	}
ba:
	WE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = WE
	WF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(l3))) = WF
	WG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = WG
	WH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = WH
	Fn151(m, b+6928, l1, b+584)
	a = m.M
	JM = m.ExcPending
	if JM != 0 {
		goto a
	}
	yw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	if 1 < uint64(yw+-1) {
		goto fz
	}
	A8 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	A9 = float64(0)
	if base.F64_gt(A8, A9)|base.F64_lt(A8, A9) == 1 {
		goto bb
	}
c:
	zE = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = zE
	*(*int64)(unsafe.Add(a, uint32(l0))) = zE
	m.G0 = b + 13536
	return
a:
	return
bc:
	Fn2001(m, 42, 73624)
	a = m.M
	K8 = m.ExcPending
	if K8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
fA:
	x5 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = x5
	x6 = 4680674325756379136
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = x6
	VS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = VS
	VT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = VT
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = x6
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = x5
	Jg = Fn2093(m, b+1672, b+1656)
	a = m.M
	if Jg != 0 {
		goto fB
	}
	x7 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = x7
	x8 = 4680675425268006912
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = x8
	VU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = VU
	VV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = VV
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = x8
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = x7
	Jh = Fn2093(m, b+1592, b+1576)
	a = m.M
	if Jh != 0 {
		goto fC
	}
	x9 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = x9
	ya = 4680676524779634688
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = ya
	VW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = VW
	VX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = VX
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = ya
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = x9
	Ji = Fn2093(m, b+1512, b+1496)
	a = m.M
	if Ji == 0 {
		goto b
	}
	yb = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = yb
	yc = 4680766134977298432
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = yc
	VY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = VY
	VZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = VZ
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = yc
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = yb
	V0 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = V0
	V1 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = V1
	Fn229(m, b+11488, l1, b+1480, b+1464, b+1448)
	a = m.M
	Jj = m.ExcPending
	if Jj != 0 {
		goto a
	}
	goto c
bd:
	eV = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if eV != 33 {
		goto fD
	}
	UT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = UT
	UU = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = UU
	Ir = 0
	Is = m.G0
	k = Is - 48
	m.G0 = k
	mi = *(*int32)(unsafe.Add(a, _consts[40]))
	Zd = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	eW = mi + base.I32_trunc_sat_f64_u(Zd)
	It = *(*int32)(unsafe.Add(a, uint32(eW)))
	if It == Ir {
		goto fE
	}
	Iu = *(*int32)(unsafe.Add(a, uint32(eW)+8))
	if Iu != 0 {
		goto fF
	}
fE:
	w5 = 0
	*(*int64)(unsafe.Add(a, uint32(k)+40)) = w5
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = w5
h:
	w7 = *(*int64)(unsafe.Add(a, uint32(k)+40))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = w7
	UV = *(*int64)(unsafe.Add(a, uint32(k)+32))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = UV
	mj = base.I32_wrap_i64(w7)
	if mj == 33 {
		goto fG
	}
	if mj != 6 {
		goto fH
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = 4665131079630323712
be:
	m.G0 = k + 48
	UY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = UY
	UZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = UZ
	mk = 7648
	ml = 8
	w8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	if w8&-129 == 67 {
		goto fI
	}
	bt = 0
i:
	dl = base.F64_convert_i32_s(bt)
fJ:
	w9 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = w9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = w9
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = dl
	U4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = U4
	AP = float64(0)
	if base.F64_gt(dl, AP)|base.F64_lt(dl, AP) != 0 {
		goto fK
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = 2
	if eV == 5 {
		goto fL
	}
	AQ = float64(0)
fM:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = AQ
fK:
	gG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = gG
	U5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = U5
	if 1 < uint64(gG+-1) {
		goto fN
	}
	AR = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	AS = float64(0)
	if base.F64_gt(AR, AS)|base.F64_lt(AR, AS) != 1 {
		goto G
	}
bf:
	gI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = gI
	Va = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = Va
	if 1 < uint64(gI+-1) {
		goto fO
	}
	AV = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	AW = float64(0)
	if base.F64_gt(AV, AW)|base.F64_lt(AV, AW) != 1 {
		goto H
	}
	goto c
fP:
	w3 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = w3
	w4 = 4680707311105212416
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = w4
	UR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = UR
	US = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = US
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = w4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = w3
	Iq = Fn2093(m, b+5672, b+5656)
	a = m.M
	if Iq == 0 {
		goto b
	}
	goto bd
fQ:
	w1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = w1
	w2 = 4680747443279626240
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = w2
	UN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = UN
	UO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = UO
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = w2
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = w1
	UP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = UP
	UQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = UQ
	Fn229(m, b+11488, l1, b+920, b+904, b+888)
	a = m.M
	Ip = m.ExcPending
	if Ip != 0 {
		goto a
	}
	goto c
bg:
	Fn2001(m, 42, 73624)
	a = m.M
	Io = m.ExcPending
	if Io != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	Fn2001(m, 42, 73624)
	a = m.M
	In = m.ExcPending
	if In != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	Fn2001(m, 42, 73624)
	a = m.M
	Im = m.ExcPending
	if Im != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	Fn2001(m, 42, 73624)
	a = m.M
	Il = m.ExcPending
	if Il != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	Fn2001(m, 42, 73624)
	a = m.M
	Ik = m.ExcPending
	if Ik != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bl:
	Fn2001(m, 42, 73624)
	a = m.M
	Ij = m.ExcPending
	if Ij != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	Fn2001(m, 42, 73624)
	a = m.M
	Ii = m.ExcPending
	if Ii != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
fR:
	wZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = wZ
	w0 = 4680666629174984704
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = w0
	UL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = UL
	UM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = UM
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = w0
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = wZ
	Ih = Fn2093(m, b+952, b+936)
	a = m.M
	if Ih != 0 {
		goto fQ
	}
	goto b
fS:
	wX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = wX
	wY = 4680767234488926208
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = wY
	UH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = UH
	UI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = UI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = wY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = wX
	UJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = UJ
	UK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = UK
	Fn229(m, b+11488, l1, b+5576, b+5560, b+5544)
	a = m.M
	Ig = m.ExcPending
	if Ig != 0 {
		goto a
	}
	goto c
fT:
	wT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = wT
	wU = 4680715007686606848
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = wU
	UB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = UB
	UC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = UC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = wU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = wT
	Ie = Fn2093(m, b+6200, b+6184)
	a = m.M
	if Ie == 0 {
		goto b
	}
	wV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = wV
	wW = 4680765035465670656
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = wW
	UD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = UD
	UE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = UE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = wW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = wV
	UF = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = UF
	UG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = UG
	Fn229(m, b+11488, l1, b+6168, b+6152, b+6136)
	a = m.M
	If = m.ExcPending
	if If != 0 {
		goto a
	}
	goto c
fU:
	wR = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = wR
	wS = 4680759537907531776
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = wS
	Ux = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = Ux
	Uy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = Uy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = wS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = wR
	Uz = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = Uz
	UA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = UA
	Fn229(m, b+11488, l1, b+6360, b+6344, b+6328)
	a = m.M
	Id = m.ExcPending
	if Id != 0 {
		goto a
	}
	goto c
fV:
	wP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = wP
	wQ = 4680698515012190208
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = wQ
	Uv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = Uv
	Uw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = Uw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = wQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = wP
	Ic = Fn2093(m, b+5448, b+5432)
	a = m.M
	if Ic == 0 {
		goto b
	}
	goto bd
j:
	vM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	lu = base.I32_wrap_i64(vM)
	if lu != 33 {
		goto fW
	}
	Tm = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = Tm
	Tn = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = Tn
	Hg = 0
	Hh = m.G0
	j = Hh - 48
	m.G0 = j
	lv = *(*int32)(unsafe.Add(a, _consts[40]))
	YZ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
	eF = lv + base.I32_trunc_sat_f64_u(YZ)
	Hi = *(*int32)(unsafe.Add(a, uint32(eF)))
	if Hi == Hg {
		goto fX
	}
	Hj = *(*int32)(unsafe.Add(a, uint32(eF)+8))
	if Hj != 0 {
		goto fY
	}
fX:
	vN = 0
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = vN
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = vN
k:
	vP = *(*int64)(unsafe.Add(a, uint32(j)+40))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = vP
	To = *(*int64)(unsafe.Add(a, uint32(j)+32))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = To
	lw = base.I32_wrap_i64(vP)
	if lw == 33 {
		goto fZ
	}
	if lw != 6 {
		goto f0
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = 4665131079630323712
bn:
	m.G0 = j + 48
	Tr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = Tr
	Ts = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = Ts
	lx = 7648
	ly = 8
	vQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	if vQ&-129 == 67 {
		goto f1
	}
	bs = 0
l:
	lz = base.B2i32(bs == 0)
f2:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = base.F64_convert_i32_u(lz)
	Tx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Tx
	vR = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = vR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = vR
	Y2 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	if base.F64_eq(Y2, float64(0)) != 0 {
		goto f3
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = 2
	if vM&4294967295 != 5 {
		goto f4
	}
	Ar = float64(0)
f5:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Ar
f3:
	gu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = gu
	Ty = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = Ty
	if 1 < uint64(gu+-1) {
		goto f6
	}
	As = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	At = float64(0)
	if base.F64_gt(As, At)|base.F64_lt(As, At) == 1 {
		goto bo
	}
I:
	gx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = gx
	TF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = TF
	if 1 < uint64(gx+-1) {
		goto f7
	}
	AA = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	AB = float64(0)
	if base.F64_gt(AA, AB)|base.F64_lt(AA, AB) == 1 {
		goto bp
	}
J:
	gz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = gz
	TN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = TN
	if 1 < uint64(gz+-1) {
		goto f8
	}
	AE = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	AF = float64(0)
	if base.F64_gt(AE, AF)|base.F64_lt(AE, AF) == 1 {
		goto bq
	}
	goto c
f9:
	vK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = vK
	vL = 4680694116965679104
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = vL
	Tk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = Tk
	Tl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = Tl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = vL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = vK
	Hf = Fn2093(m, b+4872, b+4856)
	a = m.M
	if Hf == 0 {
		goto b
	}
	goto j
br:
	uk = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = uk
	ul = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = ul
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = ul
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = uk
	RB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = RB
	RC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = RC
	bo = b + 3432
	bf = b + 3416
	F5 = m.G0
	au = F5 - 32
	m.G0 = au
	um = *(*int64)(unsafe.Add(a, uint32(bo)+8))
	if um != 1 {
		goto ga
	}
	RD = *(*int64)(unsafe.Add(a, uint32(bf)+8))
	YC = *(*float64)(unsafe.Add(a, uint32(bo)))
	YD = *(*float64)(unsafe.Add(a, uint32(bf)))
	bW = base.B2i32(RD == 1) & base.F64_eq(YC, YD)
K:
	m.G0 = au + 32
	if bW == 0 {
		goto gb
	}
	cS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = cS
	RI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = RI
	if cS == 0 {
		goto bi
	}
	if cS != 7 {
		goto gc
	}
	YG = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	if base.I32_trunc_sat_f64_u(YG) == 0 {
		goto bi
	}
gc:
	bX = o + l1
	RJ = int64(*(*uint8)(unsafe.Add(a, uint32(bX)+640)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = RJ
	YH = *(*float64)(unsafe.Add(a, uint32(bX)+632))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = YH
	RK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = RK
	RL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = RL
	Fn224(m, b+9328, l1, b+3400)
	a = m.M
	F7 = m.ExcPending
	if F7 != 0 {
		goto a
	}
	RM = int64(*(*uint8)(unsafe.Add(a, uint32(bX)+656)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = RM
	YI = *(*float64)(unsafe.Add(a, uint32(bX)+648))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = YI
	if base.I32_wrap_i64(cS) != 72 {
		goto gd
	}
	km = int32(*(*uint8)(unsafe.Add(a, _consts[119])))
	kn = 72
	ko = int32(*(*uint16)(unsafe.Add(a, uint32(km<<1)+uint32(_consts[120]))))
	ek = km * 12
	bY = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[121])))
	F8 = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[122])))
	if uint32(F8) <= uint32(bY) {
		goto ge
	}
	*(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[121]))) = bY + ko
	F9 = *(*int32)(unsafe.Add(a, _consts[123]))
	*(*uint8)(unsafe.Add(a, uint32(F9+int32(uint32(bY)>>4)))) = uint8(kn)
	a1 = bY
gf:
	bZ = o + a1
	un = 3
	*(*int64)(unsafe.Add(a, uint32(bZ)+8)) = un
	*(*int32)(unsafe.Add(a, uint32(bZ)+4)) = a1 + 16
	*(*int32)(unsafe.Add(a, uint32(bZ))) = 0
	RN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = RN
	RO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = RO
	kp = b + 3288
	W = *(*float64)(unsafe.Add(a, uint32(kp)))
	uo = *(*int64)(unsafe.Add(a, uint32(kp)+8))
	up = uo + -1
	if uint64(un) < uint64(up) {
		goto L
	}
	switch base.I32_wrap_i64(up) {
	default:
	case 1, 2:
		goto L
	case 3:
		goto gg
	}
	uq = base.I64_reinterpret_f64(W)
	if 18444492273895866367 < uint64(uq) {
		goto gh
	}
	ur = uq
gi:
	cT = ur
bs:
	Gd = 0
	Ge = *(*int32)(unsafe.Add(a, _consts[40]))
	kt = Ge + a1
	*(*int32)(unsafe.Add(a, uint32(kt))) = 1
	if cT == 0 {
		goto gj
	}
	ut = cT
gk:
	*(*int64)(unsafe.Add(a, uint32(kt+Gd)+16)) = ut
	RP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = RP
	RQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = RQ
	ku = b + 3272
	X = *(*float64)(unsafe.Add(a, uint32(ku)))
	uu = *(*int64)(unsafe.Add(a, uint32(ku)+8))
	uv = uu + -1
	if 3 < uint64(uv) {
		goto M
	}
	switch base.I32_wrap_i64(uv) {
	default:
	case 1, 2:
		goto M
	case 3:
		goto gl
	}
	uw = base.I64_reinterpret_f64(X)
	if 18444492273895866367 < uint64(uw) {
		goto gm
	}
	ux = uw
gn:
	cU = ux
bt:
	Gh = *(*int32)(unsafe.Add(a, _consts[40]))
	ky = Gh + a1
	*(*int32)(unsafe.Add(a, uint32(ky))) = 2
	if cU == 0 {
		goto gp
	}
	uz = cU
gq:
	*(*int64)(unsafe.Add(a, uint32(ky+8)+16)) = uz
	RR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = RR
	RS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = RS
	kz = b + 3256
	Y = *(*float64)(unsafe.Add(a, uint32(kz)))
	uA = *(*int64)(unsafe.Add(a, uint32(kz)+8))
	uB = uA + -1
	if 3 < uint64(uB) {
		goto N
	}
	switch base.I32_wrap_i64(uB) {
	default:
	case 1, 2:
		goto N
	case 3:
		goto gr
	}
	uC = base.I64_reinterpret_f64(Y)
	if 18444492273895866367 < uint64(uC) {
		goto gs
	}
	uD = uC
gt:
	cV = uD
bu:
	Gk = *(*int32)(unsafe.Add(a, _consts[40]))
	kD = Gk + a1
	*(*int32)(unsafe.Add(a, uint32(kD))) = 3
	if cV == 0 {
		goto gu
	}
	uF = cV
gv:
	*(*int64)(unsafe.Add(a, uint32(kD+16)+16)) = uF
	*(*int32)(unsafe.Add(a, uint32(bZ))) = 3
	uG = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = uG
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = base.F64_convert_i32_u(a1)
	RT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	RU = *(*int64)(unsafe.Add(a, uint32(l2)))
	RV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = RV
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = uG
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = RU
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = RT
	Fn669(m, b+9280, b+3240, b+3224)
	a = m.M
	Gl = m.ExcPending
	if Gl != 0 {
		goto a
	}
	goto c
gw:
	ui = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = ui
	uj = 4680697415500562432
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = uj
	Rz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = Rz
	RA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = RA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = uj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = ui
	F4 = Fn2093(m, b+5032, b+5016)
	a = m.M
	if F4 == 0 {
		goto b
	}
	goto br
d:
	gf = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = gf
	QG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = QG
	if 1 < uint64(gf+-1) {
		goto gx
	}
	zY = *(*float64)(unsafe.Add(a, uint32(l4)))
	zZ = float64(0)
	if base.F64_gt(zY, zZ)|base.F64_lt(zY, zZ) == 1 {
		goto bv
	}
O:
	gh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = gh
	QV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = QV
	if 1 < uint64(gh+-1) {
		goto gy
	}
	z2 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	z3 = float64(0)
	if base.F64_gt(z2, z3)|base.F64_lt(z2, z3) == 1 {
		goto bw
	}
P:
	tW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	if 1 < uint64(tW+-1) {
		goto gz
	}
	z7 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	z8 = float64(0)
	if base.F64_gt(z7, z8)|base.F64_lt(z7, z8) == 1 {
		goto bx
	}
	goto c
gA:
	tP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = tP
	tQ = 4680679823314518016
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = tQ
	QE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = QE
	QF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = QF
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = tQ
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = tP
	Fr = Fn2093(m, b+2696, b+2680)
	a = m.M
	if Fr == 0 {
		goto b
	}
	goto d
e:
	sO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	i4 = base.I32_wrap_i64(sO)
	if i4 != 33 {
		goto gB
	}
	PM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = PM
	PN = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = PN
	EA = 0
	EB = m.G0
	g = EB - 48
	m.G0 = g
	i5 = *(*int32)(unsafe.Add(a, _consts[40]))
	Yo = *(*float64)(unsafe.Add(a, uint32(b+2488)))
	dT = i5 + base.I32_trunc_sat_f64_u(Yo)
	EC = *(*int32)(unsafe.Add(a, uint32(dT)))
	if EC == EA {
		goto gC
	}
	ED = *(*int32)(unsafe.Add(a, uint32(dT)+8))
	if ED != 0 {
		goto gD
	}
gC:
	sP = 0
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = sP
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = sP
m:
	sR = *(*int64)(unsafe.Add(a, uint32(g)+40))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = sR
	PO = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = PO
	i6 = base.I32_wrap_i64(sR)
	if i6 == 33 {
		goto gE
	}
	if i6 != 6 {
		goto gF
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = 4665131079630323712
by:
	m.G0 = g + 48
	PR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = PR
	PS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = PS
	i7 = b + 2472
	i8 = 7648
	i9 = 8
	sS = *(*int64)(unsafe.Add(a, uint32(i7)+8))
	if sS&-129 == 67 {
		goto gG
	}
	bm = 0
n:
	ja = base.B2i32(bm == 0)
gH:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = base.F64_convert_i32_u(ja)
	PX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = PX
	sT = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = sT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = sT
	Yr = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	if base.F64_eq(Yr, float64(0)) != 0 {
		goto gI
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = 2
	if sO&4294967295 != 5 {
		goto gJ
	}
	zT = float64(0)
gK:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = zT
gI:
	sU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	if 1 < uint64(sU+-1) {
		goto gL
	}
	zU = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	zV = float64(0)
	if base.F64_gt(zU, zV)|base.F64_lt(zU, zV) == 1 {
		goto bz
	}
	goto c
gM:
	sM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = sM
	sN = 4680671027221495808
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = sN
	PK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = PK
	PL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = PL
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = sN
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = sM
	Ez = Fn2093(m, b+2520, b+2504)
	a = m.M
	if Ez == 0 {
		goto b
	}
	goto e
gN:
	rE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138]))) = rE
	rF = 4680669927709868032
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139]))) = rF
	OK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = OK
	OL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = OL
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = rF
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = rE
	DO = Fn2093(m, b+2120, b+2104)
	a = m.M
	if DO == 0 {
		goto fA
	}
	rG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	bc = base.I32_wrap_i64(rG)
	if bc != 33 {
		goto gO
	}
	OM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = OM
	ON = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = ON
	DP = 0
	DQ = m.G0
	f = DQ - 48
	m.G0 = f
	ii = *(*int32)(unsafe.Add(a, _consts[40]))
	Yb = *(*float64)(unsafe.Add(a, uint32(b+2088)))
	dE = ii + base.I32_trunc_sat_f64_u(Yb)
	DR = *(*int32)(unsafe.Add(a, uint32(dE)))
	if DR == DP {
		goto gP
	}
	DS = *(*int32)(unsafe.Add(a, uint32(dE)+8))
	if DS != 0 {
		goto gQ
	}
gP:
	rH = 0
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = rH
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = rH
o:
	rJ = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = rJ
	OO = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = OO
	ij = base.I32_wrap_i64(rJ)
	if ij == 33 {
		goto gR
	}
	if ij != 6 {
		goto gS
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[141]))) = 4665131079630323712
bA:
	m.G0 = f + 48
	OR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = OR
	OS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = OS
	ik = b + 2072
	il = 7648
	im = 8
	rK = *(*int64)(unsafe.Add(a, uint32(ik)+8))
	if rK&-129 == 67 {
		goto gT
	}
	bl = 0
p:
	gW = base.F64_convert_i32_s(bl)
gU:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = gW
	if base.F64_ne(gW, float64(0)) != 0 {
		goto c
	}
	if rG&4294967295 == 5 {
		goto c
	}
	if bc == 2 {
		goto c
	}
	if bc < 6 {
		goto Q
	}
	Ye = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.B2i32(bc == 7)&base.B2i32(base.I32_trunc_sat_f64_u(Ye) == 0) != 0 {
		goto Q
	}
	if bc|128 == 195 {
		goto Q
	}
	rL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142]))) = rL
	rM = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = rM
	OX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = OX
	OY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = OY
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = rM
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = rL
	Fn660(m, b+9392, b+2056, b+2040)
	a = m.M
	DX = m.ExcPending
	if DX != 0 {
		goto a
	}
gV:
	rN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144]))) = rN
	rO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = rO
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = rO
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = rN
	O1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = O1
	O2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = O2
	Fn897(m, b+9376, b+2024, b+2008)
	a = m.M
	DY = m.ExcPending
	if DY != 0 {
		goto a
	}
	O3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = O3
	O4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = O4
	Fn152(m, l4, l1, b+1992)
	a = m.M
	DZ = m.ExcPending
	if DZ != 0 {
		goto a
	}
	cC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = cC
	O5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = O5
	if cC == 0 {
		goto bl
	}
	if cC != 7 {
		goto gW
	}
	Yf = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	if base.I32_trunc_sat_f64_u(Yf) == 0 {
		goto bl
	}
gW:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = 37
	zN = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = zN
	rP = 4680758438395904000
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = rP
	rQ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147]))) = rQ
	bd = o + l1
	O6 = int64(*(*uint8)(unsafe.Add(a, uint32(bd)+640)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = O6
	Yg = *(*float64)(unsafe.Add(a, uint32(bd)+632))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = Yg
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = rP
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = rQ
	Fn224(m, b+9344, l1, b+1976)
	a = m.M
	D0 = m.ExcPending
	if D0 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = zN
	O7 = int64(*(*uint8)(unsafe.Add(a, uint32(bd)+672)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = O7
	Yh = *(*float64)(unsafe.Add(a, uint32(bd)+664))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = Yh
	O8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = O8
	O9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = O9
	Fn364(m, b+9296, l1, b+1960)
	a = m.M
	D1 = m.ExcPending
	if D1 != 0 {
		goto a
	}
	Pa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = Pa
	Pb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = Pb
	Fn224(m, b+9280, l1, b+1944)
	a = m.M
	D2 = m.ExcPending
	if D2 != 0 {
		goto a
	}
	Pc = int64(*(*uint8)(unsafe.Add(a, uint32(bd)+416)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = Pc
	Yi = *(*float64)(unsafe.Add(a, uint32(bd)+408))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = Yi
	if base.I32_wrap_i64(cC) != 72 {
		goto gX
	}
	in = int32(*(*uint8)(unsafe.Add(a, _consts[148])))
	io = 72
	ip = int32(*(*uint16)(unsafe.Add(a, uint32(in<<1)+uint32(_consts[120]))))
	dI = in * 12
	bH = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[121])))
	D3 = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[122])))
	if uint32(D3) <= uint32(bH) {
		goto gY
	}
	*(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[121]))) = bH + ip
	D4 = *(*int32)(unsafe.Add(a, _consts[123]))
	*(*uint8)(unsafe.Add(a, uint32(D4+int32(uint32(bH)>>4)))) = uint8(io)
	v = bH
gZ:
	bI = o + v
	*(*int64)(unsafe.Add(a, uint32(bI)+8)) = 5
	*(*int32)(unsafe.Add(a, uint32(bI)+4)) = v + 16
	*(*int32)(unsafe.Add(a, uint32(bI))) = 0
	Pd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = Pd
	Pe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = Pe
	iq = b + 1784
	G = *(*float64)(unsafe.Add(a, uint32(iq)))
	rR = *(*int64)(unsafe.Add(a, uint32(iq)+8))
	rS = rR + -1
	if 3 < uint64(rS) {
		goto R
	}
	switch base.I32_wrap_i64(rS) {
	default:
	case 1, 2:
		goto R
	case 3:
		goto g0
	}
	rT = base.I64_reinterpret_f64(G)
	if 18444492273895866367 < uint64(rT) {
		goto g1
	}
	rU = rT
g2:
	cD = rU
bB:
	D8 = 0
	D9 = *(*int32)(unsafe.Add(a, _consts[40]))
	iu = D9 + v
	*(*int32)(unsafe.Add(a, uint32(iu))) = 1
	if cD == 0 {
		goto g3
	}
	rW = cD
g4:
	*(*int64)(unsafe.Add(a, uint32(iu+D8)+16)) = rW
	Pf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = Pf
	Pg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = Pg
	iv = b + 1768
	H = *(*float64)(unsafe.Add(a, uint32(iv)))
	rX = *(*int64)(unsafe.Add(a, uint32(iv)+8))
	rY = rX + -1
	if 3 < uint64(rY) {
		goto S
	}
	switch base.I32_wrap_i64(rY) {
	default:
	case 1, 2:
		goto S
	case 3:
		goto g5
	}
	rZ = base.I64_reinterpret_f64(H)
	if 18444492273895866367 < uint64(rZ) {
		goto g6
	}
	r0 = rZ
g7:
	cE = r0
bC:
	Ec = *(*int32)(unsafe.Add(a, _consts[40]))
	iz = Ec + v
	*(*int32)(unsafe.Add(a, uint32(iz))) = 2
	if cE == 0 {
		goto g8
	}
	r2 = cE
g9:
	*(*int64)(unsafe.Add(a, uint32(iz+8)+16)) = r2
	Ph = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = Ph
	Pi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = Pi
	iA = b + 1752
	I = *(*float64)(unsafe.Add(a, uint32(iA)))
	r3 = *(*int64)(unsafe.Add(a, uint32(iA)+8))
	r4 = r3 + -1
	if 3 < uint64(r4) {
		goto T
	}
	switch base.I32_wrap_i64(r4) {
	default:
	case 1, 2:
		goto T
	case 3:
		goto ha
	}
	r5 = base.I64_reinterpret_f64(I)
	if 18444492273895866367 < uint64(r5) {
		goto hb
	}
	r6 = r5
hc:
	cF = r6
bD:
	Ef = *(*int32)(unsafe.Add(a, _consts[40]))
	iE = Ef + v
	*(*int32)(unsafe.Add(a, uint32(iE))) = 3
	if cF == 0 {
		goto hd
	}
	r8 = cF
he:
	*(*int64)(unsafe.Add(a, uint32(iE+16)+16)) = r8
	Pj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = Pj
	Pk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = Pk
	iF = b + 1736
	J = *(*float64)(unsafe.Add(a, uint32(iF)))
	r9 = *(*int64)(unsafe.Add(a, uint32(iF)+8))
	sa = r9 + -1
	if 3 < uint64(sa) {
		goto U
	}
	switch base.I32_wrap_i64(sa) {
	default:
	case 1, 2:
		goto U
	case 3:
		goto hf
	}
	sb = base.I64_reinterpret_f64(J)
	if 18444492273895866367 < uint64(sb) {
		goto hg
	}
	sc = sb
hh:
	cG = sc
bE:
	Ei = *(*int32)(unsafe.Add(a, _consts[40]))
	iJ = Ei + v
	*(*int32)(unsafe.Add(a, uint32(iJ))) = 4
	if cG == 0 {
		goto hi
	}
	se = cG
hj:
	*(*int64)(unsafe.Add(a, uint32(iJ+24)+16)) = se
	Pl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = Pl
	Pm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = Pm
	iK = b + 1720
	K = *(*float64)(unsafe.Add(a, uint32(iK)))
	sf = *(*int64)(unsafe.Add(a, uint32(iK)+8))
	sg = sf + -1
	if 3 < uint64(sg) {
		goto V
	}
	switch base.I32_wrap_i64(sg) {
	default:
	case 1, 2:
		goto V
	case 3:
		goto hk
	}
	sh = base.I64_reinterpret_f64(K)
	if 18444492273895866367 < uint64(sh) {
		goto hl
	}
	si = sh
hm:
	cH = si
bF:
	El = *(*int32)(unsafe.Add(a, _consts[40]))
	iO = El + v
	*(*int32)(unsafe.Add(a, uint32(iO))) = 5
	if cH == 0 {
		goto hn
	}
	sk = cH
ho:
	*(*int64)(unsafe.Add(a, uint32(iO+32)+16)) = sk
	*(*int32)(unsafe.Add(a, uint32(bI))) = 5
	sl = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = sl
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = base.F64_convert_i32_u(v)
	Pn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	Po = *(*int64)(unsafe.Add(a, uint32(l2)))
	Pp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = Pp
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = sl
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = Po
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = Pn
	Fn669(m, b+9232, b+1704, b+1688)
	a = m.M
	Em = m.ExcPending
	if Em != 0 {
		goto a
	}
	goto c
W:
	OA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = OA
	OB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = OB
	OC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = OC
	OD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = OD
	Fn1319(m, b+9376, b+1400)
	a = m.M
	DM = m.ExcPending
	if DM != 0 {
		goto a
	}
	OE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = OE
	OF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = OF
	OG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = OG
	OH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = OH
	OI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = OI
	OJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = OJ
	Fn228(m, b+11488, l1, b+1384, b+1368, b+1352)
	a = m.M
	DN = m.ExcPending
	if DN != 0 {
		goto a
	}
	goto c
hp:
	rC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = rC
	rD = 4680668828198240256
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = rD
	Oy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = Oy
	Oz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = Oz
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = rD
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = rC
	DL = Fn2093(m, b+1432, b+1416)
	a = m.M
	if DL == 0 {
		goto b
	}
	goto W
X:
	fY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if fY == 0 {
		goto c
	}
	XY = *(*float64)(unsafe.Add(a, uint32(l4)))
	hv = base.I32_trunc_sat_f64_u(XY)
	if fY != 7 {
		goto hq
	}
	if hv == 0 {
		goto c
	}
hq:
	at = base.I32_wrap_i64(fY)
	if at == 33 {
		goto hr
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = 2
	C0 = base.B2i32(at == 6)
	if at == 6 {
		goto hs
	}
	zF = float64(0)
ht:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = zF
	if at == 6 {
		goto c
	}
	switch at + -2 {
	case 0, 3:
		goto c
	default:
	}
	if at < 6 {
		goto Y
	}
	if hv != 0 {
		goto hu
	}
	if at == 7 {
		goto Y
	}
hu:
	if at|128 == 195 {
		goto Y
	}
hv:
	qD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153]))) = qD
	qE = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154]))) = qE
	NJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = NJ
	NK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = NK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = qE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = qD
	Fn660(m, b+9392, b+4120, b+4104)
	a = m.M
	C9 = m.ExcPending
	if C9 != 0 {
		goto a
	}
hw:
	qF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = qF
	qG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = qG
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = qG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = qF
	NN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = NN
	NO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = NO
	Fn897(m, b+9376, b+4088, b+4072)
	a = m.M
	Da = m.ExcPending
	if Da != 0 {
		goto a
	}
	NP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = NP
	NQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = NQ
	Fn152(m, l4, l1, b+4056)
	a = m.M
	Db = m.ExcPending
	if Db != 0 {
		goto a
	}
	cw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = cw
	NR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = NR
	if cw == 0 {
		goto bm
	}
	if cw != 7 {
		goto hx
	}
	X2 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	if base.I32_trunc_sat_f64_u(X2) == 0 {
		goto bm
	}
hx:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = 37
	zG = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = zG
	bb = o + l1
	NS = int64(*(*uint8)(unsafe.Add(a, uint32(bb)+640)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = NS
	X3 = *(*float64)(unsafe.Add(a, uint32(bb)+632))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = X3
	NT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = NT
	NU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = NU
	Fn224(m, b+9344, l1, b+4040)
	a = m.M
	Dc = m.ExcPending
	if Dc != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = zG
	NV = int64(*(*uint8)(unsafe.Add(a, uint32(bb)+672)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = NV
	X4 = *(*float64)(unsafe.Add(a, uint32(bb)+664))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = X4
	NW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = NW
	NX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = NX
	Fn364(m, b+9296, l1, b+4024)
	a = m.M
	Dd = m.ExcPending
	if Dd != 0 {
		goto a
	}
	NY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = NY
	NZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = NZ
	Fn224(m, b+9280, l1, b+4008)
	a = m.M
	De = m.ExcPending
	if De != 0 {
		goto a
	}
	N0 = int64(*(*uint8)(unsafe.Add(a, uint32(bb)+416)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = N0
	X5 = *(*float64)(unsafe.Add(a, uint32(bb)+408))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = X5
	if base.I32_wrap_i64(cw) != 72 {
		goto hy
	}
	hA = int32(*(*uint8)(unsafe.Add(a, _consts[148])))
	hB = 72
	hC = int32(*(*uint16)(unsafe.Add(a, uint32(hA<<1)+uint32(_consts[120]))))
	dt = hA * 12
	bA = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[121])))
	Df = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[122])))
	if uint32(Df) <= uint32(bA) {
		goto hz
	}
	*(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[121]))) = bA + hC
	Dg = *(*int32)(unsafe.Add(a, _consts[123]))
	*(*uint8)(unsafe.Add(a, uint32(Dg+int32(uint32(bA)>>4)))) = uint8(hB)
	u = bA
hA:
	bB = o + u
	*(*int64)(unsafe.Add(a, uint32(bB)+8)) = 5
	*(*int32)(unsafe.Add(a, uint32(bB)+4)) = u + 16
	*(*int32)(unsafe.Add(a, uint32(bB))) = 0
	N1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = N1
	N2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = N2
	hD = b + 3848
	B = *(*float64)(unsafe.Add(a, uint32(hD)))
	qH = *(*int64)(unsafe.Add(a, uint32(hD)+8))
	qI = qH + -1
	if 3 < uint64(qI) {
		goto Z
	}
	switch base.I32_wrap_i64(qI) {
	default:
	case 1, 2:
		goto Z
	case 3:
		goto hB
	}
	qJ = base.I64_reinterpret_f64(B)
	if 18444492273895866367 < uint64(qJ) {
		goto hC
	}
	qK = qJ
hD:
	cx = qK
bG:
	Dk = 0
	Dl = *(*int32)(unsafe.Add(a, _consts[40]))
	hH = Dl + u
	*(*int32)(unsafe.Add(a, uint32(hH))) = 1
	if cx == 0 {
		goto hE
	}
	qM = cx
hF:
	*(*int64)(unsafe.Add(a, uint32(hH+Dk)+16)) = qM
	N3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = N3
	N4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = N4
	hI = b + 3832
	C = *(*float64)(unsafe.Add(a, uint32(hI)))
	qN = *(*int64)(unsafe.Add(a, uint32(hI)+8))
	qO = qN + -1
	if 3 < uint64(qO) {
		goto aa
	}
	switch base.I32_wrap_i64(qO) {
	default:
	case 1, 2:
		goto aa
	case 3:
		goto hG
	}
	qP = base.I64_reinterpret_f64(C)
	if 18444492273895866367 < uint64(qP) {
		goto hH
	}
	qQ = qP
hI:
	cy = qQ
bH:
	Do = *(*int32)(unsafe.Add(a, _consts[40]))
	hM = Do + u
	*(*int32)(unsafe.Add(a, uint32(hM))) = 2
	if cy == 0 {
		goto hJ
	}
	qS = cy
hK:
	*(*int64)(unsafe.Add(a, uint32(hM+8)+16)) = qS
	N5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = N5
	N6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = N6
	hN = b + 3816
	D = *(*float64)(unsafe.Add(a, uint32(hN)))
	qT = *(*int64)(unsafe.Add(a, uint32(hN)+8))
	qU = qT + -1
	if 3 < uint64(qU) {
		goto ab
	}
	switch base.I32_wrap_i64(qU) {
	default:
	case 1, 2:
		goto ab
	case 3:
		goto hL
	}
	qV = base.I64_reinterpret_f64(D)
	if 18444492273895866367 < uint64(qV) {
		goto hM
	}
	qW = qV
hN:
	cz = qW
bI:
	Dr = *(*int32)(unsafe.Add(a, _consts[40]))
	hR = Dr + u
	*(*int32)(unsafe.Add(a, uint32(hR))) = 3
	if cz == 0 {
		goto hO
	}
	qY = cz
hP:
	*(*int64)(unsafe.Add(a, uint32(hR+16)+16)) = qY
	N7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = N7
	N8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = N8
	hS = b + 3800
	E = *(*float64)(unsafe.Add(a, uint32(hS)))
	qZ = *(*int64)(unsafe.Add(a, uint32(hS)+8))
	q0 = qZ + -1
	if 3 < uint64(q0) {
		goto ac
	}
	switch base.I32_wrap_i64(q0) {
	default:
	case 1, 2:
		goto ac
	case 3:
		goto hQ
	}
	q1 = base.I64_reinterpret_f64(E)
	if 18444492273895866367 < uint64(q1) {
		goto hR
	}
	q2 = q1
hS:
	cA = q2
bJ:
	Du = *(*int32)(unsafe.Add(a, _consts[40]))
	hW = Du + u
	*(*int32)(unsafe.Add(a, uint32(hW))) = 4
	if cA == 0 {
		goto hT
	}
	q4 = cA
hU:
	*(*int64)(unsafe.Add(a, uint32(hW+24)+16)) = q4
	N9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = N9
	Oa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = Oa
	hX = b + 3784
	F = *(*float64)(unsafe.Add(a, uint32(hX)))
	q5 = *(*int64)(unsafe.Add(a, uint32(hX)+8))
	q6 = q5 + -1
	if 3 < uint64(q6) {
		goto ad
	}
	switch base.I32_wrap_i64(q6) {
	default:
	case 1, 2:
		goto ad
	case 3:
		goto hV
	}
	q7 = base.I64_reinterpret_f64(F)
	if 18444492273895866367 < uint64(q7) {
		goto hW
	}
	q8 = q7
hX:
	cB = q8
bK:
	Dx = *(*int32)(unsafe.Add(a, _consts[40]))
	h1 = Dx + u
	*(*int32)(unsafe.Add(a, uint32(h1))) = 5
	if cB == 0 {
		goto hY
	}
	ra = cB
hZ:
	*(*int64)(unsafe.Add(a, uint32(h1+32)+16)) = ra
	*(*int32)(unsafe.Add(a, uint32(bB))) = 5
	rb = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = rb
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = base.F64_convert_i32_u(u)
	Ob = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	Oc = *(*int64)(unsafe.Add(a, uint32(l2)))
	Od = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = Od
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = rb
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = Oc
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = Ob
	Fn669(m, b+9232, b+3768, b+3752)
	a = m.M
	Dy = m.ExcPending
	if Dy != 0 {
		goto a
	}
	goto c
bL:
	Nw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = Nw
	Nx = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = Nx
	bz = 0
	qy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164])))
	if qy&-129 == 67 {
		goto h0
	}
	bk = 0
q:
	if bk != 0 {
		goto c
	}
	goto X
h1:
	qw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = qw
	qx = 4680691368186609664
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = qx
	Nu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = Nu
	Nv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = Nv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = qx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = qw
	CV = Fn2093(m, b+4200, b+4184)
	a = m.M
	if CV == 0 {
		goto b
	}
	goto bL
h2:
	qu = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = qu
	qv = 4680019566582038528
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = qv
	No = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = No
	Np = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = Np
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = qv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = qu
	CT = Fn2093(m, b+5736, b+5720)
	a = m.M
	if CT == 0 {
		goto fP
	}
	Nq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = Nq
	Nr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179]))) = Nr
	Ns = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[180]))) = Ns
	Nt = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181]))) = Nt
	Fn242(m, b+11488, l1, b+5704, b+5688)
	a = m.M
	CU = m.ExcPending
	if CU != 0 {
		goto a
	}
	goto c
g:
	Ni = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = Ni
	Nj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = Nj
	Nk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = Nk
	Nl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = Nl
	Nm = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = Nm
	Nn = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = Nn
	Fn229(m, b+11488, l1, b+3704, b+3688, b+3672)
	a = m.M
	CS = m.ExcPending
	if CS != 0 {
		goto a
	}
	goto c
h3:
	qs = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182]))) = qs
	qt = 4680690818430795776
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183]))) = qt
	Ng = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = Ng
	Nh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = Nh
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = qt
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = qs
	CR = Fn2093(m, b+3736, b+3720)
	a = m.M
	if CR == 0 {
		goto b
	}
	goto g
h4:
	qo = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184]))) = qo
	qp = 4680677624291262464
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[185]))) = qp
	Na = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = Na
	Nb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = Nb
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = qp
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = qo
	CP = Fn2093(m, b+2632, b+2616)
	a = m.M
	if CP == 0 {
		goto b
	}
	qq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[186]))) = qq
	qr = 4680748542791254016
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[187]))) = qr
	Nc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = Nc
	Nd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = Nd
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = qr
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = qq
	Ne = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = Ne
	Nf = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = Nf
	Fn229(m, b+11488, l1, b+2600, b+2584, b+2568)
	a = m.M
	CQ = m.ExcPending
	if CQ != 0 {
		goto a
	}
	goto c
D:
	if n != 195 {
		goto h5
	}
	CM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	hu = CM
h6:
	if hu != 100 {
		goto b
	}
	qm = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[188]))) = qm
	qn = 4680740846209859584
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[189]))) = qn
	M8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[190]))) = M8
	M9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191]))) = M9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192]))) = qn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193]))) = qm
	CO = Fn2093(m, b+6744, b+6728)
	a = m.M
	if CO != 0 {
		goto d
	}
	goto b
a8:
	if n != 195 {
		goto h7
	}
	CJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	ht = CJ
h8:
	if ht != 100 {
		goto h9
	}
	qk = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[194]))) = qk
	ql = 4680738647186604032
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[195]))) = ql
	M6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[196]))) = M6
	M7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[197]))) = M7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[198]))) = ql
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[199]))) = qk
	CL = Fn2093(m, b+6776, b+6760)
	a = m.M
	if CL != 0 {
		goto d
	}
h9:
	if dm != 21 {
		goto b
	}
	goto D
a7:
	if n != 195 {
		goto ia
	}
	CG = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	hs = CG
ib:
	if hs != 112 {
		goto b
	}
	qi = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[200]))) = qi
	qj = 4680736997919162368
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[201]))) = qj
	M4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[202]))) = M4
	M5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[203]))) = M5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = qj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = qi
	CI = Fn2093(m, b+6712, b+6696)
	a = m.M
	if CI != 0 {
		goto e
	}
	goto b
ft:
	if n != 195 {
		goto ic
	}
	CD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	hr = CD
id:
	if hr != 101 {
		goto ie
	}
	qg = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = qg
	qh = 4680734798895906816
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[207]))) = qh
	M2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208]))) = M2
	M3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[209]))) = M3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[210]))) = qh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[211]))) = qg
	CF = Fn2093(m, b+6808, b+6792)
	a = m.M
	if CF != 0 {
		goto e
	}
ie:
	switch dm + -13 {
	case 0:
		goto a7
	default:
		goto b
	case 8:
		goto D
	case 10:
		goto a8
	}
fo:
	if n != 195 {
		goto ig
	}
	Cz = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	hq = Cz
ih:
	switch hq&65535 + -97 {
	case 0:
		goto ii
	default:
		goto b
	case 15:
		goto ij
	}
fr:
	if n != 195 {
		goto ik
	}
	Cv = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	hp = Cv
il:
	switch hp&65535 + -97 {
	case 0:
		goto im
	default:
		goto b
	case 2:
		goto in
	}
fs:
	if n != 195 {
		goto io
	}
	Cs = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	ho = Cs
ip:
	if ho != 115 {
		goto b
	}
	p6 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[212]))) = p6
	p7 = 4680727102314512384
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[213]))) = p7
	MS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[214]))) = MS
	MT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215]))) = MT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[216]))) = p7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[217]))) = p6
	Cu = Fn2093(m, b+6552, b+6536)
	a = m.M
	if Cu == 0 {
		goto b
	}
	goto c
fu:
	if n != 195 {
		goto iq
	}
	Cp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	hn = Cp
ir:
	if hn != 115 {
		goto b
	}
	p4 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[218]))) = p4
	p5 = 4680724353535442944
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[219]))) = p5
	MQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[220]))) = MQ
	MR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[221]))) = MR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[222]))) = p5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[223]))) = p4
	Cr = Fn2093(m, b+6520, b+6504)
	a = m.M
	if Cr == 0 {
		goto b
	}
	goto c
fq:
	if n != 195 {
		goto is
	}
	Ck = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	hm = Ck
it:
	switch hm&65535 + -99 {
	case 0:
		goto iu
	case 1:
		goto iv
	default:
		goto b
	case 3:
		goto iw
	}
fp:
	if n != 195 {
		goto ix
	}
	Ce = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	hk = Ce
iy:
	hl = hk & 65535
	if hl == 120 {
		goto iz
	}
	if hl != 100 {
		goto b
	}
	pQ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[224]))) = pQ
	pR = 4680716107198234624
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[225]))) = pR
	MA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[226]))) = MA
	MB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = MB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = pR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = pQ
	Cg = Fn2093(m, b+6232, b+6216)
	a = m.M
	if Cg == 0 {
		goto b
	}
	goto c
fn:
	if n != 195 {
		goto iA
	}
	B9 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	hj = B9
iB:
	switch hj&65535 + -102 {
	case 0:
		goto iC
	default:
		goto b
	case 8:
		goto iD
	case 13:
		goto iE
	case 18:
		goto fT
	}
fj:
	if n != 195 {
		goto iF
	}
	B3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	hi = B3
iG:
	switch hi&65535 + -97 {
	case 0:
		goto iH
	default:
		goto b
	case 7:
		goto iI
	case 18:
		goto iJ
	}
fi:
	if n != 195 {
		goto iK
	}
	BV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	hh = BV
iL:
	switch hh&65535 + -97 {
	case 0:
		goto iM
	default:
		goto b
	case 3:
		goto iN
	case 8:
		goto iO
	case 12:
		goto iP
	case 18:
		goto h2
	case 21:
		goto iQ
	case 22:
		goto iR
	}
fk:
	if n != 195 {
		goto iS
	}
	BO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	hg = BO
iT:
	switch hg&65535 + -99 {
	case 0:
		goto gw
	case 1:
		goto iU
	default:
		goto b
	case 15:
		goto fV
	case 19:
		goto iV
	case 21:
		goto iW
	}
fh:
	if n != 195 {
		goto iX
	}
	BF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	hf = BF
iY:
	switch hf&65535 + -99 {
	case 0:
		goto f9
	default:
		goto b
	case 5:
		goto iZ
	case 9:
		goto i0
	case 12:
		goto i1
	case 15:
		goto i2
	case 16:
		goto i3
	}
fg:
	if n != 195 {
		goto i4
	}
	BC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	he = BC
i5:
	switch he&65535 + -100 {
	case 0:
		goto h3
	default:
		goto b
	case 14:
		goto i6
	case 15:
		goto h1
	}
fl:
	if n != 195 {
		goto i7
	}
	Bp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	dn = Bp
i8:
	switch dn + -97 {
	case 0:
		goto gA
	default:
		goto b
	case 2:
		goto i9
	case 3:
		goto ja
	case 12:
		goto jb
	case 13:
		goto jc
	case 17:
		goto jd
	case 18:
		goto je
	case 19:
		goto h4
	case 23:
		goto bM
	}
fm:
	if n != 195 {
		goto jf
	}
	Bk = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	hd = Bk
jg:
	switch hd&65535 + -97 {
	case 0:
		goto hp
	default:
		goto b
	case 2:
		goto fR
	case 3:
		goto gM
	case 5:
		goto jh
	case 8:
		goto ji
	case 23:
		goto gN
	}
jf:
	Bl = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	hd = Bl
	goto jg
ji:
	oA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = oA
	oB = 4680667728686612480
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = oB
	Lb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = Lb
	Lc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = Lc
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = oB
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = oA
	Bn = Fn2093(m, b+1336, b+1320)
	a = m.M
	if Bn != 0 {
		goto c
	}
	oC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = oC
	oD = 4680673226244751360
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = oD
	Ld = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = Ld
	Le = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = Le
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = oD
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = oC
	Bo = Fn2093(m, b+1304, b+1288)
	a = m.M
	if Bo != 0 {
		goto d
	}
	goto b
jh:
	oy = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = oy
	oz = 4680672126733123584
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = oz
	K9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = K9
	La = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = La
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = oz
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = oy
	Bm = Fn2093(m, b+2552, b+2536)
	a = m.M
	if Bm != 0 {
		goto e
	}
	goto b
i7:
	Bq = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	dn = Bq
	goto i8
bM:
	oW = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = oW
	oX = 4680689718919168000
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = oX
	Lx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = Lx
	Ly = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = Ly
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = oX
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = oW
	BA = Fn2093(m, b+2808, b+2792)
	a = m.M
	if BA == 0 {
		goto b
	}
	oY = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = oY
	oZ = 4680769433512181760
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = oZ
	Lz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = Lz
	LA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = LA
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = oZ
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = oY
	LB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = LB
	LC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = LC
	Fn229(m, b+11488, l1, b+2776, b+2760, b+2744)
	a = m.M
	BB = m.ExcPending
	if BB != 0 {
		goto a
	}
	goto c
bN:
	if dn != 120 {
		goto b
	}
	goto bM
ja:
	oS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = oS
	oT = 4680682022337773568
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = oT
	Lt = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = Lt
	Lu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = Lu
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = oT
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = oS
	By = Fn2093(m, b+3496, b+3480)
	a = m.M
	if By != 0 {
		goto d
	}
	oU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[242]))) = oU
	oV = 4680688619407540224
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[243]))) = oV
	Lv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = Lv
	Lw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = Lw
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = oV
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = oU
	Bz = Fn2093(m, b+3464, b+3448)
	a = m.M
	if Bz != 0 {
		goto br
	}
	goto bN
je:
	oQ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[244]))) = oQ
	oR = 4680687519895912448
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[245]))) = oR
	Lr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = Lr
	Ls = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = Ls
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = oR
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = oQ
	Bx = Fn2093(m, b+3656, b+3640)
	a = m.M
	if Bx == 0 {
		goto bN
	}
	goto d
jd:
	oK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[246]))) = oK
	oL = 4680684221361029120
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[247]))) = oL
	Ll = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = Ll
	Lm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = Lm
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = oL
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = oK
	Bu = Fn2093(m, b+3624, b+3608)
	a = m.M
	if Bu != 0 {
		goto d
	}
	oM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248]))) = oM
	oN = 4680685320872656896
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249]))) = oN
	Ln = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = Ln
	Lo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = Lo
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = oN
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = oM
	Bv = Fn2093(m, b+3592, b+3576)
	a = m.M
	if Bv != 0 {
		goto d
	}
	oO = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[250]))) = oO
	oP = 4680686420384284672
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[251]))) = oP
	Lp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = Lp
	Lq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = Lq
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = oP
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = oO
	Bw = Fn2093(m, b+3560, b+3544)
	a = m.M
	if Bw != 0 {
		goto d
	}
	goto b
jc:
	oI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[252]))) = oI
	oJ = 4680683121849401344
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[253]))) = oJ
	Lj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = Lj
	Lk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = Lk
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = oJ
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = oI
	Bt = Fn2093(m, b+3528, b+3512)
	a = m.M
	if Bt != 0 {
		goto d
	}
	goto b
i9:
	oG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[254]))) = oG
	oH = 4680680922826145792
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[255]))) = oH
	Lh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = Lh
	Li = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = Li
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = oH
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = oG
	Bs = Fn2093(m, b+2728, b+2712)
	a = m.M
	if Bs != 0 {
		goto d
	}
	goto b
jb:
	oE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[256]))) = oE
	oF = 4680678723802890240
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[257]))) = oF
	Lf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = Lf
	Lg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = Lg
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = oF
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = oE
	Br = Fn2093(m, b+2664, b+2648)
	a = m.M
	if Br != 0 {
		goto W
	}
	goto b
i4:
	BD = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	he = BD
	goto i5
i6:
	o0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258]))) = o0
	o1 = 4679800214012297216
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259]))) = o1
	LD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260]))) = LD
	LE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261]))) = LE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262]))) = o1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[263]))) = o0
	BE = Fn2093(m, b+4232, b+4216)
	a = m.M
	if BE == 0 {
		goto b
	}
	goto c
iX:
	BG = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	hf = BG
	goto iY
i3:
	pc = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[264]))) = pc
	pd = 4680695216477306880
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[265]))) = pd
	LP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[266]))) = LP
	LQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[267]))) = LQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268]))) = pd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269]))) = pc
	BM = Fn2093(m, b+4936, b+4920)
	a = m.M
	if BM != 0 {
		goto j
	}
	pe = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[270]))) = pe
	pf = 4680695766233120768
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[271]))) = pf
	LR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[272]))) = LR
	LS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[273]))) = LS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274]))) = pf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275]))) = pe
	BN = Fn2093(m, b+4904, b+4888)
	a = m.M
	if BN != 0 {
		goto j
	}
	goto b
i2:
	o8 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[276]))) = o8
	o9 = 4680691917942423552
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[277]))) = o9
	LL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[278]))) = LL
	LM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[279]))) = LM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280]))) = o9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281]))) = o8
	BK = Fn2093(m, b+4744, b+4728)
	a = m.M
	if BK != 0 {
		goto g
	}
	pa = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[282]))) = pa
	pb = 4680694666721492992
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[283]))) = pb
	LN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[284]))) = LN
	LO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[285]))) = LO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286]))) = pb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287]))) = pa
	BL = Fn2093(m, b+4712, b+4696)
	a = m.M
	if BL != 0 {
		goto j
	}
	goto b
i1:
	o6 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[288]))) = o6
	o7 = 4680693567209865216
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[289]))) = o7
	LJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[290]))) = LJ
	LK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[291]))) = LK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[292]))) = o7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[293]))) = o6
	BJ = Fn2093(m, b+4840, b+4824)
	a = m.M
	if BJ != 0 {
		goto d
	}
	goto b
i0:
	o4 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[294]))) = o4
	o5 = 4680693017454051328
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[295]))) = o5
	LH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[296]))) = LH
	LI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[297]))) = LI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[298]))) = o5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[299]))) = o4
	BI = Fn2093(m, b+4808, b+4792)
	a = m.M
	if BI != 0 {
		goto d
	}
	goto b
iZ:
	o2 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[300]))) = o2
	o3 = 4680692467698237440
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[301]))) = o3
	LF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[302]))) = LF
	LG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[303]))) = LG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[304]))) = o3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[305]))) = o2
	BH = Fn2093(m, b+4776, b+4760)
	a = m.M
	if BH != 0 {
		goto bL
	}
	goto b
iS:
	BP = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	hg = BP
	goto iT
iW:
	pk = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[306]))) = pk
	pl = 4680699614523817984
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[307]))) = pl
	LX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[308]))) = LX
	LY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[309]))) = LY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[310]))) = pl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[311]))) = pk
	BS = Fn2093(m, b+5608, b+5592)
	a = m.M
	if BS != 0 {
		goto fS
	}
	pm = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[312]))) = pm
	pn = 4680700714035445760
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[313]))) = pn
	LZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[314]))) = LZ
	L0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[315]))) = L0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[316]))) = pn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[317]))) = pm
	BT = Fn2093(m, b+5528, b+5512)
	a = m.M
	if BT == 0 {
		goto b
	}
	po = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[318]))) = po
	pp = 4680768334000553984
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319]))) = pp
	L2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320]))) = L2
	L3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[321]))) = L3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[322]))) = pp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[323]))) = po
	L5 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[324]))) = L5
	L9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[325]))) = L9
	Fn229(m, b+11488, l1, b+5496, b+5480, b+5464)
	a = m.M
	BU = m.ExcPending
	if BU != 0 {
		goto a
	}
	goto c
iU:
	pi = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[326]))) = pi
	pj = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[327]))) = pj
	LV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[328]))) = LV
	LW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329]))) = LW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330]))) = pj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[331]))) = pi
	BR = Fn2093(m, b+5000, b+4984)
	a = m.M
	if BR != 0 {
		goto d
	}
	goto b
iV:
	pg = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[332]))) = pg
	ph = 4680696315988934656
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[333]))) = ph
	LT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[334]))) = LT
	LU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[335]))) = LU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[336]))) = ph
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[337]))) = pg
	BQ = Fn2093(m, b+4968, b+4952)
	a = m.M
	if BQ != 0 {
		goto g
	}
	goto b
iK:
	BW = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	hh = BW
	goto iL
iN:
	pA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[338]))) = pA
	pB = 4680706211593584640
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[339]))) = pB
	Mk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[340]))) = Mk
	Ml = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[341]))) = Ml
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[342]))) = pB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[343]))) = pA
	B2 = Fn2093(m, b+5896, b+5880)
	a = m.M
	if B2 != 0 {
		goto d
	}
	goto b
iM:
	py = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[344]))) = py
	pz = 4680705112081956864
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = pz
	Mi = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = Mi
	Mj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[347]))) = Mj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[348]))) = pz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349]))) = py
	B1 = Fn2093(m, b+5864, b+5848)
	a = m.M
	if B1 != 0 {
		goto d
	}
	goto b
iO:
	pw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[350]))) = pw
	px = 4680704012570329088
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351]))) = px
	Mg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[352]))) = Mg
	Mh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[353]))) = Mh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[354]))) = px
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[355]))) = pw
	B0 = Fn2093(m, b+5832, b+5816)
	a = m.M
	if B0 != 0 {
		goto d
	}
	goto b
iQ:
	pu = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[356]))) = pu
	pv = 4661551069770285056
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[357]))) = pv
	Me = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[358]))) = Me
	Mf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[359]))) = Mf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[360]))) = pv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[361]))) = pu
	BZ = Fn2093(m, b+5800, b+5784)
	a = m.M
	if BZ != 0 {
		goto e
	}
	goto b
iP:
	ps = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[362]))) = ps
	pt = 4680702913058701312
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363]))) = pt
	Mc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364]))) = Mc
	Md = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[365]))) = Md
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[366]))) = pt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[367]))) = ps
	BY = Fn2093(m, b+5768, b+5752)
	a = m.M
	if BY != 0 {
		goto W
	}
	goto b
iR:
	pq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[368]))) = pq
	pr = 4680701813547073536
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[369]))) = pr
	Ma = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[370]))) = Ma
	Mb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[371]))) = Mb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[372]))) = pr
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[373]))) = pq
	BX = Fn2093(m, b+5640, b+5624)
	a = m.M
	if BX != 0 {
		goto g
	}
	goto b
iF:
	B4 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	hi = B4
	goto iG
iJ:
	pI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[374]))) = pI
	pJ = 4680710609640095744
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[375]))) = pJ
	Ms = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[376]))) = Ms
	Mt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[377]))) = Mt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[378]))) = pJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[379]))) = pI
	B8 = Fn2093(m, b+6024, b+6008)
	a = m.M
	if B8 != 0 {
		goto d
	}
	goto b
iI:
	pE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[380]))) = pE
	pF = 4680708410616840192
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[381]))) = pF
	Mo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[382]))) = Mo
	Mp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[383]))) = Mp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[384]))) = pF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[385]))) = pE
	B6 = Fn2093(m, b+5960, b+5944)
	a = m.M
	if B6 != 0 {
		goto g
	}
	pG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[386]))) = pG
	pH = 4680709510128467968
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[387]))) = pH
	Mq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[388]))) = Mq
	Mr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[389]))) = Mr
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[390]))) = pH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[391]))) = pG
	B7 = Fn2093(m, b+5928, b+5912)
	a = m.M
	if B7 != 0 {
		goto d
	}
	goto b
iH:
	pC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[392]))) = pC
	pD = 4680630895047081984
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[393]))) = pD
	Mm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[394]))) = Mm
	Mn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[395]))) = Mn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[396]))) = pD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[397]))) = pC
	B5 = Fn2093(m, b+5992, b+5976)
	a = m.M
	if B5 != 0 {
		goto X
	}
	goto b
iA:
	Ca = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	hj = Ca
	goto iB
iD:
	pO = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[398]))) = pO
	pP = 4680713908174979072
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[399]))) = pP
	My = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[400]))) = My
	Mz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[401]))) = Mz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[402]))) = pP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[403]))) = pO
	Cd = Fn2093(m, b+6120, b+6104)
	a = m.M
	if Cd != 0 {
		goto d
	}
	goto b
iE:
	pM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[404]))) = pM
	pN = 4680712808663351296
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[405]))) = pN
	Mw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[406]))) = Mw
	Mx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[407]))) = Mx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[408]))) = pN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[409]))) = pM
	Cc = Fn2093(m, b+6088, b+6072)
	a = m.M
	if Cc != 0 {
		goto e
	}
	goto b
iC:
	pK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[410]))) = pK
	pL = 4680711709151723520
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[411]))) = pL
	Mu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[412]))) = Mu
	Mv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[413]))) = Mv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[414]))) = pL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[415]))) = pK
	Cb = Fn2093(m, b+6056, b+6040)
	a = m.M
	if Cb != 0 {
		goto X
	}
	goto b
ix:
	Cf = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	hk = Cf
	goto iy
iz:
	pS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[416]))) = pS
	pT = 4680717206709862400
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[417]))) = pT
	MC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[418]))) = MC
	MD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[419]))) = MD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[420]))) = pT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[421]))) = pS
	Ch = Fn2093(m, b+6392, b+6376)
	a = m.M
	if Ch != 0 {
		goto fU
	}
	pU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[422]))) = pU
	pV = 4680718306221490176
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[423]))) = pV
	ME = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[424]))) = ME
	MF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[425]))) = MF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[426]))) = pV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[427]))) = pU
	Ci = Fn2093(m, b+6312, b+6296)
	a = m.M
	if Ci == 0 {
		goto b
	}
	pW = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[428]))) = pW
	pX = 4680761187174973440
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429]))) = pX
	MG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[430]))) = MG
	MH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[431]))) = MH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432]))) = pX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[433]))) = pW
	MI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434]))) = MI
	MJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435]))) = MJ
	Fn229(m, b+11488, l1, b+6280, b+6264, b+6248)
	a = m.M
	Cj = m.ExcPending
	if Cj != 0 {
		goto a
	}
	goto c
is:
	Cl = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	hm = Cl
	goto it
iw:
	p2 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[436]))) = p2
	p3 = 4680722704268001280
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[437]))) = p3
	MO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[438]))) = MO
	MP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[439]))) = MP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[440]))) = p3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[441]))) = p2
	Co = Fn2093(m, b+6488, b+6472)
	a = m.M
	if Co != 0 {
		goto d
	}
	goto b
iu:
	p0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[442]))) = p0
	p1 = 4680721055000559616
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[443]))) = p1
	MM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[444]))) = MM
	MN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[445]))) = MN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[446]))) = p1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[447]))) = p0
	Cn = Fn2093(m, b+6456, b+6440)
	a = m.M
	if Cn != 0 {
		goto d
	}
	goto b
iv:
	pY = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[448]))) = pY
	pZ = 4680719405733117952
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[449]))) = pZ
	MK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[450]))) = MK
	ML = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[451]))) = ML
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[452]))) = pZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[453]))) = pY
	Cm = Fn2093(m, b+6424, b+6408)
	a = m.M
	if Cm == 0 {
		goto b
	}
	goto c
iq:
	Cq = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	hn = Cq
	goto ir
io:
	Ct = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	ho = Ct
	goto ip
ik:
	Cw = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	hp = Cw
	goto il
im:
	qa = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[454]))) = qa
	qb = 4680730950605209600
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[455]))) = qb
	MW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[456]))) = MW
	MX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[457]))) = MX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[458]))) = qb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[459]))) = qa
	Cy = Fn2093(m, b+6616, b+6600)
	a = m.M
	if Cy != 0 {
		goto d
	}
	goto b
in:
	p8 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[460]))) = p8
	p9 = 4680729301337767936
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[461]))) = p9
	MU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[462]))) = MU
	MV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[463]))) = MV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[464]))) = p9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[465]))) = p8
	Cx = Fn2093(m, b+6584, b+6568)
	a = m.M
	if Cx != 0 {
		goto e
	}
	goto b
ig:
	CA = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	hq = CA
	goto ih
ij:
	qe = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[466]))) = qe
	qf = 4680733699384279040
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[467]))) = qf
	M0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[468]))) = M0
	M1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[469]))) = M1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[470]))) = qf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[471]))) = qe
	CC = Fn2093(m, b+6680, b+6664)
	a = m.M
	if CC != 0 {
		goto d
	}
	goto b
ii:
	qc = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[472]))) = qc
	qd = 4680732599872651264
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[473]))) = qd
	MY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[474]))) = MY
	MZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[475]))) = MZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[476]))) = qd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[477]))) = qc
	CB = Fn2093(m, b+6648, b+6632)
	a = m.M
	if CB != 0 {
		goto e
	}
	goto b
ic:
	CE = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	hr = CE
	goto id
ia:
	CH = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	hs = CH
	goto ib
h7:
	CK = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	ht = CK
	goto h8
h5:
	CN = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	hu = CN
	goto h6
h0:
	XX = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[165])))
	do = base.I32_trunc_sat_f64_u(XX)
	if bz == do {
		bk = 1
		goto q
	}
	CW = 0
	CX = *(*int32)(unsafe.Add(a, _consts[40]))
	CY = *(*int32)(unsafe.Add(a, uint32(CX+do)))
	if CY != bz {
		goto jj
	}
	if qy == 195 {
		goto jk
	}
	CZ = Fn2091(m, bz, do, bz)
	a = m.M
	bk = CZ
	goto q
jj:
	bk = CW
	goto q
jk:
	bk = 1
	goto q
Y:
	NL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = NL
	NM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = NM
	goto hw
hr:
	Ny = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[478]))) = Ny
	Nz = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[479]))) = Nz
	C1 = 0
	C2 = m.G0
	e = C2 - 48
	m.G0 = e
	hw = *(*int32)(unsafe.Add(a, _consts[40]))
	XZ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[479])))
	dp = hw + base.I32_trunc_sat_f64_u(XZ)
	C3 = *(*int32)(unsafe.Add(a, uint32(dp)))
	if C3 == C1 {
		goto jl
	}
	C4 = *(*int32)(unsafe.Add(a, uint32(dp)+8))
	if C4 != 0 {
		goto jm
	}
jl:
	qz = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = qz
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = qz
r:
	qB = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = qB
	NA = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = NA
	hx = base.I32_wrap_i64(qB)
	if hx == 33 {
		goto jn
	}
	if hx != 6 {
		goto jo
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[480]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[481]))) = 4665131079630323712
bO:
	m.G0 = e + 48
	ND = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[480])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[482]))) = ND
	NE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[481])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[483]))) = NE
	hy = 7648
	hz = 8
	qC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[482])))
	if qC&-129 == 67 {
		goto jp
	}
	ba = 0
s:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = base.F64_convert_i32_s(ba)
	if ba == 0 {
		goto hv
	}
	goto c
hs:
	zF = float64(1)
	goto ht
jm:
	C5 = *(*int32)(unsafe.Add(a, uint32(dp)+4))
	a2 = *(*int64)(unsafe.Add(a, uint32(hw+C5)))
	if a2 == 0 {
		qA = 0
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = qA
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = qA
		goto r
	}
	if !(18444492273895866367 < uint64(a2)) {
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = a2
		goto r
	}
	if a2&4398046511104 != 0 {
		Fn1982(m, e+32, a2)
		a = m.M
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = int64(uint64(a2)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(a2))
	goto r
jo:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[480]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[481]))) = 4665148671816368128
	goto bO
jn:
	NB = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = NB
	NC = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = NC
	Fn1045(m, e+32, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[480]))) = 195
	X0 = *(*float64)(unsafe.Add(a, uint32(e)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[481]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(X0))
	goto bO
jp:
	X1 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[483])))
	dq = base.I32_trunc_sat_f64_u(X1)
	if hy == dq {
		ba = 1
		goto s
	}
	C6 = 0
	dr = *(*int32)(unsafe.Add(a, _consts[40]))
	ds = dr + dq
	C7 = *(*int32)(unsafe.Add(a, uint32(ds)))
	if C7 != hz {
		goto jq
	}
	if qC == 195 {
		goto jr
	}
	C8 = Fn2091(m, hy, dq, hz)
	a = m.M
	ba = C8
	goto s
jq:
	ba = C6
	goto s
jr:
	NF = *(*int64)(unsafe.Add(a, uint32(ds+4)))
	NG = *(*int64)(unsafe.Add(a, uint32(dr)+uint32(_consts[484])))
	NH = *(*int64)(unsafe.Add(a, uint32(ds+4)))
	NI = *(*int64)(unsafe.Add(a, uint32(dr)+uint32(_consts[484])))
	ba = base.B2i32(NF == NG) & base.B2i32(NH == NI)
	goto s
hy:
	Oe = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = Oe
	Of = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = Of
	Og = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = Og
	Oh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = Oh
	Fn2110(m, b+9200, b+3992, 108584, 1253160)
	a = m.M
	Dz = m.ExcPending
	if Dz != 0 {
		goto a
	}
	rc = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[485]))) = rc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[486]))) = rc
	Oi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = Oi
	Oj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = Oj
	bC = b + 3976
	rd = *(*int64)(unsafe.Add(a, uint32(bC)+8))
	re = rd + -1
	if 3 < uint64(re) {
		goto bP
	}
	switch base.I32_wrap_i64(re) {
	default:
	case 1, 2:
		goto bP
	case 3:
		goto js
	}
	rf = *(*int64)(unsafe.Add(a, uint32(bC)))
	if 18444492273895866367 < uint64(rf) {
		goto jt
	}
	rg = rf
ju:
	fZ = rg
bQ:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[487]))) = fZ
	Ok = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = Ok
	Ol = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = Ol
	bD = b + 3960
	ri = *(*int64)(unsafe.Add(a, uint32(bD)+8))
	rj = ri + -1
	if 3 < uint64(rj) {
		goto bR
	}
	switch base.I32_wrap_i64(rj) {
	default:
	case 1, 2:
		goto bR
	case 3:
		goto jv
	}
	rk = *(*int64)(unsafe.Add(a, uint32(bD)))
	if 18444492273895866367 < uint64(rk) {
		goto jw
	}
	rl = rk
jx:
	f0 = rl
bS:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[488]))) = f0
	Om = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = Om
	On = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = On
	bE = b + 3944
	rn = *(*int64)(unsafe.Add(a, uint32(bE)+8))
	ro = rn + -1
	if 3 < uint64(ro) {
		goto bT
	}
	switch base.I32_wrap_i64(ro) {
	default:
	case 1, 2:
		goto bT
	case 3:
		goto jy
	}
	rp = *(*int64)(unsafe.Add(a, uint32(bE)))
	if 18444492273895866367 < uint64(rp) {
		goto jz
	}
	rq = rp
jA:
	f1 = rq
bU:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[489]))) = f1
	Oo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = Oo
	Op = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = Op
	bF = b + 3928
	rs = *(*int64)(unsafe.Add(a, uint32(bF)+8))
	rt = rs + -1
	if 3 < uint64(rt) {
		goto bV
	}
	switch base.I32_wrap_i64(rt) {
	default:
	case 1, 2:
		goto bV
	case 3:
		goto jB
	}
	ru = *(*int64)(unsafe.Add(a, uint32(bF)))
	if 18444492273895866367 < uint64(ru) {
		goto jC
	}
	rv = ru
jD:
	f2 = rv
bW:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[490]))) = f2
	Oq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = Oq
	Or = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = Or
	bG = b + 3912
	rx = *(*int64)(unsafe.Add(a, uint32(bG)+8))
	ry = rx + -1
	if 3 < uint64(ry) {
		goto bX
	}
	switch base.I32_wrap_i64(ry) {
	default:
	case 1, 2:
		goto bX
	case 3:
		goto jE
	}
	rz = *(*int64)(unsafe.Add(a, uint32(bG)))
	if 18444492273895866367 < uint64(rz) {
		goto jF
	}
	rA = rz
jG:
	f3 = rA
bY:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[491]))) = f3
	Os = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = Os
	Ot = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = Ot
	Ou = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	Ov = *(*int64)(unsafe.Add(a, uint32(l2)))
	Ow = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[486])))
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = Ow
	Ox = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[485])))
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = Ox
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = Ov
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = Ou
	Fn1336(m, b+9232, b+3896, b+3880, b+3864, 5, b+7816)
	a = m.M
	DK = m.ExcPending
	if DK != 0 {
		goto a
	}
	goto c
hz:
	Dh = Fn2003(m, hC, hB)
	a = m.M
	u = Dh
	goto hA
Z:
	cx = qH<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(B)) | -2251799813685248
	goto bG
hB:
	if base.F64_ge(B, float64(0)) == 0 {
		goto jH
	}
	if base.F64_lt(B, float64(4.294967296e+09)) != 0 {
		goto Z
	}
jH:
	if base.F64_ge(B, float64(2.251799813685248e+15)) == 0 {
		goto bZ
	}
	if base.F64_lt(B, float64(2.251804108652544e+15)) == 0 {
		goto bZ
	}
	hG = base.I32_trunc_sat_f64_u(base.F64_add(B, float64(-2.251799813685248e+15)))
jI:
	cx = base.I64_extend_i32_u(hG) | -2212217395085312
	goto bG
hC:
	qK = 9221120237041090560
	goto hD
bZ:
	Di = 0
	hE = Fn1981(m, Di, 4)
	a = m.M
	Dj = *(*int32)(unsafe.Add(a, _consts[40]))
	du = hE + Dj
	qL = base.I64_trunc_sat_f64_u(base.F64_abs(B))
	*(*int64)(unsafe.Add(a, uint32(du)+8)) = qL
	*(*int32)(unsafe.Add(a, uint32(du))) = base.F64_lt(B, float64(0))
	if uint64(qL) < 4294967296 {
		goto jJ
	}
	hF = 2
jK:
	*(*int32)(unsafe.Add(a, uint32(du)+4)) = hF
	hG = hE
	goto jI
jJ:
	hF = 1
	goto jK
hE:
	qM = -2243003720663040
	goto hF
aa:
	cy = qN<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(C)) | -2251799813685248
	goto bH
hG:
	if base.F64_ge(C, float64(0)) == 0 {
		goto jL
	}
	if base.F64_lt(C, float64(4.294967296e+09)) != 0 {
		goto aa
	}
jL:
	if base.F64_ge(C, float64(2.251799813685248e+15)) == 0 {
		goto b0
	}
	if base.F64_lt(C, float64(2.251804108652544e+15)) == 0 {
		goto b0
	}
	hL = base.I32_trunc_sat_f64_u(base.F64_add(C, float64(-2.251799813685248e+15)))
jM:
	cy = base.I64_extend_i32_u(hL) | -2212217395085312
	goto bH
hH:
	qQ = 9221120237041090560
	goto hI
b0:
	Dm = 0
	hJ = Fn1981(m, Dm, 4)
	a = m.M
	Dn = *(*int32)(unsafe.Add(a, _consts[40]))
	dv = hJ + Dn
	qR = base.I64_trunc_sat_f64_u(base.F64_abs(C))
	*(*int64)(unsafe.Add(a, uint32(dv)+8)) = qR
	*(*int32)(unsafe.Add(a, uint32(dv))) = base.F64_lt(C, float64(0))
	if uint64(qR) < 4294967296 {
		goto jN
	}
	hK = 2
jO:
	*(*int32)(unsafe.Add(a, uint32(dv)+4)) = hK
	hL = hJ
	goto jM
jN:
	hK = 1
	goto jO
hJ:
	qS = -2243003720663040
	goto hK
ab:
	cz = qT<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(D)) | -2251799813685248
	goto bI
hL:
	if base.F64_ge(D, float64(0)) == 0 {
		goto jP
	}
	if base.F64_lt(D, float64(4.294967296e+09)) != 0 {
		goto ab
	}
jP:
	if base.F64_ge(D, float64(2.251799813685248e+15)) == 0 {
		goto b1
	}
	if base.F64_lt(D, float64(2.251804108652544e+15)) == 0 {
		goto b1
	}
	hQ = base.I32_trunc_sat_f64_u(base.F64_add(D, float64(-2.251799813685248e+15)))
jQ:
	cz = base.I64_extend_i32_u(hQ) | -2212217395085312
	goto bI
hM:
	qW = 9221120237041090560
	goto hN
b1:
	Dp = 0
	hO = Fn1981(m, Dp, 4)
	a = m.M
	Dq = *(*int32)(unsafe.Add(a, _consts[40]))
	dw = hO + Dq
	qX = base.I64_trunc_sat_f64_u(base.F64_abs(D))
	*(*int64)(unsafe.Add(a, uint32(dw)+8)) = qX
	*(*int32)(unsafe.Add(a, uint32(dw))) = base.F64_lt(D, float64(0))
	if uint64(qX) < 4294967296 {
		goto jR
	}
	hP = 2
jS:
	*(*int32)(unsafe.Add(a, uint32(dw)+4)) = hP
	hQ = hO
	goto jQ
jR:
	hP = 1
	goto jS
hO:
	qY = -2243003720663040
	goto hP
ac:
	cA = qZ<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(E)) | -2251799813685248
	goto bJ
hQ:
	if base.F64_ge(E, float64(0)) == 0 {
		goto jT
	}
	if base.F64_lt(E, float64(4.294967296e+09)) != 0 {
		goto ac
	}
jT:
	if base.F64_ge(E, float64(2.251799813685248e+15)) == 0 {
		goto b2
	}
	if base.F64_lt(E, float64(2.251804108652544e+15)) == 0 {
		goto b2
	}
	hV = base.I32_trunc_sat_f64_u(base.F64_add(E, float64(-2.251799813685248e+15)))
jU:
	cA = base.I64_extend_i32_u(hV) | -2212217395085312
	goto bJ
hR:
	q2 = 9221120237041090560
	goto hS
b2:
	Ds = 0
	hT = Fn1981(m, Ds, 4)
	a = m.M
	Dt = *(*int32)(unsafe.Add(a, _consts[40]))
	dx = hT + Dt
	q3 = base.I64_trunc_sat_f64_u(base.F64_abs(E))
	*(*int64)(unsafe.Add(a, uint32(dx)+8)) = q3
	*(*int32)(unsafe.Add(a, uint32(dx))) = base.F64_lt(E, float64(0))
	if uint64(q3) < 4294967296 {
		goto jV
	}
	hU = 2
jW:
	*(*int32)(unsafe.Add(a, uint32(dx)+4)) = hU
	hV = hT
	goto jU
jV:
	hU = 1
	goto jW
hT:
	q4 = -2243003720663040
	goto hU
ad:
	cB = q5<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(F)) | -2251799813685248
	goto bK
hV:
	if base.F64_ge(F, float64(0)) == 0 {
		goto jX
	}
	if base.F64_lt(F, float64(4.294967296e+09)) != 0 {
		goto ad
	}
jX:
	if base.F64_ge(F, float64(2.251799813685248e+15)) == 0 {
		goto b3
	}
	if base.F64_lt(F, float64(2.251804108652544e+15)) == 0 {
		goto b3
	}
	h0 = base.I32_trunc_sat_f64_u(base.F64_add(F, float64(-2.251799813685248e+15)))
jY:
	cB = base.I64_extend_i32_u(h0) | -2212217395085312
	goto bK
hW:
	q8 = 9221120237041090560
	goto hX
b3:
	Dv = 0
	hY = Fn1981(m, Dv, 4)
	a = m.M
	Dw = *(*int32)(unsafe.Add(a, _consts[40]))
	dy = hY + Dw
	q9 = base.I64_trunc_sat_f64_u(base.F64_abs(F))
	*(*int64)(unsafe.Add(a, uint32(dy)+8)) = q9
	*(*int32)(unsafe.Add(a, uint32(dy))) = base.F64_lt(F, float64(0))
	if uint64(q9) < 4294967296 {
		goto jZ
	}
	hZ = 2
j0:
	*(*int32)(unsafe.Add(a, uint32(dy)+4)) = hZ
	h0 = hY
	goto jY
jZ:
	hZ = 1
	goto j0
hY:
	ra = -2243003720663040
	goto hZ
b4:
	fZ = rd<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(zH)) | -2251799813685248
	goto bQ
bP:
	X6 = *(*float64)(unsafe.Add(a, uint32(bC)))
	zH = X6
	goto b4
js:
	aw = *(*float64)(unsafe.Add(a, uint32(bC)))
	if base.F64_ge(aw, float64(0)) == 0 {
		goto j1
	}
	if base.F64_lt(aw, float64(4.294967296e+09)) != 0 {
		zH = aw
		goto b4
	}
j1:
	if base.F64_ge(aw, float64(2.251799813685248e+15)) == 0 {
		goto b5
	}
	if base.F64_lt(aw, float64(2.251804108652544e+15)) == 0 {
		goto b5
	}
	h4 = base.I32_trunc_sat_f64_u(base.F64_add(aw, float64(-2.251799813685248e+15)))
j2:
	fZ = base.I64_extend_i32_u(h4) | -2212217395085312
	goto bQ
jt:
	rg = 9221120237041090560
	goto ju
b5:
	DA = 0
	h2 = Fn1981(m, DA, 4)
	a = m.M
	DB = *(*int32)(unsafe.Add(a, _consts[40]))
	dz = h2 + DB
	rh = base.I64_trunc_sat_f64_u(base.F64_abs(aw))
	*(*int64)(unsafe.Add(a, uint32(dz)+8)) = rh
	*(*int32)(unsafe.Add(a, uint32(dz))) = base.F64_lt(aw, float64(0))
	if uint64(rh) < 4294967296 {
		goto j3
	}
	h3 = 2
j4:
	*(*int32)(unsafe.Add(a, uint32(dz)+4)) = h3
	h4 = h2
	goto j2
j3:
	h3 = 1
	goto j4
b6:
	f0 = ri<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(zI)) | -2251799813685248
	goto bS
bR:
	X7 = *(*float64)(unsafe.Add(a, uint32(bD)))
	zI = X7
	goto b6
jv:
	ax = *(*float64)(unsafe.Add(a, uint32(bD)))
	if base.F64_ge(ax, float64(0)) == 0 {
		goto j5
	}
	if base.F64_lt(ax, float64(4.294967296e+09)) != 0 {
		zI = ax
		goto b6
	}
j5:
	if base.F64_ge(ax, float64(2.251799813685248e+15)) == 0 {
		goto b7
	}
	if base.F64_lt(ax, float64(2.251804108652544e+15)) == 0 {
		goto b7
	}
	h7 = base.I32_trunc_sat_f64_u(base.F64_add(ax, float64(-2.251799813685248e+15)))
j6:
	f0 = base.I64_extend_i32_u(h7) | -2212217395085312
	goto bS
jw:
	rl = 9221120237041090560
	goto jx
b7:
	DC = 0
	h5 = Fn1981(m, DC, 4)
	a = m.M
	DD = *(*int32)(unsafe.Add(a, _consts[40]))
	dA = h5 + DD
	rm = base.I64_trunc_sat_f64_u(base.F64_abs(ax))
	*(*int64)(unsafe.Add(a, uint32(dA)+8)) = rm
	*(*int32)(unsafe.Add(a, uint32(dA))) = base.F64_lt(ax, float64(0))
	if uint64(rm) < 4294967296 {
		goto j7
	}
	h6 = 2
j8:
	*(*int32)(unsafe.Add(a, uint32(dA)+4)) = h6
	h7 = h5
	goto j6
j7:
	h6 = 1
	goto j8
b8:
	f1 = rn<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(zJ)) | -2251799813685248
	goto bU
bT:
	X8 = *(*float64)(unsafe.Add(a, uint32(bE)))
	zJ = X8
	goto b8
jy:
	ay = *(*float64)(unsafe.Add(a, uint32(bE)))
	if base.F64_ge(ay, float64(0)) == 0 {
		goto j9
	}
	if base.F64_lt(ay, float64(4.294967296e+09)) != 0 {
		zJ = ay
		goto b8
	}
j9:
	if base.F64_ge(ay, float64(2.251799813685248e+15)) == 0 {
		goto b9
	}
	if base.F64_lt(ay, float64(2.251804108652544e+15)) == 0 {
		goto b9
	}
	ia = base.I32_trunc_sat_f64_u(base.F64_add(ay, float64(-2.251799813685248e+15)))
ka:
	f1 = base.I64_extend_i32_u(ia) | -2212217395085312
	goto bU
jz:
	rq = 9221120237041090560
	goto jA
b9:
	DE = 0
	h8 = Fn1981(m, DE, 4)
	a = m.M
	DF = *(*int32)(unsafe.Add(a, _consts[40]))
	dB = h8 + DF
	rr = base.I64_trunc_sat_f64_u(base.F64_abs(ay))
	*(*int64)(unsafe.Add(a, uint32(dB)+8)) = rr
	*(*int32)(unsafe.Add(a, uint32(dB))) = base.F64_lt(ay, float64(0))
	if uint64(rr) < 4294967296 {
		goto kb
	}
	h9 = 2
kc:
	*(*int32)(unsafe.Add(a, uint32(dB)+4)) = h9
	ia = h8
	goto ka
kb:
	h9 = 1
	goto kc
ca:
	f2 = rs<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(zK)) | -2251799813685248
	goto bW
bV:
	X9 = *(*float64)(unsafe.Add(a, uint32(bF)))
	zK = X9
	goto ca
jB:
	az = *(*float64)(unsafe.Add(a, uint32(bF)))
	if base.F64_ge(az, float64(0)) == 0 {
		goto kd
	}
	if base.F64_lt(az, float64(4.294967296e+09)) != 0 {
		zK = az
		goto ca
	}
kd:
	if base.F64_ge(az, float64(2.251799813685248e+15)) == 0 {
		goto cb
	}
	if base.F64_lt(az, float64(2.251804108652544e+15)) == 0 {
		goto cb
	}
	id = base.I32_trunc_sat_f64_u(base.F64_add(az, float64(-2.251799813685248e+15)))
ke:
	f2 = base.I64_extend_i32_u(id) | -2212217395085312
	goto bW
jC:
	rv = 9221120237041090560
	goto jD
cb:
	DG = 0
	ib = Fn1981(m, DG, 4)
	a = m.M
	DH = *(*int32)(unsafe.Add(a, _consts[40]))
	dC = ib + DH
	rw = base.I64_trunc_sat_f64_u(base.F64_abs(az))
	*(*int64)(unsafe.Add(a, uint32(dC)+8)) = rw
	*(*int32)(unsafe.Add(a, uint32(dC))) = base.F64_lt(az, float64(0))
	if uint64(rw) < 4294967296 {
		goto kf
	}
	ic = 2
kg:
	*(*int32)(unsafe.Add(a, uint32(dC)+4)) = ic
	id = ib
	goto ke
kf:
	ic = 1
	goto kg
cc:
	f3 = rx<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(zL)) | -2251799813685248
	goto bY
bX:
	Ya = *(*float64)(unsafe.Add(a, uint32(bG)))
	zL = Ya
	goto cc
jE:
	aA = *(*float64)(unsafe.Add(a, uint32(bG)))
	if base.F64_ge(aA, float64(0)) == 0 {
		goto kh
	}
	if base.F64_lt(aA, float64(4.294967296e+09)) != 0 {
		zL = aA
		goto cc
	}
kh:
	if base.F64_ge(aA, float64(2.251799813685248e+15)) == 0 {
		goto cd
	}
	if base.F64_lt(aA, float64(2.251804108652544e+15)) == 0 {
		goto cd
	}
	ih = base.I32_trunc_sat_f64_u(base.F64_add(aA, float64(-2.251799813685248e+15)))
ki:
	f3 = base.I64_extend_i32_u(ih) | -2212217395085312
	goto bY
jF:
	rA = 9221120237041090560
	goto jG
cd:
	DI = 0
	ie = Fn1981(m, DI, 4)
	a = m.M
	DJ = *(*int32)(unsafe.Add(a, _consts[40]))
	dD = ie + DJ
	rB = base.I64_trunc_sat_f64_u(base.F64_abs(aA))
	*(*int64)(unsafe.Add(a, uint32(dD)+8)) = rB
	*(*int32)(unsafe.Add(a, uint32(dD))) = base.F64_lt(aA, float64(0))
	if uint64(rB) < 4294967296 {
		goto kj
	}
	ig = 2
kk:
	*(*int32)(unsafe.Add(a, uint32(dD)+4)) = ig
	ih = ie
	goto ki
kj:
	ig = 1
	goto kk
gO:
	if bc == 6 {
		goto kl
	}
	zM = float64(0)
km:
	gW = zM
	goto gU
gQ:
	DT = *(*int32)(unsafe.Add(a, uint32(dE)+4))
	a3 = *(*int64)(unsafe.Add(a, uint32(ii+DT)))
	if a3 == 0 {
		rI = 0
		*(*int64)(unsafe.Add(a, uint32(f)+40)) = rI
		*(*int64)(unsafe.Add(a, uint32(f)+32)) = rI
		goto o
	}
	if !(18444492273895866367 < uint64(a3)) {
		*(*int64)(unsafe.Add(a, uint32(f)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(f)+32)) = a3
		goto o
	}
	if a3&4398046511104 != 0 {
		Fn1982(m, f+32, a3)
		a = m.M
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = int64(uint64(a3)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(a3))
	goto o
gS:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[141]))) = 4665148671816368128
	goto bA
gR:
	OP = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(f))) = OP
	OQ = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = OQ
	Fn1045(m, f+32, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140]))) = 195
	Yc = *(*float64)(unsafe.Add(a, uint32(f)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[141]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(Yc))
	goto bA
gT:
	Yd = *(*float64)(unsafe.Add(a, uint32(ik)))
	dF = base.I32_trunc_sat_f64_u(Yd)
	if il == dF {
		bl = 1
		goto p
	}
	DU = 0
	dG = *(*int32)(unsafe.Add(a, _consts[40]))
	dH = dG + dF
	DV = *(*int32)(unsafe.Add(a, uint32(dH)))
	if DV != im {
		goto kn
	}
	if rK == 195 {
		goto ko
	}
	DW = Fn2091(m, il, dF, im)
	a = m.M
	bl = DW
	goto p
kn:
	bl = DU
	goto p
ko:
	OT = *(*int64)(unsafe.Add(a, uint32(dH+4)))
	OU = *(*int64)(unsafe.Add(a, uint32(dG)+uint32(_consts[484])))
	OV = *(*int64)(unsafe.Add(a, uint32(dH+4)))
	OW = *(*int64)(unsafe.Add(a, uint32(dG)+uint32(_consts[484])))
	bl = base.B2i32(OT == OU) & base.B2i32(OV == OW)
	goto p
kl:
	zM = float64(1)
	goto km
Q:
	OZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = OZ
	O0 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = O0
	goto gV
gX:
	Pq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = Pq
	Pr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = Pr
	Ps = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = Ps
	Pt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = Pt
	Fn2110(m, b+9200, b+1928, 108584, 1253304)
	a = m.M
	En = m.ExcPending
	if En != 0 {
		goto a
	}
	sm = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[492]))) = sm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[493]))) = sm
	Pu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = Pu
	Pv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = Pv
	bJ = b + 1912
	sn = *(*int64)(unsafe.Add(a, uint32(bJ)+8))
	so = sn + -1
	if 3 < uint64(so) {
		goto ce
	}
	switch base.I32_wrap_i64(so) {
	default:
	case 1, 2:
		goto ce
	case 3:
		goto kp
	}
	sp = *(*int64)(unsafe.Add(a, uint32(bJ)))
	if 18444492273895866367 < uint64(sp) {
		goto kq
	}
	sq = sp
kr:
	f4 = sq
cf:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[494]))) = f4
	Pw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = Pw
	Px = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = Px
	bK = b + 1896
	ss = *(*int64)(unsafe.Add(a, uint32(bK)+8))
	st = ss + -1
	if 3 < uint64(st) {
		goto cg
	}
	switch base.I32_wrap_i64(st) {
	default:
	case 1, 2:
		goto cg
	case 3:
		goto ks
	}
	su = *(*int64)(unsafe.Add(a, uint32(bK)))
	if 18444492273895866367 < uint64(su) {
		goto kt
	}
	sv = su
ku:
	f5 = sv
ch:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[495]))) = f5
	Py = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = Py
	Pz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = Pz
	bL = b + 1880
	sx = *(*int64)(unsafe.Add(a, uint32(bL)+8))
	sy = sx + -1
	if 3 < uint64(sy) {
		goto ci
	}
	switch base.I32_wrap_i64(sy) {
	default:
	case 1, 2:
		goto ci
	case 3:
		goto kv
	}
	sz = *(*int64)(unsafe.Add(a, uint32(bL)))
	if 18444492273895866367 < uint64(sz) {
		goto kw
	}
	sA = sz
kx:
	f6 = sA
cj:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[496]))) = f6
	PA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = PA
	PB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = PB
	bM = b + 1864
	sC = *(*int64)(unsafe.Add(a, uint32(bM)+8))
	sD = sC + -1
	if 3 < uint64(sD) {
		goto ck
	}
	switch base.I32_wrap_i64(sD) {
	default:
	case 1, 2:
		goto ck
	case 3:
		goto ky
	}
	sE = *(*int64)(unsafe.Add(a, uint32(bM)))
	if 18444492273895866367 < uint64(sE) {
		goto kz
	}
	sF = sE
kA:
	f7 = sF
cl:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[497]))) = f7
	PC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = PC
	PD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = PD
	bN = b + 1848
	sH = *(*int64)(unsafe.Add(a, uint32(bN)+8))
	sI = sH + -1
	if 3 < uint64(sI) {
		goto cm
	}
	switch base.I32_wrap_i64(sI) {
	default:
	case 1, 2:
		goto cm
	case 3:
		goto kB
	}
	sJ = *(*int64)(unsafe.Add(a, uint32(bN)))
	if 18444492273895866367 < uint64(sJ) {
		goto kC
	}
	sK = sJ
kD:
	f8 = sK
cn:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[498]))) = f8
	PE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = PE
	PF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = PF
	PG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	PH = *(*int64)(unsafe.Add(a, uint32(l2)))
	PI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = PI
	PJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[492])))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = PJ
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = PH
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = PG
	Fn1336(m, b+9232, b+1832, b+1816, b+1800, 5, b+7680)
	a = m.M
	Ey = m.ExcPending
	if Ey != 0 {
		goto a
	}
	goto c
gY:
	D5 = Fn2003(m, ip, io)
	a = m.M
	v = D5
	goto gZ
R:
	cD = rR<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(G)) | -2251799813685248
	goto bB
g0:
	if base.F64_ge(G, float64(0)) == 0 {
		goto kE
	}
	if base.F64_lt(G, float64(4.294967296e+09)) != 0 {
		goto R
	}
kE:
	if base.F64_ge(G, float64(2.251799813685248e+15)) == 0 {
		goto co
	}
	if base.F64_lt(G, float64(2.251804108652544e+15)) == 0 {
		goto co
	}
	it = base.I32_trunc_sat_f64_u(base.F64_add(G, float64(-2.251799813685248e+15)))
kF:
	cD = base.I64_extend_i32_u(it) | -2212217395085312
	goto bB
g1:
	rU = 9221120237041090560
	goto g2
co:
	D6 = 0
	ir = Fn1981(m, D6, 4)
	a = m.M
	D7 = *(*int32)(unsafe.Add(a, _consts[40]))
	dJ = ir + D7
	rV = base.I64_trunc_sat_f64_u(base.F64_abs(G))
	*(*int64)(unsafe.Add(a, uint32(dJ)+8)) = rV
	*(*int32)(unsafe.Add(a, uint32(dJ))) = base.F64_lt(G, float64(0))
	if uint64(rV) < 4294967296 {
		goto kG
	}
	is = 2
kH:
	*(*int32)(unsafe.Add(a, uint32(dJ)+4)) = is
	it = ir
	goto kF
kG:
	is = 1
	goto kH
g3:
	rW = -2243003720663040
	goto g4
S:
	cE = rX<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(H)) | -2251799813685248
	goto bC
g5:
	if base.F64_ge(H, float64(0)) == 0 {
		goto kI
	}
	if base.F64_lt(H, float64(4.294967296e+09)) != 0 {
		goto S
	}
kI:
	if base.F64_ge(H, float64(2.251799813685248e+15)) == 0 {
		goto cp
	}
	if base.F64_lt(H, float64(2.251804108652544e+15)) == 0 {
		goto cp
	}
	iy = base.I32_trunc_sat_f64_u(base.F64_add(H, float64(-2.251799813685248e+15)))
kJ:
	cE = base.I64_extend_i32_u(iy) | -2212217395085312
	goto bC
g6:
	r0 = 9221120237041090560
	goto g7
cp:
	Ea = 0
	iw = Fn1981(m, Ea, 4)
	a = m.M
	Eb = *(*int32)(unsafe.Add(a, _consts[40]))
	dK = iw + Eb
	r1 = base.I64_trunc_sat_f64_u(base.F64_abs(H))
	*(*int64)(unsafe.Add(a, uint32(dK)+8)) = r1
	*(*int32)(unsafe.Add(a, uint32(dK))) = base.F64_lt(H, float64(0))
	if uint64(r1) < 4294967296 {
		goto kK
	}
	ix = 2
kL:
	*(*int32)(unsafe.Add(a, uint32(dK)+4)) = ix
	iy = iw
	goto kJ
kK:
	ix = 1
	goto kL
g8:
	r2 = -2243003720663040
	goto g9
T:
	cF = r3<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(I)) | -2251799813685248
	goto bD
ha:
	if base.F64_ge(I, float64(0)) == 0 {
		goto kM
	}
	if base.F64_lt(I, float64(4.294967296e+09)) != 0 {
		goto T
	}
kM:
	if base.F64_ge(I, float64(2.251799813685248e+15)) == 0 {
		goto cq
	}
	if base.F64_lt(I, float64(2.251804108652544e+15)) == 0 {
		goto cq
	}
	iD = base.I32_trunc_sat_f64_u(base.F64_add(I, float64(-2.251799813685248e+15)))
kN:
	cF = base.I64_extend_i32_u(iD) | -2212217395085312
	goto bD
hb:
	r6 = 9221120237041090560
	goto hc
cq:
	Ed = 0
	iB = Fn1981(m, Ed, 4)
	a = m.M
	Ee = *(*int32)(unsafe.Add(a, _consts[40]))
	dL = iB + Ee
	r7 = base.I64_trunc_sat_f64_u(base.F64_abs(I))
	*(*int64)(unsafe.Add(a, uint32(dL)+8)) = r7
	*(*int32)(unsafe.Add(a, uint32(dL))) = base.F64_lt(I, float64(0))
	if uint64(r7) < 4294967296 {
		goto kO
	}
	iC = 2
kP:
	*(*int32)(unsafe.Add(a, uint32(dL)+4)) = iC
	iD = iB
	goto kN
kO:
	iC = 1
	goto kP
hd:
	r8 = -2243003720663040
	goto he
U:
	cG = r9<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(J)) | -2251799813685248
	goto bE
hf:
	if base.F64_ge(J, float64(0)) == 0 {
		goto kQ
	}
	if base.F64_lt(J, float64(4.294967296e+09)) != 0 {
		goto U
	}
kQ:
	if base.F64_ge(J, float64(2.251799813685248e+15)) == 0 {
		goto cr
	}
	if base.F64_lt(J, float64(2.251804108652544e+15)) == 0 {
		goto cr
	}
	iI = base.I32_trunc_sat_f64_u(base.F64_add(J, float64(-2.251799813685248e+15)))
kR:
	cG = base.I64_extend_i32_u(iI) | -2212217395085312
	goto bE
hg:
	sc = 9221120237041090560
	goto hh
cr:
	Eg = 0
	iG = Fn1981(m, Eg, 4)
	a = m.M
	Eh = *(*int32)(unsafe.Add(a, _consts[40]))
	dM = iG + Eh
	sd = base.I64_trunc_sat_f64_u(base.F64_abs(J))
	*(*int64)(unsafe.Add(a, uint32(dM)+8)) = sd
	*(*int32)(unsafe.Add(a, uint32(dM))) = base.F64_lt(J, float64(0))
	if uint64(sd) < 4294967296 {
		goto kS
	}
	iH = 2
kT:
	*(*int32)(unsafe.Add(a, uint32(dM)+4)) = iH
	iI = iG
	goto kR
kS:
	iH = 1
	goto kT
hi:
	se = -2243003720663040
	goto hj
V:
	cH = sf<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(K)) | -2251799813685248
	goto bF
hk:
	if base.F64_ge(K, float64(0)) == 0 {
		goto kU
	}
	if base.F64_lt(K, float64(4.294967296e+09)) != 0 {
		goto V
	}
kU:
	if base.F64_ge(K, float64(2.251799813685248e+15)) == 0 {
		goto cs
	}
	if base.F64_lt(K, float64(2.251804108652544e+15)) == 0 {
		goto cs
	}
	iN = base.I32_trunc_sat_f64_u(base.F64_add(K, float64(-2.251799813685248e+15)))
kV:
	cH = base.I64_extend_i32_u(iN) | -2212217395085312
	goto bF
hl:
	si = 9221120237041090560
	goto hm
cs:
	Ej = 0
	iL = Fn1981(m, Ej, 4)
	a = m.M
	Ek = *(*int32)(unsafe.Add(a, _consts[40]))
	dN = iL + Ek
	sj = base.I64_trunc_sat_f64_u(base.F64_abs(K))
	*(*int64)(unsafe.Add(a, uint32(dN)+8)) = sj
	*(*int32)(unsafe.Add(a, uint32(dN))) = base.F64_lt(K, float64(0))
	if uint64(sj) < 4294967296 {
		goto kW
	}
	iM = 2
kX:
	*(*int32)(unsafe.Add(a, uint32(dN)+4)) = iM
	iN = iL
	goto kV
kW:
	iM = 1
	goto kX
hn:
	sk = -2243003720663040
	goto ho
ct:
	f4 = sn<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(zO)) | -2251799813685248
	goto cf
ce:
	Yj = *(*float64)(unsafe.Add(a, uint32(bJ)))
	zO = Yj
	goto ct
kp:
	aB = *(*float64)(unsafe.Add(a, uint32(bJ)))
	if base.F64_ge(aB, float64(0)) == 0 {
		goto kY
	}
	if base.F64_lt(aB, float64(4.294967296e+09)) != 0 {
		zO = aB
		goto ct
	}
kY:
	if base.F64_ge(aB, float64(2.251799813685248e+15)) == 0 {
		goto cu
	}
	if base.F64_lt(aB, float64(2.251804108652544e+15)) == 0 {
		goto cu
	}
	iR = base.I32_trunc_sat_f64_u(base.F64_add(aB, float64(-2.251799813685248e+15)))
kZ:
	f4 = base.I64_extend_i32_u(iR) | -2212217395085312
	goto cf
kq:
	sq = 9221120237041090560
	goto kr
cu:
	Eo = 0
	iP = Fn1981(m, Eo, 4)
	a = m.M
	Ep = *(*int32)(unsafe.Add(a, _consts[40]))
	dO = iP + Ep
	sr = base.I64_trunc_sat_f64_u(base.F64_abs(aB))
	*(*int64)(unsafe.Add(a, uint32(dO)+8)) = sr
	*(*int32)(unsafe.Add(a, uint32(dO))) = base.F64_lt(aB, float64(0))
	if uint64(sr) < 4294967296 {
		goto k0
	}
	iQ = 2
k1:
	*(*int32)(unsafe.Add(a, uint32(dO)+4)) = iQ
	iR = iP
	goto kZ
k0:
	iQ = 1
	goto k1
cv:
	f5 = ss<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(zP)) | -2251799813685248
	goto ch
cg:
	Yk = *(*float64)(unsafe.Add(a, uint32(bK)))
	zP = Yk
	goto cv
ks:
	aC = *(*float64)(unsafe.Add(a, uint32(bK)))
	if base.F64_ge(aC, float64(0)) == 0 {
		goto k2
	}
	if base.F64_lt(aC, float64(4.294967296e+09)) != 0 {
		zP = aC
		goto cv
	}
k2:
	if base.F64_ge(aC, float64(2.251799813685248e+15)) == 0 {
		goto cw
	}
	if base.F64_lt(aC, float64(2.251804108652544e+15)) == 0 {
		goto cw
	}
	iU = base.I32_trunc_sat_f64_u(base.F64_add(aC, float64(-2.251799813685248e+15)))
k3:
	f5 = base.I64_extend_i32_u(iU) | -2212217395085312
	goto ch
kt:
	sv = 9221120237041090560
	goto ku
cw:
	Eq = 0
	iS = Fn1981(m, Eq, 4)
	a = m.M
	Er = *(*int32)(unsafe.Add(a, _consts[40]))
	dP = iS + Er
	sw = base.I64_trunc_sat_f64_u(base.F64_abs(aC))
	*(*int64)(unsafe.Add(a, uint32(dP)+8)) = sw
	*(*int32)(unsafe.Add(a, uint32(dP))) = base.F64_lt(aC, float64(0))
	if uint64(sw) < 4294967296 {
		goto k4
	}
	iT = 2
k5:
	*(*int32)(unsafe.Add(a, uint32(dP)+4)) = iT
	iU = iS
	goto k3
k4:
	iT = 1
	goto k5
cx:
	f6 = sx<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(zQ)) | -2251799813685248
	goto cj
ci:
	Yl = *(*float64)(unsafe.Add(a, uint32(bL)))
	zQ = Yl
	goto cx
kv:
	aD = *(*float64)(unsafe.Add(a, uint32(bL)))
	if base.F64_ge(aD, float64(0)) == 0 {
		goto k6
	}
	if base.F64_lt(aD, float64(4.294967296e+09)) != 0 {
		zQ = aD
		goto cx
	}
k6:
	if base.F64_ge(aD, float64(2.251799813685248e+15)) == 0 {
		goto cy
	}
	if base.F64_lt(aD, float64(2.251804108652544e+15)) == 0 {
		goto cy
	}
	iX = base.I32_trunc_sat_f64_u(base.F64_add(aD, float64(-2.251799813685248e+15)))
k7:
	f6 = base.I64_extend_i32_u(iX) | -2212217395085312
	goto cj
kw:
	sA = 9221120237041090560
	goto kx
cy:
	Es = 0
	iV = Fn1981(m, Es, 4)
	a = m.M
	Et = *(*int32)(unsafe.Add(a, _consts[40]))
	dQ = iV + Et
	sB = base.I64_trunc_sat_f64_u(base.F64_abs(aD))
	*(*int64)(unsafe.Add(a, uint32(dQ)+8)) = sB
	*(*int32)(unsafe.Add(a, uint32(dQ))) = base.F64_lt(aD, float64(0))
	if uint64(sB) < 4294967296 {
		goto k8
	}
	iW = 2
k9:
	*(*int32)(unsafe.Add(a, uint32(dQ)+4)) = iW
	iX = iV
	goto k7
k8:
	iW = 1
	goto k9
cz:
	f7 = sC<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(zR)) | -2251799813685248
	goto cl
ck:
	Ym = *(*float64)(unsafe.Add(a, uint32(bM)))
	zR = Ym
	goto cz
ky:
	aE = *(*float64)(unsafe.Add(a, uint32(bM)))
	if base.F64_ge(aE, float64(0)) == 0 {
		goto la
	}
	if base.F64_lt(aE, float64(4.294967296e+09)) != 0 {
		zR = aE
		goto cz
	}
la:
	if base.F64_ge(aE, float64(2.251799813685248e+15)) == 0 {
		goto cA
	}
	if base.F64_lt(aE, float64(2.251804108652544e+15)) == 0 {
		goto cA
	}
	i0 = base.I32_trunc_sat_f64_u(base.F64_add(aE, float64(-2.251799813685248e+15)))
lb:
	f7 = base.I64_extend_i32_u(i0) | -2212217395085312
	goto cl
kz:
	sF = 9221120237041090560
	goto kA
cA:
	Eu = 0
	iY = Fn1981(m, Eu, 4)
	a = m.M
	Ev = *(*int32)(unsafe.Add(a, _consts[40]))
	dR = iY + Ev
	sG = base.I64_trunc_sat_f64_u(base.F64_abs(aE))
	*(*int64)(unsafe.Add(a, uint32(dR)+8)) = sG
	*(*int32)(unsafe.Add(a, uint32(dR))) = base.F64_lt(aE, float64(0))
	if uint64(sG) < 4294967296 {
		goto lc
	}
	iZ = 2
ld:
	*(*int32)(unsafe.Add(a, uint32(dR)+4)) = iZ
	i0 = iY
	goto lb
lc:
	iZ = 1
	goto ld
cB:
	f8 = sH<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(zS)) | -2251799813685248
	goto cn
cm:
	Yn = *(*float64)(unsafe.Add(a, uint32(bN)))
	zS = Yn
	goto cB
kB:
	aF = *(*float64)(unsafe.Add(a, uint32(bN)))
	if base.F64_ge(aF, float64(0)) == 0 {
		goto le
	}
	if base.F64_lt(aF, float64(4.294967296e+09)) != 0 {
		zS = aF
		goto cB
	}
le:
	if base.F64_ge(aF, float64(2.251799813685248e+15)) == 0 {
		goto cC
	}
	if base.F64_lt(aF, float64(2.251804108652544e+15)) == 0 {
		goto cC
	}
	i3 = base.I32_trunc_sat_f64_u(base.F64_add(aF, float64(-2.251799813685248e+15)))
lf:
	f8 = base.I64_extend_i32_u(i3) | -2212217395085312
	goto cn
kC:
	sK = 9221120237041090560
	goto kD
cC:
	Ew = 0
	i1 = Fn1981(m, Ew, 4)
	a = m.M
	Ex = *(*int32)(unsafe.Add(a, _consts[40]))
	dS = i1 + Ex
	sL = base.I64_trunc_sat_f64_u(base.F64_abs(aF))
	*(*int64)(unsafe.Add(a, uint32(dS)+8)) = sL
	*(*int32)(unsafe.Add(a, uint32(dS))) = base.F64_lt(aF, float64(0))
	if uint64(sL) < 4294967296 {
		goto lg
	}
	i2 = 2
lh:
	*(*int32)(unsafe.Add(a, uint32(dS)+4)) = i2
	i3 = i1
	goto lf
lg:
	i2 = 1
	goto lh
gB:
	ja = base.B2i32(i4 != 6)
	goto gH
gD:
	EE = *(*int32)(unsafe.Add(a, uint32(dT)+4))
	a4 = *(*int64)(unsafe.Add(a, uint32(i5+EE)))
	if a4 == 0 {
		sQ = 0
		*(*int64)(unsafe.Add(a, uint32(g)+40)) = sQ
		*(*int64)(unsafe.Add(a, uint32(g)+32)) = sQ
		goto m
	}
	if !(18444492273895866367 < uint64(a4)) {
		*(*int64)(unsafe.Add(a, uint32(g)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(g)+32)) = a4
		goto m
	}
	if a4&4398046511104 != 0 {
		Fn1982(m, g+32, a4)
		a = m.M
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = int64(uint64(a4)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(a4))
	goto m
gF:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = 4665148671816368128
	goto by
gE:
	PP = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(g))) = PP
	PQ = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = PQ
	Fn1045(m, g+32, g)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = 195
	Yp = *(*float64)(unsafe.Add(a, uint32(g)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(Yp))
	goto by
gG:
	Yq = *(*float64)(unsafe.Add(a, uint32(i7)))
	dU = base.I32_trunc_sat_f64_u(Yq)
	if i8 == dU {
		bm = 1
		goto n
	}
	EF = 0
	dV = *(*int32)(unsafe.Add(a, _consts[40]))
	dW = dV + dU
	EG = *(*int32)(unsafe.Add(a, uint32(dW)))
	if EG != i9 {
		goto li
	}
	if sS == 195 {
		goto lj
	}
	EH = Fn2091(m, i8, dU, i9)
	a = m.M
	bm = EH
	goto n
li:
	bm = EF
	goto n
lj:
	PT = *(*int64)(unsafe.Add(a, uint32(dW+4)))
	PU = *(*int64)(unsafe.Add(a, uint32(dV)+uint32(_consts[484])))
	PV = *(*int64)(unsafe.Add(a, uint32(dW+4)))
	PW = *(*int64)(unsafe.Add(a, uint32(dV)+uint32(_consts[484])))
	bm = base.B2i32(PT == PU) & base.B2i32(PV == PW)
	goto n
gJ:
	zT = float64(1)
	goto gK
bz:
	cI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = cI
	P0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = P0
	if cI == 0 {
		goto bk
	}
	if cI != 7 {
		goto lk
	}
	Ys = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	if base.I32_trunc_sat_f64_u(Ys) == 0 {
		goto bk
	}
lk:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = 37
	gY = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = gY
	q = o + l1
	jb = int32(*(*uint8)(unsafe.Add(a, uint32(q)+640)))
	r = *(*float64)(unsafe.Add(a, uint32(q)+632))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = r
	sV = base.I64_extend_i32_u(jb)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = sV
	EL = base.B2i32(33030144 <= uint32(b+11488))
	if 33030144 <= uint32(b+11488) {
		goto cD
	}
	EM = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(EM-(b+11488)) < 131073 {
		goto cD
	}
	Fn474(m, b+11488)
	a = m.M
	EN = m.ExcPending
	if EN != 0 {
		goto a
	}
cD:
	Yt = *(*float64)(unsafe.Add(a, uint32(q)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[499]))) = Yt
	sW = int64(*(*uint8)(unsafe.Add(a, uint32(q)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[500]))) = sW
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = sW
	P1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[499])))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = P1
	Fn2110(m, b+11456, b+2440, 86240, 1089864)
	a = m.M
	EO = m.ExcPending
	if EO != 0 {
		goto a
	}
	P2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[499])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = P2
	P3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[501])))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = P3
	P4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[502])))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = P4
	P5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[500])))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = P5
	P6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = P6
	P7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = P7
	Fn1300(m, b+9296, b+2424, b+2408, b+2392)
	a = m.M
	EP = m.ExcPending
	if EP != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = gY
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(q)+672)))
	s = *(*float64)(unsafe.Add(a, uint32(q)+664))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = s
	sX = base.I64_extend_i32_u(jc)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = sX
	P8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = P8
	P9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = P9
	Fn364(m, b+9248, l1, b+2376)
	a = m.M
	EQ = m.ExcPending
	if EQ != 0 {
		goto a
	}
	if 33030144 <= uint32(b+11488) {
		goto cE
	}
	ER = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(ER-(b+11488)) < 131073 {
		goto cE
	}
	Fn474(m, b+11488)
	a = m.M
	ES = m.ExcPending
	if ES != 0 {
		goto a
	}
cE:
	Yu = *(*float64)(unsafe.Add(a, uint32(q)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[499]))) = Yu
	sY = int64(*(*uint8)(unsafe.Add(a, uint32(q)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[500]))) = sY
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = sY
	Qa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[499])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = Qa
	Fn2110(m, b+11456, b+2360, 86240, 1089864)
	a = m.M
	ET = m.ExcPending
	if ET != 0 {
		goto a
	}
	Qb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[501])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = Qb
	Qc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[502])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = Qc
	Qd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[499])))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = Qd
	Qe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[500])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = Qe
	Qf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = Qf
	Qg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = Qg
	Fn1300(m, b+9232, b+2344, b+2328, b+2312)
	a = m.M
	EU = m.ExcPending
	if EU != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = gY
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(q)+416)))
	t = *(*float64)(unsafe.Add(a, uint32(q)+408))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = t
	sZ = base.I64_extend_i32_u(jd)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = sZ
	if base.I32_wrap_i64(cI) != 72 {
		goto ll
	}
	je = int32(*(*uint8)(unsafe.Add(a, _consts[148])))
	jf = 72
	jg = int32(*(*uint16)(unsafe.Add(a, uint32(je<<1)+uint32(_consts[120]))))
	dY = je * 12
	bP = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[121])))
	EV = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[122])))
	if uint32(EV) <= uint32(bP) {
		goto lm
	}
	*(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[121]))) = bP + jg
	EW = *(*int32)(unsafe.Add(a, _consts[123]))
	*(*uint8)(unsafe.Add(a, uint32(EW+int32(uint32(bP)>>4)))) = uint8(jf)
	w = bP
ln:
	bQ = o + w
	*(*int64)(unsafe.Add(a, uint32(bQ)+8)) = 5
	*(*int32)(unsafe.Add(a, uint32(bQ)+4)) = w + 16
	*(*int32)(unsafe.Add(a, uint32(bQ))) = 0
	Qh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = Qh
	Qi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = Qi
	jh = b + 2232
	L = *(*float64)(unsafe.Add(a, uint32(jh)))
	s0 = *(*int64)(unsafe.Add(a, uint32(jh)+8))
	s1 = s0 + -1
	if 3 < uint64(s1) {
		goto ae
	}
	switch base.I32_wrap_i64(s1) {
	default:
	case 1, 2:
		goto ae
	case 3:
		goto lo
	}
	s2 = base.I64_reinterpret_f64(L)
	if 18444492273895866367 < uint64(s2) {
		goto lp
	}
	s3 = s2
lq:
	cJ = s3
cF:
	E0 = 0
	E1 = *(*int32)(unsafe.Add(a, _consts[40]))
	jl = E1 + w
	*(*int32)(unsafe.Add(a, uint32(jl))) = 1
	if cJ == 0 {
		goto lr
	}
	s5 = cJ
ls:
	*(*int64)(unsafe.Add(a, uint32(jl+E0)+16)) = s5
	Qj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = Qj
	Qk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = Qk
	jm = b + 2216
	N = *(*float64)(unsafe.Add(a, uint32(jm)))
	s6 = *(*int64)(unsafe.Add(a, uint32(jm)+8))
	s7 = s6 + -1
	if 3 < uint64(s7) {
		goto af
	}
	switch base.I32_wrap_i64(s7) {
	default:
	case 1, 2:
		goto af
	case 3:
		goto lt
	}
	s8 = base.I64_reinterpret_f64(N)
	if 18444492273895866367 < uint64(s8) {
		goto lu
	}
	s9 = s8
lv:
	cK = s9
cG:
	E4 = *(*int32)(unsafe.Add(a, _consts[40]))
	jq = E4 + w
	*(*int32)(unsafe.Add(a, uint32(jq))) = 2
	if cK == 0 {
		goto lw
	}
	tb = cK
lx:
	*(*int64)(unsafe.Add(a, uint32(jq+8)+16)) = tb
	Ql = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = Ql
	Qm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = Qm
	jr = b + 2200
	O = *(*float64)(unsafe.Add(a, uint32(jr)))
	tc = *(*int64)(unsafe.Add(a, uint32(jr)+8))
	td = tc + -1
	if 3 < uint64(td) {
		goto ag
	}
	switch base.I32_wrap_i64(td) {
	default:
	case 1, 2:
		goto ag
	case 3:
		goto ly
	}
	te = base.I64_reinterpret_f64(O)
	if 18444492273895866367 < uint64(te) {
		goto lz
	}
	tf = te
lA:
	cL = tf
cH:
	E7 = *(*int32)(unsafe.Add(a, _consts[40]))
	jv = E7 + w
	*(*int32)(unsafe.Add(a, uint32(jv))) = 3
	if cL == 0 {
		goto lB
	}
	th = cL
lC:
	*(*int64)(unsafe.Add(a, uint32(jv+16)+16)) = th
	Qn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = Qn
	Qo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = Qo
	jw = b + 2184
	P = *(*float64)(unsafe.Add(a, uint32(jw)))
	ti = *(*int64)(unsafe.Add(a, uint32(jw)+8))
	tj = ti + -1
	if 3 < uint64(tj) {
		goto ah
	}
	switch base.I32_wrap_i64(tj) {
	default:
	case 1, 2:
		goto ah
	case 3:
		goto lD
	}
	tk = base.I64_reinterpret_f64(P)
	if 18444492273895866367 < uint64(tk) {
		goto lE
	}
	tl = tk
lF:
	cM = tl
cI:
	Fa = *(*int32)(unsafe.Add(a, _consts[40]))
	jA = Fa + w
	*(*int32)(unsafe.Add(a, uint32(jA))) = 4
	if cM == 0 {
		goto lG
	}
	tn = cM
lH:
	*(*int64)(unsafe.Add(a, uint32(jA+24)+16)) = tn
	Qp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = Qp
	Qq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = Qq
	jB = b + 2168
	Q = *(*float64)(unsafe.Add(a, uint32(jB)))
	to = *(*int64)(unsafe.Add(a, uint32(jB)+8))
	tp = to + -1
	if 3 < uint64(tp) {
		goto ai
	}
	switch base.I32_wrap_i64(tp) {
	default:
	case 1, 2:
		goto ai
	case 3:
		goto lI
	}
	tq = base.I64_reinterpret_f64(Q)
	if 18444492273895866367 < uint64(tq) {
		goto lJ
	}
	tr = tq
lK:
	cN = tr
cJ:
	Fd = *(*int32)(unsafe.Add(a, _consts[40]))
	jF = Fd + w
	*(*int32)(unsafe.Add(a, uint32(jF))) = 5
	if cN == 0 {
		goto lL
	}
	tt = cN
lM:
	*(*int64)(unsafe.Add(a, uint32(jF+32)+16)) = tt
	*(*int32)(unsafe.Add(a, uint32(bQ))) = 5
	tu = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = tu
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = base.F64_convert_i32_u(w)
	Qr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	Qs = *(*int64)(unsafe.Add(a, uint32(l2)))
	Qt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[504])))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = Qt
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = tu
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = Qs
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = Qr
	Fn669(m, b+9184, b+2152, b+2136)
	a = m.M
	Fe = m.ExcPending
	if Fe != 0 {
		goto a
	}
	goto c
gL:
	if sU == 0 {
		goto c
	}
	PY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = PY
	PZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = PZ
	dX = b + 2456
	f9 = *(*int64)(unsafe.Add(a, uint32(dX)+8))
	if f9 != 1 {
		goto lN
	}
	zW = *(*float64)(unsafe.Add(a, uint32(dX)))
	zX = float64(0)
	bO = base.F64_gt(zW, zX) | base.F64_lt(zW, zX)
aj:
	if bO == 0 {
		goto c
	}
	goto bz
lN:
	gX = *(*float64)(unsafe.Add(a, uint32(dX)))
	if f9&-129 == 67 {
		EI = 0
		EJ = *(*int32)(unsafe.Add(a, _consts[40]))
		EK = *(*int32)(unsafe.Add(a, uint32(EJ+base.I32_trunc_sat_f64_u(gX))))
		bO = base.B2i32(EK != EI)
		goto aj
	}
	if f9 == 4 {
		bO = base.F64_ne(gX, float64(0))
		goto aj
	}
	bO = base.B2i32(base.I32_trunc_sat_f64_u(gX) != 0)
	goto aj
ll:
	Qu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = Qu
	Qv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = Qv
	Qw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = Qw
	Qx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = Qx
	Fn2110(m, b+9152, b+2296, 108584, 1253376)
	a = m.M
	Ff = m.ExcPending
	if Ff != 0 {
		goto a
	}
	tv = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = tv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = tv
	switch jb + -1 {
	case 0:
		goto lO
	default:
	case 3:
		goto lP
	}
lQ:
	ga = sV<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(r)) | -2251799813685248
cK:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = ga
	R = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	tz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	tA = tz + -1
	if 3 < uint64(tA) {
		goto ak
	}
	switch base.I32_wrap_i64(tA) {
	default:
	case 1, 2:
		goto ak
	case 3:
		goto lR
	}
	tB = base.I64_reinterpret_f64(R)
	if 18444492273895866367 < uint64(tB) {
		goto lS
	}
	tC = tB
lT:
	gb = tC
cL:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = gb
	switch jc + -1 {
	case 0:
		goto lU
	default:
	case 3:
		goto lV
	}
lW:
	gc = sX<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(s)) | -2251799813685248
cM:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = gc
	S = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	tH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	tI = tH + -1
	if 3 < uint64(tI) {
		goto al
	}
	switch base.I32_wrap_i64(tI) {
	default:
	case 1, 2:
		goto al
	case 3:
		goto lX
	}
	tJ = base.I64_reinterpret_f64(S)
	if 18444492273895866367 < uint64(tJ) {
		goto lY
	}
	tK = tJ
lZ:
	gd = tK
cN:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = gd
	switch jd + -1 {
	case 0:
		goto l0
	default:
	case 3:
		goto l1
	}
l2:
	ge = sZ<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(t)) | -2251799813685248
cO:
	Qy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = Qy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[511]))) = ge
	Qz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = Qz
	QA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	QB = *(*int64)(unsafe.Add(a, uint32(l2)))
	QC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[506])))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = QC
	QD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[505])))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = QD
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = QB
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = QA
	Fn1336(m, b+9184, b+2280, b+2264, b+2248, 5, b+7592)
	a = m.M
	Fq = m.ExcPending
	if Fq != 0 {
		goto a
	}
	goto c
lm:
	EX = Fn2003(m, jg, jf)
	a = m.M
	w = EX
	goto ln
ae:
	cJ = s0<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(L)) | -2251799813685248
	goto cF
lo:
	if base.F64_ge(L, float64(0)) == 0 {
		goto l3
	}
	if base.F64_lt(L, float64(4.294967296e+09)) != 0 {
		goto ae
	}
l3:
	if base.F64_ge(L, float64(2.251799813685248e+15)) == 0 {
		goto cP
	}
	if base.F64_lt(L, float64(2.251804108652544e+15)) == 0 {
		goto cP
	}
	jk = base.I32_trunc_sat_f64_u(base.F64_add(L, float64(-2.251799813685248e+15)))
l4:
	cJ = base.I64_extend_i32_u(jk) | -2212217395085312
	goto cF
lp:
	s3 = 9221120237041090560
	goto lq
cP:
	EY = 0
	ji = Fn1981(m, EY, 4)
	a = m.M
	EZ = *(*int32)(unsafe.Add(a, _consts[40]))
	dZ = ji + EZ
	s4 = base.I64_trunc_sat_f64_u(base.F64_abs(L))
	*(*int64)(unsafe.Add(a, uint32(dZ)+8)) = s4
	*(*int32)(unsafe.Add(a, uint32(dZ))) = base.F64_lt(L, float64(0))
	if uint64(s4) < 4294967296 {
		goto l5
	}
	jj = 2
l6:
	*(*int32)(unsafe.Add(a, uint32(dZ)+4)) = jj
	jk = ji
	goto l4
l5:
	jj = 1
	goto l6
lr:
	s5 = -2243003720663040
	goto ls
af:
	cK = s6<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(N)) | -2251799813685248
	goto cG
lt:
	if base.F64_ge(N, float64(0)) == 0 {
		goto l7
	}
	if base.F64_lt(N, float64(4.294967296e+09)) != 0 {
		goto af
	}
l7:
	if base.F64_ge(N, float64(2.251799813685248e+15)) == 0 {
		goto cQ
	}
	if base.F64_lt(N, float64(2.251804108652544e+15)) == 0 {
		goto cQ
	}
	jp = base.I32_trunc_sat_f64_u(base.F64_add(N, float64(-2.251799813685248e+15)))
l8:
	cK = base.I64_extend_i32_u(jp) | -2212217395085312
	goto cG
lu:
	s9 = 9221120237041090560
	goto lv
cQ:
	E2 = 0
	jn = Fn1981(m, E2, 4)
	a = m.M
	E3 = *(*int32)(unsafe.Add(a, _consts[40]))
	d0 = jn + E3
	ta = base.I64_trunc_sat_f64_u(base.F64_abs(N))
	*(*int64)(unsafe.Add(a, uint32(d0)+8)) = ta
	*(*int32)(unsafe.Add(a, uint32(d0))) = base.F64_lt(N, float64(0))
	if uint64(ta) < 4294967296 {
		goto l9
	}
	jo = 2
ma:
	*(*int32)(unsafe.Add(a, uint32(d0)+4)) = jo
	jp = jn
	goto l8
l9:
	jo = 1
	goto ma
lw:
	tb = -2243003720663040
	goto lx
ag:
	cL = tc<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(O)) | -2251799813685248
	goto cH
ly:
	if base.F64_ge(O, float64(0)) == 0 {
		goto mb
	}
	if base.F64_lt(O, float64(4.294967296e+09)) != 0 {
		goto ag
	}
mb:
	if base.F64_ge(O, float64(2.251799813685248e+15)) == 0 {
		goto cR
	}
	if base.F64_lt(O, float64(2.251804108652544e+15)) == 0 {
		goto cR
	}
	ju = base.I32_trunc_sat_f64_u(base.F64_add(O, float64(-2.251799813685248e+15)))
mc:
	cL = base.I64_extend_i32_u(ju) | -2212217395085312
	goto cH
lz:
	tf = 9221120237041090560
	goto lA
cR:
	E5 = 0
	js = Fn1981(m, E5, 4)
	a = m.M
	E6 = *(*int32)(unsafe.Add(a, _consts[40]))
	d1 = js + E6
	tg = base.I64_trunc_sat_f64_u(base.F64_abs(O))
	*(*int64)(unsafe.Add(a, uint32(d1)+8)) = tg
	*(*int32)(unsafe.Add(a, uint32(d1))) = base.F64_lt(O, float64(0))
	if uint64(tg) < 4294967296 {
		goto md
	}
	jt = 2
me:
	*(*int32)(unsafe.Add(a, uint32(d1)+4)) = jt
	ju = js
	goto mc
md:
	jt = 1
	goto me
lB:
	th = -2243003720663040
	goto lC
ah:
	cM = ti<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(P)) | -2251799813685248
	goto cI
lD:
	if base.F64_ge(P, float64(0)) == 0 {
		goto mf
	}
	if base.F64_lt(P, float64(4.294967296e+09)) != 0 {
		goto ah
	}
mf:
	if base.F64_ge(P, float64(2.251799813685248e+15)) == 0 {
		goto cS
	}
	if base.F64_lt(P, float64(2.251804108652544e+15)) == 0 {
		goto cS
	}
	jz = base.I32_trunc_sat_f64_u(base.F64_add(P, float64(-2.251799813685248e+15)))
mg:
	cM = base.I64_extend_i32_u(jz) | -2212217395085312
	goto cI
lE:
	tl = 9221120237041090560
	goto lF
cS:
	E8 = 0
	jx = Fn1981(m, E8, 4)
	a = m.M
	E9 = *(*int32)(unsafe.Add(a, _consts[40]))
	d2 = jx + E9
	tm = base.I64_trunc_sat_f64_u(base.F64_abs(P))
	*(*int64)(unsafe.Add(a, uint32(d2)+8)) = tm
	*(*int32)(unsafe.Add(a, uint32(d2))) = base.F64_lt(P, float64(0))
	if uint64(tm) < 4294967296 {
		goto mh
	}
	jy = 2
mi:
	*(*int32)(unsafe.Add(a, uint32(d2)+4)) = jy
	jz = jx
	goto mg
mh:
	jy = 1
	goto mi
lG:
	tn = -2243003720663040
	goto lH
ai:
	cN = to<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(Q)) | -2251799813685248
	goto cJ
lI:
	if base.F64_ge(Q, float64(0)) == 0 {
		goto mj
	}
	if base.F64_lt(Q, float64(4.294967296e+09)) != 0 {
		goto ai
	}
mj:
	if base.F64_ge(Q, float64(2.251799813685248e+15)) == 0 {
		goto cT
	}
	if base.F64_lt(Q, float64(2.251804108652544e+15)) == 0 {
		goto cT
	}
	jE = base.I32_trunc_sat_f64_u(base.F64_add(Q, float64(-2.251799813685248e+15)))
mk:
	cN = base.I64_extend_i32_u(jE) | -2212217395085312
	goto cJ
lJ:
	tr = 9221120237041090560
	goto lK
cT:
	Fb = 0
	jC = Fn1981(m, Fb, 4)
	a = m.M
	Fc = *(*int32)(unsafe.Add(a, _consts[40]))
	d3 = jC + Fc
	ts = base.I64_trunc_sat_f64_u(base.F64_abs(Q))
	*(*int64)(unsafe.Add(a, uint32(d3)+8)) = ts
	*(*int32)(unsafe.Add(a, uint32(d3))) = base.F64_lt(Q, float64(0))
	if uint64(ts) < 4294967296 {
		goto ml
	}
	jD = 2
mm:
	*(*int32)(unsafe.Add(a, uint32(d3)+4)) = jD
	jE = jC
	goto mk
ml:
	jD = 1
	goto mm
lL:
	tt = -2243003720663040
	goto lM
lP:
	if base.F64_ge(r, float64(0)) == 0 {
		goto mn
	}
	if base.F64_lt(r, float64(4.294967296e+09)) != 0 {
		goto lQ
	}
mn:
	if base.F64_ge(r, float64(2.251799813685248e+15)) == 0 {
		goto cU
	}
	if base.F64_lt(r, float64(2.251804108652544e+15)) == 0 {
		goto cU
	}
	jI = base.I32_trunc_sat_f64_u(base.F64_add(r, float64(-2.251799813685248e+15)))
mo:
	ga = base.I64_extend_i32_u(jI) | -2212217395085312
	goto cK
lO:
	tw = base.I64_reinterpret_f64(r)
	if 18444492273895866367 < uint64(tw) {
		goto mp
	}
	tx = tw
mq:
	ga = tx
	goto cK
mp:
	tx = 9221120237041090560
	goto mq
cU:
	Fg = 0
	jG = Fn1981(m, Fg, 4)
	a = m.M
	Fh = *(*int32)(unsafe.Add(a, _consts[40]))
	d4 = jG + Fh
	ty = base.I64_trunc_sat_f64_u(base.F64_abs(r))
	*(*int64)(unsafe.Add(a, uint32(d4)+8)) = ty
	*(*int32)(unsafe.Add(a, uint32(d4))) = base.F64_lt(r, float64(0))
	if uint64(ty) < 4294967296 {
		goto mr
	}
	jH = 2
ms:
	*(*int32)(unsafe.Add(a, uint32(d4)+4)) = jH
	jI = jG
	goto mo
mr:
	jH = 1
	goto ms
ak:
	gb = tz<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(R)) | -2251799813685248
	goto cL
lR:
	if base.F64_ge(R, float64(0)) == 0 {
		goto mt
	}
	if base.F64_lt(R, float64(4.294967296e+09)) != 0 {
		goto ak
	}
mt:
	if base.F64_ge(R, float64(2.251799813685248e+15)) == 0 {
		goto cV
	}
	if base.F64_lt(R, float64(2.251804108652544e+15)) == 0 {
		goto cV
	}
	jL = base.I32_trunc_sat_f64_u(base.F64_add(R, float64(-2.251799813685248e+15)))
mu:
	gb = base.I64_extend_i32_u(jL) | -2212217395085312
	goto cL
lS:
	tC = 9221120237041090560
	goto lT
cV:
	Fi = 0
	jJ = Fn1981(m, Fi, 4)
	a = m.M
	Fj = *(*int32)(unsafe.Add(a, _consts[40]))
	d5 = jJ + Fj
	tD = base.I64_trunc_sat_f64_u(base.F64_abs(R))
	*(*int64)(unsafe.Add(a, uint32(d5)+8)) = tD
	*(*int32)(unsafe.Add(a, uint32(d5))) = base.F64_lt(R, float64(0))
	if uint64(tD) < 4294967296 {
		goto mv
	}
	jK = 2
mw:
	*(*int32)(unsafe.Add(a, uint32(d5)+4)) = jK
	jL = jJ
	goto mu
mv:
	jK = 1
	goto mw
lV:
	if base.F64_ge(s, float64(0)) == 0 {
		goto mx
	}
	if base.F64_lt(s, float64(4.294967296e+09)) != 0 {
		goto lW
	}
mx:
	if base.F64_ge(s, float64(2.251799813685248e+15)) == 0 {
		goto cW
	}
	if base.F64_lt(s, float64(2.251804108652544e+15)) == 0 {
		goto cW
	}
	jO = base.I32_trunc_sat_f64_u(base.F64_add(s, float64(-2.251799813685248e+15)))
my:
	gc = base.I64_extend_i32_u(jO) | -2212217395085312
	goto cM
lU:
	tE = base.I64_reinterpret_f64(s)
	if 18444492273895866367 < uint64(tE) {
		goto mz
	}
	tF = tE
mA:
	gc = tF
	goto cM
mz:
	tF = 9221120237041090560
	goto mA
cW:
	Fk = 0
	jM = Fn1981(m, Fk, 4)
	a = m.M
	Fl = *(*int32)(unsafe.Add(a, _consts[40]))
	d6 = jM + Fl
	tG = base.I64_trunc_sat_f64_u(base.F64_abs(s))
	*(*int64)(unsafe.Add(a, uint32(d6)+8)) = tG
	*(*int32)(unsafe.Add(a, uint32(d6))) = base.F64_lt(s, float64(0))
	if uint64(tG) < 4294967296 {
		goto mB
	}
	jN = 2
mC:
	*(*int32)(unsafe.Add(a, uint32(d6)+4)) = jN
	jO = jM
	goto my
mB:
	jN = 1
	goto mC
al:
	gd = tH<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(S)) | -2251799813685248
	goto cN
lX:
	if base.F64_ge(S, float64(0)) == 0 {
		goto mD
	}
	if base.F64_lt(S, float64(4.294967296e+09)) != 0 {
		goto al
	}
mD:
	if base.F64_ge(S, float64(2.251799813685248e+15)) == 0 {
		goto cX
	}
	if base.F64_lt(S, float64(2.251804108652544e+15)) == 0 {
		goto cX
	}
	jR = base.I32_trunc_sat_f64_u(base.F64_add(S, float64(-2.251799813685248e+15)))
mE:
	gd = base.I64_extend_i32_u(jR) | -2212217395085312
	goto cN
lY:
	tK = 9221120237041090560
	goto lZ
cX:
	Fm = 0
	jP = Fn1981(m, Fm, 4)
	a = m.M
	Fn = *(*int32)(unsafe.Add(a, _consts[40]))
	d7 = jP + Fn
	tL = base.I64_trunc_sat_f64_u(base.F64_abs(S))
	*(*int64)(unsafe.Add(a, uint32(d7)+8)) = tL
	*(*int32)(unsafe.Add(a, uint32(d7))) = base.F64_lt(S, float64(0))
	if uint64(tL) < 4294967296 {
		goto mF
	}
	jQ = 2
mG:
	*(*int32)(unsafe.Add(a, uint32(d7)+4)) = jQ
	jR = jP
	goto mE
mF:
	jQ = 1
	goto mG
l1:
	if base.F64_ge(t, float64(0)) == 0 {
		goto mH
	}
	if base.F64_lt(t, float64(4.294967296e+09)) != 0 {
		goto l2
	}
mH:
	if base.F64_ge(t, float64(2.251799813685248e+15)) == 0 {
		goto cY
	}
	if base.F64_lt(t, float64(2.251804108652544e+15)) == 0 {
		goto cY
	}
	jU = base.I32_trunc_sat_f64_u(base.F64_add(t, float64(-2.251799813685248e+15)))
mI:
	ge = base.I64_extend_i32_u(jU) | -2212217395085312
	goto cO
l0:
	tM = base.I64_reinterpret_f64(t)
	if 18444492273895866367 < uint64(tM) {
		goto mJ
	}
	tN = tM
mK:
	ge = tN
	goto cO
mJ:
	tN = 9221120237041090560
	goto mK
cY:
	Fo = 0
	jS = Fn1981(m, Fo, 4)
	a = m.M
	Fp = *(*int32)(unsafe.Add(a, _consts[40]))
	d8 = jS + Fp
	tO = base.I64_trunc_sat_f64_u(base.F64_abs(t))
	*(*int64)(unsafe.Add(a, uint32(d8)+8)) = tO
	*(*int32)(unsafe.Add(a, uint32(d8))) = base.F64_lt(t, float64(0))
	if uint64(tO) < 4294967296 {
		goto mL
	}
	jT = 2
mM:
	*(*int32)(unsafe.Add(a, uint32(d8)+4)) = jT
	jU = jS
	goto mI
mL:
	jT = 1
	goto mM
bv:
	jV = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if jV != 33 {
		goto mN
	}
	QJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = QJ
	QK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = QK
	Fv = 0
	Fw = m.G0
	h = Fw - 48
	m.G0 = h
	jW = *(*int32)(unsafe.Add(a, _consts[40]))
	Yv = *(*float64)(unsafe.Add(a, uint32(b+1256)))
	ea = jW + base.I32_trunc_sat_f64_u(Yv)
	Fx = *(*int32)(unsafe.Add(a, uint32(ea)))
	if Fx == Fv {
		goto mO
	}
	Fy = *(*int32)(unsafe.Add(a, uint32(ea)+8))
	if Fy != 0 {
		goto mP
	}
mO:
	tR = 0
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = tR
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = tR
t:
	tT = *(*int64)(unsafe.Add(a, uint32(h)+40))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = tT
	QL = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = QL
	jX = base.I32_wrap_i64(tT)
	if jX == 33 {
		goto mQ
	}
	if jX != 6 {
		goto mR
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[512]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[513]))) = 4665131079630323712
cZ:
	m.G0 = h + 48
	QO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[512])))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = QO
	QP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[513])))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = QP
	jY = b + 1240
	jZ = 7648
	j0 = 8
	tU = *(*int64)(unsafe.Add(a, uint32(jY)+8))
	if tU&-129 == 67 {
		goto mS
	}
	bn = 0
u:
	j1 = base.B2i32(bn == 0)
mT:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = base.F64_convert_i32_u(j1)
	tV = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = tV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = tV
	QU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = QU
	goto O
gx:
	if gf == 0 {
		goto O
	}
	QH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = QH
	QI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = QI
	d9 = b + 1272
	gg = *(*int64)(unsafe.Add(a, uint32(d9)+8))
	if gg != 1 {
		goto mU
	}
	z0 = *(*float64)(unsafe.Add(a, uint32(d9)))
	z1 = float64(0)
	bR = base.F64_gt(z0, z1) | base.F64_lt(z0, z1)
am:
	if bR == 0 {
		goto O
	}
	goto bv
mU:
	gZ = *(*float64)(unsafe.Add(a, uint32(d9)))
	if gg&-129 == 67 {
		Fs = 0
		Ft = *(*int32)(unsafe.Add(a, _consts[40]))
		Fu = *(*int32)(unsafe.Add(a, uint32(Ft+base.I32_trunc_sat_f64_u(gZ))))
		bR = base.B2i32(Fu != Fs)
		goto am
	}
	if gg == 4 {
		bR = base.F64_ne(gZ, float64(0))
		goto am
	}
	bR = base.B2i32(base.I32_trunc_sat_f64_u(gZ) != 0)
	goto am
mN:
	j1 = base.B2i32(jV != 6)
	goto mT
mP:
	Fz = *(*int32)(unsafe.Add(a, uint32(ea)+4))
	a5 = *(*int64)(unsafe.Add(a, uint32(jW+Fz)))
	if a5 == 0 {
		tS = 0
		*(*int64)(unsafe.Add(a, uint32(h)+40)) = tS
		*(*int64)(unsafe.Add(a, uint32(h)+32)) = tS
		goto t
	}
	if !(18444492273895866367 < uint64(a5)) {
		*(*int64)(unsafe.Add(a, uint32(h)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(h)+32)) = a5
		goto t
	}
	if a5&4398046511104 != 0 {
		Fn1982(m, h+32, a5)
		a = m.M
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = int64(uint64(a5)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(a5))
	goto t
mR:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[512]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[513]))) = 4665148671816368128
	goto cZ
mQ:
	QM = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(h))) = QM
	QN = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = QN
	Fn1045(m, h+32, h)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[512]))) = 195
	Yw = *(*float64)(unsafe.Add(a, uint32(h)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[513]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(Yw))
	goto cZ
mS:
	Yx = *(*float64)(unsafe.Add(a, uint32(jY)))
	eb = base.I32_trunc_sat_f64_u(Yx)
	if jZ == eb {
		bn = 1
		goto u
	}
	FA = 0
	ec = *(*int32)(unsafe.Add(a, _consts[40]))
	ed = ec + eb
	FB = *(*int32)(unsafe.Add(a, uint32(ed)))
	if FB != j0 {
		goto mV
	}
	if tU == 195 {
		goto mW
	}
	FC = Fn2091(m, jZ, eb, j0)
	a = m.M
	bn = FC
	goto u
mV:
	bn = FA
	goto u
mW:
	QQ = *(*int64)(unsafe.Add(a, uint32(ed+4)))
	QR = *(*int64)(unsafe.Add(a, uint32(ec)+uint32(_consts[484])))
	QS = *(*int64)(unsafe.Add(a, uint32(ed+4)))
	QT = *(*int64)(unsafe.Add(a, uint32(ec)+uint32(_consts[484])))
	bn = base.B2i32(QQ == QR) & base.B2i32(QS == QT)
	goto u
bw:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = 2
	FG = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if FG != 5 {
		goto mX
	}
	z6 = float64(0)
mY:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = z6
	goto P
gy:
	if gh == 0 {
		goto P
	}
	QW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = QW
	QX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = QX
	ee = b + 1224
	gi = *(*int64)(unsafe.Add(a, uint32(ee)+8))
	if gi != 1 {
		goto mZ
	}
	z4 = *(*float64)(unsafe.Add(a, uint32(ee)))
	z5 = float64(0)
	bS = base.F64_gt(z4, z5) | base.F64_lt(z4, z5)
an:
	if bS == 0 {
		goto P
	}
	goto bw
mZ:
	g0 = *(*float64)(unsafe.Add(a, uint32(ee)))
	if gi&-129 == 67 {
		FD = 0
		FE = *(*int32)(unsafe.Add(a, _consts[40]))
		FF = *(*int32)(unsafe.Add(a, uint32(FE+base.I32_trunc_sat_f64_u(g0))))
		bS = base.B2i32(FF != FD)
		goto an
	}
	if gi == 4 {
		bS = base.F64_ne(g0, float64(0))
		goto an
	}
	bS = base.B2i32(base.I32_trunc_sat_f64_u(g0) != 0)
	goto an
mX:
	z6 = float64(1)
	goto mY
bx:
	cO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = cO
	Q0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = Q0
	if cO == 0 {
		goto bj
	}
	if cO != 7 {
		goto m0
	}
	Yy = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	if base.I32_trunc_sat_f64_u(Yy) == 0 {
		goto bj
	}
m0:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = 37
	Ab = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = Ab
	be = o + l1
	Q1 = int64(*(*uint8)(unsafe.Add(a, uint32(be)+640)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = Q1
	Yz = *(*float64)(unsafe.Add(a, uint32(be)+632))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = Yz
	if 33030144 <= uint32(b+11488) {
		goto c0
	}
	FK = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(FK-(b+11488)) < 131073 {
		goto c0
	}
	Fn474(m, b+11488)
	a = m.M
	FL = m.ExcPending
	if FL != 0 {
		goto a
	}
c0:
	YA = *(*float64)(unsafe.Add(a, uint32(be)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[499]))) = YA
	tX = int64(*(*uint8)(unsafe.Add(a, uint32(be)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[500]))) = tX
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = tX
	Q2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[499])))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = Q2
	Fn2110(m, b+11456, b+1192, 86240, 1089864)
	a = m.M
	FM = m.ExcPending
	if FM != 0 {
		goto a
	}
	Q3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[499])))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = Q3
	Q4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[501])))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = Q4
	Q5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[502])))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = Q5
	Q6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[500])))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = Q6
	Q7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = Q7
	Q8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = Q8
	Fn1300(m, b+7560, b+1176, b+1160, b+1144)
	a = m.M
	FN = m.ExcPending
	if FN != 0 {
		goto a
	}
	Q9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[514])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = Q9
	Ra = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[515])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = Ra
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = Ab
	Rb = int64(*(*uint8)(unsafe.Add(a, uint32(be)+656)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = Rb
	YB = *(*float64)(unsafe.Add(a, uint32(be)+648))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = YB
	if base.I32_wrap_i64(cO) != 72 {
		goto m1
	}
	j2 = int32(*(*uint8)(unsafe.Add(a, _consts[119])))
	j3 = 72
	j4 = int32(*(*uint16)(unsafe.Add(a, uint32(j2<<1)+uint32(_consts[120]))))
	eg = j2 * 12
	bU = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[121])))
	FO = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[122])))
	if uint32(FO) <= uint32(bU) {
		goto m2
	}
	*(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[121]))) = bU + j4
	FP = *(*int32)(unsafe.Add(a, _consts[123]))
	*(*uint8)(unsafe.Add(a, uint32(FP+int32(uint32(bU)>>4)))) = uint8(j3)
	a0 = bU
m3:
	bV = o + a0
	tY = 3
	*(*int64)(unsafe.Add(a, uint32(bV)+8)) = tY
	*(*int32)(unsafe.Add(a, uint32(bV)+4)) = a0 + 16
	*(*int32)(unsafe.Add(a, uint32(bV))) = 0
	Rc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = Rc
	Rd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = Rd
	j5 = b + 1032
	T = *(*float64)(unsafe.Add(a, uint32(j5)))
	tZ = *(*int64)(unsafe.Add(a, uint32(j5)+8))
	t0 = tZ + -1
	if uint64(tY) < uint64(t0) {
		goto ao
	}
	switch base.I32_wrap_i64(t0) {
	default:
	case 1, 2:
		goto ao
	case 3:
		goto m4
	}
	t1 = base.I64_reinterpret_f64(T)
	if 18444492273895866367 < uint64(t1) {
		goto m5
	}
	t2 = t1
m6:
	cP = t2
c1:
	FT = 0
	FU = *(*int32)(unsafe.Add(a, _consts[40]))
	j9 = FU + a0
	*(*int32)(unsafe.Add(a, uint32(j9))) = 1
	if cP == 0 {
		goto m7
	}
	t4 = cP
m8:
	*(*int64)(unsafe.Add(a, uint32(j9+FT)+16)) = t4
	Re = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = Re
	Rf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = Rf
	ka = b + 1016
	U = *(*float64)(unsafe.Add(a, uint32(ka)))
	t5 = *(*int64)(unsafe.Add(a, uint32(ka)+8))
	t6 = t5 + -1
	if 3 < uint64(t6) {
		goto ap
	}
	switch base.I32_wrap_i64(t6) {
	default:
	case 1, 2:
		goto ap
	case 3:
		goto m9
	}
	t7 = base.I64_reinterpret_f64(U)
	if 18444492273895866367 < uint64(t7) {
		goto na
	}
	t8 = t7
nb:
	cQ = t8
c2:
	FX = *(*int32)(unsafe.Add(a, _consts[40]))
	ke = FX + a0
	*(*int32)(unsafe.Add(a, uint32(ke))) = 2
	if cQ == 0 {
		goto nc
	}
	ua = cQ
nd:
	*(*int64)(unsafe.Add(a, uint32(ke+8)+16)) = ua
	Rg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = Rg
	Rh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = Rh
	kf = b + 1000
	V = *(*float64)(unsafe.Add(a, uint32(kf)))
	ub = *(*int64)(unsafe.Add(a, uint32(kf)+8))
	uc = ub + -1
	if 3 < uint64(uc) {
		goto aq
	}
	switch base.I32_wrap_i64(uc) {
	default:
	case 1, 2:
		goto aq
	case 3:
		goto ne
	}
	ud = base.I64_reinterpret_f64(V)
	if 18444492273895866367 < uint64(ud) {
		goto nf
	}
	ue = ud
ng:
	cR = ue
c3:
	F0 = *(*int32)(unsafe.Add(a, _consts[40]))
	kj = F0 + a0
	*(*int32)(unsafe.Add(a, uint32(kj))) = 3
	if cR == 0 {
		goto nh
	}
	ug = cR
ni:
	*(*int64)(unsafe.Add(a, uint32(kj+16)+16)) = ug
	*(*int32)(unsafe.Add(a, uint32(bV))) = 3
	uh = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[516]))) = uh
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[517]))) = base.F64_convert_i32_u(a0)
	Ri = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	Rj = *(*int64)(unsafe.Add(a, uint32(l2)))
	Rk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[517])))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = Rk
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = uh
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = Rj
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = Ri
	Fn669(m, b+11488, b+984, b+968)
	a = m.M
	F1 = m.ExcPending
	if F1 != 0 {
		goto a
	}
	goto c
gz:
	if tW == 0 {
		goto c
	}
	QY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = QY
	QZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = QZ
	ef = b + 1208
	gj = *(*int64)(unsafe.Add(a, uint32(ef)+8))
	if gj != 1 {
		goto nj
	}
	z9 = *(*float64)(unsafe.Add(a, uint32(ef)))
	Aa = float64(0)
	bT = base.F64_gt(z9, Aa) | base.F64_lt(z9, Aa)
ar:
	if bT == 0 {
		goto c
	}
	goto bx
nj:
	g1 = *(*float64)(unsafe.Add(a, uint32(ef)))
	if gj&-129 == 67 {
		FH = 0
		FI = *(*int32)(unsafe.Add(a, _consts[40]))
		FJ = *(*int32)(unsafe.Add(a, uint32(FI+base.I32_trunc_sat_f64_u(g1))))
		bT = base.B2i32(FJ != FH)
		goto ar
	}
	if gj == 4 {
		bT = base.F64_ne(g1, float64(0))
		goto ar
	}
	bT = base.B2i32(base.I32_trunc_sat_f64_u(g1) != 0)
	goto ar
m1:
	Rl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = Rl
	Rm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = Rm
	Rn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = Rn
	Ro = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = Ro
	Fn2110(m, b+9152, b+1128, 108584, 1253448)
	a = m.M
	F2 = m.ExcPending
	if F2 != 0 {
		goto a
	}
	Rp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = Rp
	Rq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = Rq
	Rr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	Rs = *(*int64)(unsafe.Add(a, uint32(l2)))
	Rt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = Rt
	Ru = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = Ru
	Rv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = Rv
	Rw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = Rw
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = Rs
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = Rr
	Rx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = Rx
	Ry = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = Ry
	Fn1939(m, b+11488, b+1112, b+1096, b+1080, b+1064, b+1048)
	a = m.M
	F3 = m.ExcPending
	if F3 != 0 {
		goto a
	}
	goto c
m2:
	FQ = Fn2003(m, j4, j3)
	a = m.M
	a0 = FQ
	goto m3
ao:
	cP = tZ<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(T)) | -2251799813685248
	goto c1
m4:
	if base.F64_ge(T, float64(0)) == 0 {
		goto nk
	}
	if base.F64_lt(T, float64(4.294967296e+09)) != 0 {
		goto ao
	}
nk:
	if base.F64_ge(T, float64(2.251799813685248e+15)) == 0 {
		goto c4
	}
	if base.F64_lt(T, float64(2.251804108652544e+15)) == 0 {
		goto c4
	}
	j8 = base.I32_trunc_sat_f64_u(base.F64_add(T, float64(-2.251799813685248e+15)))
nl:
	cP = base.I64_extend_i32_u(j8) | -2212217395085312
	goto c1
m5:
	t2 = 9221120237041090560
	goto m6
c4:
	FR = 0
	j6 = Fn1981(m, FR, 4)
	a = m.M
	FS = *(*int32)(unsafe.Add(a, _consts[40]))
	eh = j6 + FS
	t3 = base.I64_trunc_sat_f64_u(base.F64_abs(T))
	*(*int64)(unsafe.Add(a, uint32(eh)+8)) = t3
	*(*int32)(unsafe.Add(a, uint32(eh))) = base.F64_lt(T, float64(0))
	if uint64(t3) < 4294967296 {
		goto nm
	}
	j7 = 2
nn:
	*(*int32)(unsafe.Add(a, uint32(eh)+4)) = j7
	j8 = j6
	goto nl
nm:
	j7 = 1
	goto nn
m7:
	t4 = -2243003720663040
	goto m8
ap:
	cQ = t5<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(U)) | -2251799813685248
	goto c2
m9:
	if base.F64_ge(U, float64(0)) == 0 {
		goto no
	}
	if base.F64_lt(U, float64(4.294967296e+09)) != 0 {
		goto ap
	}
no:
	if base.F64_ge(U, float64(2.251799813685248e+15)) == 0 {
		goto c5
	}
	if base.F64_lt(U, float64(2.251804108652544e+15)) == 0 {
		goto c5
	}
	kd = base.I32_trunc_sat_f64_u(base.F64_add(U, float64(-2.251799813685248e+15)))
np:
	cQ = base.I64_extend_i32_u(kd) | -2212217395085312
	goto c2
na:
	t8 = 9221120237041090560
	goto nb
c5:
	FV = 0
	kb = Fn1981(m, FV, 4)
	a = m.M
	FW = *(*int32)(unsafe.Add(a, _consts[40]))
	ei = kb + FW
	t9 = base.I64_trunc_sat_f64_u(base.F64_abs(U))
	*(*int64)(unsafe.Add(a, uint32(ei)+8)) = t9
	*(*int32)(unsafe.Add(a, uint32(ei))) = base.F64_lt(U, float64(0))
	if uint64(t9) < 4294967296 {
		goto nq
	}
	kc = 2
nr:
	*(*int32)(unsafe.Add(a, uint32(ei)+4)) = kc
	kd = kb
	goto np
nq:
	kc = 1
	goto nr
nc:
	ua = -2243003720663040
	goto nd
aq:
	cR = ub<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(V)) | -2251799813685248
	goto c3
ne:
	if base.F64_ge(V, float64(0)) == 0 {
		goto ns
	}
	if base.F64_lt(V, float64(4.294967296e+09)) != 0 {
		goto aq
	}
ns:
	if base.F64_ge(V, float64(2.251799813685248e+15)) == 0 {
		goto c6
	}
	if base.F64_lt(V, float64(2.251804108652544e+15)) == 0 {
		goto c6
	}
	ki = base.I32_trunc_sat_f64_u(base.F64_add(V, float64(-2.251799813685248e+15)))
nt:
	cR = base.I64_extend_i32_u(ki) | -2212217395085312
	goto c3
nf:
	ue = 9221120237041090560
	goto ng
c6:
	FY = 0
	kg = Fn1981(m, FY, 4)
	a = m.M
	FZ = *(*int32)(unsafe.Add(a, _consts[40]))
	ej = kg + FZ
	uf = base.I64_trunc_sat_f64_u(base.F64_abs(V))
	*(*int64)(unsafe.Add(a, uint32(ej)+8)) = uf
	*(*int32)(unsafe.Add(a, uint32(ej))) = base.F64_lt(V, float64(0))
	if uint64(uf) < 4294967296 {
		goto nu
	}
	kh = 2
nv:
	*(*int32)(unsafe.Add(a, uint32(ej)+4)) = kh
	ki = kg
	goto nt
nu:
	kh = 1
	goto nv
nh:
	ug = -2243003720663040
	goto ni
gb:
	uH = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[518]))) = uH
	uI = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[519]))) = uI
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = uI
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = uH
	Sa = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = Sa
	Sb = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = Sb
	bp = b + 3208
	bg = b + 3192
	Go = m.G0
	av = Go - 32
	m.G0 = av
	uJ = *(*int64)(unsafe.Add(a, uint32(bp)+8))
	if uJ != 1 {
		goto nw
	}
	Sc = *(*int64)(unsafe.Add(a, uint32(bg)+8))
	YJ = *(*float64)(unsafe.Add(a, uint32(bp)))
	YK = *(*float64)(unsafe.Add(a, uint32(bg)))
	bq = base.B2i32(Sc == 1) & base.F64_eq(YJ, YK)
as:
	m.G0 = av + 32
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = 2
	if bq != 0 {
		goto nx
	}
	Ac = float64(1)
ny:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Ac
	if bq != 0 {
		goto nz
	}
	kG = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if kG != 33 {
		goto nA
	}
	Sh = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = Sh
	Si = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = Si
	Gq = 0
	Gr = m.G0
	i = Gr - 48
	m.G0 = i
	kH = *(*int32)(unsafe.Add(a, _consts[40]))
	YN = *(*float64)(unsafe.Add(a, uint32(b+3176)))
	eo = kH + base.I32_trunc_sat_f64_u(YN)
	Gs = *(*int32)(unsafe.Add(a, uint32(eo)))
	if Gs == Gq {
		goto nB
	}
	Gt = *(*int32)(unsafe.Add(a, uint32(eo)+8))
	if Gt != 0 {
		goto nC
	}
nB:
	uK = 0
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = uK
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = uK
v:
	uM = *(*int64)(unsafe.Add(a, uint32(i)+40))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = uM
	Sj = *(*int64)(unsafe.Add(a, uint32(i)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = Sj
	kI = base.I32_wrap_i64(uM)
	if kI == 33 {
		goto nD
	}
	if kI != 6 {
		goto nE
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[520]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[521]))) = 4665131079630323712
c7:
	m.G0 = i + 48
	Sm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[520])))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = Sm
	Sn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[521])))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = Sn
	kJ = b + 3160
	kK = 7648
	kL = 8
	uN = *(*int64)(unsafe.Add(a, uint32(kJ)+8))
	if uN&-129 == 67 {
		goto nF
	}
	br = 0
w:
	kM = base.B2i32(br == 0)
nG:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = base.F64_convert_i32_u(kM)
	uO = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = uO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = uO
	Ss = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Ss
nz:
	gk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = gk
	St = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = St
	if 1 < uint64(gk+-1) {
		goto nH
	}
	Ad = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	Ae = float64(0)
	if base.F64_gt(Ad, Ae)|base.F64_lt(Ad, Ae) == 1 {
		goto c8
	}
at:
	gm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = gm
	Sw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = Sw
	if 1 < uint64(gm+-1) {
		goto nI
	}
	Ai = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	Aj = float64(0)
	if base.F64_gt(Ai, Aj)|base.F64_lt(Ai, Aj) == 1 {
		goto c9
	}
	goto c
ga:
	kk = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	kl = base.I32_wrap_i64(um)
	if kl&-129 != 67 {
		goto nJ
	}
	if kk&-129 == 67 {
		RE = *(*int64)(unsafe.Add(a, uint32(bo)+8))
		*(*int64)(unsafe.Add(a, uint32(au)+24)) = RE
		RF = *(*int64)(unsafe.Add(a, uint32(bo)))
		*(*int64)(unsafe.Add(a, uint32(au)+16)) = RF
		RG = *(*int64)(unsafe.Add(a, uint32(bf)))
		*(*int64)(unsafe.Add(a, uint32(au))) = RG
		RH = *(*int64)(unsafe.Add(a, uint32(bf)+8))
		*(*int64)(unsafe.Add(a, uint32(au)+8)) = RH
		F6 = Fn2093(m, au+16, au)
		a = m.M
		bW = F6
		goto K
	}
nJ:
	if kl != kk {
		bW = 0
		goto K
	}
	YE = *(*float64)(unsafe.Add(a, uint32(bo)))
	YF = *(*float64)(unsafe.Add(a, uint32(bf)))
	bW = base.B2i32(base.I32_trunc_sat_f64_u(YE) == base.I32_trunc_sat_f64_u(YF))
	goto K
gd:
	RW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = RW
	RX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = RX
	RY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = RY
	RZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = RZ
	Fn2110(m, b+9152, b+3384, 108584, 1253520)
	a = m.M
	Gm = m.ExcPending
	if Gm != 0 {
		goto a
	}
	R0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = R0
	R1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = R1
	R2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	R3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	R4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = R4
	R5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = R5
	R6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = R6
	R7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = R7
	R8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = R8
	R9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = R9
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = R3
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = R2
	Fn1939(m, b+9280, b+3368, b+3352, b+3336, b+3320, b+3304)
	a = m.M
	Gn = m.ExcPending
	if Gn != 0 {
		goto a
	}
	goto c
ge:
	Ga = Fn2003(m, ko, kn)
	a = m.M
	a1 = Ga
	goto gf
L:
	cT = uo<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(W)) | -2251799813685248
	goto bs
gg:
	if base.F64_ge(W, float64(0)) == 0 {
		goto nK
	}
	if base.F64_lt(W, float64(4.294967296e+09)) != 0 {
		goto L
	}
nK:
	if base.F64_ge(W, float64(2.251799813685248e+15)) == 0 {
		goto da
	}
	if base.F64_lt(W, float64(2.251804108652544e+15)) == 0 {
		goto da
	}
	ks = base.I32_trunc_sat_f64_u(base.F64_add(W, float64(-2.251799813685248e+15)))
nL:
	cT = base.I64_extend_i32_u(ks) | -2212217395085312
	goto bs
gh:
	ur = 9221120237041090560
	goto gi
da:
	Gb = 0
	kq = Fn1981(m, Gb, 4)
	a = m.M
	Gc = *(*int32)(unsafe.Add(a, _consts[40]))
	el = kq + Gc
	us = base.I64_trunc_sat_f64_u(base.F64_abs(W))
	*(*int64)(unsafe.Add(a, uint32(el)+8)) = us
	*(*int32)(unsafe.Add(a, uint32(el))) = base.F64_lt(W, float64(0))
	if uint64(us) < 4294967296 {
		goto nM
	}
	kr = 2
nN:
	*(*int32)(unsafe.Add(a, uint32(el)+4)) = kr
	ks = kq
	goto nL
nM:
	kr = 1
	goto nN
gj:
	ut = -2243003720663040
	goto gk
M:
	cU = uu<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(X)) | -2251799813685248
	goto bt
gl:
	if base.F64_ge(X, float64(0)) == 0 {
		goto nO
	}
	if base.F64_lt(X, float64(4.294967296e+09)) != 0 {
		goto M
	}
nO:
	if base.F64_ge(X, float64(2.251799813685248e+15)) == 0 {
		goto db
	}
	if base.F64_lt(X, float64(2.251804108652544e+15)) == 0 {
		goto db
	}
	kx = base.I32_trunc_sat_f64_u(base.F64_add(X, float64(-2.251799813685248e+15)))
nP:
	cU = base.I64_extend_i32_u(kx) | -2212217395085312
	goto bt
gm:
	ux = 9221120237041090560
	goto gn
db:
	Gf = 0
	kv = Fn1981(m, Gf, 4)
	a = m.M
	Gg = *(*int32)(unsafe.Add(a, _consts[40]))
	em = kv + Gg
	uy = base.I64_trunc_sat_f64_u(base.F64_abs(X))
	*(*int64)(unsafe.Add(a, uint32(em)+8)) = uy
	*(*int32)(unsafe.Add(a, uint32(em))) = base.F64_lt(X, float64(0))
	if uint64(uy) < 4294967296 {
		goto nQ
	}
	kw = 2
nR:
	*(*int32)(unsafe.Add(a, uint32(em)+4)) = kw
	kx = kv
	goto nP
nQ:
	kw = 1
	goto nR
gp:
	uz = -2243003720663040
	goto gq
N:
	cV = uA<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(Y)) | -2251799813685248
	goto bu
gr:
	if base.F64_ge(Y, float64(0)) == 0 {
		goto nS
	}
	if base.F64_lt(Y, float64(4.294967296e+09)) != 0 {
		goto N
	}
nS:
	if base.F64_ge(Y, float64(2.251799813685248e+15)) == 0 {
		goto dc
	}
	if base.F64_lt(Y, float64(2.251804108652544e+15)) == 0 {
		goto dc
	}
	kC = base.I32_trunc_sat_f64_u(base.F64_add(Y, float64(-2.251799813685248e+15)))
nT:
	cV = base.I64_extend_i32_u(kC) | -2212217395085312
	goto bu
gs:
	uD = 9221120237041090560
	goto gt
dc:
	Gi = 0
	kA = Fn1981(m, Gi, 4)
	a = m.M
	Gj = *(*int32)(unsafe.Add(a, _consts[40]))
	en = kA + Gj
	uE = base.I64_trunc_sat_f64_u(base.F64_abs(Y))
	*(*int64)(unsafe.Add(a, uint32(en)+8)) = uE
	*(*int32)(unsafe.Add(a, uint32(en))) = base.F64_lt(Y, float64(0))
	if uint64(uE) < 4294967296 {
		goto nU
	}
	kB = 2
nV:
	*(*int32)(unsafe.Add(a, uint32(en)+4)) = kB
	kC = kA
	goto nT
nU:
	kB = 1
	goto nV
gu:
	uF = -2243003720663040
	goto gv
nw:
	kE = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	kF = base.I32_wrap_i64(uJ)
	if kF&-129 != 67 {
		goto nW
	}
	if kE&-129 == 67 {
		Sd = *(*int64)(unsafe.Add(a, uint32(bp)+8))
		*(*int64)(unsafe.Add(a, uint32(av)+24)) = Sd
		Se = *(*int64)(unsafe.Add(a, uint32(bp)))
		*(*int64)(unsafe.Add(a, uint32(av)+16)) = Se
		Sf = *(*int64)(unsafe.Add(a, uint32(bg)))
		*(*int64)(unsafe.Add(a, uint32(av))) = Sf
		Sg = *(*int64)(unsafe.Add(a, uint32(bg)+8))
		*(*int64)(unsafe.Add(a, uint32(av)+8)) = Sg
		Gp = Fn2093(m, av+16, av)
		a = m.M
		bq = Gp
		goto as
	}
nW:
	if kF != kE {
		bq = 0
		goto as
	}
	YL = *(*float64)(unsafe.Add(a, uint32(bp)))
	YM = *(*float64)(unsafe.Add(a, uint32(bg)))
	bq = base.B2i32(base.I32_trunc_sat_f64_u(YL) == base.I32_trunc_sat_f64_u(YM))
	goto as
nx:
	Ac = float64(0)
	goto ny
nA:
	kM = base.B2i32(kG != 6)
	goto nG
nC:
	Gu = *(*int32)(unsafe.Add(a, uint32(eo)+4))
	a6 = *(*int64)(unsafe.Add(a, uint32(kH+Gu)))
	if a6 == 0 {
		uL = 0
		*(*int64)(unsafe.Add(a, uint32(i)+40)) = uL
		*(*int64)(unsafe.Add(a, uint32(i)+32)) = uL
		goto v
	}
	if !(18444492273895866367 < uint64(a6)) {
		*(*int64)(unsafe.Add(a, uint32(i)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(i)+32)) = a6
		goto v
	}
	if a6&4398046511104 != 0 {
		Fn1982(m, i+32, a6)
		a = m.M
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = int64(uint64(a6)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(a6))
	goto v
nE:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[520]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[521]))) = 4665148671816368128
	goto c7
nD:
	Sk = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(i))) = Sk
	Sl = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = Sl
	Fn1045(m, i+32, i)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[520]))) = 195
	YO = *(*float64)(unsafe.Add(a, uint32(i)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[521]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(YO))
	goto c7
nF:
	YP = *(*float64)(unsafe.Add(a, uint32(kJ)))
	ep = base.I32_trunc_sat_f64_u(YP)
	if kK == ep {
		br = 1
		goto w
	}
	Gv = 0
	eq = *(*int32)(unsafe.Add(a, _consts[40]))
	er = eq + ep
	Gw = *(*int32)(unsafe.Add(a, uint32(er)))
	if Gw != kL {
		goto nX
	}
	if uN == 195 {
		goto nY
	}
	Gx = Fn2091(m, kK, ep, kL)
	a = m.M
	br = Gx
	goto w
nX:
	br = Gv
	goto w
nY:
	So = *(*int64)(unsafe.Add(a, uint32(er+4)))
	Sp = *(*int64)(unsafe.Add(a, uint32(eq)+uint32(_consts[484])))
	Sq = *(*int64)(unsafe.Add(a, uint32(er+4)))
	Sr = *(*int64)(unsafe.Add(a, uint32(eq)+uint32(_consts[484])))
	br = base.B2i32(So == Sp) & base.B2i32(Sq == Sr)
	goto w
c8:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = 2
	GB = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if GB != 5 {
		goto nZ
	}
	Ah = float64(0)
n0:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = Ah
	goto at
nH:
	if gk == 0 {
		goto at
	}
	Su = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = Su
	Sv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = Sv
	es = b + 3144
	gl = *(*int64)(unsafe.Add(a, uint32(es)+8))
	if gl != 1 {
		goto n1
	}
	Af = *(*float64)(unsafe.Add(a, uint32(es)))
	Ag = float64(0)
	b0 = base.F64_gt(Af, Ag) | base.F64_lt(Af, Ag)
au:
	if b0 == 0 {
		goto at
	}
	goto c8
n1:
	g2 = *(*float64)(unsafe.Add(a, uint32(es)))
	if gl&-129 == 67 {
		Gy = 0
		Gz = *(*int32)(unsafe.Add(a, _consts[40]))
		GA = *(*int32)(unsafe.Add(a, uint32(Gz+base.I32_trunc_sat_f64_u(g2))))
		b0 = base.B2i32(GA != Gy)
		goto au
	}
	if gl == 4 {
		b0 = base.F64_ne(g2, float64(0))
		goto au
	}
	b0 = base.B2i32(base.I32_trunc_sat_f64_u(g2) != 0)
	goto au
nZ:
	Ah = float64(1)
	goto n0
c9:
	cW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = cW
	Sz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = Sz
	if cW == 0 {
		goto bh
	}
	if cW != 7 {
		goto n2
	}
	YQ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	if base.I32_trunc_sat_f64_u(YQ) == 0 {
		goto bh
	}
n2:
	bh = o + l1
	SA = int64(*(*uint8)(unsafe.Add(a, uint32(bh)+640)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = SA
	YR = *(*float64)(unsafe.Add(a, uint32(bh)+632))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = YR
	SB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = SB
	SC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = SC
	Fn224(m, b+9280, l1, b+3112)
	a = m.M
	GF = m.ExcPending
	if GF != 0 {
		goto a
	}
	SD = int64(*(*uint8)(unsafe.Add(a, uint32(bh)+672)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = SD
	YS = *(*float64)(unsafe.Add(a, uint32(bh)+664))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = YS
	SE = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = SE
	SF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = SF
	Fn364(m, b+9232, l1, b+3096)
	a = m.M
	GG = m.ExcPending
	if GG != 0 {
		goto a
	}
	SG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = SG
	SH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = SH
	Fn224(m, b+9216, l1, b+3080)
	a = m.M
	GH = m.ExcPending
	if GH != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = base.F64_convert_i32_u(l1)
	SI = int64(*(*uint8)(unsafe.Add(a, uint32(bh)+416)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = SI
	YT = *(*float64)(unsafe.Add(a, uint32(bh)+408))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = YT
	if base.I32_wrap_i64(cW) != 72 {
		goto n3
	}
	kN = int32(*(*uint8)(unsafe.Add(a, _consts[148])))
	kO = 72
	kP = int32(*(*uint16)(unsafe.Add(a, uint32(kN<<1)+uint32(_consts[120]))))
	eu = kN * 12
	b2 = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[121])))
	GI = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[122])))
	if uint32(GI) <= uint32(b2) {
		goto n4
	}
	*(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[121]))) = b2 + kP
	GJ = *(*int32)(unsafe.Add(a, _consts[123]))
	*(*uint8)(unsafe.Add(a, uint32(GJ+int32(uint32(b2)>>4)))) = uint8(kO)
	x = b2
n5:
	b3 = o + x
	*(*int64)(unsafe.Add(a, uint32(b3)+8)) = 5
	*(*int32)(unsafe.Add(a, uint32(b3)+4)) = x + 16
	*(*int32)(unsafe.Add(a, uint32(b3))) = 0
	SJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = SJ
	SK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = SK
	kQ = b + 2920
	Z = *(*float64)(unsafe.Add(a, uint32(kQ)))
	uP = *(*int64)(unsafe.Add(a, uint32(kQ)+8))
	uQ = uP + -1
	if 3 < uint64(uQ) {
		goto av
	}
	switch base.I32_wrap_i64(uQ) {
	default:
	case 1, 2:
		goto av
	case 3:
		goto n6
	}
	uR = base.I64_reinterpret_f64(Z)
	if 18444492273895866367 < uint64(uR) {
		goto n7
	}
	uS = uR
n8:
	cX = uS
dd:
	GN = 0
	GO = *(*int32)(unsafe.Add(a, _consts[40]))
	kU = GO + x
	*(*int32)(unsafe.Add(a, uint32(kU))) = 1
	if cX == 0 {
		goto n9
	}
	uU = cX
oa:
	*(*int64)(unsafe.Add(a, uint32(kU+GN)+16)) = uU
	SL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = SL
	SM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = SM
	kV = b + 2904
	aa = *(*float64)(unsafe.Add(a, uint32(kV)))
	uV = *(*int64)(unsafe.Add(a, uint32(kV)+8))
	uW = uV + -1
	if 3 < uint64(uW) {
		goto aw
	}
	switch base.I32_wrap_i64(uW) {
	default:
	case 1, 2:
		goto aw
	case 3:
		goto ob
	}
	uX = base.I64_reinterpret_f64(aa)
	if 18444492273895866367 < uint64(uX) {
		goto oc
	}
	uY = uX
od:
	cY = uY
de:
	GR = *(*int32)(unsafe.Add(a, _consts[40]))
	kZ = GR + x
	*(*int32)(unsafe.Add(a, uint32(kZ))) = 2
	if cY == 0 {
		goto oe
	}
	u0 = cY
of:
	*(*int64)(unsafe.Add(a, uint32(kZ+8)+16)) = u0
	SN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = SN
	SO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = SO
	k0 = b + 2888
	ab = *(*float64)(unsafe.Add(a, uint32(k0)))
	u1 = *(*int64)(unsafe.Add(a, uint32(k0)+8))
	u2 = u1 + -1
	if 3 < uint64(u2) {
		goto ax
	}
	switch base.I32_wrap_i64(u2) {
	default:
	case 1, 2:
		goto ax
	case 3:
		goto og
	}
	u3 = base.I64_reinterpret_f64(ab)
	if 18444492273895866367 < uint64(u3) {
		goto oh
	}
	u4 = u3
oi:
	cZ = u4
df:
	GU = *(*int32)(unsafe.Add(a, _consts[40]))
	k4 = GU + x
	*(*int32)(unsafe.Add(a, uint32(k4))) = 3
	if cZ == 0 {
		goto oj
	}
	u6 = cZ
ok:
	*(*int64)(unsafe.Add(a, uint32(k4+16)+16)) = u6
	SP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = SP
	SQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = SQ
	k5 = b + 2872
	ac = *(*float64)(unsafe.Add(a, uint32(k5)))
	u7 = *(*int64)(unsafe.Add(a, uint32(k5)+8))
	u8 = u7 + -1
	if 3 < uint64(u8) {
		goto ay
	}
	switch base.I32_wrap_i64(u8) {
	default:
	case 1, 2:
		goto ay
	case 3:
		goto ol
	}
	u9 = base.I64_reinterpret_f64(ac)
	if 18444492273895866367 < uint64(u9) {
		goto om
	}
	va = u9
on:
	c0 = va
dg:
	GX = *(*int32)(unsafe.Add(a, _consts[40]))
	k9 = GX + x
	*(*int32)(unsafe.Add(a, uint32(k9))) = 4
	if c0 == 0 {
		goto oo
	}
	vc = c0
op:
	*(*int64)(unsafe.Add(a, uint32(k9+24)+16)) = vc
	SR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = SR
	SS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = SS
	la = b + 2856
	ad = *(*float64)(unsafe.Add(a, uint32(la)))
	vd = *(*int64)(unsafe.Add(a, uint32(la)+8))
	ve = vd + -1
	if 3 < uint64(ve) {
		goto az
	}
	switch base.I32_wrap_i64(ve) {
	default:
	case 1, 2:
		goto az
	case 3:
		goto oq
	}
	vf = base.I64_reinterpret_f64(ad)
	if 18444492273895866367 < uint64(vf) {
		goto or
	}
	vg = vf
os:
	c1 = vg
dh:
	G1 = *(*int32)(unsafe.Add(a, _consts[40]))
	le = G1 + x
	*(*int32)(unsafe.Add(a, uint32(le))) = 5
	if c1 == 0 {
		goto ot
	}
	vi = c1
ou:
	*(*int64)(unsafe.Add(a, uint32(le+32)+16)) = vi
	*(*int32)(unsafe.Add(a, uint32(b3))) = 5
	vj = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[522]))) = vj
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[523]))) = base.F64_convert_i32_u(x)
	ST = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	SU = *(*int64)(unsafe.Add(a, uint32(l2)))
	SV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[523])))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = SV
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = vj
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = SU
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = ST
	Fn669(m, b+9168, b+2840, b+2824)
	a = m.M
	G2 = m.ExcPending
	if G2 != 0 {
		goto a
	}
ov:
	Ti = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = Ti
	Tj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = Tj
	goto c
nI:
	if gm == 0 {
		goto c
	}
	Sx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = Sx
	Sy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = Sy
	et = b + 3128
	gn = *(*int64)(unsafe.Add(a, uint32(et)+8))
	if gn != 1 {
		goto ow
	}
	Ak = *(*float64)(unsafe.Add(a, uint32(et)))
	Al = float64(0)
	b1 = base.F64_gt(Ak, Al) | base.F64_lt(Ak, Al)
aA:
	if b1 == 0 {
		goto c
	}
	goto c9
ow:
	g3 = *(*float64)(unsafe.Add(a, uint32(et)))
	if gn&-129 == 67 {
		GC = 0
		GD = *(*int32)(unsafe.Add(a, _consts[40]))
		GE = *(*int32)(unsafe.Add(a, uint32(GD+base.I32_trunc_sat_f64_u(g3))))
		b1 = base.B2i32(GE != GC)
		goto aA
	}
	if gn == 4 {
		b1 = base.F64_ne(g3, float64(0))
		goto aA
	}
	b1 = base.B2i32(base.I32_trunc_sat_f64_u(g3) != 0)
	goto aA
n3:
	SW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = SW
	SX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = SX
	SY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = SY
	SZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = SZ
	Fn2110(m, b+9120, b+3064, 108584, 1253592)
	a = m.M
	G3 = m.ExcPending
	if G3 != 0 {
		goto a
	}
	vk = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[524]))) = vk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[525]))) = vk
	S0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = S0
	S1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = S1
	S2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = S2
	S3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = S3
	b4 = b + 3048
	vl = *(*int64)(unsafe.Add(a, uint32(b4)+8))
	vm = vl + -1
	if 3 < uint64(vm) {
		goto di
	}
	switch base.I32_wrap_i64(vm) {
	default:
	case 1, 2:
		goto di
	case 3:
		goto ox
	}
	vn = *(*int64)(unsafe.Add(a, uint32(b4)))
	if 18444492273895866367 < uint64(vn) {
		goto oy
	}
	vo = vn
oz:
	gp = vo
dj:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[526]))) = gp
	S4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = S4
	S5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = S5
	b5 = b + 3032
	vq = *(*int64)(unsafe.Add(a, uint32(b5)+8))
	vr = vq + -1
	if 3 < uint64(vr) {
		goto dk
	}
	switch base.I32_wrap_i64(vr) {
	default:
	case 1, 2:
		goto dk
	case 3:
		goto oA
	}
	vs = *(*int64)(unsafe.Add(a, uint32(b5)))
	if 18444492273895866367 < uint64(vs) {
		goto oB
	}
	vt = vs
oC:
	gq = vt
dl:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[527]))) = gq
	S6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = S6
	S7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = S7
	b6 = b + 3016
	vv = *(*int64)(unsafe.Add(a, uint32(b6)+8))
	vw = vv + -1
	if 3 < uint64(vw) {
		goto dm
	}
	switch base.I32_wrap_i64(vw) {
	default:
	case 1, 2:
		goto dm
	case 3:
		goto oD
	}
	vx = *(*int64)(unsafe.Add(a, uint32(b6)))
	if 18444492273895866367 < uint64(vx) {
		goto oE
	}
	vy = vx
oF:
	gr = vy
dn:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[528]))) = gr
	S8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = S8
	S9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = S9
	b7 = b + 3000
	vA = *(*int64)(unsafe.Add(a, uint32(b7)+8))
	vB = vA + -1
	if 3 < uint64(vB) {
		goto do
	}
	switch base.I32_wrap_i64(vB) {
	default:
	case 1, 2:
		goto do
	case 3:
		goto oG
	}
	vC = *(*int64)(unsafe.Add(a, uint32(b7)))
	if 18444492273895866367 < uint64(vC) {
		goto oH
	}
	vD = vC
oI:
	gs = vD
dp:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[529]))) = gs
	Ta = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = Ta
	Tb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = Tb
	b8 = b + 2984
	vF = *(*int64)(unsafe.Add(a, uint32(b8)+8))
	vG = vF + -1
	if 3 < uint64(vG) {
		goto dq
	}
	switch base.I32_wrap_i64(vG) {
	default:
	case 1, 2:
		goto dq
	case 3:
		goto oJ
	}
	vH = *(*int64)(unsafe.Add(a, uint32(b8)))
	if 18444492273895866367 < uint64(vH) {
		goto oK
	}
	vI = vH
oL:
	gt = vI
dr:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[530]))) = gt
	Tc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = Tc
	Td = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = Td
	Te = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	Tf = *(*int64)(unsafe.Add(a, uint32(l2)))
	Tg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[524])))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = Tg
	Th = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[525])))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = Th
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = Tf
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = Te
	Fn1336(m, b+9168, b+2968, b+2952, b+2936, 5, b+7408)
	a = m.M
	He = m.ExcPending
	if He != 0 {
		goto a
	}
	goto ov
n4:
	GK = Fn2003(m, kP, kO)
	a = m.M
	x = GK
	goto n5
av:
	cX = uP<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(Z)) | -2251799813685248
	goto dd
n6:
	if base.F64_ge(Z, float64(0)) == 0 {
		goto oM
	}
	if base.F64_lt(Z, float64(4.294967296e+09)) != 0 {
		goto av
	}
oM:
	if base.F64_ge(Z, float64(2.251799813685248e+15)) == 0 {
		goto ds
	}
	if base.F64_lt(Z, float64(2.251804108652544e+15)) == 0 {
		goto ds
	}
	kT = base.I32_trunc_sat_f64_u(base.F64_add(Z, float64(-2.251799813685248e+15)))
oN:
	cX = base.I64_extend_i32_u(kT) | -2212217395085312
	goto dd
n7:
	uS = 9221120237041090560
	goto n8
ds:
	GL = 0
	kR = Fn1981(m, GL, 4)
	a = m.M
	GM = *(*int32)(unsafe.Add(a, _consts[40]))
	ev = kR + GM
	uT = base.I64_trunc_sat_f64_u(base.F64_abs(Z))
	*(*int64)(unsafe.Add(a, uint32(ev)+8)) = uT
	*(*int32)(unsafe.Add(a, uint32(ev))) = base.F64_lt(Z, float64(0))
	if uint64(uT) < 4294967296 {
		goto oO
	}
	kS = 2
oP:
	*(*int32)(unsafe.Add(a, uint32(ev)+4)) = kS
	kT = kR
	goto oN
oO:
	kS = 1
	goto oP
n9:
	uU = -2243003720663040
	goto oa
aw:
	cY = uV<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(aa)) | -2251799813685248
	goto de
ob:
	if base.F64_ge(aa, float64(0)) == 0 {
		goto oQ
	}
	if base.F64_lt(aa, float64(4.294967296e+09)) != 0 {
		goto aw
	}
oQ:
	if base.F64_ge(aa, float64(2.251799813685248e+15)) == 0 {
		goto dt
	}
	if base.F64_lt(aa, float64(2.251804108652544e+15)) == 0 {
		goto dt
	}
	kY = base.I32_trunc_sat_f64_u(base.F64_add(aa, float64(-2.251799813685248e+15)))
oR:
	cY = base.I64_extend_i32_u(kY) | -2212217395085312
	goto de
oc:
	uY = 9221120237041090560
	goto od
dt:
	GP = 0
	kW = Fn1981(m, GP, 4)
	a = m.M
	GQ = *(*int32)(unsafe.Add(a, _consts[40]))
	ew = kW + GQ
	uZ = base.I64_trunc_sat_f64_u(base.F64_abs(aa))
	*(*int64)(unsafe.Add(a, uint32(ew)+8)) = uZ
	*(*int32)(unsafe.Add(a, uint32(ew))) = base.F64_lt(aa, float64(0))
	if uint64(uZ) < 4294967296 {
		goto oS
	}
	kX = 2
oT:
	*(*int32)(unsafe.Add(a, uint32(ew)+4)) = kX
	kY = kW
	goto oR
oS:
	kX = 1
	goto oT
oe:
	u0 = -2243003720663040
	goto of
ax:
	cZ = u1<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(ab)) | -2251799813685248
	goto df
og:
	if base.F64_ge(ab, float64(0)) == 0 {
		goto oU
	}
	if base.F64_lt(ab, float64(4.294967296e+09)) != 0 {
		goto ax
	}
oU:
	if base.F64_ge(ab, float64(2.251799813685248e+15)) == 0 {
		goto du
	}
	if base.F64_lt(ab, float64(2.251804108652544e+15)) == 0 {
		goto du
	}
	k3 = base.I32_trunc_sat_f64_u(base.F64_add(ab, float64(-2.251799813685248e+15)))
oV:
	cZ = base.I64_extend_i32_u(k3) | -2212217395085312
	goto df
oh:
	u4 = 9221120237041090560
	goto oi
du:
	GS = 0
	k1 = Fn1981(m, GS, 4)
	a = m.M
	GT = *(*int32)(unsafe.Add(a, _consts[40]))
	ex = k1 + GT
	u5 = base.I64_trunc_sat_f64_u(base.F64_abs(ab))
	*(*int64)(unsafe.Add(a, uint32(ex)+8)) = u5
	*(*int32)(unsafe.Add(a, uint32(ex))) = base.F64_lt(ab, float64(0))
	if uint64(u5) < 4294967296 {
		goto oW
	}
	k2 = 2
oX:
	*(*int32)(unsafe.Add(a, uint32(ex)+4)) = k2
	k3 = k1
	goto oV
oW:
	k2 = 1
	goto oX
oj:
	u6 = -2243003720663040
	goto ok
ay:
	c0 = u7<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(ac)) | -2251799813685248
	goto dg
ol:
	if base.F64_ge(ac, float64(0)) == 0 {
		goto oY
	}
	if base.F64_lt(ac, float64(4.294967296e+09)) != 0 {
		goto ay
	}
oY:
	if base.F64_ge(ac, float64(2.251799813685248e+15)) == 0 {
		goto dv
	}
	if base.F64_lt(ac, float64(2.251804108652544e+15)) == 0 {
		goto dv
	}
	k8 = base.I32_trunc_sat_f64_u(base.F64_add(ac, float64(-2.251799813685248e+15)))
oZ:
	c0 = base.I64_extend_i32_u(k8) | -2212217395085312
	goto dg
om:
	va = 9221120237041090560
	goto on
dv:
	GV = 0
	k6 = Fn1981(m, GV, 4)
	a = m.M
	GW = *(*int32)(unsafe.Add(a, _consts[40]))
	ey = k6 + GW
	vb = base.I64_trunc_sat_f64_u(base.F64_abs(ac))
	*(*int64)(unsafe.Add(a, uint32(ey)+8)) = vb
	*(*int32)(unsafe.Add(a, uint32(ey))) = base.F64_lt(ac, float64(0))
	if uint64(vb) < 4294967296 {
		goto o0
	}
	k7 = 2
o1:
	*(*int32)(unsafe.Add(a, uint32(ey)+4)) = k7
	k8 = k6
	goto oZ
o0:
	k7 = 1
	goto o1
oo:
	vc = -2243003720663040
	goto op
az:
	c1 = vd<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(ad)) | -2251799813685248
	goto dh
oq:
	if base.F64_ge(ad, float64(0)) == 0 {
		goto o2
	}
	if base.F64_lt(ad, float64(4.294967296e+09)) != 0 {
		goto az
	}
o2:
	if base.F64_ge(ad, float64(2.251799813685248e+15)) == 0 {
		goto dw
	}
	if base.F64_lt(ad, float64(2.251804108652544e+15)) == 0 {
		goto dw
	}
	ld = base.I32_trunc_sat_f64_u(base.F64_add(ad, float64(-2.251799813685248e+15)))
o3:
	c1 = base.I64_extend_i32_u(ld) | -2212217395085312
	goto dh
or:
	vg = 9221120237041090560
	goto os
dw:
	GY = 0
	lb = Fn1981(m, GY, 4)
	a = m.M
	GZ = *(*int32)(unsafe.Add(a, _consts[40]))
	ez = lb + GZ
	vh = base.I64_trunc_sat_f64_u(base.F64_abs(ad))
	*(*int64)(unsafe.Add(a, uint32(ez)+8)) = vh
	*(*int32)(unsafe.Add(a, uint32(ez))) = base.F64_lt(ad, float64(0))
	if uint64(vh) < 4294967296 {
		goto o4
	}
	lc = 2
o5:
	*(*int32)(unsafe.Add(a, uint32(ez)+4)) = lc
	ld = lb
	goto o3
o4:
	lc = 1
	goto o5
ot:
	vi = -2243003720663040
	goto ou
dx:
	gp = vl<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(Am)) | -2251799813685248
	goto dj
di:
	YU = *(*float64)(unsafe.Add(a, uint32(b4)))
	Am = YU
	goto dx
ox:
	aG = *(*float64)(unsafe.Add(a, uint32(b4)))
	if base.F64_ge(aG, float64(0)) == 0 {
		goto o6
	}
	if base.F64_lt(aG, float64(4.294967296e+09)) != 0 {
		Am = aG
		goto dx
	}
o6:
	if base.F64_ge(aG, float64(2.251799813685248e+15)) == 0 {
		goto dy
	}
	if base.F64_lt(aG, float64(2.251804108652544e+15)) == 0 {
		goto dy
	}
	lh = base.I32_trunc_sat_f64_u(base.F64_add(aG, float64(-2.251799813685248e+15)))
o7:
	gp = base.I64_extend_i32_u(lh) | -2212217395085312
	goto dj
oy:
	vo = 9221120237041090560
	goto oz
dy:
	G4 = 0
	lf = Fn1981(m, G4, 4)
	a = m.M
	G5 = *(*int32)(unsafe.Add(a, _consts[40]))
	eA = lf + G5
	vp = base.I64_trunc_sat_f64_u(base.F64_abs(aG))
	*(*int64)(unsafe.Add(a, uint32(eA)+8)) = vp
	*(*int32)(unsafe.Add(a, uint32(eA))) = base.F64_lt(aG, float64(0))
	if uint64(vp) < 4294967296 {
		goto o8
	}
	lg = 2
o9:
	*(*int32)(unsafe.Add(a, uint32(eA)+4)) = lg
	lh = lf
	goto o7
o8:
	lg = 1
	goto o9
dz:
	gq = vq<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(An)) | -2251799813685248
	goto dl
dk:
	YV = *(*float64)(unsafe.Add(a, uint32(b5)))
	An = YV
	goto dz
oA:
	aH = *(*float64)(unsafe.Add(a, uint32(b5)))
	if base.F64_ge(aH, float64(0)) == 0 {
		goto pa
	}
	if base.F64_lt(aH, float64(4.294967296e+09)) != 0 {
		An = aH
		goto dz
	}
pa:
	if base.F64_ge(aH, float64(2.251799813685248e+15)) == 0 {
		goto dA
	}
	if base.F64_lt(aH, float64(2.251804108652544e+15)) == 0 {
		goto dA
	}
	lk = base.I32_trunc_sat_f64_u(base.F64_add(aH, float64(-2.251799813685248e+15)))
pb:
	gq = base.I64_extend_i32_u(lk) | -2212217395085312
	goto dl
oB:
	vt = 9221120237041090560
	goto oC
dA:
	G6 = 0
	li = Fn1981(m, G6, 4)
	a = m.M
	G7 = *(*int32)(unsafe.Add(a, _consts[40]))
	eB = li + G7
	vu = base.I64_trunc_sat_f64_u(base.F64_abs(aH))
	*(*int64)(unsafe.Add(a, uint32(eB)+8)) = vu
	*(*int32)(unsafe.Add(a, uint32(eB))) = base.F64_lt(aH, float64(0))
	if uint64(vu) < 4294967296 {
		goto pc
	}
	lj = 2
pd:
	*(*int32)(unsafe.Add(a, uint32(eB)+4)) = lj
	lk = li
	goto pb
pc:
	lj = 1
	goto pd
dB:
	gr = vv<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(Ao)) | -2251799813685248
	goto dn
dm:
	YW = *(*float64)(unsafe.Add(a, uint32(b6)))
	Ao = YW
	goto dB
oD:
	aI = *(*float64)(unsafe.Add(a, uint32(b6)))
	if base.F64_ge(aI, float64(0)) == 0 {
		goto pe
	}
	if base.F64_lt(aI, float64(4.294967296e+09)) != 0 {
		Ao = aI
		goto dB
	}
pe:
	if base.F64_ge(aI, float64(2.251799813685248e+15)) == 0 {
		goto dC
	}
	if base.F64_lt(aI, float64(2.251804108652544e+15)) == 0 {
		goto dC
	}
	ln = base.I32_trunc_sat_f64_u(base.F64_add(aI, float64(-2.251799813685248e+15)))
pf:
	gr = base.I64_extend_i32_u(ln) | -2212217395085312
	goto dn
oE:
	vy = 9221120237041090560
	goto oF
dC:
	G8 = 0
	ll = Fn1981(m, G8, 4)
	a = m.M
	G9 = *(*int32)(unsafe.Add(a, _consts[40]))
	eC = ll + G9
	vz = base.I64_trunc_sat_f64_u(base.F64_abs(aI))
	*(*int64)(unsafe.Add(a, uint32(eC)+8)) = vz
	*(*int32)(unsafe.Add(a, uint32(eC))) = base.F64_lt(aI, float64(0))
	if uint64(vz) < 4294967296 {
		goto pg
	}
	lm = 2
ph:
	*(*int32)(unsafe.Add(a, uint32(eC)+4)) = lm
	ln = ll
	goto pf
pg:
	lm = 1
	goto ph
dD:
	gs = vA<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(Ap)) | -2251799813685248
	goto dp
do:
	YX = *(*float64)(unsafe.Add(a, uint32(b7)))
	Ap = YX
	goto dD
oG:
	aJ = *(*float64)(unsafe.Add(a, uint32(b7)))
	if base.F64_ge(aJ, float64(0)) == 0 {
		goto pi
	}
	if base.F64_lt(aJ, float64(4.294967296e+09)) != 0 {
		Ap = aJ
		goto dD
	}
pi:
	if base.F64_ge(aJ, float64(2.251799813685248e+15)) == 0 {
		goto dE
	}
	if base.F64_lt(aJ, float64(2.251804108652544e+15)) == 0 {
		goto dE
	}
	lq = base.I32_trunc_sat_f64_u(base.F64_add(aJ, float64(-2.251799813685248e+15)))
pj:
	gs = base.I64_extend_i32_u(lq) | -2212217395085312
	goto dp
oH:
	vD = 9221120237041090560
	goto oI
dE:
	Ha = 0
	lo = Fn1981(m, Ha, 4)
	a = m.M
	Hb = *(*int32)(unsafe.Add(a, _consts[40]))
	eD = lo + Hb
	vE = base.I64_trunc_sat_f64_u(base.F64_abs(aJ))
	*(*int64)(unsafe.Add(a, uint32(eD)+8)) = vE
	*(*int32)(unsafe.Add(a, uint32(eD))) = base.F64_lt(aJ, float64(0))
	if uint64(vE) < 4294967296 {
		goto pk
	}
	lp = 2
pl:
	*(*int32)(unsafe.Add(a, uint32(eD)+4)) = lp
	lq = lo
	goto pj
pk:
	lp = 1
	goto pl
dF:
	gt = vF<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(Aq)) | -2251799813685248
	goto dr
dq:
	YY = *(*float64)(unsafe.Add(a, uint32(b8)))
	Aq = YY
	goto dF
oJ:
	aK = *(*float64)(unsafe.Add(a, uint32(b8)))
	if base.F64_ge(aK, float64(0)) == 0 {
		goto pm
	}
	if base.F64_lt(aK, float64(4.294967296e+09)) != 0 {
		Aq = aK
		goto dF
	}
pm:
	if base.F64_ge(aK, float64(2.251799813685248e+15)) == 0 {
		goto dG
	}
	if base.F64_lt(aK, float64(2.251804108652544e+15)) == 0 {
		goto dG
	}
	lt = base.I32_trunc_sat_f64_u(base.F64_add(aK, float64(-2.251799813685248e+15)))
pn:
	gt = base.I64_extend_i32_u(lt) | -2212217395085312
	goto dr
oK:
	vI = 9221120237041090560
	goto oL
dG:
	Hc = 0
	lr = Fn1981(m, Hc, 4)
	a = m.M
	Hd = *(*int32)(unsafe.Add(a, _consts[40]))
	eE = lr + Hd
	vJ = base.I64_trunc_sat_f64_u(base.F64_abs(aK))
	*(*int64)(unsafe.Add(a, uint32(eE)+8)) = vJ
	*(*int32)(unsafe.Add(a, uint32(eE))) = base.F64_lt(aK, float64(0))
	if uint64(vJ) < 4294967296 {
		goto po
	}
	ls = 2
pp:
	*(*int32)(unsafe.Add(a, uint32(eE)+4)) = ls
	lt = lr
	goto pn
po:
	ls = 1
	goto pp
fW:
	lz = base.B2i32(lu != 6)
	goto f2
fY:
	Hk = *(*int32)(unsafe.Add(a, uint32(eF)+4))
	a7 = *(*int64)(unsafe.Add(a, uint32(lv+Hk)))
	if a7 == 0 {
		vO = 0
		*(*int64)(unsafe.Add(a, uint32(j)+40)) = vO
		*(*int64)(unsafe.Add(a, uint32(j)+32)) = vO
		goto k
	}
	if !(18444492273895866367 < uint64(a7)) {
		*(*int64)(unsafe.Add(a, uint32(j)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(j)+32)) = a7
		goto k
	}
	if a7&4398046511104 != 0 {
		Fn1982(m, j+32, a7)
		a = m.M
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = int64(uint64(a7)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(j)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(a7))
	goto k
f0:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = 4665148671816368128
	goto bn
fZ:
	Tp = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(j))) = Tp
	Tq = *(*int64)(unsafe.Add(a, uint32(j)+24))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = Tq
	Fn1045(m, j+32, j)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = 195
	Y0 = *(*float64)(unsafe.Add(a, uint32(j)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(Y0))
	goto bn
f1:
	Y1 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[110])))
	eG = base.I32_trunc_sat_f64_u(Y1)
	if lx == eG {
		bs = 1
		goto l
	}
	Hl = 0
	eH = *(*int32)(unsafe.Add(a, _consts[40]))
	eI = eH + eG
	Hm = *(*int32)(unsafe.Add(a, uint32(eI)))
	if Hm != ly {
		goto pq
	}
	if vQ == 195 {
		goto pr
	}
	Hn = Fn2091(m, lx, eG, ly)
	a = m.M
	bs = Hn
	goto l
pq:
	bs = Hl
	goto l
pr:
	Tt = *(*int64)(unsafe.Add(a, uint32(eI+4)))
	Tu = *(*int64)(unsafe.Add(a, uint32(eH)+uint32(_consts[484])))
	Tv = *(*int64)(unsafe.Add(a, uint32(eI+4)))
	Tw = *(*int64)(unsafe.Add(a, uint32(eH)+uint32(_consts[484])))
	bs = base.B2i32(Tt == Tu) & base.B2i32(Tv == Tw)
	goto l
f4:
	Ar = float64(1)
	goto f5
bo:
	TB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[531]))) = TB
	TC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[532]))) = TC
	Fn1125(m, b+7376, b+4632)
	a = m.M
	Hr = m.ExcPending
	if Hr != 0 {
		goto a
	}
	vS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[533])))
	if 1 < uint64(vS+-1) {
		goto ps
	}
	Aw = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[534])))
	Ax = float64(0)
	eJ = base.F64_gt(Aw, Ax) | base.F64_lt(Aw, Ax) ^ 1
dH:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = base.F64_convert_i32_u(eJ)
	goto I
f6:
	if gu == 0 {
		goto I
	}
	Tz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[535]))) = Tz
	TA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[536]))) = TA
	gv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[535])))
	if gv != 1 {
		goto pt
	}
	Au = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[536])))
	Av = float64(0)
	b9 = base.F64_gt(Au, Av) | base.F64_lt(Au, Av)
aB:
	if b9 == 0 {
		goto I
	}
	goto bo
pt:
	g4 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[536])))
	if gv&-129 == 67 {
		Ho = 0
		Hp = *(*int32)(unsafe.Add(a, _consts[40]))
		Hq = *(*int32)(unsafe.Add(a, uint32(Hp+base.I32_trunc_sat_f64_u(g4))))
		b9 = base.B2i32(Hq != Ho)
		goto aB
	}
	if gv == 4 {
		b9 = base.F64_ne(g4, float64(0))
		goto aB
	}
	b9 = base.B2i32(base.I32_trunc_sat_f64_u(g4) != 0)
	goto aB
ps:
	if base.B2i32(vS == 0) != 0 {
		eJ = 1
		goto dH
	}
	TD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[533])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[537]))) = TD
	TE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[534])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[538]))) = TE
	gw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[537])))
	if gw != 1 {
		goto pu
	}
	Ay = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[538])))
	Az = float64(0)
	ca = base.F64_gt(Ay, Az) | base.F64_lt(Ay, Az)
aC:
	eJ = base.B2i32(ca == 0)
	goto dH
pu:
	g5 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[538])))
	if gw&-129 == 67 {
		Hs = 0
		Ht = *(*int32)(unsafe.Add(a, _consts[40]))
		Hu = *(*int32)(unsafe.Add(a, uint32(Ht+base.I32_trunc_sat_f64_u(g5))))
		ca = base.B2i32(Hu != Hs)
		goto aC
	}
	if gw == 4 {
		ca = base.F64_ne(g5, float64(0))
		goto aC
	}
	ca = base.B2i32(base.I32_trunc_sat_f64_u(g5) != 0)
	goto aC
bp:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = 4607182418800017408
	vT = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = vT
	TI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if TI != vT {
		goto pv
	}
	Y3 = *(*float64)(unsafe.Add(a, uint32(l4)))
	lA = base.F64_ge(Y3, float64(1))
pw:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = base.F64_convert_i32_u(lA)
	goto J
f7:
	if gx == 0 {
		goto J
	}
	TG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[539]))) = TG
	TH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[540]))) = TH
	gy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[539])))
	if gy != 1 {
		goto px
	}
	AC = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[540])))
	AD = float64(0)
	cb = base.F64_gt(AC, AD) | base.F64_lt(AC, AD)
aD:
	if cb == 0 {
		goto J
	}
	goto bp
px:
	g6 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[540])))
	if gy&-129 == 67 {
		Hv = 0
		Hw = *(*int32)(unsafe.Add(a, _consts[40]))
		Hx = *(*int32)(unsafe.Add(a, uint32(Hw+base.I32_trunc_sat_f64_u(g6))))
		cb = base.B2i32(Hx != Hv)
		goto aD
	}
	if gy == 4 {
		cb = base.F64_ne(g6, float64(0))
		goto aD
	}
	cb = base.B2i32(base.I32_trunc_sat_f64_u(g6) != 0)
	goto aD
pv:
	TJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[541]))) = TJ
	TK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = TK
	TL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = TL
	TM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = TM
	Hy = Fn2105(m, b+4584, b+4568)
	a = m.M
	Hz = m.ExcPending
	if Hz != 0 {
		goto a
	}
	lA = base.B2i32(Hy < 1)
	goto pw
bq:
	c2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = c2
	TQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = TQ
	if c2 == 0 {
		goto bg
	}
	if c2 != 7 {
		goto py
	}
	Y4 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	if base.I32_trunc_sat_f64_u(Y4) == 0 {
		goto bg
	}
py:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = 37
	AI = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = AI
	bi = o + l1
	TR = int64(*(*uint8)(unsafe.Add(a, uint32(bi)+640)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = TR
	Y5 = *(*float64)(unsafe.Add(a, uint32(bi)+632))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = Y5
	TS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[545]))) = TS
	TT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[546]))) = TT
	Fn224(m, b+9264, l1, b+4536)
	a = m.M
	HD = m.ExcPending
	if HD != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = AI
	TU = int64(*(*uint8)(unsafe.Add(a, uint32(bi)+672)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = TU
	Y6 = *(*float64)(unsafe.Add(a, uint32(bi)+664))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = Y6
	TV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[547]))) = TV
	TW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[548]))) = TW
	Fn364(m, b+9216, l1, b+4520)
	a = m.M
	HE = m.ExcPending
	if HE != 0 {
		goto a
	}
	TX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[549]))) = TX
	TY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[550]))) = TY
	Fn224(m, b+9200, l1, b+4504)
	a = m.M
	HF = m.ExcPending
	if HF != 0 {
		goto a
	}
	TZ = int64(*(*uint8)(unsafe.Add(a, uint32(bi)+416)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = TZ
	Y7 = *(*float64)(unsafe.Add(a, uint32(bi)+408))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = Y7
	if base.I32_wrap_i64(c2) != 72 {
		goto pz
	}
	lB = int32(*(*uint8)(unsafe.Add(a, _consts[148])))
	lC = 72
	lD = int32(*(*uint16)(unsafe.Add(a, uint32(lB<<1)+uint32(_consts[120]))))
	eK = lB * 12
	cd = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[121])))
	HG = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[122])))
	if uint32(HG) <= uint32(cd) {
		goto pA
	}
	*(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[121]))) = cd + lD
	HH = *(*int32)(unsafe.Add(a, _consts[123]))
	*(*uint8)(unsafe.Add(a, uint32(HH+int32(uint32(cd)>>4)))) = uint8(lC)
	y = cd
pB:
	ce = o + y
	*(*int64)(unsafe.Add(a, uint32(ce)+8)) = 5
	*(*int32)(unsafe.Add(a, uint32(ce)+4)) = y + 16
	*(*int32)(unsafe.Add(a, uint32(ce))) = 0
	T0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[551]))) = T0
	T1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[552]))) = T1
	ae = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[552])))
	vU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[551])))
	vV = vU + -1
	if 3 < uint64(vV) {
		goto aE
	}
	switch base.I32_wrap_i64(vV) {
	default:
	case 1, 2:
		goto aE
	case 3:
		goto pC
	}
	vW = base.I64_reinterpret_f64(ae)
	if 18444492273895866367 < uint64(vW) {
		goto pD
	}
	vX = vW
pE:
	c3 = vX
dI:
	HL = 0
	HM = *(*int32)(unsafe.Add(a, _consts[40]))
	lH = HM + y
	*(*int32)(unsafe.Add(a, uint32(lH))) = 1
	if c3 == 0 {
		goto pF
	}
	vZ = c3
pG:
	*(*int64)(unsafe.Add(a, uint32(lH+HL)+16)) = vZ
	T2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[553]))) = T2
	T3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[554]))) = T3
	af = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[554])))
	v0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[553])))
	v1 = v0 + -1
	if 3 < uint64(v1) {
		goto aF
	}
	switch base.I32_wrap_i64(v1) {
	default:
	case 1, 2:
		goto aF
	case 3:
		goto pH
	}
	v2 = base.I64_reinterpret_f64(af)
	if 18444492273895866367 < uint64(v2) {
		goto pI
	}
	v3 = v2
pJ:
	c4 = v3
dJ:
	HP = *(*int32)(unsafe.Add(a, _consts[40]))
	lL = HP + y
	*(*int32)(unsafe.Add(a, uint32(lL))) = 2
	if c4 == 0 {
		goto pK
	}
	v5 = c4
pL:
	*(*int64)(unsafe.Add(a, uint32(lL+8)+16)) = v5
	T4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[555]))) = T4
	T5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[556]))) = T5
	ag = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[556])))
	v6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[555])))
	v7 = v6 + -1
	if 3 < uint64(v7) {
		goto aG
	}
	switch base.I32_wrap_i64(v7) {
	default:
	case 1, 2:
		goto aG
	case 3:
		goto pM
	}
	v8 = base.I64_reinterpret_f64(ag)
	if 18444492273895866367 < uint64(v8) {
		goto pN
	}
	v9 = v8
pO:
	c5 = v9
dK:
	HS = *(*int32)(unsafe.Add(a, _consts[40]))
	lP = HS + y
	*(*int32)(unsafe.Add(a, uint32(lP))) = 3
	if c5 == 0 {
		goto pP
	}
	wb = c5
pQ:
	*(*int64)(unsafe.Add(a, uint32(lP+16)+16)) = wb
	T6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[557]))) = T6
	T7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[558]))) = T7
	ah = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[558])))
	wc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[557])))
	wd = wc + -1
	if 3 < uint64(wd) {
		goto aH
	}
	switch base.I32_wrap_i64(wd) {
	default:
	case 1, 2:
		goto aH
	case 3:
		goto pR
	}
	we = base.I64_reinterpret_f64(ah)
	if 18444492273895866367 < uint64(we) {
		goto pS
	}
	wf = we
pT:
	c6 = wf
dL:
	HV = *(*int32)(unsafe.Add(a, _consts[40]))
	lT = HV + y
	*(*int32)(unsafe.Add(a, uint32(lT))) = 4
	if c6 == 0 {
		goto pU
	}
	wh = c6
pV:
	*(*int64)(unsafe.Add(a, uint32(lT+24)+16)) = wh
	T8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[559]))) = T8
	T9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[560]))) = T9
	ai = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[560])))
	wi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[559])))
	wj = wi + -1
	if 3 < uint64(wj) {
		goto aI
	}
	switch base.I32_wrap_i64(wj) {
	default:
	case 1, 2:
		goto aI
	case 3:
		goto pW
	}
	wk = base.I64_reinterpret_f64(ai)
	if 18444492273895866367 < uint64(wk) {
		goto pX
	}
	wl = wk
pY:
	c7 = wl
dM:
	HY = *(*int32)(unsafe.Add(a, _consts[40]))
	lX = HY + y
	*(*int32)(unsafe.Add(a, uint32(lX))) = 5
	if c7 == 0 {
		goto pZ
	}
	wn = c7
p0:
	*(*int64)(unsafe.Add(a, uint32(lX+32)+16)) = wn
	*(*int32)(unsafe.Add(a, uint32(ce))) = 5
	wo = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[561]))) = wo
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[562]))) = base.F64_convert_i32_u(y)
	Ua = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	Ub = *(*int64)(unsafe.Add(a, uint32(l2)))
	Uc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[562])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[563]))) = Uc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[564]))) = wo
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[565]))) = Ub
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[566]))) = Ua
	Fn669(m, b+9152, b+4264, b+4248)
	a = m.M
	HZ = m.ExcPending
	if HZ != 0 {
		goto a
	}
	goto c
f8:
	if gz == 0 {
		goto c
	}
	TO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[567]))) = TO
	TP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[568]))) = TP
	gA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[567])))
	if gA != 1 {
		goto p1
	}
	AG = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[568])))
	AH = float64(0)
	cc = base.F64_gt(AG, AH) | base.F64_lt(AG, AH)
aJ:
	if cc == 0 {
		goto c
	}
	goto bq
p1:
	g7 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[568])))
	if gA&-129 == 67 {
		HA = 0
		HB = *(*int32)(unsafe.Add(a, _consts[40]))
		HC = *(*int32)(unsafe.Add(a, uint32(HB+base.I32_trunc_sat_f64_u(g7))))
		cc = base.B2i32(HC != HA)
		goto aJ
	}
	if gA == 4 {
		cc = base.F64_ne(g7, float64(0))
		goto aJ
	}
	cc = base.B2i32(base.I32_trunc_sat_f64_u(g7) != 0)
	goto aJ
pz:
	Ud = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[569]))) = Ud
	Ue = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[570]))) = Ue
	Fn2110(m, b+9104, b+4488, 108584, 1253664)
	a = m.M
	H0 = m.ExcPending
	if H0 != 0 {
		goto a
	}
	wp = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[571]))) = wp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[572]))) = wp
	Uf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = Uf
	Ug = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = Ug
	wq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[574])))
	wr = wq + -1
	if 3 < uint64(wr) {
		goto dN
	}
	switch base.I32_wrap_i64(wr) {
	default:
	case 1, 2:
		goto dN
	case 3:
		goto p2
	}
	ws = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[573])))
	if 18444492273895866367 < uint64(ws) {
		goto p3
	}
	wt = ws
p4:
	gB = wt
dO:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[575]))) = gB
	Uh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[576]))) = Uh
	Ui = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = Ui
	wv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[577])))
	ww = wv + -1
	if 3 < uint64(ww) {
		goto dP
	}
	switch base.I32_wrap_i64(ww) {
	default:
	case 1, 2:
		goto dP
	case 3:
		goto p5
	}
	wx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[576])))
	if 18444492273895866367 < uint64(wx) {
		goto p6
	}
	wy = wx
p7:
	gC = wy
dQ:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = gC
	Uj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[579]))) = Uj
	Uk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = Uk
	wA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[580])))
	wB = wA + -1
	if 3 < uint64(wB) {
		goto dR
	}
	switch base.I32_wrap_i64(wB) {
	default:
	case 1, 2:
		goto dR
	case 3:
		goto p8
	}
	wC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[579])))
	if 18444492273895866367 < uint64(wC) {
		goto p9
	}
	wD = wC
qa:
	gD = wD
dS:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[581]))) = gD
	Ul = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = Ul
	Um = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = Um
	wF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[583])))
	wG = wF + -1
	if 3 < uint64(wG) {
		goto dT
	}
	switch base.I32_wrap_i64(wG) {
	default:
	case 1, 2:
		goto dT
	case 3:
		goto qb
	}
	wH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[582])))
	if 18444492273895866367 < uint64(wH) {
		goto qc
	}
	wI = wH
qd:
	gE = wI
dU:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[584]))) = gE
	Un = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[585]))) = Un
	Uo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[586]))) = Uo
	wK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[586])))
	wL = wK + -1
	if 3 < uint64(wL) {
		goto dV
	}
	switch base.I32_wrap_i64(wL) {
	default:
	case 1, 2:
		goto dV
	case 3:
		goto qe
	}
	wM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[585])))
	if 18444492273895866367 < uint64(wM) {
		goto qf
	}
	wN = wM
qg:
	gF = wN
dW:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[587]))) = gF
	Up = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[588]))) = Up
	Uq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[589]))) = Uq
	Ur = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	Us = *(*int64)(unsafe.Add(a, uint32(l2)))
	Ut = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[572])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[590]))) = Ut
	Uu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[571])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[591]))) = Uu
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[592]))) = Us
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[593]))) = Ur
	Fn1336(m, b+9152, b+4392, b+4376, b+4360, 5, b+7304)
	a = m.M
	Ib = m.ExcPending
	if Ib != 0 {
		goto a
	}
	goto c
pA:
	HI = Fn2003(m, lD, lC)
	a = m.M
	y = HI
	goto pB
aE:
	c3 = vU<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(ae)) | -2251799813685248
	goto dI
pC:
	if base.F64_ge(ae, float64(0)) == 0 {
		goto qh
	}
	if base.F64_lt(ae, float64(4.294967296e+09)) != 0 {
		goto aE
	}
qh:
	if base.F64_ge(ae, float64(2.251799813685248e+15)) == 0 {
		goto dX
	}
	if base.F64_lt(ae, float64(2.251804108652544e+15)) == 0 {
		goto dX
	}
	lG = base.I32_trunc_sat_f64_u(base.F64_add(ae, float64(-2.251799813685248e+15)))
qi:
	c3 = base.I64_extend_i32_u(lG) | -2212217395085312
	goto dI
pD:
	vX = 9221120237041090560
	goto pE
dX:
	HJ = 0
	lE = Fn1981(m, HJ, 4)
	a = m.M
	HK = *(*int32)(unsafe.Add(a, _consts[40]))
	eL = lE + HK
	vY = base.I64_trunc_sat_f64_u(base.F64_abs(ae))
	*(*int64)(unsafe.Add(a, uint32(eL)+8)) = vY
	*(*int32)(unsafe.Add(a, uint32(eL))) = base.F64_lt(ae, float64(0))
	if uint64(vY) < 4294967296 {
		goto qj
	}
	lF = 2
qk:
	*(*int32)(unsafe.Add(a, uint32(eL)+4)) = lF
	lG = lE
	goto qi
qj:
	lF = 1
	goto qk
pF:
	vZ = -2243003720663040
	goto pG
aF:
	c4 = v0<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(af)) | -2251799813685248
	goto dJ
pH:
	if base.F64_ge(af, float64(0)) == 0 {
		goto ql
	}
	if base.F64_lt(af, float64(4.294967296e+09)) != 0 {
		goto aF
	}
ql:
	if base.F64_ge(af, float64(2.251799813685248e+15)) == 0 {
		goto dY
	}
	if base.F64_lt(af, float64(2.251804108652544e+15)) == 0 {
		goto dY
	}
	lK = base.I32_trunc_sat_f64_u(base.F64_add(af, float64(-2.251799813685248e+15)))
qm:
	c4 = base.I64_extend_i32_u(lK) | -2212217395085312
	goto dJ
pI:
	v3 = 9221120237041090560
	goto pJ
dY:
	HN = 0
	lI = Fn1981(m, HN, 4)
	a = m.M
	HO = *(*int32)(unsafe.Add(a, _consts[40]))
	eM = lI + HO
	v4 = base.I64_trunc_sat_f64_u(base.F64_abs(af))
	*(*int64)(unsafe.Add(a, uint32(eM)+8)) = v4
	*(*int32)(unsafe.Add(a, uint32(eM))) = base.F64_lt(af, float64(0))
	if uint64(v4) < 4294967296 {
		goto qn
	}
	lJ = 2
qo:
	*(*int32)(unsafe.Add(a, uint32(eM)+4)) = lJ
	lK = lI
	goto qm
qn:
	lJ = 1
	goto qo
pK:
	v5 = -2243003720663040
	goto pL
aG:
	c5 = v6<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(ag)) | -2251799813685248
	goto dK
pM:
	if base.F64_ge(ag, float64(0)) == 0 {
		goto qp
	}
	if base.F64_lt(ag, float64(4.294967296e+09)) != 0 {
		goto aG
	}
qp:
	if base.F64_ge(ag, float64(2.251799813685248e+15)) == 0 {
		goto dZ
	}
	if base.F64_lt(ag, float64(2.251804108652544e+15)) == 0 {
		goto dZ
	}
	lO = base.I32_trunc_sat_f64_u(base.F64_add(ag, float64(-2.251799813685248e+15)))
qq:
	c5 = base.I64_extend_i32_u(lO) | -2212217395085312
	goto dK
pN:
	v9 = 9221120237041090560
	goto pO
dZ:
	HQ = 0
	lM = Fn1981(m, HQ, 4)
	a = m.M
	HR = *(*int32)(unsafe.Add(a, _consts[40]))
	eN = lM + HR
	wa = base.I64_trunc_sat_f64_u(base.F64_abs(ag))
	*(*int64)(unsafe.Add(a, uint32(eN)+8)) = wa
	*(*int32)(unsafe.Add(a, uint32(eN))) = base.F64_lt(ag, float64(0))
	if uint64(wa) < 4294967296 {
		goto qr
	}
	lN = 2
qs:
	*(*int32)(unsafe.Add(a, uint32(eN)+4)) = lN
	lO = lM
	goto qq
qr:
	lN = 1
	goto qs
pP:
	wb = -2243003720663040
	goto pQ
aH:
	c6 = wc<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(ah)) | -2251799813685248
	goto dL
pR:
	if base.F64_ge(ah, float64(0)) == 0 {
		goto qt
	}
	if base.F64_lt(ah, float64(4.294967296e+09)) != 0 {
		goto aH
	}
qt:
	if base.F64_ge(ah, float64(2.251799813685248e+15)) == 0 {
		goto d0
	}
	if base.F64_lt(ah, float64(2.251804108652544e+15)) == 0 {
		goto d0
	}
	lS = base.I32_trunc_sat_f64_u(base.F64_add(ah, float64(-2.251799813685248e+15)))
qu:
	c6 = base.I64_extend_i32_u(lS) | -2212217395085312
	goto dL
pS:
	wf = 9221120237041090560
	goto pT
d0:
	HT = 0
	lQ = Fn1981(m, HT, 4)
	a = m.M
	HU = *(*int32)(unsafe.Add(a, _consts[40]))
	eO = lQ + HU
	wg = base.I64_trunc_sat_f64_u(base.F64_abs(ah))
	*(*int64)(unsafe.Add(a, uint32(eO)+8)) = wg
	*(*int32)(unsafe.Add(a, uint32(eO))) = base.F64_lt(ah, float64(0))
	if uint64(wg) < 4294967296 {
		goto qv
	}
	lR = 2
qw:
	*(*int32)(unsafe.Add(a, uint32(eO)+4)) = lR
	lS = lQ
	goto qu
qv:
	lR = 1
	goto qw
pU:
	wh = -2243003720663040
	goto pV
aI:
	c7 = wi<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(ai)) | -2251799813685248
	goto dM
pW:
	if base.F64_ge(ai, float64(0)) == 0 {
		goto qx
	}
	if base.F64_lt(ai, float64(4.294967296e+09)) != 0 {
		goto aI
	}
qx:
	if base.F64_ge(ai, float64(2.251799813685248e+15)) == 0 {
		goto d1
	}
	if base.F64_lt(ai, float64(2.251804108652544e+15)) == 0 {
		goto d1
	}
	lW = base.I32_trunc_sat_f64_u(base.F64_add(ai, float64(-2.251799813685248e+15)))
qy:
	c7 = base.I64_extend_i32_u(lW) | -2212217395085312
	goto dM
pX:
	wl = 9221120237041090560
	goto pY
d1:
	HW = 0
	lU = Fn1981(m, HW, 4)
	a = m.M
	HX = *(*int32)(unsafe.Add(a, _consts[40]))
	eP = lU + HX
	wm = base.I64_trunc_sat_f64_u(base.F64_abs(ai))
	*(*int64)(unsafe.Add(a, uint32(eP)+8)) = wm
	*(*int32)(unsafe.Add(a, uint32(eP))) = base.F64_lt(ai, float64(0))
	if uint64(wm) < 4294967296 {
		goto qz
	}
	lV = 2
qA:
	*(*int32)(unsafe.Add(a, uint32(eP)+4)) = lV
	lW = lU
	goto qy
qz:
	lV = 1
	goto qA
pZ:
	wn = -2243003720663040
	goto p0
d2:
	gB = wq<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(AJ)) | -2251799813685248
	goto dO
dN:
	Y8 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[573])))
	AJ = Y8
	goto d2
p2:
	aL = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[573])))
	if base.F64_ge(aL, float64(0)) == 0 {
		goto qB
	}
	if base.F64_lt(aL, float64(4.294967296e+09)) != 0 {
		AJ = aL
		goto d2
	}
qB:
	if base.F64_ge(aL, float64(2.251799813685248e+15)) == 0 {
		goto d3
	}
	if base.F64_lt(aL, float64(2.251804108652544e+15)) == 0 {
		goto d3
	}
	l5 = base.I32_trunc_sat_f64_u(base.F64_add(aL, float64(-2.251799813685248e+15)))
qC:
	gB = base.I64_extend_i32_u(l5) | -2212217395085312
	goto dO
p3:
	wt = 9221120237041090560
	goto p4
d3:
	H1 = 0
	lY = Fn1981(m, H1, 4)
	a = m.M
	H2 = *(*int32)(unsafe.Add(a, _consts[40]))
	eQ = lY + H2
	wu = base.I64_trunc_sat_f64_u(base.F64_abs(aL))
	*(*int64)(unsafe.Add(a, uint32(eQ)+8)) = wu
	*(*int32)(unsafe.Add(a, uint32(eQ))) = base.F64_lt(aL, float64(0))
	if uint64(wu) < 4294967296 {
		goto qD
	}
	lZ = 2
qE:
	*(*int32)(unsafe.Add(a, uint32(eQ)+4)) = lZ
	l5 = lY
	goto qC
qD:
	lZ = 1
	goto qE
d4:
	gC = wv<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(AK)) | -2251799813685248
	goto dQ
dP:
	Y9 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[576])))
	AK = Y9
	goto d4
p5:
	aM = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[576])))
	if base.F64_ge(aM, float64(0)) == 0 {
		goto qF
	}
	if base.F64_lt(aM, float64(4.294967296e+09)) != 0 {
		AK = aM
		goto d4
	}
qF:
	if base.F64_ge(aM, float64(2.251799813685248e+15)) == 0 {
		goto d5
	}
	if base.F64_lt(aM, float64(2.251804108652544e+15)) == 0 {
		goto d5
	}
	l8 = base.I32_trunc_sat_f64_u(base.F64_add(aM, float64(-2.251799813685248e+15)))
qG:
	gC = base.I64_extend_i32_u(l8) | -2212217395085312
	goto dQ
p6:
	wy = 9221120237041090560
	goto p7
d5:
	H3 = 0
	l6 = Fn1981(m, H3, 4)
	a = m.M
	H4 = *(*int32)(unsafe.Add(a, _consts[40]))
	eR = l6 + H4
	wz = base.I64_trunc_sat_f64_u(base.F64_abs(aM))
	*(*int64)(unsafe.Add(a, uint32(eR)+8)) = wz
	*(*int32)(unsafe.Add(a, uint32(eR))) = base.F64_lt(aM, float64(0))
	if uint64(wz) < 4294967296 {
		goto qH
	}
	l7 = 2
qI:
	*(*int32)(unsafe.Add(a, uint32(eR)+4)) = l7
	l8 = l6
	goto qG
qH:
	l7 = 1
	goto qI
d6:
	gD = wA<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(AL)) | -2251799813685248
	goto dS
dR:
	Za = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[579])))
	AL = Za
	goto d6
p8:
	aN = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[579])))
	if base.F64_ge(aN, float64(0)) == 0 {
		goto qJ
	}
	if base.F64_lt(aN, float64(4.294967296e+09)) != 0 {
		AL = aN
		goto d6
	}
qJ:
	if base.F64_ge(aN, float64(2.251799813685248e+15)) == 0 {
		goto d7
	}
	if base.F64_lt(aN, float64(2.251804108652544e+15)) == 0 {
		goto d7
	}
	mb = base.I32_trunc_sat_f64_u(base.F64_add(aN, float64(-2.251799813685248e+15)))
qK:
	gD = base.I64_extend_i32_u(mb) | -2212217395085312
	goto dS
p9:
	wD = 9221120237041090560
	goto qa
d7:
	H5 = 0
	l9 = Fn1981(m, H5, 4)
	a = m.M
	H6 = *(*int32)(unsafe.Add(a, _consts[40]))
	eS = l9 + H6
	wE = base.I64_trunc_sat_f64_u(base.F64_abs(aN))
	*(*int64)(unsafe.Add(a, uint32(eS)+8)) = wE
	*(*int32)(unsafe.Add(a, uint32(eS))) = base.F64_lt(aN, float64(0))
	if uint64(wE) < 4294967296 {
		goto qL
	}
	ma = 2
qM:
	*(*int32)(unsafe.Add(a, uint32(eS)+4)) = ma
	mb = l9
	goto qK
qL:
	ma = 1
	goto qM
d8:
	gE = wF<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(AM)) | -2251799813685248
	goto dU
dT:
	Zb = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[582])))
	AM = Zb
	goto d8
qb:
	aO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[582])))
	if base.F64_ge(aO, float64(0)) == 0 {
		goto qN
	}
	if base.F64_lt(aO, float64(4.294967296e+09)) != 0 {
		AM = aO
		goto d8
	}
qN:
	if base.F64_ge(aO, float64(2.251799813685248e+15)) == 0 {
		goto d9
	}
	if base.F64_lt(aO, float64(2.251804108652544e+15)) == 0 {
		goto d9
	}
	me = base.I32_trunc_sat_f64_u(base.F64_add(aO, float64(-2.251799813685248e+15)))
qO:
	gE = base.I64_extend_i32_u(me) | -2212217395085312
	goto dU
qc:
	wI = 9221120237041090560
	goto qd
d9:
	H7 = 0
	mc = Fn1981(m, H7, 4)
	a = m.M
	H8 = *(*int32)(unsafe.Add(a, _consts[40]))
	eT = mc + H8
	wJ = base.I64_trunc_sat_f64_u(base.F64_abs(aO))
	*(*int64)(unsafe.Add(a, uint32(eT)+8)) = wJ
	*(*int32)(unsafe.Add(a, uint32(eT))) = base.F64_lt(aO, float64(0))
	if uint64(wJ) < 4294967296 {
		goto qP
	}
	md = 2
qQ:
	*(*int32)(unsafe.Add(a, uint32(eT)+4)) = md
	me = mc
	goto qO
qP:
	md = 1
	goto qQ
ea:
	gF = wK<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(AN)) | -2251799813685248
	goto dW
dV:
	Zc = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[585])))
	AN = Zc
	goto ea
qe:
	aP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[585])))
	if base.F64_ge(aP, float64(0)) == 0 {
		goto qR
	}
	if base.F64_lt(aP, float64(4.294967296e+09)) != 0 {
		AN = aP
		goto ea
	}
qR:
	if base.F64_ge(aP, float64(2.251799813685248e+15)) == 0 {
		goto eb
	}
	if base.F64_lt(aP, float64(2.251804108652544e+15)) == 0 {
		goto eb
	}
	mh = base.I32_trunc_sat_f64_u(base.F64_add(aP, float64(-2.251799813685248e+15)))
qS:
	gF = base.I64_extend_i32_u(mh) | -2212217395085312
	goto dW
qf:
	wN = 9221120237041090560
	goto qg
eb:
	H9 = 0
	mf = Fn1981(m, H9, 4)
	a = m.M
	Ia = *(*int32)(unsafe.Add(a, _consts[40]))
	eU = mf + Ia
	wO = base.I64_trunc_sat_f64_u(base.F64_abs(aP))
	*(*int64)(unsafe.Add(a, uint32(eU)+8)) = wO
	*(*int32)(unsafe.Add(a, uint32(eU))) = base.F64_lt(aP, float64(0))
	if uint64(wO) < 4294967296 {
		goto qT
	}
	mg = 2
qU:
	*(*int32)(unsafe.Add(a, uint32(eU)+4)) = mg
	mh = mf
	goto qS
qT:
	mg = 1
	goto qU
fD:
	if eV == 6 {
		goto qV
	}
	AO = float64(0)
qW:
	dl = AO
	goto fJ
fF:
	Iv = *(*int32)(unsafe.Add(a, uint32(eW)+4))
	a8 = *(*int64)(unsafe.Add(a, uint32(mi+Iv)))
	if a8 == 0 {
		w6 = 0
		*(*int64)(unsafe.Add(a, uint32(k)+40)) = w6
		*(*int64)(unsafe.Add(a, uint32(k)+32)) = w6
		goto h
	}
	if !(18444492273895866367 < uint64(a8)) {
		*(*int64)(unsafe.Add(a, uint32(k)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(k)+32)) = a8
		goto h
	}
	if a8&4398046511104 != 0 {
		Fn1982(m, k+32, a8)
		a = m.M
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(k)+40)) = int64(uint64(a8)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(k)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(a8))
	goto h
fH:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = 4665148671816368128
	goto be
fG:
	UW = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(k))) = UW
	UX = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = UX
	Fn1045(m, k+32, k)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = 195
	Ze = *(*float64)(unsafe.Add(a, uint32(k)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(Ze))
	goto be
fI:
	Zf = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	eX = base.I32_trunc_sat_f64_u(Zf)
	if mk == eX {
		bt = 1
		goto i
	}
	Iw = 0
	eY = *(*int32)(unsafe.Add(a, _consts[40]))
	eZ = eY + eX
	Ix = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if Ix != ml {
		goto qX
	}
	if w8 == 195 {
		goto qY
	}
	Iy = Fn2091(m, mk, eX, ml)
	a = m.M
	bt = Iy
	goto i
qX:
	bt = Iw
	goto i
qY:
	U0 = *(*int64)(unsafe.Add(a, uint32(eZ+4)))
	U1 = *(*int64)(unsafe.Add(a, uint32(eY)+uint32(_consts[484])))
	U2 = *(*int64)(unsafe.Add(a, uint32(eZ+4)))
	U3 = *(*int64)(unsafe.Add(a, uint32(eY)+uint32(_consts[484])))
	bt = base.B2i32(U0 == U1) & base.B2i32(U2 == U3)
	goto i
qV:
	AO = float64(1)
	goto qW
fL:
	AQ = float64(1)
	goto fM
G:
	U8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[594]))) = U8
	U9 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[595]))) = U9
	Fn1125(m, b+9360, b+5368)
	a = m.M
	IC = m.ExcPending
	if IC != 0 {
		goto a
	}
	goto bf
fN:
	if gG == 0 {
		goto G
	}
	U6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[596]))) = U6
	U7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[597]))) = U7
	gH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[596])))
	if gH != 1 {
		goto qZ
	}
	AT = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[597])))
	AU = float64(0)
	cf = base.F64_gt(AT, AU) | base.F64_lt(AT, AU)
aK:
	if cf != 0 {
		goto bf
	}
	goto G
qZ:
	g8 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[597])))
	if gH&-129 == 67 {
		Iz = 0
		IA = *(*int32)(unsafe.Add(a, _consts[40]))
		IB = *(*int32)(unsafe.Add(a, uint32(IA+base.I32_trunc_sat_f64_u(g8))))
		cf = base.B2i32(IB != Iz)
		goto aK
	}
	if gH == 4 {
		cf = base.F64_ne(g8, float64(0))
		goto aK
	}
	cf = base.B2i32(base.I32_trunc_sat_f64_u(g8) != 0)
	goto aK
H:
	c8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = c8
	Vd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = Vd
	if c8 == 0 {
		goto ec
	}
	if c8 != 7 {
		goto q0
	}
	Zg = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	if base.I32_trunc_sat_f64_u(Zg) == 0 {
		goto ec
	}
q0:
	bj = o + l1
	Ve = int64(*(*uint8)(unsafe.Add(a, uint32(bj)+640)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = Ve
	Zh = *(*float64)(unsafe.Add(a, uint32(bj)+632))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = Zh
	Vf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[598]))) = Vf
	Vg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[599]))) = Vg
	Fn224(m, b+9280, l1, b+5336)
	a = m.M
	IG = m.ExcPending
	if IG != 0 {
		goto a
	}
	Vh = int64(*(*uint8)(unsafe.Add(a, uint32(bj)+672)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = Vh
	Zi = *(*float64)(unsafe.Add(a, uint32(bj)+664))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = Zi
	Vi = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[600]))) = Vi
	Vj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[601]))) = Vj
	Fn364(m, b+9232, l1, b+5320)
	a = m.M
	IH = m.ExcPending
	if IH != 0 {
		goto a
	}
	Vk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[602]))) = Vk
	Vl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[603]))) = Vl
	Fn224(m, b+9216, l1, b+5304)
	a = m.M
	II = m.ExcPending
	if II != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = base.F64_convert_i32_u(l1)
	Vm = int64(*(*uint8)(unsafe.Add(a, uint32(bj)+416)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = Vm
	Zj = *(*float64)(unsafe.Add(a, uint32(bj)+408))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = Zj
	if base.I32_wrap_i64(c8) != 72 {
		goto q1
	}
	mm = int32(*(*uint8)(unsafe.Add(a, _consts[148])))
	mn = 72
	mo = int32(*(*uint16)(unsafe.Add(a, uint32(mm<<1)+uint32(_consts[120]))))
	e0 = mm * 12
	ch = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[121])))
	IJ = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[122])))
	if uint32(IJ) <= uint32(ch) {
		goto q2
	}
	*(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[121]))) = ch + mo
	IK = *(*int32)(unsafe.Add(a, _consts[123]))
	*(*uint8)(unsafe.Add(a, uint32(IK+int32(uint32(ch)>>4)))) = uint8(mn)
	z = ch
q3:
	ci = o + z
	*(*int64)(unsafe.Add(a, uint32(ci)+8)) = 5
	*(*int32)(unsafe.Add(a, uint32(ci)+4)) = z + 16
	*(*int32)(unsafe.Add(a, uint32(ci))) = 0
	Vn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[604]))) = Vn
	Vo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[605]))) = Vo
	aj = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[605])))
	xa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[604])))
	xb = xa + -1
	if 3 < uint64(xb) {
		goto aL
	}
	switch base.I32_wrap_i64(xb) {
	default:
	case 1, 2:
		goto aL
	case 3:
		goto q4
	}
	xc = base.I64_reinterpret_f64(aj)
	if 18444492273895866367 < uint64(xc) {
		goto q5
	}
	xd = xc
q6:
	c9 = xd
ed:
	IO = 0
	IP = *(*int32)(unsafe.Add(a, _consts[40]))
	ms = IP + z
	*(*int32)(unsafe.Add(a, uint32(ms))) = 1
	if c9 == 0 {
		goto q7
	}
	xf = c9
q8:
	*(*int64)(unsafe.Add(a, uint32(ms+IO)+16)) = xf
	Vp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[606]))) = Vp
	Vq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[607]))) = Vq
	ak = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[607])))
	xg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[606])))
	xh = xg + -1
	if 3 < uint64(xh) {
		goto aM
	}
	switch base.I32_wrap_i64(xh) {
	default:
	case 1, 2:
		goto aM
	case 3:
		goto q9
	}
	xi = base.I64_reinterpret_f64(ak)
	if 18444492273895866367 < uint64(xi) {
		goto ra
	}
	xj = xi
rb:
	da = xj
ee:
	IS = *(*int32)(unsafe.Add(a, _consts[40]))
	mw = IS + z
	*(*int32)(unsafe.Add(a, uint32(mw))) = 2
	if da == 0 {
		goto rc
	}
	xl = da
rd:
	*(*int64)(unsafe.Add(a, uint32(mw+8)+16)) = xl
	Vr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[608]))) = Vr
	Vs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[609]))) = Vs
	al = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[609])))
	xm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[608])))
	xn = xm + -1
	if 3 < uint64(xn) {
		goto aN
	}
	switch base.I32_wrap_i64(xn) {
	default:
	case 1, 2:
		goto aN
	case 3:
		goto re
	}
	xo = base.I64_reinterpret_f64(al)
	if 18444492273895866367 < uint64(xo) {
		goto rf
	}
	xp = xo
rg:
	db = xp
ef:
	IV = *(*int32)(unsafe.Add(a, _consts[40]))
	mA = IV + z
	*(*int32)(unsafe.Add(a, uint32(mA))) = 3
	if db == 0 {
		goto rh
	}
	xr = db
ri:
	*(*int64)(unsafe.Add(a, uint32(mA+16)+16)) = xr
	Vt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[610]))) = Vt
	Vu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[611]))) = Vu
	am = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[611])))
	xs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[610])))
	xt = xs + -1
	if 3 < uint64(xt) {
		goto aO
	}
	switch base.I32_wrap_i64(xt) {
	default:
	case 1, 2:
		goto aO
	case 3:
		goto rj
	}
	xu = base.I64_reinterpret_f64(am)
	if 18444492273895866367 < uint64(xu) {
		goto rk
	}
	xv = xu
rl:
	dc = xv
eg:
	IY = *(*int32)(unsafe.Add(a, _consts[40]))
	mE = IY + z
	*(*int32)(unsafe.Add(a, uint32(mE))) = 4
	if dc == 0 {
		goto rm
	}
	xx = dc
rn:
	*(*int64)(unsafe.Add(a, uint32(mE+24)+16)) = xx
	Vv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[612]))) = Vv
	Vw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[613]))) = Vw
	an = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[613])))
	xy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[612])))
	xz = xy + -1
	if 3 < uint64(xz) {
		goto aP
	}
	switch base.I32_wrap_i64(xz) {
	default:
	case 1, 2:
		goto aP
	case 3:
		goto ro
	}
	xA = base.I64_reinterpret_f64(an)
	if 18444492273895866367 < uint64(xA) {
		goto rp
	}
	xB = xA
rq:
	dd = xB
eh:
	I1 = *(*int32)(unsafe.Add(a, _consts[40]))
	mI = I1 + z
	*(*int32)(unsafe.Add(a, uint32(mI))) = 5
	if dd == 0 {
		goto rr
	}
	xD = dd
rs:
	*(*int64)(unsafe.Add(a, uint32(mI+32)+16)) = xD
	*(*int32)(unsafe.Add(a, uint32(ci))) = 5
	xE = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[614]))) = xE
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[615]))) = base.F64_convert_i32_u(z)
	Vx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	Vy = *(*int64)(unsafe.Add(a, uint32(l2)))
	Vz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[615])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[616]))) = Vz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[617]))) = xE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[618]))) = Vy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[619]))) = Vx
	Fn669(m, b+9168, b+5064, b+5048)
	a = m.M
	I2 = m.ExcPending
	if I2 != 0 {
		goto a
	}
	goto c
fO:
	if gI == 0 {
		goto H
	}
	Vb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[620]))) = Vb
	Vc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[621]))) = Vc
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[620])))
	if gJ != 1 {
		goto rt
	}
	AX = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[621])))
	AY = float64(0)
	cg = base.F64_gt(AX, AY) | base.F64_lt(AX, AY)
aQ:
	if cg != 0 {
		goto c
	}
	goto H
rt:
	g9 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[621])))
	if gJ&-129 == 67 {
		ID = 0
		IE = *(*int32)(unsafe.Add(a, _consts[40]))
		IF = *(*int32)(unsafe.Add(a, uint32(IE+base.I32_trunc_sat_f64_u(g9))))
		cg = base.B2i32(IF != ID)
		goto aQ
	}
	if gJ == 4 {
		cg = base.F64_ne(g9, float64(0))
		goto aQ
	}
	cg = base.B2i32(base.I32_trunc_sat_f64_u(g9) != 0)
	goto aQ
ec:
	Fn2001(m, 42, 73624)
	a = m.M
	Jf = m.ExcPending
	if Jf != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q1:
	VA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[622]))) = VA
	VB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[623]))) = VB
	Fn2110(m, b+9104, b+5288, 108584, 1253736)
	a = m.M
	I3 = m.ExcPending
	if I3 != 0 {
		goto a
	}
	xF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[624]))) = xF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[625]))) = xF
	VC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[626]))) = VC
	VD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = VD
	xG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[627])))
	xH = xG + -1
	if 3 < uint64(xH) {
		goto ei
	}
	switch base.I32_wrap_i64(xH) {
	default:
	case 1, 2:
		goto ei
	case 3:
		goto ru
	}
	xI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[626])))
	if 18444492273895866367 < uint64(xI) {
		goto rv
	}
	xJ = xI
rw:
	gK = xJ
ej:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = gK
	VE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = VE
	VF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = VF
	xL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[630])))
	xM = xL + -1
	if 3 < uint64(xM) {
		goto ek
	}
	switch base.I32_wrap_i64(xM) {
	default:
	case 1, 2:
		goto ek
	case 3:
		goto rx
	}
	xN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[629])))
	if 18444492273895866367 < uint64(xN) {
		goto ry
	}
	xO = xN
rz:
	gL = xO
el:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[631]))) = gL
	VG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[632]))) = VG
	VH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[633]))) = VH
	xQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[633])))
	xR = xQ + -1
	if 3 < uint64(xR) {
		goto em
	}
	switch base.I32_wrap_i64(xR) {
	default:
	case 1, 2:
		goto em
	case 3:
		goto rA
	}
	xS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[632])))
	if 18444492273895866367 < uint64(xS) {
		goto rB
	}
	xT = xS
rC:
	gM = xT
en:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[634]))) = gM
	VI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[635]))) = VI
	VJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[636]))) = VJ
	xV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[636])))
	xW = xV + -1
	if 3 < uint64(xW) {
		goto eo
	}
	switch base.I32_wrap_i64(xW) {
	default:
	case 1, 2:
		goto eo
	case 3:
		goto rD
	}
	xX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[635])))
	if 18444492273895866367 < uint64(xX) {
		goto rE
	}
	xY = xX
rF:
	gN = xY
ep:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[637]))) = gN
	VK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638]))) = VK
	VL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639]))) = VL
	x0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	x1 = x0 + -1
	if 3 < uint64(x1) {
		goto eq
	}
	switch base.I32_wrap_i64(x1) {
	default:
	case 1, 2:
		goto eq
	case 3:
		goto rG
	}
	x2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638])))
	if 18444492273895866367 < uint64(x2) {
		goto rH
	}
	x3 = x2
rI:
	gO = x3
er:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[640]))) = gO
	VM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[641]))) = VM
	VN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[642]))) = VN
	VO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	VP = *(*int64)(unsafe.Add(a, uint32(l2)))
	VQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[625])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[643]))) = VQ
	VR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[624])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[644]))) = VR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[645]))) = VP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[646]))) = VO
	Fn1336(m, b+9168, b+5192, b+5176, b+5160, 5, b+7216)
	a = m.M
	Je = m.ExcPending
	if Je != 0 {
		goto a
	}
	goto c
q2:
	IL = Fn2003(m, mo, mn)
	a = m.M
	z = IL
	goto q3
aL:
	c9 = xa<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(aj)) | -2251799813685248
	goto ed
q4:
	if base.F64_ge(aj, float64(0)) == 0 {
		goto rJ
	}
	if base.F64_lt(aj, float64(4.294967296e+09)) != 0 {
		goto aL
	}
rJ:
	if base.F64_ge(aj, float64(2.251799813685248e+15)) == 0 {
		goto es
	}
	if base.F64_lt(aj, float64(2.251804108652544e+15)) == 0 {
		goto es
	}
	mr = base.I32_trunc_sat_f64_u(base.F64_add(aj, float64(-2.251799813685248e+15)))
rK:
	c9 = base.I64_extend_i32_u(mr) | -2212217395085312
	goto ed
q5:
	xd = 9221120237041090560
	goto q6
es:
	IM = 0
	mp = Fn1981(m, IM, 4)
	a = m.M
	IN = *(*int32)(unsafe.Add(a, _consts[40]))
	e1 = mp + IN
	xe = base.I64_trunc_sat_f64_u(base.F64_abs(aj))
	*(*int64)(unsafe.Add(a, uint32(e1)+8)) = xe
	*(*int32)(unsafe.Add(a, uint32(e1))) = base.F64_lt(aj, float64(0))
	if uint64(xe) < 4294967296 {
		goto rL
	}
	mq = 2
rM:
	*(*int32)(unsafe.Add(a, uint32(e1)+4)) = mq
	mr = mp
	goto rK
rL:
	mq = 1
	goto rM
q7:
	xf = -2243003720663040
	goto q8
aM:
	da = xg<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(ak)) | -2251799813685248
	goto ee
q9:
	if base.F64_ge(ak, float64(0)) == 0 {
		goto rN
	}
	if base.F64_lt(ak, float64(4.294967296e+09)) != 0 {
		goto aM
	}
rN:
	if base.F64_ge(ak, float64(2.251799813685248e+15)) == 0 {
		goto et
	}
	if base.F64_lt(ak, float64(2.251804108652544e+15)) == 0 {
		goto et
	}
	mv = base.I32_trunc_sat_f64_u(base.F64_add(ak, float64(-2.251799813685248e+15)))
rO:
	da = base.I64_extend_i32_u(mv) | -2212217395085312
	goto ee
ra:
	xj = 9221120237041090560
	goto rb
et:
	IQ = 0
	mt = Fn1981(m, IQ, 4)
	a = m.M
	IR = *(*int32)(unsafe.Add(a, _consts[40]))
	e2 = mt + IR
	xk = base.I64_trunc_sat_f64_u(base.F64_abs(ak))
	*(*int64)(unsafe.Add(a, uint32(e2)+8)) = xk
	*(*int32)(unsafe.Add(a, uint32(e2))) = base.F64_lt(ak, float64(0))
	if uint64(xk) < 4294967296 {
		goto rP
	}
	mu = 2
rQ:
	*(*int32)(unsafe.Add(a, uint32(e2)+4)) = mu
	mv = mt
	goto rO
rP:
	mu = 1
	goto rQ
rc:
	xl = -2243003720663040
	goto rd
aN:
	db = xm<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(al)) | -2251799813685248
	goto ef
re:
	if base.F64_ge(al, float64(0)) == 0 {
		goto rR
	}
	if base.F64_lt(al, float64(4.294967296e+09)) != 0 {
		goto aN
	}
rR:
	if base.F64_ge(al, float64(2.251799813685248e+15)) == 0 {
		goto eu
	}
	if base.F64_lt(al, float64(2.251804108652544e+15)) == 0 {
		goto eu
	}
	mz = base.I32_trunc_sat_f64_u(base.F64_add(al, float64(-2.251799813685248e+15)))
rS:
	db = base.I64_extend_i32_u(mz) | -2212217395085312
	goto ef
rf:
	xp = 9221120237041090560
	goto rg
eu:
	IT = 0
	mx = Fn1981(m, IT, 4)
	a = m.M
	IU = *(*int32)(unsafe.Add(a, _consts[40]))
	e3 = mx + IU
	xq = base.I64_trunc_sat_f64_u(base.F64_abs(al))
	*(*int64)(unsafe.Add(a, uint32(e3)+8)) = xq
	*(*int32)(unsafe.Add(a, uint32(e3))) = base.F64_lt(al, float64(0))
	if uint64(xq) < 4294967296 {
		goto rT
	}
	my = 2
rU:
	*(*int32)(unsafe.Add(a, uint32(e3)+4)) = my
	mz = mx
	goto rS
rT:
	my = 1
	goto rU
rh:
	xr = -2243003720663040
	goto ri
aO:
	dc = xs<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(am)) | -2251799813685248
	goto eg
rj:
	if base.F64_ge(am, float64(0)) == 0 {
		goto rV
	}
	if base.F64_lt(am, float64(4.294967296e+09)) != 0 {
		goto aO
	}
rV:
	if base.F64_ge(am, float64(2.251799813685248e+15)) == 0 {
		goto ev
	}
	if base.F64_lt(am, float64(2.251804108652544e+15)) == 0 {
		goto ev
	}
	mD = base.I32_trunc_sat_f64_u(base.F64_add(am, float64(-2.251799813685248e+15)))
rW:
	dc = base.I64_extend_i32_u(mD) | -2212217395085312
	goto eg
rk:
	xv = 9221120237041090560
	goto rl
ev:
	IW = 0
	mB = Fn1981(m, IW, 4)
	a = m.M
	IX = *(*int32)(unsafe.Add(a, _consts[40]))
	e4 = mB + IX
	xw = base.I64_trunc_sat_f64_u(base.F64_abs(am))
	*(*int64)(unsafe.Add(a, uint32(e4)+8)) = xw
	*(*int32)(unsafe.Add(a, uint32(e4))) = base.F64_lt(am, float64(0))
	if uint64(xw) < 4294967296 {
		goto rX
	}
	mC = 2
rY:
	*(*int32)(unsafe.Add(a, uint32(e4)+4)) = mC
	mD = mB
	goto rW
rX:
	mC = 1
	goto rY
rm:
	xx = -2243003720663040
	goto rn
aP:
	dd = xy<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(an)) | -2251799813685248
	goto eh
ro:
	if base.F64_ge(an, float64(0)) == 0 {
		goto rZ
	}
	if base.F64_lt(an, float64(4.294967296e+09)) != 0 {
		goto aP
	}
rZ:
	if base.F64_ge(an, float64(2.251799813685248e+15)) == 0 {
		goto ew
	}
	if base.F64_lt(an, float64(2.251804108652544e+15)) == 0 {
		goto ew
	}
	mH = base.I32_trunc_sat_f64_u(base.F64_add(an, float64(-2.251799813685248e+15)))
r0:
	dd = base.I64_extend_i32_u(mH) | -2212217395085312
	goto eh
rp:
	xB = 9221120237041090560
	goto rq
ew:
	IZ = 0
	mF = Fn1981(m, IZ, 4)
	a = m.M
	I0 = *(*int32)(unsafe.Add(a, _consts[40]))
	e5 = mF + I0
	xC = base.I64_trunc_sat_f64_u(base.F64_abs(an))
	*(*int64)(unsafe.Add(a, uint32(e5)+8)) = xC
	*(*int32)(unsafe.Add(a, uint32(e5))) = base.F64_lt(an, float64(0))
	if uint64(xC) < 4294967296 {
		goto r1
	}
	mG = 2
r2:
	*(*int32)(unsafe.Add(a, uint32(e5)+4)) = mG
	mH = mF
	goto r0
r1:
	mG = 1
	goto r2
rr:
	xD = -2243003720663040
	goto rs
ex:
	gK = xG<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(AZ)) | -2251799813685248
	goto ej
ei:
	Zk = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[626])))
	AZ = Zk
	goto ex
ru:
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[626])))
	if base.F64_ge(aQ, float64(0)) == 0 {
		goto r3
	}
	if base.F64_lt(aQ, float64(4.294967296e+09)) != 0 {
		AZ = aQ
		goto ex
	}
r3:
	if base.F64_ge(aQ, float64(2.251799813685248e+15)) == 0 {
		goto ey
	}
	if base.F64_lt(aQ, float64(2.251804108652544e+15)) == 0 {
		goto ey
	}
	mL = base.I32_trunc_sat_f64_u(base.F64_add(aQ, float64(-2.251799813685248e+15)))
r4:
	gK = base.I64_extend_i32_u(mL) | -2212217395085312
	goto ej
rv:
	xJ = 9221120237041090560
	goto rw
ey:
	I4 = 0
	mJ = Fn1981(m, I4, 4)
	a = m.M
	I5 = *(*int32)(unsafe.Add(a, _consts[40]))
	e6 = mJ + I5
	xK = base.I64_trunc_sat_f64_u(base.F64_abs(aQ))
	*(*int64)(unsafe.Add(a, uint32(e6)+8)) = xK
	*(*int32)(unsafe.Add(a, uint32(e6))) = base.F64_lt(aQ, float64(0))
	if uint64(xK) < 4294967296 {
		goto r5
	}
	mK = 2
r6:
	*(*int32)(unsafe.Add(a, uint32(e6)+4)) = mK
	mL = mJ
	goto r4
r5:
	mK = 1
	goto r6
ez:
	gL = xL<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(A0)) | -2251799813685248
	goto el
ek:
	Zl = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[629])))
	A0 = Zl
	goto ez
rx:
	aR = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[629])))
	if base.F64_ge(aR, float64(0)) == 0 {
		goto r7
	}
	if base.F64_lt(aR, float64(4.294967296e+09)) != 0 {
		A0 = aR
		goto ez
	}
r7:
	if base.F64_ge(aR, float64(2.251799813685248e+15)) == 0 {
		goto eA
	}
	if base.F64_lt(aR, float64(2.251804108652544e+15)) == 0 {
		goto eA
	}
	mO = base.I32_trunc_sat_f64_u(base.F64_add(aR, float64(-2.251799813685248e+15)))
r8:
	gL = base.I64_extend_i32_u(mO) | -2212217395085312
	goto el
ry:
	xO = 9221120237041090560
	goto rz
eA:
	I6 = 0
	mM = Fn1981(m, I6, 4)
	a = m.M
	I7 = *(*int32)(unsafe.Add(a, _consts[40]))
	e7 = mM + I7
	xP = base.I64_trunc_sat_f64_u(base.F64_abs(aR))
	*(*int64)(unsafe.Add(a, uint32(e7)+8)) = xP
	*(*int32)(unsafe.Add(a, uint32(e7))) = base.F64_lt(aR, float64(0))
	if uint64(xP) < 4294967296 {
		goto r9
	}
	mN = 2
sa:
	*(*int32)(unsafe.Add(a, uint32(e7)+4)) = mN
	mO = mM
	goto r8
r9:
	mN = 1
	goto sa
eB:
	gM = xQ<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(A1)) | -2251799813685248
	goto en
em:
	Zm = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[632])))
	A1 = Zm
	goto eB
rA:
	aS = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[632])))
	if base.F64_ge(aS, float64(0)) == 0 {
		goto sb
	}
	if base.F64_lt(aS, float64(4.294967296e+09)) != 0 {
		A1 = aS
		goto eB
	}
sb:
	if base.F64_ge(aS, float64(2.251799813685248e+15)) == 0 {
		goto eC
	}
	if base.F64_lt(aS, float64(2.251804108652544e+15)) == 0 {
		goto eC
	}
	mR = base.I32_trunc_sat_f64_u(base.F64_add(aS, float64(-2.251799813685248e+15)))
sc:
	gM = base.I64_extend_i32_u(mR) | -2212217395085312
	goto en
rB:
	xT = 9221120237041090560
	goto rC
eC:
	I8 = 0
	mP = Fn1981(m, I8, 4)
	a = m.M
	I9 = *(*int32)(unsafe.Add(a, _consts[40]))
	e8 = mP + I9
	xU = base.I64_trunc_sat_f64_u(base.F64_abs(aS))
	*(*int64)(unsafe.Add(a, uint32(e8)+8)) = xU
	*(*int32)(unsafe.Add(a, uint32(e8))) = base.F64_lt(aS, float64(0))
	if uint64(xU) < 4294967296 {
		goto sd
	}
	mQ = 2
se:
	*(*int32)(unsafe.Add(a, uint32(e8)+4)) = mQ
	mR = mP
	goto sc
sd:
	mQ = 1
	goto se
eD:
	gN = xV<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(A2)) | -2251799813685248
	goto ep
eo:
	Zn = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[635])))
	A2 = Zn
	goto eD
rD:
	aT = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[635])))
	if base.F64_ge(aT, float64(0)) == 0 {
		goto sf
	}
	if base.F64_lt(aT, float64(4.294967296e+09)) != 0 {
		A2 = aT
		goto eD
	}
sf:
	if base.F64_ge(aT, float64(2.251799813685248e+15)) == 0 {
		goto eE
	}
	if base.F64_lt(aT, float64(2.251804108652544e+15)) == 0 {
		goto eE
	}
	mU = base.I32_trunc_sat_f64_u(base.F64_add(aT, float64(-2.251799813685248e+15)))
sg:
	gN = base.I64_extend_i32_u(mU) | -2212217395085312
	goto ep
rE:
	xY = 9221120237041090560
	goto rF
eE:
	Ja = 0
	mS = Fn1981(m, Ja, 4)
	a = m.M
	Jb = *(*int32)(unsafe.Add(a, _consts[40]))
	e9 = mS + Jb
	xZ = base.I64_trunc_sat_f64_u(base.F64_abs(aT))
	*(*int64)(unsafe.Add(a, uint32(e9)+8)) = xZ
	*(*int32)(unsafe.Add(a, uint32(e9))) = base.F64_lt(aT, float64(0))
	if uint64(xZ) < 4294967296 {
		goto sh
	}
	mT = 2
si:
	*(*int32)(unsafe.Add(a, uint32(e9)+4)) = mT
	mU = mS
	goto sg
sh:
	mT = 1
	goto si
eF:
	gO = x0<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(A3)) | -2251799813685248
	goto er
eq:
	Zo = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[638])))
	A3 = Zo
	goto eF
rG:
	aU = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[638])))
	if base.F64_ge(aU, float64(0)) == 0 {
		goto sj
	}
	if base.F64_lt(aU, float64(4.294967296e+09)) != 0 {
		A3 = aU
		goto eF
	}
sj:
	if base.F64_ge(aU, float64(2.251799813685248e+15)) == 0 {
		goto eG
	}
	if base.F64_lt(aU, float64(2.251804108652544e+15)) == 0 {
		goto eG
	}
	mX = base.I32_trunc_sat_f64_u(base.F64_add(aU, float64(-2.251799813685248e+15)))
sk:
	gO = base.I64_extend_i32_u(mX) | -2212217395085312
	goto er
rH:
	x3 = 9221120237041090560
	goto rI
eG:
	Jc = 0
	mV = Fn1981(m, Jc, 4)
	a = m.M
	Jd = *(*int32)(unsafe.Add(a, _consts[40]))
	fa = mV + Jd
	x4 = base.I64_trunc_sat_f64_u(base.F64_abs(aU))
	*(*int64)(unsafe.Add(a, uint32(fa)+8)) = x4
	*(*int32)(unsafe.Add(a, uint32(fa))) = base.F64_lt(aU, float64(0))
	if uint64(x4) < 4294967296 {
		goto sl
	}
	mW = 2
sm:
	*(*int32)(unsafe.Add(a, uint32(fa)+4)) = mW
	mX = mV
	goto sk
sl:
	mW = 1
	goto sm
fC:
	yf = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = yf
	yg = 4680763935954042880
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[648]))) = yg
	V6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = V6
	V7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = V7
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = yg
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = yf
	V8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = V8
	V9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = V9
	Fn229(m, b+11488, l1, b+1560, b+1544, b+1528)
	a = m.M
	Jl = m.ExcPending
	if Jl != 0 {
		goto a
	}
	goto c
fB:
	yd = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[649]))) = yd
	ye = 4680762836442415104
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[650]))) = ye
	V2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = V2
	V3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = V3
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = ye
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = yd
	V4 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = V4
	V5 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = V5
	Fn229(m, b+11488, l1, b+1640, b+1624, b+1608)
	a = m.M
	Jk = m.ExcPending
	if Jk != 0 {
		goto a
	}
	goto c
fv:
	Wa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = Wa
	Wb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = Wb
	Fn1308(m, b+9392, b+872)
	a = m.M
	Jp = m.ExcPending
	if Jp != 0 {
		goto a
	}
	goto fw
a9:
	yi = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[651]))) = yi
	yj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[652]))) = yj
	Wh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = Wh
	Wi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = Wi
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = yj
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = yi
	Fn1301(m, b+7056, b+824, b+808)
	a = m.M
	Js = m.ExcPending
	if Js != 0 {
		goto a
	}
	Wj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[653])))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = Wj
	Wk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[654])))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = Wk
	mY = b + 792
	mZ = 87808
	m0 = 1
	yk = *(*int64)(unsafe.Add(a, uint32(mY)+8))
	if yk&-129 == 67 {
		goto sn
	}
	cj = 0
aR:
	if cj != 0 {
		goto so
	}
	yl = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[655]))) = yl
	ym = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[656]))) = ym
	Wl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = Wl
	Wm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = Wm
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ym
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = yl
	Fn1301(m, b+7024, b+776, b+760)
	a = m.M
	Jw = m.ExcPending
	if Jw != 0 {
		goto a
	}
	Wn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[657])))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = Wn
	Wo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[658])))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = Wo
	m7 = b + 744
	m8 = 87816
	m9 = 1
	yn = *(*int64)(unsafe.Add(a, uint32(m7)+8))
	if yn&-129 == 67 {
		goto sp
	}
	ck = 0
aS:
	if ck == 0 {
		goto E
	}
so:
	yo = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = yo
	yp = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = yp
	Wp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = Wp
	Wq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = Wq
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = yp
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = yo
	Fn1301(m, b+6992, b+728, b+712)
	a = m.M
	JA = m.ExcPending
	if JA != 0 {
		goto a
	}
	Wr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[661])))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = Wr
	Ws = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[662])))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = Ws
	ng = b + 696
	nh = 87824
	ni = 1
	yq = *(*int64)(unsafe.Add(a, uint32(ng)+8))
	if yq&-129 == 67 {
		goto sq
	}
	cl = 0
aT:
	if cl != 0 {
		goto c
	}
	yr = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[663]))) = yr
	ys = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[664]))) = ys
	Wt = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = Wt
	Wu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = Wu
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ys
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = yr
	Fn1301(m, b+6960, b+680, b+664)
	a = m.M
	JE = m.ExcPending
	if JE != 0 {
		goto a
	}
	Wv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[665])))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = Wv
	Ww = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[666])))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = Ww
	np = b + 648
	nq = 87832
	nr = 1
	yt = *(*int64)(unsafe.Add(a, uint32(np)+8))
	if yt&-129 == 67 {
		goto sr
	}
	cm = 0
aU:
	if cm != 0 {
		goto c
	}
	goto E
fx:
	Wd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = Wd
	We = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = We
	Wf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = Wf
	Wg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = Wg
	Jq = Fn2105(m, b+856, b+840)
	a = m.M
	Jr = m.ExcPending
	if Jr != 0 {
		goto a
	}
	if Jq != -1 {
		goto E
	}
	goto a9
sn:
	Zr = *(*float64)(unsafe.Add(a, uint32(mY)))
	fb = base.I32_trunc_sat_f64_u(Zr)
	if mZ == fb {
		cj = 1
		goto aR
	}
	Jt = 0
	m1 = *(*int32)(unsafe.Add(a, _consts[40]))
	m2 = m1 + fb
	Ju = *(*int32)(unsafe.Add(a, uint32(m2)))
	if Ju != m0 {
		ff = Jt
		goto aV
	}
	if yk == 195 {
		goto ss
	}
	Jv = Fn2091(m, mZ, fb, m0)
	a = m.M
	cj = Jv
	goto aR
aV:
	cj = ff
	goto aR
ss:
	fc = m2 + 4
	fd = m1 + 87812
	fe = 0
st:
	m3 = int32(*(*uint8)(unsafe.Add(a, uint32(fc))))
	m4 = int32(*(*uint8)(unsafe.Add(a, uint32(fd))))
	m5 = base.B2i32(m3 == m4)
	if m3 != m4 {
		ff = m5
		goto aV
	}
	m6 = 1
	if fe != 0 {
		fc = fc + m6
		fd = fd + m6
		fe = fe + -1
		goto st
	}
	ff = m5
	goto aV
sp:
	Zs = *(*float64)(unsafe.Add(a, uint32(m7)))
	fg = base.I32_trunc_sat_f64_u(Zs)
	if m8 == fg {
		ck = 1
		goto aS
	}
	Jx = 0
	na = *(*int32)(unsafe.Add(a, _consts[40]))
	nb = na + fg
	Jy = *(*int32)(unsafe.Add(a, uint32(nb)))
	if Jy != m9 {
		fk = Jx
		goto aW
	}
	if yn == 195 {
		goto su
	}
	Jz = Fn2091(m, m8, fg, m9)
	a = m.M
	ck = Jz
	goto aS
aW:
	ck = fk
	goto aS
su:
	fh = nb + 4
	fi = na + 87820
	fj = 0
sv:
	nc = int32(*(*uint8)(unsafe.Add(a, uint32(fh))))
	nd = int32(*(*uint8)(unsafe.Add(a, uint32(fi))))
	ne = base.B2i32(nc == nd)
	if nc != nd {
		fk = ne
		goto aW
	}
	nf = 1
	if fj != 0 {
		fh = fh + nf
		fi = fi + nf
		fj = fj + -1
		goto sv
	}
	fk = ne
	goto aW
sq:
	Zt = *(*float64)(unsafe.Add(a, uint32(ng)))
	fl = base.I32_trunc_sat_f64_u(Zt)
	if nh == fl {
		cl = 1
		goto aT
	}
	JB = 0
	nj = *(*int32)(unsafe.Add(a, _consts[40]))
	nk = nj + fl
	JC = *(*int32)(unsafe.Add(a, uint32(nk)))
	if JC != ni {
		fp = JB
		goto aX
	}
	if yq == 195 {
		goto sw
	}
	JD = Fn2091(m, nh, fl, ni)
	a = m.M
	cl = JD
	goto aT
aX:
	cl = fp
	goto aT
sw:
	fm = nk + 4
	fn = nj + 87828
	fo = 0
sx:
	nl = int32(*(*uint8)(unsafe.Add(a, uint32(fm))))
	nm = int32(*(*uint8)(unsafe.Add(a, uint32(fn))))
	nn = base.B2i32(nl == nm)
	if nl != nm {
		fp = nn
		goto aX
	}
	no = 1
	if fo != 0 {
		fm = fm + no
		fn = fn + no
		fo = fo + -1
		goto sx
	}
	fp = nn
	goto aX
sr:
	Zu = *(*float64)(unsafe.Add(a, uint32(np)))
	fq = base.I32_trunc_sat_f64_u(Zu)
	if nq == fq {
		cm = 1
		goto aU
	}
	JF = 0
	ns = *(*int32)(unsafe.Add(a, _consts[40]))
	nt = ns + fq
	JG = *(*int32)(unsafe.Add(a, uint32(nt)))
	if JG != nr {
		fu = JF
		goto aY
	}
	if yt == 195 {
		goto sy
	}
	JH = Fn2091(m, nq, fq, nr)
	a = m.M
	cm = JH
	goto aU
aY:
	cm = fu
	goto aU
sy:
	fr = nt + 4
	fs = ns + 87836
	ft = 0
sz:
	nu = int32(*(*uint8)(unsafe.Add(a, uint32(fr))))
	nv = int32(*(*uint8)(unsafe.Add(a, uint32(fs))))
	nw = base.B2i32(nu == nv)
	if nu != nv {
		fu = nw
		goto aY
	}
	nx = 1
	if ft != 0 {
		fr = fr + nx
		fs = fs + nx
		ft = ft + -1
		goto sz
	}
	fu = nw
	goto aY
F:
	WC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = WC
	WD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = WD
	goto ba
fy:
	if yv == 0 {
		goto F
	}
	WA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = WA
	WB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = WB
	fv = b + 600
	gP = *(*int64)(unsafe.Add(a, uint32(fv)+8))
	if gP != 1 {
		goto sA
	}
	A6 = *(*float64)(unsafe.Add(a, uint32(fv)))
	A7 = float64(0)
	cn = base.F64_gt(A6, A7) | base.F64_lt(A6, A7)
aZ:
	if cn != 0 {
		goto ba
	}
	goto F
sA:
	hb = *(*float64)(unsafe.Add(a, uint32(fv)))
	if gP&-129 == 67 {
		JJ = 0
		JK = *(*int32)(unsafe.Add(a, _consts[40]))
		JL = *(*int32)(unsafe.Add(a, uint32(JK+base.I32_trunc_sat_f64_u(hb))))
		cn = base.B2i32(JL != JJ)
		goto aZ
	}
	if gP == 4 {
		cn = base.F64_ne(hb, float64(0))
		goto aZ
	}
	cn = base.B2i32(base.I32_trunc_sat_f64_u(hb) != 0)
	goto aZ
bb:
	nz = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	switch nz {
	case 0:
		goto sB
	case 1:
		goto sC
	case 2:
		goto sD
	case 3, 4, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66:
		goto sE
	case 5:
		goto sF
	case 6:
		goto sG
	case 33:
		goto sH
	case 67:
		goto eH
	default:
	}
	if nz == 195 {
		goto eH
	}
sE:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = 4665148671816368128
f:
	WP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = WP
	WQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = WQ
	nC = b + 536
	nD = 7648
	nE = 8
	yA = *(*int64)(unsafe.Add(a, uint32(nC)+8))
	if yA&-129 == 67 {
		goto sI
	}
	bu = 0
x:
	if bu != 0 {
		goto c
	}
	WV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = WV
	WW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = WW
	nF = b + 520
	nG = 73224
	nH = 6
	yB = *(*int64)(unsafe.Add(a, uint32(nF)+8))
	if yB&-129 == 67 {
		goto sJ
	}
	bv = 0
y:
	if bv != 0 {
		goto c
	}
	WX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = WX
	WY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = WY
	nI = b + 504
	nJ = 73208
	nK = 7
	yC = *(*int64)(unsafe.Add(a, uint32(nI)+8))
	if yC&-129 == 67 {
		goto sK
	}
	bw = 0
z:
	if bw == 0 {
		goto eI
	}
	WZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = WZ
	W0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = W0
	Fn1319(m, b+9312, b+488)
	a = m.M
	Kc = m.ExcPending
	if Kc != 0 {
		goto a
	}
	de = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[667]))) = de
	yD = 4617315517961601024
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[668]))) = yD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[669]))) = de
	yE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[670]))) = yE
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = yE
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = yD
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = de
	W1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = W1
	W2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = W2
	Fn1317(m, b+9136, b+472, b+456, b+440)
	a = m.M
	Kd = m.ExcPending
	if Kd != 0 {
		goto a
	}
	W3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = W3
	W4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = W4
	nL = b + 424
	nM = 87840
	nN = 5
	yF = *(*int64)(unsafe.Add(a, uint32(nL)+8))
	if yF&-129 == 67 {
		goto sL
	}
	bx = 0
A:
	if bx != 0 {
		goto eI
	}
	W5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = W5
	W6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = W6
	nO = b + 408
	nP = 87856
	nQ = 5
	yG = *(*int64)(unsafe.Add(a, uint32(nO)+8))
	if yG&-129 == 67 {
		goto sM
	}
	by = 0
B:
	if by == 0 {
		goto c
	}
eI:
	df = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = df
	W7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = W7
	if df == 0 {
		goto bc
	}
	if df != 7 {
		goto sN
	}
	ZD = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	if base.I32_trunc_sat_f64_u(ZD) == 0 {
		goto bc
	}
sN:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ha
	W8 = int64(*(*uint8)(unsafe.Add(a, uint32(p)+640)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = W8
	ZE = *(*float64)(unsafe.Add(a, uint32(p)+632))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ZE
	Ks = base.B2i32(33030144 <= uint32(b+11488))
	if 33030144 <= uint32(b+11488) {
		goto eJ
	}
	Kt = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(Kt-(b+11488)) < 131073 {
		goto eJ
	}
	Fn474(m, b+11488)
	a = m.M
	Ku = m.ExcPending
	if Ku != 0 {
		goto a
	}
eJ:
	ZF = *(*float64)(unsafe.Add(a, uint32(p)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[499]))) = ZF
	yH = int64(*(*uint8)(unsafe.Add(a, uint32(p)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[500]))) = yH
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = yH
	W9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[499])))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = W9
	Fn2110(m, b+11456, b+392, 86240, 1089864)
	a = m.M
	Kv = m.ExcPending
	if Kv != 0 {
		goto a
	}
	Xa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[501])))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = Xa
	Xb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[502])))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = Xb
	Xc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[499])))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = Xc
	Xd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[500])))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = Xd
	Xe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = Xe
	Xf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = Xf
	Fn1300(m, b+9280, b+376, b+360, b+344)
	a = m.M
	Kw = m.ExcPending
	if Kw != 0 {
		goto a
	}
	Xg = int64(*(*uint8)(unsafe.Add(a, uint32(p)+672)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = Xg
	ZG = *(*float64)(unsafe.Add(a, uint32(p)+664))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = ZG
	Xh = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = Xh
	Xi = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = Xi
	Fn364(m, b+9232, l1, b+328)
	a = m.M
	Kx = m.ExcPending
	if Kx != 0 {
		goto a
	}
	if 33030144 <= uint32(b+11488) {
		goto eK
	}
	Ky = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(Ky-(b+11488)) < 131073 {
		goto eK
	}
	Fn474(m, b+11488)
	a = m.M
	Kz = m.ExcPending
	if Kz != 0 {
		goto a
	}
eK:
	ZH = *(*float64)(unsafe.Add(a, uint32(p)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[499]))) = ZH
	yI = int64(*(*uint8)(unsafe.Add(a, uint32(p)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[500]))) = yI
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = yI
	Xj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[499])))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = Xj
	Fn2110(m, b+11456, b+312, 86240, 1089864)
	a = m.M
	KA = m.ExcPending
	if KA != 0 {
		goto a
	}
	Xk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[501])))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = Xk
	Xl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[502])))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = Xl
	Xm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[499])))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Xm
	Xn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[500])))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = Xn
	Xo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = Xo
	Xp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = Xp
	Fn1300(m, b+9216, b+296, b+280, b+264)
	a = m.M
	KB = m.ExcPending
	if KB != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = ha
	Xq = int64(*(*uint8)(unsafe.Add(a, uint32(p)+416)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = Xq
	ZI = *(*float64)(unsafe.Add(a, uint32(p)+408))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = ZI
	if base.I32_wrap_i64(df) != 72 {
		goto sO
	}
	nR = int32(*(*uint8)(unsafe.Add(a, _consts[148])))
	nS = 72
	nT = int32(*(*uint16)(unsafe.Add(a, uint32(nR<<1)+uint32(_consts[120]))))
	fN = nR * 12
	cp = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[121])))
	KC = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[122])))
	if uint32(KC) <= uint32(cp) {
		goto sP
	}
	*(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[121]))) = cp + nT
	KD = *(*int32)(unsafe.Add(a, _consts[123]))
	*(*uint8)(unsafe.Add(a, uint32(KD+int32(uint32(cp)>>4)))) = uint8(nS)
	A = cp
sQ:
	cq = ny + A
	*(*int64)(unsafe.Add(a, uint32(cq)+8)) = 5
	*(*int32)(unsafe.Add(a, uint32(cq)+4)) = A + 16
	*(*int32)(unsafe.Add(a, uint32(cq))) = 0
	Xr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Xr
	Xs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Xs
	nU = b + 104
	ao = *(*float64)(unsafe.Add(a, uint32(nU)))
	yJ = *(*int64)(unsafe.Add(a, uint32(nU)+8))
	yK = yJ + -1
	if 3 < uint64(yK) {
		goto a0
	}
	switch base.I32_wrap_i64(yK) {
	default:
	case 1, 2:
		goto a0
	case 3:
		goto sR
	}
	yL = base.I64_reinterpret_f64(ao)
	if 18444492273895866367 < uint64(yL) {
		goto sS
	}
	yM = yL
sT:
	dg = yM
eL:
	KH = 0
	KI = *(*int32)(unsafe.Add(a, _consts[40]))
	nY = KI + A
	*(*int32)(unsafe.Add(a, uint32(nY))) = 1
	if dg == 0 {
		goto sU
	}
	yO = dg
sV:
	*(*int64)(unsafe.Add(a, uint32(nY+KH)+16)) = yO
	Xt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Xt
	Xu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Xu
	nZ = b + 88
	ap = *(*float64)(unsafe.Add(a, uint32(nZ)))
	yP = *(*int64)(unsafe.Add(a, uint32(nZ)+8))
	yQ = yP + -1
	if 3 < uint64(yQ) {
		goto a1
	}
	switch base.I32_wrap_i64(yQ) {
	default:
	case 1, 2:
		goto a1
	case 3:
		goto sW
	}
	yR = base.I64_reinterpret_f64(ap)
	if 18444492273895866367 < uint64(yR) {
		goto sX
	}
	yS = yR
sY:
	dh = yS
eM:
	KL = *(*int32)(unsafe.Add(a, _consts[40]))
	n3 = KL + A
	*(*int32)(unsafe.Add(a, uint32(n3))) = 2
	if dh == 0 {
		goto sZ
	}
	yU = dh
s0:
	*(*int64)(unsafe.Add(a, uint32(n3+8)+16)) = yU
	Xv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Xv
	Xw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Xw
	n4 = b + 72
	aq = *(*float64)(unsafe.Add(a, uint32(n4)))
	yV = *(*int64)(unsafe.Add(a, uint32(n4)+8))
	yW = yV + -1
	if 3 < uint64(yW) {
		goto a2
	}
	switch base.I32_wrap_i64(yW) {
	default:
	case 1, 2:
		goto a2
	case 3:
		goto s1
	}
	yX = base.I64_reinterpret_f64(aq)
	if 18444492273895866367 < uint64(yX) {
		goto s2
	}
	yY = yX
s3:
	di = yY
eN:
	KO = *(*int32)(unsafe.Add(a, _consts[40]))
	n8 = KO + A
	*(*int32)(unsafe.Add(a, uint32(n8))) = 3
	if di == 0 {
		goto s4
	}
	y0 = di
s5:
	*(*int64)(unsafe.Add(a, uint32(n8+16)+16)) = y0
	Xx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Xx
	Xy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Xy
	n9 = b + 56
	ar = *(*float64)(unsafe.Add(a, uint32(n9)))
	y1 = *(*int64)(unsafe.Add(a, uint32(n9)+8))
	y2 = y1 + -1
	if 3 < uint64(y2) {
		goto a3
	}
	switch base.I32_wrap_i64(y2) {
	default:
	case 1, 2:
		goto a3
	case 3:
		goto s6
	}
	y3 = base.I64_reinterpret_f64(ar)
	if 18444492273895866367 < uint64(y3) {
		goto s7
	}
	y4 = y3
s8:
	dj = y4
eO:
	KR = *(*int32)(unsafe.Add(a, _consts[40]))
	od = KR + A
	*(*int32)(unsafe.Add(a, uint32(od))) = 4
	if dj == 0 {
		goto s9
	}
	y6 = dj
ta:
	*(*int64)(unsafe.Add(a, uint32(od+24)+16)) = y6
	Xz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Xz
	XA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = XA
	oe = b + 40
	as = *(*float64)(unsafe.Add(a, uint32(oe)))
	y7 = *(*int64)(unsafe.Add(a, uint32(oe)+8))
	y8 = y7 + -1
	if 3 < uint64(y8) {
		goto a4
	}
	switch base.I32_wrap_i64(y8) {
	default:
	case 1, 2:
		goto a4
	case 3:
		goto tb
	}
	y9 = base.I64_reinterpret_f64(as)
	if 18444492273895866367 < uint64(y9) {
		goto tc
	}
	za = y9
td:
	dk = za
eP:
	KU = *(*int32)(unsafe.Add(a, _consts[40]))
	oi = KU + A
	*(*int32)(unsafe.Add(a, uint32(oi))) = 5
	if dk == 0 {
		goto te
	}
	zc = dk
tf:
	*(*int64)(unsafe.Add(a, uint32(oi+32)+16)) = zc
	*(*int32)(unsafe.Add(a, uint32(cq))) = 5
	zd = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[671]))) = zd
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[672]))) = base.F64_convert_i32_u(A)
	XB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	XC = *(*int64)(unsafe.Add(a, uint32(l2)))
	XD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[672])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = XD
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = zd
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = XC
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = XB
	Fn669(m, b+9168, b+24, b+8)
	a = m.M
	KV = m.ExcPending
	if KV != 0 {
		goto a
	}
	goto c
fz:
	if yw == 0 {
		goto c
	}
	WI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = WI
	WJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = WJ
	fw = b + 568
	gQ = *(*int64)(unsafe.Add(a, uint32(fw)+8))
	if gQ != 1 {
		goto tg
	}
	Ba = *(*float64)(unsafe.Add(a, uint32(fw)))
	Bb = float64(0)
	co = base.F64_gt(Ba, Bb) | base.F64_lt(Ba, Bb)
a5:
	if co == 0 {
		goto c
	}
	goto bb
tg:
	hc = *(*float64)(unsafe.Add(a, uint32(fw)))
	if gQ&-129 == 67 {
		JN = 0
		JO = *(*int32)(unsafe.Add(a, _consts[40]))
		JP = *(*int32)(unsafe.Add(a, uint32(JO+base.I32_trunc_sat_f64_u(hc))))
		co = base.B2i32(JP != JN)
		goto a5
	}
	if gQ == 4 {
		co = base.F64_ne(hc, float64(0))
		goto a5
	}
	co = base.B2i32(base.I32_trunc_sat_f64_u(hc) != 0)
	goto a5
eH:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = 4642648265865560064
	goto f
sH:
	WK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = WK
	WL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = WL
	JQ = 0
	JR = m.G0
	l = JR - 48
	m.G0 = l
	nA = *(*int32)(unsafe.Add(a, _consts[40]))
	Zw = *(*float64)(unsafe.Add(a, uint32(b+552)))
	fx = nA + base.I32_trunc_sat_f64_u(Zw)
	JS = *(*int32)(unsafe.Add(a, uint32(fx)))
	if JS == JQ {
		goto th
	}
	JT = *(*int32)(unsafe.Add(a, uint32(fx)+8))
	if JT != 0 {
		goto ti
	}
th:
	yx = 0
	*(*int64)(unsafe.Add(a, uint32(l)+40)) = yx
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = yx
C:
	yz = *(*int64)(unsafe.Add(a, uint32(l)+40))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = yz
	WM = *(*int64)(unsafe.Add(a, uint32(l)+32))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = WM
	nB = base.I32_wrap_i64(yz)
	if nB == 33 {
		goto tj
	}
	if nB != 6 {
		goto tk
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = 4665131079630323712
eQ:
	m.G0 = l + 48
	goto f
sF:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = 4679768328175091712
	goto f
sG:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = 4665131079630323712
	goto f
sB:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = 4657900691166068736
	goto f
sD:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = 4679767228663463936
	goto f
sC:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = 4658340495817179136
	goto f
ti:
	JU = *(*int32)(unsafe.Add(a, uint32(fx)+4))
	a9 = *(*int64)(unsafe.Add(a, uint32(nA+JU)))
	if a9 == 0 {
		yy = 0
		*(*int64)(unsafe.Add(a, uint32(l)+40)) = yy
		*(*int64)(unsafe.Add(a, uint32(l)+32)) = yy
		goto C
	}
	if !(18444492273895866367 < uint64(a9)) {
		*(*int64)(unsafe.Add(a, uint32(l)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(l)+32)) = a9
		goto C
	}
	if a9&4398046511104 != 0 {
		Fn1982(m, l+32, a9)
		a = m.M
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(l)+40)) = int64(uint64(a9)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(l)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(a9))
	goto C
tk:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = 4665148671816368128
	goto eQ
tj:
	WN = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(l))) = WN
	WO = *(*int64)(unsafe.Add(a, uint32(l)+24))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = WO
	Fn1045(m, l+32, l)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = 195
	Zx = *(*float64)(unsafe.Add(a, uint32(l)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(Zx))
	goto eQ
sI:
	Zy = *(*float64)(unsafe.Add(a, uint32(nC)))
	fy = base.I32_trunc_sat_f64_u(Zy)
	if nD == fy {
		bu = 1
		goto x
	}
	JV = 0
	fz = *(*int32)(unsafe.Add(a, _consts[40]))
	fA = fz + fy
	JW = *(*int32)(unsafe.Add(a, uint32(fA)))
	if JW != nE {
		goto tl
	}
	if yA == 195 {
		goto tm
	}
	JX = Fn2091(m, nD, fy, nE)
	a = m.M
	bu = JX
	goto x
tl:
	bu = JV
	goto x
tm:
	WR = *(*int64)(unsafe.Add(a, uint32(fA+4)))
	WS = *(*int64)(unsafe.Add(a, uint32(fz)+uint32(_consts[484])))
	WT = *(*int64)(unsafe.Add(a, uint32(fA+4)))
	WU = *(*int64)(unsafe.Add(a, uint32(fz)+uint32(_consts[484])))
	bu = base.B2i32(WR == WS) & base.B2i32(WT == WU)
	goto x
sJ:
	Zz = *(*float64)(unsafe.Add(a, uint32(nF)))
	fB = base.I32_trunc_sat_f64_u(Zz)
	if nG == fB {
		bv = 1
		goto y
	}
	JY = 0
	fC = *(*int32)(unsafe.Add(a, _consts[40]))
	fD = fC + fB
	JZ = *(*int32)(unsafe.Add(a, uint32(fD)))
	if JZ != nH {
		goto tn
	}
	if yB == 195 {
		goto to
	}
	J0 = Fn2091(m, nG, fB, nH)
	a = m.M
	bv = J0
	goto y
tn:
	bv = JY
	goto y
to:
	J1 = *(*int32)(unsafe.Add(a, uint32(fD+4)))
	J2 = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[673])))
	J3 = *(*int32)(unsafe.Add(a, uint32(fD+6)))
	J4 = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[674])))
	bv = base.B2i32(J1 == J2) & base.B2i32(J3 == J4)
	goto y
sK:
	ZA = *(*float64)(unsafe.Add(a, uint32(nI)))
	fE = base.I32_trunc_sat_f64_u(ZA)
	if nJ == fE {
		bw = 1
		goto z
	}
	J5 = 0
	fF = *(*int32)(unsafe.Add(a, _consts[40]))
	fG = fF + fE
	J6 = *(*int32)(unsafe.Add(a, uint32(fG)))
	if J6 != nK {
		goto tp
	}
	if yC == 195 {
		goto tq
	}
	J7 = Fn2091(m, nJ, fE, nK)
	a = m.M
	bw = J7
	goto z
tp:
	bw = J5
	goto z
tq:
	J8 = *(*int32)(unsafe.Add(a, uint32(fG+4)))
	J9 = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[675])))
	Ka = *(*int32)(unsafe.Add(a, uint32(fG+7)))
	Kb = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[676])))
	bw = base.B2i32(J8 == J9) & base.B2i32(Ka == Kb)
	goto z
sL:
	ZB = *(*float64)(unsafe.Add(a, uint32(nL)))
	fH = base.I32_trunc_sat_f64_u(ZB)
	if nM == fH {
		bx = 1
		goto A
	}
	Ke = 0
	fI = *(*int32)(unsafe.Add(a, _consts[40]))
	fJ = fI + fH
	Kf = *(*int32)(unsafe.Add(a, uint32(fJ)))
	if Kf != nN {
		goto tr
	}
	if yF == 195 {
		goto ts
	}
	Kg = Fn2091(m, nM, fH, nN)
	a = m.M
	bx = Kg
	goto A
tr:
	bx = Ke
	goto A
ts:
	Kh = *(*int32)(unsafe.Add(a, uint32(fJ+4)))
	Ki = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[677])))
	Kj = *(*int32)(unsafe.Add(a, uint32(fJ+5)))
	Kk = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[678])))
	bx = base.B2i32(Kh == Ki) & base.B2i32(Kj == Kk)
	goto A
sM:
	ZC = *(*float64)(unsafe.Add(a, uint32(nO)))
	fK = base.I32_trunc_sat_f64_u(ZC)
	if nP == fK {
		by = 1
		goto B
	}
	Kl = 0
	fL = *(*int32)(unsafe.Add(a, _consts[40]))
	fM = fL + fK
	Km = *(*int32)(unsafe.Add(a, uint32(fM)))
	if Km != nQ {
		goto tt
	}
	if yG == 195 {
		goto tu
	}
	Kn = Fn2091(m, nP, fK, nQ)
	a = m.M
	by = Kn
	goto B
tt:
	by = Kl
	goto B
tu:
	Ko = *(*int32)(unsafe.Add(a, uint32(fM+4)))
	Kp = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[679])))
	Kq = *(*int32)(unsafe.Add(a, uint32(fM+5)))
	Kr = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[680])))
	by = base.B2i32(Ko == Kp) & base.B2i32(Kq == Kr)
	goto B
sO:
	XE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = XE
	XF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = XF
	Fn2110(m, b+9104, b+248, 108584, 1254024)
	a = m.M
	KW = m.ExcPending
	if KW != 0 {
		goto a
	}
	ze = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[681]))) = ze
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[682]))) = ze
	XG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = XG
	XH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = XH
	cr = b + 232
	zf = *(*int64)(unsafe.Add(a, uint32(cr)+8))
	zg = zf + -1
	if 3 < uint64(zg) {
		goto eR
	}
	switch base.I32_wrap_i64(zg) {
	default:
	case 1, 2:
		goto eR
	case 3:
		goto tv
	}
	zh = *(*int64)(unsafe.Add(a, uint32(cr)))
	if 18444492273895866367 < uint64(zh) {
		goto tw
	}
	zi = zh
tx:
	gR = zi
eS:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[683]))) = gR
	XI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = XI
	XJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = XJ
	cs = b + 216
	zk = *(*int64)(unsafe.Add(a, uint32(cs)+8))
	zl = zk + -1
	if 3 < uint64(zl) {
		goto eT
	}
	switch base.I32_wrap_i64(zl) {
	default:
	case 1, 2:
		goto eT
	case 3:
		goto ty
	}
	zm = *(*int64)(unsafe.Add(a, uint32(cs)))
	if 18444492273895866367 < uint64(zm) {
		goto tz
	}
	zn = zm
tA:
	gS = zn
eU:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[684]))) = gS
	XK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = XK
	XL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = XL
	ct = b + 200
	zp = *(*int64)(unsafe.Add(a, uint32(ct)+8))
	zq = zp + -1
	if 3 < uint64(zq) {
		goto eV
	}
	switch base.I32_wrap_i64(zq) {
	default:
	case 1, 2:
		goto eV
	case 3:
		goto tB
	}
	zr = *(*int64)(unsafe.Add(a, uint32(ct)))
	if 18444492273895866367 < uint64(zr) {
		goto tC
	}
	zs = zr
tD:
	gT = zs
eW:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[685]))) = gT
	XM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = XM
	XN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = XN
	cu = b + 184
	zu = *(*int64)(unsafe.Add(a, uint32(cu)+8))
	zv = zu + -1
	if 3 < uint64(zv) {
		goto eX
	}
	switch base.I32_wrap_i64(zv) {
	default:
	case 1, 2:
		goto eX
	case 3:
		goto tE
	}
	zw = *(*int64)(unsafe.Add(a, uint32(cu)))
	if 18444492273895866367 < uint64(zw) {
		goto tF
	}
	zx = zw
tG:
	gU = zx
eY:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[686]))) = gU
	XO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = XO
	XP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = XP
	cv = b + 168
	zz = *(*int64)(unsafe.Add(a, uint32(cv)+8))
	zA = zz + -1
	if 3 < uint64(zA) {
		goto eZ
	}
	switch base.I32_wrap_i64(zA) {
	default:
	case 1, 2:
		goto eZ
	case 3:
		goto tH
	}
	zB = *(*int64)(unsafe.Add(a, uint32(cv)))
	if 18444492273895866367 < uint64(zB) {
		goto tI
	}
	zC = zB
tJ:
	gV = zC
e0:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[687]))) = gV
	XQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = XQ
	XR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = XR
	XS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	XT = *(*int64)(unsafe.Add(a, uint32(l2)))
	XU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[682])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = XU
	XV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[681])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = XV
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = XT
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = XS
	Fn1336(m, b+9168, b+152, b+136, b+120, 5, b+6824)
	a = m.M
	K7 = m.ExcPending
	if K7 != 0 {
		goto a
	}
	goto c
sP:
	KE = Fn2003(m, nT, nS)
	a = m.M
	A = KE
	goto sQ
a0:
	dg = yJ<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(ao)) | -2251799813685248
	goto eL
sR:
	if base.F64_ge(ao, float64(0)) == 0 {
		goto tK
	}
	if base.F64_lt(ao, float64(4.294967296e+09)) != 0 {
		goto a0
	}
tK:
	if base.F64_ge(ao, float64(2.251799813685248e+15)) == 0 {
		goto e1
	}
	if base.F64_lt(ao, float64(2.251804108652544e+15)) == 0 {
		goto e1
	}
	nX = base.I32_trunc_sat_f64_u(base.F64_add(ao, float64(-2.251799813685248e+15)))
tL:
	dg = base.I64_extend_i32_u(nX) | -2212217395085312
	goto eL
sS:
	yM = 9221120237041090560
	goto sT
e1:
	KF = 0
	nV = Fn1981(m, KF, 4)
	a = m.M
	KG = *(*int32)(unsafe.Add(a, _consts[40]))
	fO = nV + KG
	yN = base.I64_trunc_sat_f64_u(base.F64_abs(ao))
	*(*int64)(unsafe.Add(a, uint32(fO)+8)) = yN
	*(*int32)(unsafe.Add(a, uint32(fO))) = base.F64_lt(ao, float64(0))
	if uint64(yN) < 4294967296 {
		goto tM
	}
	nW = 2
tN:
	*(*int32)(unsafe.Add(a, uint32(fO)+4)) = nW
	nX = nV
	goto tL
tM:
	nW = 1
	goto tN
sU:
	yO = -2243003720663040
	goto sV
a1:
	dh = yP<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(ap)) | -2251799813685248
	goto eM
sW:
	if base.F64_ge(ap, float64(0)) == 0 {
		goto tO
	}
	if base.F64_lt(ap, float64(4.294967296e+09)) != 0 {
		goto a1
	}
tO:
	if base.F64_ge(ap, float64(2.251799813685248e+15)) == 0 {
		goto e2
	}
	if base.F64_lt(ap, float64(2.251804108652544e+15)) == 0 {
		goto e2
	}
	n2 = base.I32_trunc_sat_f64_u(base.F64_add(ap, float64(-2.251799813685248e+15)))
tP:
	dh = base.I64_extend_i32_u(n2) | -2212217395085312
	goto eM
sX:
	yS = 9221120237041090560
	goto sY
e2:
	KJ = 0
	n0 = Fn1981(m, KJ, 4)
	a = m.M
	KK = *(*int32)(unsafe.Add(a, _consts[40]))
	fP = n0 + KK
	yT = base.I64_trunc_sat_f64_u(base.F64_abs(ap))
	*(*int64)(unsafe.Add(a, uint32(fP)+8)) = yT
	*(*int32)(unsafe.Add(a, uint32(fP))) = base.F64_lt(ap, float64(0))
	if uint64(yT) < 4294967296 {
		goto tQ
	}
	n1 = 2
tR:
	*(*int32)(unsafe.Add(a, uint32(fP)+4)) = n1
	n2 = n0
	goto tP
tQ:
	n1 = 1
	goto tR
sZ:
	yU = -2243003720663040
	goto s0
a2:
	di = yV<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(aq)) | -2251799813685248
	goto eN
s1:
	if base.F64_ge(aq, float64(0)) == 0 {
		goto tS
	}
	if base.F64_lt(aq, float64(4.294967296e+09)) != 0 {
		goto a2
	}
tS:
	if base.F64_ge(aq, float64(2.251799813685248e+15)) == 0 {
		goto e3
	}
	if base.F64_lt(aq, float64(2.251804108652544e+15)) == 0 {
		goto e3
	}
	n7 = base.I32_trunc_sat_f64_u(base.F64_add(aq, float64(-2.251799813685248e+15)))
tT:
	di = base.I64_extend_i32_u(n7) | -2212217395085312
	goto eN
s2:
	yY = 9221120237041090560
	goto s3
e3:
	KM = 0
	n5 = Fn1981(m, KM, 4)
	a = m.M
	KN = *(*int32)(unsafe.Add(a, _consts[40]))
	fQ = n5 + KN
	yZ = base.I64_trunc_sat_f64_u(base.F64_abs(aq))
	*(*int64)(unsafe.Add(a, uint32(fQ)+8)) = yZ
	*(*int32)(unsafe.Add(a, uint32(fQ))) = base.F64_lt(aq, float64(0))
	if uint64(yZ) < 4294967296 {
		goto tU
	}
	n6 = 2
tV:
	*(*int32)(unsafe.Add(a, uint32(fQ)+4)) = n6
	n7 = n5
	goto tT
tU:
	n6 = 1
	goto tV
s4:
	y0 = -2243003720663040
	goto s5
a3:
	dj = y1<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(ar)) | -2251799813685248
	goto eO
s6:
	if base.F64_ge(ar, float64(0)) == 0 {
		goto tW
	}
	if base.F64_lt(ar, float64(4.294967296e+09)) != 0 {
		goto a3
	}
tW:
	if base.F64_ge(ar, float64(2.251799813685248e+15)) == 0 {
		goto e4
	}
	if base.F64_lt(ar, float64(2.251804108652544e+15)) == 0 {
		goto e4
	}
	oc = base.I32_trunc_sat_f64_u(base.F64_add(ar, float64(-2.251799813685248e+15)))
tX:
	dj = base.I64_extend_i32_u(oc) | -2212217395085312
	goto eO
s7:
	y4 = 9221120237041090560
	goto s8
e4:
	KP = 0
	oa = Fn1981(m, KP, 4)
	a = m.M
	KQ = *(*int32)(unsafe.Add(a, _consts[40]))
	fR = oa + KQ
	y5 = base.I64_trunc_sat_f64_u(base.F64_abs(ar))
	*(*int64)(unsafe.Add(a, uint32(fR)+8)) = y5
	*(*int32)(unsafe.Add(a, uint32(fR))) = base.F64_lt(ar, float64(0))
	if uint64(y5) < 4294967296 {
		goto tY
	}
	ob = 2
tZ:
	*(*int32)(unsafe.Add(a, uint32(fR)+4)) = ob
	oc = oa
	goto tX
tY:
	ob = 1
	goto tZ
s9:
	y6 = -2243003720663040
	goto ta
a4:
	dk = y7<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(as)) | -2251799813685248
	goto eP
tb:
	if base.F64_ge(as, float64(0)) == 0 {
		goto t0
	}
	if base.F64_lt(as, float64(4.294967296e+09)) != 0 {
		goto a4
	}
t0:
	if base.F64_ge(as, float64(2.251799813685248e+15)) == 0 {
		goto e5
	}
	if base.F64_lt(as, float64(2.251804108652544e+15)) == 0 {
		goto e5
	}
	oh = base.I32_trunc_sat_f64_u(base.F64_add(as, float64(-2.251799813685248e+15)))
t1:
	dk = base.I64_extend_i32_u(oh) | -2212217395085312
	goto eP
tc:
	za = 9221120237041090560
	goto td
e5:
	KS = 0
	of = Fn1981(m, KS, 4)
	a = m.M
	KT = *(*int32)(unsafe.Add(a, _consts[40]))
	fS = of + KT
	zb = base.I64_trunc_sat_f64_u(base.F64_abs(as))
	*(*int64)(unsafe.Add(a, uint32(fS)+8)) = zb
	*(*int32)(unsafe.Add(a, uint32(fS))) = base.F64_lt(as, float64(0))
	if uint64(zb) < 4294967296 {
		goto t2
	}
	og = 2
t3:
	*(*int32)(unsafe.Add(a, uint32(fS)+4)) = og
	oh = of
	goto t1
t2:
	og = 1
	goto t3
te:
	zc = -2243003720663040
	goto tf
e6:
	gR = zf<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(Bc)) | -2251799813685248
	goto eS
eR:
	ZJ = *(*float64)(unsafe.Add(a, uint32(cr)))
	Bc = ZJ
	goto e6
tv:
	aV = *(*float64)(unsafe.Add(a, uint32(cr)))
	if base.F64_ge(aV, float64(0)) == 0 {
		goto t4
	}
	if base.F64_lt(aV, float64(4.294967296e+09)) != 0 {
		Bc = aV
		goto e6
	}
t4:
	if base.F64_ge(aV, float64(2.251799813685248e+15)) == 0 {
		goto e7
	}
	if base.F64_lt(aV, float64(2.251804108652544e+15)) == 0 {
		goto e7
	}
	ol = base.I32_trunc_sat_f64_u(base.F64_add(aV, float64(-2.251799813685248e+15)))
t5:
	gR = base.I64_extend_i32_u(ol) | -2212217395085312
	goto eS
tw:
	zi = 9221120237041090560
	goto tx
e7:
	KX = 0
	oj = Fn1981(m, KX, 4)
	a = m.M
	KY = *(*int32)(unsafe.Add(a, _consts[40]))
	fT = oj + KY
	zj = base.I64_trunc_sat_f64_u(base.F64_abs(aV))
	*(*int64)(unsafe.Add(a, uint32(fT)+8)) = zj
	*(*int32)(unsafe.Add(a, uint32(fT))) = base.F64_lt(aV, float64(0))
	if uint64(zj) < 4294967296 {
		goto t6
	}
	ok = 2
t7:
	*(*int32)(unsafe.Add(a, uint32(fT)+4)) = ok
	ol = oj
	goto t5
t6:
	ok = 1
	goto t7
e8:
	gS = zk<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(Bd)) | -2251799813685248
	goto eU
eT:
	ZK = *(*float64)(unsafe.Add(a, uint32(cs)))
	Bd = ZK
	goto e8
ty:
	aW = *(*float64)(unsafe.Add(a, uint32(cs)))
	if base.F64_ge(aW, float64(0)) == 0 {
		goto t8
	}
	if base.F64_lt(aW, float64(4.294967296e+09)) != 0 {
		Bd = aW
		goto e8
	}
t8:
	if base.F64_ge(aW, float64(2.251799813685248e+15)) == 0 {
		goto e9
	}
	if base.F64_lt(aW, float64(2.251804108652544e+15)) == 0 {
		goto e9
	}
	oo = base.I32_trunc_sat_f64_u(base.F64_add(aW, float64(-2.251799813685248e+15)))
t9:
	gS = base.I64_extend_i32_u(oo) | -2212217395085312
	goto eU
tz:
	zn = 9221120237041090560
	goto tA
e9:
	KZ = 0
	om = Fn1981(m, KZ, 4)
	a = m.M
	K0 = *(*int32)(unsafe.Add(a, _consts[40]))
	fU = om + K0
	zo = base.I64_trunc_sat_f64_u(base.F64_abs(aW))
	*(*int64)(unsafe.Add(a, uint32(fU)+8)) = zo
	*(*int32)(unsafe.Add(a, uint32(fU))) = base.F64_lt(aW, float64(0))
	if uint64(zo) < 4294967296 {
		goto ua
	}
	on = 2
ub:
	*(*int32)(unsafe.Add(a, uint32(fU)+4)) = on
	oo = om
	goto t9
ua:
	on = 1
	goto ub
fa:
	gT = zp<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(Be)) | -2251799813685248
	goto eW
eV:
	ZL = *(*float64)(unsafe.Add(a, uint32(ct)))
	Be = ZL
	goto fa
tB:
	aX = *(*float64)(unsafe.Add(a, uint32(ct)))
	if base.F64_ge(aX, float64(0)) == 0 {
		goto uc
	}
	if base.F64_lt(aX, float64(4.294967296e+09)) != 0 {
		Be = aX
		goto fa
	}
uc:
	if base.F64_ge(aX, float64(2.251799813685248e+15)) == 0 {
		goto fb
	}
	if base.F64_lt(aX, float64(2.251804108652544e+15)) == 0 {
		goto fb
	}
	or = base.I32_trunc_sat_f64_u(base.F64_add(aX, float64(-2.251799813685248e+15)))
ud:
	gT = base.I64_extend_i32_u(or) | -2212217395085312
	goto eW
tC:
	zs = 9221120237041090560
	goto tD
fb:
	K1 = 0
	op = Fn1981(m, K1, 4)
	a = m.M
	K2 = *(*int32)(unsafe.Add(a, _consts[40]))
	fV = op + K2
	zt = base.I64_trunc_sat_f64_u(base.F64_abs(aX))
	*(*int64)(unsafe.Add(a, uint32(fV)+8)) = zt
	*(*int32)(unsafe.Add(a, uint32(fV))) = base.F64_lt(aX, float64(0))
	if uint64(zt) < 4294967296 {
		goto ue
	}
	oq = 2
uf:
	*(*int32)(unsafe.Add(a, uint32(fV)+4)) = oq
	or = op
	goto ud
ue:
	oq = 1
	goto uf
fc:
	gU = zu<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(Bf)) | -2251799813685248
	goto eY
eX:
	ZM = *(*float64)(unsafe.Add(a, uint32(cu)))
	Bf = ZM
	goto fc
tE:
	aY = *(*float64)(unsafe.Add(a, uint32(cu)))
	if base.F64_ge(aY, float64(0)) == 0 {
		goto ug
	}
	if base.F64_lt(aY, float64(4.294967296e+09)) != 0 {
		Bf = aY
		goto fc
	}
ug:
	if base.F64_ge(aY, float64(2.251799813685248e+15)) == 0 {
		goto fd
	}
	if base.F64_lt(aY, float64(2.251804108652544e+15)) == 0 {
		goto fd
	}
	ou = base.I32_trunc_sat_f64_u(base.F64_add(aY, float64(-2.251799813685248e+15)))
uh:
	gU = base.I64_extend_i32_u(ou) | -2212217395085312
	goto eY
tF:
	zx = 9221120237041090560
	goto tG
fd:
	K3 = 0
	os = Fn1981(m, K3, 4)
	a = m.M
	K4 = *(*int32)(unsafe.Add(a, _consts[40]))
	fW = os + K4
	zy = base.I64_trunc_sat_f64_u(base.F64_abs(aY))
	*(*int64)(unsafe.Add(a, uint32(fW)+8)) = zy
	*(*int32)(unsafe.Add(a, uint32(fW))) = base.F64_lt(aY, float64(0))
	if uint64(zy) < 4294967296 {
		goto ui
	}
	ot = 2
uj:
	*(*int32)(unsafe.Add(a, uint32(fW)+4)) = ot
	ou = os
	goto uh
ui:
	ot = 1
	goto uj
fe:
	gV = zz<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(Bg)) | -2251799813685248
	goto e0
eZ:
	ZN = *(*float64)(unsafe.Add(a, uint32(cv)))
	Bg = ZN
	goto fe
tH:
	aZ = *(*float64)(unsafe.Add(a, uint32(cv)))
	if base.F64_ge(aZ, float64(0)) == 0 {
		goto uk
	}
	if base.F64_lt(aZ, float64(4.294967296e+09)) != 0 {
		Bg = aZ
		goto fe
	}
uk:
	if base.F64_ge(aZ, float64(2.251799813685248e+15)) == 0 {
		goto ff
	}
	if base.F64_lt(aZ, float64(2.251804108652544e+15)) == 0 {
		goto ff
	}
	ox = base.I32_trunc_sat_f64_u(base.F64_add(aZ, float64(-2.251799813685248e+15)))
ul:
	gV = base.I64_extend_i32_u(ox) | -2212217395085312
	goto e0
tI:
	zC = 9221120237041090560
	goto tJ
ff:
	K5 = 0
	ov = Fn1981(m, K5, 4)
	a = m.M
	K6 = *(*int32)(unsafe.Add(a, _consts[40]))
	fX = ov + K6
	zD = base.I64_trunc_sat_f64_u(base.F64_abs(aZ))
	*(*int64)(unsafe.Add(a, uint32(fX)+8)) = zD
	*(*int32)(unsafe.Add(a, uint32(fX))) = base.F64_lt(aZ, float64(0))
	if uint64(zD) < 4294967296 {
		goto um
	}
	ow = 2
un:
	*(*int32)(unsafe.Add(a, uint32(fX)+4)) = ow
	ox = ov
	goto ul
um:
	ow = 1
	goto un
}
func Fn269(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var J, fG, b, b2, d, c, e, f, g, h, i, D, b3, fH, fI, fJ int32
	var fK, b4, b5, a5, aE, fL, fM, fN, fO, U, b6, fP, aF, fQ, fR, fS int32
	var fT, fU, t, fV, fW, fX, s, b7, aG, v, b8, b9, ca, aH, I, fY int32
	var fZ, f0, f1, f2, a6, V, al, f3, f4, f5, f6, f7, f8, f9, x, au int32
	var ga, cb, a7, gb, gc, gd, ge, gf, gg, cc, gh, a8, am, gi, gj, gk int32
	var gl, gm, gn, gp, gq, gr, gs, gt, gu, gv, cd, ce, a9, aI, gw, gx int32
	var gy, gz, aJ, gA, gB, aK, cf, cg, ch, N, gC, gD, an, ci, gE, gF int32
	var O, gG, av, ba, cj, bb, gH, gI, gJ, bc, bd, be, gK, gL, ck, cl int32
	var gM, gN, gO, gP, gQ, cm, cn, gR, gS, co, bf, bg, aw, cp, gT, gU int32
	var cq, gV, cr, gW, cs, ct, r, gX, gY, gZ, g0, g1, g2, g3, cu, bh int32
	var ao, g4, g5, y, cv, bi, g6, g7, g8, cw, cx, cy, cz, bj, g9, bk int32
	var bl, ha, hb, hc, hd, he, hf, ax, bm, hg, hh, hi, aL, aM, cA, bn int32
	var cB, cC, cD, cE, B, G, hj, hk, bo, W, ap, cF, bp, hl, hm, hn int32
	var cG, ho, hp, hq, hr, C, hs, ht, hu, hv, bq, X, aq, hw, hx, hy int32
	var cH, hz, hA, hB, hC, P, hD, hE, hF, hG, hH, hI, hJ, hK, hL, cI int32
	var cJ, br, cK, H, hM, hN, bs, Y, ar, hO, hP, hQ, cL, hR, hS, hT int32
	var hU, Q, hV, hW, hX, hY, hZ, h0, h1, h2, h3, h4, l, q, o, k int32
	var n, cM, h5, h6, h7, cN, h8, cO, h9, ia, ib, ic, id, ie, ig, ih int32
	var ii, cP, cQ, cR, bt, aN, ij, ik, il, ay, aO, cS, im, cT, in, bu int32
	var cU, cV, io, ip, cW, iq, ir, is, it, iu, bv, iv, as, iw, z, cX int32
	var bw, ix, iy, iz, cY, cZ, c0, c1, bx, iA, by, bz, iB, iC, iD, iE int32
	var iF, iG, az, c2, aP, c3, iH, iI, c4, at, iJ, iK, A, c5, bA, iL int32
	var iM, iN, c6, c7, c8, c9, bB, iO, bC, bD, iP, iQ, aA, iR, iS, iT int32
	var iU, iV, iW, iX, iY, iZ, i0, i1, da, bE, i2, i3, i4, aQ, i5, aB int32
	var i6, i7, i8, i9, ja, db, jb, jc, jd, je, jf, jg, jh, ji, jj, jk int32
	var jl, aR, dc, dd, bF, aS, jm, jn, jo, aT, bG, de, df, bH, aU, jp int32
	var jq, jr, aC, aD, dg, js, dh, jt, bI, di, dj, ju, jv, dk, jw, jx int32
	var jy, aV, aW, aX, aY, aZ, jz, jA, jB, dl, dm, bJ, dn, do, jC, bK int32
	var jD, jE, jF, jG, jH, jI, jJ, jK, jL, jM int32
	var j, u, jN, jO, jP, jQ, jR, jS, jT, jU, jV, jW, jX, dp, dq, jY int64
	var jZ, j0, j1, j2, j3, j4, j5, j6, j7, bL, bM, dr, a0, w, ds, dt int64
	var j8, j9, ka, kb, kc, kd, ke, kf, kg, kh, Z, ki, kj, kk, kl, km int64
	var kn, ko, kp, kq, kr, ks, kt, ku, kv, kw, kx, du, dv, ky, dw, kz int64
	var kA, kB, kC, kD, dx, kE, aa, dy, dz, kF, kG, kH, kI, dA, dB, kJ int64
	var kK, kL, kM, dC, dD, kN, dE, kO, kP, kQ, kR, kS, dF, kT, kU, kV int64
	var kW, ab, dG, dH, kX, kY, dI, dJ, dK, dL, kZ, k0, k1, k2, dM, dN int64
	var k3, k4, dO, dP, dQ, dR, k5, k6, k7, k8, dS, dT, k9, dU, la, lb int64
	var lc, dV, dW, ac, dX, dY, ld, dZ, le, lf, lg, lh, li, d0, d1, lj int64
	var lk, ll, lm, ln, lo, d2, d3, lp, d4, lq, lr, ls, lt, lu, lv, lw int64
	var lx, ly, lz, lA, d5, d6, bN, lB, lC, lD, lE, lF, lG, lH, lI, d7 int64
	var lJ, lK, lL, d8, d9, bO, ea, bP, lM, lN, eb, ad, ec, ed, lO, lP int64
	var lQ, lR, lS, ee, ef, lT, eg, lU, lV, bQ, eh, lW, lX, lY, lZ, l9 int64
	var ae, ma, mb, mc, md, me, mf, mg, mh, mi, mj, mk, ml, mm, mn, mo int64
	var mp, mq, mr, ei, ej, ms, ek, mt, mu, mv, mw, mx, my, mz, mA, mB int64
	var mC, mD, mE, mF, mG, mH, mI, mJ, mK, mL, mM, mN, af, mO, mP, mQ int64
	var mR, mS, mT, mU, mV, mW, mX, mY, mZ, m0, m1, m2, m3, el, em, m4 int64
	var en, m5, m6, m7, m8, m9, eo, na, nb, nc, nd, ne, nf, ng, nh, ni int64
	var nj, nk, nl, nm, nn, no, np, nq, nr, ns, nt, nu, nv, nw, nx, ny int64
	var nz, nA, nB, nC, nD, nE, nF, nG, nH, nI, nJ, nK, nL, nM, nN, nO int64
	var nP, nQ, ep, nR, eq, nS, nT, nU, nV, ag, nW, nX, nY, nZ, n0, n1 int64
	var n2, n3, n4, n5, n6, n7, n8, n9, oa, ob, oc, od, er, es, oe, et int64
	var of, og, oh, oi, oj, ok, ol, om, on, oo, op, oq, or, os, ot, ou int64
	var ov, ow, ox, oy, oz, oA, oB, oC, oD, oE, oF, oG, oH, oI, oJ, oK int64
	var oL, oM, oN, oO, oP, oQ, oR, oS, oT, eu, p, oU, oV, oW, oX, oY int64
	var oZ, ev, R, ew, ex, o0, o1, o2, o3, o4, o5, o6, o7, o8, o9, ey int64
	var ez, pa, pb, pc, pd, pe, pf, pg, eA, ph, pi, pj, eB, eC, pk, pl int64
	var pm, pn, eD, eE, eF, eG, eH, eI, eJ, a1, eK, eL, eM, eN, S, po int64
	var eO, eP, E, pp, pq, pr, bR, ps, pt, eQ, ah, eR, eS, pu, pv, pw int64
	var px, py, eT, eU, pz, pA, pB, pC, pD, pE, pF, pG, eV, ai, eW, eX int64
	var pH, pI, pJ, pK, pL, eY, pM, pN, pO, pP, pQ, pR, pS, pT, eZ, e0 int64
	var e1, pU, pV, pW, pX, pY, pZ, p0, p1, p2, p3, p4, p5, p6, e2, e3 int64
	var p7, p8, p9, qa, e4, e5, qb, qc, bS, qd, qe, qf, bT, qg, qh, qi int64
	var qj, e6, e7, qk, ql, qm, qn, qo, qp, T, qq, qr, qs, qt, qu, qv int64
	var qw, qx, qy, qz, qA, qB, qC, qD, qE, qF, e8, e9, fa, qG, qH, qI int64
	var qJ, qK, qL, qM, qN, qO, qP, qQ, bU, qR, qS, qT, qU, qV, qW, qX int64
	var qY, fb, fc, fd, fe, ff, a2, fg, bV, fh, a3, qZ, q0, q1, q2, q3 int64
	var q4, q5, q6, q7, q8, fi, fj, q9, ra, rb, rc, rd, re, rf, rg, rh int64
	var a4, bW, ri, rj, rk, rl, rm, rn, ro, rp, fk int64
	var rq, rr, rs, fl, aj, rt, ru, fm, rv, rw, rx, ry, rz, fn, rA, rB float64
	var fo, fp, rC, rD, rE, fq, fr, fs, ft, fu, bX, F, rF, rG, rH, fv float64
	var rI, rJ, ak, rK, fw, fx, rL, rM, fy, fz, K, rN, rO, rP, bY, rQ float64
	var bZ, fA, rR, rS, rT, fB, b0, rU, fC, fD, fE, fF, b1, rV, L float64
	_, _, _, _, _, _, _ = fY, ga, gQ, gS, gT, it, ji
	J = 0
	fG = m.G0
	b = fG - 7168
	m.G0 = b
	b2 = -1
	d = J
	c = J
	e = J
	f = J
	g = J
	j = 0
	h = J
	i = J
	D = J
	b3 = J
as:
	if b2 == 1 {
		l = f
		q = g
		p = j
		o = h
		k = i
		n = D
		cM = b3
		goto N
	}
	if 33030144 <= uint32(b+5024) {
		goto O
	}
	fH = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(fH-(b+5024)) < 131073 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = D
	Fn474(m, b+5024)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
O:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[335]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[334]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[337]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[336]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[267]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[266]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[273]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[272]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[291]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[290]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[293]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[292]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[297]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[296]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[299]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[298]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[303]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[302]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[305]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[304]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[279]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[278]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = D
	jN = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = jN
	jO = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = jO
	Fn2110(m, b+4992, b+2920, 101296, 1213128)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	jP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[328])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = jP
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[331])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329]))) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	if jR != 1 {
		goto at
	}
	rq = *(*float64)(unsafe.Add(a, uint32(l8)))
	if base.F64_eq(rq, float64(-1)) != 0 {
		r = D
		goto P
	}
at:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = D
	jS = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[328]))) = jS
	jT = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[331]))) = jT
	fK = 3
	b4 = int32(*(*uint8)(unsafe.Add(a, _consts[119])))
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(b4<<1)+uint32(_consts[120]))))
	a5 = b4 * 12
	aE = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[121])))
	fL = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[122])))
	if uint32(fL) <= uint32(aE) {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[121]))) = aE + b5
	fM = *(*int32)(unsafe.Add(a, _consts[123]))
	fN = 72
	*(*uint8)(unsafe.Add(a, uint32(fM+int32(uint32(aE)>>4)))) = uint8(fN)
	U = aE
av:
	b6 = 0
	fP = *(*int32)(unsafe.Add(a, _consts[40]))
	aF = fP + U
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = b6
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = fK
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = U + 16
	*(*int32)(unsafe.Add(a, uint32(aF))) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = D
	jU = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = jV
	Fn2110(m, b+4976, b+2904, 101296, 1213200)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = D
	jW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = jW
	jX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[335])))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = jX
	Fn2077(m, U, 0, b+2888)
	a = m.M
	dp = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280]))) = dp
	dq = 4679842545209966592
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[285]))) = dq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = dq
	Fn2077(m, U, 1, b+2872)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = D
	jY = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = jY
	jZ = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = jZ
	Fn2077(m, U, 2, b+2856)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[334]))) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[337]))) = base.F64_convert_i32_u(U)
	fR = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[328])))
	if fR != 0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = D
	Fn2001(m, 42, 72808)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = b + 7168
	return
ax:
	jM = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if jM == 0 {
		goto ay
	}
	ro = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ro
	rp = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = rp
	goto c
a:
	jB = int32(m.ExcTag)
	rm = int64(m.ExcVals[0])
	m.ExcPending = 0
	if jB == 0 {
		goto az
	}
	m.ExcPending = 1
aA:
	return
l:
	if base.I32_wrap_i64(bW) != 0 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = aZ
	Fn2001(m, 42, 72808)
	a = m.M
	jz = m.ExcPending
	if jz != 0 {
		goto a
	}
	goto b
Q:
	rh = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+8)))
	aV = f
	aW = I
	a4 = w
	aX = v
	aY = s
	aZ = t
	bW = rh
	goto l
N:
	if cM != 0 {
		goto aC
	}
	oU = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[336]))) = oU
	oV = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[267]))) = oV
	oW = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269]))) = oW
	oX = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[266]))) = oX
	oY = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[291]))) = oY
	oZ = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = oZ
	h5 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[292])))
	if h5 == 6 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = n
	h6 = 0
	h7 = *(*int32)(unsafe.Add(a, _consts[693]))
	cN = Fn1981(m, h6, 6)
	a = m.M
	h8 = *(*int32)(unsafe.Add(a, _consts[40]))
	cO = cN + h8
	*(*int32)(unsafe.Add(a, uint32(cO)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(cO))) = h7 + 291
	fx = base.F64_convert_i32_u(cN)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = fx
	ev = 6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = ev
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[297]))) = fx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[292]))) = ev
aD:
	R = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[478]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = R
	ew = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[479]))) = ew
	ex = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[482]))) = ex
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = R
	o0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = o0
	o1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[297])))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = o1
	o2 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = o2
	o3 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = o3
	o4 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = o4
	o5 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = o5
	o6 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = o6
	o7 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = o7
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ew
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ex
	Fn269(m, b+4128, b+696, l2, b+680, b+664, b+648, b+632, b+616, b+600)
	a = m.M
	h9 = m.ExcPending
	if h9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = n
	o8 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = o8
	o9 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = o9
	Fn2110(m, b+4112, b+584, 101184, 1213632)
	a = m.M
	ia = m.ExcPending
	if ia != 0 {
		goto a
	}
	ey = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[336]))) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[267]))) = ez
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ey
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ez
	Fn2110(m, b+4096, b+568, 88688, 1213704)
	a = m.M
	ib = m.ExcPending
	if ib != 0 {
		goto a
	}
	pa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[266]))) = pa
	pb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269]))) = pb
	pc = *(*int64)(unsafe.Add(a, uint32(n)))
	if pc != 1 {
		goto m
	}
	rL = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[269])))
	if base.F64_ne(rL, float64(1)) != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = n
	pd = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = pd
	pe = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = pe
	Fn2110(m, b+4848, b+552, 101184, 1213776)
	a = m.M
	ic = m.ExcPending
	if ic != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = n
	pf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = pf
	pg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = pg
	Fn2110(m, b+4080, b+536, 101504, 1213848)
	a = m.M
	id = m.ExcPending
	if id != 0 {
		goto a
	}
	eA = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[290]))) = eA
	ph = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[293]))) = ph
	if base.I32_wrap_i64(eA) != 72 {
		goto aE
	}
	rM = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[293])))
	ie = *(*int32)(unsafe.Add(a, uint32(k+base.I32_trunc_sat_f64_u(rM))))
	fz = base.F64_convert_i32_u(ie)
aF:
	if base.F64_gt(fz, float64(0)) != 0 {
		goto R
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = n
	qE = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = qE
	qF = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = qF
	Fn2110(m, b+3888, b+312, 101184, 1213920)
	a = m.M
	jc = m.ExcPending
	if jc != 0 {
		goto a
	}
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[336]))) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[267]))) = e9
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = e8
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e9
	Fn2110(m, b+3872, b+296, 88688, 1213992)
	a = m.M
	jd = m.ExcPending
	if jd != 0 {
		goto a
	}
	fa = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[266]))) = fa
	qG = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269]))) = qG
	if base.I32_wrap_i64(fa) != 1 {
		goto aG
	}
	qH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[266])))
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = qH
	qI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269])))
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = qI
aH:
	qL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[336])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = qL
	qM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[267])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[291]))) = qM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[290]))) = 1
	rV = *(*float64)(unsafe.Add(a, uint32(b)+3856))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[293]))) = base.F64_add(rV, float64(-1))
	jf = *(*int32)(unsafe.Add(a, uint32(l)))
	if jf != 0 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = n
	Fn2001(m, 42, 72808)
	a = m.M
	jg = m.ExcPending
	if jg != 0 {
		goto a
	}
	goto b
P:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = r
	lz = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = lz
	lA = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = lA
	Fn2110(m, b+3472, b+2264, 99960, 1214856)
	a = m.M
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[328]))) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[331]))) = d6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[273]))) = d6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268]))) = d5
	bN = int64(*(*uint32)(unsafe.Add(a, uint32(l7)+8)))
	if bN != 72 {
		goto aJ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[328]))) = 1
	gY = *(*int32)(unsafe.Add(a, _consts[40]))
	rA = *(*float64)(unsafe.Add(a, uint32(l7)))
	gZ = *(*int32)(unsafe.Add(a, uint32(gY+base.I32_trunc_sat_f64_u(rA))))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[331]))) = base.F64_convert_i32_u(gZ)
aK:
	lF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[328])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[272]))) = lF
	lG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[331])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275]))) = lG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = r
	lH = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = lH
	lI = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = lI
	Fn2110(m, b+3440, b+2232, 101184, 1214928)
	a = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[328]))) = d7
	lJ = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[331]))) = lJ
	if base.I32_wrap_i64(d7) != 7 {
		goto aL
	}
	rB = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[331])))
	if base.I32_trunc_sat_f64_u(rB) == 0 {
		goto n
	}
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = r
	lK = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = lK
	lL = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = lL
	Fn2110(m, b+3424, b+2216, 101184, 1215000)
	a = m.M
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330]))) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[335]))) = d9
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = d8
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = d9
	Fn2110(m, b+3408, b+2200, 101256, 1215072)
	a = m.M
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[334]))) = bO
	ea = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[337]))) = ea
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = ea
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274]))) = bO
	fo = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	bP = bO & 4294967295
	if bP == 7 {
		goto aM
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[336]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[267]))) = 4607182418800017408
aN:
	bh = base.I32_wrap_i64(bP)
	if bh != 33 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = r
	lM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[334])))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = lM
	lN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[337])))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = lN
	ao = b + 3392
	g4 = 0
	g5 = m.G0
	y = g5 - 48
	m.G0 = y
	cv = *(*int32)(unsafe.Add(a, _consts[40]))
	rC = *(*float64)(unsafe.Add(a, uint32(b+2184)))
	bi = cv + base.I32_trunc_sat_f64_u(rC)
	g6 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if g6 == g4 {
		goto aP
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	if g7 != 0 {
		goto aQ
	}
aP:
	eb = 0
	*(*int64)(unsafe.Add(a, uint32(y)+40)) = eb
	*(*int64)(unsafe.Add(a, uint32(y)+32)) = eb
f:
	ed = *(*int64)(unsafe.Add(a, uint32(y)+40))
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = ed
	lO = *(*int64)(unsafe.Add(a, uint32(y)+32))
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = lO
	cw = base.I32_wrap_i64(ed)
	if cw == 33 {
		goto aR
	}
	if cw != 6 {
		goto aS
	}
	*(*int64)(unsafe.Add(a, uint32(ao)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(ao))) = 4665131079630323712
S:
	m.G0 = y + 48
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = r
	lR = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = lR
	lS = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = lS
	cx = b + 2168
	cy = 7664
	cz = 6
	ee = *(*int64)(unsafe.Add(a, uint32(cx)+8))
	if ee&-129 == 67 {
		goto aT
	}
	ax = 0
g:
	fq = base.F64_convert_i32_s(ax)
aU:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[269]))) = fq
	ef = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[266]))) = ef
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[336]))) = ef
	lT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[267]))) = lT
aV:
	eg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[336])))
	if 1 < uint64(eg+-1) {
		goto aW
	}
	fr = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[267])))
	fs = float64(0)
	if base.F64_gt(fr, fs)|base.F64_lt(fr, fs) == 1 {
		goto T
	}
n:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = 0
	cI = *(*int32)(unsafe.Add(a, _consts[40]))
	rI = *(*float64)(unsafe.Add(a, uint32(l7)))
	cJ = base.I32_trunc_sat_f64_u(rI)
	br = cI + cJ
	rJ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[275])))
	nR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[272])))
	cK = base.I32_wrap_i64(bN)
	H = c
	ak = float64(0)
aX:
	eq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274]))) = eq
	if nR != eq {
		goto aY
	}
	if base.F64_lt(ak, rJ) != 0 {
		goto U
	}
aZ:
	h0 = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if h0 != 0 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = r
	Fn2001(m, 42, 72808)
	a = m.M
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	goto b
au:
	fO = Fn2003(m, b5, 72)
	a = m.M
	U = fO
	goto av
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = D
	j0 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = j0
	j1 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = j1
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[337])))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = j2
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[334])))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = j3
	Fn727(m, b+4944, b+2840, 101296, b+2824, 1213272, 1)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = D
	j4 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = j4
	j5 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = j5
	Fn2110(m, b+4928, b+2808, 101184, 1213344)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	t = b + 4936
	fV = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[266])))
	if fV != 7 {
		goto a1
	}
	rr = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[269])))
	if base.I32_trunc_sat_f64_u(rr) == 0 {
		r = t
		goto P
	}
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = t
	j6 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = j6
	j7 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = j7
	Fn2110(m, b+4704, b+2792, 101184, 1213416)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[284])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[328]))) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[331]))) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[273]))) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268]))) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = bM
	Fn2110(m, b+4688, b+2776, 101504, 1213488)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	dr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275]))) = dr
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[328]))) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[331]))) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[272]))) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = 0
	w = a0 & 4294967295
	s = *(*int32)(unsafe.Add(a, _consts[40]))
	rs = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[275])))
	b7 = base.I32_trunc_sat_f64_u(rs)
	aG = s + b7
	v = b + 4952
	fl = *(*float64)(unsafe.Add(a, uint32(l8)))
	ds = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	b8 = base.I32_wrap_i64(ds)
	b9 = -129
	ca = 67
	aH = base.I32_wrap_i64(a0)
	I = g
	aj = float64(0)
a2:
	dt = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274]))) = dt
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[331]))) = j8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[328]))) = dt
	fY = base.B2i32(aH != 72)
	if aH != 72 {
		goto a3
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330]))) = 1
	fZ = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[335]))) = base.F64_convert_i32_u(fZ)
a4:
	kd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	if kd != 1 {
		goto a5
	}
	rt = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[335])))
	if base.F64_lt(aj, rt) != 0 {
		goto V
	}
	goto Q
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = t
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[272])))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = j9
	ka = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275])))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = ka
	Fn1308(m, b+4672, b+2760)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	kb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330]))) = kb
	kc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[335]))) = kc
	goto a4
V:
	if aH != 72 {
		goto a6
	}
	if base.F64_gt(aj, float64(-1)) == 0 {
		goto W
	}
	if base.F64_lt(aj, float64(4.294967296e+09)) == 0 {
		goto W
	}
	V = base.I32_trunc_sat_f64_u(aj)
	al = I
a7:
	if 2147483646 < uint32(V) {
		goto X
	}
	if base.F64_ne(aj, base.F64_convert_i32_u(V)) != 0 {
		goto X
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if uint32(f3) <= uint32(V) {
		goto o
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	if uint32(f4) <= uint32(V) {
		goto o
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	Z = *(*int64)(unsafe.Add(a, uint32(s+f5+V<<3)))
	if Z == 0 {
		goto o
	}
	if 18444492273895866367 < uint64(Z) {
		goto a8
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[535]))) = Z
p:
	dv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[336]))) = dv
	ky = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[535])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[267]))) = ky
	if base.I32_wrap_i64(dv) != 0 {
		goto a9
	}
	dw = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[532]))) = dw
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[537]))) = base.F64_convert_i32_u(b7)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = al
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = dw
	kz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[537])))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = kz
	Fn1095(m, b+4640, b+2616, V)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	kA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[536])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[336]))) = kA
	kB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[531])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[267]))) = kB
a9:
	kC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[336])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[334]))) = kC
	kD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[267])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[337]))) = kD
	x = al
q:
	dx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[334])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = dx
	kE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[337])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = kE
	au = base.I32_wrap_i64(dx)
	ga = base.B2i32(au != 72)
	if au != 72 {
		goto ba
	}
	ru = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	cb = base.I32_trunc_sat_f64_u(ru)
	a7 = s + cb
	gb = *(*int32)(unsafe.Add(a, uint32(a7)))
	if uint32(gb) < 2 {
		goto r
	}
	gc = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	if uint32(gc) <= 1 {
		goto r
	}
	gd = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	aa = *(*int64)(unsafe.Add(a, uint32(s+gd)+8))
	if aa == 0 {
		goto r
	}
	if 18444492273895866367 < uint64(aa) {
		goto bb
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = aa
s:
	dD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[542])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[336]))) = dD
	kN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[544])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[267]))) = kN
	if base.I32_wrap_i64(dD) != 0 {
		goto bc
	}
	dE = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[568]))) = dE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = t
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[546]))) = base.F64_convert_i32_u(cb)
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = dE
	kO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[546])))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = kO
	Fn1095(m, b+4560, b+2536, 1)
	a = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	kP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[543])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[336]))) = kP
	kQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[567])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[267]))) = kQ
bc:
	kR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[336])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[334]))) = kR
	kS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[267])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[337]))) = kS
Y:
	fm = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[337])))
	dF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[334])))
	if dF != 1 {
		goto bd
	}
	if ds != 1 {
		goto d
	}
	if base.F64_ne(fm, fl) != 0 {
		goto d
	}
Z:
	if au != 72 {
		goto be
	}
	rv = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	a8 = base.I32_trunc_sat_f64_u(rv)
	am = s + a8
	gi = *(*int32)(unsafe.Add(a, uint32(am)))
	if uint32(gi) < 3 {
		goto t
	}
	gj = *(*int32)(unsafe.Add(a, uint32(am)+8))
	if uint32(gj) <= 2 {
		goto t
	}
	gk = *(*int32)(unsafe.Add(a, uint32(am)+4))
	ab = *(*int64)(unsafe.Add(a, uint32(s+gk)+16))
	if ab == 0 {
		goto t
	}
	if 18444492273895866367 < uint64(ab) {
		goto bf
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = ab
u:
	dT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[573])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[266]))) = dT
	k9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[577])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269]))) = k9
	if base.I32_wrap_i64(dT) != 0 {
		goto bg
	}
	dU = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[579]))) = dU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = t
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = base.F64_convert_i32_u(a8)
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = dU
	la = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[583])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = la
	Fn1095(m, b+4448, b+2360, 2)
	a = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	lb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[576])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[266]))) = lb
	lc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[580])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269]))) = lc
bg:
	dV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269])))
	*(*int64)(unsafe.Add(a, uint32(l8))) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[266])))
	*(*int64)(unsafe.Add(a, uint32(l8)+8)) = dW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[336]))) = dW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[267]))) = dV
	gr = *(*int32)(unsafe.Add(a, uint32(am)))
	if uint32(gr) < 4 {
		goto v
	}
	gs = *(*int32)(unsafe.Add(a, uint32(am)+8))
	if uint32(gs) <= 3 {
		goto v
	}
	gt = *(*int32)(unsafe.Add(a, uint32(am)+4))
	ac = *(*int64)(unsafe.Add(a, uint32(s+gt)+24))
	if ac == 0 {
		goto v
	}
	if 18444492273895866367 < uint64(ac) {
		goto bh
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[590]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[551]))) = ac
w:
	dY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[590])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[266]))) = dY
	ld = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[551])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269]))) = ld
	if base.I32_wrap_i64(dY) != 0 {
		goto bi
	}
	dZ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[554]))) = dZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = t
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[555]))) = base.F64_convert_i32_u(a8)
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = dZ
	le = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[555])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = le
	Fn1095(m, b+4336, b+2344, 3)
	a = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	lf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[552])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[266]))) = lf
	lg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[553])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269]))) = lg
bi:
	lh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[266])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[336]))) = lh
	li = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[267]))) = li
aa:
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[336])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[267])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = d1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[291]))) = d1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = d0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = f
	lj = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[267]))) = lj
	lk = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[336]))) = lk
	ll = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269]))) = ll
	lm = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[266]))) = lm
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = t
	gv = 3
	cd = int32(*(*uint8)(unsafe.Add(a, _consts[694])))
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(cd<<1)+uint32(_consts[120]))))
	a9 = cd * 12
	aI = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[121])))
	gw = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[122])))
	if uint32(gw) <= uint32(aI) {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[121]))) = aI + ce
	gx = *(*int32)(unsafe.Add(a, _consts[123]))
	gy = 7
	*(*uint8)(unsafe.Add(a, uint32(gx+int32(uint32(aI)>>4)))) = uint8(gy)
	aJ = aI
bk:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[290]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[293]))) = base.F64_convert_i32_u(aJ)
	gA = 0
	gB = *(*int32)(unsafe.Add(a, _consts[40]))
	aK = gB + aJ
	*(*uint16)(unsafe.Add(a, uint32(aK)+2)) = uint16(gv)
	*(*uint16)(unsafe.Add(a, uint32(aK))) = uint16(gA)
	*(*int64)(unsafe.Add(a, uint32(aK)+4)) = 65536
	cf = aJ + 16
	cg = 2147483647
	if uint32(cf) < uint32(cg) {
		goto bl
	}
	ch = cg
bm:
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = ch
	rw = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[293])))
	N = s + base.I32_trunc_sat_f64_u(rw)
	rx = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[269])))
	*(*float64)(unsafe.Add(a, uint32(N)+24)) = rx
	ln = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[266])))
	*(*uint8)(unsafe.Add(a, uint32(N)+16)) = uint8(ln)
	ry = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[291])))
	*(*float64)(unsafe.Add(a, uint32(N)+32)) = ry
	lo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	*(*uint8)(unsafe.Add(a, uint32(N)+17)) = uint8(lo)
	gC = 1
	*(*uint8)(unsafe.Add(a, uint32(N)+18)) = uint8(gC)
	*(*int64)(unsafe.Add(a, uint32(N)+40)) = 4607182418800017408
	gD = 3
	*(*uint16)(unsafe.Add(a, uint32(N))) = uint16(gD)
	an = b + 4856
	ci = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[695])))
	if ci != 0 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = t
	gE = 0
	gF = m.G0
	O = gF - 32
	m.G0 = O
	gG = *(*int32)(unsafe.Add(a, _consts[40]))
	av = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[696])))
	ba = Fn2071(m, av, av)
	a = m.M
	cj = av << 3
	if cj == gE {
		goto bo
	}
	bb = *(*int32)(unsafe.Add(a, _consts[40]))
	gH = *(*int32)(unsafe.Add(a, uint32(bb+ba)+4))
	base.MemoryCopy(m, bb+gH, bb+105144, cj)
bo:
	if av < 1 {
		goto bp
	}
	gI = 0
	gJ = *(*int32)(unsafe.Add(a, _consts[40]))
	bc = 105144
	bd = gI
	be = gJ
bq:
	d2 = *(*int64)(unsafe.Add(a, uint32(be+bc)))
	if d2&-8796093022208 != -1618481116086272 {
		ck = be
		goto br
	}
	gK = Fn2080(m, base.I32_wrap_i64(d2))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(O)+16)) = base.F64_convert_i32_u(gK)
	d3 = 72
	*(*int64)(unsafe.Add(a, uint32(O)+24)) = d3
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = d3
	lp = *(*int64)(unsafe.Add(a, uint32(O)+16))
	*(*int64)(unsafe.Add(a, uint32(O))) = lp
	Fn2077(m, ba, bd, O)
	a = m.M
	gL = *(*int32)(unsafe.Add(a, _consts[40]))
	ck = gL
br:
	cl = bd + 1
	if av != cl {
		bc = bc + 8
		bd = cl
		be = ck
		goto bq
	}
bp:
	m.G0 = O + 32
	d4 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[563]))) = d4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[261]))) = base.F64_convert_i32_u(ba)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = t
	lq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[290])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = lq
	lr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[293])))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = lr
	ls = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = ls
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = d4
	Fn1003(m, b+4224, b+2328, 1061280, b+2312)
	a = m.M
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
bs:
	gN = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[336])))
	if gN != 0 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = t
	Fn2001(m, 42, 72808)
	a = m.M
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	goto b
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = t
	ke = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274])))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = kf
	kg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[335])))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = kg
	kh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = kh
	f1 = Fn2105(m, b+2744, b+2728)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	if f1 != -1 {
		goto Q
	}
	goto V
o:
	du = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = du
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[535]))) = du
	goto p
a6:
	if aH&b9 != ca {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = t
	km = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[272])))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = km
	kn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275])))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = ko
	kp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274])))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = kp
	Fn697(m, b+4608, b+2680, b+2664)
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	kq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[538])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[334]))) = kq
	kr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[539])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[337]))) = kr
	x = I
	goto q
W:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = t
	if base.F64_gt(aj, float64(0)) != 0 {
		goto bv
	}
	a6 = 0
bw:
	V = a6
	al = a6
	goto a7
bv:
	a6 = -1
	goto bw
X:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = al
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = t
	ki = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[272])))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275])))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = kj
	kk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = kk
	kl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274])))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = kl
	Fn1301(m, b+4960, b+2648, b+2632)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	x = al
	goto q
a8:
	if Z&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = c
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = e
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = f
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = al
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = w
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = v
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = s
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = t
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[535]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(Z)), float64(2.251799813685248e+15))
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = int64(uint64(Z)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[535]))) = base.F64_convert_i32_u(base.I32_wrap_i64(Z))
	goto p
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = t
	ks = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[272])))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = ks
	kt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275])))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = kt
	ku = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = ku
	kv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274])))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = kv
	Fn1301(m, b+4592, b+2712, b+2696)
	a = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	kw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[540])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[334]))) = kw
	kx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[541])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[337]))) = kx
	x = I
	goto q
r:
	dC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = dC
	goto s
ba:
	if au&-129 != 67 {
		goto bx
	}
	dy = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[547]))) = dy
	dz = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[549]))) = dz
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = t
	kF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[334])))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = kF
	kG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[337])))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = kG
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = dy
	Fn697(m, b+4528, b+2568, b+2552)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	kH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[545])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[334]))) = kH
	kI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[548])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[337]))) = kI
	goto Y
bb:
	if aa&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = c
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = e
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = f
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = x
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = w
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = v
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = s
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = t
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aa)), float64(2.251799813685248e+15))
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = int64(uint64(aa)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = base.F64_convert_i32_u(base.I32_wrap_i64(aa))
	goto s
bx:
	dA = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[570]))) = dA
	dB = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = dB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = t
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[334])))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = kJ
	kK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[337])))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = kK
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = dA
	Fn1301(m, b+4496, b+2600, b+2584)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	kL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[550])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[334]))) = kL
	kM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[569])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[337]))) = kM
	goto Y
d:
	lx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[337]))) = lx
	ly = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[334]))) = ly
	rz = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[337])))
	fn = base.F64_add(rz, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = fn
	I = x
	aj = fn
	goto a2
bd:
	cc = base.I32_wrap_i64(dF)
	if cc&-129 != 67 {
		goto by
	}
	if b8&b9 == ca {
		goto bz
	}
by:
	if cc != b8 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(fm) == base.I32_trunc_sat_f64_u(fl) {
		goto Z
	}
	goto d
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = t
	kT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[334])))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = kT
	kU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[337])))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = kU
	kV = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = kV
	kW = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = kW
	gh = Fn2093(m, b+2520, b+2504)
	a = m.M
	if gh == 0 {
		goto d
	}
	goto Z
t:
	dS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = dS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = dS
	goto u
be:
	if au&-129 == 67 {
		goto bA
	}
	dG = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[592]))) = dG
	dH = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[591]))) = dH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = t
	kX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = kX
	kY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = kY
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = dG
	Fn1301(m, b+4384, b+2488, b+2472)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	dI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[588])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[336]))) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[593])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[267]))) = dJ
	*(*int64)(unsafe.Add(a, uint32(l8)+8)) = dI
	*(*int64)(unsafe.Add(a, uint32(l8))) = dJ
	dK = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[565]))) = dK
	dL = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[564]))) = dL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = t
	kZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = kZ
	k0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = k0
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = dK
	Fn1301(m, b+4272, b+2456, b+2440)
	a = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	k1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[560])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[336]))) = k1
	k2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[566])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[267]))) = k2
	goto aa
bf:
	if ab&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = c
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = e
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = f
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = x
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = w
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = v
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = s
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = t
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(ab)), float64(2.251799813685248e+15))
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = int64(uint64(ab)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = base.F64_convert_i32_u(base.I32_wrap_i64(ab))
	goto u
bA:
	dM = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[585]))) = dM
	dN = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[589]))) = dN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = t
	k3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = k3
	k4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = k4
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = dM
	Fn697(m, b+4416, b+2424, b+2408)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	dO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[582])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[336]))) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[586])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[267]))) = dP
	*(*int64)(unsafe.Add(a, uint32(l8)+8)) = dO
	*(*int64)(unsafe.Add(a, uint32(l8))) = dP
	dQ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[558]))) = dQ
	dR = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[559]))) = dR
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = t
	k5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = k5
	k6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = k6
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = dR
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = dQ
	Fn697(m, b+4304, b+2392, b+2376)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	k7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[556])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[336]))) = k7
	k8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[557])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[267]))) = k8
	goto aa
v:
	dX = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[590]))) = dX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[551]))) = dX
	goto w
bh:
	if ac&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = c
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = e
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = f
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = x
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = w
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = v
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = s
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = t
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[590]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[551]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(ac)), float64(2.251799813685248e+15))
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[590]))) = int64(uint64(ac)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[551]))) = base.F64_convert_i32_u(base.I32_wrap_i64(ac))
	goto w
bj:
	gz = Fn2003(m, ce, 7)
	a = m.M
	aJ = gz
	goto bk
bl:
	ch = cf
	goto bm
bn:
	*(*uint16)(unsafe.Add(a, uint32(N)+6)) = uint16(ci)
	goto bs
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = t
	lt = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = lt
	lu = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = lu
	lv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[293])))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = lv
	lw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[290])))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = lw
	Fn727(m, b+4208, b+2296, 101184, b+2280, 1213560, 1)
	a = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	gQ = 0
	cm = *(*int32)(unsafe.Add(a, _consts[697]))
	cn = cm + 1
	*(*int32)(unsafe.Add(a, _consts[697])) = cn
	gR = *(*int32)(unsafe.Add(a, _consts[698]))
	if cm < gR {
		cr = cn
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = t
	gS = 0
	co = *(*int32)(unsafe.Add(a, _consts[697]))
	bf = *(*int32)(unsafe.Add(a, _consts[698]))
	if co <= bf {
		cp = bf
		goto bB
	}
	bg = bf
bC:
	if bg != 0 {
		goto bD
	}
	aw = 8
bE:
	if aw < co {
		bg = aw
		goto bC
	}
	*(*int32)(unsafe.Add(a, _consts[698])) = aw
	cp = aw
bB:
	gT = 0
	gU = *(*int32)(unsafe.Add(a, _consts[699]))
	cq = Fn470(m, gU, cp*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[699])) = cq
	if cq != 0 {
		goto bF
	}
	Fn1128(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	gW = *(*int32)(unsafe.Add(a, _consts[699]))
	cs = gW + cr*164 + -164
	ct = b + 2940
	if ct == 0 {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(cs)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(cs))) = ct
	l = an
	q = x
	p = w
	o = v
	k = s
	n = t
	cM = 0
	goto N
bF:
	gV = *(*int32)(unsafe.Add(a, _consts[697]))
	cr = gV
	goto ab
bD:
	aw = bg << 1
	goto bE
bG:
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = r
	lB = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = lB
	lC = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = lC
	Fn1308(m, b+3456, b+2248)
	a = m.M
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	lD = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[328]))) = lD
	lE = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[331]))) = lE
	goto aK
aM:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[336]))) = 2
	cu = base.I32_trunc_sat_f64_u(fo)
	if cu != 0 {
		goto bH
	}
	fp = float64(0)
bI:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[267]))) = fp
	if cu == 0 {
		goto aV
	}
	goto aN
bH:
	fp = float64(1)
	goto bI
aO:
	fq = base.F64_convert_i32_u(base.B2i32(2 < uint32(bh&-5)) & base.B2i32(bh&-129 != 67))
	goto aU
aQ:
	g8 = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	ad = *(*int64)(unsafe.Add(a, uint32(cv+g8)))
	if ad == 0 {
		ec = 0
		*(*int64)(unsafe.Add(a, uint32(y)+40)) = ec
		*(*int64)(unsafe.Add(a, uint32(y)+32)) = ec
		goto f
	}
	if !(18444492273895866367 < uint64(ad)) {
		*(*int64)(unsafe.Add(a, uint32(y)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(y)+32)) = ad
		goto f
	}
	if ad&4398046511104 != 0 {
		Fn1982(m, y+32, ad)
		a = m.M
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(y)+40)) = int64(uint64(ad)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(y)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(ad))
	goto f
aS:
	*(*int64)(unsafe.Add(a, uint32(ao)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(ao))) = 4665148671816368128
	goto S
aR:
	lP = *(*int64)(unsafe.Add(a, uint32(y)+16))
	*(*int64)(unsafe.Add(a, uint32(y))) = lP
	lQ = *(*int64)(unsafe.Add(a, uint32(y)+24))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = lQ
	Fn1045(m, y+32, y)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(ao)+8)) = 195
	rD = *(*float64)(unsafe.Add(a, uint32(y)+32))
	*(*float64)(unsafe.Add(a, uint32(ao))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(rD))
	goto S
aT:
	rE = *(*float64)(unsafe.Add(a, uint32(cx)))
	bj = base.I32_trunc_sat_f64_u(rE)
	if cy == bj {
		ax = 1
		goto g
	}
	g9 = 0
	bk = *(*int32)(unsafe.Add(a, _consts[40]))
	bl = bk + bj
	ha = *(*int32)(unsafe.Add(a, uint32(bl)))
	if ha != cz {
		goto bJ
	}
	if ee == 195 {
		goto bK
	}
	hb = Fn2091(m, cy, bj, cz)
	a = m.M
	ax = hb
	goto g
bJ:
	ax = g9
	goto g
bK:
	hc = *(*int32)(unsafe.Add(a, uint32(bl+4)))
	hd = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[700])))
	he = *(*int32)(unsafe.Add(a, uint32(bl+6)))
	hf = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[701])))
	ax = base.B2i32(hc == hd) & base.B2i32(he == hf)
	goto g
T:
	*(*int64)(unsafe.Add(a, uint32(l8))) = 0
	aM = *(*int32)(unsafe.Add(a, _consts[40]))
	cA = base.I32_trunc_sat_f64_u(fo)
	bn = aM + cA
	cB = base.I32_wrap_i64(bP)
	cC = -129
	cD = 67
	cE = base.I32_wrap_i64(bN)
	B = d
	G = e
	F = float64(0)
bL:
	eh = 1
	*(*int64)(unsafe.Add(a, uint32(l8)+8)) = eh
	lW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[272])))
	if lW != eh {
		goto bM
	}
	rF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[275])))
	if base.F64_lt(F, rF) != 0 {
		goto ac
	}
bN:
	hH = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if hH != 0 {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = r
	Fn2001(m, 42, 72808)
	a = m.M
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	goto b
aW:
	if eg == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = r
	lU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[336])))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = lU
	lV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[267])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = lV
	bm = b + 2152
	bQ = *(*int64)(unsafe.Add(a, uint32(bm)+8))
	if bQ != 1 {
		goto bP
	}
	ft = *(*float64)(unsafe.Add(a, uint32(bm)))
	fu = float64(0)
	aL = base.F64_gt(ft, fu) | base.F64_lt(ft, fu)
x:
	if aL == 0 {
		goto n
	}
	goto T
bP:
	bX = *(*float64)(unsafe.Add(a, uint32(bm)))
	if bQ&-129 == 67 {
		hg = 0
		hh = *(*int32)(unsafe.Add(a, _consts[40]))
		hi = *(*int32)(unsafe.Add(a, uint32(hh+base.I32_trunc_sat_f64_u(bX))))
		aL = base.B2i32(hi != hg)
		goto x
	}
	if bQ == 4 {
		aL = base.F64_ne(bX, float64(0))
		goto x
	}
	aL = base.B2i32(base.I32_trunc_sat_f64_u(bX) != 0)
	goto x
ac:
	if cE != 72 {
		goto bQ
	}
	if base.F64_gt(F, float64(-1)) == 0 {
		goto ad
	}
	if base.F64_lt(F, float64(4.294967296e+09)) == 0 {
		goto ad
	}
	W = base.I32_trunc_sat_f64_u(F)
	ap = G
bR:
	if 2147483646 < uint32(W) {
		goto ae
	}
	if base.F64_ne(F, base.F64_convert_i32_u(W)) != 0 {
		goto ae
	}
	rG = *(*float64)(unsafe.Add(a, uint32(l7)))
	cF = base.I32_trunc_sat_f64_u(rG)
	bp = aM + cF
	hl = *(*int32)(unsafe.Add(a, uint32(bp)))
	if uint32(hl) <= uint32(W) {
		goto y
	}
	hm = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	if uint32(hm) <= uint32(W) {
		goto y
	}
	hn = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	ae = *(*int64)(unsafe.Add(a, uint32(aM+hn+W<<3)))
	if ae == 0 {
		goto y
	}
	if 18444492273895866367 < uint64(ae) {
		goto bS
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = ae
z:
	ej = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[334]))) = ej
	ms = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[337]))) = ms
	if base.I32_wrap_i64(ej) != 0 {
		goto bT
	}
	ek = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = ek
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = r
	*(*float64)(unsafe.Add(a, uint32(b)+3344)) = base.F64_convert_i32_u(cF)
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = ek
	mt = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = mt
	Fn1095(m, b+3360, b+1944, W)
	a = m.M
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	mu = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[334]))) = mu
	mv = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[337]))) = mv
bT:
	mw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[334])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330]))) = mw
	mx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[337])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[335]))) = mx
	C = ap
A:
	my = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = my
	mz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[335])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = mz
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = r
	mA = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[337]))) = mA
	mB = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[334]))) = mB
	mC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275])))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = mC
	mD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268])))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = mD
	mE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[273])))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = mE
	mF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[272])))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = mF
	mG = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = mG
	mH = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = mH
	Fn254(m, b+4944, l2, b+1928, b+1912, b+1896)
	a = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	ht = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[334])))
	if ht != 0 {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = r
	Fn2001(m, 42, 72808)
	a = m.M
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
	goto b
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = r
	lX = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = lX
	lY = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = lY
	lZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275])))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = lZ
	l9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[272])))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = l9
	hj = Fn2105(m, b+2136, b+2120)
	a = m.M
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	if hj != -1 {
		goto bN
	}
	goto ac
y:
	ei = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = ei
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = ei
	goto z
bQ:
	if cE&cC != cD {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = r
	mg = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = mg
	mh = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = mh
	mi = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = mi
	mj = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = mj
	Fn697(m, b+3312, b+2008, b+1992)
	a = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	mk = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330]))) = mk
	ml = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[335]))) = ml
	C = G
	goto A
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = r
	if base.F64_gt(F, float64(0)) != 0 {
		goto bW
	}
	bo = 0
bX:
	W = bo
	ap = bo
	goto bR
bW:
	bo = -1
	goto bX
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = r
	ma = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = ma
	mb = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = mb
	mc = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = mc
	md = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = md
	Fn1301(m, b+3328, b+1976, b+1960)
	a = m.M
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	me = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330]))) = me
	mf = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[335]))) = mf
	C = ap
	goto A
bS:
	if ae&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = B
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = c
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = ap
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = f
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = g
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = j
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = h
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = i
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = r
		cG = b + 3376
		*(*int64)(unsafe.Add(a, uint32(cG)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(cG))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(ae)), float64(2.251799813685248e+15))
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = int64(uint64(ae)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = base.F64_convert_i32_u(base.I32_wrap_i64(ae))
	goto z
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = r
	mm = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = mm
	mn = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = mn
	mo = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = mo
	mp = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = mp
	Fn1301(m, b+3296, b+2040, b+2024)
	a = m.M
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	mq = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330]))) = mq
	mr = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[335]))) = mr
	C = G
	goto A
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = r
	mI = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = mI
	mJ = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = mJ
	mK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[267])))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = mK
	mL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[336])))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = mL
	Fn727(m, b+3280, b+1880, 99960, b+1864, 1215144, 1)
	a = m.M
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	mM = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[266]))) = mM
	mN = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269]))) = mN
	if cB != 72 {
		goto bY
	}
	if base.F64_gt(F, float64(-1)) == 0 {
		goto af
	}
	if base.F64_lt(F, float64(4.294967296e+09)) == 0 {
		goto af
	}
	X = base.I32_trunc_sat_f64_u(F)
	aq = B
bZ:
	if 2147483646 < uint32(X) {
		goto ag
	}
	if base.F64_ne(F, base.F64_convert_i32_u(X)) != 0 {
		goto ag
	}
	hw = *(*int32)(unsafe.Add(a, uint32(bn)))
	if uint32(hw) <= uint32(X) {
		goto B
	}
	hx = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	if uint32(hx) <= uint32(X) {
		goto B
	}
	hy = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	af = *(*int64)(unsafe.Add(a, uint32(aM+hy+X<<3)))
	if af == 0 {
		goto B
	}
	if 18444492273895866367 < uint64(af) {
		goto b0
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = af
C:
	em = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[290]))) = em
	m4 = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[293]))) = m4
	if base.I32_wrap_i64(em) != 0 {
		goto b1
	}
	en = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = en
	*(*float64)(unsafe.Add(a, uint32(b)+3232)) = base.F64_convert_i32_u(cA)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = en
	m5 = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = m5
	Fn1095(m, b+3248, b+1752, X)
	a = m.M
	hC = m.ExcPending
	if hC != 0 {
		goto a
	}
	m6 = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[290]))) = m6
	m7 = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[293]))) = m7
b1:
	m8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[290])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = m8
	m9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[293])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[291]))) = m9
	P = aq
D:
	eo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[302]))) = eo
	na = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[305]))) = na
	if base.I32_wrap_i64(eo) != 1 {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = r
	nb = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = nb
	nc = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = nc
	nd = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = nd
	ne = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = ne
	nf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = nf
	ng = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = ng
	nh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[335])))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = nh
	ni = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = ni
	nj = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = nj
	nk = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = nk
	Fn52(m, b+3184, l2, b+1672, b+1656, b+1640, b+1624, b+1608)
	a = m.M
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = r
	nl = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = nl
	nm = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = nm
	Fn630(m, b+3152, b+1592)
	a = m.M
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = r
	nn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274])))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = nn
	no = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = no
	np = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = np
	nq = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = nq
	Fn801(m, b+3168, b+1576, b+1560)
	a = m.M
	hF = m.ExcPending
	if hF != 0 {
		goto a
	}
	nr = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[290]))) = nr
	ns = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[293]))) = ns
b3:
	nD = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[335]))) = nD
	rH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[335])))
	fv = base.F64_add(rH, float64(1))
	*(*float64)(unsafe.Add(a, uint32(l8))) = fv
	nE = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330]))) = nE
	B = P
	G = C
	F = fv
	goto bL
B:
	el = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = el
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = el
	goto C
bY:
	if cB&cC != cD {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = r
	mS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274])))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = mS
	mT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = mT
	mU = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = mU
	mV = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = mV
	Fn697(m, b+3216, b+1816, b+1800)
	a = m.M
	hA = m.ExcPending
	if hA != 0 {
		goto a
	}
	mW = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = mW
	mX = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[291]))) = mX
	P = B
	goto D
af:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = r
	if base.F64_gt(F, float64(0)) != 0 {
		goto b5
	}
	bq = 0
b6:
	X = bq
	aq = bq
	goto bZ
b5:
	bq = -1
	goto b6
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = r
	mO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274])))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = mO
	mP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = mP
	mQ = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = mQ
	mR = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = mR
	Fn1301(m, b+4848, b+1784, b+1768)
	a = m.M
	hz = m.ExcPending
	if hz != 0 {
		goto a
	}
	P = aq
	goto D
b0:
	if af&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = aq
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = c
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = C
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = f
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = g
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = j
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = h
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = i
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = r
		cH = b + 3264
		*(*int64)(unsafe.Add(a, uint32(cH)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(cH))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(af)), float64(2.251799813685248e+15))
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = int64(uint64(af)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3264)) = base.F64_convert_i32_u(base.I32_wrap_i64(af))
	goto C
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = r
	mY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274])))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = mY
	mZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = mZ
	m0 = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = m0
	m1 = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = m1
	Fn1301(m, b+3200, b+1848, b+1832)
	a = m.M
	hB = m.ExcPending
	if hB != 0 {
		goto a
	}
	m2 = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = m2
	m3 = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[291]))) = m3
	P = B
	goto D
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = r
	nt = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = nt
	nu = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = nu
	nv = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = nv
	nw = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = nw
	nx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[335])))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = nx
	ny = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = ny
	nz = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = nz
	nA = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = nA
	Fn284(m, b+3136, l2, b+1736, b+1720, b+1704, b+1688)
	a = m.M
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	nB = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[290]))) = nB
	nC = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[293]))) = nC
	goto b3
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = r
	nF = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = nF
	nG = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = nG
	nH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[273])))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = nH
	nI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268])))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = nI
	Fn727(m, b+3120, b+2104, 99960, b+2088, 1215216, 1)
	a = m.M
	hJ = m.ExcPending
	if hJ != 0 {
		goto a
	}
	nJ = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330]))) = nJ
	nK = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[335]))) = nK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = r
	nL = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = nL
	nM = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = nM
	nN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = nN
	nO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = nO
	Fn727(m, b+3104, b+2072, 101296, b+2056, 1215288, 1)
	a = m.M
	hK = m.ExcPending
	if hK != 0 {
		goto a
	}
	hL = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if hL != 0 {
		nP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = nP
		nQ = *(*int64)(unsafe.Add(a, uint32(l4)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = nQ
		goto c
	}
	ep = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ep
	*(*int64)(unsafe.Add(a, uint32(l0))) = ep
	goto c
U:
	if cK != 72 {
		goto b7
	}
	if base.F64_gt(ak, float64(-1)) == 0 {
		goto ah
	}
	if base.F64_lt(ak, float64(4.294967296e+09)) == 0 {
		goto ah
	}
	Y = base.I32_trunc_sat_f64_u(ak)
	ar = H
b8:
	if 2147483646 < uint32(Y) {
		goto ai
	}
	if base.F64_ne(ak, base.F64_convert_i32_u(Y)) != 0 {
		goto ai
	}
	hO = *(*int32)(unsafe.Add(a, uint32(br)))
	if uint32(hO) <= uint32(Y) {
		goto E
	}
	hP = *(*int32)(unsafe.Add(a, uint32(br)+8))
	if uint32(hP) <= uint32(Y) {
		goto E
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(br)+4))
	ag = *(*int64)(unsafe.Add(a, uint32(cI+hQ+Y<<3)))
	if ag == 0 {
		goto E
	}
	if 18444492273895866367 < uint64(ag) {
		goto b9
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = ag
F:
	es = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330]))) = es
	oe = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[335]))) = oe
	if base.I32_wrap_i64(es) != 0 {
		goto ca
	}
	et = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = et
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = base.F64_convert_i32_u(cJ)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = et
	of = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = of
	Fn1095(m, b+3072, b+1352, Y)
	a = m.M
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	og = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330]))) = og
	oh = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[335]))) = oh
ca:
	oi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[328]))) = oi
	oj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[335])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[331]))) = oj
	Q = ar
G:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = r
	ok = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330]))) = ok
	ol = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[335]))) = ol
	om = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268])))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = om
	on = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[273])))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = on
	oo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275])))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = oo
	op = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[272])))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = op
	oq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = oq
	or = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274])))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = or
	Fn254(m, b+4960, l2, b+1336, b+1320, b+1304)
	a = m.M
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
	hW = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	if hW != 0 {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = r
	Fn2001(m, 42, 72808)
	a = m.M
	hX = m.ExcPending
	if hX != 0 {
		goto a
	}
	goto b
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = r
	nS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274])))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = nS
	nT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = nT
	nU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275])))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = nU
	nV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[272])))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = nV
	hM = Fn2105(m, b+1544, b+1528)
	a = m.M
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	if hM != -1 {
		goto aZ
	}
	goto U
E:
	er = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = er
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = er
	goto F
b7:
	if cK&-129 != 67 {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = r
	n2 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = n2
	n3 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = n3
	n4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = n4
	n5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274])))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = n5
	Fn697(m, b+3024, b+1416, b+1400)
	a = m.M
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	n6 = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[328]))) = n6
	n7 = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[331]))) = n7
	Q = H
	goto G
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = r
	if base.F64_gt(ak, float64(0)) != 0 {
		goto cd
	}
	bs = 0
ce:
	Y = bs
	ar = bs
	goto b8
cd:
	bs = -1
	goto ce
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = r
	nW = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = nW
	nX = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = nX
	nY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = nY
	nZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274])))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = nZ
	Fn1301(m, b+3040, b+1384, b+1368)
	a = m.M
	hR = m.ExcPending
	if hR != 0 {
		goto a
	}
	n0 = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[328]))) = n0
	n1 = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[331]))) = n1
	Q = ar
	goto G
b9:
	if ag&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = ar
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = e
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = f
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = g
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = j
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = h
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = i
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = r
		cL = b + 3088
		*(*int64)(unsafe.Add(a, uint32(cL)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(cL))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(ag)), float64(2.251799813685248e+15))
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = int64(uint64(ag)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = base.F64_convert_i32_u(base.I32_wrap_i64(ag))
	goto F
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = r
	n8 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = n8
	n9 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = n9
	oa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = oa
	ob = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274])))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = ob
	Fn1301(m, b+3008, b+1448, b+1432)
	a = m.M
	hT = m.ExcPending
	if hT != 0 {
		goto a
	}
	oc = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[328]))) = oc
	od = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[331]))) = od
	Q = H
	goto G
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = r
	os = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = os
	ot = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = ot
	ou = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[337])))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ou
	ov = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[334])))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = ov
	Fn727(m, b+2992, b+1288, 99960, b+1272, 1215360, 1)
	a = m.M
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
	ow = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[336]))) = ow
	ox = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[267]))) = ox
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = r
	oy = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = oy
	oz = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = oz
	oA = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	oB = *(*int64)(unsafe.Add(a, uint32(l6)))
	oC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274])))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = oC
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = oB
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = oA
	oD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[331])))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = oD
	oE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[328])))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = oE
	oF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = oF
	Fn284(m, b+2976, l2, b+1256, b+1240, b+1224, b+1208)
	a = m.M
	hZ = m.ExcPending
	if hZ != 0 {
		goto a
	}
	oG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[331]))) = oG
	oH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[328]))) = oH
	rK = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[331])))
	fw = base.F64_add(rK, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = fw
	H = Q
	ak = fw
	goto aX
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = r
	oI = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = oI
	oJ = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = oJ
	oK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[273])))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = oK
	oL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268])))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = oL
	Fn727(m, b+2960, b+1512, 99960, b+1496, 1215432, 1)
	a = m.M
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	oM = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[328]))) = oM
	oN = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[331]))) = oN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = r
	oO = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = oO
	oP = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = oP
	oQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = oQ
	oR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = oR
	Fn727(m, b+2944, b+1480, 101296, b+1464, 1215504, 1)
	a = m.M
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h4 != 0 {
		oS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = oS
		oT = *(*int64)(unsafe.Add(a, uint32(l4)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = oT
		goto c
	}
	eu = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eu
	*(*int64)(unsafe.Add(a, uint32(l0))) = eu
	goto c
aj:
	bU = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+8)))
	if bU != 0 {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = n
	Fn2001(m, 42, 72808)
	a = m.M
	jk = m.ExcPending
	if jk != 0 {
		goto a
	}
	goto b
aC:
	it = 0
	iu = *(*int32)(unsafe.Add(a, _consts[697]))
	*(*int32)(unsafe.Add(a, _consts[697])) = iu + -1
	pr = *(*int64)(unsafe.Add(a, _consts[702]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[299]))) = pr
	bR = *(*int64)(unsafe.Add(a, _consts[703]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[296]))) = bR
	bv = base.I32_wrap_i64(bR)
	if bv != 33 {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = n
	ps = *(*int64)(unsafe.Add(a, _consts[703]))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = ps
	iv = 0
	pt = *(*int64)(unsafe.Add(a, _consts[702]))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = pt
	as = b + 3824
	iw = m.G0
	z = iw - 48
	m.G0 = z
	cX = *(*int32)(unsafe.Add(a, _consts[40]))
	rN = *(*float64)(unsafe.Add(a, uint32(b+1192)))
	bw = cX + base.I32_trunc_sat_f64_u(rN)
	ix = *(*int32)(unsafe.Add(a, uint32(bw)))
	if ix == iv {
		goto ch
	}
	iy = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	if iy != 0 {
		goto ci
	}
ch:
	eQ = 0
	*(*int64)(unsafe.Add(a, uint32(z)+40)) = eQ
	*(*int64)(unsafe.Add(a, uint32(z)+32)) = eQ
h:
	eS = *(*int64)(unsafe.Add(a, uint32(z)+40))
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = eS
	pu = *(*int64)(unsafe.Add(a, uint32(z)+32))
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = pu
	cY = base.I32_wrap_i64(eS)
	if cY == 33 {
		goto cj
	}
	if cY != 6 {
		goto ck
	}
	*(*int64)(unsafe.Add(a, uint32(as)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(as))) = 4665131079630323712
ak:
	m.G0 = z + 48
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = n
	px = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = px
	py = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = py
	cZ = b + 1176
	c0 = 7664
	c1 = 6
	eT = *(*int64)(unsafe.Add(a, uint32(cZ)+8))
	if eT&-129 == 67 {
		goto cl
	}
	az = 0
i:
	bY = base.F64_convert_i32_s(az)
cm:
	*(*int64)(unsafe.Add(a, uint32(o))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[267]))) = bY
	if base.F64_eq(bY, float64(0)) != 0 {
		goto H
	}
	if bR&4294967295 != 7 {
		goto cn
	}
	rQ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[299])))
	if base.I32_trunc_sat_f64_u(rQ) == 0 {
		goto H
	}
cn:
	*(*int64)(unsafe.Add(a, uint32(n))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[269]))) = base.F64_convert_i32_u(l2)
	c2 = k + l2
	bZ = *(*float64)(unsafe.Add(a, uint32(c2)+2328))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(c2)+2336)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = base.I64_extend_i32_u(aP)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = bZ
	fA = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[299])))
	eU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[296])))
	if eU != 1 {
		goto co
	}
	if aP != 1 {
		goto e
	}
	if base.F64_ne(fA, bZ) != 0 {
		goto e
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = n
	pQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[296])))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = pQ
	pR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = pR
	Fn1999(m, b+1080)
	a = m.M
	iR = m.ExcPending
	if iR != 0 {
		goto a
	}
	goto b
R:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = n
	cP = 72
	cQ = int32(*(*uint8)(unsafe.Add(a, _consts[704])))
	cR = int32(*(*uint16)(unsafe.Add(a, uint32(cQ<<1)+uint32(_consts[120]))))
	bt = cQ * 12
	aN = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[121])))
	ij = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[122])))
	if uint32(ij) <= uint32(aN) {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[121]))) = aN + cR
	ik = *(*int32)(unsafe.Add(a, _consts[123]))
	*(*uint8)(unsafe.Add(a, uint32(ik+int32(uint32(aN)>>4)))) = uint8(cP)
	ay = aN
cq:
	aO = k + ay
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = ay + 16
	*(*int32)(unsafe.Add(a, uint32(aO))) = 0
	*(*int64)(unsafe.Add(a, uint32(aO)+8)) = 2
	eD = 1
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = eD
	eE = 4647292602981285888
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = eE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = p
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = eD
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = eE
	cS = b + 472
	K = *(*float64)(unsafe.Add(a, uint32(cS)))
	eF = *(*int64)(unsafe.Add(a, uint32(cS)+8))
	eG = eF + -1
	if 3 < uint64(eG) {
		goto J
	}
	switch base.I32_wrap_i64(eG) {
	default:
	case 1, 2:
		goto J
	case 3:
		goto cr
	}
	eH = base.I64_reinterpret_f64(K)
	if 18444492273895866367 < uint64(eH) {
		goto cs
	}
	eI = eH
ct:
	a1 = eI
al:
	io = 0
	ip = *(*int32)(unsafe.Add(a, _consts[40]))
	cW = ip + ay
	*(*int32)(unsafe.Add(a, uint32(cW))) = 1
	if a1 == 0 {
		goto cu
	}
	eK = a1
cv:
	*(*int64)(unsafe.Add(a, uint32(cW+io)+16)) = eK
	*(*int32)(unsafe.Add(a, uint32(aO))) = 1
	eL = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = eL
	eM = 4647292602981285888
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = eM
	eN = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = eN
	S = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = S
	*(*float64)(unsafe.Add(a, uint32(b)+3968)) = base.F64_convert_i32_u(ay)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = eM
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = eL
	po = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = po
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = eN
	Fn240(m, b+4032, b+456, b+440, b+424, b+408)
	a = m.M
	iq = m.ExcPending
	if iq != 0 {
		goto a
	}
	eO = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[291]))) = eP
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = eP
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = eO
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = E
	Fn751(m, b+3952, b+392, b+376, b+360, b+344)
	a = m.M
	ir = m.ExcPending
	if ir != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = n
	pp = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = pp
	pq = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = pq
	Fn1999(m, b+328)
	a = m.M
	is = m.ExcPending
	if is != 0 {
		goto a
	}
	goto b
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = n
	pk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[238])))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = pk
	pl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[239])))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = pl
	pm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = pm
	pn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[318])))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = pn
	ih = Fn2105(m, b+504, b+488)
	a = m.M
	ii = m.ExcPending
	if ii != 0 {
		goto a
	}
	if ih != -1 {
		goto m
	}
	goto R
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = n
	pi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[290])))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = pi
	pj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[293])))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = pj
	Fn1308(m, b+4064, b+520)
	a = m.M
	ig = m.ExcPending
	if ig != 0 {
		goto a
	}
	fy = *(*float64)(unsafe.Add(a, uint32(b)+4064))
	eB = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[318]))) = eB
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[319]))) = fy
	eC = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = eC
	if eB != eC {
		goto cw
	}
	fz = fy
	goto aF
cp:
	il = Fn2003(m, cR, cP)
	a = m.M
	ay = il
	goto cq
J:
	a1 = eF<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(K)) | -2251799813685248
	goto al
cr:
	if base.F64_ge(K, float64(0)) == 0 {
		goto cx
	}
	if base.F64_lt(K, float64(4.294967296e+09)) != 0 {
		goto J
	}
cx:
	if base.F64_ge(K, float64(2.251799813685248e+15)) == 0 {
		goto am
	}
	if base.F64_lt(K, float64(2.251804108652544e+15)) == 0 {
		goto am
	}
	cV = base.I32_trunc_sat_f64_u(base.F64_add(K, float64(-2.251799813685248e+15)))
cy:
	a1 = base.I64_extend_i32_u(cV) | -2212217395085312
	goto al
cs:
	eI = 9221120237041090560
	goto ct
am:
	im = 0
	cT = Fn1981(m, im, 4)
	a = m.M
	in = *(*int32)(unsafe.Add(a, _consts[40]))
	bu = cT + in
	eJ = base.I64_trunc_sat_f64_u(base.F64_abs(K))
	*(*int64)(unsafe.Add(a, uint32(bu)+8)) = eJ
	*(*int32)(unsafe.Add(a, uint32(bu))) = base.F64_lt(K, float64(0))
	if uint64(eJ) < 4294967296 {
		goto cz
	}
	cU = 2
cA:
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = cU
	cV = cT
	goto cy
cz:
	cU = 1
	goto cA
cu:
	eK = -2243003720663040
	goto cv
cg:
	bY = base.F64_convert_i32_u(base.B2i32(2 < uint32(bv&-5)) & base.B2i32(bv&-129 != 67))
	goto cm
ci:
	iz = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	ah = *(*int64)(unsafe.Add(a, uint32(cX+iz)))
	if ah == 0 {
		eR = 0
		*(*int64)(unsafe.Add(a, uint32(z)+40)) = eR
		*(*int64)(unsafe.Add(a, uint32(z)+32)) = eR
		goto h
	}
	if !(18444492273895866367 < uint64(ah)) {
		*(*int64)(unsafe.Add(a, uint32(z)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(z)+32)) = ah
		goto h
	}
	if ah&4398046511104 != 0 {
		Fn1982(m, z+32, ah)
		a = m.M
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(z)+40)) = int64(uint64(ah)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(z)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(ah))
	goto h
ck:
	*(*int64)(unsafe.Add(a, uint32(as)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(as))) = 4665148671816368128
	goto ak
cj:
	pv = *(*int64)(unsafe.Add(a, uint32(z)+16))
	*(*int64)(unsafe.Add(a, uint32(z))) = pv
	pw = *(*int64)(unsafe.Add(a, uint32(z)+24))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = pw
	Fn1045(m, z+32, z)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(as)+8)) = 195
	rO = *(*float64)(unsafe.Add(a, uint32(z)+32))
	*(*float64)(unsafe.Add(a, uint32(as))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(rO))
	goto ak
cl:
	rP = *(*float64)(unsafe.Add(a, uint32(cZ)))
	bx = base.I32_trunc_sat_f64_u(rP)
	if c0 == bx {
		az = 1
		goto i
	}
	iA = 0
	by = *(*int32)(unsafe.Add(a, _consts[40]))
	bz = by + bx
	iB = *(*int32)(unsafe.Add(a, uint32(bz)))
	if iB != c1 {
		goto cB
	}
	if eT == 195 {
		goto cC
	}
	iC = Fn2091(m, c0, bx, c1)
	a = m.M
	az = iC
	goto i
cB:
	az = iA
	goto i
cC:
	iD = *(*int32)(unsafe.Add(a, uint32(bz+4)))
	iE = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[700])))
	iF = *(*int32)(unsafe.Add(a, uint32(bz+6)))
	iG = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[701])))
	az = base.B2i32(iD == iE) & base.B2i32(iF == iG)
	goto i
H:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = n
	pS = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = pS
	pT = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = pT
	Fn2110(m, b+3792, b+1064, 101184, 1214208)
	a = m.M
	iS = m.ExcPending
	if iS != 0 {
		goto a
	}
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[336]))) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[267]))) = e0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = eZ
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = e0
	Fn2110(m, b+3776, b+1048, 88688, 1214280)
	a = m.M
	iT = m.ExcPending
	if iT != 0 {
		goto a
	}
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[266]))) = e1
	pU = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269]))) = pU
	if base.I32_wrap_i64(e1) != 1 {
		goto cD
	}
	pV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[266])))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = pV
	pW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269])))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = pW
cE:
	pZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[336])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = pZ
	p0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[267])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[291]))) = p0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[290]))) = 1
	rU = *(*float64)(unsafe.Add(a, uint32(b)+3760))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[293]))) = base.F64_add(rU, float64(-1))
	iV = *(*int32)(unsafe.Add(a, uint32(l)))
	if iV != 0 {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = n
	Fn2001(m, 42, 72808)
	a = m.M
	iW = m.ExcPending
	if iW != 0 {
		goto a
	}
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = n
	pD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[296])))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = pD
	pE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = pE
	Fn2110(m, b+4848, b+1128, 31320, 1214136)
	a = m.M
	iI = m.ExcPending
	if iI != 0 {
		goto a
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if c4 != 33 {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = n
	pF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = pF
	pG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = pG
	at = b + 3808
	iJ = 0
	iK = m.G0
	A = iK - 48
	m.G0 = A
	c5 = *(*int32)(unsafe.Add(a, _consts[40]))
	rR = *(*float64)(unsafe.Add(a, uint32(b+1112)))
	bA = c5 + base.I32_trunc_sat_f64_u(rR)
	iL = *(*int32)(unsafe.Add(a, uint32(bA)))
	if iL == iJ {
		goto cH
	}
	iM = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	if iM != 0 {
		goto cI
	}
cH:
	eV = 0
	*(*int64)(unsafe.Add(a, uint32(A)+40)) = eV
	*(*int64)(unsafe.Add(a, uint32(A)+32)) = eV
j:
	eX = *(*int64)(unsafe.Add(a, uint32(A)+40))
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = eX
	pH = *(*int64)(unsafe.Add(a, uint32(A)+32))
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = pH
	c6 = base.I32_wrap_i64(eX)
	if c6 == 33 {
		goto cJ
	}
	if c6 != 6 {
		goto cK
	}
	*(*int64)(unsafe.Add(a, uint32(at)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(at))) = 4665131079630323712
an:
	m.G0 = A + 48
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = n
	pK = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = pK
	pL = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = pL
	c7 = b + 1096
	c8 = 7648
	c9 = 8
	eY = *(*int64)(unsafe.Add(a, uint32(c7)+8))
	if eY&-129 == 67 {
		goto cL
	}
	aA = 0
k:
	b0 = base.F64_convert_i32_s(aA)
cM:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[290]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[293]))) = b0
	if base.F64_eq(b0, float64(0)) != 0 {
		goto H
	}
	goto I
co:
	c3 = base.I32_wrap_i64(eU)
	if c3&-129 != 67 {
		goto cN
	}
	if aP&127 == 67 {
		goto cO
	}
cN:
	if c3 != aP {
		goto e
	}
	if base.I32_trunc_sat_f64_u(fA) != base.I32_trunc_sat_f64_u(bZ) {
		goto e
	}
	goto I
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = n
	pz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[296])))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = pz
	pA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = pA
	pB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = pB
	pC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = pC
	iH = Fn2093(m, b+1160, b+1144)
	a = m.M
	if iH != 0 {
		goto I
	}
	goto e
cG:
	if c4 == 6 {
		goto cP
	}
	fB = float64(0)
cQ:
	b0 = fB
	goto cM
cI:
	iN = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	ai = *(*int64)(unsafe.Add(a, uint32(c5+iN)))
	if ai == 0 {
		eW = 0
		*(*int64)(unsafe.Add(a, uint32(A)+40)) = eW
		*(*int64)(unsafe.Add(a, uint32(A)+32)) = eW
		goto j
	}
	if !(18444492273895866367 < uint64(ai)) {
		*(*int64)(unsafe.Add(a, uint32(A)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(A)+32)) = ai
		goto j
	}
	if ai&4398046511104 != 0 {
		Fn1982(m, A+32, ai)
		a = m.M
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(A)+40)) = int64(uint64(ai)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(A)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(ai))
	goto j
cK:
	*(*int64)(unsafe.Add(a, uint32(at)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(at))) = 4665148671816368128
	goto an
cJ:
	pI = *(*int64)(unsafe.Add(a, uint32(A)+16))
	*(*int64)(unsafe.Add(a, uint32(A))) = pI
	pJ = *(*int64)(unsafe.Add(a, uint32(A)+24))
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = pJ
	Fn1045(m, A+32, A)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(at)+8)) = 195
	rS = *(*float64)(unsafe.Add(a, uint32(A)+32))
	*(*float64)(unsafe.Add(a, uint32(at))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(rS))
	goto an
cL:
	rT = *(*float64)(unsafe.Add(a, uint32(c7)))
	bB = base.I32_trunc_sat_f64_u(rT)
	if c8 == bB {
		aA = 1
		goto k
	}
	iO = 0
	bC = *(*int32)(unsafe.Add(a, _consts[40]))
	bD = bC + bB
	iP = *(*int32)(unsafe.Add(a, uint32(bD)))
	if iP != c9 {
		goto cR
	}
	if eY == 195 {
		goto cS
	}
	iQ = Fn2091(m, c8, bB, c9)
	a = m.M
	aA = iQ
	goto k
cR:
	aA = iO
	goto k
cS:
	pM = *(*int64)(unsafe.Add(a, uint32(bD+4)))
	pN = *(*int64)(unsafe.Add(a, uint32(bC)+uint32(_consts[484])))
	pO = *(*int64)(unsafe.Add(a, uint32(bD+4)))
	pP = *(*int64)(unsafe.Add(a, uint32(bC)+uint32(_consts[484])))
	aA = base.B2i32(pM == pN) & base.B2i32(pO == pP)
	goto k
cP:
	fB = float64(1)
	goto cQ
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = n
	pX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[266])))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = pX
	pY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269])))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = pY
	Fn749(m, b+3760, b+1032)
	a = m.M
	iU = m.ExcPending
	if iU != 0 {
		goto a
	}
	goto cE
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = n
	p1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[336])))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = p1
	p2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[267])))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = p2
	p3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[293])))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = p3
	p4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[290])))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = p4
	Fn727(m, b+3744, b+1016, 88688, b+1000, 1214352, 1)
	a = m.M
	iX = m.ExcPending
	if iX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = n
	p5 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = p5
	p6 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = p6
	Fn2110(m, b+3728, b+984, 101312, 1214424)
	a = m.M
	iY = m.ExcPending
	if iY != 0 {
		goto a
	}
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[336]))) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[267]))) = e3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = e2
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = e3
	Fn268(m, b+4784, l2, b+968)
	a = m.M
	iZ = m.ExcPending
	if iZ != 0 {
		goto a
	}
	p7 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(l7)+8)) = p7
	p8 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(l7))) = p8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = n
	p9 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = p9
	qa = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = qa
	Fn2110(m, b+3712, b+952, 89512, 1214496)
	a = m.M
	i0 = m.ExcPending
	if i0 != 0 {
		goto a
	}
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[336]))) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[267]))) = e5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[305]))) = e5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[302]))) = e4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = n
	qb = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = qb
	qc = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = qc
	Fn2110(m, b+3696, b+936, 100776, 1214568)
	a = m.M
	i1 = m.ExcPending
	if i1 != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[336]))) = bS
	qd = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[267]))) = qd
	if 1 < uint64(bS+-1) {
		goto cT
	}
	fC = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[267])))
	fD = float64(0)
	if base.F64_gt(fC, fD)|base.F64_lt(fC, fD) == 1 {
		goto ao
	}
	aB = b + 4800
K:
	e6 = *(*int64)(unsafe.Add(a, uint32(aB)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[266]))) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(aB)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269]))) = e7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = n
	qk = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = qk
	ql = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ql
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = e7
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = e6
	qm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[303])))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = qm
	qn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = qn
	Fn280(m, b+3664, l2, b+888, b+872, b+856)
	a = m.M
	i6 = m.ExcPending
	if i6 != 0 {
		goto a
	}
	qo = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[298]))) = qo
	qp = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[303]))) = qp
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = n
	i7 = 0
	i8 = *(*int32)(unsafe.Add(a, _consts[693]))
	i9 = Fn1981(m, i7, 6)
	a = m.M
	ja = *(*int32)(unsafe.Add(a, _consts[40]))
	db = i9 + ja
	*(*int32)(unsafe.Add(a, uint32(db)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(db))) = i8 + 299
	T = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = T
	qq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[304])))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = qq
	qr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[279])))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = qr
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = T
	qs = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = qs
	qt = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = qt
	qu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[302])))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = qu
	qv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[305])))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = qv
	qw = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = qw
	qx = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = qx
	qy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = qy
	qz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = qz
	qA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[266])))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = qA
	qB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269])))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = qB
	qC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = qC
	qD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[303])))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = qD
	Fn270(m, b+3616, b+840, l2, b+824, b+808, b+792, b+776, b+760, b+744, b+728, b+712)
	a = m.M
	jb = m.ExcPending
	if jb != 0 {
		goto a
	}
	goto aj
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = n
	qg = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = qg
	qh = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = qh
	Fn2110(m, b+3680, b+904, 100760, 1214640)
	a = m.M
	i5 = m.ExcPending
	if i5 != 0 {
		goto a
	}
	qi = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = qi
	qj = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[291]))) = qj
	aB = b + 4848
	goto K
cT:
	da = b + 4800
	if bS == 0 {
		aB = da
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = n
	qe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[336])))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = qe
	qf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[267])))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = qf
	bE = b + 920
	bT = *(*int64)(unsafe.Add(a, uint32(bE)+8))
	if bT != 1 {
		goto cU
	}
	fE = *(*float64)(unsafe.Add(a, uint32(bE)))
	fF = float64(0)
	aQ = base.F64_gt(fE, fF) | base.F64_lt(fE, fF)
L:
	if aQ == 0 {
		aB = da
		goto K
	}
	goto ao
cU:
	b1 = *(*float64)(unsafe.Add(a, uint32(bE)))
	if bT&-129 == 67 {
		i2 = 0
		i3 = *(*int32)(unsafe.Add(a, _consts[40]))
		i4 = *(*int32)(unsafe.Add(a, uint32(i3+base.I32_trunc_sat_f64_u(b1))))
		aQ = base.B2i32(i4 != i2)
		goto L
	}
	if bT == 4 {
		aQ = base.F64_ne(b1, float64(0))
		goto L
	}
	aQ = base.B2i32(base.I32_trunc_sat_f64_u(b1) != 0)
	goto L
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = n
	qJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[266])))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = qJ
	qK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269])))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = qK
	Fn749(m, b+3856, b+280)
	a = m.M
	je = m.ExcPending
	if je != 0 {
		goto a
	}
	goto aH
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = n
	qN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[336])))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = qN
	qO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[267])))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = qO
	qP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[293])))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = qP
	qQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[290])))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = qQ
	Fn727(m, b+3840, b+264, 88688, b+248, 1214064, 1)
	a = m.M
	jh = m.ExcPending
	if jh != 0 {
		goto a
	}
	ji = 0
	jj = *(*int32)(unsafe.Add(a, _consts[697]))
	*(*int32)(unsafe.Add(a, _consts[697])) = jj + -1
	goto aj
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = n
	qR = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = qR
	qS = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = qS
	qT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[273])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = qT
	qU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = qU
	Fn727(m, b+3600, b+232, 101184, b+216, 1214712, 1)
	a = m.M
	jl = m.ExcPending
	if jl != 0 {
		goto a
	}
	qV = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[336]))) = qV
	qW = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[267]))) = qW
	if base.I32_wrap_i64(p) != 72 {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = n
	aR = int32(*(*uint8)(unsafe.Add(a, _consts[704])))
	dc = 72
	dd = int32(*(*uint16)(unsafe.Add(a, uint32(aR<<1)+uint32(_consts[120]))))
	bF = aR * 12
	aS = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[121])))
	jm = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[122])))
	if uint32(jm) <= uint32(aS) {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[121]))) = aS + dd
	jn = *(*int32)(unsafe.Add(a, _consts[123]))
	*(*uint8)(unsafe.Add(a, uint32(jn+int32(uint32(aS)>>4)))) = uint8(dc)
	aT = aS
cX:
	bG = k + aT
	*(*int32)(unsafe.Add(a, uint32(bG)+4)) = aT + 16
	*(*int32)(unsafe.Add(a, uint32(bG))) = 0
	*(*int64)(unsafe.Add(a, uint32(bG)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = p
	de = 72
	df = int32(*(*uint16)(unsafe.Add(a, uint32(aR<<1)+uint32(_consts[120]))))
	bH = aR * 12
	aU = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[121])))
	jp = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[122])))
	if uint32(jp) <= uint32(aU) {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[121]))) = aU + df
	jq = *(*int32)(unsafe.Add(a, _consts[123]))
	*(*uint8)(unsafe.Add(a, uint32(jq+int32(uint32(aU)>>4)))) = uint8(de)
	aC = aU
cZ:
	aD = k + aC
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = aC + 16
	*(*int32)(unsafe.Add(a, uint32(aD))) = 0
	*(*int64)(unsafe.Add(a, uint32(aD)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = p
	qX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = qX
	qY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = qY
	dg = b + 120
	L = *(*float64)(unsafe.Add(a, uint32(dg)))
	fb = *(*int64)(unsafe.Add(a, uint32(dg)+8))
	fc = fb + -1
	if 3 < uint64(fc) {
		goto M
	}
	switch base.I32_wrap_i64(fc) {
	default:
	case 1, 2:
		goto M
	case 3:
		goto c0
	}
	fd = base.I64_reinterpret_f64(L)
	if 18444492273895866367 < uint64(fd) {
		goto c1
	}
	fe = fd
c2:
	a2 = fe
ap:
	ju = 0
	jv = *(*int32)(unsafe.Add(a, _consts[40]))
	dk = jv + aC
	*(*int32)(unsafe.Add(a, uint32(dk))) = 1
	if a2 == 0 {
		goto c3
	}
	fg = a2
c4:
	*(*int64)(unsafe.Add(a, uint32(dk+ju)+16)) = fg
	*(*int32)(unsafe.Add(a, uint32(aD))) = 2
	bV = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(aD)+24)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = c
	fh = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = fh
	a3 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = a3
	*(*float64)(unsafe.Add(a, uint32(b)+3552)) = base.F64_convert_i32_u(aT)
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = a3
	*(*float64)(unsafe.Add(a, uint32(b)+3536)) = base.F64_convert_i32_u(aC)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = p
	qZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[272])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = qZ
	q0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = q0
	q1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = q1
	q2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = q2
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fh
	q3 = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = q3
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a3
	q4 = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q4
	Fn590(m, b+3584, b+104, b+88, b+72, b+56, b+40)
	a = m.M
	jw = m.ExcPending
	if jw != 0 {
		goto a
	}
	q5 = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[336]))) = q5
	q6 = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[267]))) = q6
	aV = l
	aW = q
	a4 = p
	aX = o
	aY = k
	aZ = n
	bW = bU
	goto l
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = n
	q7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[272])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = q7
	q8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = q8
	Fn2110(m, b+4736, b+200, 108624, 1267200)
	a = m.M
	jx = m.ExcPending
	if jx != 0 {
		goto a
	}
	fi = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = fi
	fj = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = fj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = n
	q9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[278])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = q9
	ra = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ra
	rb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = rb
	rc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[272])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = rc
	rd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = rd
	re = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = re
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fj
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fi
	Fn1307(m, b+3520, b+184, b+168, b+152, b+136)
	a = m.M
	jy = m.ExcPending
	if jy != 0 {
		goto a
	}
	rf = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[336]))) = rf
	rg = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[267]))) = rg
	aV = l
	aW = q
	a4 = p
	aX = o
	aY = k
	aZ = n
	bW = bU
	goto l
cW:
	jo = Fn2003(m, dd, dc)
	a = m.M
	aT = jo
	goto cX
cY:
	jr = Fn2003(m, df, de)
	a = m.M
	aC = jr
	goto cZ
M:
	a2 = fb<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(L)) | -2251799813685248
	goto ap
c0:
	if base.F64_ge(L, float64(0)) == 0 {
		goto c5
	}
	if base.F64_lt(L, float64(4.294967296e+09)) != 0 {
		goto M
	}
c5:
	if base.F64_ge(L, float64(2.251799813685248e+15)) == 0 {
		goto aq
	}
	if base.F64_lt(L, float64(2.251804108652544e+15)) == 0 {
		goto aq
	}
	dj = base.I32_trunc_sat_f64_u(base.F64_add(L, float64(-2.251799813685248e+15)))
c6:
	a2 = base.I64_extend_i32_u(dj) | -2212217395085312
	goto ap
c1:
	fe = 9221120237041090560
	goto c2
aq:
	js = 0
	dh = Fn1981(m, js, 4)
	a = m.M
	jt = *(*int32)(unsafe.Add(a, _consts[40]))
	bI = dh + jt
	ff = base.I64_trunc_sat_f64_u(base.F64_abs(L))
	*(*int64)(unsafe.Add(a, uint32(bI)+8)) = ff
	*(*int32)(unsafe.Add(a, uint32(bI))) = base.F64_lt(L, float64(0))
	if uint64(ff) < 4294967296 {
		goto c7
	}
	di = 2
c8:
	*(*int32)(unsafe.Add(a, uint32(bI)+4)) = di
	dj = dh
	goto c6
c7:
	di = 1
	goto c8
c3:
	fg = -2243003720663040
	goto c4
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = aZ
	ri = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ri
	rj = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = rj
	rk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = rk
	rl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = rl
	Fn727(m, b+3488, b+24, 101296, b+8, 1214784, 1)
	a = m.M
	jA = m.ExcPending
	if jA != 0 {
		goto a
	}
	goto ax
az:
	dl = int32(rm)
	m.G0 = b
	dm = *(*int32)(unsafe.Add(a, uint32(dl+4)))
	bJ = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = b + 2940
	do = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	if do == 0 {
		goto ar
	}
	if dn == 0 {
		goto ar
	}
	jC = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if jC == dn {
		goto c9
	}
	bK = 0
da:
	if bK != 0 {
		jD = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[692])))
		jE = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[647])))
		jF = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[691])))
		rn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
		jG = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[690])))
		jH = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
		jI = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[689])))
		jJ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
		jK = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[688])))
		b2 = bK
		d = jJ
		c = jK
		e = jI
		f = jH
		g = jG
		j = rn
		h = jF
		i = jE
		D = jD
		b3 = dm
		goto as
	}
	Fn23(m, bJ, dm)
	a = m.M
	jL = m.ExcPending
	if jL != 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	base.Wasm_trap_unreachable()
	for {
	}
c9:
	bK = do
	goto da
ay:
	fk = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fk
	*(*int64)(unsafe.Add(a, uint32(l0))) = fk
	goto c
}
func Fn284(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var bw, fM, b, C, o, bx, n, al, fN, fO, fP, fQ, fR, fS, fT, fU int32
	var fV, fW, by, bz, fX, fY, bA, am, an, D, bB, fZ, f0, bC, f1, bD int32
	var f2, bE, bF, d, bG, f3, f4, f5, f6, f7, bH, f, f8, bI, f9, bJ int32
	var bK, ga, gb, gc, gd, bL, ge, bM, bN, gf, gg, gh, gi, bO, gj, bP int32
	var bQ, gk, gl, gm, gn, bR, gp, bS, bT, gq, gr, gs, gt, gu, bU, gv int32
	var bV, bW, gw, gx, gy, gz, gA, bX, gB, bY, bZ, gC, gD, gE, gF, b0 int32
	var gG, b1, b2, gH, gI, O, b3, gJ, gK, gL, gM, gN, gO, gP, gQ, gR int32
	var gS, gT, b4, b5, gU, gV, b6, ao, ap, E, b7, gW, gX, b8, gY, b9 int32
	var gZ, ca, cb, c, cc, g0, g1, g2, g3, g4, cd, g, g5, ce, g6, cf int32
	var cg, g7, g8, g9, ha, ch, hb, ci, cj, hc, hd, he, hf, ck, hg, cl int32
	var cm, hh, hi, hj, hk, cn, hl, co, cp, hm, hn, ho, hp, hq, cq, hr int32
	var cr, cs, hs, ht, hu, hv, hw, ct, hx, cu, cv, hy, hz, hA, hB, cw int32
	var hC, cx, cy, hD, hE, hF, cz, hG, hH, hI, hJ, cA, hK, hL, cB, hM int32
	var aq, P, cC, hN, hO, hP, cD, ar, hQ, hR, hS, F, as, v, hT, hU int32
	var h, cE, at, hV, hW, hX, cF, cG, cH, cI, au, hY, av, aw, hZ, h0 int32
	var h1, h2, h3, h4, G, ax, h5, h6, h7, Q, h8, ay, h9, ia, ib, R int32
	var ic, cJ, w, id, ie, i, cK, az, ig, ih, ii, cL, cM, cN, cO, aA int32
	var ij, aB, aC, ik, il, H, S, cP, im, in, io, ip, iq, cQ, ir, cR int32
	var cS, is, it, iu, cT, cU, cV, aD, iv, cW, cX, iw, ix, aE, aF, aG int32
	var cY, cZ, c0, c1, aH, T, U, c2, iy, iz, iA, iB, iC, c3, iD, c4 int32
	var c5, iE, iF, iG, iH, iI, c6, c7, c8, aI, V, iJ, iK, iL, I, W int32
	var c9, iM, da, iN, aJ, db, dc, iO, iP, dd, iQ, iR, iS, iT, iU, iV int32
	var iW, iX, iY, iZ, i0, i1, i2, i3, i4, i5, i6, i7, i8, i9, ja, jb int32
	var jc, jd, je, jf, jg, jh, ji, jj, de, aK, jk, jl, jm, J, aL, x int32
	var jn, jo, j, df, aM, jp, jq, jr, dg, dh, di, dj, aN, js, aO, aP int32
	var jt, ju, jv, jw, jx, jy, K, jz, aQ, jA, jB, jC, X, jD, dk, y int32
	var jE, jF, k, dl, aR, jG, jH, jI, dm, dn, do, dp, aS, jJ, aT, aU int32
	var jK, jL, L, Y, dq, jM, jN, jO, jP, jQ, dr, jR, ds, dt, jS, jT int32
	var jU, du, dv, dw, aV, jV, dx, dy, jW, jX, aW, aX, aY, dz, dA, dB int32
	var dC, aZ, Z, aa, dD, jY, jZ, j0, j1, j2, dE, j3, dF, dG, j4, j5 int32
	var j6, j7, j8, dH, dI, dJ, a0, ab, j9, ka, kb, N, ac, dK, kc, dL int32
	var kd, a1, dM, dN, ke, kf, dO, kg, kh, ki, kj, kk, kl, km, kn, ko int32
	var kp, kq, kr, ks, kt, ku, kv, kw, kx, ky, kz, kA, kB, kC, kD, kE int32
	var kF, kG, kH, kI, kJ, kK, l, kL, kM, kN, kO, kP, kQ, kR, kS, kT int32
	var dP, dQ, a2, dR, dS, kU, a3, kV, kW int32
	var e, kX, kY, kZ, k0, k1, k2, dT, dU, k3, k4, dV, dW, k5, k6, dX int64
	var dY, k7, k8, dZ, d0, k9, la, a4, d1, lb, lc, d2, d3, ld, le, lf int64
	var lg, lh, li, lj, lk, ll, lm, ln, lo, lp, lq, lr, ls, lt, lu, d4 int64
	var lv, lw, d5, lx, ly, lz, lA, d6, lB, lC, lD, lE, lF, lG, d7, lH int64
	var lI, lJ, lK, lL, lM, lN, lO, lP, d8, lQ, lR, lS, lT, lU, lV, lW int64
	var lX, lY, lZ, l6, l7, l8, l9, ma, mb, mc, md, me, mf, mg, mh, mi int64
	var mj, mk, d9, ml, mm, ea, mn, mo, mp, mq, mr, ms, a5, eb, ec, ed int64
	var ee, mt, mu, mv, mw, mx, my, mz, mA, mB, ef, eg, eh, ei, mC, mD int64
	var mE, mF, mG, mH, mI, mJ, mK, ej, mL, mM, mN, mO, mP, mQ, mR, mS int64
	var mT, mU, a6, mV, mW, a7, mX, mY, ek, r, el, em, mZ, m0, m1, m2 int64
	var m3, en, eo, m4, a8, m5, m6, m7, a9, ep, m8, m9, ba, na, nb, nc int64
	var nd, eq, s, er, es, ne, nf, ng, nh, ni, et, nj, nk, nl, nm, nn int64
	var no, eu, ev, np, nq, nr, ns, nt, nu, nv, nw, nx, ew, ex, ey, ez int64
	var eA, ny, nz, nA, nB, nC, nD, nE, z, eB, nF, nG, nH, nI, nJ, nK int64
	var nL, nM, eC, eD, eE, eF, eG, ad, eH, eI, nN, nO, nP, nQ, nR, nS int64
	var nT, nU, nV, nW, nX, nY, nZ, n0, n1, n2, n3, n4, n5, n6, n7, n8 int64
	var n9, oa, ob, oc, od, oe, of, og, oh, oi, oj, ok, ol, om, on, oo int64
	var op, oq, or, os, ot, ae, ou, ov, ow, ox, oy, oz, oA, oB, oC, oD int64
	var oE, oF, oG, oH, oI, oJ, oK, oL, oM, oN, oO, oP, oQ, oR, oS, oT int64
	var oU, oV, oW, oX, oY, oZ, o0, o1, o2, o3, o4, o5, o6, o7, o8, o9 int64
	var pa, pb, pc, pd, pe, pf, pg, ph, pi, pj, pk, pl, pm, pn, po, pp int64
	var pq, pr, ps, pt, pu, pv, pw, px, py, pz, pA, pB, eJ, pC, pD, pE int64
	var pF, pG, pH, bb, pI, pJ, bc, pK, pL, eK, t, eL, eM, pM, pN, pO int64
	var pP, pQ, eN, eO, pR, pS, bd, pT, pU, pV, pW, eP, u, eQ, eR, pX int64
	var pY, pZ, p0, p1, eS, p2, p3, p4, p5, eT, eU, p6, p7, p8, p9, qa int64
	var qb, qc, qd, qe, eV, eW, eX, eY, eZ, qf, qg, qh, qi, qj, qk, ql int64
	var A, qm, qn, qo, qp, qq, qr, qs, qt, qu, qv, e0, e1, e2, e3, e4 int64
	var af, e5, e6, qw, qx, qy, e7, e8, e9, fa, qz, qA, qB, qC, qD, qE int64
	var qF, qG, qH, qI, qJ, qK, qL, qM, qN, qO, qP, qQ, qR, qS, qT, qU int64
	var qV, qW, qX, qY, qZ, q0, q1, q2, q3, q4, q5, q6, q7, q8, q9, ra int64
	var rb, rc, rd, re, ag, rf, rg, rh, ri, rj, rk, rl, rm, rn, ro, rp int64
	var rq, rr, rs, rt, ru, rv, rw, rx, ry, rz, rA, rB, rC, rD, rE, rF int64
	var rG, rH, rI, rJ, rK, rL, rM, rN, rO, rP, rQ, rR, rS, rT, rU, rV int64
	var rW, rX, rY, rZ, r0, r1, r2, r3, r4, r5, r6, r7, r8, r9, sa, sb int64
	var sc, sd, se, sf, sg, sh, si, sj, sk, sl, sm, sn, so, sp, sq, sr int64
	var ss, st, su, sv, sw, sx, fb, sy, sz, sA, sB, sC, sD, sE, sF, sG int64
	var sH, sI, sJ, sK, sL, sM, sN, sO, sP, sQ, sR, sS, sT, sU, sV, sW int64
	var sX, sY, sZ, s0 int64
	var s1, be, bf, fc, s2, s3, s4, fd, bg, bh, fe, bi, bj, ff, fg, fh float64
	var bk, fi, s5, s6, s7, fj, fk, fl, fm, fn, bl, s8, fo, fp, fq, fr float64
	var bm, s9, ta, tb, fs, bn, bo, ft, fu, tc, td, bp, fv, fw, te, ah float64
	var p, ai, tf, tg, bq, fx, fy, fz, fA, br, fB, th, ti, tj, B, fC float64
	var tk, fD, fE, fF, fG, bs, tl, tm, tn, fH, bt, bu, fI, fJ, to, tp float64
	var bv, fK, fL, tq, aj, q, ak, tr, ts, tt float64
	_, _, _, _, _, _, _, _ = fW, fY, fZ, f4, gT, gV, gW, g1
	bw = 0
	fM = m.G0
	b = fM - 14736
	m.G0 = b
	C = 33030144
	o = b + 4248
	bx = -1
	n = bw
	al = bw
aK:
	switch bx + -1 {
	case 0:
		d = n
		bG = al
		goto P
	case 1:
		c = n
		cc = al
		goto Q
	default:
	}
	if uint32(C) <= uint32(b+4352) {
		goto R
	}
	fN = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(fN-(b+4352)) < 131073 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = n
	Fn474(m, b+4352)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
R:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[263]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[478]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[479]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[482]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[483]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = n
	kX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = kX
	kY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = kY
	Fn2110(m, b+4320, b+2808, 101272, 1148616)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	kZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[554])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[552]))) = kZ
	k0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[555])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[553]))) = k0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = n
	k1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = k1
	k2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = k2
	Fn2110(m, b+3920, b+2792, 72848, 1148688)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	dT = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[554]))) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[555]))) = dU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[557]))) = dU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[556]))) = dT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = n
	k3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = k3
	k4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = k4
	Fn2110(m, b+3904, b+2776, 101296, 1148760)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	dV = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[554]))) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[555]))) = dW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[559]))) = dW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[558]))) = dV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = n
	k5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = k5
	k6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = k6
	Fn2110(m, b+3888, b+2760, 99960, 1148832)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	dX = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[554]))) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[555]))) = dY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[566]))) = dY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[560]))) = dX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = n
	k7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = k7
	k8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = k8
	Fn2110(m, b+3872, b+2744, 101312, 1148904)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[554]))) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[555]))) = d0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[564]))) = d0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[565]))) = dZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = n
	k9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = k9
	la = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = la
	Fn2110(m, b+3856, b+2728, 89536, 1148976)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[554]))) = a4
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[555]))) = d1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261]))) = d1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[563]))) = a4
	if base.I32_wrap_i64(a4) != 7 {
		goto S
	}
	s1 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	if base.I32_trunc_sat_f64_u(s1) != 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = o
	lb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = lb
	lc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = lc
	Fn2110(m, b+3840, b+1336, 101184, 1149048)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	fW = 0
	by = *(*int32)(unsafe.Add(a, _consts[697]))
	bz = by + 1
	*(*int32)(unsafe.Add(a, _consts[697])) = bz
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+3848))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[554]))) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+3840))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[555]))) = d3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261]))) = d3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[563]))) = d2
	fX = *(*int32)(unsafe.Add(a, _consts[698]))
	if by < fX {
		bD = bz
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = o
	fY = 0
	bA = *(*int32)(unsafe.Add(a, _consts[697]))
	am = *(*int32)(unsafe.Add(a, _consts[698]))
	if bA <= am {
		bB = am
		goto aL
	}
	an = am
aM:
	if an != 0 {
		goto aN
	}
	D = 8
aO:
	if D < bA {
		an = D
		goto aM
	}
	*(*int32)(unsafe.Add(a, _consts[698])) = D
	bB = D
aL:
	fZ = 0
	f0 = *(*int32)(unsafe.Add(a, _consts[699]))
	bC = Fn470(m, f0, bB*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[699])) = bC
	if bC != 0 {
		goto aP
	}
	Fn1128(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	goto aQ
b:
	goto aR
a:
	kT = int32(m.ExcTag)
	s0 = int64(m.ExcVals[0])
	m.ExcPending = 0
	if kT == 0 {
		goto aS
	}
	m.ExcPending = 1
aT:
	return
c:
	kL = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if kL != 0 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = l
	Fn2001(m, 42, 72808)
	a = m.M
	kM = m.ExcPending
	if kM != 0 {
		goto a
	}
	goto b
f:
	m.G0 = b + 14736
	return
U:
	pE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = pE
	pF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(l4))) = pF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = d
	pG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = pG
	pH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = pH
	Fn2110(m, b+3824, b+1288, 100776, 1217016)
	a = m.M
	jj = m.ExcPending
	if jj != 0 {
		goto a
	}
	bq = *(*float64)(unsafe.Add(a, uint32(b)+3824))
	bb = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[450]))) = bb
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[453]))) = bq
	if 1 < uint64(bb+-1) {
		goto aV
	}
	fx = float64(0)
	de = base.F64_gt(bq, fx) | base.F64_lt(bq, fx)
	if de == 0 {
		goto o
	}
	if de != 0 {
		goto aW
	}
	fy = float64(1)
aX:
	B = fy
p:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = B
	fC = float64(0)
	if base.F64_gt(B, fC)|base.F64_lt(B, fC) != 1 {
		goto aY
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = 2
	jz = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	tk = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = base.F64_convert_i32_u(base.B2i32(jz != 7) | base.B2i32(base.I32_trunc_sat_f64_u(tk) != 0))
aY:
	eO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	if 1 < uint64(eO+-1) {
		goto aZ
	}
	fD = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	fE = float64(0)
	if base.F64_gt(fD, fE)|base.F64_lt(fD, fE) == 1 {
		goto V
	}
	l = d
	goto c
d:
	pC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262]))) = pC
	pD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[263])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = pD
	goto U
Q:
	if cc != 0 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = c
	lX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = lX
	lY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = lY
	lZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = lZ
	l6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = l6
	l7 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = l7
	l8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = l8
	l9 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = l9
	ma = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = ma
	Fn323(m, l0, l1, b+1400, b+1384, b+1368, b+1352)
	a = m.M
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	g1 = 0
	g2 = *(*int32)(unsafe.Add(a, _consts[697]))
	*(*int32)(unsafe.Add(a, _consts[697])) = g2 + -1
	goto f
S:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = o
	lF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[554])))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = lF
	lG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[555])))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = lG
	Fn2110(m, b+3440, b+2712, 74728, 1219248)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[554]))) = d7
	lH = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[555]))) = lH
	if base.I32_wrap_i64(d7) != 72 {
		goto a1
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262]))) = 1
	gM = *(*int32)(unsafe.Add(a, _consts[40]))
	s2 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[555])))
	gN = *(*int32)(unsafe.Add(a, uint32(gM+base.I32_trunc_sat_f64_u(s2))))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = base.F64_convert_i32_u(gN)
a2:
	lM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = lM
	lN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = lN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = o
	lO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[563])))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = lO
	lP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = lP
	Fn2110(m, b+3408, b+2680, 88664, 1219320)
	a = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[554]))) = d8
	lQ = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[555]))) = lQ
	if base.I32_wrap_i64(d8) != 72 {
		goto a3
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262]))) = 1
	gQ = *(*int32)(unsafe.Add(a, _consts[40]))
	s3 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[555])))
	gR = *(*int32)(unsafe.Add(a, uint32(gQ+base.I32_trunc_sat_f64_u(s3))))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = base.F64_convert_i32_u(gR)
a4:
	gT = 0
	b4 = *(*int32)(unsafe.Add(a, _consts[697]))
	b5 = b4 + 1
	*(*int32)(unsafe.Add(a, _consts[697])) = b5
	lV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = lV
	lW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = lW
	gU = *(*int32)(unsafe.Add(a, _consts[698]))
	if b4 < gU {
		b9 = b5
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = o
	gV = 0
	b6 = *(*int32)(unsafe.Add(a, _consts[697]))
	ao = *(*int32)(unsafe.Add(a, _consts[698]))
	if b6 <= ao {
		b7 = ao
		goto a5
	}
	ap = ao
a6:
	if ap != 0 {
		goto a7
	}
	E = 8
a8:
	if E < b6 {
		ap = E
		goto a6
	}
	*(*int32)(unsafe.Add(a, _consts[698])) = E
	b7 = E
a5:
	gW = 0
	gX = *(*int32)(unsafe.Add(a, _consts[699]))
	b8 = Fn470(m, gX, b7*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[699])) = b8
	if b8 != 0 {
		goto a9
	}
	Fn1128(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	if bG != 0 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = d
	ld = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ld
	le = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = le
	lf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = lf
	lg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = lg
	lh = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = lh
	li = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = li
	lj = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = lj
	lk = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = lk
	Fn323(m, l0, l1, b+56, b+40, b+24, b+8)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	f4 = 0
	f5 = *(*int32)(unsafe.Add(a, _consts[697]))
	*(*int32)(unsafe.Add(a, _consts[697])) = f5 + -1
	goto f
T:
	f2 = *(*int32)(unsafe.Add(a, _consts[699]))
	bE = f2 + bD*164 + -164
	bF = b + 2828
	if bF == 0 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bE)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(bE))) = bF
	d = o
	bG = 0
	goto P
aP:
	f1 = *(*int32)(unsafe.Add(a, _consts[697]))
	bD = f1
	goto T
aN:
	D = an << 1
	goto aO
bb:
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	f6 = 0
	f7 = *(*int32)(unsafe.Add(a, _consts[697]))
	*(*int32)(unsafe.Add(a, _consts[697])) = f7 + -1
	ll = *(*int64)(unsafe.Add(a, _consts[703]))
	lm = *(*int64)(unsafe.Add(a, _consts[702]))
	bH = *(*int32)(unsafe.Add(a, _consts[40]))
	f = bH + l1
	f8 = 7
	*(*uint8)(unsafe.Add(a, uint32(f)+2368)) = uint8(f8)
	*(*int64)(unsafe.Add(a, uint32(f)+2360)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[263]))) = lm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260]))) = ll
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = d
	bI = *(*int32)(unsafe.Add(a, _consts[706]))
	if bI == f6 {
		goto X
	}
	if uint32(l1) < uint32(bI) {
		goto bc
	}
	f9 = *(*int32)(unsafe.Add(a, _consts[707]))
	bJ = int32(uint32(l1) >> 5)
	bK = f9 + bJ&134217472 + bJ&224
	ln = *(*int64)(unsafe.Add(a, uint32(bK)))
	lo = *(*int64)(unsafe.Add(a, uint32(bK)+16))
	if ln&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(lo^-1) == 0 {
		goto X
	}
bc:
	ga = *(*int32)(unsafe.Add(a, _consts[708]))
	gb = 1
	*(*uint8)(unsafe.Add(a, uint32(ga+int32(uint32(l1)>>9)))) = uint8(gb)
X:
	gc = 7
	*(*uint8)(unsafe.Add(a, uint32(f)+2496)) = uint8(gc)
	*(*int64)(unsafe.Add(a, uint32(f)+2488)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = d
	gd = 0
	bL = *(*int32)(unsafe.Add(a, _consts[706]))
	if bL == gd {
		goto Y
	}
	if uint32(l1) < uint32(bL) {
		goto bd
	}
	ge = *(*int32)(unsafe.Add(a, _consts[707]))
	bM = int32(uint32(l1) >> 5)
	bN = ge + bM&134217472 + bM&224
	lp = *(*int64)(unsafe.Add(a, uint32(bN)))
	lq = *(*int64)(unsafe.Add(a, uint32(bN)+16))
	if lp&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(lq^-1) == 0 {
		goto Y
	}
bd:
	gf = *(*int32)(unsafe.Add(a, _consts[708]))
	gg = 1
	*(*uint8)(unsafe.Add(a, uint32(gf+int32(uint32(l1)>>9)))) = uint8(gg)
Y:
	gh = 7
	*(*uint8)(unsafe.Add(a, uint32(f)+2480)) = uint8(gh)
	*(*int64)(unsafe.Add(a, uint32(f)+2472)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = d
	gi = 0
	bO = *(*int32)(unsafe.Add(a, _consts[706]))
	if bO == gi {
		goto Z
	}
	if uint32(l1) < uint32(bO) {
		goto be
	}
	gj = *(*int32)(unsafe.Add(a, _consts[707]))
	bP = int32(uint32(l1) >> 5)
	bQ = gj + bP&134217472 + bP&224
	lr = *(*int64)(unsafe.Add(a, uint32(bQ)))
	ls = *(*int64)(unsafe.Add(a, uint32(bQ)+16))
	if lr&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(ls^-1) == 0 {
		goto Z
	}
be:
	gk = *(*int32)(unsafe.Add(a, _consts[708]))
	gl = 1
	*(*uint8)(unsafe.Add(a, uint32(gk+int32(uint32(l1)>>9)))) = uint8(gl)
Z:
	gm = 7
	*(*uint8)(unsafe.Add(a, uint32(f)+2464)) = uint8(gm)
	*(*int64)(unsafe.Add(a, uint32(f)+2456)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = d
	gn = 0
	bR = *(*int32)(unsafe.Add(a, _consts[706]))
	if bR == gn {
		goto aa
	}
	if uint32(l1) < uint32(bR) {
		goto bf
	}
	gp = *(*int32)(unsafe.Add(a, _consts[707]))
	bS = int32(uint32(l1) >> 5)
	bT = gp + bS&134217472 + bS&224
	lt = *(*int64)(unsafe.Add(a, uint32(bT)))
	lu = *(*int64)(unsafe.Add(a, uint32(bT)+16))
	if lt&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(lu^-1) == 0 {
		goto aa
	}
bf:
	gq = *(*int32)(unsafe.Add(a, _consts[708]))
	gr = 1
	*(*uint8)(unsafe.Add(a, uint32(gq+int32(uint32(l1)>>9)))) = uint8(gr)
aa:
	gs = 2
	*(*uint8)(unsafe.Add(a, uint32(f)+2512)) = uint8(gs)
	gt = 7
	*(*uint8)(unsafe.Add(a, uint32(f)+2416)) = uint8(gt)
	d4 = 0
	*(*int64)(unsafe.Add(a, uint32(f)+2504)) = d4
	*(*int64)(unsafe.Add(a, uint32(f)+2408)) = d4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = d
	gu = 0
	bU = *(*int32)(unsafe.Add(a, _consts[706]))
	if bU == gu {
		goto ab
	}
	if uint32(l1) < uint32(bU) {
		goto bg
	}
	gv = *(*int32)(unsafe.Add(a, _consts[707]))
	bV = int32(uint32(l1) >> 5)
	bW = gv + bV&134217472 + bV&224
	lv = *(*int64)(unsafe.Add(a, uint32(bW)))
	lw = *(*int64)(unsafe.Add(a, uint32(bW)+16))
	if lv&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(lw^-1) == 0 {
		goto ab
	}
bg:
	gw = *(*int32)(unsafe.Add(a, _consts[708]))
	gx = 1
	*(*uint8)(unsafe.Add(a, uint32(gw+int32(uint32(l1)>>9)))) = uint8(gx)
ab:
	gy = 7
	*(*uint8)(unsafe.Add(a, uint32(f)+2528)) = uint8(gy)
	gz = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+2384)) = uint8(gz)
	d5 = 0
	*(*int64)(unsafe.Add(a, uint32(f)+2520)) = d5
	*(*int64)(unsafe.Add(a, uint32(f)+2376)) = d5
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = d
	gA = 0
	bX = *(*int32)(unsafe.Add(a, _consts[706]))
	if bX == gA {
		goto ac
	}
	if uint32(l1) < uint32(bX) {
		goto bh
	}
	gB = *(*int32)(unsafe.Add(a, _consts[707]))
	bY = int32(uint32(l1) >> 5)
	bZ = gB + bY&134217472 + bY&224
	lx = *(*int64)(unsafe.Add(a, uint32(bZ)))
	ly = *(*int64)(unsafe.Add(a, uint32(bZ)+16))
	if lx&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(ly^-1) == 0 {
		goto ac
	}
bh:
	gC = *(*int32)(unsafe.Add(a, _consts[708]))
	gD = 1
	*(*uint8)(unsafe.Add(a, uint32(gC+int32(uint32(l1)>>9)))) = uint8(gD)
ac:
	gE = 7
	*(*uint8)(unsafe.Add(a, uint32(f)+2400)) = uint8(gE)
	*(*int64)(unsafe.Add(a, uint32(f)+2392)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = d
	gF = 0
	b0 = *(*int32)(unsafe.Add(a, _consts[706]))
	if b0 == gF {
		goto ad
	}
	if uint32(l1) < uint32(b0) {
		goto bi
	}
	gG = *(*int32)(unsafe.Add(a, _consts[707]))
	b1 = int32(uint32(l1) >> 5)
	b2 = gG + b1&134217472 + b1&224
	lz = *(*int64)(unsafe.Add(a, uint32(b2)))
	lA = *(*int64)(unsafe.Add(a, uint32(b2)+16))
	if lz&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(lA^-1) == 0 {
		goto ad
	}
bi:
	gH = *(*int32)(unsafe.Add(a, _consts[708]))
	gI = 1
	*(*uint8)(unsafe.Add(a, uint32(gH+int32(uint32(l1)>>9)))) = uint8(gI)
ad:
	be = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[555]))) = be
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[554]))) = 37
	bf = *(*float64)(unsafe.Add(a, uint32(f)+2328))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2336)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[452]))) = base.I64_extend_i32_u(O)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[419]))) = bf
	fc = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[263])))
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	if d6 != 1 {
		goto bj
	}
	if O != 1 {
		goto d
	}
	if base.F64_ne(fc, bf) != 0 {
		goto d
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = d
	Fn255(m, b+4208, l1)
	a = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	goto U
bj:
	b3 = base.I32_wrap_i64(d6)
	if b3&-129 != 67 {
		goto bk
	}
	if O&127 == 67 {
		goto bl
	}
bk:
	if b3 != O {
		goto d
	}
	if base.I32_trunc_sat_f64_u(fc) == base.I32_trunc_sat_f64_u(bf) {
		goto ae
	}
	goto d
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = d
	lB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = lB
	lC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[263])))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = lC
	lD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[419])))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = lD
	lE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[452])))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = lE
	gJ = Fn2093(m, b+1320, b+1304)
	a = m.M
	if gJ == 0 {
		goto d
	}
	goto ae
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = o
	lI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[554])))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = lI
	lJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[555])))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = lJ
	Fn1308(m, b+3424, b+2696)
	a = m.M
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	lK = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262]))) = lK
	lL = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = lL
	goto a2
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = o
	lR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[554])))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = lR
	lS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[555])))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = lS
	Fn1308(m, b+3392, b+2664)
	a = m.M
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	lT = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262]))) = lT
	lU = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = lU
	goto a4
W:
	gZ = *(*int32)(unsafe.Add(a, _consts[699]))
	ca = gZ + b9*164 + -164
	cb = b + 2828
	if cb == 0 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(ca)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(ca))) = cb
	c = o
	cc = 0
	goto Q
a9:
	gY = *(*int32)(unsafe.Add(a, _consts[697]))
	b9 = gY
	goto W
a7:
	E = ap << 1
	goto a8
bm:
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	g3 = 0
	g4 = *(*int32)(unsafe.Add(a, _consts[697]))
	*(*int32)(unsafe.Add(a, _consts[697])) = g4 + -1
	mb = *(*int64)(unsafe.Add(a, _consts[703]))
	mc = *(*int64)(unsafe.Add(a, _consts[702]))
	cd = *(*int32)(unsafe.Add(a, _consts[40]))
	g = cd + l1
	g5 = 7
	*(*uint8)(unsafe.Add(a, uint32(g)+2368)) = uint8(g5)
	*(*int64)(unsafe.Add(a, uint32(g)+2360)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = mc
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = mb
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = c
	ce = *(*int32)(unsafe.Add(a, _consts[706]))
	if ce == g3 {
		goto af
	}
	if uint32(l1) < uint32(ce) {
		goto bn
	}
	g6 = *(*int32)(unsafe.Add(a, _consts[707]))
	cf = int32(uint32(l1) >> 5)
	cg = g6 + cf&134217472 + cf&224
	md = *(*int64)(unsafe.Add(a, uint32(cg)))
	me = *(*int64)(unsafe.Add(a, uint32(cg)+16))
	if md&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(me^-1) == 0 {
		goto af
	}
bn:
	g7 = *(*int32)(unsafe.Add(a, _consts[708]))
	g8 = 1
	*(*uint8)(unsafe.Add(a, uint32(g7+int32(uint32(l1)>>9)))) = uint8(g8)
af:
	g9 = 7
	*(*uint8)(unsafe.Add(a, uint32(g)+2496)) = uint8(g9)
	*(*int64)(unsafe.Add(a, uint32(g)+2488)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = c
	ha = 0
	ch = *(*int32)(unsafe.Add(a, _consts[706]))
	if ch == ha {
		goto ag
	}
	if uint32(l1) < uint32(ch) {
		goto bo
	}
	hb = *(*int32)(unsafe.Add(a, _consts[707]))
	ci = int32(uint32(l1) >> 5)
	cj = hb + ci&134217472 + ci&224
	mf = *(*int64)(unsafe.Add(a, uint32(cj)))
	mg = *(*int64)(unsafe.Add(a, uint32(cj)+16))
	if mf&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(mg^-1) == 0 {
		goto ag
	}
bo:
	hc = *(*int32)(unsafe.Add(a, _consts[708]))
	hd = 1
	*(*uint8)(unsafe.Add(a, uint32(hc+int32(uint32(l1)>>9)))) = uint8(hd)
ag:
	he = 7
	*(*uint8)(unsafe.Add(a, uint32(g)+2480)) = uint8(he)
	*(*int64)(unsafe.Add(a, uint32(g)+2472)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = c
	hf = 0
	ck = *(*int32)(unsafe.Add(a, _consts[706]))
	if ck == hf {
		goto ah
	}
	if uint32(l1) < uint32(ck) {
		goto bp
	}
	hg = *(*int32)(unsafe.Add(a, _consts[707]))
	cl = int32(uint32(l1) >> 5)
	cm = hg + cl&134217472 + cl&224
	mh = *(*int64)(unsafe.Add(a, uint32(cm)))
	mi = *(*int64)(unsafe.Add(a, uint32(cm)+16))
	if mh&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(mi^-1) == 0 {
		goto ah
	}
bp:
	hh = *(*int32)(unsafe.Add(a, _consts[708]))
	hi = 1
	*(*uint8)(unsafe.Add(a, uint32(hh+int32(uint32(l1)>>9)))) = uint8(hi)
ah:
	hj = 7
	*(*uint8)(unsafe.Add(a, uint32(g)+2464)) = uint8(hj)
	*(*int64)(unsafe.Add(a, uint32(g)+2456)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = c
	hk = 0
	cn = *(*int32)(unsafe.Add(a, _consts[706]))
	if cn == hk {
		goto ai
	}
	if uint32(l1) < uint32(cn) {
		goto bq
	}
	hl = *(*int32)(unsafe.Add(a, _consts[707]))
	co = int32(uint32(l1) >> 5)
	cp = hl + co&134217472 + co&224
	mj = *(*int64)(unsafe.Add(a, uint32(cp)))
	mk = *(*int64)(unsafe.Add(a, uint32(cp)+16))
	if mj&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(mk^-1) == 0 {
		goto ai
	}
bq:
	hm = *(*int32)(unsafe.Add(a, _consts[708]))
	hn = 1
	*(*uint8)(unsafe.Add(a, uint32(hm+int32(uint32(l1)>>9)))) = uint8(hn)
ai:
	ho = 2
	*(*uint8)(unsafe.Add(a, uint32(g)+2512)) = uint8(ho)
	hp = 7
	*(*uint8)(unsafe.Add(a, uint32(g)+2416)) = uint8(hp)
	d9 = 0
	*(*int64)(unsafe.Add(a, uint32(g)+2504)) = d9
	*(*int64)(unsafe.Add(a, uint32(g)+2408)) = d9
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = c
	hq = 0
	cq = *(*int32)(unsafe.Add(a, _consts[706]))
	if cq == hq {
		goto aj
	}
	if uint32(l1) < uint32(cq) {
		goto br
	}
	hr = *(*int32)(unsafe.Add(a, _consts[707]))
	cr = int32(uint32(l1) >> 5)
	cs = hr + cr&134217472 + cr&224
	ml = *(*int64)(unsafe.Add(a, uint32(cs)))
	mm = *(*int64)(unsafe.Add(a, uint32(cs)+16))
	if ml&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(mm^-1) == 0 {
		goto aj
	}
br:
	hs = *(*int32)(unsafe.Add(a, _consts[708]))
	ht = 1
	*(*uint8)(unsafe.Add(a, uint32(hs+int32(uint32(l1)>>9)))) = uint8(ht)
aj:
	hu = 7
	*(*uint8)(unsafe.Add(a, uint32(g)+2528)) = uint8(hu)
	hv = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+2384)) = uint8(hv)
	ea = 0
	*(*int64)(unsafe.Add(a, uint32(g)+2520)) = ea
	*(*int64)(unsafe.Add(a, uint32(g)+2376)) = ea
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = c
	hw = 0
	ct = *(*int32)(unsafe.Add(a, _consts[706]))
	if ct == hw {
		goto ak
	}
	if uint32(l1) < uint32(ct) {
		goto bs
	}
	hx = *(*int32)(unsafe.Add(a, _consts[707]))
	cu = int32(uint32(l1) >> 5)
	cv = hx + cu&134217472 + cu&224
	mn = *(*int64)(unsafe.Add(a, uint32(cv)))
	mo = *(*int64)(unsafe.Add(a, uint32(cv)+16))
	if mn&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(mo^-1) == 0 {
		goto ak
	}
bs:
	hy = *(*int32)(unsafe.Add(a, _consts[708]))
	hz = 1
	*(*uint8)(unsafe.Add(a, uint32(hy+int32(uint32(l1)>>9)))) = uint8(hz)
ak:
	hA = 7
	*(*uint8)(unsafe.Add(a, uint32(g)+2400)) = uint8(hA)
	*(*int64)(unsafe.Add(a, uint32(g)+2392)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = c
	hB = 0
	cw = *(*int32)(unsafe.Add(a, _consts[706]))
	if cw == hB {
		goto al
	}
	if uint32(l1) < uint32(cw) {
		goto bt
	}
	hC = *(*int32)(unsafe.Add(a, _consts[707]))
	cx = int32(uint32(l1) >> 5)
	cy = hC + cx&134217472 + cx&224
	mp = *(*int64)(unsafe.Add(a, uint32(cy)))
	mq = *(*int64)(unsafe.Add(a, uint32(cy)+16))
	if mp&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(mq^-1) == 0 {
		goto al
	}
bt:
	hD = *(*int32)(unsafe.Add(a, _consts[708]))
	hE = 1
	*(*uint8)(unsafe.Add(a, uint32(hD+int32(uint32(l1)>>9)))) = uint8(hE)
al:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = c
	mr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[563])))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = mr
	ms = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = ms
	Fn2110(m, b+3376, b+2648, 74728, 1219392)
	a = m.M
	hF = m.ExcPending
	if hF != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[554]))) = a5
	eb = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[555]))) = eb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = eb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262]))) = a5
	cz = base.I32_wrap_i64(a5)
	if cz == 72 {
		goto bu
	}
	if cz != 0 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = c
	Fn2001(m, 42, 72808)
	a = m.M
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	goto b
am:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = c
	mA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[563])))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = mA
	mB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = mB
	Fn2110(m, b+3296, b+2552, 88664, 1219536)
	a = m.M
	hJ = m.ExcPending
	if hJ != 0 {
		goto a
	}
	ef = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = ef
	fd = *(*float64)(unsafe.Add(a, uint32(b)+3296))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = fd
	cA = base.I32_wrap_i64(ef)
	if cA == 72 {
		goto bw
	}
	if cA != 0 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = c
	Fn2001(m, 42, 72808)
	a = m.M
	hK = m.ExcPending
	if hK != 0 {
		goto a
	}
	goto b
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = c
	mw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[554])))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = mw
	mx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[555])))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = mx
	my = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = my
	mz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = mz
	Fn727(m, b+3312, b+2584, 304, b+2568, 1219464, 1)
	a = m.M
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	goto am
bu:
	ec = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = ec
	ed = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = ed
	ee = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = ee
	s4 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[169])))
	*(*float64)(unsafe.Add(a, uint32(b)+3360)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(s4))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = ec
	mt = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = mt
	mu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = mu
	mv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = mv
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = ee
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = ed
	Fn709(m, b+3328, b+2632, b+2616, b+2600)
	a = m.M
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
	goto am
an:
	mJ = *(*int64)(unsafe.Add(a, uint32(aq)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = mJ
	mK = *(*int64)(unsafe.Add(a, uint32(aq)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = mK
	bg = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[478]))) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = 37
	bh = *(*float64)(unsafe.Add(a, uint32(g)+2328))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2336)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[709]))) = base.I64_extend_i32_u(P)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[710]))) = bh
	fe = *(*float64)(unsafe.Add(a, uint32(b)+4064))
	ej = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	if ej != 1 {
		goto by
	}
	if P != 1 {
		goto e
	}
	if base.F64_ne(fe, bh) != 0 {
		goto e
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = c
	Fn255(m, b+4144, l1)
	a = m.M
	hO = m.ExcPending
	if hO != 0 {
		goto a
	}
bz:
	mR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[479])))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = mR
	mS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[482])))
	*(*int64)(unsafe.Add(a, uint32(l4))) = mS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = c
	mT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = mT
	mU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = mU
	Fn2110(m, b+3232, b+2424, 100776, 1219680)
	a = m.M
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
	bi = *(*float64)(unsafe.Add(a, uint32(b)+3232))
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[711]))) = a6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[712]))) = bi
	if 1 < uint64(a6+-1) {
		goto bA
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[483]))) = 2
	bj = float64(0)
	cD = base.F64_gt(bi, bj) | base.F64_lt(bi, bj)
	if cD != 0 {
		goto bB
	}
	ff = float64(1)
bC:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = ff
	if cD == 0 {
		goto q
	}
ap:
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[483])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = a8
	m5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = m5
	if 1 < uint64(a8+-1) {
		goto bD
	}
	fk = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	fl = float64(0)
	if base.F64_gt(fk, fl)|base.F64_lt(fk, fl) == 1 {
		goto aq
	}
r:
	ep = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	if 1 < uint64(ep+-1) {
		goto bE
	}
	fo = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	fp = float64(0)
	if base.F64_gt(fo, fp)|base.F64_lt(fo, fp) != 1 {
		l = c
		goto c
	}
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = c
	na = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[479])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = na
	nb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[482])))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = nb
	Fn2110(m, b+4048, b+2328, 31320, 1219752)
	a = m.M
	ic = m.ExcPending
	if ic != 0 {
		goto a
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+4056))
	if cJ != 33 {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = c
	nc = *(*int64)(unsafe.Add(a, uint32(b)+4056))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = nc
	nd = *(*int64)(unsafe.Add(a, uint32(b)+4048))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = nd
	w = b + 3200
	id = 0
	ie = m.G0
	i = ie - 48
	m.G0 = i
	cK = *(*int32)(unsafe.Add(a, _consts[40]))
	s9 = *(*float64)(unsafe.Add(a, uint32(b+2312)))
	az = cK + base.I32_trunc_sat_f64_u(s9)
	ig = *(*int32)(unsafe.Add(a, uint32(az)))
	if ig == id {
		goto bH
	}
	ih = *(*int32)(unsafe.Add(a, uint32(az)+8))
	if ih != 0 {
		goto bI
	}
bH:
	eq = 0
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = eq
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = eq
g:
	es = *(*int64)(unsafe.Add(a, uint32(i)+40))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = es
	ne = *(*int64)(unsafe.Add(a, uint32(i)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = ne
	cL = base.I32_wrap_i64(es)
	if cL == 33 {
		goto bJ
	}
	if cL != 6 {
		goto bK
	}
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(w))) = 4665131079630323712
ar:
	m.G0 = i + 48
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = c
	nh = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = nh
	ni = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = ni
	cM = b + 2296
	cN = 7648
	cO = 8
	et = *(*int64)(unsafe.Add(a, uint32(cM)+8))
	if et&-129 == 67 {
		goto bL
	}
	H = 0
h:
	bn = base.F64_convert_i32_s(H)
bM:
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+4032)) = bn
	if base.F64_eq(bn, float64(0)) != 0 {
		goto bN
	}
	nn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[479])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[563]))) = nn
	no = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[482])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261]))) = no
	*(*float64)(unsafe.Add(a, uint32(b)+4016)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = 37
	bo = *(*float64)(unsafe.Add(a, uint32(g)+2328))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2336)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[713]))) = base.I64_extend_i32_u(S)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[714]))) = bo
	ft = *(*float64)(unsafe.Add(a, uint32(b)+4064))
	eu = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	if eu != 1 {
		goto bO
	}
	fu = float64(0)
	ev = 7
	if S != 1 {
		ae = ev
		ai = fu
		goto s
	}
	if base.F64_eq(ft, bo) != 0 {
		goto t
	}
	ae = ev
	ai = fu
s:
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = ae
	*(*float64)(unsafe.Add(a, uint32(l4))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = c
	ou = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = ou
	ov = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = ov
	ow = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = ow
	ox = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = ox
	oy = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = oy
	oz = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = oz
	Fn56(m, b+4016, l1, b+1832, b+1816, b+1800)
	a = m.M
	i1 = m.ExcPending
	if i1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = c
	oA = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = oA
	oB = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = oB
	Fn2110(m, b+3184, b+1784, 104936, 1221120)
	a = m.M
	i2 = m.ExcPending
	if i2 != 0 {
		goto a
	}
	tf = *(*float64)(unsafe.Add(a, uint32(b)+3184))
	oC = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = oC
	*(*float64)(unsafe.Add(a, uint32(l2))) = tf
	i3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if i3 != 32 {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = c
	oD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = oD
	oE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = oE
	Fn2110(m, b+3168, b+1656, 77880, 1221192)
	a = m.M
	i4 = m.ExcPending
	if i4 != 0 {
		goto a
	}
	oF = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = oF
	tg = *(*float64)(unsafe.Add(a, uint32(b)+3168))
	*(*float64)(unsafe.Add(a, uint32(b)+4000)) = tg
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = c
	oG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = oG
	oH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = oH
	Fn2110(m, b+3984, b+1640, 104888, 1221264)
	a = m.M
	i5 = m.ExcPending
	if i5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = c
	oI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[479])))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = oI
	oJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[482])))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = oJ
	oK = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = oK
	oL = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = oL
	oM = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = oM
	oN = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = oN
	Fn1047(m, b+3152, b+1624, b+1608, b+1592)
	a = m.M
	i6 = m.ExcPending
	if i6 != 0 {
		goto a
	}
	oO = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = oO
	oP = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = oP
bQ:
	jb = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if jb != 0 {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = c
	Fn2001(m, 42, 72808)
	a = m.M
	jc = m.ExcPending
	if jc != 0 {
		goto a
	}
	goto b
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = c
	cB = b + 4160
	mF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = mF
	mG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = mG
	mH = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = mH
	mI = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = mI
	Fn727(m, cB, b+2488, 304, b+2472, 1219608, 1)
	a = m.M
	hM = m.ExcPending
	if hM != 0 {
		goto a
	}
	aq = cB
	goto an
bw:
	eg = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = eg
	eh = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = eh
	ei = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = ei
	*(*float64)(unsafe.Add(a, uint32(b)+3280)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(fd))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = eg
	mC = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = mC
	mD = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = mD
	mE = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = mE
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = ei
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = eh
	Fn709(m, b+3248, b+2536, b+2520, b+2504)
	a = m.M
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
	aq = b + 4080
	goto an
e:
	mP = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[479]))) = mP
	mQ = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[482]))) = mQ
	goto bz
by:
	cC = base.I32_wrap_i64(ej)
	if cC&-129 != 67 {
		goto bS
	}
	if P&127 == 67 {
		goto bT
	}
bS:
	if cC != P {
		goto e
	}
	if base.I32_trunc_sat_f64_u(fe) == base.I32_trunc_sat_f64_u(bh) {
		goto ao
	}
	goto e
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = c
	mL = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = mL
	mM = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = mM
	mN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[710])))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = mN
	mO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[709])))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = mO
	hN = Fn2093(m, b+2456, b+2440)
	a = m.M
	if hN == 0 {
		goto e
	}
	goto ao
q:
	as = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if as != 33 {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = c
	mX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[479])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = mX
	mY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[482])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = mY
	v = b + 3216
	hT = 0
	hU = m.G0
	h = hU - 48
	m.G0 = h
	cE = *(*int32)(unsafe.Add(a, _consts[40]))
	s5 = *(*float64)(unsafe.Add(a, uint32(b+2392)))
	at = cE + base.I32_trunc_sat_f64_u(s5)
	hV = *(*int32)(unsafe.Add(a, uint32(at)))
	if hV == hT {
		goto bV
	}
	hW = *(*int32)(unsafe.Add(a, uint32(at)+8))
	if hW != 0 {
		goto bW
	}
bV:
	ek = 0
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = ek
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = ek
i:
	em = *(*int64)(unsafe.Add(a, uint32(h)+40))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = em
	mZ = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = mZ
	cF = base.I32_wrap_i64(em)
	if cF == 33 {
		goto bX
	}
	if cF != 6 {
		goto bY
	}
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(v))) = 4665131079630323712
as:
	m.G0 = h + 48
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = c
	m2 = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = m2
	m3 = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = m3
	cG = b + 2376
	cH = 7664
	cI = 6
	en = *(*int64)(unsafe.Add(a, uint32(cG)+8))
	if en&-129 == 67 {
		goto bZ
	}
	G = 0
j:
	fj = base.F64_convert_i32_s(G)
b0:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = fj
	eo = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = eo
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[483]))) = eo
	m4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = m4
	goto ap
bA:
	if a6 == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = c
	mV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[711])))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = mV
	mW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[712])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = mW
	ar = b + 2408
	a7 = *(*int64)(unsafe.Add(a, uint32(ar)+8))
	if a7 != 1 {
		goto b1
	}
	fg = *(*float64)(unsafe.Add(a, uint32(ar)))
	fh = float64(0)
	F = base.F64_gt(fg, fh) | base.F64_lt(fg, fh)
u:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[483]))) = 2
	if F != 0 {
		goto b2
	}
	fi = float64(1)
b3:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = fi
	if F != 0 {
		goto ap
	}
	goto q
bB:
	ff = bj
	goto bC
b1:
	bk = *(*float64)(unsafe.Add(a, uint32(ar)))
	if a7&-129 == 67 {
		hQ = 0
		hR = *(*int32)(unsafe.Add(a, _consts[40]))
		hS = *(*int32)(unsafe.Add(a, uint32(hR+base.I32_trunc_sat_f64_u(bk))))
		F = base.B2i32(hS != hQ)
		goto u
	}
	if a7 == 4 {
		F = base.F64_ne(bk, float64(0))
		goto u
	}
	F = base.B2i32(base.I32_trunc_sat_f64_u(bk) != 0)
	goto u
b2:
	fi = float64(0)
	goto b3
bU:
	fj = base.F64_convert_i32_u(base.B2i32(2 < uint32(as&-5)) & base.B2i32(as&-129 != 67))
	goto b0
bW:
	hX = *(*int32)(unsafe.Add(a, uint32(at)+4))
	r = *(*int64)(unsafe.Add(a, uint32(cE+hX)))
	if r == 0 {
		el = 0
		*(*int64)(unsafe.Add(a, uint32(h)+40)) = el
		*(*int64)(unsafe.Add(a, uint32(h)+32)) = el
		goto i
	}
	if !(18444492273895866367 < uint64(r)) {
		*(*int64)(unsafe.Add(a, uint32(h)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(h)+32)) = r
		goto i
	}
	if r&4398046511104 != 0 {
		Fn1982(m, h+32, r)
		a = m.M
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto i
bY:
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(v))) = 4665148671816368128
	goto as
bX:
	m0 = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(h))) = m0
	m1 = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = m1
	Fn1045(m, h+32, h)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 195
	s6 = *(*float64)(unsafe.Add(a, uint32(h)+32))
	*(*float64)(unsafe.Add(a, uint32(v))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(s6))
	goto as
bZ:
	s7 = *(*float64)(unsafe.Add(a, uint32(cG)))
	au = base.I32_trunc_sat_f64_u(s7)
	if cH == au {
		G = 1
		goto j
	}
	hY = 0
	av = *(*int32)(unsafe.Add(a, _consts[40]))
	aw = av + au
	hZ = *(*int32)(unsafe.Add(a, uint32(aw)))
	if hZ != cI {
		goto b4
	}
	if en == 195 {
		goto b5
	}
	h0 = Fn2091(m, cH, au, cI)
	a = m.M
	G = h0
	goto j
b4:
	G = hY
	goto j
b5:
	h1 = *(*int32)(unsafe.Add(a, uint32(aw+4)))
	h2 = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[700])))
	h3 = *(*int32)(unsafe.Add(a, uint32(aw+6)))
	h4 = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[701])))
	G = base.B2i32(h1 == h2) & base.B2i32(h3 == h4)
	goto j
aq:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = 2
	h8 = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	s8 = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = base.F64_convert_i32_u(base.B2i32(h8 != 7) | base.B2i32(base.I32_trunc_sat_f64_u(s8) != 0))
	goto r
bD:
	if a8 == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = c
	m6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[483])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = m6
	m7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = m7
	ax = b + 2360
	a9 = *(*int64)(unsafe.Add(a, uint32(ax)+8))
	if a9 != 1 {
		goto b6
	}
	fm = *(*float64)(unsafe.Add(a, uint32(ax)))
	fn = float64(0)
	Q = base.F64_gt(fm, fn) | base.F64_lt(fm, fn)
v:
	if Q == 0 {
		goto r
	}
	goto aq
b6:
	bl = *(*float64)(unsafe.Add(a, uint32(ax)))
	if a9&-129 == 67 {
		h5 = 0
		h6 = *(*int32)(unsafe.Add(a, _consts[40]))
		h7 = *(*int32)(unsafe.Add(a, uint32(h6+base.I32_trunc_sat_f64_u(bl))))
		Q = base.B2i32(h7 != h5)
		goto v
	}
	if a9 == 4 {
		Q = base.F64_ne(bl, float64(0))
		goto v
	}
	Q = base.B2i32(base.I32_trunc_sat_f64_u(bl) != 0)
	goto v
bE:
	if ep == 0 {
		l = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = c
	m8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = m8
	m9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = m9
	ay = b + 2344
	ba = *(*int64)(unsafe.Add(a, uint32(ay)+8))
	if ba != 1 {
		goto b7
	}
	fq = *(*float64)(unsafe.Add(a, uint32(ay)))
	fr = float64(0)
	R = base.F64_gt(fq, fr) | base.F64_lt(fq, fr)
w:
	if R == 0 {
		l = c
		goto c
	}
	goto bF
b7:
	bm = *(*float64)(unsafe.Add(a, uint32(ay)))
	if ba&-129 == 67 {
		h9 = 0
		ia = *(*int32)(unsafe.Add(a, _consts[40]))
		ib = *(*int32)(unsafe.Add(a, uint32(ia+base.I32_trunc_sat_f64_u(bm))))
		R = base.B2i32(ib != h9)
		goto w
	}
	if ba == 4 {
		R = base.F64_ne(bm, float64(0))
		goto w
	}
	R = base.B2i32(base.I32_trunc_sat_f64_u(bm) != 0)
	goto w
bG:
	if cJ == 6 {
		goto b8
	}
	fs = float64(0)
b9:
	bn = fs
	goto bM
bI:
	ii = *(*int32)(unsafe.Add(a, uint32(az)+4))
	s = *(*int64)(unsafe.Add(a, uint32(cK+ii)))
	if s == 0 {
		er = 0
		*(*int64)(unsafe.Add(a, uint32(i)+40)) = er
		*(*int64)(unsafe.Add(a, uint32(i)+32)) = er
		goto g
	}
	if !(18444492273895866367 < uint64(s)) {
		*(*int64)(unsafe.Add(a, uint32(i)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(i)+32)) = s
		goto g
	}
	if s&4398046511104 != 0 {
		Fn1982(m, i+32, s)
		a = m.M
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = int64(uint64(s)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto g
bK:
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(w))) = 4665148671816368128
	goto ar
bJ:
	nf = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(i))) = nf
	ng = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = ng
	Fn1045(m, i+32, i)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 195
	ta = *(*float64)(unsafe.Add(a, uint32(i)+32))
	*(*float64)(unsafe.Add(a, uint32(w))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(ta))
	goto ar
bL:
	tb = *(*float64)(unsafe.Add(a, uint32(cM)))
	aA = base.I32_trunc_sat_f64_u(tb)
	if cN == aA {
		H = 1
		goto h
	}
	ij = 0
	aB = *(*int32)(unsafe.Add(a, _consts[40]))
	aC = aB + aA
	ik = *(*int32)(unsafe.Add(a, uint32(aC)))
	if ik != cO {
		goto ca
	}
	if et == 195 {
		goto cb
	}
	il = Fn2091(m, cN, aA, cO)
	a = m.M
	H = il
	goto h
ca:
	H = ij
	goto h
cb:
	nj = *(*int64)(unsafe.Add(a, uint32(aC+4)))
	nk = *(*int64)(unsafe.Add(a, uint32(aB)+uint32(_consts[484])))
	nl = *(*int64)(unsafe.Add(a, uint32(aC+4)))
	nm = *(*int64)(unsafe.Add(a, uint32(aB)+uint32(_consts[484])))
	H = base.B2i32(nj == nk) & base.B2i32(nl == nm)
	goto h
b8:
	fs = float64(1)
	goto b9
at:
	eJ = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eJ
	*(*int64)(unsafe.Add(a, uint32(l0))) = eJ
	goto f
x:
	ae = 7
	ai = float64(0)
	goto s
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = c
	nw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[479])))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = nw
	nx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[482])))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = nx
	Fn2110(m, b+3024, b+2280, 344, 1221696)
	a = m.M
	iu = m.ExcPending
	if iu != 0 {
		goto a
	}
	ew = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = ex
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = ew
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = ex
	cT = b + 2264
	cU = 104736
	cV = 32
	ey = *(*int64)(unsafe.Add(a, uint32(cT)+8))
	if ey&-129 == 67 {
		goto cc
	}
	T = 0
y:
	if T == 0 {
		l = c
		goto c
	}
	*(*float64)(unsafe.Add(a, uint32(b)+4032)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = 37
	bp = *(*float64)(unsafe.Add(a, uint32(g)+2328))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2336)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[715]))) = base.I64_extend_i32_u(U)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[716]))) = bp
	fv = *(*float64)(unsafe.Add(a, uint32(b)+4064))
	ez = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	if ez != 1 {
		goto cd
	}
	eA = 7
	fw = float64(0)
	if U != 1 {
		z = eA
		ah = fw
		goto z
	}
	if base.F64_eq(fv, bp) != 0 {
		goto A
	}
	z = eA
	ah = fw
z:
	*(*float64)(unsafe.Add(a, uint32(b)+4016)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[563]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = c
	eB = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261]))) = eB
	nF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = nF
	nG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = nG
	nH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	nI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = nI
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = nH
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = eB
	Fn56(m, b+4240, l1, b+2216, b+2200, b+2184)
	a = m.M
	iG = m.ExcPending
	if iG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = c
	nJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = nJ
	nK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = nK
	Fn2110(m, b+4032, b+2168, 87952, 1221768)
	a = m.M
	iH = m.ExcPending
	if iH != 0 {
		goto a
	}
	iI = *(*int32)(unsafe.Add(a, uint32(b)+4040))
	if iI != 72 {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = c
	c6 = int32(*(*uint8)(unsafe.Add(a, _consts[704])))
	c7 = 72
	c8 = int32(*(*uint16)(unsafe.Add(a, uint32(c6<<1)+uint32(_consts[120]))))
	aI = c6 * 12
	V = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[121])))
	iJ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[122])))
	if uint32(iJ) <= uint32(V) {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[121]))) = V + c8
	iK = *(*int32)(unsafe.Add(a, _consts[123]))
	*(*uint8)(unsafe.Add(a, uint32(iK+int32(uint32(V)>>4)))) = uint8(c7)
	I = V
cg:
	W = cd + I
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = I + 16
	*(*int32)(unsafe.Add(a, uint32(W))) = 0
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = c
	nL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[563])))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = nL
	nM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = nM
	c9 = b + 2088
	p = *(*float64)(unsafe.Add(a, uint32(c9)))
	eC = *(*int64)(unsafe.Add(a, uint32(c9)+8))
	eD = eC + -1
	if 3 < uint64(eD) {
		goto B
	}
	switch base.I32_wrap_i64(eD) {
	default:
	case 1, 2:
		goto B
	case 3:
		goto ch
	}
	eE = base.I64_reinterpret_f64(p)
	if 18444492273895866367 < uint64(eE) {
		goto ci
	}
	eF = eE
cj:
	ad = eF
au:
	iO = 0
	iP = *(*int32)(unsafe.Add(a, _consts[40]))
	dd = iP + I
	*(*int32)(unsafe.Add(a, uint32(dd))) = 1
	if ad == 0 {
		goto ck
	}
	eH = ad
cl:
	*(*int64)(unsafe.Add(a, uint32(dd+iO)+16)) = eH
	*(*int32)(unsafe.Add(a, uint32(W))) = 1
	eI = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = eI
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = base.F64_convert_i32_u(I)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = c
	nN = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = nN
	nO = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = nO
	nP = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = nP
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = eI
	Fn669(m, b+4016, b+2072, b+2056)
	a = m.M
	iQ = m.ExcPending
	if iQ != 0 {
		goto a
	}
cm:
	iT = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if iT != 0 {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = c
	Fn2001(m, 42, 72808)
	a = m.M
	iU = m.ExcPending
	if iU != 0 {
		goto a
	}
	goto b
t:
	if uint32(C) <= uint32(b+10608) {
		goto av
	}
	in = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(in-(b+10608)) < 131073 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = c
	Fn474(m, b+10608)
	a = m.M
	io = m.ExcPending
	if io != 0 {
		goto a
	}
av:
	nt = int64(*(*uint8)(unsafe.Add(a, uint32(g)+2448)))
	ip = 7
	*(*uint8)(unsafe.Add(a, uint32(g)+2448)) = uint8(ip)
	tc = *(*float64)(unsafe.Add(a, uint32(g)+2440))
	*(*int64)(unsafe.Add(a, uint32(g)+2440)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = c
	iq = 0
	cQ = *(*int32)(unsafe.Add(a, _consts[706]))
	if cQ == iq {
		goto aw
	}
	if uint32(l1) < uint32(cQ) {
		goto co
	}
	ir = *(*int32)(unsafe.Add(a, _consts[707]))
	cR = int32(uint32(l1) >> 5)
	cS = ir + cR&134217472 + cR&224
	nu = *(*int64)(unsafe.Add(a, uint32(cS)))
	nv = *(*int64)(unsafe.Add(a, uint32(cS)+16))
	if nu&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(nv^-1) == 0 {
		goto aw
	}
co:
	is = *(*int32)(unsafe.Add(a, _consts[708]))
	it = 1
	*(*uint8)(unsafe.Add(a, uint32(is+int32(uint32(l1)>>9)))) = uint8(it)
aw:
	ae = nt
	ai = tc
	goto s
bO:
	cP = base.I32_wrap_i64(eu)
	if cP&-129 != 67 {
		goto cp
	}
	if S&127 == 67 {
		goto cq
	}
cp:
	if cP != S {
		goto x
	}
	if base.I32_trunc_sat_f64_u(ft) != base.I32_trunc_sat_f64_u(bo) {
		goto x
	}
	goto t
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = c
	np = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = np
	nq = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = nq
	nr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[714])))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = nr
	ns = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[713])))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = ns
	im = Fn2093(m, b+1864, b+1848)
	a = m.M
	if im == 0 {
		goto x
	}
	goto t
cc:
	td = *(*float64)(unsafe.Add(a, uint32(cT)))
	aD = base.I32_trunc_sat_f64_u(td)
	if cU == aD {
		T = 1
		goto y
	}
	iv = 0
	cW = *(*int32)(unsafe.Add(a, _consts[40]))
	cX = cW + aD
	iw = *(*int32)(unsafe.Add(a, uint32(cX)))
	if iw != cV {
		aH = iv
		goto C
	}
	if ey == 195 {
		goto cr
	}
	ix = Fn2091(m, cU, aD, cV)
	a = m.M
	T = ix
	goto y
C:
	T = aH
	goto y
cr:
	aE = cX + 4
	aF = cW + 104740
	aG = 31
cs:
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	c0 = base.B2i32(cY == cZ)
	if cY != cZ {
		aH = c0
		goto C
	}
	c1 = 1
	if aG != 0 {
		aE = aE + c1
		aF = aF + c1
		aG = aG + -1
		goto cs
	}
	aH = c0
	goto C
D:
	z = 7
	ah = float64(0)
	goto z
A:
	if uint32(C) <= uint32(b+12672) {
		goto ax
	}
	iz = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(iz-(b+12672)) < 131073 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = c
	Fn474(m, b+12672)
	a = m.M
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
ax:
	nC = int64(*(*uint8)(unsafe.Add(a, uint32(g)+2448)))
	iB = 7
	*(*uint8)(unsafe.Add(a, uint32(g)+2448)) = uint8(iB)
	te = *(*float64)(unsafe.Add(a, uint32(g)+2440))
	*(*int64)(unsafe.Add(a, uint32(g)+2440)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = c
	iC = 0
	c3 = *(*int32)(unsafe.Add(a, _consts[706]))
	if c3 == iC {
		goto ay
	}
	if uint32(l1) < uint32(c3) {
		goto ct
	}
	iD = *(*int32)(unsafe.Add(a, _consts[707]))
	c4 = int32(uint32(l1) >> 5)
	c5 = iD + c4&134217472 + c4&224
	nD = *(*int64)(unsafe.Add(a, uint32(c5)))
	nE = *(*int64)(unsafe.Add(a, uint32(c5)+16))
	if nD&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(nE^-1) == 0 {
		goto ay
	}
ct:
	iE = *(*int32)(unsafe.Add(a, _consts[708]))
	iF = 1
	*(*uint8)(unsafe.Add(a, uint32(iE+int32(uint32(l1)>>9)))) = uint8(iF)
ay:
	z = nC
	ah = te
	goto z
cd:
	c2 = base.I32_wrap_i64(ez)
	if c2&-129 != 67 {
		goto cu
	}
	if U&127 == 67 {
		goto cv
	}
cu:
	if c2 != U {
		goto D
	}
	if base.I32_trunc_sat_f64_u(fv) != base.I32_trunc_sat_f64_u(bp) {
		goto D
	}
	goto A
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = c
	ny = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = ny
	nz = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = nz
	nA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[716])))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = nA
	nB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[715])))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = nB
	iy = Fn2093(m, b+2248, b+2232)
	a = m.M
	if iy == 0 {
		goto D
	}
	goto A
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = c
	nQ = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = nQ
	nR = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = nR
	Fn2110(m, b+3968, b+2152, 108584, 1268208)
	a = m.M
	iR = m.ExcPending
	if iR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = c
	nS = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = nS
	nT = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = nT
	nU = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = nU
	nV = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = nV
	nW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = nW
	nX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[563])))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = nX
	Fn1300(m, b+4016, b+2136, b+2120, b+2104)
	a = m.M
	iS = m.ExcPending
	if iS != 0 {
		goto a
	}
	goto cm
cf:
	iL = Fn2003(m, c8, c7)
	a = m.M
	I = iL
	goto cg
B:
	ad = eC<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(p)) | -2251799813685248
	goto au
ch:
	if base.F64_ge(p, float64(0)) == 0 {
		goto cw
	}
	if base.F64_lt(p, float64(4.294967296e+09)) != 0 {
		goto B
	}
cw:
	if base.F64_ge(p, float64(2.251799813685248e+15)) == 0 {
		goto az
	}
	if base.F64_lt(p, float64(2.251804108652544e+15)) == 0 {
		goto az
	}
	dc = base.I32_trunc_sat_f64_u(base.F64_add(p, float64(-2.251799813685248e+15)))
cx:
	ad = base.I64_extend_i32_u(dc) | -2212217395085312
	goto au
ci:
	eF = 9221120237041090560
	goto cj
az:
	iM = 0
	da = Fn1981(m, iM, 4)
	a = m.M
	iN = *(*int32)(unsafe.Add(a, _consts[40]))
	aJ = da + iN
	eG = base.I64_trunc_sat_f64_u(base.F64_abs(p))
	*(*int64)(unsafe.Add(a, uint32(aJ)+8)) = eG
	*(*int32)(unsafe.Add(a, uint32(aJ))) = base.F64_lt(p, float64(0))
	if uint64(eG) < 4294967296 {
		goto cy
	}
	db = 2
cz:
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = db
	dc = da
	goto cx
cy:
	db = 1
	goto cz
ck:
	eH = -2243003720663040
	goto cl
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = c
	nY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = nY
	nZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = nZ
	n0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[553])))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = n0
	n1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[552])))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = n1
	Fn727(m, b+2992, b+2040, 101272, b+2024, 1221840, 1)
	a = m.M
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
	n2 = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = n2
	n3 = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = n3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = c
	n4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = n4
	n5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = n5
	n6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[557])))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = n6
	n7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[556])))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = n7
	Fn727(m, b+2976, b+2008, 72848, b+1992, 1221912, 1)
	a = m.M
	iW = m.ExcPending
	if iW != 0 {
		goto a
	}
	n8 = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = n8
	n9 = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = n9
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = c
	oa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = oa
	ob = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = ob
	oc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[559])))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = oc
	od = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[558])))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = od
	Fn727(m, b+2960, b+1976, 101296, b+1960, 1221984, 1)
	a = m.M
	iX = m.ExcPending
	if iX != 0 {
		goto a
	}
	oe = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = oe
	of = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = of
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = c
	og = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = og
	oh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = oh
	oi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[566])))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = oi
	oj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[560])))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = oj
	Fn727(m, b+2944, b+1944, 99960, b+1928, 1222056, 1)
	a = m.M
	iY = m.ExcPending
	if iY != 0 {
		goto a
	}
	ok = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = ok
	ol = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = ol
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = c
	om = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = om
	on = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = on
	oo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[564])))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = oo
	op = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[565])))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = op
	Fn727(m, b+2928, b+1912, 101312, b+1896, 1222128, 1)
	a = m.M
	iZ = m.ExcPending
	if iZ != 0 {
		goto a
	}
	oq = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = oq
	or = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = or
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = c
	os = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[556])))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = os
	ot = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[557])))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = ot
	Fn253(m, b+2912, l1, b+1880)
	a = m.M
	i0 = m.ExcPending
	if i0 != 0 {
		goto a
	}
	goto at
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = c
	oQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[479])))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = oQ
	oR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[482])))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = oR
	Fn2110(m, b+3968, b+1768, 31320, 1267992)
	a = m.M
	i7 = m.ExcPending
	if i7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = c
	oS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = oS
	oT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = oT
	Fn2110(m, b+3952, b+1752, 77880, 1268064)
	a = m.M
	i8 = m.ExcPending
	if i8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = c
	oU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = oU
	oV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = oV
	Fn2110(m, b+3936, b+1736, 104888, 1268136)
	a = m.M
	i9 = m.ExcPending
	if i9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = c
	oW = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = oW
	oX = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = oX
	oY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[482])))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = oY
	oZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[479])))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = oZ
	o0 = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = o0
	o1 = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = o1
	o2 = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = o2
	o3 = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = o3
	Fn1307(m, b+3136, b+1720, b+1704, b+1688, b+1672)
	a = m.M
	ja = m.ExcPending
	if ja != 0 {
		goto a
	}
	o4 = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = o4
	o5 = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = o5
	goto bQ
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = c
	o6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = o6
	o7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = o7
	o8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[553])))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = o8
	o9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[552])))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = o9
	Fn727(m, b+3120, b+1576, 101272, b+1560, 1221336, 1)
	a = m.M
	jd = m.ExcPending
	if jd != 0 {
		goto a
	}
	pa = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = pa
	pb = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = pb
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = c
	pc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = pc
	pd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = pd
	pe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[557])))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = pe
	pf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[556])))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = pf
	Fn727(m, b+3104, b+1544, 72848, b+1528, 1221408, 1)
	a = m.M
	je = m.ExcPending
	if je != 0 {
		goto a
	}
	pg = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = pg
	ph = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = ph
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = c
	pi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = pi
	pj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = pj
	pk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[559])))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = pk
	pl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[558])))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = pl
	Fn727(m, b+3088, b+1512, 101296, b+1496, 1221480, 1)
	a = m.M
	jf = m.ExcPending
	if jf != 0 {
		goto a
	}
	pm = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = pm
	pn = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = pn
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = c
	po = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = po
	pp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = pp
	pq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[566])))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = pq
	pr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[560])))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = pr
	Fn727(m, b+3072, b+1480, 99960, b+1464, 1221552, 1)
	a = m.M
	jg = m.ExcPending
	if jg != 0 {
		goto a
	}
	ps = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = ps
	pt = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = pt
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = c
	pu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = pu
	pv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = pv
	pw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[564])))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = pw
	px = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[565])))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = px
	Fn727(m, b+3056, b+1448, 101312, b+1432, 1221624, 1)
	a = m.M
	jh = m.ExcPending
	if jh != 0 {
		goto a
	}
	py = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = py
	pz = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = pz
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = c
	pA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[556])))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = pA
	pB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[557])))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = pB
	Fn253(m, b+3040, l1, b+1416)
	a = m.M
	ji = m.ExcPending
	if ji != 0 {
		goto a
	}
	goto at
o:
	aL = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if aL != 33 {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = d
	pK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = pK
	pL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = pL
	x = b + 3808
	jn = 0
	jo = m.G0
	j = jo - 48
	m.G0 = j
	df = *(*int32)(unsafe.Add(a, _consts[40]))
	th = *(*float64)(unsafe.Add(a, uint32(b+1256)))
	aM = df + base.I32_trunc_sat_f64_u(th)
	jp = *(*int32)(unsafe.Add(a, uint32(aM)))
	if jp == jn {
		goto cB
	}
	jq = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	if jq != 0 {
		goto cC
	}
cB:
	eK = 0
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = eK
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = eK
k:
	eM = *(*int64)(unsafe.Add(a, uint32(j)+40))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = eM
	pM = *(*int64)(unsafe.Add(a, uint32(j)+32))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = pM
	dg = base.I32_wrap_i64(eM)
	if dg == 33 {
		goto cD
	}
	if dg != 6 {
		goto cE
	}
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(x))) = 4665131079630323712
aA:
	m.G0 = j + 48
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = d
	pP = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = pP
	pQ = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = pQ
	dh = b + 1240
	di = 7664
	dj = 6
	eN = *(*int64)(unsafe.Add(a, uint32(dh)+8))
	if eN&-129 == 67 {
		goto cF
	}
	K = 0
l:
	B = base.F64_convert_i32_s(K)
	goto p
aV:
	if bb == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = d
	pI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[450])))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = pI
	pJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[453])))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = pJ
	aK = b + 1272
	bc = *(*int64)(unsafe.Add(a, uint32(aK)+8))
	if bc != 1 {
		goto cG
	}
	fz = *(*float64)(unsafe.Add(a, uint32(aK)))
	fA = float64(0)
	J = base.F64_gt(fz, fA) | base.F64_lt(fz, fA)
E:
	if J == 0 {
		goto o
	}
	if J != 0 {
		goto cH
	}
	fB = float64(1)
cI:
	B = fB
	goto p
aW:
	fy = float64(0)
	goto aX
cG:
	br = *(*float64)(unsafe.Add(a, uint32(aK)))
	if bc&-129 == 67 {
		jk = 0
		jl = *(*int32)(unsafe.Add(a, _consts[40]))
		jm = *(*int32)(unsafe.Add(a, uint32(jl+base.I32_trunc_sat_f64_u(br))))
		J = base.B2i32(jm != jk)
		goto E
	}
	if bc == 4 {
		J = base.F64_ne(br, float64(0))
		goto E
	}
	J = base.B2i32(base.I32_trunc_sat_f64_u(br) != 0)
	goto E
cH:
	fB = float64(0)
	goto cI
cA:
	B = base.F64_convert_i32_u(base.B2i32(2 < uint32(aL&-5)) & base.B2i32(aL&-129 != 67))
	goto p
cC:
	jr = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	t = *(*int64)(unsafe.Add(a, uint32(df+jr)))
	if t == 0 {
		eL = 0
		*(*int64)(unsafe.Add(a, uint32(j)+40)) = eL
		*(*int64)(unsafe.Add(a, uint32(j)+32)) = eL
		goto k
	}
	if !(18444492273895866367 < uint64(t)) {
		*(*int64)(unsafe.Add(a, uint32(j)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(j)+32)) = t
		goto k
	}
	if t&4398046511104 != 0 {
		Fn1982(m, j+32, t)
		a = m.M
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = int64(uint64(t)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(j)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto k
cE:
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(x))) = 4665148671816368128
	goto aA
cD:
	pN = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(j))) = pN
	pO = *(*int64)(unsafe.Add(a, uint32(j)+24))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = pO
	Fn1045(m, j+32, j)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 195
	ti = *(*float64)(unsafe.Add(a, uint32(j)+32))
	*(*float64)(unsafe.Add(a, uint32(x))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(ti))
	goto aA
cF:
	tj = *(*float64)(unsafe.Add(a, uint32(dh)))
	aN = base.I32_trunc_sat_f64_u(tj)
	if di == aN {
		K = 1
		goto l
	}
	js = 0
	aO = *(*int32)(unsafe.Add(a, _consts[40]))
	aP = aO + aN
	jt = *(*int32)(unsafe.Add(a, uint32(aP)))
	if jt != dj {
		goto cJ
	}
	if eN == 195 {
		goto cK
	}
	ju = Fn2091(m, di, aN, dj)
	a = m.M
	K = ju
	goto l
cJ:
	K = js
	goto l
cK:
	jv = *(*int32)(unsafe.Add(a, uint32(aP+4)))
	jw = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[700])))
	jx = *(*int32)(unsafe.Add(a, uint32(aP+6)))
	jy = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[701])))
	K = base.B2i32(jv == jw) & base.B2i32(jx == jy)
	goto l
V:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = d
	pT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = pT
	pU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = pU
	Fn2110(m, b+4176, b+1208, 31320, 1217088)
	a = m.M
	jD = m.ExcPending
	if jD != 0 {
		goto a
	}
	dk = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[170])))
	if dk != 33 {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = d
	pV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = pV
	pW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = pW
	y = b + 3792
	jE = 0
	jF = m.G0
	k = jF - 48
	m.G0 = k
	dl = *(*int32)(unsafe.Add(a, _consts[40]))
	tl = *(*float64)(unsafe.Add(a, uint32(b+1192)))
	aR = dl + base.I32_trunc_sat_f64_u(tl)
	jG = *(*int32)(unsafe.Add(a, uint32(aR)))
	if jG == jE {
		goto cM
	}
	jH = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	if jH != 0 {
		goto cN
	}
cM:
	eP = 0
	*(*int64)(unsafe.Add(a, uint32(k)+40)) = eP
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = eP
m:
	eR = *(*int64)(unsafe.Add(a, uint32(k)+40))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = eR
	pX = *(*int64)(unsafe.Add(a, uint32(k)+32))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = pX
	dm = base.I32_wrap_i64(eR)
	if dm == 33 {
		goto cO
	}
	if dm != 6 {
		goto cP
	}
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(y))) = 4665131079630323712
aB:
	m.G0 = k + 48
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = d
	p0 = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = p0
	p1 = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = p1
	dn = b + 1176
	do = 7648
	dp = 8
	eS = *(*int64)(unsafe.Add(a, uint32(dn)+8))
	if eS&-129 == 67 {
		goto cQ
	}
	L = 0
n:
	bt = base.F64_convert_i32_s(L)
cR:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[478]))) = bt
	if base.F64_eq(bt, float64(0)) != 0 {
		goto cS
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[482]))) = be
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[479]))) = 37
	bu = *(*float64)(unsafe.Add(a, uint32(f)+2328))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2336)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[446]))) = base.I64_extend_i32_u(Y)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[451]))) = bu
	fI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[263])))
	eT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	if eT != 1 {
		goto cT
	}
	fJ = float64(0)
	eU = 7
	if Y != 1 {
		ag = eU
		ak = fJ
		goto F
	}
	if base.F64_eq(fI, bu) != 0 {
		goto G
	}
	ag = eU
	ak = fJ
F:
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = ag
	*(*float64)(unsafe.Add(a, uint32(l5))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = d
	rf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = rf
	rg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = rg
	rh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = rh
	ri = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ri
	rj = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = rj
	rk = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = rk
	Fn55(m, b+4144, l1, b+680, b+664, b+648)
	a = m.M
	ks = m.ExcPending
	if ks != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = d
	rl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[479])))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = rl
	rm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[482])))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = rm
	Fn2110(m, b+3776, b+632, 104936, 1218024)
	a = m.M
	kt = m.ExcPending
	if kt != 0 {
		goto a
	}
	tr = *(*float64)(unsafe.Add(a, uint32(b)+3776))
	rn = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = rn
	*(*float64)(unsafe.Add(a, uint32(l2))) = tr
	ku = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if ku != 32 {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = d
	ro = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ro
	rp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = rp
	Fn2110(m, b+3760, b+504, 77880, 1218096)
	a = m.M
	kv = m.ExcPending
	if kv != 0 {
		goto a
	}
	rq = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[483]))) = rq
	ts = *(*float64)(unsafe.Add(a, uint32(b)+3760))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = ts
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = d
	rr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = rr
	rs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = rs
	Fn2110(m, b+4112, b+488, 104888, 1218168)
	a = m.M
	kw = m.ExcPending
	if kw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = d
	rt = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = rt
	ru = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ru
	rv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = rv
	rw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[483])))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = rw
	rx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = rx
	ry = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ry
	Fn1047(m, b+3744, b+472, b+456, b+440)
	a = m.M
	kx = m.ExcPending
	if kx != 0 {
		goto a
	}
	rz = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[479]))) = rz
	rA = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[482]))) = rA
cV:
	kC = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if kC != 0 {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = d
	Fn2001(m, 42, 72808)
	a = m.M
	kD = m.ExcPending
	if kD != 0 {
		goto a
	}
	goto b
aZ:
	if eO == 0 {
		l = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = d
	pR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = pR
	pS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = pS
	aQ = b + 1224
	bd = *(*int64)(unsafe.Add(a, uint32(aQ)+8))
	if bd != 1 {
		goto cX
	}
	fF = *(*float64)(unsafe.Add(a, uint32(aQ)))
	fG = float64(0)
	X = base.F64_gt(fF, fG) | base.F64_lt(fF, fG)
H:
	if X == 0 {
		l = d
		goto c
	}
	goto V
cX:
	bs = *(*float64)(unsafe.Add(a, uint32(aQ)))
	if bd&-129 == 67 {
		jA = 0
		jB = *(*int32)(unsafe.Add(a, _consts[40]))
		jC = *(*int32)(unsafe.Add(a, uint32(jB+base.I32_trunc_sat_f64_u(bs))))
		X = base.B2i32(jC != jA)
		goto H
	}
	if bd == 4 {
		X = base.F64_ne(bs, float64(0))
		goto H
	}
	X = base.B2i32(base.I32_trunc_sat_f64_u(bs) != 0)
	goto H
cL:
	if dk == 6 {
		goto cY
	}
	fH = float64(0)
cZ:
	bt = fH
	goto cR
cN:
	jI = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	u = *(*int64)(unsafe.Add(a, uint32(dl+jI)))
	if u == 0 {
		eQ = 0
		*(*int64)(unsafe.Add(a, uint32(k)+40)) = eQ
		*(*int64)(unsafe.Add(a, uint32(k)+32)) = eQ
		goto m
	}
	if !(18444492273895866367 < uint64(u)) {
		*(*int64)(unsafe.Add(a, uint32(k)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(k)+32)) = u
		goto m
	}
	if u&4398046511104 != 0 {
		Fn1982(m, k+32, u)
		a = m.M
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(k)+40)) = int64(uint64(u)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(k)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(u))
	goto m
cP:
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(y))) = 4665148671816368128
	goto aB
cO:
	pY = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(k))) = pY
	pZ = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = pZ
	Fn1045(m, k+32, k)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 195
	tm = *(*float64)(unsafe.Add(a, uint32(k)+32))
	*(*float64)(unsafe.Add(a, uint32(y))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(tm))
	goto aB
cQ:
	tn = *(*float64)(unsafe.Add(a, uint32(dn)))
	aS = base.I32_trunc_sat_f64_u(tn)
	if do == aS {
		L = 1
		goto n
	}
	jJ = 0
	aT = *(*int32)(unsafe.Add(a, _consts[40]))
	aU = aT + aS
	jK = *(*int32)(unsafe.Add(a, uint32(aU)))
	if jK != dp {
		goto c0
	}
	if eS == 195 {
		goto c1
	}
	jL = Fn2091(m, do, aS, dp)
	a = m.M
	L = jL
	goto n
c0:
	L = jJ
	goto n
c1:
	p2 = *(*int64)(unsafe.Add(a, uint32(aU+4)))
	p3 = *(*int64)(unsafe.Add(a, uint32(aT)+uint32(_consts[484])))
	p4 = *(*int64)(unsafe.Add(a, uint32(aU+4)))
	p5 = *(*int64)(unsafe.Add(a, uint32(aT)+uint32(_consts[484])))
	L = base.B2i32(p2 == p3) & base.B2i32(p4 == p5)
	goto n
cY:
	fH = float64(1)
	goto cZ
aC:
	fb = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fb
	*(*int64)(unsafe.Add(a, uint32(l0))) = fb
	goto f
I:
	ag = 7
	ak = float64(0)
	goto F
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = d
	qd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = qd
	qe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = qe
	Fn2110(m, b+3584, b+1160, 344, 1218672)
	a = m.M
	jU = m.ExcPending
	if jU != 0 {
		goto a
	}
	eV = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = eW
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = eV
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = eW
	du = b + 1144
	dv = 104736
	dw = 32
	eX = *(*int64)(unsafe.Add(a, uint32(du)+8))
	if eX&-129 == 67 {
		goto c2
	}
	Z = 0
J:
	if Z == 0 {
		l = d
		goto c
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[478]))) = be
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = 37
	bv = *(*float64)(unsafe.Add(a, uint32(f)+2328))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2336)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[306]))) = base.I64_extend_i32_u(aa)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[307]))) = bv
	fK = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[263])))
	eY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	if eY != 1 {
		goto c3
	}
	eZ = 7
	fL = float64(0)
	if aa != 1 {
		A = eZ
		aj = fL
		goto K
	}
	if base.F64_eq(fK, bv) != 0 {
		goto L
	}
	A = eZ
	aj = fL
K:
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[482]))) = aj
	qm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[482])))
	*(*int64)(unsafe.Add(a, uint32(l4))) = qm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[479]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = d
	qn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = qn
	qo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = qo
	qp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	qq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = qq
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = qp
	qr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[482])))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = qr
	Fn55(m, l4, l1, b+1096, b+1080, b+1064)
	a = m.M
	j6 = m.ExcPending
	if j6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = d
	qs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = qs
	qt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = qt
	Fn2110(m, b+4160, b+1048, 87952, 1218744)
	a = m.M
	j7 = m.ExcPending
	if j7 != 0 {
		goto a
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[165])))
	if j8 != 72 {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = d
	dH = int32(*(*uint8)(unsafe.Add(a, _consts[704])))
	dI = 72
	dJ = int32(*(*uint16)(unsafe.Add(a, uint32(dH<<1)+uint32(_consts[120]))))
	a0 = dH * 12
	ab = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[121])))
	j9 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[122])))
	if uint32(j9) <= uint32(ab) {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[121]))) = ab + dJ
	ka = *(*int32)(unsafe.Add(a, _consts[123]))
	*(*uint8)(unsafe.Add(a, uint32(ka+int32(uint32(ab)>>4)))) = uint8(dI)
	N = ab
c6:
	ac = bH + N
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = N + 16
	*(*int32)(unsafe.Add(a, uint32(ac))) = 0
	*(*int64)(unsafe.Add(a, uint32(ac)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = d
	qu = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = qu
	qv = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = qv
	dK = b + 968
	q = *(*float64)(unsafe.Add(a, uint32(dK)))
	e0 = *(*int64)(unsafe.Add(a, uint32(dK)+8))
	e1 = e0 + -1
	if 3 < uint64(e1) {
		goto M
	}
	switch base.I32_wrap_i64(e1) {
	default:
	case 1, 2:
		goto M
	case 3:
		goto c7
	}
	e2 = base.I64_reinterpret_f64(q)
	if 18444492273895866367 < uint64(e2) {
		goto c8
	}
	e3 = e2
c9:
	af = e3
aD:
	ke = 0
	kf = *(*int32)(unsafe.Add(a, _consts[40]))
	dO = kf + N
	*(*int32)(unsafe.Add(a, uint32(dO))) = 1
	if af == 0 {
		goto da
	}
	e5 = af
db:
	*(*int64)(unsafe.Add(a, uint32(dO+ke)+16)) = e5
	*(*int32)(unsafe.Add(a, uint32(ac))) = 1
	e6 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = e6
	*(*float64)(unsafe.Add(a, uint32(b)+3568)) = base.F64_convert_i32_u(N)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = d
	qw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = qw
	qx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[478])))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = qx
	qy = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = qy
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = e6
	Fn669(m, b+4144, b+952, b+936)
	a = m.M
	kg = m.ExcPending
	if kg != 0 {
		goto a
	}
dc:
	kj = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if kj != 0 {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = d
	Fn2001(m, 42, 72808)
	a = m.M
	kk = m.ExcPending
	if kk != 0 {
		goto a
	}
	goto b
G:
	if uint32(C) <= uint32(b+6448) {
		goto aE
	}
	jN = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(jN-(b+6448)) < 131073 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = d
	Fn474(m, b+6448)
	a = m.M
	jO = m.ExcPending
	if jO != 0 {
		goto a
	}
aE:
	qa = int64(*(*uint8)(unsafe.Add(a, uint32(f)+2448)))
	jP = 7
	*(*uint8)(unsafe.Add(a, uint32(f)+2448)) = uint8(jP)
	to = *(*float64)(unsafe.Add(a, uint32(f)+2440))
	*(*int64)(unsafe.Add(a, uint32(f)+2440)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = d
	jQ = 0
	dr = *(*int32)(unsafe.Add(a, _consts[706]))
	if dr == jQ {
		goto aF
	}
	if uint32(l1) < uint32(dr) {
		goto de
	}
	jR = *(*int32)(unsafe.Add(a, _consts[707]))
	ds = int32(uint32(l1) >> 5)
	dt = jR + ds&134217472 + ds&224
	qb = *(*int64)(unsafe.Add(a, uint32(dt)))
	qc = *(*int64)(unsafe.Add(a, uint32(dt)+16))
	if qb&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(qc^-1) == 0 {
		goto aF
	}
de:
	jS = *(*int32)(unsafe.Add(a, _consts[708]))
	jT = 1
	*(*uint8)(unsafe.Add(a, uint32(jS+int32(uint32(l1)>>9)))) = uint8(jT)
aF:
	ag = qa
	ak = to
	goto F
cT:
	dq = base.I32_wrap_i64(eT)
	if dq&-129 != 67 {
		goto df
	}
	if Y&127 == 67 {
		goto dg
	}
df:
	if dq != Y {
		goto I
	}
	if base.I32_trunc_sat_f64_u(fI) != base.I32_trunc_sat_f64_u(bu) {
		goto I
	}
	goto G
dg:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = d
	p6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = p6
	p7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[263])))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = p7
	p8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[451])))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = p8
	p9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[446])))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = p9
	jM = Fn2093(m, b+712, b+696)
	a = m.M
	if jM == 0 {
		goto I
	}
	goto G
c2:
	tp = *(*float64)(unsafe.Add(a, uint32(du)))
	aV = base.I32_trunc_sat_f64_u(tp)
	if dv == aV {
		Z = 1
		goto J
	}
	jV = 0
	dx = *(*int32)(unsafe.Add(a, _consts[40]))
	dy = dx + aV
	jW = *(*int32)(unsafe.Add(a, uint32(dy)))
	if jW != dw {
		aZ = jV
		goto N
	}
	if eX == 195 {
		goto dh
	}
	jX = Fn2091(m, dv, aV, dw)
	a = m.M
	Z = jX
	goto J
N:
	Z = aZ
	goto J
dh:
	aW = dy + 4
	aX = dx + 104740
	aY = 31
di:
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	dB = base.B2i32(dz == dA)
	if dz != dA {
		aZ = dB
		goto N
	}
	dC = 1
	if aY != 0 {
		aW = aW + dC
		aX = aX + dC
		aY = aY + -1
		goto di
	}
	aZ = dB
	goto N
O:
	A = 7
	aj = float64(0)
	goto K
L:
	if uint32(C) <= uint32(b+8512) {
		goto aG
	}
	jZ = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(jZ-(b+8512)) < 131073 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = d
	Fn474(m, b+8512)
	a = m.M
	j0 = m.ExcPending
	if j0 != 0 {
		goto a
	}
aG:
	qj = int64(*(*uint8)(unsafe.Add(a, uint32(f)+2448)))
	j1 = 7
	*(*uint8)(unsafe.Add(a, uint32(f)+2448)) = uint8(j1)
	tq = *(*float64)(unsafe.Add(a, uint32(f)+2440))
	*(*int64)(unsafe.Add(a, uint32(f)+2440)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = d
	j2 = 0
	dE = *(*int32)(unsafe.Add(a, _consts[706]))
	if dE == j2 {
		goto aH
	}
	if uint32(l1) < uint32(dE) {
		goto dj
	}
	j3 = *(*int32)(unsafe.Add(a, _consts[707]))
	dF = int32(uint32(l1) >> 5)
	dG = j3 + dF&134217472 + dF&224
	qk = *(*int64)(unsafe.Add(a, uint32(dG)))
	ql = *(*int64)(unsafe.Add(a, uint32(dG)+16))
	if qk&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(ql^-1) == 0 {
		goto aH
	}
dj:
	j4 = *(*int32)(unsafe.Add(a, _consts[708]))
	j5 = 1
	*(*uint8)(unsafe.Add(a, uint32(j4+int32(uint32(l1)>>9)))) = uint8(j5)
aH:
	A = qj
	aj = tq
	goto K
c3:
	dD = base.I32_wrap_i64(eY)
	if dD&-129 != 67 {
		goto dk
	}
	if aa&127 == 67 {
		goto dl
	}
dk:
	if dD != aa {
		goto O
	}
	if base.I32_trunc_sat_f64_u(fK) != base.I32_trunc_sat_f64_u(bv) {
		goto O
	}
	goto L
dl:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = d
	qf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = qf
	qg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[263])))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = qg
	qh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[307])))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = qh
	qi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[306])))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = qi
	jY = Fn2093(m, b+1128, b+1112)
	a = m.M
	if jY == 0 {
		goto O
	}
	goto L
c4:
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[478])))
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = e8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = e7
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = e8
	Fn2110(m, b+4032, b+1032, 108584, 1267848)
	a = m.M
	kh = m.ExcPending
	if kh != 0 {
		goto a
	}
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = fa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = d
	qz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[478])))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = qz
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = e9
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = fa
	qA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = qA
	qB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = qB
	qC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = qC
	Fn1300(m, b+4144, b+1016, b+1000, b+984)
	a = m.M
	ki = m.ExcPending
	if ki != 0 {
		goto a
	}
	goto dc
c5:
	kb = Fn2003(m, dJ, dI)
	a = m.M
	N = kb
	goto c6
M:
	af = e0<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(q)) | -2251799813685248
	goto aD
c7:
	if base.F64_ge(q, float64(0)) == 0 {
		goto dm
	}
	if base.F64_lt(q, float64(4.294967296e+09)) != 0 {
		goto M
	}
dm:
	if base.F64_ge(q, float64(2.251799813685248e+15)) == 0 {
		goto aI
	}
	if base.F64_lt(q, float64(2.251804108652544e+15)) == 0 {
		goto aI
	}
	dN = base.I32_trunc_sat_f64_u(base.F64_add(q, float64(-2.251799813685248e+15)))
dn:
	af = base.I64_extend_i32_u(dN) | -2212217395085312
	goto aD
c8:
	e3 = 9221120237041090560
	goto c9
aI:
	kc = 0
	dL = Fn1981(m, kc, 4)
	a = m.M
	kd = *(*int32)(unsafe.Add(a, _consts[40]))
	a1 = dL + kd
	e4 = base.I64_trunc_sat_f64_u(base.F64_abs(q))
	*(*int64)(unsafe.Add(a, uint32(a1)+8)) = e4
	*(*int32)(unsafe.Add(a, uint32(a1))) = base.F64_lt(q, float64(0))
	if uint64(e4) < 4294967296 {
		goto do
	}
	dM = 2
dp:
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = dM
	dN = dL
	goto dn
do:
	dM = 1
	goto dp
da:
	e5 = -2243003720663040
	goto db
dd:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = d
	qD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = qD
	qE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = qE
	qF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[553])))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = qF
	qG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[552])))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = qG
	Fn727(m, b+3552, b+920, 101272, b+904, 1218816, 1)
	a = m.M
	kl = m.ExcPending
	if kl != 0 {
		goto a
	}
	qH = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = qH
	qI = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[478]))) = qI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = d
	qJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = qJ
	qK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = qK
	qL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[557])))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = qL
	qM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[556])))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = qM
	Fn727(m, b+3536, b+888, 72848, b+872, 1218888, 1)
	a = m.M
	km = m.ExcPending
	if km != 0 {
		goto a
	}
	qN = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = qN
	qO = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[478]))) = qO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = d
	qP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = qP
	qQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = qQ
	qR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[559])))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = qR
	qS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[558])))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = qS
	Fn727(m, b+3520, b+856, 101296, b+840, 1218960, 1)
	a = m.M
	kn = m.ExcPending
	if kn != 0 {
		goto a
	}
	qT = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = qT
	qU = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[478]))) = qU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = d
	qV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = qV
	qW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = qW
	qX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[566])))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = qX
	qY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[560])))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = qY
	Fn727(m, b+3504, b+824, 99960, b+808, 1219032, 1)
	a = m.M
	ko = m.ExcPending
	if ko != 0 {
		goto a
	}
	qZ = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = qZ
	q0 = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[478]))) = q0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = d
	q1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = q1
	q2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = q2
	q3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[564])))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = q3
	q4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[565])))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = q4
	Fn727(m, b+3488, b+792, 101312, b+776, 1219104, 1)
	a = m.M
	kp = m.ExcPending
	if kp != 0 {
		goto a
	}
	q5 = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = q5
	q6 = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[478]))) = q6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = d
	q7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = q7
	q8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = q8
	q9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = q9
	ra = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[563])))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ra
	Fn727(m, b+3472, b+760, 101184, b+744, 1219176, 1)
	a = m.M
	kq = m.ExcPending
	if kq != 0 {
		goto a
	}
	rb = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = rb
	rc = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[478]))) = rc
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = d
	rd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[556])))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = rd
	re = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[557])))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = re
	Fn253(m, b+3456, l1, b+728)
	a = m.M
	kr = m.ExcPending
	if kr != 0 {
		goto a
	}
	goto aC
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = d
	rB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = rB
	rC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = rC
	rD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = rD
	rE = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = rE
	Fn2110(m, b+4032, b+616, 31320, 1267632)
	a = m.M
	ky = m.ExcPending
	if ky != 0 {
		goto a
	}
	rF = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = rF
	rG = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = rG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = d
	rH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = rH
	rI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = rI
	Fn2110(m, b+3728, b+600, 77880, 1267704)
	a = m.M
	kz = m.ExcPending
	if kz != 0 {
		goto a
	}
	rJ = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = rJ
	tt = *(*float64)(unsafe.Add(a, uint32(b)+3728))
	*(*float64)(unsafe.Add(a, uint32(b)+4000)) = tt
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = d
	rK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = rK
	rL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = rL
	Fn2110(m, b+3984, b+584, 104888, 1267776)
	a = m.M
	kA = m.ExcPending
	if kA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = d
	rM = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = rM
	rN = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = rN
	rO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	rP = *(*int64)(unsafe.Add(a, uint32(l4)))
	rQ = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = rQ
	rR = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = rR
	rS = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = rS
	rT = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = rT
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = rP
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = rO
	Fn1307(m, b+3712, b+568, b+552, b+536, b+520)
	a = m.M
	kB = m.ExcPending
	if kB != 0 {
		goto a
	}
	rU = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[479]))) = rU
	rV = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[482]))) = rV
	goto cV
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = d
	rW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = rW
	rX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = rX
	rY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[553])))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = rY
	rZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[552])))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = rZ
	Fn727(m, b+3696, b+424, 101272, b+408, 1218240, 1)
	a = m.M
	kE = m.ExcPending
	if kE != 0 {
		goto a
	}
	r0 = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[479]))) = r0
	r1 = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[482]))) = r1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = d
	r2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = r2
	r3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = r3
	r4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[557])))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = r4
	r5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[556])))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = r5
	Fn727(m, b+3680, b+392, 72848, b+376, 1218312, 1)
	a = m.M
	kF = m.ExcPending
	if kF != 0 {
		goto a
	}
	r6 = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[479]))) = r6
	r7 = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[482]))) = r7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = d
	r8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = r8
	r9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = r9
	sa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[559])))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = sa
	sb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[558])))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = sb
	Fn727(m, b+3664, b+360, 101296, b+344, 1218384, 1)
	a = m.M
	kG = m.ExcPending
	if kG != 0 {
		goto a
	}
	sc = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[479]))) = sc
	sd = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[482]))) = sd
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = d
	se = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = se
	sf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = sf
	sg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[566])))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = sg
	sh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[560])))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = sh
	Fn727(m, b+3648, b+328, 99960, b+312, 1218456, 1)
	a = m.M
	kH = m.ExcPending
	if kH != 0 {
		goto a
	}
	si = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[479]))) = si
	sj = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[482]))) = sj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = d
	sk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = sk
	sl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = sl
	sm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[564])))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = sm
	sn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[565])))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = sn
	Fn727(m, b+3632, b+296, 101312, b+280, 1218528, 1)
	a = m.M
	kI = m.ExcPending
	if kI != 0 {
		goto a
	}
	so = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[479]))) = so
	sp = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[482]))) = sp
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = d
	sq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = sq
	sr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = sr
	ss = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ss
	st = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[563])))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = st
	Fn727(m, b+3616, b+264, 101184, b+248, 1218600, 1)
	a = m.M
	kJ = m.ExcPending
	if kJ != 0 {
		goto a
	}
	su = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[479]))) = su
	sv = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[482]))) = sv
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = d
	sw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[556])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = sw
	sx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[557])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = sx
	Fn253(m, b+3600, l1, b+232)
	a = m.M
	kK = m.ExcPending
	if kK != 0 {
		goto a
	}
	goto aC
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = l
	sy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = sy
	sz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = sz
	sA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[553])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = sA
	sB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[552])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = sB
	Fn727(m, b+2896, b+216, 101272, b+200, 1222200, 1)
	a = m.M
	kN = m.ExcPending
	if kN != 0 {
		goto a
	}
	sC = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[554]))) = sC
	sD = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[555]))) = sD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = l
	sE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = sE
	sF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = sF
	sG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[557])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = sG
	sH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[556])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = sH
	Fn727(m, b+2880, b+184, 72848, b+168, 1222272, 1)
	a = m.M
	kO = m.ExcPending
	if kO != 0 {
		goto a
	}
	sI = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[554]))) = sI
	sJ = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[555]))) = sJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = l
	sK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = sK
	sL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = sL
	sM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[559])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = sM
	sN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[558])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = sN
	Fn727(m, b+2864, b+152, 101296, b+136, 1222344, 1)
	a = m.M
	kP = m.ExcPending
	if kP != 0 {
		goto a
	}
	sO = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[554]))) = sO
	sP = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[555]))) = sP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = l
	sQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = sQ
	sR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = sR
	sS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[566])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = sS
	sT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[560])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = sT
	Fn727(m, b+2848, b+120, 99960, b+104, 1222416, 1)
	a = m.M
	kQ = m.ExcPending
	if kQ != 0 {
		goto a
	}
	sU = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[554]))) = sU
	sV = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[555]))) = sV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = l
	sW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[556])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = sW
	sX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[557])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = sX
	Fn253(m, b+2832, l1, b+88)
	a = m.M
	kR = m.ExcPending
	if kR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = l
	sY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = sY
	sZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = sZ
	Fn1999(m, b+72)
	a = m.M
	kS = m.ExcPending
	if kS != 0 {
		goto a
	}
	goto b
aS:
	dP = int32(s0)
	m.G0 = b
	dQ = *(*int32)(unsafe.Add(a, uint32(dP+4)))
	a2 = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = b + 2828
	dS = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	if dS == 0 {
		goto aJ
	}
	if dR == 0 {
		goto aJ
	}
	kU = *(*int32)(unsafe.Add(a, uint32(a2)))
	if kU == dR {
		goto dq
	}
	a3 = 0
dr:
	if a3 != 0 {
		kV = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[705])))
		bx = a3
		n = kV
		al = dQ
		goto aK
	}
	Fn23(m, a2, dQ)
	a = m.M
	kW = m.ExcPending
	if kW != 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	base.Wasm_trap_unreachable()
	for {
	}
dq:
	a3 = dS
	goto dr
}
