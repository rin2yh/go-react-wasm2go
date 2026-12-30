package p14

import (
	base "github.com/rin2yh/go-react-wasm2go/wasm2go-spa/go/engine/base"
	_ "github.com/rin2yh/go-react-wasm2go/wasm2go-spa/go/engine/p13"
	"unsafe"
)

func Fn37(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, fo, fp, fq, fr, e, fs, ft, fu, fv, fw, fx, fy, fz, fA, fB int64
	var fC, as, aY, fD, fE, aZ, fF, fG, fH, fI, at, fJ, fK, fL, a0, a1 int64
	var fM, fN, fO, fP, fQ, a2, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0 int64
	var f1, f2, f3, f4, a3, a4, f5, f6, a5, f7, f8, f9, a6, ga, gb, gc int64
	var gd, ge, gf, gg, a7, gh, gi, gj, gk, gl, gm, au, a8, gn, gp, a9 int64
	var gq, gr, gs, gt, gu, gv, gw, gx, gy, gz, gA, gB, gC, gD, gE, gF int64
	var gG, ba, gH, gI, gJ, gK, bb, bc, gL, gM, gN, gO, gP, bd, be, gQ int64
	var gR, gS, bf, bg, gT, bh, gU, gV, gW, gX, gY, gZ, g0, g1, g2, g3 int64
	var g4, g5, g6, g7, g8, g9, ha, hb, hc, hd, he, hf, hg, bi, bj, bk int64
	var bl, bm, bn, hh, hi, hj, hk, hl, hm, bo, hn, bp, bq, ho, hp, br int64
	var hq, hr, hs, bs, ht, hu, hv, bt, hw, hx, hy, hz, hA, hB, hC, hD int64
	var hE, hF, hG, hH, hI, hJ, hK, hL, hM, hN, hO, hP, bu, bv, hQ, hR int64
	var hS, hT, bw, hU, hV, bx, by, bz, hW, hX, hY, bA, hZ, h0, h1, h2 int64
	var h3, h4, h5, bB, h6, bC, h7, av, h8, h9, bD, ia, ib, ic, id, bE int64
	var bF, ie, ig, bG, ih, ii, ij, bH, bI, ik, il, im, in, io, ip, iq int64
	var ir, is, it, iu, bJ, iv, iw, ix, iy, iz, iA, iB, iC, iD, iE, iF int64
	var iG, iH, iI, iJ, iK, iL, iM, iN, iO, iP, iQ, iR, bK, iS, iT, iU int64
	var iV, iW, iX, iY, iZ, i0, i1, i2, i3, i4, bL, bM, i5, i6, bN, bO int64
	var i7, i8, i9, ja, bP, jb, jc, bQ, jd, je, jf, jg, jh, ji, jj, jk int64
	var jl, jm, jn, jo, jp, jq, jr, bR, bS, js, jt, ju, jv, jw, jx, bT int64
	var jy, jz, jA, jB, jC, jD, jE, jF, jG, jH, bU, bV, jI, jJ, jK, jL int64
	var jM, bW, jN, jO, jP, bX, bY, bZ, b0, b1, b2, jQ, jR, jS, jT, jU int64
	var jV, jW, jX, b3, jY, jZ, j0, j1, j2, j3, j4, b4, b5, j5, j6, j7 int64
	var j8, j9, ka, kb, kc, kd, ke, kf, kg, kh, ki, kj, kk, b6, b7, kl int64
	var km, kn, ko, kp, kq, b8, kr, ks, kt, ku, kv, kw, kx, b9, ca, ky int64
	var kz, kA, cb, cc, kB, kC, kD, kE, cd, kF, kG, kH, kI, ce, kJ, kK int64
	var kL, kM, kN, kO, kP, j, cf, H, I, kQ, kR, kS, kT, kU, kV, kW int64
	var kX, kY, kZ, k0, k1, k2, k3, k4, k5, k6, k7, k8, k9, la, lb, lc int64
	var ld, cg, le, lf, ch, ci, lg, lh, cj, ck, li, lj, cl, cm, lk, ll int64
	var i, cn, lm, ln, lo, lp, lq, lr, ls, co, cp, lt, lu, cq, cr, cs int64
	var lv, lw, lx, ly, ct, cu, lz, cv, lA, lB, lC, cw, cx, cy, cz, cA int64
	var cB, lD, lE, cC, cD, lF, lG, lH, lI, cE, cF, cG, cH, cI, cJ, lJ int64
	var lK, lL, lM, lN, lO, lP, lQ, lR, lS, lT, lU, lV, lW, lX, lY, lZ int64
	var l5, l6, l7, l8, l9, ma, mb, mc, md, me, mf, mg, mh, cK, cL, mi int64
	var mj, cM, mk, ml, mm, mn, mo, mp, mq, mr, ms, mt, mu, mv, mw, mx int64
	var my, mz, mA, mB, mC, cN, mD, mE, mF, cO, cP, mG, mH, mI, mJ, mK int64
	var mL, mM, mN int64
	var mO, b, mP, mQ, mR, mS, cQ, cR, cS, mT, mU, mV, mW, cT, mX, mY int32
	var cU, cV, cW, cX, mZ, m0, m1, cY, cZ, c0, m2, aw, m3, m4, m5, c1 int32
	var c2, c3, m6, m7, c4, c5, c6, m8, m9, f, d, ax, na, nb, nc, nd int32
	var ne, nf, ng, nh, ni, nj, nk, nl, nm, nn, c7, c8, ay, J, no, np int32
	var nq, nr, K, ns, nt, L, c9, da, db, g, k, nu, nv, dc, nw, nx int32
	var ny, nz, nA, nB, dd, de, df, nC, nD, nE, nF, nG, nH, nI, nJ, dg int32
	var dh, di, nK, nL, nM, nN, nO, nP, nQ, nR, nS, nT, nU, nV, dj, dk int32
	var az, N, nW, nX, nY, nZ, O, n0, n1, P, dl, dm, dn, l, n2, do int32
	var n3, n4, n5, n6, dp, n7, n8, dq, dr, n9, ds, oa, dt, du, aA, Q int32
	var ob, oc, od, oe, R, of, og, S, dv, dw, dx, n, oh, dy, oi, oj int32
	var ok, o, ol, om, on, dz, dA, dB, oo, dC, dD, dE, op, dF, dG, aB int32
	var T, oq, or, os, ot, U, ou, ov, V, dH, dI, dJ, p, ow, ox, dK int32
	var oy, oz, oA, oB, oC, oD, oE, dL, oF, oG, oH, oI, oJ, oK, oL, oM int32
	var oN, oO, oP, oQ, oR, oS, oT, oU, oV, oW, dM, dN, aC, W, oX, oY int32
	var oZ, o0, X, o1, o2, Y, dO, dP, dQ, F, q, o3, o4, dR, o5, o6 int32
	var o7, o8, o9, pa, pb, pc, dS, pd, dT, dU, dV, aD, Z, pe, pf, pg int32
	var ph, r, pi, dW, aa, dX, pj, pk, pl, pm, pn, dY, dZ, d0, po, pp int32
	var pq, pr, ps, ab, pt, ac, d1, pu, pv, pw, px, py, pz, pA, pB, pC int32
	var pD, pE, aE, pF, pG, pH, pI, pJ, d2, d3, pK, d4, pL, d5, pM, d6 int32
	var d7, aF, ad, pN, pO, pP, pQ, ae, pR, pS, af, d8, d9, ea, s, pT int32
	var eb, pU, pV, pW, pX, ec, ed, pY, ee, ef, aG, ag, pZ, p0, p1, p2 int32
	var ah, p3, p4, ai, eg, eh, ei, h, p5, p6, ej, p7, p8, p9, qa, qb int32
	var qc, qd, qe, qf, qg, qh, qi, ek, qj, el, em, qk, ql, qm, qn, en int32
	var qo, eo, ep, qp, qq, qr, qs, qt, qu, qv, qw, qx, qy, qz, eq, er int32
	var es, aH, aj, qA, qB, qC, G, ak, et, qD, qE, qF, qG, qH, qI, qJ int32
	var qK, qL, eu, ev, aI, al, qM, qN, qO, qP, am, qQ, qR, an, ew, ex int32
	var ey, t, qS, qT, ez, qU, qV, qW, qX, qY, qZ, q0, q1, q2, q3, q4 int32
	var q5, q6, q7, q8, q9, ra, rb, eA, eB, aJ, ao, rc, rd, re, rf, ap int32
	var rg, rh, aq, eC, eD, eE, u, ri, eF, rj, rk, rl, rm, rn, ro, rp int32
	var rq, rr, rs, rt, ru, rv, rw, rx, ry, rz, rA, rB int32
	var v, eG, aK, eH, aL, eI, rC, rD, rE, w, eJ, aM, eK, eL, eM, eN float64
	var x, eO, aN, eP, y, eQ, aO, eR, z, eS, aP, eT, rF, ar, aQ, eU float64
	var eV, eW, rG, rH, eX, eY, rI, rJ, rK, rL, A, eZ, aR, e0, B, e1 float64
	var aS, e2, rM, rN, rO, rP, rQ, rR, rS, aT, e3, rT, rU, rV, C, e4 float64
	var aU, e5, D, e6, aV, e7, e8, rW, rX, rY, e9, rZ, r0, fa, aW, E float64
	var fb, aX, fc, r1, fd, fe, r2, r3, ff, fg, r4, fh, r5, fi, fj, r6 float64
	var r7, r8, fk, fl, fm, fn, r9, sa, sb, sc, sd, se float64
	c = 0
	mO = m.G0
	b = mO - 4336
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
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = c
	fo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = fp
	Fn2612(m, b+4224, b+3376, 87904, 1407824)
	a = m.M
	mP = m.ExcPending
	if mP != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = 0
	fq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = fr
	e = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	if e != 9 {
		goto D
	}
	fs = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = ft
	Fn1099(m, b+4320, b+3344)
	a = m.M
	mQ = m.ExcPending
	if mQ != 0 {
		goto a
	}
	fu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = fv
E:
	fA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	if fA == 1 {
		cQ = b + 4224
		goto F
	}
	fB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = fC
	Fn1001(m, b+4320, b+3328)
	a = m.M
	mS = m.ExcPending
	if mS != 0 {
		goto a
	}
	cQ = b + 4320
F:
	v = *(*float64)(unsafe.Add(a, uint32(cQ)))
	if base.F64_lt(base.F64_abs(v), float64(9.223372036854776e+18)) == 0 {
		goto G
	}
	cS = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(v))
H:
	as = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = as
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = as
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = as
	aL = base.F64_convert_i32_u(int32(uint32(cS)>>7) & 1)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = aL
	aY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = aY
	eI = float64(0)
	if base.F64_gt(aL, eI)|base.F64_lt(aL, eI) != 0 {
		goto I
	}
	mT = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if mT != 7 {
		goto J
	}
	rC = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(rC) == 0 {
		goto i
	}
J:
	fD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = fE
	Fn2612(m, b+4320, b+3312, 87936, 1407968)
	a = m.M
	mU = m.ExcPending
	if mU != 0 {
		goto a
	}
	mV = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	if mV != 7 {
		goto i
	}
	rD = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	if base.I32_trunc_sat_f64_u(rD) == 0 {
		eL = float64(0)
		goto K
	}
i:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = base.F64_convert_i32_u(l1)
	mW = *(*int32)(unsafe.Add(a, _consts[22]))
	cT = mW + l1
	aZ = int64(*(*uint8)(unsafe.Add(a, uint32(cT)+2672)))
	rE = *(*float64)(unsafe.Add(a, uint32(cT)+2664))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = rE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = aZ
	fF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = fF
	Fn2612(m, b+4128, b+3296, 69792, 1408040)
	a = m.M
	mX = m.ExcPending
	if mX != 0 {
		goto a
	}
	fG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	if fG == 1 {
		cU = b + 4128
		goto L
	}
	fH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = fI
	Fn1001(m, b+4320, b+3280)
	a = m.M
	mY = m.ExcPending
	if mY != 0 {
		goto a
	}
	cU = b + 4320
L:
	w = *(*float64)(unsafe.Add(a, uint32(cU)))
	if base.F64_lt(base.F64_abs(w), float64(9.223372036854776e+18)) == 0 {
		goto M
	}
	cW = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(w))
N:
	cX = 1
	eL = base.F64_convert_i32_u(int32(uint32(cW)>>(uint(cX)%32)) & cX)
K:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = eL
I:
	at = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = at
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = fJ
	if 1 < uint64(at+-1) {
		goto O
	}
	eM = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	eN = float64(0)
	if base.F64_gt(eM, eN)|base.F64_lt(eM, eN) == 1 {
		goto j
	}
e:
	aw = base.I32_wrap_i64(e)
	if aw != 9 {
		goto P
	}
	fU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = fV
	Fn1099(m, b+4320, b+3152)
	a = m.M
	m3 = m.ExcPending
	if m3 != 0 {
		goto a
	}
	fW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = fX
Q:
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	if f2 == 1 {
		c1 = b + 4224
		goto R
	}
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = f4
	Fn1001(m, b+4320, b+3136)
	a = m.M
	m5 = m.ExcPending
	if m5 != 0 {
		goto a
	}
	c1 = b + 4320
R:
	y = *(*float64)(unsafe.Add(a, uint32(c1)))
	if base.F64_lt(base.F64_abs(y), float64(9.223372036854776e+18)) == 0 {
		goto S
	}
	c3 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(y))
T:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = base.F64_convert_i32_u(int32(uint32(c3)>>5) & 1)
	if aw == 0 {
		goto U
	}
	a3 = 4674740811257085952
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = a3
	a4 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = a4
	f5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = f6
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = a4
	Fn1139(m, b+4320, b+3120, b+3104, -1554927784)
	a = m.M
	m6 = m.ExcPending
	if m6 != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = a5
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = f7
	if a5 == 1 {
		c4 = b + 4112
		goto V
	}
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = f9
	Fn1001(m, b+4304, b+3088)
	a = m.M
	m7 = m.ExcPending
	if m7 != 0 {
		goto a
	}
	c4 = b + 4304
V:
	z = *(*float64)(unsafe.Add(a, uint32(c4)))
	if base.F64_lt(base.F64_abs(z), float64(9.223372036854776e+18)) == 0 {
		goto W
	}
	c6 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(z))
X:
	a6 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = a6
	*(*float64)(unsafe.Add(a, uint32(b)+3776)) = base.F64_convert_i32_s(c6 & -33)
	ga = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = gc
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = a6
	Fn1531(m, b+4320, b+3072, 32800, b+3056, 1408256, 1)
	a = m.M
	m8 = m.ExcPending
	if m8 != 0 {
		goto a
	}
	gd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ge
	m9 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if m9 != 7 {
		goto k
	}
	rF = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(rF) != 0 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = 37
	ar = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ar
	f = *(*int32)(unsafe.Add(a, _consts[22]))
	d = f + l1
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2048)))
	aQ = *(*float64)(unsafe.Add(a, uint32(d)+2040))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = base.I64_extend_i32_u(ax) & 255
	if 1 < uint32((ax+-1)&255) {
		goto Y
	}
	eU = float64(0)
	if base.F64_gt(aQ, eU)|base.F64_lt(aQ, eU) == 1 {
		goto l
	}
m:
	lr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = lr
	ls = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ls
	Fn2612(m, b+4320, b+672, 69488, 1409336)
	a = m.M
	qG = m.ExcPending
	if qG != 0 {
		goto a
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = co
	lt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = lt
	lu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = lu
	Fn2612(m, b+4320, b+656, 106704, 1409408)
	a = m.M
	qH = m.ExcPending
	if qH != 0 {
		goto a
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = cq
	cs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	if 1 < uint64(cs+-1) {
		goto Z
	}
	fm = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	fn = float64(0)
	if base.F64_gt(fm, fn)|base.F64_lt(fm, fn) == 1 {
		goto n
	}
o:
	mI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = mI
	mJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = mJ
	Fn111(m, b+4320, l1, b+32)
	a = m.M
	rA = m.ExcPending
	if rA != 0 {
		goto a
	}
	mK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = mK
	mL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = mL
	mM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b))) = mM
	mN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = mN
	Fn39(m, l0, l1, b+16, b)
	a = m.M
	rB = m.ExcPending
	if rB != 0 {
		goto a
	}
b:
	m.G0 = b + 4336
	return
a:
	return
D:
	fw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = fx
	Fn2612(m, b+4320, b+3360, 32800, 1407896)
	a = m.M
	mR = m.ExcPending
	if mR != 0 {
		goto a
	}
	fy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = fz
	goto E
G:
	if 9218868437227405311 < base.I64_reinterpret_f64(v)&9223372036854775807 {
		cR = 0
		goto aa
	}
	eG = float64(4.294967296e+09)
	aK = base.F64_copysign(base.F64_sub(v, base.F64_mul(base.F64_trunc(base.F64_mul(v, float64(2.3283064365386963e-10))), eG)), v)
	if base.F64_lt(aK, float64(0)) != 0 {
		goto ab
	}
	eH = aK
ac:
	cR = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(eH))
aa:
	cS = cR
	goto H
ab:
	eH = base.F64_add(aK, eG)
	goto ac
M:
	if 9218868437227405311 < base.I64_reinterpret_f64(w)&9223372036854775807 {
		cV = 0
		goto ad
	}
	eJ = float64(4.294967296e+09)
	aM = base.F64_copysign(base.F64_sub(w, base.F64_mul(base.F64_trunc(base.F64_mul(w, float64(2.3283064365386963e-10))), eJ)), w)
	if base.F64_lt(aM, float64(0)) != 0 {
		goto ae
	}
	eK = aM
af:
	cV = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(eK))
ad:
	cW = cV
	goto N
ae:
	eK = base.F64_add(aM, eJ)
	goto af
p:
	r1 = *(*float64)(unsafe.Add(a, uint32(d)+2056))
	*(*float64)(unsafe.Add(a, uint32(l2))) = r1
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2064)))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = base.I64_extend_i32_u(aE) & 255
	if 1 < uint32((aE+-1)&255) {
		goto ag
	}
	fd = *(*float64)(unsafe.Add(a, uint32(l2)))
	fe = float64(0)
	if base.F64_gt(fd, fe)|base.F64_lt(fd, fe) == 1 {
		goto q
	}
r:
	cl = 7
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = cl
	cm = 0
	*(*int64)(unsafe.Add(a, uint32(l2))) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = cl
ah:
	eq = 72
	er = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	es = int32(*(*uint16)(unsafe.Add(a, uint32(er<<1)+uint32(_consts[24]))))
	aH = er * 12
	aj = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[25])))
	qA = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[26])))
	if uint32(qA) <= uint32(aj) {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[25]))) = aj + es
	qB = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*uint8)(unsafe.Add(a, uint32(qB+int32(uint32(aj)>>4)))) = uint8(eq)
	G = aj
aj:
	ak = f + G
	*(*int64)(unsafe.Add(a, uint32(ak)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = G + 16
	et = 0
	*(*int32)(unsafe.Add(a, uint32(ak))) = et
	lk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = lk
	ll = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ll
	Fn2575(m, G, et, b+768)
	a = m.M
	qD = m.ExcPending
	if qD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = 1
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+3664)) = base.F64_convert_i32_u(G)
	cn = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = i
	lm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ln = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cn
	lo = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = lo
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ln
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = lm
	Fn682(m, b+3712, l1, b+752, b+736, b+720, b+704)
	a = m.M
	qE = m.ExcPending
	if qE != 0 {
		goto a
	}
	lp = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = lp
	lq = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = lq
	Fn2499(m, b+688)
	a = m.M
	qF = m.ExcPending
	if qF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn114(m, b+4320, l1)
	a = m.M
	pE = m.ExcPending
	if pE != 0 {
		goto a
	}
	goto p
g:
	i1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = i2
	Fn111(m, b+4320, l1, b+1824)
	a = m.M
	oS = m.ExcPending
	if oS != 0 {
		goto a
	}
	i3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = i4
	Fn2612(m, b+4320, b+1808, 87840, 1415816)
	a = m.M
	oT = m.ExcPending
	if oT != 0 {
		goto a
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = bM
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = bL
	*(*int64)(unsafe.Add(a, uint32(l4))) = bM
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = i6
	Fn2612(m, b+4320, b+1792, 87808, 1415888)
	a = m.M
	oU = m.ExcPending
	if oU != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = bO
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = bN
	*(*int64)(unsafe.Add(a, uint32(l2))) = bO
	i7 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = ja
	Fn2612(m, b+4320, b+1776, 69488, 1415960)
	a = m.M
	oV = m.ExcPending
	if oV != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = bP
	e9 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = e9
	oW = 2
	dM = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	dN = int32(*(*uint16)(unsafe.Add(a, uint32(dM<<1)+uint32(_consts[24]))))
	aC = dM * 12
	W = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[25])))
	oX = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[26])))
	if uint32(oX) <= uint32(W) {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[25]))) = W + dN
	oY = *(*int32)(unsafe.Add(a, _consts[27]))
	oZ = 7
	*(*uint8)(unsafe.Add(a, uint32(oY+int32(uint32(W)>>4)))) = uint8(oZ)
	X = W
al:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = base.F64_convert_i32_u(X)
	o1 = 0
	o2 = *(*int32)(unsafe.Add(a, _consts[22]))
	Y = o2 + X
	*(*uint16)(unsafe.Add(a, uint32(Y)+2)) = uint16(oW)
	*(*uint16)(unsafe.Add(a, uint32(Y))) = uint16(o1)
	*(*int64)(unsafe.Add(a, uint32(Y)+4)) = 65536
	dO = X + 16
	dP = 2147483647
	if uint32(dO) < uint32(dP) {
		goto am
	}
	dQ = dP
an:
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = dQ
	jb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = jc
	F = *(*int32)(unsafe.Add(a, _consts[22]))
	rZ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	q = F + base.I32_trunc_sat_f64_u(rZ)
	o3 = 195
	*(*uint8)(unsafe.Add(a, uint32(q)+16)) = uint8(o3)
	*(*uint8)(unsafe.Add(a, uint32(q)+17)) = uint8(bP)
	*(*float64)(unsafe.Add(a, uint32(q)+32)) = e9
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = 4682133377686437888
	o4 = 2
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(o4)
	dR = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[29])))
	if dR != 0 {
		goto ao
	}
	o5 = Fn2581(m, 110344)
	a = m.M
	o6 = m.ExcPending
	if o6 != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3472)) = base.F64_convert_i32_u(o5)
	bQ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = bQ
	jd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = jd
	je = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = je
	jf = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = jf
	Fn1456(m, b+4320, b+1760, 1072448, b+1744)
	a = m.M
	o7 = m.ExcPending
	if o7 != 0 {
		goto a
	}
ap:
	jg = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = jj
	Fn100(m, b+4320, l1, b+1728, b+1712)
	a = m.M
	o8 = m.ExcPending
	if o8 != 0 {
		goto a
	}
	jk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(l4))) = jl
	o9 = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if o9 == 0 {
		goto aq
	}
	jm = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = jp
	Fn1531(m, b+4320, b+1696, 4488, b+1680, 1416032, 1)
	a = m.M
	pa = m.ExcPending
	if pa != 0 {
		goto a
	}
	jq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = jr
	bR = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = bR
	bS = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = bS
	js = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = jt
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = bS
	Fn1531(m, b+4320, b+1664, 87808, b+1648, 1416104, 1)
	a = m.M
	pb = m.ExcPending
	if pb != 0 {
		goto a
	}
	ju = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = jv
	pc = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if pc == 7 {
		goto ar
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = 4607182418800017408
as:
	jw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = jx
	Fn2612(m, b+4320, b+1632, 87792, 1416176)
	a = m.M
	pd = m.ExcPending
	if pd != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = bT
	aW = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aW
	dT = base.I32_wrap_i64(bT)
	if dT == 72 {
		goto at
	}
	if dT != 7 {
		goto s
	}
	if base.I32_trunc_sat_f64_u(aW) != 0 {
		goto s
	}
	jy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = jy
	jz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = jz
	dU = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	dV = int32(*(*uint16)(unsafe.Add(a, uint32(dU<<1)+uint32(_consts[24]))))
	aD = dU * 12
	Z = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[25])))
	pe = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[26])))
	if uint32(pe) <= uint32(Z) {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[25]))) = Z + dV
	pf = *(*int32)(unsafe.Add(a, _consts[27]))
	pg = 72
	*(*uint8)(unsafe.Add(a, uint32(pf+int32(uint32(Z)>>4)))) = uint8(pg)
	r = Z
av:
	pi = 0
	dW = *(*int32)(unsafe.Add(a, _consts[22]))
	aa = dW + r
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = pi
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = 4
	dX = r + 16
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = dX
	*(*int32)(unsafe.Add(a, uint32(aa))) = 0
	base.MemoryFill(m, dW+dX, int32(0), int32(32))
	jA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = jA
	jB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = jB
	Fn2575(m, r, 0, b+1504)
	a = m.M
	pj = m.ExcPending
	if pj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(F+r))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = base.F64_convert_i32_u(r)
	pk = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	if pk == 0 {
		goto aw
	}
	jC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = jC
	jD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = jD
	jE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = jF
	Fn1531(m, b+4320, b+1488, 87792, b+1472, 1416248, 1)
	a = m.M
	pl = m.ExcPending
	if pl != 0 {
		goto a
	}
	jG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = jG
	jH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = jH
	if e == 0 {
		goto ax
	}
	bU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = bU
	bV = 4674740811257085952
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = bV
	jI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = jJ
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = bU
	Fn1139(m, b+3856, b+1456, b+1440, -1554927784)
	a = m.M
	pm = m.ExcPending
	if pm != 0 {
		goto a
	}
	jK = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	if jK == 1 {
		dY = b + 3856
		goto ay
	}
	jL = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = jM
	Fn1001(m, b+4304, b+1424)
	a = m.M
	pn = m.ExcPending
	if pn != 0 {
		goto a
	}
	dY = b + 4304
ay:
	E = *(*float64)(unsafe.Add(a, uint32(dY)))
	if base.F64_lt(base.F64_abs(E), float64(9.223372036854776e+18)) == 0 {
		goto az
	}
	d0 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(E))
aA:
	bW = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = bW
	*(*float64)(unsafe.Add(a, uint32(b)+3424)) = base.F64_convert_i32_s(d0 | 16)
	jN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = jN
	jO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = jP
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = bW
	Fn1531(m, b+4320, b+1408, 32800, b+1392, 1416320, 1)
	a = m.M
	po = m.ExcPending
	if po != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = bX
aB:
	kf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = kf
	kg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = kg
	kh = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = kh
	ki = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ki
	Fn1531(m, b+4320, b+1312, 87840, b+1296, 1416464, 1)
	a = m.M
	py = m.ExcPending
	if py != 0 {
		goto a
	}
	kj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = kj
	kk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = kk
	b6 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = b6
	b7 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = b7
	kl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	km = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = km
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = kl
	Fn1531(m, b+4320, b+1280, 87936, b+1264, 1416536, 1)
	a = m.M
	pz = m.ExcPending
	if pz != 0 {
		goto a
	}
	kn = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ko
	goto b
aC:
	Fn2501(m, 42, 67560)
	a = m.M
	oR = m.ExcPending
	if oR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	Fn2501(m, 42, 67560)
	a = m.M
	oQ = m.ExcPending
	if oQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	Fn2501(m, 42, 67560)
	a = m.M
	oP = m.ExcPending
	if oP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	Fn2501(m, 42, 67560)
	a = m.M
	oO = m.ExcPending
	if oO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	Fn2501(m, 42, 67560)
	a = m.M
	oN = m.ExcPending
	if oN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	Fn2501(m, 42, 67560)
	a = m.M
	oM = m.ExcPending
	if oM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	Fn2501(m, 42, 67560)
	a = m.M
	oL = m.ExcPending
	if oL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	Fn2501(m, 42, 67560)
	a = m.M
	oK = m.ExcPending
	if oK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	Fn2501(m, 42, 67560)
	a = m.M
	oJ = m.ExcPending
	if oJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	Fn2501(m, 42, 67560)
	a = m.M
	oI = m.ExcPending
	if oI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = 4607182418800017408
	if e == 0 {
		goto aK
	}
	a0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = a0
	a1 = 4674740811257085952
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = a1
	fM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = fN
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = a0
	Fn1139(m, b+4112, b+3248, b+3232, -1554927784)
	a = m.M
	m0 = m.ExcPending
	if m0 != 0 {
		goto a
	}
	fO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	if fO == 1 {
		cY = b + 4112
		goto aL
	}
	fP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = fQ
	Fn1001(m, b+4304, b+3216)
	a = m.M
	m1 = m.ExcPending
	if m1 != 0 {
		goto a
	}
	cY = b + 4304
aL:
	x = *(*float64)(unsafe.Add(a, uint32(cY)))
	if base.F64_lt(base.F64_abs(x), float64(9.223372036854776e+18)) == 0 {
		goto aM
	}
	c0 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(x))
aN:
	a2 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = a2
	*(*float64)(unsafe.Add(a, uint32(b)+3808)) = base.F64_convert_i32_s(c0 & -129)
	fR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = fT
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = a2
	Fn1531(m, b+4320, b+3200, 32800, b+3184, 1408112, 1)
	a = m.M
	m2 = m.ExcPending
	if m2 != 0 {
		goto a
	}
	goto e
O:
	if at == 0 {
		goto e
	}
	fK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = fL
	mZ = Fn2487(m, b+3264)
	a = m.M
	if mZ == 0 {
		goto e
	}
	goto j
aM:
	if 9218868437227405311 < base.I64_reinterpret_f64(x)&9223372036854775807 {
		cZ = 0
		goto aO
	}
	eO = float64(4.294967296e+09)
	aN = base.F64_copysign(base.F64_sub(x, base.F64_mul(base.F64_trunc(base.F64_mul(x, float64(2.3283064365386963e-10))), eO)), x)
	if base.F64_lt(aN, float64(0)) != 0 {
		goto aP
	}
	eP = aN
aQ:
	cZ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(eP))
aO:
	c0 = cZ
	goto aN
aP:
	eP = base.F64_add(aN, eO)
	goto aQ
P:
	fY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = fZ
	Fn2612(m, b+4320, b+3168, 32800, 1408184)
	a = m.M
	m4 = m.ExcPending
	if m4 != 0 {
		goto a
	}
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = f1
	goto Q
S:
	if 9218868437227405311 < base.I64_reinterpret_f64(y)&9223372036854775807 {
		c2 = 0
		goto aR
	}
	eQ = float64(4.294967296e+09)
	aO = base.F64_copysign(base.F64_sub(y, base.F64_mul(base.F64_trunc(base.F64_mul(y, float64(2.3283064365386963e-10))), eQ)), y)
	if base.F64_lt(aO, float64(0)) != 0 {
		goto aS
	}
	eR = aO
aT:
	c2 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(eR))
aR:
	c3 = c2
	goto T
aS:
	eR = base.F64_add(aO, eQ)
	goto aT
W:
	if 9218868437227405311 < base.I64_reinterpret_f64(z)&9223372036854775807 {
		c5 = 0
		goto aU
	}
	eS = float64(4.294967296e+09)
	aP = base.F64_copysign(base.F64_sub(z, base.F64_mul(base.F64_trunc(base.F64_mul(z, float64(2.3283064365386963e-10))), eS)), z)
	if base.F64_lt(aP, float64(0)) != 0 {
		goto aV
	}
	eT = aP
aW:
	c5 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(eT))
aU:
	c6 = c5
	goto X
aV:
	eT = base.F64_add(aP, eS)
	goto aW
k:
	gl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = gm
	Fn2612(m, b+4320, b+3040, 87936, 1410992)
	a = m.M
	nd = m.ExcPending
	if nd != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = au
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = a8
	if base.I32_wrap_i64(au) != 7 {
		goto aX
	}
	rG = *(*float64)(unsafe.Add(a, uint32(b)+3984))
	if base.I32_trunc_sat_f64_u(rG) == 0 {
		goto t
	}
aX:
	gn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = gp
	Fn2612(m, b+4320, b+3024, 94056, 1411064)
	a = m.M
	ne = m.ExcPending
	if ne != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = a9
	gq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = gq
	if base.I32_wrap_i64(a9) != 7 {
		goto aY
	}
	rH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	if base.I32_trunc_sat_f64_u(rH) == 0 {
		goto t
	}
aY:
	gr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = gG
	Fn38(m, l0, l1, b+3008, b+2992, b+2976, b+2960, b+2944, b+2928, b+2912, b+2896)
	a = m.M
	nf = m.ExcPending
	if nf != 0 {
		goto a
	}
	goto b
l:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	if 1 < uint64(a7+-1) {
		goto aZ
	}
	eV = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	eW = float64(0)
	if base.F64_gt(eV, eW)|base.F64_lt(eV, eW) == 1 {
		goto u
	}
	goto f
Y:
	if ax&255 == 0 {
		goto m
	}
	gf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = gg
	na = Fn2487(m, b+1248)
	a = m.M
	if na == 0 {
		goto m
	}
	goto l
u:
	gj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = gk
	Fn111(m, b+4320, l1, b+1216)
	a = m.M
	nc = m.ExcPending
	if nc != 0 {
		goto a
	}
	goto p
aZ:
	if a7 == 0 {
		goto f
	}
	gh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = gi
	nb = Fn2487(m, b+1232)
	a = m.M
	if nb == 0 {
		goto f
	}
	goto u
t:
	ba = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	if 1 < uint64(ba+-1) {
		goto a0
	}
	eX = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	eY = float64(0)
	if base.F64_gt(eX, eY)|base.F64_lt(eX, eY) != 1 {
		goto g
	}
a1:
	Fn114(m, b+4320, l1)
	a = m.M
	nh = m.ExcPending
	if nh != 0 {
		goto a
	}
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = gK
	Fn2612(m, b+4320, b+2864, 106704, 1414160)
	a = m.M
	ni = m.ExcPending
	if ni != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = bb
	gL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = gM
	Fn2612(m, b+4320, b+2848, 88000, 1414232)
	a = m.M
	nj = m.ExcPending
	if nj != 0 {
		goto a
	}
	gN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = gN
	rI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = rI
	gO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = gP
	Fn2612(m, b+4160, b+2832, 87840, 1414304)
	a = m.M
	nk = m.ExcPending
	if nk != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = bd
	Fn2612(m, b+4144, b+2816, 87808, 1414376)
	a = m.M
	nl = m.ExcPending
	if nl != 0 {
		goto a
	}
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = gR
	gS = int64(*(*uint32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))))
	rJ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	Fn2612(m, b+4320, b+2800, 69488, 1414448)
	a = m.M
	nm = m.ExcPending
	if nm != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = bf
	nn = 2
	c7 = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	c8 = int32(*(*uint16)(unsafe.Add(a, uint32(c7<<1)+uint32(_consts[24]))))
	ay = c7 * 12
	J = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[25])))
	no = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[26])))
	if uint32(no) <= uint32(J) {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[25]))) = J + c8
	np = *(*int32)(unsafe.Add(a, _consts[27]))
	nq = 7
	*(*uint8)(unsafe.Add(a, uint32(np+int32(uint32(J)>>4)))) = uint8(nq)
	K = J
a3:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = base.F64_convert_i32_u(K)
	ns = 0
	nt = *(*int32)(unsafe.Add(a, _consts[22]))
	L = nt + K
	*(*uint16)(unsafe.Add(a, uint32(L)+2)) = uint16(nn)
	*(*uint16)(unsafe.Add(a, uint32(L))) = uint16(ns)
	*(*int64)(unsafe.Add(a, uint32(L)+4)) = 65536
	c9 = K + 16
	da = 2147483647
	if uint32(c9) < uint32(da) {
		goto a4
	}
	db = da
a5:
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = db
	g = *(*int32)(unsafe.Add(a, _consts[22]))
	rK = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	k = g + base.I32_trunc_sat_f64_u(rK)
	nu = 195
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(nu)
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = 4681108632849350656
	rL = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*float64)(unsafe.Add(a, uint32(k)+32)) = rL
	gT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*uint8)(unsafe.Add(a, uint32(k)+17)) = uint8(gT)
	nv = 2
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(nv)
	dc = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[31])))
	if dc != 0 {
		goto a6
	}
	nw = Fn2581(m, 110248)
	a = m.M
	nx = m.ExcPending
	if nx != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3568)) = base.F64_convert_i32_u(nw)
	bh = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = bh
	gU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = gW
	Fn1456(m, b+4320, b+2784, 1072232, b+2768)
	a = m.M
	ny = m.ExcPending
	if ny != 0 {
		goto a
	}
a7:
	gX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = g0
	Fn100(m, b+4240, l1, b+2752, b+2736)
	a = m.M
	nz = m.ExcPending
	if nz != 0 {
		goto a
	}
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = g4
	Fn2612(m, b+4064, b+2720, 88008, 1414520)
	a = m.M
	nA = m.ExcPending
	if nA != 0 {
		goto a
	}
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	if g5 == 1 {
		dd = b + 4064
		goto a8
	}
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = g7
	Fn1001(m, b+4320, b+2704)
	a = m.M
	nB = m.ExcPending
	if nB != 0 {
		goto a
	}
	dd = b + 4320
a8:
	A = *(*float64)(unsafe.Add(a, uint32(dd)))
	if base.F64_lt(base.F64_abs(A), float64(9.223372036854776e+18)) == 0 {
		goto a9
	}
	df = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(A))
ba:
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+4048)) = base.F64_convert_i32_u(df & 1206910976)
	nC = *(*int32)(unsafe.Add(a, uint32(b)+4088))
	if nC == 0 {
		goto aJ
	}
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+4048))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+4056))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = hb
	Fn1531(m, b+4320, b+2688, 88008, b+2672, 1414592, 1)
	a = m.M
	nD = m.ExcPending
	if nD != 0 {
		goto a
	}
	if gS != 7 {
		goto bb
	}
	if base.I32_trunc_sat_f64_u(rJ) == 0 {
		goto bc
	}
bb:
	hc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = hf
	Fn100(m, b+4208, l1, b+2656, b+2640)
	a = m.M
	nE = m.ExcPending
	if nE != 0 {
		goto a
	}
	hg = int64(*(*uint32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))))
	bt = hg
