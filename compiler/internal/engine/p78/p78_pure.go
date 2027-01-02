package p78

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p77"
	"unsafe"
)

func Fn1616(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var fS, b, fT, fU, fV, bu, c, h, fW, i, aj, fX, bv, bw, bx, fY int32
	var fZ, f0, f1, f2, by, f3, bz, f4, j, k, bA, f5, f6, bB, f7, bC int32
	var l, f8, n, ak, f9, bD, bE, bF, ga, gb, gc, bG, o, gd, p, al int32
	var ge, bH, bI, bJ, gf, gg, gh, bK, q, gi, r, am, gj, bL, bM, bN int32
	var gk, gl, gm, bO, s, gn, t, an, gp, bP, bQ, bR, gq, gr, gs, bS int32
	var u, gt, v, ao, gu, bT, bU, bV, gv, gw, gx, gy, gz, bW, w, gA int32
	var x, ap, gB, bX, bY, bZ, gC, gD, b0, y, gE, z, aq, gF, b1, b2 int32
	var b3, gG, gH, b4, A, gI, B, ar, gJ, b5, b6, b7, gK, gL, b8, C int32
	var gM, D, as, gN, b9, ca, cb, gO, gP, gQ, cc, E, gR, F, at, gS int32
	var cd, ce, cf, gT, gU, gV, cg, G, gW, H, au, gX, ch, ci, cj, gY int32
	var gZ, g0, g1, g2, g3, g4, g5, ck, I, g6, J, av, g7, cl, cm, cn int32
	var g8, g9, ha, co, K, hb, L, aw, hc, cp, cq, cr, hd, he, hf, cs int32
	var N, hg, O, ax, hh, ct, cu, cv, hi, cw, hj, cx, P, hk, Q, ay int32
	var hl, cy, cz, cA, hm, hn, ho, hp, cB, R, hq, S, az, hr, cC, cD int32
	var cE, hs, ht, hu, cF, T, hv, U, aA, hw, cG, cH, cI, hx, hy, cJ int32
	var V, hz, W, aB, hA, cK, cL, cM, hB, hC, hD, hE, hF, cN, X, hG int32
	var Y, aC, hH, cO, cP, cQ, hI, cR, hJ, hK, hL, cS, Z, hM, aa, aD int32
	var hN, cT, cU, cV, hO, hP, hQ, hR, hS, hT, hU, cW, ab, hV, ac, aE int32
	var hW, cX, cY, cZ, hX, hY, hZ, c0, ad, h0, ae, aF, h1, c1, c2, c3 int32
	var h2, h3, c4, af, h4, ag, aG, h5, c5, c6, c7, h6, h7, h8, h9, f int32
	var g, ah, ia, e, c8, ib, ic, id, ie, c9, ig, ih, ii, ij, ik, il int32
	var im, in, io, ip, iq, ir, is, it, iu, iv, iw, ix, iy, iz, iA, iB int32
	var iC, iD, iE, iF, iG, iH, ai, iI, da, iJ, iK, iL, iM, iN, iO, iP int32
	var iQ, iR, iS, iT, iU, iV int32
	var d, iW, iX, iY, iZ, i0, i1, db, dc, dd, de, df, dg, dh, i2, i3 int64
	var i4, i5, i6, i7, di, i8, i9, ja, jb, jc, jd, je, dj, dk, dl, dm int64
	var dn, jf, jg, jh, ji, jj, do, jk, jl, jm, jn, aH, aI, dp, dq, jo int64
	var jp, dr, jq, jr, js, jt, ju, jv, ds, dt, jw, jx, du, jy, jz, jA int64
	var jB, jC, jD, dv, dw, jE, jF, jG, jH, jI, jJ, jK, jL, aJ, aK, aL int64
	var aM, dx, dy, jM, jN, jO, jP, jQ, jR, jS, jT, aN, aO, dz, dA, jU int64
	var jV, dB, dC, jW, jX, dD, jY, jZ, j0, j1, j2, j3, j4, j5, aP, aQ int64
	var j6, j7, j8, j9, ka, kb, kc, kd, ke, kf, aR, aS, kg, kh, dE, dF int64
	var ki, kj, kk, kl, km, kn, ko, kp, aT, aU, dG, dH, kq, kr, ks, kt int64
	var ku, kv, dI, dJ, kw, kx, aV, ky, kz, kA, kB, kC, kD, kE, dK, dL int64
	var kF, kG, kH, kI, kJ, aW, kK, kL, kM, kN, kO, kP, dM, dN, kQ, kR int64
	var kS, kT, aX, kU, kV, kW, kX, kY, dO, dP, kZ, k0, dQ, k1, k2, dR int64
	var dS, k3, k4, dT, k5, k6, dU, k7, k8, k9, la, lb, lc, dV, dW, ld int64
	var le, dX, lf, lg, lh, li, lj, lk, dY, dZ, ll, lm, d0, ln, lo, lp int64
	var lq, lr, ls, lt, lu, d1, d2, d3, lv, lw, lx, ly, lz, lA, lB, d4 int64
	var d5, lC, lD, lE, lF, lG, lH, lI, lJ, lK, lL, lM, lN, lO, lP, d6 int64
	var d7, d8, d9, lQ, lR, lS, lT, lU, lV, lW, lX, aY, aZ, ea, eb, lY int64
	var lZ, l4, l5, l6, l7, l8, l9, ma, mb, mc, md, a0, a1, ec, ed, me int64
	var mf, mg, mh, ee, ef, mi, mj, eg, mk, ml, eh, mm, mn, mo, mp, mq int64
	var mr, ms, mt, ei, ej, ek, mu, el, em, mv, mw, mx, my, mz, mA, en int64
	var mB, mC, mD, mE, mF, mG, mH, mI, a2, a3, eo, ep, mJ, mK, eq, mL int64
	var mM, mN, mO, mP, mQ, a4, mR, mS, mT, mU, mV, mW, mX, a5, a6, mY int64
	var mZ, m0, m1, m2, m3, m4, m5, m6, m7, m8, m9, na, nb, a7, a8, nc int64
	var nd, ne, nf, ng, nh, ni, nj, nk, nl, a9, ba, nm, nn, no, np, nq int64
	var nr, ns, nt, nu, nv, bb, bc, er, es, nw, nx, et, ny, nz, nA, nB int64
	var nC, eu, nD, nE, nF, nG, nH, nI, ev, ew, nJ, nK, ex, ey, nL, nM int64
	var nN, nO, nP, nQ, bd, be, ez, eA, nR, nS, nT, nU, nV, nW, nX, nY int64
	var bf, bg, eB, eC, nZ, n0, eD, n1, n2, eE, n3, n4, n5, n6, n7, n8 int64
	var eF, eG, eH, n9, eI, eJ, oa, ob, oc, od, oe, of, eK, og, oh, eL int64
	var eM, oi, oj, ok, ol, om, on, oo, op, oq, or, eN, eO, eP, os, eQ int64
	var eR, ot, ou, ov, ow, ox, oy, eS, oz, oA, eT, eU, oB, oC, eV, oD int64
	var oE, oF, oG, oH, oI, bh, bi, oJ, oK, oL, oM, oN, oO, oP, oQ, bj int64
	var bk, eW, eX, oR, oS, oT, oU, eY, oV, oW, oX, oY, oZ, o0, o1, eZ int64
	var e0, o2, o3, o4, o5, o6, o7, o8, e1, o9, pa, pb, pc, pd, pe, pf int64
	var pg, ph, pi, pj, pk, pl, pm, pn, bl, bm, po, pp, pq, pr, ps, pt int64
	var pu, pv, pw, px, py, pz, bn, bo, e2, e3, pA, pB, pC, pD, e4, e5 int64
	var pE, pF, pG, pH, pI, pJ, bp, bq, pK, pL, pM, pN, pO, pP, pQ, pR int64
	var br, bs, pS, pT, pU, pV, pW, pX int64
	var pY, pZ, p0, p1, p2, p3, p4, p5, e6, e7, p6, p7, e8, e9, p8, p9 float64
	var qa, qb, qc, qd, fa, fb, qe, qf, qg, qh, qi, qj, qk, ql, qm, fc float64
	var fd, qn, qo, fe, ff, qp, qq, fg, fh, fi, fj, fk, fl, fm, fn, qr float64
	var qs, fo, fp, qt, qu, fq, fr, qv, qw, qx, qy, qz, qA, qB, qC, qD float64
	var qE, qF, fs, ft, fu, fv, qG, qH, qI, fw, fx, qJ, qK, fy, fz, qL float64
	var fA, fB, fC, qM, qN, qO, qP, qQ, qR, qS, bt, qT, qU, fD, fE, fF float64
	var fG, fH, fI, qV, fJ, fK, qW, fL, fM, fN, fO, fP, fQ, fR, qX, qY float64
	fS = m.G0
	b = fS - 6432
	m.G0 = b
	if 33030144 <= uint32(b+4384) {
		goto w
	}
	fT = *(*int32)(unsafe.Add(a, _consts[37]))
	if uint32(fT-(b+4384)) < 131073 {
		goto w
	}
	Fn8678(m, b+4384)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
w:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = d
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
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = d
	iW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = iX
	Fn9907(m, b+3984, b+3464)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	bu = 0
	c = *(*int32)(unsafe.Add(a, _consts[36]))
	pY = *(*float64)(unsafe.Add(a, uint32(l2)))
	iY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if iY == 7 {
		goto am
	}
	h = bu
an:
	if h == 0 {
		i = bu
		goto ao
	}
	fW = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = fW
ao:
	if i == 0 {
		goto x
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[38])))
	if int32(uint32(aj)>>16) != i {
		goto x
	}
	fX = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	bv = c + fX
	bw = aj & 65535
	bx = bw << 3
	iZ = int64(*(*uint8)(unsafe.Add(a, uint32(bv+bw+bx&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = iZ
	pZ = *(*float64)(unsafe.Add(a, uint32(bv+bx+aj&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3984)) = pZ
ap:
	db = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = db
	Fn10157(m, b+4352, b+3432, 263216, 3399720)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	if f0 != 72 {
		goto aq
	}
	p0 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	f1 = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(p0))+12))
	if f1 == 0 {
		goto ar
	}
	dd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = de
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = dd
	Fn10157(m, b+4288, b+3352, 111680, 3399792)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = base.F64_convert_i32_u(l1)
	df = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = 37
	by = c + l1
	p1 = *(*float64)(unsafe.Add(a, uint32(by)+1160))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = p1
	dh = int64(*(*uint8)(unsafe.Add(a, uint32(by)+1168)))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = df
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = i3
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = dh
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = i4
	Fn9870(m, b+4320, b+3336, b+3320, b+3304)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
as:
	jd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = jd
	je = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = je
at:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = 0
	ji = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = jj
	do = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = do
	bC = 0
	p4 = *(*float64)(unsafe.Add(a, uint32(l2)))
	jk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if jk == do {
		goto au
	}
	l = bC
av:
	if l == 0 {
		n = bC
		goto aw
	}
	f8 = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = f8
aw:
	if n == 0 {
		goto y
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[39])))
	if int32(uint32(ak)>>16) != n {
		goto y
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	bD = c + f9
	bE = ak & 65535
	bF = bE << 3
	jl = int64(*(*uint8)(unsafe.Add(a, uint32(bD+bE+bF&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = jl
	p5 = *(*float64)(unsafe.Add(a, uint32(bD+bF+ak&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3984)) = p5
ax:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = aH
	dp = 4636526185122103296
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = dp
	dq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = aH
	jo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = jp
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = dq
	Fn9870(m, b+3952, b+3224, b+3208, b+3192)
	a = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	dr = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	if 1 < uint64(dr+-1) {
		goto ay
	}
	e6 = *(*float64)(unsafe.Add(a, uint32(b)+3952))
	e7 = float64(0)
	if base.F64_gt(e6, e7)|base.F64_lt(e6, e7) == 1 {
		goto z
	}
c:
	bO = 0
	qa = *(*float64)(unsafe.Add(a, uint32(l2)))
	jI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if jI == 7 {
		goto az
	}
	s = bO
aA:
	if s == 0 {
		t = bO
		goto aB
	}
	gn = int32(*(*uint16)(unsafe.Add(a, uint32(c+s)+6)))
	t = gn
aB:
	if t == 0 {
		goto A
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+t<<2&28)+uint32(_consts[40])))
	if int32(uint32(an)>>16) != t {
		goto A
	}
	gp = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	bP = c + gp
	bQ = an & 65535
	bR = bQ << 3
	jJ = int64(*(*uint8)(unsafe.Add(a, uint32(bP+bQ+bR&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = jJ
	qb = *(*float64)(unsafe.Add(a, uint32(bP+bR+an&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3984)) = qb
aC:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = aJ
	Fn10157(m, b+3984, b+3032, 214544, 3400224)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aM
	dx = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = dx
	dy = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = aL
	jM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = jN
	Fn9870(m, b+3984, b+3016, b+3000, b+2984)
	a = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	jO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = jP
	bS = 0
	qc = *(*float64)(unsafe.Add(a, uint32(l2)))
	jQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if jQ == 7 {
		goto aD
	}
	u = bS
aE:
	if u == 0 {
		v = bS
		goto aF
	}
	gt = int32(*(*uint16)(unsafe.Add(a, uint32(c+u)+6)))
	v = gt
aF:
	if v == 0 {
		goto B
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c+v<<2&28)+uint32(_consts[41])))
	if int32(uint32(ao)>>16) != v {
		goto B
	}
	gu = *(*int32)(unsafe.Add(a, uint32(c+u)+12))
	bT = c + gu
	bU = ao & 65535
	bV = bU << 3
	jR = int64(*(*uint8)(unsafe.Add(a, uint32(bT+bU+bV&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = jR
	qd = *(*float64)(unsafe.Add(a, uint32(bT+bV+ao&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3984)) = qd
aG:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = aN
	dz = 4621819117588971520
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = dz
	dA = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = aN
	jU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = jV
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = dz
	Fn9870(m, b+3984, b+2952, b+2936, b+2920)
	a = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	dB = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = dB
	dC = 4623507967449235456
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = dC
	jW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	jX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = jX
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = jW
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = dC
	Fn9906(m, b+3872, b+2904, b+2888)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	dD = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	if 1 < uint64(dD+-1) {
		goto aH
	}
	fa = *(*float64)(unsafe.Add(a, uint32(b)+3872))
	fb = float64(0)
	if base.F64_gt(fa, fb)|base.F64_lt(fa, fb) == 1 {
		goto C
	}
D:
	kk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = kk
	kl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = kl
	b4 = 0
	qj = *(*float64)(unsafe.Add(a, uint32(l2)))
	km = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if km == 7 {
		goto aI
	}
	A = b4
aJ:
	if A == 0 {
		B = b4
		goto aK
	}
	gI = int32(*(*uint16)(unsafe.Add(a, uint32(c+A)+6)))
	B = gI
aK:
	if B == 0 {
		goto E
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c+B<<2&28)+uint32(_consts[42])))
	if int32(uint32(ar)>>16) != B {
		goto E
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(c+A)+12))
	b5 = c + gJ
	b6 = ar & 65535
	b7 = b6 << 3
	kn = int64(*(*uint8)(unsafe.Add(a, uint32(b5+b6+b7&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = kn
	qk = *(*float64)(unsafe.Add(a, uint32(b5+b7+ar&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3984)) = qk
aL:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = aT
	dG = 4636807660098813952
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = dG
	dH = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = aT
	kq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = kq
	kr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = kr
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = dH
	Fn9870(m, b+4208, b+2696, b+2680, b+2664)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	b8 = 0
	ql = *(*float64)(unsafe.Add(a, uint32(l2)))
	ks = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ks == 7 {
		goto aM
	}
	C = b8
aN:
	if C == 0 {
		D = b8
		goto aO
	}
	gM = int32(*(*uint16)(unsafe.Add(a, uint32(c+C)+6)))
	D = gM
aO:
	if D == 0 {
		goto F
	}
	as = *(*int32)(unsafe.Add(a, uint32(c+D<<2&28)+uint32(_consts[43])))
	if int32(uint32(as)>>16) != D {
		goto F
	}
	gN = *(*int32)(unsafe.Add(a, uint32(c+C)+12))
	b9 = c + gN
	ca = as & 65535
	cb = ca << 3
	kt = int64(*(*uint8)(unsafe.Add(a, uint32(b9+ca+cb&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = kt
	qm = *(*float64)(unsafe.Add(a, uint32(b9+cb+as&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3984)) = qm
aP:
	dI = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = dI
	kw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = kw
	kx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = kx
	Fn9881(m, b+4192, b+2632, b+2616)
	a = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = aV
	ky = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ky
	if 1 < uint64(aV+-1) {
		goto aQ
	}
	fc = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	fd = float64(0)
	if base.F64_gt(fc, fd)|base.F64_lt(fc, fd) != 1 {
		goto h
	}
G:
	kH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = kH
	kI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = kI
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = kJ
	aW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = aW
	if 1 < uint64(aW+-1) {
		goto aR
	}
	fe = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	ff = float64(0)
	if base.F64_gt(fe, ff)|base.F64_lt(fe, ff) == 1 {
		goto H
	}
i:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aX
	kU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = kU
	if 1 < uint64(aX+-1) {
		goto aS
	}
	fg = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	fh = float64(0)
	if base.F64_gt(fg, fh)|base.F64_lt(fg, fh) != 1 {
		goto j
	}
I:
	dO = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = dO
	dP = 4634907704006017024
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = dP
	kZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = kZ
	k0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = k0
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = dP
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = dO
	Fn9906(m, b+3808, b+2456, b+2440)
	a = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	if 1 < uint64(dQ+-1) {
		goto aT
	}
	fi = *(*float64)(unsafe.Add(a, uint32(b)+3808))
	fj = float64(0)
	if base.F64_gt(fi, fj)|base.F64_lt(fi, fj) != 1 {
		goto k
	}
f:
	ck = 0
	qr = *(*float64)(unsafe.Add(a, uint32(l2)))
	k9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if k9 == 7 {
		goto aU
	}
	I = ck
aV:
	if I == 0 {
		J = ck
		goto aW
	}
	g6 = int32(*(*uint16)(unsafe.Add(a, uint32(c+I)+6)))
	J = g6
aW:
	if J == 0 {
		goto J
	}
	av = *(*int32)(unsafe.Add(a, uint32(c+J<<2&28)+uint32(_consts[44])))
	if int32(uint32(av)>>16) != J {
		goto J
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(c+I)+12))
	cl = c + g7
	cm = av & 65535
	cn = cm << 3
	la = int64(*(*uint8)(unsafe.Add(a, uint32(cl+cm+cn&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = la
	qs = *(*float64)(unsafe.Add(a, uint32(cl+cn+av&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3984)) = qs
aX:
	dV = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = dW
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = dW
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = dV
	ld = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = ld
	le = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = le
	Fn9881(m, b+4160, b+2328, b+2312)
	a = m.M
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	dX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	if 1 < uint64(dX+-1) {
		goto aY
	}
	fo = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	fp = float64(0)
	if base.F64_gt(fo, fp)|base.F64_lt(fo, fp) == 1 {
		goto K
	}
L:
	cB = 0
	qA = *(*float64)(unsafe.Add(a, uint32(l2)))
	lM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if lM == 7 {
		goto aZ
	}
	R = cB
a0:
	if R == 0 {
		S = cB
		goto a1
	}
	hq = int32(*(*uint16)(unsafe.Add(a, uint32(c+R)+6)))
	S = hq
a1:
	if S == 0 {
		goto M
	}
	az = *(*int32)(unsafe.Add(a, uint32(c+S<<2&28)+uint32(_consts[45])))
	if int32(uint32(az)>>16) != S {
		goto M
	}
	hr = *(*int32)(unsafe.Add(a, uint32(c+R)+12))
	cC = c + hr
	cD = az & 65535
	cE = cD << 3
	lN = int64(*(*uint8)(unsafe.Add(a, uint32(cC+cD+cE&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = lN
	qB = *(*float64)(unsafe.Add(a, uint32(cC+cE+az&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3984)) = qB
a2:
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = d7
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = d7
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = d6
	Fn10157(m, b+3984, b+2056, 3152, 3401304)
	a = m.M
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = d9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = d8
a3:
	lQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = lQ
	lR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = lR
	Fn9907(m, b+3984, b+2040)
	a = m.M
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
	lS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = lS
	lT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = lT
	cF = 0
	qC = *(*float64)(unsafe.Add(a, uint32(l2)))
	lU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if lU == 7 {
		goto a4
	}
	T = cF
a5:
	if T == 0 {
		U = cF
		goto a6
	}
	hv = int32(*(*uint16)(unsafe.Add(a, uint32(c+T)+6)))
	U = hv
a6:
	if U == 0 {
		goto N
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c+U<<2&28)+uint32(_consts[46])))
	if int32(uint32(aA)>>16) != U {
		goto N
	}
	hw = *(*int32)(unsafe.Add(a, uint32(c+T)+12))
	cG = c + hw
	cH = aA & 65535
	cI = cH << 3
	lV = int64(*(*uint8)(unsafe.Add(a, uint32(cG+cH+cI&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = lV
	qD = *(*float64)(unsafe.Add(a, uint32(cG+cI+aA&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3984)) = qD
a7:
	aY = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = aY
	ea = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = ea
	eb = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = eb
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = aY
	lY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = lY
	lZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = lZ
	l4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = l4
	l5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = l5
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = eb
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = ea
	l6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = l6
	l7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = l7
	Fn9933(m, b+3984, b+2008, b+1992, b+1976, b+1960, b+1944)
	a = m.M
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
	l8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = l8
	l9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = l9
	cJ = 0
	qE = *(*float64)(unsafe.Add(a, uint32(l2)))
	ma = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ma == 7 {
		goto a8
	}
	V = cJ
a9:
	if V == 0 {
		W = cJ
		goto ba
	}
	hz = int32(*(*uint16)(unsafe.Add(a, uint32(c+V)+6)))
	W = hz
ba:
	if W == 0 {
		goto O
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c+W<<2&28)+uint32(_consts[47])))
	if int32(uint32(aB)>>16) != W {
		goto O
	}
	hA = *(*int32)(unsafe.Add(a, uint32(c+V)+12))
	cK = c + hA
	cL = aB & 65535
	cM = cL << 3
	mb = int64(*(*uint8)(unsafe.Add(a, uint32(cK+cL+cM&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = mb
	qF = *(*float64)(unsafe.Add(a, uint32(cK+cM+aB&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3984)) = qF
bb:
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = a0
	ec = 4681586370651619328
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = ec
	ed = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = ed
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = a0
	me = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = me
	mf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = mf
	mg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = mg
	mh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = mh
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = ed
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = ec
	Fn9876(m, b+4112, b+1912, b+1896, b+1880, b+1864)
	a = m.M
	hC = m.ExcPending
	if hC != 0 {
		goto a
	}
	ee = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = ee
	ef = 4633359591634108416
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = ef
	mi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = mi
	mj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = mj
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = ef
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = ee
	Fn9906(m, b+4096, b+1848, b+1832)
	a = m.M
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	eg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	if 1 < uint64(eg+-1) {
		goto bc
	}
	fs = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	ft = float64(0)
	if base.F64_gt(fs, ft)|base.F64_lt(fs, ft) == 1 {
		goto P
	}
d:
	en = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	if 1 < uint64(en+-1) {
		goto bd
	}
	fw = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	fx = float64(0)
	if base.F64_gt(fw, fx)|base.F64_lt(fw, fx) != 1 {
		goto l
	}
m:
	mN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = mN
	mO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = mO
	Fn10157(m, b+4368, b+1592, 143416, 3401736)
	a = m.M
	hR = m.ExcPending
	if hR != 0 {
		goto a
	}
	hS = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	if hS != 72 {
		goto be
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = 1
	qL = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	hT = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(qL))))
	fA = base.F64_convert_i32_u(hT)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = fA
	fC = fA
bf:
	if base.F64_ne(fC, float64(1)) != 0 {
		goto e
	}
bg:
	mS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = mS
	mT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = mT
	cW = 0
	qM = *(*float64)(unsafe.Add(a, uint32(l2)))
	mU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if mU == 7 {
		goto bh
	}
	ab = cW
bi:
	if ab == 0 {
		ac = cW
		goto bj
	}
	hV = int32(*(*uint16)(unsafe.Add(a, uint32(c+ab)+6)))
	ac = hV
bj:
	if ac == 0 {
		goto Q
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c+ac<<2&28)+uint32(_consts[48])))
	if int32(uint32(aE)>>16) != ac {
		goto Q
	}
	hW = *(*int32)(unsafe.Add(a, uint32(c+ab)+12))
	cX = c + hW
	cY = aE & 65535
	cZ = cY << 3
	mV = int64(*(*uint8)(unsafe.Add(a, uint32(cX+cY+cZ&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = mV
	qN = *(*float64)(unsafe.Add(a, uint32(cX+cZ+aE&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3984)) = qN
bk:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = a6
	mY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = mY
	mZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = mZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = a5
	m0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = m0
	m1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = m1
	m2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = m2
	m3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = m3
	m4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = m4
	m5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = m5
	Fn9933(m, l0, b+1544, b+1528, b+1512, b+1496, b+1480)
	a = m.M
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
g:
	m.G0 = b + 6432
	return
a:
	return
am:
	h = base.I32_trunc_sat_f64_u(pY)
	goto an
x:
	i0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = i1
	Fn9162(m, b+3984, b+3448, 245536, 3399648)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	goto ap
aq:
	dj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = dj
	Fn10157(m, b+4256, b+3416, 111680, 6204696)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = 37
	bB = c + l1
	p3 = *(*float64)(unsafe.Add(a, uint32(bB)+1160))
	*(*float64)(unsafe.Add(a, uint32(b)+4000)) = p3
	dl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = dm
	dn = int64(*(*uint8)(unsafe.Add(a, uint32(bB)+1168)))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = dl
	jf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = jg
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = dn
	jh = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = jh
	Fn9870(m, b+4336, b+3400, b+3384, b+3368)
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	goto at
ar:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = base.F64_convert_i32_u(l1)
	bz = c + l1
	i5 = int64(*(*uint8)(unsafe.Add(a, uint32(bz)+1168)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = i5
	p2 = *(*float64)(unsafe.Add(a, uint32(bz)+1160))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = p2
	f4 = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	j = Fn10049(m, f4, 72)
	a = m.M
	k = c + j
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = j + 16
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = bA
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = i7
	Fn10109(m, j, bA, b+3288)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3968)) = base.F64_convert_i32_u(j)
	di = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = di
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = ja
	Fn9301(m, b+3984, b+3272, b+3256)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	jb = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = jc
	goto as
au:
	l = base.I32_trunc_sat_f64_u(p4)
	goto av
y:
	jm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = jn
	Fn9162(m, b+3984, b+3240, 267832, 3399864)
	a = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	goto ax
z:
	bG = 0
	p6 = *(*float64)(unsafe.Add(a, uint32(l2)))
	js = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if js == 7 {
		goto bl
	}
	o = bG
bm:
	if o == 0 {
		p = bG
		goto bn
	}
	gd = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = gd
bn:
	if p == 0 {
		goto R
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[50])))
	if int32(uint32(al)>>16) != p {
		goto R
	}
	ge = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	bH = c + ge
	bI = al & 65535
	bJ = bI << 3
	jt = int64(*(*uint8)(unsafe.Add(a, uint32(bH+bI+bJ&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = jt
	p7 = *(*float64)(unsafe.Add(a, uint32(bH+bJ+al&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3984)) = p7
bo:
	ds = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = ds
	jw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = jx
	Fn9881(m, b+3920, b+3144, b+3128)
	a = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	du = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	if 1 < uint64(du+-1) {
		goto bp
	}
	e8 = *(*float64)(unsafe.Add(a, uint32(b)+3920))
	e9 = float64(0)
	if base.F64_gt(e8, e9)|base.F64_lt(e8, e9) == 1 {
		goto S
	}
	goto c
ay:
	if dr == 0 {
		goto c
	}
	jq = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = jr
	gc = Fn10003(m, b+3176)
	a = m.M
	if gc == 0 {
		goto c
	}
	goto z
bl:
	o = base.I32_trunc_sat_f64_u(p6)
	goto bm
R:
	ju = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = jv
	Fn9162(m, b+3984, b+3160, 290616, 3399936)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	goto bo
S:
	bK = 0
	p8 = *(*float64)(unsafe.Add(a, uint32(l2)))
	jA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if jA == 7 {
		goto bq
	}
	q = bK
br:
	if q == 0 {
		r = bK
		goto bs
	}
	gi = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = gi
bs:
	if r == 0 {
		goto T
	}
	am = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[51])))
	if int32(uint32(am)>>16) != r {
		goto T
	}
	gj = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	bL = c + gj
	bM = am & 65535
	bN = bM << 3
	jB = int64(*(*uint8)(unsafe.Add(a, uint32(bL+bM+bN&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = jB
	p9 = *(*float64)(unsafe.Add(a, uint32(bL+bN+am&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3984)) = p9
bt:
	dv = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = dv
	Fn10157(m, b+4304, b+3080, 262944, 3400080)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	jE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = jG
	jH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = jH
	Fn9907(m, b+3984, b+3064)
	a = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	goto c
bp:
	if du == 0 {
		goto c
	}
	jy = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = jy
	jz = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = jz
	gh = Fn10003(m, b+3112)
	a = m.M
	if gh == 0 {
		goto c
	}
	goto S
bq:
	q = base.I32_trunc_sat_f64_u(p8)
	goto br
T:
	jC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = jC
	jD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = jD
	Fn9162(m, b+3984, b+3096, 245536, 3400008)
	a = m.M
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	goto bt
az:
	s = base.I32_trunc_sat_f64_u(qa)
	goto aA
A:
	jK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = jK
	jL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = jL
	Fn9162(m, b+3984, b+3048, 268120, 3400152)
	a = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	goto aC
aD:
	u = base.I32_trunc_sat_f64_u(qc)
	goto aE
B:
	jS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = jS
	jT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = jT
	Fn9162(m, b+3984, b+2968, 268080, 3400296)
	a = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	goto aG
n:
	Fn10017(m, 42, 243456)
	a = m.M
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	gz = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	if gz != 7 {
		goto bu
	}
	qe = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	if base.I32_trunc_sat_f64_u(qe) == 0 {
		goto bv
	}
bu:
	j0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = j0
	j1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = j1
	bW = 0
	qf = *(*float64)(unsafe.Add(a, uint32(l2)))
	j2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if j2 == 7 {
		goto bw
	}
	w = bW
bx:
	if w == 0 {
		x = bW
		goto by
	}
	gA = int32(*(*uint16)(unsafe.Add(a, uint32(c+w)+6)))
	x = gA
by:
	if x == 0 {
		goto U
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c+x<<2&28)+uint32(_consts[52])))
	if int32(uint32(ap)>>16) != x {
		goto U
	}
	gB = *(*int32)(unsafe.Add(a, uint32(c+w)+12))
	bX = c + gB
	bY = ap & 65535
	bZ = bY << 3
	j3 = int64(*(*uint8)(unsafe.Add(a, uint32(bX+bY+bZ&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = j3
	qg = *(*float64)(unsafe.Add(a, uint32(bX+bZ+ap&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3984)) = qg
bz:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = aP
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = j6
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = j7
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = j8
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = j9
	Fn9870(m, b+3984, b+2840, b+2824, b+2808)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
bv:
	ka = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = kb
	b0 = 0
	qh = *(*float64)(unsafe.Add(a, uint32(l2)))
	kc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if kc == 7 {
		goto bA
	}
	y = b0
bB:
	if y == 0 {
		z = b0
		goto bC
	}
	gE = int32(*(*uint16)(unsafe.Add(a, uint32(c+y)+6)))
	z = gE
bC:
	if z == 0 {
		goto V
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c+z<<2&28)+uint32(_consts[53])))
	if int32(uint32(aq)>>16) != z {
		goto V
	}
	gF = *(*int32)(unsafe.Add(a, uint32(c+y)+12))
	b1 = c + gF
	b2 = aq & 65535
	b3 = b2 << 3
	kd = int64(*(*uint8)(unsafe.Add(a, uint32(b1+b2+b3&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = kd
	qi = *(*float64)(unsafe.Add(a, uint32(b1+b3+aq&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3984)) = qi
bD:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aS
	kg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = kg
	kh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = kh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = aR
	dE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = dE
	dF = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = aR
	ki = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = kj
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = dE
	Fn9876(m, l0, b+2776, b+2760, b+2744, b+2728)
	a = m.M
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	goto g
aH:
	if dD == 0 {
		goto D
	}
	jY = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = jY
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = jZ
	gy = Fn10003(m, b+2872)
	a = m.M
	if gy == 0 {
		goto D
	}
	goto C
bw:
	w = base.I32_trunc_sat_f64_u(qf)
	goto bx
U:
	j4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = j4
	j5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = j5
	Fn9162(m, b+3984, b+2856, 227976, 3400368)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	goto bz
bA:
	y = base.I32_trunc_sat_f64_u(qh)
	goto bB
V:
	ke = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = kf
	Fn9162(m, b+3984, b+2792, 294608, 3400440)
	a = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	goto bD
aI:
	A = base.I32_trunc_sat_f64_u(qj)
	goto aJ
E:
	ko = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = ko
	kp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = kp
	Fn9162(m, b+3984, b+2712, 267832, 3400512)
	a = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	goto aL
aM:
	C = base.I32_trunc_sat_f64_u(ql)
	goto aN
F:
	ku = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = ku
	kv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = kv
	Fn9162(m, b+3984, b+2648, 293560, 3400584)
	a = m.M
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	goto aP
h:
	cc = 0
	qn = *(*float64)(unsafe.Add(a, uint32(l2)))
	kB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if kB == 7 {
		goto bE
	}
	E = cc
bF:
	if E == 0 {
		F = cc
		goto bG
	}
	gR = int32(*(*uint16)(unsafe.Add(a, uint32(c+E)+6)))
	F = gR
bG:
	if F == 0 {
		goto W
	}
	at = *(*int32)(unsafe.Add(a, uint32(c+F<<2&28)+uint32(_consts[54])))
	if int32(uint32(at)>>16) != F {
		goto W
	}
	gS = *(*int32)(unsafe.Add(a, uint32(c+E)+12))
	cd = c + gS
	ce = at & 65535
	cf = ce << 3
	kC = int64(*(*uint8)(unsafe.Add(a, uint32(cd+ce+cf&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = kC
	qo = *(*float64)(unsafe.Add(a, uint32(cd+cf+at&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3984)) = qo
bH:
	dK = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = dK
	kF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = kF
	kG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = kG
	Fn9881(m, b+4368, b+2568, b+2552)
	a = m.M
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	goto G
aQ:
	if aV == 0 {
		goto h
	}
	kz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = kz
	kA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = kA
	gQ = Fn10003(m, b+2600)
	a = m.M
	if gQ != 0 {
		goto G
	}
	goto h
bE:
	E = base.I32_trunc_sat_f64_u(qn)
	goto bF
W:
	kD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = kD
	kE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = kE
	Fn9162(m, b+3984, b+2584, 293512, 3400656)
	a = m.M
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	goto bH
H:
	cg = 0
	qp = *(*float64)(unsafe.Add(a, uint32(l2)))
	kM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if kM == 7 {
		goto bI
	}
	G = cg
bJ:
	if G == 0 {
		H = cg
		goto bK
	}
	gW = int32(*(*uint16)(unsafe.Add(a, uint32(c+G)+6)))
	H = gW
bK:
	if H == 0 {
		goto X
	}
	au = *(*int32)(unsafe.Add(a, uint32(c+H<<2&28)+uint32(_consts[55])))
	if int32(uint32(au)>>16) != H {
		goto X
	}
	gX = *(*int32)(unsafe.Add(a, uint32(c+G)+12))
	ch = c + gX
	ci = au & 65535
	cj = ci << 3
	kN = int64(*(*uint8)(unsafe.Add(a, uint32(ch+ci+cj&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = kN
	qq = *(*float64)(unsafe.Add(a, uint32(ch+cj+au&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3984)) = qq
bL:
	dM = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = dM
	kQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = kQ
	kR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = kR
	Fn9881(m, b+3984, b+2504, b+2488)
	a = m.M
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	kS = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = kS
	kT = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = kT
	goto i
aR:
	if aW == 0 {
		goto i
	}
	kK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = kK
	kL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = kL
	gV = Fn10003(m, b+2536)
	a = m.M
	if gV == 0 {
		goto i
	}
	goto H
bI:
	G = base.I32_trunc_sat_f64_u(qp)
	goto bJ
X:
	kO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = kO
	kP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = kP
	Fn9162(m, b+3984, b+2520, 293424, 3400728)
	a = m.M
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	goto bL
j:
	kX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = kX
	kY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = kY
	goto I
aS:
	if aX == 0 {
		goto j
	}
	kV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = kV
	kW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = kW
	g0 = Fn10003(m, b+2472)
	a = m.M
	if g0 != 0 {
		goto I
	}
	goto j
o:
	ns = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = ns
	nt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = nt
	nu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = nu
	nv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = nv
	Fn10155(m, b+3984, b+1320, 267832, 3402024, 1)
	a = m.M
	h8 = m.ExcPending
	if h8 != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = bc
	er = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = er
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = er
	es = 4636455816377925632
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = es
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = es
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = bb
	nw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = nw
	nx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = nx
	Fn9870(m, b+4080, b+1304, b+1288, b+1272)
	a = m.M
	h9 = m.ExcPending
	if h9 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = 37
	bt = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = bt
	f = c + l1
	et = int64(*(*uint8)(unsafe.Add(a, uint32(f)+1072)))
	qT = *(*float64)(unsafe.Add(a, uint32(f)+1064))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = qT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = et
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = et
	ny = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ny
	g = b + 3632
	ah = b + 1256
	ia = m.G0
	e = ia - 48
	m.G0 = e
	c8 = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	if c8 == 6 {
		goto bM
	}
	if c8 != 33 {
		goto bN
	}
	nz = *(*int64)(unsafe.Add(a, uint32(ah)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = nz
	nA = *(*int64)(unsafe.Add(a, uint32(ah)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = nA
	Fn8721(m, e+32, e+16)
	a = m.M
	nB = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = nB
	nC = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e))) = nC
	Fn8779(m, g, e)
	a = m.M
Y:
	m.G0 = e + 48
	eu = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	if 1 < uint64(eu+-1) {
		goto bO
	}
	fD = *(*float64)(unsafe.Add(a, uint32(b)+3632))
	fE = float64(0)
	if base.F64_gt(fD, fE)|base.F64_lt(fD, fE) == 1 {
		goto Z
	}
	goto n
k:
	dR = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = dR
	dS = 4634978072750194688
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = dS
	k3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = k3
	k4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = k4
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = dS
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = dR
	Fn9906(m, b+3776, b+2408, b+2392)
	a = m.M
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	dT = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	if 1 < uint64(dT+-1) {
		goto bP
	}
	fk = *(*float64)(unsafe.Add(a, uint32(b)+3776))
	fl = float64(0)
	if base.F64_gt(fk, fl)|base.F64_lt(fk, fl) != 1 {
		goto p
	}
	goto f
aT:
	if dQ == 0 {
		goto k
	}
	k1 = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = k1
	k2 = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = k2
	g2 = Fn10003(m, b+2424)
	a = m.M
	if g2 != 0 {
		goto f
	}
	goto k
p:
	dU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	if 1 < uint64(dU+-1) {
		goto bQ
	}
	fm = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	fn = float64(0)
	if base.F64_gt(fm, fn)|base.F64_lt(fm, fn) == 1 {
		goto f
	}
	goto o
bP:
	if dT == 0 {
		goto p
	}
	k5 = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = k5
	k6 = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = k6
	g4 = Fn10003(m, b+2376)
	a = m.M
	if g4 != 0 {
		goto f
	}
	goto p
bQ:
	if dU == 0 {
		goto o
	}
	k7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = k7
	k8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = k8
	g5 = Fn10003(m, b+2360)
	a = m.M
	if g5 == 0 {
		goto o
	}
	goto f
aU:
	I = base.I32_trunc_sat_f64_u(qr)
	goto aV
J:
	lb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = lb
	lc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = lc
	Fn9162(m, b+3984, b+2344, 244960, 3400800)
	a = m.M
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	goto aX
K:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = 4684172971755962368
	co = 0
	qt = *(*float64)(unsafe.Add(a, uint32(l2)))
	lh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if lh == 7 {
		goto bR
	}
	K = co
bS:
	if K == 0 {
		L = co
		goto bT
	}
	hb = int32(*(*uint16)(unsafe.Add(a, uint32(c+K)+6)))
	L = hb
bT:
	if L == 0 {
		goto aa
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c+L<<2&28)+uint32(_consts[56])))
	if int32(uint32(aw)>>16) != L {
		goto aa
	}
	hc = *(*int32)(unsafe.Add(a, uint32(c+K)+12))
	cp = c + hc
	cq = aw & 65535
	cr = cq << 3
	li = int64(*(*uint8)(unsafe.Add(a, uint32(cp+cq+cr&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = li
	qu = *(*float64)(unsafe.Add(a, uint32(cp+cr+aw&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3984)) = qu
bU:
	dY = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = dZ
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = dZ
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = dY
	ll = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = ll
	lm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = lm
	Fn9881(m, b+3744, b+2264, b+2248)
	a = m.M
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	if 1 < uint64(d0+-1) {
		goto bV
	}
	fq = *(*float64)(unsafe.Add(a, uint32(b)+3744))
	fr = float64(0)
	if base.F64_gt(fq, fr)|base.F64_lt(fq, fr) != 1 {
		goto q
	}
ab:
	lK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = lK
	lL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = lL
	Fn9907(m, b+3984, b+2088)
	a = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	goto a3
aY:
	if dX == 0 {
		goto L
	}
	lf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = lf
	lg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = lg
	ha = Fn10003(m, b+2296)
	a = m.M
	if ha == 0 {
		goto L
	}
	goto K
bR:
	K = base.I32_trunc_sat_f64_u(qt)
	goto bS
aa:
	lj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = lj
	lk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = lk
	Fn9162(m, b+3984, b+2280, 290616, 3400872)
	a = m.M
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	goto bU
q:
	lp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = lp
	lq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = lq
	cs = 0
	qv = *(*float64)(unsafe.Add(a, uint32(l2)))
	lr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if lr == 7 {
		goto bW
	}
	N = cs
bX:
	if N == 0 {
		O = cs
		goto bY
	}
	hg = int32(*(*uint16)(unsafe.Add(a, uint32(c+N)+6)))
	O = hg
bY:
	if O == 0 {
		goto ac
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c+O<<2&28)+uint32(_consts[57])))
	if int32(uint32(ax)>>16) != O {
		goto ac
	}
	hh = *(*int32)(unsafe.Add(a, uint32(c+N)+12))
	ct = c + hh
	cu = ax & 65535
	cv = cu << 3
	ls = int64(*(*uint8)(unsafe.Add(a, uint32(ct+cu+cv&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = ls
	qw = *(*float64)(unsafe.Add(a, uint32(ct+cv+ax&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3984)) = qw
bZ:
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = d2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = base.F64_convert_i32_u(l1)
	cw = c + l1
	d3 = int64(*(*uint8)(unsafe.Add(a, uint32(cw)+144)))
	qx = *(*float64)(unsafe.Add(a, uint32(cw)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = qx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = d3
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = d3
	lv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = lv
	Fn10157(m, b+4272, b+2200, 234072, 3401016)
	a = m.M
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
	lw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = lw
	lx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = lx
	cx = 0
	qy = *(*float64)(unsafe.Add(a, uint32(l2)))
	ly = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ly == 7 {
		goto b0
	}
	P = cx
b1:
	if P == 0 {
		Q = cx
		goto b2
	}
	hk = int32(*(*uint16)(unsafe.Add(a, uint32(c+P)+6)))
	Q = hk
b2:
	if Q == 0 {
		goto ad
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c+Q<<2&28)+uint32(_consts[58])))
	if int32(uint32(ay)>>16) != Q {
		goto ad
	}
	hl = *(*int32)(unsafe.Add(a, uint32(c+P)+12))
	cy = c + hl
	cz = ay & 65535
	cA = cz << 3
	lz = int64(*(*uint8)(unsafe.Add(a, uint32(cy+cz+cA&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = lz
	qz = *(*float64)(unsafe.Add(a, uint32(cy+cA+ay&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3984)) = qz
b3:
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = d5
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = d5
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = d4
	Fn10157(m, b+4128, b+2168, 262944, 3401160)
	a = m.M
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	lC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = lC
	lD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = lD
	lE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	lF = *(*int64)(unsafe.Add(a, uint32(l2)))
	lG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = lG
	lH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = lH
	lI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = lI
	lJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = lJ
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = lF
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = lE
	Fn9876(m, b+3984, b+2152, b+2136, b+2120, b+2104)
	a = m.M
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	goto ab
bV:
	if d0 == 0 {
		goto q
	}
	ln = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = ln
	lo = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = lo
	hf = Fn10003(m, b+2232)
	a = m.M
	if hf != 0 {
		goto ab
	}
	goto q
bW:
	N = base.I32_trunc_sat_f64_u(qv)
	goto bX
ac:
	lt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = lt
	lu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = lu
	Fn9162(m, b+3984, b+2216, 245448, 3400944)
	a = m.M
	hi = m.ExcPending
	if hi != 0 {
		goto a
	}
	goto bZ
b0:
	P = base.I32_trunc_sat_f64_u(qy)
	goto b1
ad:
	lA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = lA
	lB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = lB
	Fn9162(m, b+3984, b+2184, 245536, 3401088)
	a = m.M
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	goto b3
aZ:
	R = base.I32_trunc_sat_f64_u(qA)
	goto a0
M:
	lO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = lO
	lP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = lP
	Fn9162(m, b+3984, b+2072, 245536, 3401232)
	a = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	goto a2
a4:
	T = base.I32_trunc_sat_f64_u(qC)
	goto a5
N:
	lW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = lW
	lX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = lX
	Fn9162(m, b+3984, b+2024, 294624, 3401376)
	a = m.M
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	goto a7
a8:
	V = base.I32_trunc_sat_f64_u(qE)
	goto a9
O:
	mc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = mc
	md = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = md
	Fn9162(m, b+3984, b+1928, 245008, 3401448)
	a = m.M
	hB = m.ExcPending
	if hB != 0 {
		goto a
	}
	goto bb
P:
	eh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	if 1 < uint64(eh+-1) {
		goto b4
	}
	fu = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	fv = float64(0)
	if base.F64_gt(fu, fv)|base.F64_lt(fu, fv) == 1 {
		goto ae
	}
	goto d
bc:
	if eg == 0 {
		goto d
	}
	mk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = mk
	ml = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = ml
	hE = Fn10003(m, b+1816)
	a = m.M
	if hE == 0 {
		goto d
	}
	goto P
ae:
	mo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = mo
	mp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = mp
	cN = 0
	qG = *(*float64)(unsafe.Add(a, uint32(l2)))
	mq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if mq == 7 {
		goto b5
	}
	X = cN
b6:
	if X == 0 {
		Y = cN
		goto b7
	}
	hG = int32(*(*uint16)(unsafe.Add(a, uint32(c+X)+6)))
	Y = hG
b7:
	if Y == 0 {
		goto af
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c+Y<<2&28)+uint32(_consts[59])))
	if int32(uint32(aC)>>16) != Y {
		goto af
	}
	hH = *(*int32)(unsafe.Add(a, uint32(c+X)+12))
	cO = c + hH
	cP = aC & 65535
	cQ = cP << 3
	mr = int64(*(*uint8)(unsafe.Add(a, uint32(cO+cP+cQ&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = mr
	qH = *(*float64)(unsafe.Add(a, uint32(cO+cQ+aC&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3984)) = qH
b8:
	ei = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ej
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ei
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = ej
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = base.F64_convert_i32_u(l1)
	cR = c + l1
	ek = int64(*(*uint8)(unsafe.Add(a, uint32(cR)+144)))
	qI = *(*float64)(unsafe.Add(a, uint32(cR)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = qI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ek
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = ek
	mu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = mu
	Fn10157(m, b+3984, b+1768, 234984, 3401592)
	a = m.M
	hJ = m.ExcPending
	if hJ != 0 {
		goto a
	}
	el = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = em
	mv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = mv
	mw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = mw
	mx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = mx
	my = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = my
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = em
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = el
	mz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = mz
	mA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = mA
	Fn9876(m, b+3984, b+1752, b+1736, b+1720, b+1704)
	a = m.M
	hK = m.ExcPending
	if hK != 0 {
		goto a
	}
	goto d
b4:
	if eh == 0 {
		goto d
	}
	mm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = mm
	mn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = mn
	hF = Fn10003(m, b+1800)
	a = m.M
	if hF == 0 {
		goto d
	}
	goto ae
b5:
	X = base.I32_trunc_sat_f64_u(qG)
	goto b6
af:
	ms = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = ms
	mt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = mt
	Fn9162(m, b+3984, b+1784, 245448, 3401520)
	a = m.M
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	goto b8
e:
	hZ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	if hZ != 7 {
		goto b9
	}
	qO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	if base.I32_trunc_sat_f64_u(qO) == 0 {
		goto ca
	}
b9:
	m6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = m6
	m7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = m7
	c0 = 0
	qP = *(*float64)(unsafe.Add(a, uint32(l2)))
	m8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if m8 == 7 {
		goto cb
	}
	ad = c0
cc:
	if ad == 0 {
		ae = c0
		goto cd
	}
	h0 = int32(*(*uint16)(unsafe.Add(a, uint32(c+ad)+6)))
	ae = h0
cd:
	if ae == 0 {
		goto ag
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c+ae<<2&28)+uint32(_consts[60])))
	if int32(uint32(aF)>>16) != ae {
		goto ag
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(c+ad)+12))
	c1 = c + h1
	c2 = aF & 65535
	c3 = c2 << 3
	m9 = int64(*(*uint8)(unsafe.Add(a, uint32(c1+c2+c3&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = m9
	qQ = *(*float64)(unsafe.Add(a, uint32(c1+c3+aF&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3984)) = qQ
ce:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = a7
	nc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = nc
	nd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = nd
	ne = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = ne
	nf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = nf
	Fn9870(m, b+3984, b+1448, b+1432, b+1416)
	a = m.M
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
ca:
	ng = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = ng
	nh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = nh
	c4 = 0
	qR = *(*float64)(unsafe.Add(a, uint32(l2)))
	ni = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ni == 7 {
		goto cf
	}
	af = c4
cg:
	if af == 0 {
		ag = c4
		goto ch
	}
	h4 = int32(*(*uint16)(unsafe.Add(a, uint32(c+af)+6)))
	ag = h4
ch:
	if ag == 0 {
		goto ah
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c+ag<<2&28)+uint32(_consts[61])))
	if int32(uint32(aG)>>16) != ag {
		goto ah
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(c+af)+12))
	c5 = c + h5
	c6 = aG & 65535
	c7 = c6 << 3
	nj = int64(*(*uint8)(unsafe.Add(a, uint32(c5+c6+c7&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = nj
	qS = *(*float64)(unsafe.Add(a, uint32(c5+c7+aG&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3984)) = qS
ci:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = ba
	nm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = nm
	nn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = nn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = a9
	no = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = no
	np = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = np
	nq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = nq
	nr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = nr
	Fn9876(m, l0, b+1384, b+1368, b+1352, b+1336)
	a = m.M
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
	goto g
l:
	mD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = mD
	mE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = mE
	cS = 0
	qJ = *(*float64)(unsafe.Add(a, uint32(l2)))
	mF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if mF == 7 {
		goto cj
	}
	Z = cS
ck:
	if Z == 0 {
		aa = cS
		goto cl
	}
	hM = int32(*(*uint16)(unsafe.Add(a, uint32(c+Z)+6)))
	aa = hM
cl:
	if aa == 0 {
		goto ai
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c+aa<<2&28)+uint32(_consts[62])))
	if int32(uint32(aD)>>16) != aa {
		goto ai
	}
	hN = *(*int32)(unsafe.Add(a, uint32(c+Z)+12))
	cT = c + hN
	cU = aD & 65535
	cV = cU << 3
	mG = int64(*(*uint8)(unsafe.Add(a, uint32(cT+cU+cV&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = mG
	qK = *(*float64)(unsafe.Add(a, uint32(cT+cV+aD&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3984)) = qK
cm:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = a2
	eo = 4636948397587169280
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = eo
	ep = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = ep
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = a2
	mJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = mJ
	mK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = mK
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = eo
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = ep
	Fn9870(m, b+3680, b+1656, b+1640, b+1624)
	a = m.M
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
	eq = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	if 1 < uint64(eq+-1) {
		goto cn
	}
	fy = *(*float64)(unsafe.Add(a, uint32(b)+3680))
	fz = float64(0)
	if base.F64_gt(fy, fz)|base.F64_lt(fy, fz) == 1 {
		goto m
	}
	goto e
bd:
	if en == 0 {
		goto l
	}
	mB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = mB
	mC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = mC
	hL = Fn10003(m, b+1688)
	a = m.M
	if hL != 0 {
		goto m
	}
	goto l
cj:
	Z = base.I32_trunc_sat_f64_u(qJ)
	goto ck
ai:
	mH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = mH
	mI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = mI
	Fn9162(m, b+3984, b+1672, 267832, 3401664)
	a = m.M
	hO = m.ExcPending
	if hO != 0 {
		goto a
	}
	goto cm
cn:
	if eq == 0 {
		goto e
	}
	mL = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = mL
	mM = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = mM
	hQ = Fn10003(m, b+1608)
	a = m.M
	if hQ == 0 {
		goto e
	}
	goto m
co:
	if base.I32_wrap_i64(a4) != 1 {
		goto e
	}
	if base.I32_trunc_sat_f64_u(fB) != 1 {
		goto e
	}
	goto bg
be:
	mP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = mP
	mQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = mQ
	Fn9872(m, b+3984, b+1576)
	a = m.M
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = a4
	mR = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = mR
	fB = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	if a4 != 1 {
		goto co
	}
	fC = fB
	goto bf
bh:
	ab = base.I32_trunc_sat_f64_u(qM)
	goto bi
Q:
	mW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = mW
	mX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = mX
	Fn9162(m, b+3984, b+1560, 294640, 3401808)
	a = m.M
	hX = m.ExcPending
	if hX != 0 {
		goto a
	}
	goto bk
cb:
	ad = base.I32_trunc_sat_f64_u(qP)
	goto cc
ag:
	na = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = na
	nb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = nb
	Fn9162(m, b+3984, b+1464, 227976, 3401880)
	a = m.M
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	goto ce
cf:
	af = base.I32_trunc_sat_f64_u(qR)
	goto cg
ah:
	nk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = nk
	nl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = nl
	Fn9162(m, b+3984, b+1400, 294608, 3401952)
	a = m.M
	h6 = m.ExcPending
	if h6 != 0 {
		goto a
	}
	goto ci
bM:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	ib = *(*int32)(unsafe.Add(a, _consts[36]))
	qU = *(*float64)(unsafe.Add(a, uint32(ah)))
	ic = *(*int32)(unsafe.Add(a, uint32(ib+base.I32_trunc_sat_f64_u(qU))))
	id = int32(*(*uint8)(unsafe.Add(a, uint32(ic)+uint32(_consts[63]))))
	*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_convert_i32_u(int32(uint32(id)>>4) & 1)
	goto Y
bN:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	goto Y
Z:
	c9 = b + 3984
	Fn9120(m, c9, 8)
	a = m.M
	nF = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = nF
	nG = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = nG
	nH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = nH
	nI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = nI
	Fn10157(m, c9, b+1224, 376, 3402096)
	a = m.M
	ig = m.ExcPending
	if ig != 0 {
		goto a
	}
	ev = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = ew
	nJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = nJ
	nK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = nK
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ew
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = ev
	Fn9306(m, b+3984, b+1208, b+1192)
	a = m.M
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = -2251799813685248
	ex = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ey
	nL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = nL
	nM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = nM
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ex
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = ey
	Fn9895(m, b+4064, b+1176, b+1160, b+1144, 0, b+3624)
	a = m.M
	ii = m.ExcPending
	if ii != 0 {
		goto a
	}
	nN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = nN
	nO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = nO
	nP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = nP
	nQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = nQ
	Fn10155(m, b+3984, b+1128, 277096, 3402168, 1)
	a = m.M
	ij = m.ExcPending
	if ij != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = be
	ez = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = ez
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ez
	eA = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = eA
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = eA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = be
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = bd
	nR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = nR
	nS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = nS
	nT = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = nT
	nU = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = nU
	Fn9876(m, b+4048, b+1112, b+1096, b+1080, b+1064)
	a = m.M
	ik = m.ExcPending
	if ik != 0 {
		goto a
	}
	nV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = nV
	nW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = nW
	nX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = nX
	nY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = nY
	Fn10155(m, b+3984, b+1048, 267832, 3402240, 1)
	a = m.M
	il = m.ExcPending
	if il != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = bg
	eB = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = eB
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = eB
	eC = 4636948397587169280
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = eC
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = eC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = bf
	nZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = nZ
	n0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = n0
	Fn9870(m, b+4032, b+1032, b+1016, b+1000)
	a = m.M
	im = m.ExcPending
	if im != 0 {
		goto a
	}
	eD = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	if 1 < uint64(eD+-1) {
		goto cp
	}
	fF = *(*float64)(unsafe.Add(a, uint32(b)+4032))
	fG = float64(0)
	if base.F64_gt(fF, fG)|base.F64_lt(fF, fG) == 1 {
		goto aj
	}
b:
	eS = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	if 1 < uint64(eS+-1) {
		goto cq
	}
	fL = *(*float64)(unsafe.Add(a, uint32(b)+4032))
	fM = float64(0)
	if base.F64_gt(fL, fM)|base.F64_lt(fL, fM) != 1 {
		goto r
	}
s:
	oF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = oF
	oG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = oG
	oH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = oH
	oI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = oI
	Fn10155(m, b+3984, b+616, 268968, 3402672, 1)
	a = m.M
	iC = m.ExcPending
	if iC != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bh
	oJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = oJ
	oK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = oK
	oL = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = oL
	oM = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = oM
	Fn9870(m, b+3984, b+600, b+584, b+568)
	a = m.M
	iD = m.ExcPending
	if iD != 0 {
		goto a
	}
	oN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = oN
	oO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = oO
	oP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = oP
	oQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = oQ
	Fn10155(m, b+3984, b+552, 245352, 3402744, 1)
	a = m.M
	iE = m.ExcPending
	if iE != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = bk
	eW = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = eW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = bj
	eX = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = eX
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bj
	oR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = oR
	oS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = oS
	oT = *(*int64)(unsafe.Add(a, uint32(b)+4056))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = oT
	oU = *(*int64)(unsafe.Add(a, uint32(b)+4048))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = oU
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = eX
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = eW
	Fn9876(m, b+3984, b+536, b+520, b+504, b+488)
	a = m.M
	iF = m.ExcPending
	if iF != 0 {
		goto a
	}
	eY = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	if 1 < uint64(eY+-1) {
		goto cr
	}
	fP = *(*float64)(unsafe.Add(a, uint32(b)+4032))
	fQ = float64(0)
	if base.F64_gt(fP, fQ)|base.F64_lt(fP, fQ) != 1 {
		goto t
	}
cs:
	fR = float64(98400)
ct:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = fR
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = 195
	oX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = oX
	oY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = oY
	oZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = oZ
	o0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = o0
	o1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = o1
	Fn10155(m, b+3984, b+456, 270008, 3402816, 1)
	a = m.M
	iH = m.ExcPending
	if iH != 0 {
		goto a
	}
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = e0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = e0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = eZ
	o2 = *(*int64)(unsafe.Add(a, uint32(b)+4048))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = o2
	o3 = *(*int64)(unsafe.Add(a, uint32(b)+4056))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = o3
	o4 = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = o4
	o5 = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = o5
	Fn9120(m, b+3984, 2)
	a = m.M
	o6 = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = o6
	o7 = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = o7
	qX = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	ai = c + base.I32_trunc_sat_f64_u(qX)
	qY = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*float64)(unsafe.Add(a, uint32(ai)+24)) = qY
	o8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*uint8)(unsafe.Add(a, uint32(ai)+16)) = uint8(o8)
	iI = 1
	*(*uint16)(unsafe.Add(a, uint32(ai))) = uint16(iI)
	da = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[64])))
	if da != 0 {
		goto cu
	}
	iJ = Fn10115(m, 294656)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3512)) = base.F64_convert_i32_u(iJ)
	e1 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = e1
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = e1
	o9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = o9
	pa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = pa
	pb = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = pb
	Fn9394(m, b+3984, b+440, 2221224, b+424)
	a = m.M
	iK = m.ExcPending
	if iK != 0 {
		goto a
	}
cv:
	pc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = pc
	pd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = pd
	pe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = pe
	pf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = pf
	pg = *(*int64)(unsafe.Add(a, uint32(b)+4048))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = pg
	ph = *(*int64)(unsafe.Add(a, uint32(b)+4056))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ph
	pi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = pi
	pj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = pj
	Fn9876(m, b+3984, b+408, b+392, b+376, b+360)
	a = m.M
	iL = m.ExcPending
	if iL != 0 {
		goto a
	}
	pk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = pk
	pl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = pl
	pm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = pm
	pn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = pn
	Fn10155(m, b+3984, b+344, 294640, 3402888, 1)
	a = m.M
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = bm
	po = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = po
	pp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = pp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bl
	pq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = pq
	pr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = pr
	ps = *(*int64)(unsafe.Add(a, uint32(b)+4056))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ps
	pt = *(*int64)(unsafe.Add(a, uint32(b)+4048))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = pt
	pu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = pu
	pv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = pv
	Fn9933(m, l0, b+328, b+312, b+296, b+280, b+264)
	a = m.M
	iN = m.ExcPending
	if iN != 0 {
		goto a
	}
	goto g
bO:
	if eu == 0 {
		goto n
	}
	nD = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = nD
	nE = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = nE
	ie = Fn10003(m, b+1240)
	a = m.M
	if ie == 0 {
		goto n
	}
	goto Z
aj:
	eE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	if 1 < uint64(eE+-1) {
		goto cw
	}
	fH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	fI = float64(0)
	if base.F64_gt(fH, fI)|base.F64_lt(fH, fI) == 1 {
		goto ak
	}
u:
	eK = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = eK
	og = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = og
	oh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = oh
	eL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = eL
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = eL
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = eK
	is = Fn10154(m, b+856, b+840)
	a = m.M
	if is == 0 {
		goto b
	}
	eM = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	if 1 < uint64(eM+-1) {
		goto cx
	}
	fJ = *(*float64)(unsafe.Add(a, uint32(b)+4080))
	fK = float64(0)
	if base.F64_gt(fJ, fK)|base.F64_lt(fJ, fK) == 1 {
		goto al
	}
	goto b
cp:
	if eD == 0 {
		goto b
	}
	n1 = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = n1
	n2 = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = n2
	in = Fn10003(m, b+984)
	a = m.M
	if in == 0 {
		goto b
	}
	goto aj
ak:
	n5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = n5
	n6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = n6
	n7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = n7
	n8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = n8
	Fn10155(m, b+3984, b+952, 245448, 3402312, 1)
	a = m.M
	ip = m.ExcPending
	if ip != 0 {
		goto a
	}
	eF = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = eG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = eF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = eG
	eH = int64(*(*uint8)(unsafe.Add(a, uint32(f)+144)))
	qV = *(*float64)(unsafe.Add(a, uint32(f)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = qV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = eH
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = eH
	n9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = n9
	Fn10157(m, b+3984, b+936, 235016, 3402384)
	a = m.M
	iq = m.ExcPending
	if iq != 0 {
		goto a
	}
	eI = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = eJ
	oa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = oa
	ob = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ob
	oc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = oc
	od = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = od
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = eJ
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = eI
	oe = *(*int64)(unsafe.Add(a, uint32(b)+4048))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = oe
	of = *(*int64)(unsafe.Add(a, uint32(b)+4056))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = of
	Fn9876(m, b+3984, b+920, b+904, b+888, b+872)
	a = m.M
	ir = m.ExcPending
	if ir != 0 {
		goto a
	}
	goto u
cw:
	if eE == 0 {
		goto u
	}
	n3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = n3
	n4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = n4
	io = Fn10003(m, b+968)
	a = m.M
	if io == 0 {
		goto u
	}
	goto ak
al:
	ok = *(*int64)(unsafe.Add(a, uint32(b)+4056))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ok
	ol = *(*int64)(unsafe.Add(a, uint32(b)+4048))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ol
	Fn10157(m, b+4368, b+808, 97528, 3402456)
	a = m.M
	iu = m.ExcPending
	if iu != 0 {
		goto a
	}
	om = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = om
	on = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = on
	iv = Fn10129(m, b+792, 102208, 10)
	a = m.M
	if iv == 0 {
		goto b
	}
	oo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = oo
	op = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = op
	oq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = oq
	or = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = or
	Fn10155(m, b+3984, b+776, 245448, 3402528, 1)
	a = m.M
	iw = m.ExcPending
	if iw != 0 {
		goto a
	}
	eN = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = eO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = eN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = eO
	eP = int64(*(*uint8)(unsafe.Add(a, uint32(f)+144)))
	qW = *(*float64)(unsafe.Add(a, uint32(f)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = qW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = eP
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = eP
	os = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = os
	Fn10157(m, b+3984, b+760, 235000, 3402600)
	a = m.M
	ix = m.ExcPending
	if ix != 0 {
		goto a
	}
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = eR
	ot = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ot
	ou = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ou
	ov = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ov
	ow = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ow
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = eR
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = eQ
	ox = *(*int64)(unsafe.Add(a, uint32(b)+4048))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ox
	oy = *(*int64)(unsafe.Add(a, uint32(b)+4056))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = oy
	Fn9876(m, b+3984, b+744, b+728, b+712, b+696)
	a = m.M
	iy = m.ExcPending
	if iy != 0 {
		goto a
	}
	goto b
cx:
	if eM == 0 {
		goto b
	}
	oi = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = oi
	oj = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = oj
	it = Fn10003(m, b+824)
	a = m.M
	if it == 0 {
		goto b
	}
	goto al
v:
	pw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = pw
	px = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = px
	py = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = py
	pz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = pz
	Fn10155(m, b+3984, b+248, 268664, 3402960, 1)
	a = m.M
	iO = m.ExcPending
	if iO != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = bo
	e2 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = e2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = bn
	e3 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = e3
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bn
	pA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = pA
	pB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = pB
	pC = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = pC
	pD = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = pD
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e3
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e2
	Fn9876(m, b+3984, b+232, b+216, b+200, b+184)
	a = m.M
	iP = m.ExcPending
	if iP != 0 {
		goto a
	}
	e4 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = e4
	e5 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = e5
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e4
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = e5
	pE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = pE
	pF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = pF
	iQ = Fn10154(m, b+168, b+152)
	a = m.M
	if iQ != 0 {
		goto cy
	}
	pG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = pG
	pH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = pH
	pI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = pI
	pJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = pJ
	Fn10155(m, b+3984, b+136, 227976, 3403032, 1)
	a = m.M
	iR = m.ExcPending
	if iR != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bp
	pK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = pK
	pL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = pL
	pM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = pM
	pN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = pN
	Fn9870(m, b+3984, b+120, b+104, b+88)
	a = m.M
	iS = m.ExcPending
	if iS != 0 {
		goto a
	}
cy:
	pO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = pO
	pP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = pP
	pQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = pQ
	pR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = pR
	Fn10155(m, b+3984, b+72, 294608, 3403104, 1)
	a = m.M
	iT = m.ExcPending
	if iT != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = bs
	pS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = pS
	pT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = pT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = br
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = br
	pU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = pU
	pV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = pV
	pW = *(*int64)(unsafe.Add(a, uint32(b)+4056))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = pW
	pX = *(*int64)(unsafe.Add(a, uint32(b)+4048))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = pX
	Fn9876(m, l0, b+56, b+40, b+24, b+8)
	a = m.M
	iU = m.ExcPending
	if iU != 0 {
		goto a
	}
	goto g
r:
	eT = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = eT
	eU = 4633359591634108416
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = eU
	oB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = oB
	oC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = oC
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = eU
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = eT
	Fn9906(m, b+3560, b+664, b+648)
	a = m.M
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
	eV = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	if 1 < uint64(eV+-1) {
		goto cz
	}
	fN = *(*float64)(unsafe.Add(a, uint32(b)+3560))
	fO = float64(0)
	if base.F64_gt(fN, fO)|base.F64_lt(fN, fO) == 1 {
		goto s
	}
	goto v
cq:
	if eS == 0 {
		goto r
	}
	oz = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = oz
	oA = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = oA
	iz = Fn10003(m, b+680)
	a = m.M
	if iz != 0 {
		goto s
	}
	goto r
cz:
	if eV == 0 {
		goto v
	}
	oD = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = oD
	oE = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = oE
	iB = Fn10003(m, b+632)
	a = m.M
	if iB == 0 {
		goto v
	}
	goto s
t:
	fR = float64(98352)
	goto ct
cr:
	if eY == 0 {
		goto t
	}
	oV = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = oV
	oW = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = oW
	iG = Fn10003(m, b+472)
	a = m.M
	if iG != 0 {
		goto cs
	}
	goto t
cu:
	*(*uint16)(unsafe.Add(a, uint32(ai)+6)) = uint16(da)
	goto cv
}
func Fn4008(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var cR, b, cS, cT, cU, cV, cW, cX, ae, d, B, aq, cY, cZ, ar, L int32
	var c0, N, af, c1, as, at, au, c2, c3, c4, c5, c6, c7, c8, c9, da int32
	var db, dc, dd, de, df, av, C, aw, dg, dh, di, dj, dk, ax, O, dl int32
	var P, ag, dm, ay, az, aA, dn, do, dp, e, dq, aB, i, dr, ds, aC int32
	var dt, du, aD, Q, dv, R, ah, dw, aE, aF, aG, dx, dy, dz, dA, aH int32
	var j, dB, dC, aI, dD, dE, aJ, S, dF, T, ai, dG, aK, aL, aM, dH int32
	var dI, dJ, dK, aN, k, dL, dM, aO, dN, dO, aP, U, dP, V, aj, dQ int32
	var aQ, aR, aS, dR, dS, dT, dU, aT, l, dV, dW, aU, dX, dY, dZ, aV int32
	var aW, ak, W, d0, d1, d2, d3, o, aX, d4, X, d5, aY, d6, aZ, K int32
	var d7, a0, d8, d9, a1, y, ea, p, a2, eb, ec, a3, q, a4, ed, ee int32
	var a5, D, ef, a6, eg, eh, ei, ej, ek, el, em, a7, r, a8, a9, en int32
	var eo, ba, s, bb, ep, eq, bc, E, er, bd, es, et, eu, ev, ew, be int32
	var z, ex, bf, ey, ez, bg, t, bh, eA, eB, bi, F, eC, bj, eD, eE int32
	var eF, eG, bk, al, bl, g, eH, eI, bm, eJ, eK, bn, u, bo, eL, eM int32
	var bp, G, eN, bq, eO, eP, eQ, eR, br, n, eS, eT, bs, eU, eV, bt int32
	var H, eW, bu, eX, eY, eZ, bv, h, e0, e1, bw, e2, e3, bx, v, e4 int32
	var by, e5, e6, bz, I, e7, bA, e8, e9, fa, am, J, bB, fb, fc, fd int32
	var fe, bC, w, ff, bD, fg, fh, bE, A, fi, bF, fj, fk, fl, fm, fn int32
	var fo, fp, fq, fr int32
	var c, fs, ft, fu, fv, fw, fx, bG, bH, fy, bI, fz, fA, fB, fC, fD int64
	var fE, fF, fG, fH, fI, fJ, an, ao, fK, fL, fM, fN, fO, fP, fQ, fR int64
	var fS, fT, ap, fU, fV, fW, fX, fY, bJ, fZ, f0, f1, f2, f3, f4, f5 int64
	var f6, f7, bK, bL, f8, f9, ga, gb, gc, gd, ge, gf, gg, gh, gi, gj int64
	var gk, bM, gl, gm, gn, gp, gq, gr, gs, gt, gu, gv, gw, bN, gx, gy int64
	var gz, x, gA, gB, gC, gD, gE, bO, bP, gF, gG, gH, gI, gJ, bQ, gK int64
	var gL, gM, gN, gO, gP, gQ, gR, gS, bR, bS, gT, gU, gV, gW, gX, bT int64
	var gY, gZ, g0, g1, g2, g3, g4, g5, g6, bU, bV, g7, g8, g9, ha, hb int64
	var bW, hc, hd, he, hf, hg, hh, hi, hj, hk, bX, bY, hl, hm, hn, ho int64
	var hp, bZ, hq, hr, hs, ht, hu, hv, hw, b0, b1, hx, hy, hz, b2, b3 int64
	var Y, hA, hB, hC, hD, hE, hF, hG, b4, hH, hI, hJ, hK, b5, hL, hM int64
	var hN, hO, hP, b6, hQ, hR, hS, hT, b7, hU, hV, hW, hX, hY, b8, b9 int64
	var hZ, h0, Z, h1, h2, h3, h4, h5, h6, h7, h8, aa, h9, ia, ib, ic int64
	var id, ie, ig, ca, ih, ii, ij, ik, cb, il, im, in, io, cc, ip, iq int64
	var ir, is, it, cd, ce, iu, iv, ab, iw, ix, iy, iz, iA, iB, iC, cf int64
	var iD, iE, iF, iG, cg, iH, iI, iJ, iK, ch, iL, iM, iN, iO, iP, ci int64
	var cj, iQ, iR, ac, iS, iT, iU, iV, iW, iX, iY, iZ, i0, i1, i2, ck int64
	var i3, i4, i5, i6, cl, i7, i8, i9, ja, cm, jb, jc, jd, je, jf, cn int64
	var co, jg, jh, ji, jj, cp, jk, jl, jm, jn, cq, jo, jp, jq, jr, js int64
	var ad, jt, ju, jv, jw, jx, jy, jz, cr, jA, jB, jC, jD, cs, jE, jF int64
	var jG, jH, ct, jI, jJ, jK, jL, jM, jN, jO, jP, cu, jQ, jR, jS, cv int64
	var cw, jT, jU, cx, jV, jW, jX, jY, cy, jZ, j0, j1, j2, j3, j4, j5 int64
	var j6, j7, j8, j9, ka, kb, cz int64
	var kc, kd, ke, kf, kg, kh, cA, cB, ki, kj, kk, kl, km, kn, f, ko float64
	var kp, kq, kr, ks, kt, ku, kv, kw, kx, ky, kz, kA, kB, kC, kD, kE float64
	var kF, kG, kH, kI, cC, cD, cE, kJ, kK, kL, kM, kN, kO, kP, cF, cG float64
	var kQ, kR, kS, kT, kU, cH, cI, kV, kW, kX, kY, kZ, k0, cJ, cK, k1 float64
	var k2, k3, cL, cM, k4, k5, cN, cO, k6, k7, cP, k8, k9, cQ, la float64
	cR = m.G0
	b = cR - 7648
	m.G0 = b
	if 33030144 <= uint32(b+3504) {
		goto d
	}
	cS = *(*int32)(unsafe.Add(a, _consts[37]))
	if uint32(cS-(b+3504)) < 131073 {
		goto d
	}
	Fn8678(m, b+3504)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = c
	fs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = ft
	Fn10157(m, b+3488, b+2192, 268120, 6042552)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	fu = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = fv
	Fn10157(m, b+3472, b+2176, 625488, 6042624)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	cW = *(*int32)(unsafe.Add(a, uint32(b)+3480))
	if cW != 7 {
		goto b
	}
	kc = *(*float64)(unsafe.Add(a, uint32(b)+3472))
	if base.I32_trunc_sat_f64_u(kc) != 0 {
		goto b
	}
	fw = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = fx
	Fn10157(m, b+5600, b+2160, 625488, 6042696)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = bG
	ae = 2
	Fn9120(m, b+3440, ae)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[36]))
	kd = *(*float64)(unsafe.Add(a, uint32(b)+3440))
	B = d + base.I32_trunc_sat_f64_u(kd)
	*(*uint8)(unsafe.Add(a, uint32(B)+16)) = uint8(ae)
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = 4607182418800017408
	ke = *(*float64)(unsafe.Add(a, uint32(b)+3472))
	*(*float64)(unsafe.Add(a, uint32(B)+32)) = ke
	fy = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*uint8)(unsafe.Add(a, uint32(B)+17)) = uint8(fy)
	*(*uint16)(unsafe.Add(a, uint32(B))) = uint16(ae)
	aq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[67])))
	if aq != 0 {
		goto k
	}
	cY = Fn10115(m, 885552)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = base.F64_convert_i32_u(cY)
	bI = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = bI
	fz = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = fB
	Fn9394(m, b+5600, b+2144, 2598720, b+2128)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
l:
	fC = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = fF
	ar = 0
	kf = *(*float64)(unsafe.Add(a, uint32(l2)))
	fG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fG == 7 {
		goto m
	}
	L = ar
n:
	if L == 0 {
		N = ar
		goto o
	}
	c0 = int32(*(*uint16)(unsafe.Add(a, uint32(d+L)+6)))
	N = c0
o:
	if N == 0 {
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(d+N<<2&28)+uint32(_consts[68])))
	if int32(uint32(af)>>16) != N {
		goto e
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(d+L)+12))
	as = d + c1
	at = af & 65535
	au = at << 3
	fH = int64(*(*uint8)(unsafe.Add(a, uint32(as+at+au&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = fH
	kg = *(*float64)(unsafe.Add(a, uint32(as+au+af&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = kg
p:
	an = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = ao
	fK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = fP
	Fn9876(m, b+5600, b+2096, b+2080, b+2064, b+2048)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = fR
	Fn10157(m, b+3424, b+2032, 625488, 2598792)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+3432))
	if c5 != 7 {
		goto q
	}
	kh = *(*float64)(unsafe.Add(a, uint32(b)+3424))
	if base.I32_trunc_sat_f64_u(kh) == 0 {
		goto b
	}
q:
	fS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = fT
	Fn10157(m, b+5600, b+2016, 693728, 6042840)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = ap
	fU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = fU
	if 1 < uint64(ap+-1) {
		goto r
	}
	cA = *(*float64)(unsafe.Add(a, uint32(b)+3488))
	cB = float64(0)
	if base.F64_gt(cA, cB)|base.F64_lt(cA, cB) != 1 {
		goto c
	}
s:
	fp = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if fp == 0 {
		goto t
	}
	j8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = j8
	j9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = j9
	ka = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = kb
	Fn9166(m, b+5600, b+1984, 625488, b+1968, 6044136, 1)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
b:
	cz = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cz
	*(*int64)(unsafe.Add(a, uint32(l0))) = cz
	m.G0 = b + 7648
	return
a:
	return
t:
	Fn10017(m, 42, 96824)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*uint16)(unsafe.Add(a, uint32(B)+6)) = uint16(aq)
	goto l
m:
	L = base.I32_trunc_sat_f64_u(kf)
	goto n
e:
	fI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = fJ
	Fn9162(m, b+5600, b+2112, 872176, 6042768)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	goto p
c:
	fX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = fY
	Fn10157(m, b+5600, b+1952, 268120, 6042912)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = bJ
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = fZ
	if base.I32_wrap_i64(bJ) == 0 {
		goto u
	}
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = f3
	Fn9166(m, b+5600, b+1936, 625488, b+1920, 6042984, 1)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = f7
	Fn10157(m, b+5600, b+1904, 268120, 6043056)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = bK
	Fn10157(m, b+5600, b+1888, 143416, 6043128)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = gb
	Fn10157(m, b+3408, b+1872, 3152, 6043200)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	gc = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = gd
	Fn10157(m, b+5600, b+1856, 111736, 6043272)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	ge = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = ge
	ki = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*float64)(unsafe.Add(a, uint32(b)+3392)) = ki
	gf = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = gg
	Fn10157(m, b+3376, b+1840, 3152, 6043344)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	gh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = gi
	kj = *(*float64)(unsafe.Add(a, uint32(b)+3376))
	gj = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	Fn10157(m, b+3360, b+1824, 268120, 6043416)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	kk = *(*float64)(unsafe.Add(a, uint32(b)+3360))
	gk = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	av = 2
	Fn9120(m, b+3344, av)
	a = m.M
	kl = *(*float64)(unsafe.Add(a, uint32(b)+3344))
	C = d + base.I32_trunc_sat_f64_u(kl)
	*(*uint8)(unsafe.Add(a, uint32(C)+16)) = uint8(gj)
	*(*uint8)(unsafe.Add(a, uint32(C)+17)) = uint8(gk)
	*(*float64)(unsafe.Add(a, uint32(C)+32)) = kk
	*(*float64)(unsafe.Add(a, uint32(C)+24)) = kj
	*(*uint16)(unsafe.Add(a, uint32(C))) = uint16(av)
	aw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[69])))
	if aw != 0 {
		goto v
	}
	dg = Fn10115(m, 885584)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = base.F64_convert_i32_u(dg)
	bM = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = bM
	gl = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = gn
	Fn9394(m, b+5600, b+1808, 2598864, b+1792)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
w:
	gp = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = gu
	Fn9901(m, b+5600, b+1776, b+1760, b+1744)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	gv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = gw
	Fn10157(m, b+5600, b+1728, 622176, 6043488)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = bN
	gx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = gz
	km = *(*float64)(unsafe.Add(a, uint32(b)+3472))
	Fn10157(m, b+5600, b+1712, 128032, 6043560)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = x
	gA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = gA
	ax = 0
	kn = *(*float64)(unsafe.Add(a, uint32(l2)))
	gB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gB == 7 {
		goto x
	}
	O = ax
y:
	if O == 0 {
		P = ax
		goto z
	}
	dl = int32(*(*uint16)(unsafe.Add(a, uint32(d+O)+6)))
	P = dl
z:
	f = *(*float64)(unsafe.Add(a, uint32(b)+3472))
	if P == 0 {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d+P<<2&28)+uint32(_consts[70])))
	if int32(uint32(ag)>>16) != P {
		goto f
	}
	dm = *(*int32)(unsafe.Add(a, uint32(d+O)+12))
	ay = d + dm
	az = ag & 65535
	aA = az << 3
	gC = int64(*(*uint8)(unsafe.Add(a, uint32(ay+az+aA&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = gC
	ko = *(*float64)(unsafe.Add(a, uint32(ay+aA+ag&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = ko
A:
	bO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = bO
	Fn10157(m, b+5600, b+1680, 621792, 4642224)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	gF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = gI
	Fn2992(m, b+5584, l1, b+1664, b+1648)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	kp = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	e = d + l1
	kq = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[75])))
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[76]))))
	aB = 5
	Fn9120(m, b+2736, aB)
	a = m.M
	kr = *(*float64)(unsafe.Add(a, uint32(b)+2736))
	i = d + base.I32_trunc_sat_f64_u(kr)
	dr = 49922
	*(*uint16)(unsafe.Add(a, uint32(i)+18)) = uint16(dr)
	ds = 195
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(ds)
	*(*uint8)(unsafe.Add(a, uint32(i)+17)) = uint8(gJ)
	*(*uint8)(unsafe.Add(a, uint32(i)+20)) = uint8(dq)
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = kp
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4681760093488807936
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = 4693342142817370112
	*(*float64)(unsafe.Add(a, uint32(i)+56)) = kq
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(aB)
	aC = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[77])))
	if aC != 0 {
		goto B
	}
	dt = Fn10115(m, 621816)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = base.F64_convert_i32_u(dt)
	bQ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = bQ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = gM
	Fn9394(m, b+5568, b+1632, 2378112, b+1616)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
C:
	gN = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = gO
	aD = 0
	ks = *(*float64)(unsafe.Add(a, uint32(l2)))
	gP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gP == 7 {
		goto D
	}
	Q = aD
E:
	if Q == 0 {
		R = aD
		goto F
	}
	dv = int32(*(*uint16)(unsafe.Add(a, uint32(d+Q)+6)))
	R = dv
F:
	if R == 0 {
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d+R<<2&28)+uint32(_consts[78])))
	if int32(uint32(ah)>>16) != R {
		goto g
	}
	dw = *(*int32)(unsafe.Add(a, uint32(d+Q)+12))
	aE = d + dw
	aF = ah & 65535
	aG = aF << 3
	gQ = int64(*(*uint8)(unsafe.Add(a, uint32(aE+aF+aG&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = gQ
	kt = *(*float64)(unsafe.Add(a, uint32(aE+aG+ah&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = kt
G:
	bR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = bR
	Fn10157(m, b+5600, b+1584, 621792, 4642224)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	gT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = gW
	Fn2992(m, b+5584, l1, b+1568, b+1552)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	ku = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	gX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	kv = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[75])))
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[76]))))
	aH = 5
	Fn9120(m, b+2736, aH)
	a = m.M
	kw = *(*float64)(unsafe.Add(a, uint32(b)+2736))
	j = d + base.I32_trunc_sat_f64_u(kw)
	dB = 49922
	*(*uint16)(unsafe.Add(a, uint32(j)+18)) = uint16(dB)
	dC = 195
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(dC)
	*(*uint8)(unsafe.Add(a, uint32(j)+17)) = uint8(gX)
	*(*uint8)(unsafe.Add(a, uint32(j)+20)) = uint8(dA)
	*(*float64)(unsafe.Add(a, uint32(j)+32)) = ku
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 4681760093488807936
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(j)+48)) = 4693342142817370112
	*(*float64)(unsafe.Add(a, uint32(j)+56)) = kv
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(aH)
	aI = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[77])))
	if aI != 0 {
		goto H
	}
	dD = Fn10115(m, 621816)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = base.F64_convert_i32_u(dD)
	bT = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = bT
	gY = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = g0
	Fn9394(m, b+5568, b+1536, 2378112, b+1520)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
I:
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = g2
	aJ = 0
	kx = *(*float64)(unsafe.Add(a, uint32(l2)))
	g3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if g3 == 7 {
		goto J
	}
	S = aJ
K:
	if S == 0 {
		T = aJ
		goto L
	}
	dF = int32(*(*uint16)(unsafe.Add(a, uint32(d+S)+6)))
	T = dF
L:
	if T == 0 {
		goto h
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d+T<<2&28)+uint32(_consts[79])))
	if int32(uint32(ai)>>16) != T {
		goto h
	}
	dG = *(*int32)(unsafe.Add(a, uint32(d+S)+12))
	aK = d + dG
	aL = ai & 65535
	aM = aL << 3
	g4 = int64(*(*uint8)(unsafe.Add(a, uint32(aK+aL+aM&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = g4
	ky = *(*float64)(unsafe.Add(a, uint32(aK+aM+ai&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = ky
M:
	bU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = bU
	Fn10157(m, b+5600, b+1488, 621792, 4642224)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = ha
	Fn2992(m, b+5584, l1, b+1472, b+1456)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	kz = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	hb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	kA = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[75])))
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[76]))))
	aN = 5
	Fn9120(m, b+2736, aN)
	a = m.M
	kB = *(*float64)(unsafe.Add(a, uint32(b)+2736))
	k = d + base.I32_trunc_sat_f64_u(kB)
	dL = 49922
	*(*uint16)(unsafe.Add(a, uint32(k)+18)) = uint16(dL)
	dM = 195
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(dM)
	*(*uint8)(unsafe.Add(a, uint32(k)+17)) = uint8(hb)
	*(*uint8)(unsafe.Add(a, uint32(k)+20)) = uint8(dK)
	*(*float64)(unsafe.Add(a, uint32(k)+32)) = kz
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = 4681760093488807936
	*(*int64)(unsafe.Add(a, uint32(k)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(k)+48)) = 4693342142817370112
	*(*float64)(unsafe.Add(a, uint32(k)+56)) = kA
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(aN)
	aO = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[77])))
	if aO != 0 {
		goto N
	}
	dN = Fn10115(m, 621816)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = base.F64_convert_i32_u(dN)
	bW = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = bW
	hc = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = he
	Fn9394(m, b+5568, b+1440, 2378112, b+1424)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
O:
	hf = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = hg
	aP = 0
	kC = *(*float64)(unsafe.Add(a, uint32(l2)))
	hh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if hh == 7 {
		goto P
	}
	U = aP
Q:
	if U == 0 {
		V = aP
		goto R
	}
	dP = int32(*(*uint16)(unsafe.Add(a, uint32(d+U)+6)))
	V = dP
R:
	if V == 0 {
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d+V<<2&28)+uint32(_consts[80])))
	if int32(uint32(aj)>>16) != V {
		goto i
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(d+U)+12))
	aQ = d + dQ
	aR = aj & 65535
	aS = aR << 3
	hi = int64(*(*uint8)(unsafe.Add(a, uint32(aQ+aR+aS&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = hi
	kD = *(*float64)(unsafe.Add(a, uint32(aQ+aS+aj&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = kD
S:
	bX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = bX
	Fn10157(m, b+5600, b+1392, 621792, 4642224)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	hl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = ho
	Fn2992(m, b+5584, l1, b+1376, b+1360)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	kE = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	hp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74])))
	kF = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[75])))
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[76]))))
	aT = 5
	Fn9120(m, b+2736, aT)
	a = m.M
	kG = *(*float64)(unsafe.Add(a, uint32(b)+2736))
	l = d + base.I32_trunc_sat_f64_u(kG)
	dV = 49922
	*(*uint16)(unsafe.Add(a, uint32(l)+18)) = uint16(dV)
	dW = 195
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(dW)
	*(*uint8)(unsafe.Add(a, uint32(l)+17)) = uint8(hp)
	*(*uint8)(unsafe.Add(a, uint32(l)+20)) = uint8(dU)
	*(*float64)(unsafe.Add(a, uint32(l)+32)) = kE
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = 4681760093488807936
	*(*int64)(unsafe.Add(a, uint32(l)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(l)+48)) = 4693342142817370112
	*(*float64)(unsafe.Add(a, uint32(l)+56)) = kF
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(aT)
	aU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[77])))
	if aU != 0 {
		goto T
	}
	dX = Fn10115(m, 621816)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = base.F64_convert_i32_u(dX)
	bZ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = bZ
	hq = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = hs
	Fn9394(m, b+5568, b+1344, 2378112, b+1328)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
U:
	ht = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = hw
	dZ = 6
	aV = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(aV<<1)+uint32(_consts[82]))))
	ak = aV * 12
	W = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[83])))
	d0 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[84])))
	if uint32(d0) <= uint32(W) {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[83]))) = W + aW
	d1 = *(*int32)(unsafe.Add(a, _consts[85]))
	d2 = 72
	*(*uint8)(unsafe.Add(a, uint32(d1+int32(uint32(W)>>4)))) = uint8(d2)
	o = W
W:
	aX = 0
	d4 = *(*int32)(unsafe.Add(a, _consts[36]))
	X = d4 + o
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = aX
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = dZ
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = o + 16
	*(*int32)(unsafe.Add(a, uint32(X))) = aX
	b0 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = b0
	b1 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = b1
	Fn3499(m, b+5600, l1, b+1312)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	hx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = hy
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = x
	*(*float64)(unsafe.Add(a, uint32(b)+3408)) = f
	hz = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = hz
	kH = *(*float64)(unsafe.Add(a, uint32(e)+1608))
	*(*float64)(unsafe.Add(a, uint32(b)+3392)) = kH
	aY = b + 5600
	Fn9120(m, aY, 2)
	a = m.M
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = b3
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = Y
	hA = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = hB
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = b3
	hC = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = hD
	Fn9876(m, aY, b+1296, b+1280, b+1264, b+1248)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	hE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	kI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	aZ = 2
	Fn9120(m, b+5600, aZ)
	a = m.M
	hF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = hG
	cC = *(*float64)(unsafe.Add(a, uint32(b)+3360))
	K = d + base.I32_trunc_sat_f64_u(cC)
	d7 = 50115
	*(*uint16)(unsafe.Add(a, uint32(K)+16)) = uint16(d7)
	*(*int64)(unsafe.Add(a, uint32(K)+32)) = 4676876062838226944
	*(*int64)(unsafe.Add(a, uint32(K)+24)) = 4693349289642950656
	*(*uint16)(unsafe.Add(a, uint32(K))) = uint16(aZ)
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[86])))
	if a0 != 0 {
		goto X
	}
	d8 = Fn10115(m, 885616)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2688)) = base.F64_convert_i32_u(d8)
	b4 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = b4
	hH = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = hJ
	Fn9394(m, b+5600, b+1232, 2598936, b+1216)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
Y:
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = x
	*(*float64)(unsafe.Add(a, uint32(b)+3344)) = f
	hK = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	a1 = 3
	Fn9120(m, b+3264, a1)
	a = m.M
	cD = *(*float64)(unsafe.Add(a, uint32(b)+3264))
	y = d + base.I32_trunc_sat_f64_u(cD)
	*(*uint8)(unsafe.Add(a, uint32(y)+17)) = uint8(hK)
	ea = 195
	*(*uint8)(unsafe.Add(a, uint32(y)+16)) = uint8(ea)
	*(*uint8)(unsafe.Add(a, uint32(y)+18)) = uint8(x)
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = 4693365232561553408
	*(*float64)(unsafe.Add(a, uint32(y)+32)) = cC
	*(*float64)(unsafe.Add(a, uint32(y)+40)) = f
	*(*uint16)(unsafe.Add(a, uint32(y))) = uint16(a1)
	p = base.I32_wrap_i64(x)
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[87])))
	if a2 != 0 {
		goto Z
	}
	eb = Fn10115(m, 885648)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = base.F64_convert_i32_u(eb)
	b5 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = b5
	hL = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = hN
	Fn9394(m, b+5600, b+1200, 2599008, b+1184)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
aa:
	hO = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	a3 = 4
	Fn9120(m, b+3248, a3)
	a = m.M
	cE = *(*float64)(unsafe.Add(a, uint32(b)+3248))
	q = d + base.I32_trunc_sat_f64_u(cE)
	kJ = *(*float64)(unsafe.Add(a, uint32(b)+3440))
	*(*float64)(unsafe.Add(a, uint32(q)+24)) = kJ
	hP = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*uint8)(unsafe.Add(a, uint32(q)+18)) = uint8(hE)
	*(*uint8)(unsafe.Add(a, uint32(q)+16)) = uint8(hP)
	*(*uint8)(unsafe.Add(a, uint32(q)+17)) = uint8(p)
	*(*uint8)(unsafe.Add(a, uint32(q)+19)) = uint8(hO)
	*(*float64)(unsafe.Add(a, uint32(q)+32)) = f
	*(*float64)(unsafe.Add(a, uint32(q)+40)) = kI
	*(*float64)(unsafe.Add(a, uint32(q)+48)) = cD
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(a3)
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[88])))
	if a4 != 0 {
		goto ab
	}
	ed = Fn10115(m, 885688)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = base.F64_convert_i32_u(ed)
	b6 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = b6
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = hS
	Fn9394(m, b+5600, b+1168, 2599080, b+1152)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
ac:
	hT = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	a5 = 2
	Fn9120(m, b+3232, a5)
	a = m.M
	kK = *(*float64)(unsafe.Add(a, uint32(b)+3232))
	D = d + base.I32_trunc_sat_f64_u(kK)
	ef = 195
	*(*uint8)(unsafe.Add(a, uint32(D)+16)) = uint8(ef)
	*(*uint8)(unsafe.Add(a, uint32(D)+17)) = uint8(hT)
	*(*float64)(unsafe.Add(a, uint32(D)+32)) = cE
	*(*int64)(unsafe.Add(a, uint32(D)+24)) = 4693956494939389952
	*(*uint16)(unsafe.Add(a, uint32(D))) = uint16(a5)
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[89])))
	if a6 != 0 {
		goto ad
	}
	eg = Fn10115(m, 885736)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = base.F64_convert_i32_u(eg)
	b7 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = b7
	hU = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = hW
	Fn9394(m, b+5600, b+1136, 2599152, b+1120)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
ae:
	hX = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = hY
	Fn10112(m, o, 0, b+1104)
	a = m.M
	b8 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = b8
	b9 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = b9
	Fn3499(m, b+5600, l1, b+1088)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	kL = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	h0 = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = h0
	kM = *(*float64)(unsafe.Add(a, uint32(e)+1608))
	*(*float64)(unsafe.Add(a, uint32(b)+3216)) = kM
	Fn9120(m, b+3200, 2)
	a = m.M
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = Z
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = h6
	Fn9876(m, b+5600, b+1072, b+1056, b+1040, b+1024)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	kN = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	h8 = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = h8
	kO = *(*float64)(unsafe.Add(a, uint32(e)+1608))
	*(*float64)(unsafe.Add(a, uint32(b)+3184)) = kO
	Fn9120(m, b+3168, 2)
	a = m.M
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aa
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ie
	Fn9876(m, b+5600, b+1008, b+992, b+976, b+960)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	ig = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	kP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	if 33030144 <= uint32(b+5600) {
		goto j
	}
	el = *(*int32)(unsafe.Add(a, _consts[37]))
	if uint32(el-(b+5600)) < 131073 {
		goto j
	}
	Fn8678(m, b+5600)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
j:
	a7 = 4
	Fn9120(m, b+3152, a7)
	a = m.M
	cF = *(*float64)(unsafe.Add(a, uint32(b)+3152))
	r = d + base.I32_trunc_sat_f64_u(cF)
	a8 = 195
	*(*uint8)(unsafe.Add(a, uint32(r)+18)) = uint8(a8)
	*(*uint8)(unsafe.Add(a, uint32(r)+16)) = uint8(a8)
	*(*uint8)(unsafe.Add(a, uint32(r)+17)) = uint8(ig)
	*(*uint8)(unsafe.Add(a, uint32(r)+19)) = uint8(p)
	*(*float64)(unsafe.Add(a, uint32(r)+32)) = kP
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = 4693390796206899200
	*(*int64)(unsafe.Add(a, uint32(r)+40)) = 4683238386872352768
	*(*float64)(unsafe.Add(a, uint32(r)+48)) = f
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(a7)
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[90])))
	if a9 != 0 {
		goto af
	}
	en = Fn10115(m, 885768)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = base.F64_convert_i32_u(en)
	ca = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ca
	ih = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ij
	Fn9394(m, b+5600, b+944, 2599224, b+928)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
ag:
	ik = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	ba = 4
	Fn9120(m, b+3136, ba)
	a = m.M
	cG = *(*float64)(unsafe.Add(a, uint32(b)+3136))
	s = d + base.I32_trunc_sat_f64_u(cG)
	*(*uint8)(unsafe.Add(a, uint32(s)+18)) = uint8(h7)
	*(*uint8)(unsafe.Add(a, uint32(s)+16)) = uint8(hZ)
	*(*uint8)(unsafe.Add(a, uint32(s)+17)) = uint8(p)
	*(*uint8)(unsafe.Add(a, uint32(s)+19)) = uint8(ik)
	*(*float64)(unsafe.Add(a, uint32(s)+32)) = f
	*(*float64)(unsafe.Add(a, uint32(s)+24)) = kL
	*(*float64)(unsafe.Add(a, uint32(s)+40)) = kN
	*(*float64)(unsafe.Add(a, uint32(s)+48)) = cF
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(ba)
	bb = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[91])))
	if bb != 0 {
		goto ah
	}
	ep = Fn10115(m, 885816)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = base.F64_convert_i32_u(ep)
	cb = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cb
	il = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = il
	im = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = im
	in = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = in
	Fn9394(m, b+5600, b+912, 2599296, b+896)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
ai:
	io = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	bc = 2
	Fn9120(m, b+3120, bc)
	a = m.M
	kQ = *(*float64)(unsafe.Add(a, uint32(b)+3120))
	E = d + base.I32_trunc_sat_f64_u(kQ)
	er = 195
	*(*uint8)(unsafe.Add(a, uint32(E)+16)) = uint8(er)
	*(*uint8)(unsafe.Add(a, uint32(E)+17)) = uint8(io)
	*(*float64)(unsafe.Add(a, uint32(E)+32)) = cG
	*(*int64)(unsafe.Add(a, uint32(E)+24)) = 4693956494939389952
	*(*uint16)(unsafe.Add(a, uint32(E))) = uint16(bc)
	bd = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[92])))
	if bd != 0 {
		goto aj
	}
	es = Fn10115(m, 885864)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = base.F64_convert_i32_u(es)
	cc = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cc
	ip = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ir
	Fn9394(m, b+5600, b+880, 2599368, b+864)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
ak:
	is = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = is
	it = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = it
	Fn10112(m, o, 1, b+848)
	a = m.M
	cd = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = cd
	ce = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ce
	Fn3499(m, b+5600, l1, b+832)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	iu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	kR = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	iv = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = iv
	kS = *(*float64)(unsafe.Add(a, uint32(e)+1608))
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = kS
	Fn9120(m, b+3088, 2)
	a = m.M
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ab
	iw = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = iB
	Fn9876(m, b+5600, b+816, b+800, b+784, b+768)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	iC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	kT = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	kU = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[93])))
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[94]))))
	be = 3
	Fn9120(m, b+3072, be)
	a = m.M
	cH = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	z = d + base.I32_trunc_sat_f64_u(cH)
	*(*uint8)(unsafe.Add(a, uint32(z)+17)) = uint8(ew)
	ex = 195
	*(*uint8)(unsafe.Add(a, uint32(z)+16)) = uint8(ex)
	*(*uint8)(unsafe.Add(a, uint32(z)+18)) = uint8(p)
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = 4693366194634227712
	*(*float64)(unsafe.Add(a, uint32(z)+32)) = kU
	*(*float64)(unsafe.Add(a, uint32(z)+40)) = f
	*(*uint16)(unsafe.Add(a, uint32(z))) = uint16(be)
	bf = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[95])))
	if bf != 0 {
		goto al
	}
	ey = Fn10115(m, 885896)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = base.F64_convert_i32_u(ey)
	cf = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cf
	iD = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = iF
	Fn9394(m, b+5600, b+752, 2599440, b+736)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
