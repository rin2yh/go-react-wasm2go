package p96

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p95"
	"unsafe"
)

func Fn1673(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var dk, b, dl, dm, j, dn, do, dp, dq, ae, dr, af, ds, k, dt, du int32
	var dv, dw, l, n, ag, dx, dy, dz, dA, d, ah, o, dB, p, G, dC int32
	var ai, aj, ak, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, al, q int32
	var dO, r, H, dP, am, an, ao, dQ, dR, dS, ap, s, dT, t, I, dU int32
	var aq, ar, as, dV, dW, at, u, dX, v, J, dY, au, av, aw, dZ, d0 int32
	var d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, ax, ay int32
	var ef, eg, az, eh, ei, ej, ek, el, em, en, eo, ep, eq, er, es, et int32
	var eu, aA, w, ev, x, K, ew, aB, aC, aD, ex, ey, ez, eA, eB, eC int32
	var eD, eE, eF, eG, eH, eI, eJ, aE, aF, eK, eL, eM, eN, eO, eP, eQ int32
	var eR, eS, eT, eU, eV, aG, L, e, aH, eW, eX, aI, eY, N, eZ, e0 int32
	var e1, aJ, aK, e2, e3, i, f, e4, e5, e6, e7, e8, e9, fa, fb, y int32
	var fc, aL, fd, fe, ff, fg, fh, z, fi, aM, fj, fk, fl, fm, fn, fo int32
	var fp, aN, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD int32
	var fE int32
	var c, aO, fF, fG, fH, fI, aP, fJ, fK, fL, fM, aQ, O, fN, fO, fP int64
	var aR, fQ, aS, aT, aU, aV, fR, fS, fT, fU, fV, fW, aW, fX, fY, fZ int64
	var f0, f1, aX, aY, aZ, a0, f2, f3, f4, f5, f6, f7, f8, f9, a1, a2 int64
	var ga, gb, a3, gc, gd, a4, a5, ge, gf, a6, a7, gg, gh, gi, gj, a8 int64
	var gk, gl, a9, ba, gm, gn, bb, bc, bd, be, gp, gq, gr, gs, gt, gu int64
	var gv, gw, gx, gy, gz, gA, gB, gC, gD, gE, bf, bg, gF, gG, bh, gH int64
	var gI, gJ, gK, gL, gM, P, Q, gN, gO, gP, gQ, gR, gS, bi, bj, gT int64
	var gU, gV, gW, gX, gY, bk, gZ, g0, g1, g2, bl, g3, g4, bm, g5, g6 int64
	var g7, g8, bn, g9, ha, bo, bp, hb, hc, bq, hd, he, br, bs, hf, hg int64
	var hh, hi, R, S, T, U, hj, hk, hl, hm, hn, ho, bt, A, hp, hq int64
	var hr, hs, ht, hu, hv, hw, hx, hy, hz, B, hA, hB, hC, hD, hE, hF int64
	var hG, hH, bu, hI, hJ, hK, hL, hM, hN, hO, hP, hQ, hR, hS, hT, hU int64
	var hV, hW, hX, hY, hZ, h0, h1, h2, h3, C, h4, h5, h6, h7, h8, h9 int64
	var bv, ia, ib, ic, id, bw, ie, ig, ih, ii, ij, ik, il, im, in, io int64
	var bx, by, ip, iq, bz, ir, is, bA, bB, it, iu, bC, bD, V, W, iv int64
	var iw, ix, iy, iz, iA, iB, iC, iD, iE, iF, iG, bE, iH, iI, iJ, iK int64
	var bF, bG, iL, iM, bH, iN, iO, iP, iQ, bI, bJ, iR, iS, bK, D, iT int64
	var iU, iV, bL, iW, iX, iY, iZ, bM, i0, i1, bN, bO, bP, bQ, i2, i3 int64
	var bR, bS, X, Y, i4, i5, i6, i7, i8, i9, ja, jb, bT, bU, jc, jd int64
	var bV, je, jf, bW, jg, jh, bX, bY, bZ, ji, b0, jj, jk, b1, b2, g int64
	var jl, jm, h, b3, b4, jn, jo, b5, b6, jp, b7, jq, E, F, b8, b9 int64
	var jr, js, ca, jt, ju, cb, jv, jw, cc, cd, ce, Z, aa, cf, cg, jx int64
	var jy, ch, jz, jA, jB, jC, jD, ci, jE, jF, jG, jH, jI, jJ, jK, jL int64
	var jM, jN, jO, ab, jP, jQ, jR, cj, ck, jS, jT, jU, jV, jW, cl, jX int64
	var jY, jZ, j0, j1, j2, j3, j4, j5, j6, j7, cm, j8, j9, cn, co, ka int64
	var kb, cp, cq, ac, ad, kc, kd, ke, kf, kg, kh, ki, kj, kk, kl, km int64
	var kn, ko, kp, kq, kr, ks, cr, cs, kt, ku, ct, kv, kw, kx, ky, kz int64
	var kA, cu, cv, cw, kB, kC, cx, kD, kE, kF, kG, cy, kH, kI, cz, cA int64
	var cB, cC, kJ, kK, kL, kM, kN, kO, kP, kQ, kR, kS, kT, kU, kV, kW int64
	var kX, kY, cD int64
	var kZ, cE, cF, cG, cH, k0, k1, k2, cI, cJ, cK, cL, k3, k4, cM, cN float64
	var k5, k6, k7, k8, cO, cP, cQ, cR, k9, la, cS, cT, cU, cV, lb, lc float64
	var cW, cX, cY, cZ, c0, c1, ld, c2, c3, c4, c5, le, lf, c6, c7, c8 float64
	var c9, da, db, lg, lh, dc, dd, li, lj, de, df, lk, dg, dh, ll, di float64
	var dj float64
	dk = m.G0
	b = dk - 5776
	m.G0 = b
	if 33030144 <= uint32(b+3728) {
		goto s
	}
	dl = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(dl-(b+3728)) < 131073 {
		goto s
	}
	Fn8678(m, b+3728)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
s:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = c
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
	j = Fn10114(m, l1, 1)
	a = m.M
	aO = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if aO == c {
		goto e
	}
	if aO != 7 {
		goto S
	}
	kZ = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(kZ) == 0 {
		goto e
	}
S:
	fF = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = fI
	Fn9889(m, b+3312, b+2848, b+2832)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	if 1 < uint64(aP+-1) {
		goto T
	}
	cE = *(*float64)(unsafe.Add(a, uint32(b)+3312))
	cF = float64(0)
	if base.F64_gt(cE, cF)|base.F64_lt(cE, cF) == 1 {
		goto t
	}
e:
	O = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = O
	fN = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = fN
	if 1 < uint64(O+-1) {
		goto U
	}
	cG = *(*float64)(unsafe.Add(a, uint32(l5)))
	cH = float64(0)
	if base.F64_gt(cG, cH)|base.F64_lt(cG, cH) != 1 {
		goto f
	}
u:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = aR
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(l5))) = fQ
	if base.I32_wrap_i64(aR) != 72 {
		goto V
	}
	ds = 0
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	k0 = *(*float64)(unsafe.Add(a, uint32(l5)))
	dt = *(*int32)(unsafe.Add(a, uint32(k+base.I32_trunc_sat_f64_u(k0))+12))
	if dt == ds {
		goto W
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = aS
	Fn10157(m, b+3664, b+2720, 111680, 4142904)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = aV
	fR = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = fU
	Fn9870(m, b+3696, b+2704, b+2688, b+2672)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	d = k
v:
	ah = 0
	k1 = *(*float64)(unsafe.Add(a, uint32(l3)))
	f6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if f6 == 7 {
		goto X
	}
	o = ah
Y:
	if o == 0 {
		p = ah
		goto Z
	}
	dB = int32(*(*uint16)(unsafe.Add(a, uint32(d+o)+6)))
	p = dB
Z:
	if p == 0 {
		goto w
	}
	G = *(*int32)(unsafe.Add(a, uint32(d+p<<2&28)+uint32(_consts[2])))
	if int32(uint32(G)>>16) != p {
		goto w
	}
	dC = *(*int32)(unsafe.Add(a, uint32(d+o)+12))
	ai = d + dC
	aj = G & 65535
	ak = aj << 3
	f7 = int64(*(*uint8)(unsafe.Add(a, uint32(ai+aj+ak&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = f7
	k2 = *(*float64)(unsafe.Add(a, uint32(ai+ak+G&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3296)) = k2
aa:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = a1
	ga = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = gb
	Fn9881(m, b+3264, b+2592, b+2576)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	if 1 < uint64(a3+-1) {
		goto ab
	}
	cI = *(*float64)(unsafe.Add(a, uint32(b)+3264))
	cJ = float64(0)
	if base.F64_gt(cI, cJ)|base.F64_lt(cI, cJ) == 1 {
		goto x
	}
y:
	al = 0
	k3 = *(*float64)(unsafe.Add(a, uint32(l3)))
	gB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if gB == 7 {
		goto ac
	}
	q = al
ad:
	if q == 0 {
		r = al
		goto ae
	}
	dO = int32(*(*uint16)(unsafe.Add(a, uint32(d+q)+6)))
	r = dO
ae:
	if r == 0 {
		goto z
	}
	H = *(*int32)(unsafe.Add(a, uint32(d+r<<2&28)+uint32(_consts[3])))
	if int32(uint32(H)>>16) != r {
		goto z
	}
	dP = *(*int32)(unsafe.Add(a, uint32(d+q)+12))
	am = d + dP
	an = H & 65535
	ao = an << 3
	gC = int64(*(*uint8)(unsafe.Add(a, uint32(am+an+ao&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = gC
	k4 = *(*float64)(unsafe.Add(a, uint32(am+ao+H&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3296)) = k4
af:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = bf
	gF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = gG
	Fn9881(m, b+3200, b+2288, b+2272)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	if 1 < uint64(bh+-1) {
		goto ag
	}
	cM = *(*float64)(unsafe.Add(a, uint32(b)+3200))
	cN = float64(0)
	if base.F64_gt(cM, cN)|base.F64_lt(cM, cN) == 1 {
		goto A
	}
B:
	aA = 0
	lb = *(*float64)(unsafe.Add(a, uint32(l3)))
	il = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if il == 7 {
		goto ah
	}
	w = aA
ai:
	if w == 0 {
		x = aA
		goto aj
	}
	ev = int32(*(*uint16)(unsafe.Add(a, uint32(d+w)+6)))
	x = ev
aj:
	if x == 0 {
		goto C
	}
	K = *(*int32)(unsafe.Add(a, uint32(d+x<<2&28)+uint32(_consts[4])))
	if int32(uint32(K)>>16) != x {
		goto C
	}
	ew = *(*int32)(unsafe.Add(a, uint32(d+w)+12))
	aB = d + ew
	aC = K & 65535
	aD = aC << 3
	im = int64(*(*uint8)(unsafe.Add(a, uint32(aB+aC+aD&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = im
	lc = *(*float64)(unsafe.Add(a, uint32(aB+aD+K&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3296)) = lc
ak:
	bx = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = bx
	ip = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = iq
	Fn9881(m, b+3136, b+1520, b+1504)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	if 1 < uint64(bz+-1) {
		goto al
	}
	cW = *(*float64)(unsafe.Add(a, uint32(b)+3136))
	cX = float64(0)
	if base.F64_gt(cW, cX)|base.F64_lt(cW, cX) == 1 {
		goto D
	}
E:
	bE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(bE+-1) {
		goto am
	}
	cY = *(*float64)(unsafe.Add(a, uint32(l4)))
	cZ = float64(0)
	if base.F64_gt(cY, cZ)|base.F64_lt(cY, cZ) != 1 {
		goto c
	}
an:
	iJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = iK
	Fn10155(m, b+3296, b+1312, 105616, 4144344, 1)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = bF
	iL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = iM
	Fn9881(m, b+3104, b+1296, b+1280)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	if 1 < uint64(bH+-1) {
		goto ao
	}
	c0 = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	c1 = float64(0)
	if base.F64_gt(c0, c1)|base.F64_lt(c0, c1) != 1 {
		goto c
	}
ap:
	iP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = iQ
	Fn10155(m, b+3296, b+1248, 217176, 4144416, 1)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = bI
	iR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = iS
	Fn9881(m, b+3520, b+1232, b+1216)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = 37
	aE = *(*int32)(unsafe.Add(a, uint32(d+j)))
	*(*float64)(unsafe.Add(a, uint32(b)+3664)) = base.F64_convert_i32_u(aE)
	aF = d + aE
	bK = int64(*(*uint8)(unsafe.Add(a, uint32(aF)+176)))
	ld = *(*float64)(unsafe.Add(a, uint32(aF)+168))
	*(*float64)(unsafe.Add(a, uint32(b)+3648)) = ld
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = D
	iT = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = iV
	Fn9870(m, b+3088, b+1200, b+1184, b+1168)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	if 1 < uint64(bL+-1) {
		goto aq
	}
	c2 = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	c3 = float64(0)
	if base.F64_gt(c2, c3)|base.F64_lt(c2, c3) != 1 {
		goto g
	}
ar:
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = i1
	Fn10157(m, b+3296, b+1136, 3152, 4144488)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = bN
	bP = 4682409355105009664
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = bP
	bQ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = bQ
	i2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = i3
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bQ
	Fn9900(m, b+3296, b+1120, b+1104)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bR
	Fn10157(m, b+3296, b+1088, 317072, 4144560)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = Y
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = i5
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = X
	i6 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = i9
	Fn9876(m, b+3488, b+1072, b+1056, b+1040, b+1024)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	ja = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = jb
	Fn10157(m, b+3296, b+1008, 106120, 4144632)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bT
	jc = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = jd
	Fn9881(m, b+3040, b+992, b+976)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	if 1 < uint64(bV+-1) {
		goto as
	}
	c4 = *(*float64)(unsafe.Add(a, uint32(b)+3040))
	c5 = float64(0)
	if base.F64_gt(c4, c5)|base.F64_lt(c4, c5) == 1 {
		goto F
	}
G:
	kr = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = kr
	ks = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ks
	Fn10157(m, b+3296, b+272, 97672, 4145064)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cr
	kt = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = kt
	ku = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ku
	Fn9881(m, b+2880, b+256, b+240)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	if 1 < uint64(ct+-1) {
		goto at
	}
	dg = *(*float64)(unsafe.Add(a, uint32(b)+2880))
	dh = float64(0)
	if base.F64_gt(dg, dh)|base.F64_lt(dg, dh) != 1 {
		goto c
	}
au:
	fv = *(*int32)(unsafe.Add(a, uint32(b)+3512))
	if fv != 1 {
		goto av
	}
	kx = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = kx
	ky = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = ky
aw:
	cu = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cu
	Fn9640(m, b+3296, b+192)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	ll = *(*float64)(unsafe.Add(a, uint32(b)+3296))
	if base.F64_ne(ll, float64(0)) != 0 {
		goto c
	}
	cw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = cw
	kB = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = kB
	kC = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = kC
	cx = 4683735366128107520
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cw
	Fn9900(m, b+3344, b+176, b+160)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	kD = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = kD
	kE = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = kE
	kF = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = kF
	kG = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = kG
	Fn9878(m, b+3328, b+144, b+128)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	if 1 < uint64(cy+-1) {
		goto ax
	}
	di = *(*float64)(unsafe.Add(a, uint32(b)+3328))
	dj = float64(0)
	if base.F64_gt(di, dj)|base.F64_lt(di, dj) != 1 {
		goto c
	}
ay:
	cz = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cz
	Fn10157(m, b+3616, b+96, 317072, 4145136)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	cB = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cB
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = kJ
	kK = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = kK
	kL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = kL
	kM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = kM
	kN = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = kN
	kO = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = kO
	Fn9876(m, b+3296, b+80, b+64, b+48, b+32)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	kP = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = kP
	kQ = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = kQ
	fD = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if fD == 0 {
		goto az
	}
	kR = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = kR
	kS = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = kS
	kT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = kT
	kU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = kU
	Fn10004(m, l0, b+16, b)
	a = m.M
b:
	m.G0 = b + 5776
	return
a:
	return
t:
	dp = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if dp == 0 {
		goto aA
	}
	fL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fM
	goto b
T:
	if aP == 0 {
		goto e
	}
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = fK
	do = Fn10003(m, b+2816)
	a = m.M
	if do == 0 {
		goto e
	}
	goto t
aA:
	aQ = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aQ
	*(*int64)(unsafe.Add(a, uint32(l0))) = aQ
	goto b
f:
	ae = 0
	dr = *(*int32)(unsafe.Add(a, _consts[1]))
	af = Fn10106(m, ae, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dr+af))) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+3712)) = base.F64_convert_i32_u(af)
	goto u
U:
	if O == 0 {
		goto f
	}
	fO = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = fP
	dq = Fn10003(m, b+2800)
	a = m.M
	if dq != 0 {
		goto u
	}
	goto f
V:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = aX
	Fn10157(m, b+3632, b+2784, 111680, 6234504)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = aZ
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = f5
	Fn9870(m, b+3296, b+2768, b+2752, b+2736)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	dA = *(*int32)(unsafe.Add(a, _consts[1]))
	d = dA
	goto v
W:
	dw = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	l = Fn10049(m, dw, 72)
	a = m.M
	n = k + l
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = l + 16
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = ag
	fV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = fW
	Fn10109(m, l, ag, b+2656)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3280)) = base.F64_convert_i32_u(l)
	aW = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = aW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = fZ
	Fn9301(m, b+3296, b+2640, b+2624)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = f1
	d = k
	goto v
X:
	o = base.I32_trunc_sat_f64_u(k1)
	goto Y
w:
	f8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = f9
	Fn9162(m, b+3296, b+2608, 111360, 4142976)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	goto aa
c:
	fE = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if fE == 0 {
		goto aB
	}
	kX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kX
	kY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kY
	goto b
x:
	a4 = 4682414852663148544
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = a4
	a5 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = a5
	ge = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = gf
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = a5
	Fn9900(m, b+3296, b+2544, b+2528)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = a6
	Fn10157(m, b+3680, b+2512, 104176, 4143048)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	gg = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = gj
	Fn9881(m, b+3232, b+2496, b+2480)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	if 1 < uint64(a8+-1) {
		goto aC
	}
	cK = *(*float64)(unsafe.Add(a, uint32(b)+3232))
	cL = float64(0)
	if base.F64_gt(cK, cL)|base.F64_lt(cK, cL) == 1 {
		goto H
	}
	goto c
ab:
	if a3 == 0 {
		goto y
	}
	gc = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = gd
	dF = Fn10003(m, b+2560)
	a = m.M
	if dF == 0 {
		goto y
	}
	goto x
H:
	a9 = 4683475331628138496
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = a9
	ba = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = ba
	gm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = gn
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = ba
	Fn9900(m, b+3296, b+2448, b+2432)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = bb
	Fn10157(m, b+3648, b+2416, 317072, 4143120)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = bd
	gp = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = gu
	Fn9876(m, b+3616, b+2400, b+2384, b+2368, b+2352)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	dN = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if dN == 0 {
		goto aD
	}
	gv = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = gy
	Fn10004(m, l0, b+2336, b+2320)
	a = m.M
	goto b
aC:
	if a8 == 0 {
		goto c
	}
	gk = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = gl
	dJ = Fn10003(m, b+2464)
	a = m.M
	if dJ == 0 {
		goto c
	}
	goto H
aD:
	gz = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gA
	goto b
ac:
	q = base.I32_trunc_sat_f64_u(k3)
	goto ad
z:
	gD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = gE
	Fn9162(m, b+3296, b+2304, 428560, 4143192)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	goto af
A:
	ap = 0
	k5 = *(*float64)(unsafe.Add(a, uint32(l3)))
	gJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if gJ == 7 {
		goto aE
	}
	s = ap
aF:
	if s == 0 {
		t = ap
		goto aG
	}
	dT = int32(*(*uint16)(unsafe.Add(a, uint32(d+s)+6)))
	t = dT
aG:
	if t == 0 {
		goto I
	}
	I = *(*int32)(unsafe.Add(a, uint32(d+t<<2&28)+uint32(_consts[6])))
	if int32(uint32(I)>>16) != t {
		goto I
	}
	dU = *(*int32)(unsafe.Add(a, uint32(d+s)+12))
	aq = d + dU
	ar = I & 65535
	as = ar << 3
	gK = int64(*(*uint8)(unsafe.Add(a, uint32(aq+ar+as&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = gK
	k6 = *(*float64)(unsafe.Add(a, uint32(aq+as+I&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3296)) = k6
aH:
	P = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = P
	Fn10157(m, b+3648, b+2224, 433120, 4143336)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	gN = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = gO
	at = 0
	k7 = *(*float64)(unsafe.Add(a, uint32(l3)))
	gP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if gP == 7 {
		goto aI
	}
	u = at
aJ:
	if u == 0 {
		v = at
		goto aK
	}
	dX = int32(*(*uint16)(unsafe.Add(a, uint32(d+u)+6)))
	v = dX
aK:
	if v == 0 {
		goto J
	}
	J = *(*int32)(unsafe.Add(a, uint32(d+v<<2&28)+uint32(_consts[7])))
	if int32(uint32(J)>>16) != v {
		goto J
	}
	dY = *(*int32)(unsafe.Add(a, uint32(d+u)+12))
	au = d + dY
	av = J & 65535
	aw = av << 3
	gQ = int64(*(*uint8)(unsafe.Add(a, uint32(au+av+aw&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = gQ
	k8 = *(*float64)(unsafe.Add(a, uint32(au+aw+J&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3296)) = k8
aL:
	bi = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = bi
	Fn10157(m, b+3584, b+2192, 368, 4143480)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	gT = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = gY
	Fn9870(m, b+3600, b+2176, b+2160, b+2144)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	if 1 < uint64(bk+-1) {
		goto aM
	}
	cO = *(*float64)(unsafe.Add(a, uint32(b)+3600))
	cP = float64(0)
	if base.F64_gt(cO, cP)|base.F64_lt(cO, cP) != 1 {
		goto h
	}
aN:
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = g4
	Fn10157(m, b+3680, b+2112, 431160, 4143552)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	if 1 < uint64(bm+-1) {
		goto aO
	}
	cQ = *(*float64)(unsafe.Add(a, uint32(b)+3680))
	cR = float64(0)
	if base.F64_gt(cQ, cR)|base.F64_lt(cQ, cR) != 1 {
		goto i
	}
aP:
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = ha
	Fn10157(m, b+3296, b+2080, 139696, 4143624)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = bo
	d8 = Fn10129(m, b+2064, 139328, 6)
	a = m.M
	if d8 == 0 {
		goto aQ
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if d9 == 0 {
		goto aR
	}
	hb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hc
	goto b
ag:
	if bh == 0 {
		goto B
	}
	gH = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = gI
	dS = Fn10003(m, b+2256)
	a = m.M
	if dS == 0 {
		goto B
	}
	goto A
aE:
	s = base.I32_trunc_sat_f64_u(k5)
	goto aF
I:
	gL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = gM
	Fn9162(m, b+3296, b+2240, 268120, 4143264)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	goto aH
aI:
	u = base.I32_trunc_sat_f64_u(k7)
	goto aJ
J:
	gR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = gS
	Fn9162(m, b+3296, b+2208, 214592, 4143408)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	goto aL
h:
	d3 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if d3 == 0 {
		goto aS
	}
	g1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = g2
	goto b
aM:
	if bk == 0 {
		goto h
	}
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = g0
	d2 = Fn10003(m, b+2128)
	a = m.M
	if d2 != 0 {
		goto aN
	}
	goto h
aS:
	bl = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bl
	*(*int64)(unsafe.Add(a, uint32(l0))) = bl
	goto b
i:
	d6 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if d6 == 0 {
		goto aT
	}
	g7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = g8
	goto b
aO:
	if bm == 0 {
		goto i
	}
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = g6
	d5 = Fn10003(m, b+2096)
	a = m.M
	if d5 != 0 {
		goto aP
	}
	goto i
aT:
	bn = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bn
	*(*int64)(unsafe.Add(a, uint32(l0))) = bn
	goto b
aQ:
	hd = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = he
	Fn10157(m, b+3296, b+2048, 430584, 4143696)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = br
	hf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = hg
	eb = Fn10154(m, b+2032, b+2016)
	a = m.M
	if eb != 0 {
		goto c
	}
	hh = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = hi
	Fn10157(m, b+3296, b+2000, 430584, 4143768)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = R
	Fn10157(m, b+3296, b+1984, 317072, 4143840)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = U
	hj = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = hk
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = T
	hl = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = ho
	Fn9876(m, b+3568, b+1968, b+1952, b+1936, b+1920)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	ax = d + j
	k9 = *(*float64)(unsafe.Add(a, uint32(b)+3568))
	*(*float64)(unsafe.Add(a, uint32(ax)+8)) = k9
	bt = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*uint8)(unsafe.Add(a, uint32(ax)+16)) = uint8(bt)
	if uint32(base.I32_wrap_i64(bt)) < 3 {
		goto aU
	}
	Fn10056(m, j)
	a = m.M
aU:
	A = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = A
	hp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = hp
	if A == 0 {
		goto K
	}
	la = *(*float64)(unsafe.Add(a, uint32(b)+3664))
	ay = base.I32_trunc_sat_f64_u(la)
	if A != 7 {
		goto aV
	}
	if ay == 0 {
		goto K
	}
aV:
	ef = *(*int32)(unsafe.Add(a, _consts[8]))
	eg = Fn10113(m, ef+3629, j)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3648)) = base.F64_convert_i32_u(eg)
	az = base.I32_wrap_i64(A)
	if az == 81 {
		goto aW
	}
	if az != 72 {
		goto aX
	}
	eh = *(*int32)(unsafe.Add(a, uint32(d+ay)+12))
	if eh == 0 {
		goto aY
	}
	hq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = ht
	Fn10157(m, b+3552, b+1760, 296120, 4144056)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	hu = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	hx = *(*int64)(unsafe.Add(a, uint32(l3)))
	hy = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = hz
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = hx
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = hw
	Fn9870(m, b+3616, b+1744, b+1728, b+1712)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
aZ:
	hE = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = hF
L:
	bv = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	if 1 < uint64(bv+-1) {
		goto a0
	}
	cU = *(*float64)(unsafe.Add(a, uint32(b)+3632))
	cV = float64(0)
	if base.F64_gt(cU, cV)|base.F64_lt(cU, cV) == 1 {
		goto M
	}
N:
	eu = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if eu == 0 {
		goto a1
	}
	ie = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = ii
	Fn10004(m, l0, b+1568, b+1552)
	a = m.M
	goto b
aR:
	bq = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bq
	*(*int64)(unsafe.Add(a, uint32(l0))) = bq
	goto b
O:
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = h9
	goto L
j:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = C
	h4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = h7
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = C
	Fn9626(m, b+3616, b+1808, b+1792, b+1776)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	goto O
K:
	Fn10017(m, 42, 97192)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	hU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = hV
	Fn10157(m, b+3408, b+1648, 296120, 6234576)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	hW = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	hZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = h1
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = hZ
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = hY
	Fn9870(m, b+3296, b+1632, b+1616, b+1600)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = h3
	goto L
aW:
	hG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = hH
	Fn8778(m, b+3168, b+1904)
	a = m.M
	bu = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	if 1 < uint64(bu+-1) {
		goto a2
	}
	cS = *(*float64)(unsafe.Add(a, uint32(b)+3168))
	cT = float64(0)
	if base.F64_gt(cS, cT)|base.F64_lt(cS, cT) == 1 {
		goto P
	}
	goto j
aY:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = B
	hA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = hD
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = B
	Fn8725(m, b+3616, b+1696, b+1680, b+1664)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	goto aZ
P:
	hK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = hN
	Fn10157(m, b+3552, b+1872, 296120, 4144128)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	hO = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	hR = *(*int64)(unsafe.Add(a, uint32(l3)))
	hS = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = hT
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = hR
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = hQ
	Fn9870(m, b+3616, b+1856, b+1840, b+1824)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	goto O
a2:
	if bu == 0 {
		goto j
	}
	hI = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = hJ
	el = Fn10003(m, b+1888)
	a = m.M
	if el == 0 {
		goto j
	}
	goto P
M:
	et = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if et == 0 {
		goto a3
	}
	ic = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = id
	goto b
a0:
	if bv == 0 {
		goto N
	}
	ia = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = ib
	es = Fn10003(m, b+1584)
	a = m.M
	if es == 0 {
		goto N
	}
	goto M
a3:
	bw = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bw
	*(*int64)(unsafe.Add(a, uint32(l0))) = bw
	goto b
a1:
	ij = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ik
	goto b
ah:
	w = base.I32_trunc_sat_f64_u(lb)
	goto ai
C:
	in = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = in
	io = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = io
	Fn9162(m, b+3296, b+1536, 111016, 4144200)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	goto ak
D:
	bA = 4683840094610653184
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = bA
	bB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = bB
	it = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = iu
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = bB
	Fn9900(m, b+3296, b+1472, b+1456)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = bC
	Fn10157(m, b+3296, b+1440, 317072, 4144272)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = W
	iv = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = iw
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = V
	ix = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = iA
	Fn9876(m, b+3616, b+1424, b+1408, b+1392, b+1376)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	eD = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if eD == 0 {
		goto a4
	}
	iB = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = iE
	Fn10004(m, l0, b+1360, b+1344)
	a = m.M
	goto b
al:
	if bz == 0 {
		goto E
	}
	ir = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = is
	ez = Fn10003(m, b+1488)
	a = m.M
	if ez == 0 {
		goto E
	}
	goto D
a4:
	iF = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(l0))) = iG
	goto b
am:
	if bE == 0 {
		goto c
	}
	iH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = iI
	eE = Fn10003(m, b+1328)
	a = m.M
	if eE == 0 {
		goto c
	}
	goto an
ao:
	if bH == 0 {
		goto c
	}
	iN = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = iO
	eH = Fn10003(m, b+1264)
	a = m.M
	if eH == 0 {
		goto c
	}
	goto ap
g:
	eM = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if eM == 0 {
		goto a5
	}
	iY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = iZ
	goto b
aq:
	if bL == 0 {
		goto g
	}
	iW = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = iX
	eL = Fn10003(m, b+1152)
	a = m.M
	if eL != 0 {
		goto ar
	}
	goto g
a5:
	bM = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bM
	*(*int64)(unsafe.Add(a, uint32(l0))) = bM
	goto b
F:
	bW = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = bW
	jg = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = jh
	bX = 4683712826139738112
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bW
	Fn9900(m, b+3472, b+944, b+928)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	bY = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = bZ
	ji = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = ji
	b0 = bZ & 4294967295
	if b0 == 72 {
		goto a6
	}
	jj = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = jk
	Fn9115(m, b+3296, b+912)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = b1
	Fn10116(m, b+896)
	a = m.M
a6:
	le = *(*float64)(unsafe.Add(a, uint32(b)+3648))
	aG = base.I32_trunc_sat_f64_u(le)
	L = d + aG
	e = 0
d:
	if b0 != 72 {
		goto a7
	}
	aH = *(*int32)(unsafe.Add(a, uint32(L)))
	if aH <= e {
		goto k
	}
	if uint32(aH) <= uint32(e) {
		goto l
	}
	eW = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if uint32(eW) <= uint32(e) {
		goto l
	}
	eX = *(*int32)(unsafe.Add(a, uint32(L)+4))
	g = *(*int64)(unsafe.Add(a, uint32(d+eX+e<<3)))
	if g == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(g) {
		goto a8
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = g
m:
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = b6
	jp = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = jp
	if base.I32_wrap_i64(b6) != 0 {
		goto a9
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = base.F64_convert_i32_u(aG)
	b7 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = b7
	jq = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = jq
	Fn9424(m, b+3552, b+848, e)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
a9:
	i = b + 3552
	f = e + 1
n:
	E = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = E
	F = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = E
	Fn10157(m, b+3296, b+832, 106824, 4144704)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = b8
	jr = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = jr
	js = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = js
	Fn9881(m, b+2976, b+816, b+800)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	if 1 < uint64(ca+-1) {
		goto ba
	}
	c8 = *(*float64)(unsafe.Add(a, uint32(b)+2976))
	c9 = float64(0)
	if base.F64_gt(c8, c9)|base.F64_lt(c8, c9) != 1 {
		e = f
		goto d
	}
bb:
	cb = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = cb
	jv = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = jv
	jw = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = jw
	cc = 4683710627116482560
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cb
	Fn9900(m, b+3424, b+768, b+752)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	cd = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cd
	Fn10157(m, b+3296, b+736, 461800, 4144776)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = aa
	cf = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cf
	cg = 4683706229069971456
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = Z
	jx = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = jy
	Fn9870(m, b+3392, b+720, b+704, b+688)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	if 1 < uint64(ch+-1) {
		goto bc
	}
	da = *(*float64)(unsafe.Add(a, uint32(b)+3392))
	db = float64(0)
	if base.F64_gt(da, db)|base.F64_lt(da, db) == 1 {
		goto Q
	}
o:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = ab
	jP = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = jP
	if 1 < uint64(ab+-1) {
		goto bd
	}
	dc = *(*float64)(unsafe.Add(a, uint32(b)+3392))
	dd = float64(0)
	if base.F64_gt(dc, dd)|base.F64_lt(dc, dd) != 1 {
		goto p
	}
R:
	cm = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	if 1 < uint64(cm+-1) {
		goto be
	}
	de = *(*float64)(unsafe.Add(a, uint32(b)+3552))
	df = float64(0)
	if base.F64_gt(de, df)|base.F64_lt(de, df) != 1 {
		e = f
		goto d
	}
bf:
	cn = 4659149736375222272
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = cn
	co = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = co
	ka = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = kb
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = co
	Fn9900(m, b+3296, b+432, b+416)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cp
	Fn10157(m, b+3296, b+400, 317072, 4144992)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = ad
	kc = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = kc
	kd = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = kd
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ac
	ke = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = kf
	kg = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = kg
	kh = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = kh
	Fn9876(m, b+3456, b+384, b+368, b+352, b+336)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	aN = 1
bg:
	ki = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	if ki != 0 {
		goto bh
	}
	lk = *(*float64)(unsafe.Add(a, uint32(b)+3632))
	if base.I32_trunc_sat_f64_u(lk) == 0 {
		goto bi
	}
bh:
	Fn10117(m)
	a = m.M
	kj = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = kj
	kk = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = kk
	Fn9116(m, b+3296, b+320)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
bi:
	if aN == 0 {
		goto c
	}
	fr = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if fr == 0 {
		goto bj
	}
	kl = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = kl
	km = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = km
	kn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ko
	Fn10004(m, l0, b+304, b+288)
	a = m.M
	goto b
as:
	if bV == 0 {
		goto G
	}
	je = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = je
	jf = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = jf
	eT = Fn10003(m, b+960)
	a = m.M
	if eT == 0 {
		goto G
	}
	goto F
k:
	aN = 0
	goto bg
l:
	b5 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = b5
	goto m
a7:
	jl = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = jl
	jm = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = jm
	Fn9207(m, b+3536, b+880)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	lf = *(*float64)(unsafe.Add(a, uint32(b)+3632))
	N = d + base.I32_trunc_sat_f64_u(lf)
	eZ = *(*int32)(unsafe.Add(a, uint32(N)))
	if uint32(eZ) < 3 {
		goto q
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if uint32(e0) <= 2 {
		goto q
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	h = *(*int64)(unsafe.Add(a, uint32(d+e1)+16))
	if h == 0 {
		goto q
	}
	if 18444492273895866367 < uint64(h) {
		goto bk
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = h
r:
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	if 1 < uint64(b4+-1) {
		goto bl
	}
	c6 = *(*float64)(unsafe.Add(a, uint32(b)+2992))
	c7 = float64(0)
	if base.F64_gt(c6, c7)|base.F64_lt(c6, c7) == 1 {
		goto k
	}
	i = b + 3536
	f = e
	goto n
a8:
	if g&4398046511104 != 0 {
		aI = b + 3296
		*(*int64)(unsafe.Add(a, uint32(aI)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aI))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3296)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto m
q:
	b3 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = b3
	goto r
bk:
	if h&4398046511104 != 0 {
		aJ = b + 2992
		*(*int64)(unsafe.Add(a, uint32(aJ)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aJ))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2992)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto r
bl:
	aK = b + 3536
	if b4 == 0 {
		i = aK
		f = e
		goto n
	}
	jn = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = jo
	e2 = Fn10003(m, b+864)
	a = m.M
	if e2 != 0 {
		goto k
	}
	i = aK
	f = e
	goto n
ba:
	if ca == 0 {
		e = f
		goto d
	}
	jt = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ju
	e6 = Fn10003(m, b+784)
	a = m.M
	if e6 == 0 {
		e = f
		goto d
	}
	goto bb
Q:
	jB = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = jC
	Fn10157(m, b+3376, b+656, 104176, 4144848)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	lg = *(*float64)(unsafe.Add(a, uint32(b)+3504))
	jD = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	Fn9120(m, b+3360, 2)
	a = m.M
	lh = *(*float64)(unsafe.Add(a, uint32(b)+3360))
	y = d + base.I32_trunc_sat_f64_u(lh)
	*(*uint8)(unsafe.Add(a, uint32(y)+16)) = uint8(jD)
	*(*float64)(unsafe.Add(a, uint32(y)+24)) = lg
	fc = 1
	*(*uint16)(unsafe.Add(a, uint32(y))) = uint16(fc)
	aL = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[9])))
	if aL != 0 {
		goto bm
	}
	fd = Fn10115(m, 461808)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = base.F64_convert_i32_u(fd)
	ci = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ci
	jE = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = jG
	Fn9394(m, b+3296, b+640, 2276376, b+624)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
bn:
	jH = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = jH
	jI = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = jK
	jL = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = jM
	Fn9870(m, b+3296, b+608, b+592, b+576)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	jN = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = jN
	jO = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = jO
	goto o
bc:
	if ch == 0 {
		goto o
	}
	jz = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = jA
	fa = Fn10003(m, b+672)
	a = m.M
	if fa == 0 {
		goto o
	}
	goto Q
bm:
	*(*uint16)(unsafe.Add(a, uint32(y)+6)) = uint16(aL)
	goto bn
p:
	cj = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cj
	Fn10157(m, b+3408, b+544, 105560, 4144920)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	jS = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = jS
	jT = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = jT
	li = *(*float64)(unsafe.Add(a, uint32(b)+3504))
	jU = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	Fn9120(m, b+3296, 2)
	a = m.M
	jV = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = jV
	jW = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = jW
	lj = *(*float64)(unsafe.Add(a, uint32(b)+3376))
	z = d + base.I32_trunc_sat_f64_u(lj)
	*(*uint8)(unsafe.Add(a, uint32(z)+16)) = uint8(jU)
	*(*float64)(unsafe.Add(a, uint32(z)+24)) = li
	fi = 1
	*(*uint16)(unsafe.Add(a, uint32(z))) = uint16(fi)
	aM = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[10])))
	if aM != 0 {
		goto bo
	}
	fj = Fn10115(m, 461832)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = base.F64_convert_i32_u(fj)
	cl = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cl
	jX = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = jX
	jY = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = jY
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = jZ
	Fn9394(m, b+3296, b+528, 2276448, b+512)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
bp:
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = j0
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = j1
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = j2
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = j3
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = j4
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = j5
	Fn9870(m, b+3296, b+496, b+480, b+464)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = j6
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = j7
	goto R
bd:
	if ab == 0 {
		goto p
	}
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = jR
	fg = Fn10003(m, b+560)
	a = m.M
	if fg != 0 {
		goto R
	}
	goto p
bo:
	*(*uint16)(unsafe.Add(a, uint32(z)+6)) = uint16(aM)
	goto bp
be:
	if cm == 0 {
		e = f
		goto d
	}
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = j8
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = j9
	fm = Fn10003(m, b+448)
	a = m.M
	if fm == 0 {
		e = f
		goto d
	}
	goto bf
bj:
	kp = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kp
	kq = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kq
	goto b
at:
	if ct == 0 {
		goto c
	}
	kv = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = kv
	kw = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = kw
	fu = Fn10003(m, b+224)
	a = m.M
	if fu == 0 {
		goto c
	}
	goto au
av:
	kz = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = kz
	kA = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = kA
	Fn9062(m, b+3296, b+208)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	goto aw
ax:
	if cy == 0 {
		goto c
	}
	kH = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = kH
	kI = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = kI
	fA = Fn10003(m, b+112)
	a = m.M
	if fA == 0 {
		goto c
	}
	goto ay
az:
	kV = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kV
	kW = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kW
	goto b
aB:
	cD = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cD
	*(*int64)(unsafe.Add(a, uint32(l0))) = cD
	goto b
}
func Fn2001(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var dr, a, ds, dt, ar, d, as, e, du, dv, dw, at, N, au, av, aw int32
	var ax, ay, az, aA, aB, O, aC, aD, h, dx, aE, dy, dz, dA, P, dB int32
	var dC, dD, aF, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, A, B, aG int32
	var dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, Q, i, dZ, aH, aI int32
	var R, d0, d1, d2, d3, d4, d5, d6, d7, aJ, S, d8, d9, ea, eb, ec int32
	var ed, aK, ee, ef, eg, eh, ei, ej, ek, el, aL, C, D, aM, em, en int32
	var eo, aN, T, f, aO, ep, eq, er, U, es, et, eu, aP, ev, ew, ex int32
	var ey, aQ, V, g, aR, ez, eA, eB, W, eC, eD, eE, aS, aT, eF, eG int32
	var eH, w, x, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU int32
	var eV, eW, aU, E, F, aV, eX, eY, y, j, eZ, aW, aX, X, e0, e1 int32
	var e2, e3, e4, e5, e6, e7, aY, Y, e8, e9, fa, fb, fc, fd, aZ, fe int32
	var ff, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, G, H, a0, a1, fq int32
	var c, a2, a3, a4, fr, fs, ft, fu, a5, fv, fw, fx, fy, k, fz, fA int64
	var fB, fC, l, a6, a7, fD, fE, fF, fG, fH, fI, fJ, fK, a8, a9, fL int64
	var fM, ba, I, bb, fN, fO, fP, fQ, bc, bd, fR, fS, be, fT, fU, bf int64
	var bg, v, bh, fV, fW, fX, fY, bi, fZ, f0, f1, J, f2, f3, f4, f5 int64
	var bj, f6, f7, f8, f9, ga, bk, gb, gc, gd, ge, gf, bl, gg, bm, bn int64
	var gh, gi, gj, gk, gl, gm, bo, bp, gn, gp, bq, br, bs, bt, bu, bv int64
	var gq, gr, gs, gt, gu, gv, bw, bx, gw, gx, gy, gz, gA, gB, gC, gD int64
	var gE, gF, by, bz, Z, gG, bA, gH, gI, bB, aa, ab, bC, gJ, gK, bD int64
	var bE, ac, bF, K, n, bG, bH, bI, gL, gM, bJ, bK, gN, gO, gP, gQ int64
	var gR, gS, gT, gU, gV, bL, ad, gW, bM, gX, gY, bN, bO, bP, o, bQ int64
	var bR, gZ, g0, g1, g2, bS, bT, g3, g4, g5, g6, bU, bV, g7, bW, g8 int64
	var g9, ha, hb, bX, bY, hc, hd, bZ, b0, b1, b2, he, hf, hg, hh, hi int64
	var hj, hk, b3, b4, b5, hl, hm, hn, ho, hp, hq, hr, hs, ht, hu, b6 int64
	var hv, hw, hx, hy, hz, b7, b8, b9, hA, hB, hC, hD, ca, hE, hF, hG int64
	var hH, hI, hJ, hK, ae, cb, cc, cd, hL, hM, ce, cf, p, hN, hO, hP int64
	var hQ, q, cg, ch, hR, hS, hT, hU, hV, hW, hX, af, ci, cj, ck, hY int64
	var hZ, cl, cm, r, h0, h1, h2, h3, s, cn, co, h4, h5, h6, h7, h8 int64
	var cp, cq, h9, cr, ia, ib, ic, cs, ct, id, ie, cu, cv, cw, cx, ig int64
	var ih, cy, cz, ii, ij, ik, il, im, in, io, ip, iq, cA, cB, ir, is int64
	var it, iu, iv, cC, cD, iw, ix, ag, iy, iz, iA, iB, iC, iD, iE, iF int64
	var iG, iH, cE, cF, iI, iJ, iK, iL, iM, iN, iO, iP, iQ, cG, cH, iR int64
	var iS, iT, iU, iV, cI, cJ, iW, iX, ah, iY, iZ, i0, i1, cK, i2, i3 int64
	var i4, i5, i6, cL, cM, i7, cN, i8, i9, ja, cO, ai, aj, cP, jb, jc int64
	var cQ, cR, ak, cS, L, t, al, cT, jd, je, cU, cV, cW, jf, jg, jh int64
	var ji, jj, jk, jl, jm, jn, jo, jp, jq, cX, cY, jr, cZ, js, jt, ju int64
	var am, c0, c1, u, c2, c3, jv, jw, jx, jy, c4, c5, jz, jA, jB, jC int64
	var c6, c7, jD, c8, jE, jF, jG, jH, jI, c9, jJ, jK, jL, jM, da, db int64
	var jN, jO, jP, jQ, jR, jS, jT, jU, jV, jW, jX, jY, jZ, j0, j1, j2 int64
	var j3, j4, dc, dd, j5, j6, an, j7, j8, j9, ka, kb, kc, kd, ke, kf int64
	var kg, kh, ki, kj, kk, kl, km, kn, ko, kp, kq, kr, ks, kt, ku, de int64
	var df, kv, kw, ao, kx, ky, dg, kz, kA, kB, kC, kD int64
	var z, kE, kF, kG, kH, dh, di, kI, kJ, kK, kL, kM, kN, kO, kP, dj float64
	var kQ, kR, ap, kS, kT, kU, aq, kV, kW, kX, kY, kZ, dk, k0, dl, k1 float64
	var k2, k3, dm, dn, k4, k5, k6, do, dp, k7, k8, dq, k9, la float64
	dr = m.G0
	a = dr - 5648
	m.G0 = a
	if 33030144 <= uint32(a+3584) {
		goto B
	}
	ds = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(ds-(a+3584)) < 131073 {
		goto B
	}
	Fn8678(m, a+3584)
	b = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
B:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3576)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3568)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3448)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3440)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3432)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3424)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3416)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3408)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3400)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3392)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3384)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3376)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3368)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3360)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3352)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3344)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3336)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3328)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3320)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3312)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3304)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3296)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3288)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3280)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3264)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3256)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3248)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3232)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3216)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3200)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3184)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3152)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3136)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3120)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3088)) = c
	ar = 0
	d = *(*int32)(unsafe.Add(b, _consts[1]))
	as = Fn10106(m, ar, 2)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(d+as))) = ar
	a2 = 37
	*(*int64)(unsafe.Add(b, uint32(a)+3544)) = a2
	z = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(b, uint32(a)+3536)) = z
	e = d + l1
	a3 = int64(*(*uint8)(unsafe.Add(b, uint32(e)+256)))
	*(*int64)(unsafe.Add(b, uint32(a)+3512)) = a2
	*(*int64)(unsafe.Add(b, uint32(a)+3528)) = a3
	kE = *(*float64)(unsafe.Add(b, uint32(e)+248))
	*(*float64)(unsafe.Add(b, uint32(a)+3520)) = kE
	*(*float64)(unsafe.Add(b, uint32(a)+3504)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+3560)) = 72
	*(*int64)(unsafe.Add(b, uint32(a)+3072)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3080)) = c
	*(*float64)(unsafe.Add(b, uint32(a)+3552)) = base.F64_convert_i32_u(as)
	a4 = int64(*(*uint8)(unsafe.Add(b, uint32(e)+uint32(_consts[11]))))
	kF = *(*float64)(unsafe.Add(b, uint32(e)+uint32(_consts[12])))
	*(*float64)(unsafe.Add(b, uint32(a)+3488)) = kF
	*(*int64)(unsafe.Add(b, uint32(a)+3496)) = a4
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = a3
	fr = *(*int64)(unsafe.Add(b, uint32(a)+3520))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = fr
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = c
	fs = *(*int64)(unsafe.Add(b, uint32(l2)))
	ft = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	fu = *(*int64)(unsafe.Add(b, uint32(a)+3488))
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = fu
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = a4
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = ft
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = fs
	Fn9876(m, a+3472, a+2080, a+2064, a+2048, a+2032)
	b = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	a5 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3464)) = a5
	*(*int64)(unsafe.Add(b, uint32(a)+3456)) = a5
	dv = *(*int32)(unsafe.Add(b, uint32(a)+3480))
	if dv == 72 {
		goto R
	}
	fv = *(*int64)(unsafe.Add(b, uint32(a)+3480))
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = fv
	fw = *(*int64)(unsafe.Add(b, uint32(a)+3472))
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = fw
	Fn9115(m, a+3456, a+2016)
	b = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	fx = *(*int64)(unsafe.Add(b, uint32(a)+3464))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = fx
	fy = *(*int64)(unsafe.Add(b, uint32(a)+3456))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = fy
	Fn10116(m, a+2000)
	b = m.M
