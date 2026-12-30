package p9

import (
	base "github.com/rin2yh/go-react-wasm2go/internal/enginedev/base"
	_ "github.com/rin2yh/go-react-wasm2go/internal/enginedev/p8"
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
	e = Fn1638(m, c, b+8)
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
	Fn2413(m, 70)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn2413(m, 71)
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
	d = Fn1420(m, f+1)
	a = m.M
	if d == 0 {
		goto c
	}
	l = Fn1639(m, c, d, f)
	a = m.M
	if l != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(d+n))) = uint8(o)
	p = Fn2415(m, c, d)
	a = m.M
	if p != 0 {
		goto c
	}
	Fn1422(m, d)
	a = m.M
f:
	c = c + 1
	goto d
}
func Fn758(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var qL, b, qM, qN, qO, qP, qQ, qR, aq, d3, qS, qT, qU, qV, qW, qX int32
	var qY, qZ, q0, q1, q2, q3, q4, q5, q6, q7, q8, q9, ra, rb, rc, rd int32
	var re, rf, rg, rh, ri, rj, rk, rl, rm, rn, ro, rp, rq, rr, rs, d4 int32
	var d5, rt, ru, rv, rw, rx, ry, rz, rA, rB, rC, rD, rE, rF, rG, rH int32
	var rI, rJ, rK, rL, d6, d7, rM, rN, rO, rP, rQ, rR, rS, d8, d9, ea int32
	var ba, ar, rT, rU, rV, rW, G, rX, eb, as, ec, ed, rY, rZ, r0, r1 int32
	var r2, ee, ef, eg, r3, r4, r5, r6, eh, ei, ej, bb, at, r7, r8, r9 int32
	var ai, au, ek, sa, sb, sc, av, sd, se, sf, el, em, en, sg, sh, bc int32
	var bd, si, sj, sk, sl, sm, sn, eo, ep, so, sp, sq, eq, er, sr, be int32
	var ss, aj, q, st, bf, su, bg, sv, sw, sx, sy, sz, sA, sB, sC, es int32
	var et, eu, sD, sE, bh, sF, sG, sH, sI, sJ, sK, sL, sM, sN, sO, sP int32
	var ev, ew, ex, ey, sQ, sR, sS, bi, bj, sT, sU, sV, sW, ez, eA, eB int32
	var bk, sX, d, sY, sZ, s0, aw, ak, s1, s2, s3, s4, s5, s6, s7, s8 int32
	var s9, ta, tb, tc, td, te, tf, tg, th, ti, tj, tk, tl, tm, tn, to int32
	var tp, tq, r, tr, ts, tt, tu, tv, eC, tw, tx, ty, tz, tA, tB, tC int32
	var tD, tE, tF, tG, tH, bl, bm, bn, tI, tJ, tK, tL, tM, bo, bp, bq int32
	var tN, tO, tP, tQ, tR, tS, tT, tU, tV, tW, tX, tY, tZ, t0, t1, t2 int32
	var eD, eE, t3, f, t4, t5, t6, t7, t8, t9, ua, ub, br, uc, ud, ue int32
	var uf, eF, ug, uh, eG, ui, eH, uj, uk, ul, um, un, al, uo, up, uq int32
	var ur, us, eI, eJ, eK, ut, uu, uv, uw, ux, h, bs, eL, uy, bt, uz int32
	var uA, uB, uC, uD, uE, bu, uF, uG, uH, uI, eM, uJ, uK, eN, uL, eO int32
	var uM, uN, uO, uP, uQ, uR, uS, uT, uU, uV, eP, eQ, eR, bv, ax, uW int32
	var uX, uY, am, ay, eS, uZ, u0, u1, u2, u3, u4, u5, u6, u7, eT, eU int32
	var u8, u9, va, vb, vc, vd, ve, vf, vg, v, bw, eV, vh, bx, vi, vj int32
	var vk, vl, vm, vn, vo, vp, vq, vr, eW, eX, eY, by, az, vs, vt, vu int32
	var an, aA, eZ, vv, vw, bz, bA, vx, vy, bB, bC, vz, vA, vB, vC, vD int32
	var e0, vE, vF, vG, vH, vI, vJ, bD, bE, vK, vL, vM, vN, bF, bG, vO int32
	var vP, vQ, vR, vS, bH, bI, vT, vU, vV, vW, vX, bJ, bK, vY, vZ, v0 int32
	var e1, e2, e3, v1, v2, v3, v4, e4, e5, e6, v5, v6, v7, v8, v9, wa int32
	var wb, wc, wd, bL, bM, we, wf, bN, bO, wg, wh, wi, wj, e7, wk, e8 int32
	var wl, wm, wn, wo, aB, wp, wq, wr, ws, wt, e9, fa, fb, fc, wu, wv int32
	var ww, wx, bP, bQ, wy, wz, wA, wB, bR, bS, wC, wD, wE, wF, bT, bU int32
	var wG, wH, bV, bW, wI, wJ, bX, bY, wK, wL, wM, bZ, b0, wN, g, wO int32
	var wP, wQ, fd, wR, wS, wT, fe, wU, wV, ff, fg, fh, wW, fi, fj, fk int32
	var wX, fl, H, fm, wY, wZ, w0, w1, w2, w3, w4, w5, fn, fo, fp, w6 int32
	var fq, fr, fs, ft, w7, w8, w9, xa, xb, xc, xd, fu, I, fv, xe, xf int32
	var xg, xh, xi, fw, xj, xk, xl, xm, xn, xo, xp, xq, fx, fy, fz, b1 int32
	var aC, xr, xs, xt, xu, J, xv, fA, aD, fB, xw, xx, xy, xz, xA, xB int32
	var b2, b3, xC, fC, fD, D, fE, xD, xE, xF, xG, xH, xI, xJ, xK, xL int32
	var xM, xN, xO, fF, fG, fH, fI, xP, fJ, b4, fK, xQ, xR, K, xS, fL int32
	var xT, xU, xV, aE, xW, xX, xY, xZ, x0, x1, x2, x3, x4, x5, x6, x7 int32
	var x8, x9, fM, fN, fO, ya, yb, yc, yd, ye, yf, b5, b6, b7, yg, b8 int32
	var yh, yi, b9, yj, yk, yl, ym, yn, yo, yp, yq, yr, ys, yt, yu, yv int32
	var yw, yx, yy, yz, yA, yB, yC, yD, yE, yF, yG, yH, yI, yJ, yK, fP int32
	var yL, fQ, yM, yN, yO, yP, fR, fS, fT, yQ, L, yR, fU, aF, yS, yT int32
	var yU, yV, yW, yX, ca, cb, yY, yZ, fV, fW, aG, y0, y1, y2, y3, fX int32
	var y4, y5, y6, fY, fZ, f0, y7, y8, y9, cc, cd, za, aH, ce, zb, zc int32
	var zd, ze, zf, zg, zh, zi, ao, cf, zj, cg, ch, zk, zl, aI, f1, zm int32
	var zn, zo, zp, zq, aJ, f2, zr, zs, zt, zu, zv, aK, f3, zw, zx, zy int32
	var zz, zA, zB, f4, ci, zC, zD, zE, zF, zG, zH, zI, f5, zJ, f6, zK int32
	var zL, cj, zM, zN, ck, zO, zP, zQ, zR, zS, zT, zU, zV, zW, zX, zY int32
	var zZ, cl, cm, cn, z0, z1, z2, z3, z4, z5, z6, z7, z8, z9, Aa, Ab int32
	var Ac, Ad, e, Ae, Af, f7, f8, f9, Ag, ga, gb, gc, co, aL, Ah, Ai int32
	var Aj, Ak, N, Al, gd, aM, ge, Am, cp, An, Ao, Ap, Aq, Ar, gf, w int32
	var As, gg, At, Au, Av, Aw, Ax, Ay, Az, AA, AB, AC, gh, gi, gj, AD int32
	var AE, AF, AG, AH, AI, AJ, AK, AL, AM, AN, AO, AP, AQ, AR, cq, cr int32
	var AS, AT, AU, cs, gk, AV, AW, AX, AY, AZ, A0, A1, A2, gl, gm, gn int32
	var A3, A4, A5, A6, A7, A8, A9, Ba, Bb, Bc, Bd, Be, Bf, Bg, ct, cu int32
	var cv int32
	var c, Bh, Bi, gp, Bj, Bk, Bl, Bm, cw, Bn, gq, cx, aN, Bo, Bp, Bq int64
	var Br, Bs, Bt, cy, Bu, Bv, gr, gs, Bw, Bx, By, Bz, BA, BB, cz, BC int64
	var BD, BE, BF, BG, BH, BI, BJ, BK, BL, BM, BN, BO, BP, BQ, BR, BS int64
	var BT, BU, BV, BW, BX, BY, BZ, B0, B1, B2, B3, B4, B5, B6, B7, B8 int64
	var B9, Ca, Cb, Cc, Cd, Ce, Cf, Cg, Ch, Ci, Cj, Ck, Cl, Cm, Cn, Co int64
	var cA, gt, gu, gv, Cp, Cq, Cr, Cs, gw, gx, Ct, Cu, Cv, Cw, Cx, Cy int64
	var Cz, CA, CB, CC, CD, CE, CF, CG, CH, CI, CJ, CK, CL, CM, CN, CO int64
	var CP, CQ, CR, CS, CT, CU, CV, CW, CX, CY, CZ, C0, C1, C2, C3, C4 int64
	var C5, C6, C7, C8, C9, Da, Db, Dc, Dd, De, Df, Dg, Dh, Di, Dj, Dk int64
	var Dl, Dm, Dn, Do, Dp, Dq, Dr, Ds, Dt, Du, Dv, Dw, cB, Dx, gy, Dy int64
	var Dz, DA, DB, DC, DD, DE, DF, DG, DH, i, gz, gA, DI, DJ, DK, DL int64
	var cC, gB, gC, j, gD, gE, DM, DN, cD, DO, DP, cE, DQ, gF, DR, DS int64
	var DT, DU, DV, DW, DX, gG, cF, k, gH, gI, DY, DZ, D0, D1, D2, D3 int64
	var D4, D5, D6, D7, cG, gJ, D8, D9, Ea, Eb, Ec, Ed, Ee, Ef, Eg, Eh int64
	var gK, Ei, Ej, gL, Ek, El, Em, gM, En, Eo, Ep, Eq, Er, gN, gO, cH int64
	var cI, Es, Et, Eu, Ev, Ew, Ex, Ey, Ez, gP, EA, EB, EC, ED, EE, EF int64
	var EG, gQ, gR, gS, gT, EH, EI, EJ, EK, EL, EM, EN, EO, gU, gV, EP int64
	var EQ, gW, ER, ES, ET, gX, EU, EV, EW, EX, EY, EZ, E0, E1, E2, E3 int64
	var E4, E5, E6, E7, E8, gY, gZ, E9, Fa, cJ, Fb, g0, Fc, Fd, Fe, Ff int64
	var Fg, Fh, g1, g2, Fi, Fj, cK, Fk, g3, Fl, Fm, Fn, Fo, Fp, Fq, aO int64
	var Fr, Fs, Ft, Fu, Fv, Fw, g4, g5, Fx, Fy, Fz, FA, FB, FC, FD, FE int64
	var FF, FG, FH, FI, FJ, FK, FL, cL, FM, FN, FO, FP, FQ, g6, g7, aP int64
	var FR, FS, FT, FU, FV, FW, g8, g9, FX, FY, FZ, F0, ha, F1, F2, F3 int64
	var F4, F5, F6, F7, F8, F9, hb, Ga, Gb, Gc, Gd, Ge, Gf, Gg, Gh, Gi int64
	var Gj, Gk, Gl, Gm, Gn, Go, Gp, Gq, Gr, Gs, Gt, Gu, Gv, Gw, Gx, Gy int64
	var Gz, GA, GB, GC, GD, GE, GF, GG, GH, GI, GJ, GK, GL, GM, GN, hc int64
	var hd, GO, GP, GQ, GR, GS, GT, cM, GU, he, GV, GW, hf, hg, GX, GY int64
	var hh, hi, GZ, G1, hj, hk, G2, G3, hl, hm, G4, G5, hn, ho, G6, G7 int64
	var hp, hq, G8, G9, hr, hs, Ha, Hb, ht, hu, Hc, Hd, hv, hw, He, Hf int64
	var hx, hy, Hg, Hh, hz, hA, Hi, Hj, hB, hC, Hk, Hl, hD, hE, Hm, Hn int64
	var hF, hG, Ho, Hp, hH, hI, Hq, Hr, hJ, hK, Hs, Ht, hL, hM, Hu, Hv int64
	var hN, hO, Hw, Hx, hP, hQ, Hy, Hz, hR, HA, HB, hS, hT, HC, HD, hU int64
	var hV, HE, HF, hW, hX, cN, HG, hY, cO, aQ, HH, HI, HJ, HK, HL, HM int64
	var cP, HN, HO, HP, HQ, HR, HS, HT, HU, HV, HW, HX, HY, hZ, HZ, H0 int64
	var H1, H2, H3, H4, H5, H6, h0, h1, H7, H8, H9, Ia, h2, h3, Ib, Ic int64
	var Id, Ie, If, Ig, Ih, Ii, Ij, h4, Ik, Il, Im, In, Io, Ip, Iq, h5 int64
	var h6, Ir, Is, h7, h8, It, Iu, Iv, Iw, Ix, Iy, Iz, IA, IB, IC, ID int64
	var IE, IF, IG, IH, II, IJ, IK, IL, IM, h9, ia, IN, IO, ib, ic, IP int64
	var IQ, IR, IS, IT, IU, IV, IW, IX, IY, IZ, I0, I1, I2, I3, I4, I5 int64
	var I6, I7, I8, I9, Ja, Jb, Jc, Jd, Je, id, ie, Jf, Jg, Jh, Ji, ig int64
	var ih, Jj, Jk, ii, ij, aR, aS, Jl, Jm, cQ, Jn, Jo, Jp, Jq, Jr, Js int64
	var Jt, Ju, Jv, Jw, Jx, Jy, Jz, ik, il, JA, JB, im, in, JC, JD, io int64
	var ip, JE, JF, iq, ir, JG, JH, JI, JJ, JK, JL, JM, JN, JO, JP, JQ int64
	var JR, JS, JT, JU, JV, is, it, JW, JX, JY, cR, JZ, J0, J1, iu, J2 int64
	var iv, iw, J3, J4, J5, J6, J7, J8, ix, iy, J9, Ka, iz, iA, iB, iC int64
	var Kb, Kc, Kd, Ke, Kf, Kg, Kh, Ki, Kj, Kk, Kl, Km, iD, iE, Kn, Ko int64
	var Kp, Kq, Kr, Ks, Kt, Ku, Kv, Kw, Kx, Ky, Kz, KA, KB, KC, iF, iG int64
	var iH, iI, s, iJ, iK, KD, KE, KF, KG, KH, KI, KJ, KK, KL, KM, KN int64
	var KO, iL, KP, KQ, KR, KS, iM, KT, KU, KV, KW, KX, KY, iN, iO, iP int64
	var KZ, K0, K1, cS, K2, K3, K4, K5, K6, iQ, iR, K7, K8, iS, iT, K9 int64
	var La, Lb, Lc, Ld, Le, iU, Lf, Lg, Lh, iV, iW, Li, Lj, iX, iY, iZ int64
	var Lk, Ll, Lm, Ln, Lo, i0, i1, Lp, Lq, Lr, Ls, Lt, Lu, Lv, Lw, Lx int64
	var Ly, Lz, LA, LB, LC, LD, LE, LF, LG, LH, LI, LJ, LK, LL, LM, i2 int64
	var i3, i4, i5, t, i6, i7, LN, LO, LP, LQ, LR, LS, LT, LU, LV, LW int64
	var LX, LY, LZ, L0, i8, i9, ja, aT, L2, L3, cT, L5, L6, Ma, cU, Mb int64
	var Mc, Md, Me, Mf, Mg, Mh, Mi, Mj, Mk, Ml, x, jb, Mm, Mn, Mo, Mp int64
	var Mq, Mr, Ms, Mt, Mu, Mv, Mw, jc, jd, Mx, My, je, jf, jg, jh, Mz int64
	var MA, MB, MC, ji, jj, MD, ME, MF, MG, jk, jl, MH, MI, MJ, MK, jm int64
	var ML, MM, jn, jo, MN, MO, MP, cV, MQ, MR, MS, MT, MU, jp, jq, MV int64
	var jr, MW, js, jt, aU, ju, MX, MY, MZ, M0, jv, jw, M1, M2, jx, jy int64
	var jz, jA, M3, M4, M5, M6, M7, M8, M9, Na, Nb, Nc, jB, Nd, Ne, Nf int64
	var Ng, Nh, jC, jD, jE, Ni, Nj, Nk, jF, jG, jH, jI, Nl, Nm, Nn, No int64
	var Np, Nq, Nr, Ns, cW, Nt, cX, Nu, Nv, Nw, cY, Nx, Ny, Nz, NA, NB int64
	var NC, ND, NE, NF, NG, NH, y, jJ, NI, NJ, NK, NL, NM, NN, NO, jK int64
	var jL, NP, NQ, NR, NS, NT, NU, NV, NW, NX, NY, NZ, N0, N1, N2, N3 int64
	var N4, N5, N6, N7, N8, N9, Oa, Ob, Oc, jM, jN, jO, jP, Od, Oe, Of int64
	var Og, jQ, jR, jS, jT, Oh, Oi, Oj, Ok, jU, O, jV, Ol, Om, On, Oo int64
	var Op, Oq, Or, Os, Ot, Ou, Ov, Ow, Ox, jW, jX, Oy, Oz, OA, OB, OC int64
	var OD, OE, OF, OG, OH, OI, OJ, OK, OL, OM, ON, OO, OP, OQ, OR, OS int64
	var OT, OU, OV, OW, OX, OY, OZ, jY, jZ, O0, O1, j0, j1, O2, O3, O4 int64
	var O5, O6, O7, O8, O9, Pa, Pb, Pc, Pd, Pe, Pf, Pg, Ph, Pi, Pj, Pk int64
	var Pl, j2, j3, Pm, Pn, Po, Pp, Pq, Pr, Ps, Pt, Pu, Pv, Pw, Px, Py int64
	var Pz, PA, PB, PC, PD, PE, PF, PG, PH, PI, PJ, PK, PL, PM, PN, PO int64
	var PP, j4, j5, j6, j7, PQ, PR, PS, PT, PU, PV, PW, PX, PY, PZ, P0 int64
	var P1, P2, P3, P4, P5, P6, P7, j8, j9, P8, P9, Qa, Qb, Qc, ka, Qd int64
	var Qe, Qf, Qg, Qh, kb, kc, Qi, Qj, kd, Qk, Ql, Qm, ke, Qn, Qo, Qp int64
	var Qq, Qr, Qs, Qt, aV, cZ, kf, kg, Qu, Qv, Qw, Qx, kh, Qy, ki, kj int64
	var Qz, QA, QB, QC, QD, QE, QF, QG, QH, QI, kk, kl, km, kn, QJ, QK int64
	var QL, QM, QN, QO, QP, QQ, QR, QS, QT, QU, QV, QW, QX, QY, QZ, Q0 int64
	var Q1, Q2, Q3, Q4, Q5, Q6, Q7, Q8, Q9, Ra, Rb, Rc, Rd, Re, Rf, Rg int64
	var Rh, Ri, ko, kp, kq, kr, Rj, Rk, ks, kt, c0, ku, Rl, Rm, Rn, Ro int64
	var Rp, kv, Rq, Rr, c1, c2, c3, c4, kw, kx, Rs, Rt, Ru, Rv, Rw, Rx int64
	var ky, aW, Ry, Rz, RA, kz, kA, kB, z, RB, RC, RD, RE, RF, kC, kD int64
	var RG, RH, RI, RJ, RK, kE, RL, RM, RN, RO, RP, RQ, RR, RS, RT, RU int64
	var RV, RW, RX, RY, RZ, R0, R1, R2, R3, R4, R5, R6, R7, R8, R9, Sa int64
	var Sb, Sc, Sd, kF, kG, Se, Sf, kH, kI, Sg, Sh, Si, Sj, Sk, Sl, Sm int64
	var Sn, So, Sp, Sq, Sr, Ss, St, Su, Sv, Sw, Sx, Sy, Sz, SA, SB, SC int64
	var SD, kJ, kK, SE, SF, kL, kM, SG, SH, SI, SJ, SK, SL, SM, SN, SO int64
	var SP, SQ, SR, SS, ST, SU, SV, SW, SX, SY, SZ, S0, S1, S2, S3, S4 int64
	var S5, S6, S7, S8, S9, Ta, Tb, Tc, Td, Te, Tf, Tg, Th, Ti, Tj, Tk int64
	var Tl, Tm, Tn, To, Tp, Tq, Tr, Ts, Tt, Tu, Tv, Tw, Tx, Ty, Tz, TA int64
	var TB, kN, kO, TC, TD, TE, TF, TG, TH, TI, TJ, TK, TL, TM, TN, TO int64
	var TP, TQ, TR, TS, TT, kP, kQ, kR, aX, TU, TV, TW, TX, kS, kT, TY int64
	var TZ, kU, kV, T0, T1, kW, T2, T3, T4, T5, T6, T7, T8, T9, kX, kY int64
	var Ua, Ub, kZ, Uc, Ud, k0, Ue, Uf, Ug, Uh, Ui, Uj, k1, Uk, Ul, Um int64
	var Un, Uo, k2, k3, Up, Uq, Ur, Us, Ut, Uu, Uv, Uw, Ux, Uy, k4, Uz int64
	var UA, UB, UC, UD, UE, UF, UG, UH, k5, UI, UJ, UK, UL, UM, UN, UO int64
	var UP, UQ, k6, UR, US, UT, UU, UV, UW, UX, UY, UZ, U0, aY, aZ, U1 int64
	var U2, U3, U4, U5, U6, U7, U8, k7, k8, U9, Va, k9, la, Vb, Vc, lb int64
	var lc, Vd, Ve, ld, le, Vf, Vg, Vh, Vi, lf, Vj, Vk, Vl, Vm, Vn, Vo int64
	var Vp, Vq, Vr, Vs, Vt, lg, lh, li, lj, Vu, Vv, Vw, Vx, lk, Vy, Vz int64
	var VA, VB, VC, VD, VE, VF, VG, VH, VI, ll, lm, ln, VJ, VK, VL, VM int64
	var VN, VO, VP, VQ, VR, c5, c6, lo, VS, VT, VU, VV, VW, VX, VY, lp int64
	var lq, VZ, V0, V1, V2, lr, V3, ls, lt, lu, V4, V5, V6, V7, V8, V9 int64
	var Wa, Wb, Wc, Wd, We, Wf, Wg, Wh, Wi, Wj, Wk, lv, lw, lx, ly, Wl int64
	var Wm, Wn, Wo, Wp, Wq, Wr, Ws, Wt, Wu, Wv, Ww, Wx, Wy, Wz, WA, WB int64
	var WC, WD, WE, lz, lA, lB, lC, WF, WG, WH, WI, a0, lD, WJ, WK, WL int64
	var WM, WN, WO, WP, lE, lF, WQ, WR, c7, c8, c9, WS, WT, WU, lG, lH int64
	var lI, lJ, WV, WW, lK, lL, WX, WY, WZ, W0, W1, lM, W2, W3, W4, W5 int64
	var W6, W7, W8, W9, Xa, Xb, Xc, Xd, Xe, Xf, Xg, lN, lO, a1, Xh, Xi int64
	var lP, Xj, Xk, Xl, lQ, lR, A, Xm, Xn, lS, lT, lU, Xo, da, Xp, Xq int64
	var Xr, lV, lW, lX, Xs, Xt, Xu, Xv, Xw, lY, lZ, db, dc, l7, l8, Xx int64
	var Xy, l9, ma, Xz, XA, XB, XC, mb, mc, XD, XE, XF, XG, md, me, mf int64
	var mg, XH, XI, mh, mi, XJ, XK, mj, mk, XL, XM, ml, XN, XO, XP, mm int64
	var XQ, XR, XS, mn, mo, XT, XU, XV, XW, XX, XY, XZ, X0, X1, X2, X3 int64
	var X4, mp, mq, X5, X6, X7, X8, X9, Ya, Yb, Yc, Yd, Ye, Yf, Yg, Yh int64
	var Yi, Yj, Yk, Yl, Ym, Yn, Yo, mr, Yp, ms, mt, Yq, Yr, Ys, Yt, Yu int64
	var Yv, mu, mv, Yw, Yx, mw, Yy, mx, my, Yz, YA, YB, YC, YD, YE, mz int64
	var mA, YF, YG, mB, mC, l, YH, YI, mD, mE, YJ, YK, YL, YM, YN, YO int64
	var YP, YQ, dd, YR, YS, YT, mF, mG, YU, YV, YW, YX, YY, mH, YZ, Y0 int64
	var Y1, mI, mJ, Y2, Y3, Y4, Y5, mK, mL, mM, mN, a2, a3, mO, Y6, Y7 int64
	var Y8, Y9, Za, Zb, Zc, mP, Zd, Ze, Zf, Zg, mQ, mR, Zh, Zi, Zj, Zk int64
	var Zl, Zm, Zn, Zo, Zp, Zq, Zr, Zs, Zt, Zu, Zv, Zw, Zx, Zy, Zz, ZA int64
	var ZB, ZC, ZD, ZE, mS, mT, ZF, ZG, ZH, ZI, ZJ, ZK, mU, mV, mW, mX int64
	var ZL, ZM, ZN, ZO, ZP, ZQ, ZR, ZS, ZT, ZU, mY, mZ, ZV, ZW, m0, m1 int64
	var ZX, ZY, m2, ZZ, Z0, Z1, m3, Z2, Z3, Z4, m4, m5, Z5, Z6, Z7, Z8 int64
	var Z9, aaa, aab, aac, aad, aae, aaf, aag, aah, aai, aaj, aak, aal, aam, m6, m7 int64
	var aan, aao, m8, m9, na, aap, aaq, aar, aas, aat, aau, aav, aaw, aax, aay, aaz int64
	var aaA, aaB, aaC, aaD, aaE, aaF, aaG, aaH, aaI, aaJ, nb, nc, aaK, aaL, aaM, aaN int64
	var aaO, aaP, a4, nd, aaQ, aaR, aaS, aaT, ne, nf, aaU, aaV, aaW, aaX, ng, nh int64
	var aaY, aaZ, aa0, aa1, aa2, aa3, aa4, aa5, aa6, aa7, ni, aa8, aa9, aba, abb, nj int64
	var nk, abc, abd, nl, nm, abe, abf, abg, abh, abi, abj, abk, abl, abm, abn, nn int64
	var abo, abp, abq, abr, no, np, abs, abt, abu, abv, abw, abx, aby, abz, nq, nr int64
	var abA, abB, abC, abD, abE, abF, de, ns, abG, abH, abI, abJ, abK, abL, nt, abM int64
	var df, abN, abO, abP, abQ, abR, nu, nv, nw, abS, dg, abT, abU, abV, nx, B int64
	var abW, abX, abY, dh, abZ, ab0, ab1, ab2, ab3, ny, ab4, nz, nA, ab5, ab6, ab7 int64
	var ab8, nB, nC, ab9, aca, nD, acb, nE, nF, acc, acd, ace, acf, acg, ach, nG int64
	var aci, acj, nH, ack, acl, acm, acn, aco, acp, n, acq, acr, acs, act, nI, nJ int64
	var acu, acv, acw, acx, acy, acz, acA, acB, nK, nL, acC, acD, acE, acF, acG, acH int64
	var acI, acJ, acK, nM, acL, acM, acN, acO, acP, acQ, acR, acS, acT, acU, acV, acW int64
	var acX, nN, nO, nP, nQ, acY, acZ, o, nR, nS, ac0, ac1, ac2, ac3, nT, nU int64
	var ac4, ac5, di, dj, nV, nW, ac6, ac7, ac8, ac9, nX, nY, ada, adb, adc, add int64
	var ade, adf, adg, adh, dk, dl, dm, dn, nZ, adi, adj, adk, adl, adm, adn, ado int64
	var do, adp, n0, adq, adr, ads, adt, adu, adv, n1, adw, n2, n3, n4, adx, ady int64
	var adz, adA, adB, adC, adD, n5, adE, adF, n6, n7, adG, adH, dp, adI, adJ, adK int64
	var adL, adM, adN, adO, n8, n9, adP, adQ, adR, adS, oa, adT, adU, adV, adW, adX int64
	var adY, adZ, ob, ad0, ad1, ad2, ad3, ad4, ad5, ad6, ad7, ad8, ad9, aea, aeb, aec int64
	var aed, aee, aef, aeg, aeh, aei, aej, aek, ael, aem, aen, aeo, aep, aeq, aer, aes int64
	var aet, aeu, aev, aew, aex, p, oc, od, oe, of, aey, aez, aeA, aeB, aeC, aeD int64
	var aeE, aeF, aeG, aeH, aeI, aeJ, aeK, aeL, aeM, aeN, og, oh, aeO, aeP, aeQ, aeR int64
	var oi, oj, ok, ol, aeS, aeT, aeU, aeV, aeW, aeX, om, on, aeY, aeZ, ae0, ae1 int64
	var ae2, ae3, ae4, ae5, ae6, ae7, oo, op, ae8, ae9, oq, afa, or, dq, u, os int64
	var ot, afb, afc, afd, afe, aff, afg, afh, afi, afj, afk, afl, afm, afn, afo, afp int64
	var ou, afq, afr, afs, aft, afu, afv, afw, afx, afy, afz, afA, afB, afC, ov, afD int64
	var afE, afF, afG, afH, afI, afJ, afK, afL, afM, afN, afO, afP, afQ, afR, afS, afT int64
	var afU, afV, afW, afX, afY, afZ, af0, af1, af2, af3, af4, af5, af6, af7, af8, af9 int64
	var aga, agb, agc, ow, ox, agd, age, agf, agg, agh, agi, agj, agk int64
	var oy, oz, oA, agl, oB, dr, oC, oD, agm, agn, ds, oE, oF, ago, oG, oH float64
	var agp, oI, oJ, agq, oK, P, oL, dt, oM, Q, oN, du, oO, agr, a5, oP float64
	var oQ, oR, oS, ags, oT, agt, oU, oV, dv, oW, R, oX, dw, oY, oZ, o0 float64
	var dx, o1, agu, o2, o3, S, o4, dy, o5, agv, agw, T, o6, dz, o7, dA float64
	var agx, agy, ap, o8, o9, agz, agA, dB, pa, dC, pb, pc, pd, agB, agC, pe float64
	var pf, agD, pg, ph, C, agE, agF, pi, pj, pk, agG, dD, pl, pm, agH, agI float64
	var pn, po, U, agJ, pp, pq, dE, dF, agK, agL, pr, ps, pt, agM, agN, a6 float64
	var dG, pu, pv, pw, px, py, pz, pA, agO, pB, pC, agP, dH, agQ, pD, pE float64
	var dI, dJ, agR, agS, a7, dK, pF, pG, pH, pI, pJ, agT, agU, agV, agW, agX float64
	var agY, agZ, V, pK, dL, pL, W, pM, dM, pN, ag0, ag1, ag2, pO, ag3, ag4 float64
	var X, pP, dN, pQ, ag5, ag6, ag7, ag8, ag9, aha, E, ahb, ahc, ahd, pR, Y float64
	var pS, dO, pT, Z, pU, dP, pV, ahe, ahf, ahg, ahh, aa, pW, dQ, pX, ab float64
	var pY, dR, pZ, p0, ahi, ahj, ahk, ahl, ahm, p1, ahn, aho, ahp, ahq, ac, p2 float64
	var dS, p3, ahr, p4, p5, p6, p7, ahs, p8, p9, aht, ad, qa, dT, qb, ahu float64
	var ahv, ahw, qc, qd, qe, ae, qf, dU, qg, qh, qi, ahx, ahy, ahz, af, qj float64
	var dV, qk, ahA, ql, ahB, qm, qn, ahC, ahD, dW, dX, qo, dY, qp, dZ, qq float64
	var qr, qs, qt, qu, ahE, qv, qw, qx, qy, ahF, ahG, ahH, ahI, ahJ, ahK, F float64
	var ahL, a8, a9, qz, qA, ahM, d0, qB, qC, qD, qE, ahN, ahO, ahP, ag, qF float64
	var d1, qG, ahQ, ahR, ahS, qH, qI, ah, qJ, d2, qK, ahT float64
	_, _ = s1, Ag
	qL = m.G0
	b = qL - 19904
	m.G0 = b
	if 33030144 <= uint32(b+17792) {
		goto ac
	}
	qM = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(qM-(b+17792)) < 131073 {
		goto ac
	}
	Fn1427(m, b+17792)
	a = m.M
	qN = m.ExcPending
	if qN != 0 {
		goto a
	}
ac:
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
	Bh = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = Bh
	Bi = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = Bi
	Fn3806(m, b+17776, b+14576, 159784, 1579112)
	a = m.M
	qO = m.ExcPending
	if qO != 0 {
		goto a
	}
	gp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	if 1 < uint64(gp+-1) {
		goto bq
	}
	oy = *(*float64)(unsafe.Add(a, uint32(l4)))
	oz = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	oA = float64(0)
	if base.F64_gt(oz, oA)|base.F64_lt(oz, oA) != 1 {
		a5 = oy
		goto k
	}
	dr = oy
br:
	qQ = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if qQ != 7 {
		goto bs
	}
	if base.I32_trunc_sat_f64_u(dr) == 0 {
		a5 = dr
		goto k
	}
bs:
	Bl = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = Bl
	Bm = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = Bm
	Fn3806(m, b+19888, b+14544, 157384, 1579184)
	a = m.M
	qR = m.ExcPending
	if qR != 0 {
		goto a
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = cw
	Bn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = Bn
	oC = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	gq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = gq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = gq
	aq = *(*int32)(unsafe.Add(a, _consts[68]))
	d3 = aq + l1
	oD = *(*float64)(unsafe.Add(a, uint32(d3)+120))
	cx = int64(*(*uint8)(unsafe.Add(a, uint32(d3)+128)))
	if cx != 7 {
		goto bt
	}
	if base.I32_trunc_sat_f64_u(oD) == 0 {
		cy = cw
		ds = oC
		goto ad
	}
bt:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = oD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = cx
	aN = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = aN
	Bo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = Bo
	Bp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = Bp
	Bq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = Bq
	Fn2464(m, b+19888, b+14528, b+14512, b+14496)
	a = m.M
	qS = m.ExcPending
	if qS != 0 {
		goto a
	}
	qT = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	if qT != 0 {
		goto bu
	}
	agm = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	if base.I32_trunc_sat_f64_u(agm) == 0 {
		cy = cw
		ds = oC
		goto ad
	}
bu:
	Br = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = Br
	Bs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = Bs
	Fn3806(m, b+19872, b+14480, 91560, 1361024)
	a = m.M
	qU = m.ExcPending
	if qU != 0 {
		goto a
	}
	agn = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	Bt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	cy = Bt
	ds = agn
ad:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = cy
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = ds
	Bu = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = Bu
	Bv = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = Bv
	Fn3806(m, b+19888, b+14464, 87736, 1579256)
	a = m.M
	qV = m.ExcPending
	if qV != 0 {
		goto a
	}
	gr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = gs
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = gs
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = gr
	Bw = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = Bw
	Bx = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = Bx
	Fn3806(m, b+17696, b+14448, 150192, 1579328)
	a = m.M
	qW = m.ExcPending
	if qW != 0 {
		goto a
	}
	By = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = By
	Bz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = Bz
	BA = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = BA
	BB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = BB
	Fn3806(m, b+17664, b+14432, 145496, 1579400)
	a = m.M
	qX = m.ExcPending
	if qX != 0 {
		goto a
	}
	cz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = cz
	BC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = BC
	if 1 < uint64(cz+-1) {
		goto bv
	}
	oE = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	oF = float64(0)
	if base.F64_gt(oE, oF)|base.F64_lt(oE, oF) != 1 {
		goto r
	}
ae:
	BF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = BF
	BG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = BG
	BH = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = BH
	BI = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = BI
	Fn3806(m, b+17616, b+14400, 123240, 1579472)
	a = m.M
	qZ = m.ExcPending
	if qZ != 0 {
		goto a
	}
	BJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = BJ
	BK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = BK
	BL = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = BL
	BM = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = BM
	Fn3806(m, b+17584, b+14384, 148216, 1579544)
	a = m.M
	q0 = m.ExcPending
	if q0 != 0 {
		goto a
	}
	BN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = BN
	BO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = BO
	BP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = BP
	BQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = BQ
	BR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = BR
	BS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = BS
	BT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = BT
	BU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = BU
	BV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = BV
	BW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = BW
	BX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = BX
	BY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = BY
	Fn1378(m, l6, l1, b+14368, b+14352, b+14336, b+14320, b+14304, b+14288)
	a = m.M
	q1 = m.ExcPending
	if q1 != 0 {
		goto a
	}
	BZ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = BZ
	B0 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = B0
	B1 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = B1
	B2 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = B2
	Fn3806(m, b+19888, b+14272, 88432, 1579616)
	a = m.M
	q2 = m.ExcPending
	if q2 != 0 {
		goto a
	}
	B3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = B3
	B4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = B4
	q3 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	if q3 == 0 {
		goto bw
	}
	B5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = B5
	B6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = B6
	B7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = B7
	B8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = B8
	Fn1559(m, b+19888, b+14256, 88432, b+14240, 1579688, 1)
	a = m.M
	q4 = m.ExcPending
	if q4 != 0 {
		goto a
	}
	B9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = B9
	Ca = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = Ca
	Cb = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = Cb
	Cc = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = Cc
	Cd = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = Cd
	Ce = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = Ce
	Fn3806(m, b+19888, b+14224, 88496, 1579760)
	a = m.M
	q5 = m.ExcPending
	if q5 != 0 {
		goto a
	}
	Cf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = Cf
	Cg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Cg
	q6 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	if q6 == 0 {
		goto bx
	}
	Ch = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = Ch
	Ci = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = Ci
	Cj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = Cj
	Ck = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = Ck
	Fn1559(m, b+19888, b+14208, 88496, b+14192, 1579832, 1)
	a = m.M
	q7 = m.ExcPending
	if q7 != 0 {
		goto a
	}
	Cl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = Cl
	Cm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = Cm
	Cn = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = Cn
	Co = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = Co
	Fn3806(m, b+19888, b+14176, 5712, 1579904)
	a = m.M
	q8 = m.ExcPending
	if q8 != 0 {
		goto a
	}
	cA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = cA
	gt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = gt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = gt
	if base.I32_wrap_i64(cA) != 7 {
		goto by
	}
	ago = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	if base.I32_trunc_sat_f64_u(ago) == 0 {
		goto bz
	}
by:
	q9 = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if q9 == 0 {
		goto bA
	}
	gu = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = gu
	gv = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = gv
	Cp = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = Cp
	Cq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = Cq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = gu
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = gv
	Fn1559(m, b+19888, b+14160, 147936, b+14144, 1579976, 1)
	a = m.M
	ra = m.ExcPending
	if ra != 0 {
		goto a
	}
	Cr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = Cr
	Cs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = Cs
	rb = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if rb == 0 {
		goto bB
	}
	gw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = gw
	gx = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = gx
	Ct = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = Ct
	Cu = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = Cu
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = gw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = gx
	Fn1559(m, b+19888, b+14128, 147936, b+14112, 1580048, 1)
	a = m.M
	rc = m.ExcPending
	if rc != 0 {
		goto a
	}
	Cv = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = Cv
	Cw = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = Cw
	Cx = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = Cx
	Cy = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = Cy
	Fn3806(m, b+19888, b+14096, 46744, 1580120)
	a = m.M
	rd = m.ExcPending
	if rd != 0 {
		goto a
	}
	Cz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = Cz
	CA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = CA
	re = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	if re == 0 {
		goto bC
	}
	CB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = CB
	CC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = CC
	CD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = CD
	CE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = CE
	Fn1559(m, b+19888, b+14080, 46744, b+14064, 1580192, 1)
	a = m.M
	rf = m.ExcPending
	if rf != 0 {
		goto a
	}
	CF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = CF
	CG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = CG
	CH = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = CH
	CI = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = CI
	CJ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = CJ
	CK = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = CK
	Fn3806(m, b+19888, b+14048, 149136, 1580264)
	a = m.M
	rg = m.ExcPending
	if rg != 0 {
		goto a
	}
	CL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = CL
	CM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = CM
	rh = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	if rh == 0 {
		goto bD
	}
	CN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = CN
	CO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138]))) = CO
	CP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139]))) = CP
	CQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140]))) = CQ
	Fn1559(m, b+19888, b+14032, 149136, b+14016, 1580336, 1)
	a = m.M
	ri = m.ExcPending
	if ri != 0 {
		goto a
	}
	CR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = CR
	CS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = CS
	CT = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = CT
	CU = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = CU
	CV = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[141]))) = CV
	CW = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142]))) = CW
	Fn3806(m, b+19888, b+14000, 5712, 1580408)
	a = m.M
	rj = m.ExcPending
	if rj != 0 {
		goto a
	}
	CX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = CX
	CY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = CY
	rk = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	if rk == 0 {
		goto bE
	}
	CZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = CZ
	C0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144]))) = C0
	C1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = C1
	C2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = C2
	Fn1559(m, b+19888, b+13984, 5712, b+13968, 1580480, 1)
	a = m.M
	rl = m.ExcPending
	if rl != 0 {
		goto a
	}
	C3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = C3
	C4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = C4
	C5 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = C5
	C6 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = C6
	C7 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147]))) = C7
	C8 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148]))) = C8
	Fn3806(m, b+19888, b+13952, 88000, 1580552)
	a = m.M
	rm = m.ExcPending
	if rm != 0 {
		goto a
	}
	C9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = C9
	Da = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Da
	rn = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	if rn == 0 {
		goto bF
	}
	Db = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = Db
	Dc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = Dc
	Dd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = Dd
	De = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = De
	Fn1559(m, b+19888, b+13936, 88000, b+13920, 1580624, 1)
	a = m.M
	ro = m.ExcPending
	if ro != 0 {
		goto a
	}
	Df = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = Df
	Dg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = Dg
	Dh = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = Dh
	Di = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = Di
	Dj = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153]))) = Dj
	Dk = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154]))) = Dk
	Fn3806(m, b+19888, b+13904, 88368, 1580696)
	a = m.M
	rp = m.ExcPending
	if rp != 0 {
		goto a
	}
	Dl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = Dl
	Dm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Dm
	rq = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	if rq == 0 {
		goto bG
	}
	Dn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = Dn
	Do = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = Do
	Dp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = Dp
	Dq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = Dq
	Fn1559(m, b+19888, b+13888, 88368, b+13872, 1580768, 1)
	a = m.M
	rr = m.ExcPending
	if rr != 0 {
		goto a
	}
	Dr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = Dr
	Ds = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = Ds
	Dt = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = Dt
	Du = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = Du
	Dv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = Dv
	Dw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = Dw
	Fn3806(m, b+19888, b+13856, 146088, 1580840)
	a = m.M
	rs = m.ExcPending
	if rs != 0 {
		goto a
	}
	cB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = cB
	Dx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Dx
	oG = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	oH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	gy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	if gy != 1 {
		goto bH
	}
	if cB != 1 {
		goto e
	}
	if base.F64_ne(oG, oH) != 0 {
		goto e
	}