am:
	iG = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	bg = 4
	Fn9120(m, b+3056, bg)
	a = m.M
	cI = *(*float64)(unsafe.Add(a, uint32(b)+3056))
	t = d + base.I32_trunc_sat_f64_u(cI)
	*(*uint8)(unsafe.Add(a, uint32(t)+18)) = uint8(iC)
	*(*uint8)(unsafe.Add(a, uint32(t)+16)) = uint8(iu)
	*(*uint8)(unsafe.Add(a, uint32(t)+17)) = uint8(p)
	*(*uint8)(unsafe.Add(a, uint32(t)+19)) = uint8(iG)
	*(*float64)(unsafe.Add(a, uint32(t)+32)) = f
	*(*float64)(unsafe.Add(a, uint32(t)+24)) = kR
	*(*float64)(unsafe.Add(a, uint32(t)+40)) = kT
	*(*float64)(unsafe.Add(a, uint32(t)+48)) = cH
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(bg)
	bh = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[96])))
	if bh != 0 {
		goto an
	}
	eA = Fn10115(m, 885936)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = base.F64_convert_i32_u(eA)
	cg = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cg
	iH = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = iJ
	Fn9394(m, b+5600, b+720, 2599512, b+704)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
ao:
	iK = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	bi = 2
	Fn9120(m, b+3040, bi)
	a = m.M
	kV = *(*float64)(unsafe.Add(a, uint32(b)+3040))
	F = d + base.I32_trunc_sat_f64_u(kV)
	eC = 195
	*(*uint8)(unsafe.Add(a, uint32(F)+16)) = uint8(eC)
	*(*uint8)(unsafe.Add(a, uint32(F)+17)) = uint8(iK)
	*(*float64)(unsafe.Add(a, uint32(F)+32)) = cI
	*(*int64)(unsafe.Add(a, uint32(F)+24)) = 4693956494939389952
	*(*uint16)(unsafe.Add(a, uint32(F))) = uint16(bi)
	bj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[97])))
	if bj != 0 {
		goto ap
	}
	eD = Fn10115(m, 885984)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = base.F64_convert_i32_u(eD)
	ch = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ch
	iL = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = iN
	Fn9394(m, b+5600, b+688, 2599584, b+672)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