R:
	kG = *(*float64)(unsafe.Add(b, uint32(a)+3472))
	at = base.I32_trunc_sat_f64_u(kG)
	N = d + at
	au = a + 2368
	av = a + 2336
	aw = a + 2448
	ax = a + 2416
	ay = a + 2576
	az = a + 2544
	aA = a + 2656
	aB = a + 2624
	O = int32(*(*uint8)(unsafe.Add(b, _consts[5])))
	aC = a + 2848
	aD = a + 2896
	h = 0
C:
	dx = *(*int32)(unsafe.Add(b, uint32(a)+3480))
	if dx != 72 {
		goto S
	}
	aE = *(*int32)(unsafe.Add(b, uint32(N)))
	if aE <= h {
		goto b
	}
	if uint32(aE) <= uint32(h) {
		goto c
	}
	dy = *(*int32)(unsafe.Add(b, uint32(N)+8))
	if uint32(dy) <= uint32(h) {
		goto c
	}
	dz = *(*int32)(unsafe.Add(b, uint32(N)+4))
	k = *(*int64)(unsafe.Add(b, uint32(d+dz+h<<3)))
	if k == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(k) {
		goto T
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = k
d:
	Z = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+3432)) = Z
	gG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3424)) = gG
	if base.I32_wrap_i64(Z) != 0 {
		bB = Z
		goto U
	}
	*(*float64)(unsafe.Add(b, uint32(a)+3056)) = base.F64_convert_i32_u(at)
	bA = 72
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = bA
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = bA
	gH = *(*int64)(unsafe.Add(b, uint32(a)+3056))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = gH
	Fn9424(m, a+3424, a+1440, h)
	b = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	gI = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	bB = gI
U:
	aa = bB
	Q = h + 1
V:
	aq = *(*float64)(unsafe.Add(b, uint32(a)+3424))
	*(*float64)(unsafe.Add(b, uint32(a)+3440)) = aq
	ab = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3424)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+3432)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+3448)) = aa
	i = base.I32_wrap_i64(aa)
	if uint32(i+-80) < 12 {
		bG = ab
		goto D
	}
	bC = 0
	if i == 72 {
		K = bC
		goto E
	}
	if i == 195 {
		K = bC
		goto E
	}
	gJ = *(*int64)(unsafe.Add(b, uint32(a)+3440))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = gJ
	gK = *(*int64)(unsafe.Add(b, uint32(a)+3448))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = gK
	Fn9115(m, a+5632, a+1424)
	b = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+3432)) = bD
	bE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3424)) = bE
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = bE
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = bD
	Fn10116(m, a+1408)
	b = m.M
	kV = *(*float64)(unsafe.Add(b, uint32(a)+3424))
	aH = base.I32_trunc_sat_f64_u(kV)
	ac = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	bF = ac & 4294967295
	if bF != 0 {
		goto F
	}
	if aH != 0 {
		goto F
	}
	K = ac
E:
	if i != 72 {
		bG = K
		goto D
	}
	aI = base.I32_trunc_sat_f64_u(aq)
	R = d + aI
	d0 = *(*int32)(unsafe.Add(b, uint32(R)))
	if d0 == 0 {
		goto e
	}
	d1 = *(*int32)(unsafe.Add(b, uint32(R)+8))
	if d1 == 0 {
		goto e
	}
	d2 = *(*int32)(unsafe.Add(b, uint32(R)+4))
	n = *(*int64)(unsafe.Add(b, uint32(d+d2)))
	if n == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(n) {
		goto W
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = n
f:
	ad = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+3400)) = ad
	gW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3392)) = gW
	if base.I32_wrap_i64(ad) != 0 {
		bN = ad
		goto X
	}
	*(*float64)(unsafe.Add(b, uint32(a)+3024)) = base.F64_convert_i32_u(aI)
	bM = 72
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = bM
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = bM
	gX = *(*int64)(unsafe.Add(b, uint32(a)+3024))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = gX
	Fn9424(m, a+3392, a+1392, 0)
	b = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	gY = *(*int64)(unsafe.Add(b, uint32(a)+3400))
	bN = gY
X:
	kZ = *(*float64)(unsafe.Add(b, uint32(a)+3392))
	bO = bN
	bP = K
	dk = kZ
Y:
	*(*int64)(unsafe.Add(b, uint32(a)+3416)) = bO
	*(*float64)(unsafe.Add(b, uint32(a)+3408)) = dk
	if i != 72 {
		goto Z
	}
	aJ = base.I32_trunc_sat_f64_u(aq)
	S = d + aJ
	d8 = *(*int32)(unsafe.Add(b, uint32(S)))
	if uint32(d8) < 2 {
		goto g
	}
	d9 = *(*int32)(unsafe.Add(b, uint32(S)+8))
	if uint32(d9) <= 1 {
		goto g
	}
	ea = *(*int32)(unsafe.Add(b, uint32(S)+4))
	o = *(*int64)(unsafe.Add(b, uint32(d+ea)+8))
	if o == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(o) {
		goto aa
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = o
h:
	bV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+3368)) = bV
	g7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3360)) = g7
	if base.I32_wrap_i64(bV) != 0 {
		goto ab
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2976)) = base.F64_convert_i32_u(aJ)
	bW = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = bW
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = bW
	g8 = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = g8
	Fn9424(m, a+3360, a+1216, 1)
	b = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
ab:
	g9 = *(*int64)(unsafe.Add(b, uint32(a)+3368))
	*(*int64)(unsafe.Add(b, uint32(a)+3400)) = g9
	ha = *(*int64)(unsafe.Add(b, uint32(a)+3360))
	*(*int64)(unsafe.Add(b, uint32(a)+3392)) = ha
G:
	hb = *(*int64)(unsafe.Add(b, uint32(a)+3400))
	k0 = *(*float64)(unsafe.Add(b, uint32(a)+3392))
	aK = 0
	bX = hb
	bY = bP
	dl = k0
ac:
	*(*int64)(unsafe.Add(b, uint32(a)+3384)) = bX
	*(*float64)(unsafe.Add(b, uint32(a)+3376)) = dl
	if bY != 0 {
		goto ad
	}
	if aK == 0 {
		goto ae
	}
ad:
	Fn10117(m)
	b = m.M
	hc = *(*int64)(unsafe.Add(b, uint32(a)+3424))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = hc
	hd = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = hd
	Fn9116(m, a+5632, a+1200)
	b = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
ae:
	k1 = *(*float64)(unsafe.Add(b, uint32(a)+3552))
	ef = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(k1))+12))
	if ef == 0 {
		goto af
	}
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+3368)) = bZ
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+3360)) = b0
	b1 = 4682411004372451328
	*(*int64)(unsafe.Add(b, uint32(a)+2928)) = b1
	b2 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = b2
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = b0
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = bZ
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = b1
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = b2
	Fn9303(m, a+3344, a+1184, a+1168, -378767545)
	b = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	he = *(*int64)(unsafe.Add(b, uint32(a)+3416))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = he
	hf = *(*int64)(unsafe.Add(b, uint32(a)+3408))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = hf
	Fn10157(m, a+3328, a+1152, 111736, 5914248)
	b = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	hg = *(*int64)(unsafe.Add(b, uint32(a)+3336))
	if hg&4294967167 != 67 {
		goto ag
	}
	hh = *(*int64)(unsafe.Add(b, uint32(a)+3336))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = hh
	hi = *(*int64)(unsafe.Add(b, uint32(a)+3328))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = hi
ah:
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+3320)) = b3
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3312)) = b4
	*(*int64)(unsafe.Add(b, uint32(aD))) = b4
	*(*int64)(unsafe.Add(b, uint32(aD)+8)) = b3
	b5 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2888)) = b5
	*(*int64)(unsafe.Add(b, uint32(a)+2880)) = 4693603757865304064
	*(*int64)(unsafe.Add(b, uint32(a)+2920)) = b5
	*(*int64)(unsafe.Add(b, uint32(a)+2912)) = 4687607021447413760
	Fn10143(m, a+3296, 3, a+2880)
	b = m.M
	hl = *(*int64)(unsafe.Add(b, uint32(a)+3344))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = hl
	hm = *(*int64)(unsafe.Add(b, uint32(a)+3352))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = hm
	hn = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = hn
	ho = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = ho
	hp = *(*int64)(unsafe.Add(b, uint32(a)+3296))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = hp
	hq = *(*int64)(unsafe.Add(b, uint32(a)+3304))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = hq
	Fn9870(m, a+5632, a+1120, a+1104, a+1088)
	b = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	hr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+3400)) = hr
	hs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3392)) = hs
ai:
	hJ = *(*int64)(unsafe.Add(b, uint32(a)+3376))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = hJ
	hK = *(*int64)(unsafe.Add(b, uint32(a)+3384))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = hK
	Fn10157(m, a+5632, a+992, 726584, 5914392)
	b = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+3400)) = ae
	cb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3392)) = cb
	cc = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3344)) = cc
	*(*int64)(unsafe.Add(b, uint32(a)+3352)) = cc
	*(*int64)(unsafe.Add(b, uint32(a)+3368)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+3360)) = cb
	cd = ae & 4294967295
	if cd == 72 {
		goto aj
	}
	hL = *(*int64)(unsafe.Add(b, uint32(a)+3392))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = hL
	hM = *(*int64)(unsafe.Add(b, uint32(a)+3400))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = hM
	Fn9115(m, a+5632, a+976)
	b = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+3352)) = ce
	cf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3344)) = cf
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = cf
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = ce
	Fn10116(m, a+960)
	b = m.M
aj:
	k2 = *(*float64)(unsafe.Add(b, uint32(a)+3360))
	aN = base.I32_trunc_sat_f64_u(k2)
	T = d + aN
	f = 0
H:
	if cd != 72 {
		goto ak
	}
	aO = *(*int32)(unsafe.Add(b, uint32(T)))
	if aO <= f {
		goto i
	}
	if uint32(aO) <= uint32(f) {
		goto j
	}
	ep = *(*int32)(unsafe.Add(b, uint32(T)+8))
	if uint32(ep) <= uint32(f) {
		goto j
	}
	eq = *(*int32)(unsafe.Add(b, uint32(T)+4))
	p = *(*int64)(unsafe.Add(b, uint32(d+eq+f<<3)))
	if p == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(p) {
		goto al
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = p
k:
	cM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+3304)) = cM
	i7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3296)) = i7
	if base.I32_wrap_i64(cM) != 0 {
		goto am
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2800)) = base.F64_convert_i32_u(aN)
	cN = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = cN
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = cN
	i8 = *(*int64)(unsafe.Add(b, uint32(a)+2800))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = i8
	Fn9424(m, a+5632, a+480, f)
	b = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	i9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+3304)) = i9
	ja = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3296)) = ja
am:
	y = f + 1
l:
	cO = *(*int64)(unsafe.Add(b, uint32(a)+3296))
	*(*int64)(unsafe.Add(b, uint32(a)+3312)) = cO
	*(*int64)(unsafe.Add(b, uint32(a)+3328)) = cO
	ai = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3296)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(a)+3304))
	*(*int64)(unsafe.Add(b, uint32(a)+3304)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+3320)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+3336)) = aj
	dq = *(*float64)(unsafe.Add(b, uint32(a)+3312))
	j = base.I32_wrap_i64(aj)
	if uint32(j+-80) < 12 {
		al = ai
		goto I
	}
	cP = 0
	if j == 72 {
		L = cP
		goto J
	}
	if j == 195 {
		L = cP
		goto J
	}
	jb = *(*int64)(unsafe.Add(b, uint32(a)+3312))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = jb
	jc = *(*int64)(unsafe.Add(b, uint32(a)+3320))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = jc
	Fn9115(m, a+5632, a+464)
	b = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+3304)) = cQ
	cR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3296)) = cR
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = cR
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = cQ
	Fn10116(m, a+448)
	b = m.M
	k9 = *(*float64)(unsafe.Add(b, uint32(a)+3296))
	aW = base.I32_trunc_sat_f64_u(k9)
	ak = *(*int64)(unsafe.Add(b, uint32(a)+3304))
	cS = ak & 4294967295
	if cS != 0 {
		goto K
	}
	if aW != 0 {
		goto K
	}
	L = ak