bd:
	if base.I32_wrap_i64(bt) == 0 {
		goto aG
	}
	hw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = hz
	Fn1531(m, b+4320, b+2448, 4488, b+2432, 1414736, 1)
	a = m.M
	nL = m.ExcPending
	if nL != 0 {
		goto a
	}
	hA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = hB
	nM = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	if nM == 0 {
		goto aF
	}
	hC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = hF
	Fn1531(m, b+4320, b+2416, 4488, b+2400, 1414808, 1)
	a = m.M
	nN = m.ExcPending
	if nN != 0 {
		goto a
	}
	hG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = hJ
	Fn1531(m, b+4320, b+2384, 87808, b+2368, 1414880, 1)
	a = m.M
	nO = m.ExcPending
	if nO != 0 {
		goto a
	}
	if e == 0 {
		goto aE
	}
	hK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = hN
	Fn1531(m, b+4320, b+2352, 87840, b+2336, 1414952, 1)
	a = m.M
	nP = m.ExcPending
	if nP != 0 {
		goto a
	}
	hO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = hP
	bu = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = bu
	bv = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = bv
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = hR
	Fn579(m, b+4320, b+2320, b+2304)
	a = m.M
	nQ = m.ExcPending
	if nQ != 0 {
		goto a
	}
	hS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = hT
	Fn2612(m, b+4320, b+2288, 87840, 1415024)
	a = m.M
	nR = m.ExcPending
	if nR != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = bw
	rM = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = rM
	hU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = hV
	Fn2612(m, b+4320, b+2272, 87840, 1415096)
	a = m.M
	nS = m.ExcPending
	if nS != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = bx
	Fn2612(m, b+3968, b+2256, 87936, 1415168)
	a = m.M
	nT = m.ExcPending
	if nT != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = bz
	hW = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = hW
	if base.I32_wrap_i64(bz) != 7 {
		goto v
	}
	rN = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	if base.I32_trunc_sat_f64_u(rN) != 0 {
		goto v
	}
	rO = *(*float64)(unsafe.Add(a, uint32(l4)))
	hX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	Fn613(m, b+4320, l1)
	a = m.M
	nU = m.ExcPending
	if nU != 0 {
		goto a
	}
	rP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	hY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	nV = 2
	dj = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	dk = int32(*(*uint16)(unsafe.Add(a, uint32(dj<<1)+uint32(_consts[24]))))
	az = dj * 12
	N = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[25])))
	nW = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[26])))
	if uint32(nW) <= uint32(N) {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[25]))) = N + dk
	nX = *(*int32)(unsafe.Add(a, _consts[27]))
	nY = 7
	*(*uint8)(unsafe.Add(a, uint32(nX+int32(uint32(N)>>4)))) = uint8(nY)
	O = N
bf:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = base.F64_convert_i32_u(O)
	n0 = 0
	n1 = *(*int32)(unsafe.Add(a, _consts[22]))
	P = n1 + O
	*(*uint16)(unsafe.Add(a, uint32(P)+2)) = uint16(nV)
	*(*uint16)(unsafe.Add(a, uint32(P))) = uint16(n0)
	*(*int64)(unsafe.Add(a, uint32(P)+4)) = 65536
	dl = O + 16
	dm = 2147483647
	if uint32(dl) < uint32(dm) {
		goto bg
	}
	dn = dm
bh:
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = dn
	rQ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	l = g + base.I32_trunc_sat_f64_u(rQ)
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(hX)
	*(*uint8)(unsafe.Add(a, uint32(l)+17)) = uint8(hY)
	*(*float64)(unsafe.Add(a, uint32(l)+32)) = rP
	*(*float64)(unsafe.Add(a, uint32(l)+24)) = rO
	n2 = 2
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(n2)
	do = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[34])))
	if do != 0 {
		goto bi
	}
	n3 = Fn2581(m, 110000)
	a = m.M
	n4 = m.ExcPending
	if n4 != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = base.F64_convert_i32_u(n3)
	bA = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = bA
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = h1
	Fn1456(m, b+4304, b+2048, 1071872, b+2032)
	a = m.M
	n5 = m.ExcPending
	if n5 != 0 {
		goto a
	}
bj:
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = h3
bk:
	if base.I32_wrap_i64(bw) == 0 {
		goto aD
	}
	iA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = iD
	Fn1531(m, b+4320, b+2016, 87936, b+2000, 1415528, 1)
	a = m.M
	oB = m.ExcPending
	if oB != 0 {
		goto a
	}
	iE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = iF
	oC = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	iG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = iL
	Fn537(m, b+4320, l1, b+1984, b+1968, b+1952)
	a = m.M
	oD = m.ExcPending
	if oD != 0 {
		goto a
	}
	iM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = iN
	if oC == 0 {
		goto aC
	}
	iO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = iR
	Fn1531(m, b+3920, b+1936, 88024, b+1920, 1415600, 1)
	a = m.M
	oE = m.ExcPending
	if oE != 0 {
		goto a
	}
	dL = g + l1
	bK = int64(*(*uint8)(unsafe.Add(a, uint32(dL)+3488)))
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = bK
	rY = *(*float64)(unsafe.Add(a, uint32(dL)+3480))
	*(*float64)(unsafe.Add(a, uint32(b)+3904)) = rY
	iS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = iU
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = bK
	Fn1531(m, b+3888, b+1904, 87936, b+1888, 1415672, 1)
	a = m.M
	oF = m.ExcPending
	if oF != 0 {
		goto a
	}
	iV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = iW
	Fn2612(m, b+3872, b+1872, 87840, 1415744)
	a = m.M
	oG = m.ExcPending
	if oG != 0 {
		goto a
	}
	iX = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = i0
	Fn579(m, l0, b+1856, b+1840)
	a = m.M
	oH = m.ExcPending
	if oH != 0 {
		goto a
	}
	goto b
a0:
	if ba == 0 {
		goto g
	}
	gH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = gI
	ng = Fn2487(m, b+2880)
	a = m.M
	if ng == 0 {
		goto g
	}
	goto a1
a2:
	nr = Fn2503(m, c8, 7)
	a = m.M
	K = nr
	goto a3
a4:
	db = c9
	goto a5
a6:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(dc)
	goto a7
a9:
	if 9218868437227405311 < base.I64_reinterpret_f64(A)&9223372036854775807 {
		de = 0
		goto bl
	}
	eZ = float64(4.294967296e+09)
	aR = base.F64_copysign(base.F64_sub(A, base.F64_mul(base.F64_trunc(base.F64_mul(A, float64(2.3283064365386963e-10))), eZ)), A)
	if base.F64_lt(aR, float64(0)) != 0 {
		goto bm
	}
	e0 = aR
bn:
	de = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e0))
bl:
	df = de
	goto ba
bm:
	e0 = base.F64_add(aR, eZ)
	goto bn
bc:
	bi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = bj
	bk = 4619567317775286272
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = bk
	bl = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = bj
	bm = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = bm
	bn = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = bl
	hh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = hi
	Fn755(m, b+4272, l1, b+2624, b+2608, b+2592, b+2576)
	a = m.M
	nF = m.ExcPending
	if nF != 0 {
		goto a
	}
	nG = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	if nG == 0 {
		goto aI
	}
	hj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = hm
	Fn1531(m, b+4304, b+2560, 88040, b+2544, 1119464, 1)
	a = m.M
	nH = m.ExcPending
	if nH != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = bo
	hn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = hn
	bp = bo & 4294967295
	if bp == 0 {
		goto aH
	}
	bq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = bq
	ho = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = hp
	br = 4674740811257085952
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = bq
	Fn1139(m, b+4000, b+2528, b+2512, -1554927784)
	a = m.M
	nI = m.ExcPending
	if nI != 0 {
		goto a
	}
	hq = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	if hq == 1 {
		dg = b + 4000
		goto bo
	}
	hr = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = hs
	Fn1001(m, b+4320, b+2496)
	a = m.M
	nJ = m.ExcPending
	if nJ != 0 {
		goto a
	}
	dg = b + 4320
bo:
	B = *(*float64)(unsafe.Add(a, uint32(dg)))
	if base.F64_lt(base.F64_abs(B), float64(9.223372036854776e+18)) == 0 {
		goto bp
	}
	di = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(B))
bq:
	*(*float64)(unsafe.Add(a, uint32(b)+3536)) = base.F64_convert_i32_s(di | 2)
	bs = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = bs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = hu
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = bs
	hv = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = hv
	Fn1531(m, b+4032, b+2480, 32800, b+2464, 1414664, 1)
	a = m.M
	nK = m.ExcPending
	if nK != 0 {
		goto a
	}
	bt = bp
	goto bd
bp:
	if 9218868437227405311 < base.I64_reinterpret_f64(B)&9223372036854775807 {
		dh = 0
		goto br
	}
	e1 = float64(4.294967296e+09)
	aS = base.F64_copysign(base.F64_sub(B, base.F64_mul(base.F64_trunc(base.F64_mul(B, float64(2.3283064365386963e-10))), e1)), B)
	if base.F64_lt(aS, float64(0)) != 0 {
		goto bs
	}
	e2 = aS
bt:
	dh = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e2))
br:
	di = dh
	goto bq
bs:
	e2 = base.F64_add(aS, e1)
	goto bt
v:
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = h5
	Fn2612(m, b+3952, b+2240, 99552, 1415240)
	a = m.M
	n6 = m.ExcPending
	if n6 != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = bB
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h6
	if base.I32_wrap_i64(bB) != 7 {
		goto bu
	}
	rR = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	if base.I32_trunc_sat_f64_u(rR) == 0 {
		goto bv
	}
bu:
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3936)) = base.F64_convert_i32_u(l1)
	dp = g + l1
	bC = int64(*(*uint8)(unsafe.Add(a, uint32(dp)+2416)))
	rS = *(*float64)(unsafe.Add(a, uint32(dp)+2408))
	*(*float64)(unsafe.Add(a, uint32(b)+3920)) = rS
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = bC
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = h7
	Fn2612(m, b+4320, b+2224, 69528, 1415312)
	a = m.M
	n7 = m.ExcPending
	if n7 != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = av
	aT = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*float64)(unsafe.Add(a, uint32(b)+3984)) = aT
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = h9
	Fn2612(m, b+3904, b+2208, 109936, 1415384)
	a = m.M
	n8 = m.ExcPending
	if n8 != 0 {
		goto a
	}
	e3 = *(*float64)(unsafe.Add(a, uint32(b)+3904))
	bD = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	if bD != 1 {
		goto bw
	}
	if av != 1 {
		goto c
	}
	if base.F64_ne(e3, aT) != 0 {
		goto c
	}
	o = b + 3952
d:
	bH = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = bH
bx:
	ik = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = il
	Fn2612(m, b+3936, b+2128, 109984, 1415456)
	a = m.M
	om = m.ExcPending
	if om != 0 {
		goto a
	}
	im = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	if im == 1 {
		dz = b + 3936
		goto by
	}
	in = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = in
	io = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = io
	Fn1001(m, b+4320, b+2112)
	a = m.M
	on = m.ExcPending
	if on != 0 {
		goto a
	}
	dz = b + 4320
by:
	C = *(*float64)(unsafe.Add(a, uint32(dz)))
	if base.F64_lt(base.F64_abs(C), float64(9.223372036854776e+18)) == 0 {
		goto bz
	}
	dB = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(C))
bA:
	ip = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if ip == 1 {
		dC = l4
		goto bB
	}
	iq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = ir
	Fn1001(m, b+4304, b+2096)
	a = m.M
	oo = m.ExcPending
	if oo != 0 {
		goto a
	}
	dC = b + 4304
bB:
	D = *(*float64)(unsafe.Add(a, uint32(dC)))
	if base.F64_lt(base.F64_abs(D), float64(9.223372036854776e+18)) == 0 {
		goto bC
	}
	dE = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(D))
bD:
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = 1
	e8 = base.F64_convert_i32_s(dE | dB)
	*(*float64)(unsafe.Add(a, uint32(b)+3920)) = e8
	rW = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	is = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	op = 2
	dF = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	dG = int32(*(*uint16)(unsafe.Add(a, uint32(dF<<1)+uint32(_consts[24]))))
	aB = dF * 12
	T = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[25])))
	oq = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[26])))
	if uint32(oq) <= uint32(T) {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[25]))) = T + dG
	or = *(*int32)(unsafe.Add(a, _consts[27]))
	os = 7
	*(*uint8)(unsafe.Add(a, uint32(or+int32(uint32(T)>>4)))) = uint8(os)
	U = T
bF:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = base.F64_convert_i32_u(U)
	ou = 0
	ov = *(*int32)(unsafe.Add(a, _consts[22]))
	V = ov + U
	*(*uint16)(unsafe.Add(a, uint32(V)+2)) = uint16(op)
	*(*uint16)(unsafe.Add(a, uint32(V))) = uint16(ou)
	*(*int64)(unsafe.Add(a, uint32(V)+4)) = 65536
	dH = U + 16
	dI = 2147483647
	if uint32(dH) < uint32(dI) {
		goto bG
	}
	dJ = dI
bH:
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = dJ
	it = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = iu
	rX = *(*float64)(unsafe.Add(a, uint32(b)+3904))
	p = g + base.I32_trunc_sat_f64_u(rX)
	ow = 1
	*(*uint8)(unsafe.Add(a, uint32(p)+16)) = uint8(ow)
	*(*uint8)(unsafe.Add(a, uint32(p)+17)) = uint8(is)
	*(*float64)(unsafe.Add(a, uint32(p)+32)) = rW
	*(*float64)(unsafe.Add(a, uint32(p)+24)) = e8
	ox = 2
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(ox)
	dK = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[37])))
	if dK != 0 {
		goto bI
	}
	oy = Fn2581(m, 110312)
	a = m.M
	oz = m.ExcPending
	if oz != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3488)) = base.F64_convert_i32_u(oy)
	bJ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = bJ
	iv = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = ix
	Fn1456(m, b+4320, b+2080, 1072376, b+2064)
	a = m.M
	oA = m.ExcPending
	if oA != 0 {
		goto a
	}
bJ:
	iy = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = iz
	goto bk
be:
	nZ = Fn2503(m, dk, 7)
	a = m.M
	O = nZ
	goto bf
bg:
	dn = dl
	goto bh
bi:
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(do)
	goto bj
bv:
	Fn613(m, b+4192, l1)
	a = m.M
	ol = m.ExcPending
	if ol != 0 {
		goto a
	}
	goto bx
c:
	bE = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = bE
	ds = b + 3840
	oa = 2
	dt = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	du = int32(*(*uint16)(unsafe.Add(a, uint32(dt<<1)+uint32(_consts[24]))))
	aA = dt * 12
	Q = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[25])))
	ob = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[26])))
	if uint32(ob) <= uint32(Q) {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[25]))) = Q + du
	oc = *(*int32)(unsafe.Add(a, _consts[27]))
	od = 7
	*(*uint8)(unsafe.Add(a, uint32(oc+int32(uint32(Q)>>4)))) = uint8(od)
	R = Q
bL:
	*(*int64)(unsafe.Add(a, uint32(ds)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(ds))) = base.F64_convert_i32_u(R)
	of = 0
	og = *(*int32)(unsafe.Add(a, _consts[22]))
	S = og + R
	*(*uint16)(unsafe.Add(a, uint32(S)+2)) = uint16(oa)
	*(*uint16)(unsafe.Add(a, uint32(S))) = uint16(of)
	*(*int64)(unsafe.Add(a, uint32(S)+4)) = 65536
	dv = R + 16
	dw = 2147483647
	if uint32(dv) < uint32(dw) {
		goto bM
	}
	dx = dw
bN:
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = dx
	rT = *(*float64)(unsafe.Add(a, uint32(b)+3840))
	n = g + base.I32_trunc_sat_f64_u(rT)
	rU = *(*float64)(unsafe.Add(a, uint32(b)+3872))
	*(*float64)(unsafe.Add(a, uint32(n)+24)) = rU
	ie = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*uint8)(unsafe.Add(a, uint32(n)+16)) = uint8(ie)
	rV = *(*float64)(unsafe.Add(a, uint32(b)+3856))
	*(*float64)(unsafe.Add(a, uint32(n)+32)) = rV
	ig = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*uint8)(unsafe.Add(a, uint32(n)+17)) = uint8(ig)
	oh = 2
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(oh)
	dy = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[38])))
	if dy != 0 {
		goto bO
	}
	oi = Fn2581(m, 110280)
	a = m.M
	oj = m.ExcPending
	if oj != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3504)) = base.F64_convert_i32_u(oi)
	bG = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = bG
	ih = *(*int64)(unsafe.Add(a, uint32(b)+3840))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+3848))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = ij
	Fn1456(m, b+4320, b+2160, 1072304, b+2144)
	a = m.M
	ok = m.ExcPending
	if ok != 0 {
		goto a
	}
	o = b + 3840
	goto d
bw:
	dq = base.I32_wrap_i64(av)
	dr = base.I32_wrap_i64(bD)
	if dr&-129 != 67 {
		goto bP
	}
	if dq&-129 == 67 {
		goto bQ
	}
bP:
	if dr != dq {
		goto c
	}
	if base.I32_trunc_sat_f64_u(e3) != base.I32_trunc_sat_f64_u(aT) {
		goto c
	}
	o = b + 3952
	goto d
bQ:
	ia = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = id
	n9 = Fn2594(m, b+2192, b+2176)
	a = m.M
	if n9 == 0 {
		goto c
	}
	o = b + 3952
	goto d
bK:
	oe = Fn2503(m, du, 7)
	a = m.M
	R = oe
	goto bL
bM:
	dx = dv
	goto bN
bO:
	*(*uint16)(unsafe.Add(a, uint32(n)+6)) = uint16(dy)
	o = b + 3840
	goto d
bz:
	if 9218868437227405311 < base.I64_reinterpret_f64(C)&9223372036854775807 {
		dA = 0
		goto bR
	}
	e4 = float64(4.294967296e+09)
	aU = base.F64_copysign(base.F64_sub(C, base.F64_mul(base.F64_trunc(base.F64_mul(C, float64(2.3283064365386963e-10))), e4)), C)
	if base.F64_lt(aU, float64(0)) != 0 {
		goto bS
	}
	e5 = aU
bT:
	dA = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e5))
bR:
	dB = dA
	goto bA
bS:
	e5 = base.F64_add(aU, e4)
	goto bT
bC:
	if 9218868437227405311 < base.I64_reinterpret_f64(D)&9223372036854775807 {
		dD = 0
		goto bU
	}
	e6 = float64(4.294967296e+09)
	aV = base.F64_copysign(base.F64_sub(D, base.F64_mul(base.F64_trunc(base.F64_mul(D, float64(2.3283064365386963e-10))), e6)), D)
	if base.F64_lt(aV, float64(0)) != 0 {
		goto bV
	}
	e7 = aV
bW:
	dD = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e7))
bU:
	dE = dD
	goto bD
bV:
	e7 = base.F64_add(aV, e6)
	goto bW
bE:
	ot = Fn2503(m, dG, 7)
	a = m.M
	U = ot
	goto bF
bG:
	dJ = dH
	goto bH
bI:
	*(*uint16)(unsafe.Add(a, uint32(p)+6)) = uint16(dK)
	goto bJ
ak:
	o0 = Fn2503(m, dN, 7)
	a = m.M
	X = o0
	goto al
am:
	dQ = dO
	goto an
ao:
	*(*uint16)(unsafe.Add(a, uint32(q)+6)) = uint16(dR)
	goto ap
bX:
	Fn2501(m, 42, 67560)
	a = m.M
	pD = m.ExcPending
	if pD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	Fn2501(m, 42, 67560)
	a = m.M
	pC = m.ExcPending
	if pC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	Fn2501(m, 42, 67560)
	a = m.M
	pB = m.ExcPending
	if pB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	Fn2501(m, 42, 67560)
	a = m.M
	pA = m.ExcPending
	if pA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	if e == 0 {
		goto bX
	}
	goto aB
ar:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = 2
	r0 = *(*float64)(unsafe.Add(a, uint32(l2)))
	dS = base.I32_trunc_sat_f64_u(r0)
	if dS != 0 {
		goto bY
	}
	fa = float64(0)
bZ:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = fa
	if dS == 0 {
		goto w
	}
	goto as
bY:
	fa = float64(1)
	goto bZ
x:
	kd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = kd
	ke = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = ke
	goto w
s:
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = b4
	Fn2612(m, b+3840, b+1376, 68512, 1480616)
	a = m.M
	pw = m.ExcPending
	if pw != 0 {
		goto a
	}
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+3840))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = j5
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+3848))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = j6
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = j7
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = j8
	j9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = j9
	ka = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = ka
	Fn1682(m, b+4320, b+1360, b+1344, b+1328)
	a = m.M
	px = m.ExcPending
	if px != 0 {
		goto a
	}
	kb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = kb
	kc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = kc
	goto x
at:
	pp = *(*int32)(unsafe.Add(a, uint32(F+base.I32_trunc_sat_f64_u(aW))+12))
	if pp == 0 {
		goto b0
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = bZ
	Fn2612(m, b+4320, b+1616, 68512, 1416392)
	a = m.M
	pq = m.ExcPending
	if pq != 0 {
		goto a
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = b1
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = jR
	jS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = jS
	jT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = jT
	Fn1682(m, b+4320, b+1600, b+1584, b+1568)
	a = m.M
	pr = m.ExcPending
	if pr != 0 {
		goto a
	}
	jU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = jV
b1:
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = j3
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = j4
	goto x
au:
	ph = Fn2503(m, dV, 72)
	a = m.M
	r = ph
	goto av
az:
	if 9218868437227405311 < base.I64_reinterpret_f64(E)&9223372036854775807 {
		dZ = 0
		goto b2
	}
	fb = float64(4.294967296e+09)
	aX = base.F64_copysign(base.F64_sub(E, base.F64_mul(base.F64_trunc(base.F64_mul(E, float64(2.3283064365386963e-10))), fb)), E)
	if base.F64_lt(aX, float64(0)) != 0 {
		goto b3
	}
	fc = aX
b4:
	dZ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(fc))
b2:
	d0 = dZ
	goto aA
b3:
	fc = base.F64_add(aX, fb)
	goto b4
b0:
	ps = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	ab = Fn2481(m, ps, 72)
	a = m.M
	pt = m.ExcPending
	if pt != 0 {
		goto a
	}
	ac = F + ab
	*(*int64)(unsafe.Add(a, uint32(ac)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = ab + 16
	d1 = 0
	*(*int32)(unsafe.Add(a, uint32(ac))) = d1
	jW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = jW
	jX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = jX
	Fn2575(m, ab, d1, b+1552)
	a = m.M
	pu = m.ExcPending
	if pu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3408)) = base.F64_convert_i32_u(ab)
	b3 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = b3
	jY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = jY
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = jZ
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = j0
	Fn1136(m, b+4320, b+1536, b+1520)
	a = m.M
	pv = m.ExcPending
	if pv != 0 {
		goto a
	}
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = j1
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j2
	goto b1
q:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ar
	b8 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+2032)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = b8
	r2 = *(*float64)(unsafe.Add(a, uint32(d)+2024))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = r2
	kr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = kr
	ks = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ks
	kt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = kt
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = b8
	Fn674(m, b+4320, l1, b+1184, b+1168)
	a = m.M
	pG = m.ExcPending
	if pG != 0 {
		goto a
	}
	ku = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = ku
	kv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(l2))) = kv
	pH = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if pH != 7 {
		goto b5
	}
	r3 = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(r3) == 0 {
		goto y
	}
b5:
	kw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = kw
	kx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = kx
	Fn2612(m, b+4320, b+1152, 73896, 1408832)
	a = m.M
	pI = m.ExcPending
	if pI != 0 {
		goto a
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = b9
	pJ = Fn2593(m, b+1136, 94032, 1)
	a = m.M
	if pJ != 0 {
		goto y
	}
	ky = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = kz
b6:
	kA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(l2))) = kA
	cb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = cb
	ff = *(*float64)(unsafe.Add(a, uint32(l2)))
	cc = cb & 4294967295
	if cc == 7 {
		goto b7
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = 4607182418800017408
b8:
	kB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = kB
	kC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = kC
	kD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = kD
	kE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = kE
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+4048)) = ar
	d3 = 7
	pK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1936)))
	if pK != d3 {
		goto z
	}
	r4 = *(*float64)(unsafe.Add(a, uint32(d)+1928))
	if base.I32_trunc_sat_f64_u(r4) != 0 {
		goto z
	}
	ec = d3
	fj = float64(0)
b9:
	ed = b + 4032
	pY = 4
	ee = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	ef = int32(*(*uint16)(unsafe.Add(a, uint32(ee<<1)+uint32(_consts[24]))))
	aG = ee * 12
	ag = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[25])))
	pZ = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[26])))
	if uint32(pZ) <= uint32(ag) {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[25]))) = ag + ef
	p0 = *(*int32)(unsafe.Add(a, _consts[27]))
	p1 = 7
	*(*uint8)(unsafe.Add(a, uint32(p0+int32(uint32(ag)>>4)))) = uint8(p1)
	ah = ag
cb:
	*(*int64)(unsafe.Add(a, uint32(ed)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(ed))) = base.F64_convert_i32_u(ah)
	p3 = 0
	p4 = *(*int32)(unsafe.Add(a, _consts[22]))
	ai = p4 + ah
	*(*uint16)(unsafe.Add(a, uint32(ai)+2)) = uint16(pY)
	*(*uint16)(unsafe.Add(a, uint32(ai))) = uint16(p3)
	*(*int64)(unsafe.Add(a, uint32(ai)+4)) = 65536
	eg = ah + 16
	eh = 2147483647
	if uint32(eg) < uint32(eh) {
		goto cc
	}
	ei = eh
cd:
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = ei
	r6 = *(*float64)(unsafe.Add(a, uint32(b)+4032))
	h = f + base.I32_trunc_sat_f64_u(r6)
	r7 = *(*float64)(unsafe.Add(a, uint32(b)+4064))
	*(*float64)(unsafe.Add(a, uint32(h)+24)) = r7
	kI = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(kI)
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(ec)
	p5 = 1793
	*(*uint16)(unsafe.Add(a, uint32(h)+18)) = uint16(p5)
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = fj
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = 4737786807993761792
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = 0
	p6 = 4
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(p6)
	ej = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[40])))
	if ej != 0 {
		goto ce
	}
	p7 = Fn2581(m, 109856)
	a = m.M
	p8 = m.ExcPending
	if p8 != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3744)) = base.F64_convert_i32_u(p7)
	ce = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ce
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = kJ
	kK = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = kK
	kL = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = kL
	Fn1456(m, b+4320, b+1088, 1071656, b+1072)
	a = m.M
	p9 = m.ExcPending
	if p9 != 0 {
		goto a
	}
cf:
	qa = *(*int32)(unsafe.Add(a, uint32(b)+4088))
	if qa == 0 {
		goto cg
	}
	kM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = kM
	kN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = kN
	kO = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = kO
	kP = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = kP
	Fn1531(m, b+4320, b+1056, 87936, b+1040, 1408904, 1)
	a = m.M
	qb = m.ExcPending
	if qb != 0 {
		goto a
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = j
	cf = 4625759767262920704
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cf
	H = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = H
	I = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = H
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = j
	Fn755(m, b+3728, l1, b+1024, b+1008, b+992, b+976)
	a = m.M
	qc = m.ExcPending
	if qc != 0 {
		goto a
	}
	qd = *(*int32)(unsafe.Add(a, uint32(b)+3736))
	if qd == 0 {
		goto ch
	}
	kQ = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = kQ
	kR = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = kR
	kS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = kS
	kT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = kT
	Fn1531(m, b+4256, b+960, 87856, b+944, 1408976, 1)
	a = m.M
	qe = m.ExcPending
	if qe != 0 {
		goto a
	}
	kU = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = kU
	kV = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(l4))) = kV
	qf = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if qf == 0 {
		goto ci
	}
	kW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = kW
	kX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = kX
	kY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = kY
	kZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = kZ
	Fn1531(m, b+4320, b+928, 4488, b+912, 1409048, 1)
	a = m.M
	qg = m.ExcPending
	if qg != 0 {
		goto a
	}
	k0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = k0
	k1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = k1
	k2 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = k2
	k3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = k3
	Fn1531(m, b+4320, b+896, 87840, b+880, 1409120, 1)
	a = m.M
	qh = m.ExcPending
	if qh != 0 {
		goto a
	}
	k4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = k4
	k5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = k5
	*(*uint8)(unsafe.Add(a, uint32(d)+2016)) = uint8(e)
	r8 = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(d)+2008)) = r8
	if uint32(aw) < 3 {
		goto h
	}
	qi = 0
	ek = *(*int32)(unsafe.Add(a, _consts[43]))
	if ek == qi {
		goto h
	}
	if uint32(l1) < uint32(ek) {
		goto cj
	}
	qj = *(*int32)(unsafe.Add(a, _consts[44]))
	el = int32(uint32(l1) >> 5)
	em = qj + el&134217472 + el&224
	k6 = *(*int64)(unsafe.Add(a, uint32(em)))
	k7 = *(*int64)(unsafe.Add(a, uint32(em)+16))
	if k6&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(k7^-1) == 0 {
		goto h
	}
cj:
	qk = *(*int32)(unsafe.Add(a, _consts[45]))
	ql = 1
	*(*uint8)(unsafe.Add(a, uint32(qk+int32(uint32(l1)>>9)))) = uint8(ql)
h:
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+4000)) = ar
	qm = 7
	*(*uint8)(unsafe.Add(a, uint32(d)+2064)) = uint8(qm)
	*(*int64)(unsafe.Add(a, uint32(d)+2056)) = 0
	qn = 0
	en = *(*int32)(unsafe.Add(a, _consts[43]))
	if en == qn {
		goto A
	}
	if uint32(l1) < uint32(en) {
		goto ck
	}
	qo = *(*int32)(unsafe.Add(a, _consts[44]))
	eo = int32(uint32(l1) >> 5)
	ep = qo + eo&134217472 + eo&224
	k8 = *(*int64)(unsafe.Add(a, uint32(ep)))
	k9 = *(*int64)(unsafe.Add(a, uint32(ep)+16))
	if k8&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(k9^-1) == 0 {
		goto A
	}
ck:
	qp = *(*int32)(unsafe.Add(a, _consts[45]))
	qq = 1
	*(*uint8)(unsafe.Add(a, uint32(qp+int32(uint32(l1)>>9)))) = uint8(qq)
A:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = 0
cl:
	la = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = la
	lb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = lb
	if cc != 7 {
		goto cm
	}
	if base.I32_trunc_sat_f64_u(ff) == 0 {
		goto ah
	}
cm:
	lc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = lc
	ld = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ld
	Fn253(m, b+3648, b+864)
	a = m.M
	qr = m.ExcPending
	if qr != 0 {
		goto a
	}
	cg = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	if 1 < uint64(cg+-1) {
		goto cn
	}
	fk = *(*float64)(unsafe.Add(a, uint32(b)+3648))
	fl = float64(0)
	if base.F64_gt(fk, fl)|base.F64_lt(fk, fl) == 1 {
		goto B
	}
C:
	if e == 0 {
		goto co
	}
	cj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = cj
	ck = 4737786807993761792
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = ck
	li = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = li
	lj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = lj
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cj
	Fn1531(m, b+4160, b+800, 88040, b+784, 1409264, 1)
	a = m.M
	qy = m.ExcPending
	if qy != 0 {
		goto a
	}
cp:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
ag:
	if aE&255 == 0 {
		goto r
	}
	kp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = kp
	kq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = kq
	pF = Fn2487(m, b+1200)
	a = m.M
	if pF == 0 {
		goto r
	}
	goto q
y:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = 0
	goto b6
co:
	Fn2501(m, 42, 67560)
	a = m.M
	qz = m.ExcPending
	if qz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cq:
	Fn2501(m, 42, 67560)
	a = m.M
	qx = m.ExcPending
	if qx != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ci:
	Fn2501(m, 42, 67560)
	a = m.M
	qw = m.ExcPending
	if qw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ch:
	Fn2501(m, 42, 67560)
	a = m.M
	qv = m.ExcPending
	if qv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cg:
	Fn2501(m, 42, 67560)
	a = m.M
	qu = m.ExcPending
	if qu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b7:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = 2
	d2 = base.I32_trunc_sat_f64_u(ff)
	if d2 != 0 {
		goto cr
	}
	fg = float64(0)
cs:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = fg
	if d2 == 0 {
		goto cl
	}
	goto b8
cr:
	fg = float64(1)
	goto cs
z:
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1904)))
	fh = *(*float64)(unsafe.Add(a, uint32(d)+1896))
	*(*float64)(unsafe.Add(a, uint32(b)+4032)) = fh
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = base.I64_extend_i32_u(d4) & 255
	r5 = *(*float64)(unsafe.Add(a, uint32(d)+1912))
	pL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1920)))
	d5 = b + 4016
	pM = 2
	d6 = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	d7 = int32(*(*uint16)(unsafe.Add(a, uint32(d6<<1)+uint32(_consts[24]))))
	aF = d6 * 12
	ad = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[25])))
	pN = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[26])))
	if uint32(pN) <= uint32(ad) {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[25]))) = ad + d7
	pO = *(*int32)(unsafe.Add(a, _consts[27]))
	pP = 7
	*(*uint8)(unsafe.Add(a, uint32(pO+int32(uint32(ad)>>4)))) = uint8(pP)
	ae = ad
cu:
	*(*int64)(unsafe.Add(a, uint32(d5)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(d5))) = base.F64_convert_i32_u(ae)
	pR = 0
	pS = *(*int32)(unsafe.Add(a, _consts[22]))
	af = pS + ae
	*(*uint16)(unsafe.Add(a, uint32(af)+2)) = uint16(pM)
	*(*uint16)(unsafe.Add(a, uint32(af))) = uint16(pR)
	*(*int64)(unsafe.Add(a, uint32(af)+4)) = 65536
	d8 = ae + 16
	d9 = 2147483647
	if uint32(d8) < uint32(d9) {
		goto cv
	}
	ea = d9
cw:
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = ea
	fi = *(*float64)(unsafe.Add(a, uint32(b)+4016))
	s = f + base.I32_trunc_sat_f64_u(fi)
	*(*uint8)(unsafe.Add(a, uint32(s)+16)) = uint8(d4)
	*(*uint8)(unsafe.Add(a, uint32(s)+17)) = uint8(pL)
	*(*float64)(unsafe.Add(a, uint32(s)+32)) = r5
	*(*float64)(unsafe.Add(a, uint32(s)+24)) = fh
	pT = 2
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(pT)
	eb = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[46])))
	if eb != 0 {
		goto cx
	}
	pU = Fn2581(m, 109824)
	a = m.M
	pV = m.ExcPending
	if pV != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3760)) = base.F64_convert_i32_u(pU)
	cd = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cd
	kF = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = kF
	kG = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = kG
	kH = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = kH
	Fn1456(m, b+4320, b+1120, 1071584, b+1104)
	a = m.M
	pW = m.ExcPending
	if pW != 0 {
		goto a
	}
cy:
	pX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4024)))
	ec = pX
	fj = fi
	goto b9
ct:
	pQ = Fn2503(m, d7, 7)
	a = m.M
	ae = pQ
	goto cu
cv:
	ea = d8
	goto cw
cx:
	*(*uint16)(unsafe.Add(a, uint32(s)+6)) = uint16(eb)
	goto cy
ca:
	p2 = Fn2503(m, ef, 7)
	a = m.M
	ah = p2
	goto cb
cc:
	ei = eg
	goto cd
ce:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(ej)
	goto cf
B:
	if e == 0 {
		goto cq
	}
	ch = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = ch
	ci = 4629700416936869888
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = ci
	lg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = lg
	lh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = lh
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ch
	Fn1531(m, b+4160, b+832, 88040, b+816, 1409192, 1)
	a = m.M
	qt = m.ExcPending
	if qt != 0 {
		goto a
	}
	goto cp
cn:
	if cg == 0 {
		goto C
	}
	le = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = le
	lf = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = lf
	qs = Fn2487(m, b+848)
	a = m.M
	if qs == 0 {
		goto C
	}
	goto B
ai:
	qC = Fn2503(m, es, eq)
	a = m.M
	G = qC
	goto aj
n:
	Fn114(m, b+4320, l1)
	a = m.M
	qJ = m.ExcPending
	if qJ != 0 {
		goto a
	}
	lx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = lx
	ly = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ly
	Fn2612(m, b+4320, b+624, 88000, 1409480)
	a = m.M
	qK = m.ExcPending
	if qK != 0 {
		goto a
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ct
	r9 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	lz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	qL = 2
	eu = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	ev = int32(*(*uint16)(unsafe.Add(a, uint32(eu<<1)+uint32(_consts[24]))))
	aI = eu * 12
	al = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[25])))
	qM = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[26])))
	if uint32(qM) <= uint32(al) {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[25]))) = al + ev
	qN = *(*int32)(unsafe.Add(a, _consts[27]))
	qO = 7
	*(*uint8)(unsafe.Add(a, uint32(qN+int32(uint32(al)>>4)))) = uint8(qO)
	am = al
cA:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = base.F64_convert_i32_u(am)
	qQ = 0
	qR = *(*int32)(unsafe.Add(a, _consts[22]))
	an = qR + am
	*(*uint16)(unsafe.Add(a, uint32(an)+2)) = uint16(qL)
	*(*uint16)(unsafe.Add(a, uint32(an))) = uint16(qQ)
	*(*int64)(unsafe.Add(a, uint32(an)+4)) = 65536
	ew = am + 16
	ex = 2147483647
	if uint32(ew) < uint32(ex) {
		goto cB
	}
	ey = ex
cC:
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = ey
	sa = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	t = f + base.I32_trunc_sat_f64_u(sa)
	qS = 195
	*(*uint8)(unsafe.Add(a, uint32(t)+16)) = uint8(qS)
	*(*uint8)(unsafe.Add(a, uint32(t)+17)) = uint8(lz)
	*(*float64)(unsafe.Add(a, uint32(t)+32)) = r9
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = 4681108632849350656
	qT = 2
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(qT)
	ez = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[47])))
	if ez != 0 {
		goto cD
	}
	qU = Fn2581(m, 109904)
	a = m.M
	qV = m.ExcPending
	if qV != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3600)) = base.F64_convert_i32_u(qU)
	cv = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cv
	lA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = lA
	lB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = lB
	lC = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = lC
	Fn1456(m, b+4320, b+608, 1071728, b+592)
	a = m.M
	qW = m.ExcPending
	if qW != 0 {
		goto a
	}
