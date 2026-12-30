package p20

import (
	base "github.com/rin2yh/go-react-wasm2go/internal/enginedev/base"
	_ "github.com/rin2yh/go-react-wasm2go/internal/enginedev/p19"
	"unsafe"
)

func Fn156(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, b, h, i, j, f, k, l, n, o, p, c, d, e int32
	var q, r, s, t, u, v, w, x, y, z int64
	var A float64
	g = m.G0
	b = g - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(h-(b+80)) < 131073 {
		goto b
	}
	Fn1427(m, b+80)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	f = j + l1
	k = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[1]))) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[2]))) = 4681675980849283072
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = base.F64_convert_i32_u(l1)
	Fn3723(m, l1)
	a = m.M
	Fn913(m, b+48, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn95(m, b+48, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = r
	Fn101(m, b+64, l1, b+32)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p == 0 {
		goto d
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	v = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto c
	}
	if d&2147483519 == 67 {
		goto c
	}
	A = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(A) != 0) != 0 {
		e = c
		goto e
	}
c:
	e = b
e:
	w = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	x = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
f:
	m.G0 = b + 2128
	return
a:
	return
d:
	y = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
	goto f
}
func Fn385(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var po, b, pp, pq, f, c, pr, dv, dw, bl, aB, ps, pt, pu, pv, an int32
	var pw, dx, aC, dy, dz, dA, dB, px, aD, dC, dD, py, dE, dF, pz, pA int32
	var pB, pC, dG, dH, pD, pE, pF, K, L, pG, pH, pI, pJ, pK, pL, pM int32
	var pN, N, O, pO, pP, pQ, pR, pS, pT, pU, pV, aE, aF, pW, pX, pY int32
	var pZ, dI, dJ, bm, bn, p0, dK, dL, p1, dM, dN, p2, dO, dP, p3, dQ int32
	var dR, p4, p5, p6, bo, bp, p7, p8, p9, P, Q, qa, qb, qc, qd, qe int32
	var qf, qg, qh, qi, dS, dT, qj, qk, ql, dU, dV, qm, qn, i, j, dW int32
	var dX, qo, dY, dZ, d0, d1, qp, qq, bq, qr, qs, d2, d3, br, aG, qt int32
	var qu, qv, qw, ao, qx, d4, aH, d5, bs, aI, qy, qz, d6, qA, qB, qC int32
	var qD, qE, d7, qF, qG, d8, R, d9, qH, qI, qJ, qK, qL, ea, eb, bt int32
	var aJ, qM, qN, qO, ap, aK, ec, qP, qQ, qR, qS, qT, n, ed, qU, ee int32
	var bu, qV, qW, qX, qY, qZ, q0, q1, q2, q3, q4, ef, q5, bv, eg, eh int32
	var q6, ei, q7, bw, ej, ek, q8, el, q9, bx, em, en, ra, eo, rb, by int32
	var ep, eq, rc, rd, re, er, ac, es, rf, rg, rh, et, ad, eu, ri, rj int32
	var ev, ew, bz, aL, rk, rl, rm, aq, aM, ex, rn, ro, ey, ez, rp, rq int32
	var rr, rs, rt, eA, eB, aN, aO, ru, rv, rw, rx, ry, rz, rA, rB, eC int32
	var eD, rC, rD, rE, rF, rG, eE, eF, rH, rI, rJ, rK, rL, rM, rN, ae int32
	var rO, rP, rQ, rR, rS, rT, rU, eG, rV, rW, eH, eI, rX, aP, eJ, eK int32
	var rY, rZ, eL, eM, r0, eN, eO, r1, r2, eP, eQ, r3, r4, r5, eR, bA int32
	var r6, o, eS, r7, eT, bB, r8, r9, sa, sb, sc, sd, se, sf, sg, sh int32
	var eU, si, bC, eV, eW, sj, eX, sk, bD, eY, eZ, sl, e0, sm, bE, e1 int32
	var e2, sn, e3, so, bF, e4, e5, sp, sq, sr, ss, st, su, e6, e7, sv int32
	var aQ, sw, e8, bG, sx, p, e9, sy, fa, bH, sz, sA, sB, sC, sD, sE int32
	var sF, sG, sH, sI, fb, sJ, bI, fc, fd, sK, fe, sL, bJ, ff, fg, sM int32
	var fh, sN, bK, fi, fj, sO, fk, sP, bL, fl, fm, sQ, sR, sS, sT, sU int32
	var fn, fo, sV, sW, sX, fp, sY, sZ, fq, s0, s1, s2, s3, s4, s5, s6 int32
	var s7, s8, s9, ta, tb, tc, td, te, fr, fs, tf, tg, th, ar, ft, bM int32
	var ti, fu, bN, fv, aR, bO, fw, tj, tk, tl, tm, tn, to, tp, tq, tr int32
	var ts, tt, tu, fx, fy, fz, fA, tv, tw, tx, ty, tz, tA, tB, tC, tD int32
	var tE, S, t, tF, tG, tH, fB, tI, tJ, tK, tL, fC, tM, as, af, bP int32
	var tN, tO, fD, tP, fE, fF, tQ, tR, tS, fG, tT, tU, tV, fH, tW, fI int32
	var fJ, bQ, tX, tY, fK, tZ, t0, t1, t2, t3, t4, t5, bR, fL, bS, fM int32
	var bT, fN, t6, t7, t8, fO, t9, ua, ub, uc, ud, ue, bU, fP, bV, uf int32
	var fQ, fR, fS, bW, ug, uh, ui, uj, fT, uk, fU, fV, aS, fW, ul, aT int32
	var um, un, uo, up, uq, fX, fY, bX, ur, us, ut, uu, fZ, f0, bY, uv int32
	var uw, f1, f2, f3, ux, uy, uz, bZ, f4, b0, aU, uA, f5, f6, uB, uC int32
	var f7, f8, uD, uE, uF, uG, uH, uI, f9, ga, uJ, gb, gc, gd, ge, b1 int32
	var uK, q, gf, uL, gg, b2, uM, uN, uO, uP, uQ, uR, uS, uT, uU, uV int32
	var gh, uW, b3, gi, gj, uX, gk, uY, b4, gl, gm, uZ, gn, u0, b5, gp int32
	var gq, u1, gr, u2, b6, gs, gt, u3, u4, u5, u6, gu, ag, gv, u7, u8 int32
	var u9, gw, ah, gx, va, vb, gy, gz, gA, b7, aV, vc, vd, ve, at, aW int32
	var gB, vf, vg, gC, ai, gD, vh, vi, vj, vk, vl, vm, vn, vo, vp, gE int32
	var vq, vr, au, gF, b8, vs, gG, gH, vt, vu, b9, vv, vw, vx, vy, vz int32
	var vA, gI, gJ, vB, gK, gL, gM, ca, vC, r, gN, vD, gO, cb, vE, vF int32
	var vG, vH, vI, vJ, vK, vL, vM, vN, gP, vO, cc, gQ, gR, vP, gS, vQ int32
	var cd, gT, gU, vR, vS, vT, vU, gV, aj, gW, vV, vW, vX, gX, ak, gY int32
	var vY, vZ, gZ, g0, g1, ce, aX, v0, v1, v2, av, aY, g2, v3, v4, g3 int32
	var al, g4, v5, v6, v7, v8, v9, wa, wb, wc, wd, we, wf, wg, wh, wi int32
	var wj, wk int32
	var e, wl, g5, wm, g6, g7, g8, wn, wo, aw, g9, wp, g, wq, wr, ws int64
	var wt, wu, wv, ww, wx, wy, ha, wz, wA, wB, wC, wD, wE, wF, wG, wH int64
	var wI, wJ, wK, wL, wM, wN, wO, wP, wQ, wR, wS, wT, wU, wV, wW, wX int64
	var wY, wZ, w0, w1, w2, w3, w4, w5, w6, w7, w8, w9, xa, xb, xc, xd int64
	var xe, xf, xg, xh, xi, hb, hc, xj, xk, xl, hd, he, xm, xn, xo, hf int64
	var hg, xp, xq, xr, hh, hi, xs, xt, xu, xv, xw, xx, xy, xz, xA, xB int64
	var xC, xD, xE, xF, xG, xH, xI, xJ, xK, xL, xM, xN, xO, xP, xQ, xR int64
	var xS, xT, xU, xV, xW, xX, xY, xZ, x0, x1, x2, hj, x3, x4, hk, x5 int64
	var hl, hm, hn, ho, k, hp, x6, cf, hq, x7, x8, hr, hs, x9, ht, ya int64
	var hu, yb, cg, hv, hw, yc, yd, ye, yf, yg, yh, hx, yi, yj, hy, yk int64
	var hz, aZ, yl, hA, hB, hC, ym, ch, a0, hD, hE, yn, yo, ax, ci, cj int64
	var yp, yq, yr, ck, ys, yt, yu, cl, yv, yw, yx, yy, yz, yA, yB, cm int64
	var hF, hG, yC, yD, yE, yF, yG, hH, hI, hJ, hK, yH, yI, yJ, yK, yL int64
	var yM, hL, yN, yO, yP, yQ, yR, hM, hN, cn, T, hO, yS, yT, yU, yV int64
	var a1, a2, a3, hP, hQ, yW, hR, U, hS, hT, hU, hV, yX, yY, yZ, y0 int64
	var y1, y2, y3, y4, hW, hX, hY, hZ, co, h0, h1, h2, cp, h3, h4, h5 int64
	var h6, h7, cq, h8, h9, ia, ib, ic, cr, id, ie, y5, y6, y7, y8, ig int64
	var ih, ii, ij, y9, za, zb, zc, zd, ze, zf, zg, ik, zh, zi, zj, zk int64
	var zl, zm, zn, zo, zp, zq, zr, zs, zt, zu, zv, zw, zx, il, zy, zz int64
	var zA, zB, zC, im, zD, zE, zF, zG, zH, in, zI, zJ, io, zK, ip, zL int64
	var zM, zN, iq, zO, ir, zP, zQ, zR, is, zS, zT, cs, zU, zV, zW, zX int64
	var it, zY, a4, iu, zZ, z0, iv, z1, iw, ix, ct, z2, z3, z4, z5, z6 int64
	var iy, z7, z8, iz, iA, z9, Aa, Ab, iB, Ac, Ad, iC, Ae, Af, iD, Ag int64
	var Ah, Ai, Aj, cu, Ak, iE, Al, Am, An, Ao, Ap, Aq, a5, iF, Ar, As int64
	var At, Au, a6, iG, Av, Aw, Ax, Ay, iH, iI, Az, AA, iJ, iK, AB, AC int64
	var iL, iM, iN, AD, AE, iO, AF, a7, iP, AG, AH, iQ, AI, iR, iS, AJ int64
	var AK, iT, AL, AM, AN, AO, AP, AQ, iU, AR, AS, AT, AU, AV, iV, iW int64
	var iX, iY, AW, AX, AY, AZ, iZ, cv, A0, A1, A2, A3, A4, A5, A6, i0 int64
	var A7, A8, A9, Ba, i1, i2, Bb, Bc, Bd, Be, cw, Bf, cx, i3, Bg, i4 int64
	var Bh, i5, cy, Bi, i6, i7, ay, Bj, Bk, Bl, Bm, Bn, Bo, Bp, Bq, az int64
	var Br, Bs, Bt, Bu, Bv, Bw, Bx, By, Bz, BA, i8, i9, ja, jb, BB, BC int64
	var BD, BE, jc, jd, V, je, jf, jg, jh, BF, BG, BH, BI, ji, jj, BJ int64
	var BK, jk, jl, jm, jn, jo, cz, jp, jq, jr, js, cA, jt, ju, jv, cB int64
	var a8, jw, jx, jy, jz, cC, jA, jB, BL, BM, BN, BO, BP, BQ, BR, BS int64
	var BT, BU, BV, BW, BX, BY, jC, jD, BZ, B0, B1, B2, B3, B4, jE, jF int64
	var jG, jH, B5, B6, B7, B8, jI, jJ, W, jK, jL, jM, jN, B9, Ca, Cb int64
	var Cc, Cd, Ce, Cf, Cg, Ch, Ci, jO, jP, jQ, jR, jS, cD, jT, jU, jV int64
	var jW, cE, jX, jY, jZ, cF, j0, j1, j2, j3, cG, j4, j5, Cj, Ck, j6 int64
	var Cl, Cm, Cn, Co, Cp, Cq, Cr, Cs, Ct, Cu, Cv, Cw, Cx, Cy, Cz, j7 int64
	var CA, CB, j8, CC, CD, j9, ka, CE, CF, CG, CH, CI, CJ, CK, CL, CM int64
	var kb, kc, CN, CO, CP, CQ, CR, CS, CT, CU, cH, CV, CW, CX, kd, ke int64
	var CY, CZ, C0, C1, C2, C3, C4, C5, kf, C6, C7, C8, C9, Da, Db, kg int64
	var kh, Dc, Dd, ki, kj, a9, kk, De, Df, Dg, Dh, kl, km, Di, Dj, kn int64
	var ko, Dk, Dl, Dm, Dn, kp, kq, kr, Do, Dp, Dq, ks, Dr, Ds, kt, Dt int64
	var Du, ba, Dv, Dw, ku, Dx, Dy, Dz, bb, kv, DA, DB, DC, DD, DE, DF int64
	var DG, DH, kw, kx, DI, DJ, ky, kz, cI, DK, DL, DM, DN, DO, kA, kB int64
	var cJ, DP, DQ, DR, kC, kD, DS, DT, DU, kE, kF, DV, kG, DW, DX, kH int64
	var kI, kJ, bc, DY, DZ, D0, cK, D1, D2, D3, kK, kL, D4, D5, D6, D7 int64
	var D8, D9, Ea, cL, Eb, Ec, Ed, kM, kN, kO, bd, Ee, Ef, Eg, Eh, Ei int64
	var kP, Ej, Ek, El, Em, En, Eo, kQ, kR, Ep, Eq, Er, Es, kS, Et, Eu int64
	var kT, kU, Ev, Ew, kV, kW, Ex, Ey, kX, cM, am, kY, Ez, EA, kZ, k0 int64
	var k1, EB, EC, k2, k3, ED, EE, k4, k5, k6, EF, EG, k7, k8, EH, EI int64
	var k9, EJ, EK, la, EL, EM, EN, EO, lb, lc, ld, le, lf, lg, lh, li int64
	var EP, EQ, lj, lk, ll, ER, ES, ET, EU, EV, EW, EX, lm, ln, EY, EZ int64
	var E0, E1, E2, lo, E3, E4, lp, E5, E6, cN, lq, lr, E7, E8, ls, E9 int64
	var Fa, lt, lu, Fb, Fc, lv, Fd, lw, Fe, cO, Ff, lx, Fg, Fh, Fi, Fj int64
	var cP, Fk, Fl, Fm, ly, lz, Fn, Fo, lA, Fp, Fq, Fr, Fs, Ft, lB, cQ int64
	var Fu, Fv, Fw, lC, Fx, Fy, lD, Fz, lE, lF, cR, FA, FB, FC, lG, FD int64
	var FE, FF, FG, FH, FI, lH, FJ, cS, FK, FL, FM, FN, FO, FP, FQ, lI int64
	var lJ, cT, lK, lL, lM, FR, FS, FT, FU, FV, FW, lN, lO, lP, lQ, FX int64
	var FY, FZ, F0, F1, F2, F3, F4, F5, F6, lR, F7, F8, F9, Ga, Gb, cU int64
	var lS, lT, Gc, lU, X, lV, lW, lX, lY, Gd, Ge, Gf, Gg, Gh, Gi, Gj int64
	var Gk, lZ, l4, l5, l6, l7, cV, l8, l9, ma, cW, mb, mc, md, cX, me int64
	var mf, mg, mh, mi, cY, mj, mk, Gl, Gm, ml, mm, Gn, Go, Gp, Gq, Gr int64
	var Gs, mn, Gt, Gu, Gv, Gw, Gx, Gy, Gz, GA, GB, GC, GD, GE, GF, GG int64
	var GH, mo, GI, GJ, GK, GL, GM, mp, GN, GO, GP, GQ, mq, mr, GR, GS int64
	var GT, GU, GV, ms, GW, GX, GY, GZ, G1, G2, G3, G4, G5, mt, G6, G7 int64
	var G8, G9, Ha, Hb, Hc, mu, Hd, mv, He, Hf, Hg, Hh, mw, cZ, mx, Hi int64
	var Hj, c0, my, mz, Hk, Hl, c1, mA, mB, Hm, Hn, Ho, Hp, c2, Hq, Hr int64
	var Hs, mC, mD, Ht, Hu, mE, Hv, Hw, Hx, Hy, mF, Hz, HA, HB, HC, HD int64
	var c3, mG, HE, mH, mI, Y, mJ, mK, mL, mM, HF, HG, HH, HI, HJ, HK int64
	var HL, HM, mN, mO, mP, c4, mQ, mR, mS, mT, mU, c5, mV, mW, HN, HO int64
	var mX, mY, mZ, m0, HP, HQ, HR, HS, HT, HU, m1, HV, HW, HX, HY, HZ int64
	var H0, H1, H2, H3, H4, H5, H6, H7, H8, H9, Ia, Ib, m2, Ic, Id, Ie int64
	var If, Ig, m3, Ih, Ii, Ij, Ik, Il, Im, In, Io, Ip, Iq, m4, Ir, Is int64
	var It, Iu, Iv, Iw, Ix, Iy, Iz, IA, IB, IC, ID, IE, c6, m5, m6, IF int64
	var IG, IH, II, IJ, IK, IL, IM, m7, IN, IO, IP, IQ, IR, m8 int64
	var IS, IT, IU, d, IV, v, h, IW, c7, IX, IY, IZ, I0, I1, I2, I3 float64
	var l, I4, w, m9, I5, Z, na, c8, nb, c9, nc, nd, I6, da, ne, I7 float64
	var I8, nf, db, I9, be, ng, nh, Ja, dc, bf, aA, bg, ni, nj, bh, nk float64
	var nl, nm, nn, no, np, nq, nr, Jb, aa, ns, nt, bi, bj, bk, Jc, Jd float64
	var Je, nu, nv, B, C, Jf, Jg, Jh, Ji, Jj, Jk, nw, Jl, ab, nx, dd float64
	var ny, Jm, de, nz, Jn, Jo, df, nA, Jp, nB, nC, dg, dh, Jq, nD, nE float64
	var Jr, nF, nG, nH, nI, Js, nJ, nK, nL, nM, nN, nO, nP, nQ, nR, nS float64
	var nT, nU, nV, nW, Jt, nX, nY, Ju, nZ, n0, Jv, n1, n2, n3, di, n4 float64
	var dj, n5, n6, n7, n8, n9, oa, Jw, Jx, Jy, Jz, u, JA, x, JB, JC float64
	var ob, oc, D, s, od, oe, y, JD, JE, of, og, E, F, oh, oi, oj float64
	var ok, JF, ol, JG, om, JH, on, oo, op, oq, or, os, JI, ot, ou, ov float64
	var dk, ow, dl, JJ, JK, JL, ox, oy, oz, oA, oB, oC, JM, JN, oD, oE float64
	var JO, oF, oG, JP, oH, oI, JQ, oJ, oK, oL, dm, dn, oM, oN, oO, JR float64
	var JS, JT, JU, oP, do, oQ, oR, dp, oS, JV, JW, oT, oU, JX, JY, dq float64
	var oV, oW, oX, JZ, oY, oZ, J0, o0, o1, J1, o2, o3, o4, dr, o5, J2 float64
	var o6, o7, J3, J4, J5, J6, J7, J8, J9, o8, o9, pa, Ka, z, G, Kb float64
	var Kc, pb, pc, H, I, Kd, Ke, Kf, Kg, Kh, Ki, Kj, Kk, Kl, Km, Kn float64
	var Ko, pd, pe, Kp, Kq, Kr, ds, pf, dt, du, pg, Ks, Kt, Ku, Kv, ph float64
	var pi, Kw, Kx, pj, pk, pl, Ky, A, Kz, KA, pm, pn, J, KB, KC, KD float64
	var KE, KF, KG, KH, KI, KJ, KK, KL, KM, KN, KO float64
	po = m.G0
	b = po - 12064
	m.G0 = b
	if 33030144 <= uint32(b+7936) {
		goto aq
	}
	pp = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(pp-(b+7936)) < 131073 {
		goto aq
	}
	Fn1427(m, b+7936)
	a = m.M
	pq = m.ExcPending
	if pq != 0 {
		goto a
	}
aq:
	e = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = e
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	c = f + l1
	IS = *(*float64)(unsafe.Add(a, uint32(c)+8))
	wl = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = wl
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = IS
	g5 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	IT = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = IT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = g5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g5
	wm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = wm
	Fn373(m, b+7904, b+6056)
	a = m.M
	pr = m.ExcPending
	if pr != 0 {
		goto a
	}
	dv = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	dw = int32(*(*uint16)(unsafe.Add(a, uint32(dv<<1)+uint32(_consts[88]))))
	bl = dv * 12
	aB = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[89])))
	ps = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[90])))
	if uint32(ps) <= uint32(aB) {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[89]))) = aB + dw
	pt = *(*int32)(unsafe.Add(a, _consts[91]))
	pu = 72
	*(*uint8)(unsafe.Add(a, uint32(pt+int32(uint32(aB)>>4)))) = uint8(pu)
	an = aB
ch:
	pw = 0
	dx = *(*int32)(unsafe.Add(a, _consts[0]))
	aC = dx + an
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = pw
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = 4
	dy = an + 16
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = dy
	*(*int32)(unsafe.Add(a, uint32(aC))) = 0
	base.MemoryFill(m, dx+dy, int32(0), int32(32))
	dz = f + an
	*(*int32)(unsafe.Add(a, uint32(dz))) = 0
	g6 = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g6
	dA = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = base.F64_convert_i32_u(dA)
	dB = f + dA
	g7 = int64(*(*uint8)(unsafe.Add(a, uint32(dB)+2752)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = g6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = g7
	IU = *(*float64)(unsafe.Add(a, uint32(dB)+2744))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = IU
	d = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	g8 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	IV = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = IV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = base.F64_convert_i32_u(an)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = g8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = g7
	wn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = wn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = g8
	wo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = wo
	Fn2481(m, b+7856, b+6040, b+6024)
	a = m.M
	px = m.ExcPending
	if px != 0 {
		goto a
	}
	v = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[97])))
	aD = base.I32_trunc_sat_f64_u(v)
	aw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98])))
	g9 = aw & 4294967295
	if g9 != 0 {
		goto ci
	}
	if aD == 0 {
		goto f
	}
ci:
	dC = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = base.F64_convert_i32_u(dC)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = 37
	h = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = h
	dD = f + dC
	IW = *(*float64)(unsafe.Add(a, uint32(dD)+2504))
	wp = int64(*(*uint8)(unsafe.Add(a, uint32(dD)+2512)))
	g = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = wp
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = IW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = g
	wq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = wq
	py = Fn3786(m, b+6008, 137904, 8)
	a = m.M
	if py != 0 {
		goto cj
	}
	wr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = wr
	ws = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = ws
	dE = 10528
	dF = 10520
	pz = Fn3786(m, b+5976, 137952, 7)
	a = m.M
	if pz != 0 {
		i = dE
		j = dF
		l = h
		k = g
		goto b
	}
	wt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = wt
	wu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = wu
	pA = Fn3786(m, b+5960, 137968, 5)
	a = m.M
	if pA != 0 {
		i = dE
		j = dF
		l = h
		k = g
		goto b
	}
	wv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = wv
	ww = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = ww
	pB = Fn3786(m, b+5944, 154960, 7)
	a = m.M
	if pB == 0 {
		goto ck
	}
	c7 = float64(154656)
cl:
	ha = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ha
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = c7
	i = 10544
	j = 10536
	l = c7
	k = ha
b:
	hp = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = hp
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = hp
	dW = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = base.F64_convert_i32_u(dW)
	dX = f + dW
	x6 = int64(*(*uint8)(unsafe.Add(a, uint32(dX+i))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = x6
	I4 = *(*float64)(unsafe.Add(a, uint32(dX+j)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = I4
	w = l
	cf = k
cm:
	hq = int64(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = hq
	m9 = *(*float64)(unsafe.Add(a, uint32(c)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = m9
	if hq == 1 {
		Z = m9
		goto cn
	}
	x7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = x7
	x8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = x8
	Fn1523(m, b+10000, b+5096)
	a = m.M
	qo = m.ExcPending
	if qo != 0 {
		goto a
	}
	I5 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	Z = I5
cn:
	if base.F64_lt(base.F64_abs(Z), float64(9.223372036854776e+18)) == 0 {
		goto co
	}
	dZ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(Z))
cp:
	hr = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = hr
	d0 = int32(uint32(dZ)>>2) & 1
	c9 = base.F64_convert_i32_u(d0)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = c9
	nc = float64(0)
	d1 = base.F64_gt(c9, nc) | base.F64_lt(c9, nc)
	if d1 == 0 {
		goto cq
	}
	if d1 != 0 {
		goto cr
	}
	nd = float64(1)
cs:
	cg = hr
	db = nd
ar:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = cg
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = db
	if d0 == 0 {
		be = v
		aZ = aw
		goto as
	}
	if g9 != 7 {
		goto ct
	}
	if aD == 0 {
		goto cu
	}
ct:
	bq = base.I32_wrap_i64(aw)
	if bq < 6 {
		goto z
	}
	if base.B2i32(bq == 7)&base.B2i32(aD == 0) != 0 {
		goto z
	}
	if bq|128 == 195 {
		goto z
	}
	hv = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = hv
	hw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = hw
	yc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = yc
	yd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = yd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = hv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = hw
	Fn1765(m, b+10000, b+5048, b+5032)
	a = m.M
	qr = m.ExcPending
	if qr != 0 {
		goto a
	}
	ye = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ye
	yf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = yf
cv:
	hx = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = hx
	yi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = yi
	yj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = yj
	hy = 4684611402017538048
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = hy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = hy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = hx
	Fn1710(m, b+7888, b+5016, b+5000)
	a = m.M
	qs = m.ExcPending
	if qs != 0 {
		goto a
	}
	I9 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	yk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	be = I9
	aZ = yk
as:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = be
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = aZ
	d2 = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	d3 = int32(*(*uint16)(unsafe.Add(a, uint32(d2<<1)+uint32(_consts[88]))))
	br = d2 * 12
	aG = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[89])))
	qt = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[90])))
	if uint32(qt) <= uint32(aG) {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[89]))) = aG + d3
	qu = *(*int32)(unsafe.Add(a, _consts[91]))
	qv = 72
	*(*uint8)(unsafe.Add(a, uint32(qu+int32(uint32(aG)>>4)))) = uint8(qv)
	ao = aG
cx:
	qx = 0
	d4 = *(*int32)(unsafe.Add(a, _consts[0]))
	aH = d4 + ao
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = qx
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = 4
	d5 = ao + 16
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = d5
	*(*int32)(unsafe.Add(a, uint32(aH))) = 0
	base.MemoryFill(m, d4+d5, int32(0), int32(32))
	bs = f + ao
	*(*int32)(unsafe.Add(a, uint32(bs))) = 0
	yl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = yl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = base.F64_convert_i32_u(ao)
	hA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = hA
	aI = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	ng = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	hB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	nh = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	hC = hA & 4294967295
	if hC != 7 {
		goto at
	}
	if base.I32_trunc_sat_f64_u(ng) != 0 {
		goto at
	}
	ym = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	Ja = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	a2 = ym
	a3 = hB
	bj = nh
	bk = Ja
A:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = a3
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = a2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = bk
	qS = *(*int32)(unsafe.Add(a, uint32(bs)))
	if qS == 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = 37
	hP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = hQ
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = d
	yW = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	Jc = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = Jc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = hQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = hP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = yW
	qT = m.G0
	n = qT - 48
	m.G0 = n
	ed = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	if ed == 6 {
		goto cy
	}
	if ed != 33 {
		goto cz
	}
	qU = 0
	ee = *(*int32)(unsafe.Add(a, _consts[0]))
	Jd = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	bu = ee + base.I32_trunc_sat_f64_u(Jd)
	qV = *(*int32)(unsafe.Add(a, uint32(bu)))
	if qV == qU {
		goto cA
	}
	qW = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	if qW != 0 {
		goto cB
	}
cA:
	hR = 0
	*(*int64)(unsafe.Add(a, uint32(n)+40)) = hR
	*(*int64)(unsafe.Add(a, uint32(n)+32)) = hR
p:
	hT = *(*int64)(unsafe.Add(a, uint32(n)+40))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(n)+32))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = hU
	*(*int64)(unsafe.Add(a, uint32(n))) = hU
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = hT
	Fn1891(m, b+7040, n)
	a = m.M
au:
	m.G0 = n + 48
	hV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126])))
	if 1 < uint64(hV+-1) {
		goto cC
	}
	nu = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[127])))
	nv = float64(0)
	if base.F64_gt(nu, nv)|base.F64_lt(nu, nv) == 1 {
		goto av
	}
aw:
	Fn3694(m, 42, 86776)
	a = m.M
	wk = m.ExcPending
	if wk != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
cg:
	pv = Fn3696(m, dw, 72)
	a = m.M
	an = pv
	goto ch
f:
	in = int64(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = in
	nw = *(*float64)(unsafe.Add(a, uint32(c)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = nw
	if in == 1 {
		ab = nw
		goto cD
	}
	zI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = zI
	zJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = zJ
	Fn1523(m, b+10000, b+4376)
	a = m.M
	ro = m.ExcPending
	if ro != 0 {
		goto a
	}
	Jl = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	ab = Jl
cD:
	if base.F64_lt(base.F64_abs(ab), float64(9.223372036854776e+18)) == 0 {
		goto cE
	}
	ez = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ab))
cF:
	if ez&7 != 0 {
		goto cG
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = 37
	Jm = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = Jm
	io = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = io
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = io
	zK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = zK
	rp = Fn3786(m, b+4360, 155120, 9)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = 2
	de = base.F64_convert_i32_s(rp)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = de
	nz = float64(0)
	if base.F64_gt(de, nz)|base.F64_lt(de, nz) != 0 {
		goto cH
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = 37
	Jn = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = Jn
	ip = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = ip
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = ip
	zL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = zL
	rq = Fn3786(m, b+4344, 154768, 11)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = base.F64_convert_i32_s(rq)
cH:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = 37
	Jo = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[138]))) = Jo
	zM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = zM
	zN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = zN
	iq = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139]))) = iq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140]))) = iq
	zO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[141]))) = zO
	rr = Fn3786(m, b+4328, 154928, 8)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = 2
	df = base.F64_convert_i32_s(rr)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = df
	nA = float64(0)
	if base.F64_gt(df, nA)|base.F64_lt(df, nA) != 0 {
		goto cI
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = 37
	Jp = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[142]))) = Jp
	ir = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = ir
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144]))) = ir
	zP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = zP
	rs = Fn3786(m, b+4312, 155240, 10)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = base.F64_convert_i32_s(rs)
cI:
	zQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = zQ
	zR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = zR
	is = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	if 1 < uint64(is+-1) {
		goto cJ
	}
	nB = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	nC = float64(0)
	if base.F64_gt(nB, nC)|base.F64_lt(nB, nC) == 1 {
		goto ax
	}
e:
	iC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98])))
	if 1 < uint64(iC+-1) {
		goto cK
	}
	nL = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[97])))
	nM = float64(0)
	if base.F64_gt(nL, nM)|base.F64_lt(nL, nM) != 1 {
		goto B
	}
C:
	Ai = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = Ai
	Aj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = Aj
	Fn3806(m, b+10000, b+4072, 86664, 1201400)
	a = m.M
	rG = m.ExcPending
	if rG != 0 {
		goto a
	}
	cu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = cu
	Ak = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = Ak
	iE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147])))
	nP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[146])))
	nQ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	if cu != 1 {
		goto cL
	}
	if iE != 1 {
		goto h
	}
	if base.F64_ne(nQ, nP) != 0 {
		goto h
	}
	ae = b + 7904
q:
	iL = *(*int64)(unsafe.Add(a, uint32(ae)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(ae)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = iM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = iM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = iL
	iN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98])))
	if 1 < uint64(iN+-1) {
		goto cM
	}
	nV = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[97])))
	nW = float64(0)
	if base.F64_gt(nV, nW)|base.F64_lt(nV, nW) == 1 {
		goto ay
	}
az:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = 0
	A9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = A9
	Ba = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = Ba
r:
	n9 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[97])))
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	oa = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98])))
	if i2 != 1 {
		goto cN
	}
	if i1 != 1 {
		goto i
	}
	if base.F64_ne(n9, oa) != 0 {
		goto i
	}
d:
	kf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	if 1 < uint64(kf+-1) {
		goto cO
	}
	op = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	oq = float64(0)
	if base.F64_gt(op, oq)|base.F64_lt(op, oq) == 1 {
		goto aA
	}
aB:
	kg = 4680691917942423552
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148]))) = kg
	kh = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = kh
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = kg
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = kh
	Fn1978(m, b+10000, b+2856, -199021106)
	a = m.M
	s6 = m.ExcPending
	if s6 != 0 {
		goto a
	}
	Dc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = Dc
	Dd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = Dd
cP:
	ki = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = kj
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = kj
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = ki
	Fn3806(m, b+10000, b+2840, 156192, 1203344)
	a = m.M
	s7 = m.ExcPending
	if s7 != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = a9
	kk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = kk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = kk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = a9
	if 1 < uint64(a9+-1) {
		goto cQ
	}
	or = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	os = float64(0)
	if base.F64_gt(or, os)|base.F64_lt(or, os) == 1 {
		goto aC
	}
D:
	kn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ko
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = ko
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = kn
	tb = Fn3786(m, b+2776, 149984, 6)
	a = m.M
	if tb != 0 {
		goto cR
	}
	Dk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = Dk
	Dl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = Dl
	tc = Fn3786(m, b+2760, 46760, 5)
	a = m.M
	if tc == 0 {
		goto aD
	}
	Dm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = Dm
	Dn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = Dn
	Fn3806(m, b+10000, b+2744, 86568, 1203488)
	a = m.M
	td = m.ExcPending
	if td != 0 {
		goto a
	}
	kp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = kp
	kq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = kq
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = kq
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = kp
	te = Fn3786(m, b+2728, 157080, 4)
	a = m.M
	if te == 0 {
		goto aD
	}
cR:
	kr = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = kr
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = kr
	fr = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = base.F64_convert_i32_u(fr)
	fs = f + fr
	Do = int64(*(*uint8)(unsafe.Add(a, uint32(fs)+uint32(_consts[150]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = Do
	JI = *(*float64)(unsafe.Add(a, uint32(fs)+uint32(_consts[151])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = JI
s:
	kG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	if 1 < uint64(kG+-1) {
		goto cS
	}
	oD = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	oE = float64(0)
	if base.F64_gt(oD, oE)|base.F64_lt(oD, oE) == 1 {
		goto aE
	}
j:
	cL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = cL
	Eb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = Eb
	if 1 < uint64(cL+-1) {
		goto cT
	}
	oH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	oI = float64(0)
	if base.F64_gt(oH, oI)|base.F64_lt(oH, oI) == 1 {
		goto aF
	}
t:
	kP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	if 1 < uint64(kP+-1) {
		goto cU
	}
	oJ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	oK = float64(0)
	if base.F64_gt(oJ, oK)|base.F64_lt(oJ, oK) == 1 {
		goto aG
	}
aH:
	kQ = 4680691917942423552
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = kQ
	kR = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153]))) = kR
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = kQ
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = kR
	Fn1978(m, b+10000, b+2184, -199021106)
	a = m.M
	tE = m.ExcPending
	if tE != 0 {
		goto a
	}
	Ep = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = Ep
	Eq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = Eq
cV:
	Er = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = Er
	Es = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = Es
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = 37
	oL = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = oL
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = base.I64_extend_i32_u(S)
	if S|128 != 195 {
		goto c
	}
	t = f + base.I32_trunc_sat_f64_u(oL)
	tF = *(*int32)(unsafe.Add(a, uint32(t)))
	switch tF + -5 {
	case 0:
		goto cW
	default:
	case 2:
		goto cX
	case 3:
		goto cY
	case 4:
		goto cZ
	case 6:
		goto c0
	case 10:
		goto c1
	}
c:
	lo = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = lo
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = lo
	bU = *(*int32)(unsafe.Add(a, uint32(c)))
	oP = base.F64_convert_i32_u(bU)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = oP
	fP = f + bU
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(fP)+2448)))
	do = *(*float64)(unsafe.Add(a, uint32(fP)+2440))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = do
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = base.I64_extend_i32_u(bV) & 255
	if 1 < uint32((bV+-1)&255) {
		goto c2
	}
	oQ = float64(0)
	if base.F64_gt(do, oQ)|base.F64_lt(do, oQ) != 1 {
		goto aI
	}
c3:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = 37
	JZ = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = JZ
	lA = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = lA
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = lA
	Fp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = Fp
	un = Fn3786(m, b+1688, 155336, 16)
	a = m.M
	if un != 0 {
		goto c4
	}
	Fq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = Fq
	Fr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = Fr
	uo = Fn3786(m, b+1672, 155384, 14)
	a = m.M
	if uo != 0 {
		goto c5
	}
	Fs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = Fs
	Ft = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = Ft
	up = Fn3786(m, b+1656, 155408, 17)
	a = m.M
	if up == 0 {
		goto c6
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = 4684660330284974080
k:
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = cQ
	Fu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = Fu
	if 1 < uint64(cQ+-1) {
		goto c7
	}
	oY = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	oZ = float64(0)
	if base.F64_gt(oY, oZ)|base.F64_lt(oY, oZ) == 1 {
		goto aJ
	}
l:
	mx = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = mx
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = mx
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = base.F64_convert_i32_u(au)
	gF = f + au
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(gF)+uint32(_consts[154]))))
	du = *(*float64)(unsafe.Add(a, uint32(gF)+uint32(_consts[155])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = du
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = base.I64_extend_i32_u(b8) & 255
	if 1 < uint32((b8+-1)&255) {
		goto c8
	}
	pg = float64(0)
	if base.F64_gt(du, pg)|base.F64_lt(du, pg) == 1 {
		gH = au
		goto aK
	}
	b9 = au
aL:
	c1 = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = c1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = d
	mA = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = mA
	Ku = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = Ku
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	mB = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	Kv = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = Kv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = mB
	Hm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = Hm
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = mA
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = mB
	Hn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = Hn
	Fn378(m, b+10000, b9, b+664, b+648)
	a = m.M
	vv = m.ExcPending
	if vv != 0 {
		goto a
	}
	Ho = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = Ho
	Hp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = Hp
c9:
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = c2
	Hq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = Hq
	if 1 < uint64(c2+-1) {
		goto da
	}
	ph = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	pi = float64(0)
	if base.F64_gt(ph, pi)|base.F64_lt(ph, pi) == 1 {
		goto aM
	}
m:
	c6 = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = c6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	m5 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = m5
	KM = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = KM
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = d
	m6 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	KN = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = KN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = m6
	wa = *(*int32)(unsafe.Add(a, uint32(c)))
	IF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = IF
	IG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = IG
	IH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = IH
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = m5
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = m6
	II = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = II
	IJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = IJ
	IK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = IK
	IL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = IL
	IM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = IM
	Fn476(m, b+10000, wa, b+104, b+88, b+72, b+56, b+40)
	a = m.M
	wb = m.ExcPending
	if wb != 0 {
		goto a
	}
cG:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = d
	m7 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	KO = *(*float64)(unsafe.Add(a, uint32(c)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = KO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = m7
	wc = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = m7
	IN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = IN
	IO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = IO
	IP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = IP
	Fn491(m, b+10000, wc, b+24, b+8)
	a = m.M
	wd = m.ExcPending
	if wd != 0 {
		goto a
	}
	we = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if we == 0 {
		goto db
	}
	IQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = IQ
	IR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = IR
dc:
	m.G0 = b + 12064
	return
dd:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = d
	hk = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	I3 = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = I3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = hk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = hk
	x5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = x5
	Fn3806(m, b+10000, b+5864, 101704, 1200608)
	a = m.M
	qm = m.ExcPending
	if qm != 0 {
		goto a
	}
	hl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = hm
	hn = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = hn
	ho = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = ho
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = hn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = ho
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = hm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = hl
	qn = Fn3804(m, b+5848, b+5832)
	a = m.M
	if qn != 0 {
		goto f
	}
	i = 10560
	j = 10552
	l = h
	k = g
	goto b
cj:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = d
	hj = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	I1 = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = I1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = hj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = hj
	x3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = x3
	Fn374(m, b+7168, b+5992)
	a = m.M
	ql = m.ExcPending
	if ql != 0 {
		goto a
	}
	dU = 10528
	dV = 10520
	x4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	if x4 != 1 {
		i = dU
		j = dV
		l = h
		k = g
		goto b
	}
	I2 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
	if base.F64_ne(I2, float64(0)) != 0 {
		i = dU
		j = dV
		l = h
		k = g
		goto b
	}
	goto f
de:
	wz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = wz
	wA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = wA
	dG = 10544
	dH = 10536
	pD = Fn3786(m, b+5912, 155208, 10)
	a = m.M
	if pD != 0 {
		i = dG
		j = dH
		l = h
		k = g
		goto b
	}
	wB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = wB
	wC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = wC
	pE = Fn3786(m, b+5896, 155072, 9)
	a = m.M
	if pE != 0 {
		i = dG
		j = dH
		l = h
		k = g
		goto b
	}
	wD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = wD
	wE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = wE
	pF = Fn3786(m, b+5880, 154592, 5)
	a = m.M
	if pF != 0 {
		goto dd
	}
	wF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = wF
	wG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = wG
	K = 10560
	L = 10552
	pG = Fn3786(m, b+5816, 154832, 8)
	a = m.M
	if pG != 0 {
		i = K
		j = L
		l = h
		k = g
		goto b
	}
	wH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = wH
	wI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = wI
	pH = Fn3786(m, b+5800, 154848, 8)
	a = m.M
	if pH != 0 {
		i = K
		j = L
		l = h
		k = g
		goto b
	}
	wJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = wJ
	wK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179]))) = wK
	pI = Fn3786(m, b+5784, 155024, 9)
	a = m.M
	if pI != 0 {
		i = K
		j = L
		l = h
		k = g
		goto b
	}
	wL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[180]))) = wL
	wM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181]))) = wM
	pJ = Fn3786(m, b+5768, 135960, 9)
	a = m.M
	if pJ != 0 {
		i = K
		j = L
		l = h
		k = g
		goto b
	}
	wN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182]))) = wN
	wO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183]))) = wO
	pK = Fn3786(m, b+5752, 154992, 7)
	a = m.M
	if pK != 0 {
		i = K
		j = L
		l = h
		k = g
		goto b
	}
	wP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184]))) = wP
	wQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[185]))) = wQ
	pL = Fn3786(m, b+5736, 154928, 8)
	a = m.M
	if pL != 0 {
		i = K
		j = L
		l = h
		k = g
		goto b
	}
	wR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[186]))) = wR
	wS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[187]))) = wS
	pM = Fn3786(m, b+5720, 155120, 9)
	a = m.M
	if pM != 0 {
		i = K
		j = L
		l = h
		k = g
		goto b
	}
	wT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[188]))) = wT
	wU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[189]))) = wU
	pN = Fn3786(m, b+5704, 125104, 11)
	a = m.M
	if pN != 0 {
		i = K
		j = L
		l = h
		k = g
		goto b
	}
	wV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[190]))) = wV
	wW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191]))) = wW
	N = 10576
	O = 10568
	pO = Fn3786(m, b+5688, 154816, 4)
	a = m.M
	if pO != 0 {
		i = N
		j = O
		l = h
		k = g
		goto b
	}
	wX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192]))) = wX
	wY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193]))) = wY
	pP = Fn3786(m, b+5672, 154944, 7)
	a = m.M
	if pP != 0 {
		i = N
		j = O
		l = h
		k = g
		goto b
	}
	wZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[194]))) = wZ
	w0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[195]))) = w0
	pQ = Fn3786(m, b+5656, 155088, 9)
	a = m.M
	if pQ != 0 {
		i = N
		j = O
		l = h
		k = g
		goto b
	}
	w1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[196]))) = w1
	w2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[197]))) = w2
	pR = Fn3786(m, b+5640, 154896, 8)
	a = m.M
	if pR != 0 {
		i = N
		j = O
		l = h
		k = g
		goto b
	}
	w3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[198]))) = w3
	w4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[199]))) = w4
	pS = Fn3786(m, b+5624, 155104, 9)
	a = m.M
	if pS != 0 {
		i = N
		j = O
		l = h
		k = g
		goto b
	}
	w5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[200]))) = w5
	w6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[201]))) = w6
	pT = Fn3786(m, b+5608, 154912, 8)
	a = m.M
	if pT != 0 {
		i = N
		j = O
		l = h
		k = g
		goto b
	}
	w7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[202]))) = w7
	w8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[203]))) = w8
	pU = Fn3786(m, b+5592, 155008, 9)
	a = m.M
	if pU != 0 {
		i = N
		j = O
		l = h
		k = g
		goto b
	}
	w9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = w9
	xa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = xa
	pV = Fn3786(m, b+5576, 154792, 4)
	a = m.M
	if pV != 0 {
		i = N
		j = O
		l = h
		k = g
		goto b
	}
	xb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = xb
	xc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[207]))) = xc
	aE = 10592
	aF = 10584
	pW = Fn3786(m, b+5560, 154704, 11)
	a = m.M
	if pW != 0 {
		i = aE
		j = aF
		l = h
		k = g
		goto b
	}
	xd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208]))) = xd
	xe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[209]))) = xe
	pX = Fn3786(m, b+5544, 154880, 8)
	a = m.M
	if pX != 0 {
		i = aE
		j = aF
		l = h
		k = g
		goto b
	}
	xf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[210]))) = xf
	xg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[211]))) = xg
	pY = Fn3786(m, b+5528, 155136, 9)
	a = m.M
	if pY != 0 {
		i = aE
		j = aF
		l = h
		k = g
		goto b
	}
	xh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[212]))) = xh
	xi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[213]))) = xi
	pZ = Fn3786(m, b+5512, 155192, 10)
	a = m.M
	if pZ != 0 {
		i = aE
		j = aF
		l = h
		k = g
		goto b
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = d
	dI = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = base.F64_convert_i32_u(dI)
	hb = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = hb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = hb
	dJ = f + dI
	IX = *(*float64)(unsafe.Add(a, uint32(dJ)+uint32(_consts[214])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[215]))) = IX
	hc = int64(*(*uint8)(unsafe.Add(a, uint32(dJ)+uint32(_consts[216]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[217]))) = hc
	xj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[218]))) = xj
	xk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[219]))) = xk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[220]))) = hc
	xl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[221]))) = xl
	bm = 10640
	bn = 10632
	p0 = Fn3804(m, b+5496, b+5480)
	a = m.M
	if p0 != 0 {
		i = bm
		j = bn
		l = h
		k = g
		goto b
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	dK = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = base.F64_convert_i32_u(dK)
	hd = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = hd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = hd
	dL = f + dK
	IY = *(*float64)(unsafe.Add(a, uint32(dL)+uint32(_consts[222])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[223]))) = IY
	he = int64(*(*uint8)(unsafe.Add(a, uint32(dL)+uint32(_consts[224]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[225]))) = he
	xm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[226]))) = xm
	xn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = xn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = he
	xo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[223])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = xo
	p1 = Fn3804(m, b+5464, b+5448)
	a = m.M
	if p1 != 0 {
		i = bm
		j = bn
		l = h
		k = g
		goto b
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = d
	dM = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = base.F64_convert_i32_u(dM)
	hf = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = hf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = hf
	dN = f + dM
	IZ = *(*float64)(unsafe.Add(a, uint32(dN)+uint32(_consts[230])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = IZ
	hg = int64(*(*uint8)(unsafe.Add(a, uint32(dN)+uint32(_consts[232]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = hg
	xp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = xp
	xq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = xq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = hg
	xr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = xr
	p2 = Fn3804(m, b+5432, b+5416)
	a = m.M
	if p2 != 0 {
		i = bm
		j = bn
		l = h
		k = g
		goto b
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = d
	dO = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = base.F64_convert_i32_u(dO)
	hh = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = hh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = hh
	dP = f + dO
	I0 = *(*float64)(unsafe.Add(a, uint32(dP)+uint32(_consts[238])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = I0
	hi = int64(*(*uint8)(unsafe.Add(a, uint32(dP)+uint32(_consts[240]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = hi
	xs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[242]))) = xs
	xt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[243]))) = xt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[244]))) = hi
	xu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[239])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[245]))) = xu
	p3 = Fn3804(m, b+5400, b+5384)
	a = m.M
	if p3 == 0 {
		goto df
	}
	i = 10672
	j = 10664
	l = h
	k = g
	goto b
ck:
	wx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[246]))) = wx
	wy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[247]))) = wy
	pC = Fn3786(m, b+5928, 154864, 8)
	a = m.M
	if pC == 0 {
		goto de
	}
	c7 = float64(154808)
	goto cl
df:
	xv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248]))) = xv
	xw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249]))) = xw
	dQ = 10704
	dR = 10696
	p4 = Fn3786(m, b+5368, 154576, 6)
	a = m.M
	if p4 != 0 {
		i = dQ
		j = dR
		l = h
		k = g
		goto b
	}
	xx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[250]))) = xx
	xy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[251]))) = xy
	p5 = Fn3786(m, b+5352, 156264, 9)
	a = m.M
	if p5 != 0 {
		i = dQ
		j = dR
		l = h
		k = g
		goto b
	}
	xz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[252]))) = xz
	xA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[253]))) = xA
	p6 = Fn3786(m, b+5336, 154672, 5)
	a = m.M
	if p6 != 0 {
		i = 10720
		j = 10712
		l = h
		k = g
		goto b
	}
	xB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[254]))) = xB
	xC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[255]))) = xC
	bo = 10736
	bp = 10728
	p7 = Fn3786(m, b+5320, 154784, 4)
	a = m.M
	if p7 != 0 {
		i = bo
		j = bp
		l = h
		k = g
		goto b
	}
	xD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[256]))) = xD
	xE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[257]))) = xE
	p8 = Fn3786(m, b+5304, 154824, 3)
	a = m.M
	if p8 != 0 {
		i = bo
		j = bp
		l = h
		k = g
		goto b
	}
	xF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258]))) = xF
	xG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259]))) = xG
	p9 = Fn3786(m, b+5288, 154624, 5)
	a = m.M
	if p9 != 0 {
		i = bo
		j = bp
		l = h
		k = g
		goto b
	}
	xH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260]))) = xH
	xI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261]))) = xI
	P = 10752
	Q = 10744
	qa = Fn3786(m, b+5272, 156280, 17)
	a = m.M
	if qa != 0 {
		i = P
		j = Q
		l = h
		k = g
		goto b
	}
	xJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262]))) = xJ
	xK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[263]))) = xK
	qb = Fn3786(m, b+5256, 156304, 18)
	a = m.M
	if qb != 0 {
		i = P
		j = Q
		l = h
		k = g
		goto b
	}
	xL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[264]))) = xL
	xM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[265]))) = xM
	qc = Fn3786(m, b+5240, 155152, 13)
	a = m.M
	if qc != 0 {
		i = P
		j = Q
		l = h
		k = g
		goto b
	}
	xN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[266]))) = xN
	xO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[267]))) = xO
	qd = Fn3786(m, b+5224, 154688, 11)
	a = m.M
	if qd != 0 {
		i = P
		j = Q
		l = h
		k = g
		goto b
	}
	xP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = xP
	xQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = xQ
	qe = Fn3786(m, b+5208, 154752, 11)
	a = m.M
	if qe != 0 {
		i = P
		j = Q
		l = h
		k = g
		goto b
	}
	xR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268]))) = xR
	xS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269]))) = xS
	qf = Fn3786(m, b+5192, 155240, 10)
	a = m.M
	if qf != 0 {
		i = P
		j = Q
		l = h
		k = g
		goto b
	}
	xT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[270]))) = xT
	xU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[271]))) = xU
	qg = Fn3786(m, b+5176, 154768, 11)
	a = m.M
	if qg != 0 {
		i = P
		j = Q
		l = h
		k = g
		goto b
	}
	xV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[272]))) = xV
	xW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[273]))) = xW
	qh = Fn3786(m, b+5160, 155040, 9)
	a = m.M
	if qh != 0 {
		i = P
		j = Q
		l = h
		k = g
		goto b
	}
	xX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274]))) = xX
	xY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275]))) = xY
	qi = Fn3786(m, b+5144, 101800, 6)
	a = m.M
	if qi != 0 {
		i = 10768
		j = 10760
		l = h
		k = g
		goto b
	}
	xZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[276]))) = xZ
	x0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[277]))) = x0
	dS = 10784
	dT = 10776
	qj = Fn3786(m, b+5128, 154528, 6)
	a = m.M
	if qj != 0 {
		i = dS
		j = dT
		l = h
		k = g
		goto b
	}
	x1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[278]))) = x1
	x2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[279]))) = x2
	qk = Fn3786(m, b+5112, 154432, 12)
	a = m.M
	if qk != 0 {
		i = dS
		j = dT
		l = h
		k = g
		goto b
	}
	w = h
	cf = g
	goto cm
co:
	if 9218868437227405311 < base.I64_reinterpret_f64(Z)&9223372036854775807 {
		dY = 0
		goto dg
	}
	na = float64(4.294967296e+09)
	c8 = base.F64_copysign(base.F64_sub(Z, base.F64_mul(base.F64_trunc(base.F64_mul(Z, float64(2.3283064365386963e-10))), na)), Z)
	if base.F64_lt(c8, float64(0)) != 0 {
		goto dh
	}
	nb = c8
di:
	dY = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(nb))
dg:
	dZ = dY
	goto cp
dh:
	nb = base.F64_add(c8, na)
	goto di
cq:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = 37
	I6 = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[280]))) = I6
	hs = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281]))) = hs
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[282]))) = hs
	x9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[283]))) = x9
	ht = 2
	qp = Fn3786(m, b+5080, 154576, 6)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ht
	da = base.F64_convert_i32_s(qp)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = da
	ne = float64(0)
	if base.F64_gt(da, ne)|base.F64_lt(da, ne) != 1 {
		goto dj
	}
	ya = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	I7 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	cg = ya
	db = I7
	goto ar
cr:
	nd = float64(0)
	goto cs
dj:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = 37
	I8 = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[284]))) = I8
	hu = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[285]))) = hu
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286]))) = hu
	yb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[284])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287]))) = yb
	qq = Fn3786(m, b+5064, 156264, 9)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = 2
	nf = base.F64_convert_i32_s(qq)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = nf
	cg = ht
	db = nf
	goto ar
cu:
	hz = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = hz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = 0
	be = float64(0)
	aZ = hz
	goto as
z:
	yg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = yg
	yh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = yh
	goto cv
cw:
	qw = Fn3696(m, d3, 72)
	a = m.M
	ao = qw
	goto cx
at:
	ch = hC
	dc = ng
	a0 = hB
	bf = nh
aN:
	hD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = hE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[288]))) = hE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[289]))) = hD
	Fn3806(m, b+10000, b+4984, 147208, 1200680)
	a = m.M
	qy = m.ExcPending
	if qy != 0 {
		goto a
	}
	yn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[290]))) = yn
	yo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[291]))) = yo
	ax = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	aA = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	Fn3806(m, b+10000, b+4968, 86328, 1200752)
	a = m.M
	qz = m.ExcPending
	if qz != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = 2
	ci = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ci
	bg = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = bg
	d6 = base.B2i32(ci != 1)
	ni = base.F64_convert_i32_u(d6 | base.F64_ne(bg, float64(26)))
	if base.F64_ne(bg, float64(5)) != 0 {
		goto dk
	}
	nj = float64(0)
dl:
	if ci != 1 {
		goto dm
	}
	bh = nj
dn:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = bh
	nk = float64(0)
	if base.F64_gt(bh, nk)|base.F64_lt(bh, nk) != 1 {
		goto do
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = base.F64_convert_i32_u(d6 | base.F64_ne(bg, float64(27)))
do:
	cj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = cj
	yp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = yp
	if 1 < uint64(cj+-1) {
		goto dp
	}
	nl = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	nm = float64(0)
	if base.F64_gt(nl, nm)|base.F64_lt(nl, nm) != 1 {
		goto E
	}
aO:
	ck = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ck
	ys = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ys
	if 1 < uint64(ck+-1) {
		goto dq
	}
	nn = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	no = float64(0)
	if base.F64_gt(nn, no)|base.F64_lt(nn, no) != 1 {
		goto F
	}
aP:
	cl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = cl
	yv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = yv
	if 1 < uint64(cl+-1) {
		goto dr
	}
	np = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	nq = float64(0)
	if base.F64_gt(np, nq)|base.F64_lt(np, nq) != 1 {
		goto G
	}
	T = a0
	aa = bf
aQ:
	hO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	if 1 < uint64(hO+-1) {
		goto ds
	}
	ns = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	nt = float64(0)
	if base.F64_gt(ns, nt)|base.F64_lt(ns, nt) != 1 {
		goto H
	}
	a2 = ax
	a3 = T
	bj = aa
	bk = aA
	goto A
dt:
	a2 = ax
	a3 = T
	bj = aa
	bk = aA
	goto A
dk:
	nj = ni
	goto dl
dm:
	bh = ni
	goto dn
E:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = base.F64_convert_i32_u(base.B2i32(base.I32_wrap_i64(ax) == 7) & base.B2i32(base.I32_trunc_sat_f64_u(aA) == 0))
	goto aO
dp:
	if cj == 0 {
		goto E
	}
	yq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[292]))) = yq
	yr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[293]))) = yr
	qA = Fn3680(m, b+4952)
	a = m.M
	if qA != 0 {
		goto aO
	}
	goto E
F:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = base.F64_convert_i32_u(base.B2i32(base.I32_wrap_i64(aZ) == 7) & base.B2i32(base.I32_trunc_sat_f64_u(be) == 0))
	goto aP
dq:
	if ck == 0 {
		goto F
	}
	yt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[294]))) = yt
	yu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[295]))) = yu
	qB = Fn3680(m, b+4936)
	a = m.M
	if qB != 0 {
		goto aP
	}
	goto F
G:
	qD = *(*int32)(unsafe.Add(a, uint32(c)))
	yy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[296]))) = yy
	yz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[297]))) = yz
	yA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[298]))) = yA
	yB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[299]))) = yB
	Fn788(m, b+7600, qD, b+4904, b+4888)
	a = m.M
	qE = m.ExcPending
	if qE != 0 {
		goto a
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	if cm != 0 {
		goto du
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = 0
	cn = 37
aR:
	T = cn
	aa = d
	goto aQ
dr:
	if cl == 0 {
		goto G
	}
	yw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[300]))) = yw
	yx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[301]))) = yx
	qC = Fn3680(m, b+4920)
	a = m.M
	if qC != 0 {
		T = a0
		aa = bf
		goto aQ
	}
	goto G
du:
	nr = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = 2
	d7 = base.B2i32(cm != 7) | base.B2i32(base.I32_trunc_sat_f64_u(nr) != 0)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = base.F64_convert_i32_u(d7)
	hF = 37
	if d7 != 1 {
		cn = hF
		goto aR
	}
	if 33030144 <= uint32(b+10000) {
		goto aS
	}
	qF = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(qF-(b+10000)) < 131073 {
		goto aS
	}
	Fn1427(m, b+10000)
	a = m.M
	qG = m.ExcPending
	if qG != 0 {
		goto a
	}
aS:
	d8 = 3
	Fn1511(m, b+7072, d8)
	a = m.M
	Jb = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[302])))
	R = f + base.I32_trunc_sat_f64_u(Jb)
	*(*uint8)(unsafe.Add(a, uint32(R)+17)) = uint8(cm)
	*(*uint8)(unsafe.Add(a, uint32(R)+16)) = uint8(ch)
	*(*uint8)(unsafe.Add(a, uint32(R)+18)) = uint8(ax)
	*(*float64)(unsafe.Add(a, uint32(R)+24)) = dc
	*(*float64)(unsafe.Add(a, uint32(R)+32)) = nr
	*(*float64)(unsafe.Add(a, uint32(R)+40)) = aA
	*(*uint16)(unsafe.Add(a, uint32(R))) = uint16(d8)
	d9 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[303])))
	if d9 != 0 {
		goto dv
	}
	qH = Fn3774(m, 156664)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[304]))) = base.F64_convert_i32_u(qH)
	hG = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[305]))) = hG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[306]))) = hG
	yC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[302])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[307]))) = yC
	yD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[308])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[309]))) = yD
	yE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[304])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[310]))) = yE
	Fn2020(m, b+9984, b+4872, 1065320, b+4856)
	a = m.M
	qI = m.ExcPending
	if qI != 0 {
		goto a
	}
dw:
	yF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[302])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = yF
	yG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[308])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = yG
	qJ = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	if qJ == 0 {
		goto dx
	}
	hH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = hI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[311]))) = hI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[312]))) = hH
	Fn3806(m, b+7552, b+4840, 88560, 1201040)
	a = m.M
	qK = m.ExcPending
	if qK != 0 {
		goto a
	}
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = hK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[313]))) = hK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[314]))) = hJ
	yH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[315]))) = yH
	yI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[316]))) = yI
	yJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[317]))) = yJ
	yK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[318]))) = yK
	Fn2464(m, b+7584, b+4824, b+4808, b+4792)
	a = m.M
	qL = m.ExcPending
	if qL != 0 {
		goto a
	}
dy:
	hM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = hN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = hN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = hM
	cn = hF
	goto aR
dv:
	*(*uint16)(unsafe.Add(a, uint32(R)+6)) = uint16(d9)
	goto dw
dx:
	ea = 72
	eb = int32(*(*uint16)(unsafe.Add(a, uint32(aI<<1)+uint32(_consts[88]))))
	bt = aI * 12
	aJ = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[89])))
	qM = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[90])))
	if uint32(qM) <= uint32(aJ) {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[89]))) = aJ + eb
	qN = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*uint8)(unsafe.Add(a, uint32(qN+int32(uint32(aJ)>>4)))) = uint8(ea)
	ap = aJ
dA:
	aK = f + ap
	*(*int64)(unsafe.Add(a, uint32(aK)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = ap + 16
	ec = 0
	*(*int32)(unsafe.Add(a, uint32(aK))) = ec
	yL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319]))) = yL
	yM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320]))) = yM
	Fn3768(m, ap, ec, b+4776)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aK))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[321]))) = base.F64_convert_i32_u(ap)
	hL = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[322]))) = hL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[323]))) = hL
	yN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[324]))) = yN
	yO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[325]))) = yO
	yP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[321])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[326]))) = yP
	Fn1774(m, b+10000, b+4760, b+4744)
	a = m.M
	qP = m.ExcPending
	if qP != 0 {
		goto a
	}
	yQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = yQ
	yR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = yR
	goto dy
dz:
	qO = Fn3696(m, eb, ea)
	a = m.M
	ap = qO
	goto dA
H:
	yU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[327]))) = yU
	yV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[328]))) = yV
	Fn3806(m, b+10000, b+4712, 5712, 1201112)
	a = m.M
	qR = m.ExcPending
	if qR != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = a1
	bi = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = bi
	if base.I32_wrap_i64(a1) != 7 {
		ch = a1
		dc = bi
		a0 = T
		bf = aa
		goto aN
	}
	if base.I32_trunc_sat_f64_u(bi) != 0 {
		ch = a1
		dc = bi
		a0 = T
		bf = aa
		goto aN
	}
	goto dt
ds:
	if hO == 0 {
		goto H
	}
	yS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329]))) = yS
	yT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330]))) = yT
	qQ = Fn3680(m, b+4728)
	a = m.M
	if qQ != 0 {
		a2 = ax
		a3 = T
		bj = aa
		bk = aA
		goto A
	}
	goto H
cy:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = 2
	qY = *(*int32)(unsafe.Add(a, _consts[0]))
	Je = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	qZ = *(*int32)(unsafe.Add(a, uint32(qY+base.I32_trunc_sat_f64_u(Je))))
	q0 = int32(*(*uint8)(unsafe.Add(a, uint32(qZ)+uint32(_consts[331]))))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = base.F64_convert_i32_u(int32(uint32(q0)>>4) & 1)
	goto au
cz:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = 0
	goto au
cB:
	qX = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	U = *(*int64)(unsafe.Add(a, uint32(ee+qX)))
	if U == 0 {
		hS = 0
		*(*int64)(unsafe.Add(a, uint32(n)+40)) = hS
		*(*int64)(unsafe.Add(a, uint32(n)+32)) = hS
		goto p
	}
	if !(18444492273895866367 < uint64(U)) {
		*(*int64)(unsafe.Add(a, uint32(n)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(n)+32)) = U
		goto p
	}
	if U&4398046511104 != 0 {
		Fn3675(m, n+32, U)
		a = m.M
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(n)+40)) = int64(uint64(U)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(n)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(U))
	goto p
av:
	Fn1511(m, b+7808, 4)
	a = m.M
	yZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[332]))) = yZ
	y0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[333]))) = y0
	Fn3806(m, b+7744, b+4664, 376, 1201184)
	a = m.M
	q2 = m.ExcPending
	if q2 != 0 {
		goto a
	}
	y1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[334]))) = y1
	y2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[335]))) = y2
	y3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[336]))) = y3
	y4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[337]))) = y4
	Fn1786(m, b+10000, b+4648, b+4632)
	a = m.M
	q3 = m.ExcPending
	if q3 != 0 {
		goto a
	}
	hW = aw + -1
	if 3 < uint64(hW) {
		goto I
	}
	switch base.I32_wrap_i64(hW) {
	default:
	case 1, 2:
		goto I
	case 3:
		goto dB
	}
	hX = base.I64_reinterpret_f64(v)
	if 18444492273895866367 < uint64(hX) {
		goto dC
	}
	hY = hX
dD:
	co = hY
aT:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[338]))) = co
	switch base.I32_wrap_i64(cf) + -1 {
	case 0:
		goto dE
	default:
	case 3:
		goto dF
	}
dG:
	cp = cf<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(w)) | -2251799813685248
aU:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[339]))) = -2190227162529792
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[340]))) = cp
	B = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	h4 = h3 + -1
	if 3 < uint64(h4) {
		goto J
	}
	switch base.I32_wrap_i64(h4) {
	default:
	case 1, 2:
		goto J
	case 3:
		goto dH
	}
	h5 = base.I64_reinterpret_f64(B)
	if 18444492273895866367 < uint64(h5) {
		goto dI
	}
	h6 = h5
dJ:
	cq = h6
aV:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[341]))) = cq
	C = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[146])))
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147])))
	h9 = h8 + -1
	if 3 < uint64(h9) {
		goto K
	}
	switch base.I32_wrap_i64(h9) {
	default:
	case 1, 2:
		goto K
	case 3:
		goto dK
	}
	ia = base.I64_reinterpret_f64(C)
	if 18444492273895866367 < uint64(ia) {
		goto dL
	}
	ib = ia
dM:
	cr = ib
aW:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[342]))) = cr
	id = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[343]))) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[344]))) = ie
	y5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = y5
	y6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = y6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[347]))) = id
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[348]))) = ie
	Fn2513(m, b+10000, b+4616, b+4600, b+4584, 5, b+7000)
	a = m.M
	rc = m.ExcPending
	if rc != 0 {
		goto a
	}
	y7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = y7
	y8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = y8
	rd = *(*int32)(unsafe.Add(a, uint32(dz)+12))
	if rd == 0 {
		goto dN
	}
	ig = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ih
	ii = 4680822210070315008
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349]))) = ii
	ij = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[350]))) = ij
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351]))) = ih
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[352]))) = ig
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[353]))) = ii
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[354]))) = ij
	Fn1777(m, b+7696, b+4568, b+4552, -378767545)
	a = m.M
	re = m.ExcPending
	if re != 0 {
		goto a
	}
	y9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = y9
	za = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = za
	zb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = zb
	zc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = zc
	er = 2
	Fn1511(m, b+10000, er)
	a = m.M
	zd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = zd
	ze = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = ze
	Jf = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	ac = f + base.I32_trunc_sat_f64_u(Jf)
	Jg = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*float64)(unsafe.Add(a, uint32(ac)+24)) = Jg
	zf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*uint8)(unsafe.Add(a, uint32(ac)+16)) = uint8(zf)
	Jh = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*float64)(unsafe.Add(a, uint32(ac)+32)) = Jh
	zg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*uint8)(unsafe.Add(a, uint32(ac)+17)) = uint8(zg)
	*(*uint16)(unsafe.Add(a, uint32(ac))) = uint16(er)
	es = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[355])))
	if es != 0 {
		goto dO
	}
	rf = Fn3774(m, 156720)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[356]))) = base.F64_convert_i32_u(rf)
	ik = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[357]))) = ik
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[358]))) = ik
	zh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[359]))) = zh
	zi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[360]))) = zi
	zj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[356])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[361]))) = zj
	Fn2020(m, b+10000, b+4536, 1065392, b+4520)
	a = m.M
	rg = m.ExcPending
	if rg != 0 {
		goto a
	}
dP:
	zk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[362]))) = zk
	zl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363]))) = zl
	zm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364]))) = zm
	zn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[365]))) = zn
	zo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[366]))) = zo
	zp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[367]))) = zp
	Fn2464(m, b+7728, b+4504, b+4488, b+4472)
	a = m.M
	rh = m.ExcPending
	if rh != 0 {
		goto a
	}
	goto f
cC:
	if hV == 0 {
		goto aw
	}
	yX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[368]))) = yX
	yY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[369]))) = yY
	q1 = Fn3680(m, b+4680)
	a = m.M
	if q1 == 0 {
		goto aw
	}
	goto av
I:
	co = aw<<43 | base.I64_extend_i32_u(aD) | -2251799813685248
	goto aT
dB:
	if base.F64_ge(v, float64(0)) == 0 {
		goto dQ
	}
	if base.F64_lt(v, float64(4.294967296e+09)) != 0 {
		goto I
	}
dQ:
	if base.F64_ge(v, float64(2.251799813685248e+15)) == 0 {
		goto aX
	}
	if base.F64_lt(v, float64(2.251804108652544e+15)) == 0 {
		goto aX
	}
	eh = base.I32_trunc_sat_f64_u(base.F64_add(v, float64(-2.251799813685248e+15)))
dR:
	co = base.I64_extend_i32_u(eh) | -2212217395085312
	goto aT
dC:
	hY = 9221120237041090560
	goto dD
aX:
	q4 = 0
	ef = Fn3674(m, q4, 4)
	a = m.M
	q5 = *(*int32)(unsafe.Add(a, _consts[0]))
	bv = ef + q5
	hZ = base.I64_trunc_sat_f64_u(base.F64_abs(v))
	*(*int64)(unsafe.Add(a, uint32(bv)+8)) = hZ
	*(*int32)(unsafe.Add(a, uint32(bv))) = base.F64_lt(v, float64(0))
	if uint64(hZ) < 4294967296 {
		goto dS
	}
	eg = 2
dT:
	*(*int32)(unsafe.Add(a, uint32(bv)+4)) = eg
	eh = ef
	goto dR
dS:
	eg = 1
	goto dT
dF:
	if base.F64_ge(w, float64(0)) == 0 {
		goto dU
	}
	if base.F64_lt(w, float64(4.294967296e+09)) != 0 {
		goto dG
	}
dU:
	if base.F64_ge(w, float64(2.251799813685248e+15)) == 0 {
		goto aY
	}
	if base.F64_lt(w, float64(2.251804108652544e+15)) == 0 {
		goto aY
	}
	ek = base.I32_trunc_sat_f64_u(base.F64_add(w, float64(-2.251799813685248e+15)))
dV:
	cp = base.I64_extend_i32_u(ek) | -2212217395085312
	goto aU
dE:
	h0 = base.I64_reinterpret_f64(w)
	if 18444492273895866367 < uint64(h0) {
		goto dW
	}
	h1 = h0
dX:
	cp = h1
	goto aU
dW:
	h1 = 9221120237041090560
	goto dX
aY:
	q6 = 0
	ei = Fn3674(m, q6, 4)
	a = m.M
	q7 = *(*int32)(unsafe.Add(a, _consts[0]))
	bw = ei + q7
	h2 = base.I64_trunc_sat_f64_u(base.F64_abs(w))
	*(*int64)(unsafe.Add(a, uint32(bw)+8)) = h2
	*(*int32)(unsafe.Add(a, uint32(bw))) = base.F64_lt(w, float64(0))
	if uint64(h2) < 4294967296 {
		goto dY
	}
	ej = 2
dZ:
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = ej
	ek = ei
	goto dV
dY:
	ej = 1
	goto dZ
J:
	cq = h3<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(B)) | -2251799813685248
	goto aV
dH:
	if base.F64_ge(B, float64(0)) == 0 {
		goto d0
	}
	if base.F64_lt(B, float64(4.294967296e+09)) != 0 {
		goto J
	}
d0:
	if base.F64_ge(B, float64(2.251799813685248e+15)) == 0 {
		goto aZ
	}
	if base.F64_lt(B, float64(2.251804108652544e+15)) == 0 {
		goto aZ
	}
	en = base.I32_trunc_sat_f64_u(base.F64_add(B, float64(-2.251799813685248e+15)))
d1:
	cq = base.I64_extend_i32_u(en) | -2212217395085312
	goto aV
dI:
	h6 = 9221120237041090560
	goto dJ
aZ:
	q8 = 0
	el = Fn3674(m, q8, 4)
	a = m.M
	q9 = *(*int32)(unsafe.Add(a, _consts[0]))
	bx = el + q9
	h7 = base.I64_trunc_sat_f64_u(base.F64_abs(B))
	*(*int64)(unsafe.Add(a, uint32(bx)+8)) = h7
	*(*int32)(unsafe.Add(a, uint32(bx))) = base.F64_lt(B, float64(0))
	if uint64(h7) < 4294967296 {
		goto d2
	}
	em = 2
d3:
	*(*int32)(unsafe.Add(a, uint32(bx)+4)) = em
	en = el
	goto d1
d2:
	em = 1
	goto d3
K:
	cr = h8<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(C)) | -2251799813685248
	goto aW
dK:
	if base.F64_ge(C, float64(0)) == 0 {
		goto d4
	}
	if base.F64_lt(C, float64(4.294967296e+09)) != 0 {
		goto K
	}
d4:
	if base.F64_ge(C, float64(2.251799813685248e+15)) == 0 {
		goto a0
	}
	if base.F64_lt(C, float64(2.251804108652544e+15)) == 0 {
		goto a0
	}
	eq = base.I32_trunc_sat_f64_u(base.F64_add(C, float64(-2.251799813685248e+15)))
d5:
	cr = base.I64_extend_i32_u(eq) | -2212217395085312
	goto aW
dL:
	ib = 9221120237041090560
	goto dM
a0:
	ra = 0
	eo = Fn3674(m, ra, 4)
	a = m.M
	rb = *(*int32)(unsafe.Add(a, _consts[0]))
	by = eo + rb
	ic = base.I64_trunc_sat_f64_u(base.F64_abs(C))
	*(*int64)(unsafe.Add(a, uint32(by)+8)) = ic
	*(*int32)(unsafe.Add(a, uint32(by))) = base.F64_lt(C, float64(0))
	if uint64(ic) < 4294967296 {
		goto d6
	}
	ep = 2
d7:
	*(*int32)(unsafe.Add(a, uint32(by)+4)) = ep
	eq = eo
	goto d5
d6:
	ep = 1
	goto d7
dN:
	zq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = zq
	zr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = zr
	zs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = zs
	zt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = zt
	et = 2
	Fn1511(m, b+10000, et)
	a = m.M
	zu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = zu
	zv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = zv
	Ji = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	ad = f + base.I32_trunc_sat_f64_u(Ji)
	Jj = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*float64)(unsafe.Add(a, uint32(ad)+24)) = Jj
	zw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*uint8)(unsafe.Add(a, uint32(ad)+16)) = uint8(zw)
	Jk = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*float64)(unsafe.Add(a, uint32(ad)+32)) = Jk
	zx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*uint8)(unsafe.Add(a, uint32(ad)+17)) = uint8(zx)
	*(*uint16)(unsafe.Add(a, uint32(ad))) = uint16(et)
	eu = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[370])))
	if eu != 0 {
		goto d8
	}
	ri = Fn3774(m, 156752)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[371]))) = base.F64_convert_i32_u(ri)
	il = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[372]))) = il
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[373]))) = il
	zy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[374]))) = zy
	zz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[375]))) = zz
	zA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[371])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[376]))) = zA
	Fn2020(m, b+10000, b+4456, 1065464, b+4440)
	a = m.M
	rj = m.ExcPending
	if rj != 0 {
		goto a
	}
d9:
	ev = 72
	ew = int32(*(*uint16)(unsafe.Add(a, uint32(aI<<1)+uint32(_consts[88]))))
	bz = aI * 12
	aL = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[89])))
	rk = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[90])))
	if uint32(rk) <= uint32(aL) {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[89]))) = aL + ew
	rl = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*uint8)(unsafe.Add(a, uint32(rl+int32(uint32(aL)>>4)))) = uint8(ev)
	aq = aL
eb:
	aM = f + aq
	*(*int64)(unsafe.Add(a, uint32(aM)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = aq + 16
	ex = 0
	*(*int32)(unsafe.Add(a, uint32(aM))) = ex
	zB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[377]))) = zB
	zC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[378]))) = zC
	Fn3768(m, aq, ex, b+4424)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aM))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[379]))) = base.F64_convert_i32_u(aq)
	im = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[380]))) = im
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[381]))) = im
	zD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[382]))) = zD
	zE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[383]))) = zE
	zF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[379])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[384]))) = zF
	Fn1774(m, b+10000, b+4408, b+4392)
	a = m.M
	rn = m.ExcPending
	if rn != 0 {
		goto a
	}
	zG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = zG
	zH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = zH
	goto f
dO:
	*(*uint16)(unsafe.Add(a, uint32(ac)+6)) = uint16(es)
	goto dP
d8:
	*(*uint16)(unsafe.Add(a, uint32(ad)+6)) = uint16(eu)
	goto d9
ea:
	rm = Fn3696(m, ew, ev)
	a = m.M
	aq = rm
	goto eb
cE:
	if 9218868437227405311 < base.I64_reinterpret_f64(ab)&9223372036854775807 {
		ey = 0
		goto ec
	}
	nx = float64(4.294967296e+09)
	dd = base.F64_copysign(base.F64_sub(ab, base.F64_mul(base.F64_trunc(base.F64_mul(ab, float64(2.3283064365386963e-10))), nx)), ab)
	if base.F64_lt(dd, float64(0)) != 0 {
		goto ed
	}
	ny = dd
ee:
	ey = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ny))
ec:
	ez = ey
	goto cF
ed:
	ny = base.F64_add(dd, nx)
	goto ee
L:
	Fn3694(m, 42, 86776)
	a = m.M
	wj = m.ExcPending
	if wj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	Fn3694(m, 42, 86776)
	a = m.M
	wi = m.ExcPending
	if wi != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	Fn3694(m, 42, 86776)
	a = m.M
	wh = m.ExcPending
	if wh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	Fn3694(m, 42, 86776)
	a = m.M
	wg = m.ExcPending
	if wg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ef:
	Fn3694(m, 42, 85048)
	a = m.M
	wf = m.ExcPending
	if wf != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	eA = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = base.F64_convert_i32_u(eA)
	cs = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = cs
	eB = f + eA
	dg = *(*float64)(unsafe.Add(a, uint32(eB)+uint32(_consts[385])))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(eB)+uint32(_consts[386]))))
	dh = *(*float64)(unsafe.Add(a, uint32(c)+24))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[305]))) = base.I64_extend_i32_u(aO)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[304]))) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = base.I64_extend_i32_u(aN) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = dg
	if aO != 1 {
		goto eg
	}
	if aN&255 != 1 {
		goto n
	}
	if base.F64_ne(dh, dg) != 0 {
		goto n
	}
	goto e
cJ:
	if is == 0 {
		goto e
	}
	zS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[387]))) = zS
	zT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[388]))) = zT
	rt = Fn3680(m, b+4296)
	a = m.M
	if rt == 0 {
		goto e
	}
	goto ax
n:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = d
	it = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	Jq = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = Jq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = it
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[389]))) = it
	zY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[390]))) = zY
	Fn3806(m, b+10000, b+4248, 135872, 1201256)
	a = m.M
	rv = m.ExcPending
	if rv != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = a4
	iu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = iu
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = iu
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = a4
	if 1 < uint64(a4+-1) {
		goto eh
	}
	nD = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	nE = float64(0)
	if base.F64_gt(nD, nE)|base.F64_lt(nD, nE) != 1 {
		goto P
	}
a1:
	ct = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ct
	z2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = z2
	if 1 < uint64(ct+-1) {
		goto ei
	}
	nF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	nG = float64(0)
	if base.F64_gt(nF, nG)|base.F64_lt(nF, nG) == 1 {
		goto a2
	}
	goto e
eg:
	if aO&127 != 67 {
		goto ej
	}
	if aN&127 == 67 {
		goto ek
	}
ej:
	if aO != aN&255 {
		goto n
	}
	if base.I32_trunc_sat_f64_u(dh) != base.I32_trunc_sat_f64_u(dg) {
		goto n
	}
	goto e
ek:
	zU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[305])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[391]))) = zU
	zV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[304])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[392]))) = zV
	zW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[393]))) = zW
	zX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[394]))) = zX
	ru = Fn3787(m, b+4280, b+4264)
	a = m.M
	if ru != 0 {
		goto e
	}
	goto n
P:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = d
	iv = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	Jr = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = Jr
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = iv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[395]))) = iv
	z1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[396]))) = z1
	Fn3806(m, b+10000, b+4216, 135896, 1201328)
	a = m.M
	rx = m.ExcPending
	if rx != 0 {
		goto a
	}
	iw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = ix
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = ix
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = iw
	goto a1
eh:
	if a4 == 0 {
		goto P
	}
	zZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[397]))) = zZ
	z0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[398]))) = z0
	rw = Fn3680(m, b+4232)
	a = m.M
	if rw != 0 {
		goto a1
	}
	goto P
a2:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = d
	rz = *(*int32)(unsafe.Add(a, uint32(c)))
	z5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[399]))) = z5
	z6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[400]))) = z6
	Fn534(m, b+6856, rz, b+4184)
	a = m.M
	rA = m.ExcPending
	if rA != 0 {
		goto a
	}
	iy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[401])))
	if 1 < uint64(iy+-1) {
		goto el
	}
	nH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[402])))
	nI = float64(0)
	if base.F64_gt(nH, nI)|base.F64_lt(nH, nI) != 1 {
		goto Q
	}
	goto d
ei:
	if ct == 0 {
		goto e
	}
	z3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[403]))) = z3
	z4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[404]))) = z4
	ry = Fn3680(m, b+4200)
	a = m.M
	if ry == 0 {
		goto e
	}
	goto a2
Q:
	iz = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = iz
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = iz
	eC = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = base.F64_convert_i32_u(eC)
	eD = f + eC
	iA = int64(*(*uint8)(unsafe.Add(a, uint32(eD)+1280)))
	Js = *(*float64)(unsafe.Add(a, uint32(eD)+1272))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = Js
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = iA
	z9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[405]))) = z9
	Aa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[406]))) = Aa
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[407]))) = iA
	Ab = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[408]))) = Ab
	Fn2471(m, b+6840, b+4152, b+4136)
	a = m.M
	rC = m.ExcPending
	if rC != 0 {
		goto a
	}
	iB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[409])))
	if 1 < uint64(iB+-1) {
		goto em
	}
	nJ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[410])))
	nK = float64(0)
	if base.F64_gt(nJ, nK)|base.F64_lt(nJ, nK) != 1 {
		goto e
	}
	goto d
el:
	if iy == 0 {
		goto Q
	}
	z7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[401])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[411]))) = z7
	z8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[402])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[412]))) = z8
	rB = Fn3680(m, b+4168)
	a = m.M
	if rB != 0 {
		goto d
	}
	goto Q
em:
	if iB == 0 {
		goto e
	}
	Ac = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[413]))) = Ac
	Ad = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[410])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[414]))) = Ad
	rD = Fn3680(m, b+4120)
	a = m.M
	if rD != 0 {
		goto d
	}
	goto e
B:
	iD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	if 1 < uint64(iD+-1) {
		goto en
	}
	nN = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	nO = float64(0)
	if base.F64_gt(nN, nO)|base.F64_lt(nN, nO) == 1 {
		goto C
	}
	goto d
cK:
	if iC == 0 {
		goto B
	}
	Ae = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[415]))) = Ae
	Af = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[416]))) = Af
	rE = Fn3680(m, b+4104)
	a = m.M
	if rE != 0 {
		goto C
	}
	goto B
en:
	if iD == 0 {
		goto d
	}
	Ag = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[417]))) = Ag
	Ah = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = Ah
	rF = Fn3680(m, b+4088)
	a = m.M
	if rF == 0 {
		goto d
	}
	goto C
h:
	Ap = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = Ap
	Aq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = Aq
	Fn3806(m, b+10000, b+4024, 156784, 1201472)
	a = m.M
	rI = m.ExcPending
	if rI != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = a5
	iF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = iF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = iF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = a5
	if 1 < uint64(a5+-1) {
		goto eo
	}
	nR = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	nS = float64(0)
	if base.F64_gt(nR, nS)|base.F64_lt(nR, nS) == 1 {
		goto a3
	}
a4:
	iJ = 4680691917942423552
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[418]))) = iJ
	iK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[419]))) = iK
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = iJ
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = iK
	Fn1978(m, b+10000, b+3944, -199021106)
	a = m.M
	rN = m.ExcPending
	if rN != 0 {
		goto a
	}
	AB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = AB
	AC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = AC
	ae = b + 7744
	goto q
cL:
	eE = base.I32_wrap_i64(iE)
	eF = base.I32_wrap_i64(cu)
	if eF&-129 != 67 {
		goto ep
	}
	if eE&-129 == 67 {
		goto eq
	}
ep:
	if eF != eE {
		goto h
	}
	if base.I32_trunc_sat_f64_u(nQ) != base.I32_trunc_sat_f64_u(nP) {
		goto h
	}
	ae = b + 7904
	goto q
eq:
	Al = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = Al
	Am = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = Am
	An = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = An
	Ao = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = Ao
	rH = Fn3787(m, b+4056, b+4040)
	a = m.M
	if rH == 0 {
		goto h
	}
	ae = b + 7904
	goto q
a3:
	At = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = At
	Au = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = Au
	Fn3806(m, b+10000, b+3992, 156808, 1201544)
	a = m.M
	rK = m.ExcPending
	if rK != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = a6
	iG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = iG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = iG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = a6
	if 1 < uint64(a6+-1) {
		goto er
	}
	nT = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	nU = float64(0)
	if base.F64_gt(nT, nU)|base.F64_lt(nT, nU) != 1 {
		goto R
	}
a5:
	Az = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = Az
	AA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = AA
	ae = b + 7744
	goto q
eo:
	if a5 == 0 {
		goto a4
	}
	Ar = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = Ar
	As = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = As
	rJ = Fn3680(m, b+4008)
	a = m.M
	if rJ == 0 {
		goto a4
	}
	goto a3
R:
	Ax = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = Ax
	Ay = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = Ay
	Fn3806(m, b+10000, b+3960, 156824, 1201616)
	a = m.M
	rM = m.ExcPending
	if rM != 0 {
		goto a
	}
	iH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = iI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = iI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = iH
	goto a5
er:
	if a6 == 0 {
		goto R
	}
	Av = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = Av
	Aw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = Aw
	rL = Fn3680(m, b+3976)
	a = m.M
	if rL != 0 {
		goto a5
	}
	goto R
ay:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = d
	iO = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	Jt = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = Jt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = iO
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = iO
	AF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = AF
	Fn3806(m, b+10000, b+3912, 135872, 1201688)
	a = m.M
	rP = m.ExcPending
	if rP != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = a7
	iP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = iP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = iP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = a7
	if 1 < uint64(a7+-1) {
		goto es
	}
	nX = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	nY = float64(0)
	if base.F64_gt(nX, nY)|base.F64_lt(nX, nY) != 1 {
		goto S
	}
a6:
	AJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = AJ
	AK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = AK
	iT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	if 1 < uint64(iT+-1) {
		goto et
	}
	nZ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	n0 = float64(0)
	if base.F64_gt(nZ, n0)|base.F64_lt(nZ, n0) == 1 {
		goto a7
	}
a8:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = 0
eu:
	iU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = iU
	AR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = AR
	if base.I32_wrap_i64(iU) == 7 {
		goto ev
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = 4607182418800017408
ew:
	AS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = AS
	AT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = AT
	Fn364(m, b+7664, b+3832)
	a = m.M
	rV = m.ExcPending
	if rV != 0 {
		goto a
	}
	AU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = AU
	AV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = AV
	Fn3806(m, b+10000, b+3816, 86328, 1201832)
	a = m.M
	rW = m.ExcPending
	if rW != 0 {
		goto a
	}
	iV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = iW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = iW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = iV
	n2 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	iX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	n3 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	iY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	if iY != 1 {
		goto ex
	}
	aP = base.B2i32(iX != 1) | base.F64_ne(n2, n3)
T:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = 2
	di = base.F64_convert_i32_u(aP)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = di
	n4 = float64(0)
	if base.F64_gt(di, n4)|base.F64_lt(di, n4) != 0 {
		goto ey
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = 2
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	eJ = base.B2i32(iZ != 1)
	dj = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	eK = eJ | base.F64_ne(dj, float64(5))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = base.F64_convert_i32_u(eK)
	if eK != 1 {
		goto ez
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = base.F64_convert_i32_u(eJ | base.F64_ne(dj, float64(27)))
ez:
	cv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = cv
	A0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = A0
	if 1 < uint64(cv+-1) {
		goto eA
	}
	n5 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	n6 = float64(0)
	if base.F64_gt(n5, n6)|base.F64_lt(n5, n6) == 1 {
		goto a9
	}
U:
	A3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = A3
	A4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = A4
ey:
	A5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = A5
	A6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = A6
eB:
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	if 1 < uint64(i0+-1) {
		goto eC
	}
	n7 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	n8 = float64(0)
	if base.F64_gt(n7, n8)|base.F64_lt(n7, n8) == 1 {
		goto ba
	}
	goto r
cM:
	if iN == 0 {
		goto az
	}
	AD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = AD
	AE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = AE
	rO = Fn3680(m, b+3928)
	a = m.M
	if rO == 0 {
		goto az
	}
	goto ay
S:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = d
	iQ = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	Ju = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = Ju
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = iQ
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = iQ
	AI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = AI
	Fn3806(m, b+10000, b+3880, 135928, 1201760)
	a = m.M
	rR = m.ExcPending
	if rR != 0 {
		goto a
	}
	iR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = iS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = iS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = iR
	goto a6
es:
	if a7 == 0 {
		goto S
	}
	AG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = AG
	AH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = AH
	rQ = Fn3680(m, b+3896)
	a = m.M
	if rQ != 0 {
		goto a6
	}
	goto S
a7:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = d
	rT = *(*int32)(unsafe.Add(a, uint32(c)))
	AN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = AN
	AO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = AO
	Fn534(m, b+10000, rT, b+3848)
	a = m.M
	rU = m.ExcPending
	if rU != 0 {
		goto a
	}
	AP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = AP
	AQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = AQ
	goto eu
et:
	if iT == 0 {
		goto a8
	}
	AL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = AL
	AM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = AM
	rS = Fn3680(m, b+3864)
	a = m.M
	if rS == 0 {
		goto a8
	}
	goto a7
ev:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = 2
	Jv = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	eG = base.I32_trunc_sat_f64_u(Jv)
	if eG != 0 {
		goto eD
	}
	n1 = float64(0)
eE:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = n1
	if eG == 0 {
		goto eB
	}
	goto ew
eD:
	n1 = float64(1)
	goto eE
ex:
	eH = base.I32_wrap_i64(iX)
	eI = base.I32_wrap_i64(iY)
	if eI&-129 != 67 {
		goto eF
	}
	if eH&-129 == 67 {
		AW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
		*(*int64)(unsafe.Add(a, uint32(b)+3808)) = AW
		AX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
		*(*int64)(unsafe.Add(a, uint32(b)+3800)) = AX
		AY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
		*(*int64)(unsafe.Add(a, uint32(b)+3784)) = AY
		AZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
		*(*int64)(unsafe.Add(a, uint32(b)+3792)) = AZ
		rX = Fn3787(m, b+3800, b+3784)
		a = m.M
		aP = base.B2i32(rX == 0)
		goto T
	}
eF:
	if eI != eH {
		aP = 1
		goto T
	}
	aP = base.B2i32(base.I32_trunc_sat_f64_u(n2) != base.I32_trunc_sat_f64_u(n3))
	goto T
a9:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = base.F64_convert_i32_u(base.B2i32(iZ != 1) | base.F64_ne(dj, float64(6)))
	goto U
eA:
	if cv == 0 {
		goto U
	}
	A1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = A1
	A2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = A2
	rY = Fn3680(m, b+3768)
	a = m.M
	if rY == 0 {
		goto U
	}
	goto a9
ba:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = 0
	goto r
eC:
	if i0 == 0 {
		goto r
	}
	A7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = A7
	A8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = A8
	rZ = Fn3680(m, b+3752)
	a = m.M
	if rZ == 0 {
		goto r
	}
	goto ba
i:
	cw = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = cw
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = cw
	eN = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = base.F64_convert_i32_u(eN)
	eO = f + eN
	Bf = int64(*(*uint8)(unsafe.Add(a, uint32(eO)+uint32(_consts[420]))))
	cx = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = cw
	Jw = *(*float64)(unsafe.Add(a, uint32(eO)+uint32(_consts[421])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = 4684628994203582464
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = 4684618548843118592
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 4684629543959396352
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = Bf
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = Jw
	i3 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	Jx = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[422]))) = Jx
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = i3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[423]))) = i3
	Bg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[422])))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = Bg
	r1 = Fn3786(m, b+3704, 155240, 10)
	a = m.M
	if r1 != 0 {
		goto bb
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = 37
	Jy = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[424]))) = Jy
	i4 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[425]))) = i4
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = i4
	Bh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[424])))
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = Bh
	r2 = Fn3786(m, b+3688, 154768, 11)
	a = m.M
	if r2 != 0 {
		goto bb
	}
	i6 = -536561674198152
	i7 = -536561674197848
eG:
	u = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[97])))
	ay = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98])))
	if ay == 0 {
		goto eH
	}
	if ay != 7 {
		goto bc
	}
	if base.I32_trunc_sat_f64_u(u) != 0 {
		goto bc
	}
eH:
	Bj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = Bj
	Bk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = Bk
eI:
	Bp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = Bp
	Bq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = Bq
	az = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	if az == 0 {
		goto eJ
	}
	if az != 7 {
		goto bd
	}
	JA = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	if base.I32_trunc_sat_f64_u(JA) != 0 {
		goto bd
	}
eJ:
	Br = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = Br
	Bs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = Bs
eK:
	Bx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = Bx
	By = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = By
	Bz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = Bz
	BA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = BA
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = i9
	ja = 4684633942005907456
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[426]))) = ja
	jb = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[427]))) = jb
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = i8
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = i9
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = jb
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = ja
	Fn1710(m, b+10000, b+3640, b+3624)
	a = m.M
	r5 = m.ExcPending
	if r5 != 0 {
		goto a
	}
	BB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = BB
	BC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = BC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = d
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	x = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = x
	BD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = BD
	BE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = BE
	jc = base.I64_extend_i32_u(eR)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = jc
	bA = b + 3608
	r6 = m.G0
	o = r6 - 48
	m.G0 = o
	eS = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	if eS == 6 {
		goto eL
	}
	if eS != 33 {
		goto eM
	}
	r7 = 0
	eT = *(*int32)(unsafe.Add(a, _consts[0]))
	JB = *(*float64)(unsafe.Add(a, uint32(bA)))
	bB = eT + base.I32_trunc_sat_f64_u(JB)
	r8 = *(*int32)(unsafe.Add(a, uint32(bB)))
	if r8 == r7 {
		goto eN
	}
	r9 = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	if r9 != 0 {
		goto eO
	}
eN:
	jd = 0
	*(*int64)(unsafe.Add(a, uint32(o)+40)) = jd
	*(*int64)(unsafe.Add(a, uint32(o)+32)) = jd
u:
	jf = *(*int64)(unsafe.Add(a, uint32(o)+40))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(o)+32))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = jg
	*(*int64)(unsafe.Add(a, uint32(o))) = jg
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = jf
	Fn1891(m, b+6760, o)
	a = m.M
be:
	m.G0 = o + 48
	jh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[428])))
	if 1 < uint64(jh+-1) {
		goto eP
	}
	ob = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[429])))
	oc = float64(0)
	if base.F64_gt(ob, oc)|base.F64_lt(ob, oc) == 1 {
		goto bf
	}
	goto L
cN:
	eL = base.I32_wrap_i64(i1)
	eM = base.I32_wrap_i64(i2)
	if eM&-129 != 67 {
		goto eQ
	}
	if eL&-129 == 67 {
		goto eR
	}
eQ:
	if eM != eL {
		goto i
	}
	if base.I32_trunc_sat_f64_u(n9) != base.I32_trunc_sat_f64_u(oa) {
		goto i
	}
	goto d
eR:
	Bb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = Bb
	Bc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = Bc
	Bd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = Bd
	Be = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = Be
	r0 = Fn3787(m, b+3736, b+3720)
	a = m.M
	if r0 != 0 {
		goto d
	}
	goto i
bb:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	eP = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = base.F64_convert_i32_u(eP)
	i5 = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = i5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = i5
	cy = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = 4684630918348931072
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 4684631742982651904
	eQ = f + eP
	Jz = *(*float64)(unsafe.Add(a, uint32(eQ)+uint32(_consts[430])))
	Bi = int64(*(*uint8)(unsafe.Add(a, uint32(eQ)+uint32(_consts[431]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = 4684630093715210240
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = Bi
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = Jz
	i6 = -536561674197792
	i7 = -536561674197816
	goto eG
bc:
	Bl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = Bl
	Bm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = Bm
	Fn371(m, b+10000, b+3672)
	a = m.M
	r3 = m.ExcPending
	if r3 != 0 {
		goto a
	}
	Bn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = Bn
	Bo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = Bo
	goto eI
bd:
	Bt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = Bt
	Bu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = Bu
	Fn371(m, b+10000, b+3656)
	a = m.M
	r4 = m.ExcPending
	if r4 != 0 {
		goto a
	}
	Bv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = Bv
	Bw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = Bw
	goto eK
eL:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[428]))) = 2
	sb = *(*int32)(unsafe.Add(a, _consts[0]))
	JC = *(*float64)(unsafe.Add(a, uint32(bA)))
	sc = *(*int32)(unsafe.Add(a, uint32(sb+base.I32_trunc_sat_f64_u(JC))))
	sd = int32(*(*uint8)(unsafe.Add(a, uint32(sc)+uint32(_consts[331]))))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[429]))) = base.F64_convert_i32_u(int32(uint32(sd)>>4) & 1)
	goto be
eM:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[428]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429]))) = 0
	goto be
eO:
	sa = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	V = *(*int64)(unsafe.Add(a, uint32(eT+sa)))
	if V == 0 {
		je = 0
		*(*int64)(unsafe.Add(a, uint32(o)+40)) = je
		*(*int64)(unsafe.Add(a, uint32(o)+32)) = je
		goto u
	}
	if !(18444492273895866367 < uint64(V)) {
		*(*int64)(unsafe.Add(a, uint32(o)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(o)+32)) = V
		goto u
	}
	if V&4398046511104 != 0 {
		Fn3675(m, o+32, V)
		a = m.M
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(o)+40)) = int64(uint64(V)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(o)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(V))
	goto u
bf:
	Fn1511(m, b+7712, 4)
	a = m.M
	BH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = BH
	BI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = BI
	Fn3806(m, b+10000, b+3576, 376, 1202048)
	a = m.M
	sf = m.ExcPending
	if sf != 0 {
		goto a
	}
	ji = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = jj
	BJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = BJ
	BK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = BK
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = jj
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = ji
	Fn1786(m, b+10000, b+3560, b+3544)
	a = m.M
	sg = m.ExcPending
	if sg != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432]))) = i7
	D = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	jk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	jl = jk + -1
	if 3 < uint64(jl) {
		goto V
	}
	switch base.I32_wrap_i64(jl) {
	default:
	case 1, 2:
		goto V
	case 3:
		goto eS
	}
	jm = base.I64_reinterpret_f64(D)
	if 18444492273895866367 < uint64(jm) {
		goto eT
	}
	jn = jm
eU:
	cz = jn
bg:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[433]))) = cz
	jp = ay + -1
	if 3 < uint64(jp) {
		goto W
	}
	switch base.I32_wrap_i64(jp) {
	default:
	case 1, 2:
		goto W
	case 3:
		goto eV
	}
	jq = base.I64_reinterpret_f64(u)
	if 18444492273895866367 < uint64(jq) {
		goto eW
	}
	jr = jq
eX:
	cA = jr
bh:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434]))) = cA
	switch eR + -1 {
	case 0:
		goto eY
	default:
	case 3:
		goto eZ
	}
e0:
	cB = jc<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(x)) | -2251799813685248
bi:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435]))) = cB
	s = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[146])))
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147])))
	jw = a8 + -1
	if 3 < uint64(jw) {
		goto X
	}
	switch base.I32_wrap_i64(jw) {
	default:
	case 1, 2:
		goto X
	case 3:
		goto e1
	}
	jx = base.I64_reinterpret_f64(s)
	if 18444492273895866367 < uint64(jx) {
		goto e2
	}
	jy = jx
e3:
	cC = jy
bj:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[436]))) = cC
	jA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = jA
	jB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = jB
	BL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = BL
	BM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = BM
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = jA
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = jB
	Fn2513(m, b+7776, b+3528, b+3512, b+3496, 5, b+6720)
	a = m.M
	sp = m.ExcPending
	if sp != 0 {
		goto a
	}
	sq = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	if sq == 0 {
		goto e4
	}
	BN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = BN
	BO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = BO
	BP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = BP
	BQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = BQ
	Fn1559(m, b+10000, b+3480, 121952, b+3464, 1202120, 1)
	a = m.M
	sr = m.ExcPending
	if sr != 0 {
		goto a
	}
	BR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = BR
	BS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = BS
	BT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = BT
	BU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = BU
	BV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = BV
	BW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = BW
	Fn1559(m, b+10000, b+3448, 135872, b+3432, 1202192, 1)
	a = m.M
	ss = m.ExcPending
	if ss != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = d
	st = *(*int32)(unsafe.Add(a, uint32(c)))
	BX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = BX
	BY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = BY
	Fn534(m, b+6704, st, b+3416)
	a = m.M
	su = m.ExcPending
	if su != 0 {
		goto a
	}
	od = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[437])))
	jC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	oe = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	jD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[438])))
	if jD != 1 {
		goto e5
	}
	aQ = base.B2i32(jC == 1) & base.F64_eq(od, oe)
bk:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = base.F64_convert_i32_s(aQ)
	if aQ == 0 {
		goto Y
	}
	B3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = B3
	B4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = B4
	jE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = jF
	jG = 4684634491761721344
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[439]))) = jG
	jH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[440]))) = jH
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = jE
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = jF
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = jG
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = jH
	Fn1710(m, b+10000, b+3368, b+3352)
	a = m.M
	sw = m.ExcPending
	if sw != 0 {
		goto a
	}
	B5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = B5
	B6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = B6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = d
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	y = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = y
	B7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = B7
	B8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = B8
	jI = base.I64_extend_i32_u(e8)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = jI
	bG = b + 3336
	sx = m.G0
	p = sx - 48
	m.G0 = p
	e9 = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	if e9 == 6 {
		goto e6
	}
	if e9 != 33 {
		goto e7
	}
	sy = 0
	fa = *(*int32)(unsafe.Add(a, _consts[0]))
	JD = *(*float64)(unsafe.Add(a, uint32(bG)))
	bH = fa + base.I32_trunc_sat_f64_u(JD)
	sz = *(*int32)(unsafe.Add(a, uint32(bH)))
	if sz == sy {
		goto e8
	}
	sA = *(*int32)(unsafe.Add(a, uint32(bH)+8))
	if sA != 0 {
		goto e9
	}
e8:
	jJ = 0
	*(*int64)(unsafe.Add(a, uint32(p)+40)) = jJ
	*(*int64)(unsafe.Add(a, uint32(p)+32)) = jJ
v:
	jL = *(*int64)(unsafe.Add(a, uint32(p)+40))
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(p)+32))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = jM
	*(*int64)(unsafe.Add(a, uint32(p))) = jM
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = jL
	Fn1891(m, b+6672, p)
	a = m.M
bl:
	m.G0 = p + 48
	jN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[441])))
	if 1 < uint64(jN+-1) {
		goto fa
	}
	of = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[442])))
	og = float64(0)
	if base.F64_gt(of, og)|base.F64_lt(of, og) == 1 {
		goto bm
	}
	goto M
eP:
	if jh == 0 {
		goto L
	}
	BF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[428])))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = BF
	BG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = BG
	se = Fn3680(m, b+3592)
	a = m.M
	if se == 0 {
		goto L
	}
	goto bf
V:
	cz = jk<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(D)) | -2251799813685248
	goto bg
eS:
	if base.F64_ge(D, float64(0)) == 0 {
		goto fb
	}
	if base.F64_lt(D, float64(4.294967296e+09)) != 0 {
		goto V
	}
fb:
	if base.F64_ge(D, float64(2.251799813685248e+15)) == 0 {
		goto bn
	}
	if base.F64_lt(D, float64(2.251804108652544e+15)) == 0 {
		goto bn
	}
	eW = base.I32_trunc_sat_f64_u(base.F64_add(D, float64(-2.251799813685248e+15)))
fc:
	cz = base.I64_extend_i32_u(eW) | -2212217395085312
	goto bg
eT:
	jn = 9221120237041090560
	goto eU
bn:
	sh = 0
	eU = Fn3674(m, sh, 4)
	a = m.M
	si = *(*int32)(unsafe.Add(a, _consts[0]))
	bC = eU + si
	jo = base.I64_trunc_sat_f64_u(base.F64_abs(D))
	*(*int64)(unsafe.Add(a, uint32(bC)+8)) = jo
	*(*int32)(unsafe.Add(a, uint32(bC))) = base.F64_lt(D, float64(0))
	if uint64(jo) < 4294967296 {
		goto fd
	}
	eV = 2
fe:
	*(*int32)(unsafe.Add(a, uint32(bC)+4)) = eV
	eW = eU
	goto fc
fd:
	eV = 1
	goto fe
W:
	cA = ay<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(u)) | -2251799813685248
	goto bh
eV:
	if base.F64_ge(u, float64(0)) == 0 {
		goto ff
	}
	if base.F64_lt(u, float64(4.294967296e+09)) != 0 {
		goto W
	}
ff:
	if base.F64_ge(u, float64(2.251799813685248e+15)) == 0 {
		goto bo
	}
	if base.F64_lt(u, float64(2.251804108652544e+15)) == 0 {
		goto bo
	}
	eZ = base.I32_trunc_sat_f64_u(base.F64_add(u, float64(-2.251799813685248e+15)))
fg:
	cA = base.I64_extend_i32_u(eZ) | -2212217395085312
	goto bh
eW:
	jr = 9221120237041090560
	goto eX
bo:
	sj = 0
	eX = Fn3674(m, sj, 4)
	a = m.M
	sk = *(*int32)(unsafe.Add(a, _consts[0]))
	bD = eX + sk
	js = base.I64_trunc_sat_f64_u(base.F64_abs(u))
	*(*int64)(unsafe.Add(a, uint32(bD)+8)) = js
	*(*int32)(unsafe.Add(a, uint32(bD))) = base.F64_lt(u, float64(0))
	if uint64(js) < 4294967296 {
		goto fh
	}
	eY = 2
fi:
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = eY
	eZ = eX
	goto fg
fh:
	eY = 1
	goto fi
eZ:
	if base.F64_ge(x, float64(0)) == 0 {
		goto fj
	}
	if base.F64_lt(x, float64(4.294967296e+09)) != 0 {
		goto e0
	}
fj:
	if base.F64_ge(x, float64(2.251799813685248e+15)) == 0 {
		goto bp
	}
	if base.F64_lt(x, float64(2.251804108652544e+15)) == 0 {
		goto bp
	}
	e2 = base.I32_trunc_sat_f64_u(base.F64_add(x, float64(-2.251799813685248e+15)))
fk:
	cB = base.I64_extend_i32_u(e2) | -2212217395085312
	goto bi
eY:
	jt = base.I64_reinterpret_f64(x)
	if 18444492273895866367 < uint64(jt) {
		goto fl
	}
	ju = jt
fm:
	cB = ju
	goto bi
fl:
	ju = 9221120237041090560
	goto fm
bp:
	sl = 0
	e0 = Fn3674(m, sl, 4)
	a = m.M
	sm = *(*int32)(unsafe.Add(a, _consts[0]))
	bE = e0 + sm
	jv = base.I64_trunc_sat_f64_u(base.F64_abs(x))
	*(*int64)(unsafe.Add(a, uint32(bE)+8)) = jv
	*(*int32)(unsafe.Add(a, uint32(bE))) = base.F64_lt(x, float64(0))
	if uint64(jv) < 4294967296 {
		goto fn
	}
	e1 = 2
fo:
	*(*int32)(unsafe.Add(a, uint32(bE)+4)) = e1
	e2 = e0
	goto fk
fn:
	e1 = 1
	goto fo
X:
	cC = a8<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(s)) | -2251799813685248
	goto bj
e1:
	if base.F64_ge(s, float64(0)) == 0 {
		goto fp
	}
	if base.F64_lt(s, float64(4.294967296e+09)) != 0 {
		goto X
	}
fp:
	if base.F64_ge(s, float64(2.251799813685248e+15)) == 0 {
		goto bq
	}
	if base.F64_lt(s, float64(2.251804108652544e+15)) == 0 {
		goto bq
	}
	e5 = base.I32_trunc_sat_f64_u(base.F64_add(s, float64(-2.251799813685248e+15)))
fq:
	cC = base.I64_extend_i32_u(e5) | -2212217395085312
	goto bj
e2:
	jy = 9221120237041090560
	goto e3
bq:
	sn = 0
	e3 = Fn3674(m, sn, 4)
	a = m.M
	so = *(*int32)(unsafe.Add(a, _consts[0]))
	bF = e3 + so
	jz = base.I64_trunc_sat_f64_u(base.F64_abs(s))
	*(*int64)(unsafe.Add(a, uint32(bF)+8)) = jz
	*(*int32)(unsafe.Add(a, uint32(bF))) = base.F64_lt(s, float64(0))
	if uint64(jz) < 4294967296 {
		goto fr
	}
	e4 = 2
fs:
	*(*int32)(unsafe.Add(a, uint32(bF)+4)) = e4
	e5 = e3
	goto fq
fr:
	e4 = 1
	goto fs
br:
	CL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = CL
	CM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = CM
	if base.I32_wrap_i64(ay) == 7 {
		goto ft
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = 4607182418800017408
fu:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	kb = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[443]))) = kb
	kc = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[444]))) = kc
	sY = *(*int32)(unsafe.Add(a, uint32(c)))
	CN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = CN
	CO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = CO
	CP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = CP
	CQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = CQ
	CR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = CR
	CS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = CS
	CT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = CT
	CU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = CU
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = kb
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = kc
	Fn386(m, b+10000, sY, b+3064, b+3048, b+3032, b+3016, b+3000)
	a = m.M
	sZ = m.ExcPending
	if sZ != 0 {
		goto a
	}
fv:
	if base.I32_wrap_i64(az) != 7 {
		goto fw
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = 2
	JG = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	fq = base.I32_trunc_sat_f64_u(JG)
	if fq != 0 {
		goto fx
	}
	om = float64(0)
fy:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = om
	if fq == 0 {
		goto fz
	}
fw:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = 2
	s0 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	JH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = base.F64_convert_i32_u(base.B2i32(s0 != 7) | base.B2i32(base.I32_trunc_sat_f64_u(JH) != 0))
fz:
	cH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = cH
	CV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = CV
	if 1 < uint64(cH+-1) {
		goto fA
	}
	on = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	oo = float64(0)
	if base.F64_gt(on, oo)|base.F64_lt(on, oo) == 1 {
		goto bs
	}
	goto d
g:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = 0
	goto br
fB:
	Fn3694(m, 42, 85048)
	a = m.M
	sX = m.ExcPending
	if sX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e4:
	Fn3694(m, 42, 85048)
	a = m.M
	sW = m.ExcPending
	if sW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	Cy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = Cy
	Cz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = Cz
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98])))
	if 1 < uint64(j7+-1) {
		goto fC
	}
	oh = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[97])))
	oi = float64(0)
	if base.F64_gt(oh, oi)|base.F64_lt(oh, oi) == 1 {
		goto bt
	}
	goto g
e5:
	e6 = base.I32_wrap_i64(jC)
	e7 = base.I32_wrap_i64(jD)
	if e7&-129 != 67 {
		goto fD
	}
	if e6&-129 == 67 {
		BZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[438])))
		*(*int64)(unsafe.Add(a, uint32(b)+3408)) = BZ
		B0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[437])))
		*(*int64)(unsafe.Add(a, uint32(b)+3400)) = B0
		B1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
		*(*int64)(unsafe.Add(a, uint32(b)+3384)) = B1
		B2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
		*(*int64)(unsafe.Add(a, uint32(b)+3392)) = B2
		sv = Fn3787(m, b+3400, b+3384)
		a = m.M
		aQ = sv
		goto bk
	}
fD:
	if e7 != e6 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = 2
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = 0
		goto Y
	}
	aQ = base.B2i32(base.I32_trunc_sat_f64_u(od) == base.I32_trunc_sat_f64_u(oe))
	goto bk
e6:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[441]))) = 2
	sC = *(*int32)(unsafe.Add(a, _consts[0]))
	JE = *(*float64)(unsafe.Add(a, uint32(bG)))
	sD = *(*int32)(unsafe.Add(a, uint32(sC+base.I32_trunc_sat_f64_u(JE))))
	sE = int32(*(*uint8)(unsafe.Add(a, uint32(sD)+uint32(_consts[331]))))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[442]))) = base.F64_convert_i32_u(int32(uint32(sE)>>4) & 1)
	goto bl
e7:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[441]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[442]))) = 0
	goto bl
e9:
	sB = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	W = *(*int64)(unsafe.Add(a, uint32(fa+sB)))
	if W == 0 {
		jK = 0
		*(*int64)(unsafe.Add(a, uint32(p)+40)) = jK
		*(*int64)(unsafe.Add(a, uint32(p)+32)) = jK
		goto v
	}
	if !(18444492273895866367 < uint64(W)) {
		*(*int64)(unsafe.Add(a, uint32(p)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(p)+32)) = W
		goto v
	}
	if W&4398046511104 != 0 {
		Fn3675(m, p+32, W)
		a = m.M
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(p)+40)) = int64(uint64(W)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(p)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(W))
	goto v
bm:
	Fn1511(m, b+10000, 4)
	a = m.M
	Cb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = Cb
	Cc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = Cc
	Cd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = Cd
	Ce = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = Ce
	Fn3806(m, b+7568, b+3304, 376, 1202264)
	a = m.M
	sG = m.ExcPending
	if sG != 0 {
		goto a
	}
	Cf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = Cf
	Cg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = Cg
	Ch = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = Ch
	Ci = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = Ci
	Fn1786(m, b+10000, b+3288, b+3272)
	a = m.M
	sH = m.ExcPending
	if sH != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[445]))) = i6
	E = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	jO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	jP = jO + -1
	if 3 < uint64(jP) {
		goto Z
	}
	switch base.I32_wrap_i64(jP) {
	default:
	case 1, 2:
		goto Z
	case 3:
		goto fE
	}
	jQ = base.I64_reinterpret_f64(E)
	if 18444492273895866367 < uint64(jQ) {
		goto fF
	}
	jR = jQ
fG:
	cD = jR
bu:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[446]))) = cD
	F = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	jT = az + -1
	if 3 < uint64(jT) {
		goto aa
	}
	switch base.I32_wrap_i64(jT) {
	default:
	case 1, 2:
		goto aa
	case 3:
		goto fH
	}
	jU = base.I64_reinterpret_f64(F)
	if 18444492273895866367 < uint64(jU) {
		goto fI
	}
	jV = jU
fJ:
	cE = jV
bv:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[447]))) = cE
	switch e8 + -1 {
	case 0:
		goto fK
	default:
	case 3:
		goto fL
	}
fM:
	cF = jI<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(y)) | -2251799813685248
bw:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[448]))) = cF
	j0 = a8 + -1
	if 3 < uint64(j0) {
		goto ab
	}
	switch base.I32_wrap_i64(j0) {
	default:
	case 1, 2:
		goto ab
	case 3:
		goto fN
	}
	j1 = base.I64_reinterpret_f64(s)
	if 18444492273895866367 < uint64(j1) {
		goto fO
	}
	j2 = j1
fP:
	cG = j2
bx:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[449]))) = cG
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = j4
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = j5
	Cj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = Cj
	Ck = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = Ck
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = j4
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = j5
	Fn2513(m, b+10000, b+3256, b+3240, b+3224, 5, b+6632)
	a = m.M
	sQ = m.ExcPending
	if sQ != 0 {
		goto a
	}
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = j6
	Cl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = Cl
	if base.I32_wrap_i64(j6) == 0 {
		goto fB
	}
	Cm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = Cm
	Cn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = Cn
	Co = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = Co
	Cp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = Cp
	Fn1559(m, b+10000, b+3208, 121952, b+3192, 1202336, 1)
	a = m.M
	sR = m.ExcPending
	if sR != 0 {
		goto a
	}
	Cq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = Cq
	Cr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = Cr
	Cs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = Cs
	Ct = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = Ct
	Cu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = Cu
	Cv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = Cv
	Fn1559(m, b+7536, b+3176, 135872, b+3160, 1202408, 1)
	a = m.M
	sS = m.ExcPending
	if sS != 0 {
		goto a
	}
	Cw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = Cw
	Cx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = Cx
	goto Y
fa:
	if jN == 0 {
		goto M
	}
	B9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[441])))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = B9
	Ca = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[442])))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = Ca
	sF = Fn3680(m, b+3320)
	a = m.M
	if sF == 0 {
		goto M
	}
	goto bm
Z:
	cD = jO<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(E)) | -2251799813685248
	goto bu
fE:
	if base.F64_ge(E, float64(0)) == 0 {
		goto fQ
	}
	if base.F64_lt(E, float64(4.294967296e+09)) != 0 {
		goto Z
	}
fQ:
	if base.F64_ge(E, float64(2.251799813685248e+15)) == 0 {
		goto by
	}
	if base.F64_lt(E, float64(2.251804108652544e+15)) == 0 {
		goto by
	}
	fd = base.I32_trunc_sat_f64_u(base.F64_add(E, float64(-2.251799813685248e+15)))
fR:
	cD = base.I64_extend_i32_u(fd) | -2212217395085312
	goto bu
fF:
	jR = 9221120237041090560
	goto fG
by:
	sI = 0
	fb = Fn3674(m, sI, 4)
	a = m.M
	sJ = *(*int32)(unsafe.Add(a, _consts[0]))
	bI = fb + sJ
	jS = base.I64_trunc_sat_f64_u(base.F64_abs(E))
	*(*int64)(unsafe.Add(a, uint32(bI)+8)) = jS
	*(*int32)(unsafe.Add(a, uint32(bI))) = base.F64_lt(E, float64(0))
	if uint64(jS) < 4294967296 {
		goto fS
	}
	fc = 2
fT:
	*(*int32)(unsafe.Add(a, uint32(bI)+4)) = fc
	fd = fb
	goto fR
fS:
	fc = 1
	goto fT
aa:
	cE = az<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(F)) | -2251799813685248
	goto bv
fH:
	if base.F64_ge(F, float64(0)) == 0 {
		goto fU
	}
	if base.F64_lt(F, float64(4.294967296e+09)) != 0 {
		goto aa
	}
fU:
	if base.F64_ge(F, float64(2.251799813685248e+15)) == 0 {
		goto bz
	}
	if base.F64_lt(F, float64(2.251804108652544e+15)) == 0 {
		goto bz
	}
	fg = base.I32_trunc_sat_f64_u(base.F64_add(F, float64(-2.251799813685248e+15)))
fV:
	cE = base.I64_extend_i32_u(fg) | -2212217395085312
	goto bv
fI:
	jV = 9221120237041090560
	goto fJ
bz:
	sK = 0
	fe = Fn3674(m, sK, 4)
	a = m.M
	sL = *(*int32)(unsafe.Add(a, _consts[0]))
	bJ = fe + sL
	jW = base.I64_trunc_sat_f64_u(base.F64_abs(F))
	*(*int64)(unsafe.Add(a, uint32(bJ)+8)) = jW
	*(*int32)(unsafe.Add(a, uint32(bJ))) = base.F64_lt(F, float64(0))
	if uint64(jW) < 4294967296 {
		goto fW
	}
	ff = 2
fX:
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = ff
	fg = fe
	goto fV
fW:
	ff = 1
	goto fX
fL:
	if base.F64_ge(y, float64(0)) == 0 {
		goto fY
	}
	if base.F64_lt(y, float64(4.294967296e+09)) != 0 {
		goto fM
	}
fY:
	if base.F64_ge(y, float64(2.251799813685248e+15)) == 0 {
		goto bA
	}
	if base.F64_lt(y, float64(2.251804108652544e+15)) == 0 {
		goto bA
	}
	fj = base.I32_trunc_sat_f64_u(base.F64_add(y, float64(-2.251799813685248e+15)))
fZ:
	cF = base.I64_extend_i32_u(fj) | -2212217395085312
	goto bw
fK:
	jX = base.I64_reinterpret_f64(y)
	if 18444492273895866367 < uint64(jX) {
		goto f0
	}
	jY = jX
f1:
	cF = jY
	goto bw
f0:
	jY = 9221120237041090560
	goto f1
bA:
	sM = 0
	fh = Fn3674(m, sM, 4)
	a = m.M
	sN = *(*int32)(unsafe.Add(a, _consts[0]))
	bK = fh + sN
	jZ = base.I64_trunc_sat_f64_u(base.F64_abs(y))
	*(*int64)(unsafe.Add(a, uint32(bK)+8)) = jZ
	*(*int32)(unsafe.Add(a, uint32(bK))) = base.F64_lt(y, float64(0))
	if uint64(jZ) < 4294967296 {
		goto f2
	}
	fi = 2
f3:
	*(*int32)(unsafe.Add(a, uint32(bK)+4)) = fi
	fj = fh
	goto fZ
f2:
	fi = 1
	goto f3
ab:
	cG = a8<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(s)) | -2251799813685248
	goto bx
fN:
	if base.F64_ge(s, float64(0)) == 0 {
		goto f4
	}
	if base.F64_lt(s, float64(4.294967296e+09)) != 0 {
		goto ab
	}
f4:
	if base.F64_ge(s, float64(2.251799813685248e+15)) == 0 {
		goto bB
	}
	if base.F64_lt(s, float64(2.251804108652544e+15)) == 0 {
		goto bB
	}
	fm = base.I32_trunc_sat_f64_u(base.F64_add(s, float64(-2.251799813685248e+15)))
f5:
	cG = base.I64_extend_i32_u(fm) | -2212217395085312
	goto bx
fO:
	j2 = 9221120237041090560
	goto fP
bB:
	sO = 0
	fk = Fn3674(m, sO, 4)
	a = m.M
	sP = *(*int32)(unsafe.Add(a, _consts[0]))
	bL = fk + sP
	j3 = base.I64_trunc_sat_f64_u(base.F64_abs(s))
	*(*int64)(unsafe.Add(a, uint32(bL)+8)) = j3
	*(*int32)(unsafe.Add(a, uint32(bL))) = base.F64_lt(s, float64(0))
	if uint64(j3) < 4294967296 {
		goto f6
	}
	fl = 2
f7:
	*(*int32)(unsafe.Add(a, uint32(bL)+4)) = fl
	fm = fk
	goto f5
f6:
	fl = 1
	goto f7
bt:
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	if 1 < uint64(j8+-1) {
		goto f8
	}
	oj = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	ok = float64(0)
	if base.F64_gt(oj, ok)|base.F64_lt(oj, ok) != 1 {
		goto g
	}
f9:
	j9 = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j9
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = j9
	fn = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = base.F64_convert_i32_u(fn)
	fo = f + fn
	ka = int64(*(*uint8)(unsafe.Add(a, uint32(fo)+uint32(_consts[450]))))
	JF = *(*float64)(unsafe.Add(a, uint32(fo)+uint32(_consts[451])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = JF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = ka
	CE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = CE
	CF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = CF
	CG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = CG
	CH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = CH
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = ka
	CI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = CI
	Fn369(m, b+10000, b+3112, b+3096, b+3080)
	a = m.M
	sV = m.ExcPending
	if sV != 0 {
		goto a
	}
	CJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = CJ
	CK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = CK
	goto br
fC:
	if j7 == 0 {
		goto g
	}
	CA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = CA
	CB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = CB
	sT = Fn3680(m, b+3144)
	a = m.M
	if sT == 0 {
		goto g
	}
	goto bt
f8:
	if j8 == 0 {
		goto g
	}
	CC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = CC
	CD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = CD
	sU = Fn3680(m, b+3128)
	a = m.M
	if sU == 0 {
		goto g
	}
	goto f9
ft:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = 2
	fp = base.I32_trunc_sat_f64_u(u)
	if fp != 0 {
		goto ga
	}
	ol = float64(0)
gb:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ol
	if fp == 0 {
		goto fv
	}
	goto fu
ga:
	ol = float64(1)
	goto gb
fx:
	om = float64(1)
	goto fy
bs:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = d
	kd = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[452]))) = kd
	ke = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[453]))) = ke
	s2 = *(*int32)(unsafe.Add(a, uint32(c)))
	CY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = CY
	CZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = CZ
	C0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = C0
	C1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = C1
	C2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = C2
	C3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = C3
	C4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = C4
	C5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = C5
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = kd
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = ke
	Fn386(m, b+10000, s2, b+2968, b+2952, b+2936, b+2920, b+2904)
	a = m.M
	s3 = m.ExcPending
	if s3 != 0 {
		goto a
	}
	goto d
fA:
	if cH == 0 {
		goto d
	}
	CW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = CW
	CX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = CX
	s1 = Fn3680(m, b+2984)
	a = m.M
	if s1 == 0 {
		goto d
	}
	goto bs
aA:
	C8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = C8
	C9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = C9
	Fn371(m, b+10000, b+2872)
	a = m.M
	s5 = m.ExcPending
	if s5 != 0 {
		goto a
	}
	Da = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = Da
	Db = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = Db
	goto cP
cO:
	if kf == 0 {
		goto aB
	}
	C6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = C6
	C7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = C7
	s4 = Fn3680(m, b+2888)
	a = m.M
	if s4 == 0 {
		goto aB
	}
	goto aA
aC:
	Dg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = Dg
	Dh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = Dh
	Fn3806(m, b+10000, b+2808, 156192, 1203416)
	a = m.M
	s9 = m.ExcPending
	if s9 != 0 {
		goto a
	}
	kl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = kl
	km = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = km
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = km
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = kl
	Fn2480(m, b+10000, b+2792)
	a = m.M
	ta = m.ExcPending
	if ta != 0 {
		goto a
	}
	Di = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = Di
	Dj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = Dj
	goto D
cQ:
	if a9 == 0 {
		goto D
	}
	De = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = De
	Df = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = Df
	s8 = Fn3680(m, b+2824)
	a = m.M
	if s8 == 0 {
		goto D
	}
	goto aC
aD:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = d
	tf = *(*int32)(unsafe.Add(a, uint32(c)))
	Dp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = Dp
	Dq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = Dq
	Fn379(m, b+10000, tf, b+2712)
	a = m.M
	tg = m.ExcPending
	if tg != 0 {
		goto a
	}
	ks = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	if 1 < uint64(ks+-1) {
		goto gc
	}
	ot = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	ou = float64(0)
	if base.F64_gt(ot, ou)|base.F64_lt(ot, ou) == 1 {
		goto bC
	}
bD:
	Dy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = Dy
	Dz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = Dz
	Fn3806(m, b+10000, b+2664, 156192, 1204280)
	a = m.M
	tj = m.ExcPending
	if tj != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = bb
	kv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = kv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = kv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = bb
	if 1 < uint64(bb+-1) {
		goto gd
	}
	ox = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	oy = float64(0)
	if base.F64_gt(ox, oy)|base.F64_lt(ox, oy) == 1 {
		goto bE
	}
w:
	cI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = cI
	DK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = DK
	if 1 < uint64(cI+-1) {
		goto ge
	}
	oz = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	oA = float64(0)
	if base.F64_gt(oz, oA)|base.F64_lt(oz, oA) == 1 {
		goto bF
	}
ac:
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = cJ
	DP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = DP
	if 1 < uint64(cJ+-1) {
		goto gf
	}
	oB = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	oC = float64(0)
	if base.F64_gt(oB, oC)|base.F64_lt(oB, oC) == 1 {
		goto bG
	}
ad:
	DT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = DT
	DU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = DU
	goto s
bC:
	kt = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = kt
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = kt
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	ov = base.F64_convert_i32_u(ar)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ov
	ft = f + ar
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(ft)+uint32(_consts[454]))))
	dk = *(*float64)(unsafe.Add(a, uint32(ft)+uint32(_consts[455])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = base.I64_extend_i32_u(bM) & 255
	if 1 < uint32((bM+-1)&255) {
		goto gg
	}
	ow = float64(0)
	if base.F64_gt(dk, ow)|base.F64_lt(dk, ow) != 1 {
		bN = ar
		goto bH
	}
	bO = ar
gh:
	ku = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = ku
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = ku
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = base.F64_convert_i32_u(bO)
	fw = f + bO
	Dx = int64(*(*uint8)(unsafe.Add(a, uint32(fw)+uint32(_consts[456]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = Dx
	JL = *(*float64)(unsafe.Add(a, uint32(fw)+uint32(_consts[457])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = JL
	goto s
gc:
	if ks == 0 {
		goto bD
	}
	Dr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = Dr
	Ds = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = Ds
	th = Fn3680(m, b+2696)
	a = m.M
	if th == 0 {
		goto bD
	}
	goto bC
bI:
	ba = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = ba
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = dl
	aR = f + fv
	Dv = int64(*(*uint8)(unsafe.Add(a, uint32(aR)+uint32(_consts[458]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = ba
	JJ = *(*float64)(unsafe.Add(a, uint32(aR)+uint32(_consts[459])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = Dv
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = JJ
	Dw = int64(*(*uint8)(unsafe.Add(a, uint32(aR)+uint32(_consts[460]))))
	JK = *(*float64)(unsafe.Add(a, uint32(aR)+uint32(_consts[461])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = JK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = Dw
	goto s
bH:
	fv = bN
	dl = base.F64_convert_i32_u(bN)
	goto bI
gg:
	if bM&255 == 0 {
		fv = ar
		dl = ov
		goto bI
	}
	Dt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = Dt
	Du = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = Du
	ti = Fn3680(m, b+2680)
	a = m.M
	fu = *(*int32)(unsafe.Add(a, uint32(c)))
	if ti != 0 {
		bO = fu
		goto gh
	}
	bN = fu
	goto bH
bJ:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = d
	fz = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = base.F64_convert_i32_u(fz)
	kE = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = kE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = kE
	fA = f + fz
	JN = *(*float64)(unsafe.Add(a, uint32(fA)+uint32(_consts[462])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = JN
	kF = int64(*(*uint8)(unsafe.Add(a, uint32(fA)+uint32(_consts[463]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = kF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = kF
	DV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = DV
	goto s
bE:
	DC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = DC
	DD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = DD
	Fn2480(m, b+6568, b+2632)
	a = m.M
	tl = m.ExcPending
	if tl != 0 {
		goto a
	}
	DE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[464])))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = DE
	DF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[465])))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = DF
	tm = Fn3786(m, b+2616, 46760, 5)
	a = m.M
	if tm == 0 {
		goto w
	}
	DG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = DG
	DH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = DH
	Fn3806(m, b+10000, b+2600, 86568, 1204352)
	a = m.M
	tn = m.ExcPending
	if tn != 0 {
		goto a
	}
	kw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = kw
	kx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = kx
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = kx
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = kw
	to = Fn3786(m, b+2584, 101720, 8)
	a = m.M
	if to != 0 {
		goto bJ
	}
	DI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = DI
	DJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = DJ
	Fn3806(m, b+10000, b+2568, 86568, 1204424)
	a = m.M
	tp = m.ExcPending
	if tp != 0 {
		goto a
	}
	ky = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = kz
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = kz
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = ky
	tq = Fn3786(m, b+2552, 101768, 5)
	a = m.M
	if tq != 0 {
		goto bJ
	}
	goto w
gd:
	if bb == 0 {
		goto w
	}
	DA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = DA
	DB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = DB
	tk = Fn3680(m, b+2648)
	a = m.M
	if tk == 0 {
		goto w
	}
	goto bE
bF:
	DN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = DN
	DO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = DO
	Fn3806(m, b+10000, b+2520, 157384, 1204496)
	a = m.M
	ts = m.ExcPending
	if ts != 0 {
		goto a
	}
	kA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = kA
	kB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = kB
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = kB
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = kA
	Fn372(m, b+7744, b+2504)
	a = m.M
	tt = m.ExcPending
	if tt != 0 {
		goto a
	}
	goto ac
ge:
	if cI == 0 {
		goto ac
	}
	DL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = DL
	DM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = DM
	tr = Fn3680(m, b+2536)
	a = m.M
	if tr == 0 {
		goto ac
	}
	goto bF
bG:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = d
	fx = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = base.F64_convert_i32_u(fx)
	kC = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = kC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = kC
	fy = f + fx
	JM = *(*float64)(unsafe.Add(a, uint32(fy)+uint32(_consts[151])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = JM
	kD = int64(*(*uint8)(unsafe.Add(a, uint32(fy)+uint32(_consts[150]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = kD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = kD
	DS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = DS
	goto ad
gf:
	if cJ == 0 {
		goto ad
	}
	DQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = DQ
	DR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = DR
	tu = Fn3680(m, b+2488)
	a = m.M
	if tu == 0 {
		goto ad
	}
	goto bG
aE:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = 37
	kH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = kH
	kI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = kI
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	kJ = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	JO = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = JO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = kJ
	bc = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[466]))) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[467]))) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = kI
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = kH
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = kJ
	DY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = DY
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = bc
	DZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = DZ
	D0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = D0
	Fn2469(m, b+10000, b+2456, b+2440, b+2424, b+2408)
	a = m.M
	tw = m.ExcPending
	if tw != 0 {
		goto a
	}
	cK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = cK
	D1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = D1
	if 1 < uint64(cK+-1) {
		goto gi
	}
	oF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	oG = float64(0)
	if base.F64_gt(oF, oG)|base.F64_lt(oF, oG) != 1 {
		goto j
	}
gj:
	kK = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = kK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = kK
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	kL = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	JP = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = JP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = kL
	ty = *(*int32)(unsafe.Add(a, uint32(c)))
	D4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = D4
	D5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = D5
	D6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = D6
	D7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = D7
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = kL
	D8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = D8
	D9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = D9
	Ea = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = Ea
	Fn884(m, b+10000, ty, b+2376, b+2360, b+2344, b+2328)
	a = m.M
	tz = m.ExcPending
	if tz != 0 {
		goto a
	}
	goto t
cS:
	if kG == 0 {
		goto j
	}
	DW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = DW
	DX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = DX
	tv = Fn3680(m, b+2472)
	a = m.M
	if tv == 0 {
		goto j
	}
	goto aE
gi:
	if cK == 0 {
		goto j
	}
	D2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = D2
	D3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = D3
	tx = Fn3680(m, b+2392)
	a = m.M
	if tx == 0 {
		goto j
	}
	goto gj
aF:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = 37
	kM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = kM
	kN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = kN
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = d
	kO = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	JQ = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = JQ
	bd = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[468]))) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[469]))) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = kO
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = kN
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = kM
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = kO
	Ee = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = Ee
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = bd
	Ef = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = Ef
	Eg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = Eg
	Eh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = Eh
	Ei = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = Ei
	Fn3633(m, b+10000, b+2296, b+2280, b+2264, b+2248, b+2232)
	a = m.M
	tB = m.ExcPending
	if tB != 0 {
		goto a
	}
	goto t
cT:
	if cL == 0 {
		goto t
	}
	Ec = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = Ec
	Ed = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = Ed
	tA = Fn3680(m, b+2312)
	a = m.M
	if tA == 0 {
		goto t
	}
	goto aF
aG:
	El = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = El
	Em = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = Em
	Fn371(m, b+10000, b+2200)
	a = m.M
	tD = m.ExcPending
	if tD != 0 {
		goto a
	}
	En = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = En
	Eo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = Eo
	goto cV
cU:
	if kP == 0 {
		goto aH
	}
	Ej = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = Ej
	Ek = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = Ek
	tC = Fn3680(m, b+2216)
	a = m.M
	if tC == 0 {
		goto aH
	}
	goto aG
o:
	lm = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = lm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = lm
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = d
	ln = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	JU = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = JU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = ln
	ud = *(*int32)(unsafe.Add(a, uint32(c)))
	EY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = EY
	EZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = EZ
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = ln
	E0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = E0
	E1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = E1
	E2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = E2
	Fn1307(m, b+10000, ud, b+1960, b+1944, b+1928)
	a = m.M
	ue = m.ExcPending
	if ue != 0 {
		goto a
	}
	goto c
gk:
	if bQ&255 == 0 {
		goto o
	}
	EW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = EW
	EX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = EX
	uc = Fn3680(m, b+2104)
	a = m.M
	if uc != 0 {
		goto c
	}
	goto o
ae:
	t8 = *(*int32)(unsafe.Add(a, uint32(c)))
	fO = f + t8
	t9 = 2
	*(*uint8)(unsafe.Add(a, uint32(fO)+2624)) = uint8(t9)
	*(*int64)(unsafe.Add(a, uint32(fO)+2616)) = 0
	lk = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = lk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = lk
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = d
	ll = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	JT = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = JT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = ll
	ua = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = ll
	ER = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = ER
	ES = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = ES
	ET = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = ET
	EU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = EU
	EV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = EV
	Fn1307(m, b+10000, ua, b+1848, b+1832, b+1816)
	a = m.M
	ub = m.ExcPending
	if ub != 0 {
		goto a
	}
	goto c
gl:
	li = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[470]))) = li
	EP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = EP
	EQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = EQ
	lj = 4684565497407078400
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[471]))) = lj
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = lj
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = li
	t7 = Fn3787(m, b+1880, b+1864)
	a = m.M
	if t7 == 0 {
		goto c
	}
	goto ae
gm:
	k8 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[472]))) = k8
	EH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = EH
	EI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = EI
	k9 = 4684564397895450624
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[473]))) = k9
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = k9
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = k8
	t0 = Fn3787(m, b+1800, b+1784)
	a = m.M
	if t0 == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	t1 = *(*int32)(unsafe.Add(a, uint32(c)))
	EJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = EJ
	EK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = EK
	Fn379(m, b+10000, t1, b+1768)
	a = m.M
	t2 = m.ExcPending
	if t2 != 0 {
		goto a
	}
	la = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	if 1 < uint64(la+-1) {
		goto gn
	}
	oN = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	oO = float64(0)
	if base.F64_gt(oN, oO)|base.F64_lt(oN, oO) != 1 {
		goto af
	}
bK:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = d
	bR = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = base.F64_convert_i32_u(bR)
	fL = f + bR
	JR = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*float64)(unsafe.Add(a, uint32(fL)+2632)) = JR
	ld = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ld
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = ld
	le = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*uint8)(unsafe.Add(a, uint32(fL)+2640)) = uint8(le)
	if uint32(base.I32_wrap_i64(le)) < 3 {
		goto gp
	}
	Fn3723(m, bR)
	a = m.M
gp:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = d
	bS = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = base.F64_convert_i32_u(bS)
	fM = f + bS
	JS = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	*(*float64)(unsafe.Add(a, uint32(fM)+2680)) = JS
	lf = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = lf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = lf
	lg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	*(*uint8)(unsafe.Add(a, uint32(fM)+2688)) = uint8(lg)
	if uint32(base.I32_wrap_i64(lg)) < 3 {
		goto gq
	}
	Fn3723(m, bS)
	a = m.M
gq:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	bT = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = base.F64_convert_i32_u(bT)
	fN = f + bT
	*(*int64)(unsafe.Add(a, uint32(fN)+2648)) = 0
	lh = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = lh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = lh
	t6 = 7
	*(*uint8)(unsafe.Add(a, uint32(fN)+2656)) = uint8(t6)
	Fn3723(m, bT)
	a = m.M
	goto c
cW:
	if S != 195 {
		goto gr
	}
	tX = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	fK = tX
gs:
	if fK != 107 {
		goto c
	}
	k6 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[474]))) = k6
	EF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = EF
	EG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = EG
	k7 = 4683980557221101568
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[475]))) = k7
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = k7
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = k6
	tZ = Fn3787(m, b+2168, b+2152)
	a = m.M
	if tZ != 0 {
		goto o
	}
	goto c
c1:
	if S != 195 {
		goto gt
	}
	tU = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	fH = tU
gu:
	if fH != 115 {
		goto c
	}
	k3 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[476]))) = k3
	ED = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = ED
	EE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = EE
	k4 = 4684575667889635328
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[477]))) = k4
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = k4
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = k3
	tW = Fn3787(m, b+2136, b+2120)
	a = m.M
	if tW == 0 {
		goto c
	}
	k5 = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = k5
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k5
	fI = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = base.F64_convert_i32_u(fI)
	fJ = f + fI
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(fJ)+uint32(_consts[478]))))
	dn = *(*float64)(unsafe.Add(a, uint32(fJ)+uint32(_consts[479])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = base.I64_extend_i32_u(bQ) & 255
	if 1 < uint32((bQ+-1)&255) {
		goto gk
	}
	oM = float64(0)
	if base.F64_gt(dn, oM)|base.F64_lt(dn, oM) != 1 {
		goto o
	}
	goto c
c0:
	if S != 195 {
		goto gv
	}
	tR = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	fG = tR
gw:
	if fG != 99 {
		goto c
	}
	k1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[480]))) = k1
	EB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = EB
	EC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = EC
	k2 = 4683333494628155392
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[481]))) = k2
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = k2
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = k1
	tT = Fn3787(m, b+2088, b+2072)
	a = m.M
	if tT != 0 {
		goto ae
	}
	goto c
cZ:
	if S != 195 {
		goto gx
	}
	tN = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	fD = tN
gy:
	if fD != 109 {
		goto c
	}
	kY = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[482]))) = kY
	Ez = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = Ez
	EA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = EA
	kZ = 4684566596918706176
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[483]))) = kZ
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = kZ
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = kY
	tP = Fn3787(m, b+2056, b+2040)
	a = m.M
	if tP == 0 {
		goto c
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	fE = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = base.F64_convert_i32_u(fE)
	fF = f + fE
	*(*int64)(unsafe.Add(a, uint32(fF)+2616)) = 4607182418800017408
	k0 = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = k0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = k0
	tQ = 2
	*(*uint8)(unsafe.Add(a, uint32(fF)+2624)) = uint8(tQ)
	goto c
cY:
	if S != 195 {
		goto gz
	}
	tK = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	fC = tK
gA:
	if fC != 102 {
		goto c
	}
	kW = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[484]))) = kW
	Ex = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = Ex
	Ey = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = Ey
	kX = 4684561099360567296
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[485]))) = kX
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = kX
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = kW
	tM = Fn3787(m, b+2024, b+2008)
	a = m.M
	if tM == 0 {
		goto c
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = d
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	dm = base.F64_convert_i32_u(as)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = dm
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = dm
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = dm
	af = f + as
	cM = 0
	*(*int64)(unsafe.Add(a, uint32(af)+2632)) = cM
	am = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = am
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = am
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = am
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = am
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = am
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = am
	bP = 7
	*(*uint8)(unsafe.Add(a, uint32(af)+2640)) = uint8(bP)
	Fn3723(m, as)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(af)+2688)) = uint8(bP)
	*(*int64)(unsafe.Add(a, uint32(af)+2680)) = cM
	Fn3723(m, as)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(af)+2656)) = uint8(bP)
	*(*int64)(unsafe.Add(a, uint32(af)+2648)) = cM
	Fn3723(m, as)
	a = m.M
	goto c
cX:
	if S != 195 {
		goto gB
	}
	tG = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	fB = tG
gC:
	switch fB&65535 + -100 {
	case 0:
		goto gD
	default:
		goto c
	case 2:
		goto gm
	case 7:
		goto gE
	case 9:
		goto gl
	}
gB:
	tH = int32(*(*uint16)(unsafe.Add(a, uint32(t)+4)))
	fB = tH
	goto gC
gE:
	kU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[486]))) = kU
	Ev = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = Ev
	Ew = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = Ew
	kV = 4683980007465287680
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[487]))) = kV
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = kV
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = kU
	tJ = Fn3787(m, b+1992, b+1976)
	a = m.M
	if tJ != 0 {
		goto o
	}
	goto c
gD:
	kS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[488]))) = kS
	Et = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = Et
	Eu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = Eu
	kT = 4684563848139636736
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[489]))) = kT
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = kT
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = kS
	tI = Fn3787(m, b+1912, b+1896)
	a = m.M
	if tI != 0 {
		goto ae
	}
	goto c
gz:
	tL = int32(*(*uint16)(unsafe.Add(a, uint32(t)+4)))
	fC = tL
	goto gA
gx:
	tO = int32(*(*uint16)(unsafe.Add(a, uint32(t)+4)))
	fD = tO
	goto gy
gv:
	tS = int32(*(*uint16)(unsafe.Add(a, uint32(t)+4)))
	fG = tS
	goto gw
gt:
	tV = int32(*(*uint16)(unsafe.Add(a, uint32(t)+4)))
	fH = tV
	goto gu
gr:
	tY = int32(*(*uint16)(unsafe.Add(a, uint32(t)+4)))
	fK = tY
	goto gs
af:
	EN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = EN
	EO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = EO
	Fn3806(m, b+10000, b+1736, 120576, 1204568)
	a = m.M
	t4 = m.ExcPending
	if t4 != 0 {
		goto a
	}
	lb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = lb
	lc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = lc
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = lc
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = lb
	t5 = Fn3786(m, b+1720, 560, 4)
	a = m.M
	if t5 == 0 {
		goto c
	}
	goto bK
gn:
	if la == 0 {
		goto af
	}
	EL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = EL
	EM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = EM
	t3 = Fn3680(m, b+1752)
	a = m.M
	if t3 != 0 {
		goto bK
	}
	goto af
bL:
	lp = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = lp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = lp
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = oR
	fS = f + fR
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(fS)+2432)))
	dp = *(*float64)(unsafe.Add(a, uint32(fS)+2424))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = base.I64_extend_i32_u(bW) & 255
	if 1 < uint32((bW+-1)&255) {
		goto gF
	}
	oS = float64(0)
	if base.F64_gt(dp, oS)|base.F64_lt(dp, oS) == 1 {
		goto bM
	}
bN:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = 37
	JX = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[490]))) = JX
	lv = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[491]))) = lv
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = lv
	Fd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[490])))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = Fd
	fT = Fn3786(m, b+1576, 137952, 7)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = base.F64_convert_i32_s(fT)
	if fT == 0 {
		goto gG
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = d
	lw = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	JY = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = JY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = lw
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = lw
	Fe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = Fe
	Fn3806(m, b+10000, b+1560, 137920, 1207304)
	a = m.M
	uk = m.ExcPending
	if uk != 0 {
		goto a
	}
	cO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = cO
	Ff = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = Ff
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = d
	fU = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = base.F64_convert_i32_u(fU)
	lx = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = lx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = lx
	fV = f + fU
	dq = *(*float64)(unsafe.Add(a, uint32(fV)+2360))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(fV)+2368)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = base.I64_extend_i32_u(aS)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = dq
	oV = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	if cO != 1 {
		goto gH
	}
	aT = base.B2i32(aS == 1) & base.F64_eq(oV, dq)
ag:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = base.F64_convert_i32_s(aT)
gG:
	cP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = cP
	Fk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = Fk
	if 1 < uint64(cP+-1) {
		goto gI
	}
	oW = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	oX = float64(0)
	if base.F64_gt(oW, oX)|base.F64_lt(oW, oX) == 1 {
		goto bO
	}
ah:
	Fn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = Fn
	Fo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = Fo
	goto k
aI:
	fQ = *(*int32)(unsafe.Add(a, uint32(c)))
	fR = fQ
	oR = base.F64_convert_i32_u(fQ)
	goto bL
c2:
	if bV&255 == 0 {
		fR = bU
		oR = oP
		goto bL
	}
	E3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = E3
	E4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = E4
	uf = Fn3680(m, b+1704)
	a = m.M
	if uf != 0 {
		goto c3
	}
	goto aI
bM:
	cN = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = cN
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	lq = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = lq
	JV = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = JV
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = d
	lr = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	JW = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = JW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = lr
	uh = *(*int32)(unsafe.Add(a, uint32(c)))
	E7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = E7
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = lq
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = lr
	E8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = E8
	Fn375(m, b+7536, uh, b+1624, b+1608)
	a = m.M
	ui = m.ExcPending
	if ui != 0 {
		goto a
	}
	ls = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	if 1 < uint64(ls+-1) {
		goto gJ
	}
	oT = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	oU = float64(0)
	if base.F64_gt(oT, oU)|base.F64_lt(oT, oU) == 1 {
		goto bP
	}
ai:
	Fb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = Fb
	Fc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = Fc
	goto k
gF:
	if bW&255 == 0 {
		goto bN
	}
	E5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = E5
	E6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = E6
	ug = Fn3680(m, b+1640)
	a = m.M
	if ug == 0 {
		goto bN
	}
	goto bM
bP:
	lt = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = lt
	lu = 4684659505651253248
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = lu
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = lu
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = lt
	goto ai
gJ:
	if ls == 0 {
		goto ai
	}
	E9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = E9
	Fa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = Fa
	uj = Fn3680(m, b+1592)
	a = m.M
	if uj == 0 {
		goto ai
	}
	goto bP
gH:
	fW = base.I32_wrap_i64(cO)
	if fW&-129 != 67 {
		goto gK
	}
	if aS&127 == 67 {
		Fg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
		*(*int64)(unsafe.Add(a, uint32(b)+1552)) = Fg
		Fh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
		*(*int64)(unsafe.Add(a, uint32(b)+1544)) = Fh
		Fi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
		*(*int64)(unsafe.Add(a, uint32(b)+1528)) = Fi
		Fj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
		*(*int64)(unsafe.Add(a, uint32(b)+1536)) = Fj
		ul = Fn3787(m, b+1544, b+1528)
		a = m.M
		aT = ul
		goto ag
	}
gK:
	if fW != aS {
		aT = 0
		goto ag
	}
	aT = base.B2i32(base.I32_trunc_sat_f64_u(oV) == base.I32_trunc_sat_f64_u(dq))
	goto ag
bO:
	ly = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = ly
	lz = 4684658681017532416
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = lz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = lz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ly
	goto ah
gI:
	if cP == 0 {
		goto ah
	}
	Fl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = Fl
	Fm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = Fm
	um = Fn3680(m, b+1512)
	a = m.M
	if um == 0 {
		goto ah
	}
	goto bO
c6:
	lB = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = lB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = lB
	goto k
c5:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = 4684659505651253248
	goto k
c4:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = 4684658681017532416
	goto k
gL:
	Fn3694(m, 42, 85048)
	a = m.M
	vu = m.ExcPending
	if vu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	lC = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = lC
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = lC
	fX = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = base.F64_convert_i32_u(fX)
	fY = f + fX
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(fY)+2464)))
	J0 = *(*float64)(unsafe.Add(a, uint32(fY)+2456))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = J0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = base.I64_extend_i32_u(bX) & 255
	if 1 < uint32((bX+-1)&255) {
		goto gM
	}
	o0 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	o1 = float64(0)
	if base.F64_gt(o0, o1)|base.F64_lt(o0, o1) == 1 {
		goto bQ
	}
aj:
	cR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = cR
	FA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = FA
	if 1 < uint64(cR+-1) {
		goto gN
	}
	o3 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	o4 = float64(0)
	if base.F64_gt(o3, o4)|base.F64_lt(o3, o4) == 1 {
		goto bR
	}
ak:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = d
	uE = *(*int32)(unsafe.Add(a, uint32(c)))
	FZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = FZ
	F0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = F0
	F1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = F1
	F2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = F2
	Fn387(m, b+7504, uE, b+1288, b+1272)
	a = m.M
	uF = m.ExcPending
	if uF != 0 {
		goto a
	}
	uG = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	if uG != 72 {
		goto gO
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = 1
	J8 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	uH = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(J8))))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = base.F64_convert_i32_u(uH)
gP:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = 0
	lR = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = lR
	F7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	if F7 != lR {
		goto gQ
	}
	J9 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = 2
	o8 = float64(0)
	f9 = base.F64_gt(J9, o8)
	if f9 != 0 {
		goto gR
	}
	o9 = o8
gS:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = o9
	if f9 != 0 {
		goto bS
	}
	goto l
c7:
	if cQ == 0 {
		goto l
	}
	Fv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = Fv
	Fw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = Fw
	uq = Fn3680(m, b+1496)
	a = m.M
	if uq == 0 {
		goto l
	}
	goto aJ
bQ:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = d
	lD = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	J1 = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = J1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = lD
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = lD
	Fz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = Fz
	Fn3806(m, b+10000, b+1464, 138024, 1207376)
	a = m.M
	us = m.ExcPending
	if us != 0 {
		goto a
	}
	lE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = lE
	lF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = lF
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = lF
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = lE
	ut = Fn3786(m, b+1448, 157776, 2)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = 2
	if ut != 0 {
		goto gT
	}
	o2 = float64(1)
gU:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = o2
	goto aj
gM:
	if bX&255 == 0 {
		goto aj
	}
	Fx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = Fx
	Fy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = Fy
	ur = Fn3680(m, b+1480)
	a = m.M
	if ur == 0 {
		goto aj
	}
	goto bQ
gT:
	o2 = float64(0)
	goto gU
bR:
	lG = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = lG
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = lG
	fZ = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = base.F64_convert_i32_u(fZ)
	f0 = f + fZ
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(f0)+2432)))
	dr = *(*float64)(unsafe.Add(a, uint32(f0)+2424))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = base.I64_extend_i32_u(bY) & 255
	if 1 < uint32((bY+-1)&255) {
		goto gV
	}
	o5 = float64(0)
	if base.F64_gt(dr, o5)|base.F64_lt(dr, o5) != 1 {
		goto al
	}
bT:
	FH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = FH
	FI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = FI
	f1 = Fn3786(m, b+1320, 157728, 16)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = base.F64_convert_i32_s(f1)
	if f1 == 0 {
		goto gW
	}
	lH = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = lH
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = lH
	f2 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = base.F64_convert_i32_u(f2)
	f3 = f + f2
	FJ = int64(*(*uint8)(unsafe.Add(a, uint32(f3)+2432)))
	J2 = *(*float64)(unsafe.Add(a, uint32(f3)+2424))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = J2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = FJ
gW:
	cS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = cS
	FK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = FK
	if 1 < uint64(cS+-1) {
		goto gX
	}
	o6 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	o7 = float64(0)
	if base.F64_gt(o6, o7)|base.F64_lt(o6, o7) == 1 {
		goto bU
	}
am:
	FP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = FP
	FQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = FQ
gY:
	FX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = FX
	FY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = FY
	goto ak
gN:
	if cR == 0 {
		goto ak
	}
	FB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = FB
	FC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = FC
	uu = Fn3680(m, b+1432)
	a = m.M
	if uu == 0 {
		goto ak
	}
	goto bR
gZ:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = d
	bZ = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = base.F64_convert_i32_u(bZ)
	f4 = f + bZ
	J3 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[146])))
	*(*float64)(unsafe.Add(a, uint32(f4)+2264)) = J3
	lI = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = lI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = lI
	lJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147])))
	*(*uint8)(unsafe.Add(a, uint32(f4)+2272)) = uint8(lJ)
	if uint32(base.I32_wrap_i64(lJ)) < 3 {
		goto g0
	}
	Fn3723(m, bZ)
	a = m.M
g0:
	cT = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = cT
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = cT
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = d
	b0 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = base.F64_convert_i32_u(b0)
	aU = f + b0
	J4 = *(*float64)(unsafe.Add(a, uint32(aU)+2264))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[492]))) = J4
	lK = 4659149736375222272
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[493]))) = lK
	lL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[494]))) = lL
	lM = int64(*(*uint8)(unsafe.Add(a, uint32(aU)+2272)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[495]))) = lM
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = lM
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = lK
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = lL
	FR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[492])))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = FR
	Fn1878(m, b+10000, b+1384, b+1368)
	a = m.M
	uA = m.ExcPending
	if uA != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = d
	J5 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	f5 = *(*int32)(unsafe.Add(a, uint32(c)))
	f6 = f + f5
	FS = int64(*(*uint8)(unsafe.Add(a, uint32(f6)+2272)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = FS
	J6 = *(*float64)(unsafe.Add(a, uint32(f6)+2264))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = J6
	if base.F64_eq(J5, float64(0)) != 0 {
		goto g1
	}
	FT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = FT
	FU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = FU
	Fn3806(m, b+10000, b+1336, 3152, 1207592)
	a = m.M
	uB = m.ExcPending
	if uB != 0 {
		goto a
	}
g2:
	lN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	J7 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = base.F64_convert_i32_u(f5)
	*(*float64)(unsafe.Add(a, uint32(aU)+2248)) = J7
	lO = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = lO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = lO
	*(*uint8)(unsafe.Add(a, uint32(aU)+2256)) = uint8(lN)
	if uint32(base.I32_wrap_i64(lN)) < 3 {
		goto g3
	}
	Fn3723(m, b0)
	a = m.M
g3:
	lP = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = lP
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = lP
	f7 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = base.F64_convert_i32_u(f7)
	f8 = f + f7
	uD = 2
	*(*uint8)(unsafe.Add(a, uint32(f8)+2432)) = uint8(uD)
	lQ = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(f8)+2424)) = lQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = lQ
	goto gY
al:
	FF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = FF
	FG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = FG
	uw = Fn3786(m, b+1400, 157704, 18)
	a = m.M
	if uw != 0 {
		goto gZ
	}
	goto bT
gV:
	if bY&255 == 0 {
		goto al
	}
	FD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = FD
	FE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = FE
	uv = Fn3680(m, b+1416)
	a = m.M
	if uv != 0 {
		goto bT
	}
	goto al
bU:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = d
	uy = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn1098(m, b+7472, uy)
	a = m.M
	uz = m.ExcPending
	if uz != 0 {
		goto a
	}
	FN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = FN
	FO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = FO
	goto am
gX:
	if cS == 0 {
		goto am
	}
	FL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = FL
	FM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = FM
	ux = Fn3680(m, b+1304)
	a = m.M
	if ux == 0 {
		goto am
	}
	goto bU
g1:
	FV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = FV
	FW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = FW
	Fn3806(m, b+10000, b+1352, 149608, 1207664)
	a = m.M
	uC = m.ExcPending
	if uC != 0 {
		goto a
	}
	goto g2
gO:
	F3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = F3
	F4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = F4
	Fn2465(m, b+10000, b+1256)
	a = m.M
	uI = m.ExcPending
	if uI != 0 {
		goto a
	}
	F5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = F5
	F6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = F6
	goto gP
bS:
	cU = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = cU
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = cU
	gb = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = base.F64_convert_i32_u(gb)
	gc = f + gb
	lS = int64(*(*uint8)(unsafe.Add(a, uint32(gc)+uint32(_consts[496]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = lS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = cU
	Ka = *(*float64)(unsafe.Add(a, uint32(gc)+uint32(_consts[497])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = Ka
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = d
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	z = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = z
	lT = base.I64_extend_i32_u(gd)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = lT
	G = *(*float64)(unsafe.Add(a, uint32(c)+24))
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = lS
	Gc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = Gc
	b1 = b + 1208
	uK = m.G0
	q = uK - 48
	m.G0 = q
	gf = *(*int32)(unsafe.Add(a, uint32(b1)+8))
	if gf == 6 {
		goto g4
	}
	if gf != 33 {
		goto g5
	}
	uL = 0
	gg = *(*int32)(unsafe.Add(a, _consts[0]))
	Kb = *(*float64)(unsafe.Add(a, uint32(b1)))
	b2 = gg + base.I32_trunc_sat_f64_u(Kb)
	uM = *(*int32)(unsafe.Add(a, uint32(b2)))
	if uM == uL {
		goto g6
	}
	uN = *(*int32)(unsafe.Add(a, uint32(b2)+8))
	if uN != 0 {
		goto g7
	}
g6:
	lU = 0
	*(*int64)(unsafe.Add(a, uint32(q)+40)) = lU
	*(*int64)(unsafe.Add(a, uint32(q)+32)) = lU
x:
	lW = *(*int64)(unsafe.Add(a, uint32(q)+40))
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = lW
	lX = *(*int64)(unsafe.Add(a, uint32(q)+32))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = lX
	*(*int64)(unsafe.Add(a, uint32(q))) = lX
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = lW
	Fn1891(m, b+6312, q)
	a = m.M
bV:
	m.G0 = q + 48
	lY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[498])))
	if 1 < uint64(lY+-1) {
		goto g8
	}
	pb = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[499])))
	pc = float64(0)
	if base.F64_gt(pb, pc)|base.F64_lt(pb, pc) == 1 {
		goto bW
	}
	goto N
gQ:
	F8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = F8
	F9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = F9
	Ga = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = Ga
	Gb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = Gb
	ga = Fn3800(m, b+1240, b+1224)
	a = m.M
	uJ = m.ExcPending
	if uJ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = 2
	if ga == -1 {
		goto g9
	}
	pa = float64(0)
ha:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = pa
	if ga != -1 {
		goto l
	}
	goto bS
gR:
	o9 = float64(1)
	goto gS
g9:
	pa = float64(1)
	goto ha
g4:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[498]))) = 2
	uP = *(*int32)(unsafe.Add(a, _consts[0]))
	Kc = *(*float64)(unsafe.Add(a, uint32(b1)))
	uQ = *(*int32)(unsafe.Add(a, uint32(uP+base.I32_trunc_sat_f64_u(Kc))))
	uR = int32(*(*uint8)(unsafe.Add(a, uint32(uQ)+uint32(_consts[331]))))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[499]))) = base.F64_convert_i32_u(int32(uint32(uR)>>4) & 1)
	goto bV
g5:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[498]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[499]))) = 0
	goto bV
g7:
	uO = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	X = *(*int64)(unsafe.Add(a, uint32(gg+uO)))
	if X == 0 {
		lV = 0
		*(*int64)(unsafe.Add(a, uint32(q)+40)) = lV
		*(*int64)(unsafe.Add(a, uint32(q)+32)) = lV
		goto x
	}
	if !(18444492273895866367 < uint64(X)) {
		*(*int64)(unsafe.Add(a, uint32(q)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(q)+32)) = X
		goto x
	}
	if X&4398046511104 != 0 {
		Fn3675(m, q+32, X)
		a = m.M
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(q)+40)) = int64(uint64(X)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(q)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(X))
	goto x
bW:
	Fn1511(m, b+7392, 4)
	a = m.M
	Gf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = Gf
	Gg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = Gg
	Fn3806(m, b+7376, b+1176, 376, 1207736)
	a = m.M
	uT = m.ExcPending
	if uT != 0 {
		goto a
	}
	Gh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = Gh
	Gi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = Gi
	Gj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = Gj
	Gk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = Gk
	Fn1786(m, b+10000, b+1160, b+1144)
	a = m.M
	uU = m.ExcPending
	if uU != 0 {
		goto a
	}
	H = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	lZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	l4 = lZ + -1
	if 3 < uint64(l4) {
		goto an
	}
	switch base.I32_wrap_i64(l4) {
	default:
	case 1, 2:
		goto an
	case 3:
		goto hb
	}
	l5 = base.I64_reinterpret_f64(H)
	if 18444492273895866367 < uint64(l5) {
		goto hc
	}
	l6 = l5
hd:
	cV = l6
bX:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[500]))) = cV
	switch gd + -1 {
	case 0:
		goto he
	default:
	case 3:
		goto hf
	}
hg:
	cW = lT<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(z)) | -2251799813685248
bY:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[501]))) = -2190227162529792
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = cW
	switch ge + -1 {
	case 0:
		goto hh
	default:
	case 3:
		goto hi
	}
hj:
	cX = base.I64_extend_i32_u(ge)<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(G)) | -2251799813685248
bZ:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = cX
	I = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[146])))
	me = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147])))
	mf = me + -1
	if 3 < uint64(mf) {
		goto ao
	}
	switch base.I32_wrap_i64(mf) {
	default:
	case 1, 2:
		goto ao
	case 3:
		goto hk
	}
	mg = base.I64_reinterpret_f64(I)
	if 18444492273895866367 < uint64(mg) {
		goto hl
	}
	mh = mg
hm:
	cY = mh
b0:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = cY
	mj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = mj
	mk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = mk
	Gl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = Gl
	Gm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = Gm
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = mj
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = mk
	Fn2513(m, b+7440, b+1128, b+1112, b+1096, 5, b+6272)
	a = m.M
	u3 = m.ExcPending
	if u3 != 0 {
		goto a
	}
	u4 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	if u4 != 72 {
		goto hn
	}
	Kd = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	u5 = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(Kd))+12))
	if u5 == 0 {
		goto ho
	}
	ml = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = ml
	mm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = mm
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = mm
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ml
	Fn3806(m, b+7328, b+984, 88560, 1207808)
	a = m.M
	u6 = m.ExcPending
	if u6 != 0 {
		goto a
	}
	Gn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = Gn
	Go = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = Go
	Gp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = Gp
	Gq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = Gq
	Ke = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	Gr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	gu = 2
	Fn1511(m, b+7280, gu)
	a = m.M
	Kf = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	ag = f + base.I32_trunc_sat_f64_u(Kf)
	*(*uint8)(unsafe.Add(a, uint32(ag)+16)) = uint8(Gr)
	Gs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75])))
	*(*uint8)(unsafe.Add(a, uint32(ag)+17)) = uint8(Gs)
	*(*float64)(unsafe.Add(a, uint32(ag)+24)) = Ke
	Kg = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
	*(*float64)(unsafe.Add(a, uint32(ag)+32)) = Kg
	*(*uint16)(unsafe.Add(a, uint32(ag))) = uint16(gu)
	gv = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[505])))
	if gv != 0 {
		goto hp
	}
	u7 = Fn3774(m, 157784)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = base.F64_convert_i32_u(u7)
	mn = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = mn
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = mn
	Gt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = Gt
	Gu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = Gu
	Gv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[506])))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = Gv
	Fn2020(m, b+10000, b+968, 1066184, b+952)
	a = m.M
	u8 = m.ExcPending
	if u8 != 0 {
		goto a
	}
hq:
	Gw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = Gw
	Gx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = Gx
	Gy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = Gy
	Gz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = Gz
	GA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = GA
	GB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = GB
	Fn2464(m, b+10000, b+936, b+920, b+904)
	a = m.M
	u9 = m.ExcPending
	if u9 != 0 {
		goto a
	}
hr:
	Kk = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	GQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = GQ
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = Kk
hs:
	mt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	if 1 < uint64(mt+-1) {
		goto ht
	}
	pd = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	pe = float64(0)
	if base.F64_gt(pd, pe)|base.F64_lt(pd, pe) == 1 {
		goto b1
	}
b2:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = d
	mu = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	Kq = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = Kq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = mu
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = mu
	Hd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = Hd
	Fn376(m, b+7472, b+760)
	a = m.M
	vo = m.ExcPending
	if vo != 0 {
		goto a
	}
	vp = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	if vp == 7 {
		goto hu
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = 4607182418800017408
hv:
	vq = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	if vq == 0 {
		goto gL
	}
	He = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = He
	Hf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = Hf
	Hg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = Hg
	Hh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = Hh
	Fn1559(m, b+10000, b+744, 101320, b+728, 1208168, 1)
	a = m.M
	vr = m.ExcPending
	if vr != 0 {
		goto a
	}
	mw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = mw
	pf = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = pf
	cZ = mw
	dt = pf
b3:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = cZ
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = dt
	goto l
g8:
	if lY == 0 {
		goto N
	}
	Gd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[498])))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = Gd
	Ge = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[499])))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = Ge
	uS = Fn3680(m, b+1192)
	a = m.M
	if uS == 0 {
		goto N
	}
	goto bW
an:
	cV = lZ<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(H)) | -2251799813685248
	goto bX
hb:
	if base.F64_ge(H, float64(0)) == 0 {
		goto hw
	}
	if base.F64_lt(H, float64(4.294967296e+09)) != 0 {
		goto an
	}
hw:
	if base.F64_ge(H, float64(2.251799813685248e+15)) == 0 {
		goto b4
	}
	if base.F64_lt(H, float64(2.251804108652544e+15)) == 0 {
		goto b4
	}
	gj = base.I32_trunc_sat_f64_u(base.F64_add(H, float64(-2.251799813685248e+15)))
hx:
	cV = base.I64_extend_i32_u(gj) | -2212217395085312
	goto bX
hc:
	l6 = 9221120237041090560
	goto hd
b4:
	uV = 0
	gh = Fn3674(m, uV, 4)
	a = m.M
	uW = *(*int32)(unsafe.Add(a, _consts[0]))
	b3 = gh + uW
	l7 = base.I64_trunc_sat_f64_u(base.F64_abs(H))
	*(*int64)(unsafe.Add(a, uint32(b3)+8)) = l7
	*(*int32)(unsafe.Add(a, uint32(b3))) = base.F64_lt(H, float64(0))
	if uint64(l7) < 4294967296 {
		goto hy
	}
	gi = 2
hz:
	*(*int32)(unsafe.Add(a, uint32(b3)+4)) = gi
	gj = gh
	goto hx
hy:
	gi = 1
	goto hz
hf:
	if base.F64_ge(z, float64(0)) == 0 {
		goto hA
	}
	if base.F64_lt(z, float64(4.294967296e+09)) != 0 {
		goto hg
	}
hA:
	if base.F64_ge(z, float64(2.251799813685248e+15)) == 0 {
		goto b5
	}
	if base.F64_lt(z, float64(2.251804108652544e+15)) == 0 {
		goto b5
	}
	gm = base.I32_trunc_sat_f64_u(base.F64_add(z, float64(-2.251799813685248e+15)))
hB:
	cW = base.I64_extend_i32_u(gm) | -2212217395085312
	goto bY
he:
	l8 = base.I64_reinterpret_f64(z)
	if 18444492273895866367 < uint64(l8) {
		goto hC
	}
	l9 = l8
hD:
	cW = l9
	goto bY
hC:
	l9 = 9221120237041090560
	goto hD
b5:
	uX = 0
	gk = Fn3674(m, uX, 4)
	a = m.M
	uY = *(*int32)(unsafe.Add(a, _consts[0]))
	b4 = gk + uY
	ma = base.I64_trunc_sat_f64_u(base.F64_abs(z))
	*(*int64)(unsafe.Add(a, uint32(b4)+8)) = ma
	*(*int32)(unsafe.Add(a, uint32(b4))) = base.F64_lt(z, float64(0))
	if uint64(ma) < 4294967296 {
		goto hE
	}
	gl = 2
hF:
	*(*int32)(unsafe.Add(a, uint32(b4)+4)) = gl
	gm = gk
	goto hB
hE:
	gl = 1
	goto hF
hi:
	if base.F64_ge(G, float64(0)) == 0 {
		goto hG
	}
	if base.F64_lt(G, float64(4.294967296e+09)) != 0 {
		goto hj
	}
hG:
	if base.F64_ge(G, float64(2.251799813685248e+15)) == 0 {
		goto b6
	}
	if base.F64_lt(G, float64(2.251804108652544e+15)) == 0 {
		goto b6
	}
	gq = base.I32_trunc_sat_f64_u(base.F64_add(G, float64(-2.251799813685248e+15)))
hH:
	cX = base.I64_extend_i32_u(gq) | -2212217395085312
	goto bZ
hh:
	mb = base.I64_reinterpret_f64(G)
	if 18444492273895866367 < uint64(mb) {
		goto hI
	}
	mc = mb
hJ:
	cX = mc
	goto bZ
hI:
	mc = 9221120237041090560
	goto hJ
b6:
	uZ = 0
	gn = Fn3674(m, uZ, 4)
	a = m.M
	u0 = *(*int32)(unsafe.Add(a, _consts[0]))
	b5 = gn + u0
	md = base.I64_trunc_sat_f64_u(base.F64_abs(G))
	*(*int64)(unsafe.Add(a, uint32(b5)+8)) = md
	*(*int32)(unsafe.Add(a, uint32(b5))) = base.F64_lt(G, float64(0))
	if uint64(md) < 4294967296 {
		goto hK
	}
	gp = 2
hL:
	*(*int32)(unsafe.Add(a, uint32(b5)+4)) = gp
	gq = gn
	goto hH
hK:
	gp = 1
	goto hL
ao:
	cY = me<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(I)) | -2251799813685248
	goto b0
hk:
	if base.F64_ge(I, float64(0)) == 0 {
		goto hM
	}
	if base.F64_lt(I, float64(4.294967296e+09)) != 0 {
		goto ao
	}
hM:
	if base.F64_ge(I, float64(2.251799813685248e+15)) == 0 {
		goto b7
	}
	if base.F64_lt(I, float64(2.251804108652544e+15)) == 0 {
		goto b7
	}
	gt = base.I32_trunc_sat_f64_u(base.F64_add(I, float64(-2.251799813685248e+15)))
hN:
	cY = base.I64_extend_i32_u(gt) | -2212217395085312
	goto b0
hl:
	mh = 9221120237041090560
	goto hm
b7:
	u1 = 0
	gr = Fn3674(m, u1, 4)
	a = m.M
	u2 = *(*int32)(unsafe.Add(a, _consts[0]))
	b6 = gr + u2
	mi = base.I64_trunc_sat_f64_u(base.F64_abs(I))
	*(*int64)(unsafe.Add(a, uint32(b6)+8)) = mi
	*(*int32)(unsafe.Add(a, uint32(b6))) = base.F64_lt(I, float64(0))
	if uint64(mi) < 4294967296 {
		goto hO
	}
	gs = 2
hP:
	*(*int32)(unsafe.Add(a, uint32(b6)+4)) = gs
	gt = gr
	goto hN
hO:
	gs = 1
	goto hP
hn:
	mq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = mq
	mr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = mr
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = mr
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = mq
	Fn3806(m, b+10000, b+1080, 88560, 1676672)
	a = m.M
	vg = m.ExcPending
	if vg != 0 {
		goto a
	}
	GR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = GR
	Kl = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = Kl
	GS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = GS
	GT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = GT
	Km = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	GU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	gC = 2
	Fn1511(m, b+7264, gC)
	a = m.M
	Kn = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	ai = f + base.I32_trunc_sat_f64_u(Kn)
	Ko = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*float64)(unsafe.Add(a, uint32(ai)+24)) = Ko
	GV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*uint8)(unsafe.Add(a, uint32(ai)+16)) = uint8(GV)
	*(*uint8)(unsafe.Add(a, uint32(ai)+17)) = uint8(GU)
	*(*float64)(unsafe.Add(a, uint32(ai)+32)) = Km
	*(*uint16)(unsafe.Add(a, uint32(ai))) = uint16(gC)
	gD = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[508])))
	if gD != 0 {
		goto hQ
	}
	vh = Fn3774(m, 229368)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = base.F64_convert_i32_u(vh)
	ms = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = ms
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ms
	GW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = GW
	GX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = GX
	GY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[509])))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = GY
	Fn2020(m, b+10000, b+1064, 1207880, b+1048)
	a = m.M
	vi = m.ExcPending
	if vi != 0 {
		goto a
	}
hR:
	GZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = GZ
	G1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = G1
	G2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = G2
	G3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = G3
	G4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = G4
	G5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = G5
	Fn2464(m, b+7360, b+1032, b+1016, b+1000)
	a = m.M
	vj = m.ExcPending
	if vj != 0 {
		goto a
	}
	goto hs
ho:
	GC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = GC
	GD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = GD
	GE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = GE
	GF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = GF
	gw = 2
	Fn1511(m, b+7312, gw)
	a = m.M
	Kh = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	ah = f + base.I32_trunc_sat_f64_u(Kh)
	Ki = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*float64)(unsafe.Add(a, uint32(ah)+24)) = Ki
	GG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*uint8)(unsafe.Add(a, uint32(ah)+16)) = uint8(GG)
	Kj = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	*(*float64)(unsafe.Add(a, uint32(ah)+32)) = Kj
	GH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*uint8)(unsafe.Add(a, uint32(ah)+17)) = uint8(GH)
	*(*uint16)(unsafe.Add(a, uint32(ah))) = uint16(gw)
	gx = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[511])))
	if gx != 0 {
		goto hS
	}
	va = Fn3774(m, 157816)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[512]))) = base.F64_convert_i32_u(va)
	mo = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[513]))) = mo
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = mo
	GI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = GI
	GJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = GJ
	GK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[512])))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = GK
	Fn2020(m, b+10000, b+888, 1066256, b+872)
	a = m.M
	vb = m.ExcPending
	if vb != 0 {
		goto a
	}
hT:
	gy = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	gz = 72
	gA = int32(*(*uint16)(unsafe.Add(a, uint32(gy<<1)+uint32(_consts[88]))))
	b7 = gy * 12
	aV = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[89])))
	vc = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[90])))
	if uint32(vc) <= uint32(aV) {
		goto hU
	}
	*(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[89]))) = aV + gA
	vd = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*uint8)(unsafe.Add(a, uint32(vd+int32(uint32(aV)>>4)))) = uint8(gz)
	at = aV
hV:
	aW = f + at
	*(*int64)(unsafe.Add(a, uint32(aW)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = at + 16
	gB = 0
	*(*int32)(unsafe.Add(a, uint32(aW))) = gB
	GL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = GL
	GM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = GM
	Fn3768(m, at, gB, b+856)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aW))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[514]))) = base.F64_convert_i32_u(at)
	mp = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[515]))) = mp
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = mp
	GN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = GN
	GO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = GO
	GP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[514])))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = GP
	Fn1774(m, b+10000, b+840, b+824)
	a = m.M
	vf = m.ExcPending
	if vf != 0 {
		goto a
	}
	goto hr
hp:
	*(*uint16)(unsafe.Add(a, uint32(ag)+6)) = uint16(gv)
	goto hq
hS:
	*(*uint16)(unsafe.Add(a, uint32(ah)+6)) = uint16(gx)
	goto hT
hU:
	ve = Fn3696(m, gA, gz)
	a = m.M
	at = ve
	goto hV
hQ:
	*(*uint16)(unsafe.Add(a, uint32(ai)+6)) = uint16(gD)
	goto hR
b1:
	vl = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	if vl == 0 {
		goto hW
	}
	G8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = G8
	G9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = G9
	Ha = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = Ha
	Hb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = Hb
	Fn1559(m, b+7344, b+792, 101320, b+776, 1207952, 1)
	a = m.M
	vm = m.ExcPending
	if vm != 0 {
		goto a
	}
	Kp = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	Hc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	cZ = Hc
	dt = Kp
	goto b3
ht:
	if mt == 0 {
		goto b2
	}
	G6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = G6
	G7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = G7
	vk = Fn3680(m, b+808)
	a = m.M
	if vk == 0 {
		goto b2
	}
	goto b1
hW:
	Fn3694(m, 42, 85048)
	a = m.M
	vn = m.ExcPending
	if vn != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
hu:
	mv = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = mv
	Kr = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	gE = base.I32_trunc_sat_f64_u(Kr)
	if gE != 0 {
		goto hX
	}
	ds = float64(0)
hY:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = ds
	if gE == 0 {
		cZ = mv
		dt = ds
		goto b3
	}
	goto hv
hX:
	ds = float64(1)
	goto hY
aK:
	c0 = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = c0
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = d
	my = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = my
	Ks = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = Ks
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	mz = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	Kt = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = Kt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = mz
	Hk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = Hk
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = my
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = mz
	Hl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = Hl
	Fn377(m, b+7808, gH, b+696, b+680)
	a = m.M
	vt = m.ExcPending
	if vt != 0 {
		goto a
	}
	goto c9
c8:
	if b8&255 == 0 {
		b9 = au
		goto aL
	}
	Hi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = Hi
	Hj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = Hj
	vs = Fn3680(m, b+712)
	a = m.M
	gG = *(*int32)(unsafe.Add(a, uint32(c)))
	if vs == 0 {
		b9 = gG
		goto aL
	}
	gH = gG
	goto aK
aM:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = d
	mC = 4684663903697764352
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[516]))) = mC
	mD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[517]))) = mD
	vx = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = mD
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = mC
	Ht = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = Ht
	Hu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = Hu
	Fn387(m, b+7440, vx, b+616, b+600)
	a = m.M
	vy = m.ExcPending
	if vy != 0 {
		goto a
	}
	mE = int64(*(*uint32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))))
	if mE != 72 {
		goto hZ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = 1
	Kw = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	vz = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(Kw))))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = base.F64_convert_i32_u(vz)
h0:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = 0
	mF = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = mF
	Hz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	if Hz != mF {
		goto h1
	}
	Kx = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = 2
	pj = float64(0)
	gI = base.F64_gt(Kx, pj)
	if gI != 0 {
		goto h2
	}
	pk = pj
h3:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = pk
	if gI != 0 {
		goto b8
	}
	goto m
da:
	if c2 == 0 {
		goto m
	}
	Hr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = Hr
	Hs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = Hs
	vw = Fn3680(m, b+632)
	a = m.M
	if vw == 0 {
		goto m
	}
	goto aM
hZ:
	Hv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = Hv
	Hw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = Hw
	Fn2465(m, b+10000, b+584)
	a = m.M
	vA = m.ExcPending
	if vA != 0 {
		goto a
	}
	Hx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = Hx
	Hy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = Hy
	goto h0
b8:
	c3 = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = c3
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = c3
	gK = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = base.F64_convert_i32_u(gK)
	gL = f + gK
	mG = int64(*(*uint8)(unsafe.Add(a, uint32(gL)+uint32(_consts[518]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = mG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = c3
	Ky = *(*float64)(unsafe.Add(a, uint32(gL)+uint32(_consts[519])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = Ky
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = d
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	A = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = A
	HE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = HE
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = mG
	mH = base.I64_extend_i32_u(gM)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = mH
	ca = b + 536
	vC = m.G0
	r = vC - 48
	m.G0 = r
	gN = *(*int32)(unsafe.Add(a, uint32(ca)+8))
	if gN == 6 {
		goto h4
	}
	if gN != 33 {
		goto h5
	}
	vD = 0
	gO = *(*int32)(unsafe.Add(a, _consts[0]))
	Kz = *(*float64)(unsafe.Add(a, uint32(ca)))
	cb = gO + base.I32_trunc_sat_f64_u(Kz)
	vE = *(*int32)(unsafe.Add(a, uint32(cb)))
	if vE == vD {
		goto h6
	}
	vF = *(*int32)(unsafe.Add(a, uint32(cb)+8))
	if vF != 0 {
		goto h7
	}
h6:
	mI = 0
	*(*int64)(unsafe.Add(a, uint32(r)+40)) = mI
	*(*int64)(unsafe.Add(a, uint32(r)+32)) = mI
y:
	mK = *(*int64)(unsafe.Add(a, uint32(r)+40))
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = mK
	mL = *(*int64)(unsafe.Add(a, uint32(r)+32))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = mL
	*(*int64)(unsafe.Add(a, uint32(r))) = mL
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = mK
	Fn1891(m, b+6176, r)
	a = m.M
b9:
	m.G0 = r + 48
	mM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[520])))
	if 1 < uint64(mM+-1) {
		goto h8
	}
	pm = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[521])))
	pn = float64(0)
	if base.F64_gt(pm, pn)|base.F64_lt(pm, pn) == 1 {
		goto ca
	}
	goto O
h1:
	HA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = HA
	HB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = HB
	HC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = HC
	HD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = HD
	gJ = Fn3800(m, b+568, b+552)
	a = m.M
	vB = m.ExcPending
	if vB != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = 2
	if gJ == -1 {
		goto h9
	}
	pl = float64(0)
ia:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = pl
	if gJ != -1 {
		goto m
	}
	goto b8
h2:
	pk = float64(1)
	goto h3
h9:
	pl = float64(1)
	goto ia
h4:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[520]))) = 2
	vH = *(*int32)(unsafe.Add(a, _consts[0]))
	KA = *(*float64)(unsafe.Add(a, uint32(ca)))
	vI = *(*int32)(unsafe.Add(a, uint32(vH+base.I32_trunc_sat_f64_u(KA))))
	vJ = int32(*(*uint8)(unsafe.Add(a, uint32(vI)+uint32(_consts[331]))))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[521]))) = base.F64_convert_i32_u(int32(uint32(vJ)>>4) & 1)
	goto b9
h5:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[520]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[521]))) = 0
	goto b9
h7:
	vG = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	Y = *(*int64)(unsafe.Add(a, uint32(gO+vG)))
	if Y == 0 {
		mJ = 0
		*(*int64)(unsafe.Add(a, uint32(r)+40)) = mJ
		*(*int64)(unsafe.Add(a, uint32(r)+32)) = mJ
		goto y
	}
	if !(18444492273895866367 < uint64(Y)) {
		*(*int64)(unsafe.Add(a, uint32(r)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(r)+32)) = Y
		goto y
	}
	if Y&4398046511104 != 0 {
		Fn3675(m, r+32, Y)
		a = m.M
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(r)+40)) = int64(uint64(Y)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(r)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(Y))
	goto y
ca:
	Fn1511(m, b+7424, 4)
	a = m.M
	HH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = HH
	HI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = HI
	Fn3806(m, b+7408, b+504, 376, 1209248)
	a = m.M
	vL = m.ExcPending
	if vL != 0 {
		goto a
	}
	HJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = HJ
	HK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = HK
	HL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = HL
	HM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = HM
	Fn1786(m, b+10000, b+488, b+472)
	a = m.M
	vM = m.ExcPending
	if vM != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[522]))) = -2190227162529792
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[523]))) = -536561674199968
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[524]))) = -536561674196832
	switch gM + -1 {
	case 0:
		goto ib
	default:
	case 3:
		goto ic
	}
id:
	c4 = mH<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(A)) | -2251799813685248
cb:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[525]))) = c4
	J = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[146])))
	mQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147])))
	mR = mQ + -1
	if 3 < uint64(mR) {
		goto ap
	}
	switch base.I32_wrap_i64(mR) {
	default:
	case 1, 2:
		goto ap
	case 3:
		goto ie
	}
	mS = base.I64_reinterpret_f64(J)
	if 18444492273895866367 < uint64(mS) {
		goto ig
	}
	mT = mS
ih:
	c5 = mT
cc:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[526]))) = c5
	mV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = mV
	mW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = mW
	HN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = HN
	HO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = HO
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = mV
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = mW
	Fn2513(m, b+7504, b+456, b+440, b+424, 5, b+6136)
	a = m.M
	vR = m.ExcPending
	if vR != 0 {
		goto a
	}
	vS = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	if vS != 72 {
		goto ii
	}
	KB = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	vT = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(KB))+12))
	if vT == 0 {
		goto ij
	}
	mX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = mX
	mY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = mY
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = mY
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = mX
	Fn3806(m, b+10000, b+312, 88560, 1209320)
	a = m.M
	vU = m.ExcPending
	if vU != 0 {
		goto a
	}
	mZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = mZ
	m0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = m0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = m0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = mZ
	HP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = HP
	HQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = HQ
	KC = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	HR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	gV = 2
	Fn1511(m, b+10000, gV)
	a = m.M
	HS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = HS
	HT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = HT
	KD = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	aj = f + base.I32_trunc_sat_f64_u(KD)
	*(*uint8)(unsafe.Add(a, uint32(aj)+16)) = uint8(HR)
	*(*float64)(unsafe.Add(a, uint32(aj)+24)) = KC
	KE = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*float64)(unsafe.Add(a, uint32(aj)+32)) = KE
	HU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*uint8)(unsafe.Add(a, uint32(aj)+17)) = uint8(HU)
	*(*uint16)(unsafe.Add(a, uint32(aj))) = uint16(gV)
	gW = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[527])))
	if gW != 0 {
		goto ik
	}
	vV = Fn3774(m, 157880)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[528]))) = base.F64_convert_i32_u(vV)
	m1 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[529]))) = m1
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = m1
	HV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = HV
	HW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = HW
	HX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[528])))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = HX
	Fn2020(m, b+10000, b+296, 1066328, b+280)
	a = m.M
	vW = m.ExcPending
	if vW != 0 {
		goto a
	}
il:
	HY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = HY
	HZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = HZ
	H0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = H0
	H1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = H1
	H2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = H2
	H3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = H3
	Fn2464(m, b+10000, b+264, b+248, b+232)
	a = m.M
	vX = m.ExcPending
	if vX != 0 {
		goto a
	}
cd:
	v8 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	if v8 == 0 {
		goto ef
	}
	IA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = IA
	IB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = IB
	IC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = IC
	ID = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ID
	Fn1559(m, b+10000, b+136, 101320, b+120, 1209464, 1)
	a = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		goto a
	}
	IE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = IE
	KL = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = KL
	goto m
h8:
	if mM == 0 {
		goto O
	}
	HF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[520])))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = HF
	HG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[521])))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = HG
	vK = Fn3680(m, b+520)
	a = m.M
	if vK == 0 {
		goto O
	}
	goto ca
ic:
	if base.F64_ge(A, float64(0)) == 0 {
		goto im
	}
	if base.F64_lt(A, float64(4.294967296e+09)) != 0 {
		goto id
	}
im:
	if base.F64_ge(A, float64(2.251799813685248e+15)) == 0 {
		goto ce
	}
	if base.F64_lt(A, float64(2.251804108652544e+15)) == 0 {
		goto ce
	}
	gR = base.I32_trunc_sat_f64_u(base.F64_add(A, float64(-2.251799813685248e+15)))
in:
	c4 = base.I64_extend_i32_u(gR) | -2212217395085312
	goto cb
ib:
	mN = base.I64_reinterpret_f64(A)
	if 18444492273895866367 < uint64(mN) {
		goto io
	}
	mO = mN
ip:
	c4 = mO
	goto cb
io:
	mO = 9221120237041090560
	goto ip
ce:
	vN = 0
	gP = Fn3674(m, vN, 4)
	a = m.M
	vO = *(*int32)(unsafe.Add(a, _consts[0]))
	cc = gP + vO
	mP = base.I64_trunc_sat_f64_u(base.F64_abs(A))
	*(*int64)(unsafe.Add(a, uint32(cc)+8)) = mP
	*(*int32)(unsafe.Add(a, uint32(cc))) = base.F64_lt(A, float64(0))
	if uint64(mP) < 4294967296 {
		goto iq
	}
	gQ = 2
ir:
	*(*int32)(unsafe.Add(a, uint32(cc)+4)) = gQ
	gR = gP
	goto in
iq:
	gQ = 1
	goto ir
ap:
	c5 = mQ<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(J)) | -2251799813685248
	goto cc
ie:
	if base.F64_ge(J, float64(0)) == 0 {
		goto is
	}
	if base.F64_lt(J, float64(4.294967296e+09)) != 0 {
		goto ap
	}
is:
	if base.F64_ge(J, float64(2.251799813685248e+15)) == 0 {
		goto cf
	}
	if base.F64_lt(J, float64(2.251804108652544e+15)) == 0 {
		goto cf
	}
	gU = base.I32_trunc_sat_f64_u(base.F64_add(J, float64(-2.251799813685248e+15)))
it:
	c5 = base.I64_extend_i32_u(gU) | -2212217395085312
	goto cc
ig:
	mT = 9221120237041090560
	goto ih
cf:
	vP = 0
	gS = Fn3674(m, vP, 4)
	a = m.M
	vQ = *(*int32)(unsafe.Add(a, _consts[0]))
	cd = gS + vQ
	mU = base.I64_trunc_sat_f64_u(base.F64_abs(J))
	*(*int64)(unsafe.Add(a, uint32(cd)+8)) = mU
	*(*int32)(unsafe.Add(a, uint32(cd))) = base.F64_lt(J, float64(0))
	if uint64(mU) < 4294967296 {
		goto iu
	}
	gT = 2
iv:
	*(*int32)(unsafe.Add(a, uint32(cd)+4)) = gT
	gU = gS
	goto it
iu:
	gT = 1
	goto iv
ii:
	Ik = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = Ik
	Il = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = Il
	Fn3806(m, b+10000, b+408, 88560, 1676744)
	a = m.M
	v4 = m.ExcPending
	if v4 != 0 {
		goto a
	}
	Im = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = Im
	In = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = In
	Io = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = Io
	Ip = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = Ip
	KI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	g3 = 2
	Fn1511(m, b+7248, g3)
	a = m.M
	KJ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	al = f + base.I32_trunc_sat_f64_u(KJ)
	KK = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*float64)(unsafe.Add(a, uint32(al)+24)) = KK
	Iq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*uint8)(unsafe.Add(a, uint32(al)+16)) = uint8(Iq)
	*(*uint8)(unsafe.Add(a, uint32(al)+17)) = uint8(mE)
	*(*float64)(unsafe.Add(a, uint32(al)+32)) = KI
	*(*uint16)(unsafe.Add(a, uint32(al))) = uint16(g3)
	g4 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[530])))
	if g4 != 0 {
		goto iw
	}
	v5 = Fn3774(m, 229400)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[531]))) = base.F64_convert_i32_u(v5)
	m4 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[532]))) = m4
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = m4
	Ir = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = Ir
	Is = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = Is
	It = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[531])))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = It
	Fn2020(m, b+10000, b+392, 1209392, b+376)
	a = m.M
	v6 = m.ExcPending
	if v6 != 0 {
		goto a
	}
ix:
	Iu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = Iu
	Iv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = Iv
	Iw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = Iw
	Ix = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = Ix
	Iy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = Iy
	Iz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = Iz
	Fn2464(m, b+10000, b+360, b+344, b+328)
	a = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		goto a
	}
	goto cd
ij:
	H4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = H4
	H5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = H5
	H6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = H6
	H7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = H7
	gX = 2
	Fn1511(m, b+10000, gX)
	a = m.M
	H8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = H8
	H9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = H9
	KF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	ak = f + base.I32_trunc_sat_f64_u(KF)
	KG = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*float64)(unsafe.Add(a, uint32(ak)+24)) = KG
	Ia = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*uint8)(unsafe.Add(a, uint32(ak)+16)) = uint8(Ia)
	KH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*float64)(unsafe.Add(a, uint32(ak)+32)) = KH
	Ib = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*uint8)(unsafe.Add(a, uint32(ak)+17)) = uint8(Ib)
	*(*uint16)(unsafe.Add(a, uint32(ak))) = uint16(gX)
	gY = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[533])))
	if gY != 0 {
		goto iy
	}
	vY = Fn3774(m, 157912)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[534]))) = base.F64_convert_i32_u(vY)
	m2 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[535]))) = m2
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = m2
	Ic = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Ic
	Id = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = Id
	Ie = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[534])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Ie
	Fn2020(m, b+10000, b+216, 1066400, b+200)
	a = m.M
	vZ = m.ExcPending
	if vZ != 0 {
		goto a
	}
iz:
	gZ = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	g0 = 72
	g1 = int32(*(*uint16)(unsafe.Add(a, uint32(gZ<<1)+uint32(_consts[88]))))
	ce = gZ * 12
	aX = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[89])))
	v0 = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[90])))
	if uint32(v0) <= uint32(aX) {
		goto iA
	}
	*(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[89]))) = aX + g1
	v1 = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*uint8)(unsafe.Add(a, uint32(v1+int32(uint32(aX)>>4)))) = uint8(g0)
	av = aX
iB:
	aY = f + av
	*(*int64)(unsafe.Add(a, uint32(aY)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = av + 16
	g2 = 0
	*(*int32)(unsafe.Add(a, uint32(aY))) = g2
	If = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = If
	Ig = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Ig
	Fn3768(m, av, g2, b+184)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aY))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[536]))) = base.F64_convert_i32_u(av)
	m3 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[537]))) = m3
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = m3
	Ih = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Ih
	Ii = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Ii
	Ij = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[536])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Ij
	Fn1774(m, b+10000, b+168, b+152)
	a = m.M
	v3 = m.ExcPending
	if v3 != 0 {
		goto a
	}
	goto cd
ik:
	*(*uint16)(unsafe.Add(a, uint32(aj)+6)) = uint16(gW)
	goto il
iy:
	*(*uint16)(unsafe.Add(a, uint32(ak)+6)) = uint16(gY)
	goto iz
iA:
	v2 = Fn3696(m, g1, g0)
	a = m.M
	av = v2
	goto iB
iw:
	*(*uint16)(unsafe.Add(a, uint32(al)+6)) = uint16(g4)
	goto ix
db:
	m8 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = m8
	*(*int64)(unsafe.Add(a, uint32(l0))) = m8
	goto dc
}
func Fn2284(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var gT, b, gU, gV, gW, bS, gX, gY, gZ, g0, c, g1, g2, g3, g4, g5 int32
	var bT, bU, h, bV, a2, g6, g7, g8, g9, ha, hb, hc, hd, he, hf, bW int32
	var bX, i, bY, a3, hg, hh, hi, hj, hk, hl, hm, hn, ho, hp, hq, hr int32
	var bZ, b0, j, b1, a4, hs, ht, hu, hv, hw, hx, hy, hz, hA, hB, hC int32
	var hD, b2, b3, a5, aE, hE, hF, hG, hH, ai, hI, b4, aF, b5, hJ, hK int32
	var hL, hM, hN, b6, b7, k, b8, b9, a6, hO, hP, hQ, hR, hS, hT, hU int32
	var hV, hW, hX, ca, cb, l, cc, cd, a7, hY, hZ, h0, h1, h2, h3, h4 int32
	var h5, h6, h7, ce, cf, n, cg, ch, a8, h8, h9, ia, ib, ic, id, ie int32
	var g, ig, ih, ii, ij, ik, il, im, in, io, ip, iq, ir, is, it, iu int32
	var iv, iw, ix, iy, ci, cj, a9, aG, iz, iA, iB, iC, aj, iD, ck, aH int32
	var cl, cm, cn, co, cp, ba, aI, iE, iF, iG, iH, ak, iI, cq, aJ, cr int32
	var cs, iJ, iK, iL, iM, iN, ct, cu, o, cv, bb, iO, iP, iQ, iR, iS int32
	var iT, iU, iV, iW, iX, iY, iZ, i0, i1, cw, cx, p, cy, bc, i2, i3 int32
	var i4, i5, i6, i7, i8, i9, ja, jb, jc, jd, je, jf, jg, jh, cz, cA int32
	var q, cB, cC, bd, ji, jj, jk, jl, jm, jn, jo, jp, jq, jr, js, cD int32
	var cE, be, aK, jt, ju, jv, jw, al, jx, cF, aL, cG, cH, jy, jz, jA int32
	var jB, jC, cI, cJ, r, cK, cL, bf, jD, jE, jF, jG, jH, jI, jJ, jK int32
	var jL, jM, jN, jO, jP, jQ, cM, cN, s, cO, cP, bg, jR, jS, jT, jU int32
	var jV, jW, jX, jY, jZ, j0, j1, cQ, cR, bh, aM, j2, j3, j4, j5, am int32
	var j6, cS, aN, cT, cU, cV, cW, bi, aO, j7, j8, j9, ka, an, kb, cX int32
	var aP, cY, kc, cZ, f, kd, ke, c0, kf, kg, kh, ki, c1, c2, bj, aQ int32
	var kj, kk, kl, km, ao, kn, c3, aR, c4, c5, ko, kp, kq, kr, ks, c6 int32
	var c7, t, c8, c9, bk, kt, ku, kv, kw, kx, ky, kz, kA, kB, kC, da int32
	var db, u, dc, dd, bl, kD, kE, kF, kG, kH, kI, kJ, kK, de, kL, kM int32
	var kN, kO, kP, df, dg, v, dh, di, bm, kQ, kR, kS, kT, kU, kV, kW int32
	var kX, dj, kY, kZ, k0, k1, k2, k3, k4, k5, k6, k7, k8, dk, dl, w int32
	var dm, dn, bn, k9, la, lb, lc, ld, le, lf, do, dp, bo, aS, lg, lh int32
	var li, lj, ap, lk, dq, aT, dr, ds, ll, lm, ln, lo, lp, dt, du, x int32
	var dv, bp, lq, lr, ls, lt, lu, lv, lw, lx, ly, lz, lA, lB, lC, lD int32
	var dw, dx, y, dy, bq, lE, lF, lG, lH, lI, lJ, lK, lL, lM, lN, lO int32
	var lP, lQ, dz, dA, br, aU, lR, lS, lT, lU, Z, dB, lV, aV, lW, lX int32
	var lY, lZ, l2, l3, dC, dD, bs, aW, l4, l5, l6, l7, aq, l8, dE, aX int32
	var dF, dG, dH, dI, dJ, dK, l9, ma, mb, mc, md, me, mf, mg, dL, dM int32
	var z, dN, bt, mh, mi, mj, mk, ml, mm, mn, mo, mp, mq, mr, ms, dO int32
	var dP, A, dQ, bu, mt, mu, mv, mw, mx, my, mz, dR, mA, mB, mC, mD int32
	var mE, dS, dT, bv, aY, mF, mG, mH, mI, ar, mJ, dU, aZ, dV, mK, mL int32
	var mM, mN, mO, dW, dX, B, dY, bw, mP, mQ, mR, mS, mT, mU, mV, mW int32
	var mX, mY, mZ, m0, m1, m2, dZ, d0, C, d1, bx, m3, m4, m5, m6, m7 int32
	var m8, m9, na, nb, nc, nd, ne, d2, d3, by, a0, nf, ng, nh, ni, aa int32
	var d4, nj, a1, nk, nl, nm, nn, no, np, d5, d6, d7, nq, d8, d9, nr int32
	var ns, nt, nu, nv, nw, nx, ny, nz, nA, nB, nC, nD, nE, nF, nG, nH int32
	var nI, nJ, nK, nL, nM, nN, nO, nP, nQ, nR, nS, nT int32
	var d, nU, nV, nW, nX, ea, eb, ec, nY, nZ, n0, n1, n2, n3, ed, ee int64
	var n4, n5, n6, n7, D, n8, n9, oa, ob, oc, od, oe, of, og, oh, oi int64
	var oj, ok, ol, om, on, ef, eg, oo, eh, op, oq, or, os, ot, ou, ov int64
	var bz, ow, E, ox, oy, oz, oA, oB, oC, oD, oE, oF, oG, oH, oI, oJ int64
	var oK, oL, oM, ei, ej, oN, ek, oO, oP, oQ, oR, oS, oT, oU, el, oV int64
	var oW, oX, oY, oZ, F, o0, o1, o2, o3, o4, o5, o6, o7, o8, o9, pa int64
	var pb, pc, pd, pe, pf, pg, ph, em, en, pi, eo, pj, pk, pl, pm, pn int64
	var po, pp, ep, pq, pr, eq, ps, pt, er, es, pu, pv, pw, px, py, et int64
	var pz, pA, pB, bA, pC, pD, pE, pF, pG, eu, G, ev, ew, pH, ex, pI int64
	var pJ, pK, pL, pM, pN, pO, pP, pQ, pR, pS, pT, pU, pV, pW, pX, pY int64
	var pZ, p0, p1, p2, p3, p4, p5, bB, p6, p7, ey, H, ez, eA, p8, eB int64
	var p9, qa, qb, qc, qd, qe, qf, qg, qh, qi, qj, qk, ql, qm, qn, qo int64
	var qp, qq, qr, qs, qt, qu, qv, qw, qx, qy, qz, qA, qB, qC, qD, qE int64
	var qF, eC, I, eD, eE, qG, eF, qH, qI, qJ, qK, qL, qM, qN, qO, qP int64
	var qQ, qR, qS, qT, qU, qV, qW, qX, qY, qZ, q0, q1, q2, q3, q4, q5 int64
	var q6, as, q7, q8, q9, bC, ra, eG, rb, rc, rd, re, rf, rg, rh, ri int64
	var rj, rk, rl, rm, rn, ro, rp, rq, rr, rs, rt, ru, rv, rw, rx, ry int64
	var rz, rA, rB, rC, rD, J, rE, rF, rG, rH, rI, rJ, rK, rL, rM, rN int64
	var rO, rP, rQ, rR, rS, rT, rU, rV, rW, eH, eI, rX, eJ, rY, rZ, r0 int64
	var r1, r2, r3, r4, r5, r6, eK, r7, r8, r9, sa, sb, sc, sd, se, sf int64
	var sg, sh, si, K, sj, sk, sl, sm, sn, so, sp, sq, sr, ss, st, su int64
	var sv, sw, sx, sy, sz, sA, sB, eL, eM, sC, eN, sD, sE, sF, sG, sH int64
	var eO, sI, eP, sJ, sK, sL, sM, sN, sO, sP, sQ, sR, sS, sT, sU, sV int64
	var sW, sX, sY, sZ, s0, s1, s2, s3, s4, s5, eQ, L, eR, eS, s6, eT int64
	var s7, s8, s9, ta, tb, tc, td, te, tf, tg, th, ti, tj, tk, tl, tm int64
	var tn, to, tp, tq, tr, ts, tt, tu, tv, tw, eU, tx, ty, tz, tA, tB int64
	var tC, eV, tD, tE, tF, tG, tH, tI, tJ, tK, tL, tM, tN, tO, tP, tQ int64
	var tR, eW, N, eX, eY, tS, eZ, tT, tU, tV, tW, tX, tY, tZ, t0, t1 int64
	var t2, t3, t4, t5, t6, t7, t8, t9, ua, ub, uc, ud, ue, uf, ug, uh int64
	var ui, uj, uk, e0, ul, um, un, uo, up, uq, ur, us, ut, uu, uv, uw int64
	var ux, uy, e1, O, e2, e3, uz, e4, uA, uB, uC, uD, uE, uF, uG, uH int64
	var uI, uJ, uK, uL, uM, uN, uO, uP, uQ, uR, uS, uT, uU, uV, uW, uX int64
	var e5, uY, e6, uZ, u0, u1, u2, u3, u4, u5, u6, u7, u8, e7, e8, u9 int64
	var va, vb, vc, vd, ve, vf, vg, vh, e9, vi, vj, vk, vl, vm, vn, vo int64
	var vp, vq, fa, fb, vr, vs, vt, vu, vv, vw, vx, vy, vz, vA, vB, vC int64
	var vD, fc, P, fd, fe, vE, ff, vF, vG, vH, vI, vJ, vK, vL, vM, vN int64
	var vO, vP, vQ, vR, vS, vT, vU, vV, vW, vX, vY, vZ, v0, v1, v2, v3 int64
	var v4, bD, v5, v6, fg, Q, fh, fi, v7, fj, v8, v9, wa, wb, wc, wd int64
	var we, wf, wg, wh, wi, wj, wk, wl, wm, wn, wo, wp, wq, wr, ws, wt int64
	var wu, wv, ww, wx, wy, wz, wA, wB, wC, wD, fk, wE, wF, wG, fl, R int64
	var fm, fn, wH, fo, wI, wJ, wK, wL, wM, wN, wO, wP, wQ, wR, wS, wT int64
	var wU, wV, wW, wX, wY, wZ, w0, w1, w2, w3, w4, w5, w6, w7, w8, w9 int64
	var xa, xb, xc, fp, xd, xe, xf, xg, fq, xh, xi, fr, xj, xk, xl, xm int64
	var xn, xo, xp, fs, S, ft, fu, xq, fv, xr, xs, xt, xu, xv, xw, xx int64
	var xy, xz, xA, xB, xC, xD, xE, xF, xG, xH, xI, xJ, xK, xL, xM, xN int64
	var xO, xP, xQ, xR, xS, xT, xU, xV, xW, xX, xY, xZ, x0, x1, x2, x3 int64
	var T, x4, x5, x6, x7, x8, x9, ya, yb, yc, yd, ye, yf, yg, yh, yi int64
	var yj, yk, yl, ym, fw, fx, yn, fy, yo, yp, yq, yr, ys, yt, yu, yv int64
	var yw, fz, yx, yy, yz, yA, yB, yC, yD, yE, yF, yG, yH, yI, yJ, yK int64
	var U, yL, bE, fA, yM, yN, yO, yP, yQ, yR, yS, yT, yU, yV, yW, yX int64
	var yY, yZ, y0, bF, fB, y1, y2, y3, y4, y5, y6, y7, y8, y9, za, fC int64
	var fD, zb, zc, zd, ze, fE, fF, zf, zg, fG, zh, zi, zj, zk, zl, zm int64
	var zn, zo, fH, zp, zq, fI, zr, zs, zt, zu, zv, fJ, zw, zx, zy, zz int64
	var zA, zB, zC, zD, zE, zF, zG, zH, zI, zJ, zK, zL, zM, zN, zO, zP int64
	var V, zQ, zR, zS, zT, zU, zV, zW, zX, zY, zZ, z0, z1, z2, z3, z4 int64
	var z5, z6, z7, z8, fK, fL, z9, fM, Aa, Ab, Ac, Ad, Ae, Af, Ag, bG int64
	var Ah, Ai, Aj, Ak, Al, Am, An, Ao, W, Ap, Aq, Ar, As, At, Au, Av int64
	var Aw, Ax, Ay, Az, AA, AB, AC, AD, AE, AF, AG, AH, fN, fO, AI, fP int64
	var AJ, AK, AL, AM, AN, fQ, AO, AP, AQ, AR, AS, AT, AU, AV, AW, fR int64
	var AX, AY, AZ, A0, A1, A2, A3, A4, A5, A6, A7, A8, A9, Ba, Bb, X int64
	var Bc, Bd, Be, Bf, Bg, Bh, Bi, Bj, Bk, Bl, Bm, Bn, Bo, Bp, Bq, Br int64
	var Bs, Bt, Bu, fS, fT, Bv, fU, Bw, Bx, By, Bz, BA, BB, BC, BD, BE int64
	var fV, BF, BG, BH, BI, BJ, BK, BL, BM, BN, BO, BP, BQ, BR, BS, Y int64
	var BT, bH, fW, BU, BV, BW, BX, BY, BZ, B0, B1, B2, B3, B4, B5, B6 int64
	var B7, B8, bI, fX, B9, Ca, Cb, Cc, Cd, Ce, Cf, Cg, Ch, Ci, fY, fZ int64
	var Cj, Ck, Cl, Cm, f0, f1, Cn, Co, f2, Cp, Cq, Cr, Cs, Ct, Cu, Cv int64
	var Cw, f3, Cx, Cy, f4, f5, Cz, CA, CB, CC, CD, f6, CE, CF, CG, CH int64
	var CI, CJ, CK, CL, f7, CM, CN, CO, bJ, CP, CQ, CR, CS, CT, CU, CV int64
	var CW, CX, CY, CZ, f8, f9, C0, C1, C2, C3, C4, C5, C6, C7, C8, C9 int64
	var Da, Db, Dc, Dd, De, ga, gb, Df, Dg, Dh, Di, Dj, Dk, Dl, Dm, gc int64
	var gd, ge, gf, Dn, Do, Dp, Dq, Dr, Ds, Dt, Du, Dv, Dw, Dx, Dy, Dz int64
	var DA, DB, DC int64
	var gg, gh, gi, e, DD, gj, gk, DE, DF, gl, gm, gn, DG, DH, DI, DJ float64
	var gp, gq, gr, gs, DK, gt, DL, DM, bK, at, DN, DO, gu, gv, gw, au float64
	var DP, ab, DQ, bL, DR, DS, bM, bN, DT, DU, DV, av, DW, DX, DY, ac float64
	var DZ, D0, D1, D2, D3, aw, D4, gx, gy, gz, gA, D5, D6, D7, ax, D8 float64
	var D9, Ea, ad, Eb, Ec, gB, Ed, Ee, Ef, Eg, bO, Eh, Ei, Ej, ay, Ek float64
	var El, gC, gD, gE, az, Em, En, gF, gG, aA, Eo, Ep, gH, ae, Eq, Er float64
	var Es, Et, aB, Eu, Ev, Ew, af, Ex, Ey, gI, Ez, bP, EA, EB, gJ, gK float64
	var gL, EC, ED, EE, EF, EG, EH, EI, EJ, EK, EL, EM, EN, EO, EP, EQ float64
	var aC, ER, ES, gM, gN, gO, ag, ET, EU, gP, gQ, EV, EW, EX, aD, EY float64
	var EZ, E0, ah, E1, E2, gR, E3, bQ, E4, E5, E6, E7, E8, E9, Fa, Fb float64
	var Fc, Fd, Fe, Ff, Fg, Fh, gS, Fi, Fj, bR, Fk, Fl, Fm, Fn, Fo, Fp float64
	gT = m.G0
	b = gT - 9984
	m.G0 = b
	if 33030144 <= uint32(b+5840) {
		goto aL
	}
	gU = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(gU-(b+5840)) < 131073 {
		goto aL
	}
	Fn1427(m, b+5840)
	a = m.M
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
aL:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[180]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[185]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[186]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[187]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[188]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[189]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[190]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[194]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[195]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[196]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[197]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[198]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[199]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[200]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[201]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[202]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[203]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[207]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[209]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[210]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[211]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[212]))) = d
	nU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[293]))) = nU
	nV = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[294]))) = nV
	Fn2370(m, b+5824, b+4944)
	a = m.M
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	gg = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[174])))
	bS = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[162])))
	if bS == 72 {
		goto b3
	}
	if bS != 7 {
		goto b4
	}
	if base.I32_trunc_sat_f64_u(gg) == 0 {
		goto aM
	}
b4:
	nW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[174])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[300]))) = nW
	nX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[295]))) = nX
	Fn2465(m, b+7888, b+4928)
	a = m.M
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	gh = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	ea = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	if ea == 1 {
		gi = gh
		goto aN
	}
	if base.I32_wrap_i64(ea) != 1 {
		goto w
	}
	if base.I32_trunc_sat_f64_u(gh) != 0 {
		goto w
	}
aM:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
b:
	m.G0 = b + 9984
	return
a:
	return
w:
	eb = 4690118031127347200
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[219]))) = eb
	ec = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[213]))) = ec
	nY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[174])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[296]))) = nY
	nZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[301]))) = nZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[299]))) = eb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[297]))) = ec
	Fn2240(m, b+7888, b+4912, b+4896)
	a = m.M
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	n0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = n0
	n1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = n1
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	e = float64(0)
b5:
	g1 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	if g1 != 72 {
		goto b6
	}
	DD = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	g2 = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(DD))))
	gk = base.F64_convert_i32_u(g2)
b7:
	if base.F64_lt(e, gk) != 0 {
		goto aO
	}
b8:
	eq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = eq
	ps = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[314]))) = ps
	pt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[311]))) = pt
	er = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = er
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[316]))) = er
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[313]))) = eq
	Fn2243(m, b+5696, b+4832, b+4816)
	a = m.M
	hB = m.ExcPending
	if hB != 0 {
		goto a
	}
	es = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[189])))
	if 1 < uint64(es+-1) {
		goto b9
	}
	gr = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[190])))
	gs = float64(0)
	if base.F64_gt(gr, gs)|base.F64_lt(gr, gs) != 1 {
		goto x
	}
ca:
	pw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[190])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319]))) = pw
	px = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[189])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[317]))) = px
	Fn3806(m, b+7888, b+4784, 371064, 1702952)
	a = m.M
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	py = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191]))) = py
	DK = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[192]))) = DK
	b2 = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(b2<<1)+uint32(_consts[88]))))
	a5 = b2 * 12
	aE = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[89])))
	hE = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[90])))
	if uint32(hE) <= uint32(aE) {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[89]))) = aE + b3
	hF = *(*int32)(unsafe.Add(a, _consts[91]))
	hG = 72
	*(*uint8)(unsafe.Add(a, uint32(hF+int32(uint32(aE)>>4)))) = uint8(hG)
	ai = aE
cc:
	hI = 0
	b4 = *(*int32)(unsafe.Add(a, _consts[0]))
	aF = b4 + ai
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = hI
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = 4
	b5 = ai + 16
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = b5
	*(*int32)(unsafe.Add(a, uint32(aF))) = 0
	base.MemoryFill(m, b4+b5, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(c+ai))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193]))) = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[195]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[196]))) = 0
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[194]))) = base.F64_convert_i32_u(ai)
y:
	et = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191])))
	gt = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	hJ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	if hJ != 72 {
		goto cd
	}
	DL = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	hK = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(DL))))
	bK = base.F64_convert_i32_u(hK)
	bA = 1
ce:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[538]))) = gt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = bA
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[539]))) = et
	if et != 1 {
		goto aP
	}
	if bA != 1 {
		goto aP
	}
	if base.F64_lt(gt, bK) != 0 {
		goto aQ
	}
e:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[211]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[212]))) = 0
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191])))
	gS = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	nx = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	if nx != 72 {
		goto cf
	}
	Fi = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	ny = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Fi))))
	bR = base.F64_convert_i32_u(ny)
	bJ = 1
cg:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[538]))) = gS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = bJ
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[539]))) = f7
	if f7 != 1 {
		goto aR
	}
	if bJ != 1 {
		goto aR
	}
	if base.F64_lt(gS, bR) != 0 {
		goto aS
	}
aT:
	nQ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[189])))
	if nQ == 0 {
		goto ch
	}
	Dt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[190])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[411]))) = Dt
	Du = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[189])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[399]))) = Du
	Dv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[194])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[406]))) = Dv
	Dw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[412]))) = Dw
	Fn1559(m, b+7888, b+4176, 371368, b+4160, 1703096, 1)
	a = m.M
	nR = m.ExcPending
	if nR != 0 {
		goto a
	}
	Dx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[190])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[407]))) = Dx
	Dy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[189])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[405]))) = Dy
	Dz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[212])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[413]))) = Dz
	DA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[211])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[408]))) = DA
	Fn1559(m, b+7888, b+4144, 371376, b+4128, 1703168, 1)
	a = m.M
	nS = m.ExcPending
	if nS != 0 {
		goto a
	}
	DB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[189])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = DB
	DC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[190])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = DC
	goto b
aN:
	if base.F64_eq(gi, float64(0)) != 0 {
		goto aM
	}
	goto w
b3:
	gY = *(*int32)(unsafe.Add(a, _consts[0]))
	gZ = *(*int32)(unsafe.Add(a, uint32(gY+base.I32_trunc_sat_f64_u(gg))))
	gi = base.F64_convert_i32_u(gZ)
	goto aN
aO:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = e
	bT = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	if bT != 72 {
		goto ci
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto aU
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto aU
	}
	h = base.I32_trunc_sat_f64_u(e)
cj:
	if 2147483646 < uint32(h) {
		goto aV
	}
	if base.F64_ne(e, base.F64_convert_i32_u(h)) != 0 {
		goto aV
	}
	DE = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	bV = base.I32_trunc_sat_f64_u(DE)
	a2 = c + bV
	g6 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if uint32(g6) <= uint32(h) {
		goto z
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	if uint32(g7) <= uint32(h) {
		goto z
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	D = *(*int64)(unsafe.Add(a, uint32(c+g8+h<<3)))
	if D == 0 {
		goto z
	}
	if 18444492273895866367 < uint64(D) {
		goto ck
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = D
A:
	eg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181]))) = eg
	oo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182]))) = oo
	if base.I32_wrap_i64(eg) != 0 {
		goto cl
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[220]))) = base.F64_convert_i32_u(bV)
	eh = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[218]))) = eh
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = eh
	op = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[220])))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = op
	Fn2157(m, b+7888, b+320, h)
	a = m.M
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	oq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181]))) = oq
	or = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182]))) = or
cl:
	os = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179]))) = os
	ot = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[180]))) = ot
B:
	hd = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[179])))
	if hd != 72 {
		goto cm
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181]))) = 1
	DF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[180])))
	he = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(DF))))
	gl = base.F64_convert_i32_u(he)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[182]))) = gl
	gn = gl
cn:
	if base.F64_ne(gn, float64(0)) != 0 {
		goto C
	}
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
co:
	n4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[539])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[307]))) = n4
	n5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[538])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[306]))) = n5
	n6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[312]))) = n6
	n7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[310]))) = n7
	g4 = Fn3800(m, b+4864, b+4848)
	a = m.M
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	if g4 != -1 {
		goto b8
	}
	goto aO
b6:
	n2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[309]))) = n2
	n3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[298]))) = n3
	Fn2465(m, b+7888, b+4880)
	a = m.M
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	gj = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	ed = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[538]))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ed
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = gj
	ee = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[539]))) = ee
	if ed != ee {
		goto co
	}
	gk = gj
	goto b7
z:
	ef = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ef
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = ef
	goto A
ci:
	if bT&-129 != 67 {
		goto cp
	}
	oc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = oc
	od = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = od
	oe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178])))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = oe
	of = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177])))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = of
	Fn1679(m, b+7888, b+384, b+368)
	a = m.M
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	og = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179]))) = og
	oh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[180]))) = oh
	goto B
aU:
	if base.F64_gt(e, float64(0)) != 0 {
		goto cq
	}
	bU = 0
cr:
	h = bU
	goto cj
cq:
	bU = -1
	goto cr
aV:
	n8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = n8
	n9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = n9
	oa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = oa
	ob = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177])))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ob
	Fn2471(m, b+5776, b+352, b+336)
	a = m.M
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	goto B
ck:
	if D&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(D)), float64(2.251799813685248e+15))
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = int64(uint64(D)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = base.F64_convert_i32_u(base.I32_wrap_i64(D))
	goto A
cp:
	oi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = oi
	oj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = oj
	ok = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178])))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ok
	ol = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177])))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ol
	Fn2471(m, b+7888, b+416, b+400)
	a = m.M
	hb = m.ExcPending
	if hb != 0 {
		goto a
	}
	om = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179]))) = om
	on = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[180]))) = on
	goto B
aW:
	e = base.F64_add(e, float64(1))
	goto b5
C:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183]))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[184]))) = e
	bW = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	if bW != 72 {
		goto cs
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto aX
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto aX
	}
	i = base.I32_trunc_sat_f64_u(e)
ct:
	if 2147483646 < uint32(i) {
		goto aY
	}
	if base.F64_ne(e, base.F64_convert_i32_u(i)) != 0 {
		goto aY
	}
	DG = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	bY = base.I32_trunc_sat_f64_u(DG)
	a3 = c + bY
	hg = *(*int32)(unsafe.Add(a, uint32(a3)))
	if uint32(hg) <= uint32(i) {
		goto D
	}
	hh = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	if uint32(hh) <= uint32(i) {
		goto D
	}
	hi = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	E = *(*int64)(unsafe.Add(a, uint32(c+hi+i<<3)))
	if E == 0 {
		goto D
	}
	if 18444492273895866367 < uint64(E) {
		goto cu
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = E
E:
	ej = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[187]))) = ej
	oN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[188]))) = oN
	if base.I32_wrap_i64(ej) != 0 {
		goto cv
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = base.F64_convert_i32_u(bY)
	ek = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[221]))) = ek
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ek
	oO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[227])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = oO
	Fn2157(m, b+5712, b+192, i)
	a = m.M
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
cv:
	oP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[187])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[185]))) = oP
	oQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[188])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[186]))) = oQ
F:
	hn = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[185])))
	if hn != 72 {
		goto cw
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[187]))) = 1
	DH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[186])))
	ho = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(DH))))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[188]))) = base.F64_convert_i32_u(ho)
cx:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = 4620693217682128896
	el = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = el
	oV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[187])))
	if oV != el {
		goto cy
	}
	DI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[188])))
	if base.F64_gt(DI, float64(8)) == 0 {
		goto aZ
	}
	goto d
cz:
	if base.I32_wrap_i64(bz) != 1 {
		goto C
	}
	if base.I32_trunc_sat_f64_u(gm) == 0 {
		goto d
	}
	goto C
cm:
	ou = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[180])))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ou
	ov = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179])))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ov
	Fn2465(m, b+7888, b+304)
	a = m.M
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181]))) = bz
	ow = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182]))) = ow
	gm = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[182])))
	if bz != 1 {
		goto cz
	}
	gn = gm
	goto cn
D:
	ei = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ei
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = ei
	goto E
cs:
	if bW&-129 != 67 {
		goto cA
	}
	oB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = oB
	oC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = oC
	oD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = oD
	oE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183])))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = oE
	Fn1679(m, b+7888, b+256, b+240)
	a = m.M
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	oF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[185]))) = oF
	oG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[186]))) = oG
	goto F
aX:
	if base.F64_gt(e, float64(0)) != 0 {
		goto cB
	}
	bX = 0
cC:
	i = bX
	goto ct
cB:
	bX = -1
	goto cC
aY:
	ox = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ox
	oy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = oy
	oz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = oz
	oA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = oA
	Fn2471(m, b+5728, b+224, b+208)
	a = m.M
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
	goto F
cu:
	if E&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(E)), float64(2.251799813685248e+15))
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = int64(uint64(E)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = base.F64_convert_i32_u(base.I32_wrap_i64(E))
	goto E
cA:
	oH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = oH
	oI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = oI
	oJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184])))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = oJ
	oK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183])))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = oK
	Fn2471(m, b+7888, b+288, b+272)
	a = m.M
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	oL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[185]))) = oL
	oM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[186]))) = oM
	goto F
cw:
	oR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[186])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = oR
	oS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[185])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = oS
	Fn2465(m, b+7888, b+176)
	a = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	oT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[187]))) = oT
	oU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[188]))) = oU
	goto cx
aZ:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183]))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[184]))) = e
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	if bZ != 72 {
		goto cD
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto a0
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto a0
	}
	j = base.I32_trunc_sat_f64_u(e)
cE:
	if 2147483646 < uint32(j) {
		goto a1
	}
	if base.F64_ne(e, base.F64_convert_i32_u(j)) != 0 {
		goto a1
	}
	DJ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	b1 = base.I32_trunc_sat_f64_u(DJ)
	a4 = c + b1
	hs = *(*int32)(unsafe.Add(a, uint32(a4)))
	if uint32(hs) <= uint32(j) {
		goto G
	}
	ht = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	if uint32(ht) <= uint32(j) {
		goto G
	}
	hu = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	F = *(*int64)(unsafe.Add(a, uint32(c+hu+j<<3)))
	if F == 0 {
		goto G
	}
	if 18444492273895866367 < uint64(F) {
		goto cF
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = F
H:
	en = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[187]))) = en
	pi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[188]))) = pi
	if base.I32_wrap_i64(en) != 0 {
		goto cG
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = base.F64_convert_i32_u(b1)
	eo = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[226]))) = eo
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eo
	pj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = pj
	Fn2157(m, b+7888, b+32, j)
	a = m.M
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
	pk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[187]))) = pk
	pl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[188]))) = pl
cG:
	pm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[187])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[185]))) = pm
	pn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[188])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[186]))) = pn
I:
	po = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[186])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = po
	pp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[185])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = pp
	Fn2275(m, b+7888, b+16)
	a = m.M
	hz = m.ExcPending
	if hz != 0 {
		goto a
	}
	ep = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	if 1 < uint64(ep+-1) {
		goto cH
	}
	gp = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	gq = float64(0)
	if base.F64_gt(gp, gq)|base.F64_lt(gp, gq) != 1 {
		goto d
	}
	goto aW
cy:
	oW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[187])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = oW
	oX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[188])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = oX
	oY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = oY
	oZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = oZ
	hq = Fn3800(m, b+160, b+144)
	a = m.M
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	if hq == 1 {
		goto d
	}
	goto aZ
G:
	em = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = em
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = em
	goto H
cD:
	if bZ&-129 != 67 {
		goto cI
	}
	o6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = o6
	o7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = o7
	o8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = o8
	o9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o9
	Fn1679(m, b+7888, b+96, b+80)
	a = m.M
	hw = m.ExcPending
	if hw != 0 {
		goto a
	}
	pa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[185]))) = pa
	pb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[186]))) = pb
	goto I
a0:
	if base.F64_gt(e, float64(0)) != 0 {
		goto cJ
	}
	b0 = 0
cK:
	j = b0
	goto cE
cJ:
	b0 = -1
	goto cK
a1:
	o0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = o0
	o1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o1
	o2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = o2
	o3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = o3
	Fn2471(m, b+7888, b+64, b+48)
	a = m.M
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	o4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[185]))) = o4
	o5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[186]))) = o5
	goto I
cF:
	if F&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(F)), float64(2.251799813685248e+15))
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = int64(uint64(F)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = base.F64_convert_i32_u(base.I32_wrap_i64(F))
	goto H
cI:
	pc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = pc
	pd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = pd
	pe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = pe
	pf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = pf
	Fn2471(m, b+7888, b+128, b+112)
	a = m.M
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	pg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[185]))) = pg
	ph = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[186]))) = ph
	goto I
cH:
	if ep == 0 {
		goto d
	}
	pq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = pq
	pr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b))) = pr
	hA = Fn3680(m, b)
	a = m.M
	if hA != 0 {
		goto aW
	}
	goto d
x:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
b9:
	if es == 0 {
		goto x
	}
	pu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[189])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[315]))) = pu
	pv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[190])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[318]))) = pv
	hC = Fn3680(m, b+4800)
	a = m.M
	if hC != 0 {
		goto ca
	}
	goto x
cb:
	hH = Fn3696(m, b3, 72)
	a = m.M
	ai = hH
	goto cc
cd:
	pz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[325]))) = pz
	pA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320]))) = pA
	Fn2465(m, b+7888, b+4768)
	a = m.M
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
	pB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	DM = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	bK = DM
	bA = pB
	goto ce
aQ:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	if b6 != 72 {
		goto cL
	}
	pG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191])))
	if pG != 1 {
		goto J
	}
	at = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	if base.F64_gt(at, float64(-1)) == 0 {
		goto a2
	}
	if base.F64_lt(at, float64(4.294967296e+09)) == 0 {
		goto a2
	}
	k = base.I32_trunc_sat_f64_u(at)
cM:
	if 2147483646 < uint32(k) {
		goto a3
	}
	if base.F64_ne(at, base.F64_convert_i32_u(k)) != 0 {
		goto a3
	}
	DN = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	b8 = base.I32_trunc_sat_f64_u(DN)
	b9 = *(*int32)(unsafe.Add(a, _consts[0]))
	a6 = b9 + b8
	hO = *(*int32)(unsafe.Add(a, uint32(a6)))
	if uint32(hO) <= uint32(k) {
		goto cN
	}
	hP = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	if uint32(k) < uint32(hP) {
		goto cO
	}
cN:
	eu = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = eu
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = eu
g:
	ew = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179]))) = ew
	pH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[180]))) = pH
	if base.I32_wrap_i64(ew) != 0 {
		goto cP
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = base.F64_convert_i32_u(b8)
	ex = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = ex
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[336]))) = ex
	pI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[236])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[344]))) = pI
	Fn2157(m, b+7888, b+4624, k)
	a = m.M
	hR = m.ExcPending
	if hR != 0 {
		goto a
	}
	pJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179]))) = pJ
	pK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[180]))) = pK
cP:
	pL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = pL
	pM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[180])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = pM
K:
	hV = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[177])))
	if hV != 72 {
		goto cQ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179]))) = 1
	DO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[178])))
	hW = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(DO))))
	gu = base.F64_convert_i32_u(hW)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[180]))) = gu
	gw = gu
cR:
	if base.F64_ne(gw, float64(1)) != 0 {
		goto e
	}
cS:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	if ca != 72 {
		goto cT
	}
	p7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191])))
	if p7 != 1 {
		goto L
	}
	au = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	if base.F64_gt(au, float64(-1)) == 0 {
		goto a4
	}
	if base.F64_lt(au, float64(4.294967296e+09)) == 0 {
		goto a4
	}
	l = base.I32_trunc_sat_f64_u(au)
cU:
	if 2147483646 < uint32(l) {
		goto a5
	}
	if base.F64_ne(au, base.F64_convert_i32_u(l)) != 0 {
		goto a5
	}
	DP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	cc = base.I32_trunc_sat_f64_u(DP)
	cd = *(*int32)(unsafe.Add(a, _consts[0]))
	a7 = cd + cc
	hY = *(*int32)(unsafe.Add(a, uint32(a7)))
	if uint32(hY) <= uint32(l) {
		goto cV
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	if uint32(l) < uint32(hZ) {
		goto cW
	}
cV:
	ey = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ey
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = ey
h:
	eA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179]))) = eA
	p8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[180]))) = p8
	if base.I32_wrap_i64(eA) != 0 {
		goto cX
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[243]))) = base.F64_convert_i32_u(cc)
	eB = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = eB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363]))) = eB
	p9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[243])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[365]))) = p9
	Fn2157(m, b+7888, b+4496, l)
	a = m.M
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	qa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179]))) = qa
	qb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[180]))) = qb
cX:
	qc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = qc
	qd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[180])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = qd
M:
	qx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364]))) = qx
	qy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[367]))) = qy
	h5 = Fn3786(m, b+4480, 371128, 1)
	a = m.M
	if h5 != 0 {
		goto e
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[191])))
	if h6 == 1 {
		goto cY
	}
	qz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[415]))) = qz
	qA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[414]))) = qA
	Fn1523(m, b+7888, b+4112)
	a = m.M
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
	qB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191]))) = qB
	qC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192]))) = qC
cY:
	qD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = qD
	qE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = qE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191]))) = 1
	ab = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[178])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[192]))) = base.F64_add(ab, float64(1))
	ce = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	if ce != 72 {
		goto cZ
	}
	qF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177])))
	if qF != 1 {
		goto N
	}
	if base.F64_gt(ab, float64(-1)) == 0 {
		goto a6
	}
	if base.F64_lt(ab, float64(4.294967296e+09)) == 0 {
		goto a6
	}
	n = base.I32_trunc_sat_f64_u(ab)
c0:
	if 2147483646 < uint32(n) {
		goto a7
	}
	if base.F64_ne(ab, base.F64_convert_i32_u(n)) != 0 {
		goto a7
	}
	DQ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	cg = base.I32_trunc_sat_f64_u(DQ)
	ch = *(*int32)(unsafe.Add(a, _consts[0]))
	a8 = ch + cg
	h8 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if uint32(h8) <= uint32(n) {
		goto c1
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	if uint32(n) < uint32(h9) {
		goto c2
	}
c1:
	eC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = eC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = eC
i:
	eE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181]))) = eE
	qG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182]))) = qG
	if base.I32_wrap_i64(eE) != 0 {
		goto c3
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[244]))) = base.F64_convert_i32_u(cg)
	eF = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[242]))) = eF
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = eF
	qH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[244])))
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = qH
	Fn2157(m, b+7888, b+4000, n)
	a = m.M
	ib = m.ExcPending
	if ib != 0 {
		goto a
	}
	qI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181]))) = qI
	qJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182]))) = qJ
c3:
	qK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179]))) = qK
	qL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[180]))) = qL
O:
	q5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[197]))) = q5
	q6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[180])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[198]))) = q6
	bL = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[196])))
	as = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[195])))
	if as&-129 != 67 {
		goto a8
	}
	g = base.I32_trunc_sat_f64_u(bL)
	ig = *(*int32)(unsafe.Add(a, _consts[540]))
	if ig != g {
		goto c4
	}
	ih = 0
	*(*int32)(unsafe.Add(a, _consts[541])) = ih
c4:
	ii = *(*int32)(unsafe.Add(a, _consts[542]))
	if ii != g {
		goto c5
	}
	ij = 0
	*(*int32)(unsafe.Add(a, _consts[543])) = ij
c5:
	ik = *(*int32)(unsafe.Add(a, _consts[544]))
	if ik != g {
		goto c6
	}
	il = 0
	*(*int32)(unsafe.Add(a, _consts[545])) = il
c6:
	im = *(*int32)(unsafe.Add(a, _consts[546]))
	if im != g {
		goto c7
	}
	in = 0
	*(*int32)(unsafe.Add(a, _consts[547])) = in
c7:
	io = *(*int32)(unsafe.Add(a, _consts[548]))
	if io != g {
		goto c8
	}
	ip = 0
	*(*int32)(unsafe.Add(a, _consts[549])) = ip
c8:
	iq = *(*int32)(unsafe.Add(a, _consts[550]))
	if iq != g {
		goto c9
	}
	ir = 0
	*(*int32)(unsafe.Add(a, _consts[551])) = ir
c9:
	is = *(*int32)(unsafe.Add(a, _consts[552]))
	if is != g {
		goto da
	}
	it = 0
	*(*int32)(unsafe.Add(a, _consts[553])) = it
da:
	iu = *(*int32)(unsafe.Add(a, _consts[554]))
	if iu != g {
		goto a8
	}
	iv = 0
	*(*int32)(unsafe.Add(a, _consts[555])) = iv
a8:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = as
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = as
	q7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[180])))
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = q7
	q8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179])))
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = q8
	q9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178])))
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = q9
	Fn2472(m, b+7888, b+3984, b+3968)
	a = m.M
	iw = m.ExcPending
	if iw != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179]))) = bC
	ra = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[180]))) = ra
	if bC == 1 {
		goto db
	}
	if base.I32_wrap_i64(bC) != 1 {
		goto a9
	}
dc:
	eG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[197])))
	if as&4294967167 != 67 {
		goto dd
	}
	if eG&4294967167 != 67 {
		goto P
	}
	rb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = rb
	rc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[195])))
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = rc
	rd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[198])))
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = rd
	re = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = re
	Fn3780(m, b+7888, b+3920, b+3904)
	a = m.M
	rf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = rf
	rg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = rg
ba:
	rn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[195]))) = rn
	ro = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[196]))) = ro
	rp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[198])))
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = rp
	rq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = rq
	iy = Fn3786(m, b+3888, 371136, 1)
	a = m.M
	if iy == 0 {
		goto de
	}
	ci = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(ci<<1)+uint32(_consts[88]))))
	a9 = ci * 12
	aG = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[89])))
	iz = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[90])))
	if uint32(iz) <= uint32(aG) {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[89]))) = aG + cj
	iA = *(*int32)(unsafe.Add(a, _consts[91]))
	iB = 72
	*(*uint8)(unsafe.Add(a, uint32(iA+int32(uint32(aG)>>4)))) = uint8(iB)
	aj = aG
dg:
	iD = 0
	ck = *(*int32)(unsafe.Add(a, _consts[0]))
	aH = ck + aj
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = iD
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = 4
	cl = aj + 16
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = cl
	*(*int32)(unsafe.Add(a, uint32(aH))) = 0
	base.MemoryFill(m, ck+cl, int32(0), int32(32))
	cm = c + aj
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(cm))) = cn
	co = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	cp = int32(*(*uint16)(unsafe.Add(a, uint32(co<<1)+uint32(_consts[88]))))
	ba = co * 12
	aI = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[89])))
	iE = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[90])))
	if uint32(iE) <= uint32(aI) {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[89]))) = aI + cp
	iF = *(*int32)(unsafe.Add(a, _consts[91]))
	iG = 72
	*(*uint8)(unsafe.Add(a, uint32(iF+int32(uint32(aI)>>4)))) = uint8(iG)
	ak = aI
di:
	iI = 0
	cq = *(*int32)(unsafe.Add(a, _consts[0]))
	aJ = cq + ak
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = iI
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = 4
	cr = ak + 16
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = cr
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cn
	base.MemoryFill(m, cq+cr, int32(0), int32(32))
	cs = c + ak
	*(*int32)(unsafe.Add(a, uint32(cs))) = 0
	bM = base.F64_convert_i32_u(aj)
	bN = base.F64_convert_i32_u(ak)
dj:
	rr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = rr
	rs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = rs
	iJ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	if iJ != 72 {
		goto dk
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179]))) = 1
	DT = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	iK = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(DT))))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[180]))) = base.F64_convert_i32_u(iK)
dl:
	rx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177])))
	if rx != 1 {
		goto bb
	}
	ry = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179])))
	if ry != 1 {
		goto bb
	}
	DU = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[178])))
	DV = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[180])))
	if base.F64_lt(DU, DV) != 0 {
		goto bc
	}
j:
	zD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = zD
	zE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = zE
	mc = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	if mc != 72 {
		goto dm
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179]))) = 1
	EO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	md = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(EO))))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[180]))) = base.F64_convert_i32_u(md)
dn:
	zJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177])))
	if zJ != 1 {
		goto bd
	}
	zK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179])))
	if zK != 1 {
		goto bd
	}
	EP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[178])))
	EQ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[180])))
	if base.F64_lt(EP, EQ) != 0 {
		goto be
	}
k:
	no = *(*int32)(unsafe.Add(a, uint32(cm)))
	if no != 0 {
		goto bf
	}
	np = *(*int32)(unsafe.Add(a, uint32(cs)))
	if np != 0 {
		goto bf
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
aP:
	pC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[539])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[324]))) = pC
	pD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[538])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[323]))) = pD
	pE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329]))) = pE
	pF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[326]))) = pF
	hM = Fn3800(m, b+4752, b+4736)
	a = m.M
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	if hM != -1 {
		goto e
	}
	goto aQ
J:
	pY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[368]))) = pY
	pZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = pZ
	p0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[332]))) = p0
	p1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[369]))) = p1
	Fn2471(m, b+7888, b+4688, b+4672)
	a = m.M
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	p2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = p2
	p3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = p3
	goto K
cL:
	if b6&-129 != 67 {
		goto J
	}
	pR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191])))
	if pR != 1 {
		goto J
	}
	pS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[328]))) = pS
	pT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330]))) = pT
	pU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = pU
	pV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[327]))) = pV
	Fn1679(m, b+7888, b+4720, b+4704)
	a = m.M
	hT = m.ExcPending
	if hT != 0 {
		goto a
	}
	pW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = pW
	pX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = pX
	goto K
a2:
	if base.F64_gt(at, float64(0)) != 0 {
		goto do
	}
	b7 = 0
dp:
	k = b7
	goto cM
do:
	b7 = -1
	goto dp
a3:
	pN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[333]))) = pN
	pO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[335]))) = pO
	pP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[337]))) = pP
	pQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[334]))) = pQ
	Fn2471(m, b+5792, b+4656, b+4640)
	a = m.M
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	goto K
cO:
	hQ = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	G = *(*int64)(unsafe.Add(a, uint32(b9+hQ+k<<3)))
	if G == 0 {
		ev = 0
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ev
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = ev
		goto g
	}
	if !(18444492273895866367 < uint64(G)) {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = G
		goto g
	}
	if G&4398046511104 != 0 {
		Fn3675(m, b+7888, G)
		a = m.M
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = int64(uint64(G)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = base.F64_convert_i32_u(base.I32_wrap_i64(G))
	goto g
dq:
	if base.I32_wrap_i64(bB) != 1 {
		goto e
	}
	if base.I32_trunc_sat_f64_u(gv) != 1 {
		goto e
	}
	goto cS
cQ:
	p4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = p4
	p5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[343]))) = p5
	Fn2465(m, b+7888, b+4608)
	a = m.M
	hX = m.ExcPending
	if hX != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179]))) = bB
	p6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[180]))) = p6
	gv = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[180])))
	if bB != 1 {
		goto dq
	}
	gw = gv
	goto cR
L:
	qr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[354]))) = qr
	qs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351]))) = qs
	qt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[360]))) = qt
	qu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[353]))) = qu
	Fn2471(m, b+7888, b+4560, b+4544)
	a = m.M
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	qv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = qv
	qw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = qw
	goto M
cT:
	if ca&-129 != 67 {
		goto L
	}
	qk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191])))
	if qk != 1 {
		goto L
	}
	ql = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[348]))) = ql
	qm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = qm
	qn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[352]))) = qn
	qo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[347]))) = qo
	Fn1679(m, b+7888, b+4592, b+4576)
	a = m.M
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
	qp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = qp
	qq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = qq
	goto M
a4:
	if base.F64_gt(au, float64(0)) != 0 {
		goto dr
	}
	cb = 0
ds:
	l = cb
	goto cU
dr:
	cb = -1
	goto ds
a5:
	qe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[358]))) = qe
	qf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[359]))) = qf
	qg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[362]))) = qg
	qh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[361]))) = qh
	Fn2471(m, b+7888, b+4528, b+4512)
	a = m.M
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	qi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = qi
	qj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = qj
	goto M
cW:
	h0 = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	H = *(*int64)(unsafe.Add(a, uint32(cd+h0+l<<3)))
	if H == 0 {
		ez = 0
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ez
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = ez
		goto h
	}
	if !(18444492273895866367 < uint64(H)) {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = H
		goto h
	}
	if H&4398046511104 != 0 {
		Fn3675(m, b+7888, H)
		a = m.M
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = int64(uint64(H)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = base.F64_convert_i32_u(base.I32_wrap_i64(H))
	goto h
N:
	qZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = qZ
	q0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = q0
	q1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178])))
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = q1
	q2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177])))
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = q2
	Fn2471(m, b+7888, b+4064, b+4048)
	a = m.M
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	q3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179]))) = q3
	q4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[180]))) = q4
	goto O
cZ:
	if ce&-129 != 67 {
		goto N
	}
	qS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177])))
	if qS != 1 {
		goto N
	}
	qT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[417]))) = qT
	qU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[416]))) = qU
	qV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178])))
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = qV
	qW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177])))
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = qW
	Fn1679(m, b+7888, b+4096, b+4080)
	a = m.M
	id = m.ExcPending
	if id != 0 {
		goto a
	}
	qX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179]))) = qX
	qY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[180]))) = qY
	goto O
a6:
	if base.F64_gt(ab, float64(0)) != 0 {
		goto dt
	}
	cf = 0
du:
	n = cf
	goto c0
dt:
	cf = -1
	goto du
a7:
	qM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = qM
	qN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = qN
	qO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178])))
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = qO
	qP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177])))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = qP
	Fn2471(m, b+7888, b+4032, b+4016)
	a = m.M
	ic = m.ExcPending
	if ic != 0 {
		goto a
	}
	qQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179]))) = qQ
	qR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[180]))) = qR
	goto O
c2:
	ia = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	I = *(*int64)(unsafe.Add(a, uint32(ch+ia+n<<3)))
	if I == 0 {
		eD = 0
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = eD
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = eD
		goto i
	}
	if !(18444492273895866367 < uint64(I)) {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = I
		goto i
	}
	if I&4398046511104 != 0 {
		Fn3675(m, b+7888, I)
		a = m.M
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = int64(uint64(I)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = base.F64_convert_i32_u(base.I32_wrap_i64(I))
	goto i
a9:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
db:
	DR = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[180])))
	if base.F64_eq(DR, float64(-1)) != 0 {
		goto dc
	}
	goto a9
P:
	rh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = rh
	ri = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[195])))
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = ri
	rj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[198])))
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = rj
	rk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = rk
	Fn1593(m, b+7888, b+3952, b+3936)
	a = m.M
	ix = m.ExcPending
	if ix != 0 {
		goto a
	}
	rl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = rl
	rm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = rm
	goto ba
dd:
	if as != 1 {
		goto P
	}
	if eG != 1 {
		goto P
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = 1
	DS = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[198])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = base.F64_add(bL, DS)
	goto ba
de:
	sR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = sR
	sS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[198])))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = sS
	jc = Fn3786(m, b+2480, 371248, 1)
	a = m.M
	if jc == 0 {
		goto dv
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[203]))) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = 0
	sT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = sT
	sU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = sU
	jd = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	if jd != 72 {
		goto dw
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179]))) = 1
	D1 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	je = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(D1))))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[180]))) = base.F64_convert_i32_u(je)
dx:
	sZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177])))
	if sZ != 1 {
		goto bg
	}
	s0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179])))
	if s0 != 1 {
		goto bg
	}
	D2 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[178])))
	D3 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[180])))
	if base.F64_lt(D2, D3) != 0 {
		goto bh
	}
f:
	c1 = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	c2 = int32(*(*uint16)(unsafe.Add(a, uint32(c1<<1)+uint32(_consts[88]))))
	bj = c1 * 12
	aQ = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[89])))
	kj = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[90])))
	if uint32(kj) <= uint32(aQ) {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[89]))) = aQ + c2
	kk = *(*int32)(unsafe.Add(a, _consts[91]))
	kl = 72
	*(*uint8)(unsafe.Add(a, uint32(kk+int32(uint32(aQ)>>4)))) = uint8(kl)
	ao = aQ
dz:
	kn = 0
	c3 = *(*int32)(unsafe.Add(a, _consts[0]))
	aR = c3 + ao
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = kn
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = 4
	c4 = ao + 16
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = c4
	*(*int32)(unsafe.Add(a, uint32(aR))) = 0
	base.MemoryFill(m, c3+c4, int32(0), int32(32))
	c5 = c + ao
	*(*int32)(unsafe.Add(a, uint32(c5))) = 0
	bO = base.F64_convert_i32_u(ao)
dA:
	vr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = vr
	vs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = vs
	ko = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	if ko != 72 {
		goto dB
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179]))) = 1
	Eh = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	kp = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Eh))))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[180]))) = base.F64_convert_i32_u(kp)
dC:
	vx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177])))
	if vx != 1 {
		goto bi
	}
	vy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179])))
	if vy != 1 {
		goto bi
	}
	Ei = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[178])))
	Ej = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[180])))
	if base.F64_lt(Ei, Ej) != 0 {
		goto bj
	}
c:
	fH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[203])))
	if 1 < uint64(fH+-1) {
		goto dD
	}
	gJ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[204])))
	gK = float64(0)
	if base.F64_gt(gJ, gK)|base.F64_lt(gJ, gK) != 1 {
		goto Q
	}
bk:
	dC = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	dD = int32(*(*uint16)(unsafe.Add(a, uint32(dC<<1)+uint32(_consts[88]))))
	bs = dC * 12
	aW = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[89])))
	l4 = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[90])))
	if uint32(l4) <= uint32(aW) {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[89]))) = aW + dD
	l5 = *(*int32)(unsafe.Add(a, _consts[91]))
	l6 = 72
	*(*uint8)(unsafe.Add(a, uint32(l5+int32(uint32(aW)>>4)))) = uint8(l6)
	aq = aW
dF:
	l8 = 0
	dE = *(*int32)(unsafe.Add(a, _consts[0]))
	aX = dE + aq
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = l8
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = 4
	dF = aq + 16
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = dF
	*(*int32)(unsafe.Add(a, uint32(aX))) = 0
	base.MemoryFill(m, dE+dF, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(c+aq))) = 0
	fI = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = fI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179]))) = fI
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[180]))) = bO
	gL = base.F64_convert_i32_u(aq)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = gL
	zr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[204])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182]))) = zr
	zs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[203])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181]))) = zs
	dG = 5
	Fn1511(m, b+7888, dG)
	a = m.M
	zt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184]))) = zt
	zu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183]))) = zu
	EC = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[184])))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(EC))+24)) = 4690121604540137472
	ED = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[184])))
	dH = 195
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(ED))+16)) = uint8(dH)
	EE = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[184])))
	*(*float64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(EE))+32)) = gL
	EF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[184])))
	dI = 72
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(EF))+17)) = uint8(dI)
	EG = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[184])))
	*(*float64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(EG))+40)) = bO
	EH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[184])))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(EH))+18)) = uint8(dI)
	EI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[184])))
	EJ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[182])))
	*(*float64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(EI))+48)) = EJ
	EK = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[184])))
	zv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181])))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(EK))+19)) = uint8(zv)
	EL = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[184])))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(EL))+56)) = 0
	EM = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[184])))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(EM))+20)) = uint8(dH)
	EN = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[184])))
	dJ = c + base.I32_trunc_sat_f64_u(EN)
	*(*uint16)(unsafe.Add(a, uint32(dJ))) = uint16(dG)
	dK = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[556])))
	if dK != 0 {
		goto dG
	}
	l9 = Fn3774(m, 371256)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[282]))) = base.F64_convert_i32_u(l9)
	fJ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = fJ
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = fJ
	zw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184])))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = zw
	zx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183])))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = zx
	zy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[282])))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = zy
	Fn2020(m, b+7888, b+976, 1699568, b+960)
	a = m.M
	ma = m.ExcPending
	if ma != 0 {
		goto a
	}
dH:
	zz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[194])))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = zz
	zA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = zA
	zB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184])))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = zB
	zC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183])))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = zC
	Fn2239(m, b+7888, b+944, b+928)
	a = m.M
	mb = m.ExcPending
	if mb != 0 {
		goto a
	}
	goto y
df:
	iC = Fn3696(m, cj, 72)
	a = m.M
	aj = iC
	goto dg
dh:
	iH = Fn3696(m, cp, 72)
	a = m.M
	ak = iH
	goto di
dk:
	rt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = rt
	ru = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = ru
	Fn2465(m, b+7888, b+3872)
	a = m.M
	iL = m.ExcPending
	if iL != 0 {
		goto a
	}
	rv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179]))) = rv
	rw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[180]))) = rw
	goto dl
bc:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	if ct != 72 {
		goto dI
	}
	rD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191])))
	if rD != 1 {
		goto R
	}
	av = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	if base.F64_gt(av, float64(-1)) == 0 {
		goto bl
	}
	if base.F64_lt(av, float64(4.294967296e+09)) == 0 {
		goto bl
	}
	o = base.I32_trunc_sat_f64_u(av)
dJ:
	if 2147483646 < uint32(o) {
		goto bm
	}
	if base.F64_ne(av, base.F64_convert_i32_u(o)) != 0 {
		goto bm
	}
	DW = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	cv = base.I32_trunc_sat_f64_u(DW)
	bb = c + cv
	iO = *(*int32)(unsafe.Add(a, uint32(bb)))
	if uint32(iO) <= uint32(o) {
		goto S
	}
	iP = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	if uint32(iP) <= uint32(o) {
		goto S
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	J = *(*int64)(unsafe.Add(a, uint32(c+iQ+o<<3)))
	if J == 0 {
		goto S
	}
	if 18444492273895866367 < uint64(J) {
		goto dK
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = J
T:
	eI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183]))) = eI
	rX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184]))) = rX
	if base.I32_wrap_i64(eI) != 0 {
		goto dL
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[248]))) = base.F64_convert_i32_u(cv)
	eJ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[245]))) = eJ
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = eJ
	rY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = rY
	Fn2157(m, b+7888, b+3728, o)
	a = m.M
	iU = m.ExcPending
	if iU != 0 {
		goto a
	}
	rZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183]))) = rZ
	r0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184]))) = r0
dL:
	r1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181]))) = r1
	r2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182]))) = r2
U:
	iV = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[181])))
	if iV != 72 {
		goto dM
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183]))) = 1
	DX = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[182])))
	iW = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(DX))))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[184]))) = base.F64_convert_i32_u(iW)
dN:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = 4613937818241073152
	eK = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = eK
	r7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183])))
	if r7 != eK {
		goto dO
	}
	DY = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[184])))
	if base.F64_ge(DY, float64(3)) == 0 {
		goto j
	}
dP:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181]))) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[182]))) = bM
	i0 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[191])))
	if i0 == 1 {
		goto dQ
	}
	sc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = sc
	sd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = sd
	Fn1523(m, b+7888, b+3664)
	a = m.M
	i1 = m.ExcPending
	if i1 != 0 {
		goto a
	}
	se = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191]))) = se
	sf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192]))) = sf
dQ:
	sg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184]))) = sg
	sh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183]))) = sh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191]))) = 1
	ac = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[184])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[192]))) = base.F64_add(ac, float64(1))
	cw = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	if cw != 72 {
		goto dR
	}
	si = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183])))
	if si != 1 {
		goto V
	}
	if base.F64_gt(ac, float64(-1)) == 0 {
		goto bn
	}
	if base.F64_lt(ac, float64(4.294967296e+09)) == 0 {
		goto bn
	}
	p = base.I32_trunc_sat_f64_u(ac)
dS:
	if 2147483646 < uint32(p) {
		goto bo
	}
	if base.F64_ne(ac, base.F64_convert_i32_u(p)) != 0 {
		goto bo
	}
	DZ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	cy = base.I32_trunc_sat_f64_u(DZ)
	bc = c + cy
	i2 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if uint32(i2) <= uint32(p) {
		goto W
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	if uint32(i3) <= uint32(p) {
		goto W
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	K = *(*int64)(unsafe.Add(a, uint32(c+i4+p<<3)))
	if K == 0 {
		goto W
	}
	if 18444492273895866367 < uint64(K) {
		goto dT
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = K
X:
	eM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[187]))) = eM
	sC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[188]))) = sC
	if base.I32_wrap_i64(eM) != 0 {
		goto dU
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[250]))) = base.F64_convert_i32_u(cy)
	eN = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249]))) = eN
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = eN
	sD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[250])))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = sD
	Fn2157(m, b+7888, b+3552, p)
	a = m.M
	i8 = m.ExcPending
	if i8 != 0 {
		goto a
	}
	sE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[187]))) = sE
	sF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[188]))) = sF
dU:
	sG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[187])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[185]))) = sG
	sH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[188])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[186]))) = sH
Y:
	eO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[557]))) = eO
	sI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[558]))) = sI
	eP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = eP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = eP
	if base.I32_wrap_i64(eO) != 72 {
		goto dV
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = 1
	D0 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[558])))
	i9 = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(D0))))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = base.F64_convert_i32_u(i9)
dW:
	sL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[558])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = sL
	sM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[557])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = sM
	sN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = sN
	sO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = sO
	sP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[186])))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = sP
	sQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[185])))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = sQ
	Fn2466(m, b+9968, b+3520, b+3504, b+3488)
	a = m.M
	jb = m.ExcPending
	if jb != 0 {
		goto a
	}
	goto dj
bb:
	rz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177])))
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = rz
	rA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178])))
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = rA
	rB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[180])))
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = rB
	rC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179])))
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = rC
	iM = Fn3800(m, b+3856, b+3840)
	a = m.M
	iN = m.ExcPending
	if iN != 0 {
		goto a
	}
	if iM != -1 {
		goto j
	}
	goto bc
S:
	eH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = eH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = eH
	goto T
R:
	rR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = rR
	rS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = rS
	rT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = rT
	rU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = rU
	Fn2471(m, b+7888, b+3792, b+3776)
	a = m.M
	iT = m.ExcPending
	if iT != 0 {
		goto a
	}
	rV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181]))) = rV
	rW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182]))) = rW
	goto U
dI:
	if ct&-129 != 67 {
		goto R
	}
	rK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191])))
	if rK != 1 {
		goto R
	}
	rL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = rL
	rM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = rM
	rN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = rN
	rO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = rO
	Fn1679(m, b+7888, b+3824, b+3808)
	a = m.M
	iS = m.ExcPending
	if iS != 0 {
		goto a
	}
	rP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181]))) = rP
	rQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182]))) = rQ
	goto U
bl:
	if base.F64_gt(av, float64(0)) != 0 {
		goto dX
	}
	cu = 0
dY:
	o = cu
	goto dJ
dX:
	cu = -1
	goto dY
bm:
	rE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = rE
	rF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = rF
	rG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = rG
	rH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = rH
	Fn2471(m, b+7888, b+3760, b+3744)
	a = m.M
	iR = m.ExcPending
	if iR != 0 {
		goto a
	}
	rI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181]))) = rI
	rJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182]))) = rJ
	goto U
dK:
	if J&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(J)), float64(2.251799813685248e+15))
		goto T
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = int64(uint64(J)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = base.F64_convert_i32_u(base.I32_wrap_i64(J))
	goto T
dM:
	r3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182])))
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = r3
	r4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181])))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = r4
	Fn2465(m, b+7888, b+3712)
	a = m.M
	iX = m.ExcPending
	if iX != 0 {
		goto a
	}
	r5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183]))) = r5
	r6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184]))) = r6
	goto dN
dO:
	r8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183])))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = r8
	r9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184])))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = r9
	sa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = sa
	sb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = sb
	iY = Fn3800(m, b+3696, b+3680)
	a = m.M
	iZ = m.ExcPending
	if iZ != 0 {
		goto a
	}
	if 1 < uint32(iY) {
		goto j
	}
	goto dP
W:
	eL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = eL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = eL
	goto X
V:
	sw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = sw
	sx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = sx
	sy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184])))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = sy
	sz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183])))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = sz
	Fn2471(m, b+7888, b+3616, b+3600)
	a = m.M
	i7 = m.ExcPending
	if i7 != 0 {
		goto a
	}
	sA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[185]))) = sA
	sB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[186]))) = sB
	goto Y
dR:
	if cw&-129 != 67 {
		goto V
	}
	sp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183])))
	if sp != 1 {
		goto V
	}
	sq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = sq
	sr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = sr
	ss = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184])))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = ss
	st = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183])))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = st
	Fn1679(m, b+7888, b+3648, b+3632)
	a = m.M
	i6 = m.ExcPending
	if i6 != 0 {
		goto a
	}
	su = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[185]))) = su
	sv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[186]))) = sv
	goto Y
bn:
	if base.F64_gt(ac, float64(0)) != 0 {
		goto dZ
	}
	cx = 0
d0:
	p = cx
	goto dS
dZ:
	cx = -1
	goto d0
bo:
	sj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = sj
	sk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = sk
	sl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184])))
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = sl
	sm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183])))
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = sm
	Fn2471(m, b+7888, b+3584, b+3568)
	a = m.M
	i5 = m.ExcPending
	if i5 != 0 {
		goto a
	}
	sn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[185]))) = sn
	so = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[186]))) = so
	goto Y
dT:
	if K&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(K)), float64(2.251799813685248e+15))
		goto X
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = int64(uint64(K)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = base.F64_convert_i32_u(base.I32_wrap_i64(K))
	goto X
dV:
	sJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = sJ
	sK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = sK
	Fn2465(m, b+7888, b+3536)
	a = m.M
	ja = m.ExcPending
	if ja != 0 {
		goto a
	}
	goto dW
bp:
	vp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[204])))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = vp
	vq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[203])))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = vq
	Fn3806(m, b+7888, b+2224, 371064, 1703024)
	a = m.M
	ki = m.ExcPending
	if ki != 0 {
		goto a
	}
	fa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181]))) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182]))) = fb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192]))) = fb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191]))) = fa
	goto f
dv:
	cD = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	cE = int32(*(*uint16)(unsafe.Add(a, uint32(cD<<1)+uint32(_consts[88]))))
	be = cD * 12
	aK = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[89])))
	jt = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[90])))
	if uint32(jt) <= uint32(aK) {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[89]))) = aK + cE
	ju = *(*int32)(unsafe.Add(a, _consts[91]))
	jv = 72
	*(*uint8)(unsafe.Add(a, uint32(ju+int32(uint32(aK)>>4)))) = uint8(jv)
	al = aK
d2:
	jx = 0
	cF = *(*int32)(unsafe.Add(a, _consts[0]))
	aL = cF + al
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = jx
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = 4
	cG = al + 16
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = cG
	*(*int32)(unsafe.Add(a, uint32(aL))) = 0
	base.MemoryFill(m, cF+cG, int32(0), int32(32))
	cH = c + al
	*(*int32)(unsafe.Add(a, uint32(cH))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[209]))) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[210]))) = base.F64_convert_i32_u(al)
d3:
	tF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = tF
	tG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = tG
	jy = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	if jy != 72 {
		goto d4
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179]))) = 1
	D5 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	jz = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(D5))))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[180]))) = base.F64_convert_i32_u(jz)
d5:
	tL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177])))
	if tL != 1 {
		goto bq
	}
	tM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179])))
	if tM != 1 {
		goto bq
	}
	D6 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[178])))
	D7 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[180])))
	if base.F64_lt(D6, D7) != 0 {
		goto br
	}
Z:
	j1 = *(*int32)(unsafe.Add(a, uint32(cH)))
	if j1 != 0 {
		goto d6
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
dw:
	sV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = sV
	sW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = sW
	Fn2465(m, b+7888, b+2464)
	a = m.M
	jf = m.ExcPending
	if jf != 0 {
		goto a
	}
	sX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179]))) = sX
	sY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[180]))) = sY
	goto dx
bh:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	if cz != 72 {
		goto d7
	}
	s5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191])))
	if s5 != 1 {
		goto aa
	}
	aw = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	if base.F64_gt(aw, float64(-1)) == 0 {
		goto bs
	}
	if base.F64_lt(aw, float64(4.294967296e+09)) == 0 {
		goto bs
	}
	q = base.I32_trunc_sat_f64_u(aw)
d8:
	if 2147483646 < uint32(q) {
		goto bt
	}
	if base.F64_ne(aw, base.F64_convert_i32_u(q)) != 0 {
		goto bt
	}
	D4 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	cB = base.I32_trunc_sat_f64_u(D4)
	cC = *(*int32)(unsafe.Add(a, _consts[0]))
	bd = cC + cB
	ji = *(*int32)(unsafe.Add(a, uint32(bd)))
	if uint32(ji) <= uint32(q) {
		goto d9
	}
	jj = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	if uint32(q) < uint32(jj) {
		goto ea
	}
d9:
	eQ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = eQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = eQ
l:
	eS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183]))) = eS
	s6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184]))) = s6
	if base.I32_wrap_i64(eS) != 0 {
		goto eb
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[266]))) = base.F64_convert_i32_u(cB)
	eT = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[265]))) = eT
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = eT
	s7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[266])))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = s7
	Fn2157(m, b+7888, b+2320, q)
	a = m.M
	jl = m.ExcPending
	if jl != 0 {
		goto a
	}
	s8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183]))) = s8
	s9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184]))) = s9
eb:
	ta = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181]))) = ta
	tb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182]))) = tb
ab:
	tv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182])))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = tv
	tw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181])))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = tw
	Fn2281(m, b+7888, b+2304)
	a = m.M
	jp = m.ExcPending
	if jp != 0 {
		goto a
	}
	eU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	if 1 < uint64(eU+-1) {
		goto ec
	}
	gx = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	gy = float64(0)
	if base.F64_gt(gx, gy)|base.F64_lt(gx, gy) != 1 {
		goto f
	}
ed:
	tz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = tz
	tA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = tA
	tB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = tB
	tC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = tC
	Fn2243(m, b+5584, b+2272, b+2256)
	a = m.M
	jr = m.ExcPending
	if jr != 0 {
		goto a
	}
	eV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[203])))
	if 1 < uint64(eV+-1) {
		goto ee
	}
	gz = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[204])))
	gA = float64(0)
	if base.F64_gt(gz, gA)|base.F64_lt(gz, gA) != 1 {
		goto ac
	}
	goto bp
bg:
	s1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177])))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = s1
	s2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178])))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = s2
	s3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[180])))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = s3
	s4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179])))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = s4
	jg = Fn3800(m, b+2448, b+2432)
	a = m.M
	jh = m.ExcPending
	if jh != 0 {
		goto a
	}
	if jg != -1 {
		goto f
	}
	goto bh
aa:
	tp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = tp
	tq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = tq
	tr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = tr
	ts = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = ts
	Fn2471(m, b+7888, b+2384, b+2368)
	a = m.M
	jo = m.ExcPending
	if jo != 0 {
		goto a
	}
	tt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181]))) = tt
	tu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182]))) = tu
	goto ab
d7:
	if cz&-129 != 67 {
		goto aa
	}
	ti = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191])))
	if ti != 1 {
		goto aa
	}
	tj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = tj
	tk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = tk
	tl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = tl
	tm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = tm
	Fn1679(m, b+7888, b+2416, b+2400)
	a = m.M
	jn = m.ExcPending
	if jn != 0 {
		goto a
	}
	tn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181]))) = tn
	to = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182]))) = to
	goto ab
bs:
	if base.F64_gt(aw, float64(0)) != 0 {
		goto ef
	}
	cA = 0
eg:
	q = cA
	goto d8
ef:
	cA = -1
	goto eg
bt:
	tc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = tc
	td = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = td
	te = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = te
	tf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = tf
	Fn2471(m, b+7888, b+2352, b+2336)
	a = m.M
	jm = m.ExcPending
	if jm != 0 {
		goto a
	}
	tg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181]))) = tg
	th = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182]))) = th
	goto ab
ea:
	jk = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	L = *(*int64)(unsafe.Add(a, uint32(cC+jk+q<<3)))
	if L == 0 {
		eR = 0
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = eR
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = eR
		goto l
	}
	if !(18444492273895866367 < uint64(L)) {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = L
		goto l
	}
	if L&4398046511104 != 0 {
		Fn3675(m, b+7888, L)
		a = m.M
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = int64(uint64(L)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = base.F64_convert_i32_u(base.I32_wrap_i64(L))
	goto l
ec:
	if eU == 0 {
		goto f
	}
	tx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = tx
	ty = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = ty
	jq = Fn3680(m, b+2288)
	a = m.M
	if jq == 0 {
		goto f
	}
	goto ed
ac:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
ee:
	if eV == 0 {
		goto ac
	}
	tD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[203])))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = tD
	tE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[204])))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = tE
	js = Fn3680(m, b+2240)
	a = m.M
	if js != 0 {
		goto bp
	}
	goto ac
d1:
	jw = Fn3696(m, cE, 72)
	a = m.M
	al = jw
	goto d2
d4:
	tH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = tH
	tI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = tI
	Fn2465(m, b+7888, b+912)
	a = m.M
	jA = m.ExcPending
	if jA != 0 {
		goto a
	}
	tJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179]))) = tJ
	tK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[180]))) = tK
	goto d5
br:
	cI = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	if cI != 72 {
		goto eh
	}
	tR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191])))
	if tR != 1 {
		goto ad
	}
	ax = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	if base.F64_gt(ax, float64(-1)) == 0 {
		goto bu
	}
	if base.F64_lt(ax, float64(4.294967296e+09)) == 0 {
		goto bu
	}
	r = base.I32_trunc_sat_f64_u(ax)
ei:
	if 2147483646 < uint32(r) {
		goto bv
	}
	if base.F64_ne(ax, base.F64_convert_i32_u(r)) != 0 {
		goto bv
	}
	D8 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	cK = base.I32_trunc_sat_f64_u(D8)
	cL = *(*int32)(unsafe.Add(a, _consts[0]))
	bf = cL + cK
	jD = *(*int32)(unsafe.Add(a, uint32(bf)))
	if uint32(jD) <= uint32(r) {
		goto ej
	}
	jE = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	if uint32(r) < uint32(jE) {
		goto ek
	}
ej:
	eW = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = eW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = eW
m:
	eY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183]))) = eY
	tS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184]))) = tS
	if base.I32_wrap_i64(eY) != 0 {
		goto el
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[286]))) = base.F64_convert_i32_u(cK)
	eZ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[283]))) = eZ
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = eZ
	tT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286])))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = tT
	Fn2157(m, b+7888, b+768, r)
	a = m.M
	jG = m.ExcPending
	if jG != 0 {
		goto a
	}
	tU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183]))) = tU
	tV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184]))) = tV
el:
	tW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181]))) = tW
	tX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182]))) = tX
ae:
	jK = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[181])))
	if jK != 72 {
		goto em
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183]))) = 1
	D9 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[182])))
	jL = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(D9))))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[184]))) = base.F64_convert_i32_u(jL)
en:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = 4611686018427387904
	e0 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e0
	ul = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183])))
	if ul != e0 {
		goto eo
	}
	Ea = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[184])))
	if base.F64_ge(Ea, float64(2)) == 0 {
		goto Z
	}
ep:
	uq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[209])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181]))) = uq
	ur = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[210])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182]))) = ur
	jP = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[191])))
	if jP == 1 {
		goto eq
	}
	us = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = us
	ut = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ut
	Fn1523(m, b+7888, b+704)
	a = m.M
	jQ = m.ExcPending
	if jQ != 0 {
		goto a
	}
	uu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191]))) = uu
	uv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192]))) = uv
eq:
	uw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184]))) = uw
	ux = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183]))) = ux
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191]))) = 1
	ad = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[184])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[192]))) = base.F64_add(ad, float64(1))
	cM = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	if cM != 72 {
		goto er
	}
	uy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183])))
	if uy != 1 {
		goto af
	}
	if base.F64_gt(ad, float64(-1)) == 0 {
		goto bw
	}
	if base.F64_lt(ad, float64(4.294967296e+09)) == 0 {
		goto bw
	}
	s = base.I32_trunc_sat_f64_u(ad)
es:
	if 2147483646 < uint32(s) {
		goto bx
	}
	if base.F64_ne(ad, base.F64_convert_i32_u(s)) != 0 {
		goto bx
	}
	Eb = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	cO = base.I32_trunc_sat_f64_u(Eb)
	cP = *(*int32)(unsafe.Add(a, _consts[0]))
	bg = cP + cO
	jR = *(*int32)(unsafe.Add(a, uint32(bg)))
	if uint32(jR) <= uint32(s) {
		goto et
	}
	jS = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	if uint32(s) < uint32(jS) {
		goto eu
	}
et:
	e1 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = e1
n:
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[187]))) = e3
	uz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[188]))) = uz
	if base.I32_wrap_i64(e3) != 0 {
		goto ev
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = base.F64_convert_i32_u(cO)
	e4 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287]))) = e4
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = e4
	uA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = uA
	Fn2157(m, b+7888, b+592, s)
	a = m.M
	jU = m.ExcPending
	if jU != 0 {
		goto a
	}
	uB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[187]))) = uB
	uC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[188]))) = uC
ev:
	uD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[187])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[185]))) = uD
	uE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[188])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[186]))) = uE
ag:
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[557]))) = e5
	uY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[558]))) = uY
	e6 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = e6
	if base.I32_wrap_i64(e5) != 72 {
		goto ew
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = 1
	Ec = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[558])))
	jY = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Ec))))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = base.F64_convert_i32_u(jY)
ex:
	u1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[558])))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = u1
	u2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[557])))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = u2
	u3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = u3
	u4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = u4
	u5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[186])))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = u5
	u6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[185])))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = u6
	Fn2466(m, b+9968, b+560, b+544, b+528)
	a = m.M
	j0 = m.ExcPending
	if j0 != 0 {
		goto a
	}
	goto d3
bq:
	tN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177])))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = tN
	tO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178])))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = tO
	tP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[180])))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = tP
	tQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179])))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = tQ
	jB = Fn3800(m, b+896, b+880)
	a = m.M
	jC = m.ExcPending
	if jC != 0 {
		goto a
	}
	if jB != -1 {
		goto Z
	}
	goto br
ad:
	ub = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ub
	uc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = uc
	ud = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ud
	ue = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ue
	Fn2471(m, b+7888, b+832, b+816)
	a = m.M
	jJ = m.ExcPending
	if jJ != 0 {
		goto a
	}
	uf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181]))) = uf
	ug = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182]))) = ug
	goto ae
eh:
	if cI&-129 != 67 {
		goto ad
	}
	t4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191])))
	if t4 != 1 {
		goto ad
	}
	t5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = t5
	t6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = t6
	t7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = t7
	t8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = t8
	Fn1679(m, b+7888, b+864, b+848)
	a = m.M
	jI = m.ExcPending
	if jI != 0 {
		goto a
	}
	t9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181]))) = t9
	ua = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182]))) = ua
	goto ae
bu:
	if base.F64_gt(ax, float64(0)) != 0 {
		goto ey
	}
	cJ = 0
ez:
	r = cJ
	goto ei
ey:
	cJ = -1
	goto ez
bv:
	tY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = tY
	tZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = tZ
	t0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = t0
	t1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = t1
	Fn2471(m, b+7888, b+800, b+784)
	a = m.M
	jH = m.ExcPending
	if jH != 0 {
		goto a
	}
	t2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181]))) = t2
	t3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182]))) = t3
	goto ae
ek:
	jF = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	N = *(*int64)(unsafe.Add(a, uint32(cL+jF+r<<3)))
	if N == 0 {
		eX = 0
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = eX
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = eX
		goto m
	}
	if !(18444492273895866367 < uint64(N)) {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = N
		goto m
	}
	if N&4398046511104 != 0 {
		Fn3675(m, b+7888, N)
		a = m.M
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = int64(uint64(N)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = base.F64_convert_i32_u(base.I32_wrap_i64(N))
	goto m
em:
	uh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182])))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = uh
	ui = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181])))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ui
	Fn2465(m, b+7888, b+752)
	a = m.M
	jM = m.ExcPending
	if jM != 0 {
		goto a
	}
	uj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183]))) = uj
	uk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184]))) = uk
	goto en
eo:
	um = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183])))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = um
	un = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184])))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = un
	uo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = uo
	up = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = up
	jN = Fn3800(m, b+736, b+720)
	a = m.M
	jO = m.ExcPending
	if jO != 0 {
		goto a
	}
	if 1 < uint32(jN) {
		goto Z
	}
	goto ep
af:
	uS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = uS
	uT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = uT
	uU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184])))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = uU
	uV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183])))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = uV
	Fn2471(m, b+7888, b+656, b+640)
	a = m.M
	jX = m.ExcPending
	if jX != 0 {
		goto a
	}
	uW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[185]))) = uW
	uX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[186]))) = uX
	goto ag
er:
	if cM&-129 != 67 {
		goto af
	}
	uL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183])))
	if uL != 1 {
		goto af
	}
	uM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = uM
	uN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = uN
	uO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184])))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = uO
	uP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183])))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = uP
	Fn1679(m, b+7888, b+688, b+672)
	a = m.M
	jW = m.ExcPending
	if jW != 0 {
		goto a
	}
	uQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[185]))) = uQ
	uR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[186]))) = uR
	goto ag
bw:
	if base.F64_gt(ad, float64(0)) != 0 {
		goto eA
	}
	cN = 0
eB:
	s = cN
	goto es
eA:
	cN = -1
	goto eB
bx:
	uF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = uF
	uG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = uG
	uH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184])))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = uH
	uI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183])))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = uI
	Fn2471(m, b+7888, b+624, b+608)
	a = m.M
	jV = m.ExcPending
	if jV != 0 {
		goto a
	}
	uJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[185]))) = uJ
	uK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[186]))) = uK
	goto ag
eu:
	jT = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	O = *(*int64)(unsafe.Add(a, uint32(cP+jT+s<<3)))
	if O == 0 {
		e2 = 0
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = e2
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = e2
		goto n
	}
	if !(18444492273895866367 < uint64(O)) {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = O
		goto n
	}
	if O&4398046511104 != 0 {
		Fn3675(m, b+7888, O)
		a = m.M
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = int64(uint64(O)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = base.F64_convert_i32_u(base.I32_wrap_i64(O))
	goto n
ew:
	uZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181])))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = uZ
	u0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182])))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = u0
	Fn2465(m, b+7888, b+576)
	a = m.M
	jZ = m.ExcPending
	if jZ != 0 {
		goto a
	}
	goto ex
d6:
	u7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = u7
	u8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[198])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = u8
	cQ = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	cR = int32(*(*uint16)(unsafe.Add(a, uint32(cQ<<1)+uint32(_consts[88]))))
	bh = cQ * 12
	aM = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[89])))
	j2 = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[90])))
	if uint32(j2) <= uint32(aM) {
		goto eC
	}
	*(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[89]))) = aM + cR
	j3 = *(*int32)(unsafe.Add(a, _consts[91]))
	j4 = 72
	*(*uint8)(unsafe.Add(a, uint32(j3+int32(uint32(aM)>>4)))) = uint8(j4)
	am = aM
eD:
	j6 = 0
	cS = *(*int32)(unsafe.Add(a, _consts[0]))
	aN = cS + am
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = j6
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = 4
	cT = am + 16
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = cT
	*(*int32)(unsafe.Add(a, uint32(aN))) = 0
	base.MemoryFill(m, cS+cT, int32(0), int32(32))
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(c+am))) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179]))) = 72
	gB = base.F64_convert_i32_u(am)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[180]))) = gB
	cV = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	cW = int32(*(*uint16)(unsafe.Add(a, uint32(cV<<1)+uint32(_consts[88]))))
	bi = cV * 12
	aO = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[89])))
	j7 = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[90])))
	if uint32(j7) <= uint32(aO) {
		goto eE
	}
	*(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[89]))) = aO + cW
	j8 = *(*int32)(unsafe.Add(a, _consts[91]))
	j9 = 72
	*(*uint8)(unsafe.Add(a, uint32(j8+int32(uint32(aO)>>4)))) = uint8(j9)
	an = aO
eF:
	kb = 0
	cX = *(*int32)(unsafe.Add(a, _consts[0]))
	aP = cX + an
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = kb
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = 4
	cY = an + 16
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = cY
	*(*int32)(unsafe.Add(a, uint32(aP))) = cU
	base.MemoryFill(m, cX+cY, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(c+an))) = 0
	e7 = 4690118031127347200
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = e7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181]))) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[182]))) = base.F64_convert_i32_u(an)
	e8 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = e8
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = e8
	u9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[210])))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = u9
	va = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[209])))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = va
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = e7
	Fn2269(m, b+7888, b+512, b+496)
	a = m.M
	kc = m.ExcPending
	if kc != 0 {
		goto a
	}
	vb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183]))) = vb
	vc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184]))) = vc
	cZ = 5
	Fn1511(m, b+7888, cZ)
	a = m.M
	vd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[186]))) = vd
	ve = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[185]))) = ve
	Ed = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[186])))
	f = c + base.I32_trunc_sat_f64_u(Ed)
	Ee = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[178])))
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = Ee
	vf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177])))
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = gB
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(vf)
	kd = 72
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(kd)
	Ef = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[182])))
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = Ef
	vg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181])))
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(vg)
	ke = 7
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(ke)
	Eg = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[184])))
	*(*float64)(unsafe.Add(a, uint32(f)+56)) = Eg
	vh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183])))
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(vh)
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(cZ)
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[559])))
	if c0 != 0 {
		goto eG
	}
	kf = Fn3774(m, 371312)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = base.F64_convert_i32_u(kf)
	e9 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = e9
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = e9
	vi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[186])))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = vi
	vj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[185])))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = vj
	vk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = vk
	Fn2020(m, b+7888, b+480, 1699640, b+464)
	a = m.M
	kg = m.ExcPending
	if kg != 0 {
		goto a
	}
eH:
	vl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[194])))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = vl
	vm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = vm
	vn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[186])))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = vn
	vo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[185])))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = vo
	Fn2239(m, b+7888, b+448, b+432)
	a = m.M
	kh = m.ExcPending
	if kh != 0 {
		goto a
	}
	goto y
eC:
	j5 = Fn3696(m, cR, 72)
	a = m.M
	am = j5
	goto eD
eE:
	ka = Fn3696(m, cW, 72)
	a = m.M
	an = ka
	goto eF
eG:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(c0)
	goto eH
dy:
	km = Fn3696(m, c2, 72)
	a = m.M
	ao = km
	goto dz
dB:
	vt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = vt
	vu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = vu
	Fn2465(m, b+7888, b+2208)
	a = m.M
	kq = m.ExcPending
	if kq != 0 {
		goto a
	}
	vv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179]))) = vv
	vw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[180]))) = vw
	goto dC
bj:
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	if c6 != 72 {
		goto eI
	}
	vD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191])))
	if vD != 1 {
		goto ah
	}
	ay = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	if base.F64_gt(ay, float64(-1)) == 0 {
		goto by
	}
	if base.F64_lt(ay, float64(4.294967296e+09)) == 0 {
		goto by
	}
	t = base.I32_trunc_sat_f64_u(ay)
eJ:
	if 2147483646 < uint32(t) {
		goto bz
	}
	if base.F64_ne(ay, base.F64_convert_i32_u(t)) != 0 {
		goto bz
	}
	Ek = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	c8 = base.I32_trunc_sat_f64_u(Ek)
	c9 = *(*int32)(unsafe.Add(a, _consts[0]))
	bk = c9 + c8
	kt = *(*int32)(unsafe.Add(a, uint32(bk)))
	if uint32(kt) <= uint32(t) {
		goto eK
	}
	ku = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	if uint32(t) < uint32(ku) {
		goto eL
	}
eK:
	fc = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = fc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = fc
o:
	fe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183]))) = fe
	vE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184]))) = vE
	if base.I32_wrap_i64(fe) != 0 {
		goto eM
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = base.F64_convert_i32_u(c8)
	ff = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[267]))) = ff
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = ff
	vF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = vF
	Fn2157(m, b+7888, b+2064, t)
	a = m.M
	kw = m.ExcPending
	if kw != 0 {
		goto a
	}
	vG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183]))) = vG
	vH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184]))) = vH
eM:
	vI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181]))) = vI
	vJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182]))) = vJ
ai:
	kA = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[181])))
	if kA != 72 {
		goto eN
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183]))) = 1
	El = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[182])))
	kB = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(El))))
	gC = base.F64_convert_i32_u(kB)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[184]))) = gC
	gE = gC
eO:
	if base.F64_ne(gE, float64(2)) != 0 {
		goto c
	}
eP:
	da = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	if da != 72 {
		goto eQ
	}
	v6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191])))
	if v6 != 1 {
		goto aj
	}
	az = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	if base.F64_gt(az, float64(-1)) == 0 {
		goto bA
	}
	if base.F64_lt(az, float64(4.294967296e+09)) == 0 {
		goto bA
	}
	u = base.I32_trunc_sat_f64_u(az)
eR:
	if 2147483646 < uint32(u) {
		goto bB
	}
	if base.F64_ne(az, base.F64_convert_i32_u(u)) != 0 {
		goto bB
	}
	Em = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	dc = base.I32_trunc_sat_f64_u(Em)
	dd = *(*int32)(unsafe.Add(a, _consts[0]))
	bl = dd + dc
	kD = *(*int32)(unsafe.Add(a, uint32(bl)))
	if uint32(kD) <= uint32(u) {
		goto eS
	}
	kE = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	if uint32(u) < uint32(kE) {
		goto eT
	}
eS:
	fg = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = fg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = fg
p:
	fi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183]))) = fi
	v7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184]))) = v7
	if base.I32_wrap_i64(fi) != 0 {
		goto eU
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[268]))) = base.F64_convert_i32_u(dc)
	fj = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = fj
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = fj
	v8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268])))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = v8
	Fn2157(m, b+7888, b+1936, u)
	a = m.M
	kG = m.ExcPending
	if kG != 0 {
		goto a
	}
	v9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183]))) = v9
	wa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184]))) = wa
eU:
	wb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181]))) = wb
	wc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182]))) = wc
ak:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184]))) = 0
	kK = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[181])))
	if kK != 195 {
		goto bC
	}
	En = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[182])))
	de = c + base.I32_trunc_sat_f64_u(En)
	kL = *(*int32)(unsafe.Add(a, uint32(de)))
	if kL < 1 {
		goto bC
	}
	kM = int32(*(*uint8)(unsafe.Add(a, uint32(de)+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[185]))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[186]))) = base.F64_convert_i32_u(kM)
eV:
	wC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[186])))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = wC
	wD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[185])))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = wD
	Fn2274(m, b+7888, b+1888)
	a = m.M
	kO = m.ExcPending
	if kO != 0 {
		goto a
	}
	fk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	if 1 < uint64(fk+-1) {
		goto eW
	}
	gF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	gG = float64(0)
	if base.F64_gt(gF, gG)|base.F64_lt(gF, gG) != 1 {
		goto c
	}
eX:
	df = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	if df != 72 {
		goto eY
	}
	wG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191])))
	if wG != 1 {
		goto al
	}
	aA = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	if base.F64_gt(aA, float64(-1)) == 0 {
		goto bD
	}
	if base.F64_lt(aA, float64(4.294967296e+09)) == 0 {
		goto bD
	}
	v = base.I32_trunc_sat_f64_u(aA)
eZ:
	if 2147483646 < uint32(v) {
		goto bE
	}
	if base.F64_ne(aA, base.F64_convert_i32_u(v)) != 0 {
		goto bE
	}
	Eo = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	dh = base.I32_trunc_sat_f64_u(Eo)
	di = *(*int32)(unsafe.Add(a, _consts[0]))
	bm = di + dh
	kQ = *(*int32)(unsafe.Add(a, uint32(bm)))
	if uint32(kQ) <= uint32(v) {
		goto e0
	}
	kR = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	if uint32(v) < uint32(kR) {
		goto e1
	}
e0:
	fl = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = fl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = fl
q:
	fn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183]))) = fn
	wH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184]))) = wH
	if base.I32_wrap_i64(fn) != 0 {
		goto e2
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[270]))) = base.F64_convert_i32_u(dh)
	fo = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269]))) = fo
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = fo
	wI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[270])))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = wI
	Fn2157(m, b+7888, b+1760, v)
	a = m.M
	kT = m.ExcPending
	if kT != 0 {
		goto a
	}
	wJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183]))) = wJ
	wK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184]))) = wK
e2:
	wL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181]))) = wL
	wM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182]))) = wM
am:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184]))) = 4607182418800017408
	kX = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[181])))
	if kX != 195 {
		goto bF
	}
	Ep = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[182])))
	dj = c + base.I32_trunc_sat_f64_u(Ep)
	kY = *(*int32)(unsafe.Add(a, uint32(dj)))
	if kY < 2 {
		goto bF
	}
	kZ = int32(*(*uint8)(unsafe.Add(a, uint32(dj)+5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[185]))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[186]))) = base.F64_convert_i32_u(kZ)
e3:
	xc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[185])))
	gH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[186])))
	if 33030144 <= uint32(b+7888) {
		goto bG
	}
	k1 = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(k1-(b+7888)) < 131073 {
		goto bG
	}
	Fn1427(m, b+7888)
	a = m.M
	k2 = m.ExcPending
	if k2 != 0 {
		goto a
	}
bG:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[538]))) = 4631952216750555136
	fp = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[539]))) = fp
	if xc != fp {
		goto e4
	}
	if base.F64_ge(gH, float64(48)) == 0 {
		goto c
	}
	if base.F64_le(gH, float64(57)) == 0 {
		goto c
	}
e5:
	k7 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[191])))
	if k7 == 1 {
		goto e6
	}
	xj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = xj
	xk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = xk
	Fn1523(m, b+7888, b+1648)
	a = m.M
	k8 = m.ExcPending
	if k8 != 0 {
		goto a
	}
	xl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191]))) = xl
	xm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192]))) = xm
e6:
	xn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182]))) = xn
	xo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181]))) = xo
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191]))) = 1
	ae = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[182])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[192]))) = base.F64_add(ae, float64(1))
	dk = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	if dk != 72 {
		goto e7
	}
	xp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181])))
	if xp != 1 {
		goto an
	}
	if base.F64_gt(ae, float64(-1)) == 0 {
		goto bH
	}
	if base.F64_lt(ae, float64(4.294967296e+09)) == 0 {
		goto bH
	}
	w = base.I32_trunc_sat_f64_u(ae)
e8:
	if 2147483646 < uint32(w) {
		goto bI
	}
	if base.F64_ne(ae, base.F64_convert_i32_u(w)) != 0 {
		goto bI
	}
	Eq = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	dm = base.I32_trunc_sat_f64_u(Eq)
	dn = *(*int32)(unsafe.Add(a, _consts[0]))
	bn = dn + dm
	k9 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if uint32(k9) <= uint32(w) {
		goto e9
	}
	la = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	if uint32(w) < uint32(la) {
		goto fa
	}
e9:
	fs = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = fs
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = fs
r:
	fu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[185]))) = fu
	xq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[186]))) = xq
	if base.I32_wrap_i64(fu) != 0 {
		goto fb
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[272]))) = base.F64_convert_i32_u(dm)
	fv = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[271]))) = fv
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = fv
	xr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[272])))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = xr
	Fn2157(m, b+7888, b+1536, w)
	a = m.M
	lc = m.ExcPending
	if lc != 0 {
		goto a
	}
	xs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[185]))) = xs
	xt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[186]))) = xt
fb:
	xu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[185])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183]))) = xu
	xv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[186])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184]))) = xv
ao:
	xP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = xP
	xQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = xQ
	do = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	dp = int32(*(*uint16)(unsafe.Add(a, uint32(do<<1)+uint32(_consts[88]))))
	bo = do * 12
	aS = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[89])))
	lg = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[90])))
	if uint32(lg) <= uint32(aS) {
		goto fc
	}
	*(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[89]))) = aS + dp
	lh = *(*int32)(unsafe.Add(a, _consts[91]))
	li = 72
	*(*uint8)(unsafe.Add(a, uint32(lh+int32(uint32(aS)>>4)))) = uint8(li)
	ap = aS
fd:
	lk = 0
	dq = *(*int32)(unsafe.Add(a, _consts[0]))
	aT = dq + ap
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = lk
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = 4
	dr = ap + 16
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = dr
	*(*int32)(unsafe.Add(a, uint32(aT))) = 0
	base.MemoryFill(m, dq+dr, int32(0), int32(32))
	ds = c + ap
	*(*int32)(unsafe.Add(a, uint32(ds))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[207]))) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[208]))) = base.F64_convert_i32_u(ap)
fe:
	xR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181]))) = xR
	xS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182]))) = xS
	ll = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	if ll != 72 {
		goto ff
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183]))) = 1
	Er = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	lm = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Er))))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[184]))) = base.F64_convert_i32_u(lm)
fg:
	xX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181])))
	if xX != 1 {
		goto bJ
	}
	xY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183])))
	if xY != 1 {
		goto bJ
	}
	Es = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[182])))
	Et = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[184])))
	if base.F64_lt(Es, Et) != 0 {
		goto bK
	}
ap:
	lP = *(*int32)(unsafe.Add(a, uint32(ds)))
	if lP != 0 {
		goto fh
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
bi:
	vz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177])))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = vz
	vA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178])))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = vA
	vB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[180])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = vB
	vC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179])))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = vC
	kr = Fn3800(m, b+2192, b+2176)
	a = m.M
	ks = m.ExcPending
	if ks != 0 {
		goto a
	}
	if kr != -1 {
		goto c
	}
	goto bj
ah:
	vX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = vX
	vY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = vY
	vZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = vZ
	v0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = v0
	Fn2471(m, b+7888, b+2128, b+2112)
	a = m.M
	kz = m.ExcPending
	if kz != 0 {
		goto a
	}
	v1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181]))) = v1
	v2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182]))) = v2
	goto ai
eI:
	if c6&-129 != 67 {
		goto ah
	}
	vQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191])))
	if vQ != 1 {
		goto ah
	}
	vR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = vR
	vS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = vS
	vT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = vT
	vU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = vU
	Fn1679(m, b+7888, b+2160, b+2144)
	a = m.M
	ky = m.ExcPending
	if ky != 0 {
		goto a
	}
	vV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181]))) = vV
	vW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182]))) = vW
	goto ai
by:
	if base.F64_gt(ay, float64(0)) != 0 {
		goto fi
	}
	c7 = 0
fj:
	t = c7
	goto eJ
fi:
	c7 = -1
	goto fj
bz:
	vK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = vK
	vL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = vL
	vM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = vM
	vN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = vN
	Fn2471(m, b+7888, b+2096, b+2080)
	a = m.M
	kx = m.ExcPending
	if kx != 0 {
		goto a
	}
	vO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181]))) = vO
	vP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182]))) = vP
	goto ai
eL:
	kv = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	P = *(*int64)(unsafe.Add(a, uint32(c9+kv+t<<3)))
	if P == 0 {
		fd = 0
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = fd
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = fd
		goto o
	}
	if !(18444492273895866367 < uint64(P)) {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = P
		goto o
	}
	if P&4398046511104 != 0 {
		Fn3675(m, b+7888, P)
		a = m.M
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = int64(uint64(P)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = base.F64_convert_i32_u(base.I32_wrap_i64(P))
	goto o
fk:
	if base.I32_wrap_i64(bD) != 1 {
		goto c
	}
	if base.I32_trunc_sat_f64_u(gD) != 2 {
		goto c
	}
	goto eP
eN:
	v3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182])))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = v3
	v4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181])))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = v4
	Fn2465(m, b+7888, b+2048)
	a = m.M
	kC = m.ExcPending
	if kC != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183]))) = bD
	v5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184]))) = v5
	gD = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[184])))
	if bD != 1 {
		goto fk
	}
	gE = gD
	goto eO
aj:
	wq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = wq
	wr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = wr
	ws = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = ws
	wt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = wt
	Fn2471(m, b+7888, b+2000, b+1984)
	a = m.M
	kJ = m.ExcPending
	if kJ != 0 {
		goto a
	}
	wu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181]))) = wu
	wv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182]))) = wv
	goto ak
eQ:
	if da&-129 != 67 {
		goto aj
	}
	wj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191])))
	if wj != 1 {
		goto aj
	}
	wk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = wk
	wl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = wl
	wm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = wm
	wn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = wn
	Fn1679(m, b+7888, b+2032, b+2016)
	a = m.M
	kI = m.ExcPending
	if kI != 0 {
		goto a
	}
	wo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181]))) = wo
	wp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182]))) = wp
	goto ak
bA:
	if base.F64_gt(az, float64(0)) != 0 {
		goto fl
	}
	db = 0
fm:
	u = db
	goto eR
fl:
	db = -1
	goto fm
bB:
	wd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = wd
	we = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = we
	wf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = wf
	wg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = wg
	Fn2471(m, b+7888, b+1968, b+1952)
	a = m.M
	kH = m.ExcPending
	if kH != 0 {
		goto a
	}
	wh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181]))) = wh
	wi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182]))) = wi
	goto ak
eT:
	kF = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	Q = *(*int64)(unsafe.Add(a, uint32(dd+kF+u<<3)))
	if Q == 0 {
		fh = 0
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = fh
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = fh
		goto p
	}
	if !(18444492273895866367 < uint64(Q)) {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Q
		goto p
	}
	if Q&4398046511104 != 0 {
		Fn3675(m, b+7888, Q)
		a = m.M
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = int64(uint64(Q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = base.F64_convert_i32_u(base.I32_wrap_i64(Q))
	goto p
bC:
	ww = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182])))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = ww
	wx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181])))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = wx
	wy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184])))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = wy
	wz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183])))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = wz
	Fn2462(m, b+7888, b+1920, b+1904)
	a = m.M
	kN = m.ExcPending
	if kN != 0 {
		goto a
	}
	wA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[185]))) = wA
	wB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[186]))) = wB
	goto eV
eW:
	if fk == 0 {
		goto c
	}
	wE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = wE
	wF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = wF
	kP = Fn3680(m, b+1872)
	a = m.M
	if kP == 0 {
		goto c
	}
	goto eX
al:
	w0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = w0
	w1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = w1
	w2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = w2
	w3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = w3
	Fn2471(m, b+7888, b+1824, b+1808)
	a = m.M
	kW = m.ExcPending
	if kW != 0 {
		goto a
	}
	w4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181]))) = w4
	w5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182]))) = w5
	goto am
eY:
	if df&-129 != 67 {
		goto al
	}
	wT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191])))
	if wT != 1 {
		goto al
	}
	wU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = wU
	wV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = wV
	wW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = wW
	wX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = wX
	Fn1679(m, b+7888, b+1856, b+1840)
	a = m.M
	kV = m.ExcPending
	if kV != 0 {
		goto a
	}
	wY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181]))) = wY
	wZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182]))) = wZ
	goto am
bD:
	if base.F64_gt(aA, float64(0)) != 0 {
		goto fn
	}
	dg = 0
fo:
	v = dg
	goto eZ
fn:
	dg = -1
	goto fo
bE:
	wN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = wN
	wO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = wO
	wP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = wP
	wQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = wQ
	Fn2471(m, b+7888, b+1792, b+1776)
	a = m.M
	kU = m.ExcPending
	if kU != 0 {
		goto a
	}
	wR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181]))) = wR
	wS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182]))) = wS
	goto am
e1:
	kS = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	R = *(*int64)(unsafe.Add(a, uint32(di+kS+v<<3)))
	if R == 0 {
		fm = 0
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = fm
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = fm
		goto q
	}
	if !(18444492273895866367 < uint64(R)) {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = R
		goto q
	}
	if R&4398046511104 != 0 {
		Fn3675(m, b+7888, R)
		a = m.M
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = int64(uint64(R)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = base.F64_convert_i32_u(base.I32_wrap_i64(R))
	goto q
bF:
	w6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182])))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = w6
	w7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181])))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = w7
	w8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184])))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = w8
	w9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183])))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = w9
	Fn2462(m, b+7888, b+1744, b+1728)
	a = m.M
	k0 = m.ExcPending
	if k0 != 0 {
		goto a
	}
	xa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[185]))) = xa
	xb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[186]))) = xb
	goto e3
e4:
	xd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[185])))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = xd
	xe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[186])))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = xe
	xf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[538])))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = xf
	xg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[539])))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = xg
	k3 = Fn3800(m, b+1712, b+1696)
	a = m.M
	k4 = m.ExcPending
	if k4 != 0 {
		goto a
	}
	if 2 <= uint32(k3) {
		goto c
	}
	fq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[539]))) = fq
	xh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[186])))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = xh
	xi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[185])))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = xi
	fr = 4633218854145753088
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[538]))) = fr
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = fr
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = fq
	k5 = Fn3800(m, b+1680, b+1664)
	a = m.M
	k6 = m.ExcPending
	if k6 != 0 {
		goto a
	}
	if 0 < k5 {
		goto c
	}
	goto e5
an:
	xJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = xJ
	xK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = xK
	xL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182])))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = xL
	xM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181])))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = xM
	Fn2471(m, b+7888, b+1600, b+1584)
	a = m.M
	lf = m.ExcPending
	if lf != 0 {
		goto a
	}
	xN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183]))) = xN
	xO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184]))) = xO
	goto ao
e7:
	if dk&-129 != 67 {
		goto an
	}
	xC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181])))
	if xC != 1 {
		goto an
	}
	xD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = xD
	xE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = xE
	xF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182])))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = xF
	xG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181])))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = xG
	Fn1679(m, b+7888, b+1632, b+1616)
	a = m.M
	le = m.ExcPending
	if le != 0 {
		goto a
	}
	xH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183]))) = xH
	xI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184]))) = xI
	goto ao
bH:
	if base.F64_gt(ae, float64(0)) != 0 {
		goto fp
	}
	dl = 0
fq:
	w = dl
	goto e8
fp:
	dl = -1
	goto fq
bI:
	xw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = xw
	xx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = xx
	xy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182])))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = xy
	xz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181])))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = xz
	Fn2471(m, b+7888, b+1568, b+1552)
	a = m.M
	ld = m.ExcPending
	if ld != 0 {
		goto a
	}
	xA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183]))) = xA
	xB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184]))) = xB
	goto ao
fa:
	lb = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	S = *(*int64)(unsafe.Add(a, uint32(dn+lb+w<<3)))
	if S == 0 {
		ft = 0
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ft
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = ft
		goto r
	}
	if !(18444492273895866367 < uint64(S)) {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = S
		goto r
	}
	if S&4398046511104 != 0 {
		Fn3675(m, b+7888, S)
		a = m.M
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = int64(uint64(S)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = base.F64_convert_i32_u(base.I32_wrap_i64(S))
	goto r
fc:
	lj = Fn3696(m, dp, 72)
	a = m.M
	ap = lj
	goto fd
ff:
	xT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = xT
	xU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = xU
	Fn2465(m, b+7888, b+1520)
	a = m.M
	ln = m.ExcPending
	if ln != 0 {
		goto a
	}
	xV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183]))) = xV
	xW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184]))) = xW
	goto fg
bK:
	dt = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	if dt != 72 {
		goto fr
	}
	x3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191])))
	if x3 != 1 {
		goto aq
	}
	aB = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	if base.F64_gt(aB, float64(-1)) == 0 {
		goto bL
	}
	if base.F64_lt(aB, float64(4.294967296e+09)) == 0 {
		goto bL
	}
	x = base.I32_trunc_sat_f64_u(aB)
fs:
	if 2147483646 < uint32(x) {
		goto bM
	}
	if base.F64_ne(aB, base.F64_convert_i32_u(x)) != 0 {
		goto bM
	}
	Eu = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	dv = base.I32_trunc_sat_f64_u(Eu)
	bp = c + dv
	lq = *(*int32)(unsafe.Add(a, uint32(bp)))
	if uint32(lq) <= uint32(x) {
		goto ar
	}
	lr = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	if uint32(lr) <= uint32(x) {
		goto ar
	}
	ls = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	T = *(*int64)(unsafe.Add(a, uint32(c+ls+x<<3)))
	if T == 0 {
		goto ar
	}
	if 18444492273895866367 < uint64(T) {
		goto ft
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = T
as:
	fx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[187]))) = fx
	yn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[188]))) = yn
	if base.I32_wrap_i64(fx) != 0 {
		goto fu
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[274]))) = base.F64_convert_i32_u(dv)
	fy = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[273]))) = fy
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = fy
	yo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274])))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = yo
	Fn2157(m, b+7888, b+1376, x)
	a = m.M
	lw = m.ExcPending
	if lw != 0 {
		goto a
	}
	yp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[187]))) = yp
	yq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[188]))) = yq
fu:
	yr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[187])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[185]))) = yr
	ys = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[188])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[186]))) = ys
at:
	lx = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[185])))
	if lx != 72 {
		goto fv
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[187]))) = 1
	Ev = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[186])))
	ly = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Ev))))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[188]))) = base.F64_convert_i32_u(ly)
fw:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = 4613937818241073152
	fz = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = fz
	yx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[187])))
	if yx != fz {
		goto fx
	}
	Ew = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[188])))
	if base.F64_ge(Ew, float64(3)) == 0 {
		goto ap
	}
fy:
	yC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[207])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[185]))) = yC
	yD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[186]))) = yD
	lC = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[191])))
	if lC == 1 {
		goto fz
	}
	yE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = yE
	yF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = yF
	Fn1523(m, b+7888, b+1312)
	a = m.M
	lD = m.ExcPending
	if lD != 0 {
		goto a
	}
	yG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191]))) = yG
	yH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192]))) = yH
fz:
	yI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[188]))) = yI
	yJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[187]))) = yJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191]))) = 1
	af = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[188])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[192]))) = base.F64_add(af, float64(1))
	dw = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	if dw != 72 {
		goto fA
	}
	yK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[187])))
	if yK != 1 {
		goto au
	}
	if base.F64_gt(af, float64(-1)) == 0 {
		goto bN
	}
	if base.F64_lt(af, float64(4.294967296e+09)) == 0 {
		goto bN
	}
	y = base.I32_trunc_sat_f64_u(af)
fB:
	if 2147483646 < uint32(y) {
		goto bO
	}
	if base.F64_ne(af, base.F64_convert_i32_u(y)) != 0 {
		goto bO
	}
	Ex = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	dy = base.I32_trunc_sat_f64_u(Ex)
	bq = c + dy
	lE = *(*int32)(unsafe.Add(a, uint32(bq)))
	if uint32(lE) <= uint32(y) {
		goto s
	}
	lF = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	if uint32(lF) <= uint32(y) {
		goto s
	}
	lG = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	U = *(*int64)(unsafe.Add(a, uint32(c+lG+y<<3)))
	if U == 0 {
		goto s
	}
	if 18444492273895866367 < uint64(U) {
		goto fC
	}
	bP = base.F64_reinterpret_i64(U)
	bF = 1
bP:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[557]))) = bF
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[558]))) = bP
	EA = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	lL = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[207])))
	fB = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = fB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = fB
	if lL != 72 {
		goto fD
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = 1
	lM = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(EA))))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = base.F64_convert_i32_u(lM)
fE:
	y3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = y3
	y4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[207])))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = y4
	y5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = y5
	y6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = y6
	y7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[558])))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = y7
	y8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[557])))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = y8
	Fn2466(m, b+9968, b+1168, b+1152, b+1136)
	a = m.M
	lO = m.ExcPending
	if lO != 0 {
		goto a
	}
	goto fe
bJ:
	xZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181])))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = xZ
	x0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182])))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = x0
	x1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184])))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = x1
	x2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183])))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = x2
	lo = Fn3800(m, b+1504, b+1488)
	a = m.M
	lp = m.ExcPending
	if lp != 0 {
		goto a
	}
	if lo != -1 {
		goto ap
	}
	goto bK
ar:
	fw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = fw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = fw
	goto as
aq:
	yh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = yh
	yi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = yi
	yj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = yj
	yk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = yk
	Fn2471(m, b+7888, b+1440, b+1424)
	a = m.M
	lv = m.ExcPending
	if lv != 0 {
		goto a
	}
	yl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[185]))) = yl
	ym = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[186]))) = ym
	goto at
fr:
	if dt&-129 != 67 {
		goto aq
	}
	ya = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191])))
	if ya != 1 {
		goto aq
	}
	yb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = yb
	yc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = yc
	yd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = yd
	ye = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = ye
	Fn1679(m, b+7888, b+1472, b+1456)
	a = m.M
	lu = m.ExcPending
	if lu != 0 {
		goto a
	}
	yf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[185]))) = yf
	yg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[186]))) = yg
	goto at
bL:
	if base.F64_gt(aB, float64(0)) != 0 {
		goto fF
	}
	du = 0
fG:
	x = du
	goto fs
fF:
	du = -1
	goto fG
bM:
	x4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = x4
	x5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = x5
	x6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = x6
	x7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = x7
	Fn2471(m, b+7888, b+1408, b+1392)
	a = m.M
	lt = m.ExcPending
	if lt != 0 {
		goto a
	}
	x8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[185]))) = x8
	x9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[186]))) = x9
	goto at
ft:
	if T&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(T)), float64(2.251799813685248e+15))
		goto as
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = int64(uint64(T)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = base.F64_convert_i32_u(base.I32_wrap_i64(T))
	goto as
fv:
	yt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[186])))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = yt
	yu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[185])))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = yu
	Fn2465(m, b+7888, b+1360)
	a = m.M
	lz = m.ExcPending
	if lz != 0 {
		goto a
	}
	yv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[187]))) = yv
	yw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[188]))) = yw
	goto fw
fx:
	yy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[187])))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = yy
	yz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[188])))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = yz
	yA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = yA
	yB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = yB
	lA = Fn3800(m, b+1344, b+1328)
	a = m.M
	lB = m.ExcPending
	if lB != 0 {
		goto a
	}
	if 1 < uint32(lA) {
		goto ap
	}
	goto fy
t:
	y0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	Ez = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	bP = Ez
	bF = y0
	goto bP
au:
	yW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = yW
	yX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = yX
	yY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[188])))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = yY
	yZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[187])))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = yZ
	Fn2471(m, b+7888, b+1264, b+1248)
	a = m.M
	lK = m.ExcPending
	if lK != 0 {
		goto a
	}
	goto t
fA:
	if dw&-129 != 67 {
		goto au
	}
	yR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[187])))
	if yR != 1 {
		goto au
	}
	yS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = yS
	yT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = yT
	yU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[188])))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = yU
	yV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[187])))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = yV
	Fn1679(m, b+7888, b+1296, b+1280)
	a = m.M
	lJ = m.ExcPending
	if lJ != 0 {
		goto a
	}
	goto t
bN:
	if base.F64_gt(af, float64(0)) != 0 {
		goto fH
	}
	dx = 0
fI:
	y = dx
	goto fB
fH:
	dx = -1
	goto fI
bO:
	yN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = yN
	yO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = yO
	yP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[188])))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = yP
	yQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[187])))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = yQ
	Fn2471(m, b+7888, b+1232, b+1216)
	a = m.M
	lI = m.ExcPending
	if lI != 0 {
		goto a
	}
	goto t
s:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[276]))) = base.F64_convert_i32_u(dy)
	fA = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275]))) = fA
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = fA
	yM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[276])))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = yM
	Fn2157(m, b+7888, b+1200, y)
	a = m.M
	lH = m.ExcPending
	if lH != 0 {
		goto a
	}
	goto t
fC:
	if U&4398046511104 == 0 {
		goto fJ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(U)), float64(2.251799813685248e+15))
	yL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	Ey = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	gI = Ey
	bE = yL
fK:
	if base.I32_wrap_i64(bE) != 0 {
		bP = gI
		bF = bE
		goto bP
	}
	goto s
fJ:
	gI = base.F64_convert_i32_u(base.I32_wrap_i64(U))
	bE = int64(uint64(U)>>43) & 255
	goto fK
fD:
	y1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[207])))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = y1
	y2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = y2
	Fn2465(m, b+7888, b+1184)
	a = m.M
	lN = m.ExcPending
	if lN != 0 {
		goto a
	}
	goto fE
fh:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181]))) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[182]))) = bO
	lQ = 2
	dz = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	dA = int32(*(*uint16)(unsafe.Add(a, uint32(dz<<1)+uint32(_consts[88]))))
	br = dz * 12
	aU = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[89])))
	lR = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[90])))
	if uint32(lR) <= uint32(aU) {
		goto fL
	}
	*(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[89]))) = aU + dA
	lS = *(*int32)(unsafe.Add(a, _consts[91]))
	lT = 72
	*(*uint8)(unsafe.Add(a, uint32(lS+int32(uint32(aU)>>4)))) = uint8(lT)
	Z = aU
fM:
	dB = 0
	lV = *(*int32)(unsafe.Add(a, _consts[0]))
	aV = lV + Z
	*(*int32)(unsafe.Add(a, uint32(aV)+12)) = dB
	*(*int32)(unsafe.Add(a, uint32(aV)+8)) = lQ
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = Z + 16
	*(*int32)(unsafe.Add(a, uint32(aV))) = dB
	y9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[205])))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = y9
	za = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[206])))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = za
	Fn3768(m, Z, 0, b+1120)
	a = m.M
	fC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[279]))) = fC
	fD = 4690118031127347200
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = fD
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = fD
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = fC
	zb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = zb
	zc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[207])))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = zc
	Fn2269(m, b+5120, b+1104, b+1088)
	a = m.M
	lW = m.ExcPending
	if lW != 0 {
		goto a
	}
	zd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[277])))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = zd
	ze = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[278])))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ze
	Fn3771(m, Z, 1, b+1072)
	a = m.M
	fE = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183]))) = fE
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[184]))) = base.F64_convert_i32_u(Z)
	fF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[560]))) = fF
	zf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[561]))) = zf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[557]))) = fE
	zg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[558]))) = zg
	fG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = fG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = fG
	if base.I32_wrap_i64(fF) != 72 {
		goto fN
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = 1
	EB = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[561])))
	lX = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(EB))))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = base.F64_convert_i32_u(lX)
fO:
	zj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[561])))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = zj
	zk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[560])))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = zk
	zl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = zl
	zm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = zm
	zn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[558])))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = zn
	zo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[557])))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = zo
	Fn2466(m, b+9968, b+1040, b+1024, b+1008)
	a = m.M
	lZ = m.ExcPending
	if lZ != 0 {
		goto a
	}
	goto dA
fL:
	lU = Fn3696(m, dA, 72)
	a = m.M
	Z = lU
	goto fM
fN:
	zh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181])))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = zh
	zi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182])))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = zi
	Fn2465(m, b+7888, b+1056)
	a = m.M
	lY = m.ExcPending
	if lY != 0 {
		goto a
	}
	goto fO
Q:
	l3 = *(*int32)(unsafe.Add(a, uint32(c5)))
	if l3 != 0 {
		goto bk
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
dD:
	if fH == 0 {
		goto Q
	}
	zp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[203])))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = zp
	zq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[204])))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = zq
	l2 = Fn3680(m, b+992)
	a = m.M
	if l2 != 0 {
		goto bk
	}
	goto Q
dE:
	l7 = Fn3696(m, dD, 72)
	a = m.M
	aq = l7
	goto dF
dG:
	*(*uint16)(unsafe.Add(a, uint32(dJ)+6)) = uint16(dK)
	goto dH
dm:
	zF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = zF
	zG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = zG
	Fn2465(m, b+7888, b+3472)
	a = m.M
	me = m.ExcPending
	if me != 0 {
		goto a
	}
	zH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179]))) = zH
	zI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[180]))) = zI
	goto dn
be:
	dL = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	if dL != 72 {
		goto fP
	}
	zP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191])))
	if zP != 1 {
		goto av
	}
	aC = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	if base.F64_gt(aC, float64(-1)) == 0 {
		goto bQ
	}
	if base.F64_lt(aC, float64(4.294967296e+09)) == 0 {
		goto bQ
	}
	z = base.I32_trunc_sat_f64_u(aC)
fQ:
	if 2147483646 < uint32(z) {
		goto bR
	}
	if base.F64_ne(aC, base.F64_convert_i32_u(z)) != 0 {
		goto bR
	}
	ER = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	dN = base.I32_trunc_sat_f64_u(ER)
	bt = c + dN
	mh = *(*int32)(unsafe.Add(a, uint32(bt)))
	if uint32(mh) <= uint32(z) {
		goto aw
	}
	mi = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	if uint32(mi) <= uint32(z) {
		goto aw
	}
	mj = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	V = *(*int64)(unsafe.Add(a, uint32(c+mj+z<<3)))
	if V == 0 {
		goto aw
	}
	if 18444492273895866367 < uint64(V) {
		goto fR
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = V
ax:
	fL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183]))) = fL
	z9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184]))) = z9
	if base.I32_wrap_i64(fL) != 0 {
		goto fS
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[252]))) = base.F64_convert_i32_u(dN)
	fM = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[251]))) = fM
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = fM
	Aa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[252])))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = Aa
	Fn2157(m, b+7888, b+3328, z)
	a = m.M
	mn = m.ExcPending
	if mn != 0 {
		goto a
	}
	Ab = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183]))) = Ab
	Ac = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184]))) = Ac
fS:
	Ad = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181]))) = Ad
	Ae = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182]))) = Ae
ay:
	mo = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[181])))
	if mo != 72 {
		goto fT
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183]))) = 1
	ES = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[182])))
	mp = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(ES))))
	gM = base.F64_convert_i32_u(mp)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[184]))) = gM
	gO = gM
fU:
	if base.F64_ne(gO, float64(2)) != 0 {
		goto k
	}
fV:
	mr = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[191])))
	if mr == 1 {
		goto fW
	}
	Ai = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = Ai
	Aj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = Aj
	Fn1523(m, b+7888, b+3200)
	a = m.M
	ms = m.ExcPending
	if ms != 0 {
		goto a
	}
	Ak = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191]))) = Ak
	Al = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192]))) = Al
fW:
	Am = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182]))) = Am
	An = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181]))) = An
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191]))) = 1
	ag = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[182])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[192]))) = base.F64_add(ag, float64(1))
	dO = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	if dO != 72 {
		goto fX
	}
	Ao = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181])))
	if Ao != 1 {
		goto az
	}
	if base.F64_gt(ag, float64(-1)) == 0 {
		goto bS
	}
	if base.F64_lt(ag, float64(4.294967296e+09)) == 0 {
		goto bS
	}
	A = base.I32_trunc_sat_f64_u(ag)
fY:
	if 2147483646 < uint32(A) {
		goto bT
	}
	if base.F64_ne(ag, base.F64_convert_i32_u(A)) != 0 {
		goto bT
	}
	ET = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	dQ = base.I32_trunc_sat_f64_u(ET)
	bu = c + dQ
	mt = *(*int32)(unsafe.Add(a, uint32(bu)))
	if uint32(mt) <= uint32(A) {
		goto aA
	}
	mu = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	if uint32(mu) <= uint32(A) {
		goto aA
	}
	mv = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	W = *(*int64)(unsafe.Add(a, uint32(c+mv+A<<3)))
	if W == 0 {
		goto aA
	}
	if 18444492273895866367 < uint64(W) {
		goto fZ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = W
aB:
	fO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[185]))) = fO
	AI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[186]))) = AI
	if base.I32_wrap_i64(fO) != 0 {
		goto f0
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[254]))) = base.F64_convert_i32_u(dQ)
	fP = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[253]))) = fP
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = fP
	AJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[254])))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = AJ
	Fn2157(m, b+7888, b+3088, A)
	a = m.M
	mz = m.ExcPending
	if mz != 0 {
		goto a
	}
	AK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[185]))) = AK
	AL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[186]))) = AL
f0:
	AM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[185])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183]))) = AM
	AN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[186])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184]))) = AN
aC:
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[199]))) = fQ
	AO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[200]))) = AO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182]))) = 4607182418800017408
	if base.I32_wrap_i64(fQ) != 195 {
		goto bU
	}
	EU = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[200])))
	dR = c + base.I32_trunc_sat_f64_u(EU)
	mA = *(*int32)(unsafe.Add(a, uint32(dR)))
	if mA < 2 {
		goto bU
	}
	mB = int32(*(*uint8)(unsafe.Add(a, uint32(dR)+5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183]))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[184]))) = base.F64_convert_i32_u(mB)
f1:
	AV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184])))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = AV
	AW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183])))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = AW
	Fn2274(m, b+7888, b+3040)
	a = m.M
	mD = m.ExcPending
	if mD != 0 {
		goto a
	}
	fR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	if 1 < uint64(fR+-1) {
		goto f2
	}
	gP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	gQ = float64(0)
	if base.F64_gt(gP, gQ)|base.F64_lt(gP, gQ) != 1 {
		goto aD
	}
f3:
	dS = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	dT = int32(*(*uint16)(unsafe.Add(a, uint32(dS<<1)+uint32(_consts[88]))))
	bv = dS * 12
	aY = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[89])))
	mF = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[90])))
	if uint32(mF) <= uint32(aY) {
		goto f4
	}
	*(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[89]))) = aY + dT
	mG = *(*int32)(unsafe.Add(a, _consts[91]))
	mH = 72
	*(*uint8)(unsafe.Add(a, uint32(mG+int32(uint32(aY)>>4)))) = uint8(mH)
	ar = aY
f5:
	mJ = 0
	dU = *(*int32)(unsafe.Add(a, _consts[0]))
	aZ = dU + ar
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = mJ
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = 4
	dV = ar + 16
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = dV
	*(*int32)(unsafe.Add(a, uint32(aZ))) = 0
	base.MemoryFill(m, dU+dV, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(c+ar))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[201]))) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[202]))) = base.F64_convert_i32_u(ar)
f6:
	AZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181]))) = AZ
	A0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182]))) = A0
	mK = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	if mK != 72 {
		goto f7
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183]))) = 1
	EV = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	mL = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(EV))))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[184]))) = base.F64_convert_i32_u(mL)
f8:
	A5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181])))
	if A5 != 1 {
		goto bV
	}
	A6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183])))
	if A6 != 1 {
		goto bV
	}
	EW = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[182])))
	EX = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[184])))
	if base.F64_lt(EW, EX) != 0 {
		goto bW
	}
aE:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181]))) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[182]))) = bN
	ne = 2
	d2 = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	d3 = int32(*(*uint16)(unsafe.Add(a, uint32(d2<<1)+uint32(_consts[88]))))
	by = d2 * 12
	a0 = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[89])))
	nf = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[90])))
	if uint32(nf) <= uint32(a0) {
		goto f9
	}
	*(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[89]))) = a0 + d3
	ng = *(*int32)(unsafe.Add(a, _consts[91]))
	nh = 72
	*(*uint8)(unsafe.Add(a, uint32(ng+int32(uint32(a0)>>4)))) = uint8(nh)
	aa = a0
ga:
	d4 = 0
	nj = *(*int32)(unsafe.Add(a, _consts[0]))
	a1 = nj + aa
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = d4
	*(*int32)(unsafe.Add(a, uint32(a1)+8)) = ne
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = aa + 16
	*(*int32)(unsafe.Add(a, uint32(a1))) = d4
	Ch = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[199])))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = Ch
	Ci = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[200])))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = Ci
	Fn3768(m, aa, 0, b+2608)
	a = m.M
	fY = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261]))) = fY
	fZ = 4690118031127347200
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262]))) = fZ
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = fZ
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = fY
	Cj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[202])))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = Cj
	Ck = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[201])))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = Ck
	Fn2269(m, b+5280, b+2592, b+2576)
	a = m.M
	nk = m.ExcPending
	if nk != 0 {
		goto a
	}
	Cl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = Cl
	Cm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = Cm
	Fn3771(m, aa, 1, b+2560)
	a = m.M
	f0 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183]))) = f0
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[184]))) = base.F64_convert_i32_u(aa)
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[560]))) = f1
	Cn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[561]))) = Cn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[557]))) = f0
	Co = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[558]))) = Co
	f2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = f2
	if base.I32_wrap_i64(f1) != 72 {
		goto gb
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = 1
	E5 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[561])))
	nl = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(E5))))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = base.F64_convert_i32_u(nl)
gc:
	Cr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[561])))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = Cr
	Cs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[560])))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = Cs
	Ct = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = Ct
	Cu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = Cu
	Cv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[558])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = Cv
	Cw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[557])))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = Cw
	Fn2466(m, b+9968, b+2528, b+2512, b+2496)
	a = m.M
	nn = m.ExcPending
	if nn != 0 {
		goto a
	}
	goto j
bd:
	zL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177])))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = zL
	zM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178])))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = zM
	zN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[180])))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = zN
	zO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179])))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = zO
	mf = Fn3800(m, b+3456, b+3440)
	a = m.M
	mg = m.ExcPending
	if mg != 0 {
		goto a
	}
	if mf != -1 {
		goto k
	}
	goto be
aw:
	fK = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = fK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = fK
	goto ax
av:
	z3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = z3
	z4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = z4
	z5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = z5
	z6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = z6
	Fn2471(m, b+7888, b+3392, b+3376)
	a = m.M
	mm = m.ExcPending
	if mm != 0 {
		goto a
	}
	z7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181]))) = z7
	z8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182]))) = z8
	goto ay
fP:
	if dL&-129 != 67 {
		goto av
	}
	zW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191])))
	if zW != 1 {
		goto av
	}
	zX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = zX
	zY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = zY
	zZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = zZ
	z0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = z0
	Fn1679(m, b+7888, b+3424, b+3408)
	a = m.M
	ml = m.ExcPending
	if ml != 0 {
		goto a
	}
	z1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181]))) = z1
	z2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182]))) = z2
	goto ay
bQ:
	if base.F64_gt(aC, float64(0)) != 0 {
		goto gd
	}
	dM = 0
ge:
	z = dM
	goto fQ
gd:
	dM = -1
	goto ge
bR:
	zQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = zQ
	zR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = zR
	zS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = zS
	zT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = zT
	Fn2471(m, b+7888, b+3360, b+3344)
	a = m.M
	mk = m.ExcPending
	if mk != 0 {
		goto a
	}
	zU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181]))) = zU
	zV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182]))) = zV
	goto ay
fR:
	if V&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(V)), float64(2.251799813685248e+15))
		goto ax
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = int64(uint64(V)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = base.F64_convert_i32_u(base.I32_wrap_i64(V))
	goto ax
gf:
	if base.I32_wrap_i64(bG) != 1 {
		goto k
	}
	if base.I32_trunc_sat_f64_u(gN) != 2 {
		goto k
	}
	goto fV
fT:
	Af = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182])))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = Af
	Ag = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181])))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = Ag
	Fn2465(m, b+7888, b+3312)
	a = m.M
	mq = m.ExcPending
	if mq != 0 {
		goto a
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183]))) = bG
	Ah = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184]))) = Ah
	gN = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[184])))
	if bG != 1 {
		goto gf
	}
	gO = gN
	goto fU
aA:
	fN = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = fN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = fN
	goto aB
az:
	AC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = AC
	AD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = AD
	AE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = AE
	AF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = AF
	Fn2471(m, b+7888, b+3152, b+3136)
	a = m.M
	my = m.ExcPending
	if my != 0 {
		goto a
	}
	AG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183]))) = AG
	AH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184]))) = AH
	goto aC
fX:
	if dO&-129 != 67 {
		goto az
	}
	Av = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181])))
	if Av != 1 {
		goto az
	}
	Aw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = Aw
	Ax = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = Ax
	Ay = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182])))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = Ay
	Az = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181])))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = Az
	Fn1679(m, b+7888, b+3184, b+3168)
	a = m.M
	mx = m.ExcPending
	if mx != 0 {
		goto a
	}
	AA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183]))) = AA
	AB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184]))) = AB
	goto aC
bS:
	if base.F64_gt(ag, float64(0)) != 0 {
		goto gg
	}
	dP = 0
gh:
	A = dP
	goto fY
gg:
	dP = -1
	goto gh
bT:
	Ap = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = Ap
	Aq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = Aq
	Ar = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = Ar
	As = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = As
	Fn2471(m, b+7888, b+3120, b+3104)
	a = m.M
	mw = m.ExcPending
	if mw != 0 {
		goto a
	}
	At = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183]))) = At
	Au = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184]))) = Au
	goto aC
fZ:
	if W&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(W)), float64(2.251799813685248e+15))
		goto aB
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = int64(uint64(W)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = base.F64_convert_i32_u(base.I32_wrap_i64(W))
	goto aB
bU:
	AP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184])))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = AP
	AQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183])))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = AQ
	AR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182])))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = AR
	AS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181])))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = AS
	Fn2462(m, b+7888, b+3072, b+3056)
	a = m.M
	mC = m.ExcPending
	if mC != 0 {
		goto a
	}
	AT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183]))) = AT
	AU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184]))) = AU
	goto f1
aD:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
f2:
	if fR == 0 {
		goto aD
	}
	AX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = AX
	AY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = AY
	mE = Fn3680(m, b+3024)
	a = m.M
	if mE != 0 {
		goto f3
	}
	goto aD
f4:
	mI = Fn3696(m, dT, 72)
	a = m.M
	ar = mI
	goto f5
f7:
	A1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = A1
	A2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = A2
	Fn2465(m, b+7888, b+3008)
	a = m.M
	mM = m.ExcPending
	if mM != 0 {
		goto a
	}
	A3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183]))) = A3
	A4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184]))) = A4
	goto f8
bW:
	dW = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	if dW != 72 {
		goto gi
	}
	Bb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191])))
	if Bb != 1 {
		goto aF
	}
	aD = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	if base.F64_gt(aD, float64(-1)) == 0 {
		goto bX
	}
	if base.F64_lt(aD, float64(4.294967296e+09)) == 0 {
		goto bX
	}
	B = base.I32_trunc_sat_f64_u(aD)
gj:
	if 2147483646 < uint32(B) {
		goto bY
	}
	if base.F64_ne(aD, base.F64_convert_i32_u(B)) != 0 {
		goto bY
	}
	EY = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	dY = base.I32_trunc_sat_f64_u(EY)
	bw = c + dY
	mP = *(*int32)(unsafe.Add(a, uint32(bw)))
	if uint32(mP) <= uint32(B) {
		goto aG
	}
	mQ = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	if uint32(mQ) <= uint32(B) {
		goto aG
	}
	mR = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	X = *(*int64)(unsafe.Add(a, uint32(c+mR+B<<3)))
	if X == 0 {
		goto aG
	}
	if 18444492273895866367 < uint64(X) {
		goto gk
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = X
aH:
	fT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[187]))) = fT
	Bv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[188]))) = Bv
	if base.I32_wrap_i64(fT) != 0 {
		goto gl
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[256]))) = base.F64_convert_i32_u(dY)
	fU = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[255]))) = fU
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = fU
	Bw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[256])))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = Bw
	Fn2157(m, b+7888, b+2864, B)
	a = m.M
	mV = m.ExcPending
	if mV != 0 {
		goto a
	}
	Bx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[187]))) = Bx
	By = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[188]))) = By
gl:
	Bz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[187])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[185]))) = Bz
	BA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[188])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[186]))) = BA
aI:
	mW = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[185])))
	if mW != 72 {
		goto gm
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[187]))) = 1
	EZ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[186])))
	mX = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(EZ))))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[188]))) = base.F64_convert_i32_u(mX)
gn:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = 4613937818241073152
	fV = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = fV
	BF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[187])))
	if BF != fV {
		goto gp
	}
	E0 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[188])))
	if base.F64_ge(E0, float64(3)) == 0 {
		goto aE
	}
gq:
	BK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[201])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[185]))) = BK
	BL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[202])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[186]))) = BL
	m1 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[191])))
	if m1 == 1 {
		goto gr
	}
	BM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = BM
	BN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = BN
	Fn1523(m, b+7888, b+2800)
	a = m.M
	m2 = m.ExcPending
	if m2 != 0 {
		goto a
	}
	BO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191]))) = BO
	BP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192]))) = BP
gr:
	BQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[188]))) = BQ
	BR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[187]))) = BR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191]))) = 1
	ah = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[188])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[192]))) = base.F64_add(ah, float64(1))
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	if dZ != 72 {
		goto gs
	}
	BS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[187])))
	if BS != 1 {
		goto aJ
	}
	if base.F64_gt(ah, float64(-1)) == 0 {
		goto bZ
	}
	if base.F64_lt(ah, float64(4.294967296e+09)) == 0 {
		goto bZ
	}
	C = base.I32_trunc_sat_f64_u(ah)
gt:
	if 2147483646 < uint32(C) {
		goto b0
	}
	if base.F64_ne(ah, base.F64_convert_i32_u(C)) != 0 {
		goto b0
	}
	E1 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	d1 = base.I32_trunc_sat_f64_u(E1)
	bx = c + d1
	m3 = *(*int32)(unsafe.Add(a, uint32(bx)))
	if uint32(m3) <= uint32(C) {
		goto u
	}
	m4 = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	if uint32(m4) <= uint32(C) {
		goto u
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	Y = *(*int64)(unsafe.Add(a, uint32(c+m5+C<<3)))
	if Y == 0 {
		goto u
	}
	if 18444492273895866367 < uint64(Y) {
		goto gu
	}
	bQ = base.F64_reinterpret_i64(Y)
	bI = 1
b1:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[557]))) = bI
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[558]))) = bQ
	E4 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[202])))
	na = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[201])))
	fX = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = fX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = fX
	if na != 72 {
		goto gv
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = 1
	nb = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(E4))))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = base.F64_convert_i32_u(nb)
gw:
	Cb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[202])))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = Cb
	Cc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[201])))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = Cc
	Cd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = Cd
	Ce = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = Ce
	Cf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[558])))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = Cf
	Cg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[557])))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = Cg
	Fn2466(m, b+9968, b+2656, b+2640, b+2624)
	a = m.M
	nd = m.ExcPending
	if nd != 0 {
		goto a
	}
	goto f6
bV:
	A7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181])))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = A7
	A8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182])))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = A8
	A9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184])))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = A9
	Ba = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183])))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = Ba
	mN = Fn3800(m, b+2992, b+2976)
	a = m.M
	mO = m.ExcPending
	if mO != 0 {
		goto a
	}
	if mN != -1 {
		goto aE
	}
	goto bW
aG:
	fS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = fS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = fS
	goto aH
aF:
	Bp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = Bp
	Bq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = Bq
	Br = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = Br
	Bs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = Bs
	Fn2471(m, b+7888, b+2928, b+2912)
	a = m.M
	mU = m.ExcPending
	if mU != 0 {
		goto a
	}
	Bt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[185]))) = Bt
	Bu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[186]))) = Bu
	goto aI
gi:
	if dW&-129 != 67 {
		goto aF
	}
	Bi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191])))
	if Bi != 1 {
		goto aF
	}
	Bj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = Bj
	Bk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = Bk
	Bl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = Bl
	Bm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = Bm
	Fn1679(m, b+7888, b+2960, b+2944)
	a = m.M
	mT = m.ExcPending
	if mT != 0 {
		goto a
	}
	Bn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[185]))) = Bn
	Bo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[186]))) = Bo
	goto aI
bX:
	if base.F64_gt(aD, float64(0)) != 0 {
		goto gx
	}
	dX = 0
gy:
	B = dX
	goto gj
gx:
	dX = -1
	goto gy
bY:
	Bc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = Bc
	Bd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = Bd
	Be = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = Be
	Bf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = Bf
	Fn2471(m, b+7888, b+2896, b+2880)
	a = m.M
	mS = m.ExcPending
	if mS != 0 {
		goto a
	}
	Bg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[185]))) = Bg
	Bh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[186]))) = Bh
	goto aI
gk:
	if X&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(X)), float64(2.251799813685248e+15))
		goto aH
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = int64(uint64(X)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = base.F64_convert_i32_u(base.I32_wrap_i64(X))
	goto aH
gm:
	BB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[186])))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = BB
	BC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[185])))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = BC
	Fn2465(m, b+7888, b+2848)
	a = m.M
	mY = m.ExcPending
	if mY != 0 {
		goto a
	}
	BD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[187]))) = BD
	BE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[188]))) = BE
	goto gn
gp:
	BG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[187])))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = BG
	BH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[188])))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = BH
	BI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = BI
	BJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = BJ
	mZ = Fn3800(m, b+2832, b+2816)
	a = m.M
	m0 = m.ExcPending
	if m0 != 0 {
		goto a
	}
	if 1 < uint32(mZ) {
		goto aE
	}
	goto gq
v:
	B8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	E3 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	bQ = E3
	bI = B8
	goto b1
aJ:
	B4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = B4
	B5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = B5
	B6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[188])))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = B6
	B7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[187])))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = B7
	Fn2471(m, b+7888, b+2752, b+2736)
	a = m.M
	m9 = m.ExcPending
	if m9 != 0 {
		goto a
	}
	goto v
gs:
	if dZ&-129 != 67 {
		goto aJ
	}
	BZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[187])))
	if BZ != 1 {
		goto aJ
	}
	B0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = B0
	B1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = B1
	B2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[188])))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = B2
	B3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[187])))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = B3
	Fn1679(m, b+7888, b+2784, b+2768)
	a = m.M
	m8 = m.ExcPending
	if m8 != 0 {
		goto a
	}
	goto v
bZ:
	if base.F64_gt(ah, float64(0)) != 0 {
		goto gz
	}
	d0 = 0
gA:
	C = d0
	goto gt
gz:
	d0 = -1
	goto gA
b0:
	BV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = BV
	BW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = BW
	BX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[188])))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = BX
	BY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[187])))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = BY
	Fn2471(m, b+7888, b+2720, b+2704)
	a = m.M
	m7 = m.ExcPending
	if m7 != 0 {
		goto a
	}
	goto v
u:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[258]))) = base.F64_convert_i32_u(d1)
	fW = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[257]))) = fW
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = fW
	BU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258])))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = BU
	Fn2157(m, b+7888, b+2688, C)
	a = m.M
	m6 = m.ExcPending
	if m6 != 0 {
		goto a
	}
	goto v
gu:
	if Y&4398046511104 == 0 {
		goto gB
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(Y)), float64(2.251799813685248e+15))
	BT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	E2 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	gR = E2
	bH = BT
gC:
	if base.I32_wrap_i64(bH) != 0 {
		bQ = gR
		bI = bH
		goto b1
	}
	goto u
gB:
	gR = base.F64_convert_i32_u(base.I32_wrap_i64(Y))
	bH = int64(uint64(Y)>>43) & 255
	goto gC
gv:
	B9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[201])))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = B9
	Ca = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[202])))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = Ca
	Fn2465(m, b+7888, b+2672)
	a = m.M
	nc = m.ExcPending
	if nc != 0 {
		goto a
	}
	goto gw
f9:
	ni = Fn3696(m, d3, 72)
	a = m.M
	aa = ni
	goto ga
gb:
	Cp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181])))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = Cp
	Cq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182])))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = Cq
	Fn2465(m, b+7888, b+2544)
	a = m.M
	nm = m.ExcPending
	if nm != 0 {
		goto a
	}
	goto gc
bf:
	f3 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = f3
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179]))) = f3
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[180]))) = bN
	d5 = 5
	Fn1511(m, b+7888, d5)
	a = m.M
	Cx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182]))) = Cx
	Cy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181]))) = Cy
	E6 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[182])))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(E6))+24)) = 4690119680394788864
	E7 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[182])))
	d6 = 195
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(E7))+16)) = uint8(d6)
	E8 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[182])))
	*(*float64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(E8))+32)) = bM
	E9 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[182])))
	d7 = 72
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(E9))+17)) = uint8(d7)
	Fa = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[182])))
	*(*float64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Fa))+40)) = bN
	Fb = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[182])))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Fb))+18)) = uint8(d7)
	Fc = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[182])))
	f4 = 0
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Fc))+48)) = f4
	Fd = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[182])))
	nq = 7
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Fd))+19)) = uint8(nq)
	Fe = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[182])))
	*(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Fe))+56)) = f4
	Ff = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[182])))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Ff))+20)) = uint8(d6)
	Fg = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[182])))
	d8 = c + base.I32_trunc_sat_f64_u(Fg)
	*(*uint16)(unsafe.Add(a, uint32(d8))) = uint16(d5)
	d9 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[562])))
	if d9 != 0 {
		goto gD
	}
	nr = Fn3774(m, 371192)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[264]))) = base.F64_convert_i32_u(nr)
	f5 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[263]))) = f5
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = f5
	Cz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182])))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = Cz
	CA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181])))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = CA
	CB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[264])))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = CB
	Fn2020(m, b+7888, b+3296, 1699496, b+3280)
	a = m.M
	ns = m.ExcPending
	if ns != 0 {
		goto a
	}
gE:
	CC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[557]))) = CC
	CD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[558]))) = CD
	Fh = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[194])))
	nt = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	f6 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = f6
	if nt != 72 {
		goto gF
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = 1
	nu = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Fh))))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = base.F64_convert_i32_u(nu)
gG:
	CG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[194])))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = CG
	CH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = CH
	CI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = CI
	CJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = CJ
	CK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[558])))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = CK
	CL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[557])))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = CL
	Fn2466(m, b+9968, b+3248, b+3232, b+3216)
	a = m.M
	nw = m.ExcPending
	if nw != 0 {
		goto a
	}
	goto y
gD:
	*(*uint16)(unsafe.Add(a, uint32(d8)+6)) = uint16(d9)
	goto gE
gF:
	CE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = CE
	CF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[194])))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = CF
	Fn2465(m, b+7888, b+3264)
	a = m.M
	nv = m.ExcPending
	if nv != 0 {
		goto a
	}
	goto gG
cf:
	CM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[375]))) = CM
	CN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[366]))) = CN
	Fn2465(m, b+7888, b+4464)
	a = m.M
	nz = m.ExcPending
	if nz != 0 {
		goto a
	}
	CO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	Fj = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	bR = Fj
	bJ = CO
	goto cg
aS:
	CT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[378]))) = CT
	CU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[383]))) = CU
	CV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[381]))) = CV
	CW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[382]))) = CW
	Fn2471(m, b+5008, b+4416, b+4400)
	a = m.M
	nC = m.ExcPending
	if nC != 0 {
		goto a
	}
	CX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[384]))) = CX
	CY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = CY
	nD = Fn3786(m, b+4384, 371128, 1)
	a = m.M
	if nD == 0 {
		goto aK
	}
	CZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191])))
	if CZ != 1 {
		goto gH
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = 1
	Fk = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = base.F64_add(Fk, float64(1))
gI:
	nF = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	if nF != 72 {
		goto gJ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179]))) = 1
	Fl = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	nG = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Fl))))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[180]))) = base.F64_convert_i32_u(nG)
gK:
	C8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177])))
	if C8 != 1 {
		goto b2
	}
	C9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179])))
	if C9 != 1 {
		goto b2
	}
	Fm = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[178])))
	Fn = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[180])))
	if base.F64_ge(Fm, Fn) != 0 {
		goto aK
	}
gL:
	De = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191])))
	if De != 1 {
		goto gM
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = 1
	Fo = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = base.F64_add(Fo, float64(1))
gN:
	Dj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[389]))) = Dj
	Dk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[393]))) = Dk
	Dl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[397]))) = Dl
	Dm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[390]))) = Dm
	Fn2470(m, b+7888, b+4256, b+4240)
	a = m.M
	nL = m.ExcPending
	if nL != 0 {
		goto a
	}
	gc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179]))) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[180]))) = gd
	ge = 4690118031127347200
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[292]))) = ge
	gf = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[290]))) = gf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[403]))) = ge
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[396]))) = gf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[395]))) = gd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[398]))) = gc
	Fn2269(m, b+5520, b+4224, b+4208)
	a = m.M
	nM = m.ExcPending
	if nM != 0 {
		goto a
	}
	nN = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	if nN != 72 {
		goto gO
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = 1
	Fp = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	nO = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Fp))))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = base.F64_convert_i32_u(nO)
gP:
	Dr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191]))) = Dr
	Ds = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192]))) = Ds
	goto aT
aR:
	CP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[539])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[374]))) = CP
	CQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[538])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[373]))) = CQ
	CR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[377]))) = CR
	CS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[376]))) = CS
	nA = Fn3800(m, b+4448, b+4432)
	a = m.M
	nB = m.ExcPending
	if nB != 0 {
		goto a
	}
	if nA != -1 {
		goto aT
	}
	goto aS
aK:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
gH:
	f8 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[289]))) = f8
	f9 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = f9
	C0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = C0
	C1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = C1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = f8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = f9
	Fn1974(m, b+7888, b+4368, b+4352)
	a = m.M
	nE = m.ExcPending
	if nE != 0 {
		goto a
	}
	C2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = C2
	C3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = C3
	goto gI
gJ:
	C4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139]))) = C4
	C5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = C5
	Fn2465(m, b+7888, b+4336)
	a = m.M
	nH = m.ExcPending
	if nH != 0 {
		goto a
	}
	C6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179]))) = C6
	C7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[180]))) = C7
	goto gK
b2:
	Da = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[141]))) = Da
	Db = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144]))) = Db
	Dc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[180])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[387]))) = Dc
	Dd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = Dd
	nI = Fn3800(m, b+4320, b+4304)
	a = m.M
	nJ = m.ExcPending
	if nJ != 0 {
		goto a
	}
	if 1 < uint32(nI) {
		goto gL
	}
	goto aK
gM:
	ga = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[291]))) = ga
	gb = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[288]))) = gb
	Df = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[391]))) = Df
	Dg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[388]))) = Dg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[394]))) = ga
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[392]))) = gb
	Fn1974(m, b+7888, b+4288, b+4272)
	a = m.M
	nK = m.ExcPending
	if nK != 0 {
		goto a
	}
	Dh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = Dh
	Di = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = Di
	goto gN
gO:
	Dn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[400]))) = Dn
	Do = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[404]))) = Do
	Fn2465(m, b+7888, b+4192)
	a = m.M
	nP = m.ExcPending
	if nP != 0 {
		goto a
	}
	Dp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = Dp
	Dq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = Dq
	goto gP
ch:
	Fn3694(m, 42, 363568)
	a = m.M
	nT = m.ExcPending
	if nT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