J:
	if j != 72 {
		al = L
		goto I
	}
	aX = base.I32_trunc_sat_f64_u(dq)
	X = d + aX
	e0 = *(*int32)(unsafe.Add(b, uint32(X)))
	if e0 == 0 {
		goto m
	}
	e1 = *(*int32)(unsafe.Add(b, uint32(X)+8))
	if e1 == 0 {
		goto m
	}
	e2 = *(*int32)(unsafe.Add(b, uint32(X)+4))
	t = *(*int64)(unsafe.Add(b, uint32(d+e2)))
	if t == 0 {
		goto m
	}
	if 18444492273895866367 < uint64(t) {
		goto an
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = t
n:
	cY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = cY
	jr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3232)) = jr
	if base.I32_wrap_i64(cY) != 0 {
		goto ao
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2768)) = base.F64_convert_i32_u(aX)
	cZ = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = cZ
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = cZ
	js = *(*int64)(unsafe.Add(b, uint32(a)+2768))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = js
	Fn9424(m, a+3232, a+432, 0)
	b = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
ao:
	jt = *(*int64)(unsafe.Add(b, uint32(a)+3240))
	*(*int64)(unsafe.Add(b, uint32(a)+3256)) = jt
	ju = *(*int64)(unsafe.Add(b, uint32(a)+3232))
	*(*int64)(unsafe.Add(b, uint32(a)+3248)) = ju
	am = L
L:
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+3256))
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = c0
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+3248))
	*(*int64)(unsafe.Add(b, uint32(a)+3264)) = c1
	*(*int64)(unsafe.Add(b, uint32(a)+3280)) = c1
	*(*int64)(unsafe.Add(b, uint32(a)+3288)) = c0
	if j != 72 {
		goto ap
	}
	aY = base.I32_trunc_sat_f64_u(dq)
	Y = d + aY
	e8 = *(*int32)(unsafe.Add(b, uint32(Y)))
	if uint32(e8) < 2 {
		goto o
	}
	e9 = *(*int32)(unsafe.Add(b, uint32(Y)+8))
	if uint32(e9) <= 1 {
		goto o
	}
	fa = *(*int32)(unsafe.Add(b, uint32(Y)+4))
	u = *(*int64)(unsafe.Add(b, uint32(d+fa)+8))
	if u == 0 {
		goto o
	}
	if 18444492273895866367 < uint64(u) {
		goto aq
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = u
p:
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = c7
	jD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3216)) = jD
	if base.I32_wrap_i64(c7) != 0 {
		goto ar
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2720)) = base.F64_convert_i32_u(aY)
	c8 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = c8
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = c8
	jE = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = jE
	Fn9424(m, a+3216, a+256, 1)
	b = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
ar:
	jF = *(*int64)(unsafe.Add(b, uint32(a)+3224))
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = jF
	jG = *(*int64)(unsafe.Add(b, uint32(a)+3216))
	*(*int64)(unsafe.Add(b, uint32(a)+3232)) = jG
M:
	jH = *(*int64)(unsafe.Add(b, uint32(a)+3240))
	*(*int64)(unsafe.Add(b, uint32(a)+3256)) = jH
	jI = *(*int64)(unsafe.Add(b, uint32(a)+3232))
	*(*int64)(unsafe.Add(b, uint32(a)+3248)) = jI
	aZ = 0
	c9 = am
as:
	if c9 != 0 {
		goto at
	}
	if aZ == 0 {
		goto au
	}
at:
	Fn10117(m)
	b = m.M
	jJ = *(*int64)(unsafe.Add(b, uint32(a)+3296))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = jJ
	jK = *(*int64)(unsafe.Add(b, uint32(a)+3304))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = jK
	Fn9116(m, a+5632, a+240)
	b = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
au:
	jL = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+3232)) = jL
	jM = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = jM
	la = *(*float64)(unsafe.Add(b, uint32(a)+3232))
	ff = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(la))+12))
	if ff == 0 {
		goto av
	}
	da = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = da
	db = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+3200)) = db
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = db
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = da
	Fn10157(m, a+3184, a+224, 111680, 5914464)
	b = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	jN = *(*int64)(unsafe.Add(b, uint32(a)+3192))
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = jN
	jO = *(*int64)(unsafe.Add(b, uint32(a)+3184))
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = jO
	jP = *(*int64)(unsafe.Add(b, uint32(a)+3280))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = jP
	jQ = *(*int64)(unsafe.Add(b, uint32(a)+3288))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = jQ
	Fn5507(m, a+3152, l1, a+208)
	b = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	jR = *(*int64)(unsafe.Add(b, uint32(a)+3160))
	if jR&4294967167 != 67 {
		goto aw
	}
	jS = *(*int64)(unsafe.Add(b, uint32(a)+3160))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = jS
	jT = *(*int64)(unsafe.Add(b, uint32(a)+3152))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = jT
ax:
	jW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = jW
	jX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3136)) = jX
	jY = *(*int64)(unsafe.Add(b, uint32(a)+3248))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = jY
	jZ = *(*int64)(unsafe.Add(b, uint32(a)+3256))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = jZ
	Fn5507(m, a+3120, l1, a+176)
	b = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	j0 = *(*int64)(unsafe.Add(b, uint32(a)+3128))
	if j0&4294967167 != 67 {
		goto ay
	}
	j1 = *(*int64)(unsafe.Add(b, uint32(a)+3128))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = j1
	j2 = *(*int64)(unsafe.Add(b, uint32(a)+3120))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = j2
az:
	dc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = dc
	dd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = dd
	j5 = *(*int64)(unsafe.Add(b, uint32(a)+3136))
	*(*int64)(unsafe.Add(b, uint32(aB))) = j5
	j6 = *(*int64)(unsafe.Add(b, uint32(a)+3144))
	*(*int64)(unsafe.Add(b, uint32(aB)+8)) = j6
	*(*int64)(unsafe.Add(b, uint32(aA))) = dd
	*(*int64)(unsafe.Add(b, uint32(aA)+8)) = dc
	an = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = 4695735642192084992
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = 4695735710911561728
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = an
	Fn10143(m, a+3088, 5, a+2608)
	b = m.M
	j7 = *(*int64)(unsafe.Add(b, uint32(a)+3184))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = j7
	j8 = *(*int64)(unsafe.Add(b, uint32(a)+3192))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = j8
	j9 = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = j9
	ka = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = ka
	kb = *(*int64)(unsafe.Add(b, uint32(a)+3088))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = kb
	kc = *(*int64)(unsafe.Add(b, uint32(a)+3096))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = kc
	Fn9870(m, a+5632, a+144, a+128, a+112)
	b = m.M
	fl = m.ExcPending
	if fl == 0 {
		kd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
		*(*int64)(unsafe.Add(b, uint32(a)+3224)) = kd
		ke = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
		*(*int64)(unsafe.Add(b, uint32(a)+3216)) = ke
		f = y
		goto H
	}
a:
	return
c:
	bz = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = bz
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = bz
	goto d
b:
	fG = *(*int64)(unsafe.Add(b, uint32(a)+3464))
	if fG != 0 {
		goto aA
	}
	kI = *(*float64)(unsafe.Add(b, uint32(a)+3456))
	if base.I32_trunc_sat_f64_u(kI) == 0 {
		goto aB
	}
aA:
	Fn10117(m)
	b = m.M
	fH = *(*int64)(unsafe.Add(b, uint32(a)+3456))
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = fH
	fI = *(*int64)(unsafe.Add(b, uint32(a)+3464))
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = fI
	Fn9116(m, a+5632, a+1952)
	b = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
aB:
	fJ = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+3536)) = fJ
	fK = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+3544)) = fK
	kJ = *(*float64)(unsafe.Add(b, uint32(a)+3536))
	dG = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(kJ))+12))
	if dG == 0 {
		goto aC
	}
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+3512)) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+3504)) = a9
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = a9
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = a8
	Fn10157(m, a+3488, a+1936, 111680, 5914968)
	b = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3464)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+3456)) = z
	fL = *(*int64)(unsafe.Add(b, uint32(a)+3496))
	*(*int64)(unsafe.Add(b, uint32(a)+3480)) = fL
	fM = *(*int64)(unsafe.Add(b, uint32(a)+3488))
	*(*int64)(unsafe.Add(b, uint32(a)+3472)) = fM
	ba = int64(*(*uint8)(unsafe.Add(b, uint32(e)+256)))
	*(*int64)(unsafe.Add(b, uint32(a)+3448)) = ba
	kK = *(*float64)(unsafe.Add(b, uint32(e)+248))
	*(*float64)(unsafe.Add(b, uint32(a)+3440)) = kK
	I = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = I
	bb = int64(*(*uint8)(unsafe.Add(b, uint32(e)+uint32(_consts[15]))))
	kL = *(*float64)(unsafe.Add(b, uint32(e)+uint32(_consts[16])))
	*(*float64)(unsafe.Add(b, uint32(a)+3424)) = kL
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = ba
	fN = *(*int64)(unsafe.Add(b, uint32(a)+3440))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = fN
	*(*int64)(unsafe.Add(b, uint32(a)+3432)) = bb
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = I
	fO = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	fP = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = bb
	fQ = *(*int64)(unsafe.Add(b, uint32(a)+3424))
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = fQ
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = fP
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = fO
	Fn9876(m, a+3568, a+1920, a+1904, a+1888, a+1872)
	b = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	if bc == 0 {
		goto aD
	}
	if bc != 7 {
		goto N
	}
	kM = *(*float64)(unsafe.Add(b, uint32(a)+3568))
	if base.I32_trunc_sat_f64_u(kM) != 0 {
		goto N
	}
aD:
	bd = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = bd
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = bd
aE:
	ge = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = ge
	gf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = gf
	Fn9072(m, a+2272, a+1840)
	b = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
aF:
	bl = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = bl
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = 0
	gg = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = gg
	kT = *(*float64)(unsafe.Add(b, uint32(a)+2272))
	*(*float64)(unsafe.Add(b, uint32(a)+2240)) = kT
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = bl
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = 4695735985789468672
	Fn10143(m, a+5632, 3, a+2224)
	b = m.M
	bm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+3400)) = bm
	bn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3392)) = bn
	gh = *(*int64)(unsafe.Add(b, uint32(a)+3488))
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = gh
	gi = *(*int64)(unsafe.Add(b, uint32(a)+3496))
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = gi
	gj = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = gj
	gk = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = gk
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = bn
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = bm
	Fn9870(m, a+3520, a+1824, a+1808, a+1792)
	b = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
aG:
	gl = *(*int64)(unsafe.Add(b, _consts[17]))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = gl
	gm = *(*int64)(unsafe.Add(b, _consts[18]))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = gm
	Fn10157(m, a+3536, a+1632, 97312, 5915184)
	b = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(b, uint32(a)+3544))
	*(*int64)(unsafe.Add(b, uint32(a)+3528)) = bo
	bp = *(*int64)(unsafe.Add(b, uint32(a)+3536))
	*(*int64)(unsafe.Add(b, uint32(a)+3520)) = bp
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = bp
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = bo
	Fn10157(m, a+3504, a+1616, 434200, 5915256)
	b = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	gn = *(*int64)(unsafe.Add(b, uint32(a)+3512))
	*(*int64)(unsafe.Add(b, uint32(a)+3496)) = gn
	gp = *(*int64)(unsafe.Add(b, uint32(a)+3504))
	*(*int64)(unsafe.Add(b, uint32(a)+3488)) = gp
	kU = *(*float64)(unsafe.Add(b, uint32(a)+3552))
	dT = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(kU))+12))
	if dT == 0 {
		goto aH
	}
	bq = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+3464)) = bq
	br = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+3456)) = br
	bs = 4681420344395825152
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = bs
	bt = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = bt
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = br
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = bq
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = bs
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = bt
	Fn9303(m, a+3440, a+1600, a+1584, -2121884290)
	b = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	bu = 4681420894151639040
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = bu
	bv = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = bv
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = bu
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = bv
	gq = *(*int64)(unsafe.Add(b, uint32(a)+3440))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = gq
	gr = *(*int64)(unsafe.Add(b, uint32(a)+3448))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = gr
	gs = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = gs
	gt = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = gt
	Fn9870(m, a+5632, a+1568, a+1552, a+1536)
	b = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	gu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+3480)) = gu
	gv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3472)) = gv
aI:
	gA = *(*int64)(unsafe.Add(b, uint32(a)+3504))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = gA
	gB = *(*int64)(unsafe.Add(b, uint32(a)+3512))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = gB
	gC = *(*int64)(unsafe.Add(b, uint32(a)+3536))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = gC
	gD = *(*int64)(unsafe.Add(b, uint32(a)+3544))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = gD
	gE = *(*int64)(unsafe.Add(b, uint32(a)+3472))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = gE
	gF = *(*int64)(unsafe.Add(b, uint32(a)+3480))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = gF
	Fn9870(m, a+5632, a+1488, a+1472, a+1456)
	b = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	by = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = by
	*(*int64)(unsafe.Add(b, uint32(l0))) = by
	m.G0 = a + 5648
	return
S:
	fz = *(*int64)(unsafe.Add(b, uint32(a)+3456))
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = fz
	fA = *(*int64)(unsafe.Add(b, uint32(a)+3464))
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = fA
	Fn9207(m, a+5632, a+1984)
	b = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	fB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+3432)) = fB
	fC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3424)) = fC
	kH = *(*float64)(unsafe.Add(b, uint32(a)+3456))
	P = d + base.I32_trunc_sat_f64_u(kH)
	dB = *(*int32)(unsafe.Add(b, uint32(P)))
	if uint32(dB) < 3 {
		goto q
	}
	dC = *(*int32)(unsafe.Add(b, uint32(P)+8))
	if uint32(dC) <= 2 {
		goto q
	}
	dD = *(*int32)(unsafe.Add(b, uint32(P)+4))
	l = *(*int64)(unsafe.Add(b, uint32(d+dD)+16))
	if l == 0 {
		goto q
	}
	if 18444492273895866367 < uint64(l) {
		goto aJ
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = l
r:
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	if 1 < uint64(a7+-1) {
		goto aK
	}
	dh = *(*float64)(unsafe.Add(b, uint32(a)+3040))
	di = float64(0)
	if base.F64_gt(dh, di)|base.F64_lt(dh, di) != 1 {
		goto s
	}
	goto b
T:
	if k&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto d
q:
	a6 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = a6
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = a6
	goto r
aJ:
	if l&4398046511104 != 0 {
		aF = a + 3040
		*(*int64)(unsafe.Add(b, uint32(aF)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(aF))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto r
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+3040)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto r
s:
	fF = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	aa = fF
	Q = h
	goto V
aK:
	if a7 == 0 {
		goto s
	}
	fD = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = fD
	fE = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = fE
	dE = Fn10003(m, a+1968)
	b = m.M
	if dE != 0 {
		goto b
	}
	goto s
aC:
	bf = 37
	*(*int64)(unsafe.Add(b, uint32(a)+3512)) = bf
	*(*float64)(unsafe.Add(b, uint32(a)+3504)) = z
	bg = int64(*(*uint8)(unsafe.Add(b, uint32(e)+256)))
	*(*int64)(unsafe.Add(b, uint32(a)+3480)) = bf
	*(*int64)(unsafe.Add(b, uint32(a)+3496)) = bg
	kO = *(*float64)(unsafe.Add(b, uint32(e)+248))
	*(*float64)(unsafe.Add(b, uint32(a)+3488)) = kO
	*(*float64)(unsafe.Add(b, uint32(a)+3472)) = z
	v = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = v
	bh = int64(*(*uint8)(unsafe.Add(b, uint32(e)+uint32(_consts[15]))))
	*(*int64)(unsafe.Add(b, uint32(a)+3464)) = bh
	kP = *(*float64)(unsafe.Add(b, uint32(e)+uint32(_consts[16])))
	*(*float64)(unsafe.Add(b, uint32(a)+3456)) = kP
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = bg
	fV = *(*int64)(unsafe.Add(b, uint32(a)+3488))
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = fV
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = v
	fW = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	fX = *(*int64)(unsafe.Add(b, uint32(l2)))
	fY = *(*int64)(unsafe.Add(b, uint32(a)+3456))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = fY
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = bh
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = fX
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = fW
	Fn9876(m, a+3568, a+1776, a+1760, a+1744, a+1728)
	b = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	dj = float64(0)
	bi = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	if bi == 0 {
		J = v
		ap = dj
		goto O
	}
	if bi != 7 {
		goto aL
	}
	kQ = *(*float64)(unsafe.Add(b, uint32(a)+3568))
	if base.I32_trunc_sat_f64_u(kQ) == 0 {
		J = v
		ap = dj
		goto O
	}
aL:
	fZ = *(*int64)(unsafe.Add(b, uint32(a)+3568))
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = fZ
	f0 = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = f0
	Fn10157(m, a+5632, a+1712, 111736, 5915112)
	b = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	f1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	kR = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	J = f1
	ap = kR
O:
	*(*float64)(unsafe.Add(b, uint32(a)+3440)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+3448)) = J
	if J&4294967167 != 67 {
		goto aM
	}
	f2 = *(*int64)(unsafe.Add(b, uint32(a)+3448))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = f2
	f3 = *(*int64)(unsafe.Add(b, uint32(a)+3440))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = f3
aN:
	bj = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = bj
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = 0
	f6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = f6
	kS = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*float64)(unsafe.Add(b, uint32(a)+2176)) = kS
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = bj
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = 4695735985789468672
	Fn10143(m, a+5632, 3, a+2160)
	b = m.M
	f7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+3432)) = f7
	f8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3424)) = f8
	dN = int32(*(*uint8)(unsafe.Add(b, _consts[5])))
	A = Fn10049(m, dN, 72)
	b = m.M
	B = d + A
	*(*int64)(unsafe.Add(b, uint32(B)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(B)+4)) = A + 16
	aG = 0
	*(*int32)(unsafe.Add(b, uint32(B))) = aG
	f9 = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = f9
	ga = *(*int64)(unsafe.Add(b, uint32(a)+3424))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = ga
	Fn10109(m, A, aG, a+1680)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(B))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2144)) = base.F64_convert_i32_u(A)
	bk = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = bk
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = bk
	gb = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = gb
	gc = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = gc
	gd = *(*int64)(unsafe.Add(b, uint32(a)+2144))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = gd
	Fn9301(m, a+3520, a+1664, a+1648)
	b = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	goto aG
N:
	fR = *(*int64)(unsafe.Add(b, uint32(a)+3568))
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = fR
	fS = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = fS
	Fn10157(m, a+5632, a+1856, 111736, 5915040)
	b = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	kN = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	be = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = be
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = kN
	if be&4294967167 != 67 {
		goto aE
	}
	fT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = fT
	fU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = fU
	goto aF
aM:
	f4 = *(*int64)(unsafe.Add(b, uint32(a)+3448))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = f4
	f5 = *(*int64)(unsafe.Add(b, uint32(a)+3440))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = f5
	Fn9072(m, a+5632, a+1696)
	b = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	goto aN
aH:
	bw = 4681420894151639040
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = bw
	bx = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = bx
	gw = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = gw
	gx = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = gx
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = bw
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = bx
	Fn9192(m, a+5632, a+1520, a+1504)
	b = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	gy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+3480)) = gy
	gz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3472)) = gz
	goto aI
e:
	bL = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = bL
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = bL
	goto f
F:
	gQ = *(*int64)(unsafe.Add(b, uint32(a)+3424))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = gQ
	gR = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = gR
	Fn9207(m, a+5632, a+1376)
	b = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	gS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+3416)) = gS
	kX = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*float64)(unsafe.Add(b, uint32(a)+3408)) = kX
	gT = *(*int64)(unsafe.Add(b, uint32(a)+3424))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = gT
	gU = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = gU
	Fn9207(m, a+5632, a+1360)
	b = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	gV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	kY = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	aK = base.B2i32(bF == 0) | base.B2i32(aH != 0)
	bX = gV
	bY = ac
	dl = kY
	goto ac
D:
	if i&-129 != 67 {
		goto aO
	}
	bH = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = bH
	bI = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = bI
	gL = *(*int64)(unsafe.Add(b, uint32(a)+3440))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = gL
	gM = *(*int64)(unsafe.Add(b, uint32(a)+3448))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = gM
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = bH
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = bI
	Fn9060(m, a+5632, a+1312, a+1296)
	b = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
aP:
	gP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	kW = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	bO = gP
	bP = bG
	dk = kW
	goto Y
W:
	if n&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto f
aO:
	bJ = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2992)) = bJ
	bK = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = bK
	gN = *(*int64)(unsafe.Add(b, uint32(a)+3440))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = gN
	gO = *(*int64)(unsafe.Add(b, uint32(a)+3448))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = gO
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = bJ
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = bK
	Fn9878(m, a+5632, a+1344, a+1328)
	b = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	goto aP
g:
	bU = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = bU
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = bU
	goto h
Z:
	if i&-129 != 67 {
		goto aQ
	}
	bQ = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = bQ
	bR = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = bR
	gZ = *(*int64)(unsafe.Add(b, uint32(a)+3440))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = gZ
	g0 = *(*int64)(unsafe.Add(b, uint32(a)+3448))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = g0
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = bQ
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = bR
	Fn9060(m, a+5632, a+1248, a+1232)
	b = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	g1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+3400)) = g1
	g2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3392)) = g2
	goto G
aa:
	if o&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto h
aQ:
	bS = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = bS
	bT = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = bT
	g3 = *(*int64)(unsafe.Add(b, uint32(a)+3440))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = g3
	g4 = *(*int64)(unsafe.Add(b, uint32(a)+3448))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = g4
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = bS
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = bT
	Fn9878(m, a+5632, a+1280, a+1264)
	b = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	g5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+3400)) = g5
	g6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3392)) = g6
	goto G
af:
	ht = *(*int64)(unsafe.Add(b, uint32(a)+3408))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = ht
	hu = *(*int64)(unsafe.Add(b, uint32(a)+3416))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = hu
	Fn10157(m, a+5632, a+1072, 111736, 5914320)
	b = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+3368)) = b6
	hv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3360)) = hv
	if b6&4294967167 != 67 {
		goto aR
	}
	hw = *(*int64)(unsafe.Add(b, uint32(a)+3368))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = hw
	hx = *(*int64)(unsafe.Add(b, uint32(a)+3360))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = hx
aS:
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+3352)) = b7
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3344)) = b8
	*(*int64)(unsafe.Add(b, uint32(aC))) = b8
	*(*int64)(unsafe.Add(b, uint32(aC)+8)) = b7
	b9 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = b9
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = 4693603757865304064
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = b9
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = 4687607021447413760
	aL = a + 5632
	Fn10143(m, aL, 3, a+2832)
	b = m.M
	hA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+3336)) = hA
	hB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3328)) = hB
	C = Fn10049(m, O, 72)
	b = m.M
	D = d + C
	*(*int64)(unsafe.Add(b, uint32(D)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(D)+4)) = C + 16
	aM = 0
	*(*int32)(unsafe.Add(b, uint32(D))) = aM
	hC = *(*int64)(unsafe.Add(b, uint32(a)+3336))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = hC
	hD = *(*int64)(unsafe.Add(b, uint32(a)+3328))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = hD
	Fn10109(m, C, aM, a+1040)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(D))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2816)) = base.F64_convert_i32_u(C)
	ca = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = ca
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = ca
	hE = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = hE
	hF = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = hF
	hG = *(*int64)(unsafe.Add(b, uint32(a)+2816))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = hG
	Fn9301(m, aL, a+1024, a+1008)
	b = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	hH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+3400)) = hH
	hI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3392)) = hI
	goto ai
ag:
	hj = *(*int64)(unsafe.Add(b, uint32(a)+3336))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = hj
	hk = *(*int64)(unsafe.Add(b, uint32(a)+3328))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = hk
	Fn9072(m, a+5632, a+1136)
	b = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	goto ah
aR:
	hy = *(*int64)(unsafe.Add(b, uint32(a)+3368))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = hy
	hz = *(*int64)(unsafe.Add(b, uint32(a)+3360))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = hz
	Fn9072(m, a+5632, a+1056)
	b = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	goto aS
j:
	cL = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = cL
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = cL
	goto k
i:
	hT = *(*int64)(unsafe.Add(b, uint32(a)+3352))
	if hT != 0 {
		goto aT
	}
	k4 = *(*float64)(unsafe.Add(b, uint32(a)+3344))
	if base.I32_trunc_sat_f64_u(k4) == 0 {
		goto aU
	}
aT:
	Fn10117(m)
	b = m.M
	hU = *(*int64)(unsafe.Add(b, uint32(a)+3344))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = hU
	hV = *(*int64)(unsafe.Add(b, uint32(a)+3352))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = hV
	Fn9116(m, a+5632, a+912)
	b = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
aU:
	hW = *(*int64)(unsafe.Add(b, uint32(a)+3376))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = hW
	hX = *(*int64)(unsafe.Add(b, uint32(a)+3384))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = hX
	Fn10157(m, a+5632, a+896, 871496, 5914536)
	b = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+3400)) = af
	ci = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3392)) = ci
	cj = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3344)) = cj
	*(*int64)(unsafe.Add(b, uint32(a)+3352)) = cj
	*(*int64)(unsafe.Add(b, uint32(a)+3368)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+3360)) = ci
	ck = af & 4294967295
	if ck == 72 {
		goto aV
	}
	hY = *(*int64)(unsafe.Add(b, uint32(a)+3392))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = hY
	hZ = *(*int64)(unsafe.Add(b, uint32(a)+3400))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = hZ
	Fn9115(m, a+5632, a+880)
	b = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	cl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+3352)) = cl
	cm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3344)) = cm
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = cm
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = cl
	Fn10116(m, a+864)
	b = m.M
aV:
	k5 = *(*float64)(unsafe.Add(b, uint32(a)+3360))
	aQ = base.I32_trunc_sat_f64_u(k5)
	V = d + aQ
	g = 0
P:
	if ck != 72 {
		goto aW
	}
	aR = *(*int32)(unsafe.Add(b, uint32(V)))
	if aR <= g {
		goto t
	}
	if uint32(aR) <= uint32(g) {
		goto u
	}
	ez = *(*int32)(unsafe.Add(b, uint32(V)+8))
	if uint32(ez) <= uint32(g) {
		goto u
	}
	eA = *(*int32)(unsafe.Add(b, uint32(V)+4))
	r = *(*int64)(unsafe.Add(b, uint32(d+eA+g<<3)))
	if r == 0 {
		goto u
	}
	if 18444492273895866367 < uint64(r) {
		goto aX
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = r
v:
	cq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+3304)) = cq
	h9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3296)) = h9
	if base.I32_wrap_i64(cq) != 0 {
		goto aY
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2496)) = base.F64_convert_i32_u(aQ)
	cr = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = cr
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = cr
	ia = *(*int64)(unsafe.Add(b, uint32(a)+2496))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = ia
	Fn9424(m, a+5632, a+800, g)
	b = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	ib = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+3304)) = ib
	ic = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3296)) = ic
aY:
	w = a + 3296
	x = g + 1
w:
	cs = *(*int64)(unsafe.Add(b, uint32(w)+8))
	ct = *(*int64)(unsafe.Add(b, uint32(w)))
	id = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+3296)) = id
	ie = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+3304)) = ie
	*(*int64)(unsafe.Add(b, uint32(a)+3328)) = ct
	*(*int64)(unsafe.Add(b, uint32(a)+3336)) = cs
	*(*int64)(unsafe.Add(b, uint32(a)+3320)) = cs
	*(*int64)(unsafe.Add(b, uint32(a)+3312)) = ct
	k8 = *(*float64)(unsafe.Add(b, uint32(a)+3296))
	eI = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(k8))+12))
	if eI == 0 {
		goto aZ
	}
	cu = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+3256)) = cu
	cv = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+3248)) = cv
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = cv
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = cu
	Fn10157(m, a+5632, a+784, 111680, 5914608)
	b = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	cw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = cw
	cx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3232)) = cx
	*(*int64)(unsafe.Add(b, uint32(a)+3216)) = cx
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = cw
	ig = *(*int64)(unsafe.Add(b, uint32(a)+3312))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = ig
	ih = *(*int64)(unsafe.Add(b, uint32(a)+3320))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = ih
	Fn10157(m, a+5632, a+768, 871560, 5914680)
	b = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	cy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = cy
	cz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3200)) = cz
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = cz
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = cy
	Fn1984(m, a+3184, l1, a+752)
	b = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	ii = *(*int64)(unsafe.Add(b, uint32(a)+3192))
	if ii&4294967167 != 67 {
		goto a0
	}
	ij = *(*int64)(unsafe.Add(b, uint32(a)+3192))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = ij
	ik = *(*int64)(unsafe.Add(b, uint32(a)+3184))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = ik
a1:
	in = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = in
	io = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = io
	ip = *(*int64)(unsafe.Add(b, uint32(a)+3312))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = ip
	iq = *(*int64)(unsafe.Add(b, uint32(a)+3320))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = iq
	Fn10157(m, a+5632, a+720, 871544, 5914752)
	b = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	cA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = cA
	cB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3152)) = cB
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = cB
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = cA
	Fn1984(m, a+3136, l1, a+704)
	b = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	ir = *(*int64)(unsafe.Add(b, uint32(a)+3144))
	if ir&4294967167 != 67 {
		goto a2
	}
	is = *(*int64)(unsafe.Add(b, uint32(a)+3144))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = is
	it = *(*int64)(unsafe.Add(b, uint32(a)+3136))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = it
a3:
	cC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = cC
	cD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3120)) = cD
	iw = *(*int64)(unsafe.Add(b, uint32(a)+3168))
	*(*int64)(unsafe.Add(b, uint32(ax))) = iw
	ix = *(*int64)(unsafe.Add(b, uint32(a)+3176))
	*(*int64)(unsafe.Add(b, uint32(ax)+8)) = ix
	*(*int64)(unsafe.Add(b, uint32(aw))) = cD
	*(*int64)(unsafe.Add(b, uint32(aw)+8)) = cC
	ag = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = 4695735779631038464
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = 4695735917069991936
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = ag
	Fn10143(m, a+3104, 5, a+2400)
	b = m.M
	iy = *(*int64)(unsafe.Add(b, uint32(a)+3232))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = iy
	iz = *(*int64)(unsafe.Add(b, uint32(a)+3240))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = iz
	iA = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = iA
	iB = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = iB
	iC = *(*int64)(unsafe.Add(b, uint32(a)+3104))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = iC
	iD = *(*int64)(unsafe.Add(b, uint32(a)+3112))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = iD
	Fn9870(m, a+5632, a+672, a+656, a+640)
	b = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	iE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = iE
	iF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3264)) = iF
	g = x
	goto P