aq:
	iO = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = iP
	Fn10112(m, o, 2, b+656)
	a = m.M
	ci = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = ci
	cj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cj
	Fn3499(m, b+5600, l1, b+640)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	kW = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	iR = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = iR
	kX = *(*float64)(unsafe.Add(a, uint32(e)+1608))
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = kX
	Fn9120(m, b+3008, 2)
	a = m.M
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ac
	iS = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = iX
	Fn9876(m, b+5600, b+624, b+608, b+592, b+576)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	iY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	kY = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	kZ = *(*float64)(unsafe.Add(a, uint32(b)+3296))
	k0 = *(*float64)(unsafe.Add(a, uint32(b)+3312))
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	bk = 0
	al = Fn10106(m, bk, 2)
	a = m.M
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = i2
	Fn10109(m, al, bk, b+560)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+al))) = 1
	bl = 5
	Fn9120(m, b+2992, bl)
	a = m.M
	cJ = *(*float64)(unsafe.Add(a, uint32(b)+2992))
	g = d + base.I32_trunc_sat_f64_u(cJ)
	eH = 72
	*(*uint8)(unsafe.Add(a, uint32(g)+19)) = uint8(eH)
	eI = 195
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(eI)
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(i0)
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(iZ)
	*(*uint8)(unsafe.Add(a, uint32(g)+20)) = uint8(p)
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = k0
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4693396568642945024
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = kZ
	*(*float64)(unsafe.Add(a, uint32(g)+48)) = base.F64_convert_i32_u(al)
	*(*float64)(unsafe.Add(a, uint32(g)+56)) = f
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(bl)
	bm = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[98])))
	if bm != 0 {
		goto ar
	}
	eJ = Fn10115(m, 886016)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = base.F64_convert_i32_u(eJ)
	ck = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ck
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = i5
	Fn9394(m, b+5600, b+544, 2599656, b+528)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