af:
	ru = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	if ru == 0 {
		goto bI
	}
	DC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = DC
	DD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = DD
	DE = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = DE
	DF = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = DF
	Fn1559(m, b+19888, b+13808, 146088, b+13792, 1580912, 1)
	a = m.M
	rv = m.ExcPending
	if rv != 0 {
		goto a
	}
	DG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = DG
	DH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = DH
bJ:
	D6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = D6
	D7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = D7
	Fn3806(m, b+19888, b+13600, 148912, 1581272)
	a = m.M
	rS = m.ExcPending
	if rS != 0 {
		goto a
	}
	cG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = cG
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = gJ
	*(*int64)(unsafe.Add(a, uint32(l5))) = gJ
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = cG
	oK = *(*float64)(unsafe.Add(a, uint32(l5)))
	d8 = base.I32_wrap_i64(cG)
	if d8 == 72 {
		goto bK
	}
	if d8 != 7 {
		goto ag
	}
	if base.I32_trunc_sat_f64_u(oK) != 0 {
		goto ag
	}
	D8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = D8
	D9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = D9
	d9 = int32(*(*uint8)(unsafe.Add(a, _consts[167])))
	ea = int32(*(*uint16)(unsafe.Add(a, uint32(d9<<1)+uint32(_consts[168]))))
	ba = d9 * 12
	ar = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[169])))
	rT = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[170])))
	if uint32(rT) <= uint32(ar) {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[169]))) = ar + ea
	rU = *(*int32)(unsafe.Add(a, _consts[171]))
	rV = 72
	*(*uint8)(unsafe.Add(a, uint32(rU+int32(uint32(ar)>>4)))) = uint8(rV)
	G = ar
bM:
	rX = 0
	eb = *(*int32)(unsafe.Add(a, _consts[68]))
	as = eb + G
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = rX
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = 4
	ec = G + 16
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = ec
	*(*int32)(unsafe.Add(a, uint32(as))) = 0
	base.MemoryFill(m, eb+ec, int32(0), int32(32))
	Ea = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = Ea
	Eb = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = Eb
	ed = 0
	Fn3768(m, G, ed, b+13472)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq+G))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = base.F64_convert_i32_u(G)
	rY = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	if rY == ed {
		goto bN
	}
	Ec = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = Ec
	Ed = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = Ed
	Ee = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = Ee
	Ef = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = Ef
	Fn1559(m, b+19888, b+13456, 148912, b+13440, 1581344, 1)
	a = m.M
	rZ = m.ExcPending
	if rZ != 0 {
		goto a
	}
	Eg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = Eg
	Eh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = Eh
	r0 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	if r0 == 0 {
		goto bO
	}
	gK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = gK
	Ei = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179]))) = Ei
	Ej = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[180]))) = Ej
	gL = 4676900252094038016
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181]))) = gL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182]))) = gL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183]))) = gK
	Fn1777(m, b+17488, b+13424, b+13408, -1554927784)
	a = m.M
	r1 = m.ExcPending
	if r1 != 0 {
		goto a
	}
	Ek = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	if Ek == 1 {
		ee = b + 17488
		goto bP
	}
	El = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184]))) = El
	Em = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[185]))) = Em
	Fn1523(m, b+19872, b+13392)
	a = m.M
	r2 = m.ExcPending
	if r2 != 0 {
		goto a
	}
	ee = b + 19872
bP:
	P = *(*float64)(unsafe.Add(a, uint32(ee)))
	if base.F64_lt(base.F64_abs(P), float64(9.223372036854776e+18)) == 0 {
		goto bQ
	}
	eg = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(P))
bR:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[186]))) = base.F64_convert_i32_s(eg | 16)
	gM = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[187]))) = gM
	En = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[188]))) = En
	Eo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[189]))) = Eo
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[190]))) = gM
	Ep = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[186])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191]))) = Ep
	Fn1559(m, b+19888, b+13376, 48512, b+13360, 1581416, 1)
	a = m.M
	r3 = m.ExcPending
	if r3 != 0 {
		goto a
	}
	Eq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = Eq
	Er = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = Er
	av = b + 17696
ah:
	EN = *(*int64)(unsafe.Add(a, uint32(av)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = EN
	EO = *(*int64)(unsafe.Add(a, uint32(av)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = EO
	sd = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if sd == 0 {
		goto bS
	}
	gU = 4676900252094038016
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192]))) = gU
	gV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193]))) = gV
	EP = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[194]))) = EP
	EQ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[195]))) = EQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[196]))) = gU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[197]))) = gV
	Fn1777(m, b+19888, b+13280, b+13264, -1554927784)
	a = m.M
	se = m.ExcPending
	if se != 0 {
		goto a
	}
	gW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = gW
	ER = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ER
	if gW == 1 {
		el = b + 17488
		goto bT
	}
	ES = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[198]))) = ES
	ET = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[199]))) = ET
	Fn1523(m, b+19872, b+13248)
	a = m.M
	sf = m.ExcPending
	if sf != 0 {
		goto a
	}
	el = b + 19872
bT:
	Q = *(*float64)(unsafe.Add(a, uint32(el)))
	if base.F64_lt(base.F64_abs(Q), float64(9.223372036854776e+18)) == 0 {
		goto bU
	}
	en = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(Q))
bV:
	gX = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[200]))) = gX
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[201]))) = base.F64_convert_i32_s(en | 134217730)
	EU = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[202]))) = EU
	EV = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[203]))) = EV
	EW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[201])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = EW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = gX
	Fn1559(m, b+19888, b+13232, 48512, b+13216, 1581560, 1)
	a = m.M
	sg = m.ExcPending
	if sg != 0 {
		goto a
	}
	EX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = EX
	EY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = EY
	sh = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if sh == 0 {
		goto bW
	}
	EZ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = EZ
	E0 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[207]))) = E0
	E1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208]))) = E1
	E2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[209]))) = E2
	bc = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[206])))
	if bc < 6 {
		goto ai
	}
	if bc&2147483519 == 67 {
		goto ai
	}
	agr = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[207])))
	if base.B2i32(bc != 7)|base.B2i32(base.I32_trunc_sat_f64_u(agr) != 0) != 0 {
		bd = b + 13200
		goto bX
	}
ai:
	bd = b + 13184
bX:
	E3 = *(*int64)(unsafe.Add(a, uint32(bd)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E3
	E4 = *(*int64)(unsafe.Add(a, uint32(bd)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = E4
b:
	m.G0 = b + 19904
	return
a:
	return
k:
	sl = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if sl != 7 {
		goto bY
	}
	if base.I32_trunc_sat_f64_u(a5) == 0 {
		goto bZ
	}
bY:
	E7 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[210]))) = E7
	E8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[211]))) = E8
	Fn3806(m, b+19888, b+12992, 159616, 1581632)
	a = m.M
	sm = m.ExcPending
	if sm != 0 {
		goto a
	}
	gY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = gZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = gZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = gY
	E9 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[212]))) = E9
	Fa = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[213]))) = Fa
	Fn3806(m, b+19888, b+12976, 150192, 1581704)
	a = m.M
	sn = m.ExcPending
	if sn != 0 {
		goto a
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = cJ
	Fb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Fb
	oP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	oQ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	if g0 != 1 {
		goto b0
	}
	if cJ != 1 {
		goto c
	}
	if base.F64_eq(oP, oQ) != 0 {
		goto s
	}
c:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = base.F64_convert_i32_u(l1)
	be = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int64)(unsafe.Add(a, uint32(be+l1)+uint32(_consts[214]))) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = 37
	ags = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	ss = 2
	*(*uint8)(unsafe.Add(a, uint32(be+base.I32_trunc_sat_f64_u(ags))+uint32(_consts[215]))) = uint8(ss)
	d = be
f:
	sY = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if sY == 0 {
		goto b1
	}
	hc = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[216]))) = hc
	hd = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[217]))) = hd
	GO = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[218]))) = GO
	GP = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[219]))) = GP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[220]))) = hc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[221]))) = hd
	Fn1559(m, b+19888, b+12304, 148216, b+12288, 1606184, 1)
	a = m.M
	sZ = m.ExcPending
	if sZ != 0 {
		goto a
	}
	GQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = GQ
	GR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = GR
	GS = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[222]))) = GS
	GT = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[223]))) = GT
	Fn3806(m, b+19888, b+12272, 86328, 1606256)
	a = m.M
	s0 = m.ExcPending
	if s0 != 0 {
		goto a
	}
	cM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = cM
	GU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = GU
	ap = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	if cM != 1 {
		goto b2
	}
	if base.F64_eq(ap, float64(16)) != 0 {
		goto aj
	}
	if base.F64_eq(ap, float64(0)) != 0 {
		goto ak
	}
	if base.F64_eq(ap, float64(1)) != 0 {
		goto al
	}
	if base.F64_ne(ap, float64(3)) != 0 {
		goto t
	}
b3:
	acU = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = acU
	acV = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = acV
	acW = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = acW
	acX = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = acX
	Fn3806(m, b+19888, b+3392, 147208, 1639304)
	a = m.M
	z1 = m.ExcPending
	if z1 != 0 {
		goto a
	}
	nN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = nN
	nO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = nO
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = nO
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = nN
	Fn3806(m, b+19888, b+3376, 96992, 1639376)
	a = m.M
	z2 = m.ExcPending
	if z2 != 0 {
		goto a
	}
	nP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = nP
	nQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = nQ
	acY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = acY
	acZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = acZ
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = nQ
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = nP
	Fn402(m, b+19888, l1, b+3360, b+3344)
	a = m.M
	z3 = m.ExcPending
	if z3 != 0 {
		goto a
	}
	z4 = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if z4 != 7 {
		goto am
	}
	ahK = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(ahK) != 0 {
		goto am
	}
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[224]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[225]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[226]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = o
	nR = 4686460230819643392
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = nR
	nS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = nS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = nS
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = nR
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = o
	Fn1509(m, b+16208, b+1824, b+1808, b+1792, b+1776)
	a = m.M
	z5 = m.ExcPending
	if z5 != 0 {
		goto a
	}
	ac0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232])))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = ac0
	ac1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[233])))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = ac1
	Fn3692(m, b+1760)
	a = m.M
	z6 = m.ExcPending
	if z6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bq:
	if gp == 0 {
		agl = *(*float64)(unsafe.Add(a, uint32(l4)))
		a5 = agl
		goto k
	}
	Bj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = Bj
	Bk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = Bk
	qP = Fn3680(m, b+14560)
	a = m.M
	oB = *(*float64)(unsafe.Add(a, uint32(l4)))
	if qP == 0 {
		a5 = oB
		goto k
	}
	dr = oB
	goto br
r:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = 0
	goto ae
bv:
	if cz == 0 {
		goto r
	}
	BD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = BD
	BE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = BE
	qY = Fn3680(m, b+14416)
	a = m.M
	if qY != 0 {
		goto ae
	}
	goto r
e:
	DK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = DK
	DL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = DL
	Fn3806(m, b+19888, b+13776, 146088, 1580984)
	a = m.M
	rI = m.ExcPending
	if rI != 0 {
		goto a
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = cC
	gB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = gB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = gB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = cC
	gC = cC & 4294967295
	if gC != 7 {
		goto an
	}
	agp = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	if base.I32_trunc_sat_f64_u(agp) != 0 {
		goto an
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[242]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[243]))) = j
	gD = 4686694701674266624
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[244]))) = gD
	gE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[245]))) = gE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[246]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[247]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[250]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[251]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[252]))) = gE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[253]))) = gD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[254]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[255]))) = j
	Fn1509(m, b+17184, b+13760, b+13744, b+13728, b+13712)
	a = m.M
	rJ = m.ExcPending
	if rJ != 0 {
		goto a
	}
	DM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[256])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[257]))) = DM
	DN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259]))) = DN
	Fn3692(m, b+13696)
	a = m.M
	rK = m.ExcPending
	if rK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bI:
	Fn3694(m, 42, 85048)
	a = m.M
	rH = m.ExcPending
	if rH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bG:
	Fn3694(m, 42, 85048)
	a = m.M
	rG = m.ExcPending
	if rG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bF:
	Fn3694(m, 42, 85048)
	a = m.M
	rF = m.ExcPending
	if rF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bE:
	Fn3694(m, 42, 85048)
	a = m.M
	rE = m.ExcPending
	if rE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bD:
	Fn3694(m, 42, 85048)
	a = m.M
	rD = m.ExcPending
	if rD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bC:
	Fn3694(m, 42, 85048)
	a = m.M
	rC = m.ExcPending
	if rC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bB:
	Fn3694(m, 42, 85048)
	a = m.M
	rB = m.ExcPending
	if rB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bA:
	Fn3694(m, 42, 85048)
	a = m.M
	rA = m.ExcPending
	if rA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bz:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[263]))) = i
	gz = 4686693602162638848
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[264]))) = gz
	gA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[265]))) = gA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[266]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[267]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[270]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[271]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[272]))) = gA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[273]))) = gz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275]))) = i
	Fn1509(m, b+17296, b+13072, b+13056, b+13040, b+13024)
	a = m.M
	ry = m.ExcPending
	if ry != 0 {
		goto a
	}
	DI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[276])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[277]))) = DI
	DJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[278])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[279]))) = DJ
	Fn3692(m, b+13008)
	a = m.M
	rz = m.ExcPending
	if rz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bx:
	Fn3694(m, 42, 85048)
	a = m.M
	rx = m.ExcPending
	if rx != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bw:
	Fn3694(m, 42, 85048)
	a = m.M
	rw = m.ExcPending
	if rw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bH:
	d4 = base.I32_wrap_i64(cB)
	d5 = base.I32_wrap_i64(gy)
	if d5&-129 != 67 {
		goto b4
	}
	if d4&-129 == 67 {
		goto b5
	}
b4:
	if d5 != d4 {
		goto e
	}
	if base.I32_trunc_sat_f64_u(oG) == base.I32_trunc_sat_f64_u(oH) {
		goto af
	}
	goto e
b5:
	Dy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280]))) = Dy
	Dz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281]))) = Dz
	DA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[282]))) = DA
	DB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[283]))) = DB
	rt = Fn3787(m, b+13840, b+13824)
	a = m.M
	if rt == 0 {
		goto e
	}
	goto af
an:
	cD = gC
ao:
	DO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[284]))) = DO
	DP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[285]))) = DP
	Fn3806(m, b+19888, b+13680, 149136, 1581056)
	a = m.M
	rL = m.ExcPending
	if rL != 0 {
		goto a
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = cE
	DQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = DQ
	gF = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	oI = *(*float64)(unsafe.Add(a, uint32(l5)))
	oJ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	if cE != 1 {
		goto b6
	}
	if gF != 1 {
		goto l
	}
	if base.F64_eq(oJ, oI) != 0 {
		goto u
	}
l:
	DV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286]))) = DV
	DW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287]))) = DW
	Fn3806(m, b+17712, b+13168, 149136, 1581128)
	a = m.M
	rN = m.ExcPending
	if rN != 0 {
		goto a
	}
	DX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = DX
	gG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = gG
	cF = gG & 4294967295
	if cF != 7 {
		cD = cF
		goto ao
	}
	agq = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	if base.I32_trunc_sat_f64_u(agq) != 0 {
		cD = cF
		goto ao
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[288]))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[289]))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[290]))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[291]))) = k
	gH = 4686696076063801344
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[292]))) = gH
	gI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[293]))) = gI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[294]))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[295]))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[296]))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[297]))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[298]))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[299]))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[300]))) = gI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[301]))) = gH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[302]))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[303]))) = k
	Fn1509(m, b+17104, b+13152, b+13136, b+13120, b+13104)
	a = m.M
	rO = m.ExcPending
	if rO != 0 {
		goto a
	}
	DY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[304])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[305]))) = DY
	DZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[306])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[307]))) = DZ
	Fn3692(m, b+13088)
	a = m.M
	rP = m.ExcPending
	if rP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	if base.I32_wrap_i64(cD) == 0 {
		goto b7
	}
	D0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[308]))) = D0
	D1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[309]))) = D1
	D2 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[310]))) = D2
	D3 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[311]))) = D3
	Fn1559(m, b+19888, b+13632, 149136, b+13616, 1581200, 1)
	a = m.M
	rQ = m.ExcPending
	if rQ != 0 {
		goto a
	}
	D4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = D4
	D5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = D5
	goto bJ
b6:
	d6 = base.I32_wrap_i64(gF)
	d7 = base.I32_wrap_i64(cE)
	if d7&-129 != 67 {
		goto b8
	}
	if d6&-129 == 67 {
		goto b9
	}
b8:
	if d7 != d6 {
		goto l
	}
	if base.I32_trunc_sat_f64_u(oJ) != base.I32_trunc_sat_f64_u(oI) {
		goto l
	}
	goto u
b9:
	DR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[312]))) = DR
	DS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[313]))) = DS
	DT = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[314]))) = DT
	DU = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[315]))) = DU
	rM = Fn3787(m, b+13664, b+13648)
	a = m.M
	if rM != 0 {
		goto u
	}
	goto l
b7:
	Fn3694(m, 42, 85048)
	a = m.M
	rR = m.ExcPending
	if rR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bS:
	Fn3694(m, 42, 85048)
	a = m.M
	sk = m.ExcPending
	if sk != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bO:
	Fn3694(m, 42, 85048)
	a = m.M
	sj = m.ExcPending
	if sj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bN:
	Fn3694(m, 42, 85048)
	a = m.M
	si = m.ExcPending
	if si != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = gR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[316]))) = gR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[317]))) = gQ
	Fn3806(m, b+17472, b+13344, 88560, 1697336)
	a = m.M
	sb = m.ExcPending
	if sb != 0 {
		goto a
	}
	gS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = gT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[318]))) = gT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319]))) = gS
	EH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320]))) = EH
	EI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[321]))) = EI
	EJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[322]))) = EJ
	EK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[323]))) = EK
	Fn2464(m, b+19888, b+13328, b+13312, b+13296)
	a = m.M
	sc = m.ExcPending
	if sc != 0 {
		goto a
	}
	EL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = EL
	EM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = EM
	av = b + 17744
	goto ah
bK:
	r4 = *(*int32)(unsafe.Add(a, uint32(aq+base.I32_trunc_sat_f64_u(oK))+12))
	if r4 == 0 {
		goto ca
	}
	gN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = gO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[324]))) = gO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[325]))) = gN
	Fn3806(m, b+19888, b+13584, 88560, 1581488)
	a = m.M
	r5 = m.ExcPending
	if r5 != 0 {
		goto a
	}
	cH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = cH
	Es = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[326]))) = Es
	Et = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[327]))) = Et
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[328]))) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329]))) = cH
	Eu = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330]))) = Eu
	Ev = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[331]))) = Ev
	Fn2464(m, b+19888, b+13568, b+13552, b+13536)
	a = m.M
	r6 = m.ExcPending
	if r6 != 0 {
		goto a
	}
	Ew = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = Ew
	Ex = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = Ex
cb:
	EF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = EF
	EG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = EG
	av = b + 17744
	goto ah
bL:
	rW = Fn3696(m, ea, 72)
	a = m.M
	G = rW
	goto bM
bQ:
	if 9218868437227405311 < base.I64_reinterpret_f64(P)&9223372036854775807 {
		ef = 0
		goto cc
	}
	oL = float64(4.294967296e+09)
	dt = base.F64_copysign(base.F64_sub(P, base.F64_mul(base.F64_trunc(base.F64_mul(P, float64(2.3283064365386963e-10))), oL)), P)
	if base.F64_lt(dt, float64(0)) != 0 {
		goto cd
	}
	oM = dt
ce:
	ef = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(oM))
cc:
	eg = ef
	goto bR
cd:
	oM = base.F64_add(dt, oL)
	goto ce
ca:
	eh = int32(*(*uint8)(unsafe.Add(a, _consts[332])))
	ei = 72
	ej = int32(*(*uint16)(unsafe.Add(a, uint32(eh<<1)+uint32(_consts[168]))))
	bb = eh * 12
	at = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[169])))
	r7 = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[170])))
	if uint32(r7) <= uint32(at) {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[169]))) = at + ej
	r8 = *(*int32)(unsafe.Add(a, _consts[171]))
	*(*uint8)(unsafe.Add(a, uint32(r8+int32(uint32(at)>>4)))) = uint8(ei)
	ai = at
cg:
	au = aq + ai
	*(*int64)(unsafe.Add(a, uint32(au)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = ai + 16
	ek = 0
	*(*int32)(unsafe.Add(a, uint32(au))) = ek
	Ey = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[333]))) = Ey
	Ez = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[334]))) = Ez
	Fn3768(m, ai, ek, b+13520)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au))) = 1
	gP = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[335]))) = gP
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[336]))) = base.F64_convert_i32_u(ai)
	EA = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	EB = *(*int64)(unsafe.Add(a, uint32(l5)))
	EC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[336])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[337]))) = EC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[338]))) = gP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[339]))) = EB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[340]))) = EA
	Fn1774(m, b+19888, b+13504, b+13488)
	a = m.M
	sa = m.ExcPending
	if sa != 0 {
		goto a
	}
	ED = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = ED
	EE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = EE
	goto cb
cf:
	r9 = Fn3696(m, ej, ei)
	a = m.M
	ai = r9
	goto cg
bU:
	if 9218868437227405311 < base.I64_reinterpret_f64(Q)&9223372036854775807 {
		em = 0
		goto ch
	}
	oN = float64(4.294967296e+09)
	du = base.F64_copysign(base.F64_sub(Q, base.F64_mul(base.F64_trunc(base.F64_mul(Q, float64(2.3283064365386963e-10))), oN)), Q)
	if base.F64_lt(du, float64(0)) != 0 {
		goto ci
	}
	oO = du
cj:
	em = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(oO))
ch:
	en = em
	goto bV
ci:
	oO = base.F64_add(du, oN)
	goto cj
bW:
	E5 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E5
	E6 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = E6
	goto b
v:
	F6 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[341]))) = F6
	F7 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[342]))) = F7
	F8 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[343]))) = F8
	F9 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[344]))) = F9
	Fn1373(m, b+16944, l1, b+12864, b+12848)
	a = m.M
	sK = m.ExcPending
	if sK != 0 {
		goto a
	}
	hb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345])))
	if 1 < uint64(hb+-1) {
		goto ck
	}
	o2 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[346])))
	o3 = float64(0)
	if base.F64_gt(o2, o3)|base.F64_lt(o2, o3) != 1 {
		goto w
	}
ap:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = base.F64_convert_i32_u(l1)
	sT = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if sT != 9 {
		goto cl
	}
	GD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[347]))) = GD
	GE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[348]))) = GE
	Fn1996(m, b+19888, b+12752)
	a = m.M
	sU = m.ExcPending
	if sU != 0 {
		goto a
	}
	GF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = GF
	GG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = GG
cm:
	GL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	if GL == 1 {
		ez = b + 17712
		goto cn
	}
	GM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349]))) = GM
	GN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[350]))) = GN
	Fn1523(m, b+19888, b+12736)
	a = m.M
	sW = m.ExcPending
	if sW != 0 {
		goto a
	}
	ez = b + 19888
cn:
	T = *(*float64)(unsafe.Add(a, uint32(ez)))
	if base.F64_lt(base.F64_abs(T), float64(9.223372036854776e+18)) == 0 {
		goto co
	}
	eB = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(T))
cp:
	if eB&131072 != 0 {
		goto cq
	}
	dA = float64(0)
cr:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = dA
	bk = *(*int32)(unsafe.Add(a, _consts[68]))
	agx = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*float64)(unsafe.Add(a, uint32(bk+base.I32_trunc_sat_f64_u(agx))+uint32(_consts[214]))) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = 2
	agy = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	sX = 2
	*(*uint8)(unsafe.Add(a, uint32(bk+base.I32_trunc_sat_f64_u(agy))+uint32(_consts[215]))) = uint8(sX)
	d = bk
	goto f
bZ:
	aj = *(*int32)(unsafe.Add(a, _consts[68]))
	q = aj + l1
	st = 2
	*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[215]))) = uint8(st)
	*(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[214]))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = 37
	oT = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = oT
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(q)+3600)))
	agt = *(*float64)(unsafe.Add(a, uint32(q)+3592))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = agt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = base.I64_extend_i32_u(bf) & 255
	if 1 < uint32((bf+-1)&255) {
		goto cs
	}
	oU = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	oV = float64(0)
	if base.F64_gt(oU, oV)|base.F64_lt(oU, oV) == 1 {
		goto aq
	}
x:
	cL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = cL
	FM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = FM
	if 1 < uint64(cL+-1) {
		goto ct
	}
	oZ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	o0 = float64(0)
	if base.F64_gt(oZ, o0)|base.F64_lt(oZ, o0) == 1 {
		goto ar
	}
	d = aj
	goto f
s:
	Fg = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351]))) = Fg
	Fh = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[352]))) = Fh
	Fn3806(m, b+19888, b+12928, 86568, 1581776)
	a = m.M
	sp = m.ExcPending
	if sp != 0 {
		goto a
	}
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = g2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = g2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = g1
	Fi = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[353]))) = Fi
	Fj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[354]))) = Fj
	Fn3806(m, b+19888, b+12912, 86568, 1581848)
	a = m.M
	sq = m.ExcPending
	if sq != 0 {
		goto a
	}
	cK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = cK
	Fk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = Fk
	oR = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	oS = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	if g3 != 1 {
		goto cu
	}
	if cK != 1 {
		goto c
	}
	if base.F64_eq(oR, oS) != 0 {
		goto v
	}
	goto c
b0:
	eo = base.I32_wrap_i64(cJ)
	ep = base.I32_wrap_i64(g0)
	if ep&-129 != 67 {
		goto cv
	}
	if eo&-129 == 67 {
		goto cw
	}
cv:
	if ep != eo {
		goto c
	}
	if base.I32_trunc_sat_f64_u(oP) == base.I32_trunc_sat_f64_u(oQ) {
		goto s
	}
	goto c
cw:
	Fc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[355]))) = Fc
	Fd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[356]))) = Fd
	Fe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[357]))) = Fe
	Ff = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[358]))) = Ff
	so = Fn3787(m, b+12960, b+12944)
	a = m.M
	if so == 0 {
		goto c
	}
	goto s
cu:
	eq = base.I32_wrap_i64(cK)
	er = base.I32_wrap_i64(g3)
	if er&-129 != 67 {
		goto cx
	}
	if eq&-129 == 67 {
		goto cy
	}
cx:
	if er != eq {
		goto c
	}
	if base.I32_trunc_sat_f64_u(oR) != base.I32_trunc_sat_f64_u(oS) {
		goto c
	}
	goto v
cy:
	Fl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[359]))) = Fl
	Fm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[360]))) = Fm
	Fn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[361]))) = Fn
	Fo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[362]))) = Fo
	sr = Fn3787(m, b+12896, b+12880)
	a = m.M
	if sr != 0 {
		goto v
	}
	goto c
aq:
	aO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = aO
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(q)+3600)))
	dv = *(*float64)(unsafe.Add(a, uint32(q)+3592))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = base.I64_extend_i32_u(bg) & 255
	if 1 < uint32((bg+-1)&255) {
		goto cz
	}
	oW = float64(0)
	if base.F64_gt(dv, oW)|base.F64_lt(dv, oW) != 1 {
		goto y
	}