ak:
	hN = *(*int64)(unsafe.Add(b, uint32(a)+3344))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = hN
	hO = *(*int64)(unsafe.Add(b, uint32(a)+3352))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = hO
	Fn9207(m, a+5632, a+944)
	b = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	hP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+3304)) = hP
	hQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3296)) = hQ
	k3 = *(*float64)(unsafe.Add(b, uint32(a)+3344))
	U = d + base.I32_trunc_sat_f64_u(k3)
	es = *(*int32)(unsafe.Add(b, uint32(U)))
	if uint32(es) < 3 {
		goto x
	}
	et = *(*int32)(unsafe.Add(b, uint32(U)+8))
	if uint32(et) <= 2 {
		goto x
	}
	eu = *(*int32)(unsafe.Add(b, uint32(U)+4))
	q = *(*int64)(unsafe.Add(b, uint32(d+eu)+16))
	if q == 0 {
		goto x
	}
	if 18444492273895866367 < uint64(q) {
		goto a4
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = q
y:
	ch = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	if 1 < uint64(ch+-1) {
		goto a5
	}
	dm = *(*float64)(unsafe.Add(b, uint32(a)+2784))
	dn = float64(0)
	if base.F64_gt(dm, dn)|base.F64_lt(dm, dn) != 1 {
		y = f
		goto l
	}
	goto i
al:
	if p&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto k
x:
	cg = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = cg
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = cg
	goto y
a4:
	if q&4398046511104 != 0 {
		aP = a + 2784
		*(*int64)(unsafe.Add(b, uint32(aP)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(aP))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto y
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2784)) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto y
a5:
	if ch == 0 {
		y = f
		goto l
	}
	hR = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = hR
	hS = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = hS
	ev = Fn10003(m, a+928)
	b = m.M
	if ev == 0 {
		y = f
		goto l
	}
	goto i
u:
	cp = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = cp
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = cp
	goto v
t:
	h6 = *(*int64)(unsafe.Add(b, uint32(a)+3352))
	if h6 != 0 {
		goto a6
	}
	k7 = *(*float64)(unsafe.Add(b, uint32(a)+3344))
	if base.I32_trunc_sat_f64_u(k7) == 0 {
		h = Q
		goto C
	}
a6:
	Fn10117(m)
	b = m.M
	h7 = *(*int64)(unsafe.Add(b, uint32(a)+3344))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = h7
	h8 = *(*int64)(unsafe.Add(b, uint32(a)+3352))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = h8
	Fn9116(m, a+5632, a+816)
	b = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	h = Q
	goto C
aW:
	h0 = *(*int64)(unsafe.Add(b, uint32(a)+3344))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = h0
	h1 = *(*int64)(unsafe.Add(b, uint32(a)+3352))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = h1
	Fn9207(m, a+5632, a+848)
	b = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	h2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = h2
	h3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = h3
	k6 = *(*float64)(unsafe.Add(b, uint32(a)+3344))
	W = d + base.I32_trunc_sat_f64_u(k6)
	eC = *(*int32)(unsafe.Add(b, uint32(W)))
	if uint32(eC) < 3 {
		goto z
	}
	eD = *(*int32)(unsafe.Add(b, uint32(W)+8))
	if uint32(eD) <= 2 {
		goto z
	}
	eE = *(*int32)(unsafe.Add(b, uint32(W)+4))
	s = *(*int64)(unsafe.Add(b, uint32(d+eE)+16))
	if s == 0 {
		goto z
	}
	if 18444492273895866367 < uint64(s) {
		goto a7
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = s
A:
	co = *(*int64)(unsafe.Add(b, uint32(a)+2488))
	if 1 < uint64(co+-1) {
		goto a8
	}
	do = *(*float64)(unsafe.Add(b, uint32(a)+2480))
	dp = float64(0)
	if base.F64_gt(do, dp)|base.F64_lt(do, dp) != 1 {
		w = a + 3168
		x = g
		goto w
	}
	goto t
aX:
	if r&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
		goto v
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto v
z:
	cn = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = cn
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = cn
	goto A
a7:
	if s&4398046511104 != 0 {
		aS = a + 2480
		*(*int64)(unsafe.Add(b, uint32(aS)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(aS))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(s)), float64(2.251799813685248e+15))
		goto A
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = int64(uint64(s)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2480)) = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto A
a8:
	aT = a + 3168
	if co == 0 {
		w = aT
		x = g
		goto w
	}
	h4 = *(*int64)(unsafe.Add(b, uint32(a)+2488))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = h4
	h5 = *(*int64)(unsafe.Add(b, uint32(a)+2480))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = h5
	eF = Fn10003(m, a+832)
	b = m.M
	if eF == 0 {
		w = aT
		x = g
		goto w
	}
	goto t
aZ:
	iG = *(*int64)(unsafe.Add(b, uint32(a)+3312))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = iG
	iH = *(*int64)(unsafe.Add(b, uint32(a)+3320))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = iH
	Fn10157(m, a+5632, a+624, 871560, 5914824)
	b = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	cE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+3256)) = cE
	cF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3248)) = cF
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = cF
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = cE
	Fn1984(m, a+3232, l1, a+608)
	b = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	iI = *(*int64)(unsafe.Add(b, uint32(a)+3240))
	if iI&4294967167 != 67 {
		goto a9
	}
	iJ = *(*int64)(unsafe.Add(b, uint32(a)+3240))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = iJ
	iK = *(*int64)(unsafe.Add(b, uint32(a)+3232))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = iK
ba:
	iN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = iN
	iO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3216)) = iO
	iP = *(*int64)(unsafe.Add(b, uint32(a)+3312))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = iP
	iQ = *(*int64)(unsafe.Add(b, uint32(a)+3320))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = iQ
	Fn10157(m, a+5632, a+576, 871544, 5914896)
	b = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	cG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = cG
	cH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3200)) = cH
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = cH
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = cG
	Fn1984(m, a+3184, l1, a+560)
	b = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	iR = *(*int64)(unsafe.Add(b, uint32(a)+3192))
	if iR&4294967167 != 67 {
		goto bb
	}
	iS = *(*int64)(unsafe.Add(b, uint32(a)+3192))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = iS
	iT = *(*int64)(unsafe.Add(b, uint32(a)+3184))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = iT
bc:
	cI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = cI
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = cJ
	iW = *(*int64)(unsafe.Add(b, uint32(a)+3216))
	*(*int64)(unsafe.Add(b, uint32(av))) = iW
	iX = *(*int64)(unsafe.Add(b, uint32(a)+3224))
	*(*int64)(unsafe.Add(b, uint32(av)+8)) = iX
	*(*int64)(unsafe.Add(b, uint32(au))) = cJ
	*(*int64)(unsafe.Add(b, uint32(au)+8)) = cI
	ah = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = 4695735779631038464
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = 4695735917069991936
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = 0
	aU = a + 5632
	Fn10143(m, aU, 5, a+2320)
	b = m.M
	iY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = iY
	iZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3152)) = iZ
	E = Fn10049(m, O, 72)
	b = m.M
	F = d + E
	*(*int64)(unsafe.Add(b, uint32(F)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(F)+4)) = E + 16
	aV = 0
	*(*int32)(unsafe.Add(b, uint32(F))) = aV
	i0 = *(*int64)(unsafe.Add(b, uint32(a)+3160))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = i0
	i1 = *(*int64)(unsafe.Add(b, uint32(a)+3152))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = i1
	Fn10109(m, E, aV, a+528)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(F))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2304)) = base.F64_convert_i32_u(E)
	cK = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = cK
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = cK
	i2 = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = i2
	i3 = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = i3
	i4 = *(*int64)(unsafe.Add(b, uint32(a)+2304))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = i4
	Fn9301(m, aU, a+512, a+496)
	b = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	i5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = i5
	i6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3264)) = i6
	g = x
	goto P
a0:
	il = *(*int64)(unsafe.Add(b, uint32(a)+3192))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = il
	im = *(*int64)(unsafe.Add(b, uint32(a)+3184))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = im
	Fn9072(m, a+5632, a+736)
	b = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	goto a1
a2:
	iu = *(*int64)(unsafe.Add(b, uint32(a)+3144))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = iu
	iv = *(*int64)(unsafe.Add(b, uint32(a)+3136))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = iv
	Fn9072(m, a+5632, a+688)
	b = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	goto a3
a9:
	iL = *(*int64)(unsafe.Add(b, uint32(a)+3240))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = iL
	iM = *(*int64)(unsafe.Add(b, uint32(a)+3232))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = iM
	Fn9072(m, a+5632, a+592)
	b = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	goto ba
bb:
	iU = *(*int64)(unsafe.Add(b, uint32(a)+3192))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = iU
	iV = *(*int64)(unsafe.Add(b, uint32(a)+3184))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = iV
	Fn9072(m, a+5632, a+544)
	b = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	goto bc
m:
	cX = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = cX
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = cX
	goto n
K:
	jj = *(*int64)(unsafe.Add(b, uint32(a)+3304))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = jj
	jk = *(*int64)(unsafe.Add(b, uint32(a)+3296))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = jk
	Fn9207(m, a+3264, a+416)
	b = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	jl = *(*int64)(unsafe.Add(b, uint32(a)+3272))
	*(*int64)(unsafe.Add(b, uint32(a)+3288)) = jl
	jm = *(*int64)(unsafe.Add(b, uint32(a)+3264))
	*(*int64)(unsafe.Add(b, uint32(a)+3280)) = jm
	jn = *(*int64)(unsafe.Add(b, uint32(a)+3296))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = jn
	jo = *(*int64)(unsafe.Add(b, uint32(a)+3304))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = jo
	Fn9207(m, a+5632, a+400)
	b = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	jp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+3256)) = jp
	jq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3248)) = jq
	aZ = base.B2i32(cS == 0) | base.B2i32(aW != 0)
	c9 = ak
	goto as
I:
	if j&-129 != 67 {
		goto bd
	}
	cT = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = cT
	jd = *(*int64)(unsafe.Add(b, uint32(a)+3312))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = jd
	je = *(*int64)(unsafe.Add(b, uint32(a)+3320))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = je
	cU = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = cU
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = cU
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = cT
	Fn9060(m, a+3248, a+352, a+336)
	b = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	am = al
	goto L
an:
	if t&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
		goto n
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = int64(uint64(t)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto n
bd:
	cV = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = cV
	cW = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = cW
	jf = *(*int64)(unsafe.Add(b, uint32(a)+3312))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = jf
	jg = *(*int64)(unsafe.Add(b, uint32(a)+3320))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = jg
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = cV
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = cW
	Fn9878(m, a+5632, a+384, a+368)
	b = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	jh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+3256)) = jh
	ji = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3248)) = ji
	am = al
	goto L
o:
	c6 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = c6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = c6
	goto p
ap:
	if j&-129 != 67 {
		goto be
	}
	c2 = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = c2
	c3 = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = c3
	jv = *(*int64)(unsafe.Add(b, uint32(a)+3312))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = jv
	jw = *(*int64)(unsafe.Add(b, uint32(a)+3320))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = jw
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = c2
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = c3
	Fn9060(m, a+5632, a+288, a+272)
	b = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	jx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = jx
	jy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3232)) = jy
	goto M
aq:
	if u&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(u)), float64(2.251799813685248e+15))
		goto p
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = int64(uint64(u)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = base.F64_convert_i32_u(base.I32_wrap_i64(u))
	goto p
be:
	c4 = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = c4
	c5 = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = c5
	jz = *(*int64)(unsafe.Add(b, uint32(a)+3312))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = jz
	jA = *(*int64)(unsafe.Add(b, uint32(a)+3320))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = jA
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = c4
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = c5
	Fn9878(m, a+5632, a+320, a+304)
	b = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	jB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = jB
	jC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3232)) = jC
	goto M
av:
	kf = *(*int64)(unsafe.Add(b, uint32(a)+3288))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = kf
	kg = *(*int64)(unsafe.Add(b, uint32(a)+3280))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = kg
	Fn5507(m, a+3200, l1, a+96)
	b = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	kh = *(*int64)(unsafe.Add(b, uint32(a)+3208))
	if kh&4294967167 != 67 {
		goto bf
	}
	ki = *(*int64)(unsafe.Add(b, uint32(a)+3208))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = ki
	kj = *(*int64)(unsafe.Add(b, uint32(a)+3200))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = kj
bg:
	km = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = km
	kn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3184)) = kn
	ko = *(*int64)(unsafe.Add(b, uint32(a)+3248))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = ko
	kp = *(*int64)(unsafe.Add(b, uint32(a)+3256))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = kp
	Fn5507(m, a+3168, l1, a+64)
	b = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	kq = *(*int64)(unsafe.Add(b, uint32(a)+3176))
	if kq&4294967167 != 67 {
		goto bh
	}
	kr = *(*int64)(unsafe.Add(b, uint32(a)+3176))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13]))) = kr
	ks = *(*int64)(unsafe.Add(b, uint32(a)+3168))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = ks
Q:
	de = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = de
	df = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3152)) = df
	kv = *(*int64)(unsafe.Add(b, uint32(a)+3184))
	*(*int64)(unsafe.Add(b, uint32(az))) = kv
	kw = *(*int64)(unsafe.Add(b, uint32(a)+3192))
	*(*int64)(unsafe.Add(b, uint32(az)+8)) = kw
	*(*int64)(unsafe.Add(b, uint32(ay))) = df
	*(*int64)(unsafe.Add(b, uint32(ay)+8)) = de
	ao = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = 4695735642192084992
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = 4695735710911561728
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = ao
	Fn10143(m, a+3136, 5, a+2528)
	b = m.M
	G = Fn10049(m, O, 72)
	b = m.M
	H = d + G
	*(*int64)(unsafe.Add(b, uint32(H)+8)) = 2
	a0 = 16
	*(*int32)(unsafe.Add(b, uint32(H)+4)) = G + a0
	a1 = 0
	*(*int32)(unsafe.Add(b, uint32(H))) = a1
	kx = *(*int64)(unsafe.Add(b, uint32(a)+3144))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = kx
	ky = *(*int64)(unsafe.Add(b, uint32(a)+3136))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = ky
	Fn10109(m, G, a1, a+32)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(H))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2512)) = base.F64_convert_i32_u(G)
	dg = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = dg
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = dg
	kz = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = kz
	kA = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = kA
	kB = *(*int64)(unsafe.Add(b, uint32(a)+2512))
	*(*int64)(unsafe.Add(b, uint32(a))) = kB
	Fn9301(m, a+5632, a+a0, a)
	b = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	kC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = kC
	kD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3216)) = kD
	f = y
	goto H
aw:
	jU = *(*int64)(unsafe.Add(b, uint32(a)+3160))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = jU
	jV = *(*int64)(unsafe.Add(b, uint32(a)+3152))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = jV
	Fn9072(m, a+5632, a+192)
	b = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	goto ax
ay:
	j3 = *(*int64)(unsafe.Add(b, uint32(a)+3128))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = j3
	j4 = *(*int64)(unsafe.Add(b, uint32(a)+3120))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = j4
	Fn9072(m, a+5632, a+160)
	b = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	goto az
bf:
	kk = *(*int64)(unsafe.Add(b, uint32(a)+3208))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = kk
	kl = *(*int64)(unsafe.Add(b, uint32(a)+3200))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = kl
	Fn9072(m, a+5632, a+80)
	b = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	goto bg
bh:
	kt = *(*int64)(unsafe.Add(b, uint32(a)+3176))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = kt
	ku = *(*int64)(unsafe.Add(b, uint32(a)+3168))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = ku
	Fn9072(m, a+5632, a+48)
	b = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	goto Q
	goto Q
}
func Fn2202(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var cY, b, cZ, c0, A, aw, Z, c1, c2, g, c3, c4, c5, c6, c7, c8 int32
	var c9, da, db, dc, dd, de, df, dg, dh, di, dj, aa, ax, w, ay, dk int32
	var dl, dm, c, j, dn, az, do, dp, aA, aB, dq, dr, ds, dt, du, aC int32
	var dv, dw, dx, dy, dz, aD, aE, dA, dB, dC, aF, ab, aG, aH, f, aI int32
	var dD, dE, dF, ac, dG, dH, dI, aJ, aK, dJ, dK, B, P, aL, k, aM int32
	var ad, dL, dM, dN, dO, dP, dQ, dR, C, aN, aO, l, aP, ae, dS, dT int32
	var dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, aQ, af, d4, d5, aR, D int32
	var d6, aS, d7, d8, d9, ea, ag, eb, aT, Q, ec, ed, ee, aU, R, aV int32
	var aW, ah, ef, eg, E, aX, aY, eh, ei, ej, aZ, a0, a1, a2, a3, ek int32
	var a4, a5, el, em, F, en, a6, eo, ep, ai, x, a7, eq, er, es, et int32
	var eu, ev, ew, ex, ey, a8, aj, ez, eA, ak, a9, ba, eB, eC, eD, bb int32
	var bc, bd, be, eE, eF, eG, eH, bf, n, bg, al, eI, eJ, eK, eL, eM int32
	var eN, eO, bh, o, bi, am, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY int32
	var eZ, e0, bj, bk, e1, e2, bl, G, e3, bm, e4, e5, e6, e7, e8, e9 int32
	var fa, fb, S, T, bn, fc, bo, an, bp, H, fd, bq, fe, ff, fg, br int32
	var I, fh, bs, fi, fj, fk, bt, ao, bu, J, fl, bv, fm, fn, fo, ap int32
	var bw, y, bx, fp, fq, fr int32
	var d, by, bz, fs, ft, fu, fv, fw, fx, fy, fz, bA, bB, fA, fB, fC int64
	var fD, fE, bC, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO, fP, fQ, fR int64
	var bD, fS, fT, fU, fV, fW, fX, fY, fZ, f0, bE, U, f1, f2, f3, bF int64
	var f4, f5, bG, V, f6, f7, f8, bH, f9, ga, gb, gc, bI, gd, ge, bJ int64
	var bK, bL, bM, gf, gg, gh, gi, W, gj, gk, gl, gm, gn, gp, bN, gq int64
	var gr, bO, bP, bQ, X, gs, gt, gu, gv, Y, gw, gx, gy, gz, gA, gB int64
	var bR, bS, gC, bT, gD, gE, gF, gG, p, gH, gI, gJ, gK, q, bU, bV int64
	var gL, gM, bW, bX, gN, bY, gO, gP, gQ, z, aq, r, gR, gS, gT, gU int64
	var gV, gW, gX, gY, gZ, g0, g1, g2, g3, g4, g5, g6, g7, g8, bZ, b0 int64
	var g9, b1, ha, hb, hc, hd, he, hf, hg, s, hh, hi, hj, hk, hl, hm int64
	var hn, ho, hp, hq, hr, hs, ht, hu, hv, hw, b2, b3, hx, b4, hy, hz int64
	var hA, h, hB, hC, hD, hE, hF, hG, hH, hI, ar, hJ, hK, hL, hM, hN int64
	var hO, hP, b5, b6, b7, hQ, hR, hS, b8, hT, hU, hV, hW, hX, hY, hZ int64
	var h0, h1, h2, h3, h4, h5, b9, h6, h7, h8, h9, ia, ib, ic, id, ie int64
	var ig, ih, ii, ij, ik, il, im, in, io, ip, iq, ir, is, it, iu, iv int64
	var iw, ix, iy, iz, iA, iB, iC, iD, iE, iF, iG, iH, iI, iJ, iK, iL int64
	var iM, iN, iO, iP, iQ, iR, iS, iT, iU, iV, iW, iX, ca, iY, iZ, i0 int64
	var i1, i2, i3, i4, i5, i6, i7, i8, i9, ja, jb, jc, jd, cb, cc, je int64
	var jf, jg, jh, cd, ce, ji, jj, jk, jl, jm, jn, jo, jp, jq, jr, cf int64
	var js, jt, ju, jv, jw, t, jx, jy, jz, jA, jB, jC, jD, jE, jF, jG int64
	var jH, jI, jJ, jK, jL, jM, jN, jO, cg, ch, jP, ci, jQ, jR, jS, jT int64
	var jU, jV, jW, u, jX, jY, jZ, j0, j1, j2, j3, j4, j5, j6, j7, j8 int64
	var j9, ka, kb, kc, kd, ke, cj, ck, kf, cl, kg, kh, ki, kj, kk, i int64
	var kl, km, kn, ko, kp, kq, kr, ks, as, kt, ku, kv, cm, at, cn, kw int64
	var kx, co, cp, cq, ky, cr, kz, kA, kB, kC, kD, kE, kF, kG, kH, cs int64
	var ct, cu, cv, kI, kJ, kK, kL, kM, kN, kO, kP, kQ, kR, kS, kT, kU int64
	var kV, kW, kX, kY, kZ, cw, k0, k1, k2, k3, k4, k5, k6, cx, k7, k8 int64
	var k9, la, lb, lc, ld, le, lf, lg, lh, cy, li, lj, lk, ll, lm, ln int64
	var lo, lp, lq, lr, ls, cz, lt, lu, lv, lw, lx, ly, lz, lA, lB, lC int64
	var cA, lD, lE, lF, lG, lH, lI, lJ, lK, lL int64
	var cB, cC, cD, lM, cE, lN, lO, lP, lQ, lR, lS, cF, cG, lT, cH, cI float64
	var lU, lV, cJ, cK, lW, lX, cL, cM, K, lY, L, lZ, cN, cO, au, l7 float64
	var l8, N, l9, ma, v, O, mb, mc, cP, av, cQ, md, me, mf, mg, mh float64
	var mi, mj, cR, mk, cS, cT, cU, e, ml, mm, mn, mo, cV, cW, cX, mp float64
	var mq, mr, ms, mt, mu float64
	_, _, _ = dZ, eD, eW
	cY = m.G0
	b = cY - 5408
	m.G0 = b
	if 33030144 <= uint32(b+3344) {
		goto E
	}
	cZ = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(cZ-(b+3344)) < 131073 {
		goto E
	}
	Fn8678(m, b+3344)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
E:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = d
	A = Fn10114(m, l2, 1)
	a = m.M
	cB = *(*float64)(unsafe.Add(a, uint32(l5)))
	by = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	cC = *(*float64)(unsafe.Add(a, uint32(l6)))
	bz = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if bz != 1 {
		goto W
	}
	if by != 1 {
		goto d
	}
	if base.F64_eq(cB, cC) != 0 {
		goto f
	}
d:
	bA = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	g = base.I32_wrap_i64(bA)
	if g != 33 {
		goto X
	}
	c3 = *(*int32)(unsafe.Add(a, _consts[19]))
	if c3 != 0 {
		cD = float64(87776)
		goto Y
	}
	c4 = Fn9352(m)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	cD = base.F64_convert_i32_u(c4)
Y:
	bB = 6
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = bB
	*(*float64)(unsafe.Add(a, uint32(b)+2992)) = cD
	fA = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = fC
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = bB
	Fn9164(m, b+5392, b+2368, b+2352)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
Z:
	lM = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	if base.F64_eq(lM, float64(0)) != 0 {
		goto h
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if c9 != 33 {
		goto aa
	}
	da = *(*int32)(unsafe.Add(a, _consts[19]))
	if da != 0 {
		cE = float64(87776)
		goto ab
	}
	db = Fn9352(m)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	cE = base.F64_convert_i32_u(db)
ab:
	bC = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = bC
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = cE
	fF = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = fH
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = bC
	Fn9164(m, b+5392, b+2320, b+2304)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
ac:
	lN = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	if base.F64_eq(lN, float64(0)) != 0 {
		goto h
	}
	dg = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if dg != 1 {
		goto ad
	}
	fK = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = fL
ae:
	lO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	di = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if di != 1 {
		goto af
	}
	fO = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = fP
ag:
	lP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	if base.F64_ne(lO, lP) != 0 {
		goto h
	}
	lQ = *(*float64)(unsafe.Add(a, uint32(l5)))
	aa = 2
	Fn9120(m, b+3328, aa)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, _consts[1]))
	lR = *(*float64)(unsafe.Add(a, uint32(b)+3328))
	w = ax + base.I32_trunc_sat_f64_u(lR)
	*(*uint8)(unsafe.Add(a, uint32(w)+16)) = uint8(aa)
	*(*uint8)(unsafe.Add(a, uint32(w)+17)) = uint8(bA)
	*(*float64)(unsafe.Add(a, uint32(w)+32)) = lQ
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = 4607182418800017408
	*(*uint16)(unsafe.Add(a, uint32(w))) = uint16(aa)
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[22])))
	if ay != 0 {
		goto ah
	}
	dk = Fn10115(m, 755720)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = base.F64_convert_i32_u(dk)
	bD = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = bD
	fS = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = fU
	Fn9394(m, b+5392, b+2256, 2500656, b+2240)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
ai:
	dm = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if dm == 0 {
		goto aj
	}
	fV = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = fY
	Fn10004(m, l0, b+2224, b+2208)
	a = m.M
b:
	m.G0 = b + 5408
	return
a:
	return
f:
	mt = *(*float64)(unsafe.Add(a, uint32(l5)))
	lC = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	ap = 2
	Fn9120(m, b+3328, ap)
	a = m.M
	bw = *(*int32)(unsafe.Add(a, _consts[1]))
	mu = *(*float64)(unsafe.Add(a, uint32(b)+3328))
	y = bw + base.I32_trunc_sat_f64_u(mu)
	*(*uint8)(unsafe.Add(a, uint32(y)+16)) = uint8(ap)
	*(*uint8)(unsafe.Add(a, uint32(y)+17)) = uint8(lC)
	*(*float64)(unsafe.Add(a, uint32(y)+32)) = mt
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = 4607182418800017408
	*(*uint16)(unsafe.Add(a, uint32(y))) = uint16(ap)
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[23])))
	if bx != 0 {
		goto ak
	}
	fp = Fn10115(m, 755688)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = base.F64_convert_i32_u(fp)
	cA = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = cA
	lD = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = lD
	lE = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = lE
	lF = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = lF
	Fn9394(m, b+5392, b+2448, 2500584, b+2432)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
al:
	fr = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if fr == 0 {
		goto am
	}
	lG = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = lG
	lH = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = lH
	lI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = lI
	lJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = lJ
	Fn10004(m, l0, b+2416, b+2400)
	a = m.M
	goto b
W:
	aw = base.I32_wrap_i64(by)
	Z = base.I32_wrap_i64(bz)
	if Z&-129 != 67 {
		goto an
	}
	if aw&-129 == 67 {
		goto ao
	}
an:
	if Z != aw {
		goto d
	}
	if Z != 4 {
		goto ap
	}
	fs = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = fv
	c1 = Fn10146(m, b+2512, b+2496)
	a = m.M
	if c1 == 0 {
		goto f
	}
	goto d
ap:
	if base.I32_trunc_sat_f64_u(cB) == base.I32_trunc_sat_f64_u(cC) {
		goto f
	}
	goto d
ao:
	fw = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = fz
	c2 = Fn10130(m, b+2480, b+2464)
	a = m.M
	if c2 == 0 {
		goto d
	}
	goto f
X:
	fD = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = fE
	c7 = *(*int32)(unsafe.Add(a, _consts[24]))
	Fn9034(m, b+5392, b+2384, 10, c7)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	goto Z
h:
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	j = c + A
	dn = *(*int32)(unsafe.Add(a, uint32(j)))
	az = c + dn
	bE = int64(*(*uint8)(unsafe.Add(a, uint32(az)+uint32(_consts[25]))))
	lS = *(*float64)(unsafe.Add(a, uint32(az)+uint32(_consts[26])))
	*(*float64)(unsafe.Add(a, uint32(b)+3328)) = lS
	U = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = U
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = f3
	Fn9870(m, b+2944, b+2192, b+2176, b+2160)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	if 1 < uint64(bF+-1) {
		goto aq
	}
	cF = *(*float64)(unsafe.Add(a, uint32(b)+2944))
	cG = float64(0)
	if base.F64_gt(cF, cG)|base.F64_lt(cF, cG) == 1 {
		goto F
	}
e:
	i7 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = i8
	Fn8719(m, b+5392, b+960)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	mg = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	if base.F64_eq(mg, float64(0)) != 0 {
		goto G
	}
	i9 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ja
	Fn8719(m, b+5392, b+944)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	mh = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	if base.F64_eq(mh, float64(0)) != 0 {
		goto G
	}
	if g != 72 {
		goto ar
	}
	mi = *(*float64)(unsafe.Add(a, uint32(l5)))
	ev = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(mi))))
	cR = base.F64_convert_i32_u(ev)
	cb = 1
as:
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = cb
	*(*float64)(unsafe.Add(a, uint32(b)+3328)) = cR
	cc = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+8)))
	if cc != 72 {
		goto at
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = 1
	mk = *(*float64)(unsafe.Add(a, uint32(l6)))
	ex = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(mk))))
	*(*float64)(unsafe.Add(a, uint32(b)+3312)) = base.F64_convert_i32_u(ex)
au:
	cS = *(*float64)(unsafe.Add(a, uint32(b)+3328))
	cd = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	cT = *(*float64)(unsafe.Add(a, uint32(b)+3312))
	ce = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	if ce != 1 {
		goto av
	}
	if cd != 1 {
		goto c
	}
	if base.F64_ne(cS, cT) != 0 {
		goto c
	}
i:
	ak = 0
	a9 = Fn10106(m, ak, 2)
	a = m.M
	ba = c + a9
	*(*int32)(unsafe.Add(a, uint32(ba))) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = 72
	cU = base.F64_convert_i32_u(a9)
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = cU
	eB = *(*int32)(unsafe.Add(a, _consts[8]))
	eC = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	eD = base.B2i32(g != 72)
	bb = base.I32_wrap_i64(cc)
	bc = -129
	bd = 67
	e = float64(0)
	be = ak
aw:
	if g != 72 {
		goto ax
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = 1
	ml = *(*float64)(unsafe.Add(a, uint32(l5)))
	eE = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(ml))))
	*(*float64)(unsafe.Add(a, uint32(b)+3328)) = base.F64_convert_i32_u(eE)
ay:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = e
	cf = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = cf
	js = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	if js != cf {
		goto az
	}
	mm = *(*float64)(unsafe.Add(a, uint32(b)+3328))
	if base.F64_lt(e, mm) != 0 {
		goto H
	}
aA:
	br = 2
	Fn9120(m, b+5392, br)
	a = m.M
	lg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = lg
	lh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = lh
	mr = *(*float64)(unsafe.Add(a, uint32(b)+3328))
	I = c + base.I32_trunc_sat_f64_u(mr)
	fh = 18434
	*(*uint16)(unsafe.Add(a, uint32(I)+16)) = uint16(fh)
	*(*float64)(unsafe.Add(a, uint32(I)+32)) = cU
	*(*int64)(unsafe.Add(a, uint32(I)+24)) = 4607182418800017408
	*(*uint16)(unsafe.Add(a, uint32(I))) = uint16(br)
	bs = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[27])))
	if bs != 0 {
		goto aB
	}
	fi = Fn10115(m, 755904)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = base.F64_convert_i32_u(fi)
	cy = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cy
	li = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = li
	lj = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = lj
	lk = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = lk
	Fn9394(m, b+5392, b+720, 2501016, b+704)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
