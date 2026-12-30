package p3

import (
	base "github.com/rin2yh/go-react-wasm2go/wasm2go-spa/go/engine/base"
	_ "github.com/rin2yh/go-react-wasm2go/wasm2go-spa/go/engine/p2"
	"unsafe"
)

func Fn840(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var af, gH, b, dq, bj, bk, bl, bm, bn, bo, bp, bq, br, aB, aC, aD int32
	var aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT int32
	var aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9 int32
	var ba, bb, bc, bd, be, bf, ax, bP, dr, gI, gJ, ds, cO, dt, ck, gK int32
	var du, cP, dv, dw, cQ, gL, dx, gM, gN, dy, dz, dA, bQ, bZ, cR, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, n, K, L, N, o, O, P, r, Q, R, S, k, T, U, V int32
	var l, d, W, j, c, X, Y, Z, aa, ab, cz, h, i, e, f, p int32
	var g, q, ah, ag, cA, gO, gP, gQ, gR, gS, gT, dB, gU, dC, cS, dD int32
	var ae, ac, gV, bs, gW, gX, gY, gZ, cl, b0, g0, bt, dE, dF, g1, cB int32
	var cm, b1, g2, bu, dG, dH, g3, cC, cn, b2, g4, bv, dI, dJ, g5, cD int32
	var co, b3, g6, bw, dK, dL, g7, cE, cp, b4, g8, bx, dM, dN, g9, cF int32
	var cq, b5, ha, by, dO, dP, hb, cG, cr, b6, hc, bz, dQ, dR, hd, cH int32
	var he, hf, hg, hh, hi, hj, hk, hl, hm, hn, ho, hp, hq, hr, hs, ht int32
	var hu, dS, hv, hw, ak, dT, cT, hx, hy, hz, dU, hA, hB, dV, dW, hC int32
	var hD, dX, cU, cV, cs, dY, hE, hF, dZ, hG, d0, hH, d1, d2, hI, hJ int32
	var hK, hL, hM, hN, hO, hP, bR, bS, hQ, hR, hS, hT, d3, d4, hU, hV int32
	var d5, cW, cX, ct, d6, hW, hX, d7, hY, d8, hZ, d9, ea, h0, h1, cY int32
	var h2, h3, h4, h5, cI, cJ, h6, aw, h7, h8, h9, ia, cZ, b7, bT, ib int32
	var ic, id, eb, ie, ig, ih, ii, cu, ij, ik, il, im, in, ec, io, ed int32
	var c0, ee, cK, ef, eg, ip, av, iq, eh, ir, is, it, iu, iv, iw, ix int32
	var iy, iz, ei, iA, ej, c1, ek, el, bA, iB, iC, iD, iE, iF, iG, iH int32
	var iI, iJ, iK, iL, iM, iN, iO, iP, cv, b8, iQ, bB, em, en, iR, cL int32
	var iS, eo, iT, ep, c2, eq, er, bC, iU, iV, iW, iX, iY, iZ, i0, i1 int32
	var i2, i3, i4, i5, es, i6, et, c3, eu, ev, bU, i7, i8, i9, ja, jb int32
	var jc, ew, jd, ex, c4, ey, ez, bV, je, jf, jg, cw, b9, jh, bD, eA int32
	var eB, ji, cx, jj, jk, jl, jm, jn, jo, jp, jq, jr, js, jt, ju, jv int32
	var c5, jw, jx, bg, ay, bh, eC, jy, eD, c6, eE, eF, ca, jz, jA, jB int32
	var jC, al, am, an, ao, ap, aq, ar, as, at, jD, jE, eG, eH, c7, eI int32
	var eJ, jF, c8, jG, jH, jI, jJ, jK, jL, jM, jN, jO, jP, jQ, jR, jS int32
	var jT, jU, jV, jW, jX, jY, jZ, j0, j1, j2, j3, j4, j5, j6, j7, j8 int32
	var j9, ka, kb, kc, kd, ke, kf, kg, kh, ki, kj, kk, kl, km, kn, ko int32
	var kp, kq, kr, ks, kt, ku, kv, kw int32
	var bE, cb, eK, c9, eL, cc, eM, da, eN, ai, kx, cd, eO, db, eP, ad float64
	var bi, ky, dc, eQ, kz, kA, kB, kC, eR, eS, kD, kE, kF, kG, kH, kI float64
	var kJ, kK, kL, kM, kN, kO, kP, kQ, kR, kS, kT, kU, kV, kW, kX, kY float64
	var kZ, k0, k1, k2, eT, dd, bW, k3, k4, k5, k6, k7, cy, k8, eU, k9 float64
	var de, la, eV, ce, eW, df, eX, lb, lc, eY, eZ, ld, e0, e1, cf, e2 float64
	var dg, e3, e4, e5, e6, le, cM, e7, lf, lg, lh, li, e8, e9, cg, fa float64
	var dh, fb, fc, fd, ch, fe, di, ff, fg, fh, ci, fi, dj, fj, fk, fl float64
	var lj, lk, ll, lm, az, cj, fm, dk, fn, fo, fp, au, ln float64
	var aj, lo, lp, lq, lr, ls, lt, lu, lv, fq, lw, lx, ly, lz, lA, lB int64
	var fr, fs, lC, lD, ft, fu, lE, lF, lG, lH, lI, lJ, lK, lL, lM, lN int64
	var lO, lP, lQ, lR, dl, lS, lT, lU, lV, lW, lX, aA, lY, lZ, fv, fw int64
	var l8, l9, ma, mb, fx, mc, md, me, fy, mf, mg, mh, mi, mj, mk, ml int64
	var fz, fA, fB, mm, mn, mo, fC, mp, mq, mr, ms, mt, fD, fE, mu, mv int64
	var mw, fF, mx, my, mz, mA, mB, fG, fH, mC, mD, mE, fI, mF, mG, mH int64
	var mI, mJ, fJ, fK, mK, mL, mM, fL, mN, mO, mP, mQ, mR, fM, fN, mS int64
	var mT, mU, fO, mV, mW, mX, mY, mZ, fP, fQ, m0, m1, m2, fR, m3, m4 int64
	var m5, m6, m7, m8, m9, fS, fT, na, nb, bF, nc, nd, ne, nf, ng, nh int64
	var ni, nj, bG, nk, nl, nm, nn, no, np, nq, nr, ns, nt, bH, nu, nv int64
	var nw, nx, ny, nz, nA, nB, nC, nD, nE, nF, dm, dn, nG, nH, nI, nJ int64
	var fU, bX, fV, fW, nK, nL, nM, nN, nO, nP, nQ, fX, fY, nR, nS, nT int64
	var nU, nV, nW, fZ, f0, nX, nY, nZ, n0, f1, f2, f3, f4, n1, n2, f5 int64
	var f6, n3, n4, f7, f8, n5, n6, f9, n7, n8, n9, oa, ga, ob, oc, od int64
	var oe, of, gb, og, oh, oi, oj, ok, ol, om, on, oo, op, oq, or, gc int64
	var bY, os, do, ot, ou, ov, dp, ow, ox, oy, oz, oA, oB, oC, oD, oE int64
	var oF, oG, oH, oI, oJ, oK, oL, oM, oN, oO, oP, oQ, oR, oS, oT, gd int64
	var oU, oV, oW, oX, ge, gf, oY, oZ, o0, o1, o2, o3, o4, o5, o6, o7 int64
	var o8, o9, pa, pb, pc, pd, pe, pf, pg, ph, gg, pi, pj, pk, pl, bI int64
	var pm, pn, po, pp, pq, pr, ps, pt, pu, pv, gh, pw, px, py, pz, pA int64
	var pB, pC, gi, pD, pE, pF, pG, pH, pI, gj, gk, pJ, pK, pL, pM, pN int64
	var pO, gl, pP, cN, pQ, pR, pS, pT, pU, pV, pW, pX, pY, pZ, p0, p1 int64
	var p2, p3, bJ, p4, p5, p6, p7, p8, p9, qa, qb, gm, qc, qd, qe, gn int64
	var qf, qg, qh, qi, qj, qk, ql, gp, qm, qn, qo, qp, qq, qr, qs, gq int64
	var qt, qu, qv, qw, qx, qy, gr, gs, qz, qA, bK, qB, qC, qD, qE, qF int64
	var qG, qH, qI, bL, qJ, qK, qL, qM, qN, qO, qP, qQ, qR, qS, qT, qU int64
	var qV, gt, qW, qX, qY, qZ, q0, q1, bM, q2, q3, q4, q5, q6, q7, q8 int64
	var q9, ra, rb, rc, rd, re, gu, rf, rg, rh, ri, rj, rk, rl, rm, rn int64
	var ro, gv, rp, rq, rr, gw, rs, rt, ru, rv, rw, bN, rx, ry, rz, rA int64
	var rB, rC, rD, rE, rF, rG, gx, gy, rH, rI, bO, rJ, rK, rL, rM, rN int64
	var rO, rP, rQ, rR, rS, gz, gA, rT, rU, rV, rW, gB, rX, rY, rZ, r0 int64
	var r1, gC, r2, r3, r4, r5, r6, r7, gD, gE, r8, r9, sa, sb, gF, gG int64
	var sc int64
	_, _, _, _, _, _, _, _, _, _, _, _, _ = gT, gW, hB, hD, hE, hK, hM, hT, hV, hW, h6, ik, jw
	af = 0
	gH = m.G0
	b = gH - 5024
	m.G0 = b
	dq = -1
	bj = af
	bk = af
	bl = af
	bm = af
	bn = af
	bo = af
	bp = af
	bE = float64(0)
	bq = af
	br = af
	aB = af
	aC = af
	aD = af
	aE = af
	aF = af
	aG = af
	aH = af
	aI = af
	aJ = af
	aK = af
	aL = af
	aM = af
	aN = af
	aO = af
	aP = af
	aQ = af
	aR = af
	aS = af
	aT = af
	aU = af
	aV = af
	aW = af
	aX = af
	aY = af
	aZ = af
	a0 = af
	a1 = af
	a2 = af
	a3 = af
	a4 = af
	a5 = af
	a6 = af
	a7 = af
	a8 = af
	a9 = af
	ba = af
	bb = af
	bc = af
	bd = af
	be = af
	bf = af
	ax = af
	bP = af
	dr = af
ac:
	switch dq + -1 {
	case 0:
		goto ad
	case 1:
		goto ae
	default:
	}
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = bp
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = br
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = be
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = bP
	lo = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = lo
	lp = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = lp
	Fn2612(m, b+4768, b+2840, 88008, 1240928)
	a = m.M
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	lq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	if lq != 1 {
		goto af
	}
	ds = b + 4768
ag:
	cb = *(*float64)(unsafe.Add(a, uint32(ds)))
	if base.F64_lt(base.F64_abs(cb), float64(9.223372036854776e+18)) == 0 {
		goto ah
	}
	dt = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cb))
	ck = bP
ai:
	if dt&8772 == 0 {
		goto aj
	}
	lt = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = lt
	lu = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = lu
	cQ = ax