as:
	sz = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if sz != 9 {
		goto cA
	}
	FB = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363]))) = FB
	FC = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364]))) = FC
	Fn1996(m, b+19888, b+12512)
	a = m.M
	sA = m.ExcPending
	if sA != 0 {
		goto a
	}
	FD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = FD
	FE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = FE
cB:
	FJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	if FJ == 1 {
		es = b + 17760
		goto cC
	}
	FK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[365]))) = FK
	FL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[366]))) = FL
	Fn1523(m, b+19888, b+12496)
	a = m.M
	sC = m.ExcPending
	if sC != 0 {
		goto a
	}
	es = b + 19888
cC:
	R = *(*float64)(unsafe.Add(a, uint32(es)))
	if base.F64_lt(base.F64_abs(R), float64(9.223372036854776e+18)) == 0 {
		goto cD
	}
	eu = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(R))
cE:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = base.F64_convert_i32_u(int32(uint32(eu)>>20) & 1)
	goto x
cs:
	if bf&255 == 0 {
		goto x
	}
	Fp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[367]))) = Fp
	Fq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[368]))) = Fq
	su = Fn3680(m, b+12640)
	a = m.M
	if su == 0 {
		goto x
	}
	goto aq
y:
	Ft = *(*int64)(unsafe.Add(a, _consts[369]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[370]))) = Ft
	Fu = *(*int64)(unsafe.Add(a, _consts[371]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[372]))) = Fu
	Fn3806(m, b+19872, b+12608, 84560, 1386080)
	a = m.M
	sw = m.ExcPending
	if sw != 0 {
		goto a
	}
	Fv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[373]))) = Fv
	Fw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[374]))) = Fw
	Fn3806(m, b+19856, b+12592, 84576, 1386152)
	a = m.M
	sx = m.ExcPending
	if sx != 0 {
		goto a
	}
	g4 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = g4
	g5 = 4685651540017414144
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = g5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[375]))) = g5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[376]))) = g4
	Fx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[377]))) = Fx
	Fy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[378]))) = Fy
	Fz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[379]))) = Fz
	FA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[380]))) = FA
	Fn2464(m, b+19840, b+12576, b+12560, b+12544)
	a = m.M
	sy = m.ExcPending
	if sy != 0 {
		goto a
	}
	goto as
cz:
	if bg&255 == 0 {
		goto y
	}
	Fr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[381]))) = Fr
	Fs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[382]))) = Fs
	sv = Fn3680(m, b+12624)
	a = m.M
	if sv != 0 {
		goto as
	}
	goto y
cA:
	FF = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[383]))) = FF
	FG = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[384]))) = FG
	Fn3806(m, b+19888, b+12528, 48512, 1606040)
	a = m.M
	sB = m.ExcPending
	if sB != 0 {
		goto a
	}
	FH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = FH
	FI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = FI
	goto cB
cD:
	if 9218868437227405311 < base.I64_reinterpret_f64(R)&9223372036854775807 {
		et = 0
		goto cF
	}
	oX = float64(4.294967296e+09)
	dw = base.F64_copysign(base.F64_sub(R, base.F64_mul(base.F64_trunc(base.F64_mul(R, float64(2.3283064365386963e-10))), oX)), R)
	if base.F64_lt(dw, float64(0)) != 0 {
		goto cG
	}
	oY = dw
cH:
	et = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(oY))
cF:
	eu = et
	goto cE
cG:
	oY = base.F64_add(dw, oX)
	goto cH
ar:
	FP = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[385]))) = FP
	FQ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[386]))) = FQ
	Fn3806(m, b+19888, b+12464, 46744, 1606112)
	a = m.M
	sE = m.ExcPending
	if sE != 0 {
		goto a
	}
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = g7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = g7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = g6
	aP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = aP
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(q)+3600)))
	dx = *(*float64)(unsafe.Add(a, uint32(q)+3592))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = base.I64_extend_i32_u(bh) & 255
	if 1 < uint32((bh+-1)&255) {
		goto cI
	}
	o1 = float64(0)
	if base.F64_gt(dx, o1)|base.F64_lt(dx, o1) != 1 {
		goto z
	}
at:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = oT
	ha = int64(*(*uint8)(unsafe.Add(a, uint32(q)+3488)))
	agu = *(*float64)(unsafe.Add(a, uint32(q)+3480))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = agu
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = ha
	F1 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[387]))) = F1
	F2 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[388]))) = F2
	F3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[389]))) = F3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[390]))) = ha
	F4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[391]))) = F4
	F5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[392]))) = F5
	Fn408(m, b+19888, l1, b+12352, b+12336, b+12320)
	a = m.M
	sJ = m.ExcPending
	if sJ != 0 {
		goto a
	}
	d = aj
	goto f
ct:
	if cL == 0 {
		d = aj
		goto f
	}
	FN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[393]))) = FN
	FO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[394]))) = FO
	sD = Fn3680(m, b+12480)
	a = m.M
	if sD == 0 {
		d = aj
		goto f
	}
	goto ar
z:
	FT = *(*int64)(unsafe.Add(a, _consts[369]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[395]))) = FT
	FU = *(*int64)(unsafe.Add(a, _consts[371]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[396]))) = FU
	Fn3806(m, b+19872, b+12432, 84560, 1386080)
	a = m.M
	sG = m.ExcPending
	if sG != 0 {
		goto a
	}
	FV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[397]))) = FV
	FW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[398]))) = FW
	Fn3806(m, b+19856, b+12416, 84576, 1386152)
	a = m.M
	sH = m.ExcPending
	if sH != 0 {
		goto a
	}
	g8 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = g8
	g9 = 4685651540017414144
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = g9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[399]))) = g9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[400]))) = g8
	FX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[401]))) = FX
	FY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[402]))) = FY
	FZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[403]))) = FZ
	F0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[404]))) = F0
	Fn2464(m, b+19840, b+12400, b+12384, b+12368)
	a = m.M
	sI = m.ExcPending
	if sI != 0 {
		goto a
	}
	goto at
cI:
	if bh&255 == 0 {
		goto z
	}
	FR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[405]))) = FR
	FS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[406]))) = FS
	sF = Fn3680(m, b+12448)
	a = m.M
	if sF != 0 {
		goto at
	}
	goto z
w:
	sM = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if sM != 9 {
		goto cJ
	}
	Gc = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[407]))) = Gc
	Gd = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[408]))) = Gd
	Fn1996(m, b+19888, b+12800)
	a = m.M
	sN = m.ExcPending
	if sN != 0 {
		goto a
	}
	Ge = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = Ge
	Gf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = Gf
cK:
	Gk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	if Gk == 1 {
		ev = b + 17728
		goto cL
	}
	Gl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[409]))) = Gl
	Gm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[410]))) = Gm
	Fn1523(m, b+19888, b+12784)
	a = m.M
	sP = m.ExcPending
	if sP != 0 {
		goto a
	}
	ev = b + 19888
cL:
	S = *(*float64)(unsafe.Add(a, uint32(ev)))
	if base.F64_lt(base.F64_abs(S), float64(9.223372036854776e+18)) == 0 {
		goto cM
	}
	ex = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(S))
cN:
	if ex&128 != 0 {
		goto ap
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = base.F64_convert_i32_u(l1)
	ey = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int64)(unsafe.Add(a, uint32(ey+l1)+uint32(_consts[214]))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = 37
	agv = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	sQ = 2
	*(*uint8)(unsafe.Add(a, uint32(ey+base.I32_trunc_sat_f64_u(agv))+uint32(_consts[215]))) = uint8(sQ)
	Gn = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[411]))) = Gn
	Go = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[412]))) = Go
	Gp = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[413]))) = Gp
	Gq = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[414]))) = Gq
	Gr = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[415]))) = Gr
	Gs = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[416]))) = Gs
	Fn27(m, b+19888, l1, b+12720, b+12704, b+12688)
	a = m.M
	sR = m.ExcPending
	if sR != 0 {
		goto a
	}
	Gt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = Gt
	Gu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = Gu
	sS = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if sS == 0 {
		goto cO
	}
	Gv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[417]))) = Gv
	Gw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[418]))) = Gw
	Gx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[419]))) = Gx
	Gy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[420]))) = Gy
	bi = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[417])))
	if bi < 6 {
		goto au
	}
	if bi&2147483519 == 67 {
		goto au
	}
	agw = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[418])))
	if base.B2i32(bi != 7)|base.B2i32(base.I32_trunc_sat_f64_u(agw) != 0) != 0 {
		bj = b + 12672
		goto cP
	}
au:
	bj = b + 12656
cP:
	Gz = *(*int64)(unsafe.Add(a, uint32(bj)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Gz
	GA = *(*int64)(unsafe.Add(a, uint32(bj)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = GA
	goto b
ck:
	if hb == 0 {
		goto w
	}
	Ga = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[421]))) = Ga
	Gb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[422]))) = Gb
	sL = Fn3680(m, b+12832)
	a = m.M
	if sL != 0 {
		goto ap
	}
	goto w
cJ:
	Gg = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[423]))) = Gg
	Gh = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[424]))) = Gh
	Fn3806(m, b+19888, b+12816, 48512, 1582064)
	a = m.M
	sO = m.ExcPending
	if sO != 0 {
		goto a
	}
	Gi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = Gi
	Gj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = Gj
	goto cK
cM:
	if 9218868437227405311 < base.I64_reinterpret_f64(S)&9223372036854775807 {
		ew = 0
		goto cQ
	}
	o4 = float64(4.294967296e+09)
	dy = base.F64_copysign(base.F64_sub(S, base.F64_mul(base.F64_trunc(base.F64_mul(S, float64(2.3283064365386963e-10))), o4)), S)
	if base.F64_lt(dy, float64(0)) != 0 {
		goto cR
	}
	o5 = dy
cS:
	ew = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(o5))
cQ:
	ex = ew
	goto cN
cR:
	o5 = base.F64_add(dy, o4)
	goto cS
cO:
	GB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = GB
	GC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = GC
	goto b
cl:
	GH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[425]))) = GH
	GI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[426]))) = GI
	Fn3806(m, b+19888, b+12768, 48512, 1605968)
	a = m.M
	sV = m.ExcPending
	if sV != 0 {
		goto a
	}
	GJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = GJ
	GK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = GK
	goto cm
co:
	if 9218868437227405311 < base.I64_reinterpret_f64(T)&9223372036854775807 {
		eA = 0
		goto cT
	}
	o6 = float64(4.294967296e+09)
	dz = base.F64_copysign(base.F64_sub(T, base.F64_mul(base.F64_trunc(base.F64_mul(T, float64(2.3283064365386963e-10))), o6)), T)
	if base.F64_lt(dz, float64(0)) != 0 {
		goto cU
	}
	o7 = dz
cV:
	eA = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(o7))
cT:
	eB = eA
	goto cp
cU:
	o7 = base.F64_add(dz, o6)
	goto cV
cq:
	dA = float64(1)
	goto cr
cW:
	Fn3694(m, 42, 85048)
	a = m.M
	z0 = m.ExcPending
	if z0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	zZ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if zZ == 0 {
		goto cX
	}
	acM = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = acM
	acN = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = acN
	acO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = acO
	acP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = acP
	cl = b + 16
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+8))
	if cm < 6 {
		goto av
	}
	if cm&2147483519 == 67 {
		goto av
	}
	ahJ = *(*float64)(unsafe.Add(a, uint32(cl)))
	if base.B2i32(cm != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ahJ) != 0) != 0 {
		cn = cl
		goto cY
	}
av:
	cn = b
cY:
	acQ = *(*int64)(unsafe.Add(a, uint32(cn)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = acQ
	acR = *(*int64)(unsafe.Add(a, uint32(cn)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = acR
	goto b
A:
	zV = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if zV == 0 {
		goto cW
	}
	nI = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[427]))) = nI
	nJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[428]))) = nJ
	acu = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	acv = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = nJ
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = nI
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = acv
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = acu
	Fn1559(m, b+19888, b+160, 86328, b+144, 1632824, 1)
	a = m.M
	zW = m.ExcPending
	if zW != 0 {
		goto a
	}
	acw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = acw
	acx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = acx
	acy = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = acy
	acz = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = acz
	acA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = acA
	acB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = acB
	Fn363(m, b+19888, l1, b+128, b+112)
	a = m.M
	zX = m.ExcPending
	if zX != 0 {
		goto a
	}
	nK = 7
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = nK
	nL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = nL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429]))) = nK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[430]))) = nL
	acC = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = acC
	acD = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = acD
	acE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = acE
	acF = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = acF
	acG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = acG
	acH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = acH
	acI = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = acI
	acJ = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = acJ
	Fn439(m, b+19888, l1, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	zY = m.ExcPending
	if zY != 0 {
		goto a
	}
	acK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = acK
	nM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(l5))) = nM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = nM
	acL = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = acL
	goto g
cZ:
	Fn3694(m, 42, 85048)
	a = m.M
	zU = m.ExcPending
	if zU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c0:
	Fn3694(m, 42, 85048)
	a = m.M
	zT = m.ExcPending
	if zT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = 195
	de = 0
	*(*int64)(unsafe.Add(a, uint32(l5))) = de
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[431]))) = de
	ns = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432]))) = ns
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ns
	abG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = abG
	abH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = abH
	f4 = Fn3804(m, b+800, b+784)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = 2
	if f4 != 0 {
		goto c1
	}
	qr = float64(1)
c2:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = qr
	if f4 != 0 {
		goto c3
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if ci != 33 {
		goto c4
	}
	abI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = abI
	abJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = abJ
	Fn1896(m, b+16400, b+768)
	a = m.M
	abK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[433])))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = abK
	abL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434])))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = abL
	zC = Fn3786(m, b+752, 26712, 6)
	a = m.M
	qs = base.F64_convert_i32_s(zC)
c5:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = qs
	nt = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = nt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = nt
	abM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = abM
c3:
	df = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = df
	abN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = abN
	if 1 < uint64(df+-1) {
		goto c6
	}
	qt = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	qu = float64(0)
	if base.F64_gt(qt, qu)|base.F64_lt(qt, qu) == 1 {
		goto aw
	}
B:
	dg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = dg
	abT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = abT
	if 1 < uint64(dg+-1) {
		goto c7
	}
	qv = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	qw = float64(0)
	if base.F64_gt(qv, qw)|base.F64_lt(qv, qw) == 1 {
		goto ax
	}
C:
	zH = 0
	zI = *(*int32)(unsafe.Add(a, _consts[435]))
	f5 = Fn3674(m, zH, 6)
	a = m.M
	zJ = *(*int32)(unsafe.Add(a, _consts[68]))
	f6 = f5 + zJ
	*(*int32)(unsafe.Add(a, uint32(f6)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(f6))) = zI + 231
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = base.F64_convert_i32_u(f5)
	nx = 6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = nx
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[436]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[437]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[438]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[439]))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = nx
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = B
	abW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = abW
	abX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = abX
	abY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = abY
	Fn355(m, b+19888, b+656, l1, b+640, b+624, b+608)
	a = m.M
	zK = m.ExcPending
	if zK != 0 {
		goto a
	}
	dh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = dh
	abZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = abZ
	if 1 < uint64(dh+-1) {
		goto c8
	}
	qx = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	qy = float64(0)
	if base.F64_gt(qx, qy)|base.F64_lt(qx, qy) != 1 {
		goto D
	}
ay:
	ny = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = ny
	ab4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(l6))) = ab4
	cj = base.I32_wrap_i64(ny)
	if cj < 6 {
		goto E
	}
	ahF = *(*float64)(unsafe.Add(a, uint32(l6)))
	if base.B2i32(cj == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ahF) == 0) != 0 {
		goto E
	}
	if cj|128 == 195 {
		goto E
	}
	nz = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[440]))) = nz
	nA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[441]))) = nA
	ab5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ab5
	ab6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ab6
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = nz
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = nA
	Fn1765(m, b+19888, b+576, b+560)
	a = m.M
	zM = m.ExcPending
	if zM != 0 {
		goto a
	}
	ab7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ab7
	ab8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ab8
E:
	nB = 4687014109802135552
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[442]))) = nB
	nC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[443]))) = nC
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = nB
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = nC
	ab9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ab9
	aca = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aca
	Fn1710(m, b+19888, b+544, b+528)
	a = m.M
	zN = m.ExcPending
	if zN != 0 {
		goto a
	}
	nD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = nD
	acb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = acb
	ck = base.I32_wrap_i64(nD)
	if ck < 6 {
		goto F
	}
	ahG = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	if base.B2i32(ck == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ahG) == 0) != 0 {
		goto F
	}
	if ck|128 == 195 {
		goto F
	}
	nE = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[444]))) = nE
	nF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[445]))) = nF
	acc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = acc
	acd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = acd
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = nE
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = nF
	Fn1765(m, b+19888, b+512, b+496)
	a = m.M
	zO = m.ExcPending
	if zO != 0 {
		goto a
	}
	ace = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ace
	acf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = acf
c9:
	nG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[446]))) = nG
	aci = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aci
	acj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = acj
	nH = 4687016583703298048
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[447]))) = nH
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = nH
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = nG
	Fn1710(m, b+17648, b+480, b+464)
	a = m.M
	zP = m.ExcPending
	if zP != 0 {
		goto a
	}
	ack = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	if ack != 1 {
		goto az
	}
	acl = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if acl != 1 {
		goto az
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = 1
	ahH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	ahI = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = base.F64_add(ahH, ahI)
da:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[448]))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[449]))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[450]))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[451]))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[452]))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[453]))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = n
	acq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = acq
	acr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = acr
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = n
	Fn1509(m, b+16272, b+416, b+400, b+384, b+368)
	a = m.M
	zR = m.ExcPending
	if zR != 0 {
		goto a
	}
	acs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[454])))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = acs
	act = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[455])))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = act
	Fn3692(m, b+352)
	a = m.M
	zS = m.ExcPending
	if zS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	aaO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = aaO
	aaP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = aaP
	Fn3806(m, b+19888, b+1248, 86176, 1635632)
	a = m.M
	zl = m.ExcPending
	if zl != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = a4
	nd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = nd
	dW = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = dW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = nd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = 37
	dX = *(*float64)(unsafe.Add(a, uint32(r)+424))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(r)+432)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = base.I64_extend_i32_u(aI)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = dX
	qo = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	if a4 != 1 {
		goto db
	}
	if aI != 1 {
		goto h
	}
	if base.F64_ne(qo, dX) != 0 {
		goto h
	}
aA:
	zn = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if zn == 0 {
		goto dc
	}
	ne = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[456]))) = ne
	nf = 4622382067542392832
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[457]))) = nf
	aaU = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	aaV = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = nf
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ne
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = aaV
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = aaU
	Fn1559(m, b+19888, b+1200, 86328, b+1184, 1635704, 1)
	a = m.M
	zo = m.ExcPending
	if zo != 0 {
		goto a
	}
	aaW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aaW
	aaX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = aaX
	ng = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ng
	nh = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = nh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[458]))) = ng
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[459]))) = nh
	aaY = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = aaY
	aaZ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aaZ
	aa0 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = aa0
	aa1 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = aa1
	aa2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = aa2
	aa3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = aa3
	aa4 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aa4
	aa5 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = aa5
	Fn435(m, b+19888, l1, b+1168, b+1152, b+1136, b+1120, b+1104)
	a = m.M
	zp = m.ExcPending
	if zp != 0 {
		goto a
	}
	aa6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = aa6
	aa7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(l5))) = aa7
	goto g
dd:
	Fn3694(m, 42, 85048)
	a = m.M
	zk = m.ExcPending
	if zk != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	aaI = *(*int64)(unsafe.Add(a, uint32(cf)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aaI
	aaJ = *(*int64)(unsafe.Add(a, uint32(cf)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aaJ
	zj = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if zj == 0 {
		goto de
	}
	nb = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[460]))) = nb
	nc = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[461]))) = nc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[462]))) = nc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[463]))) = nb
	aaK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[464]))) = aaK
	aaL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[465]))) = aaL
	cg = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[463])))
	if cg < 6 {
		goto aC
	}
	if cg&2147483519 == 67 {
		goto aC
	}
	ahD = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[462])))
	if base.B2i32(cg != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ahD) != 0) != 0 {
		ch = b + 11680
		goto df
	}
aC:
	ch = b + 11664
df:
	aaM = *(*int64)(unsafe.Add(a, uint32(ch)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aaM
	aaN = *(*int64)(unsafe.Add(a, uint32(ch)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aaN
	goto b
m:
	aaG = *(*int64)(unsafe.Add(a, uint32(ao)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aaG
	aaH = *(*int64)(unsafe.Add(a, uint32(ao)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aaH
	cf = b + 17696
	goto aB
H:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = 37
	ql = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ql
	aH = d + l1
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+3600)))
	ahB = *(*float64)(unsafe.Add(a, uint32(aH)+3592))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ahB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = base.I64_extend_i32_u(ce) & 255
	if 1 < uint32((ce+-1)&255) {
		goto dg
	}
	qm = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	qn = float64(0)
	if base.F64_gt(qm, qn)|base.F64_lt(qm, qn) != 1 {
		goto I
	}
	ao = b + 17664
	goto m
n:
	ZF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = ZF
	ZG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ZG
	ZH = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ZH
	ZI = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ZI
	ZJ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[466]))) = ZJ
	ZK = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[467]))) = ZK
	Fn3806(m, b+19888, b+11040, 150192, 1650896)
	a = m.M
	y0 = m.ExcPending
	if y0 != 0 {
		goto a
	}
	mU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = mU
	mV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = mV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[468]))) = mV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[469]))) = mU
	Fn3806(m, b+19888, b+11024, 90728, 1650968)
	a = m.M
	y1 = m.ExcPending
	if y1 != 0 {
		goto a
	}
	mW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = mW
	mX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = mX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[470]))) = mW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[471]))) = mX
	ZL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[472]))) = ZL
	ZM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[473]))) = ZM
	ZN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[474]))) = ZN
	ZO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[475]))) = ZO
	ZP = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[476]))) = ZP
	ZQ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[477]))) = ZQ
	Fn434(m, b+19888, l1, b+11008, b+10992, b+10976, b+10960)
	a = m.M
	y2 = m.ExcPending
	if y2 != 0 {
		goto a
	}
	ZR = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[478]))) = ZR
	ZS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[479]))) = ZS
	ZT = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[480]))) = ZT
	ZU = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[481]))) = ZU
	Fn1071(m, b+19888, b+10944, b+10928)
	a = m.M
	y3 = m.ExcPending
	if y3 != 0 {
		goto a
	}
	mY = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[482]))) = mY
	mZ = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[483]))) = mZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[484]))) = mY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[485]))) = mZ
	ZV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[486]))) = ZV
	ZW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[487]))) = ZW
	fX = Fn3804(m, b+10912, b+10896)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = base.F64_convert_i32_s(fX)
	if fX == 0 {
		goto dh
	}
	y4 = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if y4 == 0 {
		goto di
	}
	m0 = 4676900252094038016
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[488]))) = m0
	m1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[489]))) = m1
	ZX = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[490]))) = ZX
	ZY = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[491]))) = ZY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[492]))) = m0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[493]))) = m1
	Fn1777(m, b+19888, b+10880, b+10864, -1554927784)
	a = m.M
	y5 = m.ExcPending
	if y5 != 0 {
		goto a
	}
	m2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = m2
	ZZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = ZZ
	if m2 == 1 {
		fY = b + 17328
		goto dj
	}
	Z0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[494]))) = Z0
	Z1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[495]))) = Z1
	Fn1523(m, b+19872, b+10848)
	a = m.M
	y6 = m.ExcPending
	if y6 != 0 {
		goto a
	}
	fY = b + 19872
dj:
	af = *(*float64)(unsafe.Add(a, uint32(fY)))
	if base.F64_lt(base.F64_abs(af), float64(9.223372036854776e+18)) == 0 {
		goto dk
	}
	f0 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(af))
dl:
	m3 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[496]))) = m3
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[497]))) = base.F64_convert_i32_s(f0 | 4194304)
	Z2 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[498]))) = Z2
	Z3 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[499]))) = Z3
	Z4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[497])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[500]))) = Z4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[501]))) = m3
	Fn1559(m, b+19888, b+10832, 48512, b+10816, 1651040, 1)
	a = m.M
	y7 = m.ExcPending
	if y7 != 0 {
		goto a
	}
	m4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = m4
	m5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = m5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = m5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = m4
dh:
	Z5 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = Z5
	Z6 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = Z6
	Fn3806(m, b+19888, b+10800, 146088, 1651112)
	a = m.M
	y8 = m.ExcPending
	if y8 != 0 {
		goto a
	}
	Z7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = Z7
	Z8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = Z8
	y9 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y9 == 0 {
		goto dm
	}
	Z9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = Z9
	aaa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = aaa
	aab = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = aab
	aac = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = aac
	cc = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[504])))
	if cc < 6 {
		goto aD
	}
	if cc&2147483519 == 67 {
		goto aD
	}
	ahA = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[505])))
	if base.B2i32(cc != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ahA) != 0) != 0 {
		cd = b + 10784
		goto dn
	}
aD:
	cd = b + 10768
dn:
	aad = *(*int64)(unsafe.Add(a, uint32(cd)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aad
	aae = *(*int64)(unsafe.Add(a, uint32(cd)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aae
	goto b
J:
	mS = *(*int64)(unsafe.Add(a, uint32(aG)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = mS
	mT = *(*int64)(unsafe.Add(a, uint32(aG)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = mT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = mT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = mS
	goto n
aE:
	Fn3723(m, l1)
	a = m.M
	aG = fW
	goto J
K:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = C
	*(*uint8)(unsafe.Add(a, uint32(f)+3760)) = uint8(al)
	*(*float64)(unsafe.Add(a, uint32(f)+3752)) = dD
	fV = b + 17552
	if uint32(al&255) < 3 {
		aG = fV
		goto J
	}
	fW = fV
	goto aE
do:
	Fn3694(m, 42, 85048)
	a = m.M
	yZ = m.ExcPending
	if yZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dp:
	Fn3694(m, 42, 85048)
	a = m.M
	yY = m.ExcPending
	if yY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Y2 = *(*int64)(unsafe.Add(a, uint32(L)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = Y2
	Y3 = *(*int64)(unsafe.Add(a, uint32(L)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = Y3
	Y4 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = Y4
	Y5 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = Y5
	Fn3806(m, b+19888, b+9680, 149152, 1654856)
	a = m.M
	yR = m.ExcPending
	if yR != 0 {
		goto a
	}
	mK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = mK
	mL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = mL
	mM = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = mM
	mN = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[511]))) = mN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[512]))) = mM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[513]))) = mN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[514]))) = mL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[515]))) = mK
	fU = Fn3804(m, b+9664, b+9648)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = 2
	if fU != 0 {
		goto dq
	}
	qh = float64(1)
dr:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = qh
	if fU != 0 {
		goto ds
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = 37
	qi = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = qi
	a2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[516]))) = a2
	a3 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[517]))) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[518]))) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[519]))) = a2
	aF = d + l1
	mO = int64(*(*uint8)(unsafe.Add(a, uint32(aF)+uint32(_consts[520]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = mO
	ahx = *(*float64)(unsafe.Add(a, uint32(aF)+uint32(_consts[521])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = ahx
	Y6 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[522]))) = Y6
	Y7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[523]))) = Y7
	Y8 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[524]))) = Y8
	Y9 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[525]))) = Y9
	Za = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[526]))) = Za
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[527]))) = mO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[528]))) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[529]))) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[530]))) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[531]))) = a2
	Zb = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[532]))) = Zb
	Zc = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[533]))) = Zc
	Fn1333(m, b+17552, l1, b+9632, b+9616, b+9600, b+9584, b+9568, b+9552)
	a = m.M
	yS = m.ExcPending
	if yS != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = qi
	mP = int64(*(*uint8)(unsafe.Add(a, uint32(aF)+656)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = mP
	ahy = *(*float64)(unsafe.Add(a, uint32(aF)+648))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ahy
	if mP == 0 {
		goto do
	}
	Zd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[534]))) = Zd
	Ze = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[535]))) = Ze
	Zf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[536]))) = Zf
	Zg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[537]))) = Zg
	Fn1559(m, b+19888, b+9536, 90768, b+9520, 1655360, 1)
	a = m.M
	yT = m.ExcPending
	if yT != 0 {
		goto a
	}
	mQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = mQ
	mR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = mR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = mR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = mQ
ds:
	Zh = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[538]))) = Zh
	Zi = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[539]))) = Zi
	Zj = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[540]))) = Zj
	Zk = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[541]))) = Zk
	Fn1071(m, b+19888, b+9504, b+9488)
	a = m.M
	yU = m.ExcPending
	if yU != 0 {
		goto a
	}
	Zl = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = Zl
	Zm = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = Zm
	Zn = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = Zn
	Zo = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[545]))) = Zo
	Zp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[546]))) = Zp
	Zq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[547]))) = Zq
	Zr = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[548]))) = Zr
	Zs = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[549]))) = Zs
	Fn434(m, b+19888, l1, b+9472, b+9456, b+9440, b+9424)
	a = m.M
	yV = m.ExcPending
	if yV != 0 {
		goto a
	}
	Zt = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[550]))) = Zt
	Zu = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[551]))) = Zu
	Fn3806(m, b+19888, b+9408, 146088, 1655432)
	a = m.M
	yW = m.ExcPending
	if yW != 0 {
		goto a
	}
	Zv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = Zv
	Zw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = Zw
	yX = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if yX == 0 {
		goto dt
	}
	Zx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[552]))) = Zx
	Zy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[553]))) = Zy
	Zz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[554]))) = Zz
	ZA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[555]))) = ZA
	ca = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[552])))
	if ca < 6 {
		goto aF
	}
	if ca&2147483519 == 67 {
		goto aF
	}
	ahz = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[553])))
	if base.B2i32(ca != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ahz) != 0) != 0 {
		cb = b + 9392
		goto du
	}
aF:
	cb = b + 9376
du:
	ZB = *(*int64)(unsafe.Add(a, uint32(cb)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ZB
	ZC = *(*int64)(unsafe.Add(a, uint32(cb)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ZC
	goto b
L:
	mD = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[556]))) = mD
	mE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[557]))) = mE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[558]))) = mE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[559]))) = mD
	YJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[560]))) = YJ
	YK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[561]))) = YK
	fP = Fn3804(m, b+9840, b+9824)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = 2
	if fP != 0 {
		goto dv
	}
	qc = float64(1)
dw:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = qc
	if fP != 0 {
		goto dx
	}
	YL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[562]))) = YL
	YM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[563]))) = YM
	YN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[564]))) = YN
	YO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[565]))) = YO
	Fn920(m, b+19888, b+9808, b+9792)
	a = m.M
	yL = m.ExcPending
	if yL != 0 {
		goto a
	}
	YP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = YP
	YQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = YQ
dx:
	dd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = dd
	YR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = YR
	if 1 < uint64(dd+-1) {
		goto dy
	}
	qd = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	qe = float64(0)
	if base.F64_gt(qd, qe)|base.F64_lt(qd, qe) == 1 {
		goto aG
	}
	L = b + 17632
	goto i
dz:
	Fn3694(m, 42, 85048)
	a = m.M
	yK = m.ExcPending
	if yK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dA:
	Fn3694(m, 42, 85048)
	a = m.M
	yJ = m.ExcPending
	if yJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dB:
	Fn3694(m, 42, 85048)
	a = m.M
	yI = m.ExcPending
	if yI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dC:
	Fn3694(m, 42, 85048)
	a = m.M
	yH = m.ExcPending
	if yH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dD:
	Fn3694(m, 42, 85048)
	a = m.M
	yG = m.ExcPending
	if yG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dE:
	Fn3694(m, 42, 85048)
	a = m.M
	yF = m.ExcPending
	if yF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dF:
	Fn3694(m, 42, 85048)
	a = m.M
	yE = m.ExcPending
	if yE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dG:
	Fn3694(m, 42, 85048)
	a = m.M
	yD = m.ExcPending
	if yD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dH:
	Fn3694(m, 42, 85048)
	a = m.M
	yC = m.ExcPending
	if yC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dI:
	Fn3694(m, 42, 85048)
	a = m.M
	yB = m.ExcPending
	if yB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dJ:
	Fn3694(m, 42, 85048)
	a = m.M
	yA = m.ExcPending
	if yA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dK:
	Fn3694(m, 42, 85048)
	a = m.M
	yz = m.ExcPending
	if yz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dL:
	Fn3694(m, 42, 85048)
	a = m.M
	yy = m.ExcPending
	if yy != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dM:
	Fn3694(m, 42, 85048)
	a = m.M
	yx = m.ExcPending
	if yx != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dN:
	Fn3694(m, 42, 85048)
	a = m.M
	yw = m.ExcPending
	if yw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dO:
	Fn3694(m, 42, 85048)
	a = m.M
	yv = m.ExcPending
	if yv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dP:
	Fn3694(m, 42, 85048)
	a = m.M
	yu = m.ExcPending
	if yu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dQ:
	Fn3694(m, 42, 85048)
	a = m.M
	yt = m.ExcPending
	if yt != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dR:
	Fn3694(m, 42, 85048)
	a = m.M
	ys = m.ExcPending
	if ys != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dS:
	Fn3694(m, 42, 85048)
	a = m.M
	yr = m.ExcPending
	if yr != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dT:
	Fn3694(m, 42, 85048)
	a = m.M
	yq = m.ExcPending
	if yq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dU:
	Fn3694(m, 42, 85048)
	a = m.M
	yp = m.ExcPending
	if yp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dV:
	Fn3694(m, 42, 85048)
	a = m.M
	yo = m.ExcPending
	if yo != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b1:
	Fn3694(m, 42, 85048)
	a = m.M
	yn = m.ExcPending
	if yn != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dW:
	Yn = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = Yn
	Yo = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = Yo
	Fn3806(m, b+19888, b+3616, 86328, 1664792)
	a = m.M
	yg = m.ExcPending
	if yg != 0 {
		goto a
	}
	mr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = mr
	Yp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = Yp
	b8 = base.I32_wrap_i64(mr)
	if b8 < 6 {
		goto M
	}
	ahv = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	if base.B2i32(b8 == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ahv) == 0) != 0 {
		goto M
	}
	if b8|128 == 195 {
		goto M
	}
	ms = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[566]))) = ms
	mt = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[567]))) = mt
	Yq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = Yq
	Yr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = Yr
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = ms
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = mt
	Fn1765(m, b+19888, b+3600, b+3584)
	a = m.M
	yh = m.ExcPending
	if yh != 0 {
		goto a
	}
	Ys = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = Ys
	Yt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = Yt
dX:
	mu = 4686670512418455552
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[568]))) = mu
	mv = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[569]))) = mv
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = mu
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = mv
	Yw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = Yw
	Yx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = Yx
	Fn1710(m, b+19888, b+3568, b+3552)
	a = m.M
	yi = m.ExcPending
	if yi != 0 {
		goto a
	}
	mw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = mw
	Yy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Yy
	b9 = base.I32_wrap_i64(mw)
	if b9 < 6 {
		goto N
	}
	ahw = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	if base.B2i32(b9 == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ahw) == 0) != 0 {
		goto N
	}
	if b9|128 == 195 {
		goto N
	}
	mx = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[570]))) = mx
	my = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[571]))) = my
	Yz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = Yz
	YA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = YA
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = mx
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = my
	Fn1765(m, b+19888, b+3536, b+3520)
	a = m.M
	yj = m.ExcPending
	if yj != 0 {
		goto a
	}
	YB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = YB
	YC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = YC