aC:
	fk = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if fk == 0 {
		goto aD
	}
	ll = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ll
	lm = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = lm
	ln = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ln
	lo = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = lo
	Fn10004(m, l0, b+688, b+672)
	a = m.M
	goto b
aa:
	fI = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = fJ
	de = *(*int32)(unsafe.Add(a, _consts[24]))
	Fn9034(m, b+5392, b+2336, 10, de)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	goto ac
ad:
	fM = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = fN
	Fn9062(m, b+5392, b+2288)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	goto ae
af:
	fQ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = fR
	Fn9062(m, b+5392, b+2272)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	goto ag
ah:
	*(*uint16)(unsafe.Add(a, uint32(w)+6)) = uint16(ay)
	goto ai
aj:
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(l0))) = f0
	goto b
F:
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = 37
	aA = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*float64)(unsafe.Add(a, uint32(b)+3312)) = base.F64_convert_i32_u(aA)
	aB = c + aA
	bG = int64(*(*uint8)(unsafe.Add(a, uint32(aB)+uint32(_consts[25]))))
	lT = *(*float64)(unsafe.Add(a, uint32(aB)+uint32(_consts[26])))
	*(*float64)(unsafe.Add(a, uint32(b)+3296)) = lT
	V = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = V
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = f8
	Fn9870(m, b+2912, b+2128, b+2112, b+2096)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	if 1 < uint64(bH+-1) {
		goto aE
	}
	cH = *(*float64)(unsafe.Add(a, uint32(b)+2912))
	cI = float64(0)
	if base.F64_gt(cH, cI)|base.F64_lt(cH, cI) != 1 {
		goto e
	}
aF:
	gb = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = gc
	Fn9551(m, b+5392, b+2064)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	lU = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	bI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(bI)
	*(*float64)(unsafe.Add(a, uint32(j)+8)) = lU
	if uint32(base.I32_wrap_i64(bI)) < 3 {
		goto aG
	}
	Fn10056(m, A)
	a = m.M
aG:
	gd = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = ge
	Fn9551(m, b+3312, b+2048)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	du = 0
	aC = *(*int32)(unsafe.Add(a, _consts[8]))
	dv = Fn10113(m, aC+6286, A)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3296)) = base.F64_convert_i32_u(dv)
	lV = *(*float64)(unsafe.Add(a, uint32(b)+3312))
	dw = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(lV))+12))
	if dw == du {
		goto aH
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = bJ
	Fn10157(m, b+3232, b+2032, 129848, 5603784)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = bL
	gf = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = gi
	Fn9870(m, b+3264, b+2016, b+2000, b+1984)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
aI:
	bN = 37
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = bN
	aD = *(*int32)(unsafe.Add(a, uint32(j)))
	cJ = base.F64_convert_i32_u(aD)
	*(*float64)(unsafe.Add(a, uint32(b)+3312)) = cJ
	gq = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = gr
	aE = c + aD
	bO = int64(*(*uint8)(unsafe.Add(a, uint32(aE)+1616)))
	cK = *(*float64)(unsafe.Add(a, uint32(aE)+1608))
	*(*float64)(unsafe.Add(a, uint32(b)+3248)) = cK
	*(*float64)(unsafe.Add(a, uint32(b)+3296)) = cK
	*(*float64)(unsafe.Add(a, uint32(b)+3264)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = bN
	Fn9120(m, b+5392, 2)
	a = m.M
	bP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = bQ
	X = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = bQ
	gs = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = gv
	Fn9876(m, b+3216, b+1920, b+1904, b+1888, b+1872)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = Y
	gw = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = gB
	Fn9876(m, b+3200, b+1856, b+1840, b+1824, b+1808)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	bR = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = bS
	gC = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = gC
	bT = bS & 4294967295
	if bT == 72 {
		goto aJ
	}
	gD = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = gE
	Fn9115(m, b+3296, b+1792)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	gF = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = gG
	Fn10116(m, b+1776)
	a = m.M
aJ:
	lW = *(*float64)(unsafe.Add(a, uint32(b)+3312))
	aF = base.I32_trunc_sat_f64_u(lW)
	ab = c + aF
	aG = 0
	aH = aG
	f = aG
aK:
	if bT != 72 {
		goto aL
	}
	aI = *(*int32)(unsafe.Add(a, uint32(ab)))
	if aI <= f {
		goto j
	}
	if uint32(aI) <= uint32(f) {
		goto k
	}
	dD = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if uint32(dD) <= uint32(f) {
		goto k
	}
	dE = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	p = *(*int64)(unsafe.Add(a, uint32(c+dE+f<<3)))
	if p == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(p) {
		goto aM
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = p
l:
	bX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = bX
	gN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = gN
	if base.I32_wrap_i64(bX) != 0 {
		goto aN
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2832)) = base.F64_convert_i32_u(aF)
	bY = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = bY
	gO = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = gO
	Fn9424(m, b+5392, b+1728, f)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	gP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = gQ
aN:
	B = b + 3232
	P = f + 1
m:
	z = *(*int64)(unsafe.Add(a, uint32(B)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = z
	aq = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = z
	if g != 72 {
		goto aO
	}
	if z != 1 {
		goto n
	}
	K = *(*float64)(unsafe.Add(a, uint32(b)+3168))
	if base.F64_gt(K, float64(-1)) == 0 {
		goto I
	}
	if base.F64_lt(K, float64(4.294967296e+09)) == 0 {
		goto I
	}
	k = base.I32_trunc_sat_f64_u(K)
aP:
	if 2147483646 < uint32(k) {
		goto J
	}
	if base.F64_ne(K, base.F64_convert_i32_u(k)) != 0 {
		goto J
	}
	lY = *(*float64)(unsafe.Add(a, uint32(l5)))
	aM = base.I32_trunc_sat_f64_u(lY)
	ad = c + aM
	dL = *(*int32)(unsafe.Add(a, uint32(ad)))
	if uint32(dL) <= uint32(k) {
		goto o
	}
	dM = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	if uint32(dM) <= uint32(k) {
		goto o
	}
	dN = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	r = *(*int64)(unsafe.Add(a, uint32(c+dN+k<<3)))
	if r == 0 {
		goto o
	}
	if 18444492273895866367 < uint64(r) {
		goto aQ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = r
p:
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = b0
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = g9
	if base.I32_wrap_i64(b0) != 0 {
		goto aR
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = base.F64_convert_i32_u(aM)
	b1 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = b1
	ha = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = ha
	Fn9424(m, b+5392, b+1616, k)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	hb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = hc
aR:
	hd = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = he
	C = 1
q:
	hf = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = hg
	aN = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if aN != 72 {
		goto aS
	}
	if C == 0 {
		goto K
	}
	L = *(*float64)(unsafe.Add(a, uint32(b)+3168))
	if base.F64_gt(L, float64(-1)) == 0 {
		goto L
	}
	if base.F64_lt(L, float64(4.294967296e+09)) == 0 {
		goto L
	}
	l = base.I32_trunc_sat_f64_u(L)
aT:
	if 2147483646 < uint32(l) {
		goto M
	}
	if base.F64_ne(L, base.F64_convert_i32_u(l)) != 0 {
		goto M
	}
	lZ = *(*float64)(unsafe.Add(a, uint32(l6)))
	aP = base.I32_trunc_sat_f64_u(lZ)
	ae = c + aP
	dS = *(*int32)(unsafe.Add(a, uint32(ae)))
	if uint32(dS) <= uint32(l) {
		goto r
	}
	dT = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if uint32(dT) <= uint32(l) {
		goto r
	}
	dU = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	s = *(*int64)(unsafe.Add(a, uint32(c+dU+l<<3)))
	if s == 0 {
		goto r
	}
	if 18444492273895866367 < uint64(s) {
		goto aU
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = s
s:
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = b3
	hx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = hx
	if base.I32_wrap_i64(b3) != 0 {
		goto aV
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = base.F64_convert_i32_u(aP)
	b4 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = b4
	hy = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = hy
	Fn9424(m, b+3120, b+1504, l)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
aV:
	hz = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = hA
t:
	if aH&1 != 0 {
		goto aW
	}
	dZ = Fn10113(m, aC+6285, A)
	a = m.M
aW:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = h
	d0 = *(*int32)(unsafe.Add(a, uint32(j)))
	hB = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = hC
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = h
	hD = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = hG
	Fn2202(m, b+3152, b+1488, d0, b+1472, b+1456, b+1440, b+1424)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	hH = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = hI
	Fn10157(m, b+5392, b+1408, 468040, 5603856)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = ar
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = hJ
	if 1 < uint64(ar+-1) {
		goto aX
	}
	cN = *(*float64)(unsafe.Add(a, uint32(b)+3232))
	cO = float64(0)
	if base.F64_gt(cN, cO)|base.F64_lt(cN, cO) != 1 {
		goto u
	}
aY:
	hY = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = h3
	Fn10157(m, b+5392, b+1376, 433376, 5604000)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = h5
	b9 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+3240)))
	ea = *(*int32)(unsafe.Add(a, uint32(b)+3224))
	if ea != 1 {
		goto aZ
	}
	ag = base.I32_wrap_i64(b9)
	if ag == 72 {
		goto a0
	}
	if ag == 81 {
		goto a1
	}
	if ag != 0 {
		goto a2
	}
	Fn10017(m, 42, 96824)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	if bF == 0 {
		goto e
	}
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = f5
	dp = Fn10003(m, b+2144)
	a = m.M
	if dp == 0 {
		goto e
	}
	goto F
aE:
	if bH == 0 {
		goto e
	}
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = ga
	dr = Fn10003(m, b+2080)
	a = m.M
	if dr == 0 {
		goto e
	}
	goto aF
aH:
	W = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = W
	gj = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = gm
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = W
	Fn8724(m, b+5392, b+1968, b+1952, b+1936)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	gn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = gp
	goto aI
N:
	iK = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	if iK != 0 {
		goto a3
	}
	md = *(*float64)(unsafe.Add(a, uint32(b)+3296))
	if base.I32_trunc_sat_f64_u(md) == 0 {
		goto a4
	}
a3:
	Fn10117(m)
	a = m.M
	iL = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = iM
	Fn9116(m, b+5392, b+1072)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
a4:
	if a6 == 0 {
		goto a5
	}
	ep = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ep == 0 {
		goto a6
	}
	iN = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = iQ
	Fn10004(m, l0, b+992, b+976)
	a = m.M
	goto b
j:
	a6 = 0
	goto N
a7:
	Fn10017(m, 42, 96824)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bW = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = bW
	goto l
aL:
	gH = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = gI
	Fn9207(m, b+5392, b+1760)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = gK
	lX = *(*float64)(unsafe.Add(a, uint32(b)+3296))
	ac = c + base.I32_trunc_sat_f64_u(lX)
	dG = *(*int32)(unsafe.Add(a, uint32(ac)))
	if uint32(dG) < 3 {
		goto v
	}
	dH = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if uint32(dH) <= 2 {
		goto v
	}
	dI = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	q = *(*int64)(unsafe.Add(a, uint32(c+dI)+16))
	if q == 0 {
		goto v
	}
	if 18444492273895866367 < uint64(q) {
		goto a8
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = q
w:
	bV = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	if 1 < uint64(bV+-1) {
		goto a9
	}
	cL = *(*float64)(unsafe.Add(a, uint32(b)+2816))
	cM = float64(0)
	if base.F64_gt(cL, cM)|base.F64_lt(cL, cM) == 1 {
		goto j
	}
	B = b + 3216
	P = f
	goto m
aM:
	if p&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto l
v:
	bU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = bU
	goto w
a8:
	if q&4398046511104 != 0 {
		aJ = b + 2816
		*(*int64)(unsafe.Add(a, uint32(aJ)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aJ))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto w
a9:
	aK = b + 3216
	if bV == 0 {
		B = aK
		P = f
		goto m
	}
	gL = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = gM
	dJ = Fn10003(m, b+1744)
	a = m.M
	if dJ != 0 {
		goto j
	}
	B = aK
	P = f
	goto m
o:
	bZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = bZ
	goto p
n:
	g3 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = g6
	Fn9878(m, b+5392, b+1680, b+1664)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = g8
	C = base.B2i32(z == 1)
	goto q
aO:
	if g&-129 != 67 {
		goto n
	}
	if z != 1 {
		goto n
	}
	gX = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = g0
	Fn9060(m, b+5392, b+1712, b+1696)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = g2
	C = 1
	goto q
I:
	if base.F64_gt(K, float64(0)) != 0 {
		goto ba
	}
	aL = 0
bb:
	k = aL
	goto aP
ba:
	aL = -1
	goto bb
J:
	gR = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = gU
	Fn9878(m, b+5392, b+1648, b+1632)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	gV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = gW
	C = 1
	goto q
aQ:
	if r&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto p
r:
	b2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = b2
	goto s
K:
	hr = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = hu
	Fn9878(m, b+5392, b+1568, b+1552)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	hv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = hw
	goto t
aS:
	if base.B2i32(aN&-129 == 67)&C != 1 {
		goto K
	}
	hl = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = ho
	Fn9060(m, b+5392, b+1600, b+1584)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	hp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = hq
	goto t
L:
	if base.F64_gt(L, float64(0)) != 0 {
		goto bc
	}
	aO = 0
bd:
	l = aO
	goto aT
bc:
	aO = -1
	goto bd
M:
	hh = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = hk
	Fn9878(m, b+3136, b+1536, b+1520)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	goto t
aU:
	if s&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(s)), float64(2.251799813685248e+15))
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = int64(uint64(s)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto s
u:
	aQ = 0
	af = Fn10106(m, aQ, 2)
	a = m.M
	hM = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = hN
	Fn10109(m, af, aQ, b+1168)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+af))) = 1
	hO = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = hP
	Fn10157(m, b+5392, b+1152, 755752, 5603928)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	au = base.F64_convert_i32_u(af)
	*(*float64)(unsafe.Add(a, uint32(b)+2736)) = au
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = b6
	b7 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = b5
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = hQ
	Fn9212(m, b+5392, b+1136, b+1120)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = au
	aR = 2
	Fn9120(m, b+5392, aR)
	a = m.M
	hR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = hS
	l7 = *(*float64)(unsafe.Add(a, uint32(b)+3120))
	D = c + base.I32_trunc_sat_f64_u(l7)
	d6 = 18434
	*(*uint16)(unsafe.Add(a, uint32(D)+16)) = uint16(d6)
	*(*float64)(unsafe.Add(a, uint32(D)+32)) = au
	*(*int64)(unsafe.Add(a, uint32(D)+24)) = 0
	*(*uint16)(unsafe.Add(a, uint32(D))) = uint16(aR)
	aS = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[28])))
	if aS != 0 {
		goto be
	}
	d7 = Fn10115(m, 755776)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2720)) = base.F64_convert_i32_u(d7)
	b8 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = b8
	hT = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = hV
	Fn9394(m, b+5392, b+1104, 2500728, b+1088)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
bf:
	hW = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = hX
	a6 = 1
	goto N
aX:
	if ar == 0 {
		goto u
	}
	hK = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = hL
	d3 = Fn10003(m, b+1392)
	a = m.M
	if d3 != 0 {
		goto aY
	}
	goto u
be:
	*(*uint16)(unsafe.Add(a, uint32(D)+6)) = uint16(aS)
	goto bf
g:
	iI = *(*int64)(unsafe.Add(a, uint32(F)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = iJ
	aH = 1
	f = P
	goto aK
aZ:
	if b9 == 0 {
		goto a7
	}
	iA = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = iF
	Fn9292(m, b+5392, b+1360, b+1344, b+1328)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	iG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = iH
	F = b + 3072
	goto g
a2:
	iu = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = iz
	Fn9292(m, b+3088, b+1216, b+1200, b+1184)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	F = b + 3088
	goto g
a1:
	ij = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	if ij != 1 {
		goto bg
	}
	l9 = *(*float64)(unsafe.Add(a, uint32(b)+3136))
	v = l9
bh:
	O = *(*float64)(unsafe.Add(a, uint32(b)+3216))
	if base.F64_gt(O, float64(-1)) == 0 {
		goto O
	}
	if base.F64_lt(O, float64(4.294967296e+09)) == 0 {
		goto O
	}
	R = base.I32_trunc_sat_f64_u(O)
bi:
	if base.F64_ne(O, base.F64_convert_i32_u(R)) != 0 {
		goto P
	}
	mb = *(*float64)(unsafe.Add(a, uint32(b)+3232))
	aV = c + base.I32_trunc_sat_f64_u(mb)
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	if aW != -1 {
		a3 = aW
		goto bj
	}
	io = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = ip
	ah = b + 1296
	ef = 0
	eg = m.G0
	E = eg - 16
	m.G0 = E
	aX = *(*int32)(unsafe.Add(a, _consts[1]))
	mc = *(*float64)(unsafe.Add(a, uint32(ah)))
	aY = aX + base.I32_trunc_sat_f64_u(mc)
	eh = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	ej = *(*int32)(unsafe.Add(a, uint32(eh-ei+aX)))
	if ej&2147483647 == 2147483646 {
		a2 = ef
		goto bk
	}
	iq = *(*int64)(unsafe.Add(a, uint32(ah)+8))
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(ah)))
	*(*int64)(unsafe.Add(a, uint32(E))) = ir
	aZ = Fn9061(m, E)
	a = m.M
	a0 = 0
	if a0 < aZ {
		goto bl
	}
	a1 = a0
bm:
	a2 = a1
bk:
	m.G0 = E + 16
	a3 = a2
bj:
	if uint32(a3) <= uint32(R) {
		goto P
	}
	ek = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	if base.F64_lt(base.F64_abs(v), float64(9.223372036854776e+18)) == 0 {
		goto bn
	}
	a5 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(v))
bo:
	*(*uint8)(unsafe.Add(a, uint32(c+ek+R)+4)) = uint8(a5)
P:
	is = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = is
	it = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = it
	F = b + 3088
	goto g
a0:
	l8 = *(*float64)(unsafe.Add(a, uint32(b)+3232))
	N = *(*float64)(unsafe.Add(a, uint32(b)+3216))
	if base.F64_gt(N, float64(-1)) == 0 {
		goto Q
	}
	if base.F64_lt(N, float64(4.294967296e+09)) == 0 {
		goto Q
	}
	Q = base.I32_trunc_sat_f64_u(N)
bp:
	if 2147483646 < uint32(Q) {
		goto R
	}
	if base.F64_ne(N, base.F64_convert_i32_u(Q)) != 0 {
		goto R
	}
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = h7
	Fn10112(m, base.I32_trunc_sat_f64_u(l8), Q, b+1232)
	a = m.M
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = h9
bq:
	ih = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = ii
	F = b + 3088
	goto g
Q:
	if base.F64_gt(N, float64(0)) != 0 {
		goto br
	}
	aT = 0
bs:
	Q = aT
	goto bp
br:
	aT = -1
	goto bs
R:
	ia = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ig
	Fn9292(m, b+3072, b+1280, b+1264, b+1248)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	goto bq
bg:
	ed = *(*int32)(unsafe.Add(a, uint32(b)+3144))
	if ed != 1 {
		goto bt
	}
	ik = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = il
bu:
	ma = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	v = ma
	goto bh
bt:
	im = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = im
	in = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = in
	Fn9062(m, b+5392, b+1312)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	goto bu
O:
	if base.F64_gt(O, float64(0)) != 0 {
		goto bv
	}
	aU = 0
bw:
	R = aU
	goto bi
bv:
	aU = -1
	goto bw
bl:
	a1 = aZ
	goto bm
bn:
	if 9218868437227405311 < base.I64_reinterpret_f64(v)&9223372036854775807 {
		a4 = 0
		goto bx
	}
	cP = float64(4.294967296e+09)
	av = base.F64_copysign(base.F64_sub(v, base.F64_mul(base.F64_trunc(base.F64_mul(v, float64(2.3283064365386963e-10))), cP)), v)
	if base.F64_lt(av, float64(0)) != 0 {
		goto by
	}
	cQ = av
bz:
	a4 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cQ))
bx:
	a5 = a4
	goto bo
by:
	cQ = base.F64_add(av, cP)
	goto bz
a5:
	iT = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = iU
	ai = 2
	Fn9120(m, b+5392, ai)
	a = m.M
	iV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = iW
	me = *(*float64)(unsafe.Add(a, uint32(b)+3296))
	x = c + base.I32_trunc_sat_f64_u(me)
	*(*uint8)(unsafe.Add(a, uint32(x)+16)) = uint8(ai)
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = 4607182418800017408
	mf = *(*float64)(unsafe.Add(a, uint32(b)+3312))
	*(*float64)(unsafe.Add(a, uint32(x)+32)) = mf
	iX = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*uint8)(unsafe.Add(a, uint32(x)+17)) = uint8(iX)
	*(*uint16)(unsafe.Add(a, uint32(x))) = uint16(ai)
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[29])))
	if a7 != 0 {
		goto bA
	}
	eq = Fn10115(m, 755808)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2704)) = base.F64_convert_i32_u(eq)
	ca = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ca
	iY = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = i0
	Fn9394(m, b+5392, b+1056, 2500800, b+1040)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
bB:
	es = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if es == 0 {
		goto bC
	}
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = i4
	Fn10004(m, l0, b+1024, b+1008)
	a = m.M
	goto b
a6:
	iR = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(l0))) = iS
	goto b
bA:
	*(*uint16)(unsafe.Add(a, uint32(x)+6)) = uint16(a7)
	goto bB
bC:
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(l0))) = i6
	goto b
c:
	bt = 0
	ao = 2
	bu = Fn10106(m, bt, ao)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+bu))) = bt
	Fn9120(m, b+5392, ao)
	a = m.M
	lr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = lr
	ls = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = ls
	ms = *(*float64)(unsafe.Add(a, uint32(b)+3264))
	J = c + base.I32_trunc_sat_f64_u(ms)
	fl = 18434
	*(*uint16)(unsafe.Add(a, uint32(J)+16)) = uint16(fl)
	*(*float64)(unsafe.Add(a, uint32(J)+32)) = base.F64_convert_i32_u(bu)
	*(*int64)(unsafe.Add(a, uint32(J)+24)) = 0
	*(*uint16)(unsafe.Add(a, uint32(J))) = uint16(ao)
	bv = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[30])))
	if bv != 0 {
		goto bD
	}
	fm = Fn10115(m, 755840)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2688)) = base.F64_convert_i32_u(fm)
	cz = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cz
	lt = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = lt
	lu = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = lu
	lv = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = lv
	Fn9394(m, b+5392, b+48, 2500872, b+32)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
bE:
	fo = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if fo == 0 {
		goto bF
	}
	lw = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = lw
	lx = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = lx
	ly = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ly
	lz = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = lz
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto b
G:
	bo = 0
	an = 2
	bp = Fn10106(m, bo, an)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+bp))) = bo
	Fn9120(m, b+5392, an)
	a = m.M
	k5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = k5
	k6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = k6
	mq = *(*float64)(unsafe.Add(a, uint32(b)+3328))
	H = c + base.I32_trunc_sat_f64_u(mq)
	fd = 18434
	*(*uint16)(unsafe.Add(a, uint32(H)+16)) = uint16(fd)
	*(*float64)(unsafe.Add(a, uint32(H)+32)) = base.F64_convert_i32_u(bp)
	*(*int64)(unsafe.Add(a, uint32(H)+24)) = 0
	*(*uint16)(unsafe.Add(a, uint32(H))) = uint16(an)
	bq = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[31])))
	if bq != 0 {
		goto bG
	}
	fe = Fn10115(m, 755936)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = base.F64_convert_i32_u(fe)
	cx = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cx
	k7 = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = k7
	k8 = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = k8
	k9 = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = k9
	Fn9394(m, b+5392, b+928, 2501088, b+912)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
bH:
	fg = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if fg == 0 {
		goto bI
	}
	la = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = la
	lb = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = lb
	lc = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = lc
	ld = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ld
	Fn10004(m, l0, b+896, b+880)
	a = m.M
	goto b
ar:
	jb = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = jc
	Fn9872(m, b+5392, b+864)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	jd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	mj = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	cR = mj
	cb = jd
	goto as
at:
	je = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = je
	jf = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = jf
	Fn9872(m, b+5392, b+848)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	jg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = jh
	goto au
av:
	a8 = base.I32_wrap_i64(cd)
	aj = base.I32_wrap_i64(ce)
	if aj&-129 != 67 {
		goto bJ
	}
	if a8&-129 == 67 {
		goto bK
	}
bJ:
	if aj != a8 {
		goto c
	}
	if aj != 4 {
		goto bL
	}
	ji = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = jl
	ez = Fn10146(m, b+832, b+816)
	a = m.M
	if ez != 0 {
		goto c
	}
	goto i
bL:
	if base.I32_trunc_sat_f64_u(cS) != base.I32_trunc_sat_f64_u(cT) {
		goto c
	}
	goto i
bK:
	jm = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = jp
	eA = Fn10130(m, b+800, b+784)
	a = m.M
	if eA != 0 {
		goto i
	}
	goto c
ax:
	jq = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = jr
	Fn9872(m, b+3328, b+768)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	goto ay
H:
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3312)) = e
	if g != 72 {
		goto bM
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto S
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto S
	}
	n = base.I32_trunc_sat_f64_u(e)
bN:
	if 2147483646 < uint32(n) {
		goto T
	}
	if base.F64_ne(e, base.F64_convert_i32_u(n)) != 0 {
		goto T
	}
	mn = *(*float64)(unsafe.Add(a, uint32(l5)))
	bg = base.I32_trunc_sat_f64_u(mn)
	al = c + bg
	eI = *(*int32)(unsafe.Add(a, uint32(al)))
	if uint32(eI) <= uint32(n) {
		goto x
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(al)+8))
	if uint32(eJ) <= uint32(n) {
		goto x
	}
	eK = *(*int32)(unsafe.Add(a, uint32(al)+4))
	t = *(*int64)(unsafe.Add(a, uint32(c+eK+n<<3)))
	if t == 0 {
		goto x
	}
	if 18444492273895866367 < uint64(t) {
		goto bO
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = t
y:
	ch = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = ch
	jP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = jP
	if base.I32_wrap_i64(ch) != 0 {
		goto bP
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = base.F64_convert_i32_u(bg)
	ci = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ci
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = jQ
	Fn9424(m, b+5392, b+560, n)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	jR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = jR
	jS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = jS
bP:
	jT = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = jT
	jU = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = jU
z:
	jV = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = jV
	jW = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = jW
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3312)) = e
	if bb != 72 {
		goto bQ
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto U
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto U
	}
	o = base.I32_trunc_sat_f64_u(e)
bR:
	if 2147483646 < uint32(o) {
		goto V
	}
	if base.F64_ne(e, base.F64_convert_i32_u(o)) != 0 {
		goto V
	}
	mo = *(*float64)(unsafe.Add(a, uint32(l6)))
	bi = base.I32_trunc_sat_f64_u(mo)
	am = c + bi
	eP = *(*int32)(unsafe.Add(a, uint32(am)))
	if uint32(eP) <= uint32(o) {
		goto A
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(am)+8))
	if uint32(eQ) <= uint32(o) {
		goto A
	}
	eR = *(*int32)(unsafe.Add(a, uint32(am)+4))
	u = *(*int64)(unsafe.Add(a, uint32(c+eR+o<<3)))
	if u == 0 {
		goto A
	}
	if 18444492273895866367 < uint64(u) {
		goto bS
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = u
B:
	ck = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = ck
	kf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = kf
	if base.I32_wrap_i64(ck) != 0 {
		goto bT
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = base.F64_convert_i32_u(bi)
	cl = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cl
	kg = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = kg
	Fn9424(m, b+5392, b+448, o)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	kh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = kh
	ki = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = ki
bT:
	kj = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = kj
	kk = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = kk
C:
	if be&1 != 0 {
		goto bU
	}
	eW = Fn10113(m, eB+6285, A)
	a = m.M
bU:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = i
	eX = *(*int32)(unsafe.Add(a, uint32(j)))
	kl = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = kl
	km = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = km
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = i
	kn = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ko
	kp = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = kp
	kq = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = kq
	Fn2202(m, b+3024, b+432, eX, b+416, b+400, b+384, b+368)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	kr = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = kr
	ks = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ks
	Fn10157(m, b+5392, b+352, 468040, 5604072)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = as
	kt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = kt
	if 1 < uint64(as+-1) {
		goto bV
	}
	cV = *(*float64)(unsafe.Add(a, uint32(b)+3312))
	cW = float64(0)
	if base.F64_gt(cV, cW)|base.F64_lt(cV, cW) != 1 {
		goto D
	}
bW:
	e7 = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	if e7 == 0 {
		goto bX
	}
	cs = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = ct
	cu = 4682411004372451328
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = cu
	cv = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cv
	Fn9303(m, b+5392, b+320, b+304, -378767545)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	kI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = kI
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = kJ
	kK = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = kK
	kL = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = kL
	Fn10157(m, b+3248, b+288, 433376, 5604216)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	kM = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = kM
	kN = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = kN
	kO = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = kO
	kP = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = kP
	kQ = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = kQ
	kR = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = kR
	Fn9870(m, b+5392, b+272, b+256, b+240)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	kS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = kS
	kT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = kT
bY:
	e = base.F64_add(e, float64(1))
	be = 1
	goto aw
az:
	jt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = jv
	jw = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = jw
	eG = Fn10149(m, b+752, b+736)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	if eG != -1 {
		goto aA
	}
	goto H
x:
	cg = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = cg
	goto y
bM:
	if g&bc != bd {
		goto bZ
	}
	jD = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = jD
	jE = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = jG
	Fn9060(m, b+5392, b+624, b+608)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	jH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = jH
	jI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = jI
	goto z
S:
	if base.F64_gt(e, float64(0)) != 0 {
		goto b0
	}
	bf = 0
b1:
	n = bf
	goto bN
b0:
	bf = -1
	goto b1
T:
	jx = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = jy
	jz = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = jA
	Fn9878(m, b+5392, b+592, b+576)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	jB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = jC
	goto z
bO:
	if t&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = int64(uint64(t)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto y
bZ:
	jJ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = jK
	jL = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = jM
	Fn9878(m, b+5392, b+656, b+640)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	jN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = jN
	jO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = jO
	goto z
A:
	cj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = cj
	goto B
bQ:
	if bb&bc != bd {
		goto b2
	}
	j3 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = j3
	j4 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = j4
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = j5
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = j6
	Fn9060(m, b+5392, b+512, b+496)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = j7
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = j8
	goto C
U:
	if base.F64_gt(e, float64(0)) != 0 {
		goto b3
	}
	bh = 0
b4:
	o = bh
	goto bR
b3:
	bh = -1
	goto b4
V:
	jX = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = jX
	jY = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = jY
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = jZ
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = j0
	Fn9878(m, b+5392, b+480, b+464)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = j1
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = j2
	goto C
bS:
	if u&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(u)), float64(2.251799813685248e+15))
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = int64(uint64(u)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = base.F64_convert_i32_u(base.I32_wrap_i64(u))
	goto B
b2:
	j9 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = j9
	ka = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = kb
	kc = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = kc
	Fn9878(m, b+5392, b+544, b+528)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	kd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = kd
	ke = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = ke
	goto C
D:
	bj = Fn10106(m, 0, 2)
	a = m.M
	bk = c + bj
	*(*int32)(unsafe.Add(a, uint32(bk))) = 1
	cm = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(cm) {
		goto b5
	}
	at = cm
b6:
	if at == 0 {
		goto b7
	}
	cn = at
b8:
	*(*int64)(unsafe.Add(a, uint32(bk)+16)) = cn
	kw = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = kw
	kx = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = kx
	Fn10157(m, b+5392, b+160, 755752, 5604144)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	cX = base.F64_convert_i32_u(bj)
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = cX
	co = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = cp
	cq = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = co
	ky = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ky
	Fn9212(m, b+5392, b+144, b+128)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	bl = 2
	Fn9120(m, b+3248, bl)
	a = m.M
	mp = *(*float64)(unsafe.Add(a, uint32(b)+3248))
	G = c + base.I32_trunc_sat_f64_u(mp)
	e3 = 18434
	*(*uint16)(unsafe.Add(a, uint32(G)+16)) = uint16(e3)
	*(*float64)(unsafe.Add(a, uint32(G)+32)) = cX
	*(*int64)(unsafe.Add(a, uint32(G)+24)) = 0
	*(*uint16)(unsafe.Add(a, uint32(G))) = uint16(bl)
	bm = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[32])))
	if bm != 0 {
		goto b9
	}
	e4 = Fn10115(m, 755872)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = base.F64_convert_i32_u(e4)
	cr = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cr
	kz = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = kz
	kA = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = kA
	kB = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = kB
	Fn9394(m, b+5392, b+112, 2500944, b+96)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