ak:
	ly = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(l7)+8)) = ly
	lz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(l7))) = lz
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = bp
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = br
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = be
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = cQ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = ck
	lA = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = lA
	lB = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = lB
	Fn2612(m, b+4480, b+2792, 87840, 1241000)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	fr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = fs
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = fr
	*(*int64)(unsafe.Add(a, uint32(l6))) = fs
	dx = 8
	gM = 0
	gN = *(*int32)(unsafe.Add(a, _consts[87]))
	dy = *(*int32)(unsafe.Add(a, _consts[88]))
	dz = dy + l2
	dA = 3992
	bQ = b + 4760
	bZ = b + 4744
	cR = gM
	s = bQ
	t = bQ
	u = bZ
	v = bZ
	w = bQ
	x = bZ
	y = bZ
	z = bQ
	A = bZ
	B = bQ
	C = bQ
	D = b + 4776
	E = b + 4728
	F = l6 + dx
	G = b + 3944
	H = b + 3928
	I = b + 3960
	J = b + 4600
	n = b + 4712
	K = b + dA
	L = b + 3432
	N = b + 4792
	o = b + 4648
	O = dz + 4000
	P = dz + dA
	r = dy
	Q = b + 3512
	R = b + 4312
	S = b + 4328
	k = bZ
	T = b + 3128
	U = b + 4344
	V = b + 4360
	l = b + 4680
	d = bQ
	W = b + 4376
	j = gN + 613
	c = b + 4664
	X = b + 4392
	Y = l7 + dx
	Z = b + 4696
	aa = cQ
	ab = ck
E:
	cz = cR
	h = bj
	i = bk
	e = bl
	f = bm
	p = bn
	g = bo
	q = bp
	ai = bE
	ah = bq
	ag = br
	cA = dr
g:
	switch cz {
	case 0:
		goto al
	case 1:
		goto am
	default:
	}
	if cA != 0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = ab
	n3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = n3
	n4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = n4
	Fn2612(m, b+4032, b+488, 91576, 1241720)
	a = m.M
	h0 = m.ExcPending
	if h0 != 0 {
		goto a
	}
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = f7
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = f8
	Fn2612(m, b+4736, b+472, 97360, 1241792)
	a = m.M
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	n5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = n5
	n6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = n6
	k4 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	cY = base.I32_trunc_sat_f64_u(k4)
	f9 = int64(*(*uint32)(unsafe.Add(a, uint32(J))))
	if f9 != 7 {
		goto ao
	}
	if cY == 0 {
		c5 = q
		goto h
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = ab
	n7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = n7
	n8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = n8
	Fn2612(m, b+4016, b+456, 91576, 1241864)
	a = m.M
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	n9 = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = n9
	oa = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = oa
	h3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if h3 != 0 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = ab
	Fn2501(m, 42, 67560)
	a = m.M
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	jE = int32(m.ExcTag)
	sc = int64(m.ExcVals[0])
	m.ExcPending = 0
	if jE == 0 {
		goto aq
	}
	m.ExcPending = 1
ar:
	return
ae:
	cR = 2
	s = aB
	t = aC
	u = aD
	v = aE
	w = aF
	x = aG
	y = aH
	z = aI
	A = aJ
	B = aK
	C = aL
	D = aM
	E = aN
	F = aO
	G = aP
	H = aQ
	I = aR
	J = aS
	n = aT
	K = aU
	L = aV
	N = aW
	o = aX
	O = aY
	P = aZ
	r = a0
	Q = a1
	R = a2
	S = a3
	k = a4
	T = a5
	U = a6
	V = a7
	l = a8
	d = a9
	W = ba
	j = bb
	c = bc
	X = bd
	Y = be
	Z = bf
	aa = ax
	ab = bP
	goto E
ad:
	cR = 1
	s = aB
	t = aC
	u = aD
	v = aE
	w = aF
	x = aG
	y = aH
	z = aI
	A = aJ
	B = aK
	C = aL
	D = aM
	E = aN
	F = aO
	G = aP
	H = aQ
	I = aR
	J = aS
	n = aT
	K = aU
	L = aV
	N = aW
	o = aX
	O = aY
	P = aZ
	r = a0
	Q = a1
	R = a2
	S = a3
	k = a4
	T = a5
	U = a6
	V = a7
	l = a8
	d = a9
	W = ba
	j = bb
	c = bc
	X = bd
	Y = be
	Z = bf
	aa = ax
	ab = bP
	goto E
af:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = bp
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = br
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = be
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = bP
	lr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = lr
	ls = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = ls
	Fn1001(m, b+4512, b+2824)
	a = m.M
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	ds = b + 4512
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = bp
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = br
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = be
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = bP
	if 9218868437227405311 < base.I64_reinterpret_f64(cb)&9223372036854775807 {
		cO = 0
		goto as
	}
	eK = float64(4.294967296e+09)
	c9 = base.F64_copysign(base.F64_sub(cb, base.F64_mul(base.F64_trunc(base.F64_mul(cb, float64(2.3283064365386963e-10))), eK)), cb)
	if base.F64_lt(c9, float64(0)) != 0 {
		goto at
	}
	eL = c9
au:
	cO = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(eL))
as:
	dt = cO
	ck = cO
	goto ai
at:
	eL = base.F64_add(c9, eK)
	goto au
aj:
	lv = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = lv
	fq = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = fq
	if fq != 1 {
		goto av
	}
	du = b + 4736
aw:
	cc = *(*float64)(unsafe.Add(a, uint32(du)))
	if base.F64_lt(base.F64_abs(cc), float64(9.223372036854776e+18)) == 0 {
		goto ax
	}
	dv = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cc))
	dw = ax
ay:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = base.F64_convert_i32_s(dv & -2)
	cQ = dw
	goto ak
av:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = bp
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = br
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = be
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = ck
	lw = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = lw
	lx = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = lx
	Fn1001(m, b+4496, b+2808)
	a = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	du = b + 4496
	goto aw
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = bp
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = br
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = be
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = ck
	if 9218868437227405311 < base.I64_reinterpret_f64(cc)&9223372036854775807 {
		cP = 0
		goto az
	}
	eM = float64(4.294967296e+09)
	da = base.F64_copysign(base.F64_sub(cc, base.F64_mul(base.F64_trunc(base.F64_mul(cc, float64(2.3283064365386963e-10))), eM)), cc)
	if base.F64_lt(da, float64(0)) != 0 {
		goto aA
	}
	eN = da
aB:
	cP = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(eN))
az:
	dv = cP
	dw = cP
	goto ay
aA:
	eN = base.F64_add(da, eM)
	goto aB
b:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = ar
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = as
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = ab
	sa = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = sa
	sb = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = sb
	Fn2612(m, b+2864, b+8, 87808, 1243304)
	a = m.M
	jD = m.ExcPending
	if jD != 0 {
		goto a
	}
	gF = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = gG
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = gF
	*(*int64)(unsafe.Add(a, uint32(l6))) = gG
	cz = 0
	h = al
	i = am
	e = an
	f = ao
	p = ap
	g = aq
	q = ar
	ai = au
	ah = as
	ag = at
	goto g
i:
	*(*int64)(unsafe.Add(a, uint32(d))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = az
	if ay == 0 {
		ca = g
		goto aC
	}
	rX = *(*int64)(unsafe.Add(a, uint32(l)))
	if rX == 1 {
		eD = b + 4672
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = bg
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = ab
	eC = b + 3808
	rY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = rY
	rZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = rZ
	Fn1001(m, eC, b+216)
	a = m.M
	jy = m.ExcPending
	if jy != 0 {
		goto a
	}
	eD = eC
aD:
	cj = *(*float64)(unsafe.Add(a, uint32(eD)))
	if base.F64_lt(base.F64_abs(cj), float64(9.223372036854776e+18)) == 0 {
		goto aE
	}
	eE = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cj))
	eF = g
aF:
	*(*int64)(unsafe.Add(a, uint32(d))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = base.F64_convert_i32_u(eE & 64)
	ca = eF
aC:
	r0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = r0
	r1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = r1
	gC = *(*int64)(unsafe.Add(a, uint32(s)))
	if 1 < uint64(gC+-1) {
		goto aG
	}
	fo = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	fp = float64(0)
	if base.F64_gt(fo, fp)|base.F64_lt(fo, fp) == 1 {
		goto F
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = bg
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = ab
	r6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = r6
	r7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = r7
	Fn2612(m, b+3776, b+168, 4488, 1242080)
	a = m.M
	jB = m.ExcPending
	if jB != 0 {
		goto a
	}
	gD = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = gE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = bg
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = ab
	r8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = r8
	r9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = r9
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = gE
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gD
	Fn789(m, b+3760, l2, b+152, b+136)
	a = m.M
	jC = m.ExcPending
	if jC != 0 {
		goto a
	}
	al = h
	am = i
	an = e
	ao = f
	ap = p
	aq = ca
	ar = bg
	au = az
	as = ay
	at = bh
	goto b
h:
	jw = 0
	jx = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, _consts[89])) = jx + -1
	bg = c5
	az = ai
	ay = ah
	bh = ag
	goto i
aH:
	jv = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if jv == 0 {
		goto aI
	}
	rV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = rV
	rW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = rW
aJ:
	m.G0 = b + 5024
	return
aK:
	jp = *(*int32)(unsafe.Add(a, uint32(c)))
	if jp == 6 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = ab
	jq = Fn2579(m, j, l2)
	a = m.M
	jr = m.ExcPending
	if jr != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = base.F64_convert_i32_u(jq)
aL:
	bO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = ab
	rJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = rJ
	rK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = rK
	rL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = rL
	rM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = rM
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = bO
	rN = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = rN
	rO = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = rO
	rP = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = rP
	rQ = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = rQ
	Fn840(m, b+2992, b+1928, l2, b+1912, b+1896, b+1880, b+1864, b+1848)
	a = m.M
	js = m.ExcPending
	if js != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = ab
	rR = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = rR
	rS = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = rS
	Fn2612(m, b+2976, b+1832, 4488, 1243160)
	a = m.M
	jt = m.ExcPending
	if jt != 0 {
		goto a
	}
	gz = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = gA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = ab
	rT = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = rT
	rU = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = rU
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = gA
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = gz
	Fn789(m, b+2960, l2, b+1816, b+1800)
	a = m.M
	ju = m.ExcPending
	if ju != 0 {
		goto a
	}
	al = h
	am = i
	an = e
	ao = f
	ap = p
	aq = g
	ar = q
	au = ad
	as = ac
	at = ae
	goto b
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = ab
	rl = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = rl
	rm = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = rm
	Fn2612(m, b+3136, b+2152, 87936, 1243016)
	a = m.M
	jg = m.ExcPending
	if jg != 0 {
		goto a
	}
	rn = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = rn
	ro = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ro
	*(*int64)(unsafe.Add(a, uint32(T))) = 7
	gv = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = gv
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = s
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = ab
	rp = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = rp
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = gv
	rq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = rq
	rr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = rr
	cw = b + 2136
	b9 = b + 2120
	jh = m.G0
	bD = jh - 32
	m.G0 = bD
	gw = *(*int64)(unsafe.Add(a, uint32(cw)+8))
	if gw != 1 {
		goto aN
	}
	rs = *(*int64)(unsafe.Add(a, uint32(b9)+8))
	lj = *(*float64)(unsafe.Add(a, uint32(cw)))
	lk = *(*float64)(unsafe.Add(a, uint32(b9)))
	cx = base.B2i32(rs == 1) & base.F64_eq(lj, lk)