dY:
	mz = 4686671611930083328
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[572]))) = mz
	mA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = mA
	YF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = YF
	YG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = YG
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = mz
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = mA
	Fn1710(m, b+19888, b+3504, b+3488)
	a = m.M
	yk = m.ExcPending
	if yk != 0 {
		goto a
	}
	mB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = mB
	mC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = mC
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[575]))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[576]))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[579]))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = mB
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = mC
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = l
	Fn1509(m, b+14640, b+3472, b+3456, b+3440, b+3424)
	a = m.M
	yl = m.ExcPending
	if yl != 0 {
		goto a
	}
	YH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[580])))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = YH
	YI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[581])))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = YI
	Fn3692(m, b+3408)
	a = m.M
	ym = m.ExcPending
	if ym != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dZ:
	WD = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = WD
	WE = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = WE
	Fn3806(m, b+19888, b+4688, 147208, 1663496)
	a = m.M
	xC = m.ExcPending
	if xC != 0 {
		goto a
	}
	lz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = lz
	lA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = lA
	lB = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[584]))) = lB
	lC = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[585]))) = lC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[586]))) = lB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[587]))) = lC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[588]))) = lA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[589]))) = lz
	fC = Fn3804(m, b+4672, b+4656)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = base.F64_convert_i32_s(fC)
	if fC == 0 {
		goto d0
	}
	WF = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = WF
	WG = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = WG
	fD = 4
	Fn1511(m, b+19888, fD)
	a = m.M
	WH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = WH
	WI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = WI
	ahp = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	D = d + base.I32_trunc_sat_f64_u(ahp)
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = 117901063
	a0 = 0
	*(*int64)(unsafe.Add(a, uint32(D)+32)) = a0
	*(*int64)(unsafe.Add(a, uint32(D)+24)) = a0
	*(*int64)(unsafe.Add(a, uint32(D)+40)) = a0
	*(*int64)(unsafe.Add(a, uint32(D)+48)) = a0
	*(*uint16)(unsafe.Add(a, uint32(D))) = uint16(fD)
	fE = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[590])))
	if fE != 0 {
		goto d1
	}
	xD = Fn3774(m, 228696)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[591]))) = base.F64_convert_i32_u(xD)
	lD = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[592]))) = lD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[593]))) = lD
	WJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[594]))) = WJ
	WK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[595]))) = WK
	WL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[591])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[596]))) = WL
	Fn2020(m, b+19888, b+4640, 1086704, b+4624)
	a = m.M
	xE = m.ExcPending
	if xE != 0 {
		goto a
	}
d2:
	xF = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	if xF == 0 {
		goto dB
	}
	WM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[597]))) = WM
	WN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[598]))) = WN
	WO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[599]))) = WO
	WP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[600]))) = WP
	Fn1559(m, b+19888, b+4608, 147208, b+4592, 1663568, 1)
	a = m.M
	xG = m.ExcPending
	if xG != 0 {
		goto a
	}
	lE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = lE
	lF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = lF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = lF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = lE
d0:
	WQ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[601]))) = WQ
	WR = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[602]))) = WR
	Fn3806(m, b+19888, b+4576, 150192, 1663640)
	a = m.M
	xH = m.ExcPending
	if xH != 0 {
		goto a
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[603]))) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[604]))) = c7
	Fn3806(m, b+19888, b+4560, 368, 1663712)
	a = m.M
	xI = m.ExcPending
	if xI != 0 {
		goto a
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = c9
	WS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = WS
	if c9 == 0 {
		goto O
	}
	if c9 != 7 {
		goto d3
	}
	ahq = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	if base.I32_trunc_sat_f64_u(ahq) == 0 {
		goto O
	}
d3:
	WT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[605]))) = WT
	WU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[606]))) = WU
	Fn3806(m, b+19888, b+4544, 368, 1663784)
	a = m.M
	xJ = m.ExcPending
	if xJ != 0 {
		goto a
	}
	lG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = lG
	lH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = lH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[607]))) = lH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[608]))) = lG
	xK = Fn3786(m, b+4528, 162216, 4)
	a = m.M
	if xK != 0 {
		goto O
	}
	xL = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if xL == 0 {
		goto dA
	}
	lI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[609]))) = lI
	lJ = 4676900252094038016
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[610]))) = lJ
	WV = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[611]))) = WV
	WW = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[612]))) = WW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[613]))) = lJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[614]))) = lI
	Fn1777(m, b+17312, b+4512, b+4496, -1554927784)
	a = m.M
	xM = m.ExcPending
	if xM != 0 {
		goto a
	}
	lK = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[615]))) = lK
	lL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[616]))) = lL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[617]))) = lL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[618]))) = lK
	WX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[619]))) = WX
	WY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[620]))) = WY
	xN = Fn3804(m, b+4480, b+4464)
	a = m.M
	WZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	if WZ == 1 {
		fF = b + 17312
		goto d4
	}
	W0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[621]))) = W0
	W1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[622]))) = W1
	Fn1523(m, b+19872, b+4448)
	a = m.M
	xO = m.ExcPending
	if xO != 0 {
		goto a
	}
	fF = b + 19872
d4:
	if xN != 0 {
		goto d5
	}
	fG = 18874368
d6:
	ac = *(*float64)(unsafe.Add(a, uint32(fF)))
	if base.F64_lt(base.F64_abs(ac), float64(9.223372036854776e+18)) == 0 {
		goto d7
	}
	fI = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ac))
d8:
	lM = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[623]))) = lM
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[624]))) = base.F64_convert_i32_s(fG | fI)
	W2 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[625]))) = W2
	W3 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[626]))) = W3
	W4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[624])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = W4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = lM
	Fn1559(m, b+19888, b+4432, 48512, b+4416, 1663856, 1)
	a = m.M
	xP = m.ExcPending
	if xP != 0 {
		goto a
	}
	W5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = W5
	W6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = W6
	K = b + 17680
o:
	Xd = *(*int64)(unsafe.Add(a, uint32(K)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = Xd
	Xe = *(*int64)(unsafe.Add(a, uint32(K)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = Xe
	Xf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = Xf
	Xg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = Xg
	Fn3806(m, b+19888, b+4368, 120504, 1663928)
	a = m.M
	xS = m.ExcPending
	if xS != 0 {
		goto a
	}
	lN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = lN
	lO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = lO
	a1 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[631]))) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[632]))) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[633]))) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[634]))) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[635]))) = lO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[636]))) = lN
	fL = Fn3804(m, b+4352, b+4336)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = 2
	if fL != 0 {
		goto d9
	}
	p6 = float64(1)
ea:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = p6
	if fL != 0 {
		goto eb
	}
	Xh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[637]))) = Xh
	Xi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638]))) = Xi
	Fn3806(m, b+19888, b+4320, 120504, 1664000)
	a = m.M
	xT = m.ExcPending
	if xT != 0 {
		goto a
	}
	lP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = lP
	Xj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = Xj
	if lP&4294967167 != 67 {
		goto ec
	}
	Xk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639]))) = Xk
	Xl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[640]))) = Xl
	Fn3806(m, b+19888, b+4304, 120504, 1664072)
	a = m.M
	xU = m.ExcPending
	if xU != 0 {
		goto a
	}
	lQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = lQ
	lR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = lR
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[641]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[642]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[643]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[644]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[645]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[646]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[648]))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[649]))) = lR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[650]))) = lQ
	Fn1586(m, b+19888, b+4288, b+4272, b+4256)
	a = m.M
	xV = m.ExcPending
	if xV != 0 {
		goto a
	}
	Xm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = Xm
	Xn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = Xn
ed:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = 37
	lS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = lS
	lT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = lT
	p7 = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = p7
	aE = d + l1
	lU = int64(*(*uint8)(unsafe.Add(a, uint32(aE)+uint32(_consts[651]))))
	ahs = *(*float64)(unsafe.Add(a, uint32(aE)+uint32(_consts[652])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = ahs
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = lU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[653]))) = lU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[654]))) = lT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[655]))) = lS
	Xo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[656]))) = Xo
	Fn2471(m, b+19888, b+4240, b+4224)
	a = m.M
	xW = m.ExcPending
	if xW != 0 {
		goto a
	}
	da = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = da
	Xp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = Xp
	if 1 < uint64(da+-1) {
		goto ee
	}
	p8 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	p9 = float64(0)
	if base.F64_gt(p8, p9)|base.F64_lt(p8, p9) != 1 {
		goto P
	}
aH:
	XB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = XB
	XC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = XC
eb:
	mb = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = mb
	mc = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = mc
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = mc
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = mb
	XD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = XD
	XE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = XE
	x2 = Fn3804(m, b+4032, b+4016)
	a = m.M
	if x2 != 0 {
		goto aI
	}
	XF = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = XF
	XG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = XG
	Fn3806(m, b+19888, b+4000, 159616, 1664288)
	a = m.M
	x3 = m.ExcPending
	if x3 != 0 {
		goto a
	}
	md = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = md
	me = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = me
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = me
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = md
	Fn3806(m, b+19888, b+3984, 368, 1664360)
	a = m.M
	x4 = m.ExcPending
	if x4 != 0 {
		goto a
	}
	mf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = mf
	mg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = mg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = mg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = mf
	XH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = XH
	XI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = XI
	Fn3806(m, b+19888, b+3968, 368, 1664432)
	a = m.M
	x5 = m.ExcPending
	if x5 != 0 {
		goto a
	}
	mh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = mh
	mi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = mi
	XJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = XJ
	XK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = XK
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = mi
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = mh
	x6 = Fn3804(m, b+3952, b+3936)
	a = m.M
	if x6 != 0 {
		goto aI
	}
	x7 = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if x7 == 0 {
		goto dz
	}
	mj = 4676900252094038016
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = mj
	mk = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = mk
	XL = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = XL
	XM = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = XM
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = mj
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = mk
	Fn1777(m, b+19888, b+3888, b+3872, -1554927784)
	a = m.M
	x8 = m.ExcPending
	if x8 != 0 {
		goto a
	}
	ml = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = ml
	XN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = XN
	if ml == 1 {
		fM = b + 17312
		goto ef
	}
	XO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = XO
	XP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = XP
	Fn1523(m, b+19872, b+3856)
	a = m.M
	x9 = m.ExcPending
	if x9 != 0 {
		goto a
	}
	fM = b + 19872
ef:
	ad = *(*float64)(unsafe.Add(a, uint32(fM)))
	if base.F64_lt(base.F64_abs(ad), float64(9.223372036854776e+18)) == 0 {
		goto eg
	}
	fO = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ad))
eh:
	mm = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = mm
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = base.F64_convert_i32_s(fO | 4194816)
	XQ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = XQ
	XR = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = XR
	XS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[662])))
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = XS
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = mm
	Fn1559(m, b+19888, b+3840, 48512, b+3824, 1664504, 1)
	a = m.M
	ya = m.ExcPending
	if ya != 0 {
		goto a
	}
	mn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = mn
	mo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = mo
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = mo
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = mn
ei:
	XZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = XZ
	X0 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = X0
	X1 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = X1
	X2 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = X2
	X3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = X3
	X4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = X4
	Fn3806(m, b+19888, b+3808, 90728, 1664576)
	a = m.M
	yc = m.ExcPending
	if yc != 0 {
		goto a
	}
	mp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = mp
	mq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = mq
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = mp
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = mq
	X5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = X5
	X6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = X6
	X7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = X7
	X8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = X8
	X9 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = X9
	Ya = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = Ya
	Fn434(m, b+19888, l1, b+3792, b+3776, b+3760, b+3744)
	a = m.M
	yd = m.ExcPending
	if yd != 0 {
		goto a
	}
	Yb = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = Yb
	Yc = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = Yc
	Fn3806(m, b+19888, b+3728, 146088, 1664648)
	a = m.M
	ye = m.ExcPending
	if ye != 0 {
		goto a
	}
	Yd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = Yd
	Ye = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = Ye
	yf = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if yf == 0 {
		goto ej
	}
	Yf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = Yf
	Yg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = Yg
	Yh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = Yh
	Yi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = Yi
	b5 = b + 3712
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+8))
	if b6 < 6 {
		goto aJ
	}
	if b6&2147483519 == 67 {
		goto aJ
	}
	ahu = *(*float64)(unsafe.Add(a, uint32(b5)))
	if base.B2i32(b6 != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ahu) != 0) != 0 {
		b7 = b5
		goto ek
	}
aJ:
	b7 = b + 3696
ek:
	Yj = *(*int64)(unsafe.Add(a, uint32(b7)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Yj
	Yk = *(*int64)(unsafe.Add(a, uint32(b7)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Yk
	goto b
el:
	TS = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[663]))) = TS
	TT = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[664]))) = TT
	Fn415(m, b+19888, l1, b+5952)
	a = m.M
	wN = m.ExcPending
	if wN != 0 {
		goto a
	}
	kP = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = kP
	E = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = E
	g = d + l1
	kQ = int64(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[665]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = kP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = kQ
	ahb = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[666])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = ahb
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = E
	kR = int64(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[599]))))
	ahc = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[602])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ahc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = kR
	aX = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[667]))) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[668]))) = aX
	TU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[669]))) = TU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[670]))) = kQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[671]))) = kR
	TV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[672]))) = TV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[673]))) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[674]))) = aX
	Fn2464(m, b+19888, b+5936, b+5920, b+5904)
	a = m.M
	wO = m.ExcPending
	if wO != 0 {
		goto a
	}
	TW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = TW
	TX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = TX
	kS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[675]))) = kS
	kT = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[676]))) = kT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[677]))) = kS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[678]))) = kT
	TY = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[679]))) = TY
	TZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[680]))) = TZ
	wP = Fn3804(m, b+5888, b+5872)
	a = m.M
	if wP == 0 {
		goto em
	}
	Fn416(m, b+17552, l1)
	a = m.M
	wQ = m.ExcPending
	if wQ != 0 {
		goto a
	}
	kU = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[681]))) = kU
	kV = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[682]))) = kV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[683]))) = kV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[684]))) = kU
	T0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[685]))) = T0
	T1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[686]))) = T1
	fd = Fn3804(m, b+5856, b+5840)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = base.F64_convert_i32_s(fd)
	if fd == 0 {
		goto en
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = E
	kW = int64(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[601]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = kW
	ahd = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[604])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = ahd
	Fn290(m, b+17520, l1)
	a = m.M
	wR = m.ExcPending
	if wR != 0 {
		goto a
	}
	if kW == 0 {
		goto dG
	}
	T2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[687]))) = T2
	T3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = T3
	T4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = T4
	T5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = T5
	Fn1559(m, b+19888, b+5824, 176192, b+5808, 1662272, 1)
	a = m.M
	wS = m.ExcPending
	if wS != 0 {
		goto a
	}
	T6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = T6
	T7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = T7
	T8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = T8
	T9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = T9
	Fn1158(m, b+19888, b+5792)
	a = m.M
	wT = m.ExcPending
	if wT != 0 {
		goto a
	}
	kX = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[693]))) = kX
	kY = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[694]))) = kY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[695]))) = kX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[696]))) = kY
	Ua = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[697]))) = Ua
	Ub = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[698]))) = Ub
	fe = Fn3804(m, b+5776, b+5760)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = 2
	if fe != 0 {
		goto eo
	}
	pR = float64(1)
ep:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = pR
	if fe != 0 {
		goto eq
	}
	kZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[699]))) = kZ
	Uc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[700]))) = Uc
	Ud = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[701]))) = Ud
	k0 = 4685293099226759168
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[702]))) = k0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[703]))) = k0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[704]))) = kZ
	Fn1777(m, b+17312, b+5744, b+5728, 1191326280)
	a = m.M
	wU = m.ExcPending
	if wU != 0 {
		goto a
	}
	Ue = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	if Ue == 1 {
		ff = b + 17312
		goto er
	}
	Uf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = Uf
	Ug = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[706]))) = Ug
	Fn1523(m, b+19872, b+5712)
	a = m.M
	wV = m.ExcPending
	if wV != 0 {
		goto a
	}
	ff = b + 19872
er:
	Y = *(*float64)(unsafe.Add(a, uint32(ff)))
	if base.F64_lt(base.F64_abs(Y), float64(9.223372036854776e+18)) == 0 {
		goto es
	}
	fh = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(Y))
et:
	Uh = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if Uh == 1 {
		fi = l6
		goto eu
	}
	Ui = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[707]))) = Ui
	Uj = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[708]))) = Uj
	Fn1523(m, b+19856, b+5696)
	a = m.M
	wW = m.ExcPending
	if wW != 0 {
		goto a
	}
	fi = b + 19856
eu:
	Z = *(*float64)(unsafe.Add(a, uint32(fi)))
	if base.F64_lt(base.F64_abs(Z), float64(9.223372036854776e+18)) == 0 {
		goto ev
	}
	fk = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(Z))
ew:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[709]))) = base.F64_convert_i32_s(fk | fh)
	k1 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[710]))) = k1
	Uk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[711]))) = Uk
	Ul = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[712]))) = Ul
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[713]))) = k1
	Um = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[709])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[714]))) = Um
	Fn1559(m, b+19888, b+5680, 176168, b+5664, 1662344, 1)
	a = m.M
	wX = m.ExcPending
	if wX != 0 {
		goto a
	}
	Un = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = Un
	Uo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = Uo
eq:
	k2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k2
	k3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = k3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = k3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = k2
en:
	Up = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = Up
	Uq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = Uq
	Ur = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = Ur
	Us = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = Us
	Ut = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = Ut
	Uu = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = Uu
	fl = 2
	Fn1511(m, b+19888, fl)
	a = m.M
	Uv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = Uv
	Uw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = Uw
	ahe = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	H = d + base.I32_trunc_sat_f64_u(ahe)
	ahf = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*float64)(unsafe.Add(a, uint32(H)+24)) = ahf
	Ux = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*uint8)(unsafe.Add(a, uint32(H)+16)) = uint8(Ux)
	ahg = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*float64)(unsafe.Add(a, uint32(H)+32)) = ahg
	Uy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*uint8)(unsafe.Add(a, uint32(H)+17)) = uint8(Uy)
	*(*uint16)(unsafe.Add(a, uint32(H))) = uint16(fl)
	fm = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[715])))
	if fm != 0 {
		goto ex
	}
	wY = Fn3774(m, 228632)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[716]))) = base.F64_convert_i32_u(wY)
	k4 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[717]))) = k4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[666]))) = k4
	Uz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[665]))) = Uz
	UA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[718]))) = UA
	UB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[716])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[719]))) = UB
	Fn2020(m, b+19888, b+5648, 1086560, b+5632)
	a = m.M
	wZ = m.ExcPending
	if wZ != 0 {
		goto a
	}
ey:
	w0 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	if w0 == 0 {
		goto dF
	}
	UC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[720]))) = UC
	UD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[721]))) = UD
	UE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[722]))) = UE
	UF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[723]))) = UF
	Fn1559(m, b+19888, b+5616, 149152, b+5600, 1662416, 1)
	a = m.M
	w1 = m.ExcPending
	if w1 != 0 {
		goto a
	}
	UG = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[724]))) = UG
	UH = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[725]))) = UH
	Fn792(m, b+19888, b+5584)
	a = m.M
	w2 = m.ExcPending
	if w2 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = E
	k5 = int64(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[599]))))
	ahh = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[602])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ahh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = k5
	UI = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[726]))) = UI
	UJ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[727]))) = UJ
	UK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215]))) = UK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[728]))) = k5
	UL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[729]))) = UL
	UM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[214]))) = UM
	Fn413(m, b+19888, l1, b+5568, b+5552, b+5536)
	a = m.M
	w3 = m.ExcPending
	if w3 != 0 {
		goto a
	}
	UN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = UN
	UO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = UO
ez:
	Wf = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = Wf
	Wg = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = Wg
	Wh = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = Wh
	Wi = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = Wi
	Wj = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[730]))) = Wj
	Wk = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[731]))) = Wk
	Fn3806(m, b+19888, b+4864, 150192, 1663280)
	a = m.M
	xx = m.ExcPending
	if xx != 0 {
		goto a
	}
	lv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = lv
	lw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = lw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[732]))) = lw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[733]))) = lv
	Fn3806(m, b+19888, b+4848, 90728, 1663352)
	a = m.M
	xy = m.ExcPending
	if xy != 0 {
		goto a
	}
	lx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = lx
	ly = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = ly
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[734]))) = lx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[735]))) = ly
	Wl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[736]))) = Wl
	Wm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[737]))) = Wm
	Wn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[738]))) = Wn
	Wo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[739]))) = Wo
	Wp = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[740]))) = Wp
	Wq = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[741]))) = Wq
	Fn434(m, b+19888, l1, b+4832, b+4816, b+4800, b+4784)
	a = m.M
	xz = m.ExcPending
	if xz != 0 {
		goto a
	}
	Wr = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[742]))) = Wr
	Ws = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[743]))) = Ws
	Fn3806(m, b+19888, b+4768, 146088, 1663424)
	a = m.M
	xA = m.ExcPending
	if xA != 0 {
		goto a
	}
	Wt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = Wt
	Wu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = Wu
	xB = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if xB == 0 {
		goto eA
	}
	Wv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[744]))) = Wv
	Ww = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[745]))) = Ww
	Wx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[746]))) = Wx
	Wy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[747]))) = Wy
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[744])))
	if b2 < 6 {
		goto aK
	}
	if b2&2147483519 == 67 {
		goto aK
	}
	aho = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[745])))
	if base.B2i32(b2 != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aho) != 0) != 0 {
		b3 = b + 4752
		goto eB
	}
aK:
	b3 = b + 4736
eB:
	Wz = *(*int64)(unsafe.Add(a, uint32(b3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Wz
	WA = *(*int64)(unsafe.Add(a, uint32(b3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = WA
	goto b
eC:
	Tu = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = Tu
	Tv = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = Tv
	Tw = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Tw
	Tx = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = Tx
	Ty = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = Ty
	Tz = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = Tz
	TA = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[748]))) = TA
	TB = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[749]))) = TB
	Fn3806(m, b+19888, b+6096, 150192, 1662200)
	a = m.M
	wK = m.ExcPending
	if wK != 0 {
		goto a
	}
	kN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = kN
	kO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = kO
	TC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[750]))) = TC
	TD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[751]))) = TD
	TE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[752]))) = TE
	TF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[753]))) = TF
	TG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[754]))) = TG
	TH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[755]))) = TH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[756]))) = kN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[757]))) = kO
	Fn436(m, b+19888, l1, b+6080, b+6064, b+6048, b+6032)
	a = m.M
	wL = m.ExcPending
	if wL != 0 {
		goto a
	}
	TI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = TI
	TJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = TJ
	wM = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if wM == 0 {
		goto eD
	}
	TK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[758]))) = TK
	TL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[759]))) = TL
	TM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[760]))) = TM
	TN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[761]))) = TN
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[758])))
	if bZ < 6 {
		goto aL
	}
	if bZ&2147483519 == 67 {
		goto aL
	}
	aha = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[759])))
	if base.B2i32(bZ != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aha) != 0) != 0 {
		b0 = b + 6016
		goto eE
	}
aL:
	b0 = b + 6000
eE:
	TO = *(*int64)(unsafe.Add(a, uint32(b0)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = TO
	TP = *(*int64)(unsafe.Add(a, uint32(b0)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = TP
	goto b
eF:
	Te = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[762]))) = Te
	Tf = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[763]))) = Tf
	Tg = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[764]))) = Tg
	Th = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[765]))) = Th
	Ti = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[766]))) = Ti
	Tj = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[767]))) = Tj
	Fn1169(m, b+19888, l1, b+6208, b+6192, b+6176)
	a = m.M
	wI = m.ExcPending
	if wI != 0 {
		goto a
	}
	Tk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = Tk
	Tl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = Tl
	wJ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if wJ == 0 {
		goto eG
	}
	Tm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[768]))) = Tm
	Tn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[769]))) = Tn
	To = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[770]))) = To
	Tp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[771]))) = Tp
	bX = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[768])))
	if bX < 6 {
		goto aM
	}
	if bX&2147483519 == 67 {
		goto aM
	}
	ag9 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[769])))
	if base.B2i32(bX != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ag9) != 0) != 0 {
		bY = b + 6160
		goto eH
	}
aM:
	bY = b + 6144
eH:
	Tq = *(*int64)(unsafe.Add(a, uint32(bY)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Tq
	Tr = *(*int64)(unsafe.Add(a, uint32(bY)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Tr
	goto b
eI:
	SY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[772]))) = SY
	SZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[773]))) = SZ
	S0 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[774]))) = S0
	S1 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[775]))) = S1
	S2 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[776]))) = S2
	S3 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[777]))) = S3
	Fn445(m, b+19888, l1, b+6320, b+6304, b+6288)
	a = m.M
	wG = m.ExcPending
	if wG != 0 {
		goto a
	}
	S4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = S4
	S5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = S5
	wH = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if wH == 0 {
		goto eJ
	}
	S6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[778]))) = S6
	S7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[779]))) = S7
	S8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[780]))) = S8
	S9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[781]))) = S9
	bV = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[778])))
	if bV < 6 {
		goto aN
	}
	if bV&2147483519 == 67 {
		goto aN
	}
	ag8 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[779])))
	if base.B2i32(bV != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ag8) != 0) != 0 {
		bW = b + 6272
		goto eK
	}
aN:
	bW = b + 6256
eK:
	Ta = *(*int64)(unsafe.Add(a, uint32(bW)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Ta
	Tb = *(*int64)(unsafe.Add(a, uint32(bW)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Tb
	goto b
eL:
	Sy = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = Sy
	Sz = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = Sz
	SA = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = SA
	SB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = SB
	SC = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[782]))) = SC
	SD = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[783]))) = SD
	Fn3806(m, b+19888, b+6496, 86568, 1658600)
	a = m.M
	wC = m.ExcPending
	if wC != 0 {
		goto a
	}
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = kJ
	kK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = kK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = kK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = kJ
	SE = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[784]))) = SE
	SF = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[785]))) = SF
	Fn3806(m, b+19888, b+6480, 150192, 1658672)
	a = m.M
	wD = m.ExcPending
	if wD != 0 {
		goto a
	}
	kL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = kL
	kM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = kM
	SG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[786]))) = SG
	SH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[787]))) = SH
	SI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[788]))) = SI
	SJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[789]))) = SJ
	SK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[790]))) = SK
	SL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[791]))) = SL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[792]))) = kL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[793]))) = kM
	SM = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[794]))) = SM
	SN = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[795]))) = SN
	Fn1372(m, b+19888, l1, b+6464, b+6448, b+6432, b+6416, b+6400)
	a = m.M
	wE = m.ExcPending
	if wE != 0 {
		goto a
	}
	SO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = SO
	SP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = SP
	wF = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if wF == 0 {
		goto eM
	}
	SQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[796]))) = SQ
	SR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[797]))) = SR
	SS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[798]))) = SS
	ST = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[799]))) = ST
	bT = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[796])))
	if bT < 6 {
		goto aO
	}
	if bT&2147483519 == 67 {
		goto aO
	}
	ag7 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[797])))
	if base.B2i32(bT != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ag7) != 0) != 0 {
		bU = b + 6384
		goto eN
	}
aO:
	bU = b + 6368
eN:
	SU = *(*int64)(unsafe.Add(a, uint32(bU)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = SU
	SV = *(*int64)(unsafe.Add(a, uint32(bU)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = SV
	goto b
eO:
	R8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = R8
	R9 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = R9
	Sa = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Sa
	Sb = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = Sb
	Sc = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[800]))) = Sc
	Sd = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[801]))) = Sd
	Fn3806(m, b+19888, b+6672, 86568, 1658456)
	a = m.M
	wy = m.ExcPending
	if wy != 0 {
		goto a
	}
	kF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = kF
	kG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = kG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = kG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = kF
	Se = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[802]))) = Se
	Sf = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[803]))) = Sf
	Fn3806(m, b+19888, b+6656, 150192, 1658528)
	a = m.M
	wz = m.ExcPending
	if wz != 0 {
		goto a
	}
	kH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = kH
	kI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = kI
	Sg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[804]))) = Sg
	Sh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[805]))) = Sh
	Si = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[806]))) = Si
	Sj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[807]))) = Sj
	Sk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[808]))) = Sk
	Sl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[809]))) = Sl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[810]))) = kH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[811]))) = kI
	Sm = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[812]))) = Sm
	Sn = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[813]))) = Sn
	Fn757(m, b+19888, l1, b+6640, b+6624, b+6608, b+6592, b+6576)
	a = m.M
	wA = m.ExcPending
	if wA != 0 {
		goto a
	}
	So = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = So
	Sp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = Sp
	wB = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if wB == 0 {
		goto eP
	}
	Sq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[814]))) = Sq
	Sr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[815]))) = Sr
	Ss = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[816]))) = Ss
	St = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[817]))) = St
	bR = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[814])))
	if bR < 6 {
		goto aP
	}
	if bR&2147483519 == 67 {
		goto aP
	}
	ag6 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[815])))
	if base.B2i32(bR != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ag6) != 0) != 0 {
		bS = b + 6560
		goto eQ
	}
aP:
	bS = b + 6544
eQ:
	Su = *(*int64)(unsafe.Add(a, uint32(bS)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Su
	Sv = *(*int64)(unsafe.Add(a, uint32(bS)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Sv
	goto b
eR:
	Rh = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[818]))) = Rh
	Ri = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[819]))) = Ri
	Fn3806(m, b+19888, b+7216, 86568, 1657880)
	a = m.M
	wg = m.ExcPending
	if wg != 0 {
		goto a
	}
	ko = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ko
	kp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = kp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[820]))) = kp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[821]))) = ko
	Fn3806(m, b+19888, b+7200, 86488, 1657952)
	a = m.M
	wh = m.ExcPending
	if wh != 0 {
		goto a
	}
	kq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = kq
	kr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = kr
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = kr
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = kq
	Rj = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[822]))) = Rj
	Rk = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[823]))) = Rk
	Fn3806(m, b+19888, b+7184, 150192, 1658024)
	a = m.M
	wi = m.ExcPending
	if wi != 0 {
		goto a
	}
	ks = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = ks
	kt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = kt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[824]))) = kt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[825]))) = ks
	Fn3806(m, b+19888, b+7168, 90728, 1658096)
	a = m.M
	wj = m.ExcPending
	if wj != 0 {
		goto a
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = c0
	ku = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ku
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = ku
	e7 = base.I32_wrap_i64(c0)
	if e7 != 33 {
		goto eS
	}
	Rl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[826]))) = Rl
	Rm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[827]))) = Rm
	Fn1896(m, b+15232, b+7152)
	a = m.M
	Rn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[828])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[829]))) = Rn
	Ro = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[830])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[831]))) = Ro
	wk = Fn3786(m, b+7136, 26696, 8)
	a = m.M
	e8 = base.B2i32(wk == 0)
eT:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = base.F64_convert_i32_u(e8)
	Rp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = Rp
	kv = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = kv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = kv
	ag2 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	if base.F64_eq(ag2, float64(0)) != 0 {
		goto eU
	}
	Rq = *(*int64)(unsafe.Add(a, _consts[371]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[832]))) = Rq
	Rr = *(*int64)(unsafe.Add(a, _consts[369]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[833]))) = Rr
	Fn3806(m, b+19888, b+7120, 84560, 1658168)
	a = m.M
	wl = m.ExcPending
	if wl != 0 {
		goto a
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[834]))) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[835]))) = c1
	Fn3806(m, b+19888, b+7104, 84576, 1658240)
	a = m.M
	wm = m.ExcPending
	if wm != 0 {
		goto a
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c3
	kw = 4687075682453291008
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[836]))) = kw
	kx = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[837]))) = kx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[838]))) = kx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[839]))) = kw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[840]))) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[841]))) = c3
	Rs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[842]))) = Rs
	Rt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[843]))) = Rt
	Fn2464(m, b+19888, b+7088, b+7072, b+7056)
	a = m.M
	wn = m.ExcPending
	if wn != 0 {
		goto a
	}
	Ru = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = Ru
	Rv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = Rv
eU:
	Rw = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[844]))) = Rw
	Rx = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[845]))) = Rx
	Fn415(m, b+19888, l1, b+7040)
	a = m.M
	wo = m.ExcPending
	if wo != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = 37
	pO = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = pO
	aB = d + l1
	ky = int64(*(*uint8)(unsafe.Add(a, uint32(aB)+uint32(_consts[665]))))
	ag3 = *(*float64)(unsafe.Add(a, uint32(aB)+uint32(_consts[666])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ag3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ky
	aW = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[846]))) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[847]))) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[848]))) = ky
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[849]))) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[850]))) = aW
	Ry = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[851]))) = Ry
	Rz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[852]))) = Rz
	RA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[853]))) = RA
	Fn2464(m, b+19888, b+7024, b+7008, b+6992)
	a = m.M
	wp = m.ExcPending
	if wp != 0 {
		goto a
	}
	kz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = kz
	kA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = kA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = pO
	kB = int64(*(*uint8)(unsafe.Add(a, uint32(aB)+uint32(_consts[854]))))
	ag4 = *(*float64)(unsafe.Add(a, uint32(aB)+uint32(_consts[855])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = ag4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = kB
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[856]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[857]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[858]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[859]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[860]))) = kB
	RB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[861]))) = RB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[862]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[863]))) = z
	RC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[864]))) = RC
	RD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[865]))) = RD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[866]))) = kz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[867]))) = kA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[868]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[869]))) = z
	Fn3633(m, b+19888, b+6976, b+6960, b+6944, b+6928, b+6912)
	a = m.M
	wq = m.ExcPending
	if wq != 0 {
		goto a
	}
	RE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = RE
	RF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = RF
	wr = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if wr == 0 {
		goto dH
	}
	kC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[870]))) = kC
	kD = 4676900252094038016
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[871]))) = kD
	RG = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[872]))) = RG
	RH = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[873]))) = RH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[651]))) = kD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[874]))) = kC
	Fn1777(m, b+17312, b+6896, b+6880, -1554927784)
	a = m.M
	ws = m.ExcPending
	if ws != 0 {
		goto a
	}
	RI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	if RI == 1 {
		e9 = b + 17312
		goto eV
	}
	RJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[652]))) = RJ
	RK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[520]))) = RK
	Fn1523(m, b+19872, b+6864)
	a = m.M
	wt = m.ExcPending
	if wt != 0 {
		goto a
	}
	e9 = b + 19872
eV:
	X = *(*float64)(unsafe.Add(a, uint32(e9)))
	if base.F64_lt(base.F64_abs(X), float64(9.223372036854776e+18)) == 0 {
		goto eW
	}
	fb = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(X))