as:
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	bn = 4
	Fn9120(m, b+2976, bn)
	a = m.M
	cK = *(*float64)(unsafe.Add(a, uint32(b)+2976))
	u = d + base.I32_trunc_sat_f64_u(cK)
	*(*uint8)(unsafe.Add(a, uint32(u)+18)) = uint8(iY)
	*(*uint8)(unsafe.Add(a, uint32(u)+16)) = uint8(iQ)
	*(*uint8)(unsafe.Add(a, uint32(u)+17)) = uint8(p)
	*(*uint8)(unsafe.Add(a, uint32(u)+19)) = uint8(i6)
	*(*float64)(unsafe.Add(a, uint32(u)+32)) = f
	*(*float64)(unsafe.Add(a, uint32(u)+24)) = kW
	*(*float64)(unsafe.Add(a, uint32(u)+40)) = kY
	*(*float64)(unsafe.Add(a, uint32(u)+48)) = cJ
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(bn)
	bo = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[99])))
	if bo != 0 {
		goto at
	}
	eL = Fn10115(m, 886072)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = base.F64_convert_i32_u(eL)
	cl = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cl
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = i9
	Fn9394(m, b+5600, b+512, 2599728, b+496)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
au:
	ja = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	bp = 2
	Fn9120(m, b+2960, bp)
	a = m.M
	k1 = *(*float64)(unsafe.Add(a, uint32(b)+2960))
	G = d + base.I32_trunc_sat_f64_u(k1)
	eN = 195
	*(*uint8)(unsafe.Add(a, uint32(G)+16)) = uint8(eN)
	*(*uint8)(unsafe.Add(a, uint32(G)+17)) = uint8(ja)
	*(*float64)(unsafe.Add(a, uint32(G)+32)) = cK
	*(*int64)(unsafe.Add(a, uint32(G)+24)) = 4693956494939389952
	*(*uint16)(unsafe.Add(a, uint32(G))) = uint16(bp)
	bq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[100])))
	if bq != 0 {
		goto av
	}
	eO = Fn10115(m, 886120)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = base.F64_convert_i32_u(eO)
	cm = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cm
	jb = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = jd
	Fn9394(m, b+5600, b+480, 2599800, b+464)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
aw:
	je = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = je
	jf = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = jf
	Fn10112(m, o, 3, b+448)
	a = m.M
	cn = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = cn
	co = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = co
	Fn3499(m, b+5600, l1, b+432)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	jg = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	k2 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	Fn10157(m, b+5600, b+416, 3152, 6043920)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	k3 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	jj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	br = 5
	Fn9120(m, b+2944, br)
	a = m.M
	cL = *(*float64)(unsafe.Add(a, uint32(b)+2944))
	n = d + base.I32_trunc_sat_f64_u(cL)
	eS = 2
	*(*uint8)(unsafe.Add(a, uint32(n)+19)) = uint8(eS)
	eT = 50115
	*(*uint16)(unsafe.Add(a, uint32(n)+16)) = uint16(eT)
	*(*uint8)(unsafe.Add(a, uint32(n)+18)) = uint8(p)
	*(*uint8)(unsafe.Add(a, uint32(n)+20)) = uint8(jj)
	*(*int64)(unsafe.Add(a, uint32(n)+32)) = 4693634338032451584
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = 4681760093488807936
	*(*float64)(unsafe.Add(a, uint32(n)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(n)+48)) = 4607182418800017408
	*(*float64)(unsafe.Add(a, uint32(n)+56)) = k3
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(br)
	bs = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[101])))
	if bs != 0 {
		goto ax
	}
	eU = Fn10115(m, 886152)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = base.F64_convert_i32_u(eU)
	cp = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cp
	jk = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = jl
	jm = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = jm
	Fn9394(m, b+5600, b+400, 2599872, b+384)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
ay:
	jn = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	bt = 2
	Fn9120(m, b+2928, bt)
	a = m.M
	cM = *(*float64)(unsafe.Add(a, uint32(b)+2928))
	H = d + base.I32_trunc_sat_f64_u(cM)
	eW = 195
	*(*uint8)(unsafe.Add(a, uint32(H)+16)) = uint8(eW)
	*(*uint8)(unsafe.Add(a, uint32(H)+17)) = uint8(jn)
	*(*float64)(unsafe.Add(a, uint32(H)+32)) = cL
	*(*int64)(unsafe.Add(a, uint32(H)+24)) = 4693358291894403072
	*(*uint16)(unsafe.Add(a, uint32(H))) = uint16(bt)
	bu = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[102])))
	if bu != 0 {
		goto az
	}
	eX = Fn10115(m, 886208)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = base.F64_convert_i32_u(eX)
	cq = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cq
	jo = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = jp
	jq = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = jq
	Fn9394(m, b+5600, b+368, 2599944, b+352)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
aA:
	jr = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = jr
	k4 = *(*float64)(unsafe.Add(a, uint32(e)+1608))
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = k4
	js = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	Fn9120(m, b+2896, 2)
	a = m.M
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ad
	jt = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = jv
	jw = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = jy
	Fn9876(m, b+5600, b+336, b+320, b+304, b+288)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	k5 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	jz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	bv = 5
	Fn9120(m, b+2880, bv)
	a = m.M
	cN = *(*float64)(unsafe.Add(a, uint32(b)+2880))
	h = d + base.I32_trunc_sat_f64_u(cN)
	*(*uint8)(unsafe.Add(a, uint32(h)+19)) = uint8(js)
	e0 = 195
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(e0)
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(p)
	e1 = 7
	*(*uint8)(unsafe.Add(a, uint32(h)+18)) = uint8(e1)
	*(*uint8)(unsafe.Add(a, uint32(h)+20)) = uint8(jz)
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4693360284759228416
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = 0
	*(*float64)(unsafe.Add(a, uint32(h)+48)) = cM
	*(*float64)(unsafe.Add(a, uint32(h)+56)) = k5
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(bv)
	bw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[103])))
	if bw != 0 {
		goto aB
	}
	e2 = Fn10115(m, 886240)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = base.F64_convert_i32_u(e2)
	cr = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cr
	jA = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = jA
	jB = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = jC
	Fn9394(m, b+5600, b+272, 2600016, b+256)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
aC:
	jD = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	bx = 4
	Fn9120(m, b+2864, bx)
	a = m.M
	cO = *(*float64)(unsafe.Add(a, uint32(b)+2864))
	v = d + base.I32_trunc_sat_f64_u(cO)
	e4 = 7
	*(*uint8)(unsafe.Add(a, uint32(v)+18)) = uint8(e4)
	*(*uint8)(unsafe.Add(a, uint32(v)+16)) = uint8(ji)
	*(*uint8)(unsafe.Add(a, uint32(v)+17)) = uint8(p)
	*(*uint8)(unsafe.Add(a, uint32(v)+19)) = uint8(jD)
	*(*float64)(unsafe.Add(a, uint32(v)+32)) = f
	*(*float64)(unsafe.Add(a, uint32(v)+24)) = k2
	*(*int64)(unsafe.Add(a, uint32(v)+40)) = 0
	*(*float64)(unsafe.Add(a, uint32(v)+48)) = cN
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(bx)
	by = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[104])))
	if by != 0 {
		goto aD
	}
	e5 = Fn10115(m, 886296)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = base.F64_convert_i32_u(e5)
	cs = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cs
	jE = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = jG
	Fn9394(m, b+5600, b+240, 2600088, b+224)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
aE:
	jH = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	bz = 2
	Fn9120(m, b+2848, bz)
	a = m.M
	k6 = *(*float64)(unsafe.Add(a, uint32(b)+2848))
	I = d + base.I32_trunc_sat_f64_u(k6)
	e7 = 195
	*(*uint8)(unsafe.Add(a, uint32(I)+16)) = uint8(e7)
	*(*uint8)(unsafe.Add(a, uint32(I)+17)) = uint8(jH)
	*(*float64)(unsafe.Add(a, uint32(I)+32)) = cO
	*(*int64)(unsafe.Add(a, uint32(I)+24)) = 4693956494939389952
	*(*uint16)(unsafe.Add(a, uint32(I))) = uint16(bz)
	bA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[105])))
	if bA != 0 {
		goto aF
	}
	e8 = Fn10115(m, 886344)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = base.F64_convert_i32_u(e8)
	ct = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ct
	jI = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = jK
	Fn9394(m, b+5600, b+208, 2600160, b+192)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
aG:
	jL = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = jM
	Fn10112(m, o, 4, b+176)
	a = m.M
	jN = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = jN
	jO = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = jO
	Fn10157(m, b+5600, b+160, 132312, 6043992)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	k7 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	jP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	am = 2
	Fn9120(m, b+2832, am)
	a = m.M
	cP = *(*float64)(unsafe.Add(a, uint32(b)+2832))
	J = d + base.I32_trunc_sat_f64_u(cP)
	*(*uint8)(unsafe.Add(a, uint32(J)+16)) = uint8(jP)
	*(*uint8)(unsafe.Add(a, uint32(J)+17)) = uint8(am)
	*(*int64)(unsafe.Add(a, uint32(J)+32)) = 0
	*(*float64)(unsafe.Add(a, uint32(J)+24)) = k7
	*(*uint16)(unsafe.Add(a, uint32(J))) = uint16(am)
	bB = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[106])))
	if bB != 0 {
		goto aH
	}
	fb = Fn10115(m, 886376)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = base.F64_convert_i32_u(fb)
	cu = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cu
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = jR
	jS = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = jS
	Fn9394(m, b+5600, b+144, 2600232, b+128)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
aI:
	cv = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = cv
	cw = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cw
	jT = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	Fn3499(m, b+5600, l1, b+112)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	k8 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	jU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	k9 = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[75])))
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[76]))))
	bC = 4
	Fn9120(m, b+2816, bC)
	a = m.M
	cQ = *(*float64)(unsafe.Add(a, uint32(b)+2816))
	w = d + base.I32_trunc_sat_f64_u(cQ)
	*(*uint8)(unsafe.Add(a, uint32(w)+18)) = uint8(fe)
	ff = 195
	*(*uint8)(unsafe.Add(a, uint32(w)+16)) = uint8(ff)
	*(*uint8)(unsafe.Add(a, uint32(w)+17)) = uint8(jU)
	*(*uint8)(unsafe.Add(a, uint32(w)+19)) = uint8(bN)
	*(*float64)(unsafe.Add(a, uint32(w)+32)) = k8
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = 4683786218540892160
	*(*float64)(unsafe.Add(a, uint32(w)+40)) = k9
	*(*float64)(unsafe.Add(a, uint32(w)+48)) = km
	*(*uint16)(unsafe.Add(a, uint32(w))) = uint16(bC)
	bD = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[107])))
	if bD != 0 {
		goto aJ
	}
	fg = Fn10115(m, 886408)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = base.F64_convert_i32_u(fg)
	cx = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cx
	jV = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = jV
	jW = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = jW
	jX = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = jX
	Fn9394(m, b+5600, b+96, 2600304, b+80)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
aK:
	jY = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	bE = 3
	Fn9120(m, b+2800, bE)
	a = m.M
	la = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	A = d + base.I32_trunc_sat_f64_u(la)
	*(*uint8)(unsafe.Add(a, uint32(A)+17)) = uint8(jT)
	fi = 195
	*(*uint8)(unsafe.Add(a, uint32(A)+16)) = uint8(fi)
	*(*uint8)(unsafe.Add(a, uint32(A)+18)) = uint8(jY)
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = 4693591388359491584
	*(*float64)(unsafe.Add(a, uint32(A)+32)) = cP
	*(*float64)(unsafe.Add(a, uint32(A)+40)) = cQ
	*(*uint16)(unsafe.Add(a, uint32(A))) = uint16(bE)
	bF = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[108])))
	if bF != 0 {
		goto aL
	}
	fj = Fn10115(m, 886456)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = base.F64_convert_i32_u(fj)
	cy = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cy
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = jZ
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j0
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j1
	Fn9394(m, b+5600, b+64, 2600376, b+48)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
aM:
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j2
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j3
	Fn10112(m, o, 5, b+32)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = base.F64_convert_i32_u(o)
	fl = *(*int32)(unsafe.Add(a, uint32(b)+3480))
	if fl == 0 {
		goto aN
	}
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j4
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j5
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b))) = j6
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j7
	Fn9166(m, b+5600, b+16, 622176, b, 6044064, 1)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	goto b
r:
	if ap == 0 {
		goto c
	}
	fV = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = fW
	c7 = Fn10003(m, b+2000)
	a = m.M
	if c7 != 0 {
		goto s
	}
	goto c
aN:
	Fn10017(m, 42, 96824)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn10017(m, 42, 96824)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	*(*uint16)(unsafe.Add(a, uint32(C)+6)) = uint16(aw)
	goto w
x:
	O = base.I32_trunc_sat_f64_u(kn)
	goto y
f:
	gD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = gE
	Fn9162(m, b+5600, b+1696, 316048, 6043632)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	goto A
B:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(aC)
	goto C
D:
	Q = base.I32_trunc_sat_f64_u(ks)
	goto E
g:
	gR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = gS
	Fn9162(m, b+5600, b+1600, 316048, 6043704)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	goto G
H:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(aI)
	goto I
J:
	S = base.I32_trunc_sat_f64_u(kx)
	goto K
h:
	g5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = g6
	Fn9162(m, b+5600, b+1504, 316048, 6043776)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	goto M
N:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(aO)
	goto O
P:
	U = base.I32_trunc_sat_f64_u(kC)
	goto Q
i:
	hj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = hk
	Fn9162(m, b+5600, b+1408, 316048, 6043848)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	goto S
T:
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(aU)
	goto U
V:
	d3 = Fn10019(m, aW, 72)
	a = m.M
	o = d3
	goto W
X:
	*(*uint16)(unsafe.Add(a, uint32(K)+6)) = uint16(a0)
	goto Y
Z:
	*(*uint16)(unsafe.Add(a, uint32(y)+6)) = uint16(a2)
	goto aa
ab:
	*(*uint16)(unsafe.Add(a, uint32(q)+6)) = uint16(a4)
	goto ac
ad:
	*(*uint16)(unsafe.Add(a, uint32(D)+6)) = uint16(a6)
	goto ae
af:
	*(*uint16)(unsafe.Add(a, uint32(r)+6)) = uint16(a9)
	goto ag
ah:
	*(*uint16)(unsafe.Add(a, uint32(s)+6)) = uint16(bb)
	goto ai
aj:
	*(*uint16)(unsafe.Add(a, uint32(E)+6)) = uint16(bd)
	goto ak
al:
	*(*uint16)(unsafe.Add(a, uint32(z)+6)) = uint16(bf)
	goto am
an:
	*(*uint16)(unsafe.Add(a, uint32(t)+6)) = uint16(bh)
	goto ao
ap:
	*(*uint16)(unsafe.Add(a, uint32(F)+6)) = uint16(bj)
	goto aq
ar:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(bm)
	goto as
at:
	*(*uint16)(unsafe.Add(a, uint32(u)+6)) = uint16(bo)
	goto au
av:
	*(*uint16)(unsafe.Add(a, uint32(G)+6)) = uint16(bq)
	goto aw
ax:
	*(*uint16)(unsafe.Add(a, uint32(n)+6)) = uint16(bs)
	goto ay
az:
	*(*uint16)(unsafe.Add(a, uint32(H)+6)) = uint16(bu)
	goto aA
aB:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(bw)
	goto aC
aD:
	*(*uint16)(unsafe.Add(a, uint32(v)+6)) = uint16(by)
	goto aE
aF:
	*(*uint16)(unsafe.Add(a, uint32(I)+6)) = uint16(bA)
	goto aG
aH:
	*(*uint16)(unsafe.Add(a, uint32(J)+6)) = uint16(bB)
	goto aI
aJ:
	*(*uint16)(unsafe.Add(a, uint32(w)+6)) = uint16(bD)
	goto aK