cE:
	cw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = cx
	cy = 4626885667169763328
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cy
	cz = 1
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = cz
	cA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = cA
	cB = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cA
	lD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = lD
	lE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = lE
	Fn755(m, b+4256, l1, b+576, b+560, b+544, b+528)
	a = m.M
	qX = m.ExcPending
	if qX != 0 {
		goto a
	}
	qY = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	if qY == 0 {
		goto cF
	}
	cC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = cC
	cD = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = cD
	lF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = lF
	lG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = lG
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cD
	Fn1531(m, b+4288, b+512, 88040, b+496, 1409552, 1)
	a = m.M
	qZ = m.ExcPending
	if qZ != 0 {
		goto a
	}
	lH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = lH
	lI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = lI
	cE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = cF
	cG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = cG
	cH = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = cH
	cI = 4619567317775286272
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = cI
	cJ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cG
	lJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = lJ
	lK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = lK
	Fn755(m, b+4272, l1, b+480, b+464, b+448, b+432)
	a = m.M
	q0 = m.ExcPending
	if q0 != 0 {
		goto a
	}
	q1 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	if q1 == 0 {
		goto cG
	}
	lL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = lL
	lM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = lM
	lN = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = lN
	lO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = lO
	Fn1531(m, b+4304, b+416, 88040, b+400, 1119464, 1)
	a = m.M
	q2 = m.ExcPending
	if q2 != 0 {
		goto a
	}
	lP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = lP
	lQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = lQ
	q3 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	if q3 == 0 {
		goto cH
	}
	lR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = lR
	lS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = lS
	lT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = lT
	lU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = lU
	Fn1531(m, b+4144, b+384, 4488, b+368, 1409624, 1)
	a = m.M
	q4 = m.ExcPending
	if q4 != 0 {
		goto a
	}
	q5 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	if q5 == 0 {
		goto cI
	}
	lV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = lV
	lW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = lW
	lX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = lX
	lY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = lY
	Fn1531(m, b+4320, b+352, 4488, b+336, 1409696, 1)
	a = m.M
	q6 = m.ExcPending
	if q6 != 0 {
		goto a
	}
	lZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = lZ
	l5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = l5
	l6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = l6
	l7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = l7
	l8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = l8
	l9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = l9
	Fn1531(m, b+4320, b+320, 87808, b+304, 1409768, 1)
	a = m.M
	q7 = m.ExcPending
	if q7 != 0 {
		goto a
	}
	ma = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ma
	mb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = mb
	if e == 0 {
		goto cJ
	}
	mc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = mc
	md = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = md
	me = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = me
	mf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = mf
	Fn1531(m, b+4096, b+288, 87840, b+272, 1409840, 1)
	a = m.M
	q8 = m.ExcPending
	if q8 != 0 {
		goto a
	}
	mg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = mg
	mh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = mh
	Fn2612(m, b+4080, b+256, 87840, 1409912)
	a = m.M
	q9 = m.ExcPending
	if q9 != 0 {
		goto a
	}
	cK = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = cK
	sb = *(*float64)(unsafe.Add(a, uint32(l4)))
	mi = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	Fn613(m, b+4320, l1)
	a = m.M
	ra = m.ExcPending
	if ra != 0 {
		goto a
	}
	sc = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	mj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	rb = 2
	eA = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	eB = int32(*(*uint16)(unsafe.Add(a, uint32(eA<<1)+uint32(_consts[24]))))
	aJ = eA * 12
	ao = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[25])))
	rc = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[26])))
	if uint32(rc) <= uint32(ao) {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[25]))) = ao + eB
	rd = *(*int32)(unsafe.Add(a, _consts[27]))
	re = 7
	*(*uint8)(unsafe.Add(a, uint32(rd+int32(uint32(ao)>>4)))) = uint8(re)
	ap = ao
cL:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = base.F64_convert_i32_u(ap)
	rg = 0
	rh = *(*int32)(unsafe.Add(a, _consts[22]))
	aq = rh + ap
	*(*uint16)(unsafe.Add(a, uint32(aq)+2)) = uint16(rb)
	*(*uint16)(unsafe.Add(a, uint32(aq))) = uint16(rg)
	*(*int64)(unsafe.Add(a, uint32(aq)+4)) = 65536
	eC = ap + 16
	eD = 2147483647
	if uint32(eC) < uint32(eD) {
		goto cM
	}
	eE = eD
cN:
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = eE
	sd = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	u = f + base.I32_trunc_sat_f64_u(sd)
	*(*uint8)(unsafe.Add(a, uint32(u)+16)) = uint8(mi)
	*(*uint8)(unsafe.Add(a, uint32(u)+17)) = uint8(mj)
	*(*float64)(unsafe.Add(a, uint32(u)+32)) = sc
	*(*float64)(unsafe.Add(a, uint32(u)+24)) = sb
	ri = 2
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(ri)
	eF = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[34])))
	if eF != 0 {
		goto cO
	}
	rj = Fn2581(m, 110000)
	a = m.M
	rk = m.ExcPending
	if rk != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = base.F64_convert_i32_u(rj)
	cM = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cM
	mk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = mk
	ml = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ml
	mm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = mm
	Fn1456(m, b+4304, b+240, 1071872, b+224)
	a = m.M
	rl = m.ExcPending
	if rl != 0 {
		goto a
	}
cP:
	mn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = mn
	mo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = mo
	rm = *(*int32)(unsafe.Add(a, uint32(b)+4072))
	if rm == 0 {
		goto cQ
	}
	mp = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = mp
	mq = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = mq
	mr = *(*int64)(unsafe.Add(a, uint32(b)+4048))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = mr
	ms = *(*int64)(unsafe.Add(a, uint32(b)+4056))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ms
	Fn1531(m, b+4320, b+208, 87936, b+192, 1410200, 1)
	a = m.M
	rn = m.ExcPending
	if rn != 0 {
		goto a
	}
	mt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	mu = *(*int64)(unsafe.Add(a, uint32(l2)))
	mv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = mv
	mw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = mw
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = mu
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = mt
	mx = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = mx
	my = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = my
	ro = *(*int32)(unsafe.Add(a, uint32(b)+4088))
	Fn537(m, b+4032, l1, b+176, b+160, b+144)
	a = m.M
	rp = m.ExcPending
	if rp != 0 {
		goto a
	}
	if ro == 0 {
		goto cR
	}
	mz = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = mz
	mA = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = mA
	mB = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = mB
	mC = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = mC
	Fn1531(m, b+4320, b+128, 88024, b+112, 1410344, 1)
	a = m.M
	rq = m.ExcPending
	if rq != 0 {
		goto a
	}
	cN = int64(*(*uint8)(unsafe.Add(a, uint32(d)+3488)))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = cN
	se = *(*float64)(unsafe.Add(a, uint32(d)+3480))
	*(*float64)(unsafe.Add(a, uint32(b)+4016)) = se
	mD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = mD
	mE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = mE
	mF = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = mF
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cN
	Fn1531(m, b+4320, b+96, 87936, b+80, 1410416, 1)
	a = m.M
	rr = m.ExcPending
	if rr != 0 {
		goto a
	}
	cO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = cO
	cP = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cP
	mG = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = mG
	mH = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = mH
	Fn579(m, l0, b+64, b+48)
	a = m.M
	rs = m.ExcPending
	if rs != 0 {
		goto a
	}
	goto b
Z:
	if cs == 0 {
		goto o
	}
	lv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = lv
	lw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = lw
	qI = Fn2487(m, b+640)
	a = m.M
	if qI == 0 {
		goto o
	}
	goto n
cz:
	qP = Fn2503(m, ev, 7)
	a = m.M
	am = qP
	goto cA
cB:
	ey = ew
	goto cC
cD:
	*(*uint16)(unsafe.Add(a, uint32(t)+6)) = uint16(ez)
	goto cE
cR:
	Fn2501(m, 42, 67560)
	a = m.M
	rz = m.ExcPending
	if rz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cQ:
	Fn2501(m, 42, 67560)
	a = m.M
	ry = m.ExcPending
	if ry != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cJ:
	Fn2501(m, 42, 67560)
	a = m.M
	rx = m.ExcPending
	if rx != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cI:
	Fn2501(m, 42, 67560)
	a = m.M
	rw = m.ExcPending
	if rw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cH:
	Fn2501(m, 42, 67560)
	a = m.M
	rv = m.ExcPending
	if rv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cG:
	Fn2501(m, 42, 67560)
	a = m.M
	ru = m.ExcPending
	if ru != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cF:
	Fn2501(m, 42, 67560)
	a = m.M
	rt = m.ExcPending
	if rt != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cK:
	rf = Fn2503(m, eB, 7)
	a = m.M
	ap = rf
	goto cL
cM:
	eE = eC
	goto cN
cO:
	*(*uint16)(unsafe.Add(a, uint32(u)+6)) = uint16(eF)
	goto cP
}
func Fn276(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var B, ct, b, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4 int32
	var a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk int32
	var bl, bm, bn, bo, cu, bp, bq, br, bs, bt, bu, bv, f, c, j, k int32
	var l, n, o, g, p, q, h, r, s, d, t, u, v, w, x, e int32
	var y, i, ax, A, C, L, N, O, P, ab, af, ag, bw, bx, aj, ak int32
	var cv, cw, cx, cy, by, cz, bz, ay, al, bA, cA, cB, cC, az, bB, au int32
	var bC, aA, aB, cD, cE, cF, cG, cH, U, V, W, X, aa, ad, as, ac int32
	var cI, cJ, cK, cL, cM, cN, D, E, F, G, H, ah, ai, bD, Q, R int32
	var cO, cP, bE, cQ, bF, cR, aC, ap, am, cS, cT, cU, cV, bG, cW, cX int32
	var cY, cZ, c0, aD, c1, c2, an, aE, c3, c4, c5, bH, bI, c6, c7, bJ int32
	var aF, aG, at, bK, c8, c9, bL, da, bM, db, bN, bO, dc, dd, de, df int32
	var aH, Y, bP, dg, dh, di, bQ, bR, dj, dk, dl, bS, dm, dn, do, bT int32
	var dp, dq, dr, ds, dt, du, dv, dw, dx, dy, bU, bV, aI, bW, bX, dz int32
	var aJ, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO int32
	var dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4 int32
	var d5 int32
	var aK, bY, bZ, b0, z, S, T, aL, aq, b1, aM, b2, d6, d7, d8, b3 float64
	var b4, K, Z, d9, aN, ea, I, J, ar, b5, aO, b6, eb, b7, b8, ec float64
	var b9, ed, ca, ee, ef, eg, eh, ei, ej float64
	var ae, ek, el, em, en, eo, ep, eq, er, es, et, eu, ev, ew, ex, ey int64
	var ez, eA, eB, eC, eD, cb, cc, eE, eF, eG, eH, cd, eI, av, eJ, eK int64
	var ce, cf, aw, eL, eM, eN, eO, cg, eP, eQ, eR, eS, eT, aP, eU, eV int64
	var eW, eX, eY, eZ, e0, ch, ci, e1, e2, e3, e4, e5, e6, e7, ao, cj int64
	var e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn int64
	var fo, fp, fq, fr, fs, ft, fu, fv, ck, cl, fw, fx, cm, cn, fy, fz int64
	var fA, fB, fC, fD, co, cp, fE, fF, fG, fH, fI, fJ, cq, fK, fL, fM int64
	var fN, fO, fP, fQ, fR, cr, fS, fT, fU, fV, fW, fX, aQ, aR, fY, fZ int64
	var cs, f0, f1, f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, gc, gd int64
	_, _, _, _, _, _ = cG, c5, c7, c8, dc, de
	B = 0
	aK = float64(0)
	ct = m.G0
	b = ct - 1440
	m.G0 = b
	aS = -1
	aT = B
	aU = B
	aV = B
	aW = B
	aX = B
	aY = B
	aZ = B
	a0 = B
	bY = aK
	a1 = B
	a2 = B
	a3 = B
	a4 = B
	a5 = B
	a6 = B
	a7 = B
	a8 = B
	a9 = B
	ba = B
	bb = B
	bc = B
	bd = B
	be = B
	bf = B
	bg = B
	bZ = aK
	b0 = aK
	bh = B
	bi = B
	bj = B
	bk = B
	bl = B
	bm = B
	bn = B
	bo = B
v:
	if aS == 1 {
		goto w
	}
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ae
	ek = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = el
	cu = 0
	bp = *(*int32)(unsafe.Add(a, _consts[22]))
	bq = bp + l1
	br = l2 + 8
	bs = b + 1184
	bt = b + 1232
	bu = b + 1264
	bv = cu
	f = bp
	c = b + 1216
	j = bq + 1456
	k = bq + 1448
	l = b + 928
	n = b + 720
	o = b + 768
	g = b + 832
	z = base.F64_convert_i32_u(l1)
	p = b + 1040
	q = b + 1168
	h = b + 1056
	r = b + 1280
	s = b + 1072
	d = b + 1248
	t = br
	u = br
	v = bs
	w = bs
	x = bt
	e = bt
	y = bu
	i = bu
x:
	ax = bv
	A = bf
	C = bg
	S = bZ
	T = b0
	L = bh
	N = bi
	O = bj
	P = bk
	ab = bl
	af = bm
	ag = bn
	bw = bo
l:
	switch ax {
	case 0:
		goto y
	default:
	}
	if bw != 0 {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1208)) = z
	eI = int64(*(*uint8)(unsafe.Add(a, uint32(j))))
	*(*int64)(unsafe.Add(a, uint32(w))) = eI
	d8 = *(*float64)(unsafe.Add(a, uint32(k)))
	*(*float64)(unsafe.Add(a, uint32(b)+1176)) = d8
	*(*int32)(unsafe.Add(a, uint32(b)+1288)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+1292)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+1316)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+1320)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+1324)) = O
	bC = 1
	aA = af & bC
	*(*uint8)(unsafe.Add(a, uint32(b)+1331)) = uint8(aA)
	*(*int32)(unsafe.Add(a, uint32(b)+1332)) = P
	*(*float64)(unsafe.Add(a, uint32(b)+1304)) = T
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = S
	av = 0
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = av
	aB = ag & bC
	*(*uint8)(unsafe.Add(a, uint32(b)+1339)) = uint8(aB)
	*(*int32)(unsafe.Add(a, uint32(b)+1340)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+1344)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+1348)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1352)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+1356)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1360)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1364)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+1368)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1372)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1376)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1380)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1384)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1388)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+1400)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1404)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1408)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1412)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1416)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1420)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1424)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1428)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1432)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1436)) = i
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = eK
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = av
	Fn1693(m, b+952, b+688, b+672)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = cf
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+1288)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+1292)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = S
	*(*float64)(unsafe.Add(a, uint32(b)+1304)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+1316)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+1320)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+1324)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+1332)) = P
	*(*uint8)(unsafe.Add(a, uint32(b)+1331)) = uint8(aA)
	*(*uint8)(unsafe.Add(a, uint32(b)+1339)) = uint8(aB)
	*(*int32)(unsafe.Add(a, uint32(b)+1340)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+1344)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+1348)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1352)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+1356)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1360)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1364)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+1368)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1372)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1376)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1380)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1384)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1388)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+1400)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1404)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1408)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1412)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1416)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1420)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1424)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1428)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1432)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1436)) = i
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = eM
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ce
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = eO
	Fn1689(m, b+920, b+656, b+640, b+624, b+608)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	cg = *(*int64)(unsafe.Add(a, uint32(l)))
	if 1 < uint64(cg+-1) {
		goto A
	}
	b3 = *(*float64)(unsafe.Add(a, uint32(b)+920))
	b4 = float64(0)
	if base.F64_gt(b3, b4)|base.F64_lt(b3, b4) != 1 {
		goto g
	}
B:
	cG = 0
	cH = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, _consts[50])) = cH + -1
	K = base.F64_add(S, float64(1))
	Z = T
	U = L
	V = N
	W = O
	X = P
	aa = ab
	ad = af
	as = ag
C:
	*(*int64)(unsafe.Add(a, uint32(e))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1224)) = K
	ac = as & 1
	if ac == 0 {
		goto D
	}
	cI = *(*int32)(unsafe.Add(a, uint32(X)))
	aN = base.F64_convert_i32_u(cI)
	aP = 1
E:
	*(*float64)(unsafe.Add(a, uint32(b)+1272)) = aN
	*(*int64)(unsafe.Add(a, uint32(r))) = aP
	eU = *(*int64)(unsafe.Add(a, uint32(x)))
	if eU != 1 {
		goto m
	}
	if aP != 1 {
		goto m
	}
	ea = *(*float64)(unsafe.Add(a, uint32(b)+1224))
	if base.F64_lt(ea, aN) != 0 {
		goto n
	}
	I = K
	J = Z
	D = U
	E = V
	F = W
	G = X
	H = aa
	ah = ad
	ai = as
b:
	*(*int32)(unsafe.Add(a, uint32(b)+1288)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+1292)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+1304)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+1316)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+1320)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+1324)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+1332)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+1340)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+1344)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+1348)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1352)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+1356)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1360)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1364)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+1368)) = n
	bD = 1
	Q = ah & bD
	*(*uint8)(unsafe.Add(a, uint32(b)+1331)) = uint8(Q)
	R = ai & bD
	*(*uint8)(unsafe.Add(a, uint32(b)+1339)) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(b)+1376)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1372)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1380)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1384)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1388)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+1400)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1404)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1408)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1412)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1416)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1420)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1424)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1428)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1432)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1436)) = i
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = e0
	Fn2612(m, b+888, b+528, 87840, 1465424)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = ch
	*(*int32)(unsafe.Add(a, uint32(b)+1288)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+1292)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+1304)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+1316)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+1320)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+1324)) = F
	*(*uint8)(unsafe.Add(a, uint32(b)+1331)) = uint8(Q)
	*(*int32)(unsafe.Add(a, uint32(b)+1332)) = G
	*(*uint8)(unsafe.Add(a, uint32(b)+1339)) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(b)+1340)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+1344)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+1348)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1352)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+1356)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1360)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1364)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+1368)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1372)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1376)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1380)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1384)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1388)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+1400)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1404)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1408)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1412)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1416)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1420)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1424)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1428)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1432)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1436)) = i
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = e2
	Fn2612(m, b+872, b+512, 88008, 1465496)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(e)))
	if e5 == 1 {
		bF = b + 1224
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1292)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+1288)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+1304)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+1316)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+1320)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+1324)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+1332)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+1340)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+1344)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+1348)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1352)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+1356)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1360)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1364)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+1368)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1372)) = o
	*(*uint8)(unsafe.Add(a, uint32(b)+1331)) = uint8(Q)
	*(*uint8)(unsafe.Add(a, uint32(b)+1339)) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(b)+1380)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1376)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1384)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1388)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+1400)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1404)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1408)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1412)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1416)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1420)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1424)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1428)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1432)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1436)) = i
	bE = b + 856
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = e7
	Fn1001(m, bE, b+496)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	bF = bE
F:
	ar = *(*float64)(unsafe.Add(a, uint32(bF)))
	if base.F64_lt(base.F64_abs(ar), float64(9.223372036854776e+18)) == 0 {
		goto G
	}
	Y = C
	bP = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ar))
H:
	if bP&16384 == 0 {
		goto o
	}
	dg = *(*int32)(unsafe.Add(a, uint32(d)))
	switch dg {
	case 0:
		goto I
	default:
	case 7:
		goto J
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b)+1288)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+1292)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+1304)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+1316)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+1320)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+1324)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+1332)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+1340)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+1344)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+1348)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1352)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+1356)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1360)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1364)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+1368)) = n
	*(*uint8)(unsafe.Add(a, uint32(b)+1331)) = uint8(Q)
	*(*uint8)(unsafe.Add(a, uint32(b)+1339)) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(b)+1376)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1372)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1380)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1384)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1388)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+1400)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1404)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1408)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1412)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1416)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1420)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1424)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1428)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1432)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1436)) = i
	fy = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = fB
	Fn1531(m, b+840, b+480, 4488, b+464, 1465568, 1)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	fC = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = fD
L:
	ax = 0
	C = Y
	S = I
	T = J
	L = D
	N = E
	O = F
	P = G
	ab = H
	af = ah
	ag = ai
	goto l
d:
	m.G0 = b + 1440
	return
p:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto d
w:
	bv = 1
	f = aT
	c = aU
	j = aV
	k = aW
	l = aX
	n = aY
	o = aZ
	g = a0
	z = bY
	p = a1
	q = a2
	h = a3
	r = a4
	s = a5
	d = a6
	t = a7
	u = a8
	v = a9
	w = ba
	x = bb
	e = bc
	y = bd
	i = be
	goto x
h:
	goto M
N:
	ej = *(*float64)(unsafe.Add(a, uint32(b)+712))
	gd = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(i))) = gd
	*(*float64)(unsafe.Add(a, uint32(b)+1256)) = ej
	goto L
a:
	dy = int32(m.ExcTag)
	gc = int64(m.ExcVals[0])
	m.ExcPending = 0
	if dy == 0 {
		goto O
	}
	m.ExcPending = 1
P:
	return
G:
	*(*int32)(unsafe.Add(a, uint32(b)+1292)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+1288)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+1304)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+1316)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+1320)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+1324)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+1332)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+1340)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+1344)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+1348)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1352)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+1356)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1360)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1364)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+1368)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1372)) = o
	*(*uint8)(unsafe.Add(a, uint32(b)+1331)) = uint8(Q)
	*(*uint8)(unsafe.Add(a, uint32(b)+1339)) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(b)+1380)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1376)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1384)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1388)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+1400)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1404)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1408)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1412)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1416)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1420)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1424)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1428)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1432)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1436)) = i
	if 9218868437227405311 < base.I64_reinterpret_f64(ar)&9223372036854775807 {
		aH = 0
		goto Q
	}
	b5 = float64(4.294967296e+09)
	aO = base.F64_copysign(base.F64_sub(ar, base.F64_mul(base.F64_trunc(base.F64_mul(ar, float64(2.3283064365386963e-10))), b5)), ar)
	if base.F64_lt(aO, float64(0)) != 0 {
		goto R
	}
	b6 = aO
S:
	aH = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(b6))
Q:
	Y = aH
	bP = aH
	goto H
z:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	de = 0
	df = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, _consts[50])) = df + -1
	goto d
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	dc = 0
	dd = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, _consts[50])) = dd + -1
	goto d
n:
	*(*int64)(unsafe.Add(a, uint32(c))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1208)) = K
	if ac == 0 {
		goto T
	}
	if base.F64_gt(K, float64(-1)) == 0 {
		goto q
	}
	if base.F64_lt(K, float64(4.294967296e+09)) == 0 {
		goto q
	}
	ap = A
	am = base.I32_trunc_sat_f64_u(K)
U:
	if 2147483646 < uint32(am) {
		goto r
	}
	if base.F64_ne(K, base.F64_convert_i32_u(am)) != 0 {
		goto r
	}
	cS = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(cS) <= uint32(am) {
		goto s
	}
	cT = *(*int32)(unsafe.Add(a, uint32(V)))
	if uint32(cT) <= uint32(am) {
		goto s
	}
	cU = *(*int32)(unsafe.Add(a, uint32(U)))
	ao = *(*int64)(unsafe.Add(a, uint32(f+cU+am<<3)))
	if ao != 0 {
		goto V
	}
s:
	cj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cj
i:
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = e9
	cW = *(*int32)(unsafe.Add(a, uint32(q)))
	if cW != 0 {
		goto W
	}
	*(*int64)(unsafe.Add(a, uint32(p))) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1032)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+1288)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+1292)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+1316)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+1320)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+1324)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+1332)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+1340)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+1344)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+1348)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1352)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+1356)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1360)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1364)) = x
	*(*float64)(unsafe.Add(a, uint32(b)+1304)) = Z
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = K
	cX = ad & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+1331)) = uint8(cX)
	*(*uint8)(unsafe.Add(a, uint32(b)+1339)) = uint8(ac)
	*(*int32)(unsafe.Add(a, uint32(b)+1372)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1368)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1376)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1380)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1384)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1388)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+1400)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1404)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1408)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1412)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1416)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1420)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1424)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1428)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1432)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1436)) = i
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fb
	Fn1583(m, b+1160, b+32, am)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
W:
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = fd
	an = ap
j:
	*(*int32)(unsafe.Add(a, uint32(b)+1288)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+1292)) = an
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = K
	*(*float64)(unsafe.Add(a, uint32(b)+1304)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+1316)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+1320)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+1324)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+1332)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+1340)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+1344)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+1348)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1352)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+1356)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1360)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1364)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+1368)) = n
	aE = ad & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+1331)) = uint8(aE)
	*(*uint8)(unsafe.Add(a, uint32(b)+1339)) = uint8(ac)
	*(*int32)(unsafe.Add(a, uint32(b)+1376)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1372)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1380)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1384)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1388)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+1400)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1404)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1408)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1412)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1416)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1420)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1424)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1428)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1432)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1436)) = i
	fu = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fv
	Fn2612(m, b+984, b+16, 100040, 1465280)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = ck
	*(*int32)(unsafe.Add(a, uint32(b)+1288)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+1292)) = an
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = K
	*(*float64)(unsafe.Add(a, uint32(b)+1304)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+1316)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+1320)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+1324)) = W
	*(*uint8)(unsafe.Add(a, uint32(b)+1331)) = uint8(aE)
	*(*int32)(unsafe.Add(a, uint32(b)+1332)) = X
	*(*uint8)(unsafe.Add(a, uint32(b)+1339)) = uint8(ac)
	*(*int32)(unsafe.Add(a, uint32(b)+1340)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+1344)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+1348)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1352)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+1356)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1360)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1364)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+1368)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1372)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1376)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1380)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1384)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1388)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+1400)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1404)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1408)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1412)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1416)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1420)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1424)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1428)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1432)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1436)) = i
	fw = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b))) = fx
	Fn2612(m, b+968, b, 4392, 1465352)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	c5 = 0
	bH = *(*int32)(unsafe.Add(a, _consts[50]))
	bI = bH + 1
	*(*int32)(unsafe.Add(a, _consts[50])) = bI
	cm = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = cm
	c6 = *(*int32)(unsafe.Add(a, _consts[51]))
	if bH < c6 {
		bM = bI
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1292)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+1288)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = K
	*(*float64)(unsafe.Add(a, uint32(b)+1304)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+1316)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+1320)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+1324)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+1332)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+1340)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+1344)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+1348)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1352)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+1356)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1360)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1364)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+1368)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1372)) = o
	*(*uint8)(unsafe.Add(a, uint32(b)+1331)) = uint8(aE)
	*(*uint8)(unsafe.Add(a, uint32(b)+1339)) = uint8(ac)
	*(*int32)(unsafe.Add(a, uint32(b)+1380)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1376)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1384)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1388)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+1400)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1404)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1408)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1412)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1416)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1420)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1424)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1428)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1432)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1436)) = i
	c7 = 0
	bJ = *(*int32)(unsafe.Add(a, _consts[50]))
	aF = *(*int32)(unsafe.Add(a, _consts[51]))
	if bJ <= aF {
		bK = aF
		goto X
	}
	aG = aF
Y:
	if aG != 0 {
		goto Z
	}
	at = 8
aa:
	if at < bJ {
		aG = at
		goto Y
	}
	*(*int32)(unsafe.Add(a, _consts[51])) = at
	bK = at
X:
	c8 = 0
	c9 = *(*int32)(unsafe.Add(a, _consts[52]))
	bL = Fn906(m, c9, bK*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[52])) = bL
	if bL != 0 {
		goto ab
	}
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b)+1292)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+1288)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = S
	*(*float64)(unsafe.Add(a, uint32(b)+1304)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+1316)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+1320)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+1324)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+1332)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+1340)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+1344)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+1348)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1352)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+1356)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1360)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1364)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+1368)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1372)) = o
	bx = 1
	aj = af & bx
	*(*uint8)(unsafe.Add(a, uint32(b)+1331)) = uint8(aj)
	ak = ag & bx
	*(*uint8)(unsafe.Add(a, uint32(b)+1339)) = uint8(ak)
	*(*int32)(unsafe.Add(a, uint32(b)+1380)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1376)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1384)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1388)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+1400)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1404)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1408)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1412)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1416)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1420)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1424)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1428)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1432)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1436)) = i
	em = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = en
	Fn2612(m, b+1224, b+224, 87784, 1464992)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(d)))
	if eq != 1 {
		I = S
		J = T
		D = L
		E = N
		F = O
		G = P
		H = ab
		ah = af
		ai = ag
		goto b
	}
	aL = *(*float64)(unsafe.Add(a, uint32(b)+1240))
	if base.F64_ne(aL, float64(0))&base.F64_ne(aL, float64(11))&base.F64_ne(aL, float64(15)) != 0 {
		I = S
		J = T
		D = L
		E = N
		F = O
		G = P
		H = ab
		ah = af
		ai = ag
		goto b
	}
	cw = *(*int32)(unsafe.Add(a, uint32(i)))
	if cw != 9 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1288)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+1292)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = S
	*(*float64)(unsafe.Add(a, uint32(b)+1304)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+1316)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+1320)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+1324)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+1332)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+1340)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+1344)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+1348)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1352)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+1356)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1360)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1364)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+1368)) = n
	*(*uint8)(unsafe.Add(a, uint32(b)+1331)) = uint8(aj)
	*(*uint8)(unsafe.Add(a, uint32(b)+1339)) = uint8(ak)
	*(*int32)(unsafe.Add(a, uint32(b)+1376)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1372)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1380)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1384)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1388)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+1400)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1404)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1408)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1412)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1416)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1420)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1424)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1428)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1432)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1436)) = i
	er = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = es
	Fn1099(m, b+1128, b+192)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	et = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = eu
ad:
	ez = *(*int64)(unsafe.Add(a, uint32(e)))
	if ez == 1 {
		bz = b + 1224
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1292)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+1288)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = S
	*(*float64)(unsafe.Add(a, uint32(b)+1304)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+1316)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+1320)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+1324)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+1332)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+1340)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+1344)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+1348)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1352)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+1356)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1360)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1364)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+1368)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1372)) = o
	*(*uint8)(unsafe.Add(a, uint32(b)+1331)) = uint8(aj)
	*(*uint8)(unsafe.Add(a, uint32(b)+1339)) = uint8(ak)
	*(*int32)(unsafe.Add(a, uint32(b)+1380)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1376)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1384)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1388)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+1400)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1404)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1408)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1412)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1416)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1420)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1424)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1428)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1432)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1436)) = i
	by = b + 1096
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eB
	Fn1001(m, by, b+176)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	bz = by
ae:
	aq = *(*float64)(unsafe.Add(a, uint32(bz)))
	if base.F64_lt(base.F64_abs(aq), float64(9.223372036854776e+18)) == 0 {
		goto af
	}
	al = ab
	bA = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aq))
ag:
	if bA&16384 == 0 {
		I = S
		J = T
		D = L
		E = N
		F = O
		G = P
		H = al
		ah = af
		ai = ag
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1288)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+1292)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = S
	*(*float64)(unsafe.Add(a, uint32(b)+1304)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+1316)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+1320)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+1324)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+1332)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+1340)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+1344)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+1348)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1352)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+1356)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1360)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1364)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+1368)) = n
	*(*uint8)(unsafe.Add(a, uint32(b)+1331)) = uint8(aj)
	*(*uint8)(unsafe.Add(a, uint32(b)+1339)) = uint8(ak)
	*(*int32)(unsafe.Add(a, uint32(b)+1376)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1372)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1380)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1384)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1388)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+1400)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1404)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1408)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1412)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1416)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1420)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1424)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1428)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1432)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1436)) = i
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eD
	Fn2612(m, b+1080, b+160, 87960, 1465136)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = cc
	cB = *(*int32)(unsafe.Add(a, uint32(d)))
	if cB != 7 {
		goto ah
	}
	d6 = *(*float64)(unsafe.Add(a, uint32(b)+1240))
	if base.I32_trunc_sat_f64_u(d6) == 0 {
		I = S
		J = T
		D = L
		E = N
		F = O
		G = P
		H = al
		ah = af
		ai = ag
		goto b
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+1292)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+1288)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = S
	*(*float64)(unsafe.Add(a, uint32(b)+1304)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+1316)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+1320)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+1324)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+1332)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+1340)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+1344)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+1348)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1352)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+1356)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1360)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1364)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+1368)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1372)) = o
	*(*uint8)(unsafe.Add(a, uint32(b)+1331)) = uint8(aj)
	*(*uint8)(unsafe.Add(a, uint32(b)+1339)) = uint8(ak)
	*(*int32)(unsafe.Add(a, uint32(b)+1380)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1376)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1384)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1388)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+1400)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1404)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1408)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1412)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1416)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1420)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1424)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1428)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1432)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1436)) = i
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eF
	Fn2612(m, b+1208, b+144, 89008, 1465208)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = eH
	d7 = *(*float64)(unsafe.Add(a, uint32(b)+1240))
	az = base.I32_trunc_sat_f64_u(d7)
	cd = int64(*(*uint32)(unsafe.Add(a, uint32(d))))
	if cd != 7 {
		goto ai
	}
	if az == 0 {
		I = S
		J = T
		D = L
		E = N
		F = O
		G = P
		H = al
		ah = af
		ai = ag
		goto b
	}
ai:
	bB = base.I32_wrap_i64(cd)
	au = f + az
	K = float64(0)
	Z = base.F64_convert_i32_u(az)
	U = au + 4
	V = au + 8
	W = au
	X = au
	aa = al
	ad = base.B2i32(bB&-129 == 67)
	as = base.B2i32(bB == 72)
	goto C
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+1288)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+1292)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = S
	*(*float64)(unsafe.Add(a, uint32(b)+1304)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+1316)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+1320)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+1324)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+1332)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+1340)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+1344)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+1348)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1352)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+1356)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1360)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1364)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+1368)) = n
	*(*uint8)(unsafe.Add(a, uint32(b)+1331)) = uint8(aj)
	*(*uint8)(unsafe.Add(a, uint32(b)+1339)) = uint8(ak)
	*(*int32)(unsafe.Add(a, uint32(b)+1376)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1372)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1380)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1384)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1388)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+1400)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1404)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1408)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1412)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1416)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1420)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1424)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1428)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1432)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1436)) = i
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ew
	Fn2612(m, b+1112, b+208, 32800, 1465064)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ey
	goto ad
af:
	*(*int32)(unsafe.Add(a, uint32(b)+1292)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+1288)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = S
	*(*float64)(unsafe.Add(a, uint32(b)+1304)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+1316)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+1320)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+1324)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+1332)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+1340)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+1344)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+1348)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1352)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+1356)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1360)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1364)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+1368)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1372)) = o
	*(*uint8)(unsafe.Add(a, uint32(b)+1331)) = uint8(aj)
	*(*uint8)(unsafe.Add(a, uint32(b)+1339)) = uint8(ak)
	*(*int32)(unsafe.Add(a, uint32(b)+1380)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1376)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1384)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1388)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+1400)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1404)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1408)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1412)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1416)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1420)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1424)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1428)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1432)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1436)) = i
	if 9218868437227405311 < base.I64_reinterpret_f64(aq)&9223372036854775807 {
		ay = 0
		goto aj
	}
	b1 = float64(4.294967296e+09)
	aM = base.F64_copysign(base.F64_sub(aq, base.F64_mul(base.F64_trunc(base.F64_mul(aq, float64(2.3283064365386963e-10))), b1)), aq)
	if base.F64_lt(aM, float64(0)) != 0 {
		goto ak
	}
	b2 = aM
al:
	ay = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(b2))
aj:
	al = ay
	bA = ay
	goto ag
ak:
	b2 = base.F64_add(aM, b1)
	goto al
A:
	if cg == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1292)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+1288)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = S
	*(*float64)(unsafe.Add(a, uint32(b)+1304)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+1316)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+1320)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+1324)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+1332)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+1340)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+1344)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+1348)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1352)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+1356)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1360)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1364)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+1368)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1372)) = o
	*(*uint8)(unsafe.Add(a, uint32(b)+1331)) = uint8(aA)
	*(*uint8)(unsafe.Add(a, uint32(b)+1339)) = uint8(aB)
	*(*int32)(unsafe.Add(a, uint32(b)+1380)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1376)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1384)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1388)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+1400)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1404)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1408)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1412)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1416)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1420)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1424)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1428)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1432)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1436)) = i
	eP = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = eQ
	cF = Fn2487(m, b+592)
	a = m.M
	if cF == 0 {
		goto g
	}
	goto B
D:
	*(*int32)(unsafe.Add(a, uint32(b)+1288)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+1292)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = K
	*(*float64)(unsafe.Add(a, uint32(b)+1304)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+1316)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+1320)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+1324)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+1332)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+1340)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+1344)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+1348)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1352)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+1356)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1360)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1364)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+1368)) = n
	cJ = ad & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+1331)) = uint8(cJ)
	*(*uint8)(unsafe.Add(a, uint32(b)+1339)) = uint8(ac)
	*(*int32)(unsafe.Add(a, uint32(b)+1376)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1372)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1380)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1384)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1388)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+1400)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1404)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1408)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1412)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1416)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1420)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1424)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1428)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1432)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1436)) = i
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = eS
	Fn1690(m, b+1064, b+576)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	eT = *(*int64)(unsafe.Add(a, uint32(s)))
	d9 = *(*float64)(unsafe.Add(a, uint32(b)+1064))
	aN = d9
	aP = eT
	goto E
m:
	*(*int32)(unsafe.Add(a, uint32(b)+1292)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+1288)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = K
	*(*float64)(unsafe.Add(a, uint32(b)+1304)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+1316)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+1320)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+1324)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+1332)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+1340)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+1344)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+1348)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1352)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+1356)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1360)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1364)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+1368)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1372)) = o
	cL = ad & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+1331)) = uint8(cL)
	*(*uint8)(unsafe.Add(a, uint32(b)+1339)) = uint8(ac)
	*(*int32)(unsafe.Add(a, uint32(b)+1380)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1376)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1384)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1388)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+1400)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1404)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1408)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1412)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1416)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1420)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1424)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1428)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1432)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1436)) = i
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = eY
	cM = Fn2606(m, b+560, b+544)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	if cM == -1 {
		goto n
	}
	I = K
	J = Z
	D = U
	E = V
	F = W
	G = X
	H = aa
	ah = ad
	ai = as
	goto b
T:
	aD = ad & 1
	if aD == 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1288)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+1292)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = K
	*(*float64)(unsafe.Add(a, uint32(b)+1304)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+1316)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+1320)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+1324)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+1332)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+1340)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+1344)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+1348)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1352)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+1356)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1360)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1364)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+1368)) = n
	*(*uint8)(unsafe.Add(a, uint32(b)+1331)) = uint8(aD)
	*(*uint8)(unsafe.Add(a, uint32(b)+1339)) = uint8(ac)
	*(*int32)(unsafe.Add(a, uint32(b)+1376)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1372)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1380)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1384)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1388)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+1400)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1404)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1408)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1412)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1416)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1420)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1424)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1428)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1432)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1436)) = i
	fi = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fl
	Fn1086(m, b+1016, b+96, b+80)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	fm = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = fn
	an = A
	goto j
q:
	*(*int32)(unsafe.Add(a, uint32(b)+1292)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+1288)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = K
	*(*float64)(unsafe.Add(a, uint32(b)+1304)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+1316)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+1320)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+1324)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+1332)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+1340)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+1344)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+1348)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1352)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+1356)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1360)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1364)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+1368)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1372)) = o
	cR = ad & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+1331)) = uint8(cR)
	*(*uint8)(unsafe.Add(a, uint32(b)+1339)) = uint8(ac)
	*(*int32)(unsafe.Add(a, uint32(b)+1380)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1376)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1384)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1388)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+1400)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1404)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1408)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1412)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1416)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1420)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1424)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1428)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1432)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1436)) = i
	if base.F64_gt(K, float64(0)) != 0 {
		goto an
	}
	aC = 0
ao:
	ap = aC
	am = aC
	goto U
an:
	aC = -1
	goto ao
r:
	*(*int32)(unsafe.Add(a, uint32(b)+1292)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+1288)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = K
	*(*float64)(unsafe.Add(a, uint32(b)+1304)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+1316)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+1320)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+1324)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+1332)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+1340)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+1344)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+1348)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1352)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+1356)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1360)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1364)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+1368)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1372)) = o
	cZ = ad & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+1331)) = uint8(cZ)
	*(*uint8)(unsafe.Add(a, uint32(b)+1339)) = uint8(ac)
	*(*int32)(unsafe.Add(a, uint32(b)+1380)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1376)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1384)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1388)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+1400)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1404)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1408)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1412)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1416)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1420)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1424)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1428)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1432)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1436)) = i
	fe = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fh
	Fn1683(m, b+1176, b+64, b+48)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	an = ap
	goto j