k:
	m.G0 = bD + 32
	*(*int64)(unsafe.Add(a, uint32(k))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = base.F64_convert_i32_s(cx)
	if cx == 0 {
		goto aO
	}
	jj = *(*int32)(unsafe.Add(a, uint32(c)))
	if jj == 6 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = ab
	jk = Fn2579(m, j, l2)
	a = m.M
	jl = m.ExcPending
	if jl != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = base.F64_convert_i32_u(jk)
aP:
	bN = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = ab
	rx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = rx
	ry = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = ry
	rz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = rz
	rA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = rA
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = bN
	rB = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = rB
	rC = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = rC
	rD = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = rD
	rE = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = rE
	Fn840(m, b+3072, b+2104, l2, b+2088, b+2072, b+2056, b+2040, b+2024)
	a = m.M
	jm = m.ExcPending
	if jm != 0 {
		goto a
	}
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = ab
	rF = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = rF
	rG = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = rG
	Fn2612(m, b+3056, b+2008, 4488, 1243088)
	a = m.M
	jn = m.ExcPending
	if jn != 0 {
		goto a
	}
	gx = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = gy
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = ab
	rH = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = rH
	rI = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = rI
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = gy
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = gx
	Fn789(m, b+3040, l2, b+1992, b+1976)
	a = m.M
	jo = m.ExcPending
	if jo != 0 {
		goto a
	}
	al = h
	am = i
	an = e
	ao = f
	ap = p
	aq = g
	ar = q
	au = ad
	as = ac
	at = ae
	goto b
aQ:
	i9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if i9 == 6 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = ab
	ja = Fn2579(m, j, l2)
	a = m.M
	jb = m.ExcPending
	if jb != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = base.F64_convert_i32_u(ja)
aR:
	bM = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = ab
	q2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = q2
	q3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = q3
	q4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = q4
	q5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = q5
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = bM
	q6 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = q6
	q7 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = q7
	q8 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = q8
	q9 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = q9
	Fn840(m, b+3184, b+2344, l2, b+2328, b+2312, b+2296, b+2280, b+2264)
	a = m.M
	jc = m.ExcPending
	if jc != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ad
	if ac == 0 {
		bV = h
		goto aS
	}
	ra = *(*int64)(unsafe.Add(a, uint32(l)))
	if ra == 1 {
		ex = b + 4672
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = ab
	ew = b + 3168
	rb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = rb
	rc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = rc
	Fn1001(m, ew, b+2248)
	a = m.M
	jd = m.ExcPending
	if jd != 0 {
		goto a
	}
	ex = ew
aT:
	ci = *(*float64)(unsafe.Add(a, uint32(ex)))
	if base.F64_lt(base.F64_abs(ci), float64(9.223372036854776e+18)) == 0 {
		goto aU
	}
	ey = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ci))
	ez = h
aV:
	*(*int64)(unsafe.Add(a, uint32(d))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = base.F64_convert_i32_u(ey & 4)
	bV = ez
aS:
	rd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = rd
	re = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = re
	gu = *(*int64)(unsafe.Add(a, uint32(B)))
	if 1 < uint64(gu+-1) {
		goto aW
	}
	fk = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	fl = float64(0)
	if base.F64_gt(fk, fl)|base.F64_lt(fk, fl) == 1 {
		goto G
	}
	al = bV
	am = i
	an = e
	ao = f
	ap = p
	aq = g
	ar = q
	au = ad
	as = ac
	at = ae
	goto b
aX:
	i2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if i2 == 6 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = ab
	i3 = Fn2579(m, j, l2)
	a = m.M
	i4 = m.ExcPending
	if i4 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = base.F64_convert_i32_u(i3)
aY:
	bL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = ab
	qJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = qJ
	qK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = qK
	qL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = qL
	qM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = qM
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = bL
	qN = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = qN
	qO = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = qO
	qP = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = qP
	qQ = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = qQ
	Fn840(m, b+3264, b+2536, l2, b+2520, b+2504, b+2488, b+2472, b+2456)
	a = m.M
	i5 = m.ExcPending
	if i5 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ad
	if ac == 0 {
		bU = i
		goto aZ
	}
	qR = *(*int64)(unsafe.Add(a, uint32(l)))
	if qR == 1 {
		et = b + 4672
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = ab
	es = b + 3248
	qS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = qS
	qT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = qT
	Fn1001(m, es, b+2440)
	a = m.M
	i6 = m.ExcPending
	if i6 != 0 {
		goto a
	}
	et = es
a0:
	ch = *(*float64)(unsafe.Add(a, uint32(et)))
	if base.F64_lt(base.F64_abs(ch), float64(9.223372036854776e+18)) == 0 {
		goto a1
	}
	eu = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ch))
	ev = i
a2:
	*(*int64)(unsafe.Add(a, uint32(d))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = base.F64_convert_i32_u(eu & 4)
	bU = ev
aZ:
	qU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = qU
	qV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = qV
	gt = *(*int64)(unsafe.Add(a, uint32(C)))
	if 1 < uint64(gt+-1) {
		goto a3
	}
	fg = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	fh = float64(0)
	if base.F64_gt(fg, fh)|base.F64_lt(fg, fh) == 1 {
		goto H
	}
	al = h
	am = bU
	an = e
	ao = f
	ap = p
	aq = g
	ar = q
	au = ad
	as = ac
	at = ae
	goto b
a4:
	iY = *(*int32)(unsafe.Add(a, uint32(c)))
	if iY == 6 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = ab
	iZ = Fn2579(m, j, l2)
	a = m.M
	i0 = m.ExcPending
	if i0 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = base.F64_convert_i32_u(iZ)
a5:
	bK = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = ab
	qB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = qB
	qC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = qC
	qD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = qD
	qE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = qE
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = bK
	qF = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = qF
	qG = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = qG
	qH = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = qH
	qI = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = qI
	Fn840(m, b+3312, b+2664, l2, b+2648, b+2632, b+2616, b+2600, b+2584)
	a = m.M
	i1 = m.ExcPending
	if i1 != 0 {
		goto a
	}
	al = h
	am = i
	an = e
	ao = f
	ap = p
	aq = g
	ar = q
	au = ad
	as = ac
	at = ae
	goto b
I:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = cM
	*(*int64)(unsafe.Add(a, uint32(N))) = cN
	if 1 < uint64(cN+-1) {
		goto a6
	}
	e7 = float64(0)
	if base.F64_gt(cM, e7)|base.F64_lt(cM, e7) != 1 {
		goto l
	}
J:
	iM = *(*int32)(unsafe.Add(a, uint32(c)))
	if iM == 6 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = ab
	iN = Fn2579(m, j, l2)
	a = m.M
	iO = m.ExcPending
	if iO != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = base.F64_convert_i32_u(iN)
a7:
	bJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = ab
	p4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = p4
	p5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = p5
	p6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = p6
	p7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = p7
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = bJ
	p8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = p8
	p9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = p9
	qa = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = qa
	qb = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = qb
	Fn840(m, b+3440, b+1416, l2, b+1400, b+1384, b+1368, b+1352, b+1336)
	a = m.M
	iP = m.ExcPending
	if iP != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ad
	if ac == 0 {
		goto a8
	}
	*(*int64)(unsafe.Add(a, uint32(L))) = 7
	gm = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = gm
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = ab
	qc = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = qc
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = gm
	qd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = qd
	qe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = qe
	cv = b + 1320
	b8 = b + 1304
	iQ = m.G0
	bB = iQ - 32
	m.G0 = bB
	gn = *(*int64)(unsafe.Add(a, uint32(cv)+8))
	if gn != 1 {
		goto a9
	}
	qf = *(*int64)(unsafe.Add(a, uint32(b8)+8))
	lf = *(*float64)(unsafe.Add(a, uint32(cv)))
	lg = *(*float64)(unsafe.Add(a, uint32(b8)))
	cL = base.B2i32(qf == 1) & base.F64_eq(lf, lg)
m:
	m.G0 = bB + 32
	*(*int64)(unsafe.Add(a, uint32(d))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = base.F64_convert_i32_s(cL)
a8:
	qk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = qk
	ql = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ql
	gp = *(*int64)(unsafe.Add(a, uint32(z)))
	if 1 < uint64(gp+-1) {
		goto ba
	}
	e8 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	e9 = float64(0)
	if base.F64_gt(e8, e9)|base.F64_lt(e8, e9) == 1 {
		goto K
	}
	bC = e
n:
	qr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = qr
	qs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = qs
	gq = *(*int64)(unsafe.Add(a, uint32(y)))
	if 1 < uint64(gq+-1) {
		goto bb
	}
	fc = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	fd = float64(0)
	if base.F64_gt(fc, fd)|base.F64_lt(fc, fd) == 1 {
		goto L
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = ab
	qx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = qx
	qy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = qy
	Fn2612(m, b+3376, b+1224, 4488, 1242944)
	a = m.M
	iW = m.ExcPending
	if iW != 0 {
		goto a
	}
	gr = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = gs
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = ab
	qz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = qz
	qA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = qA
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = gs
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = gr
	Fn789(m, b+3360, l2, b+1208, b+1192)
	a = m.M
	iX = m.ExcPending
	if iX != 0 {
		goto a
	}
	al = h
	am = i
	an = bC
	ao = f
	ap = p
	aq = g
	ar = q
	au = ad
	as = ac
	at = ae
	goto b
M:
	pP = *(*int64)(unsafe.Add(a, uint32(o)))
	le = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	cM = le
	cN = pP
	goto I
p:
	gl = int64(*(*uint8)(unsafe.Add(a, uint32(O))))
	*(*int64)(unsafe.Add(a, uint32(o))) = gl
	e6 = *(*float64)(unsafe.Add(a, uint32(P)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = e6
	cM = e6
	cN = gl
	goto I
bc:
	if fz == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = ab
	pN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = pN
	pO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = pO
	iG = Fn2487(m, b+1544)
	a = m.M
	if iG != 0 {
		goto M
	}
	goto p
N:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = ab
	pL = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = pL
	pM = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = pM
	Fn831(m, b+3552, l2, b+1176)
	a = m.M
	iF = m.ExcPending
	if iF != 0 {
		goto a
	}
	al = h
	am = i
	an = e
	ao = f
	ap = p
	aq = g
	ar = q
	au = ad
	as = ac
	at = ae
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = ab
	o6 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = o6
	o7 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = o7
	Fn2612(m, b+3712, b+1128, 87784, 1242152)
	a = m.M
	iq = m.ExcPending
	if iq != 0 {
		goto a
	}
	o8 = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = o8
	o9 = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = o9
	pa = *(*int64)(unsafe.Add(a, uint32(d)))
	lb = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(k))) = 2
	eh = base.B2i32(pa != 1) | base.F64_ne(lb, float64(5))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = base.F64_convert_i32_u(eh)
	if eh != 1 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = ab
	pb = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = pb
	pc = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = pc
	Fn2612(m, b+3696, b+1112, 87784, 1242224)
	a = m.M
	ir = m.ExcPending
	if ir != 0 {
		goto a
	}
	pd = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = pd
	pe = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = pe
	pf = *(*int64)(unsafe.Add(a, uint32(o)))
	lc = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(k))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = base.F64_convert_i32_u(base.B2i32(pf != 1) | base.F64_ne(lc, float64(27)))
bd:
	pg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = pg
	ph = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ph
	gg = *(*int64)(unsafe.Add(a, uint32(x)))
	if 1 < uint64(gg+-1) {
		goto be
	}
	eY = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	eZ = float64(0)
	if base.F64_gt(eY, eZ)|base.F64_lt(eY, eZ) != 1 {
		goto q
	}
O:
	iu = *(*int32)(unsafe.Add(a, uint32(c)))
	if iu == 6 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = ab
	iv = Fn2579(m, j, l2)
	a = m.M
	iw = m.ExcPending
	if iw != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = base.F64_convert_i32_u(iv)
bf:
	bI = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = ab
	pm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = pm
	pn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = pn
	po = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = po
	pp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = pp
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = bI
	pq = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = pq
	pr = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = pr
	ps = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ps
	pt = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = pt
	Fn840(m, b+3632, b+1064, l2, b+1048, b+1032, b+1016, b+1000, b+984)
	a = m.M
	ix = m.ExcPending
	if ix != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ad
	if ac == 0 {
		goto bg
	}
	iy = *(*int32)(unsafe.Add(a, uint32(E)))
	ld = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = base.F64_convert_i32_u(base.B2i32(iy == 7) & base.B2i32(base.I32_trunc_sat_f64_u(ld) == 0))
bg:
	pu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = pu
	pv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = pv
	gh = *(*int64)(unsafe.Add(a, uint32(w)))
	if 1 < uint64(gh+-1) {
		goto bh
	}
	e0 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	e1 = float64(0)
	if base.F64_gt(e0, e1)|base.F64_lt(e0, e1) == 1 {
		goto P
	}
	bA = f
r:
	pB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = pB
	pC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = pC
	gi = *(*int64)(unsafe.Add(a, uint32(v)))
	if 1 < uint64(gi+-1) {
		goto bi
	}
	e4 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	e5 = float64(0)
	if base.F64_gt(e4, e5)|base.F64_lt(e4, e5) == 1 {
		goto Q
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = ab
	pH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = pH
	pI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = pI
	Fn2612(m, b+3584, b+904, 4488, 1242584)
	a = m.M
	iD = m.ExcPending
	if iD != 0 {
		goto a
	}
	gj = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = gk
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = ab
	pJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = pJ
	pK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = pK
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = gk
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = gj
	Fn789(m, b+3568, l2, b+888, b+872)
	a = m.M
	iE = m.ExcPending
	if iE != 0 {
		goto a
	}
	al = h
	am = i
	an = e
	ao = bA
	ap = av
	aq = g
	ar = q
	au = ad
	as = ac
	at = ae
	goto b
R:
	if dl == 1 {
		ed = l7
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = ab
	ec = b + 3744
	o2 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = o2
	o3 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = o3
	Fn1001(m, ec, b+1160)
	a = m.M
	io = m.ExcPending
	if io != 0 {
		goto a
	}
	ed = ec
bj:
	ce = *(*float64)(unsafe.Add(a, uint32(ed)))
	if base.F64_lt(base.F64_abs(ce), float64(9.223372036854776e+18)) == 0 {
		goto bk
	}
	ee = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ce))
	cK = p
bl:
	*(*int64)(unsafe.Add(a, uint32(d))) = 2
	ef = 1
	eg = int32(uint32(ee)>>(uint(ef)%32)) & ef
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = base.F64_convert_i32_u(eg)
	if eg == 0 {
		av = cK
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = ab
	o4 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = o4
	o5 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = o5
	Fn835(m, b+3728, l2, b+1144)
	a = m.M
	ip = m.ExcPending
	if ip != 0 {
		goto a
	}
	av = cK
	goto d
t:
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = f2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = f1
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = f2
	Fn2612(m, b+4064, b+584, 87960, 1241576)
	a = m.M
	hQ = m.ExcPending
	if hQ != 0 {
		goto a
	}
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = f4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = f3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = f4
	hR = *(*int32)(unsafe.Add(a, uint32(n)))
	if hR != 7 {
		goto bm
	}
	k3 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	if base.I32_trunc_sat_f64_u(k3) == 0 {
		bg = q
		az = bW
		ay = bR
		bh = bS
		goto i
	}
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = ab
	n1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = n1
	n2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = n2
	Fn2612(m, b+4048, b+568, 87856, 1241648)
	a = m.M
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	hT = 0
	d3 = *(*int32)(unsafe.Add(a, _consts[89]))
	d4 = d3 + 1
	*(*int32)(unsafe.Add(a, _consts[89])) = d4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+4056))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+4048))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = f6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = f5
	hU = *(*int32)(unsafe.Add(a, _consts[91]))
	if d3 < hU {
		d8 = d4
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = ab
	hV = 0
	d5 = *(*int32)(unsafe.Add(a, _consts[89]))
	cW = *(*int32)(unsafe.Add(a, _consts[91]))
	if d5 <= cW {
		d6 = cW
		goto bn
	}
	cX = cW
bo:
	if cX != 0 {
		goto bp
	}
	ct = 8
bq:
	if ct < d5 {
		cX = ct
		goto bo
	}
	*(*int32)(unsafe.Add(a, _consts[91])) = ct
	d6 = ct
bn:
	hW = 0
	hX = *(*int32)(unsafe.Add(a, _consts[92]))
	d7 = Fn906(m, hX, d6*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[92])) = d7
	if d7 != 0 {
		goto br
	}
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
am:
	if cA != 0 {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = ab
	nP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = nP
	nQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = nQ
	Fn2612(m, b+4128, b+632, 99008, 1241432)
	a = m.M
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	fX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = fY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = fX
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = fY
	nR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = nR
	nS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = nS
	Fn1693(m, b+4112, b+616, b+600)
	a = m.M
	hJ = m.ExcPending
	if hJ != 0 {
		goto a
	}
	hK = 0
	hL = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, _consts[89])) = hL + -1
	bW = ai
	bR = ah
	bS = ag
	goto t