aL:
	*(*uint16)(unsafe.Add(a, uint32(A)+6)) = uint16(bF)
	goto aM
}
func Fn4926(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var eR, b, eS, eT, eU, eV, eW, e, c, o, aR, aS, aT, aU, aV, h int32
	var aW, eX, eY, aX, p, am, eZ, e0, aY, q, e1, r, an, e2, aZ, a0 int32
	var a1, e3, e4, e5, a2, s, e6, t, ao, e7, a3, a4, a5, e8, e9, a6 int32
	var u, fa, v, ap, fb, a7, a8, a9, fc, fd, fe, ff, fg, ba, fh, fi int32
	var fj, fk, fl, fm, fn, fo, bb, w, fp, x, aq, fq, bc, bd, be, fr int32
	var bf, bg, fs, bh, bi, ar, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC int32
	var bj, bk, f, bl, fD, fE, fF, fG, fH, fI, fJ, fK, bm, y, fL, z int32
	var as, fM, bn, bo, bp, fN, bq, br, fO, bs, k, bt, fP, fQ, fR, fS int32
	var fT, fU, fV, bu, g, bv, fW, fX, fY, fZ, f0, A, i, f1, f2, f3 int32
	var bw, bx, f4, by, B, f5, C, at, f6, bz, bA, bB, f7, f8, bC, bD int32
	var f9, bE, D, ga, E, au, gb, bF, bG, bH, gc, gd, bI, ge, gf, gg int32
	var bJ, F, gh, G, av, gi, bK, bL, bM, gj, gk, gl, gm, gn, gp, gq int32
	var bN, bO, H, gr, I, aw, gs, bP, bQ, bR, gt, gu, gv, gw, gx, J int32
	var K, bS, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, bT, bU, L, gI int32
	var N, ax, gJ, bV, bW, bX, gK, gL, gM, gN, gO, O, P, bY, gP, gQ int32
	var gR, gS, bZ, Q, gT, R, ay, gU, b0, b1, b2, gV, gW, gX, gY, gZ int32
	var g0, g1, b3, b4, S, g2, T, az, g3, b5, b6, b7, g4, g5, g6, g7 int32
	var g8, U, V, b8, g9, ha, hb, hc, hd, he, hf, hg, b9, W, hh, X int32
	var aA, hi, ca, cb, cc, hj, hk, hl, hm, hn, ho, hp, cd, ce, Y, hq int32
	var Z, aB, hr, cf, cg, ch, hs, ht, hu, hv, hw, aa, ab, ci, hx, hy int32
	var hz, hA, hB, cj, ac, hC, ad, aC, hD, ck, cl, cm, hE, hF, hG, hH int32
	var hI, hJ, hK, hL, hM, hN, hO, aD, l, cn, hP, hQ int32
	var d, co, hR, hS, cp, hT, hU, cq, cr, n, cs, hV, hW, ae, ct, hX int64
	var hY, hZ, h0, h1, cu, cv, h2, h3, cw, h4, h5, h6, h7, h8, h9, ia int64
	var ib, aE, aF, cx, cy, ic, id, cz, ie, ig, ih, ii, ij, ik, cA, cB int64
	var il, im, in, io, ip, iq, cC, cD, ir, is, cE, it, iu, iv, iw, ix int64
	var iy, iz, iA, iB, iC, cF, cG, cH, af, cI, cJ, cK, cL, iD, iE, iF int64
	var iG, iH, iI, cM, cN, iJ, iK, iL, iM, iN, iO, iP, iQ, iR, iS, iT int64
	var iU, cO, iV, iW, iX, iY, iZ, i0, i1, i2, cP, cQ, cR, cS, i3, i4 int64
	var i5, cT, j, cU, i6, i7, cV, cW, cX, i8, i9, ja, jb, cY, cZ, jc int64
	var c0, jd, je, jf, jg, jh, ji, jj, c1, c2, jk, jl, jm, jn, jo, jp int64
	var jq, jr, c3, js, jt, ju, jv, jw, jx, jy, jz, jA, jB, jC, jD, jE int64
	var jF, jG, c4, jH, jI, c5, c6, c7, c8, jJ, c9, jK, jL, jM, jN, jO int64
	var jP, jQ, jR, jS, jT, jU, jV, jW, da, jX, jY, jZ, j0, j1, j2, j3 int64
	var j4, db, j5, j6, dc, dd, j7, j8, j9, ka, kb, kc, kd, ke, de, kf int64
	var kg, kh, ki, kj, kk, kl, km, kn, ko, kp, kq, kr, ks, kt, df, ku int64
	var kv, dg, dh, di, dj, kw, dk, kx, ky, kz, kA, kB, kC, kD, kE, kF int64
	var kG, kH, kI, kJ, kK, kL, kM, kN, dl, kO, kP, kQ, kR, kS, kT, kU int64
	var kV, kW, kX, kY, kZ, k0, dm, k1, dn, k2, k3, do, k4, k5, k6, k7 int64
	var dp, k8, k9, dq, la, lb, lc, ld, dr, le, lf, ds, lg, lh, li, lj int64
	var lk, ll, lm, ln, lo, lp, lq, dt, lr, ls, lt, du, dv, dw, dx, lu int64
	var lv, lw, lx, ly, lz, lA, lB, lC, lD, lE, lF, lG, lH, lI, lJ, lK int64
	var lL, lM, lN, ag, lO, lP, lQ, lR, lS, lT, lU, aG, aH, dy, dz, lV int64
	var lW, lX, lY, dA, dB, lZ, l4, l5, l6, l7, l8, l9, ma, mb, mc, dC int64
	var md, me, mf, mg, mh, mi, mj, mk, ml, dD, mm, mn, mo, mp, mq, mr int64
	var ms, mt, dE, mu, mv, mw, dF, dG, dH, dI, mx, my, mz, mA, mB, mC int64
	var mD, mE, mF, mG, mH, mI, mJ, mK, mL, mM, mN, mO, mP, mQ, ah, mR int64
	var mS, mT, mU, mV, mW, mX, aI, aJ, dJ, dK, mY, mZ, m0, m1, m2, m3 int64
	var dL, dM, dN, dO, m4, m5, m6, m7, m8, m9, na, nb, dP, nc, nd, ne int64
	var nf, ng, nh, ni, nj, nk, dQ, nl, nm, nn, no, np, nq, nr, dR, ns int64
	var nt, dS, nu, nv, nw, nx, ny, nz, nA, dT, nB, nC, nD, dU, dV, dW int64
	var dX, nE, nF, nG, nH, nI, nJ, nK, nL, nM, nN, nO, nP, nQ, nR, nS int64
	var nT, nU, nV, nW, nX, ai, nY, nZ, n0, n1, n2, n3, n4, aK, aL, dY int64
	var dZ, n5, n6, n7, n8, n9, oa, d0, d1, d2, d3, ob, oc, od, oe, of int64
	var og, oh, oi, d4, oj, ok, ol, om, on, oo, op, oq, or, d5, os, ot int64
	var ou, ov, ow, ox, oy, d6, oz, oA, d7, oB, oC, oD, oE, oF, d8, oG int64
	var oH, oI, d9, ea, oJ, oK, oL, oM, oN, oO, oP, oQ, oR, oS, oT, oU int64
	var oV, oW, oX, eb, oY, oZ, o0, ec, ed, o1, o2, o3, o4, o5, o6, o7 int64
	var o8, o9, ee, pa, pb, pc, ef, eg, pd, pe, pf, pg, ph, pi, pj, pk int64
	var aj, pl, pm, pn, po, pp, pq, pr, aM, aN, eh, ei, ps, pt, pu, pv int64
	var pw, px, ej, ek, el, em, py, pz, pA, pB, pC, pD, pE, pF, en, pG int64
	var pH, pI, pJ, pK, pL, pM, pN, pO, eo, pP, pQ, pR, pS, pT, pU, pV int64
	var ep, eq, pW, pX, er, pY, pZ, p0, p1, p2, p3, p4, p5, aO, aP, es int64
	var et, p6, p7, p8, p9, qa, qb, qc, eu, qd, qe, qf int64
	var qg, ak, ev, ew, ex, ey, qh, ez, aQ, eA, qi, qj, eB, eC, qk, ql float64
	var qm, qn, qo, eD, eE, eF, eG, qp, qq, qr, eH, qs, qt, qu, eI, qv float64
	var eJ, eK, eL, eM, qw, qx, qy, qz, qA, eN, eO, qB, qC, qD, qE, qF float64
	var qG, qH, qI, qJ, qK, qL, qM, qN, qO, qP, qQ, qR, qS, qT, qU, qV float64
	var qW, qX, qY, qZ, q0, q1, q2, q3, q4, eP, eQ, q5, q6, al, q7, q8 float64
	eR = m.G0
	b = eR - 6736
	m.G0 = b
	if 33030144 <= uint32(b+4688) {
		goto i
	}
	eS = *(*int32)(unsafe.Add(a, _consts[37]))
	if uint32(eS-(b+4688)) < 131073 {
		goto i
	}
	Fn8678(m, b+4688)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
i:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[141]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	co = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if co == d {
		goto j
	}
	if co != 7 {
		goto U
	}
	qg = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(qg) == 0 {
		goto j
	}
U:
	hR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = hS
	Fn10157(m, b+4304, b+3600, 271072, 3235848)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	ak = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	hT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = hU
	Fn10157(m, b+4656, b+3584, 162928, 3235920)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	cq = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = cq
	cr = 6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = cr
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = n
	cs = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = n
	hV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = hW
	Fn8869(m, b+4640, b+3568, b+3552, b+3536)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	e = 0
	c = *(*int32)(unsafe.Add(a, _consts[36]))
	o = 2
	aR = Fn10106(m, e, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+aR))) = e
	ae = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = ae
	ev = base.F64_convert_i32_u(aR)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = ev
	aS = Fn10106(m, e, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+aS))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = ae
	ew = base.F64_convert_i32_u(aS)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = ew
	aT = Fn10106(m, e, o)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ae
	ex = base.F64_convert_i32_u(aT)
	*(*float64)(unsafe.Add(a, uint32(l0))) = ex
	*(*int32)(unsafe.Add(a, uint32(c+aT))) = e
	aU = Fn10106(m, e, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+aU))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = ae
	ey = base.F64_convert_i32_u(aU)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = ey
	aV = 4
	Fn9120(m, b+4560, aV)
	a = m.M
	qh = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	h = c + base.I32_trunc_sat_f64_u(qh)
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 1212696648
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = ew
	*(*float64)(unsafe.Add(a, uint32(h)+24)) = ev
	*(*float64)(unsafe.Add(a, uint32(h)+40)) = ex
	*(*float64)(unsafe.Add(a, uint32(h)+48)) = ey
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(aV)
	aW = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[147])))
	if aW != 0 {
		goto V
	}
	eX = Fn10115(m, 282240)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = base.F64_convert_i32_u(eX)
	ct = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = ct
	hX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = hZ
	Fn9394(m, b+4304, b+3520, 2217192, b+3504)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
W:
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = h1
	aX = c + l1
	p = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	am = base.I32_wrap_i64(cp)
	ez = base.F64_convert_i32_u(l1)
c:
	cu = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = cu
	cv = 4620693217682128896
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = cv
	h2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = h3
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = cu
	Fn9906(m, b+4224, b+3488, b+3472)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	if 1 < uint64(cw+-1) {
		goto X
	}
	aQ = float64(0)
	eA = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	if base.F64_gt(eA, aQ)|base.F64_lt(eA, aQ) == 1 {
		al = aQ
		goto k
	}
l:
	h6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = h7
	aY = 0
	qi = *(*float64)(unsafe.Add(a, uint32(l2)))
	h8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if h8 == 7 {
		goto Y
	}
	q = aY
Z:
	if q == 0 {
		r = aY
		goto aa
	}
	e1 = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = e1
aa:
	if r == 0 {
		goto m
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+3235992+r<<2&28)))
	if int32(uint32(an)>>16) != r {
		goto m
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	aZ = c + e2
	a0 = an & 65535
	a1 = a0 << 3
	h9 = int64(*(*uint8)(unsafe.Add(a, uint32(aZ+a0+a1&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = h9
	qj = *(*float64)(unsafe.Add(a, uint32(aZ+a1+an&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = qj
ab:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = aF
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aE
	*(*int64)(unsafe.Add(a, uint32(l0))) = aF
	cx = 4626604192193052672
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = cx
	cy = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = aE
	ic = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	id = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = id
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = ic
	Fn9870(m, b+4192, b+3424, b+3408, b+3392)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	cz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	if 1 < uint64(cz+-1) {
		goto ac
	}
	eB = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	eC = float64(0)
	if base.F64_gt(eB, eC)|base.F64_lt(eB, eC) != 1 {
		goto d
	}
ad:
	al = float64(1)
k:
	p8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = p8
	p9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = p9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = al
	aD = 2
	Fn9120(m, b+4304, aD)
	a = m.M
	qa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = qa
	qb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = qb
	q7 = *(*float64)(unsafe.Add(a, uint32(l0)))
	l = c + base.I32_trunc_sat_f64_u(q7)
	q8 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*float64)(unsafe.Add(a, uint32(l)+24)) = q8
	qc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(qc)
	*(*uint8)(unsafe.Add(a, uint32(l)+17)) = uint8(aD)
	*(*float64)(unsafe.Add(a, uint32(l)+32)) = al
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(aD)
	cn = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[148])))
	if cn != 0 {
		goto ae
	}
	hP = Fn10115(m, 282400)
	a = m.M
	eu = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = eu
	*(*float64)(unsafe.Add(a, uint32(b)+3616)) = base.F64_convert_i32_u(hP)
	qd = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = qd
	qe = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = qe
	qf = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = qf
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = eu
	Fn9394(m, b+4304, b+3360, 2217768, b+3344)
	a = m.M
	hQ = m.ExcPending
	if hQ != 0 {
		goto a
	}
af:
	m.G0 = b + 6736
	return
a:
	return
j:
	Fn10017(m, 42, 96968)
	a = m.M
	hO = m.ExcPending
	if hO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(aW)
	goto W
n:
	Fn10017(m, 42, 97192)
	a = m.M
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn10017(m, 42, 97192)
	a = m.M
	hM = m.ExcPending
	if hM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	Fn10017(m, 42, 96824)
	a = m.M
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn10017(m, 42, 97192)
	a = m.M
	hK = m.ExcPending
	if hK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	Fn10017(m, 42, 96824)
	a = m.M
	hJ = m.ExcPending
	if hJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn10017(m, 42, 97192)
	a = m.M
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	Fn10017(m, 42, 96824)
	a = m.M
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	Fn10017(m, 42, 96824)
	a = m.M
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
X:
	if cw == 0 {
		goto l
	}
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = h5
	e0 = Fn10003(m, b+3456)
	a = m.M
	if e0 == 0 {
		goto l
	}
	al = float64(0)
	goto k
Y:
	q = base.I32_trunc_sat_f64_u(qi)
	goto Z
m:
	ia = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = ib
	Fn9162(m, b+4304, b+3440, 264544, 3235992)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	goto ab
d:
	a2 = 0
	qk = *(*float64)(unsafe.Add(a, uint32(l2)))
	ih = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ih == 7 {
		goto ak
	}
	s = a2
al:
	if s == 0 {
		t = a2
		goto am
	}
	e6 = int32(*(*uint16)(unsafe.Add(a, uint32(c+s)+6)))
	t = e6
am:
	if t == 0 {
		goto r
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c+3236064+t<<2&28)))
	if int32(uint32(ao)>>16) != t {
		goto r
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	a3 = c + e7
	a4 = ao & 65535
	a5 = a4 << 3
	ii = int64(*(*uint8)(unsafe.Add(a, uint32(a3+a4+a5&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ii
	ql = *(*float64)(unsafe.Add(a, uint32(a3+a5+ao&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ql
an:
	cA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = cA
	il = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = il
	im = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = im
	Fn9881(m, b+4544, b+3312, b+3296)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	a6 = 0
	qm = *(*float64)(unsafe.Add(a, uint32(l2)))
	in = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if in == 7 {
		goto ao
	}
	u = a6
ap:
	if u == 0 {
		v = a6
		goto aq
	}
	fa = int32(*(*uint16)(unsafe.Add(a, uint32(c+u)+6)))
	v = fa
aq:
	if v == 0 {
		goto s
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c+3236136+v<<2&28)))
	if int32(uint32(ap)>>16) != v {
		goto s
	}
	fb = *(*int32)(unsafe.Add(a, uint32(c+u)+12))
	a7 = c + fb
	a8 = ap & 65535
	a9 = a8 << 3
	io = int64(*(*uint8)(unsafe.Add(a, uint32(a7+a8+a9&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = io
	qn = *(*float64)(unsafe.Add(a, uint32(a7+a9+ap&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = qn
ar:
	cC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = cC
	ir = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = is
	Fn9881(m, b+4528, b+3264, b+3248)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127])))
	if cE == 0 {
		goto t
	}
	if cE != 7 {
		goto as
	}
	qo = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[128])))
	if base.I32_trunc_sat_f64_u(qo) == 0 {
		goto t
	}
as:
	it = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = iu
	Fn10157(m, b+4592, b+3232, 111736, 3236208)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	iv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = iy
	Fn10157(m, l0, b+3216, 127168, 3236280)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	iz = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = iC
	Fn10157(m, b+4608, b+3200, 368, 3236352)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	cF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = cF
	ba = 0
	fh = Fn10129(m, b+3184, ba, ba)
	a = m.M
	if fh != 0 {
		goto c
	}
	cH = 4682441790698029056
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = cH
	af = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = af
	cI = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = af
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = af
	Fn9329(m, b+4304, b+3168, b+3152)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = cJ
	Fn8778(m, b+4128, b+3136)
	a = m.M
	cL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	if 1 < uint64(cL+-1) {
		goto at
	}
	eD = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	eE = float64(0)
	if base.F64_gt(eD, eE)|base.F64_lt(eD, eE) == 1 {
		goto u
	}
v:
	iP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = iS
	Fn8800(m, b+4304, b+3040, b+3024)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	iT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = iU
au:
	cO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	if 1 < uint64(cO+-1) {
		goto av
	}
	eF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	eG = float64(0)
	if base.F64_gt(eF, eG)|base.F64_lt(eF, eG) == 1 {
		goto w
	}
e:
	jF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = jG
	Fn8778(m, b+4032, b+2688)
	a = m.M
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	if 1 < uint64(c4+-1) {
		goto aw
	}
	eJ = *(*float64)(unsafe.Add(a, uint32(b)+4032))
	eK = float64(0)
	if base.F64_gt(eJ, eK)|base.F64_lt(eJ, eK) == 1 {
		goto x
	}
y:
	jR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = jR
	jS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = jS
	jT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = jT
	jU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = jU
	Fn8803(m, b+4304, b+2576, b+2560)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	jV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = jV
	jW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = jW
ax:
	da = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	if 1 < uint64(da+-1) {
		goto ay
	}
	eL = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	eM = float64(0)
	if base.F64_gt(eL, eM)|base.F64_lt(eL, eM) == 1 {
		goto z
	}
f:
	ks = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = ks
	kt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = kt
	Fn8778(m, b+3984, b+2384)
	a = m.M
	df = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	if 1 < uint64(df+-1) {
		goto az
	}
	eN = *(*float64)(unsafe.Add(a, uint32(b)+3984))
	eO = float64(0)
	if base.F64_gt(eN, eO)|base.F64_lt(eN, eO) == 1 {
		goto A
	}
B:
	kC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = kC
	kD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = kD
	kE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = kE
	kF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = kF
	Fn8871(m, b+4304, b+2272, b+2256)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
aA:
	kG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kG
	kH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = cp
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = ak
	kI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = kI
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = kJ
	bu = 3
	Fn9120(m, b+4304, bu)
	a = m.M
	kK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = kK
	kL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = kL
	qB = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	g = c + base.I32_trunc_sat_f64_u(qB)
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(am)
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = ak
	qC = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = qC
	kM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(kM)
	qD = *(*float64)(unsafe.Add(a, uint32(l0)))
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = qD
	kN = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(kN)
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(bu)
	bv = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[149])))
	if bv != 0 {
		goto aB
	}
	fW = Fn10115(m, 282360)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3952)) = base.F64_convert_i32_u(fW)
	dl = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = dl
	kO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = kO
	kP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = kP
	kQ = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = kQ
	Fn9394(m, b+4304, b+2240, 2217408, b+2224)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
aC:
	kR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = kR
	kS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = kS
	fY = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	if fY == 0 {
		goto aj
	}
	kT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = kT
	kU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = kU
	kV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = kV
	kW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = kW
	Fn9166(m, b+4304, b+2208, 111736, b+2192, 3236784, 1)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	kX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = kX
	kY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = kY
	kZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = kZ
	k0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = k0
	Fn10157(m, b+4304, b+2176, 97528, 3236856)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	dm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = dm
	k1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = k1
	A = base.I32_wrap_i64(dm)
	if A|128 != 195 {
		goto b
	}
	qE = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	i = c + base.I32_trunc_sat_f64_u(qE)
	f1 = *(*int32)(unsafe.Add(a, uint32(i)))
	switch f1 + -4 {
	case 0:
		goto aD
	default:
	case 2:
		goto aE
	case 3:
		goto aF
	}
b:
	ep = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = ep
	eq = 4620693217682128896
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = eq
	pW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = pW
	pX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = pX
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eq
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ep
	Fn9906(m, b+3664, b+96, b+80)
	a = m.M
	hA = m.ExcPending
	if hA != 0 {
		goto a
	}
	er = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	if 1 < uint64(er+-1) {
		goto aG
	}
	eP = *(*float64)(unsafe.Add(a, uint32(b)+3664))
	eQ = float64(0)
	if base.F64_gt(eP, eQ)|base.F64_lt(eP, eQ) == 1 {
		goto c
	}
C:
	p0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = p0
	p1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = p1
	cj = 0
	q5 = *(*float64)(unsafe.Add(a, uint32(l2)))
	p2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if p2 == 7 {
		goto aH
	}
	ac = cj
aI:
	if ac == 0 {
		ad = cj
		goto aJ
	}
	hC = int32(*(*uint16)(unsafe.Add(a, uint32(c+ac)+6)))
	ad = hC
aJ:
	if ad == 0 {
		goto D
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c+3238800+ad<<2&28)))
	if int32(uint32(aC)>>16) != ad {
		goto D
	}
	hD = *(*int32)(unsafe.Add(a, uint32(c+ac)+12))
	ck = c + hD
	cl = aC & 65535
	cm = cl << 3
	p3 = int64(*(*uint8)(unsafe.Add(a, uint32(ck+cl+cm&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p3
	q6 = *(*float64)(unsafe.Add(a, uint32(ck+cm+aC&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q6
aK:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = aP
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aO
	*(*int64)(unsafe.Add(a, uint32(l0))) = aP
	es = 4622945017495814144
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = es
	et = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = et
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aO
	p6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	p7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = et
	*(*int64)(unsafe.Add(a, uint32(b))) = es
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p7
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p6
	Fn9870(m, b+4304, b+32, b+16, b)
	a = m.M
	hF = m.ExcPending
	if hF != 0 {
		goto a
	}
	goto c
ac:
	if cz == 0 {
		goto d
	}
	ie = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = ig
	e5 = Fn10003(m, b+3376)
	a = m.M
	if e5 != 0 {
		goto ad
	}
	goto d
ak:
	s = base.I32_trunc_sat_f64_u(qk)
	goto al
r:
	ij = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = ik
	Fn9162(m, b+4304, b+3328, 244960, 3236064)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	goto an
ao:
	u = base.I32_trunc_sat_f64_u(qm)
	goto ap
s:
	ip = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = iq
	Fn9162(m, b+4304, b+3280, 281984, 3236136)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	goto ar
t:
	Fn10017(m, 42, 96968)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	iF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = iI
	Fn10157(m, b+4576, b+3104, 97168, 3236424)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	cM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = cM
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = iM
	Fn9870(m, b+4304, b+3088, b+3072, b+3056)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	iN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = iO
	goto au
at:
	if cL == 0 {
		goto v
	}
	iD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = iE
	fj = Fn10003(m, b+3120)
	a = m.M
	if fj == 0 {
		goto v
	}
	goto u
w:
	iX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = iY
	bb = 0
	qp = *(*float64)(unsafe.Add(a, uint32(l2)))
	iZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if iZ == 7 {
		goto aL
	}
	w = bb
aM:
	if w == 0 {
		x = bb
		goto aN
	}
	fp = int32(*(*uint16)(unsafe.Add(a, uint32(c+w)+6)))
	x = fp
aN:
	if x == 0 {
		goto E
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c+3236496+x<<2&28)))
	if int32(uint32(aq)>>16) != x {
		goto E
	}
	fq = *(*int32)(unsafe.Add(a, uint32(c+w)+12))
	bc = c + fq
	bd = aq & 65535
	be = bd << 3
	i0 = int64(*(*uint8)(unsafe.Add(a, uint32(bc+bd+be&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = i0
	qq = *(*float64)(unsafe.Add(a, uint32(bc+be+aq&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = qq
aO:
	cP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = cQ
	cR = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = cR
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = ez
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = cR
	bf = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[138]))) = base.F64_convert_i32_u(bf)
	bg = c + bf
	cS = int64(*(*uint8)(unsafe.Add(a, uint32(bg)+944)))
	qr = *(*float64)(unsafe.Add(a, uint32(bg)+936))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[140]))) = qr
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139]))) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = cS
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = i3
	Fn10157(m, b+4416, b+2976, 275264, 3236568)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144]))) = i5
	eH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	cT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133])))
	bh = base.I32_wrap_i64(cT)
	if bh != 72 {
		goto aP
	}
	bi = base.I32_trunc_sat_f64_u(eH)
	ar = c + bi
	ft = *(*int32)(unsafe.Add(a, uint32(ar)))
	if ft == 0 {
		goto g
	}
	fu = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	if fu == 0 {
		goto g
	}
	fv = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	j = *(*int64)(unsafe.Add(a, uint32(c+fv)))
	if j == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(j) {
		goto aQ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = j
h:
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = cZ
	jc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = jc
	if base.I32_wrap_i64(cZ) != 0 {
		goto aR
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = base.F64_convert_i32_u(bi)
	c0 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = c0
	jd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = jd
	Fn9424(m, b+4368, b+2896, 0)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
aR:
	je = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = je
	jf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = jf
F:
	jg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = jh
	Fn9902(m, b+4304, b+2880)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	ji = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = jj
	c1 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = c1
	c2 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = c2
	jk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = jl
	Fn9877(m, b+4352, b+2864, b+2848)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	jm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	if jm != 1 {
		goto G
	}
	jn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	if jn != 1 {
		goto G
	}
	qs = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	qt = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	bj = 1
	eI = base.F64_add(qs, qt)
aS:
	bk = 3
	Fn9120(m, b+4336, bk)
	a = m.M
	qv = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	f = c + base.I32_trunc_sat_f64_u(qv)
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(bj)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(cT)
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(am)
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = eH
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = eI
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = ak
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(bk)
	bl = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[150])))
	if bl != 0 {
		goto aT
	}
	fD = Fn10115(m, 282288)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+4048)) = base.F64_convert_i32_u(fD)
	c3 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = c3
	js = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(b)+4048))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = ju
	Fn9394(m, b+4304, b+2800, 2217264, b+2784)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
aU:
	jv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = jv
	jw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	jy = *(*int64)(unsafe.Add(a, uint32(l0)))
	jz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = jA
	jB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = jC
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = jy
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = jx
	jD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = jD
	jE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = jE
	Fn9933(m, b+4304, b+2768, b+2752, b+2736, b+2720, b+2704)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	goto e
av:
	if cO == 0 {
		goto e
	}
	iV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = iW
	fo = Fn10003(m, b+3008)
	a = m.M
	if fo == 0 {
		goto e
	}
	goto w
aL:
	w = base.I32_trunc_sat_f64_u(qp)
	goto aM
E:
	i1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = i2
	Fn9162(m, b+4304, b+2992, 245448, 3236496)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	goto aO
g:
	cY = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = cY
	goto h
aP:
	if bh&-129 != 67 {
		goto aV
	}
	cU = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = cU
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = i7
	cV = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = cU
	Fn9060(m, b+4384, b+2928, b+2912)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	goto F
aQ:
	if j&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto h
aV:
	cW = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = cW
	cX = 1
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = cX
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = i9
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = cX
	Fn9878(m, b+4304, b+2960, b+2944)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	ja = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = jb
	goto F
G:
	jo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = jp
	jq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = jr
	Fn9558(m, b+4304, b+2832, b+2816)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))))
	qu = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	bj = fC
	eI = qu
	goto aS
aT:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(bl)
	goto aU
x:
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = c6
	c7 = 4686342583075471360
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = c7
	c8 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = c8
	Fn9303(m, b+4304, b+2656, b+2640, -1535856657)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jJ
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = c9
	jK = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = jK
	jL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = jN
	jO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = jO
	Fn9870(m, b+4304, b+2624, b+2608, b+2592)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	jP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = jP
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = jQ
	goto ax
aw:
	if c4 == 0 {
		goto y
	}
	jH = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = jH
	jI = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = jI
	fG = Fn10003(m, b+2672)
	a = m.M
	if fG == 0 {
		goto y
	}
	goto x
z:
	jZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = jZ
	j0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = j0
	bm = 0
	qw = *(*float64)(unsafe.Add(a, uint32(l2)))
	j1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if j1 == 7 {
		goto aW
	}
	y = bm
aX:
	if y == 0 {
		z = bm
		goto aY
	}
	fL = int32(*(*uint16)(unsafe.Add(a, uint32(c+y)+6)))
	z = fL
aY:
	if z == 0 {
		goto H
	}
	as = *(*int32)(unsafe.Add(a, uint32(c+3236640+z<<2&28)))
	if int32(uint32(as)>>16) != z {
		goto H
	}
	fM = *(*int32)(unsafe.Add(a, uint32(c+y)+12))
	bn = c + fM
	bo = as & 65535
	bp = bo << 3
	j2 = int64(*(*uint8)(unsafe.Add(a, uint32(bn+bo+bp&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = j2
	qx = *(*float64)(unsafe.Add(a, uint32(bn+bp+as&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = qx
aZ:
	db = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = db
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = j5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = db
	j6 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = j6
	dc = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = dc
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = ez
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = dc
	bq = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = base.F64_convert_i32_u(bq)
	br = c + bq
	dd = int64(*(*uint8)(unsafe.Add(a, uint32(br)+944)))
	qy = *(*float64)(unsafe.Add(a, uint32(br)+936))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[138]))) = qy
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = dd
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = j7
	Fn10157(m, b+4432, b+2512, 274976, 3236712)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[141]))) = j8
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142]))) = j9
	ka = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144]))) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = kb
	qz = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	kc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133])))
	bs = 2
	Fn9120(m, b+4304, bs)
	a = m.M
	kd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = kd
	ke = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = ke
	qA = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[146])))
	k = c + base.I32_trunc_sat_f64_u(qA)
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(kc)
	*(*uint8)(unsafe.Add(a, uint32(k)+17)) = uint8(am)
	*(*float64)(unsafe.Add(a, uint32(k)+32)) = ak
	*(*float64)(unsafe.Add(a, uint32(k)+24)) = qz
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(bs)
	bt = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[151])))
	if bt != 0 {
		goto a0
	}
	fP = Fn10115(m, 282328)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+4000)) = base.F64_convert_i32_u(fP)
	de = 72
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = de
	kf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = kf
	kg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = kg
	kh = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = kh
	Fn9394(m, b+4304, b+2496, 2217336, b+2480)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