V:
	if !(18444492273895866367 < uint64(ao)) {
		*(*int64)(unsafe.Add(a, uint32(h))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ao
		goto i
	}
	if ao&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+1292)) = ap
		*(*int32)(unsafe.Add(a, uint32(b)+1288)) = C
		*(*float64)(unsafe.Add(a, uint32(b)+1296)) = K
		*(*float64)(unsafe.Add(a, uint32(b)+1304)) = Z
		*(*int32)(unsafe.Add(a, uint32(b)+1316)) = U
		*(*int32)(unsafe.Add(a, uint32(b)+1320)) = V
		*(*int32)(unsafe.Add(a, uint32(b)+1324)) = W
		*(*int32)(unsafe.Add(a, uint32(b)+1332)) = X
		*(*int32)(unsafe.Add(a, uint32(b)+1340)) = aa
		*(*int32)(unsafe.Add(a, uint32(b)+1344)) = v
		*(*int32)(unsafe.Add(a, uint32(b)+1348)) = t
		*(*int32)(unsafe.Add(a, uint32(b)+1352)) = y
		*(*int32)(unsafe.Add(a, uint32(b)+1356)) = u
		*(*int32)(unsafe.Add(a, uint32(b)+1360)) = l
		*(*int32)(unsafe.Add(a, uint32(b)+1364)) = x
		*(*int32)(unsafe.Add(a, uint32(b)+1368)) = n
		*(*int32)(unsafe.Add(a, uint32(b)+1372)) = o
		cV = ad & 1
		*(*uint8)(unsafe.Add(a, uint32(b)+1331)) = uint8(cV)
		*(*uint8)(unsafe.Add(a, uint32(b)+1339)) = uint8(ac)
		*(*int32)(unsafe.Add(a, uint32(b)+1380)) = w
		*(*int32)(unsafe.Add(a, uint32(b)+1376)) = g
		*(*int32)(unsafe.Add(a, uint32(b)+1384)) = j
		*(*int32)(unsafe.Add(a, uint32(b)+1388)) = k
		*(*float64)(unsafe.Add(a, uint32(b)+1392)) = z
		*(*int32)(unsafe.Add(a, uint32(b)+1400)) = p
		*(*int32)(unsafe.Add(a, uint32(b)+1404)) = q
		*(*int32)(unsafe.Add(a, uint32(b)+1408)) = h
		*(*int32)(unsafe.Add(a, uint32(b)+1412)) = c
		*(*int32)(unsafe.Add(a, uint32(b)+1416)) = r
		*(*int32)(unsafe.Add(a, uint32(b)+1420)) = f
		*(*int32)(unsafe.Add(a, uint32(b)+1424)) = s
		*(*int32)(unsafe.Add(a, uint32(b)+1428)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+1432)) = e
		*(*int32)(unsafe.Add(a, uint32(b)+1436)) = i
		bG = b + 1048
		*(*int64)(unsafe.Add(a, uint32(bG)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bG))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(ao)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(h))) = int64(uint64(ao)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1048)) = base.F64_convert_i32_u(base.I32_wrap_i64(ao))
	goto i
am:
	*(*int32)(unsafe.Add(a, uint32(b)+1288)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+1292)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = K
	*(*float64)(unsafe.Add(a, uint32(b)+1304)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+1316)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+1320)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+1324)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+1332)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+1340)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+1344)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+1348)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1352)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+1356)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1360)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1364)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+1368)) = n
	*(*uint8)(unsafe.Add(a, uint32(b)+1331)) = uint8(aD)
	*(*uint8)(unsafe.Add(a, uint32(b)+1339)) = uint8(ac)
	*(*int32)(unsafe.Add(a, uint32(b)+1376)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1372)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1380)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1384)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1388)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+1400)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1404)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1408)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1412)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1416)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1420)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1424)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1428)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1432)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1436)) = i
	fo = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fr
	Fn1683(m, b+1000, b+128, b+112)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	fs = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ft
	an = A
	goto j
t:
	db = *(*int32)(unsafe.Add(a, _consts[52]))
	bN = db + bM*164 + -164
	bO = b + 708
	if bO == 0 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(bN)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(bN))) = bO
	ax = 1
	A = an
	S = K
	T = Z
	L = U
	N = V
	O = W
	P = X
	ab = aa
	af = ad
	ag = as
	bw = 0
	goto l
ab:
	da = *(*int32)(unsafe.Add(a, _consts[50]))
	bM = da
	goto t
Z:
	at = aG << 1
	goto aa
ap:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	b6 = base.F64_add(aO, b5)
	goto S
o:
	co = *(*int64)(unsafe.Add(a, uint32(u)))
	b7 = *(*float64)(unsafe.Add(a, uint32(l2)))
	b8 = *(*float64)(unsafe.Add(a, uint32(b)+1256))
	cp = *(*int64)(unsafe.Add(a, uint32(y)))
	if cp != 1 {
		goto aq
	}
	if co != 1 {
		goto e
	}
	if base.F64_eq(b8, b7) != 0 {
		goto h
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+1288)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+1292)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+1304)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+1316)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+1320)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+1324)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+1332)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+1340)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+1344)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+1348)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1352)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+1356)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1360)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1364)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+1368)) = n
	*(*uint8)(unsafe.Add(a, uint32(b)+1331)) = uint8(Q)
	*(*uint8)(unsafe.Add(a, uint32(b)+1339)) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(b)+1376)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1372)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1380)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1384)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1388)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+1400)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1404)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1408)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1412)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1416)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1420)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1424)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1428)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1432)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1436)) = i
	fI = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = fJ
	Fn2612(m, b+824, b+416, 87808, 1465640)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	dl = *(*int32)(unsafe.Add(a, uint32(g)))
	if dl != 7 {
		goto f
	}
	ec = *(*float64)(unsafe.Add(a, uint32(b)+824))
	if base.I32_trunc_sat_f64_u(ec) != 0 {
		goto f
	}
	b9 = *(*float64)(unsafe.Add(a, uint32(l2)))
	cq = *(*int64)(unsafe.Add(a, uint32(t)))
	bS = base.I32_wrap_i64(cq)
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+1288)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+1292)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+1304)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+1316)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+1320)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+1324)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+1332)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+1340)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+1344)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+1348)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1352)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+1356)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1360)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1364)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+1368)) = n
	*(*uint8)(unsafe.Add(a, uint32(b)+1331)) = uint8(Q)
	*(*uint8)(unsafe.Add(a, uint32(b)+1339)) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(b)+1376)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1372)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1380)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1384)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1388)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+1400)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1404)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1408)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1412)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1416)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1420)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1424)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1428)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1432)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1436)) = i
	fK = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = fL
	Fn2612(m, b+808, b+400, 4488, 1465712)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	fM = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = fN
	dn = *(*int32)(unsafe.Add(a, uint32(c)))
	if dn != 7 {
		goto as
	}
	ed = *(*float64)(unsafe.Add(a, uint32(b)+1208))
	if base.I32_trunc_sat_f64_u(ed) == 0 {
		goto k
	}
as:
	*(*int32)(unsafe.Add(a, uint32(b)+1288)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+1292)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+1304)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+1316)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+1320)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+1324)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+1332)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+1340)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+1344)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+1348)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1352)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+1356)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1360)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1364)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+1368)) = n
	*(*uint8)(unsafe.Add(a, uint32(b)+1331)) = uint8(Q)
	*(*uint8)(unsafe.Add(a, uint32(b)+1339)) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(b)+1376)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1372)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1380)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1384)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1388)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+1400)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1404)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1408)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1412)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1416)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1420)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1424)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1428)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1432)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1436)) = i
	fO = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = fP
	Fn2612(m, b+792, b+384, 4488, 1465784)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = fR
	ca = *(*float64)(unsafe.Add(a, uint32(b)+1176))
	cr = *(*int64)(unsafe.Add(a, uint32(v)))
	if cr != 1 {
		goto at
	}
	if cq != 1 {
		goto c
	}
	if base.F64_ne(ca, b9) != 0 {
		goto c
	}
k:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto d
J:
	eb = *(*float64)(unsafe.Add(a, uint32(b)+1240))
	if base.I32_trunc_sat_f64_u(eb) == 0 {
		goto o
	}
	goto K
I:
	*(*int32)(unsafe.Add(a, uint32(b)+1292)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+1288)) = Y
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+1304)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+1316)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+1320)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+1324)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+1332)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+1340)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+1344)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+1348)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1352)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+1356)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1360)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1364)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+1368)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1372)) = o
	*(*uint8)(unsafe.Add(a, uint32(b)+1331)) = uint8(Q)
	*(*uint8)(unsafe.Add(a, uint32(b)+1339)) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(b)+1380)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1376)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1384)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1388)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+1400)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1404)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1408)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1412)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1416)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1420)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1424)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1428)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1432)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1436)) = i
	Fn2501(m, 42, 67560)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	goto p
aq:
	bQ = base.I32_wrap_i64(co)
	bR = base.I32_wrap_i64(cp)
	if bR&-129 != 67 {
		goto au
	}
	if bQ&-129 == 67 {
		goto av
	}
au:
	if bR != bQ {
		goto e
	}
	if base.I32_trunc_sat_f64_u(b8) != base.I32_trunc_sat_f64_u(b7) {
		goto e
	}
	goto h
av:
	*(*int32)(unsafe.Add(a, uint32(b)+1292)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+1288)) = Y
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+1304)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+1316)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+1320)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+1324)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+1332)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+1340)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+1344)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+1348)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1352)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+1356)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1360)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1364)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+1368)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1372)) = o
	*(*uint8)(unsafe.Add(a, uint32(b)+1331)) = uint8(Q)
	*(*uint8)(unsafe.Add(a, uint32(b)+1339)) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(b)+1380)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1376)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1384)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1388)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+1400)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1404)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1408)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1412)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1416)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1420)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1424)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1428)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1432)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1436)) = i
	fE = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = fH
	dj = Fn2594(m, b+448, b+432)
	a = m.M
	if dj != 0 {
		goto h
	}
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(b)+1288)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+1292)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+1304)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+1316)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+1320)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+1324)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+1332)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+1340)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+1344)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+1348)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1352)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+1356)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1360)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1364)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+1368)) = n
	*(*uint8)(unsafe.Add(a, uint32(b)+1331)) = uint8(Q)
	*(*uint8)(unsafe.Add(a, uint32(b)+1339)) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(b)+1376)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1372)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1380)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1384)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1388)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+1400)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1404)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1408)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1412)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1416)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1420)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1424)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1428)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1432)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1436)) = i
	fY = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = fZ
	Fn2612(m, b+760, b+304, 87808, 1465928)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	ef = *(*float64)(unsafe.Add(a, uint32(b)+760))
	cs = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(c))) = cs
	*(*float64)(unsafe.Add(a, uint32(b)+1208)) = ef
	*(*int32)(unsafe.Add(a, uint32(b)+1288)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+1292)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+1316)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+1320)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+1324)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+1332)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+1340)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+1344)) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+1331)) = uint8(Q)
	*(*uint8)(unsafe.Add(a, uint32(b)+1339)) = uint8(R)
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+1304)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+1348)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1352)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+1356)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1360)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1364)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+1368)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1372)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1376)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1380)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1384)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1388)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+1400)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1404)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1408)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1412)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1416)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1420)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1424)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1428)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1432)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1436)) = i
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = f1
	Fn2612(m, b+744, b+288, 4488, 1466000)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = f3
	if base.I32_wrap_i64(cs) != 0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1292)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+1288)) = Y
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+1304)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+1316)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+1320)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+1324)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+1332)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+1340)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+1344)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+1348)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1352)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+1356)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1360)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1364)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+1368)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1372)) = o
	*(*uint8)(unsafe.Add(a, uint32(b)+1331)) = uint8(Q)
	*(*uint8)(unsafe.Add(a, uint32(b)+1339)) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(b)+1380)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1376)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1384)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1388)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+1400)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1404)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1408)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1412)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1416)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1420)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1424)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1428)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1432)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1436)) = i
	Fn2501(m, 42, 67560)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	goto p
c:
	*(*int32)(unsafe.Add(a, uint32(b)+1288)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+1292)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+1304)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+1316)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+1320)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+1324)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+1332)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+1340)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+1344)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+1348)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1352)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+1356)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1360)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1364)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+1368)) = n
	*(*uint8)(unsafe.Add(a, uint32(b)+1331)) = uint8(Q)
	*(*uint8)(unsafe.Add(a, uint32(b)+1339)) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(b)+1376)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1372)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1380)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1384)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1388)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+1400)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1404)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1408)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1412)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1416)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1420)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1424)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1428)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1432)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1436)) = i
	fW = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = fX
	Fn2612(m, b+776, b+336, 4488, 1465856)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+1288)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+1292)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+1304)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+1316)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+1320)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+1324)) = F
	*(*uint8)(unsafe.Add(a, uint32(b)+1331)) = uint8(Q)
	*(*int32)(unsafe.Add(a, uint32(b)+1332)) = G
	*(*uint8)(unsafe.Add(a, uint32(b)+1339)) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(b)+1340)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+1344)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+1348)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1352)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+1356)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1360)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1364)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+1368)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1372)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1376)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1380)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1384)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1388)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+1400)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1404)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1408)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1412)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1416)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1420)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1424)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1428)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1432)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1436)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aR
	Fn2612(m, b+824, b+320, 87808, 1465640)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	ds = *(*int32)(unsafe.Add(a, uint32(g)))
	if ds != 7 {
		goto f
	}
	ee = *(*float64)(unsafe.Add(a, uint32(b)+824))
	if base.I32_trunc_sat_f64_u(ee) == 0 {
		goto ar
	}
	goto f
at:
	bT = base.I32_wrap_i64(cr)
	if bT&-129 != 67 {
		goto ax
	}
	if bS&-129 == 67 {
		goto ay
	}
ax:
	if bT != bS {
		goto c
	}
	if base.I32_trunc_sat_f64_u(ca) == base.I32_trunc_sat_f64_u(b9) {
		goto k
	}
	goto c
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+1292)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+1288)) = Y
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+1304)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+1316)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+1320)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+1324)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+1332)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+1340)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+1344)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+1348)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1352)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+1356)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1360)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1364)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+1368)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1372)) = o
	*(*uint8)(unsafe.Add(a, uint32(b)+1331)) = uint8(Q)
	*(*uint8)(unsafe.Add(a, uint32(b)+1339)) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(b)+1380)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1376)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1384)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1388)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+1400)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1404)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1408)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1412)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1416)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1420)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1424)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1428)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1432)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1436)) = i
	fS = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = fV
	dp = Fn2594(m, b+368, b+352)
	a = m.M
	if dp == 0 {
		goto c
	}
	goto k
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+1288)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+1292)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+1304)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+1316)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+1320)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+1324)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+1332)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+1340)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+1344)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+1348)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1352)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+1356)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1360)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1364)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+1368)) = n
	*(*uint8)(unsafe.Add(a, uint32(b)+1331)) = uint8(Q)
	*(*uint8)(unsafe.Add(a, uint32(b)+1339)) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(b)+1376)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1372)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1380)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1384)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1388)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+1400)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1404)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1408)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1412)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1416)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1420)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1424)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1428)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1432)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1436)) = i
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = f7
	Fn1531(m, b+728, b+272, 4488, b+256, 1466072, 1)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = f9
	*(*int32)(unsafe.Add(a, uint32(b)+1288)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+1292)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+1304)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+1316)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+1320)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+1324)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+1332)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+1340)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+1344)) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+1331)) = uint8(Q)
	*(*uint8)(unsafe.Add(a, uint32(b)+1339)) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(b)+1348)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1352)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+1356)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1360)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1364)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+1368)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1372)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1376)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1380)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1384)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1388)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+1400)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1404)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1408)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1412)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1416)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1420)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1424)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1428)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1432)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1436)) = i
	ga = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = gb
	Fn2612(m, b+712, b+240, 87808, 1466144)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	goto N
O:
	bU = int32(gc)
	m.G0 = b
	bV = *(*int32)(unsafe.Add(a, uint32(bU+4)))
	aI = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = b + 708
	bX = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	if bX == 0 {
		goto u
	}
	if bW == 0 {
		goto u
	}
	dz = *(*int32)(unsafe.Add(a, uint32(aI)))
	if dz == bW {
		goto az
	}
	aJ = 0
aA:
	if aJ != 0 {
		dA = *(*int32)(unsafe.Add(a, uint32(b)+1436))
		dB = *(*int32)(unsafe.Add(a, uint32(b)+1432))
		dC = *(*int32)(unsafe.Add(a, uint32(b)+1428))
		dD = *(*int32)(unsafe.Add(a, uint32(b)+1424))
		dE = *(*int32)(unsafe.Add(a, uint32(b)+1420))
		dF = *(*int32)(unsafe.Add(a, uint32(b)+1416))
		dG = *(*int32)(unsafe.Add(a, uint32(b)+1412))
		dH = *(*int32)(unsafe.Add(a, uint32(b)+1408))
		dI = *(*int32)(unsafe.Add(a, uint32(b)+1404))
		dJ = *(*int32)(unsafe.Add(a, uint32(b)+1400))
		eg = *(*float64)(unsafe.Add(a, uint32(b)+1392))
		dK = *(*int32)(unsafe.Add(a, uint32(b)+1388))
		dL = *(*int32)(unsafe.Add(a, uint32(b)+1384))
		dM = *(*int32)(unsafe.Add(a, uint32(b)+1380))
		dN = *(*int32)(unsafe.Add(a, uint32(b)+1376))
		dO = *(*int32)(unsafe.Add(a, uint32(b)+1372))
		dP = *(*int32)(unsafe.Add(a, uint32(b)+1368))
		dQ = *(*int32)(unsafe.Add(a, uint32(b)+1364))
		dR = *(*int32)(unsafe.Add(a, uint32(b)+1360))
		dS = *(*int32)(unsafe.Add(a, uint32(b)+1356))
		dT = *(*int32)(unsafe.Add(a, uint32(b)+1352))
		dU = *(*int32)(unsafe.Add(a, uint32(b)+1348))
		dV = *(*int32)(unsafe.Add(a, uint32(b)+1344))
		dW = *(*int32)(unsafe.Add(a, uint32(b)+1340))
		dX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1339)))
		dY = *(*int32)(unsafe.Add(a, uint32(b)+1332))
		dZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1331)))
		d0 = *(*int32)(unsafe.Add(a, uint32(b)+1324))
		d1 = *(*int32)(unsafe.Add(a, uint32(b)+1320))
		d2 = *(*int32)(unsafe.Add(a, uint32(b)+1316))
		eh = *(*float64)(unsafe.Add(a, uint32(b)+1304))
		ei = *(*float64)(unsafe.Add(a, uint32(b)+1296))
		d3 = *(*int32)(unsafe.Add(a, uint32(b)+1292))
		d4 = *(*int32)(unsafe.Add(a, uint32(b)+1288))
		aS = aJ
		aT = dE
		aU = dG
		aV = dL
		aW = dK
		aX = dR
		aY = dP
		aZ = dO
		a0 = dN
		bY = eg
		a1 = dJ
		a2 = dI
		a3 = dH
		a4 = dF
		a5 = dD
		a6 = dC
		a7 = dU
		a8 = dS
		a9 = dV
		ba = dM
		bb = dQ
		bc = dB
		bd = dT
		be = dA
		bf = d3
		bg = d4
		bZ = ei
		b0 = eh
		bh = d2
		bi = d1
		bj = d0
		bk = dY
		bl = dW
		bm = dZ
		bn = dX
		bo = bV
		goto v
	}
	Fn20(m, aI, bV)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	base.Wasm_trap_unreachable()
	for {
	}
az:
	aJ = bX
	goto aA
}
func Fn346(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) {
	a := m.M
	var c, a1, dA, dB, a2, x, a3, a4, dC, dD, dE, a5, a6, dF, dG, a7 int64
	var a8, dH, dI, a9, ba, dJ, dK, bb, bc, dL, dM, bd, dN, dO, ah, dP int64
	var dQ, dR, dS, dT, be, dU, dV, dW, bf, dX, dY, dZ, d0, d1, bg, d2 int64
	var d3, d4, bh, d5, d6, d7, d8, d9, ea, eb, ec, ai, ed, ee, P, ef int64
	var eg, eh, ei, j, ej, ek, el, em, en, eo, ep, eq, er, es, et, eu int64
	var ev, ew, ex, ey, ez, eA, eB, eC, bi, eD, eE, bj, eF, eG, bk, bl int64
	var eH, eI, eJ, eK, eL, eM, bm, bn, eN, eO, eP, eQ, eR, eS, bo, Q int64
	var eT, eU, eV, bp, eW, eX, K, eY, eZ, e0, e1, e2, e3, e4, e5, e6 int64
	var y, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl int64
	var fm, bq, br, fn, bs, fo, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy int64
	var fz, fA, fB, fC, fD, fE, fF, fG, k, fH, fI, fJ, fK, fL, fM, fN int64
	var fO, fP, fQ, bt, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2 int64
	var aj, f3, f4, f5, f6, f7, f8, f9, bu, ga, gb, bv, bw, bx, by, gc int64
	var gd, ge, gf, gg, gh, gi, gj, bz, z, bA, bB, gk, gl, gm, gn, gp int64
	var gq, gr, gs, gt, bC, gu, gv, gw, bD, A, bE, bF, gx, gy, gz, gA int64
	var gB, gC, gD, l, gE, gF, gG, gH, gI, gJ, gK, gL, gM, gN, gO, gP int64
	var gQ, gR, gS, gT, gU, gV, gW, gX, gY, gZ, n, bG, g0, g1, g2, g3 int64
	var g4, g5, g6, bH, bI, bJ, bK, bL, g7, bM, g8, g9, bN, ha, hb, bO int64
	var bP, hc, hd, bQ, he, bR, bS, hf, hg, hh, hi, hj, hk, bT, bU, hl int64
	var hm, hn, ho, hp, hq, bV, bW, hr, hs, ht, hu, hv, hw, bX, bY, hx int64
	var hy, bZ, hz, b0, b1, hA, hB, hC, hD, hE, hF, b2, b3, hG, hH, b4 int64
	var b5, h, hI, hJ, hK, hL, b6, hM, hN, hO, hP, hQ, hR, hS, hT, hU int64
	var hV, hW, hX, hY, hZ, h0, h1, h2, b7, D, h3, h4, h5, h6, ak, h7 int64
	var h8, h9, ia, ib, al, am, b8, ic, id, b9, ie, ig, ih, ii, ij, ik int64
	var il, im, in, io, ip, iq, o, ir, is, it, iu, iv, iw, ix, iy, iz int64
	var iA, ca, iB, iC, iD, iE, iF, iG, iH, iI, iJ, iK, R, iL, E, an int64
	var iM, iN, iO, iP, iQ, iR, iS, iT, iU, iV, S, iW, iX, iY, iZ, i0 int64
	var i1, i2, i3, cb, cc, i4, i5, cd, i6, i7, ce, i8, i9, cf, cg, ja int64
	var jb, jc, jd, ch, je, jf, T, jg, jh, ji, ci, jj, jk, L, cj, ck int64
	var cl, jl, jm, cm, jn, jo, cn, jp, jq, co, jr, js, cp, jt, ju, jv int64
	var jw, jx, jy, i, cq, jz, jA, jB, jC, jD, jE, jF, jG, jH, jI, cr int64
	var cs, U, jJ, jK, jL, ct, jM, jN, jO, jP, jQ, jR, jS, jT, cu, cv int64
	var jU, jV, jW, jX, jY, jZ, j0, j1, cw, cx, j2, j3, j4, j5, j6, j7 int64
	var cy, cz, j8, j9, ka, kb, kc, kd, cA, cB, ke, kf, cC, cD, cE, kg int64
	var kh, ki, cF, kj, kk, cG, kl, km, cH, cI, kn, ko, cJ, kp, kq, kr int64
	var ks, kt, ku, kv, kw, V, kx, ky, kz, kA, kB, kC, kD, kE, kF, kG int64
	var kH, kI, kJ, kK, kL, kM, kN, kO, kP, kQ, kR, kS, kT, ao, ap, kU int64
	var kV, kW, kX, kY, kZ, cK, k0, k1, k2, k3, k4, k5, k6, k7, k8, cL int64
	var k9, la, lb, lc, ld, le, lf, lg, lh, cM, cN, li, lj, lk, ll int64
	var lm, b, cO, ln, lo, d, cP, aq, lp, lq, lr, cQ, ls, lt, ar, cR int32
	var cS, as, lu, lv, lw, cT, lx, ly, lz, lA, F, W, cU, lB, N, G int32
	var lC, p, cV, cW, lD, X, O, H, lE, q, cX, cY, lF, Y, lG, r int32
	var lH, lI, lJ, lK, lL, lM, lN, lO, lP, lQ, lR, lS, lT, lU, lV, lW int32
	var lX, lY, lZ, ma, mb, mc, md, at, au, av, me, aw, mf, ax, mg, mh int32
	var Z, cZ, mi, mj, aa, mk, ml, ab, mm, c0, mn, mo, mp, mq, c1, B int32
	var mr, ms, mt, mu, mv, mw, mx, my, mz, mA, mB, mC, mD, s, mE, mF int32
	var mG, mH, mI, mJ, mK, mL, mM, mN, mO, mP, mQ, mR, mS, mT, mU, ay int32
	var mV, mW, mX, mY, I, mZ, m0, e, c2, az, m1, m2, m3, c3, c4, m4 int32
	var m5, c5, J, m6, m7, f, c6, aA, m8, m9, na, c7, nb, nc, nd, ne int32
	var nf, ng, nh, aB, aC, aD, ni, ac, nj, ad, c8, nk, nl, nm, nn, no int32
	var aE, np, nq, aF, nr, ns, aG, nt, nu, aH, nv, nw, nx, ny, nz, nA int32
	var nB, nC, nD, aI, nE, nF, nG, nH, nI, nJ, nK, nL, nM, nN, c9, t int32
	var nO, nP, nQ, nR, nS, nT, nU, nV, nW, nX, nY, nZ, n0, n1, n2, n3 int32
	var u, n4, n5, n6, n7, n8, n9, oa, ob, oc, od, oe, of, og, oh, oi int32
	var oj, ok, aJ, aK, aL, ol, aM, om, on, aN, oo, op, aO, v, oq, or int32
	var da, g, os, ot, ou, ov, ow, ox, oy, oz, oA, oB, oC, oD, oE, oF int32
	var oG, oH, oI, oJ, oK, oL, oM, oN, oO, oP, oQ, oR, oS, oT, oU, oV int32
	var oW, oX, oY, aP, oZ, o0, o1, db, o2, o3, o4, o5, o6, dc, o7, o8 int32
	var o9, pa, pb, pc, dd, de, pd, pe, aQ, pf, pg, ph, aR, pi, pj, pk int32
	var w, pl, pm, pn, po, pp, pq, pr, ps, pt, pu, pv, pw, px, py, pz int32
	var pA, pB, pC, pD, pE, pF, pG, pH, pI, pJ, ae, pK, af, df, pL, pM int32
	var pN, pO, pP, aS, aT, aU int32
	var pQ, pR, pS, pT, aV, aW, dg, pU, pV, pW, pX, pY, pZ, p0, p1, p2 float64
	var p3, dh, p4, p5, p6, di, dj, C, p7, p8, p9, qa, qb, qc, qd, dk float64
	var dl, dm, dn, qe, qf, qg, qh, qi, do, aX, qj, qk, ql, qm, qn, qo float64
	var dp, dq, qp, qq, qr, qs, qt, qu, aY, aZ, qv, qw, qx, dr, ds, dt float64
	var a0, qy, qz, qA, qB, du, dv, qC, dw, dx, dy, dz, qD, qE, qF, qG float64
	var qH, ag, qI, qJ, qK, qL float64
	_, _, _, _, _, _ = ma, mm, mA, ne, nK, o4
	c = 0
	lm = m.G0
	b = lm - 4928
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = c
	a1 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	cO = base.I32_wrap_i64(a1)
	switch cO {
	case 0:
		goto ao
	case 1:
		goto ap
	case 2:
		goto aq
	case 3, 4, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66:
		goto ar
	case 5:
		goto as
	case 6:
		goto at
	case 33:
		goto au
	case 67:
		goto G
	default:
	}
	if cO == 195 {
		goto G
	}
ar:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = 4665051914793123840
b:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = a5
	ls = Fn2593(m, b+3536, 2584, 9)
	a = m.M
	if ls != 0 {
		goto av
	}
	dF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = dG
	lt = Fn2593(m, b+3520, 67960, 7)
	a = m.M
	if lt == 0 {
		goto aw
	}
av:
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l5))) = 0
ax:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = 4607182418800017408
H:
	iU = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = iV
	S = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = S
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = S
	iW = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = iX
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = S
	iY = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = iZ
	Fn1682(m, b+4912, b+1152, b+1136, b+1120)
	a = m.M
	ol = m.ExcPending
	if ol != 0 {
		goto a
	}
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(l9)+8)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(l9))) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = i3
	aM = 0
	om = Fn2593(m, b+1104, aM, aM)
	a = m.M
	if om == aM {
		goto ay
	}
	cb = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = cb
	cc = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = cc
	i4 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = i5
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cb
	Fn343(m, b+4816, b, b+1088, b+1072)
	a = m.M
	on = m.ExcPending
	if on != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	if aN < 6 {
		goto m
	}
	qw = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	if base.B2i32(aN == 7)&base.B2i32(base.I32_trunc_sat_f64_u(qw) == 0) != 0 {
		goto m
	}
	if aN|128 == 195 {
		goto m
	}
	cd = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = cd
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = i7
	ce = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cd
	Fn1127(m, b+4800, b+1056, b+1040)
	a = m.M
	oo = m.ExcPending
	if oo != 0 {
		goto a
	}
az:
	cf = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = cf
	cg = 4679429128837922816
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cf
	ja = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = jb
	Fn1168(m, b+4832, b+1024, b+1008)
	a = m.M
	op = m.ExcPending
	if op != 0 {
		goto a
	}