eX:
	kE = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[875]))) = kE
	fc = 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[876]))) = base.F64_convert_i32_s(fb | fc)
	RL = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[877]))) = RL
	RM = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[521]))) = RM
	RN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[876])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[878]))) = RN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[879]))) = kE
	Fn1559(m, b+19888, b+6848, 48512, b+6832, 1658312, fc)
	a = m.M
	wu = m.ExcPending
	if wu != 0 {
		goto a
	}
	RO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[880]))) = RO
	RP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[881]))) = RP
	RQ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[882]))) = RQ
	RR = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[883]))) = RR
	RS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[884]))) = RS
	RT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[885]))) = RT
	RU = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[886]))) = RU
	RV = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[887]))) = RV
	Fn434(m, b+19888, l1, b+6816, b+6800, b+6784, b+6768)
	a = m.M
	wv = m.ExcPending
	if wv != 0 {
		goto a
	}
	RW = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[888]))) = RW
	RX = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[889]))) = RX
	Fn3806(m, b+19888, b+6752, 146088, 1658384)
	a = m.M
	ww = m.ExcPending
	if ww != 0 {
		goto a
	}
	RY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = RY
	RZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = RZ
	wx = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if wx == 0 {
		goto eY
	}
	R0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = R0
	R1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = R1
	R2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = R2
	R3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = R3
	bP = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[890])))
	if bP < 6 {
		goto aQ
	}
	if bP&2147483519 == 67 {
		goto aQ
	}
	ag5 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[891])))
	if base.B2i32(bP != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ag5) != 0) != 0 {
		bQ = b + 6736
		goto eZ
	}
aQ:
	bQ = b + 6720
eZ:
	R4 = *(*int64)(unsafe.Add(a, uint32(bQ)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = R4
	R5 = *(*int64)(unsafe.Add(a, uint32(bQ)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = R5
	goto b
e0:
	Q1 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = Q1
	Q2 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = Q2
	Q3 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[896]))) = Q3
	Q4 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[897]))) = Q4
	Q5 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[898]))) = Q5
	Q6 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[899]))) = Q6
	Fn446(m, b+19888, l1, b+7328, b+7312, b+7296)
	a = m.M
	we = m.ExcPending
	if we != 0 {
		goto a
	}
	Q7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = Q7
	Q8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = Q8
	wf = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if wf == 0 {
		goto e1
	}
	Q9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[900]))) = Q9
	Ra = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[901]))) = Ra
	Rb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[902]))) = Rb
	Rc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[903]))) = Rc
	bN = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[900])))
	if bN < 6 {
		goto aR
	}
	if bN&2147483519 == 67 {
		goto aR
	}
	ag1 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[901])))
	if base.B2i32(bN != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ag1) != 0) != 0 {
		bO = b + 7280
		goto e2
	}
aR:
	bO = b + 7264
e2:
	Rd = *(*int64)(unsafe.Add(a, uint32(bO)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Rd
	Re = *(*int64)(unsafe.Add(a, uint32(bO)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Re
	goto b
e3:
	vY = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if vY == 0 {
		goto dL
	}
	j8 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[904]))) = j8
	j9 = 4676900252094038016
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[905]))) = j9
	P8 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[906]))) = P8
	P9 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[907]))) = P9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[908]))) = j9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[909]))) = j8
	Fn1777(m, b+17312, b+7744, b+7728, -1554927784)
	a = m.M
	vZ = m.ExcPending
	if vZ != 0 {
		goto a
	}
	Qa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	if Qa == 1 {
		e1 = b + 17312
		goto e4
	}
	Qb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[910]))) = Qb
	Qc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[911]))) = Qc
	Fn1523(m, b+19872, b+7712)
	a = m.M
	v0 = m.ExcPending
	if v0 != 0 {
		goto a
	}
	e1 = b + 19872
e4:
	V = *(*float64)(unsafe.Add(a, uint32(e1)))
	if base.F64_lt(base.F64_abs(V), float64(9.223372036854776e+18)) == 0 {
		goto e5
	}
	e3 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(V))
e6:
	ka = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[912]))) = ka
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[913]))) = base.F64_convert_i32_s(e3 | 4)
	Qd = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[914]))) = Qd
	Qe = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[915]))) = Qe
	Qf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[913])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[916]))) = Qf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[917]))) = ka
	Fn1559(m, b+19888, b+7696, 48512, b+7680, 1657304, 1)
	a = m.M
	v1 = m.ExcPending
	if v1 != 0 {
		goto a
	}
	Qg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = Qg
	Qh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = Qh
	v2 = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if v2 == 0 {
		goto dK
	}
	kb = 4676900252094038016
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[918]))) = kb
	kc = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[919]))) = kc
	Qi = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[920]))) = Qi
	Qj = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[921]))) = Qj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[922]))) = kb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[923]))) = kc
	Fn1777(m, b+19888, b+7664, b+7648, -1554927784)
	a = m.M
	v3 = m.ExcPending
	if v3 != 0 {
		goto a
	}
	kd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = kd
	Qk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = Qk
	if kd == 1 {
		e4 = b + 17312
		goto e7
	}
	Ql = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[924]))) = Ql
	Qm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[925]))) = Qm
	Fn1523(m, b+19872, b+7632)
	a = m.M
	v4 = m.ExcPending
	if v4 != 0 {
		goto a
	}
	e4 = b + 19872
e7:
	W = *(*float64)(unsafe.Add(a, uint32(e4)))
	if base.F64_lt(base.F64_abs(W), float64(9.223372036854776e+18)) == 0 {
		goto e8
	}
	e6 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(W))
e9:
	ke = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[926]))) = ke
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[927]))) = base.F64_convert_i32_s(e6 | 2048)
	Qn = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[928]))) = Qn
	Qo = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[929]))) = Qo
	Qp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[927])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[930]))) = Qp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[931]))) = ke
	Fn1559(m, b+19888, b+7616, 48512, b+7600, 1657376, 1)
	a = m.M
	v5 = m.ExcPending
	if v5 != 0 {
		goto a
	}
	Qq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = Qq
	Qr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Qr
	Qs = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[932]))) = Qs
	Qt = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[933]))) = Qt
	Fn3806(m, b+19888, b+7584, 147208, 1657448)
	a = m.M
	v6 = m.ExcPending
	if v6 != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aV
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = cZ
	if base.I32_wrap_i64(aV) == 0 {
		goto dJ
	}
	kf = int64(-9223372036854775807 - 1)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[934]))) = kf
	kg = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[935]))) = kg
	Qu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[936]))) = Qu
	Qv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[937]))) = Qv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[938]))) = kf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[939]))) = kg
	Fn1559(m, b+19888, b+7568, 172256, b+7552, 1657520, 1)
	a = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		goto a
	}
	Qw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = Qw
	Qx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = Qx
	kh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = kh
	Qy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = Qy
	if base.I32_wrap_i64(kh) == 0 {
		goto dI
	}
	ki = int64(-9223372036854775807 - 1)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[940]))) = ki
	kj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[941]))) = kj
	Qz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[942]))) = Qz
	QA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[943]))) = QA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[944]))) = ki
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[945]))) = kj
	Fn1559(m, b+19888, b+7536, 177288, b+7520, 1657592, 1)
	a = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		goto a
	}
	QB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = QB
	QC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = QC
	QD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = QD
	QE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = QE
	QF = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = QF
	QG = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = QG
	QH = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[946]))) = QH
	QI = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[947]))) = QI
	Fn3806(m, b+19888, b+7504, 150192, 1657664)
	a = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		goto a
	}
	kk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = kk
	kl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = kl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[948]))) = kl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[949]))) = kk
	Fn3806(m, b+19888, b+7488, 90728, 1657736)
	a = m.M
	wa = m.ExcPending
	if wa != 0 {
		goto a
	}
	km = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = km
	kn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = kn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[950]))) = km
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[951]))) = kn
	QJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[952]))) = QJ
	QK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[953]))) = QK
	QL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[954]))) = QL
	QM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[955]))) = QM
	QN = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[956]))) = QN
	QO = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[957]))) = QO
	Fn434(m, b+19888, l1, b+7472, b+7456, b+7440, b+7424)
	a = m.M
	wb = m.ExcPending
	if wb != 0 {
		goto a
	}
	QP = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[958]))) = QP
	QQ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[959]))) = QQ
	Fn3806(m, b+19888, b+7408, 146088, 1657808)
	a = m.M
	wc = m.ExcPending
	if wc != 0 {
		goto a
	}
	QR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = QR
	QS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = QS
	wd = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if wd == 0 {
		goto fa
	}
	QT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[960]))) = QT
	QU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[961]))) = QU
	QV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[962]))) = QV
	QW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[963]))) = QW
	bL = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[960])))
	if bL < 6 {
		goto aS
	}
	if bL&2147483519 == 67 {
		goto aS
	}
	ag0 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[961])))
	if base.B2i32(bL != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ag0) != 0) != 0 {
		bM = b + 7392
		goto fb
	}
aS:
	bM = b + 7376
fb:
	QX = *(*int64)(unsafe.Add(a, uint32(bM)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = QX
	QY = *(*int64)(unsafe.Add(a, uint32(bM)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = QY
	goto b
fc:
	PK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = PK
	PL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = PL
	PM = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = PM
	PN = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = PN
	PO = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[964]))) = PO
	PP = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[965]))) = PP
	Fn3806(m, b+19888, b+7920, 150192, 1657088)
	a = m.M
	vT = m.ExcPending
	if vT != 0 {
		goto a
	}
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = j4
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = j5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[966]))) = j5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[967]))) = j4
	Fn3806(m, b+19888, b+7904, 90728, 1657160)
	a = m.M
	vU = m.ExcPending
	if vU != 0 {
		goto a
	}
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = j6
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[968]))) = j6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[969]))) = j7
	PQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[970]))) = PQ
	PR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[971]))) = PR
	PS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[972]))) = PS
	PT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[973]))) = PT
	PU = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[974]))) = PU
	PV = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[975]))) = PV
	Fn434(m, b+19888, l1, b+7888, b+7872, b+7856, b+7840)
	a = m.M
	vV = m.ExcPending
	if vV != 0 {
		goto a
	}
	PW = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[976]))) = PW
	PX = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[977]))) = PX
	Fn3806(m, b+19888, b+7824, 146088, 1657232)
	a = m.M
	vW = m.ExcPending
	if vW != 0 {
		goto a
	}
	PY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = PY
	PZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = PZ
	vX = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if vX == 0 {
		goto fd
	}
	P0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[978]))) = P0
	P1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[979]))) = P1
	P2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[980]))) = P2
	P3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[981]))) = P3
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[978])))
	if bJ < 6 {
		goto aT
	}
	if bJ&2147483519 == 67 {
		goto aT
	}
	agZ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[979])))
	if base.B2i32(bJ != 7)|base.B2i32(base.I32_trunc_sat_f64_u(agZ) != 0) != 0 {
		bK = b + 7808
		goto fe
	}
aT:
	bK = b + 7792
fe:
	P4 = *(*int64)(unsafe.Add(a, uint32(bK)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = P4
	P5 = *(*int64)(unsafe.Add(a, uint32(bK)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = P5
	goto b
ff:
	Pk = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[982]))) = Pk
	Pl = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[983]))) = Pl
	Fn3806(m, b+19888, b+8112, 150192, 1656944)
	a = m.M
	vO = m.ExcPending
	if vO != 0 {
		goto a
	}
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = j2
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = j3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = j2
	Pm = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[984]))) = Pm
	Pn = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[985]))) = Pn
	Po = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[986]))) = Po
	Pp = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[987]))) = Pp
	Fn1071(m, b+19888, b+8096, b+8080)
	a = m.M
	vP = m.ExcPending
	if vP != 0 {
		goto a
	}
	Pq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[988]))) = Pq
	Pr = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[989]))) = Pr
	Ps = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[990]))) = Ps
	Pt = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[991]))) = Pt
	Pu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[992]))) = Pu
	Pv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[993]))) = Pv
	Pw = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[994]))) = Pw
	Px = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[995]))) = Px
	Fn434(m, b+19888, l1, b+8064, b+8048, b+8032, b+8016)
	a = m.M
	vQ = m.ExcPending
	if vQ != 0 {
		goto a
	}
	Py = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[996]))) = Py
	Pz = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[997]))) = Pz
	Fn3806(m, b+19888, b+8000, 146088, 1657016)
	a = m.M
	vR = m.ExcPending
	if vR != 0 {
		goto a
	}
	PA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = PA
	PB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = PB
	vS = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if vS == 0 {
		goto fg
	}
	PC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[998]))) = PC
	PD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[999]))) = PD
	PE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1000]))) = PE
	PF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1001]))) = PF
	bH = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[998])))
	if bH < 6 {
		goto aU
	}
	if bH&2147483519 == 67 {
		goto aU
	}
	agY = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[999])))
	if base.B2i32(bH != 7)|base.B2i32(base.I32_trunc_sat_f64_u(agY) != 0) != 0 {
		bI = b + 7984
		goto fh
	}
aU:
	bI = b + 7968
fh:
	PG = *(*int64)(unsafe.Add(a, uint32(bI)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = PG
	PH = *(*int64)(unsafe.Add(a, uint32(bI)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = PH
	goto b
fi:
	OU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = OU
	OV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = OV
	OW = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = OW
	OX = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = OX
	OY = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1002]))) = OY
	OZ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1003]))) = OZ
	Fn3806(m, b+19888, b+8288, 86568, 1656800)
	a = m.M
	vK = m.ExcPending
	if vK != 0 {
		goto a
	}
	jY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = jY
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = jZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = jZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = jY
	O0 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1004]))) = O0
	O1 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1005]))) = O1
	Fn3806(m, b+19888, b+8272, 150192, 1656872)
	a = m.M
	vL = m.ExcPending
	if vL != 0 {
		goto a
	}
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = j0
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = j1
	O2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1006]))) = O2
	O3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1007]))) = O3
	O4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1008]))) = O4
	O5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1009]))) = O5
	O6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1010]))) = O6
	O7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1011]))) = O7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1012]))) = j0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1013]))) = j1
	O8 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1014]))) = O8
	O9 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1015]))) = O9
	Fn435(m, b+19888, l1, b+8256, b+8240, b+8224, b+8208, b+8192)
	a = m.M
	vM = m.ExcPending
	if vM != 0 {
		goto a
	}
	Pa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = Pa
	Pb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = Pb
	vN = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if vN == 0 {
		goto fj
	}
	Pc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1016]))) = Pc
	Pd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1017]))) = Pd
	Pe = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1018]))) = Pe
	Pf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1019]))) = Pf
	bF = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1016])))
	if bF < 6 {
		goto aV
	}
	if bF&2147483519 == 67 {
		goto aV
	}
	agX = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1017])))
	if base.B2i32(bF != 7)|base.B2i32(base.I32_trunc_sat_f64_u(agX) != 0) != 0 {
		bG = b + 8176
		goto fk
	}
aV:
	bG = b + 8160
fk:
	Pg = *(*int64)(unsafe.Add(a, uint32(bG)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Pg
	Ph = *(*int64)(unsafe.Add(a, uint32(bG)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Ph
	goto b
fl:
	N9 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = N9
	Oa = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = Oa
	Ob = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1020]))) = Ob
	Oc = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1021]))) = Oc
	Fn3806(m, b+19888, b+8672, 147208, 1656440)
	a = m.M
	vz = m.ExcPending
	if vz != 0 {
		goto a
	}
	jM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = jN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1022]))) = jN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1023]))) = jM
	Fn3806(m, b+19888, b+8656, 96992, 1656512)
	a = m.M
	vA = m.ExcPending
	if vA != 0 {
		goto a
	}
	jO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = jP
	Od = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1024]))) = Od
	Oe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1025]))) = Oe
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1026]))) = jP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1027]))) = jO
	Fn402(m, b+19888, l1, b+8640, b+8624)
	a = m.M
	vB = m.ExcPending
	if vB != 0 {
		goto a
	}
	Of = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1028]))) = Of
	Og = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1029]))) = Og
	Fn3806(m, b+19888, b+8608, 150192, 1656584)
	a = m.M
	vC = m.ExcPending
	if vC != 0 {
		goto a
	}
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = jR
	jS = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1030]))) = jS
	jT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1031]))) = jT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1032]))) = jT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1033]))) = jS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = jR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = jQ
	Oh = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1034]))) = Oh
	Oi = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1035]))) = Oi
	vD = Fn3804(m, b+8592, b+8576)
	a = m.M
	if vD == 0 {
		goto fm
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = 37
	Oj = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = Oj
	Ok = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = Ok
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = base.F64_convert_i32_u(l1)
	e0 = d + l1
	jU = int64(*(*uint8)(unsafe.Add(a, uint32(e0)+uint32(_consts[790]))))
	agV = *(*float64)(unsafe.Add(a, uint32(e0)+uint32(_consts[792])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = agV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = jU
	O = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1036]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1037]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1038]))) = O
	jV = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1039]))) = jV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1040]))) = jU
	Ol = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1041]))) = Ol
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1042]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1043]))) = O
	Om = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	On = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1044]))) = jV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1045]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1046]))) = On
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1047]))) = Om
	Oo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1048]))) = Oo
	Op = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1049]))) = Op
	Oq = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1050]))) = Oq
	Or = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1051]))) = Or
	Fn2507(m, b+19888, b+8560, b+8544, b+8528, b+8512, b+8496, b+8480)
	a = m.M
	vE = m.ExcPending
	if vE != 0 {
		goto a
	}
	Os = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = Os
	Ot = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = Ot
	vF = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	if vF == 0 {
		goto dM
	}
	Ou = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1052]))) = Ou
	Ov = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1053]))) = Ov
	Ow = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1054]))) = Ow
	Ox = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1055]))) = Ox
	Fn1559(m, b+19888, b+8464, 146088, b+8448, 1656656, 1)
	a = m.M
	vG = m.ExcPending
	if vG != 0 {
		goto a
	}
	jW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = jW
	jX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = jX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = jX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = jW
fn:
	OI = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1056]))) = OI
	OJ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1057]))) = OJ
	Fn3806(m, b+19888, b+8368, 146088, 1656728)
	a = m.M
	vI = m.ExcPending
	if vI != 0 {
		goto a
	}
	OK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = OK
	OL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = OL
	vJ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if vJ == 0 {
		goto fo
	}
	OM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1058]))) = OM
	ON = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1059]))) = ON
	OO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1060]))) = OO
	OP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1061]))) = OP
	bD = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1058])))
	if bD < 6 {
		goto aW
	}
	if bD&2147483519 == 67 {
		goto aW
	}
	agW = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1059])))
	if base.B2i32(bD != 7)|base.B2i32(base.I32_trunc_sat_f64_u(agW) != 0) != 0 {
		bE = b + 8352
		goto fp
	}
aW:
	bE = b + 8336
fp:
	OQ = *(*int64)(unsafe.Add(a, uint32(bE)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = OQ
	OR = *(*int64)(unsafe.Add(a, uint32(bE)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = OR
	goto b
fq:
	NT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1062]))) = NT
	NU = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1063]))) = NU
	NV = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1064]))) = NV
	NW = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1065]))) = NW
	NX = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1066]))) = NX
	NY = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1067]))) = NY
	Fn1393(m, b+19888, l1, b+8784, b+8768, b+8752)
	a = m.M
	vx = m.ExcPending
	if vx != 0 {
		goto a
	}
	NZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = NZ
	N0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = N0
	vy = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if vy == 0 {
		goto fr
	}
	N1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1068]))) = N1
	N2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1069]))) = N2
	N3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1070]))) = N3
	N4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1071]))) = N4
	bB = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1068])))
	if bB < 6 {
		goto aX
	}
	if bB&2147483519 == 67 {
		goto aX
	}
	agU = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1069])))
	if base.B2i32(bB != 7)|base.B2i32(base.I32_trunc_sat_f64_u(agU) != 0) != 0 {
		bC = b + 8736
		goto fs
	}
aX:
	bC = b + 8720
fs:
	N5 = *(*int64)(unsafe.Add(a, uint32(bC)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N5
	N6 = *(*int64)(unsafe.Add(a, uint32(bC)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = N6
	goto b
ft:
	jn = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1072]))) = jn
	jo = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1073]))) = jo
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1074]))) = jo
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1075]))) = jn
	MN = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1076]))) = MN
	MO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1077]))) = MO
	eT = Fn3804(m, b+9328, b+9312)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = base.F64_convert_i32_s(eT)
	if eT == 0 {
		goto fu
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = base.F64_convert_i32_u(l1)
	eU = d + l1
	MP = int64(*(*uint8)(unsafe.Add(a, uint32(eU)+3600)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = MP
	agO = *(*float64)(unsafe.Add(a, uint32(eU)+3592))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = agO
fu:
	cV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = cV
	MQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = MQ
	if 1 < uint64(cV+-1) {
		goto fv
	}
	pB = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	pC = float64(0)
	if base.F64_gt(pB, pC)|base.F64_lt(pB, pC) == 1 {
		goto aY
	}
Q:
	vw = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if vw == 0 {
		goto fw
	}
	jK = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1078]))) = jK
	jL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1079]))) = jL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1080]))) = jL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1081]))) = jK
	NP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1082]))) = NP
	NQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1083]))) = NQ
	bz = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1081])))
	if bz < 6 {
		goto aZ
	}
	if bz&2147483519 == 67 {
		goto aZ
	}
	agT = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1080])))
	if base.B2i32(bz != 7)|base.B2i32(base.I32_trunc_sat_f64_u(agT) != 0) != 0 {
		bA = b + 8848
		goto fx
	}
aZ:
	bA = b + 8832
fx:
	NR = *(*int64)(unsafe.Add(a, uint32(bA)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = NR
	NS = *(*int64)(unsafe.Add(a, uint32(bA)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = NS
	goto b
fy:
	iO = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1084]))) = iO
	iP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1085]))) = iP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1086]))) = iP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1087]))) = iO
	KZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1088]))) = KZ
	K0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1089]))) = K0
	eJ = Fn3804(m, b+10720, b+10704)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = base.F64_convert_i32_s(eJ)
	if eJ == 0 {
		goto fz
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = base.F64_convert_i32_u(l1)
	eK = d + l1
	K1 = int64(*(*uint8)(unsafe.Add(a, uint32(eK)+3600)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = K1
	agI = *(*float64)(unsafe.Add(a, uint32(eK)+3592))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = agI
fz:
	cS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = cS
	K2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = K2
	if 1 < uint64(cS+-1) {
		goto fA
	}
	pn = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	po = float64(0)
	if base.F64_gt(pn, po)|base.F64_lt(pn, po) == 1 {
		goto a0
	}
R:
	Mt = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1090]))) = Mt
	Mu = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1091]))) = Mu
	Fn753(m, b+19888, l1, b+10000)
	a = m.M
	u0 = m.ExcPending
	if u0 != 0 {
		goto a
	}
	Mv = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1092]))) = Mv
	Mw = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1093]))) = Mw
	Fn3806(m, b+19888, b+9984, 86568, 1654496)
	a = m.M
	u1 = m.ExcPending
	if u1 != 0 {
		goto a
	}
	jc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = jd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = jd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = jc
	Mx = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1094]))) = Mx
	My = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1095]))) = My
	Fn3806(m, b+19888, b+9968, 150192, 1654568)
	a = m.M
	u2 = m.ExcPending
	if u2 != 0 {
		goto a
	}
	je = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = je
	jf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = jf
	jg = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1096]))) = jg
	jh = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1097]))) = jh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1098]))) = jh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1099]))) = jg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = jf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = je
	Mz = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1100]))) = Mz
	MA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1101]))) = MA
	u3 = Fn3804(m, b+9952, b+9936)
	a = m.M
	if u3 != 0 {
		goto fB
	}
	MB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1102]))) = MB
	MC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1103]))) = MC
	Fn3806(m, b+19888, b+9920, 159616, 1654640)
	a = m.M
	u4 = m.ExcPending
	if u4 != 0 {
		goto a
	}
	ji = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = jj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = jj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ji
fC:
	MD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = MD
	ME = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ME
	MF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1104]))) = MF
	MG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1105]))) = MG
	Fn3806(m, b+19888, b+9904, 90728, 1654712)
	a = m.M
	u5 = m.ExcPending
	if u5 != 0 {
		goto a
	}
	jk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = jl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = jl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = jk
	MH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1106]))) = MH
	MI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1107]))) = MI
	MJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1108]))) = MJ
	MK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1109]))) = MK
	Fn920(m, b+15584, b+9888, b+9872)
	a = m.M
	u6 = m.ExcPending
	if u6 != 0 {
		goto a
	}
	jm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1110])))
	if 1 < uint64(jm+-1) {
		goto fD
	}
	pz = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1111])))
	pA = float64(0)
	if base.F64_gt(pz, pA)|base.F64_lt(pz, pA) == 1 {
		goto a1
	}
	goto L
fE:
	JU = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1112]))) = JU
	JV = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1113]))) = JV
	Fn753(m, b+19888, l1, b+11616)
	a = m.M
	t2 = m.ExcPending
	if t2 != 0 {
		goto a
	}
	is = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1114]))) = is
	it = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1115]))) = it
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1116]))) = is
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1117]))) = it
	JW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1118]))) = JW
	JX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1119]))) = JX
	eD = Fn3804(m, b+11600, b+11584)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = base.F64_convert_i32_s(eD)
	if eD == 0 {
		goto fF
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = base.F64_convert_i32_u(l1)
	eE = d + l1
	JY = int64(*(*uint8)(unsafe.Add(a, uint32(eE)+3600)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = JY
	agD = *(*float64)(unsafe.Add(a, uint32(eE)+3592))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = agD
fF:
	cR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = cR
	JZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = JZ
	if 1 < uint64(cR+-1) {
		goto fG
	}
	pg = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	ph = float64(0)
	if base.F64_gt(pg, ph)|base.F64_lt(pg, ph) == 1 {
		goto a2
	}
	goto n
fH:
	Jb = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1120]))) = Jb
	Jc = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1121]))) = Jc
	Jd = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1122]))) = Jd
	Je = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1123]))) = Je
	Fn1071(m, b+19888, b+12224, b+12208)
	a = m.M
	tN = m.ExcPending
	if tN != 0 {
		goto a
	}
	id = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1124]))) = id
	ie = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1125]))) = ie
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1126]))) = id
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1127]))) = ie
	Jf = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1128]))) = Jf
	Jg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1129]))) = Jg
	tO = Fn3804(m, b+12192, b+12176)
	a = m.M
	if tO == 0 {
		goto fI
	}
	Jh = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1130]))) = Jh
	Ji = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1131]))) = Ji
	Fn3806(m, b+19888, b+12160, 86568, 1645136)
	a = m.M
	tP = m.ExcPending
	if tP != 0 {
		goto a
	}
	ig = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = ih
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ih
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = ig
	Jj = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1132]))) = Jj
	Jk = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1133]))) = Jk
	Fn3806(m, b+19888, b+12144, 150192, 1645208)
	a = m.M
	tQ = m.ExcPending
	if tQ != 0 {
		goto a
	}
	ii = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ij
	aR = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1134]))) = aR
	aS = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1135]))) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1136]))) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1137]))) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1138]))) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1139]))) = aS
	Jl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1140]))) = Jl
	Jm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1141]))) = Jm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1142]))) = ij
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1143]))) = ii
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1144]))) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1145]))) = aR
	Fn342(m, b+19888, l1, b+12128, b+12112, b+12096, b+12080)
	a = m.M
	tR = m.ExcPending
	if tR != 0 {
		goto a
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = cQ
	Jn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(l6))) = Jn
	if 1 < uint64(cQ+-1) {
		goto fJ
	}
	pe = *(*float64)(unsafe.Add(a, uint32(l6)))
	pf = float64(0)
	if base.F64_gt(pe, pf)|base.F64_lt(pe, pf) == 1 {
		goto a3
	}
	goto H
al:
	IL = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = IL
	IM = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = IM
	Fn3806(m, b+19888, b+1744, 86568, 1639160)
	a = m.M
	tI = m.ExcPending
	if tI != 0 {
		goto a
	}
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ia
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = ia
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = h9
	IN = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = IN
	IO = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = IO
	Fn3806(m, b+19888, b+1728, 150192, 1639232)
	a = m.M
	tJ = m.ExcPending
	if tJ != 0 {
		goto a
	}
	ib = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = ic
	IP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = IP
	IQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = IQ
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = ic
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = ib
	Fn1070(m, b+17552, l1, b+1712, b+1696)
	a = m.M
	tK = m.ExcPending
	if tK != 0 {
		goto a
	}
	IR = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = IR
	IS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = IS
	IT = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = IT
	IU = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = IU
	IV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = IV
	IW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = IW
	IX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = IX
	IY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = IY
	IZ = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = IZ
	I0 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = I0
	Fn1374(m, b+19888, l1, b+1680, b+1664, b+1648, b+1632, b+1616)
	a = m.M
	tL = m.ExcPending
	if tL != 0 {
		goto a
	}
	I1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = I1
	I2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = I2
	tM = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if tM == 0 {
		goto fK
	}
	I3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = I3
	I4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = I4
	I5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = I5
	I6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = I6
	bo = b + 1600
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	if bp < 6 {
		goto a4
	}
	if bp&2147483519 == 67 {
		goto a4
	}
	agC = *(*float64)(unsafe.Add(a, uint32(bo)))
	if base.B2i32(bp != 7)|base.B2i32(base.I32_trunc_sat_f64_u(agC) != 0) != 0 {
		bq = bo
		goto fL
	}
a4:
	bq = b + 1584
fL:
	I7 = *(*int64)(unsafe.Add(a, uint32(bq)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I7
	I8 = *(*int64)(unsafe.Add(a, uint32(bq)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = I8
	goto b
ak:
	Il = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = Il
	Im = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = Im
	In = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = In
	Io = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = Io
	Ip = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = Ip
	Iq = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = Iq
	Fn3806(m, b+19888, b+1568, 86568, 1639016)
	a = m.M
	tE = m.ExcPending
	if tE != 0 {
		goto a
	}
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = h6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = h5
	Ir = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = Ir
	Is = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = Is
	Fn3806(m, b+19888, b+1552, 150192, 1639088)
	a = m.M
	tF = m.ExcPending
	if tF != 0 {
		goto a
	}
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = h8
	It = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = It
	Iu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = Iu
	Iv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = Iv
	Iw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = Iw
	Ix = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = Ix
	Iy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = Iy
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = h7
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = h8
	Iz = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = Iz
	IA = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = IA
	Fn439(m, b+19888, l1, b+1536, b+1520, b+1504, b+1488, b+1472)
	a = m.M
	tG = m.ExcPending
	if tG != 0 {
		goto a
	}
	IB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = IB
	IC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = IC
	tH = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if tH == 0 {
		goto fM
	}
	ID = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = ID
	IE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = IE
	IF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = IF
	IG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = IG
	bl = b + 1456
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	if bm < 6 {
		goto a5
	}
	if bm&2147483519 == 67 {
		goto a5
	}
	agB = *(*float64)(unsafe.Add(a, uint32(bl)))
	if base.B2i32(bm != 7)|base.B2i32(base.I32_trunc_sat_f64_u(agB) != 0) != 0 {
		bn = bl
		goto fN
	}
a5:
	bn = b + 1440
fN:
	IH = *(*int64)(unsafe.Add(a, uint32(bn)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = IH
	II = *(*int64)(unsafe.Add(a, uint32(bn)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = II
	goto b
aj:
	HC = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = HC
	HD = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = HD
	Fn3806(m, b+19888, b+1424, 150192, 1606328)
	a = m.M
	to = m.ExcPending
	if to != 0 {
		goto a
	}
	hU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = hV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = hV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = hU
	HE = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = HE
	HF = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = HF
	Fn3806(m, b+19888, b+1408, 157384, 1606400)
	a = m.M
	tp = m.ExcPending
	if tp != 0 {
		goto a
	}
	hW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = hX
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = hX
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = hW
	Fn1286(m, b+19888, l1, b+1392)
	a = m.M
	tq = m.ExcPending
	if tq != 0 {
		goto a
	}
	cN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = cN
	HG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(l4))) = HG
	o8 = *(*float64)(unsafe.Add(a, uint32(l4)))
	hY = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = hY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = hY
	r = d + l1
	o9 = *(*float64)(unsafe.Add(a, uint32(r)+120))
	cO = int64(*(*uint8)(unsafe.Add(a, uint32(r)+128)))
	if cO != 7 {
		goto fO
	}
	if base.I32_trunc_sat_f64_u(o9) == 0 {
		cP = cN
		dB = o8
		goto a6
	}
fO:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = o9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = cO
	aQ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = aQ
	HH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = HH
	HI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = HI
	HJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = HJ
	Fn2464(m, b+19888, b+1376, b+1360, b+1344)
	a = m.M
	tr = m.ExcPending
	if tr != 0 {
		goto a
	}
	ts = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	if ts != 0 {
		goto fP
	}
	agz = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	if base.I32_trunc_sat_f64_u(agz) == 0 {
		cP = cN
		dB = o8
		goto a6
	}
fP:
	HK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = HK
	HL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = HL
	Fn3806(m, b+19872, b+1328, 91560, 1361024)
	a = m.M
	tt = m.ExcPending
	if tt != 0 {
		goto a
	}
	agA = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	HM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	cP = HM
	dB = agA
a6:
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = cP
	*(*float64)(unsafe.Add(a, uint32(l4))) = dB
	tu = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if tu == 0 {
		goto dV
	}
	HN = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = HN
	HO = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = HO
	HP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = HP
	HQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = HQ
	Fn1559(m, b+19888, b+1312, 86568, b+1296, 1606472, 1)
	a = m.M
	tv = m.ExcPending
	if tv != 0 {
		goto a
	}
	HR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = HR
	HS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = HS
	eC = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if eC != 33 {
		goto fQ
	}
	HT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = HT
	HU = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = HU
	Fn1896(m, b+16592, b+1280)
	a = m.M
	HV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1146])))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = HV
	HW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1147])))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = HW
	tw = Fn3786(m, b+1264, 26696, 8)
	a = m.M
	dC = base.F64_convert_i32_s(tw)
fR:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = dC
	if base.F64_eq(dC, float64(0)) != 0 {
		goto fS
	}
	HX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = HX
	HY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = HY
	Fn754(m, b+19888, b+336)
	a = m.M
	tx = m.ExcPending
	if tx != 0 {
		goto a
	}
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	if 1 < uint64(hZ+-1) {
		goto fT
	}
	pb = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	pc = float64(0)
	if base.F64_gt(pb, pc)|base.F64_lt(pb, pc) == 1 {
		goto a7
	}
	goto A