ca:
	e6 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if e6 == 0 {
		goto cb
	}
	kC = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = kC
	kD = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = kD
	kE = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = kE
	kF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = kF
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto b
bV:
	if as == 0 {
		goto D
	}
	ku = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ku
	kv = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = kv
	e0 = Fn10003(m, b+336)
	a = m.M
	if e0 != 0 {
		goto bW
	}
	goto D
b5:
	at = 9221120237041090560
	goto b6
b7:
	cn = -2243003720663040
	goto b8
b9:
	*(*uint16)(unsafe.Add(a, uint32(G)+6)) = uint16(bm)
	goto ca
cb:
	kG = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kG
	kH = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kH
	goto b
bX:
	kU = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = kU
	kV = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = kV
	Fn10157(m, b+5392, b+224, 433376, 5604288)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	kW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = kW
	kX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = kX
	S = Fn10049(m, eC, 72)
	a = m.M
	T = c + S
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = S + 16
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(T))) = bn
	kY = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = kY
	kZ = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = kZ
	Fn10109(m, S, bn, b+208)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = base.F64_convert_i32_u(S)
	cw = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cw
	k0 = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = k0
	k1 = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = k1
	k2 = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = k2
	Fn9301(m, b+5392, b+192, b+176)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	k3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = k3
	k4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = k4
	goto bY
bG:
	*(*uint16)(unsafe.Add(a, uint32(H)+6)) = uint16(bq)
	goto bH
bI:
	le = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = le
	lf = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(l0))) = lf
	goto b
aB:
	*(*uint16)(unsafe.Add(a, uint32(I)+6)) = uint16(bs)
	goto aC
aD:
	lp = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = lp
	lq = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(l0))) = lq
	goto b
bD:
	*(*uint16)(unsafe.Add(a, uint32(J)+6)) = uint16(bv)
	goto bE
bF:
	lA = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = lA
	lB = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(l0))) = lB
	goto b
ak:
	*(*uint16)(unsafe.Add(a, uint32(y)+6)) = uint16(bx)
	goto al