al:
	gO = *(*int32)(unsafe.Add(a, uint32(F)))
	if gO != 7 {
		goto bt
	}
	kx = *(*float64)(unsafe.Add(a, uint32(l6)))
	if base.I32_trunc_sat_f64_u(kx) == 0 {
		goto aH
	}
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = ab
	lC = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = lC
	lD = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = lD
	Fn2612(m, b+4464, b+2776, 87824, 1241072)
	a = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	ft = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = fu
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = fu
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ft
	lE = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = lE
	lF = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = lF
	lG = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = lG
	lH = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = lH
	gQ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if gQ != 9 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = ab
	lI = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = lI
	lJ = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = lJ
	Fn1099(m, b+4448, b+2744)
	a = m.M
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	lK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = lK
	lL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = lL
bv:
	lQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = lQ
	lR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = lR
	dl = *(*int64)(unsafe.Add(a, uint32(Y)))
	gT = base.B2i32(dl == 1)
	if dl == 1 {
		dC = l7
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = ab
	dB = b + 4416
	lS = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = lS
	lT = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = lT
	Fn1001(m, dB, b+2728)
	a = m.M
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	dC = dB
bw:
	cd = *(*float64)(unsafe.Add(a, uint32(dC)))
	if base.F64_lt(base.F64_abs(cd), float64(9.223372036854776e+18)) == 0 {
		goto bx
	}
	dD = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cd))
	ae = ag
by:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = y
	ac = dD & 1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ac
	ad = base.F64_convert_i32_u(ac)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = ab
	lU = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = lU
	lV = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = lV
	Fn2612(m, b+4400, b+2712, 87784, 1241216)
	a = m.M
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	lW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = lW
	lX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = lX
	bi = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	aA = *(*int64)(unsafe.Add(a, uint32(D)))
	if aA != 1 {
		goto bz
	}
	if base.F64_eq(bi, float64(0)) != 0 {
		goto c
	}
	if base.F64_eq(bi, float64(11)) != 0 {
		goto c
	}
	if base.F64_eq(bi, float64(15)) != 0 {
		goto c
	}
	if base.F64_eq(bi, float64(1)) != 0 {
		goto T
	}
	if base.F64_eq(bi, float64(27)) != 0 {
		goto R
	}
	if base.F64_eq(bi, float64(5)) != 0 {
		av = p
		goto d
	}
	if base.F64_eq(bi, float64(6)) != 0 {
		goto N
	}
	if base.F64_ne(bi, float64(26)) != 0 {
		goto u
	}
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = ab
	lY = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = lY
	lZ = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = lZ
	Fn2612(m, b+3536, b+1608, 87856, 1242656)
	a = m.M
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	fv = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = fw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = fw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = fv
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = ab
	l8 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = l8
	l9 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = l9
	Fn2612(m, b+3520, b+1592, 87936, 1242728)
	a = m.M
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	ma = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = ma
	mb = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = mb
	gZ = *(*int32)(unsafe.Add(a, uint32(d)))
	ky = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(k))) = 2
	dc = base.F64_convert_i32_u(base.B2i32(gZ != 7) | base.B2i32(base.I32_trunc_sat_f64_u(ky) != 0))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = dc
	eQ = float64(0)
	if base.F64_gt(dc, eQ)|base.F64_lt(dc, eQ) != 0 {
		goto bB
	}
	*(*int64)(unsafe.Add(a, uint32(Q))) = 7
	fx = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = fx
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = ab
	mc = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = mc
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = fx
	md = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = md
	me = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = me
	cl = b + 1576
	b0 = b + 1560
	g0 = m.G0
	bt = g0 - 32
	m.G0 = bt
	fy = *(*int64)(unsafe.Add(a, uint32(cl)+8))
	if fy != 1 {
		goto bC
	}
	mf = *(*int64)(unsafe.Add(a, uint32(b0)+8))
	kz = *(*float64)(unsafe.Add(a, uint32(cl)))
	kA = *(*float64)(unsafe.Add(a, uint32(b0)))
	cB = base.B2i32(mf == 1) & base.F64_eq(kz, kA)
v:
	m.G0 = bt + 32
	*(*int64)(unsafe.Add(a, uint32(k))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = base.F64_convert_i32_s(cB)
bB:
	mk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = mk
	ml = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ml
	fz = *(*int64)(unsafe.Add(a, uint32(A)))
	if 1 < uint64(fz+-1) {
		goto bc
	}
	eR = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	eS = float64(0)
	if base.F64_gt(eR, eS)|base.F64_lt(eR, eS) == 1 {
		goto M
	}
	goto p
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = ab
	lM = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = lM
	lN = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = lN
	Fn2612(m, b+4432, b+2760, 32800, 1241144)
	a = m.M
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	lO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = lO
	lP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = lP
	goto bv
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = ab
	if 9218868437227405311 < base.I64_reinterpret_f64(cd)&9223372036854775807 {
		cS = 0
		goto bD
	}
	eO = float64(4.294967296e+09)
	db = base.F64_copysign(base.F64_sub(cd, base.F64_mul(base.F64_trunc(base.F64_mul(cd, float64(2.3283064365386963e-10))), eO)), cd)
	if base.F64_lt(db, float64(0)) != 0 {
		goto bE
	}
	eP = db
bF:
	cS = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(eP))
bD:
	dD = cS
	ae = cS
	goto by
bE:
	eP = base.F64_add(db, eO)
	goto bF