aA:
	aO = *(*int32)(unsafe.Add(a, _consts[22]))
	v = aO + l2
	ch = int64(*(*uint8)(unsafe.Add(a, uint32(v)+144)))
	qx = *(*float64)(unsafe.Add(a, uint32(v)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = qx
	je = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = je
	jf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = jf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = 37
	T = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = T
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = T
	dr = base.F64_convert_i32_u(l2)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = ch
	jg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ji
	Fn1682(m, b+4288, b+992, b+976, b+960)
	a = m.M
	oq = m.ExcPending
	if oq != 0 {
		goto a
	}
	ci = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	if 1 < uint64(ci+-1) {
		goto aB
	}
	ds = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	dt = float64(0)
	if base.F64_gt(ds, dt)|base.F64_lt(ds, dt) == 1 {
		goto I
	}
J:
	cr = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	if cr != 0 {
		goto aC
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = 0
K:
	lg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = lg
	lh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = lh
aD:
	pP = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if pP == 0 {
		goto aE
	}
	cM = 1
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = cM
	cN = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cM
	li = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = li
	lj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = lj
	aS = b + 16
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	if aT < 6 {
		goto L
	}
	if aT&2147483519 == 67 {
		goto L
	}
	qL = *(*float64)(unsafe.Add(a, uint32(aS)))
	if base.B2i32(aT != 7)|base.B2i32(base.I32_trunc_sat_f64_u(qL) != 0) != 0 {
		aU = aS
		goto aF
	}
L:
	aU = b
aF:
	lk = *(*int64)(unsafe.Add(a, uint32(aU)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = lk
	ll = *(*int64)(unsafe.Add(a, uint32(aU)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ll
c:
	m.G0 = b + 4928
	return
G:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = 4642648265865560064
	goto b
au:
	dA = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = dB
	ln = 0
	lo = m.G0
	d = lo - 48
	m.G0 = d
	cP = *(*int32)(unsafe.Add(a, _consts[22]))
	pQ = *(*float64)(unsafe.Add(a, uint32(b+3552)))
	aq = cP + base.I32_trunc_sat_f64_u(pQ)
	lp = *(*int32)(unsafe.Add(a, uint32(aq)))
	if lp == ln {
		goto aG
	}
	lq = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	if lq != 0 {
		goto aH
	}
aG:
	a2 = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = a2
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = a2
g:
	a4 = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = a4
	dC = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = dC
	cQ = base.I32_wrap_i64(a4)
	if cQ == 33 {
		goto aI
	}
	if cQ != 6 {
		goto aJ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = 4665034322607079424
M:
	m.G0 = d + 48
	goto b
as:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = 4679407688361181184
	goto b
at:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = 4665034322607079424
	goto b
ao:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = 4657900691166068736
	goto b
aq:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = 4679406588849553408
	goto b
ap:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = 4658340495817179136
	goto b
aH:
	lr = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	x = *(*int64)(unsafe.Add(a, uint32(cP+lr)))
	if x == 0 {
		a3 = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = a3
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = a3
		goto g
	}
	if !(18444492273895866367 < uint64(x)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = x
		goto g
	}
	if x&4398046511104 != 0 {
		Fn2482(m, d+32, x)
		a = m.M
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(x)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(x))
	goto g
aJ:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = 4665051914793123840
	goto M
aI:
	dD = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = dE
	Fn1283(m, d+32, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = 195
	pR = *(*float64)(unsafe.Add(a, uint32(d)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(pR))
	goto M
N:
	cR = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	if cR|128 != 195 {
		goto d
	}
	cS = *(*int32)(unsafe.Add(a, _consts[22]))
	pT = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	as = cS + base.I32_trunc_sat_f64_u(pT)
	lu = *(*int32)(unsafe.Add(a, uint32(as)))
	if lu != 6 {
		goto d
	}
	if cR != 195 {
		goto aK
	}
	lv = int32(*(*uint8)(unsafe.Add(a, uint32(as)+4)))
	cT = lv
aL:
	switch cT&65535 + -98 {
	case 0:
		goto aM
	default:
	case 12:
		goto aN
	case 13:
		goto aO
	case 17:
		goto aP
	}
d:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = 0
	eF = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = eG
	aw = 0
	mf = Fn2593(m, b+3024, aw, aw)
	a = m.M
	if mf == aw {
		goto aQ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = 4679429128837922816
aR:
	eR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = 37
	eS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = base.F64_convert_i32_u(l2)
	Z = *(*int32)(unsafe.Add(a, _consts[22]))
	cZ = Z + l2
	bo = int64(*(*uint8)(unsafe.Add(a, uint32(cZ)+144)))
	p6 = *(*float64)(unsafe.Add(a, uint32(cZ)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = p6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = eR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = eS
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = bo
	eT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = eV
	Fn1682(m, b+4000, b+2944, b+2928, b+2912)
	a = m.M
	mi = m.ExcPending
	if mi != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	if 1 < uint64(bp+-1) {
		goto aS
	}
	di = *(*float64)(unsafe.Add(a, uint32(b)+4000))
	dj = float64(0)
	if base.F64_gt(di, dj)|base.F64_lt(di, dj) == 1 {
		goto O
	}
P:
	f6 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = f7
	Fn340(m, b+4512, l2, b+2464)
	a = m.M
	mU = m.ExcPending
	if mU != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	if ay == 33 {
		goto aT
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = 2
	mV = base.B2i32(ay == 6)
	if ay == 6 {
		goto aU
	}
	dl = float64(0)
aV:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = dl
	if mV == 0 {
		goto Q
	}
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = f9
	Fn1507(m, b+3904, b+2448)
	a = m.M
	bu = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	if 1 < uint64(bu+-1) {
		goto aW
	}
	dm = *(*float64)(unsafe.Add(a, uint32(b)+3904))
	dn = float64(0)
	if base.F64_gt(dm, dn)|base.F64_lt(dm, dn) == 1 {
		goto R
	}
S:
	hT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = hW
	Fn1693(m, b+4912, b+2352, b+2336)
	a = m.M
	nB = m.ExcPending
	if nB != 0 {
		goto a
	}
	hX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = hY
aX:
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = h0
aY:
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(l5))) = h2
	b7 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = 0
	nC = 0
	nD = *(*int32)(unsafe.Add(a, _consts[107]))
	aI = nC
	D = b7
T:
	h3 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = h4
	Fn1691(m, l8, b+2224)
	a = m.M
	nE = m.ExcPending
	if nE != 0 {
		goto a
	}
	h5 = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = h6
	Fn2612(m, b+4912, b+2208, 4384, 1078208)
	a = m.M
	nF = m.ExcPending
	if nF != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = ak
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = h7
	if 1 < uint64(ak+-1) {
		goto aZ
	}
	dp = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	dq = float64(0)
	if base.F64_gt(dp, dq)|base.F64_lt(dp, dq) == 1 {
		E = D
		goto h
	}
U:
	ia = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = ib
	Fn2612(m, b+4912, b+2176, 4392, 1078280)
	a = m.M
	nH = m.ExcPending
	if nH != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = am
	*(*int64)(unsafe.Add(a, uint32(l8)+8)) = al
	*(*int64)(unsafe.Add(a, uint32(l8))) = am
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = b8
	ic = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = ic
	id = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = id
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = am
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = al
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = b9
	qp = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = base.F64_add(qp, float64(1))
	ie = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = ig
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = b8
	Fn343(m, b+4704, b, b+2160, b+2144)
	a = m.M
	nI = m.ExcPending
	if nI != 0 {
		goto a
	}
	ih = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	if ih != 1 {
		goto V
	}
	ii = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75])))
	if ii != 1 {
		goto V
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = 1
	qq = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	qr = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = base.F64_add(qq, qr)
a0:
	if aI&1 != 0 {
		goto a1
	}
	nK = Fn2579(m, nD+28, l2)
	a = m.M
	nL = m.ExcPending
	if nL != 0 {
		goto a
	}
a1:
	ip = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = iq
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = o
	ir = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = is
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = o
	it = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = iA
	Fn346(m, b+4688, b+2096, l2, b+2080, b+2064, b+2048, b+2032, b+2016, b+2000, b+1984)
	a = m.M
	nM = m.ExcPending
	if nM != 0 {
		goto a
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	if D&4294967167 != 67 {
		goto a2
	}
	if ca&4294967167 != 67 {
		goto n
	}
	iB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = iE
	Fn2587(m, b+4672, b+1936, b+1920)
	a = m.M
W:
	R = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = R
	iL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = iL
	c9 = 1
	if R&-129 != 67 {
		aI = c9
		D = R
		goto T
	}
	qu = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	t = base.I32_trunc_sat_f64_u(qu)
	nO = *(*int32)(unsafe.Add(a, _consts[108]))
	if nO != t {
		goto a3
	}
	nP = 0
	*(*int32)(unsafe.Add(a, _consts[109])) = nP
a3:
	nQ = *(*int32)(unsafe.Add(a, _consts[110]))
	if nQ != t {
		goto a4
	}
	nR = 0
	*(*int32)(unsafe.Add(a, _consts[111])) = nR
a4:
	nS = *(*int32)(unsafe.Add(a, _consts[112]))
	if nS != t {
		goto a5
	}
	nT = 0
	*(*int32)(unsafe.Add(a, _consts[113])) = nT
a5:
	nU = *(*int32)(unsafe.Add(a, _consts[114]))
	if nU != t {
		goto a6
	}
	nV = 0
	*(*int32)(unsafe.Add(a, _consts[115])) = nV
a6:
	nW = *(*int32)(unsafe.Add(a, _consts[116]))
	if nW != t {
		goto a7
	}
	nX = 0
	*(*int32)(unsafe.Add(a, _consts[117])) = nX
a7:
	nY = *(*int32)(unsafe.Add(a, _consts[118]))
	if nY != t {
		goto a8
	}
	nZ = 0
	*(*int32)(unsafe.Add(a, _consts[119])) = nZ
a8:
	n0 = *(*int32)(unsafe.Add(a, _consts[120]))
	if n0 != t {
		goto a9
	}
	n1 = 0
	*(*int32)(unsafe.Add(a, _consts[121])) = n1
a9:
	n2 = *(*int32)(unsafe.Add(a, _consts[122]))
	if n2 != t {
		goto ba
	}
	n3 = 0
	*(*int32)(unsafe.Add(a, _consts[123])) = n3
ba:
	aI = c9
	D = R
	goto T
aw:
	pS = *(*float64)(unsafe.Add(a, uint32(l5)))
	ar = base.I32_trunc_sat_f64_u(pS)
	a7 = a1 & 4294967295
	if a7 != 7 {
		goto N
	}
	if ar != 0 {
		goto N
	}
	goto ax
o:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = 4607182418800017408
	goto H
i:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = 4607182418800017408
	goto H
aK:
	lw = int32(*(*uint16)(unsafe.Add(a, uint32(as)+4)))
	cT = lw
	goto aL
aM:
	bi = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = bi
	eD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = eE
	bj = 4679424730791411712
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = bi
	me = Fn2594(m, b+3056, b+3040)
	a = m.M
	if me != 0 {
		goto o
	}
	goto d
aO:
	bc = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = bc
	dL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = dM
	bd = 4665051914793123840
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = bc
	lz = Fn2594(m, b+3504, b+3488)
	a = m.M
	if lz == 0 {
		goto d
	}
	dN = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = dO
	Fn2612(m, b+4912, b+3472, 68240, 1077056)
	a = m.M
	lA = m.ExcPending
	if lA != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = ah
	dP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = dP
	aV = base.F64_convert_i32_u(l2)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = 37
	F = cS + l2
	aW = *(*float64)(unsafe.Add(a, uint32(F)+56))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(F)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = base.I64_extend_i32_u(W)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = aW
	dg = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	if ah != 1 {
		goto bb
	}
	if W != 1 {
		goto j
	}
	if base.F64_eq(dg, aW) != 0 {
		goto i
	}
j:
	pU = *(*float64)(unsafe.Add(a, uint32(F)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = pU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = aV
	be = int64(*(*uint8)(unsafe.Add(a, uint32(F)+96)))
	dU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = dV
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = be
	dW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = dW
	N = b + 3424
	G = b + 3408
	lC = m.G0
	p = lC - 32
	m.G0 = p
	bf = *(*int64)(unsafe.Add(a, uint32(N)+8))
	if bf != 1 {
		goto bc
	}
	dX = *(*int64)(unsafe.Add(a, uint32(G)+8))
	pV = *(*float64)(unsafe.Add(a, uint32(N)))
	pW = *(*float64)(unsafe.Add(a, uint32(G)))
	X = base.B2i32(dX == 1) & base.F64_eq(pV, pW)
p:
	m.G0 = p + 32
	if X != 0 {
		goto i
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = 37
	pZ = *(*float64)(unsafe.Add(a, uint32(F)+120))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = pZ
	bg = int64(*(*uint8)(unsafe.Add(a, uint32(F)+128)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = bg
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = d3
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = bg
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = d4
	O = b + 3392
	H = b + 3376
	lE = m.G0
	q = lE - 32
	m.G0 = q
	bh = *(*int64)(unsafe.Add(a, uint32(O)+8))
	if bh != 1 {
		goto bd
	}
	d5 = *(*int64)(unsafe.Add(a, uint32(H)+8))
	p0 = *(*float64)(unsafe.Add(a, uint32(O)))
	p1 = *(*float64)(unsafe.Add(a, uint32(H)))
	Y = base.B2i32(d5 == 1) & base.F64_eq(p0, p1)
q:
	m.G0 = q + 32
	if Y == 0 {
		goto d
	}
	ea = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = eb
	Fn2612(m, b+4832, b+3360, 68256, 1077128)
	a = m.M
	lG = m.ExcPending
	if lG != 0 {
		goto a
	}
	ec = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = ec
	ai = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = ai
	dh = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	if ai&-129 != 67 {
		goto X
	}
	r = base.I32_trunc_sat_f64_u(dh)
	lH = *(*int32)(unsafe.Add(a, _consts[108]))
	if lH != r {
		goto be
	}
	lI = 0
	*(*int32)(unsafe.Add(a, _consts[109])) = lI
be:
	lJ = *(*int32)(unsafe.Add(a, _consts[110]))
	if lJ != r {
		goto bf
	}
	lK = 0
	*(*int32)(unsafe.Add(a, _consts[111])) = lK
bf:
	lL = *(*int32)(unsafe.Add(a, _consts[112]))
	if lL != r {
		goto bg
	}
	lM = 0
	*(*int32)(unsafe.Add(a, _consts[113])) = lM
bg:
	lN = *(*int32)(unsafe.Add(a, _consts[114]))
	if lN != r {
		goto bh
	}
	lO = 0
	*(*int32)(unsafe.Add(a, _consts[115])) = lO
bh:
	lP = *(*int32)(unsafe.Add(a, _consts[116]))
	if lP != r {
		goto bi
	}
	lQ = 0
	*(*int32)(unsafe.Add(a, _consts[117])) = lQ
bi:
	lR = *(*int32)(unsafe.Add(a, _consts[118]))
	if lR != r {
		goto bj
	}
	lS = 0
	*(*int32)(unsafe.Add(a, _consts[119])) = lS
bj:
	lT = *(*int32)(unsafe.Add(a, _consts[120]))
	if lT != r {
		goto bk
	}
	lU = 0
	*(*int32)(unsafe.Add(a, _consts[121])) = lU
bk:
	lV = *(*int32)(unsafe.Add(a, _consts[122]))
	if lV != r {
		goto X
	}
	lW = 0
	*(*int32)(unsafe.Add(a, _consts[123])) = lW
X:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = ai
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = dh
	ed = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = ee
	Fn2612(m, b+4800, b+3344, 68272, 1077200)
	a = m.M
	lX = m.ExcPending
	if lX != 0 {
		goto a
	}
	P = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = P
	ef = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = ei
	Fn1682(m, b+4784, b+3328, b+3312, b+3296)
	a = m.M
	lY = m.ExcPending
	if lY != 0 {
		goto a
	}
	lZ = *(*int32)(unsafe.Add(a, _consts[107]))
	ma = Fn2579(m, lZ+28, l2)
	a = m.M
	mb = m.ExcPending
	if mb != 0 {
		goto a
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = j
	ej = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = em
	en = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = er
	es = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = es
	et = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = eu
	Fn346(m, b+4752, b+3280, l2, b+3264, b+3248, b+3232, b+3216, b+3200, b+3184, b+3168)
	a = m.M
	mc = m.ExcPending
	if mc != 0 {
		goto a
	}
	md = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if md == 0 {
		goto bl
	}
	ev = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = ey
	at = b + 3152
	au = *(*int32)(unsafe.Add(a, uint32(at)+8))
	if au < 6 {
		goto Y
	}
	if au&2147483519 == 67 {
		goto Y
	}
	p4 = *(*float64)(unsafe.Add(a, uint32(at)))
	if base.B2i32(au != 7)|base.B2i32(base.I32_trunc_sat_f64_u(p4) != 0) != 0 {
		av = at
		goto bm
	}
Y:
	av = b + 3136
bm:
	ez = *(*int64)(unsafe.Add(a, uint32(av)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(av)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eA
	goto c
aP:
	ba = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138]))) = ba
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = dK
	bb = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139]))) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = ba
	ly = Fn2594(m, b+3088, b+3072)
	a = m.M
	if ly == 0 {
		goto d
	}
	goto o
aN:
	a8 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140]))) = a8
	dH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = dI
	a9 = 4658340495817179136
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[141]))) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = a8
	lx = Fn2594(m, b+3120, b+3104)
	a = m.M
	if lx != 0 {
		goto o
	}
	goto d
a:
	return
bb:
	cU = base.I32_wrap_i64(ah)
	if cU&-129 != 67 {
		goto bn
	}
	if W&127 == 67 {
		goto bo
	}
bn:
	if cU != W {
		goto j
	}
	if base.I32_trunc_sat_f64_u(dg) != base.I32_trunc_sat_f64_u(aW) {
		goto j
	}
	goto i
bo:
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = dT
	lB = Fn2594(m, b+3456, b+3440)
	a = m.M
	if lB != 0 {
		goto i
	}
	goto j
bc:
	cV = *(*int32)(unsafe.Add(a, uint32(G)+8))
	cW = base.I32_wrap_i64(bf)
	if cW&-129 != 67 {
		goto bp
	}
	if cV&-129 == 67 {
		dY = *(*int64)(unsafe.Add(a, uint32(N)+8))
		*(*int64)(unsafe.Add(a, uint32(p)+24)) = dY
		dZ = *(*int64)(unsafe.Add(a, uint32(N)))
		*(*int64)(unsafe.Add(a, uint32(p)+16)) = dZ
		d0 = *(*int64)(unsafe.Add(a, uint32(G)))
		*(*int64)(unsafe.Add(a, uint32(p))) = d0
		d1 = *(*int64)(unsafe.Add(a, uint32(G)+8))
		*(*int64)(unsafe.Add(a, uint32(p)+8)) = d1
		lD = Fn2594(m, p+16, p)
		a = m.M
		X = lD
		goto p
	}
bp:
	if cW != cV {
		X = 0
		goto p
	}
	pX = *(*float64)(unsafe.Add(a, uint32(N)))
	pY = *(*float64)(unsafe.Add(a, uint32(G)))
	X = base.B2i32(base.I32_trunc_sat_f64_u(pX) == base.I32_trunc_sat_f64_u(pY))
	goto p
bd:
	cX = *(*int32)(unsafe.Add(a, uint32(H)+8))
	cY = base.I32_wrap_i64(bh)
	if cY&-129 != 67 {
		goto bq
	}
	if cX&-129 == 67 {
		d6 = *(*int64)(unsafe.Add(a, uint32(O)+8))
		*(*int64)(unsafe.Add(a, uint32(q)+24)) = d6
		d7 = *(*int64)(unsafe.Add(a, uint32(O)))
		*(*int64)(unsafe.Add(a, uint32(q)+16)) = d7
		d8 = *(*int64)(unsafe.Add(a, uint32(H)))
		*(*int64)(unsafe.Add(a, uint32(q))) = d8
		d9 = *(*int64)(unsafe.Add(a, uint32(H)+8))
		*(*int64)(unsafe.Add(a, uint32(q)+8)) = d9
		lF = Fn2594(m, q+16, q)
		a = m.M
		Y = lF
		goto q
	}
bq:
	if cY != cX {
		Y = 0
		goto q
	}
	p2 = *(*float64)(unsafe.Add(a, uint32(O)))
	p3 = *(*float64)(unsafe.Add(a, uint32(H)))
	Y = base.B2i32(base.I32_trunc_sat_f64_u(p2) == base.I32_trunc_sat_f64_u(p3))
	goto q
bl:
	eB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eC
	goto c
aQ:
	ax = *(*int32)(unsafe.Add(a, uint32(l8)+8))
	if ax < 6 {
		goto r
	}
	p5 = *(*float64)(unsafe.Add(a, uint32(l8)))
	if base.B2i32(ax == 7)&base.B2i32(base.I32_trunc_sat_f64_u(p5) == 0) != 0 {
		goto r
	}
	if ax|128 == 195 {
		goto r
	}
	bk = 195
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = bk
	bl = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = bl
	eH = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	eI = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = eI
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = eH
	Fn1127(m, b+4912, b+3008, b+2992)
	a = m.M
	mg = m.ExcPending
	if mg != 0 {
		goto a
	}
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = eK
br:
	bm = 4679431877616992256
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = bm
	bn = 195
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = bn
	eN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = eO
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = bn
	Fn1168(m, b+4912, b+2976, b+2960)
	a = m.M
	mh = m.ExcPending
	if mh != 0 {
		goto a
	}
	eP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = eQ
	goto aR
r:
	eL = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = eM
	goto br
s:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = an
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = aZ
	ok = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ok == 0 {
		goto bs
	}
	iM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = iP
	aJ = b + 1184
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	if aK < 6 {
		goto Z
	}
	if aK&2147483519 == 67 {
		goto Z
	}
	qv = *(*float64)(unsafe.Add(a, uint32(aJ)))
	if base.B2i32(aK != 7)|base.B2i32(base.I32_trunc_sat_f64_u(qv) != 0) != 0 {
		aL = aJ
		goto bt
	}
Z:
	aL = b + 1168
bt:
	iQ = *(*int64)(unsafe.Add(a, uint32(aL)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(aL)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = iR
	goto c
h:
	aY = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	if E&-129 != 67 {
		an = E
		aZ = aY
		goto s
	}
	u = base.I32_trunc_sat_f64_u(aY)
	n4 = *(*int32)(unsafe.Add(a, _consts[108]))
	if n4 != u {
		goto bu
	}
	n5 = 0
	*(*int32)(unsafe.Add(a, _consts[109])) = n5
bu:
	n6 = *(*int32)(unsafe.Add(a, _consts[110]))
	if n6 != u {
		goto bv
	}
	n7 = 0
	*(*int32)(unsafe.Add(a, _consts[111])) = n7
bv:
	n8 = *(*int32)(unsafe.Add(a, _consts[112]))
	if n8 != u {
		goto bw
	}
	n9 = 0
	*(*int32)(unsafe.Add(a, _consts[113])) = n9
bw:
	oa = *(*int32)(unsafe.Add(a, _consts[114]))
	if oa != u {
		goto bx
	}
	ob = 0
	*(*int32)(unsafe.Add(a, _consts[115])) = ob
bx:
	oc = *(*int32)(unsafe.Add(a, _consts[116]))
	if oc != u {
		goto by
	}
	od = 0
	*(*int32)(unsafe.Add(a, _consts[117])) = od
by:
	oe = *(*int32)(unsafe.Add(a, _consts[118]))
	if oe != u {
		goto bz
	}
	of = 0
	*(*int32)(unsafe.Add(a, _consts[119])) = of
bz:
	og = *(*int32)(unsafe.Add(a, _consts[120]))
	if og != u {
		goto bA
	}
	oh = 0
	*(*int32)(unsafe.Add(a, _consts[121])) = oh
bA:
	oi = *(*int32)(unsafe.Add(a, _consts[122]))
	if oi != u {
		goto bB
	}
	oj = 0
	*(*int32)(unsafe.Add(a, _consts[123])) = oj
bB:
	an = E
	aZ = aY
	goto s
O:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = 0
	aa = Z + ar
	mk = 0
	ml = *(*int32)(unsafe.Add(a, _consts[107]))
	ab = base.I32_wrap_i64(a7)
	mm = base.B2i32(ab != 72)
	K = 1
	c0 = mk
	C = float64(0)
bC:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = 1
	if ab != 72 {
		goto bD
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = 1
	mn = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = base.F64_convert_i32_u(mn)
bE:
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	if e2 != 1 {
		goto bF
	}
	p7 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	if base.F64_lt(C, p7) != 0 {
		goto aa
	}
	E = K
	goto h
aS:
	if bp == 0 {
		goto P
	}
	eW = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = eX
	mj = Fn2487(m, b+2896)
	a = m.M
	if mj == 0 {
		goto P
	}
	goto O
bD:
	eY = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = eZ
	Fn1690(m, b+4912, b+2880)
	a = m.M
	mo = m.ExcPending
	if mo != 0 {
		goto a
	}
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = e1
	goto bE
aa:
	if ab != 72 {
		goto bG
	}
	if base.F64_gt(C, float64(-1)) == 0 {
		goto ab
	}
	if base.F64_lt(C, float64(4.294967296e+09)) == 0 {
		goto ab
	}
	B = base.I32_trunc_sat_f64_u(C)
bH:
	if 2147483646 < uint32(B) {
		goto ac
	}
	if base.F64_ne(C, base.F64_convert_i32_u(B)) != 0 {
		goto ac
	}
	mr = *(*int32)(unsafe.Add(a, uint32(aa)))
	if uint32(mr) <= uint32(B) {
		goto t
	}
	ms = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if uint32(ms) <= uint32(B) {
		goto t
	}
	mt = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	y = *(*int64)(unsafe.Add(a, uint32(Z+mt+B<<3)))
	if y == 0 {
		goto t
	}
	if 18444492273895866367 < uint64(y) {
		goto bI
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = y
u:
	br = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = br
	fn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = fn
	if base.I32_wrap_i64(br) != 0 {
		goto bJ
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3968)) = base.F64_convert_i32_u(ar)
	bs = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = bs
	fo = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = fo
	Fn1583(m, b+4752, b+2736, B)
	a = m.M
	mx = m.ExcPending
	if mx != 0 {
		goto a
	}
bJ:
	fp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = fq
v:
	fr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(l8)+8)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(l8))) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = fy
	Fn343(m, b+4736, b, b+2720, b+2704)
	a = m.M
	my = m.ExcPending
	if my != 0 {
		goto a
	}
	fz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	if fz != 1 {
		goto ad
	}
	fA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	if fA != 1 {
		goto ad
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = 1
	p8 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	p9 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = base.F64_add(p8, p9)
bK:
	if c0&1 != 0 {
		goto bL
	}
	mA = Fn2579(m, ml+28, l2)
	a = m.M
	mB = m.ExcPending
	if mB != 0 {
		goto a
	}
bL:
	fF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = fG
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = k
	fH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = fI
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = k
	fJ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = fQ
	Fn346(m, b+4720, b+2656, l2, b+2640, b+2624, b+2608, b+2592, b+2576, b+2560, b+2544)
	a = m.M
	mC = m.ExcPending
	if mC != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	if K&4294967167 != 67 {
		goto bM
	}
	if bt&4294967167 != 67 {
		goto w
	}
	fR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = fU
	Fn2587(m, b+4912, b+2496, b+2480)
	a = m.M
	fV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = fW
ae:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = aj
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = f3
	if aj&-129 != 67 {
		goto af
	}
	qc = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	s = base.I32_trunc_sat_f64_u(qc)
	mE = *(*int32)(unsafe.Add(a, _consts[108]))
	if mE != s {
		goto bN
	}
	mF = 0
	*(*int32)(unsafe.Add(a, _consts[109])) = mF
bN:
	mG = *(*int32)(unsafe.Add(a, _consts[110]))
	if mG != s {
		goto bO
	}
	mH = 0
	*(*int32)(unsafe.Add(a, _consts[111])) = mH
bO:
	mI = *(*int32)(unsafe.Add(a, _consts[112]))
	if mI != s {
		goto bP
	}
	mJ = 0
	*(*int32)(unsafe.Add(a, _consts[113])) = mJ
bP:
	mK = *(*int32)(unsafe.Add(a, _consts[114]))
	if mK != s {
		goto bQ
	}
	mL = 0
	*(*int32)(unsafe.Add(a, _consts[115])) = mL
bQ:
	mM = *(*int32)(unsafe.Add(a, _consts[116]))
	if mM != s {
		goto bR
	}
	mN = 0
	*(*int32)(unsafe.Add(a, _consts[117])) = mN
bR:
	mO = *(*int32)(unsafe.Add(a, _consts[118]))
	if mO != s {
		goto bS
	}
	mP = 0
	*(*int32)(unsafe.Add(a, _consts[119])) = mP
bS:
	mQ = *(*int32)(unsafe.Add(a, _consts[120]))
	if mQ != s {
		goto bT
	}
	mR = 0
	*(*int32)(unsafe.Add(a, _consts[121])) = mR
bT:
	mS = *(*int32)(unsafe.Add(a, _consts[122]))
	if mS != s {
		goto af
	}
	mT = 0
	*(*int32)(unsafe.Add(a, _consts[123])) = mT
af:
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = f5
	qd = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	dk = base.F64_add(qd, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = dk
	K = aj
	c0 = 1
	C = dk
	goto bC
bF:
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = e6
	mp = Fn2606(m, b+2864, b+2848)
	a = m.M
	mq = m.ExcPending
	if mq != 0 {
		goto a
	}
	if mp != -1 {
		E = K
		goto h
	}
	goto aa
t:
	bq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = bq
	goto u
bG:
	if ab&-129 != 67 {
		goto bU
	}
	fb = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = fe
	Fn1086(m, b+4912, b+2800, b+2784)
	a = m.M
	mv = m.ExcPending
	if mv != 0 {
		goto a
	}
	ff = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = fg
	goto v
ab:
	if base.F64_gt(C, float64(0)) != 0 {
		goto bV
	}
	c1 = 0
bW:
	B = c1
	goto bH
bV:
	c1 = -1
	goto bW
ac:
	e7 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = fa
	Fn1683(m, b+4784, b+2768, b+2752)
	a = m.M
	mu = m.ExcPending
	if mu != 0 {
		goto a
	}
	goto v
bI:
	if y&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(y)), float64(2.251799813685248e+15))
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = int64(uint64(y)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = base.F64_convert_i32_u(base.I32_wrap_i64(y))
	goto u
bU:
	fh = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = fk
	Fn1683(m, b+4912, b+2832, b+2816)
	a = m.M
	mw = m.ExcPending
	if mw != 0 {
		goto a
	}
	fl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = fm
	goto v
ad:
	fB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = fE
	Fn1501(m, b+4880, b+2688, b+2672)
	a = m.M
	mz = m.ExcPending
	if mz != 0 {
		goto a
	}
	goto bK
w:
	fX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = f0
	Fn1004(m, b+4912, b+2528, b+2512)
	a = m.M
	mD = m.ExcPending
	if mD != 0 {
		goto a
	}
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = f2
	goto ae
bM:
	if K != 1 {
		goto w
	}
	if bt != 1 {
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = 1
	qa = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	qb = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = base.F64_add(qa, qb)
	goto ae
bX:
	hK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = hL
	Fn2612(m, b+4912, b+2288, 67040, 1466720)
	a = m.M
	nz = m.ExcPending
	if nz != 0 {
		goto a
	}
	qo = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = qo
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = b6
	hM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = hQ
	Fn1682(m, b+4912, b+2272, b+2256, b+2240)
	a = m.M
	nA = m.ExcPending
	if nA != 0 {
		goto a
	}
	hR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = hS
	goto aY
Q:
	gq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = gr
	m4 = Fn2593(m, b+1904, 7576, 6)
	a = m.M
	if m4 != 0 {
		goto bY
	}
	qg = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	an = 1
	aZ = qg
	goto s
aT:
	gi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = gj
	I = b + 3920
	mZ = 0
	m0 = m.G0
	e = m0 - 48
	m.G0 = e
	c2 = *(*int32)(unsafe.Add(a, _consts[22]))
	qe = *(*float64)(unsafe.Add(a, uint32(b+2320)))
	az = c2 + base.I32_trunc_sat_f64_u(qe)
	m1 = *(*int32)(unsafe.Add(a, uint32(az)))
	if m1 == mZ {
		goto bZ
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(az)+8))
	if m2 != 0 {
		goto b0
	}
bZ:
	bz = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = bz
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = bz
k:
	bB = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = bB
	gk = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = gk
	c3 = base.I32_wrap_i64(bB)
	if c3 == 33 {
		goto b1
	}
	if c3 != 6 {
		goto b2
	}
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(I))) = 4665034322607079424
ag:
	m.G0 = e + 48
	gn = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = gp
	c4 = Fn2593(m, b+2304, 7560, 8)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = base.F64_convert_i32_s(c4)
	if c4 != 0 {
		goto bX
	}
	goto Q
aU:
	dl = float64(1)
	goto aV
R:
	bv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = bv
	Fn2612(m, b+4736, b+2416, 67040, 1078136)
	a = m.M
	mX = m.ExcPending
	if mX != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = by
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = bx
	gc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = gf
	Fn1682(m, b+4912, b+2400, b+2384, b+2368)
	a = m.M
	mY = m.ExcPending
	if mY != 0 {
		goto a
	}
	gg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = gh
	goto aX
aW:
	if bu == 0 {
		goto S
	}
	ga = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = gb
	mW = Fn2487(m, b+2432)
	a = m.M
	if mW == 0 {
		goto S
	}
	goto R
b0:
	m3 = *(*int32)(unsafe.Add(a, uint32(az)+4))
	z = *(*int64)(unsafe.Add(a, uint32(c2+m3)))
	if z == 0 {
		bA = 0
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = bA
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = bA
		goto k
	}
	if !(18444492273895866367 < uint64(z)) {
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = z
		goto k
	}
	if z&4398046511104 != 0 {
		Fn2482(m, e+32, z)
		a = m.M
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = int64(uint64(z)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(z))
	goto k
b2:
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(I))) = 4665051914793123840
	goto ag
b1:
	gl = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = gm
	Fn1283(m, e+32, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = 195
	qf = *(*float64)(unsafe.Add(a, uint32(e)+32))
	*(*float64)(unsafe.Add(a, uint32(I))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(qf))
	goto ag
bY:
	gs = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = gt
	Fn2612(m, b+4912, b+1888, 31232, 1078352)
	a = m.M
	m5 = m.ExcPending
	if m5 != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = bC
	gu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = gu
	c5 = base.I32_wrap_i64(bC)
	if c5 != 33 {
		goto b3
	}
	gv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = gw
	J = b + 3856
	m6 = 0
	m7 = m.G0
	f = m7 - 48
	m.G0 = f
	c6 = *(*int32)(unsafe.Add(a, _consts[22]))
	qh = *(*float64)(unsafe.Add(a, uint32(b+1872)))
	aA = c6 + base.I32_trunc_sat_f64_u(qh)
	m8 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if m8 == m6 {
		goto b4
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	if m9 != 0 {
		goto b5
	}
b4:
	bD = 0
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = bD
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = bD
l:
	bF = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bF
	gx = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = gx
	c7 = base.I32_wrap_i64(bF)
	if c7 == 33 {
		goto b6
	}
	if c7 != 6 {
		goto b7
	}
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(J))) = 4665034322607079424
ah:
	m.G0 = f + 48
	gA = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = gB
	nb = Fn2593(m, b+1856, 7560, 8)
	a = m.M
	aX = base.F64_convert_i32_s(nb)
b8:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = aX
	if base.F64_eq(aX, float64(0)) != 0 {
		goto b9
	}
	gC = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = gD
	Fn344(m, b+4752, l2, b+1360)
	a = m.M
	nc = m.ExcPending
	if nc != 0 {
		goto a
	}
	nd = *(*int32)(unsafe.Add(a, _consts[107]))
	ne = Fn2579(m, nd+28, l2)
	a = m.M
	nf = m.ExcPending
	if nf != 0 {
		goto a
	}
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = l
	gE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = gP
	Fn346(m, b+4736, b+1344, l2, b+1328, b+1312, b+1296, b+1280, b+1264, b+1248, b+1232)
	a = m.M
	ng = m.ExcPending
	if ng != 0 {
		goto a
	}
	nh = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if nh == 0 {
		goto ca
	}
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = gT
	aB = b + 1216
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	if aC < 6 {
		goto ai
	}
	if aC&2147483519 == 67 {
		goto ai
	}
	qj = *(*float64)(unsafe.Add(a, uint32(aB)))
	if base.B2i32(aC != 7)|base.B2i32(base.I32_trunc_sat_f64_u(qj) != 0) != 0 {
		aD = aB
		goto cb
	}
ai:
	aD = b + 1200
cb:
	gU = *(*int64)(unsafe.Add(a, uint32(aD)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(aD)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gV
	goto c
b3:
	if c5 == 6 {
		goto cc
	}
	do = float64(0)
cd:
	aX = do
	goto b8
b5:
	na = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	A = *(*int64)(unsafe.Add(a, uint32(c6+na)))
	if A == 0 {
		bE = 0
		*(*int64)(unsafe.Add(a, uint32(f)+40)) = bE
		*(*int64)(unsafe.Add(a, uint32(f)+32)) = bE
		goto l
	}
	if !(18444492273895866367 < uint64(A)) {
		*(*int64)(unsafe.Add(a, uint32(f)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(f)+32)) = A
		goto l
	}
	if A&4398046511104 != 0 {
		Fn2482(m, f+32, A)
		a = m.M
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = int64(uint64(A)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(A))
	goto l
b7:
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(J))) = 4665051914793123840
	goto ah
b6:
	gy = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(f))) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = gz
	Fn1283(m, f+32, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = 195
	qi = *(*float64)(unsafe.Add(a, uint32(f)+32))
	*(*float64)(unsafe.Add(a, uint32(J))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(qi))
	goto ah
cc:
	do = float64(1)
	goto cd
b9:
	ni = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	ac = Fn2481(m, ni, 72)
	a = m.M
	nj = m.ExcPending
	if nj != 0 {
		goto a
	}
	ad = Z + ac
	*(*int64)(unsafe.Add(a, uint32(ad)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = ac + 16
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(ad))) = c8
	gY = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = gZ
	Fn2575(m, ac, c8, b+1840)
	a = m.M
	nk = m.ExcPending
	if nk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = 1
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+3776)) = base.F64_convert_i32_u(ac)
	bG = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = n
	g0 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	g1 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = bG
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = g2
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = g1
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = g0
	Fn1066(m, l6, b+1824, b+1808, b+1792, b+1776)
	a = m.M
	nl = m.ExcPending
	if nl != 0 {
		goto a
	}
	g3 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = g4
	nm = Fn2593(m, b+1760, 68672, 15)
	a = m.M
	if nm == 0 {
		goto ce
	}
	g5 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = g6
	Fn1486(m, b+4912, b+1744)
	a = m.M
	nn = m.ExcPending
	if nn != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = bI
	bJ = 4679458815651872768
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = bJ
	bK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = bH
	Fn1069(m, b+4912, b+1728, b+1712)
	a = m.M
	no = m.ExcPending
	if no != 0 {
		goto a
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = bL
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = g7
	aE = base.I32_wrap_i64(bL)
	if aE < 6 {
		goto x
	}
	qk = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	if base.B2i32(aE == 7)&base.B2i32(base.I32_trunc_sat_f64_u(qk) == 0) != 0 {
		goto x
	}
	if aE|128 == 195 {
		goto x
	}
	bM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = bM
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = g9
	bN = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = bM
	Fn1127(m, b+4736, b+1696, b+1680)
	a = m.M
	np = m.ExcPending
	if np != 0 {
		goto a
	}
cf:
	bO = 4679457166384431104
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = bO
	bP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = bP
	hc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = hd
	Fn1168(m, b+4912, b+1664, b+1648)
	a = m.M
	nq = m.ExcPending
	if nq != 0 {
		goto a
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = bQ
	he = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = he
	aF = base.I32_wrap_i64(bQ)
	if aF < 6 {
		goto y
	}
	ql = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	if base.B2i32(aF == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ql) == 0) != 0 {
		goto y
	}
	if aF|128 == 195 {
		goto y
	}
	bR = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = bR
	bS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = bS
	hf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = hg
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = bS
	Fn1127(m, b+4912, b+1632, b+1616)
	a = m.M
	nr = m.ExcPending
	if nr != 0 {
		goto a
	}
	hh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = hi
cg:
	bT = 4679459365407686656
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = bT
	bU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = bU
	hl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = hm
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = bU
	Fn1168(m, b+4912, b+1600, b+1584)
	a = m.M
	ns = m.ExcPending
	if ns != 0 {
		goto a
	}
	hn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = ho
ch:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	if aG < 6 {
		goto z
	}
	qm = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	if base.B2i32(aG == 7)&base.B2i32(base.I32_trunc_sat_f64_u(qm) == 0) != 0 {
		goto z
	}
	if aG|128 == 195 {
		goto z
	}
	bV = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = bV
	bW = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = bW
	hr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = hs
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = bW
	Fn1127(m, b+4912, b+1568, b+1552)
	a = m.M
	nt = m.ExcPending
	if nt != 0 {
		goto a
	}
	ht = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = hu
ci:
	bX = 4679451668826292224
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = bX
	bY = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = bY
	hx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = hy
	Fn1168(m, b+4912, b+1536, b+1520)
	a = m.M
	nu = m.ExcPending
	if nu != 0 {
		goto a
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = bZ
	hz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = hz
	aH = base.I32_wrap_i64(bZ)
	if aH < 6 {
		goto A
	}
	qn = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	if base.B2i32(aH == 7)&base.B2i32(base.I32_trunc_sat_f64_u(qn) == 0) != 0 {
		goto A
	}
	if aH|128 == 195 {
		goto A
	}
	b0 = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = b0
	b1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = b1
	hA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = hB
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = b1
	Fn1127(m, b+4912, b+1504, b+1488)
	a = m.M
	nv = m.ExcPending
	if nv != 0 {
		goto a
	}
	hC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = hD
cj:
	b2 = 4679459915163500544
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = b2
	b3 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = b3
	hG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = hH
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = b3
	Fn1168(m, b+4912, b+1472, b+1456)
	a = m.M
	nw = m.ExcPending
	if nw != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = b5
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = h
	Fn984(m, b+3616, b+1440, b+1424, b+1408, b+1392)
	a = m.M
	nx = m.ExcPending
	if nx != 0 {
		goto a
	}
	hI = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = hJ
	Fn2499(m, b+1376)
	a = m.M
	ny = m.ExcPending
	if ny != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ca:
	gW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gX
	goto c
ce:
	hp = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = hq
	goto ch
x:
	ha = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = hb
	goto cf
y:
	hj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = hk
	goto cg
z:
	hv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = hw
	goto ci
A:
	hE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = hF
	goto cj
aZ:
	if ak == 0 {
		goto U
	}
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = h9
	nG = Fn2487(m, b+2192)
	a = m.M
	if nG != 0 {
		E = D
		goto h
	}
	goto U
V:
	ij = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = il
	im = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = im
	Fn1501(m, b+4912, b+2128, b+2112)
	a = m.M
	nJ = m.ExcPending
	if nJ != 0 {
		goto a
	}
	in = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = in
	io = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = io
	goto a0
n:
	iF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = iI
	Fn1004(m, b+4912, b+1968, b+1952)
	a = m.M
	nN = m.ExcPending
	if nN != 0 {
		goto a
	}
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = iK
	goto W
a2:
	if D != 1 {
		goto n
	}
	if ca != 1 {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = 1
	qs = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	qt = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = base.F64_add(qs, qt)
	goto W
bs:
	iS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = iT
	goto c
ay:
	jc = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = jd
	goto aA
m:
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = i9
	goto az
I:
	*(*int64)(unsafe.Add(a, uint32(l7)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l7))) = 0
	a0 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	L = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	if L&-129 == 67 {
		goto ck
	}
	if L != 0 {
		goto cl
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = 0
aj:
	jv = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = jv
	jw = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = jy
	o1 = 0
	db = *(*int32)(unsafe.Add(a, _consts[107]))
	o2 = Fn2579(m, db+29, o1)
	a = m.M
	o3 = m.ExcPending
	if o3 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = base.F64_convert_i32_u(o2)
	o4 = Fn2579(m, db+28, l2)
	a = m.M
	o5 = m.ExcPending
	if o5 != 0 {
		goto a
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = i
	cq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = i
	jz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = jA
	jB = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = jC
	jD = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = jD
	jE = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = jG
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = i
	jH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = jH
	jI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = jI
	Fn346(m, b+4784, b+816, l2, b+800, b+784, b+768, b+752, b+736, b+720, b+704)
	a = m.M
	o6 = m.ExcPending
	if o6 != 0 {
		goto a
	}
	goto aD
aB:
	if ci == 0 {
		goto J
	}
	jj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = jk
	or = Fn2487(m, b+944)
	a = m.M
	if or == 0 {
		goto J
	}
	goto I
ak:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = L
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = a0
	cj = int64(*(*uint8)(unsafe.Add(a, uint32(v)+160)))
	qy = *(*float64)(unsafe.Add(a, uint32(v)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = qy
	ck = 4679439024442572800
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = ck
	cl = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = cj
	jl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = jl
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cl
	jm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = jm
	Fn1694(m, b+4688, b+928, b+912, b+896)
	a = m.M
	oY = m.ExcPending
	if oY != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	if aP < 6 {
		goto B
	}
	qz = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	if base.B2i32(aP == 7)&base.B2i32(base.I32_trunc_sat_f64_u(qz) == 0) != 0 {
		goto B
	}
	if aP|128 == 195 {
		goto B
	}
	cm = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = cm
	jn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = jo
	cn = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cm
	Fn1127(m, b+4672, b+880, b+864)
	a = m.M
	oZ = m.ExcPending
	if oZ != 0 {
		goto a
	}
cm:
	co = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = co
	jr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = jr
	js = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = js
	cp = 4674743010280341504
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = co
	Fn1168(m, l7, b+848, b+832)
	a = m.M
	o0 = m.ExcPending
	if o0 != 0 {
		goto a
	}
	jt = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = ju
	goto aj
ck:
	g = base.I32_trunc_sat_f64_u(a0)
	os = *(*int32)(unsafe.Add(a, _consts[108]))
	if os != g {
		goto cn
	}
	ot = 0
	*(*int32)(unsafe.Add(a, _consts[109])) = ot
cn:
	ou = *(*int32)(unsafe.Add(a, _consts[110]))
	if ou != g {
		goto co
	}
	ov = 0
	*(*int32)(unsafe.Add(a, _consts[111])) = ov
co:
	ow = *(*int32)(unsafe.Add(a, _consts[112]))
	if ow != g {
		goto cp
	}
	ox = 0
	*(*int32)(unsafe.Add(a, _consts[113])) = ox
cp:
	oy = *(*int32)(unsafe.Add(a, _consts[114]))
	if oy != g {
		goto cq
	}
	oz = 0
	*(*int32)(unsafe.Add(a, _consts[115])) = oz
cq:
	oA = *(*int32)(unsafe.Add(a, _consts[116]))
	if oA != g {
		goto cr
	}
	oB = 0
	*(*int32)(unsafe.Add(a, _consts[117])) = oB
cr:
	oC = *(*int32)(unsafe.Add(a, _consts[118]))
	if oC != g {
		goto cs
	}
	oD = 0
	*(*int32)(unsafe.Add(a, _consts[119])) = oD
cs:
	oE = *(*int32)(unsafe.Add(a, _consts[120]))
	if oE != g {
		goto ct
	}
	oF = 0
	*(*int32)(unsafe.Add(a, _consts[121])) = oF
ct:
	oG = *(*int32)(unsafe.Add(a, _consts[122]))
	if oG != g {
		goto cu
	}
	oH = 0
	*(*int32)(unsafe.Add(a, _consts[123])) = oH
cu:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = 4607182418800017408
	oI = *(*int32)(unsafe.Add(a, _consts[108]))
	if oI != g {
		goto cv
	}
	oJ = 0
	*(*int32)(unsafe.Add(a, _consts[109])) = oJ
cv:
	oK = *(*int32)(unsafe.Add(a, _consts[110]))
	if oK != g {
		goto cw
	}
	oL = 0
	*(*int32)(unsafe.Add(a, _consts[111])) = oL
cw:
	oM = *(*int32)(unsafe.Add(a, _consts[112]))
	if oM != g {
		goto cx
	}
	oN = 0
	*(*int32)(unsafe.Add(a, _consts[113])) = oN
cx:
	oO = *(*int32)(unsafe.Add(a, _consts[114]))
	if oO != g {
		goto cy
	}
	oP = 0
	*(*int32)(unsafe.Add(a, _consts[115])) = oP
cy:
	oQ = *(*int32)(unsafe.Add(a, _consts[116]))
	if oQ != g {
		goto cz
	}
	oR = 0
	*(*int32)(unsafe.Add(a, _consts[117])) = oR
cz:
	oS = *(*int32)(unsafe.Add(a, _consts[118]))
	if oS != g {
		goto cA
	}
	oT = 0
	*(*int32)(unsafe.Add(a, _consts[119])) = oT
cA:
	oU = *(*int32)(unsafe.Add(a, _consts[120]))
	if oU != g {
		goto cB
	}
	oV = 0
	*(*int32)(unsafe.Add(a, _consts[121])) = oV
cB:
	oW = *(*int32)(unsafe.Add(a, _consts[122]))
	if oW != g {
		goto cC
	}
	oX = 0
	*(*int32)(unsafe.Add(a, _consts[123])) = oX
cC:
	goto ak
cl:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = 2
	da = base.B2i32(L != 7) | base.B2i32(base.I32_trunc_sat_f64_u(a0) != 0)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = base.F64_convert_i32_u(da)
	if da != 0 {
		goto ak
	}
	goto aj
B:
	jp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = jp
	jq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = jq
	goto cm
aC:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = 2
	qA = *(*float64)(unsafe.Add(a, uint32(l9)))
	dc = base.B2i32(cr != 7) | base.B2i32(base.I32_trunc_sat_f64_u(qA) != 0)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = base.F64_convert_i32_u(dc)
	if dc != 1 {
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = dr
	cs = int64(*(*uint8)(unsafe.Add(a, uint32(v)+176)))
	qB = *(*float64)(unsafe.Add(a, uint32(v)+168))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = qB
	U = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = U
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = U
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = U
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = jK
	jL = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = jL
	Fn1682(m, b+4704, b+688, b+672, b+656)
	a = m.M
	o7 = m.ExcPending
	if o7 != 0 {
		goto a
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75])))
	if 1 < uint64(ct+-1) {
		goto cD
	}
	du = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
	dv = float64(0)
	if base.F64_gt(du, dv)|base.F64_lt(du, dv) == 1 {
		goto al
	}
C:
	pF = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if pF != 72 {
		goto cE
	}
	qJ = *(*float64)(unsafe.Add(a, uint32(l6)))
	pG = *(*int32)(unsafe.Add(a, uint32(aO+base.I32_trunc_sat_f64_u(qJ))+12))
	if pG == 0 {
		goto cF
	}
	kQ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = kQ
	kR = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = kR
	kS = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = kS
	kT = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = kT
	Fn2612(m, b+4912, b+128, 68512, 1077992)
	a = m.M
	pH = m.ExcPending
	if pH != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ao
	kU = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = kU
	kV = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = kV
	kW = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = kW
	kX = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = kX
	Fn1682(m, b+4672, b+112, b+96, b+80)
	a = m.M
	pI = m.ExcPending
	if pI != 0 {
		goto a
	}
cG:
	k3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = k3
	k4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = k4
cH:
	le = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = le
	lf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = lf
	goto K
al:
	jO = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = jP
	jQ = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = jR
	jS = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = jS
	jT = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = jT
	Fn2612(m, b+4656, b+624, 68296, 1077704)
	a = m.M
	o9 = m.ExcPending
	if o9 != 0 {
		goto a
	}
	cu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	if cu == 0 {
		goto f
	}
	if cu != 7 {
		goto cI
	}
	qC = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	if base.I32_trunc_sat_f64_u(qC) == 0 {
		goto f
	}
cI:
	cv = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(cv+-1) {
		goto cJ
	}
	dw = *(*float64)(unsafe.Add(a, uint32(l5)))
	dx = float64(0)
	if base.F64_gt(dw, dx)|base.F64_lt(dw, dx) == 1 {
		goto am
	}
e:
	j6 = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = j6
	j7 = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = j7
	Fn2612(m, b+4624, b+528, 68296, 1077920)
	a = m.M
	pe = m.ExcPending
	if pe != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	if aQ < 6 {
		goto D
	}
	qD = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	if base.B2i32(aQ == 7)&base.B2i32(base.I32_trunc_sat_f64_u(qD) == 0) != 0 {
		goto D
	}
	if aQ|128 == 195 {
		goto D
	}
	cy = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = cy
	cz = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = cz
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = j8
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = j9
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cz
	Fn1127(m, b+4912, b+512, b+496)
	a = m.M
	pf = m.ExcPending
	if pf != 0 {
		goto a
	}
	ka = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = kb
cK:
	cA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = cA
	cB = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cA
	ke = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = kf
	Fn1168(m, b+4592, b+480, b+464)
	a = m.M
	pg = m.ExcPending
	if pg != 0 {
		goto a
	}
	qE = *(*float64)(unsafe.Add(a, uint32(v)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = qE
	cC = 4679439024442572800
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = cC
	cD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = cD
	cE = int64(*(*uint8)(unsafe.Add(a, uint32(v)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = cE
	kg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = kg
	kh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = kh
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cD
	ki = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ki
	Fn1694(m, b+4560, b+448, b+432, b+416)
	a = m.M
	ph = m.ExcPending
	if ph != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	if aR < 6 {
		goto E
	}
	qF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	if base.B2i32(aR == 7)&base.B2i32(base.I32_trunc_sat_f64_u(qF) == 0) != 0 {
		goto E
	}
	if aR|128 == 195 {
		goto E
	}
	cF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = cF
	kj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = kj
	kk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = kk
	cG = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cF
	Fn1127(m, b+4544, b+400, b+384)
	a = m.M
	pi = m.ExcPending
	if pi != 0 {
		goto a
	}
cL:
	cH = 4674743010280341504
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = cH
	cI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = cI
	kn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ko
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cI
	Fn1168(m, b+4912, b+368, b+352)
	a = m.M
	pj = m.ExcPending
	if pj != 0 {
		goto a
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = cJ
	kp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = kp
	kq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	if kq != 1 {
		goto F
	}
	if cJ != 1 {
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = 1
	qG = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	qH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = base.F64_add(qG, qH)
cM:
	ag = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	V = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	if V&-129 != 67 {
		goto cN
	}
	w = base.I32_trunc_sat_f64_u(ag)
	pl = *(*int32)(unsafe.Add(a, _consts[108]))
	if pl != w {
		goto cO
	}
	pm = 0
	*(*int32)(unsafe.Add(a, _consts[109])) = pm
cO:
	pn = *(*int32)(unsafe.Add(a, _consts[110]))
	if pn != w {
		goto cP
	}
	po = 0
	*(*int32)(unsafe.Add(a, _consts[111])) = po
cP:
	pp = *(*int32)(unsafe.Add(a, _consts[112]))
	if pp != w {
		goto cQ
	}
	pq = 0
	*(*int32)(unsafe.Add(a, _consts[113])) = pq
cQ:
	pr = *(*int32)(unsafe.Add(a, _consts[114]))
	if pr != w {
		goto cR
	}
	ps = 0
	*(*int32)(unsafe.Add(a, _consts[115])) = ps
cR:
	pt = *(*int32)(unsafe.Add(a, _consts[116]))
	if pt != w {
		goto cS
	}
	pu = 0
	*(*int32)(unsafe.Add(a, _consts[117])) = pu
cS:
	pv = *(*int32)(unsafe.Add(a, _consts[118]))
	if pv != w {
		goto cT
	}
	pw = 0
	*(*int32)(unsafe.Add(a, _consts[119])) = pw
cT:
	px = *(*int32)(unsafe.Add(a, _consts[120]))
	if px != w {
		goto cU
	}
	py = 0
	*(*int32)(unsafe.Add(a, _consts[121])) = py
cU:
	pz = *(*int32)(unsafe.Add(a, _consts[122]))
	if pz != w {
		goto cV
	}
	pA = 0
	*(*int32)(unsafe.Add(a, _consts[123])) = pA
cV:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = V
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = ag
an:
	ky = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = kz
	kA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = kA
	kB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = kB
	Fn1501(m, b+4912, b+304, b+288)
	a = m.M
	pB = m.ExcPending
	if pB != 0 {
		goto a
	}
	kC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = kC
	kD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = kD
cW:
	kE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = kE
	kF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = kF
	Fn2612(m, b+4912, b+272, 68448, 1077560)
	a = m.M
	pC = m.ExcPending
	if pC != 0 {
		goto a
	}
	kG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = kG
	kH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = kH
	Fn2612(m, b+4896, b+256, 67544, 1077632)
	a = m.M
	pD = m.ExcPending
	if pD != 0 {
		goto a
	}
	kI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = kI
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = kJ
	kK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = kK
	kL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = kL
	kM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = kM
	kN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = kN
	Fn341(m, l9, l2, b+240, b+224, b+208)
	a = m.M
	pE = m.ExcPending
	if pE != 0 {
		goto a
	}
	kO = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = kO
	kP = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = kP
	goto C
cD:
	if ct == 0 {
		goto C
	}
	jM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = jN
	o8 = Fn2487(m, b+640)
	a = m.M
	if o8 == 0 {
		goto C
	}
	goto al
F:
	kr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = kr
	ks = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ks
	kt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = kt
	ku = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ku
	Fn1501(m, b+4912, b+336, b+320)
	a = m.M
	pk = m.ExcPending
	if pk != 0 {
		goto a
	}
	kv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = kv
	kw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = kw
	goto cM
f:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = 0
	goto F
am:
	jW = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = jW
	jX = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = jX
	Fn2612(m, b+4640, b+592, 68296, 1077776)
	a = m.M
	pb = m.ExcPending
	if pb != 0 {
		goto a
	}
	jY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = jY
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = jZ
	j0 = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = j0
	j1 = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = j1
	Fn2612(m, b+4608, b+576, 68296, 1077848)
	a = m.M
	pc = m.ExcPending
	if pc != 0 {
		goto a
	}
	dy = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	cw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	dz = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	cx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	if cx != 1 {
		goto cX
	}
	if cw != 1 {
		goto e
	}
	if base.F64_ne(dy, dz) != 0 {
		goto e
	}
	goto f
cJ:
	if cv == 0 {
		goto e
	}
	jU = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = jV
	pa = Fn2487(m, b+608)
	a = m.M
	if pa == 0 {
		goto e
	}
	goto am
cX:
	dd = base.I32_wrap_i64(cw)
	de = base.I32_wrap_i64(cx)
	if de&-129 != 67 {
		goto cY
	}
	if dd&-129 == 67 {
		goto cZ
	}
cY:
	if de != dd {
		goto e
	}
	if base.I32_trunc_sat_f64_u(dy) != base.I32_trunc_sat_f64_u(dz) {
		goto e
	}
	goto f
cZ:
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = j2
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = j3
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = j4
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = j5
	pd = Fn2594(m, b+560, b+544)
	a = m.M
	if pd == 0 {
		goto e
	}
	goto f
D:
	kc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = kc
	kd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = kd
	goto cK
E:
	kl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = kl
	km = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = km
	goto cL
cN:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = V
	if V != 1 {
		goto an
	}
	kx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	if kx != 1 {
		goto an
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = 1
	qI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = base.F64_add(ag, qI)
	goto cW
cE:
	k5 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = k5
	k6 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = k6
	k7 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = k7
	k8 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = k8
	Fn2612(m, b+4912, b+192, 68512, 1466648)
	a = m.M
	pN = m.ExcPending
	if pN != 0 {
		goto a
	}
	qK = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = qK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cL
	k9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = k9
	la = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = la
	lb = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = lb
	lc = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = lc
	ld = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ld
	Fn1682(m, b+4688, b+176, b+160, b+144)
	a = m.M
	pO = m.ExcPending
	if pO != 0 {
		goto a
	}
	goto cH
cF:
	pJ = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	ae = Fn2481(m, pJ, 72)
	a = m.M
	pK = m.ExcPending
	if pK != 0 {
		goto a
	}
	af = aO + ae
	*(*int64)(unsafe.Add(a, uint32(af)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = ae + 16
	df = 0
	*(*int32)(unsafe.Add(a, uint32(af))) = df
	kY = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = kY
	kZ = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = kZ
	Fn2575(m, ae, df, b+64)
	a = m.M
	pL = m.ExcPending
	if pL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = 1
	cK = 72
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = cK
	*(*float64)(unsafe.Add(a, uint32(b)+4064)) = base.F64_convert_i32_u(ae)
	k0 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	k1 = *(*int64)(unsafe.Add(a, uint32(l6)))
	k2 = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k2
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k1
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k0
	Fn1136(m, b+4672, b+48, b+32)
	a = m.M
	pM = m.ExcPending
	if pM != 0 {
		goto a
	}
	goto cG
aE:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto c
}
func Fn776(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, v, w, an, ao, ap, aq, x, y, ar, as, z, g, A, B, at int64
	var C, au, D, E, F, G, H, I, J, K, av, aw, ax, ay, az, aA int64
	var aB, aC, aD, aE, aF, aG, h, aH, aI, aJ, aK, aL, aM, L, N, aN int64
	var O, aO, aP, aQ, aR, aS, aT, aU, P, Q, R, S, T, U, aV, aW int64
	var aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, V, W, a7, a8, a9, ba int64
	var bb, bc, X, Y, bd, be, Z, bf, aa, ab, bg, bh, bi, bj, bk, bl int64
	var ac, ad, bm, bn, bo, bp, k, bq, br, bs, bt, bu, ae, bv, af, bw int64
	var bx, ag, by, bz, ah, bA, bB, ai, bC, bD, bE, bF, bG, bH, bI, bJ int64
	var bK, b, j, bL, bM, n, o, d, bN, bO, bP, aj, bQ, bR, bS, bT int32
	var ak, i, bU, bV, bW, al, bX, bY, bZ, b0, b1, b2, b3, p, b4, b5 int32
	var e, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck int32
	var cl, cm, q, cn, co, cp, r, s, t int32
	var cq, cr, cs, ct, f, cu, cv, u, am, cw, cx, l, cy, cz, cA float64
	c = 0
	bK = m.G0
	b = bK - 960
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = c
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
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 6 {
		goto d
	}
	cq = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.B2i32(j == 7)&base.B2i32(base.I32_trunc_sat_f64_u(cq) == 0) != 0 {
		goto d
	}
	if j|128 == 195 {
		goto d
	}
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = v
	w = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = w
	an = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = v
	Fn1127(m, b+928, b+592, b+576)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
q:
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = x
	y = 4679685864803008512
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = x
	ar = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = as
	Fn1168(m, b+944, b+560, b+544)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[22]))
	cr = *(*float64)(unsafe.Add(a, uint32(l4)))
	o = base.I32_trunc_sat_f64_u(cr)
	d = n + o
	bN = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(bN) < 2 {
		goto r
	}
	bO = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 < uint32(bO) {
		goto s
	}
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = z
b:
	B = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = B
	at = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = at
	if base.I32_wrap_i64(B) != 0 {
		goto t
	}
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(o)
	C = 72
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = C
	au = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = au
	Fn1583(m, b+912, b+528, 1)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
t:
	D = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = D
	Fn1552(m, b+768, b+512)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = G
	H = 4679688063826264064
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = H
	I = 195
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = F
	Fn1167(m, b+896, b+496, b+480)
	a = m.M
	J = *(*int64)(unsafe.Add(a, uint32(b)+904))
	K = *(*int64)(unsafe.Add(a, uint32(b)+952))
	if K&4294967167 != 67 {
		goto u
	}
	if J&4294967167 != 67 {
		goto e
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ay
	Fn2587(m, b+880, b+432, b+416)
	a = m.M
k:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = aG
	bT = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(bT) < 3 {
		am = float64(2)
		goto v
	}
	f = float64(2)
w:
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = f
	if base.F64_gt(f, float64(-1)) == 0 {
		goto l
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto l
	}
	i = base.I32_trunc_sat_f64_u(f)
x:
	if 2147483646 < uint32(i) {
		goto m
	}
	if base.F64_ne(f, base.F64_convert_i32_u(i)) != 0 {
		goto m
	}
	bU = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(bU) <= uint32(i) {
		goto f
	}
	bV = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(bV) <= uint32(i) {
		goto f
	}
	bW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h = *(*int64)(unsafe.Add(a, uint32(n+bW+i<<3)))
	if h == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(h) {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = h
g:
	N = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = N
	aN = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aN
	if base.I32_wrap_i64(N) != 0 {
		goto z
	}
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_u(o)
	O = 72
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = O
	aO = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aO
	Fn1583(m, b+768, b+368, i)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aQ
z:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aS
A:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aU
	Fn1552(m, b+768, b+352)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = Q
	R = 4679689163337891840
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = R
	S = 195
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = P
	Fn1167(m, b+864, b+336, b+320)
	a = m.M
	T = *(*int64)(unsafe.Add(a, uint32(b)+872))
	U = *(*int64)(unsafe.Add(a, uint32(b)+952))
	if U&4294967167 != 67 {
		goto B
	}
	if T&4294967167 != 67 {
		goto h
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aY
	Fn2587(m, b+848, b+272, b+256)
	a = m.M
n:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = a6
	u = base.F64_add(f, float64(1))
	b1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if base.F64_lt(u, base.F64_convert_i32_u(b1)) != 0 {
		f = u
		goto w
	}
	am = u
v:
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = am
r:
	if j < 6 {
		goto i
	}
	cw = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.B2i32(j == 7)&base.B2i32(base.I32_trunc_sat_f64_u(cw) == 0) != 0 {
		goto i
	}
	if j|128 == 195 {
		goto i
	}
	V = 195
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = V
	W = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = W
	a7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	a8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a7
	Fn1127(m, b+768, b+240, b+224)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ba
C:
	X = 4679690262849519616
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = X
	Y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Y
	bd = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = be
	Fn1168(m, b+768, b+208, b+192)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = Z
	bf = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bf
	p = base.I32_wrap_i64(Z)
	if p < 6 {
		goto j
	}
	cx = *(*float64)(unsafe.Add(a, uint32(b)+912))
	if base.B2i32(p == 7)&base.B2i32(base.I32_trunc_sat_f64_u(cx) == 0) != 0 {
		goto j
	}
	if p|128 == 195 {
		goto j
	}
	aa = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aa
	ab = 195
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ab
	bg = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ab
	Fn1127(m, b+768, b+176, b+160)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bj
D:
	ac = 4679692461872775168
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ac
	ad = 195
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ad
	bm = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ad
	Fn1168(m, b+768, b+144, b+128)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bp
	l = *(*float64)(unsafe.Add(a, uint32(b)+944))
	k = *(*int64)(unsafe.Add(a, uint32(b)+952))
	if k&-129 != 67 {
		goto E
	}
	e = base.I32_trunc_sat_f64_u(l)
	b6 = *(*int32)(unsafe.Add(a, _consts[108]))
	if b6 != e {
		goto F
	}
	b7 = 0
	*(*int32)(unsafe.Add(a, _consts[109])) = b7
F:
	b8 = *(*int32)(unsafe.Add(a, _consts[110]))
	if b8 != e {
		goto G
	}
	b9 = 0
	*(*int32)(unsafe.Add(a, _consts[111])) = b9
G:
	ca = *(*int32)(unsafe.Add(a, _consts[112]))
	if ca != e {
		goto H
	}
	cb = 0
	*(*int32)(unsafe.Add(a, _consts[113])) = cb
H:
	cc = *(*int32)(unsafe.Add(a, _consts[114]))
	if cc != e {
		goto I
	}
	cd = 0
	*(*int32)(unsafe.Add(a, _consts[115])) = cd
I:
	ce = *(*int32)(unsafe.Add(a, _consts[116]))
	if ce != e {
		goto J
	}
	cf = 0
	*(*int32)(unsafe.Add(a, _consts[117])) = cf
J:
	cg = *(*int32)(unsafe.Add(a, _consts[118]))
	if cg != e {
		goto K
	}
	ch = 0
	*(*int32)(unsafe.Add(a, _consts[119])) = ch
K:
	ci = *(*int32)(unsafe.Add(a, _consts[120]))
	if ci != e {
		goto L
	}
	cj = 0
	*(*int32)(unsafe.Add(a, _consts[121])) = cj
L:
	ck = *(*int32)(unsafe.Add(a, _consts[122]))
	if ck != e {
		goto M
	}
	cl = 0
	*(*int32)(unsafe.Add(a, _consts[123])) = cl
M:
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = l
o:
	br = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bu
	Fn1501(m, b+768, b+112, b+96)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ae
	bv = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bv
	q = base.I32_wrap_i64(ae)
	if q < 6 {
		goto c
	}
	cz = *(*float64)(unsafe.Add(a, uint32(b)+848))
	if base.B2i32(q == 7)&base.B2i32(base.I32_trunc_sat_f64_u(cz) == 0) != 0 {
		goto c
	}
	if q|128 == 195 {
		goto c
	}
	af = 195
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = af
	bw = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bx
	ag = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = af
	Fn1127(m, b+832, b+80, b+64)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
N:
	ah = 195
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ah
	bA = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bB
	ai = 4679693561384402944
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ah
	Fn1168(m, b+816, b+48, b+32)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if cp == 0 {
		goto O
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bF
	r = b + 16
	s = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if s < 6 {
		goto p
	}
	if s&2147483519 == 67 {
		goto p
	}
	cA = *(*float64)(unsafe.Add(a, uint32(r)))
	if base.B2i32(s != 7)|base.B2i32(base.I32_trunc_sat_f64_u(cA) != 0) != 0 {
		t = r
		goto P
	}
p:
	t = b
P:
	bG = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bH
Q:
	m.G0 = b + 960
	return
d:
	ap = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = aq
	goto q
a:
	return
s:
	bP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = *(*int64)(unsafe.Add(a, uint32(n+bP)+8))
	if g == 0 {
		A = 0
		*(*int64)(unsafe.Add(a, uint32(b)+776)) = A
		*(*int64)(unsafe.Add(a, uint32(b)+768)) = A
		goto b
	}
	if !(18444492273895866367 < uint64(g)) {
		*(*int64)(unsafe.Add(a, uint32(b)+776)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+768)) = g
		goto b
	}
	if g&4398046511104 != 0 {
		aj = b + 768
		*(*int64)(unsafe.Add(a, uint32(aj)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aj))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto b
e:
	az = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aC
	Fn1004(m, b+768, b+464, b+448)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aE
	goto k
u:
	if K != 1 {
		goto e
	}
	if J != 1 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 1
	cs = *(*float64)(unsafe.Add(a, uint32(b)+944))
	ct = *(*float64)(unsafe.Add(a, uint32(b)+896))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_add(cs, ct)
	goto k
l:
	if base.F64_gt(f, float64(0)) != 0 {
		goto R
	}
	ak = 0
S:
	i = ak
	goto x
R:
	ak = -1
	goto S
f:
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = L
	goto g
m:
	aH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aK
	Fn1121(m, b+768, b+400, b+384)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aM
	goto A
y:
	if h&4398046511104 != 0 {
		al = b + 768
		*(*int64)(unsafe.Add(a, uint32(al)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(al))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto g
h:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a2
	Fn1004(m, b+768, b+304, b+288)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = a4
	goto n
B:
	if U != 1 {
		goto h
	}
	if T != 1 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 1
	cu = *(*float64)(unsafe.Add(a, uint32(b)+944))
	cv = *(*float64)(unsafe.Add(a, uint32(b)+864))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_add(cu, cv)
	goto n
i:
	bb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bc
	goto C
j:
	bk = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bl
	goto D
c:
	by = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bz
	goto N
E:
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = k
	if k != 1 {
		goto o
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+888))
	if bq != 1 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 1
	cy = *(*float64)(unsafe.Add(a, uint32(b)+880))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_add(l, cy)
	goto c
O:
	bI = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bJ
	goto Q
}
func Fn864(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, q, r, s, t, u, v, w, x, y, z, A, B, C, D, E int64
	var g, h, c, i, F, G, H, I, j int64
	var J, b, K, L, k, l, n, N, O, P, Q, R, S, T, U int32
	var d, o, e, p, V float64
	_ = S
	f = 0
	J = m.G0
	b = J - 288
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = f
	q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = r
	Fn2612(m, b+272, b+160, 88008, 1352312)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+280))
	if s == 1 {
		k = b + 272
		goto c
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = u
	Fn1001(m, b+240, b+144)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	k = b + 240
c:
	d = *(*float64)(unsafe.Add(a, uint32(k)))
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto d
	}
	n = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
e:
	if n&9270 == 0 {
		goto f
	}
	v = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = w
	Fn2612(m, b+256, b+128, 87840, 1352384)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l3))) = y
g:
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O != 7 {
		goto h
	}
	V = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(V) == 0 {
		goto b
	}
h:
	z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = C
	Fn865(m, b+240, l1, b+112, b+96)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = E
	Fn2612(m, b+240, b+80, 87808, 1352456)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		g = *(*int64)(unsafe.Add(a, uint32(b)+248))
		*(*int64)(unsafe.Add(a, uint32(b)+264)) = g
		h = *(*int64)(unsafe.Add(a, uint32(b)+240))
		*(*int64)(unsafe.Add(a, uint32(b)+256)) = h
		*(*int64)(unsafe.Add(a, uint32(l3)+8)) = g
		*(*int64)(unsafe.Add(a, uint32(l3))) = h
		goto g
	}
a:
	return
d:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		l = 0
		goto i
	}
	o = float64(4.294967296e+09)
	e = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), o)), d)
	if base.F64_lt(e, float64(0)) != 0 {
		goto j
	}
	p = e
k:
	l = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(p))
i:
	n = l
	goto e
j:
	p = base.F64_add(e, o)
	goto k
b:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l0))) = j
	m.G0 = b + 288
	return
f:
	R = *(*int32)(unsafe.Add(a, _consts[107]))
	S = Fn2579(m, R+590, l1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	i = 2
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	F = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	Fn860(m, b+176, b+64, l1, b+48, b+32, b+16, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn865(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, e2, e3, bl, e4, bm, i, bn, e5, e6, e7, e8, e9, fa, aL, fb int64
	var aM, fc, fd, bo, bp, fe, ff, fg, fh, fi, aN, fj, fk, bq, br, fl int64
	var fm, fn, fo, fp, fq, fr, fs, ft, aO, bs, fu, fv, fw, fx, fy, fz int64
	var fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, x, fM, fN, fO int64
	var fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, bt, bu, f2 int64
	var bv, f3, f4, f5, f6, f7, bw, y, f8, f9, ga, gb, gc, gd, ge, gf int64
	var gg, gh, gi, gj, gk, gl, gm, gn, gp, gq, bx, by, gr, bz, gs, gt int64
	var gu, gv, gw, bA, z, gx, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH int64
	var gI, gJ, gK, gL, gM, gN, gO, bB, bC, gP, bD, gQ, gR, gS, gT, gU int64
	var gV, gW, gX, gY, gZ, g0, g1, g2, aP, bE, g3, g4, bF, bG, bH, g5 int64
	var g6, g7, g8, g9, bI, ha, hb, bJ, hc, hd, bK, bL, he, hf, bM, hg int64
	var hh, bN, hi, hj, bO, bP, hk, hl, hm, bQ, hn, ho, hp, hq, hr, hs int64
	var ht, hu, hv, hw, hx, hy, hz, hA, hB, hC, hD, hE, hF, bR, bS, hG int64
	var hH, bT, hI, hJ, hK, bU, hL, hM, hN, hO, hP, hQ, hR, hS, hT, hU int64
	var hV, aQ, aR, hW, hX, hY, hZ, bV, bW, h0, h1, h2, h3, h4, h5, bX int64
	var bY, h6, h7, bZ, b0, h8, h9, ia, ib, ic, id, ie, ig, b1, b2, ih int64
	var ii, ij, ik, il, im, b3, b4, b5, n, b6, b7, in, io, ip, iq, ir int64
	var is, it, iu, iv, iw, ix, iy, iz, iA, iB, b8, b9, iC, iD, iE, ca int64
	var iF, iG, iH, iI, iJ, iK, iL, iM, iN, iO, iP, iQ, iR, cb, iS, iT int64
	var iU, iV, iW, cc, cd, iX, iY, ce, iZ, i0, i1, cf, i2, i3, i4, cg int64
	var ch, i5, i6, ci, i7, i8, i9, ja, jb, jc, jd, je, jf, jg, jh, cj int64
	var ji, jj, jk, jl, ck, cl, cm, cn, jm, jn, jo, jp, co, cp, jq, jr int64
	var cq, js, jt, ju, jv, jw, jx, jy, cr, jz, jA, jB, cs, jC, jD, jE int64
	var jF, ct, cu, cv, jG, jH, jI, jJ, jK, jL, jM, jN, jO, cw, cx, jP int64
	var jQ, jR, jS, jT, jU, cy, jV, jW, jX, jY, jZ, j0, j1, j2, j3, j4 int64
	var j5, j6, j7, j8, j9, ka, kb, kc, kd, ke, kf, kg, kh, ki, kj, kk int64
	var cz, cA, kl, km, cB, kn, ko, kp, kq, kr, ks, kt, cC, cD, cE, cF int64
	var cG, ku, kv, kw, kx, ky, j, cH, kz, kA, kB, kC, kD, kE, kF, kG int64
	var kH, kI, kJ, kK, kL, kM, kN, kO, kP, kQ, cI, kR, kS, kT, kU, kV int64
	var kW, kX, cJ, cK, kY, kZ, cL, aS, k0, k1, cM, cN, cO, cP, aT, k2 int64
	var k3, k4, k5, k6, cQ, k7, cR, cS, k8, k9, la, lb, lc, ld, le, lf int64
	var lg, lh, cT, li, lj, lk, ll, lm, ln, lo, cU, lp, lq, lr, ls, lt int64
	var lu, lv, lw, lx, ly, lz, lA, lB, lC, lD, lE, cV, lF, lG, lH, cW int64
	var lI, lJ, lK, lL, lM, lN, lO, lP, lQ, lR, lS, lT, lU, lV, lW, cX int64
	var cY, lX, lY, lZ, l4, cZ int64
	var l5, b, l6, l7, l8, l9, ma, mb, aU, al, mc, W, H, md, o, c0 int32
	var c1, me, am, X, I, mf, p, c2, c3, mg, an, mh, mi, e, f, c4 int32
	var mj, c5, mk, c6, c7, ml, mm, mn, aV, mo, aW, mp, h, aX, k, mq int32
	var mr, ms, mt, mu, mv, c8, A, mw, mx, my, c9, mz, mA, mB, mC, da int32
	var B, mD, mE, mF, db, mG, mH, mI, mJ, dc, C, mK, mL, mM, dd, mN int32
	var mO, mP, mQ, mR, mS, mT, de, mU, mV, mW, mX, mY, df, mZ, dg, dh int32
	var aY, ao, m0, m1, m2, m3, ap, m4, m5, aq, di, dj, dk, Y, m6, m7 int32
	var dl, m8, m9, na, aZ, nb, nc, a0, nd, ne, dm, nf, dn, do, a1, ar int32
	var ng, nh, ni, nj, as, nk, nl, at, dp, dq, dr, D, nm, nn, ds, no int32
	var np, nq, nr, ns, dt, d, Z, nt, au, du, nu, dv, dw, nv, nw, nx int32
	var ny, a2, nz, nA, nB, nC, dx, dy, dz, nD, nE, nF, nG, nH, nI, nJ int32
	var nK, nL, nM, nN, nO, nP, nQ, nR, nS, nT, nU, aa, J, nV, q, dA int32
	var dB, nW, av, nX, nY, nZ, ab, K, n0, r, dC, dD, n1, ac, dE, n2 int32
	var n3, n4, dF, dG, dH, n5, aw, n6, n7, n8, dI, dJ, dK, n9, oa, ob int32
	var oc, dL, od, dM, oe, dN, dO, of, og, oh, oi, oj, ad, L, ok, s int32
	var dP, dQ, ol, ae, dR, om, on, oo, op, oq, or, os, ot, dS, ou, dT int32
	var dU, ov, ow, af, ox, oy, oz, dV, dW, dX, oA, t, oB, oC, oD, oE int32
	var oF, oG, oH, oI, oJ, oK, oL, oM, oN, oO, oP, oQ, oR, ag, N, oS int32
	var u, dY, dZ, oT, ah, oU, ai, O, oV, v, d0, d1, oW, ax, oX, oY int32
	var oZ, o0, o1, o2, o3, o4, o5, o6, o7, a3, d2, o8, o9, d3, pa, pb int32
	var pc, pd, pe, pf, pg, ph, pi, d4, pj, d5, d6, a4, ay, pk, pl, pm int32
	var pn, az, po, pp, aA, d7, d8, d9, aj, pq, pr, ea, ps, pt, pu, eb int32
	var pv, ec, ed, a5, aB, pw, px, py, pz, aC, pA, pB, aD, ee, ef, eg int32
	var E, pC, pD, pE, eh, pF, pG, pH, pI, pJ, pK, pL, pM, pN, ei, pO int32
	var ej, ek, a6, aE, pP, pQ, pR, pS, aF, pT, pU, aG, el, em, en, ak int32
	var pV, pW, eo, pX, pY, pZ, ep, p0, eq, er, a7, aH, p1, p2, p3, p4 int32
	var aI, p5, p6, aJ, es, et, eu, F, p7, p8, p9, ev, qa, qb, qc, qd int32
	var qe, qf, qg, qh, l, a8, qi, qj, a9, qk, ql, w, qm, qn, qo, qp int32
	var qq, qr, qs, qt, qu, qv, qw, qx, qy, qz, qA, qB, qC, ew, qD, ex int32
	var ey, qE, qF int32
	var qG, aK, qH, qI, qJ, qK, qL, qM, qN, qO, G, ba, ez, bb, eA, eB float64
	var bc, g, qP, qQ, P, Q, qR, eC, eD, eE, qS, qT, qU, qV, qW, R float64
	var bd, be, qX, eF, eG, S, eH, bf, eI, qY, qZ, q0, q1, q2, q3, q4 float64
	var q5, q6, q7, eJ, T, eK, bg, eL, U, eM, bh, eN, eO, eP, q8, q9 float64
	var ra, rb, eQ, eR, eS, rc, rd, re, rf, V, eT, bi, eU, rg, rh, ri float64
	var rj, rk, rl, rm, rn, ro, rp, eV, eW, eX, eY, eZ, rq, rr, rs, rt float64
	var ru, bj, bk, rv, e0, e1 float64
	_, _, _, _, _ = l8, mc, mq, mr, oY
	c = 0
	l5 = m.G0
	b = l5 - 3952
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = c
	e2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = e3
	Fn2612(m, b+3904, b+2912, 87824, 1350080)
	a = m.M
	l6 = m.ExcPending
	if l6 != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = bl
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = e4
	bm = bl & 4294967295
	if bm != 7 {
		goto H
	}
	qG = *(*float64)(unsafe.Add(a, uint32(b)+3920))
	if base.I32_trunc_sat_f64_u(qG) != 0 {
		goto H
	}
	l7 = *(*int32)(unsafe.Add(a, _consts[107]))
	l8 = Fn2579(m, l7+582, l1)
	a = m.M
	l9 = m.ExcPending
	if l9 != 0 {
		goto a
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = i
	bn = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e8
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bn
	*(*int64)(unsafe.Add(a, uint32(b))) = i
	Fn853(m, b+3936, b+64, l1, b+48, b+32, b+16, b)
	a = m.M
	ma = m.ExcPending
	if ma != 0 {
		goto a
	}
b:
	cZ = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cZ
	*(*int64)(unsafe.Add(a, uint32(l0))) = cZ
	m.G0 = b + 3952
	return
a:
	return
H:
	e9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = fa
	Fn2612(m, b+3936, b+2896, 87784, 1352240)
	a = m.M
	mb = m.ExcPending
	if mb != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = aL
	fb = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = fb
	aK = *(*float64)(unsafe.Add(a, uint32(b)+3904))
	if aL != 1 {
		goto af
	}
	if base.F64_eq(aK, float64(3)) != 0 {
		goto I
	}
	if base.F64_eq(aK, float64(5)) != 0 {
		goto J
	}
	if base.F64_ne(aK, float64(4)) != 0 {
		goto d
	}
ag:
	bj = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+3872)) = bj
	qh = *(*int32)(unsafe.Add(a, _consts[22]))
	l = qh + l1
	bk = *(*float64)(unsafe.Add(a, uint32(l)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[32]))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = 37
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[41]))))
	qi = 2
	*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[41]))) = uint8(qi)
	lT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = lT
	lU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = lU
	lV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = lV
	lW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = lW
	Fn864(m, b+3936, l1, b+1408, b+1392)
	a = m.M
	qj = m.ExcPending
	if qj != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3872)) = bj
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[41]))))
	rv = *(*float64)(unsafe.Add(a, uint32(l)+uint32(_consts[32])))
	*(*float64)(unsafe.Add(a, uint32(b)+3856)) = rv
	cX = 255
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = base.I64_extend_i32_u(a9) & cX
	cY = base.I64_extend_i32_u(a8) & cX
	if 1 < uint32((a9+-1)&255) {
		goto ah
	}
	e0 = *(*float64)(unsafe.Add(a, uint32(b)+3856))
	e1 = float64(0)
	if base.F64_gt(e0, e1)|base.F64_lt(e0, e1) == 1 {
		goto e
	}