t:
	he = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1148]))) = he
	GV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1149]))) = GV
	GW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1150]))) = GW
	hf = 4628011567076605952
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1151]))) = hf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1152]))) = hf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1153]))) = he
	s2 = Fn3804(m, b+12256, b+12240)
	a = m.M
	if s2 != 0 {
		goto fH
	}
	hg = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1154]))) = hg
	GX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1155]))) = GX
	GY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1156]))) = GY
	hh = 4628293042053316608
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1157]))) = hh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1158]))) = hh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1159]))) = hg
	s3 = Fn3804(m, b+11648, b+11632)
	a = m.M
	if s3 != 0 {
		goto fE
	}
	hi = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1160]))) = hi
	GZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1161]))) = GZ
	G1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1162]))) = G1
	hj = 4617315517961601024
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1163]))) = hj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1164]))) = hj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1165]))) = hi
	s4 = Fn3804(m, b+10752, b+10736)
	a = m.M
	if s4 != 0 {
		goto fy
	}
	hk = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1166]))) = hk
	G2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1167]))) = G2
	G3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1168]))) = G3
	hl = 4618441417868443648
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1169]))) = hl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1170]))) = hl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1171]))) = hk
	s5 = Fn3804(m, b+9360, b+9344)
	a = m.M
	if s5 != 0 {
		goto ft
	}
	hm = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1172]))) = hm
	G4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1173]))) = G4
	G5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1174]))) = G5
	hn = 4623507967449235456
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1175]))) = hn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1176]))) = hn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1177]))) = hm
	s6 = Fn3804(m, b+8816, b+8800)
	a = m.M
	if s6 != 0 {
		goto fq
	}
	ho = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1178]))) = ho
	G6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1179]))) = G6
	G7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1180]))) = G7
	hp = 4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1181]))) = hp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1182]))) = hp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1183]))) = ho
	s7 = Fn3804(m, b+8704, b+8688)
	a = m.M
	if s7 != 0 {
		goto fl
	}
	hq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1184]))) = hq
	G8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1185]))) = G8
	G9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1186]))) = G9
	hr = 4622382067542392832
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1187]))) = hr
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1188]))) = hr
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1189]))) = hq
	s8 = Fn3804(m, b+8320, b+8304)
	a = m.M
	if s8 != 0 {
		goto fi
	}
	hs = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1190]))) = hs
	Ha = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1191]))) = Ha
	Hb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1192]))) = Hb
	ht = 4619567317775286272
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1193]))) = ht
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1194]))) = ht
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1195]))) = hs
	s9 = Fn3804(m, b+8144, b+8128)
	a = m.M
	if s9 != 0 {
		goto ff
	}
	hu = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1196]))) = hu
	Hc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1197]))) = Hc
	Hd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1198]))) = Hd
	hv = 4620693217682128896
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1199]))) = hv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1200]))) = hv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1201]))) = hu
	ta = Fn3804(m, b+7952, b+7936)
	a = m.M
	if ta != 0 {
		goto fc
	}
	hw = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1202]))) = hw
	He = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1203]))) = He
	Hf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1204]))) = Hf
	hx = 4622945017495814144
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1205]))) = hx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1206]))) = hx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1207]))) = hw
	tb = Fn3804(m, b+7776, b+7760)
	a = m.M
	if tb != 0 {
		goto e3
	}
	hy = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1208]))) = hy
	Hg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1209]))) = Hg
	Hh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1210]))) = Hh
	hz = 4621819117588971520
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1211]))) = hz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1212]))) = hz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1213]))) = hy
	tc = Fn3804(m, b+7360, b+7344)
	a = m.M
	if tc != 0 {
		goto e0
	}
	hA = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1214]))) = hA
	Hi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1215]))) = Hi
	Hj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1216]))) = Hj
	hB = 4621256167635550208
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1217]))) = hB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1218]))) = hB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1219]))) = hA
	td = Fn3804(m, b+7248, b+7232)
	a = m.M
	if td != 0 {
		goto eR
	}
	hC = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1220]))) = hC
	Hk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1221]))) = Hk
	Hl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1222]))) = Hl
	hD = 4624070917402656768
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1223]))) = hD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1224]))) = hD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1225]))) = hC
	te = Fn3804(m, b+6704, b+6688)
	a = m.M
	if te != 0 {
		goto eO
	}
	hE = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1226]))) = hE
	Hm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1227]))) = Hm
	Hn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1228]))) = Hn
	hF = 4624633867356078080
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1229]))) = hF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1230]))) = hF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1231]))) = hE
	tf = Fn3804(m, b+6528, b+6512)
	a = m.M
	if tf != 0 {
		goto eL
	}
	hG = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1232]))) = hG
	Ho = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1233]))) = Ho
	Hp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1234]))) = Hp
	hH = 4626041242239631360
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1235]))) = hH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1236]))) = hH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1237]))) = hG
	tg = Fn3804(m, b+6352, b+6336)
	a = m.M
	if tg != 0 {
		goto eI
	}
	hI = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1238]))) = hI
	Hq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1239]))) = Hq
	Hr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1240]))) = Hr
	hJ = 4629418941960159232
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1241]))) = hJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1242]))) = hJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1243]))) = hI
	th = Fn3804(m, b+6240, b+6224)
	a = m.M
	if th != 0 {
		goto eF
	}
	hK = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1244]))) = hK
	Hs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1245]))) = Hs
	Ht = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1246]))) = Ht
	hL = 4626885667169763328
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1247]))) = hL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1248]))) = hL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1249]))) = hK
	ti = Fn3804(m, b+6128, b+6112)
	a = m.M
	if ti != 0 {
		goto eC
	}
	hM = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1250]))) = hM
	Hu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1251]))) = Hu
	Hv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1252]))) = Hv
	hN = 4627448617123184640
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1253]))) = hN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1254]))) = hN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1255]))) = hM
	tj = Fn3804(m, b+5984, b+5968)
	a = m.M
	if tj != 0 {
		goto el
	}
	hO = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1256]))) = hO
	Hw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1257]))) = Hw
	Hx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1258]))) = Hx
	hP = 4629137466983448576
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1259]))) = hP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1260]))) = hP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1261]))) = hO
	tk = Fn3804(m, b+4720, b+4704)
	a = m.M
	if tk != 0 {
		goto dZ
	}
	hQ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1262]))) = hQ
	Hy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = Hy
	Hz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = Hz
	hR = 4628855992006737920
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1263]))) = hR
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = hR
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = hQ
	tl = Fn3804(m, b+3680, b+3664)
	a = m.M
	if tl == 0 {
		goto dW
	}
	HA = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = HA
	HB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = HB
	Fn3806(m, b+19888, b+3648, 150192, 1664720)
	a = m.M
	tm = m.ExcPending
	if tm != 0 {
		goto a
	}
	hS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = hT
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = hT
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = hS
	Fn3692(m, b+3632)
	a = m.M
	tn = m.ExcPending
	if tn != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b2:
	aw = base.I32_trunc_sat_f64_u(ap)
	ak = base.I32_wrap_i64(cM)
	if ak != 1 {
		goto fU
	}
	if aw == 16 {
		goto aj
	}
fU:
	s1 = base.B2i32(ak != 1)
	if ak != 1 {
		goto fV
	}
	if aw == 0 {
		goto ak
	}
fV:
	if ak != 1 {
		goto fW
	}
	if aw == 1 {
		goto al
	}
fW:
	if ak != 1 {
		goto t
	}
	if aw == 3 {
		goto b3
	}
	goto t
fQ:
	if eC == 6 {
		goto fX
	}
	pa = float64(0)
fY:
	dC = pa
	goto fR
fX:
	pa = float64(1)
	goto fY
fS:
	pd = *(*float64)(unsafe.Add(a, uint32(l4)))
	tD = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	switch tD {
	case 0:
		goto fZ
	default:
		goto G
	case 7:
		goto f0
	}
a7:
	H1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = H1
	H2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = H2
	H3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = H3
	H4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = H4
	Fn1070(m, b+19888, l1, b+304, b+288)
	a = m.M
	tz = m.ExcPending
	if tz != 0 {
		goto a
	}
	H5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = H5
	H6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = H6
	tA = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if tA == 0 {
		goto dU
	}
	h0 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1264]))) = h0
	h1 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1265]))) = h1
	H7 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	H8 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = h1
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = h0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = H8
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = H7
	Fn1559(m, b+19888, b+272, 86328, b+256, 1606544, 1)
	a = m.M
	tB = m.ExcPending
	if tB != 0 {
		goto a
	}
	H9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = H9
	Ia = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = Ia
	h2 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = h2
	h3 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = h3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1266]))) = h2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1267]))) = h3
	Ib = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = Ib
	Ic = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Ic
	Id = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Id
	Ie = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Ie
	If = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = If
	Ig = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Ig
	Ih = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Ih
	Ii = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Ii
	Fn1374(m, b+19888, l1, b+240, b+224, b+208, b+192, b+176)
	a = m.M
	tC = m.ExcPending
	if tC != 0 {
		goto a
	}
	Ij = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = Ij
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(l5))) = h4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = h4
	Ik = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = Ik
	goto g
fT:
	if hZ == 0 {
		goto A
	}
	HZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = HZ
	H0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = H0
	ty = Fn3680(m, b+320)
	a = m.M
	if ty == 0 {
		goto A
	}
	goto a7
fZ:
	if base.I32_trunc_sat_f64_u(pd) != 0 {
		goto G
	}
	goto d
f0:
	if base.I32_trunc_sat_f64_u(pd) == 0 {
		goto d
	}
	goto G
fM:
	IJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = IJ
	IK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = IK
	goto b
fK:
	I9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I9
	Ja = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Ja
	goto b
fI:
	Jw = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = Jw
	Jx = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Jx
	Jy = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1268]))) = Jy
	Jz = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1269]))) = Jz
	Fn3806(m, b+19888, b+11840, 86568, 1645640)
	a = m.M
	tV = m.ExcPending
	if tV != 0 {
		goto a
	}
	ik = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = il
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = il
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ik
	JA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1270]))) = JA
	JB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1271]))) = JB
	Fn3806(m, b+19888, b+11824, 159616, 1645712)
	a = m.M
	tW = m.ExcPending
	if tW != 0 {
		goto a
	}
	im = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = im
	in = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = in
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = in
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = im
	JC = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1272]))) = JC
	JD = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1273]))) = JD
	Fn3806(m, b+19888, b+11808, 150192, 1645784)
	a = m.M
	tX = m.ExcPending
	if tX != 0 {
		goto a
	}
	io = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = io
	ip = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ip
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ip
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = io
	JE = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1274]))) = JE
	JF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1275]))) = JF
	Fn3806(m, b+19888, b+11792, 149152, 1645856)
	a = m.M
	tY = m.ExcPending
	if tY != 0 {
		goto a
	}
	iq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = ir
	JG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1276]))) = JG
	JH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1277]))) = JH
	JI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1278]))) = JI
	JJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1279]))) = JJ
	JK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1280]))) = JK
	JL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1281]))) = JL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1282]))) = iq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1283]))) = ir
	Fn342(m, b+19888, l1, b+11776, b+11760, b+11744, b+11728)
	a = m.M
	tZ = m.ExcPending
	if tZ != 0 {
		goto a
	}
	JM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = JM
	JN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = JN
	t0 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	if t0 == 0 {
		goto dS
	}
	JO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1284]))) = JO
	JP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1285]))) = JP
	JQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1286]))) = JQ
	JR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1287]))) = JR
	Fn1559(m, b+19888, b+11712, 149152, b+11696, 1645928, 1)
	a = m.M
	t1 = m.ExcPending
	if t1 != 0 {
		goto a
	}
	JS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = JS
	JT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = JT
	cf = b + 17600
	goto aB
a3:
	tT = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if tT == 0 {
		goto dT
	}
	Jq = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1288]))) = Jq
	Jr = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1289]))) = Jr
	Js = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1290]))) = Js
	Jt = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1291]))) = Jt
	Fn1559(m, b+19888, b+12048, 149152, b+12032, 1645280, 1)
	a = m.M
	tU = m.ExcPending
	if tU != 0 {
		goto a
	}
	Ju = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = Ju
	Jv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = Jv
	ao = b + 17680
	goto m
fJ:
	if cQ == 0 {
		goto H
	}
	Jo = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1292]))) = Jo
	Jp = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1293]))) = Jp
	tS = Fn3680(m, b+12064)
	a = m.M
	if tS == 0 {
		goto H
	}
	goto a3
a2:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = 37
	C = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = C
	f = d + l1
	iu = int64(*(*uint8)(unsafe.Add(a, uint32(f)+560)))
	agE = *(*float64)(unsafe.Add(a, uint32(f)+552))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = agE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = iu
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1294]))) = iu
	J2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1295]))) = J2
	Fn3806(m, b+19888, b+11552, 91560, 1646000)
	a = m.M
	t4 = m.ExcPending
	if t4 != 0 {
		goto a
	}
	iv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = iw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1296]))) = iw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1297]))) = iv
	Fn751(m, b+19888, b+11536)
	a = m.M
	t5 = m.ExcPending
	if t5 != 0 {
		goto a
	}
	J3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = J3
	J4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = J4
	Fn752(m, b+17552, l1)
	a = m.M
	t6 = m.ExcPending
	if t6 != 0 {
		goto a
	}
	J5 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = J5
	J6 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = J6
	J7 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1298]))) = J7
	J8 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1299]))) = J8
	Fn3806(m, b+19888, b+11520, 86568, 1646072)
	a = m.M
	t7 = m.ExcPending
	if t7 != 0 {
		goto a
	}
	ix = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = iy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = iy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ix
	J9 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1300]))) = J9
	Ka = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1301]))) = Ka
	Fn3806(m, b+19888, b+11504, 150192, 1646144)
	a = m.M
	t8 = m.ExcPending
	if t8 != 0 {
		goto a
	}
	iz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = iA
	iB = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1302]))) = iB
	iC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1303]))) = iC
	Kb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1304]))) = Kb
	Kc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1305]))) = Kc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1306]))) = iA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1307]))) = iz
	Kd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1308]))) = Kd
	Ke = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1309]))) = Ke
	Kf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1310]))) = Kf
	Kg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1311]))) = Kg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1312]))) = iB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1313]))) = iC
	Fn31(m, b+19888, l1, b+11488, b+11472, b+11456, b+11440, b+11424)
	a = m.M
	t9 = m.ExcPending
	if t9 != 0 {
		goto a
	}
	Kh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = Kh
	Ki = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = Ki
	ua = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	if ua == 0 {
		goto dR
	}
	Kj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1314]))) = Kj
	Kk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1315]))) = Kk
	Kl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1316]))) = Kl
	Km = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1317]))) = Km
	Fn1559(m, b+19888, b+11408, 147208, b+11392, 1646216, 1)
	a = m.M
	ub = m.ExcPending
	if ub != 0 {
		goto a
	}
	iD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = iE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = C
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = iD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = iE
	br = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3648)))
	agF = *(*float64)(unsafe.Add(a, uint32(f)+3640))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = agF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = base.I64_extend_i32_u(br) & 255
	if 1 < uint32((br+-1)&255) {
		goto f1
	}
	pi = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	pj = float64(0)
	if base.F64_gt(pi, pj)|base.F64_lt(pi, pj) != 1 {
		goto S
	}
a8:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = C
	agG = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(f)+3720)) = agG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = 37
	KO = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*uint8)(unsafe.Add(a, uint32(f)+3728)) = uint8(KO)
	um = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if uint32(um) < 3 {
		goto f2
	}
	Fn3723(m, l1)
	a = m.M
f2:
	iL = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = iL
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = C
	un = 2
	*(*uint8)(unsafe.Add(a, uint32(f)+3744)) = uint8(un)
	*(*int64)(unsafe.Add(a, uint32(f)+3736)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = iL
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = C
	al = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3760)))
	dD = *(*float64)(unsafe.Add(a, uint32(f)+3752))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = base.I64_extend_i32_u(al) & 255
	KP = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1318]))) = KP
	KQ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1319]))) = KQ
	Fn3806(m, b+17424, b+11120, 86568, 1650752)
	a = m.M
	uo = m.ExcPending
	if uo != 0 {
		goto a
	}
	KR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1320]))) = KR
	KS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1321]))) = KS
	Fn756(m, b+19888, b+11104)
	a = m.M
	up = m.ExcPending
	if up != 0 {
		goto a
	}
	iM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	if 1 < uint64(iM+-1) {
		goto f3
	}
	pl = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	pm = float64(0)
	if base.F64_gt(pl, pm)|base.F64_lt(pl, pm) == 1 {
		goto a9
	}
	goto K
fG:
	if cR == 0 {
		goto n
	}
	J0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1322]))) = J0
	J1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1323]))) = J1
	t3 = Fn3680(m, b+11568)
	a = m.M
	if t3 == 0 {
		goto n
	}
	goto a2
S:
	Kp = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1324]))) = Kp
	Kq = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1325]))) = Kq
	Fn3806(m, b+17472, b+11360, 86568, 1650536)
	a = m.M
	ud = m.ExcPending
	if ud != 0 {
		goto a
	}
	Kr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = Kr
	Ks = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = Ks
	Kt = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1326]))) = Kt
	Ku = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1327]))) = Ku
	Fn3806(m, b+17440, b+11344, 150192, 1650608)
	a = m.M
	ue = m.ExcPending
	if ue != 0 {
		goto a
	}
	Kv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1328]))) = Kv
	Kw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1329]))) = Kw
	Kx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1330]))) = Kx
	Ky = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1331]))) = Ky
	Kz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1332]))) = Kz
	KA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1333]))) = KA
	KB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1334]))) = KB
	KC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1335]))) = KC
	Fn1329(m, b+19888, l1, b+11328, b+11312, b+11296, b+11280)
	a = m.M
	uf = m.ExcPending
	if uf != 0 {
		goto a
	}
	iF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = iG
	iH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1336]))) = iH
	iI = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1337]))) = iI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1338]))) = iH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1339]))) = iI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1340]))) = iG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1341]))) = iF
	eF = Fn3804(m, b+11264, b+11248)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = 2
	if eF != 0 {
		goto f4
	}
	pk = float64(1)
f5:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = pk
	if eF != 0 {
		goto f6
	}
	ug = 0
	uh = *(*int32)(unsafe.Add(a, _consts[435]))
	eG = Fn3674(m, ug, 6)
	a = m.M
	ui = *(*int32)(unsafe.Add(a, _consts[68]))
	eH = eG + ui
	*(*int32)(unsafe.Add(a, uint32(eH)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(eH))) = uh + 462
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = base.F64_convert_i32_u(eG)
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1342]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1343]))) = s
	iJ = 6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = iJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1344]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1345]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1346]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1347]))) = s
	iK = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1348]))) = iK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1349]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1350]))) = iJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1351]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1352]))) = s
	KD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1353]))) = KD
	KE = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1354]))) = KE
	KF = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1355]))) = KF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1356]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1357]))) = iK
	Fn885(m, b+17408, b+11232, l1, b+11216, b+11200, b+11184, b+11168)
	a = m.M
	uj = m.ExcPending
	if uj != 0 {
		goto a
	}
	uk = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	if uk == 0 {
		goto dQ
	}
	KG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1358]))) = KG
	KH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1359]))) = KH
	KI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1360]))) = KI
	KJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1361]))) = KJ
	Fn1559(m, b+17376, b+11152, 150048, b+11136, 1650680, 1)
	a = m.M
	ul = m.ExcPending
	if ul != 0 {
		goto a
	}
	KK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = KK
	KL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = KL
f6:
	KM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = KM
	KN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = KN
	goto a8
f1:
	if br&255 == 0 {
		goto S
	}
	Kn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1362]))) = Kn
	Ko = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1363]))) = Ko
	uc = Fn3680(m, b+11376)
	a = m.M
	if uc != 0 {
		goto a8
	}
	goto S
f4:
	pk = float64(0)
	goto f5
a9:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = C
	*(*uint8)(unsafe.Add(a, uint32(f)+3776)) = uint8(al)
	*(*float64)(unsafe.Add(a, uint32(f)+3768)) = dD
	if uint32(al&255) < 3 {
		goto f7
	}
	Fn3723(m, l1)
	a = m.M
f7:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = C
	KV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1364]))) = KV
	KW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1365]))) = KW
	Fn3806(m, b+17344, b+11072, 150808, 1650824)
	a = m.M
	ur = m.ExcPending
	if ur != 0 {
		goto a
	}
	KX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1366]))) = KX
	KY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1367]))) = KY
	Fn483(m, b+17328, l1, b+11056)
	a = m.M
	us = m.ExcPending
	if us != 0 {
		goto a
	}
	agH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*float64)(unsafe.Add(a, uint32(f)+3752)) = agH
	iN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*uint8)(unsafe.Add(a, uint32(f)+3760)) = uint8(iN)
	eI = b + 17328
	if uint32(base.I32_wrap_i64(iN)) <= 2 {
		aG = eI
		goto J
	}
	fW = eI
	goto aE
f3:
	if iM == 0 {
		goto K
	}
	KT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1368]))) = KT
	KU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1369]))) = KU
	uq = Fn3680(m, b+11088)
	a = m.M
	if uq == 0 {
		goto K
	}
	goto a9
a0:
	Fn752(m, b+17520, l1)
	a = m.M
	uu = m.ExcPending
	if uu != 0 {
		goto a
	}
	K5 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1370]))) = K5
	K6 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1371]))) = K6
	Fn3806(m, b+19888, b+10672, 86568, 1651184)
	a = m.M
	uv = m.ExcPending
	if uv != 0 {
		goto a
	}
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = iR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = iR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = iQ
	K7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1372]))) = K7
	K8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1373]))) = K8
	Fn3806(m, b+19888, b+10656, 180120, 1651256)
	a = m.M
	uw = m.ExcPending
	if uw != 0 {
		goto a
	}
	iS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = iT
	K9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1374]))) = K9
	La = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1375]))) = La
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1376]))) = iT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1377]))) = iS
	Fn233(m, b+19888, l1, b+10640, b+10624)
	a = m.M
	ux = m.ExcPending
	if ux != 0 {
		goto a
	}
	Lb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = Lb
	Lc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = Lc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = 37
	U = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = U
	h = d + l1
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(h)+3760)))
	agJ = *(*float64)(unsafe.Add(a, uint32(h)+3752))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = agJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = base.I64_extend_i32_u(bs) & 255
	eL = 1
	if uint32(eL) < uint32((bs+-1)&255) {
		goto f8
	}
	pp = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	pq = float64(0)
	bt = base.F64_gt(pp, pq) | base.F64_lt(pp, pq) ^ 1
ba:
	iU = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = iU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = iU
	dE = base.F64_convert_i32_u(bt)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = dE
	Lf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = Lf
	dF = float64(0)
	if base.F64_gt(dE, dF)|base.F64_lt(dE, dF) != 0 {
		goto f9
	}
	Lg = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1378]))) = Lg
	Lh = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1379]))) = Lh
	Fn3806(m, b+19888, b+10592, 86568, 1653992)
	a = m.M
	uz = m.ExcPending
	if uz != 0 {
		goto a
	}
	iV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = iW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = iW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = iV
	Li = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1380]))) = Li
	Lj = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1381]))) = Lj
	Fn3806(m, b+19888, b+10576, 150192, 1654064)
	a = m.M
	uA = m.ExcPending
	if uA != 0 {
		goto a
	}
	iX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = iY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = U
	iZ = int64(*(*uint8)(unsafe.Add(a, uint32(h)+3744)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = iZ
	agK = *(*float64)(unsafe.Add(a, uint32(h)+3736))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = agK
	Lk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1382]))) = Lk
	Ll = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1383]))) = Ll
	Lm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1384]))) = Lm
	Ln = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1385]))) = Ln
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1386]))) = iZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1387]))) = iY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1388]))) = iX
	Lo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1389]))) = Lo
	Fn482(m, b+17504, l1, b+10560, b+10544, b+10528, b+10512)
	a = m.M
	uB = m.ExcPending
	if uB != 0 {
		goto a
	}
	i0 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1390]))) = i0
	i1 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1391]))) = i1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1392]))) = i1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1393]))) = i0
	Lp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1394]))) = Lp
	Lq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1395]))) = Lq
	uC = Fn3804(m, b+10496, b+10480)
	a = m.M
	if uC != 0 {
		a6 = dF
		goto ga
	}
	uD = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if uD == 0 {
		goto dP
	}
	Lr = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1396]))) = Lr
	Ls = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1397]))) = Ls
	Lt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1398]))) = Lt
	Lu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1399]))) = Lu
	Fn1559(m, b+19888, b+10464, 147208, b+10448, 1654136, 1)
	a = m.M
	uE = m.ExcPending
	if uE != 0 {
		goto a
	}
	Lv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = Lv
	Lw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = Lw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = U
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(h)+3648)))
	agL = *(*float64)(unsafe.Add(a, uint32(h)+3640))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = agL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = base.I64_extend_i32_u(bu) & 255
	if 1 < uint32((bu+-1)&255) {
		goto gb
	}
	pr = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	ps = float64(0)
	if base.F64_gt(pr, ps)|base.F64_lt(pr, ps) != 1 {
		goto T
	}
bb:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = U
	agM = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(h)+3720)) = agM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = 37
	LY = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*uint8)(unsafe.Add(a, uint32(h)+3728)) = uint8(LY)
	uP = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if uint32(uP) < 3 {
		goto gc
	}
	Fn3723(m, l1)
	a = m.M
gc:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = U
	LZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1400]))) = LZ
	L0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1401]))) = L0
	Fn3806(m, b+19888, b+10176, 150808, 1654424)
	a = m.M
	uQ = m.ExcPending
	if uQ != 0 {
		goto a
	}
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = i9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1402]))) = i9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1403]))) = i8
	Fn483(m, b+17360, l1, b+10160)
	a = m.M
	uR = m.ExcPending
	if uR != 0 {
		goto a
	}
	agN = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*float64)(unsafe.Add(a, uint32(h)+3752)) = agN
	ja = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*uint8)(unsafe.Add(a, uint32(h)+3760)) = uint8(ja)
	if uint32(base.I32_wrap_i64(ja)) < 3 {
		goto gd
	}
	Fn3723(m, l1)
	a = m.M
gd:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = U
	uS = 2
	*(*uint8)(unsafe.Add(a, uint32(h)+3744)) = uint8(uS)
	*(*int64)(unsafe.Add(a, uint32(h)+3736)) = 0
	a6 = float64(1)
ga:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = a6
	dG = float64(0)
	if base.F64_gt(a6, dG)|base.F64_lt(a6, dG) != 0 {
		goto ge
	}
	pu = float64(1)
gf:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = pu
	aT = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aT
	L2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = L2
	L3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = L3
f9:
	cT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = cT
	L5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = L5
	if 1 < uint64(cT+-1) {
		goto gg
	}
	pv = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	pw = float64(0)
	if base.F64_gt(pv, pw)|base.F64_lt(pv, pw) == 1 {
		goto bc
	}
U:
	Mr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = Mr
	Ms = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Ms
	goto R
fA:
	if cS == 0 {
		goto R
	}
	K3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1404]))) = K3
	K4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1405]))) = K4
	ut = Fn3680(m, b+10688)
	a = m.M
	if ut == 0 {
		goto R
	}
	goto a0
f8:
	if bs&255 == 0 {
		bt = eL
		goto ba
	}
	Ld = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1406]))) = Ld
	Le = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1407]))) = Le
	uy = Fn3680(m, b+10608)
	a = m.M
	bt = base.B2i32(uy == 0)
	goto ba
T:
	Lz = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1408]))) = Lz
	LA = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1409]))) = LA
	Fn3806(m, b+17424, b+10416, 86568, 1654208)
	a = m.M
	uG = m.ExcPending
	if uG != 0 {
		goto a
	}
	LB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = LB
	LC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = LC
	LD = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1410]))) = LD
	LE = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1411]))) = LE
	Fn3806(m, b+17376, b+10400, 150192, 1654280)
	a = m.M
	uH = m.ExcPending
	if uH != 0 {
		goto a
	}
	LF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1412]))) = LF
	LG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1413]))) = LG
	LH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1414]))) = LH
	LI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1415]))) = LI
	LJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1416]))) = LJ
	LK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1417]))) = LK
	LL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1418]))) = LL
	LM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1419]))) = LM
	Fn1329(m, b+19888, l1, b+10384, b+10368, b+10352, b+10336)
	a = m.M
	uI = m.ExcPending
	if uI != 0 {
		goto a
	}
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = i3
	i4 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1420]))) = i4
	i5 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1421]))) = i5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1422]))) = i4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1423]))) = i5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1424]))) = i3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1425]))) = i2
	eM = Fn3804(m, b+10320, b+10304)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = 2
	if eM != 0 {
		goto gh
	}
	pt = float64(1)
gi:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = pt
	if eM != 0 {
		goto gj
	}
	uJ = 0
	uK = *(*int32)(unsafe.Add(a, _consts[435]))
	eN = Fn3674(m, uJ, 6)
	a = m.M
	uL = *(*int32)(unsafe.Add(a, _consts[68]))
	eO = eN + uL
	*(*int32)(unsafe.Add(a, uint32(eO)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(eO))) = uK + 462
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = base.F64_convert_i32_u(eN)
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1426]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1427]))) = t
	i6 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = i6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1428]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1429]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1430]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1431]))) = t
	i7 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1432]))) = i7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1433]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1434]))) = i6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1435]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1436]))) = t
	LN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1437]))) = LN
	LO = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1438]))) = LO
	LP = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1439]))) = LP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1440]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1441]))) = i7
	Fn885(m, b+17344, b+10288, l1, b+10272, b+10256, b+10240, b+10224)
	a = m.M
	uM = m.ExcPending
	if uM != 0 {
		goto a
	}
	uN = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	if uN == 0 {
		goto dO
	}
	LQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1442]))) = LQ
	LR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1443]))) = LR
	LS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1444]))) = LS
	LT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1445]))) = LT
	Fn1559(m, b+17328, b+10208, 150048, b+10192, 1654352, 1)
	a = m.M
	uO = m.ExcPending
	if uO != 0 {
		goto a
	}
	LU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = LU
	LV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = LV
gj:
	LW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = LW
	LX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = LX
	goto bb
gb:
	if bu&255 == 0 {
		goto T
	}
	Lx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1446]))) = Lx
	Ly = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1447]))) = Ly
	uF = Fn3680(m, b+10432)
	a = m.M
	if uF != 0 {
		goto bb
	}
	goto T
gh:
	pt = float64(0)
	goto gi
ge:
	pu = dG
	goto gf
bc:
	cU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = cU
	Mb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = Mb
	if 1 < uint64(cU+-1) {
		goto gk
	}
	px = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	py = float64(0)
	if base.F64_gt(px, py)|base.F64_lt(px, py) == 1 {
		goto bd
	}
V:
	eP = int32(*(*uint8)(unsafe.Add(a, _consts[332])))
	eQ = 72
	eR = int32(*(*uint16)(unsafe.Add(a, uint32(eP<<1)+uint32(_consts[168]))))
	bv = eP * 12
	ax = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[169])))
	uW = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[170])))
	if uint32(uW) <= uint32(ax) {
		goto gl
	}
	*(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[169]))) = ax + eR
	uX = *(*int32)(unsafe.Add(a, _consts[171]))
	*(*uint8)(unsafe.Add(a, uint32(uX+int32(uint32(ax)>>4)))) = uint8(eQ)
	am = ax
gm:
	ay = d + am
	*(*int64)(unsafe.Add(a, uint32(ay)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = am + 16
	eS = 0
	*(*int32)(unsafe.Add(a, uint32(ay))) = eS
	Mk = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1448]))) = Mk
	Ml = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1449]))) = Ml
	Fn3768(m, am, eS, b+10080)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ay))) = 1
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1450]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1451]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1452]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1453]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1454]))) = base.F64_convert_i32_u(am)
	jb = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1455]))) = jb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1456]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1457]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1458]))) = x
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1459]))) = x
	Mm = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	Mn = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1460]))) = jb
	Mo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1454])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1461]))) = Mo
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1462]))) = Mn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1463]))) = Mm
	Fn236(m, b+19888, l1, b+10064, b+10048, b+10032, b+10016)
	a = m.M
	uZ = m.ExcPending
	if uZ != 0 {
		goto a
	}
	Mp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = Mp
	Mq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = Mq
	goto U
gg:
	if cT == 0 {
		goto U
	}
	L6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1464]))) = L6
	Ma = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1465]))) = Ma
	uT = Fn3680(m, b+10144)
	a = m.M
	if uT == 0 {
		goto U
	}
	goto bc
bd:
	Me = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1466]))) = Me
	Mf = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1467]))) = Mf
	Mg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1468]))) = Mg
	Mh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1469]))) = Mh
	Fn472(m, b+19888, l1, b+10112, b+10096)
	a = m.M
	uV = m.ExcPending
	if uV != 0 {
		goto a
	}
	Mi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = Mi
	Mj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = Mj
	goto V
gk:
	if cU == 0 {
		goto V
	}
	Mc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1470]))) = Mc
	Md = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1471]))) = Md
	uU = Fn3680(m, b+10128)
	a = m.M
	if uU == 0 {
		goto V
	}
	goto bd
gl:
	uY = Fn3696(m, eR, eQ)
	a = m.M
	am = uY
	goto gm
fB:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = 0
	goto fC
a1:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = 0
	L = b + 17568
	goto i
fD:
	if jm == 0 {
		goto L
	}
	ML = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1110])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1472]))) = ML
	MM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1111])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1473]))) = MM
	u7 = Fn3680(m, b+9856)
	a = m.M
	if u7 == 0 {
		goto L
	}
	goto a1
aY:
	MT = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1474]))) = MT
	MU = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1475]))) = MU
	Fn3806(m, b+19888, b+9280, 150192, 1655504)
	a = m.M
	u9 = m.ExcPending
	if u9 != 0 {
		goto a
	}
	jp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = jp
	jq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = jq
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = jp
	*(*int64)(unsafe.Add(a, uint32(l6))) = jq
	Fn752(m, b+19888, l1)
	a = m.M
	va = m.ExcPending
	if va != 0 {
		goto a
	}
	MV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = MV
	jr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(l4))) = jr
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1476]))) = jr
	MW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1477]))) = MW
	Fn3806(m, b+19888, b+9264, 180120, 1655576)
	a = m.M
	vb = m.ExcPending
	if vb != 0 {
		goto a
	}
	js = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = js
	jt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = jt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1478]))) = jt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1479]))) = js
	Fn3806(m, b+19888, b+9248, 91560, 1655648)
	a = m.M
	vc = m.ExcPending
	if vc != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aU
	ju = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ju
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = ju
	if aU == 0 {
		goto be
	}
	if aU != 7 {
		goto gn
	}
	agP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	if base.I32_trunc_sat_f64_u(agP) == 0 {
		goto be
	}
gn:
	MX = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = MX
	MY = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = MY
	MZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1480]))) = MZ
	M0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1481]))) = M0
	Fn3806(m, b+19888, b+9232, 86328, 1655720)
	a = m.M
	vd = m.ExcPending
	if vd != 0 {
		goto a
	}
	jv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = jv
	jw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = jw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = jw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = jv
	M1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1482]))) = M1
	M2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1483]))) = M2
	Fn3806(m, b+19888, b+9216, 180120, 1655792)
	a = m.M
	ve = m.ExcPending
	if ve != 0 {
		goto a
	}
	jx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = jy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1484]))) = jy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1485]))) = jx
	Fn3806(m, b+19888, b+9200, 103168, 1655864)
	a = m.M
	vf = m.ExcPending
	if vf != 0 {
		goto a
	}
	jz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = jA
	M3 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1486]))) = M3
	M4 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1487]))) = M4
	M5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1488]))) = M5
	M6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1489]))) = M6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1490]))) = jA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1491]))) = jz
	Fn234(m, b+19888, l1, b+9184, b+9168, b+9152)
	a = m.M
	vg = m.ExcPending
	if vg != 0 {
		goto a
	}
	M7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = M7
	M8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = M8
gp:
	M9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = M9
	Na = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(l6))) = Na
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = 37
	dH = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = dH
	v = d + l1
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(v)+3760)))
	agQ = *(*float64)(unsafe.Add(a, uint32(v)+3752))
	*(*float64)(unsafe.Add(a, uint32(l4))) = agQ
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = base.I64_extend_i32_u(bw) & 255
	eV = 1
	if uint32(eV) < uint32((bw+-1)&255) {
		goto gq
	}
	pD = *(*float64)(unsafe.Add(a, uint32(l4)))
	pE = float64(0)
	bx = base.F64_gt(pD, pE) | base.F64_lt(pD, pE) ^ 1