T:
	hp = *(*int32)(unsafe.Add(a, uint32(c)))
	if hp == 6 {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = ab
	hq = Fn2579(m, j, l2)
	a = m.M
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = base.F64_convert_i32_u(hq)
bG:
	bH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = ab
	nu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = nu
	nv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = nv
	nw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = nw
	nx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = nx
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bH
	ny = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ny
	nz = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = nz
	nA = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = nA
	nB = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = nB
	Fn840(m, b+4192, b+856, l2, b+840, b+824, b+808, b+792, b+776)
	a = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	nC = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = nC
	nD = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = nD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = ab
	nE = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = nE
	nF = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = nF
	Fn2612(m, b+4176, b+760, 87856, 1241288)
	a = m.M
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	dm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = dn
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = dm
	Fn2612(m, b+4160, b+744, 99008, 1241360)
	a = m.M
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
	nG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = nG
	nH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = nH
	dS = *(*int32)(unsafe.Add(a, uint32(d)))
	if dS != 33 {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = ab
	nI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = nI
	nJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = nJ
	hv = 0
	hw = m.G0
	ak = hw - 48
	m.G0 = ak
	dT = *(*int32)(unsafe.Add(a, _consts[88]))
	k1 = *(*float64)(unsafe.Add(a, uint32(b+728)))
	cT = dT + base.I32_trunc_sat_f64_u(k1)
	hx = *(*int32)(unsafe.Add(a, uint32(cT)))
	if hx == hv {
		goto bI
	}
	hy = *(*int32)(unsafe.Add(a, uint32(cT)+8))
	if hy != 0 {
		goto bJ
	}
bI:
	fU = 0
	*(*int64)(unsafe.Add(a, uint32(ak)+40)) = fU
	*(*int64)(unsafe.Add(a, uint32(ak)+32)) = fU
e:
	fW = *(*int64)(unsafe.Add(a, uint32(ak)+40))
	*(*int64)(unsafe.Add(a, uint32(ak)+24)) = fW
	nK = *(*int64)(unsafe.Add(a, uint32(ak)+32))
	*(*int64)(unsafe.Add(a, uint32(ak)+16)) = nK
	dU = base.I32_wrap_i64(fW)
	if dU == 33 {
		goto bK
	}
	if dU != 6 {
		goto bL
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = 4665034322607079424
U:
	m.G0 = ak + 48
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = ab
	nN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = nN
	nO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = nO
	hA = Fn2593(m, b+712, 7560, 8)
	a = m.M
	dd = base.F64_convert_i32_s(hA)
bM:
	*(*int64)(unsafe.Add(a, uint32(k))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = dd
	if base.F64_eq(dd, float64(0)) != 0 {
		bW = ad
		bR = ac
		bS = ae
		goto t
	}
	hB = 0
	dV = *(*int32)(unsafe.Add(a, _consts[89]))
	dW = dV + 1
	*(*int32)(unsafe.Add(a, _consts[89])) = dW
	hC = *(*int32)(unsafe.Add(a, _consts[91]))
	if dV < hC {
		d0 = dW
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = ab
	hD = 0
	dX = *(*int32)(unsafe.Add(a, _consts[89]))
	cU = *(*int32)(unsafe.Add(a, _consts[91]))
	if dX <= cU {
		dY = cU
		goto bN
	}
	cV = cU
bO:
	if cV != 0 {
		goto bP
	}
	cs = 8
bQ:
	if cs < dX {
		cV = cs
		goto bO
	}
	*(*int32)(unsafe.Add(a, _consts[91])) = cs
	dY = cs
bN:
	hE = 0
	hF = *(*int32)(unsafe.Add(a, _consts[92]))
	dZ = Fn906(m, hF, dY*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[92])) = dZ
	if dZ != 0 {
		goto bR
	}
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	hk = *(*int32)(unsafe.Add(a, uint32(c)))
	if hk == 6 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = ab
	hl = Fn2579(m, j, l2)
	a = m.M
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = base.F64_convert_i32_u(hl)
bS:
	bG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = ab
	nk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = nk
	nl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = nl
	nm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = nm
	nn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = nn
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bG
	no = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = no
	np = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = np
	nq = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = nq
	nr = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = nr
	Fn840(m, b+4256, b+120, l2, b+104, b+88, b+72, b+56, b+40)
	a = m.M
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = ab
	ns = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ns
	nt = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = nt
	Fn828(m, b+4240, l2, float64(4), b+24)
	a = m.M
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	al = h
	am = i
	an = e
	ao = f
	ap = p
	aq = g
	ar = q
	au = ad
	as = ac
	at = ae
	goto b
u:
	fA = 1
	*(*int64)(unsafe.Add(a, uint32(X))) = fA
	fB = 4622945017495814144
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = fB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = ab
	mm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = mm
	mn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = mn
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = fB
	mo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = mo
	cm = b + 2696
	b1 = b + 2680
	g2 = m.G0
	bu = g2 - 32
	m.G0 = bu
	fC = *(*int64)(unsafe.Add(a, uint32(cm)+8))
	if fC != fA {
		goto bT
	}
	mp = *(*int64)(unsafe.Add(a, uint32(b1)+8))
	kD = *(*float64)(unsafe.Add(a, uint32(cm)))
	kE = *(*float64)(unsafe.Add(a, uint32(b1)))
	cC = base.B2i32(mp == 1) & base.F64_eq(kD, kE)
w:
	m.G0 = bu + 32
	if cC != 0 {
		goto a4
	}
	fD = 1
	*(*int64)(unsafe.Add(a, uint32(W))) = fD
	fE = 4629418941960159232
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = fE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = ab
	mu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = mu
	mv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = mv
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = fE
	mw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = mw
	cn = b + 2568
	b2 = b + 2552
	g4 = m.G0
	bv = g4 - 32
	m.G0 = bv
	fF = *(*int64)(unsafe.Add(a, uint32(cn)+8))
	if fF != fD {
		goto bU
	}
	mx = *(*int64)(unsafe.Add(a, uint32(b2)+8))
	kH = *(*float64)(unsafe.Add(a, uint32(cn)))
	kI = *(*float64)(unsafe.Add(a, uint32(b2)))
	cD = base.B2i32(mx == 1) & base.F64_eq(kH, kI)
x:
	m.G0 = bv + 32
	if cD != 0 {
		goto aX
	}
	fG = 1
	*(*int64)(unsafe.Add(a, uint32(V))) = fG
	fH = 4623507967449235456
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = fH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = ab
	mC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = mC
	mD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = mD
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = fH
	mE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = mE
	co = b + 2376
	b3 = b + 2360
	g6 = m.G0
	bw = g6 - 32
	m.G0 = bw
	fI = *(*int64)(unsafe.Add(a, uint32(co)+8))
	if fI != fG {
		goto bV
	}
	mF = *(*int64)(unsafe.Add(a, uint32(b3)+8))
	kL = *(*float64)(unsafe.Add(a, uint32(co)))
	kM = *(*float64)(unsafe.Add(a, uint32(b3)))
	cE = base.B2i32(mF == 1) & base.F64_eq(kL, kM)
y:
	m.G0 = bw + 32
	if cE != 0 {
		goto aQ
	}
	fJ = 1
	*(*int64)(unsafe.Add(a, uint32(U))) = fJ
	fK = 4626885667169763328
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = fK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = ab
	mK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = mK
	mL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = mL
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = fK
	mM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = mM
	cp = b + 2184
	b4 = b + 2168
	g8 = m.G0
	bx = g8 - 32
	m.G0 = bx
	fL = *(*int64)(unsafe.Add(a, uint32(cp)+8))
	if fL != fJ {
		goto bW
	}
	mN = *(*int64)(unsafe.Add(a, uint32(b4)+8))
	kP = *(*float64)(unsafe.Add(a, uint32(cp)))
	kQ = *(*float64)(unsafe.Add(a, uint32(b4)))
	cF = base.B2i32(mN == 1) & base.F64_eq(kP, kQ)
z:
	m.G0 = bx + 32
	if cF != 0 {
		goto aM
	}
	fM = 1
	*(*int64)(unsafe.Add(a, uint32(S))) = fM
	fN = 4629137466983448576
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = fN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = ab
	mS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = mS
	mT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = mT
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = fN
	mU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = mU
	cq = b + 1960
	b5 = b + 1944
	ha = m.G0
	by = ha - 32
	m.G0 = by
	fO = *(*int64)(unsafe.Add(a, uint32(cq)+8))
	if fO != fM {
		goto bX
	}
	mV = *(*int64)(unsafe.Add(a, uint32(b5)+8))
	kT = *(*float64)(unsafe.Add(a, uint32(cq)))
	kU = *(*float64)(unsafe.Add(a, uint32(b5)))
	cG = base.B2i32(mV == 1) & base.F64_eq(kT, kU)
A:
	m.G0 = by + 32
	if cG != 0 {
		goto aK
	}
	fP = 1
	*(*int64)(unsafe.Add(a, uint32(R))) = fP
	fQ = 4619567317775286272
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = fQ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = ab
	m0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = m0
	m1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = m1
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = fQ
	m2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = m2
	cr = b + 1784
	b6 = b + 1768
	hc = m.G0
	bz = hc - 32
	m.G0 = bz
	fR = *(*int64)(unsafe.Add(a, uint32(cr)+8))
	if fR != fP {
		goto bY
	}
	m3 = *(*int64)(unsafe.Add(a, uint32(b6)+8))
	kX = *(*float64)(unsafe.Add(a, uint32(cr)))
	kY = *(*float64)(unsafe.Add(a, uint32(b6)))
	cH = base.B2i32(m3 == 1) & base.F64_eq(kX, kY)
B:
	m.G0 = bz + 32
	if cH == 0 {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = ab
	m8 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = m8
	m9 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = m9
	Fn2612(m, b+2944, b+1752, 4488, 1243232)
	a = m.M
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	fS = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = fT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = ab
	na = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = na
	nb = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = nb
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = fT
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = fS
	Fn789(m, b+2928, l2, b+1736, b+1720)
	a = m.M
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
bZ:
	hg = *(*int32)(unsafe.Add(a, uint32(c)))
	if hg == 6 {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = ab
	hh = Fn2579(m, j, l2)
	a = m.M
	hi = m.ExcPending
	if hi != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = base.F64_convert_i32_u(hh)
b0:
	bF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = bF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = ab
	nc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = nc
	nd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = nd
	ne = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = ne
	nf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = nf
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = bF
	ng = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = ng
	nh = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = nh
	ni = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = ni
	nj = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = nj
	Fn840(m, b+2880, b+1704, l2, b+1688, b+1672, b+1656, b+1640, b+1624)
	a = m.M
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
	al = h
	am = i
	an = e
	ao = f
	ap = p
	aq = g
	ar = q
	au = ad
	as = ac
	at = ae
	goto b
bz:
	bs = base.I32_trunc_sat_f64_u(bi)
	gW = base.B2i32(base.I32_wrap_i64(aA) != 1)
	if base.I32_wrap_i64(aA) != 1 {
		goto b1
	}
	if bs == 0 {
		goto c
	}
b1:
	if base.I32_wrap_i64(aA) != 1 {
		goto b2
	}
	if bs == 11 {
		goto c
	}
b2:
	if base.I32_wrap_i64(aA) != 1 {
		goto b3
	}
	if bs == 15 {
		goto c
	}
b3:
	if base.I32_wrap_i64(aA) != 1 {
		goto b4
	}
	if bs == 1 {
		goto T
	}
b4:
	if base.I32_wrap_i64(aA) != 1 {
		goto b5
	}
	if bs == 27 {
		goto R
	}
b5:
	if base.I32_wrap_i64(aA) != 1 {
		goto b6
	}
	if bs == 5 {
		av = p
		goto d
	}
b6:
	if base.I32_wrap_i64(aA) != 1 {
		goto b7
	}
	if bs == 6 {
		goto N
	}
b7:
	if base.I32_wrap_i64(aA) != 1 {
		goto u
	}
	if bs != 26 {
		goto u
	}
	goto bA
bC:
	dE = *(*int32)(unsafe.Add(a, uint32(b0)+8))
	dF = base.I32_wrap_i64(fy)
	if dF&-129 != 67 {
		goto b8
	}
	if dE&-129 == 67 {
		mg = *(*int64)(unsafe.Add(a, uint32(cl)+8))
		*(*int64)(unsafe.Add(a, uint32(bt)+24)) = mg
		mh = *(*int64)(unsafe.Add(a, uint32(cl)))
		*(*int64)(unsafe.Add(a, uint32(bt)+16)) = mh
		mi = *(*int64)(unsafe.Add(a, uint32(b0)))
		*(*int64)(unsafe.Add(a, uint32(bt))) = mi
		mj = *(*int64)(unsafe.Add(a, uint32(b0)+8))
		*(*int64)(unsafe.Add(a, uint32(bt)+8)) = mj
		g1 = Fn2594(m, bt+16, bt)
		a = m.M
		cB = g1
		goto v
	}
b8:
	if dF != dE {
		cB = 0
		goto v
	}
	kB = *(*float64)(unsafe.Add(a, uint32(cl)))
	kC = *(*float64)(unsafe.Add(a, uint32(b0)))
	cB = base.B2i32(base.I32_trunc_sat_f64_u(kB) == base.I32_trunc_sat_f64_u(kC))
	goto v
bT:
	dG = *(*int32)(unsafe.Add(a, uint32(b1)+8))
	dH = base.I32_wrap_i64(fC)
	if dH&-129 != 67 {
		goto b9
	}
	if dG&-129 == 67 {
		mq = *(*int64)(unsafe.Add(a, uint32(cm)+8))
		*(*int64)(unsafe.Add(a, uint32(bu)+24)) = mq
		mr = *(*int64)(unsafe.Add(a, uint32(cm)))
		*(*int64)(unsafe.Add(a, uint32(bu)+16)) = mr
		ms = *(*int64)(unsafe.Add(a, uint32(b1)))
		*(*int64)(unsafe.Add(a, uint32(bu))) = ms
		mt = *(*int64)(unsafe.Add(a, uint32(b1)+8))
		*(*int64)(unsafe.Add(a, uint32(bu)+8)) = mt
		g3 = Fn2594(m, bu+16, bu)
		a = m.M
		cC = g3
		goto w
	}
b9:
	if dH != dG {
		cC = 0
		goto w
	}
	kF = *(*float64)(unsafe.Add(a, uint32(cm)))
	kG = *(*float64)(unsafe.Add(a, uint32(b1)))
	cC = base.B2i32(base.I32_trunc_sat_f64_u(kF) == base.I32_trunc_sat_f64_u(kG))
	goto w
bU:
	dI = *(*int32)(unsafe.Add(a, uint32(b2)+8))
	dJ = base.I32_wrap_i64(fF)
	if dJ&-129 != 67 {
		goto ca
	}
	if dI&-129 == 67 {
		my = *(*int64)(unsafe.Add(a, uint32(cn)+8))
		*(*int64)(unsafe.Add(a, uint32(bv)+24)) = my
		mz = *(*int64)(unsafe.Add(a, uint32(cn)))
		*(*int64)(unsafe.Add(a, uint32(bv)+16)) = mz
		mA = *(*int64)(unsafe.Add(a, uint32(b2)))
		*(*int64)(unsafe.Add(a, uint32(bv))) = mA
		mB = *(*int64)(unsafe.Add(a, uint32(b2)+8))
		*(*int64)(unsafe.Add(a, uint32(bv)+8)) = mB
		g5 = Fn2594(m, bv+16, bv)
		a = m.M
		cD = g5
		goto x
	}
ca:
	if dJ != dI {
		cD = 0
		goto x
	}
	kJ = *(*float64)(unsafe.Add(a, uint32(cn)))
	kK = *(*float64)(unsafe.Add(a, uint32(b2)))
	cD = base.B2i32(base.I32_trunc_sat_f64_u(kJ) == base.I32_trunc_sat_f64_u(kK))
	goto x
bV:
	dK = *(*int32)(unsafe.Add(a, uint32(b3)+8))
	dL = base.I32_wrap_i64(fI)
	if dL&-129 != 67 {
		goto cb
	}
	if dK&-129 == 67 {
		mG = *(*int64)(unsafe.Add(a, uint32(co)+8))
		*(*int64)(unsafe.Add(a, uint32(bw)+24)) = mG
		mH = *(*int64)(unsafe.Add(a, uint32(co)))
		*(*int64)(unsafe.Add(a, uint32(bw)+16)) = mH
		mI = *(*int64)(unsafe.Add(a, uint32(b3)))
		*(*int64)(unsafe.Add(a, uint32(bw))) = mI
		mJ = *(*int64)(unsafe.Add(a, uint32(b3)+8))
		*(*int64)(unsafe.Add(a, uint32(bw)+8)) = mJ
		g7 = Fn2594(m, bw+16, bw)
		a = m.M
		cE = g7
		goto y
	}
cb:
	if dL != dK {
		cE = 0
		goto y
	}
	kN = *(*float64)(unsafe.Add(a, uint32(co)))
	kO = *(*float64)(unsafe.Add(a, uint32(b3)))
	cE = base.B2i32(base.I32_trunc_sat_f64_u(kN) == base.I32_trunc_sat_f64_u(kO))
	goto y
bW:
	dM = *(*int32)(unsafe.Add(a, uint32(b4)+8))
	dN = base.I32_wrap_i64(fL)
	if dN&-129 != 67 {
		goto cc
	}
	if dM&-129 == 67 {
		mO = *(*int64)(unsafe.Add(a, uint32(cp)+8))
		*(*int64)(unsafe.Add(a, uint32(bx)+24)) = mO
		mP = *(*int64)(unsafe.Add(a, uint32(cp)))
		*(*int64)(unsafe.Add(a, uint32(bx)+16)) = mP
		mQ = *(*int64)(unsafe.Add(a, uint32(b4)))
		*(*int64)(unsafe.Add(a, uint32(bx))) = mQ
		mR = *(*int64)(unsafe.Add(a, uint32(b4)+8))
		*(*int64)(unsafe.Add(a, uint32(bx)+8)) = mR
		g9 = Fn2594(m, bx+16, bx)
		a = m.M
		cF = g9
		goto z
	}
cc:
	if dN != dM {
		cF = 0
		goto z
	}
	kR = *(*float64)(unsafe.Add(a, uint32(cp)))
	kS = *(*float64)(unsafe.Add(a, uint32(b4)))
	cF = base.B2i32(base.I32_trunc_sat_f64_u(kR) == base.I32_trunc_sat_f64_u(kS))
	goto z
bX:
	dO = *(*int32)(unsafe.Add(a, uint32(b5)+8))
	dP = base.I32_wrap_i64(fO)
	if dP&-129 != 67 {
		goto cd
	}
	if dO&-129 == 67 {
		mW = *(*int64)(unsafe.Add(a, uint32(cq)+8))
		*(*int64)(unsafe.Add(a, uint32(by)+24)) = mW
		mX = *(*int64)(unsafe.Add(a, uint32(cq)))
		*(*int64)(unsafe.Add(a, uint32(by)+16)) = mX
		mY = *(*int64)(unsafe.Add(a, uint32(b5)))
		*(*int64)(unsafe.Add(a, uint32(by))) = mY
		mZ = *(*int64)(unsafe.Add(a, uint32(b5)+8))
		*(*int64)(unsafe.Add(a, uint32(by)+8)) = mZ
		hb = Fn2594(m, by+16, by)
		a = m.M
		cG = hb
		goto A
	}
cd:
	if dP != dO {
		cG = 0
		goto A
	}
	kV = *(*float64)(unsafe.Add(a, uint32(cq)))
	kW = *(*float64)(unsafe.Add(a, uint32(b5)))
	cG = base.B2i32(base.I32_trunc_sat_f64_u(kV) == base.I32_trunc_sat_f64_u(kW))
	goto A
bY:
	dQ = *(*int32)(unsafe.Add(a, uint32(b6)+8))
	dR = base.I32_wrap_i64(fR)
	if dR&-129 != 67 {
		goto ce
	}
	if dQ&-129 == 67 {
		m4 = *(*int64)(unsafe.Add(a, uint32(cr)+8))
		*(*int64)(unsafe.Add(a, uint32(bz)+24)) = m4
		m5 = *(*int64)(unsafe.Add(a, uint32(cr)))
		*(*int64)(unsafe.Add(a, uint32(bz)+16)) = m5
		m6 = *(*int64)(unsafe.Add(a, uint32(b6)))
		*(*int64)(unsafe.Add(a, uint32(bz))) = m6
		m7 = *(*int64)(unsafe.Add(a, uint32(b6)+8))
		*(*int64)(unsafe.Add(a, uint32(bz)+8)) = m7
		hd = Fn2594(m, bz+16, bz)
		a = m.M
		cH = hd
		goto B
	}
ce:
	if dR != dQ {
		cH = 0
		goto B
	}
	kZ = *(*float64)(unsafe.Add(a, uint32(cr)))
	k0 = *(*float64)(unsafe.Add(a, uint32(b6)))
	cH = base.B2i32(base.I32_trunc_sat_f64_u(kZ) == base.I32_trunc_sat_f64_u(k0))
	goto B
bH:
	if dS == 6 {
		goto cf
	}
	eT = float64(0)
cg:
	dd = eT
	goto bM
bJ:
	hz = *(*int32)(unsafe.Add(a, uint32(cT)+4))
	bX = *(*int64)(unsafe.Add(a, uint32(dT+hz)))
	if bX == 0 {
		fV = 0
		*(*int64)(unsafe.Add(a, uint32(ak)+40)) = fV
		*(*int64)(unsafe.Add(a, uint32(ak)+32)) = fV
		goto e
	}
	if !(18444492273895866367 < uint64(bX)) {
		*(*int64)(unsafe.Add(a, uint32(ak)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(ak)+32)) = bX
		goto e
	}
	if bX&4398046511104 != 0 {
		Fn2482(m, ak+32, bX)
		a = m.M
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(ak)+40)) = int64(uint64(bX)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(ak)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(bX))
	goto e
bL:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = 4665051914793123840
	goto U
bK:
	nL = *(*int64)(unsafe.Add(a, uint32(ak)+16))
	*(*int64)(unsafe.Add(a, uint32(ak))) = nL
	nM = *(*int64)(unsafe.Add(a, uint32(ak)+24))
	*(*int64)(unsafe.Add(a, uint32(ak)+8)) = nM
	Fn1283(m, ak+32, ak)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = 195
	k2 = *(*float64)(unsafe.Add(a, uint32(ak)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(k2))
	goto U
cf:
	eT = float64(1)
	goto cg
V:
	hH = *(*int32)(unsafe.Add(a, _consts[92]))
	d1 = hH + d0*164 + -164
	d2 = b + 2860
	if d2 == 0 {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(d1)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(d1))) = d2
	cz = 1
	ai = ad
	ah = ac
	ag = ae
	cA = 0
	goto g
bR:
	hG = *(*int32)(unsafe.Add(a, _consts[89]))
	d0 = hG
	goto V
bP:
	cs = cV << 1
	goto bQ
ch:
	base.Wasm_trap_unreachable()
	for {
	}
bs:
	hM = 0
	hN = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, _consts[89])) = hN + -1
	nT = *(*int64)(unsafe.Add(a, _consts[129]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = nT
	nU = *(*int64)(unsafe.Add(a, _consts[130]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = nU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = ab
	nV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = nV
	nW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = nW
	Fn2612(m, b+4096, b+696, 4488, 1241504)
	a = m.M
	hO = m.ExcPending
	if hO != 0 {
		goto a
	}
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = f0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = ab
	nX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = nX
	nY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = nY
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = f0
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = fZ
	nZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = nZ
	n0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = n0
	Fn711(m, b+4080, l2, b+680, b+664, b+648)
	a = m.M
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
	bW = ai
	bR = ah
	bS = ag
	goto t
S:
	hZ = *(*int32)(unsafe.Add(a, _consts[92]))
	d9 = hZ + d8*164 + -164
	ea = b + 2860
	if ea == 0 {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(d9)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(d9))) = ea
	cz = 2
	ai = bW
	ah = bR
	ag = bS
	cA = 0
	goto g
br:
	hY = *(*int32)(unsafe.Add(a, _consts[89]))
	d8 = hY
	goto S
bp:
	ct = cX << 1
	goto bq
ci:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	ik = 0
	il = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, _consts[89])) = il + -1
	oU = *(*int64)(unsafe.Add(a, _consts[129]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = oU
	oV = *(*int64)(unsafe.Add(a, _consts[130]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = oV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = ab
	oW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = oW
	oX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = oX
	Fn2612(m, b+3840, b+552, 4488, 1242008)
	a = m.M
	im = m.ExcPending
	if im != 0 {
		goto a
	}
	ge = *(*int64)(unsafe.Add(a, uint32(b)+3848))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+3840))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = gf
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = ab
	oY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = oY
	oZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = oZ
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = gf
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ge
	o0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = o0
	o1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = o1
	Fn711(m, b+3824, l2, b+536, b+520, b+504)
	a = m.M
	in = m.ExcPending
	if in != 0 {
		goto a
	}
	bg = q
	az = ai
	ay = ah
	bh = ag
	goto i
ap:
	*(*int64)(unsafe.Add(a, uint32(K))) = 7
	ga = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = ga
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = ab
	ob = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ob
	oc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = oc
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ga
	od = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = od
	Fn1531(m, b+4000, b+440, 97360, b+424, 1241936, 1)
	a = m.M
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
	oe = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = oe
	of = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = of
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = 0
	gb = 1
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = gb
	k5 = *(*float64)(unsafe.Add(a, uint32(b)+4032))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = k5
	*(*int64)(unsafe.Add(a, uint32(n))) = gb
	cI = r + cY
	cJ = base.I32_wrap_i64(f9)
	h6 = base.B2i32(cJ != 72)
	aw = q
cj:
	og = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = og
	oh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = oh
	if cJ != 72 {
		goto ck
	}
	*(*int64)(unsafe.Add(a, uint32(k))) = 1
	h7 = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = base.F64_convert_i32_u(h7)
cl:
	om = *(*int64)(unsafe.Add(a, uint32(t)))
	if om != 1 {
		goto W
	}
	on = *(*int64)(unsafe.Add(a, uint32(u)))
	if on != 1 {
		goto W
	}
	k6 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	k7 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	if base.F64_lt(k6, k7) != 0 {
		goto X
	}
	c5 = aw
	goto h
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = aw
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = ab
	oi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = oi
	oj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = oj
	Fn1690(m, b+3968, b+408)
	a = m.M
	h8 = m.ExcPending
	if h8 != 0 {
		goto a
	}
	ok = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ok
	ol = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ol
	goto cl
X:
	gc = *(*int64)(unsafe.Add(a, uint32(n)))
	if cJ != 72 {
		goto cm
	}
	if gc != 1 {
		goto C
	}
	cy = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	if base.F64_gt(cy, float64(-1)) == 0 {
		goto Y
	}
	if base.F64_lt(cy, float64(4.294967296e+09)) == 0 {
		goto Y
	}
	b7 = aw
	bT = base.I32_trunc_sat_f64_u(cy)
cn:
	if 2147483646 < uint32(bT) {
		goto Z
	}
	if base.F64_ne(cy, base.F64_convert_i32_u(bT)) != 0 {
		goto Z
	}
	ib = *(*int32)(unsafe.Add(a, uint32(cI)))
	if uint32(ib) <= uint32(bT) {
		goto f
	}
	ic = *(*int32)(unsafe.Add(a, uint32(cI)+8))
	if uint32(ic) <= uint32(bT) {
		goto f
	}
	id = *(*int32)(unsafe.Add(a, uint32(cI)+4))
	bY = *(*int64)(unsafe.Add(a, uint32(r+id+bT<<3)))
	if bY == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(bY) {
		goto co
	}
	de = base.F64_reinterpret_i64(bY)
	dp = 1
aa:
	*(*int64)(unsafe.Add(a, uint32(o))) = dp
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = de
	cu = b7
D:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = cu
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = ab
	oO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = oO
	oP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = oP
	oQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = oQ
	oR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = oR
	Fn826(m, b+3856, b, b+248, b+232)
	a = m.M
	ij = m.ExcPending
	if ij != 0 {
		goto a
	}
	oS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = oS
	oT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = oT
	la = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	eV = base.F64_add(la, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+4032)) = eV
	gd = 1
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = gd
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = eV
	*(*int64)(unsafe.Add(a, uint32(n))) = gd
	aw = cu
	goto cj
W:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = aw
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = ab
	oo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = oo
	op = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = op
	oq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = oq
	or = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = or
	h9 = Fn2606(m, b+392, b+376)
	a = m.M
	ia = m.ExcPending
	if ia != 0 {
		goto a
	}
	if h9 != -1 {
		c5 = aw
		goto h
	}
	goto X
C:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = aw
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = ab
	oI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = oI
	oJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = oJ
	oK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = oK
	oL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = oL
	Fn1683(m, b+3872, b+328, b+312)
	a = m.M
	ii = m.ExcPending
	if ii != 0 {
		goto a
	}
	oM = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = oM
	oN = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = oN
	cu = aw
	goto D
cm:
	if cJ&-129 != 67 {
		goto C
	}
	if gc != 1 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = aw
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = ab
	oC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = oC
	oD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = oD
	oE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = oE
	oF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = oF
	Fn1086(m, b+3888, b+360, b+344)
	a = m.M
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
	oG = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = oG
	oH = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = oH
	cu = aw
	goto D
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = aw
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = ab
	if base.F64_gt(cy, float64(0)) != 0 {
		goto cp
	}
	cZ = 0
cq:
	b7 = cZ
	bT = cZ
	goto cn
cp:
	cZ = -1
	goto cq
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = b7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = ab
	ow = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ow
	ox = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ox
	oy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = oy
	oz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = oz
	Fn1683(m, b+3904, b+296, b+280)
	a = m.M
	ig = m.ExcPending
	if ig != 0 {
		goto a
	}
	oA = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = oA
	oB = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = oB
	cu = b7
	goto D
f:
	*(*int64)(unsafe.Add(a, uint32(H))) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+3920)) = base.F64_convert_i32_u(cY)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = ab
	ot = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ot
	ou = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ou
	Fn1583(m, b+3936, b+264, bT)
	a = m.M
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	ov = *(*int64)(unsafe.Add(a, uint32(G)))
	k9 = *(*float64)(unsafe.Add(a, uint32(b)+3936))
	de = k9
	dp = ov
	goto aa
co:
	if bY&4398046511104 == 0 {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = b7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = ab
	eb = b + 3952
	*(*int64)(unsafe.Add(a, uint32(eb)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(eb))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bY)), float64(2.251799813685248e+15))
	os = *(*int64)(unsafe.Add(a, uint32(I)))
	k8 = *(*float64)(unsafe.Add(a, uint32(b)+3952))
	eU = k8
	do = os
cs:
	if base.I32_wrap_i64(do) != 0 {
		de = eU
		dp = do
		goto aa
	}
	goto f
cr:
	eU = base.F64_convert_i32_u(base.I32_wrap_i64(bY))
	do = int64(uint64(bY)>>43) & 255
	goto cs
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = ab
	if 9218868437227405311 < base.I64_reinterpret_f64(ce)&9223372036854775807 {
		c0 = 0
		goto ct
	}
	eW = float64(4.294967296e+09)
	df = base.F64_copysign(base.F64_sub(ce, base.F64_mul(base.F64_trunc(base.F64_mul(ce, float64(2.3283064365386963e-10))), eW)), ce)
	if base.F64_lt(df, float64(0)) != 0 {
		goto cu
	}
	eX = df
cv:
	c0 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(eX))
ct:
	ee = c0
	cK = c0
	goto bl
cu:
	eX = base.F64_add(df, eW)
	goto cv
q:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = ab
	pk = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = pk
	pl = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = pl
	Fn831(m, b+3680, l2, b+1080)
	a = m.M
	it = m.ExcPending
	if it != 0 {
		goto a
	}
	goto O
be:
	if gg == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = ab
	pi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = pi
	pj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = pj
	is = Fn2487(m, b+1096)
	a = m.M
	if is != 0 {
		goto O
	}
	goto q
P:
	py = *(*int64)(unsafe.Add(a, uint32(l)))
	if py == 1 {
		ej = b + 4672
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = ab
	ei = b + 3616
	pz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = pz
	pA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = pA
	Fn1001(m, ei, b+952)
	a = m.M
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
	ej = ei
cw:
	cf = *(*float64)(unsafe.Add(a, uint32(ej)))
	if base.F64_lt(base.F64_abs(cf), float64(9.223372036854776e+18)) == 0 {
		goto cx
	}
	ek = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cf))
	el = f