am:
	lK = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = lK
	lL = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(l0))) = lL
	goto b
}
func Fn3729(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ef, b, eg, eh, ei, aY, c, i, ej, j, ah, ek, aZ, a0, a1, el int32
	var em, a2, k, en, l, ai, eo, a3, a4, a5, ep, eq, er, es, et, a6 int32
	var n, eu, o, aj, ev, a7, a8, a9, ew, ex, ba, ey, ez, bb, p, eA int32
	var q, ak, eB, bc, bd, be, eC, eD, eE, eF, bf, r, eG, s, al, eH int32
	var bg, bh, bi, eI, eJ, bj, t, eK, u, am, eL, bk, bl, bm, eM, eN int32
	var eO, f, eP, g, eQ, h, bn, an, eR, eS, eT, bo, eU, eV, eW, eX int32
	var eY, eZ, e0, bp, v, e1, w, ao, e2, bq, br, bs, e3, e4, e5, e6 int32
	var e7, e8, e9, fa, fb, fc, bt, fd, bu, x, fe, y, ap, ff, bv, bw int32
	var bx, fg, fh, by, z, fi, A, aq, fj, bz, bA, bB, fk, fl, fm, fn int32
	var fo, fp, fq, fr, bC, bD, B, fs, C, ar, ft, bE, bF, bG, fu, fv int32
	var fw, fx, fy, bH, D, fz, E, as, fA, bI, bJ, bK, fB, fC, bL, F int32
	var fD, G, at, fE, bM, bN, bO, fF, bP, H, fG, I, au, fH, bQ, bR int32
	var bS, fI, fJ, fK, bT, J, fL, K, av, fM, bU, bV, bW, fN, fO, bX int32
	var L, fP, N, aw, fQ, bY, bZ, b0, fR, fS, fT, fU, fV, b1, O, fW int32
	var P, ax, fX, b2, b3, b4, fY, fZ, b5, Q, f0, R, ay, f1, b6, b7 int32
	var b8, f2, f3, b9, S, f4, T, az, f5, ca, cb, cc, f6, f7, f8, cd int32
	var f9, ga, gb, gc, ce, gd, ge, gf, cf, U, gg, V, aA, gh, cg, ch int32
	var ci, gi, gj, gk, gl, cj, W, gm, X, aB, gn, ck, cl, cm, gp, gq int32
	var gr, gs, gt, gu, gv, gw, cn, Y, gx, Z, aC, gy, co, cp, cq, gz int32
	var gA, gB, gC, cr, aa, gD, ab, aD, gE, cs, ct, cu, gF, gG, gH int32
	var d, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, aE, aF, cv, cw, gS int64
	var gT, gU, gV, gW, gX, cx, cy, gY, gZ, g0, g1, cz, g2, g3, g4, g5 int64
	var g6, g7, g8, g9, ha, hb, hc, hd, aG, aH, he, hf, hg, hh, cA, ac int64
	var hi, hj, hk, cB, hl, hm, hn, ho, hp, hq, cC, cD, hr, hs, ht, hu int64
	var hv, hw, hx, hy, hz, hA, hB, hC, aI, aJ, cE, cF, hD, hE, hF, hG int64
	var hH, hI, cG, cH, hJ, hK, hL, hM, cI, cJ, cK, cL, cM, cN, e, cO int64
	var cP, hN, hO, hP, hQ, cQ, cR, hR, hS, hT, hU, cS, cT, hV, cU, hW int64
	var hX, hY, cV, cW, cX, ad, hZ, cY, h0, h1, cZ, ae, h2, h3, h4, c0 int64
	var h5, h6, h7, h8, h9, ia, ib, ic, c1, c2, id, ie, ig, ih, ii, ij int64
	var ik, il, im, in, io, ip, iq, ir, is, it, iu, iv, iw, ix, iy, iz int64
	var iA, iB, iC, iD, c3, iE, iF, iG, iH, iI, iJ, iK, iL, aK, aL, c4 int64
	var c5, iM, iN, iO, iP, iQ, iR, c6, c7, iS, iT, iU, iV, iW, iX, c8 int64
	var iY, iZ, i0, i1, i2, i3, c9, i4, i5, i6, i7, i8, i9, ja, jb, aM int64
	var aN, da, db, jc, jd, je, jf, jg, jh, dc, ji, jj, jk, jl, jm, jn int64
	var dd, de, jo, jp, jq, jr, js, jt, ju, jv, df, dg, jw, jx, jy, jz int64
	var jA, jB, jC, jD, aO, aP, dh, di, jE, jF, jG, jH, jI, jJ, jK, jL int64
	var jM, jN, jO, jP, jQ, jR, dj, dk, jS, jT, jU, jV, jW, jX, jY, jZ int64
	var aQ, aR, dl, dm, j0, j1, aS, j2, j3, j4, j5, j6, j7, j8, j9, dn int64
	var ka, kb, kc, kd, ke, kf, do, dp, kg, kh, ki, kj, kk, kl, km, kn int64
	var aT, aU, dq, dr, ko, kp, kq, kr, ks, kt, ds, dt, ku, kv, kw, kx int64
	var af, ky, kz, kA, kB, kC, du, kD, kE, kF, kG, ag, kH, kI, kJ, dv int64
	var kK, kL, kM, kN, kO, kP, kQ, kR, dw, dx, kS, kT, kU, kV, kW, kX int64
	var kY, kZ, dy, dz, k0, k1, k2, k3, k4, k5, k6, k7, k8, k9, dA, dB int64
	var la, lb, dC, lc, ld, dD, le, lf, dE, dF, aV, aW, lg, lh, li, lj int64
	var lk, ll, lm, ln, lo, lp, dG, dH, dI, dJ, lq, lr, ls, lt, lu, lv int64
	var lw, lx, dK, dL, ly, lz, lA, lB, lC, lD, lE, lF, lG, lH, lI, lJ int64
	var lK, lL, lM, lN, dM, dN, lO, lP, lQ, lR, lS, lT, lU, lV, lW, lX int64
	var lY, lZ, l5, l6, l7, l8, l9, ma, dO, dP, mb, mc, md, me, dQ int64
	var mf, mg, mh, mi, dR, dS, mj, mk, ml, dT, dU, mm, mn, mo, mp, mq float64
	var mr, aX, ms, mt, dV, dW, mu, dX, dY, mv, mw, mx, my, dZ, d0, mz float64
	var mA, mB, mC, mD, d1, d2, mE, d3, d4, mF, mG, mH, d5, d6, mI, mJ float64
	var mK, mL, mM, mN, mO, mP, mQ, mR, d7, d8, mS, mT, mU, mV, mW, mX float64
	var mY, d9, ea, mZ, eb, ec, m0, m1, m2, m3, m4, ed, ee, m5, m6, m7 float64
	var m8 float64
	_ = eQ
	ef = m.G0
	b = ef - 5056
	m.G0 = b
	if 33030144 <= uint32(b+3008) {
		goto q
	}
	eg = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(eg-(b+3008)) < 131073 {
		goto q
	}
	Fn8678(m, b+3008)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
q:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = d
	gI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = gL
	Fn3728(m, b+2992, l1, b+2432, b+2416)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	gM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = gN
	aY = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	mf = *(*float64)(unsafe.Add(a, uint32(l3)))
	gO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if gO == 7 {
		goto V
	}
	i = aY
W:
	if i == 0 {
		j = aY
		goto X
	}
	ej = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = ej
X:
	if j == 0 {
		goto r
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[33])))
	if int32(uint32(ah)>>16) != j {
		goto r
	}
	ek = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	aZ = c + ek
	a0 = ah & 65535
	a1 = a0 << 3
	gP = int64(*(*uint8)(unsafe.Add(a, uint32(aZ+a0+a1&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = gP
	mg = *(*float64)(unsafe.Add(a, uint32(aZ+a1+ah&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = mg
Y:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = aE
	cv = 4683248282477002752
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = cv
	cw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = aF
	gS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = gT
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = cv
	Fn9870(m, b+2752, b+2384, b+2368, b+2352)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	a2 = 0
	mh = *(*float64)(unsafe.Add(a, uint32(l3)))
	gU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if gU == 7 {
		goto Z
	}
	k = a2
aa:
	if k == 0 {
		l = a2
		goto ab
	}
	en = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = en
ab:
	if l == 0 {
		goto s
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[34])))
	if int32(uint32(ai)>>16) != l {
		goto s
	}
	eo = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	a3 = c + eo
	a4 = ai & 65535
	a5 = a4 << 3
	gV = int64(*(*uint8)(unsafe.Add(a, uint32(a3+a4+a5&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = gV
	mi = *(*float64)(unsafe.Add(a, uint32(a3+a5+ai&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = mi
ac:
	cx = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = cx
	gY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = gZ
	Fn9881(m, b+2752, b+2320, b+2304)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	g0 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = g1
	Fn10157(m, b+2992, b+2288, 146776, 3889608)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	cz = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	if 1 < uint64(cz+-1) {
		goto ad
	}
	dR = *(*float64)(unsafe.Add(a, uint32(b)+2992))
	dS = float64(0)
	if base.F64_gt(dR, dS)|base.F64_lt(dR, dS) == 1 {
		goto t
	}
u:
	ht = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = hu
	Fn10157(m, b+2976, b+2064, 146680, 3889896)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	hv = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = hw
	eF = Fn10129(m, b+2048, 97528, 4)
	a = m.M
	if eF == 0 {
		goto ae
	}
	hx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = hy
	bf = 0
	mo = *(*float64)(unsafe.Add(a, uint32(l3)))
	hz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if hz == 7 {
		goto af
	}
	r = bf
ag:
	if r == 0 {
		s = bf
		goto ah
	}
	eG = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = eG
ah:
	if s == 0 {
		goto v
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[35])))
	if int32(uint32(al)>>16) != s {
		goto v
	}
	eH = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	bg = c + eH
	bh = al & 65535
	bi = bh << 3
	hA = int64(*(*uint8)(unsafe.Add(a, uint32(bg+bh+bi&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = hA
	mp = *(*float64)(unsafe.Add(a, uint32(bg+bi+al&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = mp
ai:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = aI
	cE = 4681438486337683456
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = cE
	cF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = aJ
	hD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = hE
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = cE
	Fn9870(m, b+2752, b+2016, b+2000, b+1984)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	bj = 0
	mq = *(*float64)(unsafe.Add(a, uint32(l3)))
	hF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if hF == 7 {
		goto aj
	}
	t = bj
ak:
	if t == 0 {
		u = bj
		goto al
	}
	eK = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = eK
al:
	if u == 0 {
		goto w
	}
	am = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[36])))
	if int32(uint32(am)>>16) != u {
		goto w
	}
	eL = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	bk = c + eL
	bl = am & 65535
	bm = bl << 3
	hG = int64(*(*uint8)(unsafe.Add(a, uint32(bk+bl+bm&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = hG
	mr = *(*float64)(unsafe.Add(a, uint32(bk+bm+am&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = mr
am:
	cG = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = cG
	hJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = hK
	Fn9881(m, b+2752, b+1952, b+1936)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
ae:
	hL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = hM
	Fn10157(m, b+2752, b+1920, 146936, 3890112)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = cJ
	cK = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = cK
	cL = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = cI
	f = c + l1
	Fn9877(m, b+2896, b+1904, b+1888)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	cM = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	cN = cM & 4294967295
	aX = base.F64_convert_i32_u(l1)
	g = base.I32_wrap_i64(cM)
	eQ = base.B2i32(g != 72)
	h = 1
e:
	if g != 72 {
		goto an
	}
	ms = *(*float64)(unsafe.Add(a, uint32(b)+2896))
	bn = base.I32_trunc_sat_f64_u(ms)
	an = c + bn
	eR = *(*int32)(unsafe.Add(a, uint32(an)))
	if eR == 0 {
		goto g
	}
	eS = *(*int32)(unsafe.Add(a, uint32(an)+8))
	if eS == 0 {
		goto g
	}
	eT = *(*int32)(unsafe.Add(a, uint32(an)+4))
	e = *(*int64)(unsafe.Add(a, uint32(c+eT)))
	if e == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(e) {
		goto ao
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = e
h:
	cT = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = cT
	hV = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = hV
	if base.I32_wrap_i64(cT) != 0 {
		goto ap
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = base.F64_convert_i32_u(bn)
	cU = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = cU
	hW = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = hW
	Fn9424(m, b+2960, b+1808, 0)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
ap:
	hX = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = hY
x:
	cV = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = 37
	cW = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = aX
	cX = int64(*(*uint8)(unsafe.Add(a, uint32(f)+96)))
	mt = *(*float64)(unsafe.Add(a, uint32(f)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = mt
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = cW
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = cX
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = hZ
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = cV
	Fn9870(m, b+2608, b+1792, b+1776, b+1760)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	cY = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	if 1 < uint64(cY+-1) {
		goto aq
	}
	dV = *(*float64)(unsafe.Add(a, uint32(b)+2608))
	dW = float64(0)
	if base.F64_gt(dV, dW)|base.F64_lt(dV, dW) != 1 {
		goto i
	}
j:
	h7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = h8
	bp = 0
	mv = *(*float64)(unsafe.Add(a, uint32(l3)))
	h9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if h9 == 7 {
		goto ar
	}
	v = bp
as:
	if v == 0 {
		w = bp
		goto at
	}
	e1 = int32(*(*uint16)(unsafe.Add(a, uint32(c+v)+6)))
	w = e1
at:
	if w == 0 {
		goto y
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c+3890184+w<<2&28)))
	if int32(uint32(ao)>>16) != w {
		goto y
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(c+v)+12))
	bq = c + e2
	br = ao & 65535
	bs = br << 3
	ia = int64(*(*uint8)(unsafe.Add(a, uint32(bq+br+bs&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = ia
	mw = *(*float64)(unsafe.Add(a, uint32(bq+bs+ao&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = mw
au:
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = c1
	if g != 72 {
		goto av
	}
	mx = *(*float64)(unsafe.Add(a, uint32(b)+2896))
	e4 = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(mx))+12))
	if e4 == 0 {
		goto aw
	}
	id = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = ie
	Fn10157(m, b+2816, b+1600, 212672, 3890256)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	ig = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = ij
	Fn9881(m, b+2832, b+1584, b+1568)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
ax:
	io = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = ip
ay:
	iw = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	iz = *(*int64)(unsafe.Add(a, uint32(l3)))
	iA = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = iB
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = iz
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = iy
	Fn9870(m, b+2752, b+1536, b+1520, b+1504)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	if cN != 72 {
		goto az
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = 1
	my = *(*float64)(unsafe.Add(a, uint32(b)+2896))
	fb = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(my))))
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = base.F64_convert_i32_u(fb)
aA:
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	if 1 < uint64(c3+-1) {
		goto aB
	}
	dZ = *(*float64)(unsafe.Add(a, uint32(b)+2928))
	d0 = float64(0)
	if base.F64_gt(dZ, d0)|base.F64_lt(dZ, d0) != 1 {
		h = 0
		goto e
	}
aC:
	iG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = iH
	bu = 0
	mz = *(*float64)(unsafe.Add(a, uint32(l3)))
	iI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if iI == 7 {
		goto aD
	}
	x = bu
aE:
	if x == 0 {
		y = bu
		goto aF
	}
	fe = int32(*(*uint16)(unsafe.Add(a, uint32(c+x)+6)))
	y = fe
aF:
	if y == 0 {
		goto z
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c+3890328+y<<2&28)))
	if int32(uint32(ap)>>16) != y {
		goto z
	}
	ff = *(*int32)(unsafe.Add(a, uint32(c+x)+12))
	bv = c + ff
	bw = ap & 65535
	bx = bw << 3
	iJ = int64(*(*uint8)(unsafe.Add(a, uint32(bv+bw+bx&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = iJ
	mA = *(*float64)(unsafe.Add(a, uint32(bv+bx+ap&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = mA
aG:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = aK
	c4 = 4631389266797133824
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = c4
	c5 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = aL
	iM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = iN
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = c4
	Fn9870(m, b+2752, b+1440, b+1424, b+1408)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	by = 0
	mB = *(*float64)(unsafe.Add(a, uint32(l3)))
	iO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if iO == 7 {
		goto aH
	}
	z = by
aI:
	if z == 0 {
		A = by
		goto aJ
	}
	fi = int32(*(*uint16)(unsafe.Add(a, uint32(c+z)+6)))
	A = fi
aJ:
	if A == 0 {
		goto A
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c+3890400+A<<2&28)))
	if int32(uint32(aq)>>16) != A {
		goto A
	}
	fj = *(*int32)(unsafe.Add(a, uint32(c+z)+12))
	bz = c + fj
	bA = aq & 65535
	bB = bA << 3
	iP = int64(*(*uint8)(unsafe.Add(a, uint32(bz+bA+bB&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = iP
	mC = *(*float64)(unsafe.Add(a, uint32(bz+bB+aq&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = mC
aK:
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = c6
	iS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = iT
	Fn9881(m, b+2752, b+1376, b+1360)
	a = m.M
	fl = m.ExcPending
	if fl == 0 {
		h = 0
		goto e
	}
a:
	return
V:
	i = base.I32_trunc_sat_f64_u(mf)
	goto W
r:
	gQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = gR
	Fn9162(m, b+2752, b+2400, 444072, 3889464)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	goto Y
Z:
	k = base.I32_trunc_sat_f64_u(mh)
	goto aa
s:
	gW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = gX
	Fn9162(m, b+2752, b+2336, 444040, 3889536)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	goto ac
f:
	gH = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if gH == 0 {
		goto aL
	}
	md = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = md
	me = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = me
aM:
	m.G0 = b + 5056
	return
t:
	g4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = g5
	Fn10157(m, b+2976, b+2256, 146776, 3889680)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = g9
	a6 = 0
	mj = *(*float64)(unsafe.Add(a, uint32(l3)))
	ha = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ha == 7 {
		goto aN
	}
	n = a6
aO:
	if n == 0 {
		o = a6
		goto aP
	}
	eu = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = eu
aP:
	if o == 0 {
		goto B
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[37])))
	if int32(uint32(aj)>>16) != o {
		goto B
	}
	ev = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	a7 = c + ev
	a8 = aj & 65535
	a9 = a8 << 3
	hb = int64(*(*uint8)(unsafe.Add(a, uint32(a7+a8+a9&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = hb
	mk = *(*float64)(unsafe.Add(a, uint32(a7+a9+aj&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = mk
aQ:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = aG
	he = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = hh
	Fn9870(m, b+2752, b+2224, b+2208, b+2192)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = base.F64_convert_i32_u(l1)
	ba = c + l1
	cA = int64(*(*uint8)(unsafe.Add(a, uint32(ba)+80)))
	ml = *(*float64)(unsafe.Add(a, uint32(ba)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = ml
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = ac
	hi = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = hk
	Fn9870(m, b+2720, b+2176, b+2160, b+2144)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	cB = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	if 1 < uint64(cB+-1) {
		goto aR
	}
	dT = *(*float64)(unsafe.Add(a, uint32(b)+2720))
	dU = float64(0)
	if base.F64_gt(dT, dU)|base.F64_lt(dT, dU) != 1 {
		goto k
	}
	goto f
ad:
	if cz == 0 {
		goto u
	}
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = g3
	es = Fn10003(m, b+2272)
	a = m.M
	if es == 0 {
		goto u
	}
	goto t
aN:
	n = base.I32_trunc_sat_f64_u(mj)
	goto aO
B:
	hc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = hd
	Fn9162(m, b+2752, b+2240, 443768, 3889752)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	goto aQ
k:
	bb = 0
	mm = *(*float64)(unsafe.Add(a, uint32(l3)))
	hn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if hn == 7 {
		goto aS
	}
	p = bb
aT:
	if p == 0 {
		q = bb
		goto aU
	}
	eA = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = eA
aU:
	if q == 0 {
		goto C
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[38])))
	if int32(uint32(ak)>>16) != q {
		goto C
	}
	eB = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	bc = c + eB
	bd = ak & 65535
	be = bd << 3
	ho = int64(*(*uint8)(unsafe.Add(a, uint32(bc+bd+be&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = ho
	mn = *(*float64)(unsafe.Add(a, uint32(bc+be+ak&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = mn
aV:
	cC = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = cC
	hr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = hs
	Fn9881(m, b+2752, b+2096, b+2080)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	goto f
aR:
	if cB == 0 {
		goto k
	}
	hl = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = hm
	ez = Fn10003(m, b+2128)
	a = m.M
	if ez != 0 {
		goto f
	}
	goto k
aS:
	p = base.I32_trunc_sat_f64_u(mm)
	goto aT
C:
	hp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = hq
	Fn9162(m, b+2752, b+2112, 268064, 3889824)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	goto aV
af:
	r = base.I32_trunc_sat_f64_u(mo)
	goto ag
v:
	hB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = hC
	Fn9162(m, b+2752, b+2032, 444072, 3889968)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	goto ai
aj:
	t = base.I32_trunc_sat_f64_u(mq)
	goto ak
w:
	hH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = hI
	Fn9162(m, b+2752, b+1968, 444040, 3890040)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	goto am
aW:
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = 0
	if g != 72 {
		goto aX
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = 1
	mD = *(*float64)(unsafe.Add(a, uint32(b)+2896))
	fm = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(mD))))
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = base.F64_convert_i32_u(fm)
aY:
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	if 1 < uint64(c8+-1) {
		goto aZ
	}
	d1 = *(*float64)(unsafe.Add(a, uint32(b)+2976))
	d2 = float64(0)
	if base.F64_gt(d1, d2)|base.F64_lt(d1, d2) != 1 {
		goto l
	}
m:
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = 4607182418800017408
	i6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = i7
	bD = 0
	mF = *(*float64)(unsafe.Add(a, uint32(l3)))
	i8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if i8 == 7 {
		goto a0
	}
	B = bD
a1:
	if B == 0 {
		C = bD
		goto a2
	}
	fs = int32(*(*uint16)(unsafe.Add(a, uint32(c+B)+6)))
	C = fs
a2:
	if C == 0 {
		goto D
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c+C<<2&28)+uint32(_consts[39])))
	if int32(uint32(ar)>>16) != C {
		goto D
	}
	ft = *(*int32)(unsafe.Add(a, uint32(c+B)+12))
	bE = c + ft
	bF = ar & 65535
	bG = bF << 3
	i9 = int64(*(*uint8)(unsafe.Add(a, uint32(bE+bF+bG&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = i9
	mG = *(*float64)(unsafe.Add(a, uint32(bE+bG+ar&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = mG
a3:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = aM
	da = 4638355772470722560
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = da
	db = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = aN
	jc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = jd
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = da
	Fn9870(m, b+2752, b+1264, b+1248, b+1232)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	if cN != 72 {
		goto a4
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = 1
	mH = *(*float64)(unsafe.Add(a, uint32(b)+2896))
	fw = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(mH))))
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = base.F64_convert_i32_u(fw)
a5:
	dc = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	if 1 < uint64(dc+-1) {
		goto a6
	}
	d5 = *(*float64)(unsafe.Add(a, uint32(b)+2960))
	d6 = float64(0)
	if base.F64_gt(d5, d6)|base.F64_lt(d5, d6) == 1 {
		goto E
	}
n:
	jU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = jV
	bX = 0
	mQ = *(*float64)(unsafe.Add(a, uint32(l3)))
	jW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if jW == 7 {
		goto a7
	}
	L = bX
a8:
	if L == 0 {
		N = bX
		goto a9
	}
	fP = int32(*(*uint16)(unsafe.Add(a, uint32(c+L)+6)))
	N = fP
a9:
	if N == 0 {
		goto F
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c+N<<2&28)+uint32(_consts[40])))
	if int32(uint32(aw)>>16) != N {
		goto F
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(c+L)+12))
	bY = c + fQ
	bZ = aw & 65535
	b0 = bZ << 3
	jX = int64(*(*uint8)(unsafe.Add(a, uint32(bY+bZ+b0&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = jX
	mR = *(*float64)(unsafe.Add(a, uint32(bY+b0+aw&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = mR
ba:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = aQ
	dl = 4638496509959077888
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = dl
	dm = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = aR
	j0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = j0
	j1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = j1
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = dl
	Fn9870(m, b+2752, b+928, b+912, b+896)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
G:
	aS = int64(*(*uint32)(unsafe.Add(a, uint32(l4)+8)))
	if aS != 9 {
		goto bb
	}
	j2 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = j2
	j3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = j3
	Fn8799(m, b+2752, b+864)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = j4
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = j5
bc:
	dn = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	if 1 < uint64(dn+-1) {
		goto bd
	}
	d7 = *(*float64)(unsafe.Add(a, uint32(b)+2976))
	d8 = float64(0)
	if base.F64_gt(d7, d8)|base.F64_lt(d7, d8) == 1 {
		goto H
	}
b:
	cr = 0
	m7 = *(*float64)(unsafe.Add(a, uint32(l3)))
	l7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if l7 == 7 {
		goto be
	}
	aa = cr
bf:
	if aa == 0 {
		ab = cr
		goto bg
	}
	gD = int32(*(*uint16)(unsafe.Add(a, uint32(c+aa)+6)))
	ab = gD
bg:
	if ab == 0 {
		goto I
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c+ab<<2&28)+uint32(_consts[41])))
	if int32(uint32(aD)>>16) != ab {
		goto I
	}
	gE = *(*int32)(unsafe.Add(a, uint32(c+aa)+12))
	cs = c + gE
	ct = aD & 65535
	cu = ct << 3
	l8 = int64(*(*uint8)(unsafe.Add(a, uint32(cs+ct+cu&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = l8
	m8 = *(*float64)(unsafe.Add(a, uint32(cs+cu+aD&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = m8
bh:
	dO = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = dP
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dP
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dO
	mb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = mb
	mc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = mc
	Fn9881(m, b+2752, b+16, b)
	a = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	goto f
g:
	cS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = cS
	goto h
an:
	if g&-129 != 67 {
		goto bi
	}
	cO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = cO
	cP = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = cP
	hN = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = hO
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = cP
	Fn9060(m, b+2752, b+1840, b+1824)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	hP = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = hQ
	goto x
ao:
	if e&4398046511104 != 0 {
		bo = b + 2752
		*(*int64)(unsafe.Add(a, uint32(bo)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bo))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto h
bi:
	cQ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = cQ
	cR = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = cR
	hR = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = hS
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = cR
	Fn9878(m, b+2752, b+1872, b+1856)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	hT = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = hU
	goto x
o:
	goto aW
i:
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = aX
	cZ = int64(*(*uint8)(unsafe.Add(a, uint32(f)+112)))
	mu = *(*float64)(unsafe.Add(a, uint32(f)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = mu
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = ae
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = h4
	Fn9870(m, b+2576, b+1728, b+1712, b+1696)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	if 1 < uint64(c0+-1) {
		goto bj
	}
	dX = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	dY = float64(0)
	if base.F64_gt(dX, dY)|base.F64_lt(dX, dY) == 1 {
		goto j
	}
	goto o
aq:
	if cY == 0 {
		goto i
	}
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = h1
	eY = Fn10003(m, b+1744)
	a = m.M
	if eY != 0 {
		goto j
	}
	goto i
bj:
	if c0 == 0 {
		goto o
	}
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = h6
	e0 = Fn10003(m, b+1680)
	a = m.M
	if e0 == 0 {
		goto o
	}
	goto j
ar:
	v = base.I32_trunc_sat_f64_u(mv)
	goto as
y:
	ib = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = ic
	Fn9162(m, b+2752, b+1664, 443768, 3890184)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	goto au
av:
	iq = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = ir
	Fn10157(m, b+2784, b+1648, 212672, 6222120)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	is = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = is
	it = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = iv
	Fn9881(m, b+2848, b+1632, b+1616)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	goto ay
aw:
	ik = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = il
	Fn8737(m, b+2752, b+1552)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	im = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = im
	in = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = in
	goto ax
az:
	iC = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = iD
	Fn9872(m, b+2928, b+1488)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	goto aA
aB:
	bt = 0
	if c3 == 0 {
		h = bt
		goto e
	}
	iE = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = iF
	fd = Fn10003(m, b+1472)
	a = m.M
	if fd == 0 {
		h = bt
		goto e
	}
	goto aC
aD:
	x = base.I32_trunc_sat_f64_u(mz)
	goto aE
z:
	iK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = iL
	Fn9162(m, b+2752, b+1456, 444056, 3890328)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	goto aG
aH:
	z = base.I32_trunc_sat_f64_u(mB)
	goto aI
A:
	iQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = iR
	Fn9162(m, b+2752, b+1392, 444040, 3890400)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	goto aK
aX:
	iU = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = iV
	Fn9872(m, b+2752, b+1344)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	iW = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = iX
	goto aY
l:
	if g != 72 {
		goto bk
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = 1
	mE = *(*float64)(unsafe.Add(a, uint32(b)+2896))
	fp = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(mE))))
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = base.F64_convert_i32_u(fp)
bl:
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	if 1 < uint64(c9+-1) {
		goto bm
	}
	d3 = *(*float64)(unsafe.Add(a, uint32(b)+2960))
	d4 = float64(0)
	bC = base.F64_gt(d3, d4) | base.F64_lt(d3, d4) ^ 1
bn:
	if h&bC != 1 {
		goto G
	}
	goto m
aZ:
	if c8 == 0 {
		goto l
	}
	iY = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = iZ
	fo = Fn10003(m, b+1328)
	a = m.M
	if fo != 0 {
		goto m
	}
	goto l
bk:
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = i1
	Fn9872(m, b+2752, b+1312)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = i3
	goto bl
bm:
	if c9 != 0 {
		goto bo
	}
	if h&1 != 0 {
		goto m
	}
	goto G
bo:
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = i5
	fr = Fn10003(m, b+1296)
	a = m.M
	bC = base.B2i32(fr == 0)
	goto bn
a0:
	B = base.I32_trunc_sat_f64_u(mF)
	goto a1
D:
	ja = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = jb
	Fn9162(m, b+2752, b+1280, 444056, 3890472)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	goto a3
a4:
	je = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = je
	jf = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = jf
	Fn9872(m, b+2752, b+1216)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	jg = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = jh
	goto a5
E:
	bH = 0
	mI = *(*float64)(unsafe.Add(a, uint32(l3)))
	jk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if jk == 7 {
		goto bp
	}
	D = bH
bq:
	if D == 0 {
		E = bH
		goto br
	}
	fz = int32(*(*uint16)(unsafe.Add(a, uint32(c+D)+6)))
	E = fz
br:
	if E == 0 {
		goto J
	}
	as = *(*int32)(unsafe.Add(a, uint32(c+E<<2&28)+uint32(_consts[42])))
	if int32(uint32(as)>>16) != E {
		goto J
	}
	fA = *(*int32)(unsafe.Add(a, uint32(c+D)+12))
	bI = c + fA
	bJ = as & 65535
	bK = bJ << 3
	jl = int64(*(*uint8)(unsafe.Add(a, uint32(bI+bJ+bK&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = jl
	mJ = *(*float64)(unsafe.Add(a, uint32(bI+bK+as&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = mJ
bs:
	dd = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = dd
	jo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = jp
	Fn9881(m, b+2752, b+1168, b+1152)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	jq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = jr
	bL = 0
	mK = *(*float64)(unsafe.Add(a, uint32(l3)))
	js = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if js == 7 {
		goto bt
	}
	F = bL
bu:
	if F == 0 {
		G = bL
		goto bv
	}
	fD = int32(*(*uint16)(unsafe.Add(a, uint32(c+F)+6)))
	G = fD
bv:
	if G == 0 {
		goto K
	}
	at = *(*int32)(unsafe.Add(a, uint32(c+G<<2&28)+uint32(_consts[43])))
	if int32(uint32(at)>>16) != G {
		goto K
	}
	fE = *(*int32)(unsafe.Add(a, uint32(c+F)+12))
	bM = c + fE
	bN = at & 65535
	bO = bN << 3
	jt = int64(*(*uint8)(unsafe.Add(a, uint32(bM+bN+bO&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = jt
	mL = *(*float64)(unsafe.Add(a, uint32(bM+bO+at&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = mL
bw:
	df = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = df
	jw = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = jy
	jz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = jz
	bP = 0
	mM = *(*float64)(unsafe.Add(a, uint32(l3)))
	jA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if jA == 7 {
		goto bx
	}
	H = bP
by:
	if H == 0 {
		I = bP
		goto bz
	}
	fG = int32(*(*uint16)(unsafe.Add(a, uint32(c+H)+6)))
	I = fG
bz:
	if I == 0 {
		goto L
	}
	au = *(*int32)(unsafe.Add(a, uint32(c+I<<2&28)+uint32(_consts[44])))
	if int32(uint32(au)>>16) != I {
		goto L
	}
	fH = *(*int32)(unsafe.Add(a, uint32(c+H)+12))
	bQ = c + fH
	bR = au & 65535
	bS = bR << 3
	jB = int64(*(*uint8)(unsafe.Add(a, uint32(bQ+bR+bS&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = jB
	mN = *(*float64)(unsafe.Add(a, uint32(bQ+bS+au&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = mN
bA:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = aO
	dh = 4683344489744433152
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = dh
	di = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aO
	jE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	jF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = jF
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = jE
	Fn9870(m, b+2768, b+1104, b+1088, b+1072)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	jG = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = jG
	jH = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = jH
	jI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	jJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	jK = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = jK
	jL = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = jN
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = jJ
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = jI
	Fn9876(m, b+2752, b+1056, b+1040, b+1024, b+1008)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	bT = 0
	mO = *(*float64)(unsafe.Add(a, uint32(l3)))
	jO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if jO == 7 {
		goto bB
	}
	J = bT
bC:
	if J == 0 {
		K = bT
		goto bD
	}
	fL = int32(*(*uint16)(unsafe.Add(a, uint32(c+J)+6)))
	K = fL
bD:
	if K == 0 {
		goto M
	}
	av = *(*int32)(unsafe.Add(a, uint32(c+K<<2&28)+uint32(_consts[45])))
	if int32(uint32(av)>>16) != K {
		goto M
	}
	fM = *(*int32)(unsafe.Add(a, uint32(c+J)+12))
	bU = c + fM
	bV = av & 65535
	bW = bV << 3
	jP = int64(*(*uint8)(unsafe.Add(a, uint32(bU+bV+bW&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = jP
	mP = *(*float64)(unsafe.Add(a, uint32(bU+bW+av&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = mP
bE:
	dj = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = dj
	jS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = jS
	jT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = jT
	Fn9881(m, b+2752, b+976, b+960)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	goto n
a6:
	if dc == 0 {
		goto n
	}
	ji = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = jj
	fy = Fn10003(m, b+1200)
	a = m.M
	if fy == 0 {
		goto n
	}
	goto E
bp:
	D = base.I32_trunc_sat_f64_u(mI)
	goto bq
J:
	jm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = jn
	Fn9162(m, b+2752, b+1184, 444040, 3890544)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	goto bs
bt:
	F = base.I32_trunc_sat_f64_u(mK)
	goto bu
K:
	ju = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = jv
	Fn9162(m, b+2752, b+1136, 444120, 3890616)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	goto bw
bx:
	H = base.I32_trunc_sat_f64_u(mM)
	goto by
L:
	jC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = jC
	jD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = jD
	Fn9162(m, b+2752, b+1120, 444136, 3890688)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	goto bA
bB:
	J = base.I32_trunc_sat_f64_u(mO)
	goto bC
M:
	jQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = jR
	Fn9162(m, b+2752, b+992, 444040, 3890760)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	goto bE
a7:
	L = base.I32_trunc_sat_f64_u(mQ)
	goto a8
F:
	jY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = jY
	jZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = jZ
	Fn9162(m, b+2752, b+944, 444056, 3890832)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	goto ba
bb:
	j6 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = j6
	j7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = j7
	Fn10157(m, b+2752, b+880, 46288, 3890904)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = j8
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = j9
	goto bc
H:
	b1 = 0
	mS = *(*float64)(unsafe.Add(a, uint32(l3)))
	kc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if kc == 7 {
		goto bF
	}
	O = b1
bG:
	if O == 0 {
		P = b1
		goto bH
	}
	fW = int32(*(*uint16)(unsafe.Add(a, uint32(c+O)+6)))
	P = fW
bH:
	if P == 0 {
		goto N
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c+P<<2&28)+uint32(_consts[46])))
	if int32(uint32(ax)>>16) != P {
		goto N
	}
	fX = *(*int32)(unsafe.Add(a, uint32(c+O)+12))
	b2 = c + fX
	b3 = ax & 65535
	b4 = b3 << 3
	kd = int64(*(*uint8)(unsafe.Add(a, uint32(b2+b3+b4&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = kd
	mT = *(*float64)(unsafe.Add(a, uint32(b2+b4+ax&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = mT
bI:
	do = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = do
	kg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = kg
	kh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = kh
	Fn9881(m, b+2752, b+816, b+800)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	ki = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = kj
	b5 = 0
	mU = *(*float64)(unsafe.Add(a, uint32(l3)))
	kk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if kk == 7 {
		goto bJ
	}
	Q = b5
bK:
	if Q == 0 {
		R = b5
		goto bL
	}
	f0 = int32(*(*uint16)(unsafe.Add(a, uint32(c+Q)+6)))
	R = f0
bL:
	if R == 0 {
		goto O
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c+R<<2&28)+uint32(_consts[47])))
	if int32(uint32(ay)>>16) != R {
		goto O
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(c+Q)+12))
	b6 = c + f1
	b7 = ay & 65535
	b8 = b7 << 3
	kl = int64(*(*uint8)(unsafe.Add(a, uint32(b6+b7+b8&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = kl
	mV = *(*float64)(unsafe.Add(a, uint32(b6+b8+ay&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = mV
bM:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = aT
	dq = 4687774422092742656
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = dq
	dr = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aU
	ko = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ko
	kp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = kp
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = dq
	Fn9870(m, b+2752, b+768, b+752, b+736)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	b9 = 0
	mW = *(*float64)(unsafe.Add(a, uint32(l3)))
	kq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if kq == 7 {
		goto bN
	}
	S = b9
bO:
	if S == 0 {
		T = b9
		goto bP
	}
	f4 = int32(*(*uint16)(unsafe.Add(a, uint32(c+S)+6)))
	T = f4
bP:
	if T == 0 {
		goto P
	}
	az = *(*int32)(unsafe.Add(a, uint32(c+T<<2&28)+uint32(_consts[48])))
	if int32(uint32(az)>>16) != T {
		goto P
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(c+S)+12))
	ca = c + f5
	cb = az & 65535
	cc = cb << 3
	kr = int64(*(*uint8)(unsafe.Add(a, uint32(ca+cb+cc&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = kr
	mX = *(*float64)(unsafe.Add(a, uint32(ca+cc+az&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = mX
bQ:
	ds = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ds
	ku = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ku
	kv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = kv
	Fn9881(m, b+2752, b+704, b+688)
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	kw = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = kw
	kx = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = kx
	Fn10157(m, b+2752, b+672, 146384, 3891192)
	a = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = af
	ky = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = ky
	if af == 0 {
		goto c
	}
	mY = *(*float64)(unsafe.Add(a, uint32(b)+2960))
	cd = base.I32_trunc_sat_f64_u(mY)
	if af != 7 {
		goto bR
	}
	if cd == 0 {
		goto c
	}
bR:
	if base.I32_wrap_i64(af) != 72 {
		goto bS
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = 1
	f9 = *(*int32)(unsafe.Add(a, uint32(c+cd)))
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = base.F64_convert_i32_u(f9)
bT:
	du = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	if 1 < uint64(du+-1) {
		goto bU
	}
	d9 = *(*float64)(unsafe.Add(a, uint32(b)+2928))
	ea = float64(0)
	if base.F64_gt(d9, ea)|base.F64_lt(d9, ea) != 1 {
		goto c
	}
p:
	kM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = kM
	kN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = kN
	cf = 0
	m0 = *(*float64)(unsafe.Add(a, uint32(l3)))
	kO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if kO == 7 {
		goto bV
	}
	U = cf
bW:
	if U == 0 {
		V = cf
		goto bX
	}
	gg = int32(*(*uint16)(unsafe.Add(a, uint32(c+U)+6)))
	V = gg
bX:
	if V == 0 {
		goto Q
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c+V<<2&28)+uint32(_consts[49])))
	if int32(uint32(aA)>>16) != V {
		goto Q
	}
	gh = *(*int32)(unsafe.Add(a, uint32(c+U)+12))
	cg = c + gh
	ch = aA & 65535
	ci = ch << 3
	kP = int64(*(*uint8)(unsafe.Add(a, uint32(cg+ch+ci&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = kP
	m1 = *(*float64)(unsafe.Add(a, uint32(cg+ci+aA&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = m1
bY:
	dw = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = dw
	if aS != 9 {
		goto bZ
	}
	kS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = kS
	kT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = kT
	Fn8799(m, b+2752, b+544)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	kU = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = kU
	kV = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = kV
b0:
	dy = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = dy
	dz = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = dz
	k0 = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = k0
	k1 = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = k1
	k2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	k3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	k4 = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = k4
	k5 = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = k5
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = k3
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = k2
	Fn9876(m, b+2752, b+528, b+512, b+496, b+480)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	cj = 0
	m2 = *(*float64)(unsafe.Add(a, uint32(l3)))
	k6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if k6 == 7 {
		goto b1
	}
	W = cj
b2:
	if W == 0 {
		X = cj
		goto b3
	}
	gm = int32(*(*uint16)(unsafe.Add(a, uint32(c+W)+6)))
	X = gm
b3:
	if X == 0 {
		goto R
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c+X<<2&28)+uint32(_consts[50])))
	if int32(uint32(aB)>>16) != X {
		goto R
	}
	gn = *(*int32)(unsafe.Add(a, uint32(c+W)+12))
	ck = c + gn
	cl = aB & 65535
	cm = cl << 3
	k7 = int64(*(*uint8)(unsafe.Add(a, uint32(ck+cl+cm&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = k7
	m3 = *(*float64)(unsafe.Add(a, uint32(ck+cm+aB&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = m3
b4:
	dA = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dA
	la = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = la
	lb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = lb
	Fn9881(m, b+2752, b+448, b+432)
	a = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = aX
	dC = int64(*(*uint8)(unsafe.Add(a, uint32(f)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = dC
	m4 = *(*float64)(unsafe.Add(a, uint32(f)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = m4
	if dC != 6 {
		goto b5
	}
	lc = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = lc
	ld = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ld
	Fn8778(m, b+2448, b+320)
	a = m.M
	dD = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	if 1 < uint64(dD+-1) {
		goto b6
	}
	ed = *(*float64)(unsafe.Add(a, uint32(b)+2448))
	ee = float64(0)
	if base.F64_gt(ed, ee)|base.F64_lt(ed, ee) == 1 {
		goto S
	}
T:
	dK = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dL
	ly = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ly
	lz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = lz
	lA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = lA
	lB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = lB
	lC = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = lC
	lD = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = lD
	Fn9876(m, b+2752, b+192, b+176, b+160, b+144)
	a = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	lE = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = lE
	lF = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = lF
b7:
	lG = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = lG
	lH = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = lH
	goto b
bd:
	if dn == 0 {
		goto b
	}
	ka = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = kb
	fV = Fn10003(m, b+848)
	a = m.M
	if fV == 0 {
		goto b
	}
	goto H
bF:
	O = base.I32_trunc_sat_f64_u(mS)
	goto bG
N:
	ke = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = kf
	Fn9162(m, b+2752, b+832, 444040, 3890976)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	goto bI
bJ:
	Q = base.I32_trunc_sat_f64_u(mU)
	goto bK
O:
	km = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = km
	kn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = kn
	Fn9162(m, b+2752, b+784, 444072, 3891048)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	goto bM
bN:
	S = base.I32_trunc_sat_f64_u(mW)
	goto bO
P:
	ks = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ks
	kt = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = kt
	Fn9162(m, b+2752, b+720, 444040, 3891120)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	goto bQ
d:
	lI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = lI
	lJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = lJ
	cn = 0
	m5 = *(*float64)(unsafe.Add(a, uint32(l3)))
	lK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if lK == 7 {
		goto b8
	}
	Y = cn
b9:
	if Y == 0 {
		Z = cn
		goto ca
	}
	gx = int32(*(*uint16)(unsafe.Add(a, uint32(c+Y)+6)))
	Z = gx
ca:
	if Z == 0 {
		goto U
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c+Z<<2&28)+uint32(_consts[51])))
	if int32(uint32(aC)>>16) != Z {
		goto U
	}
	gy = *(*int32)(unsafe.Add(a, uint32(c+Y)+12))
	co = c + gy
	cp = aC & 65535
	cq = cp << 3
	lL = int64(*(*uint8)(unsafe.Add(a, uint32(co+cp+cq&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = lL
	m6 = *(*float64)(unsafe.Add(a, uint32(co+cq+aC&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = m6
cb:
	dM = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = dM
	if aS != 9 {
		goto cc
	}
	lO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = lO
	lP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = lP
	Fn8799(m, b+2752, b+96)
	a = m.M
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	lQ = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = lQ
	lR = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = lR
cd:
	lW = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = lW
	lX = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = lX
	lY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	lZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	l5 = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = l5
	l6 = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = l6
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = lZ
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = lY
	Fn9870(m, b+2752, b+80, b+64, b+48)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	goto b
c:
	kF = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = kF
	kG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = kG
	Fn10157(m, b+2752, b+624, 146424, 3891264)
	a = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = ag
	kH = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = kH
	if ag == 0 {
		goto d
	}
	mZ = *(*float64)(unsafe.Add(a, uint32(b)+2928))
	ce = base.I32_trunc_sat_f64_u(mZ)
	if ag != 7 {
		goto ce
	}
	if ce == 0 {
		goto d
	}
ce:
	if base.I32_wrap_i64(ag) != 72 {
		goto cf
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = 1
	gd = *(*int32)(unsafe.Add(a, uint32(c+ce)))
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = base.F64_convert_i32_u(gd)
cg:
	dv = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	if 1 < uint64(dv+-1) {
		goto ch
	}
	eb = *(*float64)(unsafe.Add(a, uint32(b)+2912))
	ec = float64(0)
	if base.F64_gt(eb, ec)|base.F64_lt(eb, ec) == 1 {
		goto p
	}
	goto d
bS:
	kz = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = kz
	kA = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = kA
	Fn9872(m, b+2752, b+656)
	a = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	kB = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = kB
	kC = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = kC
	goto bT
bU:
	if du == 0 {
		goto c
	}
	kD = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = kD
	kE = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = kE
	gb = Fn10003(m, b+640)
	a = m.M
	if gb != 0 {
		goto p
	}
	goto c
cf:
	kI = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = kI
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = kJ
	Fn9872(m, b+2912, b+608)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	goto cg
ch:
	if dv == 0 {
		goto d
	}
	kK = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = kK
	kL = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = kL
	gf = Fn10003(m, b+592)
	a = m.M
	if gf == 0 {
		goto d
	}
	goto p
bV:
	U = base.I32_trunc_sat_f64_u(m0)
	goto bW
Q:
	kQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = kQ
	kR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = kR
	Fn9162(m, b+2752, b+576, 443768, 3891336)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	goto bY
bZ:
	kW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = kW
	kX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = kX
	Fn10157(m, b+2752, b+560, 46288, 3891408)
	a = m.M
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	kY = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = kY
	kZ = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = kZ
	goto b0
b1:
	W = base.I32_trunc_sat_f64_u(m2)
	goto b2
R:
	k8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = k8
	k9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = k9
	Fn9162(m, b+2752, b+464, 444040, 3891480)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	goto b4
b5:
	dG = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dG
	Fn10157(m, b+2752, b+416, 96720, 6222192)
	a = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	dI = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = dJ
	lq = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = lq
	lr = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = lr
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dI
	ls = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ls
	lt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = lt
	lu = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = lu
	lv = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = lv
	lw = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = lw
	lx = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = lx
	Fn9933(m, b+2864, b+400, b+384, b+368, b+352, b+336)
	a = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	goto b
S:
	dE = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dE
	Fn10157(m, b+2752, b+288, 96720, 3891552)
	a = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = aV
	lg = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = lg
	lh = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = lh
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aV
	li = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = li
	lj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = lj
	lk = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = lk
	ll = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ll
	lm = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = lm
	ln = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ln
	Fn9933(m, b+2752, b+272, b+256, b+240, b+224, b+208)
	a = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	lo = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = lo
	lp = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = lp
	goto b7
b6:
	if dD == 0 {
		goto T
	}
	le = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = le
	lf = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = lf
	gr = Fn10003(m, b+304)
	a = m.M
	if gr == 0 {
		goto T
	}
	goto S
b8:
	Y = base.I32_trunc_sat_f64_u(m5)
	goto b9
U:
	lM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = lM
	lN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = lN
	Fn9162(m, b+2752, b+128, 443768, 3891624)
	a = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	goto cb
cc:
	lS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = lS
	lT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = lT
	Fn10157(m, b+2752, b+112, 46288, 3891696)
	a = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	lU = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = lU
	lV = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = lV
	goto cd
be:
	aa = base.I32_trunc_sat_f64_u(m7)
	goto bf
I:
	l9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l9
	ma = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ma
	Fn9162(m, b+2752, b+32, 268064, 3891768)
	a = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	goto bh
aL:
	dQ = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dQ
	*(*int64)(unsafe.Add(a, uint32(l0))) = dQ
	goto aM
}
func Fn5659(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var di, b, dj, dk, J, y, d, ai, aj, ak, al, s, dl, dm, dn, K int32
	var do, L, am, N, dp, g, an, dq, dr, ds, O, dt, du, dv, ao, dw int32
	var dx, ap, aq, ar, P, w, dy, dz, dA, dB, dC, dD, dE, as, at, dF int32
	var dG, dH, dI, dJ, au, Q, dK, av, i, dL, dM, aw, dN, dO, ax, j int32
	var dP, dQ, ay, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3 int32
	var d4, d5, d6, az, R, d7, d8, d9, ea, eb, ec, ed, aA, e, ee, aB int32
	var ef, eg, eh, ei, ej, ek, el, em, en, aC, h, eo, aD, ep, eq, er int32
	var es, aE, aF, et, eu, t, x, ev, aG, ew, ex, aH, S, ey, ez, eA int32
	var eB, eC, eD, aI, aJ, eE, T, aK, eF, eG, eH, eI, aL, U, f, aM int32
	var eJ, eK, eL, V, eM, eN, eO, aN, eP, eQ, eR, eS, eT, eU, eV, eW int32
	var eX, eY, aO, u, aP, eZ, e0, e1, e2, e3, e4, aQ, v, aR, e5, e6 int32
	var z, A, aS, e7, e8, k, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi int32
	var fj, fk, fl, fm, fn, fo, B, aT, fp, fq, fr, fs, ft, fu, fv, C int32
	var aU, fw, fx, fy, fz, fA, fB, fC, fD, fE int32
	var c, fF, fG, fH, fI, aV, aW, fJ, aX, fK, fL, fM, fN, l, fO, fP int64
	var fQ, fR, n, aY, aZ, fS, fT, fU, fV, fW, o, a0, a1, fX, a2, fY int64
	var fZ, f0, f1, f2, a3, a4, f3, f4, f5, f6, f7, f8, a5, a6, a7, f9 int64
	var ga, gb, gc, gd, a8, a9, ge, gf, ba, gg, gh, gi, gj, gk, bb, bc int64
	var bd, gl, gm, gn, gp, be, bf, gq, gr, gs, bg, gt, gu, gv, gw, gx int64
	var gy, gz, gA, bh, gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK, gL, gM int64
	var gN, bi, bj, gO, gP, gQ, gR, bk, bl, gS, gT, gU, gV, bm, gW, gX int64
	var gY, W, gZ, g0, g1, bn, bo, bp, bq, g2, g3, br, bs, bt, bu, g4 int64
	var g5, X, g6, bv, g7, g8, g9, ha, hb, hc, hd, he, hf, hg, hh, hi int64
	var bw, bx, hj, hk, by, bz, hl, hm, bA, bB, hn, ho, bC, bD, hp, hq int64
	var bE, bF, hr, hs, ht, hu, hv, hw, hx, bG, hy, hz, hA, hB, hC, hD int64
	var hE, hF, hG, hH, hI, hJ, hK, bH, bI, hL, hM, bJ, bK, hN, hO, bL int64
	var bM, hP, hQ, bN, bO, hR, hS, hT, hU, hV, hW, bP, hX, hY, hZ, h0 int64
	var h1, h2, h3, h4, h5, bQ, bR, bS, h6, bT, h7, bU, bV, Y, Z, bW int64
	var h8, h9, bX, bY, aa, bZ, ia, ib, ic, id, ie, ig, D, b0, p, b1 int64
	var b2, ih, b3, ii, ij, ik, ab, b4, il, im, b5, b6, b7, in, io, ip int64
	var iq, ac, ir, is, b8, it, ad, iu, iv, iw, ix, b9, iy, iz, iA, iB int64
	var iC, ae, ca, cb, cc, iD, iE, iF, iG, q, iH, iI, iJ, iK, r, cd int64
	var ce, iL, iM, iN, iO, iP, iQ, iR, cf, cg, ch, ci, cj, ck, cl, cm int64
	var iS, iT, cn, co, iU, iV, iW, iX, cp, cq, iY, iZ, i0, i1, cr, i2 int64
	var i3, i4, i5, i6, i7, i8, i9, ja, jb, jc, jd, je, jf, jg, jh, ji int64
	var cs, ct, cu, cv, jj, jk, jl, jm, cw, jn, jo, jp, jq, jr, cx, js int64
	var jt, ju, jv, jw, cy, cz, jx, cA, jy, E, cB, jz, jA, af, ag, cC int64
	var cD, jB, jC, jD, jE, jF, jG, jH, jI, jJ, jK, jL, jM, cE, cF, jN int64
	var jO, cG, cH, jP, jQ, cI, cJ, jR, jS, cK, jT, jU, jV, jW, cL, jX int64
	var jY, cM, cN, jZ, j0, j1, j2, j3, j4, j5, j6, j7, j8, j9, ka, F int64
	var kb, kc, kd, ke, kf, kg, cO, kh, ki, kj, G, cP, kk, kl, km, kn int64
	var ko, cQ, kp, kq, cR, cS, cT, cU, kr, ks, kt, ku, H, kv, kw, kx int64
	var ky, kz, kA, cV, kB, kC, kD, I, cW, kE, kF, kG, kH, kI, kJ, kK int64
	var cX, cY, cZ, c0, c1, kL int64
	var c2, ah, kM, kN, c3, c4, kO, kP, kQ, kR, c5, kS, kT, kU, c6, c7 float64
	var c8, c9, da, kV, kW, kX, kY, kZ, k0, k1, k2, k3, k4, k5, k6, k7 float64
	var db, k8, k9, dc, dd, la, lb, lc, ld, le, lf, lg, lh, li, de, df float64
	var lj, dg, lk, dh float64
	di = m.G0
	b = di - 5456
	m.G0 = b
	if 33030144 <= uint32(b+3392) {
		goto x
	}
	dj = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(dj-(b+3392)) < 131073 {
		goto x
	}
	Fn8678(m, b+3392)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
x:
	c = 0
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
	J = Fn10114(m, l1, 1)
	a = m.M
	y = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	ai = 2
	aj = Fn10106(m, y, ai)
	a = m.M
	ak = d + aj
	*(*int32)(unsafe.Add(a, uint32(ak))) = y
	c2 = base.F64_convert_i32_u(aj)
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = 72
	al = Fn10106(m, y, ai)
	a = m.M
	s = d + al
	*(*int32)(unsafe.Add(a, uint32(s))) = y
	fF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = fG
	Fn10157(m, b+3360, b+2352, 127048, 5164728)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	fH = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = fI
	Fn10157(m, b+3344, b+2336, 622128, 5164800)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	aV = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = aW
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = fJ
	aX = aW & 4294967295
	if aX == 72 {
		goto B
	}
	fK = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = fL
	Fn9115(m, b+3312, b+2320)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	fM = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = fN
	Fn10116(m, b+2304)
	a = m.M
B:
	ah = base.F64_convert_i32_u(al)
	K = d + J
	do = 0
	L = *(*int32)(unsafe.Add(a, _consts[8]))
	kM = *(*float64)(unsafe.Add(a, uint32(b)+3328))
	am = base.I32_trunc_sat_f64_u(kM)
	N = d + am
	dp = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	g = do
e:
	if aX != 72 {
		goto C
	}
	an = *(*int32)(unsafe.Add(a, uint32(N)))
	if an <= g {
		goto f
	}
	if uint32(an) <= uint32(g) {
		goto g
	}
	dq = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if uint32(dq) <= uint32(g) {
		goto g
	}
	dr = *(*int32)(unsafe.Add(a, uint32(N)+4))
	l = *(*int64)(unsafe.Add(a, uint32(d+dr+g<<3)))
	if l == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(l) {
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = l
h:
	bS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = bS
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = h6
	if base.I32_wrap_i64(bS) != 0 {
		goto E
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2848)) = base.F64_convert_i32_u(am)
	bT = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = bT
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = h7
	Fn9424(m, b+3264, b+1360, g)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
E:
	t = g + 1
i:
	bU = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = bU
	bV = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = bV
	Y = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = Y
	x = base.I32_wrap_i64(Y)
	if 11 < uint32(x+-80) {
		goto F
	}
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = Z
	ab = Z
G:
	if x&-129 != 67 {
		goto H
	}
	b4 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = b4
	il = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = il
	im = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = im
	b5 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = b4
	Fn9060(m, b+3216, b+1232, b+1216)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	ac = ab
y:
	ir = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = is
	aI = 0
	b8 = ac
I:
	it = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	ad = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*uint8)(unsafe.Add(a, uint32(K)+16)) = uint8(ad)
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = it
	db = *(*float64)(unsafe.Add(a, uint32(b)+3232))
	*(*float64)(unsafe.Add(a, uint32(K)+8)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = ad
	aJ = base.I32_wrap_i64(ad)
	if uint32(aJ) < 3 {
		goto J
	}
	Fn10056(m, J)
	a = m.M
J:
	if (base.B2i32(b8 != 0)|aI)&1 == 0 {
		goto K
	}
	Fn10117(m)
	a = m.M
	iu = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = iv
	Fn9116(m, b+5440, b+1200)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
K:
	iw = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = ix
	T = Fn10114(m, J, 1)
	a = m.M
	aK = d + T
	*(*uint8)(unsafe.Add(a, uint32(aK)+16)) = uint8(aJ)
	*(*float64)(unsafe.Add(a, uint32(aK)+8)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3200)) = base.F64_convert_i32_u(T)
	eF = Fn10113(m, L+8291, T)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3184)) = base.F64_convert_i32_u(eF)
	b9 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = b9
	iy = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = iA
	Fn5662(m, b+5440, b+1184, b+1168)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	iB = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = iC
	Fn10157(m, b+5440, b+1152, 622176, 5165016)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = ae
	ca = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = ca
	cb = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = ca
	cc = ae & 4294967295
	if cc == 72 {
		goto L
	}
	iD = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = iE
	Fn9115(m, b+3184, b+1136)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	iF = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = iG
	Fn10116(m, b+1120)
	a = m.M
L:
	k8 = *(*float64)(unsafe.Add(a, uint32(b)+3200))
	aL = base.I32_trunc_sat_f64_u(k8)
	U = d + aL
	f = 0
c:
	if cc != 72 {
		goto M
	}
	aM = *(*int32)(unsafe.Add(a, uint32(U)))
	if aM <= f {
		goto j
	}
	if uint32(aM) <= uint32(f) {
		goto k
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if uint32(eJ) <= uint32(f) {
		goto k
	}
	eK = *(*int32)(unsafe.Add(a, uint32(U)+4))
	q = *(*int64)(unsafe.Add(a, uint32(d+eK+f<<3)))
	if q == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(q) {
		goto N
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = q
l:
	cz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = cz
	jx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = jx
	if base.I32_wrap_i64(cz) != 0 {
		goto O
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = base.F64_convert_i32_u(aL)
	cA = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cA
	jy = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = jy
	Fn9424(m, b+3136, b+720, f)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
O:
	k = f + 1
m:
	E = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = E
	cB = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = E
	if E == 0 {
		goto z
	}
	if E != 7 {
		goto P
	}
	lh = *(*float64)(unsafe.Add(a, uint32(b)+3152))
	if base.I32_trunc_sat_f64_u(lh) == 0 {
		goto z
	}
P:
	jz = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = jA
	Fn10157(m, b+5440, b+704, 3152, 5165088)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = af
	Fn10157(m, b+5440, b+688, 139696, 5165160)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cC
	fb = Fn10129(m, b+672, 599464, 10)
	a = m.M
	if fb != 0 {
		goto Q
	}
	jB = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = jC
	fc = Fn10129(m, b+656, 98904, 14)
	a = m.M
	if fc == 0 {
		f = k
		goto c
	}
Q:
	jD = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = jD
	jE = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = jE
	Fn10157(m, b+3088, b+640, 139696, 5165232)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	jF = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = jG
	fe = Fn10129(m, b+624, 599464, 10)
	a = m.M
	if fe == 0 {
		goto R
	}
	jH = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = jH
	jI = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = jI
	Fn10157(m, b+3056, b+608, 111688, 5165304)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
S:
	cE = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = cE
	jN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = jN
	jO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = jO
	Fn10157(m, b+5440, b+576, 316048, 5165448)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	cG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = cG
	jP = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = jP
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = jQ
	Fn10157(m, b+5440, b+560, 183536, 5165520)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = cJ
	jR = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = jR
	jS = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = jS
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cI
	Fn5656(m, b+2736, b, b+544, b+528)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	cK = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	if cK == 0 {
		goto T
	}
	if cK != 7 {
		goto n
	}
	li = *(*float64)(unsafe.Add(a, uint32(b)+2736))
	if base.I32_trunc_sat_f64_u(li) != 0 {
		goto n
	}
T:
	jT = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = jT
	jU = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = jU
	Fn10157(m, b+3040, b+512, 183536, 5165592)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	jV = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = jV
	jW = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = jW
	Fn5657(m, b+5440, b+496)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	cL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	if 1 < uint64(cL+-1) {
		goto U
	}
	de = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	df = float64(0)
	if base.F64_gt(de, df)|base.F64_lt(de, df) != 1 {
		f = k
		goto c
	}
n:
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = ah
	fn = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if fn == 0 {
		goto V
	}
	cM = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cM
	Fn10157(m, b+2992, b+464, 111680, 5165664)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = jZ
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = j0
	B = 0
	aT = Fn10106(m, B, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+aT))) = B
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = j1
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = j2
	fp = Fn10113(m, L+8292, B)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = base.F64_convert_i32_u(fp)
	lj = *(*float64)(unsafe.Add(a, uint32(b)+2960))
	fq = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(lj))+12))
	if fq == B {
		goto W
	}
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = j3
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = j4
	Fn10157(m, b+2912, b+448, 97256, 5165808)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = j5
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = j6
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = j7
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = j8
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = j9
	ka = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ka
	Fn9870(m, b+2928, b+432, b+416, b+400)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
X:
	dg = base.F64_convert_i32_u(aT)
	*(*float64)(unsafe.Add(a, uint32(b)+2704)) = dg
	cO = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cO
	kh = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = kh
	ki = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = kj
	Fn9212(m, b+5440, b+336, b+320)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = dg
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = G
	cP = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cP
	kk = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = kk
	kl = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = kl
	km = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = km
	kn = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ko
	Fn9894(m, b+3024, b+304, b+288, b+272, b+256)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
Y:
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = c2
	cX = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = cX
	cY = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = cY
	cZ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = cZ
	c0 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = c0
	c1 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b))) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c1
	kL = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = kL
	Fn9083(m, b+5440, b+32, b+16, b)
	a = m.M
	fD = m.ExcPending
	if fD == 0 {
		f = k
		goto c
	}
a:
	return
Z:
	Fn10017(m, 42, 96968)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bR = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = bR
	goto h
f:
	fU = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	if fU != 0 {
		goto aa
	}
	kO = *(*float64)(unsafe.Add(a, uint32(b)+3312))
	if base.I32_trunc_sat_f64_u(kO) == 0 {
		goto ab
	}
aa:
	Fn10117(m)
	a = m.M
	fV = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = fW
	Fn9116(m, b+5440, b+2256)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
ab:
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+3360)) = ah
	ap = *(*int32)(unsafe.Add(a, uint32(s)))
	if ap < 1 {
		goto ac
	}
	aq = b + 2448
	ar = ap
	P = d
	w = 0
ad:
	if uint32(ar) <= uint32(w) {
		goto o
	}
	dy = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if uint32(dy) <= uint32(w) {
		goto o
	}
	dz = *(*int32)(unsafe.Add(a, uint32(s)+4))
	o = *(*int64)(unsafe.Add(a, uint32(P+dz)))
	if o == 0 {
		goto o
	}
	if 18444492273895866367 < uint64(o) {
		goto ae
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = o
p:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = a1
	fX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = fX
	if base.I32_wrap_i64(a1) != 0 {
		goto af
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = ah
	a2 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = a2
	fY = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = fY
	Fn9424(m, b+3328, b+2240, w)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
af:
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = f2
	Fn10157(m, b+5440, b+2224, 127048, 5166600)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = a3
	Fn10157(m, b+3296, b+2208, 622128, 5166672)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = f6
	Fn9900(m, b+2896, b+2192, b+2176)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = f8
	Fn10157(m, b+5440, b+2160, 622144, 5166744)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = 37
	as = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*float64)(unsafe.Add(a, uint32(b)+3312)) = base.F64_convert_i32_u(as)
	at = d + as
	a7 = int64(*(*uint8)(unsafe.Add(a, uint32(at)+1120)))
	kP = *(*float64)(unsafe.Add(a, uint32(at)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+3296)) = kP
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = a7
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = f9
	Fn10157(m, b+3280, b+2144, 487464, 5166816)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	ga = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = gd
	Fn10157(m, b+5440, b+2128, 139696, 5166888)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = a8
	dH = Fn10129(m, b+2112, 268120, 5)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+3216)) = base.F64_convert_i32_s(dH)
	ge = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = gf
	Fn10157(m, b+5440, b+2096, 111736, 5166960)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = ba
	gg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = gg
	if ba&4294967167 != 67 {
		goto ag
	}
	gh = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = gi
ah:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = bc
	*(*int64)(unsafe.Add(a, uint32(aq))) = bc
	*(*int64)(unsafe.Add(a, uint32(aq)+8)) = bb
	bd = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = 4694083076215537664
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = 4694083282373967872
	au = b + 5440
	Fn10143(m, au, 3, b+2432)
	a = m.M
	gl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = gm
	Q = Fn10106(m, 0, 2)
	a = m.M
	gn = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = gp
	Fn10157(m, au, b+2064, 128032, 5167032)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = be
	av = 3
	Fn9120(m, b+5440, av)
	a = m.M
	gq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = gr
	kQ = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	i = d + base.I32_trunc_sat_f64_u(kQ)
	dL = 195
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(dL)
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4688354277037441024
	kR = *(*float64)(unsafe.Add(a, uint32(b)+3136))
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = kR
	gs = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*uint8)(unsafe.Add(a, uint32(i)+17)) = uint8(gs)
	dM = 7
	*(*uint8)(unsafe.Add(a, uint32(i)+18)) = uint8(dM)
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = 0
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(av)
	aw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[54])))
	if aw != 0 {
		goto ai
	}
	dN = Fn10115(m, 679440)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = base.F64_convert_i32_u(dN)
	bg = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = bg
	gt = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = gv
	Fn9394(m, b+5440, b+2048, 2436576, b+2032)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
aj:
	gw = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = gx
	Fn10112(m, Q, 0, b+2016)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+Q))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = 72
	c5 = base.F64_convert_i32_u(Q)
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = c5
	ax = 3
	Fn9120(m, b+5440, ax)
	a = m.M
	gy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = gz
	kS = *(*float64)(unsafe.Add(a, uint32(b)+3056))
	j = d + base.I32_trunc_sat_f64_u(kS)
	dP = 195
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(dP)
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 4694082663898677248
	kT = *(*float64)(unsafe.Add(a, uint32(b)+3168))
	*(*float64)(unsafe.Add(a, uint32(j)+32)) = kT
	gA = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*uint8)(unsafe.Add(a, uint32(j)+17)) = uint8(gA)
	dQ = 72
	*(*uint8)(unsafe.Add(a, uint32(j)+18)) = uint8(dQ)
	*(*float64)(unsafe.Add(a, uint32(j)+40)) = c5
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(ax)
	ay = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[55])))
	if ay != 0 {
		goto ak
	}
	dR = Fn10115(m, 679480)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = base.F64_convert_i32_u(dR)
	bh = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = bh
	gB = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = gD
	Fn9394(m, b+5440, b+2000, 2436648, b+1984)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
al:
	gE = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = gL
	Fn9876(m, b+5440, b+1968, b+1952, b+1936, b+1920)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	gM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = gN
	Fn10157(m, b+5440, b+1904, 127048, 5167104)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = bi
	Fn10157(m, b+5440, b+1888, 622128, 5167176)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	gO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = gR
	Fn10157(m, b+5440, b+1872, 142488, 5167248)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = bl
	gS = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = gT
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = bk
	Fn9900(m, b+2864, b+1856, b+1840)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	gU = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = gV
	Fn10157(m, b+5440, b+1824, 622176, 5167320)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = bm
	gW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = gW
	if base.I32_wrap_i64(bm) != 72 {
		goto am
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = 1
	kU = *(*float64)(unsafe.Add(a, uint32(b)+3312))
	dZ = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(kU))))
	c6 = base.F64_convert_i32_u(dZ)
	*(*float64)(unsafe.Add(a, uint32(b)+3296)) = c6
	c8 = c6
an:
	if base.F64_eq(c8, float64(1)) != 0 {
		goto A
	}
b:
	hf = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = hi
	Fn10157(m, b+5440, b+1504, 142488, 5168112)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = bw
	hj = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = hk
	Fn10157(m, b+5440, b+1488, 598376, 5168184)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = by
	hl = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = hm
	Fn10157(m, b+5440, b+1472, 111736, 5168256)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = bA
	hn = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = ho
	Fn10157(m, b+5440, b+1456, 128032, 5168328)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = bC
	hp = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = hq
	Fn10157(m, b+5440, b+1440, 268120, 5168400)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = bE
	aA = 6
	Fn9120(m, b+5440, aA)
	a = m.M
	hr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = hs
	kV = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	e = d + base.I32_trunc_sat_f64_u(kV)
	ee = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(ee)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4693593930980130816
	kW = *(*float64)(unsafe.Add(a, uint32(b)+3280))
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = kW
	ht = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(ht)
	kX = *(*float64)(unsafe.Add(a, uint32(b)+3248))
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = kX
	hu = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(hu)
	kY = *(*float64)(unsafe.Add(a, uint32(b)+3200))
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = kY
	hv = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(hv)
	kZ = *(*float64)(unsafe.Add(a, uint32(b)+3168))
	*(*float64)(unsafe.Add(a, uint32(e)+56)) = kZ
	hw = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(hw)
	k0 = *(*float64)(unsafe.Add(a, uint32(b)+3136))
	*(*float64)(unsafe.Add(a, uint32(e)+64)) = k0
	hx = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*uint8)(unsafe.Add(a, uint32(e)+21)) = uint8(hx)
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(aA)
	aB = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[56])))
	if aB != 0 {
		goto ao
	}
	ef = Fn10115(m, 679576)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = base.F64_convert_i32_u(ef)
	bG = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = bG
	hy = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = hA
	Fn9394(m, b+5440, b+1424, 2436792, b+1408)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
ap:
	eh = *(*int32)(unsafe.Add(a, uint32(b)+3320))
	if eh == 0 {
		goto aq
	}
	hB = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = hE
	Fn9166(m, b+5440, b+1392, 622144, b+1376, 5168472, 1)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	hF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = hG
ar:
	aE = w + 1
	aF = *(*int32)(unsafe.Add(a, uint32(s)))
	if aE < aF {
		ar = aF
		P = P + 8
		w = aE
		goto ad
	}
ac:
	bQ = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bQ
	*(*int64)(unsafe.Add(a, uint32(l0))) = bQ
	m.G0 = b + 5456
	return
C:
	fO = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = fP
	Fn9207(m, b+5440, b+2288)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = fR
	kN = *(*float64)(unsafe.Add(a, uint32(b)+3312))
	O = d + base.I32_trunc_sat_f64_u(kN)
	dt = *(*int32)(unsafe.Add(a, uint32(O)))
	if uint32(dt) < 3 {
		goto q
	}
	du = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if uint32(du) <= 2 {
		goto q
	}
	dv = *(*int32)(unsafe.Add(a, uint32(O)+4))
	n = *(*int64)(unsafe.Add(a, uint32(d+dv)+16))
	if n == 0 {
		goto q
	}
	if 18444492273895866367 < uint64(n) {
		goto as
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = n
r:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	if 1 < uint64(aZ+-1) {
		goto at
	}
	c3 = *(*float64)(unsafe.Add(a, uint32(b)+2832))
	c4 = float64(0)
	if base.F64_gt(c3, c4)|base.F64_lt(c3, c4) != 1 {
		t = g
		goto i
	}
	goto f
D:
	if l&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto h
q:
	aY = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = aY
	goto r
as:
	if n&4398046511104 != 0 {
		ao = b + 2832
		*(*int64)(unsafe.Add(a, uint32(ao)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ao))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2832)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto r
at:
	if aZ == 0 {
		t = g
		goto i
	}
	fS = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = fT
	dw = Fn10003(m, b+2272)
	a = m.M
	if dw == 0 {
		t = g
		goto i
	}
	goto f
au:
	Fn10017(m, 42, 96824)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	a0 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = a0
	goto p
ae:
	if o&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto p
ag:
	gj = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = gk
	Fn9072(m, b+5440, b+2080)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	goto ah
ai:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(aw)
	goto aj
ak:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(ay)
	goto al
d:
	hH = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = hK
	Fn10157(m, b+5440, b+1632, 142488, 5167752)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = bH
	hL = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = hM
	Fn10157(m, b+5440, b+1616, 598376, 5167824)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = bJ
	hN = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = hO
	Fn10157(m, b+5440, b+1600, 111736, 5167896)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = bL
	hP = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = hQ
	Fn10157(m, b+5440, b+1584, 128032, 5167968)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = bN
	aC = 5
	Fn9120(m, b+5440, aC)
	a = m.M
	hR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = hS
	k1 = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	h = d + base.I32_trunc_sat_f64_u(k1)
	eo = 195
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(eo)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4683786218540892160
	k2 = *(*float64)(unsafe.Add(a, uint32(b)+3248))
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = k2
	hT = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(hT)
	k3 = *(*float64)(unsafe.Add(a, uint32(b)+3200))
	*(*float64)(unsafe.Add(a, uint32(h)+40)) = k3
	hU = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*uint8)(unsafe.Add(a, uint32(h)+18)) = uint8(hU)
	k4 = *(*float64)(unsafe.Add(a, uint32(b)+3168))
	*(*float64)(unsafe.Add(a, uint32(h)+48)) = k4
	hV = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*uint8)(unsafe.Add(a, uint32(h)+19)) = uint8(hV)
	k5 = *(*float64)(unsafe.Add(a, uint32(b)+3136))
	*(*float64)(unsafe.Add(a, uint32(h)+56)) = k5
	hW = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*uint8)(unsafe.Add(a, uint32(h)+20)) = uint8(hW)
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(aC)
	aD = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[57])))
	if aD != 0 {
		goto av
	}
	ep = Fn10115(m, 679520)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = base.F64_convert_i32_u(ep)
	bP = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = bP
	hX = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = hZ
	Fn9394(m, b+5440, b+1568, 2436720, b+1552)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
aw:
	er = *(*int32)(unsafe.Add(a, uint32(b)+3288))
	if er == 0 {
		goto au
	}
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = h3
	Fn9166(m, b+5440, b+1536, 622144, b+1520, 5168040, 1)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = h5
	goto ar
A:
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = g1
	Fn10157(m, b+5440, b+1792, 622144, 5167392)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = bn
	Fn10157(m, b+5440, b+1776, 139696, 5167464)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = bp
	d3 = Fn10129(m, b+1760, 215840, 4)
	a = m.M
	if d3 == 0 {
		goto b
	}
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = g3
	Fn10157(m, b+5440, b+1744, 622144, 5167536)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = br
	Fn10157(m, b+5440, b+1728, 142488, 5167608)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = bt
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = g5
	Fn10157(m, b+5440, b+1712, 598376, 5167680)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = X
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = g6
	c9 = *(*float64)(unsafe.Add(a, uint32(b)+3264))
	da = *(*float64)(unsafe.Add(a, uint32(b)+3216))
	bv = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	if bv != 1 {
		goto ax
	}
	if X != 1 {
		goto b
	}
	if base.F64_eq(c9, da) != 0 {
		goto d
	}
	goto b
ay:
	if base.I32_wrap_i64(W) != 1 {
		goto b
	}
	if base.I32_trunc_sat_f64_u(c7) != 1 {
		goto b
	}
	goto A
am:
	gX = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = gY
	Fn9872(m, b+5440, b+1808)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = W
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = gZ
	c7 = *(*float64)(unsafe.Add(a, uint32(b)+3296))
	if W != 1 {
		goto ay
	}
	c8 = c7
	goto an
ax:
	az = base.I32_wrap_i64(X)
	R = base.I32_wrap_i64(bv)
	if R&-129 != 67 {
		goto az
	}
	if az&-129 == 67 {
		goto aA
	}
az:
	if R != az {
		goto b
	}
	if R != 4 {
		goto aB
	}
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = ha
	d7 = Fn10146(m, b+1696, b+1680)
	a = m.M
	if d7 == 0 {
		goto d
	}
	goto b
aB:
	if base.I32_trunc_sat_f64_u(c9) == base.I32_trunc_sat_f64_u(da) {
		goto d
	}
	goto b
aA:
	hb = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = he
	d8 = Fn10130(m, b+1664, b+1648)
	a = m.M
	if d8 == 0 {
		goto b
	}
	goto d
ao:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(aB)
	goto ap
aq:
	Fn10017(m, 42, 96824)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
av:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(aD)
	goto aw
F:
	k6 = *(*float64)(unsafe.Add(a, uint32(b)+3280))
	bW = 0
	if x == 72 {
		D = bW
		goto s
	}
	if x == 195 {
		D = bW
		goto s
	}
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = h9
	Fn9115(m, b+5440, b+1344)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = bX
	Fn10116(m, b+1328)
	a = m.M
	k7 = *(*float64)(unsafe.Add(a, uint32(b)+3264))
	aG = base.I32_trunc_sat_f64_u(k7)
	aa = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	bZ = aa & 4294967295
	if bZ != 0 {
		goto aC
	}
	if aG == 0 {
		D = aa
		goto s
	}
aC:
	ia = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ib
	Fn8912(m, b+5440, b+1296)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	ic = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = ig
	Fn9207(m, b+3248, b+1280)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	aI = base.B2i32(bZ == 0) | base.B2i32(aG != 0)
	b8 = aa
	goto I
s:
	b0 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = b0
	if x != 72 {
		ab = D
		goto G
	}
	aH = base.I32_trunc_sat_f64_u(k6)
	S = d + aH
	ey = *(*int32)(unsafe.Add(a, uint32(S)))
	if uint32(ey) < 2 {
		goto t
	}
	ez = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if uint32(ez) <= 1 {
		goto t
	}
	eA = *(*int32)(unsafe.Add(a, uint32(S)+4))
	p = *(*int64)(unsafe.Add(a, uint32(d+eA)+8))
	if p == 0 {
		goto t
	}
	if 18444492273895866367 < uint64(p) {
		goto aD
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = p
u:
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = b2
	ih = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = ih
	if base.I32_wrap_i64(b2) != 0 {
		goto aE
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = base.F64_convert_i32_u(aH)
	b3 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = b3
	ii = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = ii
	Fn9424(m, b+3200, b+1312, 1)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
aE:
	ij = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = ik
	ac = D
	goto y
t:
	b1 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = b1
	goto u
aD:
	if p&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto u
H:
	b6 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = b6
	b7 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = b7
	in = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = in
	io = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = io
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = b7
	Fn9878(m, b+5440, b+1264, b+1248)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	ip = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = iq
	ac = ab
	goto y
k:
	cy = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = cy
	goto l
j:
	iN = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	if iN != 0 {
		goto aF
	}
	la = *(*float64)(unsafe.Add(a, uint32(b)+3184))
	if base.I32_trunc_sat_f64_u(la) == 0 {
		goto aG
	}
aF:
	Fn10117(m)
	a = m.M
	iO = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = iP
	Fn9116(m, b+5440, b+1072)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
aG:
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = iR
	Fn10157(m, b+5440, b+1056, 622144, 5166024)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cf
	Fn10157(m, b+5440, b+1040, 139696, 5166096)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ch
	eT = Fn10129(m, b+1024, 268120, 5)
	a = m.M
	if eT == 0 {
		g = t
		goto e
	}
	eU = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	if eU == 0 {
		goto aH
	}
	cj = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = ck
	cl = 4682411004372451328
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = cl
	cm = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cm
	Fn9303(m, b+3152, b+1008, b+992, -378767545)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	iS = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = iT
	Fn10157(m, b+5440, b+976, 111736, 5166168)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = cn
	iU = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = iV
	Fn10157(m, b+3072, b+960, 622144, 5166240)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	iW = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = iX
	Fn10157(m, b+5440, b+944, 598376, 5166312)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = cp
	aO = 2
	Fn9120(m, b+5440, aO)
	a = m.M
	iY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = iZ
	lb = *(*float64)(unsafe.Add(a, uint32(b)+3024))
	u = d + base.I32_trunc_sat_f64_u(lb)
	lc = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	*(*float64)(unsafe.Add(a, uint32(u)+24)) = lc
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*uint8)(unsafe.Add(a, uint32(u)+16)) = uint8(i0)
	ld = *(*float64)(unsafe.Add(a, uint32(b)+3040))
	*(*float64)(unsafe.Add(a, uint32(u)+32)) = ld
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*uint8)(unsafe.Add(a, uint32(u)+17)) = uint8(i1)
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(aO)
	aP = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[58])))
	if aP != 0 {
		goto aI
	}
	eZ = Fn10115(m, 679272)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = base.F64_convert_i32_u(eZ)
	cr = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cr
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = i4
	Fn9394(m, b+5440, b+928, 2436432, b+912)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
aJ:
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ja
	Fn9870(m, b+5440, b+896, b+880, b+864)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	jb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = jc
	g = t
	goto e
M:
	iH = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = iI
	Fn9207(m, b+5440, b+1104)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = iK
	k9 = *(*float64)(unsafe.Add(a, uint32(b)+3184))
	V = d + base.I32_trunc_sat_f64_u(k9)
	eM = *(*int32)(unsafe.Add(a, uint32(V)))
	if uint32(eM) < 3 {
		goto v
	}
	eN = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if uint32(eN) <= 2 {
		goto v
	}
	eO = *(*int32)(unsafe.Add(a, uint32(V)+4))
	r = *(*int64)(unsafe.Add(a, uint32(d+eO)+16))
	if r == 0 {
		goto v
	}
	if 18444492273895866367 < uint64(r) {
		goto aK
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = r
w:
	ce = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	if 1 < uint64(ce+-1) {
		goto aL
	}
	dc = *(*float64)(unsafe.Add(a, uint32(b)+2752))
	dd = float64(0)
	if base.F64_gt(dc, dd)|base.F64_lt(dc, dd) != 1 {
		k = f
		goto m
	}
	goto j
N:
	if q&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto l
v:
	cd = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = cd
	goto w
aK:
	if r&4398046511104 != 0 {
		aN = b + 2752
		*(*int64)(unsafe.Add(a, uint32(aN)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aN))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto w
aL:
	if ce == 0 {
		k = f
		goto m
	}
	iL = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = iM
	eP = Fn10003(m, b+1088)
	a = m.M
	if eP == 0 {
		k = f
		goto m
	}
	goto j
aH:
	jd = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = jd
	je = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = je
	Fn10157(m, b+3168, b+848, 111736, 5166384)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	jf = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ji
	Fn10157(m, b+5440, b+832, 622144, 5166456)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	cs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cs
	Fn10157(m, b+5440, b+816, 598376, 5166528)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	cu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = cu
	aQ = 2
	Fn9120(m, b+5440, aQ)
	a = m.M
	jj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = jk
	le = *(*float64)(unsafe.Add(a, uint32(b)+3056))
	v = d + base.I32_trunc_sat_f64_u(le)
	lf = *(*float64)(unsafe.Add(a, uint32(b)+3152))
	*(*float64)(unsafe.Add(a, uint32(v)+24)) = lf
	jl = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*uint8)(unsafe.Add(a, uint32(v)+16)) = uint8(jl)
	lg = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	*(*float64)(unsafe.Add(a, uint32(v)+32)) = lg
	jm = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*uint8)(unsafe.Add(a, uint32(v)+17)) = uint8(jm)
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(aQ)
	aR = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[59])))
	if aR != 0 {
		goto aM
	}
	e5 = Fn10115(m, 679304)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = base.F64_convert_i32_u(e5)
	cw = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cw
	jn = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = jp
	Fn9394(m, b+5440, b+800, 2436504, b+784)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
aN:
	z = Fn10049(m, dp, 72)
	a = m.M
	A = d + z
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = z + 16
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(A))) = aS
	jq = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = jr
	Fn10109(m, z, aS, b+768)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = base.F64_convert_i32_u(z)
	cx = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cx
	js = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ju
	Fn9301(m, b+5440, b+752, b+736)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	jv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = jv
	jw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = jw
	g = t
	goto e
aI:
	*(*uint16)(unsafe.Add(a, uint32(u)+6)) = uint16(aP)
	goto aJ
aM:
	*(*uint16)(unsafe.Add(a, uint32(v)+6)) = uint16(aR)
	goto aN
z:
	goto Z
R:
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = jK
	Fn10157(m, b+5440, b+592, 129200, 5165376)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	jL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = jM
	goto S
U:
	if cL == 0 {
		f = k
		goto c
	}
	jX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = jX
	jY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = jY
	fm = Fn10003(m, b+480)
	a = m.M
	if fm == 0 {
		f = k
		goto c
	}
	goto n
V:
	cQ = 6
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = 4680794722279620608
	C = 0
	aU = Fn10106(m, C, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+aU))) = C
	kp = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = kp
	kq = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = kq
	fw = Fn10113(m, L+8293, C)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = cQ
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = base.F64_convert_i32_u(fw)
	lk = *(*float64)(unsafe.Add(a, uint32(b)+2992))
	fx = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(lk))+12))
	if fx == C {
		goto aO
	}
	cR = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cR
	Fn10157(m, b+5440, b+240, 97256, 5165952)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	cT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cT
	kr = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = kr
	ks = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ks
	kt = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = kt
	ku = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ku
	Fn9870(m, b+2960, b+224, b+208, b+192)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
aP:
	dh = base.F64_convert_i32_u(aU)
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = dh
	cV = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cV
	kB = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = kB
	kC = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = kC
	kD = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = kD
	Fn9212(m, b+5440, b+128, b+112)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = dh
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = I
	cW = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cW
	kE = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = kE
	kF = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = kF
	kG = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = kG
	kH = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = kH
	kI = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = kI
	Fn9894(m, b+5440, b+96, b+80, b+64, b+48)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = kJ
	kK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = kK
	goto Y
W:
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = F
	kb = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = kb
	kc = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = kc
	kd = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = kd
	ke = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ke
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = F
	Fn8733(m, b+5440, b+384, b+368, b+352)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	kf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = kf
	kg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = kg
	goto X
aO:
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = H
	kv = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = kv
	kw = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = kw
	kx = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = kx
	ky = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ky
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = H
	Fn8733(m, b+5440, b+176, b+160, b+144)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	kz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = kz
	kA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = kA
	goto aP
}
func Fn9450(m *base.Module, l0 float64) float64 {
	var a float64
	a = base.F64_sub(l0, l0)
	return base.F64_div(a, a)
}