bf:
	jB = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = jB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = jB
	dI = base.F64_convert_i32_u(bx)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = dI
	Nd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = Nd
	dJ = float64(0)
	if base.F64_gt(dI, dJ)|base.F64_lt(dI, dJ) != 0 {
		goto gr
	}
	Ne = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = Ne
	Nf = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = Nf
	Ng = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1492]))) = Ng
	Nh = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1493]))) = Nh
	Fn3806(m, b+19888, b+9120, 150192, 1656296)
	a = m.M
	vi = m.ExcPending
	if vi != 0 {
		goto a
	}
	jC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = jC
	jD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = jD
	jE = int64(*(*uint8)(unsafe.Add(a, uint32(v)+3744)))
	agR = *(*float64)(unsafe.Add(a, uint32(v)+3736))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = agR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = jE
	Ni = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1494]))) = Ni
	Nj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1495]))) = Nj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1496]))) = jD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1497]))) = jC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1498]))) = jE
	Nk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1499]))) = Nk
	Fn484(m, b+19888, l1, b+9104, b+9088, b+9072)
	a = m.M
	vj = m.ExcPending
	if vj != 0 {
		goto a
	}
	jF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = jG
	jH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1500]))) = jH
	jI = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1501]))) = jI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1502]))) = jH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1503]))) = jI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1504]))) = jG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1505]))) = jF
	vk = Fn3804(m, b+9056, b+9040)
	a = m.M
	if vk != 0 {
		a7 = dJ
		goto gs
	}
	vl = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if vl == 0 {
		goto dN
	}
	Nl = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1506]))) = Nl
	Nm = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1507]))) = Nm
	Nn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1508]))) = Nn
	No = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1509]))) = No
	Fn1559(m, b+19888, b+9024, 147208, b+9008, 1656368, 1)
	a = m.M
	vm = m.ExcPending
	if vm != 0 {
		goto a
	}
	Np = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = Np
	Nq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = Nq
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = dH
	agS = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(v)+3720)) = agS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = 37
	Nr = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*uint8)(unsafe.Add(a, uint32(v)+3728)) = uint8(Nr)
	vn = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if uint32(vn) < 3 {
		goto gt
	}
	Fn3723(m, l1)
	a = m.M
gt:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = dH
	vo = 7
	*(*uint8)(unsafe.Add(a, uint32(v)+3760)) = uint8(vo)
	*(*int64)(unsafe.Add(a, uint32(v)+3752)) = 0
	Fn3723(m, l1)
	a = m.M
	a7 = float64(1)
gs:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = a7
	Ns = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	dK = float64(0)
	if base.F64_gt(a7, dK)|base.F64_lt(a7, dK) != 0 {
		goto gu
	}
	pF = float64(1)
gv:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = pF
	cW = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = Ns
	Nt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = Nt
gr:
	cX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = cX
	Nu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = Nu
	if 1 < uint64(cX+-1) {
		goto gw
	}
	pG = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	pH = float64(0)
	if base.F64_gt(pG, pH)|base.F64_lt(pG, pH) == 1 {
		goto bg
	}
W:
	NN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = NN
	NO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = NO
	goto Q
fv:
	if cV == 0 {
		goto Q
	}
	MR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1510]))) = MR
	MS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1511]))) = MS
	u8 = Fn3680(m, b+9296)
	a = m.M
	if u8 == 0 {
		goto Q
	}
	goto aY
be:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = 4607182418800017408
	goto gp
gq:
	if bw&255 == 0 {
		bx = eV
		goto bf
	}
	Nb = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1512]))) = Nb
	Nc = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1513]))) = Nc
	vh = Fn3680(m, b+9136)
	a = m.M
	bx = base.B2i32(vh == 0)
	goto bf
gu:
	pF = dK
	goto gv
bg:
	cY = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = cY
	Nx = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = Nx
	if 1 < uint64(cY+-1) {
		goto gx
	}
	pI = *(*float64)(unsafe.Add(a, uint32(l6)))
	pJ = float64(0)
	if base.F64_gt(pI, pJ)|base.F64_lt(pI, pJ) == 1 {
		goto bh
	}
X:
	eW = int32(*(*uint8)(unsafe.Add(a, _consts[332])))
	eX = 72
	eY = int32(*(*uint16)(unsafe.Add(a, uint32(eW<<1)+uint32(_consts[168]))))
	by = eW * 12
	az = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[169])))
	vs = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[170])))
	if uint32(vs) <= uint32(az) {
		goto gy
	}
	*(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[169]))) = az + eY
	vt = *(*int32)(unsafe.Add(a, _consts[171]))
	*(*uint8)(unsafe.Add(a, uint32(vt+int32(uint32(az)>>4)))) = uint8(eX)
	an = az
gz:
	aA = d + an
	*(*int64)(unsafe.Add(a, uint32(aA)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = an + 16
	eZ = 0
	*(*int32)(unsafe.Add(a, uint32(aA))) = eZ
	NG = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1514]))) = NG
	NH = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1515]))) = NH
	Fn3768(m, an, eZ, b+8928)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aA))) = 1
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1516]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1517]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1518]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1519]))) = y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1520]))) = base.F64_convert_i32_u(an)
	jJ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1521]))) = jJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1522]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1523]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1524]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1525]))) = y
	NI = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	NJ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1526]))) = jJ
	NK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1520])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1527]))) = NK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1528]))) = NJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1529]))) = NI
	Fn236(m, b+19888, l1, b+8912, b+8896, b+8880, b+8864)
	a = m.M
	vv = m.ExcPending
	if vv != 0 {
		goto a
	}
	NL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = NL
	NM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = NM
	goto W
gw:
	if cX == 0 {
		goto W
	}
	Nv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1530]))) = Nv
	Nw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1531]))) = Nw
	vp = Fn3680(m, b+8992)
	a = m.M
	if vp == 0 {
		goto W
	}
	goto bg
bh:
	NA = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1532]))) = NA
	NB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1533]))) = NB
	NC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1534]))) = NC
	ND = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1535]))) = ND
	Fn472(m, b+19888, l1, b+8960, b+8944)
	a = m.M
	vr = m.ExcPending
	if vr != 0 {
		goto a
	}
	NE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = NE
	NF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = NF
	goto X
gx:
	if cY == 0 {
		goto X
	}
	Ny = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1536]))) = Ny
	Nz = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1537]))) = Nz
	vq = Fn3680(m, b+8976)
	a = m.M
	if vq == 0 {
		goto X
	}
	goto bh
gy:
	vu = Fn3696(m, eY, eX)
	a = m.M
	an = vu
	goto gz
fw:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
fr:
	N7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N7
	N8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = N8
	goto b
fm:
	Oy = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1538]))) = Oy
	Oz = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1539]))) = Oz
	OA = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1540]))) = OA
	OB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1541]))) = OB
	OC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1542]))) = OC
	OD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1543]))) = OD
	OE = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1544]))) = OE
	OF = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1545]))) = OF
	Fn434(m, b+19888, l1, b+8432, b+8416, b+8400, b+8384)
	a = m.M
	vH = m.ExcPending
	if vH != 0 {
		goto a
	}
	OG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = OG
	OH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = OH
	goto fn
fo:
	OS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = OS
	OT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = OT
	goto b
fj:
	Pi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Pi
	Pj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Pj
	goto b
fg:
	PI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = PI
	PJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = PJ
	goto b
fd:
	P6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = P6
	P7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = P7
	goto b
e5:
	if 9218868437227405311 < base.I64_reinterpret_f64(V)&9223372036854775807 {
		e2 = 0
		goto gA
	}
	pK = float64(4.294967296e+09)
	dL = base.F64_copysign(base.F64_sub(V, base.F64_mul(base.F64_trunc(base.F64_mul(V, float64(2.3283064365386963e-10))), pK)), V)
	if base.F64_lt(dL, float64(0)) != 0 {
		goto gB
	}
	pL = dL
gC:
	e2 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(pL))
gA:
	e3 = e2
	goto e6
gB:
	pL = base.F64_add(dL, pK)
	goto gC
e8:
	if 9218868437227405311 < base.I64_reinterpret_f64(W)&9223372036854775807 {
		e5 = 0
		goto gD
	}
	pM = float64(4.294967296e+09)
	dM = base.F64_copysign(base.F64_sub(W, base.F64_mul(base.F64_trunc(base.F64_mul(W, float64(2.3283064365386963e-10))), pM)), W)
	if base.F64_lt(dM, float64(0)) != 0 {
		goto gE
	}
	pN = dM
gF:
	e5 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(pN))
gD:
	e6 = e5
	goto e9
gE:
	pN = base.F64_add(dM, pM)
	goto gF
fa:
	QZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = QZ
	Q0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Q0
	goto b
e1:
	Rf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Rf
	Rg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Rg
	goto b
eS:
	e8 = base.B2i32(e7 != 6)
	goto eT
eW:
	if 9218868437227405311 < base.I64_reinterpret_f64(X)&9223372036854775807 {
		fa = 0
		goto gG
	}
	pP = float64(4.294967296e+09)
	dN = base.F64_copysign(base.F64_sub(X, base.F64_mul(base.F64_trunc(base.F64_mul(X, float64(2.3283064365386963e-10))), pP)), X)
	if base.F64_lt(dN, float64(0)) != 0 {
		goto gH
	}
	pQ = dN
gI:
	fa = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(pQ))
gG:
	fb = fa
	goto eX
gH:
	pQ = base.F64_add(dN, pP)
	goto gI
eY:
	R6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = R6
	R7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = R7
	goto b
eP:
	Sw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Sw
	Sx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Sx
	goto b
eM:
	SW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = SW
	SX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = SX
	goto b
eJ:
	Tc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Tc
	Td = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Td
	goto b
eG:
	Ts = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Ts
	Tt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Tt
	goto b
eD:
	TQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = TQ
	TR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = TR
	goto b
em:
	UP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1546]))) = UP
	UQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1547]))) = UQ
	Fn3806(m, b+19888, b+5520, 148216, 1662488)
	a = m.M
	w4 = m.ExcPending
	if w4 != 0 {
		goto a
	}
	k6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = k6
	UR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = UR
	if k6 == 1 {
		fn = b + 17680
		goto gJ
	}
	US = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1548]))) = US
	UT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1549]))) = UT
	Fn1523(m, b+19888, b+5504)
	a = m.M
	w5 = m.ExcPending
	if w5 != 0 {
		goto a
	}
	fn = b + 19888
gJ:
	aa = *(*float64)(unsafe.Add(a, uint32(fn)))
	if base.F64_lt(base.F64_abs(aa), float64(9.223372036854776e+18)) == 0 {
		goto gK
	}
	fp = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aa))
gL:
	UU = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if UU == 1 {
		fq = l6
		goto gM
	}
	UV = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1550]))) = UV
	UW = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1551]))) = UW
	Fn1523(m, b+19872, b+5488)
	a = m.M
	w6 = m.ExcPending
	if w6 != 0 {
		goto a
	}
	fq = b + 19872
gM:
	ab = *(*float64)(unsafe.Add(a, uint32(fq)))
	if base.F64_lt(base.F64_abs(ab), float64(9.223372036854776e+18)) == 0 {
		goto gN
	}
	fs = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ab))
gO:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = 2
	ft = fs & fp
	if ft != 0 {
		goto gP
	}
	p0 = float64(0)
gQ:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = p0
	if ft == 0 {
		goto gR
	}
	UX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1552]))) = UX
	UY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1553]))) = UY
	UZ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1554]))) = UZ
	U0 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1555]))) = U0
	Fn1066(m, b+19888, b+5472, b+5456)
	a = m.M
	w7 = m.ExcPending
	if w7 != 0 {
		goto a
	}
	aY = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1556]))) = aY
	aZ = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1557]))) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1558]))) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1559]))) = aZ
	U1 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1560]))) = U1
	U2 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1561]))) = U2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[854]))) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1562]))) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1563]))) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[855]))) = aZ
	U3 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1564]))) = U3
	U4 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1565]))) = U4
	Fn1332(m, b+19888, l1, b+5440, b+5424, b+5408, b+5392)
	a = m.M
	w8 = m.ExcPending
	if w8 != 0 {
		goto a
	}
	Fn1368(m, b+19888, l1)
	a = m.M
	w9 = m.ExcPending
	if w9 != 0 {
		goto a
	}
	U5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = U5
	U6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = U6
gR:
	U7 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1566]))) = U7
	U8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1567]))) = U8
	Fn3806(m, b+19888, b+5376, 149152, 1662560)
	a = m.M
	xa = m.ExcPending
	if xa != 0 {
		goto a
	}
	k7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = k7
	k8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = k8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = k8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = k7
	U9 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1568]))) = U9
	Va = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1569]))) = Va
	Fn3806(m, b+19888, b+5360, 149152, 1662632)
	a = m.M
	xb = m.ExcPending
	if xb != 0 {
		goto a
	}
	k9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = k9
	la = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = la
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = la
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = k9
	Vb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1570]))) = Vb
	Vc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1571]))) = Vc
	Fn3806(m, b+19888, b+5344, 217416, 1662704)
	a = m.M
	xc = m.ExcPending
	if xc != 0 {
		goto a
	}
	lb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = lb
	lc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = lc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1572]))) = lc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1573]))) = lb
	Vd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1574]))) = Vd
	Ve = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1575]))) = Ve
	xd = Fn3804(m, b+5328, b+5312)
	a = m.M
	if xd != 0 {
		goto gS
	}
	ld = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ld
	le = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = le
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = le
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = ld
	fu = 2
	Fn1511(m, b+19888, fu)
	a = m.M
	Vf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = Vf
	Vg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = Vg
	ahi = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	I = d + base.I32_trunc_sat_f64_u(ahi)
	ahj = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*float64)(unsafe.Add(a, uint32(I)+24)) = ahj
	Vh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*uint8)(unsafe.Add(a, uint32(I)+16)) = uint8(Vh)
	ahk = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*float64)(unsafe.Add(a, uint32(I)+32)) = ahk
	Vi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*uint8)(unsafe.Add(a, uint32(I)+17)) = uint8(Vi)
	*(*uint16)(unsafe.Add(a, uint32(I))) = uint16(fu)
	fv = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[1576])))
	if fv != 0 {
		goto gT
	}
	xe = Fn3774(m, 228664)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1577]))) = base.F64_convert_i32_u(xe)
	lf = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1578]))) = lf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1579]))) = lf
	Vj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1580]))) = Vj
	Vk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1581]))) = Vk
	Vl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1577])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1582]))) = Vl
	Fn2020(m, b+19888, b+5104, 1086632, b+5088)
	a = m.M
	xf = m.ExcPending
	if xf != 0 {
		goto a
	}
gU:
	Vm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = Vm
	Vn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = Vn
	xg = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if xg == 0 {
		goto dE
	}
	Vo = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1583]))) = Vo
	Vp = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1584]))) = Vp
	Vq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1585]))) = Vq
	Vr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1586]))) = Vr
	Fn1559(m, b+17456, b+5072, 149152, b+5056, 1662776, 1)
	a = m.M
	xh = m.ExcPending
	if xh != 0 {
		goto a
	}
	Vs = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1587]))) = Vs
	Vt = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1588]))) = Vt
	Fn3806(m, b+19888, b+5040, 148216, 1662848)
	a = m.M
	xi = m.ExcPending
	if xi != 0 {
		goto a
	}
	lg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = lg
	lh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = lh
	li = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1589]))) = li
	lj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1590]))) = lj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1591]))) = li
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1592]))) = lj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1593]))) = lh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1594]))) = lg
	fw = Fn3804(m, b+5024, b+5008)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = base.F64_convert_i32_s(fw)
	if fw == 0 {
		goto gV
	}
	Vu = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = Vu
	Vv = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = Vv
	Vw = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1595]))) = Vw
	Vx = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1596]))) = Vx
	Fn3806(m, b+19888, b+4992, 147224, 1662920)
	a = m.M
	xj = m.ExcPending
	if xj != 0 {
		goto a
	}
	lk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = lk
	Vy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = Vy
	if base.I32_wrap_i64(lk) == 0 {
		goto dD
	}
	Vz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1597]))) = Vz
	VA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1598]))) = VA
	VB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1599]))) = VB
	VC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1600]))) = VC
	Fn1559(m, b+19888, b+4976, 158224, b+4960, 1662992, 1)
	a = m.M
	xk = m.ExcPending
	if xk != 0 {
		goto a
	}
	VD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = VD
	VE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = VE
	xl = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	if xl == 0 {
		goto dC
	}
	VF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1601]))) = VF
	VG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1602]))) = VG
	VH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1603]))) = VH
	VI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1604]))) = VI
	Fn1559(m, b+19888, b+4944, 149152, b+4928, 1663064, 1)
	a = m.M
	xm = m.ExcPending
	if xm != 0 {
		goto a
	}
	ll = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = ll
	lm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = lm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = lm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = ll
gV:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = E
	ln = int64(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[599]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = ln
	ahl = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[602])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = ahl
	VJ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1605]))) = VJ
	VK = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1606]))) = VK
	VL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1607]))) = VL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1608]))) = ln
	VM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1609]))) = VM
	VN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1610]))) = VN
	Fn413(m, b+19888, l1, b+4912, b+4896, b+4880)
	a = m.M
	xn = m.ExcPending
	if xn != 0 {
		goto a
	}
	VO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = VO
	VP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = VP
gW:
	Wd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = Wd
	We = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = We
	goto ez
eo:
	pR = float64(0)
	goto ep
es:
	if 9218868437227405311 < base.I64_reinterpret_f64(Y)&9223372036854775807 {
		fg = 0
		goto gX
	}
	pS = float64(4.294967296e+09)
	dO = base.F64_copysign(base.F64_sub(Y, base.F64_mul(base.F64_trunc(base.F64_mul(Y, float64(2.3283064365386963e-10))), pS)), Y)
	if base.F64_lt(dO, float64(0)) != 0 {
		goto gY
	}
	pT = dO
gZ:
	fg = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(pT))
gX:
	fh = fg
	goto et
gY:
	pT = base.F64_add(dO, pS)
	goto gZ
ev:
	if 9218868437227405311 < base.I64_reinterpret_f64(Z)&9223372036854775807 {
		fj = 0
		goto g0
	}
	pU = float64(4.294967296e+09)
	dP = base.F64_copysign(base.F64_sub(Z, base.F64_mul(base.F64_trunc(base.F64_mul(Z, float64(2.3283064365386963e-10))), pU)), Z)
	if base.F64_lt(dP, float64(0)) != 0 {
		goto g1
	}
	pV = dP
g2:
	fj = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(pV))
g0:
	fk = fj
	goto ew
g1:
	pV = base.F64_add(dP, pU)
	goto g2
ex:
	*(*uint16)(unsafe.Add(a, uint32(H)+6)) = uint16(fm)
	goto ey
gK:
	if 9218868437227405311 < base.I64_reinterpret_f64(aa)&9223372036854775807 {
		fo = 0
		goto g3
	}
	pW = float64(4.294967296e+09)
	dQ = base.F64_copysign(base.F64_sub(aa, base.F64_mul(base.F64_trunc(base.F64_mul(aa, float64(2.3283064365386963e-10))), pW)), aa)
	if base.F64_lt(dQ, float64(0)) != 0 {
		goto g4
	}
	pX = dQ
g5:
	fo = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(pX))
g3:
	fp = fo
	goto gL
g4:
	pX = base.F64_add(dQ, pW)
	goto g5
gN:
	if 9218868437227405311 < base.I64_reinterpret_f64(ab)&9223372036854775807 {
		fr = 0
		goto g6
	}
	pY = float64(4.294967296e+09)
	dR = base.F64_copysign(base.F64_sub(ab, base.F64_mul(base.F64_trunc(base.F64_mul(ab, float64(2.3283064365386963e-10))), pY)), ab)
	if base.F64_lt(dR, float64(0)) != 0 {
		goto g7
	}
	pZ = dR
g8:
	fr = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(pZ))
g6:
	fs = fr
	goto gO
g7:
	pZ = base.F64_add(dR, pY)
	goto g8
gP:
	p0 = float64(1)
	goto gQ
gS:
	VQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1611]))) = VQ
	VR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1612]))) = VR
	Fn3806(m, b+19888, b+5296, 90520, 1663136)
	a = m.M
	xo = m.ExcPending
	if xo != 0 {
		goto a
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = c6
	lo = int64(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[599]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = lo
	ahm = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[602])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ahm
	VS = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1613]))) = VS
	VT = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1614]))) = VT
	VU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1615]))) = VU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1616]))) = lo
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1617]))) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1618]))) = c5
	Fn413(m, b+19888, l1, b+5280, b+5264, b+5248)
	a = m.M
	xp = m.ExcPending
	if xp != 0 {
		goto a
	}
	VV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = VV
	VW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = VW
	VX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1619]))) = VX
	VY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1620]))) = VY
	Fn3806(m, b+19888, b+5232, 90520, 1663208)
	a = m.M
	xq = m.ExcPending
	if xq != 0 {
		goto a
	}
	lp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = lp
	lq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = lq
	VZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1621]))) = VZ
	V0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1622]))) = V0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1623]))) = lq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1624]))) = lp
	fx = Fn3804(m, b+5216, b+5200)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = 2
	if fx != 0 {
		goto g9
	}
	p1 = float64(1)
ha:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = p1
	if fx != 0 {
		goto hb
	}
	V1 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = V1
	V2 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = V2
	fy = int32(*(*uint8)(unsafe.Add(a, _consts[167])))
	fz = int32(*(*uint16)(unsafe.Add(a, uint32(fy<<1)+uint32(_consts[168]))))
	b1 = fy * 12
	aC = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[169])))
	xr = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[170])))
	if uint32(xr) <= uint32(aC) {
		goto hc
	}
	*(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[169]))) = aC + fz
	xs = *(*int32)(unsafe.Add(a, _consts[171]))
	xt = 72
	*(*uint8)(unsafe.Add(a, uint32(xs+int32(uint32(aC)>>4)))) = uint8(xt)
	J = aC
hd:
	xv = 0
	fA = *(*int32)(unsafe.Add(a, _consts[68]))
	aD = fA + J
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = xv
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = 4
	fB = J + 16
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = fB
	*(*int32)(unsafe.Add(a, uint32(aD))) = 0
	base.MemoryFill(m, fA+fB, int32(0), int32(32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = 37
	ahn = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[602])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1625]))) = ahn
	lr = int64(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[599]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1626]))) = lr
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1627]))) = lr
	V3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1625])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1628]))) = V3
	Fn3768(m, J, 0, b+5184)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+J))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = base.F64_convert_i32_u(J)
	ls = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = ls
	lt = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1629]))) = lt
	lu = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1630]))) = lu
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1631]))) = ls
	V4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1632]))) = V4
	V5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1633]))) = V5
	V6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1634]))) = V6
	V7 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	V8 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1635]))) = lu
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1636]))) = lt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1637]))) = V8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1638]))) = V7
	Fn1103(m, b+19888, l1, b+5168, b+5152, b+5136, b+5120)
	a = m.M
	xw = m.ExcPending
	if xw != 0 {
		goto a
	}
	V9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = V9
	Wa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = Wa
hb:
	Wb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = Wb
	Wc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = Wc
	goto gW
gT:
	*(*uint16)(unsafe.Add(a, uint32(I)+6)) = uint16(fv)
	goto gU
g9:
	p1 = float64(0)
	goto ha
hc:
	xu = Fn3696(m, fz, 72)
	a = m.M
	J = xu
	goto hd
eA:
	WB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = WB
	WC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = WC
	goto b
d1:
	*(*uint16)(unsafe.Add(a, uint32(D)+6)) = uint16(fE)
	goto d2
O:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = base.F64_convert_i32_u(l1)
	fJ = d + l1
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(fJ)+3600)))
	ahr = *(*float64)(unsafe.Add(a, uint32(fJ)+3592))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ahr
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = base.I64_extend_i32_u(b4) & 255
	if 1 < uint32((b4+-1)&255) {
		goto he
	}
	p4 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	p5 = float64(0)
	if base.F64_gt(p4, p5)|base.F64_lt(p4, p5) == 1 {
		goto bi
	}
	K = b + 17664
	goto o
d5:
	fG = 18882560
	goto d6
d7:
	if 9218868437227405311 < base.I64_reinterpret_f64(ac)&9223372036854775807 {
		fH = 0
		goto hf
	}
	p2 = float64(4.294967296e+09)
	dS = base.F64_copysign(base.F64_sub(ac, base.F64_mul(base.F64_trunc(base.F64_mul(ac, float64(2.3283064365386963e-10))), p2)), ac)
	if base.F64_lt(dS, float64(0)) != 0 {
		goto hg
	}
	p3 = dS
hh:
	fH = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(p3))
hf:
	fI = fH
	goto d8
hg:
	p3 = base.F64_add(dS, p2)
	goto hh
bi:
	W9 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1639]))) = W9
	Xa = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1640]))) = Xa
	Fn409(m, b+19888, l1, b+4384)
	a = m.M
	xR = m.ExcPending
	if xR != 0 {
		goto a
	}
	Xb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = Xb
	Xc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = Xc
	K = b + 17664
	goto o
he:
	fK = b + 17664
	if b4&255 == 0 {
		K = fK
		goto o
	}
	W7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1641]))) = W7
	W8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1642]))) = W8
	xQ = Fn3680(m, b+4400)
	a = m.M
	if xQ == 0 {
		K = fK
		goto o
	}
	goto bi
d9:
	p6 = float64(0)
	goto ea
ec:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = 4687099596831195136
	goto ed
P:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = p7
	lV = int64(*(*uint8)(unsafe.Add(a, uint32(aE)+uint32(_consts[651]))))
	aht = *(*float64)(unsafe.Add(a, uint32(aE)+uint32(_consts[652])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = aht
	lW = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1643]))) = lW
	lX = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1644]))) = lX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = lV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1645]))) = lV
	Xs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1646]))) = Xs
	Xt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1647]))) = Xt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1648]))) = lW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1649]))) = lX
	Xu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1650]))) = Xu
	Fn2466(m, b+19888, b+4192, b+4176, b+4160)
	a = m.M
	xY = m.ExcPending
	if xY != 0 {
		goto a
	}
	Xv = *(*int64)(unsafe.Add(a, _consts[371]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1651]))) = Xv
	Xw = *(*int64)(unsafe.Add(a, _consts[369]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1652]))) = Xw
	Fn3806(m, b+17456, b+4144, 84560, 1664144)
	a = m.M
	xZ = m.ExcPending
	if xZ != 0 {
		goto a
	}
	lY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = lY
	lZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = lZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1653]))) = lZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1654]))) = lY
	Fn3806(m, b+19888, b+4128, 84576, 1664216)
	a = m.M
	x0 = m.ExcPending
	if x0 != 0 {
		goto a
	}
	db = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = db
	l7 = 4687100146587009024
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1655]))) = l7
	l8 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1656]))) = l8
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = l8
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = l7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1657]))) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1658]))) = db
	Xx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1659]))) = Xx
	Xy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1660]))) = Xy
	l9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = l9
	ma = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = ma
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = l9
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = ma
	Fn3633(m, b+19888, b+4112, b+4096, b+4080, b+4064, b+4048)
	a = m.M
	x1 = m.ExcPending
	if x1 != 0 {
		goto a
	}
	Xz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = Xz
	XA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = XA
	goto aH
ee:
	if da == 0 {
		goto P
	}
	Xq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1661]))) = Xq
	Xr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1662]))) = Xr
	xX = Fn3680(m, b+4208)
	a = m.M
	if xX != 0 {
		goto aH
	}
	goto P
aI:
	XT = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = XT
	XU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = XU
	XV = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = XV
	XW = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = XW
	Fn1071(m, b+19888, b+3920, b+3904)
	a = m.M
	yb = m.ExcPending
	if yb != 0 {
		goto a
	}
	XX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = XX
	XY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = XY
	goto ei
eg:
	if 9218868437227405311 < base.I64_reinterpret_f64(ad)&9223372036854775807 {
		fN = 0
		goto hi
	}
	qa = float64(4.294967296e+09)
	dT = base.F64_copysign(base.F64_sub(ad, base.F64_mul(base.F64_trunc(base.F64_mul(ad, float64(2.3283064365386963e-10))), qa)), ad)
	if base.F64_lt(dT, float64(0)) != 0 {
		goto hj
	}
	qb = dT
hk:
	fN = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(qb))
hi:
	fO = fN
	goto eh
hj:
	qb = base.F64_add(dT, qa)
	goto hk
ej:
	Yl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Yl
	Ym = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Ym
	goto b
M:
	Yu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = Yu
	Yv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = Yv
	goto dX
N:
	YD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = YD
	YE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = YE
	goto dY
dv:
	qc = float64(0)
	goto dw
aG:
	yN = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if yN == 0 {
		goto dp
	}
	mF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1663]))) = mF
	mG = 4676900252094038016
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1664]))) = mG
	YU = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1665]))) = YU
	YV = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1666]))) = YV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1667]))) = mG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1668]))) = mF
	Fn1777(m, b+17312, b+9760, b+9744, -1554927784)
	a = m.M
	yO = m.ExcPending
	if yO != 0 {
		goto a
	}
	YW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	if YW == 1 {
		fR = b + 17312
		goto hl
	}
	YX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1669]))) = YX
	YY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1670]))) = YY
	Fn1523(m, b+19872, b+9728)
	a = m.M
	yP = m.ExcPending
	if yP != 0 {
		goto a
	}
	fR = b + 19872
hl:
	ae = *(*float64)(unsafe.Add(a, uint32(fR)))
	if base.F64_lt(base.F64_abs(ae), float64(9.223372036854776e+18)) == 0 {
		goto hm
	}
	fT = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ae))
hn:
	mH = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1671]))) = mH
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1672]))) = base.F64_convert_i32_s(fT | 32)
	YZ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1673]))) = YZ
	Y0 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1674]))) = Y0
	Y1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1672])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1675]))) = Y1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1676]))) = mH
	Fn1559(m, b+19888, b+9712, 48512, b+9696, 1654784, 1)
	a = m.M
	yQ = m.ExcPending
	if yQ != 0 {
		goto a
	}
	mI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = mI
	mJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = mJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = mJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = mI
	L = b + 17632
	goto i
dy:
	fQ = b + 17632
	if dd == 0 {
		L = fQ
		goto i
	}
	YS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1677]))) = YS
	YT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1678]))) = YT
	yM = Fn3680(m, b+9776)
	a = m.M
	if yM == 0 {
		L = fQ
		goto i
	}
	goto aG
hm:
	if 9218868437227405311 < base.I64_reinterpret_f64(ae)&9223372036854775807 {
		fS = 0
		goto ho
	}
	qf = float64(4.294967296e+09)
	dU = base.F64_copysign(base.F64_sub(ae, base.F64_mul(base.F64_trunc(base.F64_mul(ae, float64(2.3283064365386963e-10))), qf)), ae)
	if base.F64_lt(dU, float64(0)) != 0 {
		goto hp
	}
	qg = dU
hq:
	fS = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(qg))
ho:
	fT = fS
	goto hn
hp:
	qg = base.F64_add(dU, qf)
	goto hq
dq:
	qh = float64(0)
	goto dr
dt:
	ZD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ZD
	ZE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ZE
	goto b
di:
	Fn3694(m, 42, 85048)
	a = m.M
	za = m.ExcPending
	if za != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dk:
	if 9218868437227405311 < base.I64_reinterpret_f64(af)&9223372036854775807 {
		fZ = 0
		goto hr
	}
	qj = float64(4.294967296e+09)
	dV = base.F64_copysign(base.F64_sub(af, base.F64_mul(base.F64_trunc(base.F64_mul(af, float64(2.3283064365386963e-10))), qj)), af)
	if base.F64_lt(dV, float64(0)) != 0 {
		goto hs
	}
	qk = dV
ht:
	fZ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(qk))
hr:
	f0 = fZ
	goto dl
hs:
	qk = base.F64_add(dV, qj)
	goto ht
dm:
	aaf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aaf
	aag = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aag
	goto b
I:
	aaj = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aaj
	aak = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aak
	aal = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1679]))) = aal
	aam = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1680]))) = aam
	Fn3806(m, b+19888, b+12000, 86568, 1645352)
	a = m.M
	zc = m.ExcPending
	if zc != 0 {
		goto a
	}
	m6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = m6
	m7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = m7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = m7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = m6
	aan = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1681]))) = aan
	aao = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1682]))) = aao
	Fn3806(m, b+19888, b+11984, 150192, 1645424)
	a = m.M
	zd = m.ExcPending
	if zd != 0 {
		goto a
	}
	m8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = m8
	m9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = m9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ql
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = m8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = m9
	na = int64(*(*uint8)(unsafe.Add(a, uint32(aH)+560)))
	ahC = *(*float64)(unsafe.Add(a, uint32(aH)+552))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ahC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = na
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1683]))) = na
	aap = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1684]))) = aap
	Fn3806(m, b+17456, b+11968, 91560, 1645496)
	a = m.M
	ze = m.ExcPending
	if ze != 0 {
		goto a
	}
	aaq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1685]))) = aaq
	aar = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1686]))) = aar
	Fn751(m, b+17440, b+11952)
	a = m.M
	zf = m.ExcPending
	if zf != 0 {
		goto a
	}
	aas = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1687]))) = aas
	aat = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1688]))) = aat
	aau = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1689]))) = aau
	aav = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1690]))) = aav
	aaw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1691]))) = aaw
	aax = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1692]))) = aax
	aay = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1693]))) = aay
	aaz = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1694]))) = aaz
	Fn340(m, b+17424, l1, b+11936, b+11920, b+11904, b+11888)
	a = m.M
	zg = m.ExcPending
	if zg != 0 {
		goto a
	}
	zh = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	if zh == 0 {
		goto dd
	}
	aaA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1695]))) = aaA
	aaB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1696]))) = aaB
	aaC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1697]))) = aaC
	aaD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1698]))) = aaD
	Fn1559(m, b+17408, b+11872, 147208, b+11856, 1645568, 1)
	a = m.M
	zi = m.ExcPending
	if zi != 0 {
		goto a
	}
	aaE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aaE
	aaF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = aaF
	ao = b + 17664
	goto m
dg:
	if ce&255 == 0 {
		goto I
	}
	aah = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1699]))) = aah
	aai = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1700]))) = aai
	zb = Fn3680(m, b+12016)
	a = m.M
	if zb == 0 {
		goto I
	}
	ao = b + 17664
	goto m
de:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
h:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = dW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = 37
	dY = *(*float64)(unsafe.Add(a, uint32(r)+456))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(r)+464)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = base.I64_extend_i32_u(aJ)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = dY
	qp = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	ni = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	if ni != 1 {
		goto hu
	}
	if aJ != 1 {
		goto j
	}
	if base.F64_ne(qp, dY) != 0 {
		goto j
	}