cy:
	*(*int64)(unsafe.Add(a, uint32(k))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = base.F64_convert_i32_u(ek & 4)
	bA = el
	goto r
bh:
	if gh == 0 {
		bA = f
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = ab
	pw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = pw
	px = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = px
	iz = Fn2487(m, b+968)
	a = m.M
	if iz == 0 {
		bA = f
		goto r
	}
	goto P
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = ab
	if 9218868437227405311 < base.I64_reinterpret_f64(cf)&9223372036854775807 {
		c1 = 0
		goto cz
	}
	e2 = float64(4.294967296e+09)
	dg = base.F64_copysign(base.F64_sub(cf, base.F64_mul(base.F64_trunc(base.F64_mul(cf, float64(2.3283064365386963e-10))), e2)), cf)
	if base.F64_lt(dg, float64(0)) != 0 {
		goto cA
	}
	e3 = dg
cB:
	c1 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e3))
cz:
	ek = c1
	el = c1
	goto cy
cA:
	e3 = base.F64_add(dg, e2)
	goto cB
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = ab
	pF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = pF
	pG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = pG
	Fn507(m, b+3600, l2, b+920)
	a = m.M
	iC = m.ExcPending
	if iC != 0 {
		goto a
	}
	goto s
bi:
	if gi == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = ab
	pD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = pD
	pE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = pE
	iB = Fn2487(m, b+936)
	a = m.M
	if iB == 0 {
		goto s
	}
	goto Q
l:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = ab
	pS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = pS
	pT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = pT
	Fn2612(m, b+4560, b+1512, 94816, 1242800)
	a = m.M
	iI = m.ExcPending
	if iI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = ab
	pU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = pU
	pV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = pV
	Fn166(m, b+4544, b+1496)
	a = m.M
	iJ = m.ExcPending
	if iJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = ab
	pW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = pW
	pX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = pX
	Fn2612(m, b+4528, b+1480, 68448, 1242872)
	a = m.M
	iK = m.ExcPending
	if iK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = ab
	pY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = pY
	pZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = pZ
	p0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = p0
	p1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = p1
	p2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = p2
	p3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = p3
	Fn842(m, b+3488, b+1464, b+1448, b+1432)
	a = m.M
	iL = m.ExcPending
	if iL != 0 {
		goto a
	}
	goto J
a6:
	if cN == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = ab
	pQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = pQ
	pR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = pR
	iH = Fn2487(m, b+1528)
	a = m.M
	if iH != 0 {
		goto J
	}
	goto l
a9:
	em = *(*int32)(unsafe.Add(a, uint32(b8)+8))
	en = base.I32_wrap_i64(gn)
	if en&-129 != 67 {
		goto cC
	}
	if em&-129 == 67 {
		qg = *(*int64)(unsafe.Add(a, uint32(cv)+8))
		*(*int64)(unsafe.Add(a, uint32(bB)+24)) = qg
		qh = *(*int64)(unsafe.Add(a, uint32(cv)))
		*(*int64)(unsafe.Add(a, uint32(bB)+16)) = qh
		qi = *(*int64)(unsafe.Add(a, uint32(b8)))
		*(*int64)(unsafe.Add(a, uint32(bB))) = qi
		qj = *(*int64)(unsafe.Add(a, uint32(b8)+8))
		*(*int64)(unsafe.Add(a, uint32(bB)+8)) = qj
		iR = Fn2594(m, bB+16, bB)
		a = m.M
		cL = iR
		goto m
	}