a1:
	ki = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = kj
	kk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = kk
	kl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = kl
	km = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = km
	kn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = ko
	kp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = kp
	kq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = kq
	kr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = kr
	Fn9933(m, b+4304, b+2464, b+2448, b+2432, b+2416, b+2400)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	goto f
ay:
	if da == 0 {
		goto f
	}
	jX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = jX
	jY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = jY
	fK = Fn10003(m, b+2544)
	a = m.M
	if fK == 0 {
		goto f
	}
	goto z
aW:
	y = base.I32_trunc_sat_f64_u(qw)
	goto aX
H:
	j3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = j3
	j4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = j4
	Fn9162(m, b+4304, b+2528, 245448, 3236640)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	goto aZ
a0:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(bt)
	goto a1
A:
	dg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = dh
	di = 4676515423024316416
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = di
	dj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = dj
	Fn9303(m, b+4304, b+2352, b+2336, -130334799)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	kw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kw
	dk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = dk
	kx = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = kx
	ky = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = kz
	kA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = kA
	kB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = kB
	Fn9870(m, b+4304, b+2320, b+2304, b+2288)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	goto aA
az:
	if df == 0 {
		goto B
	}
	ku = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = ku
	kv = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = kv
	fS = Fn10003(m, b+2368)
	a = m.M
	if fS == 0 {
		goto B
	}
	goto A
aB:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(bv)
	goto aC
a2:
	pj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = pj
	pk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = pk
	Fn10157(m, b+4304, b+1904, 282216, 2217696)
	a = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = aj
	pl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = pl
	if aj == 0 {
		goto n
	}
	q1 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	cd = base.I32_trunc_sat_f64_u(q1)
	if aj != 7 {
		goto a3
	}
	if cd == 0 {
		goto n
	}
a3:
	pm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = pm
	pn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = pn
	ce = 0
	q2 = *(*float64)(unsafe.Add(a, uint32(l2)))
	po = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if po == 7 {
		goto a4
	}
	Y = ce
a5:
	if Y == 0 {
		Z = ce
		goto a6
	}
	hq = int32(*(*uint16)(unsafe.Add(a, uint32(c+Y)+6)))
	Z = hq
a6:
	if Z == 0 {
		goto I
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c+3238656+Z<<2&28)))
	if int32(uint32(aB)>>16) != Z {
		goto I
	}
	hr = *(*int32)(unsafe.Add(a, uint32(c+Y)+12))
	cf = c + hr
	cg = aB & 65535
	ch = cg << 3
	pp = int64(*(*uint8)(unsafe.Add(a, uint32(cf+cg+ch&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = pp
	q3 = *(*float64)(unsafe.Add(a, uint32(cf+ch+aB&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q3
a7:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = aM
	eh = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = eh
	ei = 4681688625233002496
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = ei
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = aN
	ps = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = ps
	pt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = pt
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = ei
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = eh
	pu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = pu
	pv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = pv
	Fn9876(m, b+4304, b+1872, b+1856, b+1840, b+1824)
	a = m.M
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	pw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = pw
	px = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = px
	if base.I32_wrap_i64(aj) != 72 {
		goto a8
	}
	hu = *(*int32)(unsafe.Add(a, uint32(c+cd)+12))
	if hu == 0 {
		goto a9
	}
	ej = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[141]))) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142]))) = ek
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = ek
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = ej
	Fn10157(m, b+4304, b+1744, 111680, 3238728)
	a = m.M
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	el = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144]))) = em
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = em
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = el
	py = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = py
	pz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = pz
	pA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = pA
	pB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = pB
	Fn9870(m, b+4304, b+1728, b+1712, b+1696)
	a = m.M
	hw = m.ExcPending
	if hw != 0 {
		goto a
	}
	pC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139]))) = pC
	pD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140]))) = pD
ba:
	pL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = pL
	pM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138]))) = pM
	goto b
J:
	o9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o9
	ee = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ee
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = ee
	pa = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = pa
	pb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = pb
	pc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = pc
	Fn10157(m, b+4304, b+1984, 128032, 3238584)
	a = m.M
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	ef = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = eg
	pd = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = pd
	pe = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = pe
	pf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = pf
	pg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = pg
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = eg
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = ef
	ph = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = ph
	pi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = pi
	Fn9876(m, b+4304, b+1968, b+1952, b+1936, b+1920)
	a = m.M
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	goto b
K:
	o7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = o7
	o8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = o8
	Fn9162(m, b+4304, b+2000, 281592, 3238512)
	a = m.M
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	goto J
bb:
	oR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = oR
	oS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = oS
	b9 = 0
	qZ = *(*float64)(unsafe.Add(a, uint32(l2)))
	oT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if oT == 7 {
		goto bc
	}
	W = b9
bd:
	if W == 0 {
		X = b9
		goto be
	}
	hh = int32(*(*uint16)(unsafe.Add(a, uint32(c+W)+6)))
	X = hh
be:
	if X == 0 {
		goto L
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c+3238368+X<<2&28)))
	if int32(uint32(aA)>>16) != X {
		goto L
	}
	hi = *(*int32)(unsafe.Add(a, uint32(c+W)+12))
	ca = c + hi
	cb = aA & 65535
	cc = cb << 3
	oU = int64(*(*uint8)(unsafe.Add(a, uint32(ca+cb+cc&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = oU
	q0 = *(*float64)(unsafe.Add(a, uint32(ca+cc+aA&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = q0
bf:
	oX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = oX
	eb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = eb
	oY = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = oY
	oZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = oZ
	o0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = o0
	Fn10157(m, b+4304, b+2096, 128032, 3238440)
	a = m.M
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	ec = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = ed
	o1 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = o1
	o2 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = o2
	o3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = o3
	o4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = o4
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = ed
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = ec
	o5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = o5
	o6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = o6
	Fn9876(m, b+4304, b+2080, b+2064, b+2048, b+2032)
	a = m.M
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	goto b
bg:
	d6 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = d6
	oz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = oz
	oA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = oA
	d7 = 4688584212406599680
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = d7
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = d7
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = d6
	hc = Fn10130(m, b+704, b+688)
	a = m.M
	if hc == 0 {
		goto b
	}
	oB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = oB
	oC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = oC
	oD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = oD
	oE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = oE
	Fn10155(m, b+4304, b+672, 281544, 3238224, 1)
	a = m.M
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	oF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = oF
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = d8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = d8
	oG = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = oG
	oH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = oH
	oI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = oI
	Fn10157(m, b+4304, b+656, 128032, 3238296)
	a = m.M
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = ea
	oJ = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = oJ
	oK = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = oK
	oL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = oL
	oM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = oM
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ea
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = d9
	oN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = oN
	oO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = oO
	Fn9876(m, b+3712, b+640, b+624, b+608, b+592)
	a = m.M
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	oP = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = oP
	oQ = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = oQ
	Fn10015(m, b+576)
	a = m.M
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	dR = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = dR
	ns = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = ns
	nt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = nt
	dS = 4658498825491578880
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = dS
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = dS
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = dR
	gS = Fn10130(m, b+1632, b+1616)
	a = m.M
	if gS == 0 {
		goto b
	}
	nu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = nu
	nv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = nv
	bZ = 0
	qT = *(*float64)(unsafe.Add(a, uint32(l2)))
	nw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if nw == 7 {
		goto bi
	}
	Q = bZ
bj:
	if Q == 0 {
		R = bZ
		goto bk
	}
	gT = int32(*(*uint16)(unsafe.Add(a, uint32(c+Q)+6)))
	R = gT
bk:
	if R == 0 {
		goto M
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c+3237792+R<<2&28)))
	if int32(uint32(ay)>>16) != R {
		goto M
	}
	gU = *(*int32)(unsafe.Add(a, uint32(c+Q)+12))
	b0 = c + gU
	b1 = ay & 65535
	b2 = b1 << 3
	nx = int64(*(*uint8)(unsafe.Add(a, uint32(b0+b1+b2&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = nx
	qU = *(*float64)(unsafe.Add(a, uint32(b0+b2+ay&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = qU
bl:
	nA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = nA
	dT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = dT
	nB = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = nB
	nC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = nC
	nD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = nD
	Fn10157(m, b+4304, b+1584, 128032, 3237864)
	a = m.M
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	dU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = dV
	dW = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = dW
	dX = 4658498825491578880
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = dX
	nE = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = nE
	nF = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = nF
	nG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = nG
	nH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = nH
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = dV
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = dU
	nI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = nI
	nJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = nJ
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = dX
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = dW
	Fn9933(m, b+4304, b+1568, b+1552, b+1536, b+1520, b+1504)
	a = m.M
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	nK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = nK
	nL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = nL
	nM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = nM
	nN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = nN
	Fn10157(m, b+4304, b+1488, 3152, 3237936)
	a = m.M
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	nO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = nO
	nP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = nP
	gZ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	if gZ == 0 {
		goto ag
	}
	nQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = nQ
	nR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = nR
	nS = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = nS
	nT = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = nT
	Fn9166(m, b+4304, b+1472, 127168, b+1456, 3238008, 1)
	a = m.M
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	nU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = nU
	nV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = nV
	nW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = nW
	nX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = nX
	Fn10157(m, b+4304, b+1440, 282192, 2217624)
	a = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = ai
	nY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = nY
	if ai == 0 {
		goto o
	}
	qV = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	b3 = base.I32_trunc_sat_f64_u(qV)
	if ai != 7 {
		goto bm
	}
	if b3 == 0 {
		goto o
	}
bm:
	nZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = nZ
	n0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = n0
	b4 = 0
	qW = *(*float64)(unsafe.Add(a, uint32(l2)))
	n1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if n1 == 7 {
		goto bn
	}
	S = b4
bo:
	if S == 0 {
		T = b4
		goto bp
	}
	g2 = int32(*(*uint16)(unsafe.Add(a, uint32(c+S)+6)))
	T = g2
bp:
	if T == 0 {
		goto N
	}
	az = *(*int32)(unsafe.Add(a, uint32(c+3238080+T<<2&28)))
	if int32(uint32(az)>>16) != T {
		goto N
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(c+S)+12))
	b5 = c + g3
	b6 = az & 65535
	b7 = b6 << 3
	n2 = int64(*(*uint8)(unsafe.Add(a, uint32(b5+b6+b7&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = n2
	qX = *(*float64)(unsafe.Add(a, uint32(b5+b7+az&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = qX
bq:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = aK
	dY = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = dY
	dZ = 4681693023279513600
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = dZ
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = aL
	n5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = n5
	n6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = n6
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = dZ
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = dY
	n7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = n7
	n8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = n8
	Fn9876(m, b+4304, b+1408, b+1392, b+1376, b+1360)
	a = m.M
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	n9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = n9
	oa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = oa
	if base.I32_wrap_i64(ai) != 72 {
		goto br
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(c+b3)+12))
	if g6 == 0 {
		goto bs
	}
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[141]))) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142]))) = d1
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = d1
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = d0
	Fn10157(m, b+4304, b+1280, 111680, 3238152)
	a = m.M
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144]))) = d3
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = d3
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = d2
	ob = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = ob
	oc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = oc
	od = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = od
	oe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = oe
	Fn9870(m, b+4304, b+1264, b+1248, b+1232)
	a = m.M
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	of = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139]))) = of
	og = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140]))) = og
bt:
	oo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = oo
	op = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138]))) = op
	goto b
O:
	mt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = mt
	dE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = dE
	mu = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = mu
	mv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = mv
	mw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = mw
	Fn10157(m, b+4304, b+1120, 128032, 3237432)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	dF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = dG
	dH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = dH
	dI = 4641803840935428096
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = dI
	mx = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = mx
	my = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = my
	mz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = mz
	mA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = mA
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = dF
	mB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = mB
	mC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = mC
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = dH
	Fn9933(m, b+4304, b+1104, b+1088, b+1072, b+1056, b+1040)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	mD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = mD
	mE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = mE
	mF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = mF
	mG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = mG
	Fn10157(m, b+4304, b+1024, 3152, 3237504)
	a = m.M
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	mH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = mH
	mI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = mI
	gF = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	if gF == 0 {
		goto ah
	}
	mJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = mJ
	mK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = mK
	mL = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = mL
	mM = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = mM
	Fn9166(m, b+4304, b+1008, 127168, b+992, 3237576, 1)
	a = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	mN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = mN
	mO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = mO
	mP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = mP
	mQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = mQ
	Fn10157(m, b+4304, b+976, 282168, 2217552)
	a = m.M
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = ah
	mR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = mR
	if ah == 0 {
		goto p
	}
	qP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	bT = base.I32_trunc_sat_f64_u(qP)
	if ah != 7 {
		goto bu
	}
	if bT == 0 {
		goto p
	}
bu:
	mS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = mS
	mT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = mT
	bU = 0
	qQ = *(*float64)(unsafe.Add(a, uint32(l2)))
	mU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if mU == 7 {
		goto bv
	}
	L = bU
bw:
	if L == 0 {
		N = bU
		goto bx
	}
	gI = int32(*(*uint16)(unsafe.Add(a, uint32(c+L)+6)))
	N = gI
bx:
	if N == 0 {
		goto P
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c+3237648+N<<2&28)))
	if int32(uint32(ax)>>16) != N {
		goto P
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(c+L)+12))
	bV = c + gJ
	bW = ax & 65535
	bX = bW << 3
	mV = int64(*(*uint8)(unsafe.Add(a, uint32(bV+bW+bX&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = mV
	qR = *(*float64)(unsafe.Add(a, uint32(bV+bX+ax&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = qR
by:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = aI
	dJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = dJ
	dK = 4681691374012071936
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = aJ
	mY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = mY
	mZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = mZ
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = dJ
	m0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = m0
	m1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = m1
	Fn9876(m, b+4304, b+944, b+928, b+912, b+896)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	m2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = m2
	m3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = m3
	if base.I32_wrap_i64(ah) != 72 {
		goto bz
	}
	gM = *(*int32)(unsafe.Add(a, uint32(c+bT)+12))
	if gM == 0 {
		goto bA
	}
	dL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[141]))) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142]))) = dM
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = dM
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = dL
	Fn10157(m, b+4304, b+816, 111680, 3237720)
	a = m.M
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	dN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144]))) = dO
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = dO
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = dN
	m4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = m4
	m5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = m5
	m6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = m6
	m7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = m7
	Fn9870(m, b+4304, b+800, b+784, b+768)
	a = m.M
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	m8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139]))) = m8
	m9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140]))) = m9
bB:
	nh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = nh
	ni = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138]))) = ni
	goto b
Q:
	mr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = mr
	ms = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = ms
	Fn9162(m, b+4304, b+1136, 282080, 3237360)
	a = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	goto O
R:
	lq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = lq
	dt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = dt
	lr = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = lr
	ls = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ls
	lt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = lt
	Fn10157(m, b+4304, b+512, 128032, 3237000)
	a = m.M
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	du = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = dv
	dw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = dw
	dx = 4681373615151644672
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = dx
	lu = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = lu
	lv = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = lv
	lw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = lw
	lx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = lx
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = du
	ly = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ly
	lz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = lz
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dw
	Fn9933(m, b+4304, b+496, b+480, b+464, b+448, b+432)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	lA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = lA
	lB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = lB
	lC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = lC
	lD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = lD
	Fn10157(m, b+4304, b+416, 3152, 3237072)
	a = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	lE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = lE
	lF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = lF
	gn = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	if gn == 0 {
		goto ai
	}
	lG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = lG
	lH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = lH
	lI = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = lI
	lJ = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = lJ
	Fn9166(m, b+4304, b+400, 127168, b+384, 3237144, 1)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	lK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = lK
	lL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = lL
	lM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = lM
	lN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = lN
	Fn10157(m, b+4304, b+368, 282144, 2217480)
	a = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = ag
	lO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = lO
	if ag == 0 {
		goto q
	}
	qL = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	bN = base.I32_trunc_sat_f64_u(qL)
	if ag != 7 {
		goto bC
	}
	if bN == 0 {
		goto q
	}
bC:
	lP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = lP
	lQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = lQ
	bO = 0
	qM = *(*float64)(unsafe.Add(a, uint32(l2)))
	lR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if lR == 7 {
		goto bD
	}
	H = bO
bE:
	if H == 0 {
		I = bO
		goto bF
	}
	gr = int32(*(*uint16)(unsafe.Add(a, uint32(c+H)+6)))
	I = gr
bF:
	if I == 0 {
		goto S
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c+3237216+I<<2&28)))
	if int32(uint32(aw)>>16) != I {
		goto S
	}
	gs = *(*int32)(unsafe.Add(a, uint32(c+H)+12))
	bP = c + gs
	bQ = aw & 65535
	bR = bQ << 3
	lS = int64(*(*uint8)(unsafe.Add(a, uint32(bP+bQ+bR&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = lS
	qN = *(*float64)(unsafe.Add(a, uint32(bP+bR+aw&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = qN
bG:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = aH
	dy = 4681683127674863616
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = dy
	dz = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aG
	lV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = lV
	lW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = lW
	lX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = lX
	lY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = lY
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dz
	Fn9876(m, b+4464, b+336, b+320, b+304, b+288)
	a = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	if base.I32_wrap_i64(ag) != 72 {
		goto bH
	}
	gv = *(*int32)(unsafe.Add(a, uint32(c+bN)+12))
	if gv == 0 {
		goto bI
	}
	dA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[141]))) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142]))) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dA
	Fn10157(m, b+4400, b+208, 111680, 3237288)
	a = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	lZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = lZ
	l4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = l4
	l5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = l5
	l6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = l6
	l7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = l7
	l8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = l8
	Fn9870(m, b+4304, b+192, b+176, b+160)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	l9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139]))) = l9
	ma = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140]))) = ma
bJ:
	mi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = mi
	mj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138]))) = mj
	goto b
T:
	lo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = lo
	lp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = lp
	Fn9162(m, b+4304, b+528, 282080, 3236928)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	goto R
aD:
	if A != 195 {
		goto bK
	}
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	bI = gc
bL:
	if bI != 110 {
		goto b
	}
	dr = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = dr
	le = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = le
	lf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = lf
	ds = 4688588473014157312
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = dr
	ge = Fn10130(m, b+2160, b+2144)
	a = m.M
	if ge == 0 {
		goto b
	}
	lg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = lg
	lh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = lh
	gf = Fn10129(m, b+2128, 96584, 7)
	a = m.M
	if gf != 0 {
		goto bb
	}
	li = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = li
	lj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = lj
	gg = Fn10129(m, b+2016, 216, 6)
	a = m.M
	if gg == 0 {
		goto a2
	}
	lk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = lk
	ll = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = ll
	bJ = 0
	qJ = *(*float64)(unsafe.Add(a, uint32(l2)))
	lm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if lm == 7 {
		goto bM
	}
	F = bJ
bN:
	if F == 0 {
		G = bJ
		goto bO
	}
	gh = int32(*(*uint16)(unsafe.Add(a, uint32(c+F)+6)))
	G = gh
bO:
	if G == 0 {
		goto K
	}
	av = *(*int32)(unsafe.Add(a, uint32(c+3238512+G<<2&28)))
	if int32(uint32(av)>>16) != G {
		goto K
	}
	gi = *(*int32)(unsafe.Add(a, uint32(c+F)+12))
	bK = c + gi
	bL = av & 65535
	bM = bL << 3
	ln = int64(*(*uint8)(unsafe.Add(a, uint32(bK+bL+bM&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ln
	qK = *(*float64)(unsafe.Add(a, uint32(bK+bM+av&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = qK
	goto J
aE:
	if A != 195 {
		goto bP
	}
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	bC = f7
bQ:
	bD = bC & 65535
	if bD == 115 {
		goto bh
	}
	if bD != 110 {
		goto b
	}
	dp = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = dp
	k8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = k8
	k9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = k9
	dq = 4641803840935428096
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = dp
	f9 = Fn10130(m, b+1168, b+1152)
	a = m.M
	if f9 == 0 {
		goto b
	}
	la = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = la
	lb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = lb
	bE = 0
	qH = *(*float64)(unsafe.Add(a, uint32(l2)))
	lc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if lc == 7 {
		goto bR
	}
	D = bE
bS:
	if D == 0 {
		E = bE
		goto bT
	}
	ga = int32(*(*uint16)(unsafe.Add(a, uint32(c+D)+6)))
	E = ga
bT:
	if E == 0 {
		goto Q
	}
	au = *(*int32)(unsafe.Add(a, uint32(c+3237360+E<<2&28)))
	if int32(uint32(au)>>16) != E {
		goto Q
	}
	gb = *(*int32)(unsafe.Add(a, uint32(c+D)+12))
	bF = c + gb
	bG = au & 65535
	bH = bG << 3
	ld = int64(*(*uint8)(unsafe.Add(a, uint32(bF+bG+bH&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ld
	qI = *(*float64)(unsafe.Add(a, uint32(bF+bH+au&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = qI
	goto O
aF:
	if A != 195 {
		goto bU
	}
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	bw = f2
bV:
	bx = bw & 65535
	if bx == 105 {
		goto bg
	}
	if bx != 98 {
		goto b
	}
	dn = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = dn
	k2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = k2
	k3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = k3
	do = 4681373615151644672
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = dn
	f4 = Fn10130(m, b+560, b+544)
	a = m.M
	if f4 == 0 {
		goto b
	}
	k4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = k4
	k5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = k5
	by = 0
	qF = *(*float64)(unsafe.Add(a, uint32(l2)))
	k6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if k6 == 7 {
		goto bW
	}
	B = by
bX:
	if B == 0 {
		C = by
		goto bY
	}
	f5 = int32(*(*uint16)(unsafe.Add(a, uint32(c+B)+6)))
	C = f5
bY:
	if C == 0 {
		goto T
	}
	at = *(*int32)(unsafe.Add(a, uint32(c+3236928+C<<2&28)))
	if int32(uint32(at)>>16) != C {
		goto T
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(c+B)+12))
	bz = c + f6
	bA = at & 65535
	bB = bA << 3
	k7 = int64(*(*uint8)(unsafe.Add(a, uint32(bz+bA+bB&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = k7
	qG = *(*float64)(unsafe.Add(a, uint32(bz+bB+at&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = qG
	goto R
bU:
	f3 = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	bw = f3
	goto bV
bW:
	B = base.I32_trunc_sat_f64_u(qF)
	goto bX
bP:
	f8 = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	bC = f8
	goto bQ
bR:
	D = base.I32_trunc_sat_f64_u(qH)
	goto bS
bK:
	gd = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	bI = gd
	goto bL
bM:
	F = base.I32_trunc_sat_f64_u(qJ)
	goto bN
bD:
	H = base.I32_trunc_sat_f64_u(qM)
	goto bE
S:
	lT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = lT
	lU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = lU
	Fn9162(m, b+4304, b+352, 245008, 3237216)
	a = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	goto bG
bH:
	mk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = mk
	ml = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ml
	Fn10157(m, b+4304, b+272, 111680, 6202896)
	a = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	qO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = qO
	dD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dD
	mm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = mm
	mn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = mn
	mo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = mo
	mp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = mp
	mq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = mq
	Fn9870(m, b+4448, b+256, b+240, b+224)
	a = m.M
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	goto b
bI:
	J = Fn10049(m, p, 72)
	a = m.M
	K = c + J
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = J + 16
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(K))) = bS
	mb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = mb
	mc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = mc
	Fn10109(m, J, bS, b+144)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3824)) = base.F64_convert_i32_u(J)
	dC = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dC
	md = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = md
	me = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = me
	mf = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = mf
	Fn9301(m, b+4304, b+128, b+112)
	a = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	mg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139]))) = mg
	mh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140]))) = mh
	goto bJ
bv:
	L = base.I32_trunc_sat_f64_u(qQ)
	goto bw
P:
	mW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = mW
	mX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = mX
	Fn9162(m, b+4304, b+960, 245008, 3237648)
	a = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	goto by
bz:
	nj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = nj
	nk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = nk
	Fn10157(m, b+4304, b+880, 111680, 6202968)
	a = m.M
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	qS = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = qS
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = dQ
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = dQ
	nl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = nl
	nm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = nm
	nn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = nn
	no = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = no
	np = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = np
	Fn9870(m, b+4304, b+864, b+848, b+832)
	a = m.M
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	nq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = nq
	nr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138]))) = nr
	goto b
bA:
	O = Fn10049(m, p, 72)
	a = m.M
	P = c + O
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = O + 16
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(P))) = bY
	na = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = na
	nb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = nb
	Fn10109(m, O, bY, b+752)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3776)) = base.F64_convert_i32_u(O)
	dP = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = dP
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = dP
	nc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = nc
	nd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = nd
	ne = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ne
	Fn9301(m, b+4304, b+736, b+720)
	a = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	nf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139]))) = nf
	ng = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140]))) = ng
	goto bB
bi:
	Q = base.I32_trunc_sat_f64_u(qT)
	goto bj
M:
	ny = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = ny
	nz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = nz
	Fn9162(m, b+4304, b+1600, 282080, 3237792)
	a = m.M
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	goto bl
bn:
	S = base.I32_trunc_sat_f64_u(qW)
	goto bo
N:
	n3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = n3
	n4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = n4
	Fn9162(m, b+4304, b+1424, 245008, 3238080)
	a = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	goto bq
br:
	oq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = oq
	or = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = or
	Fn10157(m, b+4304, b+1344, 111680, 6203040)
	a = m.M
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	qY = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = qY
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = d5
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = d5
	os = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = os
	ot = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = ot
	ou = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = ou
	ov = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ov
	ow = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = ow
	Fn9870(m, b+4304, b+1328, b+1312, b+1296)
	a = m.M
	hb = m.ExcPending
	if hb != 0 {
		goto a
	}
	ox = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = ox
	oy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138]))) = oy
	goto b
bs:
	U = Fn10049(m, p, 72)
	a = m.M
	V = c + U
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = U + 16
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(V))) = b8
	oh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = oh
	oi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = oi
	Fn10109(m, U, b8, b+1216)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3728)) = base.F64_convert_i32_u(U)
	d4 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = d4
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = d4
	oj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = oj
	ok = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ok
	ol = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ol
	Fn9301(m, b+4304, b+1200, b+1184)
	a = m.M
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	om = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139]))) = om
	on = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140]))) = on
	goto bt
bc:
	W = base.I32_trunc_sat_f64_u(qZ)
	goto bd
L:
	oV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = oV
	oW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = oW
	Fn9162(m, b+4304, b+2112, 281464, 3238368)
	a = m.M
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
	goto bf
a4:
	Y = base.I32_trunc_sat_f64_u(q2)
	goto a5
I:
	pq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = pq
	pr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = pr
	Fn9162(m, b+4304, b+1888, 245008, 3238656)
	a = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	goto a7
a8:
	pN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = pN
	pO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = pO
	Fn10157(m, b+4304, b+1808, 111680, 6203112)
	a = m.M
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
	q4 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = q4
	eo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = eo
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = eo
	pP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = pP
	pQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = pQ
	pR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = pR
	pS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = pS
	pT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = pT
	Fn9870(m, b+4304, b+1792, b+1776, b+1760)
	a = m.M
	hz = m.ExcPending
	if hz != 0 {
		goto a
	}
	pU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = pU
	pV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138]))) = pV
	goto b
a9:
	aa = Fn10049(m, p, 72)
	a = m.M
	ab = c + aa
	*(*int64)(unsafe.Add(a, uint32(ab)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = aa + 16
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(ab))) = ci
	pE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = pE
	pF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = pF
	Fn10109(m, aa, ci, b+1680)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3680)) = base.F64_convert_i32_u(aa)
	en = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = en
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = en
	pG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = pG
	pH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = pH
	pI = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = pI
	Fn9301(m, b+4304, b+1664, b+1648)
	a = m.M
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	pJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139]))) = pJ
	pK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140]))) = pK
	goto ba
aG:
	if er == 0 {
		goto C
	}
	pY = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = pY
	pZ = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = pZ
	hB = Fn10003(m, b+64)
	a = m.M
	if hB != 0 {
		goto c
	}
	goto C
aH:
	ac = base.I32_trunc_sat_f64_u(q5)
	goto aI
D:
	p4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = p4
	p5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = p5
	Fn9162(m, b+4304, b+48, 268080, 3238800)
	a = m.M
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
	goto aK