f:
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3872)) = bj
	if cY&127 != 67 {
		goto K
	}
	w = base.I32_trunc_sat_f64_u(bk)
	qm = *(*int32)(unsafe.Add(a, _consts[108]))
	if qm != w {
		goto ai
	}
	qn = 0
	*(*int32)(unsafe.Add(a, _consts[109])) = qn
ai:
	qo = *(*int32)(unsafe.Add(a, _consts[110]))
	if qo != w {
		goto aj
	}
	qp = 0
	*(*int32)(unsafe.Add(a, _consts[111])) = qp
aj:
	qq = *(*int32)(unsafe.Add(a, _consts[112]))
	if qq != w {
		goto ak
	}
	qr = 0
	*(*int32)(unsafe.Add(a, _consts[113])) = qr
ak:
	qs = *(*int32)(unsafe.Add(a, _consts[114]))
	if qs != w {
		goto al
	}
	qt = 0
	*(*int32)(unsafe.Add(a, _consts[115])) = qt
al:
	qu = *(*int32)(unsafe.Add(a, _consts[116]))
	if qu != w {
		goto am
	}
	qv = 0
	*(*int32)(unsafe.Add(a, _consts[117])) = qv
am:
	qw = *(*int32)(unsafe.Add(a, _consts[118]))
	if qw != w {
		goto an
	}
	qx = 0
	*(*int32)(unsafe.Add(a, _consts[119])) = qx
an:
	qy = *(*int32)(unsafe.Add(a, _consts[120]))
	if qy != w {
		goto ao
	}
	qz = 0
	*(*int32)(unsafe.Add(a, _consts[121])) = qz