cC:
	if en != em {
		cL = 0
		goto m
	}
	lh = *(*float64)(unsafe.Add(a, uint32(cv)))
	li = *(*float64)(unsafe.Add(a, uint32(b8)))
	cL = base.B2i32(base.I32_trunc_sat_f64_u(lh) == base.I32_trunc_sat_f64_u(li))
	goto m
K:
	qo = *(*int64)(unsafe.Add(a, uint32(l)))
	if qo == 1 {
		ep = b + 4672
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = ab
	eo = b + 3408
	qp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = qp
	qq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = qq
	Fn1001(m, eo, b+1272)
	a = m.M
	iT = m.ExcPending
	if iT != 0 {
		goto a
	}
	ep = eo
cD:
	cg = *(*float64)(unsafe.Add(a, uint32(ep)))
	if base.F64_lt(base.F64_abs(cg), float64(9.223372036854776e+18)) == 0 {
		goto cE
	}
	eq = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cg))
	er = e
cF:
	*(*int64)(unsafe.Add(a, uint32(k))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = base.F64_convert_i32_u(eq & 4)
	bC = er
	goto n
ba:
	if gp == 0 {
		bC = e
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = ab
	qm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = qm
	qn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = qn
	iS = Fn2487(m, b+1288)
	a = m.M
	if iS == 0 {
		bC = e
		goto n
	}
	goto K
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = ab
	if 9218868437227405311 < base.I64_reinterpret_f64(cg)&9223372036854775807 {
		c2 = 0
		goto cG
	}
	fa = float64(4.294967296e+09)
	dh = base.F64_copysign(base.F64_sub(cg, base.F64_mul(base.F64_trunc(base.F64_mul(cg, float64(2.3283064365386963e-10))), fa)), cg)
	if base.F64_lt(dh, float64(0)) != 0 {
		goto cH
	}
	fb = dh
cI:
	c2 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(fb))
cG:
	eq = c2
	er = c2
	goto cF
cH:
	fb = base.F64_add(dh, fa)
	goto cI
L:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = ab
	qv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = qv
	qw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = qw
	Fn507(m, b+3392, l2, b+1240)
	a = m.M
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
	goto o
bb:
	if gq == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = ab
	qt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = qt
	qu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = qu
	iU = Fn2487(m, b+1256)
	a = m.M
	if iU == 0 {
		goto o
	}
	goto L
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = ab
	if 9218868437227405311 < base.I64_reinterpret_f64(ch)&9223372036854775807 {
		c3 = 0
		goto cJ
	}
	fe = float64(4.294967296e+09)
	di = base.F64_copysign(base.F64_sub(ch, base.F64_mul(base.F64_trunc(base.F64_mul(ch, float64(2.3283064365386963e-10))), fe)), ch)
	if base.F64_lt(di, float64(0)) != 0 {
		goto cK
	}
	ff = di
cL:
	c3 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ff))
cJ:
	eu = c3
	ev = c3
	goto a2
cK:
	ff = base.F64_add(di, fe)
	goto cL
H:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = ab
	qY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = qY
	qZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = qZ
	q0 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = q0
	q1 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = q1
	Fn838(m, b+3232, l2, b+2408, b+2392)
	a = m.M
	i8 = m.ExcPending
	if i8 != 0 {
		goto a
	}
	al = h
	am = bU
	an = e
	ao = f
	ap = p
	aq = g
	ar = q
	au = ad
	as = ac
	at = ae
	goto b
a3:
	if gt == 0 {
		al = h
		am = bU
		an = e
		ao = f
		ap = p
		aq = g
		ar = q
		au = ad
		as = ac
		at = ae
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = ab
	qW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = qW
	qX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = qX
	i7 = Fn2487(m, b+2424)
	a = m.M
	if i7 == 0 {
		al = h
		am = bU
		an = e
		ao = f
		ap = p
		aq = g
		ar = q
		au = ad
		as = ac
		at = ae
		goto b
	}
	goto H
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = ab
	if 9218868437227405311 < base.I64_reinterpret_f64(ci)&9223372036854775807 {
		c4 = 0
		goto cM
	}
	fi = float64(4.294967296e+09)
	dj = base.F64_copysign(base.F64_sub(ci, base.F64_mul(base.F64_trunc(base.F64_mul(ci, float64(2.3283064365386963e-10))), fi)), ci)
	if base.F64_lt(dj, float64(0)) != 0 {
		goto cN
	}
	fj = dj
cO:
	c4 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(fj))
cM:
	ey = c4
	ez = c4
	goto aV
cN:
	fj = base.F64_add(dj, fi)
	goto cO
G:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = ab
	rh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = rh
	ri = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = ri
	rj = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = rj
	rk = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = rk
	Fn839(m, b+3152, l2, b+2216, b+2200)
	a = m.M
	jf = m.ExcPending
	if jf != 0 {
		goto a
	}
	al = bV
	am = i
	an = e
	ao = f
	ap = p
	aq = g
	ar = q
	au = ad
	as = ac
	at = ae
	goto b
aW:
	if gu == 0 {
		al = bV
		am = i
		an = e
		ao = f
		ap = p
		aq = g
		ar = q
		au = ad
		as = ac
		at = ae
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = ab
	rf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = rf
	rg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = rg
	je = Fn2487(m, b+2232)
	a = m.M
	if je == 0 {
		al = bV
		am = i
		an = e
		ao = f
		ap = p
		aq = g
		ar = q
		au = ad
		as = ac
		at = ae
		goto b
	}
	goto G
aN:
	eA = *(*int32)(unsafe.Add(a, uint32(b9)+8))
	eB = base.I32_wrap_i64(gw)
	if eB&-129 != 67 {
		goto cP
	}
	if eA&-129 == 67 {
		rt = *(*int64)(unsafe.Add(a, uint32(cw)+8))
		*(*int64)(unsafe.Add(a, uint32(bD)+24)) = rt
		ru = *(*int64)(unsafe.Add(a, uint32(cw)))
		*(*int64)(unsafe.Add(a, uint32(bD)+16)) = ru
		rv = *(*int64)(unsafe.Add(a, uint32(b9)))
		*(*int64)(unsafe.Add(a, uint32(bD))) = rv
		rw = *(*int64)(unsafe.Add(a, uint32(b9)+8))
		*(*int64)(unsafe.Add(a, uint32(bD)+8)) = rw
		ji = Fn2594(m, bD+16, bD)
		a = m.M
		cx = ji
		goto k
	}
cP:
	if eB != eA {
		cx = 0
		goto k
	}
	ll = *(*float64)(unsafe.Add(a, uint32(cw)))
	lm = *(*float64)(unsafe.Add(a, uint32(b9)))
	cx = base.B2i32(base.I32_trunc_sat_f64_u(ll) == base.I32_trunc_sat_f64_u(lm))
	goto k
aI:
	gB = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gB
	*(*int64)(unsafe.Add(a, uint32(l0))) = gB
	goto aJ
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = bg
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = ab
	if 9218868437227405311 < base.I64_reinterpret_f64(cj)&9223372036854775807 {
		c6 = 0
		goto cQ
	}
	fm = float64(4.294967296e+09)
	dk = base.F64_copysign(base.F64_sub(cj, base.F64_mul(base.F64_trunc(base.F64_mul(cj, float64(2.3283064365386963e-10))), fm)), cj)
	if base.F64_lt(dk, float64(0)) != 0 {
		goto cR
	}
	fn = dk
cS:
	c6 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(fn))
cQ:
	eE = c6
	eF = c6
	goto aF
cR:
	fn = base.F64_add(dk, fm)
	goto cS
F:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = bg
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = ab
	r4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = r4
	r5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = r5
	Fn829(m, b+3792, l2, b+184)
	a = m.M
	jA = m.ExcPending
	if jA != 0 {
		goto a
	}
	goto j
aG:
	if gC == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = bg
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = ab
	r2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = r2
	r3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = r3
	jz = Fn2487(m, b+200)
	a = m.M
	if jz == 0 {
		goto j
	}
	goto F
aq:
	eG = int32(sc)
	m.G0 = b
	eH = *(*int32)(unsafe.Add(a, uint32(eG+4)))
	c7 = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = b + 2860
	eJ = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	if eJ == 0 {
		goto ab
	}
	if eI == 0 {
		goto ab
	}
	jF = *(*int32)(unsafe.Add(a, uint32(c7)))
	if jF == eI {
		goto cT
	}
	c8 = 0
cU:
	if c8 != 0 {
		jG = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
		jH = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
		jI = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
		jJ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
		jK = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
		jL = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
		jM = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
		jN = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75])))
		jO = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
		jP = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
		jQ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
		jR = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
		jS = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
		jT = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
		jU = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
		jV = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
		jW = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
		jX = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
		jY = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
		jZ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
		j0 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
		j1 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
		j2 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
		j3 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
		j4 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
		j5 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
		j6 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
		j7 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
		j8 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
		j9 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
		ka = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
		kb = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
		kc = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
		kd = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
		ke = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
		kf = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
		kg = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
		kh = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
		ki = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
		kj = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
		kk = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
		kl = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
		km = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
		kn = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
		ko = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
		ln = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
		kp = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
		kq = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
		kr = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
		ks = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
		kt = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
		ku = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
		kv = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
		dq = c8
		bj = kv
		bk = ku
		bl = kt
		bm = ks
		bn = kr
		bo = kq
		bp = kp
		bE = ln
		bq = ko
		br = kn
		aB = km
		aC = kl
		aD = kk
		aE = kj
		aF = ki
		aG = kh
		aH = kg
		aI = kf
		aJ = ke
		aK = kd
		aL = kc
		aM = kb
		aN = ka
		aO = j9
		aP = j8
		aQ = j7
		aR = j6
		aS = j5
		aT = j4
		aU = j3
		aV = j2
		aW = j1
		aX = j0
		aY = jZ
		aZ = jY
		a0 = jX
		a1 = jW
		a2 = jV
		a3 = jU
		a4 = jT
		a5 = jS
		a6 = jR
		a7 = jQ
		a8 = jP
		a9 = jO
		ba = jN
		bb = jM
		bc = jL
		bd = jK
		be = jJ
		bf = jI
		ax = jH
		bP = jG
		dr = eH
		goto ac
	}
	Fn20(m, c7, eH)
	a = m.M
	kw = m.ExcPending
	if kw != 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	base.Wasm_trap_unreachable()
	for {
	}
cT:
	c8 = eJ
	goto cU
}
func Fn2487(m *base.Module, l0 int32) int32 {
	a := m.M
	var b int64
	var d, e, c float64
	var f, g, h int32
	b = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if b != 1 {
		c = *(*float64)(unsafe.Add(a, uint32(l0)))
		if b&-129 != 67 {
			if b != 4 {
				return base.B2i32(base.I32_trunc_sat_f64_u(c) != 0)
			}
			return base.F64_ne(c, float64(0))
		}
		f = 0
		g = *(*int32)(unsafe.Add(a, _consts[88]))
		h = *(*int32)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f64_u(c))))
		return base.B2i32(h != f)
	}
	d = *(*float64)(unsafe.Add(a, uint32(l0)))
	e = float64(0)
	return base.F64_gt(d, e) | base.F64_lt(d, e)
}