ae:
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(cn)
	goto af
}
func Fn6025(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var fk, b, fl, fm, H, fn, aK, aL, Q, fo, aM, fp, fq, fr, d, f int32
	var aN, aO, fs, ft, fu, fv, fw, fx, aP, Z, h, aQ, fy, fz, fA, aa int32
	var fB, fC, fD, fE, fF, fG, fH, fI, aR, A, fJ, aS, fK, fL, fM, fN int32
	var aT, B, fO, aU, fP, fQ, fR, fS, aV, aW, fT, fU, fV, fW, fX, fY int32
	var aX, ab, fZ, aY, j, f0, f1, aZ, f2, f3, a0, l, a1, f4, f5, f6 int32
	var f7, ac, f8, a2, f9, ga, gb, gc, a3, gd, ge, gf, gg, gh, ad, a4 int32
	var a5, gi, a6, n, gj, a7, gk, gl, gm, gn, gp, a8, C, gq, a9, gr int32
	var gs, gt, gu, gv, gw, ba, gx, ae, af, bb, ag, i, bc, gy, gz, gA int32
	var gB, gC, gD, bd, be, gE, gF, gG, I, R, gH, gI, gJ, gK, gL, gM int32
	var gN, bf, bg, J, S, gO, g, bh, gP, gQ, gR, gS, bi, gT, gU, gV int32
	var gW, gX, bj, bk, gY, ah, gZ, bl, k, g0, g1, bm, g2, g3, bn, o int32
	var g4, g5, bo, g6, g7, g8, g9, ha, hb, bp, ai, e, bq, hc, hd, he int32
	var aj, hf, hg, hh, br, bs, hi, hj, hk, K, p, q, hl, bt, bu, ak int32
	var hm, hn, ho, hp, hq, hr, hs, ht, bv, al, hu, hv, hw, hx, hy, hz int32
	var bw, hA, hB, hC, hD, hE, hF, hG, hH, hI, hJ, hK, hL, hM, hN, hO int32
	var hP, hQ, hR, hS, hT, hU, hV, hW, hX, hY, hZ, h0, h1, h2, h3, h4 int32
	var h5, h6, h7, h8, T, bx, by, h9, bz, r, ia, bA, ib, ic, id, ie int32
	var ig, bB, D, ih, bC, ii, ij, ik, il, im, in int32
	var c, bD, io, ip, iq, ir, is, bE, it, iu, bF, bG, bH, iv, iw, ix int64
	var iy, iz, iA, iB, iC, iD, iE, iF, iG, iH, bI, E, bJ, bK, bL, iI int64
	var iJ, bM, bN, iK, bO, iL, iM, bP, bQ, s, iN, iO, iP, iQ, t, bR int64
	var bS, iR, iS, iT, iU, iV, bT, iW, iX, bU, bV, bW, bX, bY, iY, iZ int64
	var i0, i1, bZ, i2, i3, i4, b0, b1, b2, b3, b4, i5, i6, i7, i8, i9 int64
	var ja, b5, jb, jc, jd, b6, b7, je, jf, b8, b9, ca, jg, cb, cc, jh int64
	var ji, cd, jj, jk, jl, jm, jn, ce, jo, jp, jq, jr, js, jt, ju, cf int64
	var cg, jv, jw, jx, ch, jy, jz, jA, jB, jC, ci, cj, jD, jE, jF, jG int64
	var jH, jI, jJ, jK, jL, jM, jN, jO, jP, am, jQ, jR, jS, ck, cl, an int64
	var cm, U, cn, co, jT, jU, cp, cq, cr, cs, jV, jW, jX, jY, jZ, j0 int64
	var ct, cu, j1, j2, j3, j4, cv, cw, j5, j6, cx, j7, j8, j9, ka, kb int64
	var kc, kd, ke, cy, cz, kf, kg, kh, ki, cA, cB, kj, kk, cC, cD, kl int64
	var km, kn, cE, ko, kp, kq, cF, cG, cH, cI, cJ, cK, cL, cM, cN, kr int64
	var ks, kt, ku, cO, kv, kw, kx, ky, kz, kA, kB, kC, kD, kE, kF, cP int64
	var cQ, ao, ap, kG, kH, kI, kJ, kK, kL, kM, kN, aq, cR, cS, cT, kO int64
	var kP, cU, cV, u, kQ, kR, v, cW, cX, kS, kT, kU, kV, kW, cY, cZ int64
	var kX, c0, kY, kZ, k0, ar, as, k1, k2, k3, k4, c1, F, c2, c3, c4 int64
	var k5, k6, c5, c6, c7, c8, k7, k8, k9, la, c9, da, lb, lc, ld, le int64
	var lf, db, lg, lh, li, lj, lk, ll, dc, dd, lm, ln, de, df, dg, dh int64
	var lo, at, di, dj, dk, dl, lp, au, dm, dn, do, lq, av, dp, dq, lr int64
	var ls, lt, lu, dr, ds, lv, dt, du, lw, lx, dv, dw, ly, lz, lA, dx int64
	var lB, lC, lD, lE, lF, lG, lH, dy, lI, lJ, lK, dz, dA, lL, lM, lN int64
	var lO, lP, lQ, lR, lS, dB, dC, aw, dD, dE, dF, lT, lU, dG, dH, w int64
	var lV, lW, lX, lY, x, dI, dJ, lZ, l4, l5, l6, l7, dK, dL, l8, dM int64
	var l9, ma, mb, dN, ax, ay, dO, mc, md, dP, dQ, az, dR, V, y, aA int64
	var dS, dT, me, mf, mg, mh, dU, dV, mi, mj, mk, ml, mm, mn, dW, dX int64
	var mo, mp, mq, mr, dY, dZ, ms, d0, mt, mu, mv, mw, mx, aB, d1, d2 int64
	var z, d3, d4, my, mz, mA, mB, d5, d6, mC, mD, mE, mF, d7, d8, mG int64
	var d9, mH, mI, mJ, mK, mL, mM, mN, ea, mO, mP, mQ, mR, mS, mT, eb int64
	var mU, mV, ec, ed, ee, ef, eg, eh, mW, mX, mY, mZ, m0, m1, m2, m3 int64
	var m4, m5, m6, m7, m8, m9, na, nb, ei, nc, nd, ej, ek, el, em, en int64
	var eo, ne, nf, ng, nh, ni, nj, nk, nl, nm, nn, no, np, ep, nq, nr int64
	var eq, ns, nt, er, es, et, eu, ev, ew, nu, nv, nw, nx, ny, nz, nA int64
	var nB, nC, nD, nE, nF, nG, nH, nI, nJ, nK, nL, ex, ey, nM, nN, nO int64
	var nP, nQ, nR, nS, nT, nU, nV, aC, nW, G, ez, eA, eB, nX, aD, nY int64
	var nZ, n0, n1, n2, n3, eC, eD, eE, eF, W, n4, n5, n6, n7, n8, n9 int64
	var oa, ob, oc, od, eG, eH, oe, of, X, og, oh, oi, oj, ok, Y, eI int64
	var eJ, ol, eK, om, aE, aF, on, oo, op, oq, or, eL, os, ot, ou, eM int64
	var eN, eO, eP, eQ, eR, eS, eT, eU, ov, ow, eV, ox, oy, oz, oA, oB int64
	var oC, oD, oE, oF, oG, oH, eW, eX, aG, aH, oI, oJ, oK, oL, oM, oN int64
	var oO, oP, oQ, oR, oS, oT, eY, eZ, oU, e0, e1, oV, oW, oX, oY, oZ float64
	var o0, o1, o2, o3, e2, o4, o5, o6, o7, e3, o8, o9, pa, pb, pc, pd float64
	var e4, e5, pe, L, pf, pg, e6, e7, N, O, aI, e8, aJ, ph, pi, pj float64
	var e9, pk, pl, pm, fa, fb, pn, fc, po, fd, fe, ff, fg, pp, fh, fi float64
	var P, pq, fj, pr, ps, pt, pu float64
	fk = m.G0
	b = fk - 6784
	m.G0 = b
	if 33030144 <= uint32(b+4720) {
		goto G
	}
	fl = *(*int32)(unsafe.Add(a, _consts[37]))
	if uint32(fl-(b+4720)) < 131073 {
		goto G
	}
	Fn8678(m, b+4720)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
G:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[141]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = c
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
	H = Fn10114(m, l1, 2)
	a = m.M
	fn = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if fn != 0 {
		goto af
	}
	aK = 2
	Fn9120(m, b+4704, aK)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, _consts[36]))
	oO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	Q = aL + base.I32_trunc_sat_f64_u(oO)
	*(*uint8)(unsafe.Add(a, uint32(Q)+16)) = uint8(aK)
	*(*int64)(unsafe.Add(a, uint32(Q)+24)) = 0
	fo = 1
	*(*uint16)(unsafe.Add(a, uint32(Q))) = uint16(fo)
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[156])))
	if aM != 0 {
		goto ag
	}
	fp = Fn10115(m, 645160)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = base.F64_convert_i32_u(fp)
	bD = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = bD
	io = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = iq
	Fn9394(m, b+6768, b+3376, 2398056, b+3360)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
ah:
	ir = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(l3))) = is
af:
	bE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if bE == 0 {
		goto H
	}
	if bE != 7 {
		goto ai
	}
	oP = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(oP) == 0 {
		goto H
	}
ai:
	it = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = iu
	Fn10157(m, b+6768, b+3344, 103960, 4851600)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153]))) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = 37
	d = *(*int32)(unsafe.Add(a, _consts[36]))
	f = d + H
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = base.F64_convert_i32_u(aN)
	aO = d + aN
	bH = int64(*(*uint8)(unsafe.Add(a, uint32(aO)+uint32(_consts[159]))))
	oQ = *(*float64)(unsafe.Add(a, uint32(aO)+uint32(_consts[160])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = oQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154]))) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = bH
	iv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = iv
	Fn10157(m, b+4624, b+3328, 270320, 4851672)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	iw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = iz
	Fn10157(m, b+4592, b+3312, 316048, 4851744)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	iA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = iH
	Fn9876(m, b+4672, b+3296, b+3280, b+3264, b+3248)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	bI = 6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = bI
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = E
	bJ = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = E
	bK = 4680770533023809536
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = E
	Fn9121(m, b+4576, b+3232, b+3216, b+3200)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	oR = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = oR
	bL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*uint8)(unsafe.Add(a, uint32(f)+32)) = uint8(bL)
	if uint32(base.I32_wrap_i64(bL)) < 3 {
		goto aj
	}
	Fn10056(m, H)
	a = m.M
aj:
	iI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = iJ
	Fn10157(m, b+4656, b+3184, 263232, 4851816)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	bM = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = bN
	iK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = iK
	bO = bN & 4294967295
	if bO == 72 {
		goto ak
	}
	iL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = iM
	Fn9115(m, b+6768, b+3168)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = bP
	Fn10116(m, b+3152)
	a = m.M
ak:
	oS = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	aP = base.I32_trunc_sat_f64_u(oS)
	Z = d + aP
	h = 0
al:
	if bO != 72 {
		goto am
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if aQ <= h {
		goto d
	}
	if uint32(aQ) <= uint32(h) {
		goto e
	}
	fy = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if uint32(fy) <= uint32(h) {
		goto e
	}
	fz = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	s = *(*int64)(unsafe.Add(a, uint32(d+fz+h<<3)))
	if s == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(s) {
		goto an
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = s
f:
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = eJ
	ol = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = ol
	if base.I32_wrap_i64(eJ) != 0 {
		goto ao
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = base.F64_convert_i32_u(aP)
	eK = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = eK
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = eK
	om = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = om
	Fn9424(m, b+4560, b+288, h)
	a = m.M
	h8 = m.ExcPending
	if h8 != 0 {
		goto a
	}
ao:
	T = h + 1
g:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = aE
	bx = 0
	by = Fn10106(m, bx, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+by))) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = 72
	fj = base.F64_convert_i32_u(by)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = fj
	on = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = on
	oo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = oo
	Fn10157(m, b+4528, b+272, 128032, 4851888)
	a = m.M
	h9 = m.ExcPending
	if h9 != 0 {
		goto a
	}
	op = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = op
	oq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = oq
	bz = 3
	Fn9120(m, b+4496, bz)
	a = m.M
	pr = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[132])))
	r = d + base.I32_trunc_sat_f64_u(pr)
	*(*float64)(unsafe.Add(a, uint32(r)+32)) = fj
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = 4681739752523694080
	ia = 18627
	*(*uint16)(unsafe.Add(a, uint32(r)+16)) = uint16(ia)
	ps = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[130])))
	*(*float64)(unsafe.Add(a, uint32(r)+40)) = ps
	or = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129])))
	*(*uint8)(unsafe.Add(a, uint32(r)+18)) = uint8(or)
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(bz)
	bA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[161])))
	if bA != 0 {
		goto ap
	}
	ib = Fn10115(m, 645184)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = base.F64_convert_i32_u(ib)
	eL = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = eL
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = eL
	os = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = os
	ot = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ot
	ou = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ou
	Fn9394(m, b+6768, b+256, 2398128, b+240)
	a = m.M
	ic = m.ExcPending
	if ic != 0 {
		goto a
	}
aq:
	eM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = eN
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eN
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = eM
	Fn10157(m, b+6768, b+224, 645224, 4851960)
	a = m.M
	id = m.ExcPending
	if id != 0 {
		goto a
	}
	eO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = eP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = eP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = eO
	ie = Fn10115(m, 645240)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = base.F64_convert_i32_u(ie)
	eQ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = eQ
	eR = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = eR
	eS = 6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = eS
	eT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = eT
	eU = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = eU
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = eR
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = eS
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eT
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = eU
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = eQ
	ov = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ov
	Fn8869(m, b+4464, b+208, b+192, b+176)
	a = m.M
	ig = m.ExcPending
	if ig != 0 {
		goto a
	}
	bB = 2
	Fn9120(m, b+4448, bB)
	a = m.M
	pt = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[138])))
	D = d + base.I32_trunc_sat_f64_u(pt)
	ih = 195
	*(*uint8)(unsafe.Add(a, uint32(D)+16)) = uint8(ih)
	*(*int64)(unsafe.Add(a, uint32(D)+24)) = 4688265903790358528
	pu = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	*(*float64)(unsafe.Add(a, uint32(D)+32)) = pu
	ow = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*uint8)(unsafe.Add(a, uint32(D)+17)) = uint8(ow)
	*(*uint16)(unsafe.Add(a, uint32(D))) = uint16(bB)
	bC = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[162])))
	if bC != 0 {
		goto ar
	}
	ii = Fn10115(m, 645264)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = base.F64_convert_i32_u(ii)
	eV = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = eV
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eV
	ox = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ox
	oy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = oy
	oz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = oz
	Fn9394(m, b+6768, b+160, 2398200, b+144)
	a = m.M
	ij = m.ExcPending
	if ij != 0 {
		goto a
	}
as:
	oA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = oA
	oB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = oB
	oC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = oC
	oD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = oD
	oE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = oE
	oF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = oF
	oG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = oG
	oH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = oH
	Fn9876(m, b+6768, b+128, b+112, b+96, b+80)
	a = m.M
	ik = m.ExcPending
	if ik != 0 {
		goto a
	}
	eW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = eX
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eW
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eX
	Fn10157(m, b+6768, b+64, 435776, 4852032)
	a = m.M
	il = m.ExcPending
	if il != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aG
	oI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = oI
	oJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = oJ
	oK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = oK
	oL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = oL
	oM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = oM
	oN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b))) = oN
	Fn9876(m, b+6768, b+48, b+32, b+16, b)
	a = m.M
	im = m.ExcPending
	if im == 0 {
		h = T
		goto al
	}
a:
	return
ag:
	*(*uint16)(unsafe.Add(a, uint32(Q)+6)) = uint16(aM)
	goto ah
H:
	Fn10017(m, 42, 96968)
	a = m.M
	in = m.ExcPending
	if in != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	eI = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = eI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = eI
	goto f
d:
	iT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	if iT != 0 {
		goto at
	}
	oU = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	if base.I32_trunc_sat_f64_u(oU) == 0 {
		goto au
	}
at:
	Fn10117(m)
	a = m.M
	iU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = iV
	Fn9116(m, b+6768, b+3104)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
au:
	bT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
	if 1 < uint64(bT+-1) {
		goto av
	}
	e0 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	e1 = float64(0)
	if base.F64_gt(e0, e1)|base.F64_lt(e0, e1) == 1 {
		goto I
	}
J:
	fM = Fn10115(m, 645416)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = base.F64_convert_i32_u(fM)
	b0 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = b0
	b1 = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = b1
	b2 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = b2
	b3 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = b3
	b4 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = b0
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = i5
	Fn8869(m, b+6768, b+2992, b+2976, b+2960)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = i7
	aT = 2
	Fn9120(m, b+6768, aT)
	a = m.M
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = i9
	oX = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	B = d + base.I32_trunc_sat_f64_u(oX)
	fO = 195
	*(*uint8)(unsafe.Add(a, uint32(B)+16)) = uint8(fO)
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = 4693790881000456192
	oY = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*float64)(unsafe.Add(a, uint32(B)+32)) = oY
	ja = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	*(*uint8)(unsafe.Add(a, uint32(B)+17)) = uint8(ja)
	*(*uint16)(unsafe.Add(a, uint32(B))) = uint16(aT)
	aU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[163])))
	if aU != 0 {
		goto aw
	}
	fP = Fn10115(m, 645440)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+4016)) = base.F64_convert_i32_u(fP)
	b5 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = b5
	jb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = jd
	Fn9394(m, b+6768, b+2944, 2398344, b+2928)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
h:
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140]))) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139]))) = b6
	je = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = je
	jf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = jf
	Fn10157(m, b+6768, b+2912, 621496, 4852104)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = b8
	fS = Fn10129(m, b+2896, 637464, 9)
	a = m.M
	if fS == 0 {
		goto ax
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = 37
	aV = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = base.F64_convert_i32_u(aV)
	aW = d + aV
	ca = int64(*(*uint8)(unsafe.Add(a, uint32(aW)+1120)))
	oZ = *(*float64)(unsafe.Add(a, uint32(aW)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = oZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = ca
	jg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = jg
	Fn10157(m, b+6768, b+2880, 487464, 4852176)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = cb
	jh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = ji
	Fn10157(m, b+6768, b+2864, 135176, 4852248)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	cd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = cd
	jj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = jj
	if base.I32_wrap_i64(cd) != 72 {
		goto ay
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = 1
	o0 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	fV = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(o0))))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = base.F64_convert_i32_u(fV)
az:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = 4611686018427387904
	ce = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = ce
	jo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127])))
	if jo != ce {
		goto aA
	}
	o1 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[128])))
	aX = base.F64_le(o1, float64(2))
aB:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = base.F64_convert_i32_u(aX)
	ab = Fn10106(m, 0, 2)
	a = m.M
	jt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = ju
	Fn10157(m, b+6768, b+2800, 128032, 4852320)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = cf
	aY = 3
	Fn9120(m, b+6768, aY)
	a = m.M
	jv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = jv
	jw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = jw
	o2 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	j = d + base.I32_trunc_sat_f64_u(o2)
	f0 = 195
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(f0)
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 4688354277037441024
	o3 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	*(*float64)(unsafe.Add(a, uint32(j)+32)) = o3
	jx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133])))
	*(*uint8)(unsafe.Add(a, uint32(j)+17)) = uint8(jx)
	f1 = 7
	*(*uint8)(unsafe.Add(a, uint32(j)+18)) = uint8(f1)
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = 0
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(aY)
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[164])))
	if aZ != 0 {
		goto aC
	}
	f2 = Fn10115(m, 645568)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+4000)) = base.F64_convert_i32_u(f2)
	ch = 72
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = ch
	jy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = jy
	jz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = jA
	Fn9394(m, b+6768, b+2784, 2398416, b+2768)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
aD:
	jB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = jC
	Fn10112(m, ab, 0, b+2752)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+ab))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = 72
	e2 = base.F64_convert_i32_u(ab)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[138]))) = e2
	a0 = 4
	Fn9120(m, b+4416, a0)
	a = m.M
	o4 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	l = d + base.I32_trunc_sat_f64_u(o4)
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 122161091
	ci = 0
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = ci
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = 4693791774353653760
	*(*float64)(unsafe.Add(a, uint32(l)+40)) = e2
	*(*int64)(unsafe.Add(a, uint32(l)+48)) = ci
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(a0)
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[165])))
	if a1 != 0 {
		goto aE
	}
	f4 = Fn10115(m, 645608)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3984)) = base.F64_convert_i32_u(f4)
	cj = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = cj
	jD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = jD
	jE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = jF
	Fn9394(m, b+6768, b+2736, 2398488, b+2720)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
aF:
	jG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = jG
	jH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = jH
	jI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = jK
	jL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = jN
	Fn9876(m, b+6768, b+2704, b+2688, b+2672, b+2656)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	jO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = jP
	Fn10157(m, b+4640, b+2640, 135176, 4852392)
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	am = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = am
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = am
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	ac = base.I32_wrap_i64(jQ)
	if uint32(ac+-80) < 12 {
		U = am
		goto i
	}
	if ac == 72 {
		U = 0
		goto i
	}
	if ac == 195 {
		U = 0
		goto i
	}
	jR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = jR
	jS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = jS
	Fn9115(m, b+6768, b+2624)
	a = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = ck
	Fn10116(m, b+2608)
	a = m.M
	o5 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	a2 = base.I32_trunc_sat_f64_u(o5)
	an = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	cm = an & 4294967295
	if cm != 0 {
		goto K
	}
	if a2 != 0 {
		goto K
	}
	U = an
i:
	cn = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = cn
	co = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = co
	jT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = jT
	jU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = jU
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = co
	Fn9878(m, b+6768, b+2560, b+2544)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144]))) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = cp
	cr = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = cr
	cs = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = cs
	jV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = jV
	jW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = jW
	Fn9878(m, b+6768, b+2528, b+2512)
	a = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	jX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = jX
	jY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = jY
	a3 = 0
	cv = U
aG:
	cw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	o6 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	if cv != 0 {
		goto aH
	}
	if a3 == 0 {
		goto aI
	}
aH:
	Fn10117(m)
	a = m.M
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = j5
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = j6
	Fn9116(m, b+6768, b+2496)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
aI:
	cx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	if cx == 0 {
		goto L
	}
	if cx != 7 {
		goto aJ
	}
	o7 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	if base.I32_trunc_sat_f64_u(o7) == 0 {
		goto L
	}
aJ:
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = j7
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = j8
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = j9
	ka = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = kb
	kc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = kc
	Fn6026(m, b+6768, b+2480, b+2464, b+2448)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
L:
	if cw == 0 {
		goto b
	}
	if cw != 7 {
		goto aK
	}
	if base.I32_trunc_sat_f64_u(o6) == 0 {
		goto b
	}
aK:
	kd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = kd
	ke = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = ke
	Fn10157(m, b+6768, b+2432, 139696, 4852824)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = cy
	gg = Fn10129(m, b+2416, 102208, 10)
	a = m.M
	if gg != 0 {
		ad = b + 4592
		goto aL
	}
	kf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = kf
	kg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = kg
	Fn10157(m, b+6768, b+2400, 594416, 4852896)
	a = m.M
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	kh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = kh
	ki = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = ki
	ad = b + 4608
aL:
	cA = *(*int64)(unsafe.Add(a, uint32(ad)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(ad)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = cA
	a4 = 0
	a5 = Fn10106(m, a4, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+a5))) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = 72
	e3 = base.F64_convert_i32_u(a5)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = e3
	kj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = kj
	kk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = kk
	Fn10157(m, b+6768, b+2384, 128032, 4852968)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = cC
	a6 = 3
	Fn9120(m, b+6768, a6)
	a = m.M
	kl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = kl
	km = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = km
	o8 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	n = d + base.I32_trunc_sat_f64_u(o8)
	*(*float64)(unsafe.Add(a, uint32(n)+32)) = e3
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = 4681739752523694080
	gj = 18627
	*(*uint16)(unsafe.Add(a, uint32(n)+16)) = uint16(gj)
	o9 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*float64)(unsafe.Add(a, uint32(n)+40)) = o9
	kn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	*(*uint8)(unsafe.Add(a, uint32(n)+18)) = uint8(kn)
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(a6)
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[166])))
	if a7 != 0 {
		goto aM
	}
	gk = Fn10115(m, 645696)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3936)) = base.F64_convert_i32_u(gk)
	cE = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = cE
	ko = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = ko
	kp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = kp
	kq = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = kq
	Fn9394(m, b+6768, b+2368, 2398632, b+2352)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
aN:
	cF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = cF
	Fn10157(m, b+6768, b+2336, 645224, 4853040)
	a = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	cH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = cH
	gn = Fn10115(m, 645736)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = base.F64_convert_i32_u(gn)
	cJ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = cJ
	cK = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = cK
	cL = 6
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = cL
	cM = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = cM
	cN = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = cJ
	kr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = kr
	Fn8869(m, b+6768, b+2320, b+2304, b+2288)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	ks = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = ks
	kt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = kt
	a8 = 2
	Fn9120(m, b+4512, a8)
	a = m.M
	pa = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[130])))
	C = d + base.I32_trunc_sat_f64_u(pa)
	gq = 195
	*(*uint8)(unsafe.Add(a, uint32(C)+16)) = uint8(gq)
	*(*int64)(unsafe.Add(a, uint32(C)+24)) = 4693790262525165568
	pb = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[128])))
	*(*float64)(unsafe.Add(a, uint32(C)+32)) = pb
	ku = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127])))
	*(*uint8)(unsafe.Add(a, uint32(C)+17)) = uint8(ku)
	*(*uint16)(unsafe.Add(a, uint32(C))) = uint16(a8)
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[167])))
	if a9 != 0 {
		goto aO
	}
	gr = Fn10115(m, 645760)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3888)) = base.F64_convert_i32_u(gr)
	cO = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = cO
	kv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = kv
	kw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = kw
	kx = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = kx
	Fn9394(m, b+6768, b+2272, 2398704, b+2256)
	a = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
aP:
	ky = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = kz
	kA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = kA
	kB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = kB
	kC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = kC
	kD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = kD
	kE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = kE
	kF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = kF
	Fn9876(m, b+6768, b+2240, b+2224, b+2208, b+2192)
	a = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	cP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = cQ
	Fn10157(m, b+6768, b+2176, 435776, 4853112)
	a = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = ao
	kG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = kG
	kH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = kH
	kI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = kI
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = kJ
	kK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = kK
	kL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = kL
	Fn9876(m, b+6768, b+2160, b+2144, b+2128, b+2112)
	a = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
b:
	c1 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = c1
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = F
	c2 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = F
	c3 = 4680770533023809536
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = F
	Fn9121(m, b+4368, b+2000, b+1984, b+1968)
	a = m.M
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	pe = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = pe
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(c4)
	if uint32(base.I32_wrap_i64(c4)) < 3 {
		goto aQ
	}
	Fn10056(m, H)
	a = m.M
aQ:
	k5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = k5
	k6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = k6
	Fn10157(m, b+6768, b+1952, 127048, 4853400)
	a = m.M
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = c5
	Fn10157(m, b+6768, b+1936, 622488, 4853472)
	a = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = c7
	k7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = k7
	k8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = k8
	Fn6027(m, b+6768, H, b+1920, b+1904)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	gM = *(*int32)(unsafe.Add(a, uint32(f)))
	k9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = k9
	la = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = la
	Fn6028(m, b+6768, gM, b+1888)
	a = m.M
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = 37
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	L = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	bf = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = base.F64_convert_i32_u(bf)
	bg = d + bf
	da = int64(*(*uint8)(unsafe.Add(a, uint32(bg)+uint32(_consts[168]))))
	pf = *(*float64)(unsafe.Add(a, uint32(bg)+uint32(_consts[169])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = pf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = da
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = da
	lb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = lb
	J = b + 3792
	S = b + 1872
	gO = m.G0
	g = gO - 48
	m.G0 = g
	bh = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if bh == 6 {
		goto aR
	}
	if bh != 33 {
		goto aS
	}
	lc = *(*int64)(unsafe.Add(a, uint32(S)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = lc
	ld = *(*int64)(unsafe.Add(a, uint32(S)))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = ld
	Fn8721(m, g+32, g+16)
	a = m.M
	le = *(*int64)(unsafe.Add(a, uint32(g)+40))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = le
	lf = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(g))) = lf
	Fn8779(m, J, g)
	a = m.M
M:
	m.G0 = g + 48
	db = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	if 1 < uint64(db+-1) {
		goto aT
	}
	e6 = *(*float64)(unsafe.Add(a, uint32(b)+3792))
	e7 = float64(0)
	if base.F64_gt(e6, e7)|base.F64_lt(e6, e7) == 1 {
		goto N
	}
O:
	Fn10017(m, 42, 243456)
	a = m.M
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
am:
	iN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = iO
	Fn9207(m, b+6768, b+3136)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	iP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = iQ
	oT = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	aa = d + base.I32_trunc_sat_f64_u(oT)
	fB = *(*int32)(unsafe.Add(a, uint32(aa)))
	if uint32(fB) < 3 {
		goto j
	}
	fC = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if uint32(fC) <= 2 {
		goto j
	}
	fD = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	t = *(*int64)(unsafe.Add(a, uint32(d+fD)+16))
	if t == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(t) {
		goto aU
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = t
k:
	bS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	if 1 < uint64(bS+-1) {
		goto aV
	}
	eY = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	eZ = float64(0)
	if base.F64_gt(eY, eZ)|base.F64_lt(eY, eZ) != 1 {
		T = h
		goto g
	}
	goto d
an:
	if s&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(s)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = int64(uint64(s)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto f
j:
	bR = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bR
	goto k
aU:
	if t&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = int64(uint64(t)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto k
aV:
	if bS == 0 {
		T = h
		goto g
	}
	iR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = iS
	fE = Fn10003(m, b+3120)
	a = m.M
	if fE == 0 {
		T = h
		goto g
	}
	goto d
I:
	fH = Fn10115(m, 645312)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = base.F64_convert_i32_u(fH)
	bU = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = bU
	bV = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = bV
	bW = 6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = bW
	bX = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = bX
	bY = 7
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = bU
	iY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = iY
	Fn8869(m, b+6768, b+3072, b+3056, b+3040)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = i0
	aR = 2
	Fn9120(m, b+4608, aR)
	a = m.M
	oV = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	A = d + base.I32_trunc_sat_f64_u(oV)
	fJ = 195
	*(*uint8)(unsafe.Add(a, uint32(A)+16)) = uint8(fJ)
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = 4693790262525165568
	oW = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*float64)(unsafe.Add(a, uint32(A)+32)) = oW
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	*(*uint8)(unsafe.Add(a, uint32(A)+17)) = uint8(i1)
	*(*uint16)(unsafe.Add(a, uint32(A))) = uint16(aR)
	aS = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[170])))
	if aS != 0 {
		goto aW
	}
	fK = Fn10115(m, 645336)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+4064)) = base.F64_convert_i32_u(fK)
	bZ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = bZ
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = i4
	Fn9394(m, b+6768, b+3024, 2398272, b+3008)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	goto h
av:
	if bT == 0 {
		goto J
	}
	iW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = iX
	fG = Fn10003(m, b+3088)
	a = m.M
	if fG == 0 {
		goto J
	}
	goto I
aW:
	*(*uint16)(unsafe.Add(a, uint32(A)+6)) = uint16(aS)
	goto h
aw:
	*(*uint16)(unsafe.Add(a, uint32(B)+6)) = uint16(aU)
	goto h
ax:
	kM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = kM
	kN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = kN
	Fn10157(m, b+6768, b+2096, 135176, 4853184)
	a = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = aq
	cR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = cR
	cS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = cR
	ba = 0
	cT = aq & 4294967295
	if cT == 72 {
		ae = ba
		goto aX
	}
	kO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = kO
	kP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = kP
	Fn9115(m, b+6768, b+2080)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	cU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = cU
	Fn10116(m, b+2064)
	a = m.M
	pc = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	ae = base.I32_trunc_sat_f64_u(pc)
aX:
	af = d + ae
	pd = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	bb = base.I32_trunc_sat_f64_u(pd)
	ag = d + bb
	i = ba