ao:
	qA = *(*int32)(unsafe.Add(a, _consts[122]))
	if qA != w {
		goto K
	}
	qB = 0
	*(*int32)(unsafe.Add(a, _consts[123])) = qB
K:
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = cY
	*(*float64)(unsafe.Add(a, uint32(b)+3856)) = bk
	*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[41]))) = uint8(a8)
	*(*float64)(unsafe.Add(a, uint32(l)+uint32(_consts[32]))) = bk
	if uint32(a8&255) < 3 {
		goto b
	}
g:
	qC = 0
	ew = *(*int32)(unsafe.Add(a, _consts[43]))
	if ew == qC {
		goto L
	}
	if uint32(l1) < uint32(ew) {
		goto ap
	}
	qD = *(*int32)(unsafe.Add(a, _consts[44]))
	ex = int32(uint32(l1) >> 5)
	ey = qD + ex&134217472 + ex&224
	lZ = *(*int64)(unsafe.Add(a, uint32(ey)))
	l4 = *(*int64)(unsafe.Add(a, uint32(ey)+16))
	if lZ&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(l4^-1) == 0 {
		goto L
	}
ap:
	qE = *(*int32)(unsafe.Add(a, _consts[45]))
	qF = 1
	*(*uint8)(unsafe.Add(a, uint32(qE+int32(uint32(l1)>>9)))) = uint8(qF)
L:
	goto b
aq:
	Fn2501(m, 42, 67560)
	a = m.M
	qg = m.ExcPending
	if qg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3872)) = G
	qf = 7
	*(*uint8)(unsafe.Add(a, uint32(f)+3648)) = uint8(qf)
	*(*int64)(unsafe.Add(a, uint32(f)+3640)) = 0
	goto g
h:
	kL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = kL
	kM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = kM
	Fn2612(m, b+3856, b+544, 72688, 1356992)
	a = m.M
	o3 = m.ExcPending
	if o3 != 0 {
		goto a
	}
	kN = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = kN
	kO = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(l2))) = kO
	kP = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = kP
	kQ = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = kQ
	Fn2612(m, b+3936, b+528, 72672, 1357064)
	a = m.M
	o4 = m.ExcPending
	if o4 != 0 {
		goto a
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = cI
	kR = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = kR
	if cI != 1 {
		goto M
	}
	ro = *(*float64)(unsafe.Add(a, uint32(b)+3856))
	if base.F64_ne(ro, float64(9)) != 0 {
		goto M
	}
	kS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = kS
	kT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = kT
	Fn2612(m, b+3936, b+512, 97168, 1357136)
	a = m.M
	o5 = m.ExcPending
	if o5 != 0 {
		goto a
	}
	kU = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = kU
	kV = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = kV
	a3 = b + 3824
ar:
	cL = *(*int64)(unsafe.Add(a, uint32(a3)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = cL
	aS = *(*int64)(unsafe.Add(a, uint32(a3)+8))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = cL
	if base.I32_wrap_i64(aS) == 7 {
		goto as
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = 4607182418800017408
at:
	k0 = *(*int64)(unsafe.Add(a, uint32(b)+3840))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = k0
	k1 = *(*int64)(unsafe.Add(a, uint32(b)+3848))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = k1
	Fn2612(m, b+3936, b+464, 72952, 1357352)
	a = m.M
	o8 = m.ExcPending
	if o8 != 0 {
		goto a
	}
	cM = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cM
	Fn2612(m, b+3936, b+448, 99576, 1357424)
	a = m.M
	o9 = m.ExcPending
	if o9 != 0 {
		goto a
	}
	cO = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cO
	d3 = 0
	pa = Fn2593(m, b+432, d3, d3)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+3856)) = base.F64_convert_i32_s(pa)
au:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = aT
	k2 = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = k2
	if 1 < uint64(aT+-1) {
		goto av
	}
	eW = *(*float64)(unsafe.Add(a, uint32(b)+3856))
	eX = float64(0)
	if base.F64_gt(eW, eX)|base.F64_lt(eW, eX) == 1 {
		goto N
	}
i:
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3856)) = G
	qe = 2
	*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[33]))) = uint8(qe)
	*(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[36]))) = 4607182418800017408
	goto c
J:
	kH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = kH
	kI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = kI
	kJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = kJ
	kK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = kK
	Fn864(m, b+3936, l1, b+1360, b+1344)
	a = m.M
	o2 = m.ExcPending
	if o2 != 0 {
		goto a
	}
	goto b
aw:
	kj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = kj
	kk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = kk
	Fn2612(m, b+3872, b+2848, 87936, 1357784)
	a = m.M
	oR = m.ExcPending
	if oR != 0 {
		goto a
	}
	cz = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = cz
	cA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = cz
	kl = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = kl
	km = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = km
	ag = b + 2832
	N = b + 2816
	oS = m.G0
	u = oS - 32
	m.G0 = u
	cB = *(*int64)(unsafe.Add(a, uint32(ag)+8))
	if cB != 1 {
		goto ax
	}
	kn = *(*int64)(unsafe.Add(a, uint32(N)+8))
	rg = *(*float64)(unsafe.Add(a, uint32(ag)))
	rh = *(*float64)(unsafe.Add(a, uint32(N)))
	ah = base.B2i32(kn == 1) & base.F64_eq(rg, rh)
j:
	m.G0 = u + 32
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+3856)) = base.F64_convert_i32_s(ah)
	if ah == 0 {
		goto b
	}
	ks = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = ks
	kt = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = kt
	Fn2612(m, b+3936, b+2800, 87936, 1357856)
	a = m.M
	oU = m.ExcPending
	if oU != 0 {
		goto a
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = cD
	cE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = cE
	cF = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = cC
	ai = b + 2784
	O = b + 2768
	oV = m.G0
	v = oV - 32
	m.G0 = v
	cG = *(*int64)(unsafe.Add(a, uint32(ai)+8))
	if cG != 1 {
		goto ay
	}
	ku = *(*int64)(unsafe.Add(a, uint32(O)+8))
	rk = *(*float64)(unsafe.Add(a, uint32(ai)))
	rl = *(*float64)(unsafe.Add(a, uint32(O)))
	ax = base.B2i32(ku == 1) & base.F64_eq(rk, rl)
k:
	m.G0 = v + 32
	if ax != 0 {
		goto az
	}
	oX = *(*int32)(unsafe.Add(a, _consts[107]))
	oY = Fn2579(m, oX+582, l1)
	a = m.M
	oZ = m.ExcPending
	if oZ != 0 {
		goto a
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = j
	cH = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = j
	kz = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = kz
	kA = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = kA
	kB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = kB
	kC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = kC
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = j
	Fn853(m, b+3824, b+2720, l1, b+2704, b+2688, b+2672, b+2656)
	a = m.M
	o0 = m.ExcPending
	if o0 != 0 {
		goto a
	}
	goto b
aA:
	R = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+3872)) = R
	ns = 0
	dt = *(*int32)(unsafe.Add(a, _consts[22]))
	d = dt + l1
	bd = *(*float64)(unsafe.Add(a, uint32(d)+3640))
	*(*int64)(unsafe.Add(a, uint32(d)+3640)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = 37
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3648)))
	nt = 7
	*(*uint8)(unsafe.Add(a, uint32(d)+3648)) = uint8(nt)
	be = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[32])))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[41]))))
	du = *(*int32)(unsafe.Add(a, _consts[43]))
	if du == ns {
		goto O
	}
	if uint32(l1) < uint32(du) {
		goto aB
	}
	nu = *(*int32)(unsafe.Add(a, _consts[44]))
	dv = int32(uint32(l1) >> 5)
	dw = nu + dv&134217472 + dv&224
	hy = *(*int64)(unsafe.Add(a, uint32(dw)))
	hz = *(*int64)(unsafe.Add(a, uint32(dw)+16))
	if hy&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(hz^-1) == 0 {
		goto O
	}
aB:
	nv = *(*int32)(unsafe.Add(a, _consts[45]))
	nw = 1
	*(*uint8)(unsafe.Add(a, uint32(nv+int32(uint32(l1)>>9)))) = uint8(nw)
O:
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3872)) = R
	nx = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[41]))) = uint8(nx)
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[32]))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = base.I64_extend_i32_u(Z) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3776)) = bd
	hA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = hD
	Fn864(m, b+3936, l1, b+2608, b+2592)
	a = m.M
	ny = m.ExcPending
	if ny != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3872)) = R
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[41]))))
	qX = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[32])))
	*(*float64)(unsafe.Add(a, uint32(b)+3856)) = qX
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = base.I64_extend_i32_u(a2) & 255
	if 1 < uint32((a2+-1)&255) {
		goto aC
	}
	eF = *(*float64)(unsafe.Add(a, uint32(b)+3856))
	eG = float64(0)
	if base.F64_gt(eF, eG)|base.F64_lt(eF, eG) == 1 {
		goto P
	}
l:
	hQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = hR
	Fn2612(m, b+3872, b+2480, 87976, 1358000)
	a = m.M
	nE = m.ExcPending
	if nE != 0 {
		goto a
	}
	hS = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = hV
	Fn2612(m, b+3936, b+2464, 87856, 1358072)
	a = m.M
	nF = m.ExcPending
	if nF != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = aQ
	hW = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = hX
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = aQ
	Fn785(m, l3, l1, b+2448, b+2432)
	a = m.M
	nG = m.ExcPending
	if nG != 0 {
		goto a
	}
	hY = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = hZ
	Fn2612(m, b+3936, b+2416, 87976, 1358144)
	a = m.M
	nH = m.ExcPending
	if nH != 0 {
		goto a
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = bV
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = h1
	Fn785(m, b+3936, l1, b+2400, b+2384)
	a = m.M
	nI = m.ExcPending
	if nI != 0 {
		goto a
	}
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = h5
	Fn2612(m, b+3936, b+2368, 30496, 1358216)
	a = m.M
	nJ = m.ExcPending
	if nJ != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = bX
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = h7
	Fn2612(m, b+3936, b+2352, 98528, 1358288)
	a = m.M
	nK = m.ExcPending
	if nK != 0 {
		goto a
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = b0
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = h9
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = bZ
	Fn849(m, b+3520, l1, b+2336, b+2320)
	a = m.M
	nL = m.ExcPending
	if nL != 0 {
		goto a
	}
	ia = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = ib
	nM = Fn2593(m, b+2304, 98440, 4)
	a = m.M
	if nM == 0 {
		goto aD
	}
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l3))) = 0
	aw = l3
Q:
	i5 = *(*int64)(unsafe.Add(a, uint32(aw)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(aw)))
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = i6
	ci = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if ci != 9 {
		goto aE
	}
	i7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = i8
	Fn1099(m, b+3936, b+1888)
	a = m.M
	n6 = m.ExcPending
	if n6 != 0 {
		goto a
	}
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = ja
aF:
	jf = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	if jf == 1 {
		dI = b + 3872
		goto aG
	}
	jg = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = jh
	Fn1001(m, b+3936, b+1872)
	a = m.M
	n8 = m.ExcPending
	if n8 != 0 {
		goto a
	}
	dI = b + 3936
aG:
	U = *(*float64)(unsafe.Add(a, uint32(dI)))
	if base.F64_lt(base.F64_abs(U), float64(9.223372036854776e+18)) == 0 {
		goto aH
	}
	dK = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(U))
aI:
	if dK&4 == 0 {
		goto m
	}
	cj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(cj+-1) {
		goto aJ
	}
	eO = *(*float64)(unsafe.Add(a, uint32(l3)))
	eP = float64(0)
	if base.F64_gt(eO, eP)|base.F64_lt(eO, eP) == 1 {
		goto R
	}
m:
	co = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = co
	cp = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = co
	jq = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = jr
	ad = b + 1776
	L = b + 1760
	ok = m.G0
	s = ok - 32
	m.G0 = s
	cq = *(*int64)(unsafe.Add(a, uint32(ad)+8))
	if cq != 1 {
		goto aK
	}
	js = *(*int64)(unsafe.Add(a, uint32(L)+8))
	q8 = *(*float64)(unsafe.Add(a, uint32(ad)))
	q9 = *(*float64)(unsafe.Add(a, uint32(L)))
	ae = base.B2i32(js == 1) & base.F64_eq(q8, q9)
n:
	m.G0 = s + 32
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = 2
	if ae != 0 {
		goto aL
	}
	eQ = float64(1)
aM:
	*(*float64)(unsafe.Add(a, uint32(b)+3840)) = eQ
	dR = b + 3840
	if ae != 0 {
		af = dR
		goto o
	}
	jx = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = jy
	Fn2612(m, b+3936, b+1744, 68512, 1358864)
	a = m.M
	om = m.ExcPending
	if om != 0 {
		goto a
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = cr
	jz = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = jz
	if base.I32_wrap_i64(cr) != 6 {
		goto aN
	}
	jA = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = jA
	jB = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = jB
	Fn1507(m, b+2928, b+1648)
	a = m.M
	cs = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	if 1 < uint64(cs+-1) {
		goto aO
	}
	eR = *(*float64)(unsafe.Add(a, uint32(b)+2928))
	eS = float64(0)
	if base.F64_gt(eR, eS)|base.F64_lt(eR, eS) == 1 {
		goto S
	}
T:
	cy = int64(*(*uint8)(unsafe.Add(a, uint32(d)+3648)))
	rf = *(*float64)(unsafe.Add(a, uint32(d)+3640))
	*(*float64)(unsafe.Add(a, uint32(b)+3744)) = rf
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = cy
	jV = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = jV
	jW = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = jW
	jX = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = jX
	jY = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = jY
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = cy
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = jZ
	Fn1565(m, b+3936, b+1536, b+1520, b+1504)
	a = m.M
	os = m.ExcPending
	if os != 0 {
		goto a
	}
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = j0
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = j1
U:
	*(*uint8)(unsafe.Add(a, uint32(d)+3648)) = uint8(Z)
	*(*float64)(unsafe.Add(a, uint32(d)+3640)) = bd
	if uint32(Z&255) < 3 {
		goto p
	}
	ot = 0
	dS = *(*int32)(unsafe.Add(a, _consts[43]))
	if dS == ot {
		goto p
	}
	if uint32(l1) < uint32(dS) {
		goto aP
	}
	ou = *(*int32)(unsafe.Add(a, _consts[44]))
	dT = int32(uint32(l1) >> 5)
	dU = ou + dT&134217472 + dT&224
	j2 = *(*int64)(unsafe.Add(a, uint32(dU)))
	j3 = *(*int64)(unsafe.Add(a, uint32(dU)+16))
	if j2&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(j3^-1) == 0 {
		goto p
	}
aP:
	ov = *(*int32)(unsafe.Add(a, _consts[45]))
	ow = 1
	*(*uint8)(unsafe.Add(a, uint32(ov+int32(uint32(l1)>>9)))) = uint8(ow)
p:
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = j4
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = j5
	af = dR
o:
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3872)) = R
	j6 = *(*int64)(unsafe.Add(a, uint32(af)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = j6
	j7 = *(*int64)(unsafe.Add(a, uint32(af)))
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = j7
	if ci != 9 {
		goto aQ
	}
	j8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = j8
	j9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = j9
	Fn1099(m, b+3936, b+1472)
	a = m.M
	ox = m.ExcPending
	if ox != 0 {
		goto a
	}
	ka = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = kb
aR:
	kg = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	if kg == 1 {
		dV = b + 3856
		goto aS
	}
	kh = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = kh
	ki = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = ki
	Fn1001(m, b+3936, b+1456)
	a = m.M
	oz = m.ExcPending
	if oz != 0 {
		goto a
	}
	dV = b + 3936
aS:
	V = *(*float64)(unsafe.Add(a, uint32(dV)))
	if base.F64_lt(base.F64_abs(V), float64(9.223372036854776e+18)) == 0 {
		goto aT
	}
	dX = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(V))
aU:
	if dX&32 == 0 {
		goto aV
	}
	oA = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[41]))) = uint8(oA)
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[32]))) = 4607182418800017408
	goto b
I:
	G = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+3872)) = G
	*(*float64)(unsafe.Add(a, uint32(b)+3856)) = G
	mi = 0
	e = *(*int32)(unsafe.Add(a, _consts[22]))
	f = e + l1
	aO = 0
	*(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[32]))) = aO
	*(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[36]))) = aO
	bs = 37
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = bs
	c4 = 2
	*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[41]))) = uint8(c4)
	*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[33]))) = uint8(c4)
	mj = 7
	*(*uint8)(unsafe.Add(a, uint32(f)+3648)) = uint8(mj)
	*(*int64)(unsafe.Add(a, uint32(f)+3640)) = aO
	c5 = *(*int32)(unsafe.Add(a, _consts[43]))
	if c5 == mi {
		goto V
	}
	if uint32(l1) < uint32(c5) {
		goto aW
	}
	mk = *(*int32)(unsafe.Add(a, _consts[44]))
	c6 = int32(uint32(l1) >> 5)
	c7 = mk + c6&134217472 + c6&224
	fu = *(*int64)(unsafe.Add(a, uint32(c7)))
	fv = *(*int64)(unsafe.Add(a, uint32(c7)+16))
	if fu&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(fv^-1) == 0 {
		goto V
	}
aW:
	ml = *(*int32)(unsafe.Add(a, _consts[45]))
	mm = 1
	*(*uint8)(unsafe.Add(a, uint32(ml+int32(uint32(l1)>>9)))) = uint8(mm)
V:
	fw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = fz
	Fn864(m, b+3936, l1, b+1328, b+1312)
	a = m.M
	mn = m.ExcPending
	if mn != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3872)) = G
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[41]))))
	ba = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[32])))
	*(*float64)(unsafe.Add(a, uint32(b)+3936)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = base.I64_extend_i32_u(aV) & 255
	if 1 < uint32((aV+-1)&255) {
		goto aX
	}
	ez = float64(0)
	if base.F64_gt(ba, ez)|base.F64_lt(ba, ez) != 1 {
		goto q
	}
	goto c
d:
	aM = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = aM
	fc = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = fd
	bo = 4626885667169763328
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = aM
	W = b + 2880
	H = b + 2864
	md = m.G0
	o = md - 32
	m.G0 = o
	bp = *(*int64)(unsafe.Add(a, uint32(W)+8))
	if bp != aM {
		goto aY
	}
	fe = *(*int64)(unsafe.Add(a, uint32(H)+8))
	qH = *(*float64)(unsafe.Add(a, uint32(W)))
	qI = *(*float64)(unsafe.Add(a, uint32(H)))
	am = base.B2i32(fe == 1) & base.F64_eq(qH, qI)
r:
	m.G0 = o + 32
	if am != 0 {
		goto aw
	}
	aN = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = aN
	fj = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = fk
	bq = 4629137466983448576
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = aN
	X = b + 2640
	I = b + 2624
	mf = m.G0
	p = mf - 32
	m.G0 = p
	br = *(*int64)(unsafe.Add(a, uint32(X)+8))
	if br != aN {
		goto aZ
	}
	fl = *(*int64)(unsafe.Add(a, uint32(I)+8))
	qL = *(*float64)(unsafe.Add(a, uint32(X)))
	qM = *(*float64)(unsafe.Add(a, uint32(I)))
	an = base.B2i32(fl == 1) & base.F64_eq(qL, qM)
s:
	m.G0 = p + 32
	if an != 0 {
		goto aA
	}
	fq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = ft
	Fn864(m, b+3936, l1, b+1440, b+1424)
	a = m.M
	mh = m.ExcPending
	if mh != 0 {
		goto a
	}
	goto b
af:
	aU = base.I32_trunc_sat_f64_u(aK)
	al = base.I32_wrap_i64(aL)
	mc = base.B2i32(al != 1)
	if al != 1 {
		goto a0
	}
	if aU == 3 {
		goto I
	}
a0:
	if al != 1 {
		goto a1
	}
	if aU == 5 {
		goto J
	}
a1:
	if al != 1 {
		goto d
	}
	if aU == 4 {
		goto ag
	}
	goto d
aY:
	c0 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	c1 = base.I32_wrap_i64(bp)
	if c1&-129 != 67 {
		goto a2
	}
	if c0&-129 == 67 {
		ff = *(*int64)(unsafe.Add(a, uint32(W)+8))
		*(*int64)(unsafe.Add(a, uint32(o)+24)) = ff
		fg = *(*int64)(unsafe.Add(a, uint32(W)))
		*(*int64)(unsafe.Add(a, uint32(o)+16)) = fg
		fh = *(*int64)(unsafe.Add(a, uint32(H)))
		*(*int64)(unsafe.Add(a, uint32(o))) = fh
		fi = *(*int64)(unsafe.Add(a, uint32(H)+8))
		*(*int64)(unsafe.Add(a, uint32(o)+8)) = fi
		me = Fn2594(m, o+16, o)
		a = m.M
		am = me
		goto r
	}
a2:
	if c1 != c0 {
		am = 0
		goto r
	}
	qJ = *(*float64)(unsafe.Add(a, uint32(W)))
	qK = *(*float64)(unsafe.Add(a, uint32(H)))
	am = base.B2i32(base.I32_trunc_sat_f64_u(qJ) == base.I32_trunc_sat_f64_u(qK))
	goto r
aZ:
	c2 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	c3 = base.I32_wrap_i64(br)
	if c3&-129 != 67 {
		goto a3
	}
	if c2&-129 == 67 {
		fm = *(*int64)(unsafe.Add(a, uint32(X)+8))
		*(*int64)(unsafe.Add(a, uint32(p)+24)) = fm
		fn = *(*int64)(unsafe.Add(a, uint32(X)))
		*(*int64)(unsafe.Add(a, uint32(p)+16)) = fn
		fo = *(*int64)(unsafe.Add(a, uint32(I)))
		*(*int64)(unsafe.Add(a, uint32(p))) = fo
		fp = *(*int64)(unsafe.Add(a, uint32(I)+8))
		*(*int64)(unsafe.Add(a, uint32(p)+8)) = fp
		mg = Fn2594(m, p+16, p)
		a = m.M
		an = mg
		goto s
	}
a3:
	if c3 != c2 {
		an = 0
		goto s
	}
	qN = *(*float64)(unsafe.Add(a, uint32(X)))
	qO = *(*float64)(unsafe.Add(a, uint32(I)))
	an = base.B2i32(base.I32_trunc_sat_f64_u(qN) == base.I32_trunc_sat_f64_u(qO))
	goto s
q:
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3856)) = G
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[19]))))
	bb = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[16])))
	*(*float64)(unsafe.Add(a, uint32(b)+3936)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = base.I64_extend_i32_u(aW) & 255
	if 1 < uint32((aW+-1)&255) {
		goto a4
	}
	eA = float64(0)
	if base.F64_gt(bb, eA)|base.F64_lt(bb, eA) != 1 {
		goto t
	}
	goto c
aX:
	if aV&255 == 0 {
		goto q
	}
	fA = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = fB
	mo = Fn2487(m, b+1296)
	a = m.M
	if mo != 0 {
		goto c
	}
	goto q
t:
	*(*float64)(unsafe.Add(a, uint32(b)+3856)) = G
	eB = *(*float64)(unsafe.Add(a, uint32(f)+3640))
	*(*float64)(unsafe.Add(a, uint32(l2))) = eB
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = 37
	h = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3648)))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = base.I64_extend_i32_u(h)
	aX = base.I32_trunc_sat_f64_u(eB)
	if h != 7 {
		goto a5
	}
	if aX == 0 {
		goto h
	}
a5:
	k = e + aX
	bc = base.F64_convert_i32_u(aX)
	mq = base.B2i32(h != 72)
	mr = base.B2i32(h&127 != 67)
	g = float64(0)
a6:
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3856)) = g
	if h != 72 {
		goto a7
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = 1
	ms = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*float64)(unsafe.Add(a, uint32(b)+3840)) = base.F64_convert_i32_u(ms)
a8:
	fG = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	if fG != 1 {
		goto W
	}
	fH = *(*int64)(unsafe.Add(a, uint32(b)+3848))
	if fH != 1 {
		goto W
	}
	qP = *(*float64)(unsafe.Add(a, uint32(b)+3856))
	qQ = *(*float64)(unsafe.Add(a, uint32(b)+3840))
	if base.F64_lt(qP, qQ) != 0 {
		goto X
	}
	goto h
a4:
	if aW&255 == 0 {
		goto t
	}
	fC = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = fD
	mp = Fn2487(m, b+1280)
	a = m.M
	if mp != 0 {
		goto c
	}
	goto t
a7:
	fE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = fF
	Fn1690(m, b+3840, b+1264)
	a = m.M
	mt = m.ExcPending
	if mt != 0 {
		goto a
	}
	goto a8
X:
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3824)) = g
	if h != 72 {
		goto a9
	}
	if base.F64_gt(g, float64(-1)) == 0 {
		goto Y
	}
	if base.F64_lt(g, float64(4.294967296e+09)) == 0 {
		goto Y
	}
	A = base.I32_trunc_sat_f64_u(g)
ba:
	if 2147483646 < uint32(A) {
		goto Z
	}
	if base.F64_ne(g, base.F64_convert_i32_u(A)) != 0 {
		goto Z
	}
	mw = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(mw) <= uint32(A) {
		goto u
	}
	mx = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(mx) <= uint32(A) {
		goto u
	}
	my = *(*int32)(unsafe.Add(a, uint32(k)+4))
	x = *(*int64)(unsafe.Add(a, uint32(e+my+A<<3)))
	if x == 0 {
		goto u
	}
	if 18444492273895866367 < uint64(x) {
		goto bb
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = x
v:
	bu = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = bu
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = f2
	if base.I32_wrap_i64(bu) != 0 {
		goto bc
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3408)) = bc
	bv = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bv
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = f3
	Fn1583(m, b+3792, b+1120, A)
	a = m.M
	mC = m.ExcPending
	if mC != 0 {
		goto a
	}
bc:
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = f5
w:
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = f7
	bw = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = bw
	*(*float64)(unsafe.Add(a, uint32(b)+3824)) = g
	P = base.F64_add(g, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+3808)) = P
	if h != 72 {
		goto bd
	}
	if base.F64_gt(P, float64(-1)) == 0 {
		goto aa
	}
	if base.F64_lt(P, float64(4.294967296e+09)) == 0 {
		goto aa
	}
	B = base.I32_trunc_sat_f64_u(P)
be:
	if 2147483646 < uint32(B) {
		goto ab
	}
	if base.F64_ne(P, base.F64_convert_i32_u(B)) != 0 {
		goto ab
	}
	mD = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(mD) <= uint32(B) {
		goto x
	}
	mE = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(mE) <= uint32(B) {
		goto x
	}
	mF = *(*int32)(unsafe.Add(a, uint32(k)+4))
	y = *(*int64)(unsafe.Add(a, uint32(e+mF+B<<3)))
	if y == 0 {
		goto x
	}
	if 18444492273895866367 < uint64(y) {
		goto bf
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = y
y:
	by = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = by
	gr = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = gr
	if base.I32_wrap_i64(by) != 0 {
		goto bg
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3392)) = bc
	bz = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bz
	gs = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = gs
	Fn1583(m, b+3760, b+1008, B)
	a = m.M
	mJ = m.ExcPending
	if mJ != 0 {
		goto a
	}
bg:
	gt = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = gu
z:
	gv = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = gw
	bA = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = bA
	*(*float64)(unsafe.Add(a, uint32(b)+3824)) = g
	Q = base.F64_add(g, float64(2))
	*(*float64)(unsafe.Add(a, uint32(b)+3808)) = Q
	if h != 72 {
		goto bh
	}
	if base.F64_gt(Q, float64(-1)) == 0 {
		goto ac
	}
	if base.F64_lt(Q, float64(4.294967296e+09)) == 0 {
		goto ac
	}
	C = base.I32_trunc_sat_f64_u(Q)
bi:
	if 2147483646 < uint32(C) {
		goto ad
	}
	if base.F64_ne(Q, base.F64_convert_i32_u(C)) != 0 {
		goto ad
	}
	mK = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(mK) <= uint32(C) {
		goto A
	}
	mL = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(mL) <= uint32(C) {
		goto A
	}
	mM = *(*int32)(unsafe.Add(a, uint32(k)+4))
	z = *(*int64)(unsafe.Add(a, uint32(e+mM+C<<3)))
	if z == 0 {
		goto A
	}
	if 18444492273895866367 < uint64(z) {
		goto bj
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = z
B:
	bC = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = bC
	gP = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = gP
	if base.I32_wrap_i64(bC) != 0 {
		goto bk
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = bc
	bD = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bD
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = gQ
	Fn1583(m, b+3936, b+896, C)
	a = m.M
	mQ = m.ExcPending
	if mQ != 0 {
		goto a
	}
	gR = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = gS
bk:
	gT = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = gU
C:
	gV = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = gY
	Fn333(m, b+3936, b+880, b+864)
	a = m.M
	mR = m.ExcPending
	if mR != 0 {
		goto a
	}
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = g0
	Fn2612(m, b+3824, b+848, 94816, 1356776)
	a = m.M
	mS = m.ExcPending
	if mS != 0 {
		goto a
	}
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = g2
	Fn2612(m, b+3936, b+832, 97168, 1356848)
	a = m.M
	mT = m.ExcPending
	if mT != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = aP
	bE = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = bE
	if base.I32_wrap_i64(aP) == 7 {
		goto bl
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = 4607182418800017408
bm:
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = g4
	Fn2612(m, b+3936, b+816, 103032, 1356920)
	a = m.M
	mU = m.ExcPending
	if mU != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = bF
	mV = Fn2581(m, 108608)
	a = m.M
	mW = m.ExcPending
	if mW != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = 72
	eD = base.F64_convert_i32_u(mV)
	*(*float64)(unsafe.Add(a, uint32(b)+3744)) = eD
	mX = Fn2581(m, 108640)
	a = m.M
	mY = m.ExcPending
	if mY != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = 72
	eE = base.F64_convert_i32_u(mX)
	*(*float64)(unsafe.Add(a, uint32(b)+3728)) = eE
	df = b + 3712
	mZ = 2
	dg = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	dh = int32(*(*uint16)(unsafe.Add(a, uint32(dg<<1)+uint32(_consts[24]))))
	aY = dg * 12
	ao = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[25])))
	m0 = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[26])))
	if uint32(m0) <= uint32(ao) {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[25]))) = ao + dh
	m1 = *(*int32)(unsafe.Add(a, _consts[27]))
	m2 = 7
	*(*uint8)(unsafe.Add(a, uint32(m1+int32(uint32(ao)>>4)))) = uint8(m2)
	ap = ao
bo:
	*(*int64)(unsafe.Add(a, uint32(df)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(df))) = base.F64_convert_i32_u(ap)
	m4 = 0
	m5 = *(*int32)(unsafe.Add(a, _consts[22]))
	aq = m5 + ap
	*(*uint16)(unsafe.Add(a, uint32(aq)+2)) = uint16(mZ)
	*(*uint16)(unsafe.Add(a, uint32(aq))) = uint16(m4)
	*(*int64)(unsafe.Add(a, uint32(aq)+4)) = 65536
	di = ap + 16
	dj = 2147483647
	if uint32(di) < uint32(dj) {
		goto bp
	}
	dk = dj
bq:
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = dk
	qS = *(*float64)(unsafe.Add(a, uint32(b)+3712))
	Y = e + base.I32_trunc_sat_f64_u(qS)
	m6 = 18504
	*(*uint16)(unsafe.Add(a, uint32(Y)+16)) = uint16(m6)
	*(*float64)(unsafe.Add(a, uint32(Y)+32)) = eE
	*(*float64)(unsafe.Add(a, uint32(Y)+24)) = eD
	m7 = 2
	*(*uint16)(unsafe.Add(a, uint32(Y))) = uint16(m7)
	dl = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[144])))
	if dl != 0 {
		goto br
	}
	m8 = Fn2581(m, 108688)
	a = m.M
	m9 = m.ExcPending
	if m9 != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3360)) = base.F64_convert_i32_u(m8)
	bH = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bH
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = g7
	Fn1456(m, b+3936, b+800, 1070432, b+784)
	a = m.M
	na = m.ExcPending
	if na != 0 {
		goto a
	}
bs:
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = g9
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+3784))
	if aZ < 6 {
		goto D
	}
	qT = *(*float64)(unsafe.Add(a, uint32(b)+3776))
	if base.B2i32(aZ == 7)&base.B2i32(base.I32_trunc_sat_f64_u(qT) == 0) != 0 {
		goto D
	}
	if aZ|128 == 195 {
		goto D
	}
	bI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = bI
	ha = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = hb
	bJ = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bI
	Fn1127(m, b+3680, b+768, b+752)
	a = m.M
	nb = m.ExcPending
	if nb != 0 {
		goto a
	}
bt:
	bK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = bK
	bL = 4682208694232940544
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bK
	he = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = hf
	Fn1168(m, b+3664, b+736, b+720)
	a = m.M
	nc = m.ExcPending
	if nc != 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+3672))
	if a0 < 6 {
		goto E
	}
	qU = *(*float64)(unsafe.Add(a, uint32(b)+3664))
	if base.B2i32(a0 == 7)&base.B2i32(base.I32_trunc_sat_f64_u(qU) == 0) != 0 {
		goto E
	}
	if a0|128 == 195 {
		goto E
	}
	bM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = bM
	hg = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = hh
	bN = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bM
	Fn1127(m, b+3648, b+704, b+688)
	a = m.M
	nd = m.ExcPending
	if nd != 0 {
		goto a
	}
bu:
	bO = 4662351514235305984
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = bO
	bP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = bP
	hk = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = hl
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bP
	Fn1168(m, b+3936, b+672, b+656)
	a = m.M
	ne = m.ExcPending
	if ne != 0 {
		goto a
	}
	qV = *(*float64)(unsafe.Add(a, uint32(b)+3936))
	hm = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	dm = b + 3632
	nf = 3
	dn = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	do = int32(*(*uint16)(unsafe.Add(a, uint32(dn<<1)+uint32(_consts[24]))))
	a1 = dn * 12
	ar = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[25])))
	ng = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[26])))
	if uint32(ng) <= uint32(ar) {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[25]))) = ar + do
	nh = *(*int32)(unsafe.Add(a, _consts[27]))
	ni = 7
	*(*uint8)(unsafe.Add(a, uint32(nh+int32(uint32(ar)>>4)))) = uint8(ni)
	as = ar
bw:
	*(*int64)(unsafe.Add(a, uint32(dm)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(dm))) = base.F64_convert_i32_u(as)
	nk = 0
	nl = *(*int32)(unsafe.Add(a, _consts[22]))
	at = nl + as
	*(*uint16)(unsafe.Add(a, uint32(at)+2)) = uint16(nf)
	*(*uint16)(unsafe.Add(a, uint32(at))) = uint16(nk)
	*(*int64)(unsafe.Add(a, uint32(at)+4)) = 65536
	dp = as + 16
	dq = 2147483647
	if uint32(dp) < uint32(dq) {
		goto bx
	}
	dr = dq
by:
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = dr
	qW = *(*float64)(unsafe.Add(a, uint32(b)+3632))
	D = e + base.I32_trunc_sat_f64_u(qW)
	nm = 49921
	*(*uint16)(unsafe.Add(a, uint32(D)+16)) = uint16(nm)
	*(*uint8)(unsafe.Add(a, uint32(D)+18)) = uint8(hm)
	*(*int64)(unsafe.Add(a, uint32(D)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(D)+32)) = 4682207594721312768
	*(*float64)(unsafe.Add(a, uint32(D)+40)) = qV
	nn = 3
	*(*uint16)(unsafe.Add(a, uint32(D))) = uint16(nn)
	ds = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[145])))
	if ds != 0 {
		goto bz
	}
	no = Fn2581(m, 108776)
	a = m.M
	np = m.ExcPending
	if np != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3280)) = base.F64_convert_i32_u(no)
	bQ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bQ
	hn = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = hp
	Fn1456(m, b+3936, b+640, 1070504, b+624)
	a = m.M
	nq = m.ExcPending
	if nq != 0 {
		goto a
	}
bA:
	hq = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = hx
	Fn1689(m, b+3936, b+608, b+592, b+576, b+560)
	a = m.M
	nr = m.ExcPending
	if nr != 0 {
		goto a
	}
bB:
	g = base.F64_add(g, float64(3))
	goto a6
W:
	fI = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+3840))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+3848))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = fL
	mu = Fn2606(m, b+1248, b+1232)
	a = m.M
	mv = m.ExcPending
	if mv != 0 {
		goto a
	}
	if mu != -1 {
		goto h
	}
	goto X
u:
	bt = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = bt
	goto v
a9:
	if h&127 != 67 {
		goto bC
	}
	fQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = fT
	Fn1086(m, b+3936, b+1184, b+1168)
	a = m.M
	mA = m.ExcPending
	if mA != 0 {
		goto a
	}
	fU = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = fV
	goto w
Y:
	if base.F64_gt(g, float64(0)) != 0 {
		goto bD
	}
	c8 = 0
bE:
	A = c8
	goto ba
bD:
	c8 = -1
	goto bE
Z:
	fM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = fP
	Fn1683(m, b+3808, b+1152, b+1136)
	a = m.M
	mz = m.ExcPending
	if mz != 0 {
		goto a
	}
	goto w
bb:
	if x&4398046511104 != 0 {
		c9 = b + 3936
		*(*int64)(unsafe.Add(a, uint32(c9)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(c9))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(x)), float64(2.251799813685248e+15))
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = int64(uint64(x)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3936)) = base.F64_convert_i32_u(base.I32_wrap_i64(x))
	goto v
bC:
	fW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = fZ
	Fn1683(m, b+3936, b+1216, b+1200)
	a = m.M
	mB = m.ExcPending
	if mB != 0 {
		goto a
	}
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = f1
	goto w
x:
	bx = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = bx
	goto y
bd:
	if h&127 != 67 {
		goto bF
	}
	ge = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = gh
	Fn1086(m, b+3936, b+1072, b+1056)
	a = m.M
	mH = m.ExcPending
	if mH != 0 {
		goto a
	}
	gi = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = gj
	goto z
aa:
	if base.F64_gt(P, float64(0)) != 0 {
		goto bG
	}
	da = 0
bH:
	B = da
	goto be
bG:
	da = -1
	goto bH
ab:
	f8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = gb
	Fn1683(m, b+3936, b+1040, b+1024)
	a = m.M
	mG = m.ExcPending
	if mG != 0 {
		goto a
	}
	gc = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = gd
	goto z
bf:
	if y&4398046511104 != 0 {
		db = b + 3936
		*(*int64)(unsafe.Add(a, uint32(db)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(db))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(y)), float64(2.251799813685248e+15))
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = int64(uint64(y)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3936)) = base.F64_convert_i32_u(base.I32_wrap_i64(y))
	goto y
bF:
	gk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = gn
	Fn1683(m, b+3936, b+1104, b+1088)
	a = m.M
	mI = m.ExcPending
	if mI != 0 {
		goto a
	}
	gp = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = gq
	goto z
A:
	bB = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = bB
	goto B
bh:
	if h&127 != 67 {
		goto bI
	}
	gD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = gG
	Fn1086(m, b+3936, b+960, b+944)
	a = m.M
	mO = m.ExcPending
	if mO != 0 {
		goto a
	}
	gH = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = gI
	goto C