bj:
	zs = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if zs == 0 {
		goto hv
	}
	nj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1701]))) = nj
	nk = 4624070917402656768
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1702]))) = nk
	abc = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = abc
	abd = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = abd
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = nk
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = nj
	Fn1559(m, b+17648, b+1056, 86328, b+1040, 1636064, 1)
	a = m.M
	zt = m.ExcPending
	if zt != 0 {
		goto a
	}
	nl = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = nl
	nm = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = nm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1703]))) = nl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1704]))) = nm
	abe = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = abe
	abf = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = abf
	abg = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = abg
	abh = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = abh
	abi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = abi
	abj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = abj
	abk = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = abk
	abl = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = abl
	Fn757(m, b+19888, l1, b+1024, b+1008, b+992, b+976, b+960)
	a = m.M
	zu = m.ExcPending
	if zu != 0 {
		goto a
	}
	abm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = abm
	abn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(l5))) = abn
	goto g
db:
	f1 = base.I32_wrap_i64(a4)
	if f1&-129 != 67 {
		goto hw
	}
	if aI&127 == 67 {
		goto hx
	}
hw:
	if f1 != aI {
		goto h
	}
	if base.I32_trunc_sat_f64_u(qo) == base.I32_trunc_sat_f64_u(dX) {
		goto aA
	}
	goto h
hx:
	aaQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aaQ
	aaR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = aaR
	aaS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = aaS
	aaT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = aaT
	zm = Fn3787(m, b+1232, b+1216)
	a = m.M
	if zm == 0 {
		goto h
	}
	goto aA
dc:
	Fn3694(m, 42, 85048)
	a = m.M
	zq = m.ExcPending
	if zq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = dW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = 37
	dZ = *(*float64)(unsafe.Add(a, uint32(r)+392))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(r)+400)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = base.I64_extend_i32_u(aK)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = dZ
	qq = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	nn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	if nn != 1 {
		goto hy
	}
	if aK != 1 {
		goto d
	}
	if base.F64_eq(qq, dZ) != 0 {
		goto Y
	}
	goto d
hu:
	f2 = base.I32_wrap_i64(ni)
	if f2&-129 != 67 {
		goto hz
	}
	if aJ&127 == 67 {
		goto hA
	}
hz:
	if f2 != aJ {
		goto j
	}
	if base.I32_trunc_sat_f64_u(qp) == base.I32_trunc_sat_f64_u(dY) {
		goto bj
	}
	goto j
hA:
	aa8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aa8
	aa9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = aa9
	aba = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = aba
	abb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = abb
	zr = Fn3787(m, b+1088, b+1072)
	a = m.M
	if zr == 0 {
		goto j
	}
	goto bj
hv:
	Fn3694(m, 42, 85048)
	a = m.M
	zv = m.ExcPending
	if zv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	zx = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if zx == 0 {
		goto c0
	}
	no = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1705]))) = no
	np = 4621819117588971520
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1706]))) = np
	abs = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = abs
	abt = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = abt
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = np
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = no
	Fn1559(m, b+17632, b+912, 86328, b+896, 1638296, 1)
	a = m.M
	zy = m.ExcPending
	if zy != 0 {
		goto a
	}
	zz = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if zz == 0 {
		goto cZ
	}
	abu = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = abu
	abv = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = abv
	abw = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = abw
	abx = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = abx
	Fn1559(m, b+19888, b+880, 86568, b+864, 1638368, 1)
	a = m.M
	zA = m.ExcPending
	if zA != 0 {
		goto a
	}
	aby = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = aby
	abz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = abz
	nq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = nq
	nr = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1707]))) = nr
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1708]))) = nq
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = nr
	abA = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = abA
	abB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = abB
	abC = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = abC
	abD = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = abD
	Fn446(m, b+19888, l1, b+848, b+832, b+816)
	a = m.M
	zB = m.ExcPending
	if zB != 0 {
		goto a
	}
	abE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = abE
	abF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(l5))) = abF
	goto g
hy:
	f3 = base.I32_wrap_i64(nn)
	if f3&-129 != 67 {
		goto hB
	}
	if aK&127 == 67 {
		goto hC
	}
hB:
	if f3 != aK {
		goto d
	}
	if base.I32_trunc_sat_f64_u(qq) == base.I32_trunc_sat_f64_u(dZ) {
		goto Y
	}
	goto d
hC:
	abo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = abo
	abp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = abp
	abq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = abq
	abr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = abr
	zw = Fn3787(m, b+944, b+928)
	a = m.M
	if zw == 0 {
		goto d
	}
	goto Y
c1:
	qr = float64(0)
	goto c2
c4:
	qs = base.F64_convert_i32_u(base.B2i32(2 < uint32(ci&-5)) & base.B2i32(ci&-129 != 67))
	goto c5
aw:
	abQ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = abQ
	abR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = abR
	Fn3806(m, b+19888, b+720, 86176, 1638944)
	a = m.M
	zE = m.ExcPending
	if zE != 0 {
		goto a
	}
	nu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = nu
	nv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = nv
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = 37
	ahE = *(*float64)(unsafe.Add(a, uint32(r)+472))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1709]))) = ahE
	nw = int64(*(*uint8)(unsafe.Add(a, uint32(r)+480)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1710]))) = nw
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = nv
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = nu
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = nw
	abS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1709])))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = abS
	zF = Fn3804(m, b+704, b+688)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = base.F64_convert_i32_s(zF)
	goto B
c6:
	if df == 0 {
		goto B
	}
	abO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = abO
	abP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = abP
	zD = Fn3680(m, b+736)
	a = m.M
	if zD == 0 {
		goto B
	}
	goto aw
ax:
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l5))) = 4687011910778880000
	goto C
c7:
	if dg == 0 {
		goto C
	}
	abU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = abU
	abV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = abV
	zG = Fn3680(m, b+672)
	a = m.M
	if zG == 0 {
		goto C
	}
	goto ax
D:
	ab2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ab2
	ab3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ab3
	goto ay
c8:
	if dh == 0 {
		goto D
	}
	ab0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ab0
	ab1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ab1
	zL = Fn3680(m, b+592)
	a = m.M
	if zL != 0 {
		goto ay
	}
	goto D
F:
	acg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = acg
	ach = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ach
	goto c9
az:
	acm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = acm
	acn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = acn
	aco = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aco
	acp = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = acp
	Fn1974(m, b+17632, b+448, b+432)
	a = m.M
	zQ = m.ExcPending
	if zQ != 0 {
		goto a
	}
	goto da
cX:
	acS = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = acS
	acT = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = acT
	goto b
am:
	ac2 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = ac2
	ac3 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = ac3
	Fn3806(m, b+19888, b+3328, 150192, 1639448)
	a = m.M
	z7 = m.ExcPending
	if z7 != 0 {
		goto a
	}
	nT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = nT
	nU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = nU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = nU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = nT
	ac4 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = ac4
	ac5 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = ac5
	Fn3806(m, b+19888, b+3312, 149152, 1639520)
	a = m.M
	z8 = m.ExcPending
	if z8 != 0 {
		goto a
	}
	di = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = di
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = di
	Fn3806(m, b+19888, b+3296, 147096, 1639592)
	a = m.M
	z9 = m.ExcPending
	if z9 != 0 {
		goto a
	}
	nV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = nV
	nW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = nW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = nW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = nV
	ac6 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = ac6
	ac7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = ac7
	ac8 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = ac8
	ac9 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = ac9
	Fn1066(m, b+19888, b+3280, b+3264)
	a = m.M
	Aa = m.ExcPending
	if Aa != 0 {
		goto a
	}
	nX = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1711]))) = nX
	nY = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1712]))) = nY
	ada = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = ada
	adb = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = adb
	adc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = adc
	add = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = add
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = nX
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = nY
	ade = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = ade
	adf = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = adf
	Fn1332(m, b+19888, l1, b+3248, b+3232, b+3216, b+3200)
	a = m.M
	Ab = m.ExcPending
	if Ab != 0 {
		goto a
	}
	adg = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = adg
	adh = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = adh
	Fn3806(m, b+19888, b+3184, 149152, 1639664)
	a = m.M
	Ac = m.ExcPending
	if Ac != 0 {
		goto a
	}
	dk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = dk
	Fn3806(m, b+19888, b+3168, 90520, 1639736)
	a = m.M
	Ad = m.ExcPending
	if Ad != 0 {
		goto a
	}
	dm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = dn
	F = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = 37
	e = d + l1
	nZ = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[599]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = nZ
	ahL = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[602])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = ahL
	adi = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = adi
	adj = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = adj
	adk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = adk
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = nZ
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = dn
	Fn413(m, b+19888, l1, b+3152, b+3136, b+3120)
	a = m.M
	Ae = m.ExcPending
	if Ae != 0 {
		goto a
	}
	adl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = adl
	adm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = adm
	adn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = adn
	ado = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = ado
	Fn3806(m, b+19888, b+3104, 90520, 1639808)
	a = m.M
	Af = m.ExcPending
	if Af != 0 {
		goto a
	}
	do = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = do
	adp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = adp
	a8 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	n0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	if n0 != 1 {
		goto hD
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = 2
	f7 = base.B2i32(do != 1) | base.F64_ne(a8, a9)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = base.F64_convert_i32_u(f7)
	if f7 != 0 {
		goto p
	}
Z:
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[1595]))))
	d0 = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[1598])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = d0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = base.I64_extend_i32_u(cp) & 255
	if 1 < uint32((cp+-1)&255) {
		goto hE
	}
	qB = float64(0)
	if base.F64_gt(d0, qB)|base.F64_lt(d0, qB) == 1 {
		goto bk
	}
aa:
	adE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = adE
	adF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = adF
	Fn3806(m, b+19888, b+2944, 147096, 1639880)
	a = m.M
	Ao = m.ExcPending
	if Ao != 0 {
		goto a
	}
	n6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = n6
	n7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = n7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = n6
	adG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = adG
	adH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = adH
	Fn3806(m, b+19888, b+2928, 155504, 1639952)
	a = m.M
	Ap = m.ExcPending
	if Ap != 0 {
		goto a
	}
	dp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = dp
	adI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = adI
	if 1 < uint64(dp+-1) {
		goto hF
	}
	qD = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	qE = float64(0)
	if base.F64_gt(qD, qE)|base.F64_lt(qD, qE) == 1 {
		goto bl
	}
bm:
	Fn412(m, b+19888, l1)
	a = m.M
	Bb = m.ExcPending
	if Bb != 0 {
		goto a
	}
	afR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = afR
	afS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = afS
	afT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = afT
	afU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = afU
	Bc = Fn3804(m, b+2016, b+2000)
	a = m.M
	if Bc == 0 {
		goto hG
	}
	afV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = afV
	afW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = afW
	afX = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = afX
	afY = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = afY
	afZ = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = afZ
	af0 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = af0
	Fn1106(m, b+19888, l1, b+1984, b+1968, b+1952)
	a = m.M
	Bd = m.ExcPending
	if Bd != 0 {
		goto a
	}
	af1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = af1
	af2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(l5))) = af2
ab:
	Bg = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if Bg == 0 {
		goto hH
	}
	agd = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = agd
	age = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = age
	agf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = agf
	agg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = agg
	ct = b + 1856
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+8))
	if cu < 6 {
		goto bn
	}
	if cu&2147483519 == 67 {
		goto bn
	}
	ahT = *(*float64)(unsafe.Add(a, uint32(ct)))
	if base.B2i32(cu != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ahT) != 0) != 0 {
		cv = ct
		goto hI
	}
bn:
	cv = b + 1840
hI:
	agh = *(*int64)(unsafe.Add(a, uint32(cv)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = agh
	agi = *(*int64)(unsafe.Add(a, uint32(cv)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = agi
	goto b
p:
	adu = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = adu
	adv = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = adv
	gb = int32(*(*uint8)(unsafe.Add(a, _consts[167])))
	gc = int32(*(*uint16)(unsafe.Add(a, uint32(gb<<1)+uint32(_consts[168]))))
	co = gb * 12
	aL = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[169])))
	Ah = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[170])))
	if uint32(Ah) <= uint32(aL) {
		goto hJ
	}
	*(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[169]))) = aL + gc
	Ai = *(*int32)(unsafe.Add(a, _consts[171]))
	Aj = 72
	*(*uint8)(unsafe.Add(a, uint32(Ai+int32(uint32(aL)>>4)))) = uint8(Aj)
	N = aL
hK:
	Al = 0
	gd = *(*int32)(unsafe.Add(a, _consts[68]))
	aM = gd + N
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = Al
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = 4
	ge = N + 16
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = ge
	*(*int32)(unsafe.Add(a, uint32(aM))) = 0
	base.MemoryFill(m, gd+ge, int32(0), int32(32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = 37
	ahM = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[602])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1713]))) = ahM
	n1 = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[599]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1714]))) = n1
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = n1
	adw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1713])))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = adw
	Fn3768(m, N, 0, b+3056)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+N))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = base.F64_convert_i32_u(N)
	n2 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = n2
	n3 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1715]))) = n3
	n4 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1716]))) = n4
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = n2
	adx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = adx
	ady = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = ady
	adz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = adz
	adA = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	adB = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = n3
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = n4
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = adB
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = adA
	Fn1103(m, b+19888, l1, b+3040, b+3024, b+3008, b+2992)
	a = m.M
	Am = m.ExcPending
	if Am != 0 {
		goto a
	}
	goto Z
hD:
	f8 = base.I32_wrap_i64(do)
	f9 = base.I32_wrap_i64(n0)
	if f9&-129 != 67 {
		goto hL
	}
	if f8&-129 == 67 {
		goto hM
	}
hL:
	if f9 == f8 {
		goto hN
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = 4607182418800017408
	goto p
hM:
	adq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = adq
	adr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = adr
	ads = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = ads
	adt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = adt
	ga = Fn3787(m, b+3088, b+3072)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = 2
	if ga != 0 {
		goto hO
	}
	qA = float64(1)
hP:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = qA
	if ga != 0 {
		goto Z
	}
	goto p
hN:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = 2
	Ag = base.B2i32(base.I32_trunc_sat_f64_u(a8) != base.I32_trunc_sat_f64_u(a9))
	if base.I32_trunc_sat_f64_u(a8) != base.I32_trunc_sat_f64_u(a9) {
		goto hQ
	}
	qz = float64(0)
hR:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = qz
	if base.I32_trunc_sat_f64_u(a8) != base.I32_trunc_sat_f64_u(a9) {
		goto p
	}
	goto Z
hQ:
	qz = float64(1)
	goto hR
hO:
	qA = float64(0)
	goto hP
hJ:
	Ak = Fn3696(m, gc, 72)
	a = m.M
	N = Ak
	goto hK
q:
	agb = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = agb
	agc = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = agc
	Fn3806(m, b+19888, b+1872, 146088, 1641392)
	a = m.M
	Bf = m.ExcPending
	if Bf != 0 {
		goto a
	}
	ow = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ow
	ox = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ox
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = ow
	*(*int64)(unsafe.Add(a, uint32(l5))) = ox
	goto ab
hS:
	Fn3694(m, 42, 85048)
	a = m.M
	Ba = m.ExcPending
	if Ba != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
hT:
	Fn3694(m, 42, 85048)
	a = m.M
	A9 = m.ExcPending
	if A9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
hU:
	Fn3694(m, 42, 85048)
	a = m.M
	A8 = m.ExcPending
	if A8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
hV:
	Fn3694(m, 42, 85048)
	a = m.M
	A7 = m.ExcPending
	if A7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	afP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = afP
	afQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = afQ
	Fn3692(m, b+2960)
	a = m.M
	A6 = m.ExcPending
	if A6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	n5 = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[611]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = n5
	qC = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[614])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = qC
	if n5 != 7 {
		goto bo
	}
	if base.I32_trunc_sat_f64_u(qC) != 0 {
		goto bo
	}
	goto aa
hE:
	if cp&255 == 0 {
		goto aa
	}
	adC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = adC
	adD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = adD
	An = Fn3680(m, b+2976)
	a = m.M
	if An == 0 {
		goto aa
	}
	goto bk
bl:
	adL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = adL
	adM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = adM
	adN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = adN
	adO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = adO
	Fn3806(m, b+19888, b+2896, 90520, 1640024)
	a = m.M
	Ar = m.ExcPending
	if Ar != 0 {
		goto a
	}
	n8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = n8
	n9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = n9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = n9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n8
	gf = 3
	Fn1511(m, b+19888, gf)
	a = m.M
	adP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = adP
	adQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = adQ
	ahN = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	w = d + base.I32_trunc_sat_f64_u(ahN)
	ahO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*float64)(unsafe.Add(a, uint32(w)+24)) = ahO
	adR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(w)+32)) = 0
	*(*uint8)(unsafe.Add(a, uint32(w)+16)) = uint8(adR)
	As = 2
	*(*uint8)(unsafe.Add(a, uint32(w)+17)) = uint8(As)
	ahP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*float64)(unsafe.Add(a, uint32(w)+40)) = ahP
	adS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*uint8)(unsafe.Add(a, uint32(w)+18)) = uint8(adS)
	*(*uint16)(unsafe.Add(a, uint32(w))) = uint16(gf)
	gg = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[1717])))
	if gg != 0 {
		goto hW
	}
	At = Fn3774(m, 226392)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1718]))) = base.F64_convert_i32_u(At)
	oa = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1719]))) = oa
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = oa
	adT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = adT
	adU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = adU
	adV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1718])))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = adV
	Fn2020(m, b+19888, b+2880, 1085408, b+2864)
	a = m.M
	Au = m.ExcPending
	if Au != 0 {
		goto a
	}
hX:
	adW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = adW
	adX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = adX
	adY = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = adY
	adZ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = adZ
	Fn3806(m, b+19888, b+2848, 147224, 1640096)
	a = m.M
	Av = m.ExcPending
	if Av != 0 {
		goto a
	}
	ob = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ob
	ad0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ad0
	if base.I32_wrap_i64(ob) == 0 {
		goto hV
	}
	ad1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = ad1
	ad2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = ad2
	ad3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = ad3
	ad4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = ad4
	Fn1559(m, b+19888, b+2832, 158224, b+2816, 1640168, 1)
	a = m.M
	Aw = m.ExcPending
	if Aw != 0 {
		goto a
	}
	ad5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ad5
	ad6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ad6
	Ax = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if Ax == 0 {
		goto hU
	}
	ad7 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = ad7
	ad8 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = ad8
	ad9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = ad9
	aea = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = aea
	Fn1559(m, b+17648, b+2800, 149152, b+2784, 1640240, 1)
	a = m.M
	Ay = m.ExcPending
	if Ay != 0 {
		goto a
	}
	Az = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if Az != 9 {
		goto hY
	}
	aeb = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = aeb
	aec = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = aec
	Fn1996(m, b+17632, b+2752)
	a = m.M
	AA = m.ExcPending
	if AA != 0 {
		goto a
	}
hZ:
	aeh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	if aeh == 1 {
		gh = b + 17632
		goto h0
	}
	aei = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = aei
	aej = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = aej
	Fn1523(m, b+19888, b+2736)
	a = m.M
	AC = m.ExcPending
	if AC != 0 {
		goto a
	}
	gh = b + 19888
h0:
	ag = *(*float64)(unsafe.Add(a, uint32(gh)))
	if base.F64_lt(base.F64_abs(ag), float64(9.223372036854776e+18)) == 0 {
		goto h1
	}
	gj = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ag))
h2:
	if gj&256 == 0 {
		goto h3
	}
	aek = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = aek
	ael = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = ael
	aem = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = aem
	aen = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = aen
	aeo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = aeo
	aep = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = aep
	aeq = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = aeq
	aer = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = aer
	Fn441(m, b+19888, l1, b+2720, b+2704, b+2688, b+2672)
	a = m.M
	AD = m.ExcPending
	if AD != 0 {
		goto a
	}
	aes = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = aes
	aet = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(l5))) = aet
	goto ab
hF:
	if dp == 0 {
		goto bm
	}
	adJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = adJ
	adK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = adK
	Aq = Fn3680(m, b+2912)
	a = m.M
	if Aq == 0 {
		goto bm
	}
	goto bl
hW:
	*(*uint16)(unsafe.Add(a, uint32(w)+6)) = uint16(gg)
	goto hX
hY:
	aed = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = aed
	aee = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = aee
	Fn3806(m, b+19888, b+2768, 48512, 1640312)
	a = m.M
	AB = m.ExcPending
	if AB != 0 {
		goto a
	}
	aef = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = aef
	aeg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aeg
	goto hZ
h1:
	if 9218868437227405311 < base.I64_reinterpret_f64(ag)&9223372036854775807 {
		gi = 0
		goto h4
	}
	qF = float64(4.294967296e+09)
	d1 = base.F64_copysign(base.F64_sub(ag, base.F64_mul(base.F64_trunc(base.F64_mul(ag, float64(2.3283064365386963e-10))), qF)), ag)
	if base.F64_lt(d1, float64(0)) != 0 {
		goto h5
	}
	qG = d1
h6:
	gi = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(qG))
h4:
	gj = gi
	goto h2
h5:
	qG = base.F64_add(d1, qF)
	goto h6
h3:
	aeu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = aeu
	aev = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = aev
	aew = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = aew
	aex = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = aex
	AE = Fn3804(m, b+2656, b+2640)
	a = m.M
	if AE != 0 {
		goto h7
	}
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1720]))) = p
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1721]))) = p
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1722]))) = p
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1723]))) = p
	oc = 4687020157116088320
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1724]))) = oc
	od = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1725]))) = od
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1726]))) = p
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1727]))) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = oc
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = od
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = p
	Fn1509(m, b+19888, b+2192, b+2176, b+2160, b+2144)
	a = m.M
	AF = m.ExcPending
	if AF != 0 {
		goto a
	}
	oe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = oe
	of = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = of
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = of
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = oe
	aey = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = aey
	aez = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = aez
	Fn235(m, b+17552, l1, b+2128, b+2112)
	a = m.M
	AG = m.ExcPending
	if AG != 0 {
		goto a
	}
	aeA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = aeA
	aeB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = aeB
	Fn237(m, b+19888, l1, b+2096)
	a = m.M
	AH = m.ExcPending
	if AH != 0 {
		goto a
	}
	aeC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = aeC
	aeD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = aeD
	aeE = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = aeE
	aeF = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = aeF
	aeG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = aeG
	aeH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = aeH
	aeI = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = aeI
	aeJ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = aeJ
	Fn441(m, b+19888, l1, b+2080, b+2064, b+2048, b+2032)
	a = m.M
	AI = m.ExcPending
	if AI != 0 {
		goto a
	}
	aeK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = aeK
	aeL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(l5))) = aeL
	goto ab
h7:
	aeM = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = aeM
	aeN = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = aeN
	Fn3806(m, b+19888, b+2624, 147208, 1640528)
	a = m.M
	AJ = m.ExcPending
	if AJ != 0 {
		goto a
	}
	og = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = og
	oh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = oh
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = oh
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = og
	Fn3806(m, b+17600, b+2608, 96992, 1640600)
	a = m.M
	AK = m.ExcPending
	if AK != 0 {
		goto a
	}
	aeO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = aeO
	aeP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(l4))) = aeP
	aeQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = aeQ
	aeR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = aeR
	Fn3806(m, b+19888, b+2592, 96928, 1640672)
	a = m.M
	AL = m.ExcPending
	if AL != 0 {
		goto a
	}
	oi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = oi
	oj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = oj
	ok = 4621256167635550208
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1728]))) = ok
	ol = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1729]))) = ol
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = ok
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = ol
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = oj
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = oi
	AM = Fn3804(m, b+2576, b+2560)
	a = m.M
	if AM == 0 {
		goto h8
	}
	aeS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = aeS
	aeT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = aeT
	Fn3806(m, b+19888, b+2544, 149896, 1640744)
	a = m.M
	AN = m.ExcPending
	if AN != 0 {
		goto a
	}
	aeU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = aeU
	aeV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = aeV
	cr = b + 17600
h9:
	ae4 = *(*int64)(unsafe.Add(a, uint32(cr)+8))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = ae4
	ae5 = *(*int64)(unsafe.Add(a, uint32(cr)))
	*(*int64)(unsafe.Add(a, uint32(l4))) = ae5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = F
	ae6 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = ae6
	ae7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = ae7
	Fn3806(m, b+19888, b+2464, 150808, 1641032)
	a = m.M
	AS = m.ExcPending
	if AS != 0 {
		goto a
	}
	oo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = oo
	op = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = op
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = op
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = oo
	Fn483(m, b+19888, l1, b+2448)
	a = m.M
	AT = m.ExcPending
	if AT != 0 {
		goto a
	}
	ae8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ae8
	ae9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = ae9
	ahQ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*float64)(unsafe.Add(a, uint32(e)+3752)) = ahQ
	oq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*uint8)(unsafe.Add(a, uint32(e)+3760)) = uint8(oq)
	if uint32(base.I32_wrap_i64(oq)) < 3 {
		goto ia
	}
	Fn3723(m, l1)
	a = m.M
ia:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = F
	ahR = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(e)+3720)) = ahR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = 37
	afa = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+3728)) = uint8(afa)
	AU = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if uint32(AU) < 3 {
		goto ib
	}
	Fn3723(m, l1)
	a = m.M
ib:
	cs = 2
	*(*uint8)(unsafe.Add(a, uint32(e)+3600)) = uint8(cs)
	or = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(e)+3592)) = or
	dq = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = dq
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = F
	gk = 7
	*(*uint8)(unsafe.Add(a, uint32(e)+3792)) = uint8(gk)
	u = 0
	*(*int64)(unsafe.Add(a, uint32(e)+3784)) = u
	Fn3723(m, l1)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(e)+3648)) = uint8(cs)
	*(*int64)(unsafe.Add(a, uint32(e)+3640)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = dq
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = F
	*(*uint8)(unsafe.Add(a, uint32(e)+3616)) = uint8(gk)
	*(*int64)(unsafe.Add(a, uint32(e)+3608)) = u
	Fn3723(m, l1)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(e)+3744)) = uint8(cs)
	*(*int64)(unsafe.Add(a, uint32(e)+3736)) = or
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = dq
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1730]))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1731]))) = u
	os = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[793]))))
	ahS = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[794])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = ahS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = os
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1732]))) = u
	ot = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1733]))) = ot
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = os
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = u
	afb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = afb
	afc = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	afd = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = ot
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = afd
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = afc
	afe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = afe
	aff = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = aff
	afg = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = afg
	afh = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = afh
	Fn2507(m, b+19888, b+2432, b+2416, b+2400, b+2384, b+2368, b+2352)
	a = m.M
	AV = m.ExcPending
	if AV != 0 {
		goto a
	}
	afi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = afi
	afj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(l6))) = afj
	AW = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if AW == 0 {
		goto hT
	}
	afk = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = afk
	afl = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = afl
	afm = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = afm
	afn = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = afn
	Fn1559(m, b+19888, b+2336, 146088, b+2320, 1641104, 1)
	a = m.M
	AX = m.ExcPending
	if AX != 0 {
		goto a
	}
	afo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = afo
	afp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = afp
ic:
	ou = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if 1 < uint64(ou+-1) {
		goto id
	}
	qH = *(*float64)(unsafe.Add(a, uint32(l6)))
	qI = float64(0)
	if base.F64_gt(qH, qI)|base.F64_lt(qH, qI) == 1 {
		goto bp
	}
	goto q
h8:
	aeW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = aeW
	aeX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = aeX
	Fn3806(m, b+19888, b+2528, 156192, 1640816)
	a = m.M
	AO = m.ExcPending
	if AO != 0 {
		goto a
	}
	om = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = om
	on = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = on
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = on
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = om
	AP = Fn3786(m, b+2512, 161640, 4)
	a = m.M
	if AP == 0 {
		cq = l4
		goto ie
	}
	aeY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = aeY
	aeZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = aeZ
	Fn3806(m, b+17488, b+2496, 156784, 1640888)
	a = m.M
	AQ = m.ExcPending
	if AQ != 0 {
		goto a
	}
	ae0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = ae0
	ae1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = ae1
	Fn3806(m, b+17472, b+2480, 149896, 1640960)
	a = m.M
	AR = m.ExcPending
	if AR != 0 {
		goto a
	}
	cq = b + 17472
ie:
	ae2 = *(*int64)(unsafe.Add(a, uint32(cq)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ae2
	ae3 = *(*int64)(unsafe.Add(a, uint32(cq)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = ae3
	cr = b + 17584
	goto h9
bp:
	afs = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = afs
	aft = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = aft
	AZ = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if AZ != 9 {
		goto ig
	}
	afu = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = afu
	afv = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = afv
	Fn1996(m, b+19888, b+2272)
	a = m.M
	A0 = m.ExcPending
	if A0 != 0 {
		goto a
	}
	afw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = afw
	afx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = afx
ih:
	afC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = afC
	ov = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ov
	if ov == 1 {
		gl = b + 17584
		goto ii
	}
	afD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = afD
	afE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = afE
	Fn1523(m, b+19888, b+2256)
	a = m.M
	A2 = m.ExcPending
	if A2 != 0 {
		goto a
	}
	gl = b + 19888
ii:
	ah = *(*float64)(unsafe.Add(a, uint32(gl)))
	if base.F64_lt(base.F64_abs(ah), float64(9.223372036854776e+18)) == 0 {
		goto ij
	}
	gn = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ah))
ik:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = base.F64_convert_i32_s(gn&-134221827 | 134221824)
	A3 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	if A3 == 0 {
		goto hS
	}
	afF = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = afF
	afG = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = afG
	afH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = afH
	afI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = afI
	Fn1559(m, b+19888, b+2240, 48512, b+2224, 1641248, 1)
	a = m.M
	A4 = m.ExcPending
	if A4 != 0 {
		goto a
	}
	afJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = afJ
	afK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = afK
	afL = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = afL
	afM = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = afM
	Fn3806(m, b+17456, b+2208, 149136, 1641320)
	a = m.M
	A5 = m.ExcPending
	if A5 != 0 {
		goto a
	}
	afN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = afN
	afO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(l6))) = afO
	goto ic
id:
	if ou == 0 {
		goto q
	}
	afq = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = afq
	afr = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = afr
	AY = Fn3680(m, b+2304)
	a = m.M
	if AY == 0 {
		goto q
	}
	goto bp
ig:
	afy = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = afy
	afz = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = afz
	Fn3806(m, b+19888, b+2288, 48512, 1641176)
	a = m.M
	A1 = m.ExcPending
	if A1 != 0 {
		goto a
	}
	afA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = afA
	afB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = afB
	goto ih
ij:
	if 9218868437227405311 < base.I64_reinterpret_f64(ah)&9223372036854775807 {
		gm = 0
		goto il
	}
	qJ = float64(4.294967296e+09)
	d2 = base.F64_copysign(base.F64_sub(ah, base.F64_mul(base.F64_trunc(base.F64_mul(ah, float64(2.3283064365386963e-10))), qJ)), ah)
	if base.F64_lt(d2, float64(0)) != 0 {
		goto im
	}
	qK = d2
in:
	gm = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(qK))
il:
	gn = gm
	goto ik
im:
	qK = base.F64_add(d2, qJ)
	goto in
hG:
	af3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = af3
	af4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = af4
	af5 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = af5
	af6 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = af6
	af7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = af7
	af8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = af8
	af9 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = af9
	aga = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = aga
	Fn434(m, b+19888, l1, b+1936, b+1920, b+1904, b+1888)
	a = m.M
	Be = m.ExcPending
	if Be != 0 {
		goto a
	}
	goto q
hH:
	agj = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = agj
	agk = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = agk
	goto b
}
func Fn2268(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var D, b, E, F, k, l, f, n, o, p, q, G, H, I, J, K int32
	var r, d, L, N, O, s, P, Q, R, t, S int32
	var u, v, T, U, w, x, V, W, X, Y, Z, aa, ab, ac, e, ad int64
	var j, y, ae, af, ag, ah, ai, aj, ak, al, am, an, g, ao, ap, aq int64
	var ar int64
	var as, z, c, A, at, B, au, h, C, i float64
	D = m.G0
	b = D - 2304
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(E-(b+224)) < 131073 {
		goto g
	}
	Fn1427(m, b+224)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
g:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = u
	k = *(*int32)(unsafe.Add(a, _consts[68]))
	as = *(*float64)(unsafe.Add(a, uint32(l1)))
	l = base.I32_trunc_sat_f64_u(as)
	f = k + l
	z = *(*float64)(unsafe.Add(a, uint32(l2)))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	o = base.I32_wrap_i64(v)
	p = -129
	q = 67
	c = float64(0)
j:
	if n == 72 {
		goto k
	}
	T = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = U
	Fn2465(m, b+2288, b+176)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	A = *(*float64)(unsafe.Add(a, uint32(b)+2288))
	w = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = A
	x = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = x
	if w != x {
		goto l
	}
	if base.F64_lt(c, A) == 0 {
		goto e
	}
m:
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = c
	if n&p != q {
		goto n
	}
	Z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ac
	Fn1679(m, b+2288, b+96, b+80)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
f:
	an = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	au = *(*float64)(unsafe.Add(a, uint32(b)+2288))
	h = au
	g = an
o:
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = g
	if g != 1 {
		goto p
	}
	C = h
q:
	if v != 1 {
		goto b
	}
	if base.F64_eq(C, z) != 0 {
		i = c
		goto c
	}
b:
	c = base.F64_add(c, float64(1))
	goto j
a:
	return
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = i
	m.G0 = b + 2304
	return
e:
	i = float64(-1)
	goto c
p:
	t = base.I32_wrap_i64(g)
	if t&-129 != 67 {
		goto r
	}
	if o&p == q {
		goto s
	}
r:
	if t != o {
		goto b
	}
	if base.I32_trunc_sat_f64_u(h) == base.I32_trunc_sat_f64_u(z) {
		i = c
		goto c
	}
	goto b
n:
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = am
	Fn2471(m, b+2288, b+128, b+112)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto f
t:
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = c
	if base.F64_gt(c, float64(-1)) == 0 {
		goto h
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto h
	}
	d = base.I32_trunc_sat_f64_u(c)
u:
	if 2147483646 < uint32(d) {
		goto i
	}
	if base.F64_ne(c, base.F64_convert_i32_u(d)) != 0 {
		goto i
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(L) <= uint32(d) {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(N) <= uint32(d) {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e = *(*int64)(unsafe.Add(a, uint32(k+O+d<<3)))
	if e == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(e) {
		goto v
	}
	C = base.F64_reinterpret_i64(e)
	goto q
l:
	V = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Y
	I = Fn3800(m, b+160, b+144)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != -1 {
		goto e
	}
	goto m
k:
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if base.F64_lt(c, base.F64_convert_i32_u(H)) != 0 {
		goto t
	}
	goto e
h:
	if base.F64_gt(c, float64(0)) != 0 {
		goto w
	}
	r = 0
x:
	d = r
	goto u
w:
	r = -1
	goto x
i:
	af = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ai
	Fn2471(m, b+2288, b+64, b+48)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto f
d:
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(l)
	y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	ae = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ae
	Fn2157(m, b+2288, b+32, d)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto f
v:
	if e&4398046511104 == 0 {
		goto y
	}
	s = b + 2288
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(s))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
	ad = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	at = *(*float64)(unsafe.Add(a, uint32(b)+2288))
	B = at
	j = ad
z:
	if base.I32_wrap_i64(j) != 0 {
		h = B
		g = j
		goto o
	}
	goto d
y:
	B = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	j = int64(uint64(e)>>43) & 255
	goto z
s:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ar
	S = Fn3787(m, b+16, b)
	a = m.M
	if S != 0 {
		i = c
		goto c
	}
	goto b
	goto b
}