aY:
	if cT != 72 {
		goto aZ
	}
	bc = *(*int32)(unsafe.Add(a, uint32(ag)))
	if bc <= i {
		goto l
	}
	if uint32(bc) <= uint32(i) {
		goto m
	}
	gy = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	if uint32(gy) <= uint32(i) {
		goto m
	}
	gz = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	u = *(*int64)(unsafe.Add(a, uint32(d+gz+i<<3)))
	if u == 0 {
		goto m
	}
	if 18444492273895866367 < uint64(u) {
		goto a0
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = u
n:
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = cZ
	kX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = kX
	if base.I32_wrap_i64(cZ) != 0 {
		goto a1
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3872)) = base.F64_convert_i32_u(bb)
	c0 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c0
	kY = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = kY
	Fn9424(m, b+6768, b+352, i)
	a = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	kZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = kZ
	k0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = k0
a1:
	I = b + 4528
	R = i + 1
o:
	ar = *(*int64)(unsafe.Add(a, uint32(I)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = ar
	as = *(*int64)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = as
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = as
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ar
	k1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = k1
	k2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = k2
	k3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = k3
	k4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = k4
	Fn6026(m, b+6768, b+336, b+320, b+304)
	a = m.M
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	i = R
	goto aY
ay:
	jk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = jl
	Fn9872(m, b+6768, b+2848)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	jm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = jn
	goto az
aA:
	jp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = jp
	jq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = jr
	js = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = js
	fX = Fn10149(m, b+2832, b+2816)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	aX = base.B2i32(fX < 1)
	goto aB
aC:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(aZ)
	goto aD
aE:
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(a1)
	goto aF
K:
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = jZ
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = j0
	Fn9207(m, b+6768, b+2592)
	a = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144]))) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = ct
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = j1
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = j2
	Fn9207(m, b+6768, b+2576)
	a = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = j3
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = j4
	a3 = base.B2i32(cm == 0) | base.B2i32(a2 != 0)
	cv = an
	goto aG
aM:
	*(*uint16)(unsafe.Add(a, uint32(n)+6)) = uint16(a7)
	goto aN
aO:
	*(*uint16)(unsafe.Add(a, uint32(C)+6)) = uint16(a9)
	goto aP
m:
	cY = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = cY
	goto n
l:
	kU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	if kU != 0 {
		goto a2
	}
	if ae == 0 {
		goto b
	}
a2:
	Fn10117(m)
	a = m.M
	kV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = kV
	kW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = kW
	Fn9116(m, b+6768, b+2016)
	a = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	goto b
aZ:
	kQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = kQ
	kR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = kR
	Fn9207(m, b+4480, b+2048)
	a = m.M
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	gB = *(*int32)(unsafe.Add(a, uint32(af)))
	if uint32(gB) < 3 {
		goto p
	}
	gC = *(*int32)(unsafe.Add(a, uint32(af)+8))
	if uint32(gC) <= 2 {
		goto p
	}
	gD = *(*int32)(unsafe.Add(a, uint32(af)+4))
	v = *(*int64)(unsafe.Add(a, uint32(d+gD)+16))
	if v == 0 {
		goto p
	}
	if 18444492273895866367 < uint64(v) {
		goto a3
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = v
q:
	cX = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	if 1 < uint64(cX+-1) {
		goto a4
	}
	e4 = *(*float64)(unsafe.Add(a, uint32(b)+3856))
	e5 = float64(0)
	if base.F64_gt(e4, e5)|base.F64_lt(e4, e5) != 1 {
		I = b + 4480
		R = i
		goto o
	}
	goto l
a0:
	if u&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(u)), float64(2.251799813685248e+15))
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = int64(uint64(u)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = base.F64_convert_i32_u(base.I32_wrap_i64(u))
	goto n
p:
	cW = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = cW
	goto q
a3:
	if v&4398046511104 != 0 {
		bd = b + 3856
		*(*int64)(unsafe.Add(a, uint32(bd)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bd))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(v)), float64(2.251799813685248e+15))
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = int64(uint64(v)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3856)) = base.F64_convert_i32_u(base.I32_wrap_i64(v))
	goto q
a4:
	be = b + 4480
	if cX == 0 {
		I = be
		R = i
		goto o
	}
	kS = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = kS
	kT = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = kT
	gE = Fn10003(m, b+2032)
	a = m.M
	if gE == 0 {
		I = be
		R = i
		goto o
	}
	goto l
aR:
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = 2
	gP = *(*int32)(unsafe.Add(a, _consts[36]))
	pg = *(*float64)(unsafe.Add(a, uint32(S)))
	gQ = *(*int32)(unsafe.Add(a, uint32(gP+base.I32_trunc_sat_f64_u(pg))))
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(gQ)+uint32(_consts[63]))))
	*(*float64)(unsafe.Add(a, uint32(J))) = base.F64_convert_i32_u(int32(uint32(gR)>>4) & 1)
	goto M
aS:
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(J))) = 0
	goto M
N:
	bi = b + 6768
	Fn9120(m, bi, 4)
	a = m.M
	li = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = li
	lj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = lj
	lk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = lk
	ll = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = ll
	Fn10157(m, bi, b+1840, 376, 4855416)
	a = m.M
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	dc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = dd
	lm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = lm
	ln = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = ln
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = dc
	Fn9306(m, b+6768, b+1824, b+1808)
	a = m.M
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	N = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	de = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
	df = de + -1
	if 3 < uint64(df) {
		goto r
	}
	switch base.I32_wrap_i64(df) {
	default:
	case 1, 2:
		goto r
	case 3:
		goto a5
	}
	dg = base.I64_reinterpret_f64(N)
	if 18444492273895866367 < uint64(dg) {
		goto a6
	}
	dh = dg
a7:
	at = dh
P:
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = at
	O = *(*float64)(unsafe.Add(a, uint32(l2)))
	di = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dj = di + -1
	if 3 < uint64(dj) {
		goto s
	}
	switch base.I32_wrap_i64(dj) {
	default:
	case 1, 2:
		goto s
	case 3:
		goto a8
	}
	dk = base.I64_reinterpret_f64(O)
	if 18444492273895866367 < uint64(dk) {
		goto a9
	}
	dl = dk
ba:
	au = dl
Q:
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = au
	dm = c9 + -1
	if 3 < uint64(dm) {
		goto t
	}
	switch base.I32_wrap_i64(dm) {
	default:
	case 1, 2:
		goto t
	case 3:
		goto bb
	}
	dn = base.I64_reinterpret_f64(L)
	if 18444492273895866367 < uint64(dn) {
		goto bc
	}
	do = dn
bd:
	av = do
R:
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = av
	dp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = dq
	lr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = lr
	ls = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = ls
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = dq
	Fn9895(m, b+4352, b+1792, b+1776, b+1760, 3, b+3768)
	a = m.M
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	gW = *(*int32)(unsafe.Add(a, _consts[171]))
	aI = float64(0)
S:
	lt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = lt
	lu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = lu
	Fn8760(m, b+3752, b+1744)
	a = m.M
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	e8 = *(*float64)(unsafe.Add(a, uint32(b)+3752))
	dr = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	if dr != 1 {
		goto be
	}
	if base.F64_ne(e8, float64(0)) != 0 {
		goto u
	}
bf:
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = Y
	h5 = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = Y
	Fn5611(m, l0, h5, b+368)
	a = m.M
	h6 = m.ExcPending
	if h6 != 0 {
		goto a
	}
	m.G0 = b + 6784
	return
aT:
	if db == 0 {
		goto O
	}
	lg = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = lg
	lh = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = lh
	gS = Fn10003(m, b+1856)
	a = m.M
	if gS == 0 {
		goto O
	}
	goto N
r:
	at = de<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(N)) | -2251799813685248
	goto P
a5:
	if base.F64_ge(N, float64(0)) == 0 {
		goto bg
	}
	if base.F64_lt(N, float64(4.294967296e+09)) != 0 {
		goto r
	}
bg:
	lo = Fn9997(m, N)
	a = m.M
	at = lo
	goto P
a6:
	dh = 9221120237041090560
	goto a7
s:
	au = di<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(O)) | -2251799813685248
	goto Q
a8:
	if base.F64_ge(O, float64(0)) == 0 {
		goto bh
	}
	if base.F64_lt(O, float64(4.294967296e+09)) != 0 {
		goto s
	}
bh:
	lp = Fn9997(m, O)
	a = m.M
	au = lp
	goto Q
a9:
	dl = 9221120237041090560
	goto ba
t:
	av = c9<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(L)) | -2251799813685248
	goto R
bb:
	if base.F64_ge(L, float64(0)) == 0 {
		goto bi
	}
	if base.F64_lt(L, float64(4.294967296e+09)) != 0 {
		goto t
	}
bi:
	lq = Fn9997(m, L)
	a = m.M
	av = lq
	goto R
bc:
	do = 9221120237041090560
	goto bd
u:
	aJ = base.F64_add(aI, float64(1))
	if base.F64_gt(aJ, float64(100)) == 0 {
		goto bj
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = 37
	bj = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = base.F64_convert_i32_u(bj)
	bk = d + bj
	ds = int64(*(*uint8)(unsafe.Add(a, uint32(bk)+1120)))
	ph = *(*float64)(unsafe.Add(a, uint32(bk)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = ph
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = ds
	lv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = lv
	Fn10157(m, b+6768, b+1728, 487464, 4855488)
	a = m.M
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	dt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = du
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = du
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = dt
	ah = Fn10106(m, 0, 2)
	a = m.M
	lw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = lw
	lx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = lx
	Fn10157(m, b+6768, b+1712, 128032, 4855560)
	a = m.M
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	dv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = dv
	bl = 3
	Fn9120(m, b+6768, bl)
	a = m.M
	ly = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = ly
	lz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = lz
	pi = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[128])))
	k = d + base.I32_trunc_sat_f64_u(pi)
	g0 = 195
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(g0)
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = 4688354277037441024
	pj = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*float64)(unsafe.Add(a, uint32(k)+32)) = pj
	lA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*uint8)(unsafe.Add(a, uint32(k)+17)) = uint8(lA)
	g1 = 7
	*(*uint8)(unsafe.Add(a, uint32(k)+18)) = uint8(g1)
	*(*int64)(unsafe.Add(a, uint32(k)+40)) = 0
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(bl)
	bm = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[172])))
	if bm != 0 {
		goto bk
	}
	g2 = Fn10115(m, 645920)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3736)) = base.F64_convert_i32_u(g2)
	dx = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = dx
	lB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = lB
	lC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = lC
	lD = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = lD
	Fn9394(m, b+6768, b+1696, 2398776, b+1680)
	a = m.M
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
bl:
	lE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = lE
	lF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = lF
	Fn10112(m, ah, 0, b+1664)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+ah))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = 72
	e9 = base.F64_convert_i32_u(ah)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = e9
	bn = 3
	Fn9120(m, b+6768, bn)
	a = m.M
	lG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = lG
	lH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = lH
	pk = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[132])))
	o = d + base.I32_trunc_sat_f64_u(pk)
	g4 = 195
	*(*uint8)(unsafe.Add(a, uint32(o)+16)) = uint8(g4)
	g5 = 18627
	*(*uint16)(unsafe.Add(a, uint32(o)+17)) = uint16(g5)
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = 4693794523132723200
	*(*int64)(unsafe.Add(a, uint32(o)+32)) = 4693795072888537088
	*(*float64)(unsafe.Add(a, uint32(o)+40)) = e9
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(bn)
	bo = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[173])))
	if bo != 0 {
		goto bm
	}
	g6 = Fn10115(m, 645960)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3720)) = base.F64_convert_i32_u(g6)
	dy = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = dy
	lI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = lI
	lJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = lJ
	lK = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = lK
	Fn9394(m, b+6768, b+1648, 2398848, b+1632)
	a = m.M
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
bn:
	dz = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = dz
	dA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = dA
	lL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = lL
	lM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = lM
	lN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = lN
	lO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = lO
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = dz
	lP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = lP
	lQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = lQ
	Fn9876(m, b+6768, b+1616, b+1600, b+1584, b+1568)
	a = m.M
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
bj:
	lR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = lR
	lS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = lS
	Fn10157(m, b+6768, b+1552, 127048, 4855632)
	a = m.M
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	dB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = dB
	Fn10157(m, b+6768, b+1536, 622128, 4855704)
	a = m.M
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = aw
	dD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = dD
	dE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = dD
	dF = aw & 4294967295
	if dF == 72 {
		goto bo
	}
	lT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = lT
	lU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = lU
	Fn9115(m, b+6768, b+1520)
	a = m.M
	hb = m.ExcPending
	if hb != 0 {
		goto a
	}
	dG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = dG
	Fn10116(m, b+1504)
	a = m.M
bo:
	pl = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	bp = base.I32_trunc_sat_f64_u(pl)
	ai = d + bp
	e = 0
c:
	if dF != 72 {
		goto bp
	}
	bq = *(*int32)(unsafe.Add(a, uint32(ai)))
	if bq <= e {
		goto v
	}
	if uint32(bq) <= uint32(e) {
		goto w
	}
	hc = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	if uint32(hc) <= uint32(e) {
		goto w
	}
	hd = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	w = *(*int64)(unsafe.Add(a, uint32(d+hd+e<<3)))
	if w == 0 {
		goto w
	}
	if 18444492273895866367 < uint64(w) {
		goto bq
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = w
x:
	dL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = dL
	l8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = l8
	if base.I32_wrap_i64(dL) != 0 {
		goto br
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3688)) = base.F64_convert_i32_u(bp)
	dM = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = dM
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = dM
	l9 = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = l9
	Fn9424(m, b+6768, b+1440, e)
	a = m.M
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	ma = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = ma
	mb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = mb
br:
	K = b + 4528
	p = e + 1
y:
	dN = *(*int64)(unsafe.Add(a, uint32(K)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = dN
	ax = *(*int64)(unsafe.Add(a, uint32(K)+8))
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = ax
	fc = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	q = base.I32_wrap_i64(ax)
	if uint32(q+-80) < 12 {
		aA = ay
		goto T
	}
	dO = 0
	if q == 72 {
		V = dO
		goto U
	}
	if q == 195 {
		V = dO
		goto U
	}
	mc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = mc
	md = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = md
	Fn9115(m, b+6768, b+1424)
	a = m.M
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	dP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = dQ
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = dQ
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = dP
	Fn10116(m, b+1408)
	a = m.M
	po = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[128])))
	bt = base.I32_trunc_sat_f64_u(po)
	az = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127])))
	dR = az & 4294967295
	if dR != 0 {
		goto V
	}
	if bt != 0 {
		goto V
	}
	V = az
U:
	if q != 72 {
		aA = V
		goto T
	}
	bu = base.I32_trunc_sat_f64_u(fc)
	ak = d + bu
	hm = *(*int32)(unsafe.Add(a, uint32(ak)))
	if hm == 0 {
		goto z
	}
	hn = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	if hn == 0 {
		goto z
	}
	ho = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	y = *(*int64)(unsafe.Add(a, uint32(d+ho)))
	if y == 0 {
		goto z
	}
	if 18444492273895866367 < uint64(y) {
		goto bs
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = y
A:
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = dZ
	ms = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = ms
	if base.I32_wrap_i64(dZ) != 0 {
		goto bt
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3656)) = base.F64_convert_i32_u(bu)
	d0 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = d0
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = d0
	mt = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = mt
	Fn9424(m, b+6768, b+1392, 0)
	a = m.M
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	mu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = mu
	mv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = mv
bt:
	mw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = mw
	mx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = mx
	aB = V
W:
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = d2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = d2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = d1
	if q != 72 {
		goto bu
	}
	bv = base.I32_trunc_sat_f64_u(fc)
	al = d + bv
	hu = *(*int32)(unsafe.Add(a, uint32(al)))
	if uint32(hu) < 2 {
		goto B
	}
	hv = *(*int32)(unsafe.Add(a, uint32(al)+8))
	if uint32(hv) <= 1 {
		goto B
	}
	hw = *(*int32)(unsafe.Add(a, uint32(al)+4))
	z = *(*int64)(unsafe.Add(a, uint32(d+hw)+8))
	if z == 0 {
		goto B
	}
	if 18444492273895866367 < uint64(z) {
		goto bv
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = z
C:
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = d8
	mG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = mG
	if base.I32_wrap_i64(d8) != 0 {
		goto bw
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3608)) = base.F64_convert_i32_u(bv)
	d9 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = d9
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = d9
	mH = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = mH
	Fn9424(m, b+6768, b+1216, 1)
	a = m.M
	hz = m.ExcPending
	if hz != 0 {
		goto a
	}
	mI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = mI
	mJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = mJ
bw:
	mK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = mK
	mL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = mL
X:
	mM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = mM
	mN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = mN
	bw = 0
	ea = aB
bx:
	mO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = mO
	mP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = mP
	if ea != 0 {
		goto by
	}
	if bw == 0 {
		goto bz
	}
by:
	Fn10117(m)
	a = m.M
	mQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = mQ
	mR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = mR
	Fn9116(m, b+6768, b+1200)
	a = m.M
	hA = m.ExcPending
	if hA != 0 {
		goto a
	}
bz:
	mS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = mS
	mT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = mT
	Fn8778(m, b+3560, b+1184)
	a = m.M
	eb = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	if 1 < uint64(eb+-1) {
		goto bA
	}
	fd = *(*float64)(unsafe.Add(a, uint32(b)+3560))
	fe = float64(0)
	if base.F64_gt(fd, fe)|base.F64_lt(fd, fe) == 1 {
		goto Y
	}
Z:
	m2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = m2
	m3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = m3
	m4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = m4
	m5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = m5
	Fn8757(m, b+6768, b+1072, b+1056)
	a = m.M
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
	m6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = m6
	m7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = m7
bB:
	m8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = m8
	m9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = m9
	na = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = na
	nb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = nb
	Fn8778(m, b+3528, b+1040)
	a = m.M
	ei = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	if 1 < uint64(ei+-1) {
		goto bC
	}
	ff = *(*float64)(unsafe.Add(a, uint32(b)+3528))
	fg = float64(0)
	if base.F64_gt(ff, fg)|base.F64_lt(ff, fg) == 1 {
		goto aa
	}
ab:
	nk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = nk
	nl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = nl
	nm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = nm
	nn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = nn
	Fn8754(m, b+6768, b+928, b+912)
	a = m.M
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	no = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = no
	np = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = np
bD:
	ep = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	if ep == 0 {
		e = p
		goto c
	}
	if ep != 7 {
		goto bE
	}
	pp = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	if base.I32_trunc_sat_f64_u(pp) == 0 {
		e = p
		goto c
	}
bE:
	nq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = nq
	nr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = nr
	Fn8778(m, b+3496, b+896)
	a = m.M
	eq = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	if 1 < uint64(eq+-1) {
		goto bF
	}
	fh = *(*float64)(unsafe.Add(a, uint32(b)+3496))
	fi = float64(0)
	if base.F64_gt(fh, fi)|base.F64_lt(fh, fi) == 1 {
		goto ac
	}
ad:
	nC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = nC
	nD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = nD
	nE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = nE
	nF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = nF
	nG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = nG
	nH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = nH
	Fn8759(m, b+6768, b+768, b+752, b+736)
	a = m.M
	hM = m.ExcPending
	if hM != 0 {
		goto a
	}
	nI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = nI
	nJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = nJ
bG:
	nK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = nK
	nL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = nL
	Fn10157(m, b+6768, b+720, 216864, 4855776)
	a = m.M
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	ex = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = ey
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ey
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ex
	nM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = nM
	nN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = nN
	Fn9881(m, b+4288, b+704, b+688)
	a = m.M
	hO = m.ExcPending
	if hO != 0 {
		goto a
	}
	hP = *(*int32)(unsafe.Add(a, uint32(f)))
	nO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = nO
	nP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = nP
	nQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = nQ
	nR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = nR
	nS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = nS
	nT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = nT
	Fn6029(m, b+6768, hP, b+672, b+656, b+640)
	a = m.M
	hQ = m.ExcPending
	if hQ != 0 {
		goto a
	}
	nU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = nU
	nV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = nV
	Fn10157(m, b+6768, b+624, 622144, 4920504)
	a = m.M
	hR = m.ExcPending
	if hR != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = aC
	nW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = nW
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = G
	hS = *(*int32)(unsafe.Add(a, uint32(f)))
	P = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	ez = aC + -1
	if 3 < uint64(ez) {
		goto D
	}
	switch base.I32_wrap_i64(ez) {
	default:
	case 1, 2:
		goto D
	case 3:
		goto bH
	}
	eA = base.I64_reinterpret_f64(P)
	if 18444492273895866367 < uint64(eA) {
		goto bI
	}
	eB = eA
bJ:
	aD = eB
ae:
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = aD
	nY = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = nY
	nZ = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = nZ
	n0 = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = n0
	n1 = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = n1
	n2 = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = n2
	n3 = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = n3
	Fn9927(m, b+6768, 2, gW+7372, b+608, hS, b+592, b+576, 1, b+3424)
	a = m.M
	hT = m.ExcPending
	if hT != 0 {
		goto a
	}
	eC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = eD
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = eD
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = eC
	Fn9115(m, b+6768, b+560)
	a = m.M
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	eE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138]))) = eF
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = eF
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = eE
	Fn10116(m, b+544)
	a = m.M
	W = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = W
	n4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = n4
	n5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = n5
	hV = Fn9956(m, b+528, b+512, 0)
	a = m.M
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	if hV != 0 {
		goto bK
	}
bL:
	n6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = n6
	n7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = n7
	Fn9957(m, b+4272, b+496)
	a = m.M
	hX = m.ExcPending
	if hX != 0 {
		goto a
	}
	n8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = n8
	n9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = n9
	hY = Fn9958(m, b+480)
	a = m.M
	hZ = m.ExcPending
	if hZ != 0 {
		goto a
	}
	if hY == 0 {
		goto bM
	}
	oa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = oa
	ob = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ob
	Fn9477(m, b+6768, b+464)
	a = m.M
	h0 = m.ExcPending
	if h0 != 0 {
		goto a
	}
	oc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = oc
	od = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = od
bM:
	eG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[141]))) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142]))) = eH
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = eH
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = eG
	oe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = oe
	of = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = of
	Fn6027(m, b+6768, H, b+448, b+432)
	a = m.M
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	X = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = X
	og = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = og
	oh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = oh
	h2 = Fn9956(m, b+416, b+400, 0)
	a = m.M
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
	if h2 == 0 {
		goto bL
	}
bK:
	oi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	if oi != 0 {
		goto bN
	}
	pq = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[138])))
	if base.I32_trunc_sat_f64_u(pq) == 0 {
		e = p
		goto c
	}
bN:
	Fn10117(m)
	a = m.M
	oj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = oj
	ok = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ok
	Fn9116(m, b+6768, b+384)
	a = m.M
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	e = p
	goto c
be:
	if base.I32_wrap_i64(dr) != 1 {
		goto u
	}
	if base.I32_trunc_sat_f64_u(e8) == 0 {
		goto bf
	}
	goto u
bk:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(bm)
	goto bl
bm:
	*(*uint16)(unsafe.Add(a, uint32(o)+6)) = uint16(bo)
	goto bn
w:
	dK = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = dK
	goto x
v:
	l5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	if l5 != 0 {
		goto bO
	}
	pn = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	if base.I32_trunc_sat_f64_u(pn) == 0 {
		aI = aJ
		goto S
	}
bO:
	Fn10117(m)
	a = m.M
	l6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = l6
	l7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = l7
	Fn9116(m, b+6768, b+1456)
	a = m.M
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
	aI = aJ
	goto S
bp:
	lV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = lV
	lW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = lW
	Fn9207(m, b+6768, b+1488)
	a = m.M
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	lX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = lX
	lY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = lY
	pm = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	aj = d + base.I32_trunc_sat_f64_u(pm)
	hf = *(*int32)(unsafe.Add(a, uint32(aj)))
	if uint32(hf) < 3 {
		goto E
	}
	hg = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	if uint32(hg) <= 2 {
		goto E
	}
	hh = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	x = *(*int64)(unsafe.Add(a, uint32(d+hh)+16))
	if x == 0 {
		goto E
	}
	if 18444492273895866367 < uint64(x) {
		goto bP
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = x
F:
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	if 1 < uint64(dJ+-1) {
		goto bQ
	}
	fa = *(*float64)(unsafe.Add(a, uint32(b)+3672))
	fb = float64(0)
	if base.F64_gt(fa, fb)|base.F64_lt(fa, fb) != 1 {
		K = b + 4480
		p = e
		goto y
	}
	goto v
bq:
	if w&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(w)), float64(2.251799813685248e+15))
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = int64(uint64(w)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = base.F64_convert_i32_u(base.I32_wrap_i64(w))
	goto x
E:
	dI = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = dI
	goto F
bP:
	if x&4398046511104 != 0 {
		br = b + 3672
		*(*int64)(unsafe.Add(a, uint32(br)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(br))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(x)), float64(2.251799813685248e+15))
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = int64(uint64(x)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3672)) = base.F64_convert_i32_u(base.I32_wrap_i64(x))
	goto F
bQ:
	bs = b + 4480
	if dJ == 0 {
		K = bs
		p = e
		goto y
	}
	lZ = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = lZ
	l4 = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = l4
	hi = Fn10003(m, b+1472)
	a = m.M
	if hi == 0 {
		K = bs
		p = e
		goto y
	}
	goto v
z:
	dY = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = dY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = dY
	goto A
V:
	mm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = mm
	mn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = mn
	Fn9207(m, b+6768, b+1376)
	a = m.M
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	dW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = dX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = dX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = dW
	mo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = mo
	mp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = mp
	Fn9207(m, b+6768, b+1360)
	a = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	mq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = mq
	mr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = mr
	bw = base.B2i32(dR == 0) | base.B2i32(bt != 0)
	ea = az
	goto bx
T:
	if q&-129 != 67 {
		goto bR
	}
	dS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = dS
	dT = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = dT
	me = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = me
	mf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = mf
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = dS
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = dT
	Fn9060(m, b+6768, b+1312, b+1296)
	a = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	mg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = mg
	mh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = mh
	aB = aA
	goto W
bs:
	if y&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(y)), float64(2.251799813685248e+15))
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = int64(uint64(y)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = base.F64_convert_i32_u(base.I32_wrap_i64(y))
	goto A
bR:
	dU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = dU
	dV = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = dV
	mi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = mi
	mj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = mj
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = dU
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = dV
	Fn9878(m, b+6768, b+1344, b+1328)
	a = m.M
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	mk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = mk
	ml = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = ml
	aB = aA
	goto W
B:
	d7 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = d7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = d7
	goto C
bu:
	if q&-129 != 67 {
		goto bS
	}
	d3 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = d3
	d4 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = d4
	my = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = my
	mz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = mz
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = d3
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = d4
	Fn9060(m, b+6768, b+1248, b+1232)
	a = m.M
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	mA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = mA
	mB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = mB
	goto X
bv:
	if z&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(z)), float64(2.251799813685248e+15))
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = int64(uint64(z)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = base.F64_convert_i32_u(base.I32_wrap_i64(z))
	goto C
bS:
	d5 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = d5
	d6 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = d6
	mC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = mC
	mD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = mD
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = d5
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = d6
	Fn9878(m, b+6768, b+1280, b+1264)
	a = m.M
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
	mE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = mE
	mF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = mF
	goto X
Y:
	ec = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = ed
	ee = 4659079367631044608
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = ee
	ef = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = ef
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = ed
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ec
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = ee
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ef
	Fn9303(m, b+6768, b+1152, b+1136, -1892672149)
	a = m.M
	hC = m.ExcPending
	if hC != 0 {
		goto a
	}
	eg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138]))) = eh
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = eh
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = eg
	mW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = mW
	mX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = mX
	mY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = mY
	mZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = mZ
	Fn9870(m, b+6768, b+1120, b+1104, b+1088)
	a = m.M
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	m0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = m0
	m1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = m1
	goto bB
bA:
	if eb == 0 {
		goto Z
	}
	mU = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = mU
	mV = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = mV
	hB = Fn10003(m, b+1168)
	a = m.M
	if hB == 0 {
		goto Z
	}
	goto Y
aa:
	ej = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = ek
	el = 4683253780035141632
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = el
	em = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = em
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ek
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ej
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = el
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = em
	Fn9303(m, b+6768, b+1008, b+992, 310556291)
	a = m.M
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	en = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138]))) = eo
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = eo
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = en
	ne = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ne
	nf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = nf
	ng = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ng
	nh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = nh
	Fn9870(m, b+6768, b+976, b+960, b+944)
	a = m.M
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
	ni = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = ni
	nj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = nj
	goto bD
bC:
	if ei == 0 {
		goto ab
	}
	nc = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = nc
	nd = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = nd
	hF = Fn10003(m, b+1024)
	a = m.M
	if hF == 0 {
		goto ab
	}
	goto aa
ac:
	er = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = es
	et = 4659096959817089024
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = et
	eu = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = eu
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = es
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = er
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = et
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = eu
	Fn9303(m, b+6768, b+864, b+848, 1512546099)
	a = m.M
	hK = m.ExcPending
	if hK != 0 {
		goto a
	}
	ev = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138]))) = ew
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ew
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ev
	nu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = nu
	nv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = nv
	nw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = nw
	nx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = nx
	ny = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ny
	nz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = nz
	Fn9876(m, b+6768, b+832, b+816, b+800, b+784)
	a = m.M
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
	nA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = nA
	nB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = nB
	goto bG
bF:
	if eq == 0 {
		goto ad
	}
	ns = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ns
	nt = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = nt
	hJ = Fn10003(m, b+880)
	a = m.M
	if hJ == 0 {
		goto ad
	}
	goto ac
D:
	aD = aC<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(P)) | -2251799813685248
	goto ae
bH:
	if base.F64_ge(P, float64(0)) == 0 {
		goto bT
	}
	if base.F64_lt(P, float64(4.294967296e+09)) != 0 {
		goto D
	}
bT:
	nX = Fn9997(m, P)
	a = m.M
	aD = nX
	goto ae
bI:
	eB = 9221120237041090560
	goto bJ
ap:
	*(*uint16)(unsafe.Add(a, uint32(r)+6)) = uint16(bA)
	goto aq
ar:
	*(*uint16)(unsafe.Add(a, uint32(D)+6)) = uint16(bC)
	goto as
}
func Fn10123(m *base.Module, l0 int32) {
	c := m.M
	var a, d, b int32
	a = -32
	for {
		d = *(*int32)(unsafe.Add(c, uint32(a)+uint32(_consts[174])))
		if d != l0 {
		} else {
			*(*int32)(unsafe.Add(c, uint32(a)+uint32(_consts[175]))) = 0
		}
		b = a + 4
		if b != 0 {
			a = b
			continue
		}
		break
		break
	}
	return
}