ac:
	if base.F64_gt(Q, float64(0)) != 0 {
		goto bJ
	}
	dc = 0
bK:
	C = dc
	goto bi
bJ:
	dc = -1
	goto bK
ad:
	gx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = gA
	Fn1683(m, b+3936, b+928, b+912)
	a = m.M
	mN = m.ExcPending
	if mN != 0 {
		goto a
	}
	gB = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = gC
	goto C
bj:
	if z&4398046511104 != 0 {
		dd = b + 3936
		*(*int64)(unsafe.Add(a, uint32(dd)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(dd))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(z)), float64(2.251799813685248e+15))
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = int64(uint64(z)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3936)) = base.F64_convert_i32_u(base.I32_wrap_i64(z))
	goto B
bI:
	gJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = gM
	Fn1683(m, b+3936, b+992, b+976)
	a = m.M
	mP = m.ExcPending
	if mP != 0 {
		goto a
	}
	gN = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = gO
	goto C
bl:
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = 2
	qR = *(*float64)(unsafe.Add(a, uint32(b)+3920))
	de = base.I32_trunc_sat_f64_u(qR)
	if de != 0 {
		goto bL
	}
	eC = float64(0)
bM:
	*(*float64)(unsafe.Add(a, uint32(b)+3824)) = eC
	if de == 0 {
		goto bB
	}
	goto bm
bL:
	eC = float64(1)
	goto bM
bn:
	m3 = Fn2503(m, dh, 7)
	a = m.M
	ap = m3
	goto bo
bp:
	dk = di
	goto bq
br:
	*(*uint16)(unsafe.Add(a, uint32(Y)+6)) = uint16(dl)
	goto bs
D:
	hc = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = hd
	goto bt
E:
	hi = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = hj
	goto bu
bv:
	nj = Fn2503(m, do, 7)
	a = m.M
	as = nj
	goto bw
bx:
	dr = dp
	goto by
bz:
	*(*uint16)(unsafe.Add(a, uint32(D)+6)) = uint16(ds)
	goto bA
bN:
	Fn2501(m, 42, 67560)
	a = m.M
	oj = m.ExcPending
	if oj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bO:
	Fn2501(m, 42, 67560)
	a = m.M
	oi = m.ExcPending
	if oi != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bP:
	Fn2501(m, 42, 67560)
	a = m.M
	oh = m.ExcPending
	if oh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	nA = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if nA == 0 {
		goto bP
	}
	bR = 4674740811257085952
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = bR
	bS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = bS
	hG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = hH
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = bS
	Fn1139(m, b+3936, b+2560, b+2544, -1554927784)
	a = m.M
	nB = m.ExcPending
	if nB != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = bT
	hI = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = hI
	if bT == 1 {
		dx = b + 3632
		goto bQ
	}
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = hK
	Fn1001(m, b+3072, b+2528)
	a = m.M
	nC = m.ExcPending
	if nC != 0 {
		goto a
	}
	dx = b + 3072
bQ:
	S = *(*float64)(unsafe.Add(a, uint32(dx)))
	if base.F64_lt(base.F64_abs(S), float64(9.223372036854776e+18)) == 0 {
		goto bR
	}
	dz = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(S))
bS:
	bU = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = bU
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = base.F64_convert_i32_s(dz | 4)
	hL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = hN
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = bU
	Fn1531(m, b+3936, b+2512, 32800, b+2496, 1357928, 1)
	a = m.M
	nD = m.ExcPending
	if nD != 0 {
		goto a
	}
	hO = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = hP
	goto l
aC:
	if a2&255 == 0 {
		goto l
	}
	hE = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = hF
	nz = Fn2487(m, b+2576)
	a = m.M
	if nz == 0 {
		goto l
	}
	goto P
bR:
	if 9218868437227405311 < base.I64_reinterpret_f64(S)&9223372036854775807 {
		dy = 0
		goto bT
	}
	eH = float64(4.294967296e+09)
	bf = base.F64_copysign(base.F64_sub(S, base.F64_mul(base.F64_trunc(base.F64_mul(S, float64(2.3283064365386963e-10))), eH)), S)
	if base.F64_lt(bf, float64(0)) != 0 {
		goto bU
	}
	eI = bf
bV:
	dy = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(eI))
bT:
	dz = dy
	goto bS
bU:
	eI = base.F64_add(bf, eH)
	goto bV
aD:
	ic = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = id
	Fn2612(m, b+3856, b+2288, 87936, 1358360)
	a = m.M
	nN = m.ExcPending
	if nN != 0 {
		goto a
	}
	ie = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = ig
	if bm == 0 {
		goto bO
	}
	b1 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = b1
	b2 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = b2
	ih = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = ii
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = b2
	Fn1531(m, b+3936, b+2272, 87936, b+2256, 1358432, 1)
	a = m.M
	nO = m.ExcPending
	if nO != 0 {
		goto a
	}
	ij = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = il
	im = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = im
	Fn2612(m, b+3936, b+2240, 87840, 1358504)
	a = m.M
	nP = m.ExcPending
	if nP != 0 {
		goto a
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3808)) = R
	nQ = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+3664)) = uint8(nQ)
	*(*int64)(unsafe.Add(a, uint32(d)+3656)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = b3
	nR = *(*int32)(unsafe.Add(a, _consts[107]))
	nS = Fn2579(m, nR+589, l1)
	a = m.M
	nT = m.ExcPending
	if nT != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3504)) = base.F64_convert_i32_u(nS)
	b5 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = b5
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = n
	b6 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = b6
	b7 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = n
	in = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = in
	io = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = is
	it = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = iz
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = b7
	Fn463(m, b+3936, b+2224, l1, b+2208, b+2192, b+2176, b+2160, b+2144, b+2128, b+2112, b+2096, b+2080)
	a = m.M
	nU = m.ExcPending
	if nU != 0 {
		goto a
	}
	iA = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(l3))) = iB
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3792)) = R
	b8 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = b8
	b9 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = b9
	iC = int64(*(*uint8)(unsafe.Add(a, uint32(d)+3664)))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = iC
	qY = *(*float64)(unsafe.Add(a, uint32(d)+3656))
	*(*float64)(unsafe.Add(a, uint32(b)+3760)) = qY
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = b9
	iD = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = iE
	aa = b + 2064
	J = b + 2048
	nV = m.G0
	q = nV - 32
	m.G0 = q
	ca = *(*int64)(unsafe.Add(a, uint32(aa)+8))
	if ca != 1 {
		goto bW
	}
	iF = *(*int64)(unsafe.Add(a, uint32(J)+8))
	qZ = *(*float64)(unsafe.Add(a, uint32(aa)))
	q0 = *(*float64)(unsafe.Add(a, uint32(J)))
	av = base.B2i32(iF == 1) & base.F64_eq(qZ, q0)
F:
	m.G0 = q + 32
	if av == 0 {
		goto bX
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = 0
bY:
	iO = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = iR
	ab = b + 2016
	K = b + 2000
	n0 = m.G0
	r = n0 - 32
	m.G0 = r
	cb = *(*int64)(unsafe.Add(a, uint32(ab)+8))
	if cb != 1 {
		goto bZ
	}
	iS = *(*int64)(unsafe.Add(a, uint32(K)+8))
	q4 = *(*float64)(unsafe.Add(a, uint32(ab)))
	q5 = *(*float64)(unsafe.Add(a, uint32(K)))
	ac = base.B2i32(iS == 1) & base.F64_eq(q4, q5)
G:
	m.G0 = r + 32
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = 2
	if ac != 0 {
		goto b0
	}
	eJ = float64(1)
b1:
	*(*float64)(unsafe.Add(a, uint32(b)+3728)) = eJ
	dE = b + 3728
	if ac != 0 {
		aw = dE
		goto Q
	}
	n2 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n2 == 0 {
		goto bN
	}
	cc = 4674740811257085952
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = cc
	cd = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = cd
	iX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = iY
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = cd
	Fn1139(m, b+3936, b+1984, b+1968, -1554927784)
	a = m.M
	n3 = m.ExcPending
	if n3 != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = ce
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = iZ
	if ce == 1 {
		dF = b + 3632
		goto b2
	}
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = i1
	Fn1001(m, b+3072, b+1952)
	a = m.M
	n4 = m.ExcPending
	if n4 != 0 {
		goto a
	}
	dF = b + 3072
b2:
	T = *(*float64)(unsafe.Add(a, uint32(dF)))
	if base.F64_lt(base.F64_abs(T), float64(9.223372036854776e+18)) == 0 {
		goto b3
	}
	dH = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(T))
b4:
	cf = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = cf
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = base.F64_convert_i32_s(dH | 32)
	i2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = i4
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = cf
	Fn1531(m, b+3936, b+1936, 32800, b+1920, 1358576, 1)
	a = m.M
	n5 = m.ExcPending
	if n5 != 0 {
		goto a
	}
	cg = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = cg
	aw = dE
	goto Q
bX:
	nX = *(*int32)(unsafe.Add(a, uint32(b)+3560))
	if nX != 72 {
		goto b5
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = 1
	q3 = *(*float64)(unsafe.Add(a, uint32(b)+3552))
	nY = *(*int32)(unsafe.Add(a, uint32(dt+base.I32_trunc_sat_f64_u(q3))))
	*(*float64)(unsafe.Add(a, uint32(b)+3728)) = base.F64_convert_i32_u(nY)
b6:
	iM = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = iN
	goto bY
bW:
	dA = *(*int32)(unsafe.Add(a, uint32(J)+8))
	dB = base.I32_wrap_i64(ca)
	if dB&-129 != 67 {
		goto b7
	}
	if dA&-129 == 67 {
		iG = *(*int64)(unsafe.Add(a, uint32(aa)+8))
		*(*int64)(unsafe.Add(a, uint32(q)+24)) = iG
		iH = *(*int64)(unsafe.Add(a, uint32(aa)))
		*(*int64)(unsafe.Add(a, uint32(q)+16)) = iH
		iI = *(*int64)(unsafe.Add(a, uint32(J)))
		*(*int64)(unsafe.Add(a, uint32(q))) = iI
		iJ = *(*int64)(unsafe.Add(a, uint32(J)+8))
		*(*int64)(unsafe.Add(a, uint32(q)+8)) = iJ
		nW = Fn2594(m, q+16, q)
		a = m.M
		av = nW
		goto F
	}
b7:
	if dB != dA {
		av = 0
		goto F
	}
	q1 = *(*float64)(unsafe.Add(a, uint32(aa)))
	q2 = *(*float64)(unsafe.Add(a, uint32(J)))
	av = base.B2i32(base.I32_trunc_sat_f64_u(q1) == base.I32_trunc_sat_f64_u(q2))
	goto F
b5:
	iK = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = iL
	Fn1690(m, b+3728, b+2032)
	a = m.M
	nZ = m.ExcPending
	if nZ != 0 {
		goto a
	}
	goto b6
bZ:
	dC = *(*int32)(unsafe.Add(a, uint32(K)+8))
	dD = base.I32_wrap_i64(cb)
	if dD&-129 != 67 {
		goto b8
	}
	if dC&-129 == 67 {
		iT = *(*int64)(unsafe.Add(a, uint32(ab)+8))
		*(*int64)(unsafe.Add(a, uint32(r)+24)) = iT
		iU = *(*int64)(unsafe.Add(a, uint32(ab)))
		*(*int64)(unsafe.Add(a, uint32(r)+16)) = iU
		iV = *(*int64)(unsafe.Add(a, uint32(K)))
		*(*int64)(unsafe.Add(a, uint32(r))) = iV
		iW = *(*int64)(unsafe.Add(a, uint32(K)+8))
		*(*int64)(unsafe.Add(a, uint32(r)+8)) = iW
		n1 = Fn2594(m, r+16, r)
		a = m.M
		ac = n1
		goto G
	}
b8:
	if dD != dC {
		ac = 0
		goto G
	}
	q6 = *(*float64)(unsafe.Add(a, uint32(ab)))
	q7 = *(*float64)(unsafe.Add(a, uint32(K)))
	ac = base.B2i32(base.I32_trunc_sat_f64_u(q6) == base.I32_trunc_sat_f64_u(q7))
	goto G
b0:
	eJ = float64(0)
	goto b1
b3:
	if 9218868437227405311 < base.I64_reinterpret_f64(T)&9223372036854775807 {
		dG = 0
		goto b9
	}
	eK = float64(4.294967296e+09)
	bg = base.F64_copysign(base.F64_sub(T, base.F64_mul(base.F64_trunc(base.F64_mul(T, float64(2.3283064365386963e-10))), eK)), T)
	if base.F64_lt(bg, float64(0)) != 0 {
		goto ca
	}
	eL = bg
cb:
	dG = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(eL))
b9:
	dH = dG
	goto b4
ca:
	eL = base.F64_add(bg, eK)
	goto cb
aE:
	jb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = jc
	Fn2612(m, b+3936, b+1904, 32800, 1358648)
	a = m.M
	n7 = m.ExcPending
	if n7 != 0 {
		goto a
	}
	jd = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = jd
	je = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = je
	goto aF
aH:
	if 9218868437227405311 < base.I64_reinterpret_f64(U)&9223372036854775807 {
		dJ = 0
		goto cc
	}
	eM = float64(4.294967296e+09)
	bh = base.F64_copysign(base.F64_sub(U, base.F64_mul(base.F64_trunc(base.F64_mul(U, float64(2.3283064365386963e-10))), eM)), U)
	if base.F64_lt(bh, float64(0)) != 0 {
		goto cd
	}
	eN = bh
ce:
	dJ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(eN))
cc:
	dK = dJ
	goto aI
cd:
	eN = base.F64_add(bh, eM)
	goto ce
R:
	jk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = jl
	Fn2612(m, b+3936, b+1840, 87976, 1358720)
	a = m.M
	oa = m.ExcPending
	if oa != 0 {
		goto a
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = ck
	Fn2612(m, b+3936, b+1824, 108592, 1358792)
	a = m.M
	ob = m.ExcPending
	if ob != 0 {
		goto a
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = cn
	jm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = jn
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = cm
	Fn791(m, b+3936, l1, b+1808, b+1792)
	a = m.M
	oc = m.ExcPending
	if oc != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+3648)) = uint8(Z)
	*(*float64)(unsafe.Add(a, uint32(d)+3640)) = bd
	dL = b + 3776
	if uint32(Z&255) < 3 {
		af = dL
		goto o
	}
	od = 0
	dM = *(*int32)(unsafe.Add(a, _consts[43]))
	if dM == od {
		goto ae
	}
	if uint32(l1) < uint32(dM) {
		goto cf
	}
	oe = *(*int32)(unsafe.Add(a, _consts[44]))
	dN = int32(uint32(l1) >> 5)
	dO = oe + dN&134217472 + dN&224
	jo = *(*int64)(unsafe.Add(a, uint32(dO)))
	jp = *(*int64)(unsafe.Add(a, uint32(dO)+16))
	if jo&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(jp^-1) == 0 {
		goto ae
	}
cf:
	of = *(*int32)(unsafe.Add(a, _consts[45]))
	og = 1
	*(*uint8)(unsafe.Add(a, uint32(of+int32(uint32(l1)>>9)))) = uint8(og)
ae:
	af = dL
	goto o
aJ:
	if cj == 0 {
		goto m
	}
	ji = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = jj
	n9 = Fn2487(m, b+1856)
	a = m.M
	if n9 == 0 {
		goto m
	}
	goto R
aK:
	dP = *(*int32)(unsafe.Add(a, uint32(L)+8))
	dQ = base.I32_wrap_i64(cq)
	if dQ&-129 != 67 {
		goto cg
	}
	if dP&-129 == 67 {
		jt = *(*int64)(unsafe.Add(a, uint32(ad)+8))
		*(*int64)(unsafe.Add(a, uint32(s)+24)) = jt
		ju = *(*int64)(unsafe.Add(a, uint32(ad)))
		*(*int64)(unsafe.Add(a, uint32(s)+16)) = ju
		jv = *(*int64)(unsafe.Add(a, uint32(L)))
		*(*int64)(unsafe.Add(a, uint32(s))) = jv
		jw = *(*int64)(unsafe.Add(a, uint32(L)+8))
		*(*int64)(unsafe.Add(a, uint32(s)+8)) = jw
		ol = Fn2594(m, s+16, s)
		a = m.M
		ae = ol
		goto n
	}
cg:
	if dQ != dP {
		ae = 0
		goto n
	}
	ra = *(*float64)(unsafe.Add(a, uint32(ad)))
	rb = *(*float64)(unsafe.Add(a, uint32(L)))
	ae = base.B2i32(base.I32_trunc_sat_f64_u(ra) == base.I32_trunc_sat_f64_u(rb))
	goto n
aL:
	eQ = float64(0)
	goto aM
aN:
	jN = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = jN
	jO = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = jO
	Fn2612(m, b+3936, b+1728, 7544, 1479968)
	a = m.M
	oq = m.ExcPending
	if oq != 0 {
		goto a
	}
	rd = *(*float64)(unsafe.Add(a, uint32(b)+3936))
	*(*float64)(unsafe.Add(a, uint32(b)+3616)) = rd
	cw = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	re = *(*float64)(unsafe.Add(a, uint32(d)+3640))
	*(*float64)(unsafe.Add(a, uint32(b)+3584)) = re
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = cw
	cx = int64(*(*uint8)(unsafe.Add(a, uint32(d)+3648)))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = cx
	jP = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = jP
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = cw
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = jR
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = cx
	jS = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = jS
	jT = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = jT
	jU = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = jU
	Fn1689(m, b+3936, b+1712, b+1696, b+1680, b+1664)
	a = m.M
	or = m.ExcPending
	if or != 0 {
		goto a
	}
	goto U
S:
	jE = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = jF
	Fn2612(m, b+3744, b+1616, 7544, 1358936)
	a = m.M
	oo = m.ExcPending
	if oo != 0 {
		goto a
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = cu
	cv = int64(*(*uint8)(unsafe.Add(a, uint32(d)+3648)))
	rc = *(*float64)(unsafe.Add(a, uint32(d)+3640))
	*(*float64)(unsafe.Add(a, uint32(b)+3696)) = rc
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = cv
	jG = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = jG
	jH = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = jH
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = cv
	jI = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = jK
	Fn1689(m, b+3936, b+1600, b+1584, b+1568, b+1552)
	a = m.M
	op = m.ExcPending
	if op != 0 {
		goto a
	}
	jL = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = jM
	goto U
aO:
	if cs == 0 {
		goto T
	}
	jC = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = jC
	jD = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = jD
	on = Fn2487(m, b+1632)
	a = m.M
	if on == 0 {
		goto T
	}
	goto S
aQ:
	kc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = kc
	kd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = kd
	Fn2612(m, b+3936, b+1488, 32800, 1359008)
	a = m.M
	oy = m.ExcPending
	if oy != 0 {
		goto a
	}
	ke = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = kf
	goto aR
aT:
	if 9218868437227405311 < base.I64_reinterpret_f64(V)&9223372036854775807 {
		dW = 0
		goto ch
	}
	eT = float64(4.294967296e+09)
	bi = base.F64_copysign(base.F64_sub(V, base.F64_mul(base.F64_trunc(base.F64_mul(V, float64(2.3283064365386963e-10))), eT)), V)
	if base.F64_lt(bi, float64(0)) != 0 {
		goto ci
	}
	eU = bi
cj:
	dW = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(eU))
ch:
	dX = dW
	goto aU
ci:
	eU = base.F64_add(bi, eT)
	goto cj
aV:
	if au&127 != 67 {
		goto ck
	}
	t = base.I32_trunc_sat_f64_u(be)
	oB = *(*int32)(unsafe.Add(a, _consts[108]))
	if oB != t {
		goto cl
	}
	oC = 0
	*(*int32)(unsafe.Add(a, _consts[109])) = oC
cl:
	oD = *(*int32)(unsafe.Add(a, _consts[110]))
	if oD != t {
		goto cm
	}
	oE = 0
	*(*int32)(unsafe.Add(a, _consts[111])) = oE
cm:
	oF = *(*int32)(unsafe.Add(a, _consts[112]))
	if oF != t {
		goto cn
	}
	oG = 0
	*(*int32)(unsafe.Add(a, _consts[113])) = oG
cn:
	oH = *(*int32)(unsafe.Add(a, _consts[114]))
	if oH != t {
		goto co
	}
	oI = 0
	*(*int32)(unsafe.Add(a, _consts[115])) = oI
co:
	oJ = *(*int32)(unsafe.Add(a, _consts[116]))
	if oJ != t {
		goto cp
	}
	oK = 0
	*(*int32)(unsafe.Add(a, _consts[117])) = oK
cp:
	oL = *(*int32)(unsafe.Add(a, _consts[118]))
	if oL != t {
		goto cq
	}
	oM = 0
	*(*int32)(unsafe.Add(a, _consts[119])) = oM
cq:
	oN = *(*int32)(unsafe.Add(a, _consts[120]))
	if oN != t {
		goto cr
	}
	oO = 0
	*(*int32)(unsafe.Add(a, _consts[121])) = oO
cr:
	oP = *(*int32)(unsafe.Add(a, _consts[122]))
	if oP != t {
		goto cs
	}
	oQ = 0
	*(*int32)(unsafe.Add(a, _consts[123])) = oQ
cs:
	*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[41]))) = uint8(au)
	*(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[32]))) = be
	goto g
ck:
	*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[41]))) = uint8(au)
	*(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[32]))) = be
	if uint32(au&255) < 3 {
		goto b
	}
	goto g
ax:
	dY = *(*int32)(unsafe.Add(a, uint32(N)+8))
	dZ = base.I32_wrap_i64(cB)
	if dZ&-129 != 67 {
		goto ct
	}
	if dY&-129 == 67 {
		ko = *(*int64)(unsafe.Add(a, uint32(ag)+8))
		*(*int64)(unsafe.Add(a, uint32(u)+24)) = ko
		kp = *(*int64)(unsafe.Add(a, uint32(ag)))
		*(*int64)(unsafe.Add(a, uint32(u)+16)) = kp
		kq = *(*int64)(unsafe.Add(a, uint32(N)))
		*(*int64)(unsafe.Add(a, uint32(u))) = kq
		kr = *(*int64)(unsafe.Add(a, uint32(N)+8))
		*(*int64)(unsafe.Add(a, uint32(u)+8)) = kr
		oT = Fn2594(m, u+16, u)
		a = m.M
		ah = oT
		goto j
	}
ct:
	if dZ != dY {
		ah = 0
		goto j
	}
	ri = *(*float64)(unsafe.Add(a, uint32(ag)))
	rj = *(*float64)(unsafe.Add(a, uint32(N)))
	ah = base.B2i32(base.I32_trunc_sat_f64_u(ri) == base.I32_trunc_sat_f64_u(rj))
	goto j
az:
	kD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = kD
	kE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = kE
	kF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = kF
	kG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = kG
	Fn864(m, b+3824, l1, b+2752, b+2736)
	a = m.M
	o1 = m.ExcPending
	if o1 != 0 {
		goto a
	}
	goto b
ay:
	d0 = *(*int32)(unsafe.Add(a, uint32(O)+8))
	d1 = base.I32_wrap_i64(cG)
	if d1&-129 != 67 {
		goto cu
	}
	if d0&-129 == 67 {
		kv = *(*int64)(unsafe.Add(a, uint32(ai)+8))
		*(*int64)(unsafe.Add(a, uint32(v)+24)) = kv
		kw = *(*int64)(unsafe.Add(a, uint32(ai)))
		*(*int64)(unsafe.Add(a, uint32(v)+16)) = kw
		kx = *(*int64)(unsafe.Add(a, uint32(O)))
		*(*int64)(unsafe.Add(a, uint32(v))) = kx
		ky = *(*int64)(unsafe.Add(a, uint32(O)+8))
		*(*int64)(unsafe.Add(a, uint32(v)+8)) = ky
		oW = Fn2594(m, v+16, v)
		a = m.M
		ax = oW
		goto k
	}
cu:
	if d1 != d0 {
		ax = 0
		goto k
	}
	rm = *(*float64)(unsafe.Add(a, uint32(ai)))
	rn = *(*float64)(unsafe.Add(a, uint32(O)))
	ax = base.B2i32(base.I32_trunc_sat_f64_u(rm) == base.I32_trunc_sat_f64_u(rn))
	goto k
M:
	kW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = kW
	kX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = kX
	Fn2612(m, b+3936, b+496, 94816, 1357208)
	a = m.M
	o6 = m.ExcPending
	if o6 != 0 {
		goto a
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cJ
	Fn2612(m, b+3936, b+480, 97168, 1357280)
	a = m.M
	o7 = m.ExcPending
	if o7 != 0 {
		goto a
	}
	kY = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = kY
	kZ = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = kZ
	a3 = b + 3808
	goto ar
as:
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = 2
	rp = *(*float64)(unsafe.Add(a, uint32(l2)))
	d2 = base.I32_trunc_sat_f64_u(rp)
	if d2 != 0 {
		goto cv
	}
	eV = float64(0)
cw:
	*(*float64)(unsafe.Add(a, uint32(b)+3856)) = eV
	if d2 == 0 {
		goto au
	}
	goto at
cv:
	eV = float64(1)
	goto cw
N:
	k5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = k5
	k6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = k6
	Fn2612(m, b+3936, b+400, 72952, 1357496)
	a = m.M
	pc = m.ExcPending
	if pc != 0 {
		goto a
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = cQ
	k7 = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = k7
	if base.I32_wrap_i64(cQ) == 0 {
		goto aq
	}
	cR = 4681501158500466688
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = cR
	cS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = cS
	k8 = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = k8
	k9 = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = k9
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cS
	Fn1531(m, b+3936, b+384, 99576, b+368, 1357568, 1)
	a = m.M
	pd = m.ExcPending
	if pd != 0 {
		goto a
	}
	la = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = la
	lb = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = lb
	lc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = lc
	ld = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = ld
	le = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = le
	lf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = lf
	Fn2612(m, b+3936, b+352, 103032, 1357640)
	a = m.M
	pe = m.ExcPending
	if pe != 0 {
		goto a
	}
	lg = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = lg
	lh = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = lh
	pf = Fn2581(m, 108816)
	a = m.M
	pg = m.ExcPending
	if pg != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = 72
	eY = base.F64_convert_i32_u(pf)
	*(*float64)(unsafe.Add(a, uint32(b)+3728)) = eY
	ph = Fn2581(m, 108848)
	a = m.M
	pi = m.ExcPending
	if pi != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = 72
	eZ = base.F64_convert_i32_u(ph)
	*(*float64)(unsafe.Add(a, uint32(b)+3712)) = eZ
	d4 = b + 3696
	pj = 2
	d5 = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	d6 = int32(*(*uint16)(unsafe.Add(a, uint32(d5<<1)+uint32(_consts[24]))))
	a4 = d5 * 12
	ay = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[25])))
	pk = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[26])))
	if uint32(pk) <= uint32(ay) {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[25]))) = ay + d6
	pl = *(*int32)(unsafe.Add(a, _consts[27]))
	pm = 7
	*(*uint8)(unsafe.Add(a, uint32(pl+int32(uint32(ay)>>4)))) = uint8(pm)
	az = ay
cy:
	*(*int64)(unsafe.Add(a, uint32(d4)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(d4))) = base.F64_convert_i32_u(az)
	po = 0
	pp = *(*int32)(unsafe.Add(a, _consts[22]))
	aA = pp + az
	*(*uint16)(unsafe.Add(a, uint32(aA)+2)) = uint16(pj)
	*(*uint16)(unsafe.Add(a, uint32(aA))) = uint16(po)
	*(*int64)(unsafe.Add(a, uint32(aA)+4)) = 65536
	d7 = az + 16
	d8 = 2147483647
	if uint32(d7) < uint32(d8) {
		goto cz
	}
	d9 = d8
cA:
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = d9
	rq = *(*float64)(unsafe.Add(a, uint32(b)+3696))
	aj = e + base.I32_trunc_sat_f64_u(rq)
	pq = 18504
	*(*uint16)(unsafe.Add(a, uint32(aj)+16)) = uint16(pq)
	*(*float64)(unsafe.Add(a, uint32(aj)+32)) = eZ
	*(*float64)(unsafe.Add(a, uint32(aj)+24)) = eY
	pr = 2
	*(*uint16)(unsafe.Add(a, uint32(aj))) = uint16(pr)
	ea = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[146])))
	if ea != 0 {
		goto cB
	}
	ps = Fn2581(m, 108880)
	a = m.M
	pt = m.ExcPending
	if pt != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3248)) = base.F64_convert_i32_u(ps)
	cT = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cT
	li = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = li
	lj = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = lj
	lk = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = lk
	Fn1456(m, b+3936, b+336, 1070576, b+320)
	a = m.M
	pu = m.ExcPending
	if pu != 0 {
		goto a
	}
cC:
	ll = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = ll
	lm = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = lm
	eb = b + 3936
	pv = 3
	ec = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	ed = int32(*(*uint16)(unsafe.Add(a, uint32(ec<<1)+uint32(_consts[24]))))
	a5 = ec * 12
	aB = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[25])))
	pw = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[26])))
	if uint32(pw) <= uint32(aB) {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[25]))) = aB + ed
	px = *(*int32)(unsafe.Add(a, _consts[27]))
	py = 7
	*(*uint8)(unsafe.Add(a, uint32(px+int32(uint32(aB)>>4)))) = uint8(py)
	aC = aB
cE:
	*(*int64)(unsafe.Add(a, uint32(eb)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(eb))) = base.F64_convert_i32_u(aC)
	pA = 0
	pB = *(*int32)(unsafe.Add(a, _consts[22]))
	aD = pB + aC
	*(*uint16)(unsafe.Add(a, uint32(aD)+2)) = uint16(pv)
	*(*uint16)(unsafe.Add(a, uint32(aD))) = uint16(pA)
	*(*int64)(unsafe.Add(a, uint32(aD)+4)) = 65536
	ee = aC + 16
	ef = 2147483647
	if uint32(ee) < uint32(ef) {
		goto cF
	}
	eg = ef
cG:
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = eg
	ln = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = ln
	lo = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = lo
	rr = *(*float64)(unsafe.Add(a, uint32(b)+3664))
	E = e + base.I32_trunc_sat_f64_u(rr)
	pC = 1
	*(*uint8)(unsafe.Add(a, uint32(E)+16)) = uint8(pC)
	pD = 50115
	*(*uint16)(unsafe.Add(a, uint32(E)+17)) = uint16(pD)
	*(*int64)(unsafe.Add(a, uint32(E)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(E)+32)) = 4682207594721312768
	*(*int64)(unsafe.Add(a, uint32(E)+40)) = 4682220788860846080
	pE = 3
	*(*uint16)(unsafe.Add(a, uint32(E))) = uint16(pE)
	eh = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[147])))
	if eh != 0 {
		goto cH
	}
	pF = Fn2581(m, 108952)
	a = m.M
	pG = m.ExcPending
	if pG != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3232)) = base.F64_convert_i32_u(pF)
	cU = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cU
	lp = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = lp
	lq = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = lq
	lr = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = lr
	Fn1456(m, b+3936, b+304, 1070648, b+288)
	a = m.M
	pH = m.ExcPending
	if pH != 0 {
		goto a
	}
cI:
	ls = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ls
	lt = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = lt
	lu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	lv = *(*int64)(unsafe.Add(a, uint32(l2)))
	lw = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = lw
	lx = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = lx
	ly = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ly
	lz = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = lz
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = lv
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = lu
	Fn1689(m, b+3936, b+272, b+256, b+240, b+224)
	a = m.M
	pI = m.ExcPending
	if pI != 0 {
		goto a
	}
	lA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = lA
	lB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = lB
	lC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = lC
	lD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = lD
	Fn2612(m, b+3936, b+208, 103032, 1357712)
	a = m.M
	pJ = m.ExcPending
	if pJ != 0 {
		goto a
	}
	lE = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = lE
	rs = *(*float64)(unsafe.Add(a, uint32(b)+3936))
	*(*float64)(unsafe.Add(a, uint32(b)+3632)) = rs
	pK = Fn2581(m, 108992)
	a = m.M
	pL = m.ExcPending
	if pL != 0 {
		goto a
	}
	pM = Fn2581(m, 109024)
	a = m.M
	pN = m.ExcPending
	if pN != 0 {
		goto a
	}
	ei = b + 3600
	pO = 2
	ej = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	ek = int32(*(*uint16)(unsafe.Add(a, uint32(ej<<1)+uint32(_consts[24]))))
	a6 = ej * 12
	aE = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[25])))
	pP = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[26])))
	if uint32(pP) <= uint32(aE) {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[25]))) = aE + ek
	pQ = *(*int32)(unsafe.Add(a, _consts[27]))
	pR = 7
	*(*uint8)(unsafe.Add(a, uint32(pQ+int32(uint32(aE)>>4)))) = uint8(pR)
	aF = aE
cK:
	*(*int64)(unsafe.Add(a, uint32(ei)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(ei))) = base.F64_convert_i32_u(aF)
	pT = 0
	pU = *(*int32)(unsafe.Add(a, _consts[22]))
	aG = pU + aF
	*(*uint16)(unsafe.Add(a, uint32(aG)+2)) = uint16(pO)
	*(*uint16)(unsafe.Add(a, uint32(aG))) = uint16(pT)
	*(*int64)(unsafe.Add(a, uint32(aG)+4)) = 65536
	el = aF + 16
	em = 2147483647
	if uint32(el) < uint32(em) {
		goto cL
	}
	en = em
cM:
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = en
	rt = *(*float64)(unsafe.Add(a, uint32(b)+3600))
	ak = e + base.I32_trunc_sat_f64_u(rt)
	pV = 18504
	*(*uint16)(unsafe.Add(a, uint32(ak)+16)) = uint16(pV)
	*(*float64)(unsafe.Add(a, uint32(ak)+32)) = base.F64_convert_i32_u(pM)
	*(*float64)(unsafe.Add(a, uint32(ak)+24)) = base.F64_convert_i32_u(pK)
	pW = 2
	*(*uint16)(unsafe.Add(a, uint32(ak))) = uint16(pW)
	eo = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[148])))
	if eo != 0 {
		goto cN
	}
	pX = Fn2581(m, 109056)
	a = m.M
	pY = m.ExcPending
	if pY != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3216)) = base.F64_convert_i32_u(pX)
	cV = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cV
	lF = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = lF
	lG = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = lG
	lH = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = lH
	Fn1456(m, b+3936, b+192, 1070720, b+176)
	a = m.M
	pZ = m.ExcPending
	if pZ != 0 {
		goto a
	}
cO:
	ep = b + 3568
	p0 = 3
	eq = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	er = int32(*(*uint16)(unsafe.Add(a, uint32(eq<<1)+uint32(_consts[24]))))
	a7 = eq * 12
	aH = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[25])))
	p1 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[26])))
	if uint32(p1) <= uint32(aH) {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[25]))) = aH + er
	p2 = *(*int32)(unsafe.Add(a, _consts[27]))
	p3 = 7
	*(*uint8)(unsafe.Add(a, uint32(p2+int32(uint32(aH)>>4)))) = uint8(p3)
	aI = aH
cQ:
	*(*int64)(unsafe.Add(a, uint32(ep)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(ep))) = base.F64_convert_i32_u(aI)
	p5 = 0
	p6 = *(*int32)(unsafe.Add(a, _consts[22]))
	aJ = p6 + aI
	*(*uint16)(unsafe.Add(a, uint32(aJ)+2)) = uint16(p0)
	*(*uint16)(unsafe.Add(a, uint32(aJ))) = uint16(p5)
	*(*int64)(unsafe.Add(a, uint32(aJ)+4)) = 65536
	es = aI + 16
	et = 2147483647
	if uint32(es) < uint32(et) {
		goto cR
	}
	eu = et
cS:
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = eu
	ru = *(*float64)(unsafe.Add(a, uint32(b)+3568))
	F = e + base.I32_trunc_sat_f64_u(ru)
	p7 = 1
	*(*uint8)(unsafe.Add(a, uint32(F)+16)) = uint8(p7)
	p8 = 50115
	*(*uint16)(unsafe.Add(a, uint32(F)+17)) = uint16(p8)
	*(*int64)(unsafe.Add(a, uint32(F)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(F)+32)) = 4682207594721312768
	*(*int64)(unsafe.Add(a, uint32(F)+40)) = 4682169111814340608
	p9 = 3
	*(*uint16)(unsafe.Add(a, uint32(F))) = uint16(p9)
	ev = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[149])))
	if ev != 0 {
		goto cT
	}
	qa = Fn2581(m, 109088)
	a = m.M
	qb = m.ExcPending
	if qb != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3200)) = base.F64_convert_i32_u(qa)
	cW = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cW
	lI = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = lI
	lJ = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = lJ
	lK = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = lK
	Fn1456(m, b+3936, b+160, 1070792, b+144)
	a = m.M
	qc = m.ExcPending
	if qc != 0 {
		goto a
	}
cU:
	lL = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = lL
	lM = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = lM
	lN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	lO = *(*int64)(unsafe.Add(a, uint32(l2)))
	lP = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = lP
	lQ = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = lQ
	lR = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = lR
	lS = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = lS
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = lO
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = lN
	Fn1689(m, b+3936, b+128, b+112, b+96, b+80)
	a = m.M
	qd = m.ExcPending
	if qd != 0 {
		goto a
	}
	goto i
av:
	if aT == 0 {
		goto i
	}
	k3 = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = k3
	k4 = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = k4
	pb = Fn2487(m, b+416)
	a = m.M
	if pb == 0 {
		goto i
	}
	goto N
cx:
	pn = Fn2503(m, d6, 7)
	a = m.M
	az = pn
	goto cy
cz:
	d9 = d7
	goto cA
cB:
	*(*uint16)(unsafe.Add(a, uint32(aj)+6)) = uint16(ea)
	goto cC
cD:
	pz = Fn2503(m, ed, 7)
	a = m.M
	aC = pz
	goto cE
cF:
	eg = ee
	goto cG
cH:
	*(*uint16)(unsafe.Add(a, uint32(E)+6)) = uint16(eh)
	goto cI
cJ:
	pS = Fn2503(m, ek, 7)
	a = m.M
	aF = pS
	goto cK
cL:
	en = el
	goto cM
cN:
	*(*uint16)(unsafe.Add(a, uint32(ak)+6)) = uint16(eo)
	goto cO
cP:
	p4 = Fn2503(m, er, 7)
	a = m.M
	aI = p4
	goto cQ
cR:
	eu = es
	goto cS
cT:
	*(*uint16)(unsafe.Add(a, uint32(F)+6)) = uint16(ev)
	goto cU
e:
	ql = 2
	*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[19]))) = uint8(ql)
	*(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[16]))) = 4607182418800017408
	goto f
ah:
	if a9&255 == 0 {
		goto f
	}
	lX = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = lX
	lY = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = lY
	qk = Fn2487(m, b+1376)
	a = m.M
	if qk == 0 {
		goto f
	}
	goto e
	goto e
}
func Fn2455(m *base.Module, l0 int32, l1 int32) int32 {
	return l0
}
