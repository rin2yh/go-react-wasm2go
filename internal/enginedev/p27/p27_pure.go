package p27

import (
	base "github.com/rin2yh/go-react-wasm2go/internal/enginedev/base"
	_ "github.com/rin2yh/go-react-wasm2go/internal/enginedev/p26"
	"unsafe"
)

func Fn342(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var cy, b, cz, cA, e, f, cB, cC, cD, cE, w, l, cF, cG, cH, Y int32
	var cI, cJ, Z, cK, cL, aa, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV int32
	var cW, cX, cY, ab, n, ac, cZ, c0, c1, ad, o, ae, c2, c3, t, c4 int32
	var c5, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, af, ag, u, dh int32
	var ah, di, dj, ai, k, dk, dl, aj, dm, dn, do, dp, dq, dr, ds, dt int32
	var du, dv, dw, ak, dx, al, am, dy, an, ao, dz, dA, dB, dC, dD, A int32
	var dE, dF, B, dG, dH, dI, dJ, C, dK, dL, D, ap, dM, dN, dO, dP int32
	var dQ, aq, p, ar, dR, dS, dT, dU, E, dV, dW, F, dX, dY, dZ, d0 int32
	var d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, as, d, ed, at int32
	var ee, ef, eg, eh, ei, ej, ek, el, G, em, en, H, eo, ep, eq, er int32
	var I, es, et, eu, ev, au, q, av, ew, ex, v, ey, ez int32
	var c, aw, eA, ax, eB, eC, eD, eE, J, eF, eG, eH, ay, az, eI, eJ int64
	var eK, eL, aA, aB, eM, eN, K, aC, aD, aE, aF, eO, eP, aG, aH, eQ int64
	var eR, eS, eT, eU, eV, eW, eX, eY, eZ, aI, aJ, e0, e1, aK, aL, e2 int64
	var e3, e4, e5, L, e6, e7, e8, N, aM, e9, fa, fb, fc, fd, fe, ff int64
	var fg, fh, fi, fj, fk, fl, O, aN, fm, fn, fo, aO, aP, aQ, aR, fp int64
	var fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, aS, fA, fB, fC, aT, aU int64
	var fD, fE, fF, fG, P, Q, fH, fI, R, fJ, fK, fL, fM, fN, x, aV int64
	var fO, fP, fQ, fR, fS, fT, aW, fU, fV, fW, fX, fY, aX, fZ, aY, f0 int64
	var f1, f2, aZ, a0, f3, f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, ge int64
	var gf, gg, a1, gh, gi, gj, gk, S, gl, gm, gn, gp, gq, gr, gs, gt int64
	var a2, a3, gu, gv, gw, gx, gy, gz, gA, gB, a4, gC, gD, gE, gF, a5 int64
	var gG, a6, a7, gH, gI, gJ, gK, gL, gM, a8, a9, gN, gO, ba, gP, bb int64
	var gQ, gR, bc, gS, gT, bd, gU, gV, be, gW, gX, gY, gZ, g0, g1, g2 int64
	var g3, bf, bg, g4, g5, g6, g7, g8, g9, ha, hb, hc, hd, he, hf, hg int64
	var hh, bh, bi, hi, hj, hk, hl, T, hm, hn, ho, hp, hq, U, bj, hr int64
	var hs, ht, hu, hv, hw, hx, hy, hz, hA, hB, bk, bl, hC, hD, bm, bn int64
	var hE, hF, hG, hH, hI, hJ, bo, bp, hK, hL, bq, hM, br, bs, hN, hO int64
	var hP, hQ, hR, hS, bt, hT, hU, bu, g, hV, hW, hX, hY, hZ, h0, bv int64
	var bw, h1, h2, h, h3, h4, h5, h6, bx, h7, h8, h9, y, by, ia, ib int64
	var ic, id, ie, ig, ih, ii, ij, ik, il, im, in, io, ip, iq, ir, is int64
	var it, iu, iv, iw, ix, iy, bz, iz, iA, iB, bA, bB, bC, iC, iD, iE int64
	var iF, iG, iH, iI, iJ, iK, iL, iM, iN, iO, iP, iQ, iR, iS, bD, iT int64
	var iU, bE, bF, iV, iW, iX, iY, bG, iZ, bH, bI, i0, i1, i2, i3, i4 int64
	var i5, bJ, bK, i6, i7, bL, i8, i9, bM, ja, jb, bN, jc, jd, bO, je int64
	var jf, bP, jg, jh, ji, jj, jk, jl, bQ, bR, jm, jn, jo, jp, bS, bT int64
	var jq, jr, bU, bV, i, js, jt, ju, jv, V, bW, jw, jx, jy, bX, bY int64
	var j, bZ, b0, jz, jA int64
	var z, jB, b1, b2, b3, b4, jC, b5, b6, b7, b8, jD, jE, b9, ca, cb float64
	var cc, cd, jF, jG, jH, ce, cf, jI, cg, ch, ci, cj, jJ, r, ck, W float64
	var cl, jK, s, cm, X, cn, co, cp, jL, jM, jN, jO, jP, jQ, cq, cr float64
	var cs, ct, jR, jS, jT, jU, cu, cv, jV, jW, jX, jY, jZ, j0, j1, j2 float64
	var cw, cx, j3, j4, j5, j6, j7, j8 float64
	cy = m.G0
	b = cy - 5856
	m.G0 = b
	if 33030144 <= uint32(b+3808) {
		goto z
	}
	cz = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(cz-(b+3808)) < 131073 {
		goto z
	}
	Fn1427(m, b+3808)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
z:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = c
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
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = c
	z = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+3776)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = 37
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = e + l1
	aw = int64(*(*uint8)(unsafe.Add(a, uint32(f)+560)))
	jB = *(*float64)(unsafe.Add(a, uint32(f)+552))
	*(*float64)(unsafe.Add(a, uint32(b)+3760)) = jB
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = aw
	eA = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = eA
	Fn3806(m, b+3744, b+2640, 91560, 1641464)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	if 1 < uint64(ax+-1) {
		goto P
	}
	b1 = *(*float64)(unsafe.Add(a, uint32(b)+3744))
	b2 = float64(0)
	if base.F64_gt(b1, b2)|base.F64_lt(b1, b2) == 1 {
		goto A
	}
B:
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = 0
Q:
	J = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = J
	eF = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = eF
	if 1 < uint64(J+-1) {
		goto R
	}
	b3 = *(*float64)(unsafe.Add(a, uint32(b)+3728))
	b4 = float64(0)
	if base.F64_gt(b3, b4)|base.F64_lt(b3, b4) == 1 {
		goto C
	}
D:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = j
	bZ = 4687024280284692480
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = bZ
	b0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	Fn1509(m, b+3424, b+64, b+48, b+32, b+16)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	jz = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b))) = jA
	Fn3692(m, b)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
A:
	eD = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = eE
	Fn335(m, b+3728, b+2608)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	goto Q
P:
	if ax == 0 {
		goto B
	}
	eB = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = eC
	cC = Fn3680(m, b+2624)
	a = m.M
	if cC == 0 {
		goto B
	}
	goto A
C:
	w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if w|128 != 195 {
		goto b
	}
	jC = *(*float64)(unsafe.Add(a, uint32(l2)))
	l = e + base.I32_trunc_sat_f64_u(jC)
	cF = *(*int32)(unsafe.Add(a, uint32(l)))
	switch cF + -4 {
	case 0:
		goto S
	case 1:
		goto T
	case 2:
		goto U
	default:
	}
b:
	E = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if E < 6 {
		goto j
	}
	jS = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.B2i32(E == 7)&base.B2i32(base.I32_trunc_sat_f64_u(jS) == 0) != 0 {
		goto j
	}
	if E|128 == 195 {
		goto j
	}
	bm = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = bm
	bn = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = bn
	hE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	hF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = hF
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = hE
	Fn1765(m, b+3264, b+272, b+256)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	hG = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = hH
V:
	bo = 4687063312947478528
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = bo
	bp = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bp
	hK = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = hL
	Fn1710(m, b+3264, b+240, b+224)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = bq
	hM = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = hM
	F = base.I32_wrap_i64(bq)
	if F < 6 {
		goto k
	}
	jT = *(*float64)(unsafe.Add(a, uint32(b)+3760))
	if base.B2i32(F == 7)&base.B2i32(base.I32_trunc_sat_f64_u(jT) == 0) != 0 {
		goto k
	}
	if F|128 == 195 {
		goto k
	}
	br = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = br
	bs = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = bs
	hN = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = hO
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bs
	Fn1765(m, b+3264, b+208, b+192)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	hP = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = hQ
W:
	bt = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = bt
	hT = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = hU
	bu = 4685127897604685824
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bt
	Fn1710(m, b+3728, b+176, b+160)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = g
	hV = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = hW
	Fn1509(m, b+2704, b+144, b+128, b+112, b+96)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	hX = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = hY
	Fn3692(m, b+80)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	if J == 0 {
		goto D
	}
	eG = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = eH
	cE = Fn3680(m, b+2592)
	a = m.M
	if cE == 0 {
		goto D
	}
	goto C
e:
	m.G0 = b + 5856
	return
f:
	bX = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = bX
	goto e
c:
	au = 4
	Fn1511(m, b+3728, au)
	a = m.M
	j8 = *(*float64)(unsafe.Add(a, uint32(b)+3728))
	q = e + base.I32_trunc_sat_f64_u(j8)
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = 117508035
	V = 0
	*(*int64)(unsafe.Add(a, uint32(q)+32)) = V
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = 4685111954686083072
	*(*int64)(unsafe.Add(a, uint32(q)+40)) = V
	*(*int64)(unsafe.Add(a, uint32(q)+48)) = V
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(au)
	av = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[2])))
	if av != 0 {
		goto X
	}
	ew = Fn3774(m, 227640)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = base.F64_convert_i32_u(ew)
	bW = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = bW
	jw = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = jy
	Fn2020(m, b+3264, b+2288, 1086128, b+2272)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	v = b + 3728
	goto f
E:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto e
d:
	bD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(bD+-1) {
		goto Y
	}
	cw = *(*float64)(unsafe.Add(a, uint32(l3)))
	cx = float64(0)
	if base.F64_gt(cw, cx)|base.F64_lt(cw, cx) == 1 {
		goto F
	}
l:
	ju = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(l0))) = jv
	goto e
m:
	jU = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[3])))
	*(*float64)(unsafe.Add(a, uint32(b)+3568)) = jU
	bx = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[4]))))
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = bx
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = h9
	Fn2481(m, b+3264, b+1344, b+1328)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = y
	by = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = y
	if 1 < uint64(y+-1) {
		goto Z
	}
	cu = *(*float64)(unsafe.Add(a, uint32(b)+3664))
	cv = float64(0)
	if base.F64_gt(cu, cv)|base.F64_lt(cu, cv) != 1 {
		goto n
	}
G:
	iH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = iK
	Fn3806(m, b+3520, b+1120, 162200, 1085984)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	iL = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	iO = *(*int64)(unsafe.Add(a, uint32(l2)))
	iP = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = iS
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = iO
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = iN
	Fn344(m, b+3264, l1, b+1104, b+1088, b+1072, b+1056)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	goto d
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto e
H:
	bv = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = bv
	bw = 4687050943441666048
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bv
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = h2
	Fn1710(m, b+3632, b+416, b+400)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = h
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = h4
	Fn1509(m, b+2880, b+384, b+368, b+352, b+336)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = h6
	Fn3692(m, b+320)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	hZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = h0
	goto H
aa:
	Fn3694(m, 42, 85048)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	bk = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = bk
	bl = 4684389025790820352
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = bl
	hC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = hD
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bk
	dU = Fn3787(m, b+304, b+288)
	a = m.M
	if dU != 0 {
		goto E
	}
	goto b
I:
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D == 33 {
		goto ac
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = 2
	if D != 6 {
		goto ad
	}
	cq = float64(0)
ae:
	*(*float64)(unsafe.Add(a, uint32(b)+3744)) = cq
	if 4294967294 <= uint32(D+-7) {
		goto c
	}
af:
	he = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = hf
	Fn343(m, l4, l1, b+2464)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	hg = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = hh
	Fn328(m, b+3264, l1, b+2448)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = bh
	Fn3806(m, b+3712, b+2432, 198784, 1645064)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	hi = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = hl
	Fn2481(m, l5, b+2416, b+2400)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = T
	hm = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = hm
	if 1 < uint64(T+-1) {
		goto ag
	}
	cs = *(*float64)(unsafe.Add(a, uint32(l5)))
	ct = float64(0)
	if base.F64_gt(cs, ct)|base.F64_lt(cs, ct) != 1 {
		goto o
	}
	v = l5
	goto f
ah:
	if aD == 0 {
		goto c
	}
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = g9
	dL = Fn3680(m, b+2512)
	a = m.M
	if dL == 0 {
		goto c
	}
	goto I
ai:
	aQ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = aQ
	aR = 4684388750912913408
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = aR
	fp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = fq
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = aQ
	c4 = Fn3787(m, b+1936, b+1920)
	a = m.M
	if c4 == 0 {
		goto b
	}
	fr = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = fs
	Fn3806(m, b+3776, b+1904, 121632, 1641824)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	ft = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = fu
	c6 = Fn3786(m, b+1888, 162120, 10)
	a = m.M
	if c6 == 0 {
		goto p
	}
	fv = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = fw
	Fn3806(m, b+3760, b+1872, 121080, 1641896)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	fx = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	if fx&4294967167 != 67 {
		goto p
	}
	fy = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = fz
	Fn3806(m, b+3264, b+1856, 99472, 1641968)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = aS
	fA = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = fA
	if aS&4294967167 != 67 {
		goto p
	}
	fB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = fC
	Fn3806(m, b+3264, b+1840, 121080, 1642040)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = aT
	Fn336(m, l2, l1, b+1824)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	fD = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = fE
	Fn328(m, b+3760, l1, b+1808)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	fF = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = fG
	Fn3806(m, b+3264, b+1792, 198760, 1642112)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = P
	fH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = fI
	Fn2481(m, b+3648, b+1776, b+1760)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = R
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = fJ
	if 1 < uint64(R+-1) {
		goto aj
	}
	b9 = *(*float64)(unsafe.Add(a, uint32(b)+3648))
	ca = float64(0)
	if base.F64_gt(b9, ca)|base.F64_lt(b9, ca) != 1 {
		goto q
	}
	goto d
ak:
	aG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = aG
	aH = 4681541840430694400
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = aH
	eQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = eR
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = aG
	cQ = Fn3787(m, b+2256, b+2240)
	a = m.M
	if cQ == 0 {
		goto b
	}
	eS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = eT
	Fn3806(m, b+3776, b+2224, 99472, 1641536)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	eU = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	if eU&4294967167 != 67 {
		goto J
	}
	eV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = eW
	Fn3806(m, b+3760, b+2208, 121080, 1641608)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	eX = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	if eX&4294967167 != 67 {
		goto J
	}
	eY = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = eZ
	Fn3806(m, b+3264, b+2160, 121080, 1641680)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = aI
	Fn336(m, l4, l1, b+2144)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = e1
	Fn328(m, b+3264, l1, b+2128)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = aK
	Fn3806(m, b+3712, b+2112, 198760, 1641752)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = e5
	Fn2481(m, l5, b+2096, b+2080)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = L
	e6 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = e6
	if 1 < uint64(L+-1) {
		goto al
	}
	b7 = *(*float64)(unsafe.Add(a, uint32(l5)))
	b8 = float64(0)
	if base.F64_gt(b7, b8)|base.F64_lt(b7, b8) != 1 {
		goto r
	}
	t = l5
i:
	aO = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = aO
	goto e
am:
	aE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = aE
	aF = 4683117990349111296
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = aF
	eO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = eP
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = aE
	cP = Fn3787(m, b+1968, b+1952)
	a = m.M
	if cP == 0 {
		goto b
	}
	goto E
U:
	if w != 195 {
		goto an
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	aa = cK
ao:
	if aa != 115 {
		goto b
	}
	ay = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = ay
	az = 4681542939942322176
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = az
	eI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = eJ
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = ay
	cM = Fn3787(m, b+2576, b+2560)
	a = m.M
	if cM == 0 {
		goto b
	}
	eK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = eL
	Fn3806(m, b+3264, b+2544, 120280, 1644920)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = aB
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = aA
	*(*int64)(unsafe.Add(a, uint32(l3))) = aB
	eM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = eN
	Fn3806(m, b+3264, b+2528, 121856, 1644992)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = K
	aC = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = aC
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(l4))) = aC
	if K&4294967167 != 67 {
		goto c
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	if 1 < uint64(aD+-1) {
		goto ah
	}
	b5 = *(*float64)(unsafe.Add(a, uint32(b)+3776))
	b6 = float64(0)
	if base.F64_gt(b5, b6)|base.F64_lt(b5, b6) == 1 {
		goto I
	}
	goto c
T:
	if w != 195 {
		goto ap
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	Z = cI
aq:
	switch Z&65535 + -115 {
	case 0:
		goto ak
	case 1:
		goto am
	default:
		goto b
	}
S:
	if w != 195 {
		goto ar
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	Y = cG
as:
	switch Y&65535 + -108 {
	case 0:
		goto ai
	case 1:
		goto ab
	default:
		goto b
	}
ar:
	cH = int32(*(*uint16)(unsafe.Add(a, uint32(l)+4)))
	Y = cH
	goto as
ap:
	cJ = int32(*(*uint16)(unsafe.Add(a, uint32(l)+4)))
	Z = cJ
	goto aq
an:
	cL = int32(*(*uint16)(unsafe.Add(a, uint32(l)+4)))
	aa = cL
	goto ao
J:
	ad = 4
	Fn1511(m, b+3264, ad)
	a = m.M
	fk = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = fl
	jE = *(*float64)(unsafe.Add(a, uint32(b)+3744))
	o = e + base.I32_trunc_sat_f64_u(jE)
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = 117508035
	O = 0
	*(*int64)(unsafe.Add(a, uint32(o)+32)) = O
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = 4685111954686083072
	*(*int64)(unsafe.Add(a, uint32(o)+40)) = O
	*(*int64)(unsafe.Add(a, uint32(o)+48)) = O
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(ad)
	ae = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[5])))
	if ae != 0 {
		goto at
	}
	c2 = Fn3774(m, 226672)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3232)) = base.F64_convert_i32_u(c2)
	aN = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = aN
	fm = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = fo
	Fn2020(m, b+3264, b+2192, 1085552, b+2176)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	t = b + 3744
	goto i
r:
	ab = 4
	Fn1511(m, b+3680, ab)
	a = m.M
	jD = *(*float64)(unsafe.Add(a, uint32(b)+3680))
	n = e + base.I32_trunc_sat_f64_u(jD)
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 117508035
	N = 0
	*(*int64)(unsafe.Add(a, uint32(n)+32)) = N
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = 4681541840430694400
	*(*int64)(unsafe.Add(a, uint32(n)+40)) = N
	*(*int64)(unsafe.Add(a, uint32(n)+48)) = N
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(ab)
	ac = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[6])))
	if ac != 0 {
		goto au
	}
	cZ = Fn3774(m, 226624)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3248)) = base.F64_convert_i32_u(cZ)
	aM = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = aM
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = fb
	Fn2020(m, b+3264, b+2048, 1085480, b+2032)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
av:
	fc = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(l5))) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	fh = *(*int64)(unsafe.Add(a, uint32(l4)))
	fi = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = fj
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = fh
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = fg
	Fn2484(m, b+3696, b+2016, b+2000, b+1984)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	t = l5
	goto i
al:
	if L == 0 {
		goto r
	}
	e7 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = e8
	cY = Fn3680(m, b+2064)
	a = m.M
	if cY != 0 {
		t = l5
		goto i
	}
	goto r
au:
	*(*uint16)(unsafe.Add(a, uint32(n)+6)) = uint16(ac)
	goto av
at:
	*(*uint16)(unsafe.Add(a, uint32(o)+6)) = uint16(ae)
	t = b + 3744
	goto i
p:
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(a4+-1) {
		goto aw
	}
	co = *(*float64)(unsafe.Add(a, uint32(l3)))
	cp = float64(0)
	if base.F64_gt(co, cp)|base.F64_lt(co, cp) == 1 {
		goto K
	}
	goto g
q:
	fM = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = fN
	Fn3806(m, b+3264, b+1728, 156784, 1642184)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = x
	aV = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = x
	if 1 < uint64(x+-1) {
		goto ax
	}
	cb = *(*float64)(unsafe.Add(a, uint32(b)+3744))
	cc = float64(0)
	if base.F64_gt(cb, cc)|base.F64_lt(cb, cc) != 1 {
		goto s
	}
L:
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3712)) = z
	fS = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = fT
	af = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[7]))))
	cd = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[8])))
	*(*float64)(unsafe.Add(a, uint32(b)+3696)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = base.I64_extend_i32_u(af) & 255
	ag = 2
	Fn1511(m, b+3680, ag)
	a = m.M
	jF = *(*float64)(unsafe.Add(a, uint32(b)+3680))
	u = e + base.I32_trunc_sat_f64_u(jF)
	*(*uint8)(unsafe.Add(a, uint32(u)+16)) = uint8(af)
	dh = 7
	*(*uint8)(unsafe.Add(a, uint32(u)+17)) = uint8(dh)
	*(*int64)(unsafe.Add(a, uint32(u)+32)) = 0
	*(*float64)(unsafe.Add(a, uint32(u)+24)) = cd
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(ag)
	ah = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[9])))
	if ah != 0 {
		goto ay
	}
	di = Fn3774(m, 226720)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3216)) = base.F64_convert_i32_u(di)
	aW = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = aW
	fU = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = fW
	Fn2020(m, b+3264, b+1696, 1085624, b+1680)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
az:
	fX = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = fY
	ai = 4
	Fn1511(m, b+3616, ai)
	a = m.M
	jG = *(*float64)(unsafe.Add(a, uint32(b)+3616))
	k = e + base.I32_trunc_sat_f64_u(jG)
	aX = 0
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = aX
	dk = 195
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(dk)
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = 4684810413622165504
	*(*int64)(unsafe.Add(a, uint32(k)+40)) = aX
	dl = 263
	*(*uint16)(unsafe.Add(a, uint32(k)+17)) = uint16(dl)
	jH = *(*float64)(unsafe.Add(a, uint32(b)+3632))
	*(*float64)(unsafe.Add(a, uint32(k)+48)) = jH
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*uint8)(unsafe.Add(a, uint32(k)+19)) = uint8(fZ)
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(ai)
	aj = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[10])))
	if aj != 0 {
		goto aA
	}
	dm = Fn3774(m, 226752)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3200)) = base.F64_convert_i32_u(dm)
	aY = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = aY
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = f2
	Fn2020(m, b+3264, b+1664, 1085696, b+1648)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
aB:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = a0
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	f6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = f6
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = f5
	Fn2484(m, b+3264, b+1632, b+1616, b+1600)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = f8
	Fn3806(m, b+3600, b+1584, 170760, 1642256)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	f9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = ga
	Fn337(m, b+3584, b+1568)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	gb = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = gg
	Fn2464(m, b+3664, b+1552, b+1536, b+1520)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	if 1 < uint64(a1+-1) {
		goto aC
	}
	ce = *(*float64)(unsafe.Add(a, uint32(b)+3664))
	cf = float64(0)
	if base.F64_gt(ce, cf)|base.F64_lt(ce, cf) == 1 {
		goto M
	}
	goto m
aj:
	if R == 0 {
		goto q
	}
	fK = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = fL
	de = Fn3680(m, b+1744)
	a = m.M
	if de != 0 {
		goto d
	}
	goto q
s:
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = fR
	goto L
ax:
	if x == 0 {
		goto s
	}
	fO = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = fP
	dg = Fn3680(m, b+1712)
	a = m.M
	if dg != 0 {
		goto L
	}
	goto s
ay:
	*(*uint16)(unsafe.Add(a, uint32(u)+6)) = uint16(ah)
	goto az
aA:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(aj)
	goto aB
M:
	gj = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = gk
	Fn3806(m, b+3264, b+1488, 171208, 1642328)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = S
	jI = *(*float64)(unsafe.Add(a, uint32(b)+3264))
	*(*float64)(unsafe.Add(a, uint32(b)+3568)) = jI
	if 1 < uint64(S+-1) {
		goto aD
	}
	cg = *(*float64)(unsafe.Add(a, uint32(b)+3568))
	ch = float64(0)
	if base.F64_gt(cg, ch)|base.F64_lt(cg, ch) != 1 {
		goto t
	}
	goto d
aC:
	if a1 == 0 {
		goto m
	}
	gh = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = gi
	ds = Fn3680(m, b+1504)
	a = m.M
	if ds == 0 {
		goto m
	}
	goto M
t:
	gn = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = gr
	Fn1559(m, b+3264, b+1456, 149408, b+1440, 1085768, 1)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	gs = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = gt
	Fn3806(m, b+3552, b+1424, 162200, 1085840)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	a2 = 37
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = a2
	*(*float64)(unsafe.Add(a, uint32(b)+3536)) = z
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = z
	a3 = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[11]))))
	ci = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[12])))
	*(*float64)(unsafe.Add(a, uint32(b)+3504)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = a3
	cj = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[13])))
	*(*float64)(unsafe.Add(a, uint32(b)+3488)) = cj
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[14]))))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = base.I64_extend_i32_u(ak) & 255
	if a3 == 1 {
		r = ci
		goto aE
	}
	gu = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = gv
	Fn1523(m, b+3264, b+1408)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	jJ = *(*float64)(unsafe.Add(a, uint32(b)+3264))
	r = jJ
aE:
	if base.F64_lt(base.F64_abs(r), float64(9.223372036854776e+18)) == 0 {
		goto aF
	}
	am = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(r))
aG:
	if ak&255 == 1 {
		s = cj
		goto aH
	}
	gw = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = gx
	Fn1523(m, b+3184, b+1392)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	jK = *(*float64)(unsafe.Add(a, uint32(b)+3184))
	s = jK
aH:
	if base.F64_lt(base.F64_abs(s), float64(9.223372036854776e+18)) == 0 {
		goto aI
	}
	ao = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(s))
aJ:
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3472)) = base.F64_convert_i32_s(ao | am)
	dz = *(*int32)(unsafe.Add(a, uint32(b)+3560))
	if dz == 0 {
		goto aa
	}
	gy = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = gB
	Fn1559(m, b+3264, b+1376, 171160, b+1360, 1642400, 1)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	goto d
aD:
	if S == 0 {
		goto t
	}
	gl = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = gm
	du = Fn3680(m, b+1472)
	a = m.M
	if du != 0 {
		goto d
	}
	goto t
aF:
	if 9218868437227405311 < base.I64_reinterpret_f64(r)&9223372036854775807 {
		al = 0
		goto aK
	}
	ck = float64(4.294967296e+09)
	W = base.F64_copysign(base.F64_sub(r, base.F64_mul(base.F64_trunc(base.F64_mul(r, float64(2.3283064365386963e-10))), ck)), r)
	if base.F64_lt(W, float64(0)) != 0 {
		goto aL
	}
	cl = W
aM:
	al = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cl))
aK:
	am = al
	goto aG
aL:
	cl = base.F64_add(W, ck)
	goto aM
aI:
	if 9218868437227405311 < base.I64_reinterpret_f64(s)&9223372036854775807 {
		an = 0
		goto aN
	}
	cm = float64(4.294967296e+09)
	X = base.F64_copysign(base.F64_sub(s, base.F64_mul(base.F64_trunc(base.F64_mul(s, float64(2.3283064365386963e-10))), cm)), s)
	if base.F64_lt(X, float64(0)) != 0 {
		goto aO
	}
	cn = X
aP:
	an = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cn))
aN:
	ao = an
	goto aJ
aO:
	cn = base.F64_add(X, cm)
	goto aP
K:
	dC = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if dC != 7 {
		goto aQ
	}
	jL = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(jL) == 0 {
		goto g
	}
aQ:
	gE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = gF
	Fn1258(m, b+3264, l1, b+640)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = a5
	gG = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = gG
	A = base.I32_wrap_i64(a5)
	if A < 6 {
		goto u
	}
	jM = *(*float64)(unsafe.Add(a, uint32(b)+3776))
	if base.B2i32(A == 7)&base.B2i32(base.I32_trunc_sat_f64_u(jM) == 0) != 0 {
		goto u
	}
	if A|128 == 195 {
		goto u
	}
	a6 = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = a6
	a7 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = a7
	gH = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = gI
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = a7
	Fn1765(m, b+3264, b+624, b+608)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = gK
aR:
	a8 = 4687036924668411904
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = a8
	a9 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = a9
	gN = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = gO
	Fn1710(m, b+3264, b+592, b+576)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = ba
	gP = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = gP
	B = base.I32_wrap_i64(ba)
	if B < 6 {
		goto v
	}
	jN = *(*float64)(unsafe.Add(a, uint32(b)+3744))
	if base.B2i32(B == 7)&base.B2i32(base.I32_trunc_sat_f64_u(jN) == 0) != 0 {
		goto v
	}
	if B|128 == 195 {
		goto v
	}
	bb = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = bb
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = gR
	bc = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bb
	Fn1765(m, b+3728, b+560, b+544)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
aS:
	bd = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = bd
	gU = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = gV
	be = 4687041597592829952
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bd
	Fn1710(m, b+3712, b+528, b+512)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	gW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = gX
	Fn1258(m, b+3696, l1, b+496)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	gY = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	if gY != 1 {
		goto N
	}
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	if gZ != 1 {
		goto N
	}
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = 1
	jO = *(*float64)(unsafe.Add(a, uint32(b)+3712))
	jP = *(*float64)(unsafe.Add(a, uint32(b)+3696))
	*(*float64)(unsafe.Add(a, uint32(l4))) = base.F64_add(jO, jP)
	goto h
aw:
	if a4 == 0 {
		goto g
	}
	gC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = gD
	dB = Fn3680(m, b+656)
	a = m.M
	if dB == 0 {
		goto g
	}
	goto K
u:
	gL = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = gM
	goto aR
v:
	gS = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = gT
	goto aS
N:
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = g3
	Fn1974(m, l4, b+480, b+464)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if C < 6 {
		goto h
	}
	jQ = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.B2i32(C == 7)&base.B2i32(base.I32_trunc_sat_f64_u(jQ) == 0) != 0 {
		goto h
	}
	if C|128 == 195 {
		goto h
	}
	bf = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = bf
	bg = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = bg
	g4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	g5 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = g5
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = g4
	Fn1765(m, b+3264, b+448, b+432)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = g7
	goto H
ac:
	ha = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = hb
	Fn1896(m, b+2816, b+2496)
	a = m.M
	hc = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = hd
	ap = Fn3786(m, b+2480, 26696, 8)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = 2
	if ap != 0 {
		goto aT
	}
	cr = float64(1)
aU:
	*(*float64)(unsafe.Add(a, uint32(b)+3744)) = cr
	if ap != 0 {
		goto c
	}
	goto af
ad:
	cq = float64(1)
	goto ae
aT:
	cr = float64(0)
	goto aU
o:
	aq = 4
	Fn1511(m, b+3264, aq)
	a = m.M
	hp = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = hq
	jR = *(*float64)(unsafe.Add(a, uint32(b)+3680))
	p = e + base.I32_trunc_sat_f64_u(jR)
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = 117508035
	U = 0
	*(*int64)(unsafe.Add(a, uint32(p)+32)) = U
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = 4681542939942322176
	*(*int64)(unsafe.Add(a, uint32(p)+40)) = U
	*(*int64)(unsafe.Add(a, uint32(p)+48)) = U
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(aq)
	ar = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[15])))
	if ar != 0 {
		goto aV
	}
	dR = Fn3774(m, 227592)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = base.F64_convert_i32_u(dR)
	bj = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = bj
	hr = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = ht
	Fn2020(m, b+3264, b+2368, 1086056, b+2352)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
aW:
	hu = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(l5))) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	hz = *(*int64)(unsafe.Add(a, uint32(l4)))
	hA = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = hB
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = hz
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = hy
	Fn2484(m, b+3696, b+2336, b+2320, b+2304)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	v = l5
	goto f
ag:
	if T == 0 {
		goto o
	}
	hn = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = ho
	dQ = Fn3680(m, b+2384)
	a = m.M
	if dQ != 0 {
		v = l5
		goto f
	}
	goto o
aV:
	*(*uint16)(unsafe.Add(a, uint32(p)+6)) = uint16(ar)
	goto aW
j:
	hI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = hJ
	goto V
k:
	hR = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = hS
	goto W
n:
	ic = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = id
	Fn3806(m, b+3536, b+1296, 121080, 1642472)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	ie = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = ii
	Fn3806(m, b+3504, b+1280, 97600, 1642544)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	ij = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = il
	im = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = im
	Fn3806(m, b+3472, b+1264, 99432, 1642616)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	jV = *(*float64)(unsafe.Add(a, uint32(b)+3472))
	in = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	io = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ip
	Fn3806(m, b+3264, b+1248, 100544, 1642688)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	jW = *(*float64)(unsafe.Add(a, uint32(b)+3264))
	iq = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	ir = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = is
	Fn3806(m, b+3264, b+1232, 121088, 1642760)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	jX = *(*float64)(unsafe.Add(a, uint32(b)+3264))
	it = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	iu = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = iv
	Fn3806(m, b+3264, b+1216, 100488, 1642832)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	jY = *(*float64)(unsafe.Add(a, uint32(b)+3264))
	iw = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	as = 8
	Fn1511(m, b+3456, as)
	a = m.M
	jZ = *(*float64)(unsafe.Add(a, uint32(b)+3456))
	d = e + base.I32_trunc_sat_f64_u(jZ)
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = 4681541840430694400
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4681628701849288704
	ed = 50115
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(ed)
	j0 = *(*float64)(unsafe.Add(a, uint32(b)+3520))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = j0
	ix = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*uint8)(unsafe.Add(a, uint32(d)+22)) = uint8(it)
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(ix)
	iy = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(iy)
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(in)
	*(*uint8)(unsafe.Add(a, uint32(d)+21)) = uint8(iq)
	*(*uint8)(unsafe.Add(a, uint32(d)+23)) = uint8(iw)
	j1 = *(*float64)(unsafe.Add(a, uint32(b)+3488))
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = j1
	*(*float64)(unsafe.Add(a, uint32(d)+56)) = jV
	*(*float64)(unsafe.Add(a, uint32(d)+64)) = jW
	*(*float64)(unsafe.Add(a, uint32(d)+72)) = jX
	*(*float64)(unsafe.Add(a, uint32(d)+80)) = jY
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(as)
	at = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[16])))
	if at != 0 {
		goto aX
	}
	ee = Fn3774(m, 226800)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3168)) = base.F64_convert_i32_u(ee)
	bz = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = bz
	iz = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = iB
	Fn2020(m, b+3264, b+1200, 1085912, b+1184)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
aY:
	bA = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = bB
	j2 = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[3])))
	*(*float64)(unsafe.Add(a, uint32(b)+3440)) = j2
	bC = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[4]))))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = bC
	iC = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = iE
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bA
	Fn2484(m, b+3264, b+1168, b+1152, b+1136)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	iF = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = iG
	goto G
Z:
	if y == 0 {
		goto n
	}
	ia = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = ib
	d6 = Fn3680(m, b+1312)
	a = m.M
	if d6 != 0 {
		goto G
	}
	goto n
aX:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(at)
	goto aY
F:
	bE = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = bE
	bF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bE
	iV = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = iW
	ek = Fn3804(m, b+1024, b+1008)
	a = m.M
	if ek == 0 {
		goto l
	}
	iX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = iY
	Fn1258(m, b+3264, l1, b+992)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = bG
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = iZ
	G = base.I32_wrap_i64(bG)
	if G < 6 {
		goto w
	}
	j3 = *(*float64)(unsafe.Add(a, uint32(b)+3760))
	if base.B2i32(G == 7)&base.B2i32(base.I32_trunc_sat_f64_u(j3) == 0) != 0 {
		goto w
	}
	if G|128 == 195 {
		goto w
	}
	bH = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = bH
	bI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = bI
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = i1
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bI
	Fn1765(m, b+3264, b+976, b+960)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = i3
aZ:
	bJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = bJ
	bK = 4687036924668411904
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bJ
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = i7
	Fn1710(m, b+3728, b+944, b+928)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+3736))
	if H < 6 {
		goto x
	}
	j4 = *(*float64)(unsafe.Add(a, uint32(b)+3728))
	if base.B2i32(H == 7)&base.B2i32(base.I32_trunc_sat_f64_u(j4) == 0) != 0 {
		goto x
	}
	if H|128 == 195 {
		goto x
	}
	bL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = bL
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = i9
	bM = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bL
	Fn1765(m, b+3712, b+912, b+896)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
a0:
	bN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = bN
	jc = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = jd
	bO = 4687041597592829952
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bN
	Fn1710(m, b+3696, b+880, b+864)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	je = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = je
	jf = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = jf
	Fn1258(m, b+3264, l1, b+848)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = bP
	jg = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	if jh != 1 {
		goto O
	}
	if bP != 1 {
		goto O
	}
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = 1
	j5 = *(*float64)(unsafe.Add(a, uint32(b)+3696))
	j6 = *(*float64)(unsafe.Add(a, uint32(b)+3680))
	*(*float64)(unsafe.Add(a, uint32(l4))) = base.F64_add(j5, j6)
y:
	jo = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = jp
a1:
	bS = 4687042147348643840
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = bS
	bT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bT
	jq = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = jr
	Fn1710(m, b+3264, b+768, b+752)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = bV
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = i
	Fn1509(m, b+3040, b+736, b+720, b+704, b+688)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	js = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = jt
	Fn3692(m, b+672)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	if bD == 0 {
		goto l
	}
	iT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = iU
	ej = Fn3680(m, b+1040)
	a = m.M
	if ej == 0 {
		goto l
	}
	goto F
w:
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = i5
	goto aZ
x:
	ja = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = jb
	goto a0
O:
	ji = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = jl
	Fn1974(m, l4, b+832, b+816)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if I < 6 {
		goto y
	}
	j7 = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.B2i32(I == 7)&base.B2i32(base.I32_trunc_sat_f64_u(j7) == 0) != 0 {
		goto y
	}
	if I|128 == 195 {
		goto y
	}
	bQ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = bQ
	bR = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = bR
	jm = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = jn
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bQ
	Fn1765(m, b+3632, b+800, b+784)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	goto a1
X:
	*(*uint16)(unsafe.Add(a, uint32(q)+6)) = uint16(av)
	v = b + 3728
	goto f
}
func Fn544(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32, l14 int32, l15 int32, l16 int32, l17 int32, l18 int32) {
	a := m.M
	var hF, b, hG, hH, hI, hJ, f, c, hK, ac, ad, hL, hM, hN, hO, hP int32
	var bZ, b0, hQ, b1, b2, hR, b3, b4, hS, b5, b6, hT, hU, ae, b7, hV int32
	var hW, hX, hY, hZ, aE, b8, h0, h1, h2, h3, h4, h5, h6, h7, h8, b9 int32
	var ca, cb, aF, h9, ia, ib, cc, ic, cd, ce, aG, af, id, ie, ig, ih int32
	var V, ii, cf, ag, cg, ah, E, ai, ij, ik, il, im, in, ch, I, io int32
	var ip, iq, ir, is, it, iu, iv, ci, iw, cj, ck, aH, aj, ix, iy, iz int32
	var iA, Q, cl, iB, ak, cm, aI, iC, iD, iE, cn, co, aJ, al, iF, iG int32
	var iH, W, am, cp, iI, cq, cr, aK, an, iJ, iK, iL, X, ao, cs, iM int32
	var iN, iO, iP, ct, cu, aL, ap, iQ, iR, iS, Y, aq, cv, iT, iU, iV int32
	var iW, aM, cw, iX, aN, iY, iZ, cx, i0, i1, cy, cz, cA, i2, cB, cC int32
	var i3, cD, cE, i4, i5, i6, i7, i8, i9, ja, cF, cG, jb, cH, jc, aO int32
	var cI, cJ, jd, cK, je, aP, cL, cM, jf, cN, jg, aQ, cO, cP, jh, cQ int32
	var ji, aR, cR, cS, jj, cT, jk, aS, cU, cV, jl, cW, jm, aT, cX, cY int32
	var jn, jo, jp, cZ, c0, jq, c1, jr, aU, c2, c3, js, c4, jt, aV, c5 int32
	var c6, ju, c7, jv, aW, c8, c9, jw, da, jx, aX, db, dc, jy, dd, jz int32
	var aY, de, df, jA, dg, jB, aZ, dh, di, jC, jD, dj, dk, dl, a0, ar int32
	var jE, jF, jG, k, as, dm, jH, jI, jJ, jK, dn, do, jL, dp, jM, a1 int32
	var dq, dr, jN, ds, jO, a2, dt, du, jP, dv, jQ, a3, dw, dx, jR, dy int32
	var jS, a4, dz, dA, jT, dB, jU, a5, dC, dD, jV, dE, dF, jW, dG, g int32
	var dH, dI, jX, jY, at, jZ, dJ, j0, j1, dK, F, dL, j2, j3, j4, j5 int32
	var j6, j7, j8, j9, ka, kb, kc, kd, ke, kf, dM, dN, a6, au, kg, kh int32
	var ki, R, av, dO, kj, dP, kk, a7, dQ, dR, kl, km, dS, kn, ko, kp int32
	var kq, kr, ks, kt, ku, dT, aw, kv, kw, kx, ky, dU, kz, ax, dV, kA int32
	var ay, dW, kB, a8, kC, kD, kE, kF, kG int32
	var d, dX, dY, kH, kI, kJ, kK, kL, kM, dZ, kN, kO, kP, kQ, kR, d0 int64
	var kS, d1, d2, kT, kU, d3, d4, d5, kV, kW, kX, kY, kZ, k0, k1, k2 int64
	var d6, k3, k4, k5, k6, d7, k7, k8, k9, la, lb, lc, ld, h, d8, d9 int64
	var le, lf, ea, eb, lg, lh, li, ec, a9, lj, lk, ll, lm, ln, lo, lp int64
	var lq, lr, ls, lt, ba, lu, lv, lw, lx, ly, lz, lA, lB, lC, lD, lE int64
	var lF, lG, lH, lI, lJ, ed, lK, bb, lL, lM, lN, lO, lP, lQ, lR, lS int64
	var lT, lU, lV, ee, lW, lX, lY, lZ, ma, J, mb, mc, md, me, mf, mg int64
	var mh, mi, mj, mk, ml, mm, mn, mo, mp, mq, ef, eg, mr, eh, ms, mt int64
	var mu, mv, mw, ei, ej, az, mx, ek, my, mz, mA, mB, mC, mD, el, mE int64
	var mF, mG, mH, mI, G, em, mJ, mK, mL, mM, mN, mO, mP, H, en, mQ int64
	var mR, mS, mT, mU, mV, mW, mX, mY, mZ, m0, eo, ep, m1, m2, m3, m4 int64
	var m5, m6, eq, m7, m8, m9, na, nb, nc, nd, ne, er, es, nf, ng, nh int64
	var ni, et, nj, nk, nl, nm, nn, no, np, nq, nr, bc, ns, nt, nu, S int64
	var nv, nw, nx, ny, nz, nA, nB, eu, nC, nD, nE, nF, nG, nH, ev, ew int64
	var nI, nJ, ex, ey, ez, nK, nL, nM, eA, nN, nO, eB, eC, eD, eE, nP int64
	var nQ, bd, nR, eF, eG, eH, eI, eJ, eK, eL, be, eM, eN, eO, eP, eQ int64
	var bf, eR, eS, eT, eU, eV, bg, eW, eX, eY, bh, eZ, e0, e1, bi, e2 int64
	var e3, e4, e5, e6, bj, nS, nT, nU, nV, nW, nX, e7, e8, nY, nZ, n0 int64
	var n1, bk, n2, e9, fa, fb, fc, fd, bl, fe, ff, fg, fh, fi, bm, fj int64
	var fk, fl, fm, fn, bn, fo, fp, fq, bo, fr, fs, ft, bp, fu, fv, fw int64
	var fx, fy, bq, n3, n4, n5, n6, n7, n8, n9, oa, ob, oc, od, oe, fz int64
	var of, og, oh, oi, oj, ok, ol, om, on, oo, op, oq, or, os, fA, ot int64
	var ou, ov, ow, ox, oy, oz, oA, oB, oC, oD, oE, oF, oG, br, bs, fB int64
	var fC, fD, fE, fF, fG, fH, fI, fJ, fK, bt, fL, fM, fN, fO, fP, bu int64
	var fQ, fR, fS, bv, fT, fU, fV, bw, fW, fX, fY, fZ, f0, bx, oH, oI int64
	var oJ, oK, oL, oM, oN, f1, oO, oP, f2, oQ, f3, oR, oS, oT, oU, oV int64
	var oW, oX, f4, oY, oZ, o0, o1, o2, o3, o4, o5, f5, o6, o7, o8, o9 int64
	var pa, pb, pc, f6, pd, pe, pf, pg, ph, f7, pi, pj, pk, pl, pm, pn int64
	var po, pp, pq, pr, f8, f9, ga, ps, pt, pu, gb, pv, pw, gc, gd, ge int64
	var gf, px, py, gg, gh, gi, gj, pz, pA, pB, pC, pD, pE, gk, gl, pF int64
	var pG, pH, pI, gm, gn, pJ, pK, pL, pM, pN, pO, pP, pQ, pR, pS, pT int64
	var pU, gp, gq, gr, gs, gt, gu, gv, aA, gw, pV, pW, gx, pX, pY, pZ int64
	var p0, p1, p2, p3, p4, p5, p6, p7, p8, p9, qa, by, bz, bA, bB, gy int64
	var gz, qb, qc, qd, qe, qf, qg, gA, qh, bC, bD, gB, gC, qi, qj, aB int64
	var bE, qk, ql, gD, gE, bF, bG, gF, gG, qm, qn, qo, qp, bH, qq, qr int64
	var qs, qt, qu, gH, qv, qw, qx, qy, bI, bJ, gI, gJ, gK, gL, gM, qz int64
	var qA, qB, qC, qD, qE, qF, qG, qH, qI, qJ, qK, qL, qM, qN, qO, qP int64
	var qQ, qR, qS, gN, i, gO, gP, qT, qU int64
	var bK, bL, e, qV, qW, gQ, gR, gS, qX, K, gT, bM, gU, qY, L, gV float64
	var bN, gW, qZ, N, gX, bO, gY, q0, bP, gZ, q1, q2, q3, g0, q4, g1 float64
	var g2, g3, g4, T, g5, bQ, g6, q5, Z, g7, q6, q7, bR, g8, j, q8 float64
	var q9, bS, ra, rb, rc, bT, g9, bU, ha, rd, re, hb, hc, U, hd, bV float64
	var he, aa, hf, hg, hh, rf, O, hi, bW, hj, rg, P, hk, bX, hl, hm float64
	var hn, ho, ab, hp, hq, hr, hs, l, n, q, r, s, t, u, v, w float64
	var x, y, z, rh, ri, rj, o, p, A, B, C, rk, ht, rl, hu, hv float64
	var hw, aC, rm, rn, ro, rp, rq, rr, rs, hx, hy, hz, hA, D, rt, ru float64
	var aD, hB, hC, bY, hD, rv, rw, rx, ry, rz, hE float64
	_ = ij
	hF = m.G0
	b = hF - 6128
	m.G0 = b
	if 33030144 <= uint32(b+4048) {
		goto A
	}
	hG = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(hG-(b+4048)) < 131073 {
		goto A
	}
	Fn1427(m, b+4048)
	a = m.M
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
A:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = d
	hI = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if hI == 0 {
		goto aN
	}
	dX = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = dX
	dY = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = dY
	kH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	kI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = dY
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = dX
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = kI
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = kH
	Fn1559(m, b+6112, b+2976, 148464, b+2960, 1472624, 1)
	a = m.M
	hJ = m.ExcPending
	if hJ != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	c = f + l1
c:
	Fn528(m, b+6112, l1)
	a = m.M
	hK = m.ExcPending
	if hK != 0 {
		goto a
	}
	bK = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[17])))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[18]))))
	bL = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[19])))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[20]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = base.I64_extend_i32_u(ad)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = base.I64_extend_i32_u(ac) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = bK
	if ad != 1 {
		goto aO
	}
	if ac&255 != 1 {
		goto c
	}
	if base.F64_ne(bL, bK) != 0 {
		goto c
	}
B:
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = 37
	e = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+4032)) = e
	dZ = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[25]))))
	qV = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[26])))
	*(*float64)(unsafe.Add(a, uint32(b)+4032)) = qV
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = dZ
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = dZ
	kN = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = kN
	Fn3806(m, b+4016, b+2912, 141760, 1472696)
	a = m.M
	hM = m.ExcPending
	if hM != 0 {
		goto a
	}
	kO = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = kO
	kP = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = kP
	kQ = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = kQ
	kR = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = kR
	Fn2475(m, b+6112, b+2896, b+2880)
	a = m.M
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	d0 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[25]))))
	qW = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[26])))
	*(*float64)(unsafe.Add(a, uint32(b)+4032)) = qW
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = d0
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = d0
	kS = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = kS
	Fn3806(m, b+6112, b+2864, 141688, 1472768)
	a = m.M
	hO = m.ExcPending
	if hO != 0 {
		goto a
	}
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = d2
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = d2
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = d1
	kT = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = kT
	kU = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = kU
	Fn2475(m, b+6112, b+2848, b+2832)
	a = m.M
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
	d3 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+4064)))
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = d3
	gQ = *(*float64)(unsafe.Add(a, uint32(c)+4056))
	*(*float64)(unsafe.Add(a, uint32(b)+4032)) = gQ
	d4 = 37
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = d4
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = d4
	*(*float64)(unsafe.Add(a, uint32(b)+4016)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+4000)) = e
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4080)))
	gR = *(*float64)(unsafe.Add(a, uint32(c)+4072))
	*(*float64)(unsafe.Add(a, uint32(b)+3984)) = gR
	d5 = 255
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = base.I64_extend_i32_u(bZ) & d5
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[27]))))
	gS = *(*float64)(unsafe.Add(a, uint32(c)+4088))
	*(*float64)(unsafe.Add(a, uint32(b)+3968)) = gS
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = base.I64_extend_i32_u(b0) & d5
	if d3 == 1 {
		K = gQ
		goto aP
	}
	kV = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = kV
	kW = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = kW
	Fn1523(m, b+6112, b+2816)
	a = m.M
	hQ = m.ExcPending
	if hQ != 0 {
		goto a
	}
	qX = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	K = qX
aP:
	if base.F64_lt(base.F64_abs(K), float64(9.223372036854776e+18)) == 0 {
		goto aQ
	}
	b2 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(K))
aR:
	if bZ&255 == 1 {
		L = gR
		goto aS
	}
	kX = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = kX
	kY = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = kY
	Fn1523(m, b+6096, b+2800)
	a = m.M
	hR = m.ExcPending
	if hR != 0 {
		goto a
	}
	qY = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	L = qY
aS:
	if base.F64_lt(base.F64_abs(L), float64(9.223372036854776e+18)) == 0 {
		goto aT
	}
	b4 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(L))
aU:
	if b0&255 == 1 {
		N = gS
		goto aV
	}
	kZ = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = kZ
	k0 = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = k0
	Fn1523(m, b+3712, b+2784)
	a = m.M
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	qZ = *(*float64)(unsafe.Add(a, uint32(b)+3712))
	N = qZ
aV:
	if base.F64_lt(base.F64_abs(N), float64(9.223372036854776e+18)) == 0 {
		goto aW
	}
	b6 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(N))
aX:
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[28]))))
	if hT != 1 {
		goto C
	}
	q0 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[29])))
	if base.F64_ne(q0, base.F64_convert_i32_s((b6|b4)&b2)) != 0 {
		goto C
	}
	k1 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = k1
	k2 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = k2
	Fn537(m, b+6112, l1, b+2768)
	a = m.M
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	bP = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[30])))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[31]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = base.I64_extend_i32_u(ae)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = bP
	gZ = *(*float64)(unsafe.Add(a, uint32(l14)))
	d6 = *(*int64)(unsafe.Add(a, uint32(l14)+8))
	if d6 != 1 {
		goto aY
	}
	if ae != 1 {
		goto d
	}
	if base.F64_ne(gZ, bP) != 0 {
		goto d
	}
D:
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+4032)) = e
	d7 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[32]))))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = d7
	q1 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[33])))
	*(*float64)(unsafe.Add(a, uint32(b)+4016)) = q1
	k7 = *(*int64)(unsafe.Add(a, uint32(l17)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = k7
	k8 = *(*int64)(unsafe.Add(a, uint32(l17)))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = k8
	k9 = *(*int64)(unsafe.Add(a, uint32(l18)))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = k9
	la = *(*int64)(unsafe.Add(a, uint32(l18)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = la
	lb = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = lb
	lc = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = lc
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = d7
	ld = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = ld
	Fn538(m, b+6112, l1, b+2720, b+2704, b+2688, b+2672)
	a = m.M
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
b:
	aD = *(*float64)(unsafe.Add(a, uint32(l5)))
	dT = base.I32_trunc_sat_f64_u(aD)
	aB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	aw = base.I32_wrap_i64(aB)
	if aw != 7 {
		goto aZ
	}
	if dT == 0 {
		goto a0
	}
aZ:
	hB = *(*float64)(unsafe.Add(a, uint32(l6)))
	bE = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if bE != 1 {
		goto E
	}
	if base.F64_ne(hB, float64(0)) != 0 {
		goto E
	}
	qk = *(*int64)(unsafe.Add(a, _consts[34]))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = qk
	ql = *(*int64)(unsafe.Add(a, _consts[35]))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ql
	Fn3806(m, b+4032, b+448, 84560, 1475360)
	a = m.M
	kv = m.ExcPending
	if kv != 0 {
		goto a
	}
	gD = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = gE
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = gE
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = gD
	Fn3806(m, b+6112, b+432, 84576, 1475432)
	a = m.M
	kw = m.ExcPending
	if kw != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = bG
	gF = 4686322242110357504
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = gF
	gG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = gG
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = gG
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = gF
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bF
	qm = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = qm
	qn = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = qn
	Fn2464(m, b+6112, b+416, b+400, b+384)
	a = m.M
	kx = m.ExcPending
	if kx != 0 {
		goto a
	}
E:
	qo = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = qo
	qp = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = qp
	Fn3806(m, b+6112, b+368, 91560, 1475504)
	a = m.M
	ky = m.ExcPending
	if ky != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = bH
	qq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = qq
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = aB
	hC = *(*float64)(unsafe.Add(a, uint32(b)+4032))
	if aB != 1 {
		goto a1
	}
	if bH != 1 {
		goto e
	}
	if base.F64_eq(aD, hC) != 0 {
		goto f
	}
e:
	bY = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[36])))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[37]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = base.I64_extend_i32_u(ax)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = bY
	hD = *(*float64)(unsafe.Add(a, uint32(l4)))
	gH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if gH != 1 {
		goto a2
	}
	ay = base.B2i32(ax == 1) & base.F64_eq(hD, bY)
F:
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+4032)) = base.F64_convert_i32_s(ay)
	if ay == 0 {
		goto G
	}
	*(*float64)(unsafe.Add(a, uint32(b)+4016)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+4000)) = e
	bI = 0
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[36]))) = bI
	bJ = 37
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = bJ
	dW = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[37]))) = uint8(dW)
	Fn3723(m, l1)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[38]))) = uint8(dW)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[39]))) = bI
	Fn3723(m, l1)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = bJ
	*(*float64)(unsafe.Add(a, uint32(b)+3984)) = e
	kB = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[40]))) = uint8(kB)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[41]))) = bI
G:
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[42]))) = uint8(aB)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[43]))) = aD
	if uint32(aw) < 3 {
		goto a3
	}
	Fn3723(m, l1)
	a = m.M
a3:
	rv = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(c)+2760)) = rv
	gI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+2768)) = uint8(gI)
	if uint32(base.I32_wrap_i64(gI)) < 3 {
		goto a4
	}
	Fn3723(m, l1)
	a = m.M
a4:
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[44]))) = uint8(bE)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[45]))) = hB
	if uint32(base.I32_wrap_i64(bE)) < 3 {
		goto a5
	}
	Fn3723(m, l1)
	a = m.M
a5:
	rw = *(*float64)(unsafe.Add(a, uint32(l8)))
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[46]))) = rw
	gJ = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[47]))) = uint8(gJ)
	if uint32(base.I32_wrap_i64(gJ)) < 3 {
		goto a6
	}
	Fn3723(m, l1)
	a = m.M
a6:
	rx = *(*float64)(unsafe.Add(a, uint32(l7)))
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[48]))) = rx
	gK = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[49]))) = uint8(gK)
	if uint32(base.I32_wrap_i64(gK)) < 3 {
		goto a7
	}
	Fn3723(m, l1)
	a = m.M
a7:
	ry = *(*float64)(unsafe.Add(a, uint32(l18)))
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[50]))) = ry
	gL = *(*int64)(unsafe.Add(a, uint32(l18)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[51]))) = uint8(gL)
	if uint32(base.I32_wrap_i64(gL)) < 3 {
		goto a8
	}
	Fn3723(m, l1)
	a = m.M
a8:
	rz = *(*float64)(unsafe.Add(a, uint32(l16)))
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[52]))) = rz
	gM = *(*int64)(unsafe.Add(a, uint32(l16)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[53]))) = uint8(gM)
	if uint32(base.I32_wrap_i64(gM)) < 3 {
		goto a9
	}
	Fn3723(m, l1)
	a = m.M
a9:
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+4032)) = e
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[54]))))
	hE = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[55])))
	*(*float64)(unsafe.Add(a, uint32(b)+4016)) = hE
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[56]))) = hE
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = base.I64_extend_i32_u(a8)
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[57]))) = uint8(a8)
	if uint32(a8) < 3 {
		goto ba
	}
	Fn3723(m, l1)
	a = m.M
ba:
	kC = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[58]))) = uint8(kC)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[59]))) = 0
	Fn3723(m, l1)
	a = m.M
	qz = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = qz
	qA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = qA
	qB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = qB
	qC = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = qC
	qD = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = qD
	qE = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = qE
	qF = *(*int64)(unsafe.Add(a, uint32(l10)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = qF
	qG = *(*int64)(unsafe.Add(a, uint32(l10)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = qG
	qH = *(*int64)(unsafe.Add(a, uint32(l11)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = qH
	qI = *(*int64)(unsafe.Add(a, uint32(l11)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = qI
	qJ = *(*int64)(unsafe.Add(a, uint32(l12)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = qJ
	qK = *(*int64)(unsafe.Add(a, uint32(l12)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = qK
	qL = *(*int64)(unsafe.Add(a, uint32(l15)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = qL
	qM = *(*int64)(unsafe.Add(a, uint32(l15)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = qM
	qN = *(*int64)(unsafe.Add(a, uint32(l16)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = qN
	qO = *(*int64)(unsafe.Add(a, uint32(l16)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = qO
	qP = *(*int64)(unsafe.Add(a, uint32(l18)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = qP
	qQ = *(*int64)(unsafe.Add(a, uint32(l18)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = qQ
	Fn666(m, b+6112, l1, b+208, b+192, b+176, b+160, b+144, b+128, b+112, b+96, b+80)
	a = m.M
	kD = m.ExcPending
	if kD != 0 {
		goto a
	}
a0:
	kE = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if kE == 0 {
		goto bb
	}
	qR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = qR
	qS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = qS
bc:
	m.G0 = b + 6128
	return
a:
	return
d:
	q2 = *(*float64)(unsafe.Add(a, uint32(l7)))
	aE = base.I32_trunc_sat_f64_u(q2)
	ea = int64(*(*uint32)(unsafe.Add(a, uint32(l7)+8)))
	if ea != 7 {
		goto bd
	}
	if aE == 0 {
		goto be
	}
bd:
	eb = int64(*(*uint32)(unsafe.Add(a, uint32(l5)+8)))
	if eb == 7 {
		goto bf
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = 4607182418800017408
bg:
	lg = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = lg
	lh = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = lh
	Fn3806(m, b+6112, b+2656, 147936, 1473416)
	a = m.M
	h0 = m.ExcPending
	if h0 != 0 {
		goto a
	}
	li = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = li
	ec = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = ec
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = 2
	q4 = *(*float64)(unsafe.Add(a, uint32(b)+4016))
	*(*float64)(unsafe.Add(a, uint32(b)+4032)) = base.F64_convert_i32_u(base.B2i32(base.I32_wrap_i64(ec) != 7) | base.B2i32(base.I32_trunc_sat_f64_u(q4) != 0))
bh:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = a9
	lj = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = lj
	if 1 < uint64(a9+-1) {
		goto bi
	}
	g1 = *(*float64)(unsafe.Add(a, uint32(b)+4032))
	g2 = float64(0)
	if base.F64_gt(g1, g2)|base.F64_lt(g1, g2) == 1 {
		goto H
	}
g:
	ba = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = ba
	lu = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = lu
	if 1 < uint64(ba+-1) {
		goto bj
	}
	g3 = *(*float64)(unsafe.Add(a, uint32(b)+4016))
	g4 = float64(0)
	if base.F64_gt(g3, g4)|base.F64_lt(g3, g4) == 1 {
		goto I
	}
h:
	lI = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(l13)+8)) = lI
	lJ = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(l13))) = lJ
	ed = 37
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = ed
	*(*float64)(unsafe.Add(a, uint32(b)+3984)) = e
	lK = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[32]))))
	*(*int64)(unsafe.Add(a, uint32(l9)+8)) = lK
	q5 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[33])))
	*(*float64)(unsafe.Add(a, uint32(l9))) = q5
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = ed
	*(*float64)(unsafe.Add(a, uint32(b)+3968)) = e
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3008)))
	Z = *(*float64)(unsafe.Add(a, uint32(c)+3000))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = Z
	bb = base.I64_extend_i32_u(aF) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = bb
	if 1 < uint32((aF+-1)&255) {
		goto bk
	}
	g7 = float64(0)
	if base.F64_gt(Z, g7)|base.F64_lt(Z, g7) == 1 {
		goto J
	}
	bR = Z
bl:
	g8 = float64(0)
	if base.F64_gt(bR, g8)|base.F64_lt(bR, g8) == 1 {
		goto K
	}
	goto b
C:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = h
	d8 = 4684583639348936704
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = d8
	d9 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = d9
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d9
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d8
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	Fn1509(m, b+3696, b+64, b+48, b+32, b+16)
	a = m.M
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
	le = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = le
	lf = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b))) = lf
	Fn3692(m, b)
	a = m.M
	hZ = m.ExcPending
	if hZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	Fn3694(m, 42, 85048)
	a = m.M
	hX = m.ExcPending
	if hX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	goto B
aO:
	if ad&127 != 67 {
		goto bn
	}
	if ac&127 == 67 {
		goto bo
	}
bn:
	if ad != ac&255 {
		goto c
	}
	if base.I32_trunc_sat_f64_u(bL) != base.I32_trunc_sat_f64_u(bK) {
		goto c
	}
	goto B
bo:
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = kJ
	kK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = kK
	kL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = kL
	kM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = kM
	hL = Fn3787(m, b+2944, b+2928)
	a = m.M
	if hL == 0 {
		goto c
	}
	goto bm
aQ:
	if 9218868437227405311 < base.I64_reinterpret_f64(K)&9223372036854775807 {
		b1 = 0
		goto bp
	}
	gT = float64(4.294967296e+09)
	bM = base.F64_copysign(base.F64_sub(K, base.F64_mul(base.F64_trunc(base.F64_mul(K, float64(2.3283064365386963e-10))), gT)), K)
	if base.F64_lt(bM, float64(0)) != 0 {
		goto bq
	}
	gU = bM
br:
	b1 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(gU))
bp:
	b2 = b1
	goto aR
bq:
	gU = base.F64_add(bM, gT)
	goto br
aT:
	if 9218868437227405311 < base.I64_reinterpret_f64(L)&9223372036854775807 {
		b3 = 0
		goto bs
	}
	gV = float64(4.294967296e+09)
	bN = base.F64_copysign(base.F64_sub(L, base.F64_mul(base.F64_trunc(base.F64_mul(L, float64(2.3283064365386963e-10))), gV)), L)
	if base.F64_lt(bN, float64(0)) != 0 {
		goto bt
	}
	gW = bN
bu:
	b3 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(gW))
bs:
	b4 = b3
	goto aU
bt:
	gW = base.F64_add(bN, gV)
	goto bu
aW:
	if 9218868437227405311 < base.I64_reinterpret_f64(N)&9223372036854775807 {
		b5 = 0
		goto bv
	}
	gX = float64(4.294967296e+09)
	bO = base.F64_copysign(base.F64_sub(N, base.F64_mul(base.F64_trunc(base.F64_mul(N, float64(2.3283064365386963e-10))), gX)), N)
	if base.F64_lt(bO, float64(0)) != 0 {
		goto bw
	}
	gY = bO
bx:
	b5 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(gY))
bv:
	b6 = b5
	goto aX
bw:
	gY = base.F64_add(bO, gX)
	goto bx
aY:
	b7 = base.I32_wrap_i64(d6)
	if b7&-129 != 67 {
		goto by
	}
	if ae&127 == 67 {
		goto bz
	}
by:
	if b7 != ae {
		goto d
	}
	if base.I32_trunc_sat_f64_u(gZ) == base.I32_trunc_sat_f64_u(bP) {
		goto D
	}
	goto d
bz:
	k3 = *(*int64)(unsafe.Add(a, uint32(l14)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = k3
	k4 = *(*int64)(unsafe.Add(a, uint32(l14)))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = k4
	k5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = k5
	k6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = k6
	hV = Fn3787(m, b+2752, b+2736)
	a = m.M
	if hV == 0 {
		goto d
	}
	goto D
L:
	f1 = 37
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = f1
	*(*float64)(unsafe.Add(a, uint32(b)+3920)) = e
	oO = *(*int64)(unsafe.Add(a, uint32(l18)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = oO
	oP = *(*int64)(unsafe.Add(a, uint32(l18)))
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = oP
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2992)))
	ht = *(*float64)(unsafe.Add(a, uint32(c)+2984))
	*(*float64)(unsafe.Add(a, uint32(b)+3904)) = ht
	*(*float64)(unsafe.Add(a, uint32(b)+3888)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = f1
	f2 = 255
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = base.I64_extend_i32_u(dE) & f2
	oQ = *(*int64)(unsafe.Add(a, uint32(l17)+8))
	rl = *(*float64)(unsafe.Add(a, uint32(l17)))
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3136)))
	hu = *(*float64)(unsafe.Add(a, uint32(c)+3128))
	*(*float64)(unsafe.Add(a, uint32(b)+3872)) = hu
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = base.I64_extend_i32_u(dF) & f2
	f3 = *(*int64)(unsafe.Add(a, uint32(l13)+8))
	if 1 < uint64(f3+-1) {
		goto bA
	}
	hv = *(*float64)(unsafe.Add(a, uint32(l13)))
	hw = float64(0)
	if base.F64_gt(hv, hw)|base.F64_lt(hv, hw) != 1 {
		goto i
	}
	aC = float64(205880)
M:
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = 195
	*(*float64)(unsafe.Add(a, uint32(b)+3856)) = aC
	oT = *(*int64)(unsafe.Add(a, uint32(l14)))
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = oT
	oU = *(*int64)(unsafe.Add(a, uint32(l14)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = oU
	dG = 5
	Fn1511(m, b+6112, dG)
	a = m.M
	oV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = oV
	oW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = oW
	rm = *(*float64)(unsafe.Add(a, uint32(b)+3824))
	g = f + base.I32_trunc_sat_f64_u(rm)
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = ht
	dH = 195
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(dH)
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4684587487639633920
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = hu
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(dE)
	*(*float64)(unsafe.Add(a, uint32(g)+48)) = aC
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(dF)
	*(*uint8)(unsafe.Add(a, uint32(g)+19)) = uint8(dH)
	rn = *(*float64)(unsafe.Add(a, uint32(b)+3840))
	*(*float64)(unsafe.Add(a, uint32(g)+56)) = rn
	oX = *(*int64)(unsafe.Add(a, uint32(b)+3848))
	*(*uint8)(unsafe.Add(a, uint32(g)+20)) = uint8(oX)
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(dG)
	dI = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[60])))
	if dI != 0 {
		goto bB
	}
	jX = Fn3774(m, 205936)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3472)) = base.F64_convert_i32_u(jX)
	f4 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = f4
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = f4
	oY = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = oY
	oZ = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = oZ
	o0 = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = o0
	Fn2020(m, b+6112, b+2384, 1080224, b+2368)
	a = m.M
	jY = m.ExcPending
	if jY != 0 {
		goto a
	}
bC:
	o1 = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = o1
	o2 = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = o2
	Fn1511(m, b+6112, 2)
	a = m.M
	o3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = o3
	o4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = o4
	ro = *(*float64)(unsafe.Add(a, uint32(b)+3792))
	at = f + base.I32_trunc_sat_f64_u(ro)
	o5 = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*uint8)(unsafe.Add(a, uint32(at)+16)) = uint8(o5)
	rp = *(*float64)(unsafe.Add(a, uint32(b)+3808))
	*(*float64)(unsafe.Add(a, uint32(at)+24)) = rp
	jZ = 1
	*(*uint16)(unsafe.Add(a, uint32(at))) = uint16(jZ)
	dJ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[61])))
	if dJ != 0 {
		goto bD
	}
	j0 = Fn3774(m, 205992)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3456)) = base.F64_convert_i32_u(j0)
	f5 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = f5
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = f5
	o6 = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = o6
	o7 = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = o7
	o8 = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = o8
	Fn2020(m, b+6112, b+2352, 1080296, b+2336)
	a = m.M
	j1 = m.ExcPending
	if j1 != 0 {
		goto a
	}
bE:
	o9 = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = o9
	pa = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = pa
	dK = 3
	Fn1511(m, b+3760, dK)
	a = m.M
	rq = *(*float64)(unsafe.Add(a, uint32(b)+3760))
	F = f + base.I32_trunc_sat_f64_u(rq)
	*(*uint8)(unsafe.Add(a, uint32(F)+16)) = uint8(oQ)
	*(*float64)(unsafe.Add(a, uint32(F)+24)) = rl
	rr = *(*float64)(unsafe.Add(a, uint32(b)+3952))
	*(*float64)(unsafe.Add(a, uint32(F)+32)) = rr
	pb = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*uint8)(unsafe.Add(a, uint32(F)+17)) = uint8(pb)
	pc = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*uint8)(unsafe.Add(a, uint32(F)+18)) = uint8(pc)
	rs = *(*float64)(unsafe.Add(a, uint32(b)+3776))
	*(*float64)(unsafe.Add(a, uint32(F)+40)) = rs
	*(*uint16)(unsafe.Add(a, uint32(F))) = uint16(dK)
	dL = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[62])))
	if dL != 0 {
		goto bF
	}
	j2 = Fn3774(m, 206016)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3440)) = base.F64_convert_i32_u(j2)
	f6 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = f6
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = f6
	pd = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = pd
	pe = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = pe
	pf = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = pf
	Fn2020(m, b+6112, b+2320, 1080368, b+2304)
	a = m.M
	j3 = m.ExcPending
	if j3 != 0 {
		goto a
	}
bG:
	pg = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(l17)+8)) = pg
	ph = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(l17))) = ph
	f7 = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	if 1 < uint64(f7+-1) {
		goto bH
	}
	hx = *(*float64)(unsafe.Add(a, uint32(l9)))
	hy = float64(0)
	if base.F64_gt(hx, hy)|base.F64_lt(hx, hy) == 1 {
		goto N
	}
O:
	p9 = *(*int64)(unsafe.Add(a, _consts[35]))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = p9
	qa = *(*int64)(unsafe.Add(a, _consts[34]))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = qa
	Fn3806(m, b+6112, b+1824, 92344, 1474496)
	a = m.M
	kp = m.ExcPending
	if kp != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = by
	Fn3806(m, b+6112, b+1808, 140752, 1474568)
	a = m.M
	kq = m.ExcPending
	if kq != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = bA
	gy = 4686320043087101952
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = gy
	gz = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = gz
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = gz
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = gy
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = bA
	qb = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = qb
	qc = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = qc
	qd = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = qd
	qe = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = qe
	Fn2469(m, b+6112, b+1792, b+1776, b+1760, b+1744)
	a = m.M
	kr = m.ExcPending
	if kr != 0 {
		goto a
	}
bI:
	qf = *(*int64)(unsafe.Add(a, _consts[35]))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = qf
	qg = *(*int64)(unsafe.Add(a, _consts[34]))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = qg
	Fn3806(m, b+6112, b+1728, 92344, 1474640)
	a = m.M
	ks = m.ExcPending
	if ks != 0 {
		goto a
	}
	ru = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*float64)(unsafe.Add(a, uint32(b)+3952)) = ru
	gA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = gA
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = gA
	qh = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = qh
	Fn3806(m, b+6112, b+1712, 159408, 1474712)
	a = m.M
	kt = m.ExcPending
	if kt != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = bD
	gB = 4686320043087101952
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = gB
	gC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = gC
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = gC
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = gB
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = bC
	qi = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = qi
	qj = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = qj
	Fn2464(m, b+6112, b+1696, b+1680, b+1664)
	a = m.M
	ku = m.ExcPending
	if ku != 0 {
		goto a
	}
	goto b
be:
	et = 37
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = et
	*(*float64)(unsafe.Add(a, uint32(b)+4032)) = e
	nj = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[32]))))
	*(*int64)(unsafe.Add(a, uint32(l9)+8)) = nj
	rc = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[33])))
	*(*float64)(unsafe.Add(a, uint32(l9))) = rc
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = et
	*(*float64)(unsafe.Add(a, uint32(b)+4016)) = e
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3008)))
	bT = *(*float64)(unsafe.Add(a, uint32(c)+3000))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = base.I64_extend_i32_u(aM) & 255
	cw = 1
	if uint32(cw) < uint32((aM+-1)&255) {
		goto bJ
	}
	g9 = float64(0)
	aN = base.F64_gt(bT, g9) | base.F64_lt(bT, g9) ^ 1
P:
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = 2
	bU = base.F64_convert_i32_u(aN)
	*(*float64)(unsafe.Add(a, uint32(b)+4000)) = bU
	ha = float64(0)
	if base.F64_gt(bU, ha)|base.F64_lt(bU, ha) != 0 {
		goto bK
	}
	nm = *(*int64)(unsafe.Add(a, uint32(l18)+8))
	if nm != 1 {
		goto Q
	}
	nn = *(*int64)(unsafe.Add(a, uint32(l17)+8))
	if nn != 1 {
		goto Q
	}
	rd = *(*float64)(unsafe.Add(a, uint32(l18)))
	re = *(*float64)(unsafe.Add(a, uint32(l17)))
	cx = base.F64_le(rd, re)
bL:
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+4000)) = base.F64_convert_i32_u(cx)
bK:
	bc = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = bc
	ns = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = ns
	if 1 < uint64(bc+-1) {
		goto bM
	}
	hb = *(*float64)(unsafe.Add(a, uint32(b)+4000))
	hc = float64(0)
	if base.F64_gt(hb, hc)|base.F64_lt(hb, hc) != 1 {
		goto j
	}
	goto b
bf:
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = 2
	q3 = *(*float64)(unsafe.Add(a, uint32(l5)))
	b8 = base.I32_trunc_sat_f64_u(q3)
	if b8 != 0 {
		goto bN
	}
	g0 = float64(0)
bO:
	*(*float64)(unsafe.Add(a, uint32(b)+4032)) = g0
	if b8 == 0 {
		goto bh
	}
	goto bg
bN:
	g0 = float64(1)
	goto bO
H:
	lm = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = lm
	ln = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = ln
	Fn3806(m, b+4000, b+2624, 147936, 1473488)
	a = m.M
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	lo = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = lo
	lp = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = lp
	Fn3806(m, b+3984, b+2608, 149152, 1473560)
	a = m.M
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
	lq = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = lq
	lr = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = lr
	Fn3806(m, b+3968, b+2592, 155504, 1473632)
	a = m.M
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	ls = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = ls
	lt = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = lt
	goto g
bi:
	if a9 == 0 {
		goto g
	}
	lk = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = lk
	ll = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = ll
	h1 = Fn3680(m, b+2640)
	a = m.M
	if h1 == 0 {
		goto g
	}
	goto H
I:
	if eb != 9 {
		goto bP
	}
	lx = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = lx
	ly = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = ly
	Fn1996(m, b+6112, b+2544)
	a = m.M
	h6 = m.ExcPending
	if h6 != 0 {
		goto a
	}
	lz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = lz
	lA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = lA
bQ:
	lF = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	if lF == 1 {
		b9 = b + 3984
		goto bR
	}
	lG = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = lG
	lH = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = lH
	Fn1523(m, b+6112, b+2528)
	a = m.M
	h8 = m.ExcPending
	if h8 != 0 {
		goto a
	}
	b9 = b + 6112
bR:
	T = *(*float64)(unsafe.Add(a, uint32(b9)))
	if base.F64_lt(base.F64_abs(T), float64(9.223372036854776e+18)) == 0 {
		goto bS
	}
	cb = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(T))
bT:
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+4000)) = base.F64_convert_i32_u(int32(uint32(cb)>>8) & 1)
	goto h
bj:
	if ba == 0 {
		goto h
	}
	lv = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = lv
	lw = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = lw
	h5 = Fn3680(m, b+2576)
	a = m.M
	if h5 == 0 {
		goto h
	}
	goto I
bP:
	lB = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = lB
	lC = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = lC
	Fn3806(m, b+6112, b+2560, 48512, 1473704)
	a = m.M
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
	lD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = lD
	lE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = lE
	goto bQ
bS:
	if 9218868437227405311 < base.I64_reinterpret_f64(T)&9223372036854775807 {
		ca = 0
		goto bU
	}
	g5 = float64(4.294967296e+09)
	bQ = base.F64_copysign(base.F64_sub(T, base.F64_mul(base.F64_trunc(base.F64_mul(T, float64(2.3283064365386963e-10))), g5)), T)
	if base.F64_lt(bQ, float64(0)) != 0 {
		goto bV
	}
	g6 = bQ
bW:
	ca = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g6))
bU:
	cb = ca
	goto bT
bV:
	g6 = base.F64_add(bQ, g5)
	goto bW
K:
	cd = int32(*(*uint8)(unsafe.Add(a, _consts[63])))
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(cd<<1)+uint32(_consts[64]))))
	aG = cd * 12
	af = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[65])))
	id = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[66])))
	if uint32(id) <= uint32(af) {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[65]))) = af + ce
	ie = *(*int32)(unsafe.Add(a, _consts[67]))
	ig = 72
	*(*uint8)(unsafe.Add(a, uint32(ie+int32(uint32(af)>>4)))) = uint8(ig)
	V = af
bY:
	ii = 0
	cf = *(*int32)(unsafe.Add(a, _consts[0]))
	ag = cf + V
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = ii
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = 4
	cg = V + 16
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = cg
	*(*int32)(unsafe.Add(a, uint32(ag))) = 0
	base.MemoryFill(m, cf+cg, int32(0), int32(32))
	*(*int64)(unsafe.Add(a, uint32(l14)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l14))) = base.F64_convert_i32_u(V)
	*(*int32)(unsafe.Add(a, uint32(f+V))) = 0
	ah = f + aE
	E = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	ai = base.I32_wrap_i64(ea)
	ij = base.B2i32(ai != 72)
	j = float64(0)
R:
	if ai != 72 {
		goto bZ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = 1
	ik = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*float64)(unsafe.Add(a, uint32(b)+3952)) = base.F64_convert_i32_u(ik)
b0:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = j
	ee = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = ee
	lW = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	if lW != ee {
		goto b1
	}
	q8 = *(*float64)(unsafe.Add(a, uint32(b)+3952))
	if base.F64_lt(j, q8) != 0 {
		goto S
	}
	goto L
b2:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = bb
	lT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = lT
	ic = Fn3680(m, b+2496)
	a = m.M
	if ic == 0 {
		goto b
	}
	goto K
J:
	lN = *(*int64)(unsafe.Add(a, uint32(l18)+8))
	if lN != 1 {
		goto T
	}
	lO = *(*int64)(unsafe.Add(a, uint32(l17)+8))
	if lO != 1 {
		goto T
	}
	q6 = *(*float64)(unsafe.Add(a, uint32(l18)))
	q7 = *(*float64)(unsafe.Add(a, uint32(l17)))
	cc = base.F64_le(q6, q7)
b3:
	bR = base.F64_convert_i32_u(cc ^ 1)
	goto bl
bk:
	if aF&255 == 0 {
		goto b
	}
	lL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = lL
	lM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = lM
	h9 = Fn3680(m, b+2512)
	a = m.M
	if h9 == 0 {
		goto b2
	}
	goto J
T:
	lP = *(*int64)(unsafe.Add(a, uint32(l18)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = lP
	lQ = *(*int64)(unsafe.Add(a, uint32(l18)))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = lQ
	lR = *(*int64)(unsafe.Add(a, uint32(l17)))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = lR
	lS = *(*int64)(unsafe.Add(a, uint32(l17)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = lS
	ia = Fn3800(m, b+2480, b+2464)
	a = m.M
	ib = m.ExcPending
	if ib != 0 {
		goto a
	}
	cc = base.B2i32(ia < 1)
	goto b3
bX:
	ih = Fn3696(m, ce, 72)
	a = m.M
	V = ih
	goto bY
b4:
	Fn3694(m, 42, 87936)
	a = m.M
	iW = m.ExcPending
	if iW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bZ:
	lU = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = lU
	lV = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = lV
	Fn2465(m, b+3952, b+2448)
	a = m.M
	il = m.ExcPending
	if il != 0 {
		goto a
	}
	goto b0
S:
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3920)) = j
	if ai != 72 {
		goto b5
	}
	if base.F64_gt(j, float64(-1)) == 0 {
		goto U
	}
	if base.F64_lt(j, float64(4.294967296e+09)) == 0 {
		goto U
	}
	I = base.I32_trunc_sat_f64_u(j)
b6:
	if 2147483646 < uint32(I) {
		goto V
	}
	if base.F64_ne(j, base.F64_convert_i32_u(I)) != 0 {
		goto V
	}
	io = *(*int32)(unsafe.Add(a, uint32(ah)))
	if uint32(io) <= uint32(I) {
		goto k
	}
	ip = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	if uint32(ip) <= uint32(I) {
		goto k
	}
	iq = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	J = *(*int64)(unsafe.Add(a, uint32(f+iq+I<<3)))
	if J == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(J) {
		goto b7
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = J
l:
	eg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = eg
	mr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = mr
	if base.I32_wrap_i64(eg) != 0 {
		goto b8
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3616)) = base.F64_convert_i32_u(aE)
	eh = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = eh
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = eh
	ms = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = ms
	Fn2157(m, b+3888, b+1552, I)
	a = m.M
	iu = m.ExcPending
	if iu != 0 {
		goto a
	}
b8:
	mt = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = mt
	mu = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = mu
m:
	mv = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = mv
	mw = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = mw
	Fn3806(m, b+6112, b+1536, 3152, 1473776)
	a = m.M
	iv = m.ExcPending
	if iv != 0 {
		goto a
	}
	ei = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = ej
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = ej
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = ei
	az = *(*int64)(unsafe.Add(a, uint32(l14)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = az
	mx = *(*int64)(unsafe.Add(a, uint32(l14)))
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = mx
	if az == 0 {
		goto W
	}
	q9 = *(*float64)(unsafe.Add(a, uint32(b)+3920))
	ci = base.I32_trunc_sat_f64_u(q9)
	if az != 7 {
		goto b9
	}
	if ci == 0 {
		goto W
	}
b9:
	iw = 2
	cj = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(cj<<1)+uint32(_consts[64]))))
	aH = cj * 12
	aj = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[65])))
	ix = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[66])))
	if uint32(ix) <= uint32(aj) {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[65]))) = aj + ck
	iy = *(*int32)(unsafe.Add(a, _consts[67]))
	iz = 72
	*(*uint8)(unsafe.Add(a, uint32(iy+int32(uint32(aj)>>4)))) = uint8(iz)
	Q = aj
cb:
	cl = 0
	iB = *(*int32)(unsafe.Add(a, _consts[0]))
	ak = iB + Q
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = cl
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = iw
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = Q + 16
	*(*int32)(unsafe.Add(a, uint32(ak))) = cl
	cm = f + Q
	*(*int32)(unsafe.Add(a, uint32(cm))) = 1
	*(*int64)(unsafe.Add(a, uint32(cm)+16)) = -536561674148832
	ek = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	aI = base.I32_wrap_i64(ek)
	if aI != 33 {
		goto cc
	}
	my = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = my
	mz = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = mz
	Fn1896(m, b+3600, b+1520)
	a = m.M
	mA = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = mA
	mB = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = mB
	iC = Fn3786(m, b+1504, 26712, 6)
	a = m.M
	bS = base.F64_convert_i32_s(iC)
cd:
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+3904)) = bS
	if base.F64_eq(bS, float64(0)) != 0 {
		goto n
	}
	if ek&4294967295 != 7 {
		goto ce
	}
	ra = *(*float64)(unsafe.Add(a, uint32(b)+3936))
	if base.I32_trunc_sat_f64_u(ra) == 0 {
		goto n
	}
ce:
	mC = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = mC
	mD = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = mD
	Fn3806(m, b+6112, b+1488, 392, 1473848)
	a = m.M
	iD = m.ExcPending
	if iD != 0 {
		goto a
	}
	el = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = el
	mE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = mE
	if el&4294967167 != 67 {
		goto n
	}
	mF = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = mF
	mG = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = mG
	Fn3806(m, b+3872, b+1472, 392, 1473920)
	a = m.M
	iE = m.ExcPending
	if iE != 0 {
		goto a
	}
	cn = 72
	co = int32(*(*uint16)(unsafe.Add(a, uint32(E<<1)+uint32(_consts[64]))))
	aJ = E * 12
	al = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[65])))
	iF = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[66])))
	if uint32(iF) <= uint32(al) {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[65]))) = al + co
	iG = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*uint8)(unsafe.Add(a, uint32(iG+int32(uint32(al)>>4)))) = uint8(cn)
	W = al
cg:
	am = f + W
	*(*int64)(unsafe.Add(a, uint32(am)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = W + 16
	cp = 0
	*(*int32)(unsafe.Add(a, uint32(am))) = cp
	mH = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = mH
	mI = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = mI
	Fn3768(m, W, cp, b+1456)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am))) = 1
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = G
	*(*float64)(unsafe.Add(a, uint32(b)+3552)) = base.F64_convert_i32_u(W)
	em = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = em
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = G
	mJ = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = mJ
	mK = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = mK
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = em
	mL = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = mL
	Fn1657(m, b+6112, b+1440, b+1424, b+1408, b+1392)
	a = m.M
	iI = m.ExcPending
	if iI != 0 {
		goto a
	}
	mM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = mM
	mN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = mN
ch:
	mV = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = mV
	mW = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = mW
	Fn3771(m, Q, 1, b+1296)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+3872)) = base.F64_convert_i32_u(Q)
	if base.I32_wrap_i64(az) != 72 {
		goto ci
	}
	iN = *(*int32)(unsafe.Add(a, uint32(f+ci)+12))
	if iN == 0 {
		goto cj
	}
	mX = *(*int64)(unsafe.Add(a, uint32(l14)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = mX
	mY = *(*int64)(unsafe.Add(a, uint32(l14)))
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = mY
	mZ = *(*int64)(unsafe.Add(a, uint32(l14)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = mZ
	m0 = *(*int64)(unsafe.Add(a, uint32(l14)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = m0
	Fn3806(m, b+3824, b+1216, 88560, 1473992)
	a = m.M
	iO = m.ExcPending
	if iO != 0 {
		goto a
	}
	eo = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = ep
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = ep
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = eo
	m1 = *(*int64)(unsafe.Add(a, uint32(l14)+8))
	m2 = *(*int64)(unsafe.Add(a, uint32(l14)))
	m3 = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = m3
	m4 = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = m4
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = m2
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = m1
	Fn2464(m, b+6112, b+1200, b+1184, b+1168)
	a = m.M
	iP = m.ExcPending
	if iP != 0 {
		goto a
	}
ck:
	rb = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	na = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = na
	*(*float64)(unsafe.Add(a, uint32(b)+3856)) = rb
	j = base.F64_add(j, float64(1))
	goto R
b1:
	lX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = lX
	lY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = lY
	lZ = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = lZ
	ma = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = ma
	im = Fn3800(m, b+2432, b+2416)
	a = m.M
	in = m.ExcPending
	if in != 0 {
		goto a
	}
	if im != -1 {
		goto L
	}
	goto S
k:
	ef = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = ef
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ef
	goto l
b5:
	if ai&-129 != 67 {
		goto cl
	}
	mf = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = mf
	mg = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = mg
	mh = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = mh
	mi = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = mi
	Fn1679(m, b+6112, b+1616, b+1600)
	a = m.M
	is = m.ExcPending
	if is != 0 {
		goto a
	}
	mj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = mj
	mk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = mk
	goto m
U:
	if base.F64_gt(j, float64(0)) != 0 {
		goto cm
	}
	ch = 0
cn:
	I = ch
	goto b6
cm:
	ch = -1
	goto cn
V:
	mb = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = mb
	mc = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = mc
	md = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = md
	me = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = me
	Fn2471(m, b+3904, b+1584, b+1568)
	a = m.M
	ir = m.ExcPending
	if ir != 0 {
		goto a
	}
	goto m
b7:
	if J&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(J)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = int64(uint64(J)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = base.F64_convert_i32_u(base.I32_wrap_i64(J))
	goto l
cl:
	ml = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = ml
	mm = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = mm
	mn = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = mn
	mo = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = mo
	Fn2471(m, b+6112, b+1648, b+1632)
	a = m.M
	it = m.ExcPending
	if it != 0 {
		goto a
	}
	mp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = mp
	mq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = mq
	goto m
W:
	goto b4
ca:
	iA = Fn3696(m, ck, 72)
	a = m.M
	Q = iA
	goto cb
cc:
	bS = base.F64_convert_i32_u(base.B2i32(2 < uint32(aI&-5)) & base.B2i32(aI&-129 != 67))
	goto cd
n:
	cq = 72
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(E<<1)+uint32(_consts[64]))))
	aK = E * 12
	an = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[65])))
	iJ = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[66])))
	if uint32(iJ) <= uint32(an) {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[65]))) = an + cr
	iK = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*uint8)(unsafe.Add(a, uint32(iK+int32(uint32(an)>>4)))) = uint8(cq)
	X = an
cp:
	ao = f + X
	*(*int64)(unsafe.Add(a, uint32(ao)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = X + 16
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(ao))) = cs
	mO = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = mO
	mP = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = mP
	Fn3768(m, X, cs, b+1376)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao))) = 1
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = H
	*(*float64)(unsafe.Add(a, uint32(b)+3504)) = base.F64_convert_i32_u(X)
	en = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = en
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = H
	mQ = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = mQ
	mR = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = mR
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = en
	mS = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = mS
	Fn1657(m, b+6112, b+1360, b+1344, b+1328, b+1312)
	a = m.M
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
	mT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = mT
	mU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = mU
	goto ch
cf:
	iH = Fn3696(m, co, cn)
	a = m.M
	W = iH
	goto cg
co:
	iL = Fn3696(m, cr, cq)
	a = m.M
	X = iL
	goto cp
ci:
	nb = *(*int64)(unsafe.Add(a, uint32(l14)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = nb
	nc = *(*int64)(unsafe.Add(a, uint32(l14)))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = nc
	nd = *(*int64)(unsafe.Add(a, uint32(l14)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = nd
	ne = *(*int64)(unsafe.Add(a, uint32(l14)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = ne
	Fn3806(m, b+3792, b+1280, 88560, 1693232)
	a = m.M
	iU = m.ExcPending
	if iU != 0 {
		goto a
	}
	er = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = es
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = er
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = es
	nf = *(*int64)(unsafe.Add(a, uint32(l14)+8))
	ng = *(*int64)(unsafe.Add(a, uint32(l14)))
	nh = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = nh
	ni = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = ni
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = ng
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = nf
	Fn2464(m, b+3856, b+1264, b+1248, b+1232)
	a = m.M
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
	j = base.F64_add(j, float64(1))
	goto R
cj:
	ct = 72
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(E<<1)+uint32(_consts[64]))))
	aL = E * 12
	ap = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[65])))
	iQ = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[66])))
	if uint32(iQ) <= uint32(ap) {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[65]))) = ap + cu
	iR = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*uint8)(unsafe.Add(a, uint32(iR+int32(uint32(ap)>>4)))) = uint8(ct)
	Y = ap
cr:
	aq = f + Y
	*(*int64)(unsafe.Add(a, uint32(aq)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = Y + 16
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(aq))) = cv
	m5 = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = m5
	m6 = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = m6
	Fn3768(m, Y, cv, b+1152)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq))) = 1
	eq = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = eq
	*(*float64)(unsafe.Add(a, uint32(b)+3488)) = base.F64_convert_i32_u(Y)
	m7 = *(*int64)(unsafe.Add(a, uint32(l14)+8))
	m8 = *(*int64)(unsafe.Add(a, uint32(l14)))
	m9 = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = m9
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = eq
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = m8
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = m7
	Fn1774(m, b+6112, b+1136, b+1120)
	a = m.M
	iT = m.ExcPending
	if iT != 0 {
		goto a
	}
	goto ck
cq:
	iS = Fn3696(m, cu, ct)
	a = m.M
	Y = iS
	goto cr
bJ:
	if aM&255 == 0 {
		aN = cw
		goto P
	}
	nk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = nk
	nl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = nl
	iX = Fn3680(m, b+1104)
	a = m.M
	aN = base.B2i32(iX == 0)
	goto P
Q:
	no = *(*int64)(unsafe.Add(a, uint32(l18)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = no
	np = *(*int64)(unsafe.Add(a, uint32(l18)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = np
	nq = *(*int64)(unsafe.Add(a, uint32(l17)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = nq
	nr = *(*int64)(unsafe.Add(a, uint32(l17)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = nr
	iY = Fn3800(m, b+1088, b+1072)
	a = m.M
	iZ = m.ExcPending
	if iZ != 0 {
		goto a
	}
	cx = base.B2i32(iY < 1)
	goto bL
j:
	S = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if S == 1 {
		cy = l6
		goto cs
	}
	nv = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = nv
	nw = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = nw
	Fn1523(m, b+6112, b+1040)
	a = m.M
	i1 = m.ExcPending
	if i1 != 0 {
		goto a
	}
	cy = b + 6112
cs:
	U = *(*float64)(unsafe.Add(a, uint32(cy)))
	if base.F64_lt(base.F64_abs(U), float64(9.223372036854776e+18)) == 0 {
		goto ct
	}
	cA = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(U))
cu:
	aa = *(*float64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(l13)+8)) = 195
	hf = float64(155632)
	if base.F64_ne(aa, base.F64_convert_i32_u(cA&738197653)) != 0 {
		goto cv
	}
	hg = float64(158920)
cw:
	if S != 1 {
		goto cx
	}
	hh = hg
cy:
	*(*float64)(unsafe.Add(a, uint32(b)+3968)) = hh
	nx = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(l13))) = nx
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = 195
	if S == 1 {
		O = aa
		goto cz
	}
	ny = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ny
	nz = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = nz
	Fn1523(m, b+6112, b+1024)
	a = m.M
	i2 = m.ExcPending
	if i2 != 0 {
		goto a
	}
	rf = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	O = rf
cz:
	if base.F64_lt(base.F64_abs(O), float64(9.223372036854776e+18)) == 0 {
		goto cA
	}
	cC = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(O))
cB:
	if S != 1 {
		goto cC
	}
	if base.F64_eq(aa, base.F64_convert_i32_u(cC&536870912)) != 0 {
		ab = float64(206072)
		goto cD
	}
cC:
	if S == 1 {
		P = aa
		goto cE
	}
	nA = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = nA
	nB = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = nB
	Fn1523(m, b+6112, b+1008)
	a = m.M
	i3 = m.ExcPending
	if i3 != 0 {
		goto a
	}
	rg = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	P = rg
cE:
	if base.F64_lt(base.F64_abs(P), float64(9.223372036854776e+18)) == 0 {
		goto cF
	}
	cE = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(P))
cG:
	hm = float64(206104)
	if base.F64_ne(aa, base.F64_convert_i32_u(cE&201326741)) != 0 {
		goto cH
	}
	hn = float64(206088)
cI:
	if S != 1 {
		goto cJ
	}
	ho = hn
cK:
	ab = ho
cD:
	*(*int64)(unsafe.Add(a, uint32(l14)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l14))) = ab
	eu = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	if 1 < uint64(eu+-1) {
		goto cL
	}
	hp = *(*float64)(unsafe.Add(a, uint32(l9)))
	hq = float64(0)
	if base.F64_gt(hp, hq)|base.F64_lt(hp, hq) == 1 {
		goto X
	}
Y:
	oF = *(*int64)(unsafe.Add(a, _consts[35]))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = oF
	oG = *(*int64)(unsafe.Add(a, _consts[34]))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = oG
	Fn3806(m, b+6112, b+528, 84560, 1475216)
	a = m.M
	jJ = m.ExcPending
	if jJ != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = br
	Fn3806(m, b+6112, b+512, 135360, 1475288)
	a = m.M
	jK = m.ExcPending
	if jK != 0 {
		goto a
	}
	fB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = fC
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3872)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = fB
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = fC
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2992)))
	o = *(*float64)(unsafe.Add(a, uint32(c)+2984))
	*(*float64)(unsafe.Add(a, uint32(b)+3856)) = o
	fD = base.I64_extend_i32_u(dn)
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = fD
	do = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3136)))
	p = *(*float64)(unsafe.Add(a, uint32(c)+3128))
	*(*float64)(unsafe.Add(a, uint32(b)+3840)) = p
	fE = base.I64_extend_i32_u(do)
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = fE
	fF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = fF
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = fF
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(ab)) | -536561674354688
	A = *(*float64)(unsafe.Add(a, uint32(l17)))
	fG = *(*int64)(unsafe.Add(a, uint32(l17)+8))
	fH = fG + -1
	if 3 < uint64(fH) {
		goto o
	}
	switch base.I32_wrap_i64(fH) {
	default:
	case 1, 2:
		goto o
	case 3:
		goto cM
	}
	fI = base.I64_reinterpret_f64(A)
	if 18444492273895866367 < uint64(fI) {
		goto cN
	}
	fJ = fI
cO:
	bt = fJ
Z:
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = bt
	B = *(*float64)(unsafe.Add(a, uint32(l18)))
	fL = *(*int64)(unsafe.Add(a, uint32(l18)+8))
	fM = fL + -1
	if 3 < uint64(fM) {
		goto p
	}
	switch base.I32_wrap_i64(fM) {
	default:
	case 1, 2:
		goto p
	case 3:
		goto cP
	}
	fN = base.I64_reinterpret_f64(B)
	if 18444492273895866367 < uint64(fN) {
		goto cQ
	}
	fO = fN
cR:
	bu = fO
aa:
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = bu
	switch dn + -1 {
	case 0:
		goto cS
	default:
	case 3:
		goto cT
	}
cU:
	bv = fD<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(o)) | -2251799813685248
ab:
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = bv
	switch do + -1 {
	case 0:
		goto cV
	default:
	case 3:
		goto cW
	}
cX:
	bw = fE<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(p)) | -2251799813685248
ac:
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = bw
	C = *(*float64)(unsafe.Add(a, uint32(l13)))
	fW = *(*int64)(unsafe.Add(a, uint32(l13)+8))
	fX = fW + -1
	if 3 < uint64(fX) {
		goto q
	}
	switch base.I32_wrap_i64(fX) {
	default:
	case 1, 2:
		goto q
	case 3:
		goto cY
	}
	fY = base.I64_reinterpret_f64(C)
	if 18444492273895866367 < uint64(fY) {
		goto cZ
	}
	fZ = fY
c0:
	bx = fZ
ad:
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = bx
	oH = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = oH
	oI = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = oI
	oJ = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = oJ
	oK = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = oK
	oL = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = oL
	oM = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = oM
	Fn2513(m, b+6112, b+496, b+480, b+464, 6, b+3088)
	a = m.M
	jV = m.ExcPending
	if jV != 0 {
		goto a
	}
c1:
	rk = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	oN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = oN
	*(*float64)(unsafe.Add(a, uint32(b)+3984)) = rk
	goto b
bM:
	if bc == 0 {
		goto j
	}
	nt = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = nt
	nu = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = nu
	i0 = Fn3680(m, b+1056)
	a = m.M
	if i0 != 0 {
		goto b
	}
	goto j
ct:
	if 9218868437227405311 < base.I64_reinterpret_f64(U)&9223372036854775807 {
		cz = 0
		goto c2
	}
	hd = float64(4.294967296e+09)
	bV = base.F64_copysign(base.F64_sub(U, base.F64_mul(base.F64_trunc(base.F64_mul(U, float64(2.3283064365386963e-10))), hd)), U)
	if base.F64_lt(bV, float64(0)) != 0 {
		goto c3
	}
	he = bV
c4:
	cz = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(he))
c2:
	cA = cz
	goto cu
c3:
	he = base.F64_add(bV, hd)
	goto c4
cv:
	hg = hf
	goto cw
cx:
	hh = hf
	goto cy
cA:
	if 9218868437227405311 < base.I64_reinterpret_f64(O)&9223372036854775807 {
		cB = 0
		goto c5
	}
	hi = float64(4.294967296e+09)
	bW = base.F64_copysign(base.F64_sub(O, base.F64_mul(base.F64_trunc(base.F64_mul(O, float64(2.3283064365386963e-10))), hi)), O)
	if base.F64_lt(bW, float64(0)) != 0 {
		goto c6
	}
	hj = bW
c7:
	cB = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(hj))
c5:
	cC = cB
	goto cB
c6:
	hj = base.F64_add(bW, hi)
	goto c7
cF:
	if 9218868437227405311 < base.I64_reinterpret_f64(P)&9223372036854775807 {
		cD = 0
		goto c8
	}
	hk = float64(4.294967296e+09)
	bX = base.F64_copysign(base.F64_sub(P, base.F64_mul(base.F64_trunc(base.F64_mul(P, float64(2.3283064365386963e-10))), hk)), P)
	if base.F64_lt(bX, float64(0)) != 0 {
		goto c9
	}
	hl = bX
da:
	cD = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(hl))
c8:
	cE = cD
	goto cG
c9:
	hl = base.F64_add(bX, hk)
	goto da
cH:
	hn = hm
	goto cI
cJ:
	ho = hm
	goto cK
X:
	nE = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = nE
	nF = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = nF
	nG = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = nG
	nH = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = nH
	Fn3806(m, b+6112, b+976, 145608, 1474784)
	a = m.M
	i5 = m.ExcPending
	if i5 != 0 {
		goto a
	}
	ev = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = ew
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = ew
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = ev
	nI = *(*int64)(unsafe.Add(a, _consts[35]))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = nI
	nJ = *(*int64)(unsafe.Add(a, _consts[34]))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = nJ
	Fn3806(m, b+6112, b+960, 84560, 1474856)
	a = m.M
	i6 = m.ExcPending
	if i6 != 0 {
		goto a
	}
	ex = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = ey
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ey
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ex
	Fn3806(m, b+6112, b+944, 135360, 1474928)
	a = m.M
	i7 = m.ExcPending
	if i7 != 0 {
		goto a
	}
	ez = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = ez
	nK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = nK
	if base.I32_wrap_i64(ez) != 6 {
		goto db
	}
	nL = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = nL
	nM = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = nM
	Fn1927(m, b+3312, b+848)
	a = m.M
	eA = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	if 1 < uint64(eA+-1) {
		goto dc
	}
	hr = *(*float64)(unsafe.Add(a, uint32(b)+3312))
	hs = float64(0)
	if base.F64_gt(hr, hs)|base.F64_lt(hr, hs) == 1 {
		goto ae
	}
af:
	ob = *(*int64)(unsafe.Add(a, _consts[35]))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ob
	oc = *(*int64)(unsafe.Add(a, _consts[34]))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = oc
	Fn3806(m, b+6112, b+736, 84560, 1475144)
	a = m.M
	jD = m.ExcPending
	if jD != 0 {
		goto a
	}
	od = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = od
	oe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = oe
	fz = 37
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = fz
	*(*float64)(unsafe.Add(a, uint32(b)+3824)) = e
	of = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2992)))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = fz
	rh = *(*float64)(unsafe.Add(a, uint32(c)+2984))
	*(*float64)(unsafe.Add(a, uint32(b)+3792)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = of
	*(*float64)(unsafe.Add(a, uint32(b)+3808)) = rh
	og = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3136)))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = og
	ri = *(*float64)(unsafe.Add(a, uint32(c)+3128))
	*(*float64)(unsafe.Add(a, uint32(b)+3776)) = ri
	dj = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	dk = 72
	dl = int32(*(*uint16)(unsafe.Add(a, uint32(dj<<1)+uint32(_consts[64]))))
	a0 = dj * 12
	ar = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[65])))
	jE = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[66])))
	if uint32(jE) <= uint32(ar) {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[65]))) = ar + dl
	jF = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*uint8)(unsafe.Add(a, uint32(jF+int32(uint32(ar)>>4)))) = uint8(dk)
	k = ar
de:
	as = f + k
	*(*int64)(unsafe.Add(a, uint32(as)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = k + 16
	dm = 0
	*(*int32)(unsafe.Add(a, uint32(as))) = dm
	oh = *(*int64)(unsafe.Add(a, uint32(l14)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = oh
	oi = *(*int64)(unsafe.Add(a, uint32(l14)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = oi
	Fn3768(m, k, dm, b+720)
	a = m.M
	oj = *(*int64)(unsafe.Add(a, uint32(l17)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = oj
	ok = *(*int64)(unsafe.Add(a, uint32(l17)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ok
	Fn3768(m, k, 1, b+704)
	a = m.M
	ol = *(*int64)(unsafe.Add(a, uint32(l18)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ol
	om = *(*int64)(unsafe.Add(a, uint32(l18)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = om
	Fn3768(m, k, 2, b+688)
	a = m.M
	on = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = on
	oo = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = oo
	Fn3768(m, k, 3, b+672)
	a = m.M
	op = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = op
	oq = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = oq
	Fn3768(m, k, 4, b+656)
	a = m.M
	or = *(*int64)(unsafe.Add(a, uint32(l13)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = or
	os = *(*int64)(unsafe.Add(a, uint32(l13)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = os
	Fn3768(m, k, 5, b+640)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3224)) = base.F64_convert_i32_u(k)
	fA = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = fA
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = fA
	ot = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ot
	ou = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ou
	ov = *(*int64)(unsafe.Add(a, uint32(b)+3840))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ov
	ow = *(*int64)(unsafe.Add(a, uint32(b)+3848))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ow
	ox = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ox
	Fn1776(m, b+6112, b+624, b+608, b+592)
	a = m.M
	jH = m.ExcPending
	if jH != 0 {
		goto a
	}
df:
	rj = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	oy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = oy
	*(*float64)(unsafe.Add(a, uint32(b)+3856)) = rj
dg:
	oz = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = oz
	oA = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = oA
	oB = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = oB
	oC = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = oC
	oD = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = oD
	oE = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = oE
	Fn2464(m, b+6112, b+576, b+560, b+544)
	a = m.M
	jI = m.ExcPending
	if jI != 0 {
		goto a
	}
	goto c1
cL:
	if eu == 0 {
		goto Y
	}
	nC = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = nC
	nD = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = nD
	i4 = Fn3680(m, b+992)
	a = m.M
	if i4 == 0 {
		goto Y
	}
	goto X
db:
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = e8
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = e8
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = e7
	Fn3806(m, b+6112, b+928, 86128, 1693448)
	a = m.M
	jo = m.ExcPending
	if jo != 0 {
		goto a
	}
	nY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = nY
	nZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = nZ
	n0 = *(*int64)(unsafe.Add(a, _consts[35]))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = n0
	n1 = *(*int64)(unsafe.Add(a, _consts[34]))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = n1
	Fn3806(m, b+6112, b+912, 84560, 1693520)
	a = m.M
	jp = m.ExcPending
	if jp != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = bk
	n2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = n2
	e9 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = e9
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = e9
	u = *(*float64)(unsafe.Add(a, uint32(c)+3128))
	v = *(*float64)(unsafe.Add(a, uint32(c)+2984))
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2992)))
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3136)))
	w = *(*float64)(unsafe.Add(a, uint32(b)+3744))
	fa = bk + -1
	if 3 < uint64(fa) {
		goto r
	}
	switch base.I32_wrap_i64(fa) {
	default:
	case 1, 2:
		goto r
	case 3:
		goto dh
	}
	fb = base.I64_reinterpret_f64(w)
	if 18444492273895866367 < uint64(fb) {
		goto di
	}
	fc = fb
dj:
	bl = fc
ag:
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(ab)) | -536561674354688
	x = *(*float64)(unsafe.Add(a, uint32(l17)))
	fe = *(*int64)(unsafe.Add(a, uint32(l17)+8))
	ff = fe + -1
	if 3 < uint64(ff) {
		goto s
	}
	switch base.I32_wrap_i64(ff) {
	default:
	case 1, 2:
		goto s
	case 3:
		goto dk
	}
	fg = base.I64_reinterpret_f64(x)
	if 18444492273895866367 < uint64(fg) {
		goto dl
	}
	fh = fg
dm:
	bm = fh
ah:
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = bm
	y = *(*float64)(unsafe.Add(a, uint32(l18)))
	fj = *(*int64)(unsafe.Add(a, uint32(l18)+8))
	fk = fj + -1
	if 3 < uint64(fk) {
		goto t
	}
	switch base.I32_wrap_i64(fk) {
	default:
	case 1, 2:
		goto t
	case 3:
		goto dn
	}
	fl = base.I64_reinterpret_f64(y)
	if 18444492273895866367 < uint64(fl) {
		goto do
	}
	fm = fl
dp:
	bn = fm
ai:
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = bn
	switch cZ + -1 {
	case 0:
		goto dq
	default:
	case 3:
		goto dr
	}
ds:
	bo = base.I64_extend_i32_u(cZ)<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(v)) | -2251799813685248
aj:
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = bo
	switch c0 + -1 {
	case 0:
		goto dt
	default:
	case 3:
		goto du
	}
dv:
	bp = base.I64_extend_i32_u(c0)<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(u)) | -2251799813685248
ak:
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = bp
	z = *(*float64)(unsafe.Add(a, uint32(l13)))
	fu = *(*int64)(unsafe.Add(a, uint32(l13)+8))
	fv = fu + -1
	if 3 < uint64(fv) {
		goto u
	}
	switch base.I32_wrap_i64(fv) {
	default:
	case 1, 2:
		goto u
	case 3:
		goto dw
	}
	fw = base.I64_reinterpret_f64(z)
	if 18444492273895866367 < uint64(fw) {
		goto dx
	}
	fx = fw
dy:
	bq = fx
al:
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = bq
	n3 = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = n3
	n4 = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = n4
	n5 = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = n5
	n6 = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = n6
	n7 = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = n7
	n8 = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = n8
	Fn2513(m, b+6112, b+896, b+880, b+864, 7, b+3152)
	a = m.M
	jC = m.ExcPending
	if jC != 0 {
		goto a
	}
	n9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = n9
	oa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = oa
	goto dg
ae:
	eB = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = eC
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = eC
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = eB
	Fn3806(m, b+6112, b+816, 86128, 1475000)
	a = m.M
	i9 = m.ExcPending
	if i9 != 0 {
		goto a
	}
	eD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = eE
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = eE
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = eD
	nP = *(*int64)(unsafe.Add(a, _consts[35]))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = nP
	nQ = *(*int64)(unsafe.Add(a, _consts[34]))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = nQ
	Fn3806(m, b+6112, b+800, 84560, 1475072)
	a = m.M
	ja = m.ExcPending
	if ja != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = bd
	nR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = nR
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2992)))
	l = *(*float64)(unsafe.Add(a, uint32(c)+2984))
	*(*float64)(unsafe.Add(a, uint32(b)+3760)) = l
	eF = base.I64_extend_i32_u(cF)
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = eF
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3776)) = e
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3136)))
	n = *(*float64)(unsafe.Add(a, uint32(c)+3128))
	*(*float64)(unsafe.Add(a, uint32(b)+3744)) = n
	eG = base.I64_extend_i32_u(cG)
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = eG
	eH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = eH
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = eH
	q = *(*float64)(unsafe.Add(a, uint32(b)+3792))
	eI = bd + -1
	if 3 < uint64(eI) {
		goto v
	}
	switch base.I32_wrap_i64(eI) {
	default:
	case 1, 2:
		goto v
	case 3:
		goto dz
	}
	eJ = base.I64_reinterpret_f64(q)
	if 18444492273895866367 < uint64(eJ) {
		goto dA
	}
	eK = eJ
dB:
	be = eK
am:
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(ab)) | -536561674354688
	r = *(*float64)(unsafe.Add(a, uint32(l17)))
	eM = *(*int64)(unsafe.Add(a, uint32(l17)+8))
	eN = eM + -1
	if 3 < uint64(eN) {
		goto w
	}
	switch base.I32_wrap_i64(eN) {
	default:
	case 1, 2:
		goto w
	case 3:
		goto dC
	}
	eO = base.I64_reinterpret_f64(r)
	if 18444492273895866367 < uint64(eO) {
		goto dD
	}
	eP = eO
dE:
	bf = eP
an:
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = bf
	s = *(*float64)(unsafe.Add(a, uint32(l18)))
	eR = *(*int64)(unsafe.Add(a, uint32(l18)+8))
	eS = eR + -1
	if 3 < uint64(eS) {
		goto x
	}
	switch base.I32_wrap_i64(eS) {
	default:
	case 1, 2:
		goto x
	case 3:
		goto dF
	}
	eT = base.I64_reinterpret_f64(s)
	if 18444492273895866367 < uint64(eT) {
		goto dG
	}
	eU = eT
dH:
	bg = eU
ao:
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = bg
	switch cF + -1 {
	case 0:
		goto dI
	default:
	case 3:
		goto dJ
	}
dK:
	bh = eF<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
ap:
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = bh
	switch cG + -1 {
	case 0:
		goto dL
	default:
	case 3:
		goto dM
	}
dN:
	bi = eG<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
aq:
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = bi
	t = *(*float64)(unsafe.Add(a, uint32(l13)))
	e2 = *(*int64)(unsafe.Add(a, uint32(l13)+8))
	e3 = e2 + -1
	if 3 < uint64(e3) {
		goto y
	}
	switch base.I32_wrap_i64(e3) {
	default:
	case 1, 2:
		goto y
	case 3:
		goto dO
	}
	e4 = base.I64_reinterpret_f64(t)
	if 18444492273895866367 < uint64(e4) {
		goto dP
	}
	e5 = e4
dQ:
	bj = e5
ar:
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = bj
	nS = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = nS
	nT = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = nT
	nU = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = nU
	nV = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = nV
	nW = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = nW
	nX = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = nX
	Fn2513(m, b+6112, b+784, b+768, b+752, 7, b+3240)
	a = m.M
	jn = m.ExcPending
	if jn != 0 {
		goto a
	}
	goto df
dc:
	if eA == 0 {
		goto af
	}
	nN = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = nN
	nO = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = nO
	i8 = Fn3680(m, b+832)
	a = m.M
	if i8 == 0 {
		goto af
	}
	goto ae
v:
	be = bd<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(q)) | -2251799813685248
	goto am
dz:
	if base.F64_ge(q, float64(0)) == 0 {
		goto dR
	}
	if base.F64_lt(q, float64(4.294967296e+09)) != 0 {
		goto v
	}
dR:
	if base.F64_ge(q, float64(2.251799813685248e+15)) == 0 {
		goto as
	}
	if base.F64_lt(q, float64(2.251804108652544e+15)) == 0 {
		goto as
	}
	cJ = base.I32_trunc_sat_f64_u(base.F64_add(q, float64(-2.251799813685248e+15)))
dS:
	be = base.I64_extend_i32_u(cJ) | -2212217395085312
	goto am
dA:
	eK = 9221120237041090560
	goto dB
as:
	jb = 0
	cH = Fn3674(m, jb, 4)
	a = m.M
	jc = *(*int32)(unsafe.Add(a, _consts[0]))
	aO = cH + jc
	eL = base.I64_trunc_sat_f64_u(base.F64_abs(q))
	*(*int64)(unsafe.Add(a, uint32(aO)+8)) = eL
	*(*int32)(unsafe.Add(a, uint32(aO))) = base.F64_lt(q, float64(0))
	if uint64(eL) < 4294967296 {
		goto dT
	}
	cI = 2
dU:
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = cI
	cJ = cH
	goto dS
dT:
	cI = 1
	goto dU
w:
	bf = eM<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(r)) | -2251799813685248
	goto an
dC:
	if base.F64_ge(r, float64(0)) == 0 {
		goto dV
	}
	if base.F64_lt(r, float64(4.294967296e+09)) != 0 {
		goto w
	}
dV:
	if base.F64_ge(r, float64(2.251799813685248e+15)) == 0 {
		goto at
	}
	if base.F64_lt(r, float64(2.251804108652544e+15)) == 0 {
		goto at
	}
	cM = base.I32_trunc_sat_f64_u(base.F64_add(r, float64(-2.251799813685248e+15)))
dW:
	bf = base.I64_extend_i32_u(cM) | -2212217395085312
	goto an
dD:
	eP = 9221120237041090560
	goto dE
at:
	jd = 0
	cK = Fn3674(m, jd, 4)
	a = m.M
	je = *(*int32)(unsafe.Add(a, _consts[0]))
	aP = cK + je
	eQ = base.I64_trunc_sat_f64_u(base.F64_abs(r))
	*(*int64)(unsafe.Add(a, uint32(aP)+8)) = eQ
	*(*int32)(unsafe.Add(a, uint32(aP))) = base.F64_lt(r, float64(0))
	if uint64(eQ) < 4294967296 {
		goto dX
	}
	cL = 2
dY:
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = cL
	cM = cK
	goto dW
dX:
	cL = 1
	goto dY
x:
	bg = eR<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(s)) | -2251799813685248
	goto ao
dF:
	if base.F64_ge(s, float64(0)) == 0 {
		goto dZ
	}
	if base.F64_lt(s, float64(4.294967296e+09)) != 0 {
		goto x
	}
dZ:
	if base.F64_ge(s, float64(2.251799813685248e+15)) == 0 {
		goto au
	}
	if base.F64_lt(s, float64(2.251804108652544e+15)) == 0 {
		goto au
	}
	cP = base.I32_trunc_sat_f64_u(base.F64_add(s, float64(-2.251799813685248e+15)))
d0:
	bg = base.I64_extend_i32_u(cP) | -2212217395085312
	goto ao
dG:
	eU = 9221120237041090560
	goto dH
au:
	jf = 0
	cN = Fn3674(m, jf, 4)
	a = m.M
	jg = *(*int32)(unsafe.Add(a, _consts[0]))
	aQ = cN + jg
	eV = base.I64_trunc_sat_f64_u(base.F64_abs(s))
	*(*int64)(unsafe.Add(a, uint32(aQ)+8)) = eV
	*(*int32)(unsafe.Add(a, uint32(aQ))) = base.F64_lt(s, float64(0))
	if uint64(eV) < 4294967296 {
		goto d1
	}
	cO = 2
d2:
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = cO
	cP = cN
	goto d0
d1:
	cO = 1
	goto d2
dJ:
	if base.F64_ge(l, float64(0)) == 0 {
		goto d3
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto dK
	}
d3:
	if base.F64_ge(l, float64(2.251799813685248e+15)) == 0 {
		goto av
	}
	if base.F64_lt(l, float64(2.251804108652544e+15)) == 0 {
		goto av
	}
	cS = base.I32_trunc_sat_f64_u(base.F64_add(l, float64(-2.251799813685248e+15)))
d4:
	bh = base.I64_extend_i32_u(cS) | -2212217395085312
	goto ap
dI:
	eW = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(eW) {
		goto d5
	}
	eX = eW
d6:
	bh = eX
	goto ap
d5:
	eX = 9221120237041090560
	goto d6
av:
	jh = 0
	cQ = Fn3674(m, jh, 4)
	a = m.M
	ji = *(*int32)(unsafe.Add(a, _consts[0]))
	aR = cQ + ji
	eY = base.I64_trunc_sat_f64_u(base.F64_abs(l))
	*(*int64)(unsafe.Add(a, uint32(aR)+8)) = eY
	*(*int32)(unsafe.Add(a, uint32(aR))) = base.F64_lt(l, float64(0))
	if uint64(eY) < 4294967296 {
		goto d7
	}
	cR = 2
d8:
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = cR
	cS = cQ
	goto d4
d7:
	cR = 1
	goto d8
dM:
	if base.F64_ge(n, float64(0)) == 0 {
		goto d9
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto dN
	}
d9:
	if base.F64_ge(n, float64(2.251799813685248e+15)) == 0 {
		goto aw
	}
	if base.F64_lt(n, float64(2.251804108652544e+15)) == 0 {
		goto aw
	}
	cV = base.I32_trunc_sat_f64_u(base.F64_add(n, float64(-2.251799813685248e+15)))
ea:
	bi = base.I64_extend_i32_u(cV) | -2212217395085312
	goto aq
dL:
	eZ = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(eZ) {
		goto eb
	}
	e0 = eZ
ec:
	bi = e0
	goto aq
eb:
	e0 = 9221120237041090560
	goto ec
aw:
	jj = 0
	cT = Fn3674(m, jj, 4)
	a = m.M
	jk = *(*int32)(unsafe.Add(a, _consts[0]))
	aS = cT + jk
	e1 = base.I64_trunc_sat_f64_u(base.F64_abs(n))
	*(*int64)(unsafe.Add(a, uint32(aS)+8)) = e1
	*(*int32)(unsafe.Add(a, uint32(aS))) = base.F64_lt(n, float64(0))
	if uint64(e1) < 4294967296 {
		goto ed
	}
	cU = 2
ee:
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = cU
	cV = cT
	goto ea
ed:
	cU = 1
	goto ee
y:
	bj = e2<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(t)) | -2251799813685248
	goto ar
dO:
	if base.F64_ge(t, float64(0)) == 0 {
		goto ef
	}
	if base.F64_lt(t, float64(4.294967296e+09)) != 0 {
		goto y
	}
ef:
	if base.F64_ge(t, float64(2.251799813685248e+15)) == 0 {
		goto ax
	}
	if base.F64_lt(t, float64(2.251804108652544e+15)) == 0 {
		goto ax
	}
	cY = base.I32_trunc_sat_f64_u(base.F64_add(t, float64(-2.251799813685248e+15)))
eg:
	bj = base.I64_extend_i32_u(cY) | -2212217395085312
	goto ar
dP:
	e5 = 9221120237041090560
	goto dQ
ax:
	jl = 0
	cW = Fn3674(m, jl, 4)
	a = m.M
	jm = *(*int32)(unsafe.Add(a, _consts[0]))
	aT = cW + jm
	e6 = base.I64_trunc_sat_f64_u(base.F64_abs(t))
	*(*int64)(unsafe.Add(a, uint32(aT)+8)) = e6
	*(*int32)(unsafe.Add(a, uint32(aT))) = base.F64_lt(t, float64(0))
	if uint64(e6) < 4294967296 {
		goto eh
	}
	cX = 2
ei:
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = cX
	cY = cW
	goto eg
eh:
	cX = 1
	goto ei
r:
	bl = bk<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(w)) | -2251799813685248
	goto ag
dh:
	if base.F64_ge(w, float64(0)) == 0 {
		goto ej
	}
	if base.F64_lt(w, float64(4.294967296e+09)) != 0 {
		goto r
	}
ej:
	if base.F64_ge(w, float64(2.251799813685248e+15)) == 0 {
		goto ay
	}
	if base.F64_lt(w, float64(2.251804108652544e+15)) == 0 {
		goto ay
	}
	c3 = base.I32_trunc_sat_f64_u(base.F64_add(w, float64(-2.251799813685248e+15)))
ek:
	bl = base.I64_extend_i32_u(c3) | -2212217395085312
	goto ag
di:
	fc = 9221120237041090560
	goto dj
ay:
	jq = 0
	c1 = Fn3674(m, jq, 4)
	a = m.M
	jr = *(*int32)(unsafe.Add(a, _consts[0]))
	aU = c1 + jr
	fd = base.I64_trunc_sat_f64_u(base.F64_abs(w))
	*(*int64)(unsafe.Add(a, uint32(aU)+8)) = fd
	*(*int32)(unsafe.Add(a, uint32(aU))) = base.F64_lt(w, float64(0))
	if uint64(fd) < 4294967296 {
		goto el
	}
	c2 = 2
em:
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = c2
	c3 = c1
	goto ek
el:
	c2 = 1
	goto em
s:
	bm = fe<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(x)) | -2251799813685248
	goto ah
dk:
	if base.F64_ge(x, float64(0)) == 0 {
		goto en
	}
	if base.F64_lt(x, float64(4.294967296e+09)) != 0 {
		goto s
	}
en:
	if base.F64_ge(x, float64(2.251799813685248e+15)) == 0 {
		goto az
	}
	if base.F64_lt(x, float64(2.251804108652544e+15)) == 0 {
		goto az
	}
	c6 = base.I32_trunc_sat_f64_u(base.F64_add(x, float64(-2.251799813685248e+15)))
eo:
	bm = base.I64_extend_i32_u(c6) | -2212217395085312
	goto ah
dl:
	fh = 9221120237041090560
	goto dm
az:
	js = 0
	c4 = Fn3674(m, js, 4)
	a = m.M
	jt = *(*int32)(unsafe.Add(a, _consts[0]))
	aV = c4 + jt
	fi = base.I64_trunc_sat_f64_u(base.F64_abs(x))
	*(*int64)(unsafe.Add(a, uint32(aV)+8)) = fi
	*(*int32)(unsafe.Add(a, uint32(aV))) = base.F64_lt(x, float64(0))
	if uint64(fi) < 4294967296 {
		goto ep
	}
	c5 = 2
eq:
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = c5
	c6 = c4
	goto eo
ep:
	c5 = 1
	goto eq
t:
	bn = fj<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(y)) | -2251799813685248
	goto ai
dn:
	if base.F64_ge(y, float64(0)) == 0 {
		goto er
	}
	if base.F64_lt(y, float64(4.294967296e+09)) != 0 {
		goto t
	}
er:
	if base.F64_ge(y, float64(2.251799813685248e+15)) == 0 {
		goto aA
	}
	if base.F64_lt(y, float64(2.251804108652544e+15)) == 0 {
		goto aA
	}
	c9 = base.I32_trunc_sat_f64_u(base.F64_add(y, float64(-2.251799813685248e+15)))
es:
	bn = base.I64_extend_i32_u(c9) | -2212217395085312
	goto ai
do:
	fm = 9221120237041090560
	goto dp
aA:
	ju = 0
	c7 = Fn3674(m, ju, 4)
	a = m.M
	jv = *(*int32)(unsafe.Add(a, _consts[0]))
	aW = c7 + jv
	fn = base.I64_trunc_sat_f64_u(base.F64_abs(y))
	*(*int64)(unsafe.Add(a, uint32(aW)+8)) = fn
	*(*int32)(unsafe.Add(a, uint32(aW))) = base.F64_lt(y, float64(0))
	if uint64(fn) < 4294967296 {
		goto et
	}
	c8 = 2
eu:
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = c8
	c9 = c7
	goto es
et:
	c8 = 1
	goto eu
dr:
	if base.F64_ge(v, float64(0)) == 0 {
		goto ev
	}
	if base.F64_lt(v, float64(4.294967296e+09)) != 0 {
		goto ds
	}
ev:
	if base.F64_ge(v, float64(2.251799813685248e+15)) == 0 {
		goto aB
	}
	if base.F64_lt(v, float64(2.251804108652544e+15)) == 0 {
		goto aB
	}
	dc = base.I32_trunc_sat_f64_u(base.F64_add(v, float64(-2.251799813685248e+15)))
ew:
	bo = base.I64_extend_i32_u(dc) | -2212217395085312
	goto aj
dq:
	fo = base.I64_reinterpret_f64(v)
	if 18444492273895866367 < uint64(fo) {
		goto ex
	}
	fp = fo
ey:
	bo = fp
	goto aj
ex:
	fp = 9221120237041090560
	goto ey
aB:
	jw = 0
	da = Fn3674(m, jw, 4)
	a = m.M
	jx = *(*int32)(unsafe.Add(a, _consts[0]))
	aX = da + jx
	fq = base.I64_trunc_sat_f64_u(base.F64_abs(v))
	*(*int64)(unsafe.Add(a, uint32(aX)+8)) = fq
	*(*int32)(unsafe.Add(a, uint32(aX))) = base.F64_lt(v, float64(0))
	if uint64(fq) < 4294967296 {
		goto ez
	}
	db = 2
eA:
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = db
	dc = da
	goto ew
ez:
	db = 1
	goto eA
du:
	if base.F64_ge(u, float64(0)) == 0 {
		goto eB
	}
	if base.F64_lt(u, float64(4.294967296e+09)) != 0 {
		goto dv
	}
eB:
	if base.F64_ge(u, float64(2.251799813685248e+15)) == 0 {
		goto aC
	}
	if base.F64_lt(u, float64(2.251804108652544e+15)) == 0 {
		goto aC
	}
	df = base.I32_trunc_sat_f64_u(base.F64_add(u, float64(-2.251799813685248e+15)))
eC:
	bp = base.I64_extend_i32_u(df) | -2212217395085312
	goto ak
dt:
	fr = base.I64_reinterpret_f64(u)
	if 18444492273895866367 < uint64(fr) {
		goto eD
	}
	fs = fr
eE:
	bp = fs
	goto ak
eD:
	fs = 9221120237041090560
	goto eE
aC:
	jy = 0
	dd = Fn3674(m, jy, 4)
	a = m.M
	jz = *(*int32)(unsafe.Add(a, _consts[0]))
	aY = dd + jz
	ft = base.I64_trunc_sat_f64_u(base.F64_abs(u))
	*(*int64)(unsafe.Add(a, uint32(aY)+8)) = ft
	*(*int32)(unsafe.Add(a, uint32(aY))) = base.F64_lt(u, float64(0))
	if uint64(ft) < 4294967296 {
		goto eF
	}
	de = 2
eG:
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = de
	df = dd
	goto eC
eF:
	de = 1
	goto eG
u:
	bq = fu<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(z)) | -2251799813685248
	goto al
dw:
	if base.F64_ge(z, float64(0)) == 0 {
		goto eH
	}
	if base.F64_lt(z, float64(4.294967296e+09)) != 0 {
		goto u
	}
eH:
	if base.F64_ge(z, float64(2.251799813685248e+15)) == 0 {
		goto aD
	}
	if base.F64_lt(z, float64(2.251804108652544e+15)) == 0 {
		goto aD
	}
	di = base.I32_trunc_sat_f64_u(base.F64_add(z, float64(-2.251799813685248e+15)))
eI:
	bq = base.I64_extend_i32_u(di) | -2212217395085312
	goto al
dx:
	fx = 9221120237041090560
	goto dy
aD:
	jA = 0
	dg = Fn3674(m, jA, 4)
	a = m.M
	jB = *(*int32)(unsafe.Add(a, _consts[0]))
	aZ = dg + jB
	fy = base.I64_trunc_sat_f64_u(base.F64_abs(z))
	*(*int64)(unsafe.Add(a, uint32(aZ)+8)) = fy
	*(*int32)(unsafe.Add(a, uint32(aZ))) = base.F64_lt(z, float64(0))
	if uint64(fy) < 4294967296 {
		goto eJ
	}
	dh = 2
eK:
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = dh
	di = dg
	goto eI
eJ:
	dh = 1
	goto eK
dd:
	jG = Fn3696(m, dl, dk)
	a = m.M
	k = jG
	goto de
o:
	bt = fG<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(A)) | -2251799813685248
	goto Z
cM:
	if base.F64_ge(A, float64(0)) == 0 {
		goto eL
	}
	if base.F64_lt(A, float64(4.294967296e+09)) != 0 {
		goto o
	}
eL:
	if base.F64_ge(A, float64(2.251799813685248e+15)) == 0 {
		goto aE
	}
	if base.F64_lt(A, float64(2.251804108652544e+15)) == 0 {
		goto aE
	}
	dr = base.I32_trunc_sat_f64_u(base.F64_add(A, float64(-2.251799813685248e+15)))
eM:
	bt = base.I64_extend_i32_u(dr) | -2212217395085312
	goto Z
cN:
	fJ = 9221120237041090560
	goto cO
aE:
	jL = 0
	dp = Fn3674(m, jL, 4)
	a = m.M
	jM = *(*int32)(unsafe.Add(a, _consts[0]))
	a1 = dp + jM
	fK = base.I64_trunc_sat_f64_u(base.F64_abs(A))
	*(*int64)(unsafe.Add(a, uint32(a1)+8)) = fK
	*(*int32)(unsafe.Add(a, uint32(a1))) = base.F64_lt(A, float64(0))
	if uint64(fK) < 4294967296 {
		goto eN
	}
	dq = 2
eO:
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = dq
	dr = dp
	goto eM
eN:
	dq = 1
	goto eO
p:
	bu = fL<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(B)) | -2251799813685248
	goto aa
cP:
	if base.F64_ge(B, float64(0)) == 0 {
		goto eP
	}
	if base.F64_lt(B, float64(4.294967296e+09)) != 0 {
		goto p
	}
eP:
	if base.F64_ge(B, float64(2.251799813685248e+15)) == 0 {
		goto aF
	}
	if base.F64_lt(B, float64(2.251804108652544e+15)) == 0 {
		goto aF
	}
	du = base.I32_trunc_sat_f64_u(base.F64_add(B, float64(-2.251799813685248e+15)))
eQ:
	bu = base.I64_extend_i32_u(du) | -2212217395085312
	goto aa
cQ:
	fO = 9221120237041090560
	goto cR
aF:
	jN = 0
	ds = Fn3674(m, jN, 4)
	a = m.M
	jO = *(*int32)(unsafe.Add(a, _consts[0]))
	a2 = ds + jO
	fP = base.I64_trunc_sat_f64_u(base.F64_abs(B))
	*(*int64)(unsafe.Add(a, uint32(a2)+8)) = fP
	*(*int32)(unsafe.Add(a, uint32(a2))) = base.F64_lt(B, float64(0))
	if uint64(fP) < 4294967296 {
		goto eR
	}
	dt = 2
eS:
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = dt
	du = ds
	goto eQ
eR:
	dt = 1
	goto eS
cT:
	if base.F64_ge(o, float64(0)) == 0 {
		goto eT
	}
	if base.F64_lt(o, float64(4.294967296e+09)) != 0 {
		goto cU
	}
eT:
	if base.F64_ge(o, float64(2.251799813685248e+15)) == 0 {
		goto aG
	}
	if base.F64_lt(o, float64(2.251804108652544e+15)) == 0 {
		goto aG
	}
	dx = base.I32_trunc_sat_f64_u(base.F64_add(o, float64(-2.251799813685248e+15)))
eU:
	bv = base.I64_extend_i32_u(dx) | -2212217395085312
	goto ab
cS:
	fQ = base.I64_reinterpret_f64(o)
	if 18444492273895866367 < uint64(fQ) {
		goto eV
	}
	fR = fQ
eW:
	bv = fR
	goto ab
eV:
	fR = 9221120237041090560
	goto eW
aG:
	jP = 0
	dv = Fn3674(m, jP, 4)
	a = m.M
	jQ = *(*int32)(unsafe.Add(a, _consts[0]))
	a3 = dv + jQ
	fS = base.I64_trunc_sat_f64_u(base.F64_abs(o))
	*(*int64)(unsafe.Add(a, uint32(a3)+8)) = fS
	*(*int32)(unsafe.Add(a, uint32(a3))) = base.F64_lt(o, float64(0))
	if uint64(fS) < 4294967296 {
		goto eX
	}
	dw = 2
eY:
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = dw
	dx = dv
	goto eU
eX:
	dw = 1
	goto eY
cW:
	if base.F64_ge(p, float64(0)) == 0 {
		goto eZ
	}
	if base.F64_lt(p, float64(4.294967296e+09)) != 0 {
		goto cX
	}
eZ:
	if base.F64_ge(p, float64(2.251799813685248e+15)) == 0 {
		goto aH
	}
	if base.F64_lt(p, float64(2.251804108652544e+15)) == 0 {
		goto aH
	}
	dA = base.I32_trunc_sat_f64_u(base.F64_add(p, float64(-2.251799813685248e+15)))
e0:
	bw = base.I64_extend_i32_u(dA) | -2212217395085312
	goto ac
cV:
	fT = base.I64_reinterpret_f64(p)
	if 18444492273895866367 < uint64(fT) {
		goto e1
	}
	fU = fT
e2:
	bw = fU
	goto ac
e1:
	fU = 9221120237041090560
	goto e2
aH:
	jR = 0
	dy = Fn3674(m, jR, 4)
	a = m.M
	jS = *(*int32)(unsafe.Add(a, _consts[0]))
	a4 = dy + jS
	fV = base.I64_trunc_sat_f64_u(base.F64_abs(p))
	*(*int64)(unsafe.Add(a, uint32(a4)+8)) = fV
	*(*int32)(unsafe.Add(a, uint32(a4))) = base.F64_lt(p, float64(0))
	if uint64(fV) < 4294967296 {
		goto e3
	}
	dz = 2
e4:
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = dz
	dA = dy
	goto e0
e3:
	dz = 1
	goto e4
q:
	bx = fW<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(C)) | -2251799813685248
	goto ad
cY:
	if base.F64_ge(C, float64(0)) == 0 {
		goto e5
	}
	if base.F64_lt(C, float64(4.294967296e+09)) != 0 {
		goto q
	}
e5:
	if base.F64_ge(C, float64(2.251799813685248e+15)) == 0 {
		goto aI
	}
	if base.F64_lt(C, float64(2.251804108652544e+15)) == 0 {
		goto aI
	}
	dD = base.I32_trunc_sat_f64_u(base.F64_add(C, float64(-2.251799813685248e+15)))
e6:
	bx = base.I64_extend_i32_u(dD) | -2212217395085312
	goto ad
cZ:
	fZ = 9221120237041090560
	goto c0
aI:
	jT = 0
	dB = Fn3674(m, jT, 4)
	a = m.M
	jU = *(*int32)(unsafe.Add(a, _consts[0]))
	a5 = dB + jU
	f0 = base.I64_trunc_sat_f64_u(base.F64_abs(C))
	*(*int64)(unsafe.Add(a, uint32(a5)+8)) = f0
	*(*int32)(unsafe.Add(a, uint32(a5))) = base.F64_lt(C, float64(0))
	if uint64(f0) < 4294967296 {
		goto e7
	}
	dC = 2
e8:
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = dC
	dD = dB
	goto e6
e7:
	dC = 1
	goto e8
i:
	aC = float64(205904)
	goto M
bA:
	if f3 == 0 {
		goto i
	}
	oR = *(*int64)(unsafe.Add(a, uint32(l13)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = oR
	oS = *(*int64)(unsafe.Add(a, uint32(l13)))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = oS
	jW = Fn3680(m, b+2400)
	a = m.M
	if jW == 0 {
		goto i
	}
	aC = float64(205880)
	goto M
bB:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(dI)
	goto bC
bD:
	*(*uint16)(unsafe.Add(a, uint32(at)+6)) = uint16(dJ)
	goto bE
bF:
	*(*uint16)(unsafe.Add(a, uint32(F)+6)) = uint16(dL)
	goto bG
N:
	pk = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = pk
	pl = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = pl
	pm = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = pm
	pn = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = pn
	Fn3806(m, b+3920, b+2272, 145608, 1474064)
	a = m.M
	j5 = m.ExcPending
	if j5 != 0 {
		goto a
	}
	po = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = po
	pp = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = pp
	pq = *(*int64)(unsafe.Add(a, _consts[35]))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = pq
	pr = *(*int64)(unsafe.Add(a, _consts[34]))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = pr
	Fn3806(m, b+6112, b+2256, 92344, 1474136)
	a = m.M
	j6 = m.ExcPending
	if j6 != 0 {
		goto a
	}
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = f9
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = f9
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = f8
	Fn3806(m, b+6112, b+2240, 140752, 1474208)
	a = m.M
	j7 = m.ExcPending
	if j7 != 0 {
		goto a
	}
	ga = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = ga
	ps = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = ps
	if base.I32_wrap_i64(ga) != 6 {
		goto e9
	}
	pt = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = pt
	pu = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = pu
	Fn1927(m, b+3424, b+2112)
	a = m.M
	gb = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	if 1 < uint64(gb+-1) {
		goto fa
	}
	hz = *(*float64)(unsafe.Add(a, uint32(b)+3424))
	hA = float64(0)
	if base.F64_gt(hz, hA)|base.F64_lt(hz, hA) == 1 {
		goto aJ
	}
aK:
	pT = *(*int64)(unsafe.Add(a, _consts[34]))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = pT
	pU = *(*int64)(unsafe.Add(a, _consts[35]))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = pU
	Fn3806(m, b+3840, b+1968, 92344, 1474424)
	a = m.M
	kf = m.ExcPending
	if kf != 0 {
		goto a
	}
	dM = 72
	dN = int32(*(*uint16)(unsafe.Add(a, uint32(E<<1)+uint32(_consts[64]))))
	a6 = E * 12
	au = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[65])))
	kg = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[66])))
	if uint32(kg) <= uint32(au) {
		goto fb
	}
	*(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[65]))) = au + dN
	kh = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*uint8)(unsafe.Add(a, uint32(kh+int32(uint32(au)>>4)))) = uint8(dM)
	R = au
fc:
	av = f + R
	*(*int64)(unsafe.Add(a, uint32(av)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = R + 16
	*(*int32)(unsafe.Add(a, uint32(av))) = 0
	gp = 4686320043087101952
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = gp
	gq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = gq
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = gq
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = gp
	dO = b + 1952
	D = *(*float64)(unsafe.Add(a, uint32(dO)))
	gr = *(*int64)(unsafe.Add(a, uint32(dO)+8))
	gs = gr + -1
	if 3 < uint64(gs) {
		goto z
	}
	switch base.I32_wrap_i64(gs) {
	default:
	case 1, 2:
		goto z
	case 3:
		goto fd
	}
	gt = base.I64_reinterpret_f64(D)
	if 18444492273895866367 < uint64(gt) {
		goto fe
	}
	gu = gt
ff:
	aA = gu
aL:
	kl = 0
	km = *(*int32)(unsafe.Add(a, _consts[0]))
	dS = km + R
	*(*int32)(unsafe.Add(a, uint32(dS))) = 1
	if aA == 0 {
		goto fg
	}
	gw = aA
fh:
	*(*int64)(unsafe.Add(a, uint32(dS+kl)+16)) = gw
	pV = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = pV
	pW = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = pW
	Fn3768(m, R, 1, b+1936)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(av))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = base.F64_convert_i32_u(R)
	gx = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = gx
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = gx
	pX = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = pX
	pY = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = pY
	pZ = *(*int64)(unsafe.Add(a, uint32(b)+3840))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = pZ
	p0 = *(*int64)(unsafe.Add(a, uint32(b)+3848))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = p0
	p1 = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = p1
	Fn1776(m, b+6112, b+1920, b+1904, b+1888)
	a = m.M
	kn = m.ExcPending
	if kn != 0 {
		goto a
	}
fi:
	rt = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	p2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = p2
	*(*float64)(unsafe.Add(a, uint32(b)+3856)) = rt
fj:
	p3 = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = p3
	p4 = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = p4
	p5 = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = p5
	p6 = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = p6
	p7 = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = p7
	p8 = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = p8
	Fn2464(m, b+6112, b+1872, b+1856, b+1840)
	a = m.M
	ko = m.ExcPending
	if ko != 0 {
		goto a
	}
	goto bI
bH:
	if f7 == 0 {
		goto O
	}
	pi = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = pi
	pj = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = pj
	j4 = Fn3680(m, b+2288)
	a = m.M
	if j4 == 0 {
		goto O
	}
	goto N
e9:
	gk = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = gl
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = gl
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = gk
	Fn3806(m, b+6112, b+2224, 86128, 1693304)
	a = m.M
	kc = m.ExcPending
	if kc != 0 {
		goto a
	}
	pF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = pF
	pG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = pG
	pH = *(*int64)(unsafe.Add(a, _consts[35]))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = pH
	pI = *(*int64)(unsafe.Add(a, _consts[34]))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = pI
	Fn3806(m, b+3744, b+2208, 92344, 1693376)
	a = m.M
	kd = m.ExcPending
	if kd != 0 {
		goto a
	}
	gm = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = gm
	gn = 4686320043087101952
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = gn
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = gm
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = gn
	pJ = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = pJ
	pK = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = pK
	pL = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = pL
	pM = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = pM
	pN = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = pN
	pO = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = pO
	pP = *(*int64)(unsafe.Add(a, uint32(l17)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = pP
	pQ = *(*int64)(unsafe.Add(a, uint32(l17)))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = pQ
	Fn3633(m, b+6112, b+2192, b+2176, b+2160, b+2144, b+2128)
	a = m.M
	ke = m.ExcPending
	if ke != 0 {
		goto a
	}
	pR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = pR
	pS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = pS
	goto fj
aJ:
	gc = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = gd
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = gd
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = gc
	Fn3806(m, b+6112, b+2080, 86128, 1474280)
	a = m.M
	j9 = m.ExcPending
	if j9 != 0 {
		goto a
	}
	ge = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = gf
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = gf
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = ge
	px = *(*int64)(unsafe.Add(a, _consts[35]))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = px
	py = *(*int64)(unsafe.Add(a, _consts[34]))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = py
	Fn3806(m, b+6112, b+2064, 92344, 1474352)
	a = m.M
	ka = m.ExcPending
	if ka != 0 {
		goto a
	}
	gg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = gh
	gi = 4686320043087101952
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = gi
	gj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = gj
	pz = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = pz
	pA = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = pA
	pB = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = pB
	pC = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = pC
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = gh
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = gg
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = gj
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = gi
	pD = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = pD
	pE = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = pE
	Fn3633(m, b+6112, b+2048, b+2032, b+2016, b+2000, b+1984)
	a = m.M
	kb = m.ExcPending
	if kb != 0 {
		goto a
	}
	goto fi
fa:
	if gb == 0 {
		goto aK
	}
	pv = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = pv
	pw = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = pw
	j8 = Fn3680(m, b+2096)
	a = m.M
	if j8 == 0 {
		goto aK
	}
	goto aJ
fb:
	ki = Fn3696(m, dN, dM)
	a = m.M
	R = ki
	goto fc
z:
	aA = gr<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(D)) | -2251799813685248
	goto aL
fd:
	if base.F64_ge(D, float64(0)) == 0 {
		goto fk
	}
	if base.F64_lt(D, float64(4.294967296e+09)) != 0 {
		goto z
	}
fk:
	if base.F64_ge(D, float64(2.251799813685248e+15)) == 0 {
		goto aM
	}
	if base.F64_lt(D, float64(2.251804108652544e+15)) == 0 {
		goto aM
	}
	dR = base.I32_trunc_sat_f64_u(base.F64_add(D, float64(-2.251799813685248e+15)))
fl:
	aA = base.I64_extend_i32_u(dR) | -2212217395085312
	goto aL
fe:
	gu = 9221120237041090560
	goto ff
aM:
	kj = 0
	dP = Fn3674(m, kj, 4)
	a = m.M
	kk = *(*int32)(unsafe.Add(a, _consts[0]))
	a7 = dP + kk
	gv = base.I64_trunc_sat_f64_u(base.F64_abs(D))
	*(*int64)(unsafe.Add(a, uint32(a7)+8)) = gv
	*(*int32)(unsafe.Add(a, uint32(a7))) = base.F64_lt(D, float64(0))
	if uint64(gv) < 4294967296 {
		goto fm
	}
	dQ = 2
fn:
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = dQ
	dR = dP
	goto fl
fm:
	dQ = 1
	goto fn
fg:
	gw = -2243003720663040
	goto fh
f:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = i
	gO = 4686324990889426944
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = gO
	gP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = gP
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = gP
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = gO
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = i
	Fn1509(m, b+3056, b+320, b+304, b+288, b+272)
	a = m.M
	kF = m.ExcPending
	if kF != 0 {
		goto a
	}
	qT = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = qT
	qU = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = qU
	Fn3692(m, b+256)
	a = m.M
	kG = m.ExcPending
	if kG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	dU = base.I32_wrap_i64(bH)
	if aw&-129 != 67 {
		goto fo
	}
	if dU&-129 == 67 {
		goto fp
	}
fo:
	if aw != dU {
		goto e
	}
	if dT != base.I32_trunc_sat_f64_u(hC) {
		goto e
	}
	goto f
fp:
	qr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = qr
	qs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = qs
	qt = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = qt
	qu = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = qu
	kz = Fn3787(m, b+352, b+336)
	a = m.M
	if kz != 0 {
		goto f
	}
	goto e
a2:
	dV = base.I32_wrap_i64(gH)
	if dV&-129 != 67 {
		goto fq
	}
	if ax&127 == 67 {
		qv = *(*int64)(unsafe.Add(a, uint32(l4)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+248)) = qv
		qw = *(*int64)(unsafe.Add(a, uint32(l4)))
		*(*int64)(unsafe.Add(a, uint32(b)+240)) = qw
		qx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
		*(*int64)(unsafe.Add(a, uint32(b)+224)) = qx
		qy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
		*(*int64)(unsafe.Add(a, uint32(b)+232)) = qy
		kA = Fn3787(m, b+240, b+224)
		a = m.M
		ay = kA
		goto F
	}
fq:
	if dV != ax {
		*(*int64)(unsafe.Add(a, uint32(b)+4040)) = 2
		*(*int64)(unsafe.Add(a, uint32(b)+4032)) = 0
		goto G
	}
	ay = base.B2i32(base.I32_trunc_sat_f64_u(hD) == base.I32_trunc_sat_f64_u(bY))
	goto F
bb:
	gN = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gN
	*(*int64)(unsafe.Add(a, uint32(l0))) = gN
	goto bc
}
func Fn2244(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var dF, a, dG, dH, dI, e, dJ, dK, dL, dM, dN, dO, dP, dQ, U, dR int32
	var dS, dT, aH, aI, g, aJ, V, dU, dV, dW, dX, dY, dZ, d0, d1, aK int32
	var aL, h, aM, W, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, y, aN int32
	var aO, X, z, ec, ed, ee, A, Y, aP, aQ, Z, B, ef, eg, eh, r int32
	var s, aR, ei, ej, ek, el, em, en, eo, aa, ep, eq, er, es, et, eu int32
	var ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK int32
	var eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0 int32
	var e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, C, aS, aT, ab, D int32
	var fc, fd, fe, E, ac, aU, aV, ad, F, ff, fg, fh, q, G, aW, fi int32
	var fj, fk, H, fl, fm, fn, fo, fp, fq, fr, aX, aY, i, aZ, ae, fs int32
	var ft, fu, fv, fw, fx, fy, a0, a1, j, a2, af, fz, fA, fB, fC, fD int32
	var fE, fF, ag, a3, ah, fG, fH, fI, fJ, fK, fL, fM, fN, fO, a4, fP int32
	var a5, I, fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ, a6, a7, ai, J int32
	var f0, f1, f2, K, aj, a8, a9, ak, L, f3, f4, f5, t, u, ba, bb int32
	var f6, f7, f8, f9, ga, gb, gc, gd, ge, gf, gg, gh, gi, gj, gk, gl int32
	var gm, gn, gp, gq, gr, gs, gt, gu, gv, gw, gx, gy, gz, gA, gB, gC int32
	var gD, gE, gF, gG, gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, al, gR int32
	var gS, gT, gU, gV, gW, gX, gY, gZ, am, g0, g1, g2, g3, g4, g5, g6 int32
	var g7, g8, g9, ha int32
	var c, hb, hc, bc, hd, he, hf, hg, hh, hi, hj, hk, hl, hm, hn, ho int64
	var hp, hq, bd, hr, hs, be, ht, hu, bf, hv, hw, bg, hx, hy, k, hz int64
	var hA, hB, hC, hD, hE, hF, hG, hH, hI, hJ, hK, hL, hM, hN, hO, bh int64
	var bi, hP, bj, hQ, hR, hS, hT, hU, hV, hW, hX, hY, hZ, h0, h1, l int64
	var h2, an, bk, h3, h4, ao, h5, h6, h7, h8, h9, ia, ib, ic, id, ie int64
	var ig, ih, ii, ij, ik, il, im, bl, in, io, ip, iq, ir, is, it, iu int64
	var iv, bm, iw, ix, iy, ap, N, bn, iz, iA, iB, iC, iD, iE, iF, iG int64
	var bo, bp, aq, ar, O, bq, iH, iI, iJ, iK, iL, iM, iN, br, iO, iP int64
	var iQ, iR, iS, iT, iU, iV, bs, iW, bt, bu, iX, iY, iZ, i0, i1, i2 int64
	var bv, bw, i3, i4, i5, i6, i7, i8, bx, by, bz, i9, ja, jb, jc, jd int64
	var je, jf, jg, jh, ji, jj, jk, jl, jm, jn, jo, jp, jq, bA, bB, jr int64
	var js, jt, ju, jv, jw, jx, jy, jz, jA, bC, bD, jB, jC, bE, jD, jE int64
	var jF, jG, jH, jI, jJ, jK, jL, jM, jN, jO, jP, bF, bG, jQ, jR, bH int64
	var jS, bI, jT, jU, bJ, jV, jW, bK, bL, jX, jY, jZ, j0, j1, j2, j3 int64
	var j4, j5, j6, j7, j8, as, j9, ka, kb, bM, kc, kd, bN, bO, ke, kf int64
	var kg, kh, bP, bQ, ki, kj, bR, bS, kk, kl, km, kn, ko, kp, kq, kr int64
	var ks, kt, at, ku, kv, kw, bT, kx, ky, bU, bV, kz, kA, kB, kC, bW int64
	var bX, kD, kE, bY, bZ, kF, kG, kH, kI, kJ, kK, kL, kM, kN, kO, kP int64
	var kQ, kR, kS, kT, kU, kV, kW, kX, kY, kZ, k0, k1, k2, k3, k4, k5 int64
	var k6, v, b0, k7, k8, b1, b2, b3, b4, k9, la, lb, lc, ld, le, P int64
	var lf, lg, lh, li, lj, lk, ll, lm, ln, lo, b5, b6, au, av, lp, lq int64
	var lr, ls, lt, lu, lv, lw, lx, ly, b7, lz, lA, lB, lC, lD, lE, lF int64
	var lG, lH, lI, lJ, lK, lL, lM, lN, lO, lP, b8, lQ, n, lR, lS, lT int64
	var lU, lV, lW, lX, lY, lZ, l2, l3, l4, l5, l6, l7, l8, l9, ma, b9 int64
	var ca, mb, cb, mc, md, me, mf, mg, mh, o, mi, mj, mk, ml, mm, mn int64
	var mo, mp, mq, mr, ms, mt, mu, mv, mw, mx, my, mz, mA, cc, cd, mB int64
	var ce, mC, mD, mE, mF, cf, cg, p, ch, ci, mG, mH, mI, mJ, cj, ck int64
	var mK, mL, mM, mN, cl, cm, mO, cn, mP, mQ, mR, mS, mT, co, mU, mV int64
	var cp, mW, mX, mY, mZ, cq, m0, m1, m2, m3, m4, m5, m6, m7, m8, m9 int64
	var na, nb, nc, nd, ne, nf, ng, nh, ni, nj, nk, nl, nm, nn, no, np int64
	var nq, nr, ns, nt, nu, nv, nw, nx, ny, nz, nA, nB, nC, nD, nE, nF int64
	var nG, nH, nI, nJ, nK, cr, nL, nM, nN, aw, Q, cs, nO, nP, nQ, nR int64
	var nS, nT, nU, nV, ct, cu, ax, ay, R, cv, nW, nX, nY, nZ, n0, n1 int64
	var n2, az, n3, n4, n5, n6, n7, n8, n9, oa, ob, cw, cx, oc, od, cy int64
	var oe, of, og, oh, oi, oj, ok, ol, om, on, cz, cA, oo, op, oq, or int64
	var os, ot, ou, ov, ow, ox, oy, oz, aA, oA, oB, oC, oD, oE, cB, cC int64
	var oF, oG, cD, cE, oH, oI, cF, oJ, oK, oL, oM, oN, oO, oP, oQ, oR int64
	var oS, oT, oU, oV, oW, oX, cG, cH, oY, oZ, o0, o1, aB, o2, o3, o4 int64
	var o5, o6, cI, cJ, cK, S, cL, o7, o8, cM, cN, o9, pa, pb, pc, pd int64
	var pe, pf, pg, ph, pi, T, cO, pj, pk, pl, pm, cP, pn, cQ, cR, po int64
	var pp, pq, pr, ps, pt, cS, cT, pu, pv, cU, pw, px, py, pz, pA, pB int64
	var pC, pD, pE, pF, pG, pH, pI, pJ, aC, pK, pL, pM, pN, pO, cV, cW int64
	var pP, pQ, pR, pS, aD, pT, pU, pV, aE, pW, pX, pY, cX, cY, pZ, p0 int64
	var p1, p2, p3, p4, cZ, c0, p5, p6, c1, c2, p7, p8, p9, qa, qb, qc int64
	var aF, qd, qe, qf, c3, c4, qg, qh, c5, c6, c7, c8, qi, qj, qk, ql int64
	var qm, qn, qo, qp, qq, qr, qs, qt, c9, da, qu, qv int64
	var f, qw, qx, qy, qz, qA, qB, qC, w, qD, qE, db, qF, aG, qG, dc float64
	var dd, qH, qI, qJ, qK, qL, qM, de, df, dg, dh, di, dj, dk, dl, qN float64
	var qO, qP, d, qQ, qR, qS, qT, x, qU, qV, qW, dm, dn, do, dp, dq float64
	var dr, ds, qX, qY, dt, du, qZ, q0, dv, dw, q1, q2, q3, dx, dy, dz float64
	var dA, dB, dC, q4, dD, dE float64
	dF = m.G0
	a = dF - 8976
	m.G0 = a
	if 33030144 <= uint32(a+4800) {
		goto K
	}
	dG = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(dG-(a+4800)) < 131073 {
		goto K
	}
	Fn1427(m, a+4800)
	b = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
K:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[70]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[73]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[74]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[86]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[87]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[88]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[89]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[90]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[94]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[99]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[100]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[101]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[102]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[103]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[104]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[105]))) = c
	hb = *(*int64)(unsafe.Add(b, _consts[106]))
	*(*int64)(unsafe.Add(b, uint32(a)+3848)) = hb
	hc = *(*int64)(unsafe.Add(b, _consts[107]))
	*(*int64)(unsafe.Add(b, uint32(a)+3840)) = hc
	*(*int64)(unsafe.Add(b, uint32(a)+3832)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3824)) = c
	Fn2475(m, a+4784, a+3840, a+3824)
	b = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	bc = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[70]))) = bc
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = bc
	e = *(*int32)(unsafe.Add(b, _consts[0]))
	f = float64(0)
aw:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[73]))) = f
	hd = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+3808)) = hd
	he = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+3816)) = he
	Fn3806(m, a+4736, a+3808, 371048, 1703240)
	b = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	dK = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[74])))
	if dK != 72 {
		goto ax
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = 1
	qw = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	dL = *(*int32)(unsafe.Add(b, uint32(e+base.I32_trunc_sat_f64_u(qw))))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[77]))) = base.F64_convert_i32_u(dL)
ay:
	hh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	if hh != 1 {
		goto L
	}
	hi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	if hi != 1 {
		goto L
	}
	qx = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[73])))
	qy = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[77])))
	if base.F64_lt(qx, qy) != 0 {
		goto M
	}
i:
	iM = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = iM
	iN = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+3152)) = iN
	Fn3806(m, a+4752, a+3152, 370832, 1703672)
	b = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	if 1 < uint64(br+-1) {
		goto az
	}
	dc = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[73])))
	dd = float64(0)
	if base.F64_gt(dc, dd)|base.F64_lt(dc, dd) == 1 {
		goto N
	}
f:
	jv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = jv
	jw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = jw
	Fn3806(m, a+6848, a+2864, 370808, 1704104)
	b = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	jx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = jx
	jy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[73]))) = jy
	jz = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = jz
	jA = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = jA
	Fn3806(m, a+6848, a+2848, 370808, 1704176)
	b = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[74]))) = bC
	bD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = bD
	jB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = jB
	jC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = jC
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = bD
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = bC
	Fn2471(m, a+6848, a+2832, a+2816)
	b = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[70]))) = bE
	jD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = jD
	if base.I32_wrap_i64(bE) != 0 {
		goto aA
	}
	qL = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	if base.I32_trunc_sat_f64_u(qL) == 0 {
		goto aB
	}
aA:
	eC = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if eC == 0 {
		goto aC
	}
	jE = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = jE
	jF = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = jF
	jG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = jG
	jH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = jH
	Fn1559(m, a+6848, a+2800, 370808, a+2784, 1704248, 1)
	b = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	jI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = jI
	jJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[73]))) = jJ
b:
	kN = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = kN
	kO = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = kO
	Fn3806(m, a+6848, a+2288, 371048, 1704824)
	b = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	kP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = kP
	kQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[73]))) = kQ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112]))) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[113]))) = 4690124765636067328
	if 33030144 <= uint32(a+6848) {
		goto O
	}
	e2 = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(e2-(a+6848)) < 131073 {
		goto O
	}
	Fn1427(m, a+6848)
	b = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
O:
	kR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = kR
	kS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = kS
	kT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = kT
	kU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = kU
	Fn2268(m, a+8960, a+2272, a+2256)
	b = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	kV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[114])))
	if kV != 1 {
		goto aD
	}
	qN = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[115])))
	if base.F64_eq(qN, float64(-1)) != 0 {
		goto j
	}
aD:
	kW = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = kW
	kX = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = kX
	Fn3806(m, a+6848, a+2240, 371048, 1704896)
	b = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	kY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[74]))) = kY
	kZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = kZ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112]))) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[113]))) = 4690125040513974272
	if 33030144 <= uint32(a+6848) {
		goto P
	}
	e6 = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(e6-(a+6848)) < 131073 {
		goto P
	}
	Fn1427(m, a+6848)
	b = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
P:
	k0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = k0
	k1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = k1
	k2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = k2
	k3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = k3
	Fn2268(m, a+8960, a+2224, a+2208)
	b = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	k4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[114])))
	if k4 != 1 {
		goto aE
	}
	qO = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[115])))
	if base.F64_eq(qO, float64(-1)) != 0 {
		goto j
	}
aE:
	k5 = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = k5
	k6 = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = k6
	Fn3806(m, a+6848, a+2192, 371048, 1704968)
	b = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[74]))) = v
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = b0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = v
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77]))) = b0
	if v == 0 {
		goto Q
	}
	if v != 7 {
		goto aF
	}
	qP = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[77])))
	if base.I32_trunc_sat_f64_u(qP) == 0 {
		goto Q
	}
aF:
	k7 = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = k7
	k8 = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = k8
	Fn3806(m, a+6848, a+2176, 371048, 1705040)
	b = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78]))) = b1
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79]))) = b2
	b3 = 4690125040513974272
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[116]))) = b3
	b4 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[117]))) = b4
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = b3
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = b4
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = b2
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = b1
	Fn2268(m, a+6848, a+2160, a+2144)
	b = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	k9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80]))) = k9
	la = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81]))) = la
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = 4607182418800017408
	if base.I32_wrap_i64(v) != 72 {
		goto aG
	}
	C = int32(*(*uint8)(unsafe.Add(b, _consts[68])))
	aS = 72
	aT = int32(*(*uint16)(unsafe.Add(b, uint32(C<<1)+uint32(_consts[64]))))
	ab = C * 12
	D = *(*int32)(unsafe.Add(b, uint32(ab)+uint32(_consts[65])))
	fc = *(*int32)(unsafe.Add(b, uint32(ab)+uint32(_consts[66])))
	if uint32(fc) <= uint32(D) {
		goto aH
	}
	*(*int32)(unsafe.Add(b, uint32(ab)+uint32(_consts[65]))) = D + aT
	fd = *(*int32)(unsafe.Add(b, _consts[67]))
	*(*uint8)(unsafe.Add(b, uint32(fd+int32(uint32(D)>>4)))) = uint8(aS)
	E = D
aI:
	ac = e + E
	*(*int64)(unsafe.Add(b, uint32(ac)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(ac)+4)) = E + 16
	*(*int32)(unsafe.Add(b, uint32(ac))) = 0
	aU = 72
	aV = int32(*(*uint16)(unsafe.Add(b, uint32(C<<1)+uint32(_consts[64]))))
	ad = C * 12
	F = *(*int32)(unsafe.Add(b, uint32(ad)+uint32(_consts[65])))
	ff = *(*int32)(unsafe.Add(b, uint32(ad)+uint32(_consts[66])))
	if uint32(ff) <= uint32(F) {
		goto aJ
	}
	*(*int32)(unsafe.Add(b, uint32(ad)+uint32(_consts[65]))) = F + aV
	fg = *(*int32)(unsafe.Add(b, _consts[67]))
	*(*uint8)(unsafe.Add(b, uint32(fg+int32(uint32(F)>>4)))) = uint8(aU)
	q = F
aK:
	G = e + q
	*(*int64)(unsafe.Add(b, uint32(G)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(G)+4)) = q + 16
	aW = 0
	*(*int32)(unsafe.Add(b, uint32(G))) = aW
	lb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = lb
	lc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = lc
	Fn3768(m, q, aW, a+2048)
	b = m.M
	ld = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = ld
	le = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = le
	Fn3768(m, q, 1, a+2032)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(G))) = 2
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[118]))) = base.F64_convert_i32_u(E)
	P = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119]))) = P
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[120]))) = P
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[121]))) = base.F64_convert_i32_u(q)
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = P
	lf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = lf
	lg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = lg
	lh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = lh
	li = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = li
	lj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = lj
	lk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = lk
	ll = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = ll
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = P
	lm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = lm
	Fn1935(m, a+6848, a+2016, a+2000, a+1984, a+1968, a+1952)
	b = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	ln = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = ln
	lo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85]))) = lo
j:
	H = int32(*(*uint8)(unsafe.Add(b, _consts[68])))
	d = float64(0)
k:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[73]))) = d
	lx = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = lx
	ly = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = ly
	Fn3806(m, a+6848, a+1936, 371048, 1705112)
	b = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[74]))) = b7
	lz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = lz
	if base.I32_wrap_i64(b7) != 72 {
		goto aL
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = 1
	qQ = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	fm = *(*int32)(unsafe.Add(b, uint32(e+base.I32_trunc_sat_f64_u(qQ))))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[77]))) = base.F64_convert_i32_u(fm)
aM:
	lE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	if lE != 1 {
		goto R
	}
	lF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	if lF != 1 {
		goto R
	}
	qR = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[73])))
	qS = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[77])))
	if base.F64_lt(qR, qS) != 0 {
		goto S
	}
aN:
	n1 = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = n1
	n2 = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = n2
	Fn3806(m, a+6848, a+1872, 370912, 1705616)
	b = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = az
	n3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[73]))) = n3
	if 1 < uint64(az+-1) {
		goto aO
	}
	dn = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[73])))
	do = float64(0)
	if base.F64_gt(dn, do)|base.F64_lt(dn, do) == 1 {
		goto T
	}
c:
	oy = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = oy
	oz = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = oz
	Fn3806(m, a+6848, a+1664, 370832, 1706048)
	b = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = aA
	oA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[73]))) = oA
	if 1 < uint64(aA+-1) {
		goto aP
	}
	dr = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[73])))
	ds = float64(0)
	if base.F64_gt(dr, ds)|base.F64_lt(dr, ds) == 1 {
		goto U
	}
d:
	qs = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = qs
	qt = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = qt
	Fn3806(m, a+6848, a+832, 371048, 1706768)
	b = m.M
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = c9
	da = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[73]))) = da
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = da
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = c9
	Fn2325(m, a+6848, a+816)
	b = m.M
	g9 = m.ExcPending
	if g9 == 0 {
		qu = *(*int64)(unsafe.Add(b, uint32(l1)+8))
		*(*int64)(unsafe.Add(b, uint32(l0)+8)) = qu
		qv = *(*int64)(unsafe.Add(b, uint32(l1)))
		*(*int64)(unsafe.Add(b, uint32(l0))) = qv
		m.G0 = a + 8976
		return
	}
a:
	return
aQ:
	Fn3694(m, 42, 363568)
	b = m.M
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	bo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[88]))) = bo
	bp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[89]))) = bp
	*(*int64)(unsafe.Add(b, uint32(a)+3328)) = bp
	*(*int64)(unsafe.Add(b, uint32(a)+3336)) = bo
	Fn3806(m, a+6848, a+3328, 495608, 1719952)
	b = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[90]))) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91]))) = ar
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = f
	O = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[94]))) = O
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93]))) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92]))) = aq
	bq = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[122]))) = bq
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[123]))) = O
	*(*int64)(unsafe.Add(b, uint32(a)+3312)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+3320)) = aq
	iH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(b, uint32(a)+3296)) = iH
	iI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+3304)) = iI
	*(*int64)(unsafe.Add(b, uint32(a)+3288)) = O
	iJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+3280)) = iJ
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+3264)) = bq
	Fn2469(m, a+6848, a+3312, a+3296, a+3280, a+3264)
	b = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	iK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80]))) = iK
	iL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81]))) = iL
	goto i
ax:
	hf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(b, uint32(a)+3800)) = hf
	hg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+3792)) = hg
	Fn2465(m, a+4720, a+3792)
	b = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	goto ay
M:
	hn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+3752)) = hn
	ho = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(b, uint32(a)+3744)) = ho
	Fn3806(m, a+4704, a+3744, 370864, 1703312)
	b = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	hp = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+3736)) = hp
	hq = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+3728)) = hq
	Fn3806(m, a+4688, a+3728, 370808, 1703384)
	b = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[80])))
	if U < 6 {
		goto l
	}
	qz = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[81])))
	if base.B2i32(U == 7)&base.B2i32(base.I32_trunc_sat_f64_u(qz) == 0) != 0 {
		goto l
	}
	if U|128 == 195 {
		goto l
	}
	bd = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124]))) = bd
	hr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(b, uint32(a)+3712)) = hr
	hs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(b, uint32(a)+3720)) = hs
	be = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125]))) = be
	*(*int64)(unsafe.Add(b, uint32(a)+3696)) = be
	*(*int64)(unsafe.Add(b, uint32(a)+3704)) = bd
	Fn1765(m, a+4672, a+3712, a+3696)
	b = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
aS:
	bf = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[126]))) = bf
	hv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+3680)) = hv
	hw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(b, uint32(a)+3688)) = hw
	bg = 4690118031127347200
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[127]))) = bg
	*(*int64)(unsafe.Add(b, uint32(a)+3664)) = bg
	*(*int64)(unsafe.Add(b, uint32(a)+3672)) = bf
	Fn1710(m, a+4656, a+3680, a+3664)
	b = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	hx = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+3656)) = hx
	hy = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+3648)) = hy
	Fn3806(m, a+4640, a+3648, 371048, 1703456)
	b = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[88]))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[89]))) = f
	aH = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[86])))
	if aH != 72 {
		goto aT
	}
	if base.F64_gt(f, float64(-1)) == 0 {
		goto V
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto V
	}
	g = base.I32_trunc_sat_f64_u(f)
aU:
	if 2147483646 < uint32(g) {
		goto W
	}
	if base.F64_ne(f, base.F64_convert_i32_u(g)) != 0 {
		goto W
	}
	qA = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[87])))
	aJ = base.I32_trunc_sat_f64_u(qA)
	V = e + aJ
	dU = *(*int32)(unsafe.Add(b, uint32(V)))
	if uint32(dU) <= uint32(g) {
		goto m
	}
	dV = *(*int32)(unsafe.Add(b, uint32(V)+8))
	if uint32(dV) <= uint32(g) {
		goto m
	}
	dW = *(*int32)(unsafe.Add(b, uint32(V)+4))
	k = *(*int64)(unsafe.Add(b, uint32(e+dW+g<<3)))
	if k == 0 {
		goto m
	}
	if 18444492273895866367 < uint64(k) {
		goto aV
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111]))) = k
n:
	bi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92]))) = bi
	hP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93]))) = hP
	if base.I32_wrap_i64(bi) != 0 {
		goto aW
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[128]))) = base.F64_convert_i32_u(aJ)
	bj = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[129]))) = bj
	*(*int64)(unsafe.Add(b, uint32(a)+3544)) = bj
	hQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(b, uint32(a)+3536)) = hQ
	Fn2157(m, a+4592, a+3536, g)
	b = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
aW:
	hR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[90]))) = hR
	hS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91]))) = hS
o:
	hT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	if hT != 1 {
		goto X
	}
	hU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[90])))
	if hU != 1 {
		goto X
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92]))) = 1
	qB = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[85])))
	qC = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[91])))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[93]))) = base.F64_add(qB, qC)
aX:
	aK = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	if aK != 72 {
		goto aY
	}
	h1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	if h1 != 1 {
		goto p
	}
	w = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[93])))
	if base.F64_gt(w, float64(-1)) == 0 {
		goto Y
	}
	if base.F64_lt(w, float64(4.294967296e+09)) == 0 {
		goto Y
	}
	h = base.I32_trunc_sat_f64_u(w)
aZ:
	if 2147483646 < uint32(h) {
		goto Z
	}
	if base.F64_ne(w, base.F64_convert_i32_u(h)) != 0 {
		goto Z
	}
	qD = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[79])))
	aM = base.I32_trunc_sat_f64_u(qD)
	W = e + aM
	d2 = *(*int32)(unsafe.Add(b, uint32(W)))
	if uint32(d2) <= uint32(h) {
		goto g
	}
	d3 = *(*int32)(unsafe.Add(b, uint32(W)+8))
	if uint32(d3) <= uint32(h) {
		goto g
	}
	d4 = *(*int32)(unsafe.Add(b, uint32(W)+4))
	l = *(*int64)(unsafe.Add(b, uint32(e+d4+h<<3)))
	if l == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(l) {
		goto a0
	}
	ao = 1
	aG = base.F64_reinterpret_i64(l)
aa:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[94]))) = ao
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = aG
q:
	bl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[70]))) = bl
	in = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = in
	if base.I32_wrap_i64(bl) != 0 {
		goto a1
	}
	qG = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	if base.I32_trunc_sat_f64_u(qG) == 0 {
		goto a2
	}
a1:
	d9 = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if d9 == 0 {
		goto aQ
	}
	io = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+3376)) = io
	ip = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+3384)) = ip
	iq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+3360)) = iq
	ir = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(b, uint32(a)+3368)) = ir
	Fn1559(m, a+6848, a+3376, 370808, a+3360, 1703528, 1)
	b = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	is = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78]))) = is
	it = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79]))) = it
	iu = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+3344)) = iu
	iv = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+3352)) = iv
	Fn3806(m, a+6848, a+3344, 371048, 1703600)
	b = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78]))) = bm
	iw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79]))) = iw
	if base.I32_wrap_i64(bm) != 72 {
		goto aR
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82]))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = f
	y = int32(*(*uint8)(unsafe.Add(b, _consts[68])))
	aN = 72
	aO = int32(*(*uint16)(unsafe.Add(b, uint32(y<<1)+uint32(_consts[64]))))
	X = y * 12
	z = *(*int32)(unsafe.Add(b, uint32(X)+uint32(_consts[65])))
	ec = *(*int32)(unsafe.Add(b, uint32(X)+uint32(_consts[66])))
	if uint32(ec) <= uint32(z) {
		goto a3
	}
	*(*int32)(unsafe.Add(b, uint32(X)+uint32(_consts[65]))) = z + aO
	ed = *(*int32)(unsafe.Add(b, _consts[67]))
	*(*uint8)(unsafe.Add(b, uint32(ed+int32(uint32(z)>>4)))) = uint8(aN)
	A = z
a4:
	Y = e + A
	*(*int64)(unsafe.Add(b, uint32(Y)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(Y)+4)) = A + 16
	*(*int32)(unsafe.Add(b, uint32(Y))) = 0
	aP = 72
	aQ = int32(*(*uint16)(unsafe.Add(b, uint32(y<<1)+uint32(_consts[64]))))
	Z = y * 12
	B = *(*int32)(unsafe.Add(b, uint32(Z)+uint32(_consts[65])))
	ef = *(*int32)(unsafe.Add(b, uint32(Z)+uint32(_consts[66])))
	if uint32(ef) <= uint32(B) {
		goto a5
	}
	*(*int32)(unsafe.Add(b, uint32(Z)+uint32(_consts[65]))) = B + aQ
	eg = *(*int32)(unsafe.Add(b, _consts[67]))
	*(*uint8)(unsafe.Add(b, uint32(eg+int32(uint32(B)>>4)))) = uint8(aP)
	r = B
a6:
	s = e + r
	*(*int64)(unsafe.Add(b, uint32(s)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(s)+4)) = r + 16
	aR = 0
	*(*int32)(unsafe.Add(b, uint32(s))) = aR
	ix = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(b, uint32(a)+3256)) = ix
	iy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+3248)) = iy
	Fn3768(m, r, aR, a+3248)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(s))) = 2
	ap = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(s)+24)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[130]))) = ap
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[131]))) = base.F64_convert_i32_u(A)
	N = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[132]))) = N
	bn = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[133]))) = bn
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[134]))) = N
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[135]))) = base.F64_convert_i32_u(r)
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = bn
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = N
	iz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(b, uint32(a)+3232)) = iz
	iA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = iA
	iB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+3216)) = iB
	iC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = iC
	*(*int64)(unsafe.Add(b, uint32(a)+3200)) = ap
	iD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(b, uint32(a)+3184)) = iD
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = N
	iE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = iE
	Fn1935(m, a+6848, a+3232, a+3216, a+3200, a+3184, a+3168)
	b = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	iF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80]))) = iF
	iG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81]))) = iG
	goto i
L:
	hj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+3784)) = hj
	hk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(b, uint32(a)+3776)) = hk
	hl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(b, uint32(a)+3760)) = hl
	hm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+3768)) = hm
	dN = Fn3800(m, a+3776, a+3760)
	b = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	if dN != -1 {
		goto i
	}
	goto M
l:
	ht = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82]))) = ht
	hu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = hu
	goto aS
m:
	bh = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110]))) = bh
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111]))) = bh
	goto n
aT:
	if aH&-129 != 67 {
		goto a7
	}
	hD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(b, uint32(a)+3600)) = hD
	hE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(b, uint32(a)+3608)) = hE
	hF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(b, uint32(a)+3584)) = hF
	hG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(b, uint32(a)+3592)) = hG
	Fn1679(m, a+6848, a+3600, a+3584)
	b = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	hH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[90]))) = hH
	hI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91]))) = hI
	goto o
V:
	if base.F64_gt(f, float64(0)) != 0 {
		goto a8
	}
	aI = 0
a9:
	g = aI
	goto aU
a8:
	aI = -1
	goto a9
W:
	hz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(b, uint32(a)+3576)) = hz
	hA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(b, uint32(a)+3568)) = hA
	hB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(b, uint32(a)+3552)) = hB
	hC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(b, uint32(a)+3560)) = hC
	Fn2471(m, a+4608, a+3568, a+3552)
	b = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	goto o
aV:
	if k&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[111]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto n
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110]))) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[111]))) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto n
a7:
	hJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(b, uint32(a)+3632)) = hJ
	hK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(b, uint32(a)+3640)) = hK
	hL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(b, uint32(a)+3616)) = hL
	hM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(b, uint32(a)+3624)) = hM
	Fn2471(m, a+6848, a+3632, a+3616)
	b = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	hN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[90]))) = hN
	hO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91]))) = hO
	goto o
X:
	hV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(b, uint32(a)+3520)) = hV
	hW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+3528)) = hW
	hX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(b, uint32(a)+3504)) = hX
	hY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(b, uint32(a)+3512)) = hY
	Fn1974(m, a+6848, a+3520, a+3504)
	b = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	hZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92]))) = hZ
	h0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93]))) = h0
	goto aX
p:
	ih = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(b, uint32(a)+3456)) = ih
	ii = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+3464)) = ii
	ij = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(b, uint32(a)+3440)) = ij
	ik = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+3448)) = ik
	Fn2471(m, a+6848, a+3456, a+3440)
	b = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	il = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[94]))) = il
	im = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = im
	goto q
aY:
	if aK&-129 != 67 {
		goto p
	}
	h9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	if h9 != 1 {
		goto p
	}
	ia = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(b, uint32(a)+3488)) = ia
	ib = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+3496)) = ib
	ic = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(b, uint32(a)+3472)) = ic
	id = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+3480)) = id
	Fn1679(m, a+6848, a+3488, a+3472)
	b = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	ie = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[94]))) = ie
	ig = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = ig
	goto q
Y:
	if base.F64_gt(w, float64(0)) != 0 {
		goto ba
	}
	aL = 0
bb:
	h = aL
	goto aZ
ba:
	aL = -1
	goto bb
Z:
	h5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+3432)) = h5
	h6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(b, uint32(a)+3424)) = h6
	h7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(b, uint32(a)+3408)) = h7
	h8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(b, uint32(a)+3416)) = h8
	Fn2471(m, a+4576, a+3424, a+3408)
	b = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	goto q
g:
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[136]))) = base.F64_convert_i32_u(aM)
	bk = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[137]))) = bk
	*(*int64)(unsafe.Add(b, uint32(a)+3400)) = bk
	h3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(b, uint32(a)+3392)) = h3
	Fn2157(m, a+6848, a+3392, h)
	b = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	h4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	qF = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	ao = h4
	aG = qF
	goto aa
a0:
	if l&4398046511104 == 0 {
		goto bc
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110]))) = 4
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[111]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
	h2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	qE = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	an = h2
	db = qE
bd:
	if base.I32_wrap_i64(an) != 0 {
		ao = an
		aG = db
		goto aa
	}
	goto g
bc:
	an = int64(uint64(l)>>43) & 255
	db = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto bd
a2:
	f = base.F64_add(f, float64(1))
	goto aw
a3:
	ee = Fn3696(m, aO, aN)
	b = m.M
	A = ee
	goto a4
a5:
	eh = Fn3696(m, aQ, aP)
	b = m.M
	r = eh
	goto a6
be:
	Fn3694(m, 42, 363568)
	b = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	iQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(b, uint32(a)+3120)) = iQ
	iR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = iR
	Fn3806(m, a+6848, a+3120, 370880, 1703744)
	b = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	iS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[74]))) = iS
	iT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = iT
	iU = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = iU
	iV = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = iV
	Fn3806(m, a+6848, a+3104, 370808, 1703816)
	b = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = bs
	iW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77]))) = iW
	aa = base.I32_wrap_i64(bs)
	if aa < 6 {
		goto r
	}
	qH = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[77])))
	if base.B2i32(aa == 7)&base.B2i32(base.I32_trunc_sat_f64_u(qH) == 0) != 0 {
		goto r
	}
	if aa|128 == 195 {
		goto r
	}
	bt = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[138]))) = bt
	bu = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[139]))) = bu
	iX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(b, uint32(a)+3088)) = iX
	iY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = iY
	*(*int64)(unsafe.Add(b, uint32(a)+3072)) = bt
	*(*int64)(unsafe.Add(b, uint32(a)+3080)) = bu
	Fn1765(m, a+6848, a+3088, a+3072)
	b = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	iZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78]))) = iZ
	i0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79]))) = i0
bf:
	bv = 4690118031127347200
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[140]))) = bv
	bw = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[141]))) = bw
	i3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = i3
	i4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = i4
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = bv
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = bw
	Fn1710(m, a+6848, a+3056, a+3040)
	b = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	i5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80]))) = i5
	i6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81]))) = i6
	i7 = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+3024)) = i7
	i8 = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = i8
	Fn3806(m, a+6848, a+3024, 370832, 1703888)
	b = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82]))) = bx
	by = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = by
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = by
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = bx
	Fn2371(m, a+6848, a+3008)
	b = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = bz
	i9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85]))) = i9
	ja = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80])))
	if ja != 1 {
		goto ab
	}
	if bz != 1 {
		goto ab
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[86]))) = 1
	qI = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[81])))
	qJ = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[85])))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[87]))) = base.F64_add(qI, qJ)
bg:
	jh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = jh
	ji = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = ji
	jj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = jj
	jk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = jk
	Fn2471(m, a+4768, a+2960, a+2944)
	b = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	ev = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[70])))
	if ev != 0 {
		goto bh
	}
	qK = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	if base.I32_trunc_sat_f64_u(qK) == 0 {
		goto f
	}
bh:
	ew = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if ew == 0 {
		goto be
	}
	jl = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+2928)) = jl
	jm = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = jm
	jn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+2912)) = jn
	jo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(b, uint32(a)+2920)) = jo
	Fn1559(m, a+6848, a+2928, 370808, a+2912, 1703960, 1)
	b = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	jp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[74]))) = jp
	jq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = jq
	bA = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[142]))) = bA
	bB = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[143]))) = bB
	jr = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	js = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+2880)) = bB
	*(*int64)(unsafe.Add(b, uint32(a)+2888)) = bA
	*(*int64)(unsafe.Add(b, uint32(a)+2896)) = js
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = jr
	Fn1559(m, a+6848, a+2896, 370832, a+2880, 1704032, 1)
	b = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	jt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[74]))) = jt
	ju = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = ju
	goto f
az:
	if br == 0 {
		goto f
	}
	iO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = iO
	iP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(b, uint32(a)+3136)) = iP
	em = Fn3680(m, a+3136)
	b = m.M
	if em == 0 {
		goto f
	}
	goto N
r:
	i1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78]))) = i1
	i2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79]))) = i2
	goto bf
ab:
	jb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(b, uint32(a)+2992)) = jb
	jc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = jc
	jd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = jd
	je = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = je
	Fn1974(m, a+6848, a+2992, a+2976)
	b = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	jf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[86]))) = jf
	jg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[87]))) = jg
	goto bg
aC:
	Fn3694(m, 42, 363568)
	b = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	Fn3694(m, 42, 363568)
	b = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	Fn3694(m, 42, 363568)
	b = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	Fn3694(m, 42, 363568)
	b = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	jK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = jK
	jL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = jL
	Fn3806(m, a+6848, a+2768, 370816, 1704320)
	b = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	jM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = jM
	jN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[73]))) = jN
	jO = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = jO
	jP = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = jP
	Fn3806(m, a+6848, a+2752, 370808, 1704392)
	b = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[74]))) = bF
	bG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = bG
	jQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = jQ
	jR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = jR
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = bG
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = bF
	Fn2471(m, a+6848, a+2736, a+2720)
	b = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[70]))) = bH
	jS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = jS
	if base.I32_wrap_i64(bH) != 0 {
		goto bl
	}
	qM = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	if base.I32_trunc_sat_f64_u(qM) == 0 {
		goto b
	}
bl:
	bI = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[144]))) = bI
	jT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = jT
	jU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = jU
	bJ = 4690118031127347200
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[145]))) = bJ
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = bJ
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = bI
	Fn2240(m, a+4560, a+2704, a+2688)
	b = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	jV = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = jV
	jW = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[73]))) = jW
	bK = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[146]))) = bK
	bL = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[147]))) = bL
	jX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = jX
	jY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = jY
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = bK
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = bL
	Fn2471(m, a+6848, a+2672, a+2656)
	b = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	jZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[74]))) = jZ
	j0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = j0
	eJ = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	if eJ == 0 {
		goto bi
	}
	j1 = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = j1
	j2 = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = j2
	j3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = j3
	j4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = j4
	Fn1559(m, a+6848, a+2640, 370808, a+2624, 1704464, 1)
	b = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	j5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = j5
	j6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77]))) = j6
	j7 = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = j7
	j8 = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = j8
	Fn3806(m, a+6848, a+2608, 370912, 1704536)
	b = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = as
	j9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[73]))) = j9
	if 1 < uint64(as+-1) {
		goto bm
	}
	de = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[73])))
	df = float64(0)
	if base.F64_gt(de, df)|base.F64_lt(de, df) != 1 {
		goto s
	}
e:
	ks = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = ks
	kt = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = kt
	Fn3806(m, a+6848, a+2448, 370832, 1704680)
	b = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = at
	ku = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[73]))) = ku
	if 1 < uint64(at+-1) {
		goto bn
	}
	di = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[73])))
	dj = float64(0)
	if base.F64_gt(di, dj)|base.F64_lt(di, dj) != 1 {
		goto t
	}
	goto b
s:
	bM = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[148]))) = bM
	kc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = kc
	kd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = kd
	bN = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[149]))) = bN
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = bN
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = bM
	Fn2471(m, a+4256, a+2576, a+2560)
	b = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[150])))
	if 1 < uint64(bO+-1) {
		goto bo
	}
	dg = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[151])))
	dh = float64(0)
	if base.F64_gt(dg, dh)|base.F64_lt(dg, dh) == 1 {
		goto ac
	}
	goto e
bm:
	if as == 0 {
		goto s
	}
	ka = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = ka
	kb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = kb
	eM = Fn3680(m, a+2592)
	b = m.M
	if eM != 0 {
		goto e
	}
	goto s
ac:
	kg = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[74]))) = kg
	kh = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = kh
	bP = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[152]))) = bP
	bQ = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[153]))) = bQ
	ki = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = ki
	kj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = kj
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = bP
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = bQ
	Fn2471(m, a+6848, a+2528, a+2512)
	b = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = bR
	bS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77]))) = bS
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = bS
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = bR
	Fn2370(m, a+6848, a+2496)
	b = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	kk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78]))) = kk
	kl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79]))) = kl
	eR = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[74])))
	if eR == 0 {
		goto bj
	}
	km = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = km
	kn = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = kn
	ko = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = ko
	kp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = kp
	Fn1559(m, a+6848, a+2480, 370912, a+2464, 1704608, 1)
	b = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	kq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80]))) = kq
	kr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81]))) = kr
	goto e
bo:
	if bO == 0 {
		goto e
	}
	ke = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = ke
	kf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = kf
	eO = Fn3680(m, a+2544)
	b = m.M
	if eO == 0 {
		goto e
	}
	goto ac
t:
	bT = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[154]))) = bT
	kx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = kx
	ky = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = ky
	bU = 4611686018427387904
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[155]))) = bU
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = bU
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = bT
	Fn2471(m, a+4208, a+2416, a+2400)
	b = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	bV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[156])))
	if 1 < uint64(bV+-1) {
		goto bp
	}
	dk = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[157])))
	dl = float64(0)
	if base.F64_gt(dk, dl)|base.F64_lt(dk, dl) == 1 {
		goto ad
	}
	goto b
bn:
	if at == 0 {
		goto t
	}
	kv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = kv
	kw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = kw
	eU = Fn3680(m, a+2432)
	b = m.M
	if eU != 0 {
		goto b
	}
	goto t
ad:
	kB = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[74]))) = kB
	kC = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = kC
	bW = 4611686018427387904
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[158]))) = bW
	bX = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[159]))) = bX
	kD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = kD
	kE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = kE
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = bW
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = bX
	Fn2471(m, a+6848, a+2368, a+2352)
	b = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	bY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = bY
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77]))) = bZ
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = bZ
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = bY
	Fn2370(m, a+6848, a+2336)
	b = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	kF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78]))) = kF
	kG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79]))) = kG
	eZ = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[74])))
	if eZ == 0 {
		goto bk
	}
	kH = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = kH
	kI = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = kI
	kJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = kJ
	kK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = kK
	Fn1559(m, a+6848, a+2320, 370832, a+2304, 1704752, 1)
	b = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	kL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80]))) = kL
	kM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81]))) = kM
	goto b
bp:
	if bV == 0 {
		goto b
	}
	kz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = kz
	kA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = kA
	eW = Fn3680(m, a+2384)
	b = m.M
	if eW == 0 {
		goto b
	}
	goto ad
Q:
	Fn3694(m, 42, 371464)
	b = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[88]))) = b5
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[89]))) = b6
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = b6
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = b5
	Fn3806(m, a+6848, a+2128, 495608, 1720024)
	b = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[90]))) = au
	av = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91]))) = av
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93]))) = av
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92]))) = au
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = au
	lp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = lp
	lq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = lq
	lr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = lr
	ls = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = ls
	lt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = lt
	lu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = lu
	Fn2469(m, a+6848, a+2112, a+2096, a+2080, a+2064)
	b = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	lv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = lv
	lw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85]))) = lw
	goto j
aH:
	fe = Fn3696(m, aT, aS)
	b = m.M
	E = fe
	goto aI
aJ:
	fh = Fn3696(m, aV, aU)
	b = m.M
	q = fh
	goto aK
bq:
	Fn3694(m, 42, 363568)
	b = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
br:
	Fn3694(m, 42, 363568)
	b = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	lA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = lA
	lB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = lB
	Fn2465(m, a+6848, a+1920)
	b = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	lC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = lC
	lD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77]))) = lD
	goto aM
S:
	lK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = lK
	lL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = lL
	Fn3806(m, a+6848, a+800, 370896, 1705184)
	b = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	lM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78]))) = lM
	lN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79]))) = lN
	lO = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = lO
	lP = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = lP
	Fn3806(m, a+6848, a+784, 371048, 1705256)
	b = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80]))) = b8
	lQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81]))) = lQ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82]))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = d
	aX = base.I32_wrap_i64(b8)
	if aX != 72 {
		goto bs
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto ae
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto ae
	}
	i = base.I32_trunc_sat_f64_u(d)
bt:
	if 2147483646 < uint32(i) {
		goto af
	}
	if base.F64_ne(d, base.F64_convert_i32_u(i)) != 0 {
		goto af
	}
	qT = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[81])))
	aZ = base.I32_trunc_sat_f64_u(qT)
	ae = e + aZ
	fs = *(*int32)(unsafe.Add(b, uint32(ae)))
	if uint32(fs) <= uint32(i) {
		goto u
	}
	ft = *(*int32)(unsafe.Add(b, uint32(ae)+8))
	if uint32(ft) <= uint32(i) {
		goto u
	}
	fu = *(*int32)(unsafe.Add(b, uint32(ae)+4))
	n = *(*int64)(unsafe.Add(b, uint32(e+fu+i<<3)))
	if n == 0 {
		goto u
	}
	if 18444492273895866367 < uint64(n) {
		goto bu
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111]))) = n
v:
	ca = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[86]))) = ca
	mb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[87]))) = mb
	if base.I32_wrap_i64(ca) != 0 {
		goto bv
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[28]))) = base.F64_convert_i32_u(aZ)
	cb = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[160]))) = cb
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = cb
	mc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = mc
	Fn2157(m, a+6848, a+672, i)
	b = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	md = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[86]))) = md
	me = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[87]))) = me
bv:
	mf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = mf
	mg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85]))) = mg
w:
	a0 = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	if a0 != 72 {
		goto bw
	}
	mh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	if mh != 1 {
		goto x
	}
	x = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[85])))
	if base.F64_gt(x, float64(-1)) == 0 {
		goto ag
	}
	if base.F64_lt(x, float64(4.294967296e+09)) == 0 {
		goto ag
	}
	j = base.I32_trunc_sat_f64_u(x)
bx:
	if 2147483646 < uint32(j) {
		goto ah
	}
	if base.F64_ne(x, base.F64_convert_i32_u(j)) != 0 {
		goto ah
	}
	qU = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[79])))
	a2 = base.I32_trunc_sat_f64_u(qU)
	af = e + a2
	fz = *(*int32)(unsafe.Add(b, uint32(af)))
	if uint32(fz) <= uint32(j) {
		goto y
	}
	fA = *(*int32)(unsafe.Add(b, uint32(af)+8))
	if uint32(fA) <= uint32(j) {
		goto y
	}
	fB = *(*int32)(unsafe.Add(b, uint32(af)+4))
	o = *(*int64)(unsafe.Add(b, uint32(e+fB+j<<3)))
	if o == 0 {
		goto y
	}
	if 18444492273895866367 < uint64(o) {
		goto by
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111]))) = o
z:
	cd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[88]))) = cd
	mB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[89]))) = mB
	if base.I32_wrap_i64(cd) != 0 {
		goto bz
	}
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[27]))) = base.F64_convert_i32_u(a2)
	ce = 72
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = ce
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = ce
	mC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = mC
	Fn2157(m, a+4624, a+560, j)
	b = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
bz:
	mD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[86]))) = mD
	mE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[87]))) = mE
A:
	mF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = mF
	cf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[70]))) = cf
	qV = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	ag = base.I32_trunc_sat_f64_u(qV)
	cg = cf & 4294967295
	if cg != 0 {
		goto bA
	}
	if ag == 0 {
		dm = d
		goto ai
	}
bA:
	a3 = base.I32_wrap_i64(cg)
	if a3 != 72 {
		goto bB
	}
	ah = e + ag
	fG = *(*int32)(unsafe.Add(b, uint32(ah)))
	if fG == 0 {
		goto B
	}
	fH = *(*int32)(unsafe.Add(b, uint32(ah)+8))
	if fH == 0 {
		goto B
	}
	fI = *(*int32)(unsafe.Add(b, uint32(ah)+4))
	p = *(*int64)(unsafe.Add(b, uint32(e+fI)))
	if p == 0 {
		goto B
	}
	if 18444492273895866367 < uint64(p) {
		goto bC
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111]))) = p
C:
	cm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80]))) = cm
	mO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81]))) = mO
	if base.I32_wrap_i64(cm) != 0 {
		goto bD
	}
	*(*float64)(unsafe.Add(b, uint32(a)+4080)) = base.F64_convert_i32_u(ag)
	cn = 72
	*(*int64)(unsafe.Add(b, uint32(a)+4088)) = cn
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = cn
	mP = *(*int64)(unsafe.Add(b, uint32(a)+4080))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = mP
	Fn2157(m, a+6848, a+480, 0)
	b = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	mQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80]))) = mQ
	mR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81]))) = mR
bD:
	mS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78]))) = mS
	mT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79]))) = mT
aj:
	co = 1
	*(*int64)(unsafe.Add(b, uint32(a)+4040)) = co
	mU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = mU
	mV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = mV
	cp = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+4032)) = cp
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = cp
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = co
	Fn2470(m, a+4544, a+464, a+448)
	b = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	mW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = mW
	mX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = mX
	fN = Fn3786(m, a+432, 371512, 1)
	b = m.M
	if fN == 0 {
		goto bE
	}
	mY = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = mY
	mZ = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = mZ
	Fn3806(m, a+6848, a+416, 371048, 1705328)
	b = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	cq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78]))) = cq
	m0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79]))) = m0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80]))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[81]))) = d
	a4 = base.I32_wrap_i64(cq)
	if a4 == 72 {
		goto bF
	}
	if a4 != 0 {
		goto bG
	}
	Fn3694(m, 42, 363568)
	b = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	lG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = lG
	lH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = lH
	lI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = lI
	lJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = lJ
	fo = Fn3800(m, a+1904, a+1888)
	b = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	if fo != -1 {
		goto aN
	}
	goto S
u:
	b9 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110]))) = b9
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111]))) = b9
	goto v
bs:
	if aX&-129 != 67 {
		goto bH
	}
	lX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = lX
	lY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = lY
	lZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = lZ
	l2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = l2
	Fn1679(m, a+6848, a+736, a+720)
	b = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	l3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = l3
	l4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85]))) = l4
	goto w
ae:
	if base.F64_gt(d, float64(0)) != 0 {
		goto bI
	}
	aY = 0
bJ:
	i = aY
	goto bt
bI:
	aY = -1
	goto bJ
af:
	lR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = lR
	lS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = lS
	lT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = lT
	lU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = lU
	Fn2471(m, a+6848, a+704, a+688)
	b = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	lV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = lV
	lW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85]))) = lW
	goto w
bu:
	if n&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[111]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto v
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110]))) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[111]))) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto v
bH:
	l5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = l5
	l6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = l6
	l7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = l7
	l8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = l8
	Fn2471(m, a+6848, a+768, a+752)
	b = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	l9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = l9
	ma = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85]))) = ma
	goto w
y:
	cc = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110]))) = cc
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111]))) = cc
	goto z
x:
	mv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = mv
	mw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = mw
	mx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = mx
	my = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = my
	Fn2471(m, a+6848, a+624, a+608)
	b = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	mz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[86]))) = mz
	mA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[87]))) = mA
	goto A
bw:
	if a0&-129 != 67 {
		goto x
	}
	mo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	if mo != 1 {
		goto x
	}
	mp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = mp
	mq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = mq
	mr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = mr
	ms = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = ms
	Fn1679(m, a+6848, a+656, a+640)
	b = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	mt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[86]))) = mt
	mu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[87]))) = mu
	goto A
ag:
	if base.F64_gt(x, float64(0)) != 0 {
		goto bK
	}
	a1 = 0
bL:
	j = a1
	goto bx
bK:
	a1 = -1
	goto bL
ah:
	mi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = mi
	mj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = mj
	mk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = mk
	ml = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = ml
	Fn2471(m, a+6848, a+592, a+576)
	b = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	mm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[86]))) = mm
	mn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[87]))) = mn
	goto A
by:
	if o&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[111]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto z
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110]))) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[111]))) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto z
ai:
	d = base.F64_add(dm, float64(1))
	goto k
B:
	cl = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110]))) = cl
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111]))) = cl
	goto C
bB:
	if a3&-129 != 67 {
		goto bM
	}
	ch = 0
	*(*int64)(unsafe.Add(b, uint32(a)+4064)) = ch
	ci = 1
	*(*int64)(unsafe.Add(b, uint32(a)+4072)) = ci
	mG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = mG
	mH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = mH
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = ch
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = ci
	Fn1679(m, a+6848, a+512, a+496)
	b = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	mI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78]))) = mI
	mJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79]))) = mJ
	goto aj
bC:
	if p&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[111]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto C
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110]))) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[111]))) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto C
bM:
	cj = 0
	*(*int64)(unsafe.Add(b, uint32(a)+4048)) = cj
	ck = 1
	*(*int64)(unsafe.Add(b, uint32(a)+4056)) = ck
	mK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = mK
	mL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = mL
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = cj
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = ck
	Fn2471(m, a+6848, a+544, a+528)
	b = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	mM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78]))) = mM
	mN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79]))) = mN
	goto aj
bE:
	nn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = nn
	no = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = no
	fS = Fn3786(m, a+288, 371520, 1)
	b = m.M
	if fS == 0 {
		goto bN
	}
	fT = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if fT == 0 {
		goto br
	}
	np = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = np
	nq = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = nq
	nr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = nr
	ns = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = ns
	Fn1559(m, a+6848, a+272, 370808, a+256, 1705400, 1)
	b = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	nt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78]))) = nt
	nu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79]))) = nu
ak:
	nJ = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = nJ
	nK = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = nK
	Fn3806(m, a+6848, a+176, 371048, 1705544)
	b = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	cr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78]))) = cr
	nL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79]))) = nL
	if base.I32_wrap_i64(cr) != 72 {
		goto bO
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82]))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = d
	a6 = 72
	a7 = int32(*(*uint16)(unsafe.Add(b, uint32(H<<1)+uint32(_consts[64]))))
	ai = H * 12
	J = *(*int32)(unsafe.Add(b, uint32(ai)+uint32(_consts[65])))
	f0 = *(*int32)(unsafe.Add(b, uint32(ai)+uint32(_consts[66])))
	if uint32(f0) <= uint32(J) {
		goto bP
	}
	*(*int32)(unsafe.Add(b, uint32(ai)+uint32(_consts[65]))) = J + a7
	f1 = *(*int32)(unsafe.Add(b, _consts[67]))
	*(*uint8)(unsafe.Add(b, uint32(f1+int32(uint32(J)>>4)))) = uint8(a6)
	K = J
bQ:
	aj = e + K
	*(*int64)(unsafe.Add(b, uint32(aj)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(aj)+4)) = K + 16
	*(*int32)(unsafe.Add(b, uint32(aj))) = 0
	a8 = 72
	a9 = int32(*(*uint16)(unsafe.Add(b, uint32(H<<1)+uint32(_consts[64]))))
	ak = H * 12
	L = *(*int32)(unsafe.Add(b, uint32(ak)+uint32(_consts[65])))
	f3 = *(*int32)(unsafe.Add(b, uint32(ak)+uint32(_consts[66])))
	if uint32(f3) <= uint32(L) {
		goto bR
	}
	*(*int32)(unsafe.Add(b, uint32(ak)+uint32(_consts[65]))) = L + a9
	f4 = *(*int32)(unsafe.Add(b, _consts[67]))
	*(*uint8)(unsafe.Add(b, uint32(f4+int32(uint32(L)>>4)))) = uint8(a8)
	t = L
bS:
	u = e + t
	*(*int64)(unsafe.Add(b, uint32(u)+8)) = 2
	ba = 16
	*(*int32)(unsafe.Add(b, uint32(u)+4)) = t + ba
	bb = 0
	*(*int32)(unsafe.Add(b, uint32(u))) = bb
	nM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = nM
	nN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = nN
	Fn3768(m, t, bb, a+80)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(u))) = 2
	aw = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(u)+24)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+4016)) = aw
	*(*float64)(unsafe.Add(b, uint32(a)+4000)) = base.F64_convert_i32_u(K)
	Q = 72
	*(*int64)(unsafe.Add(b, uint32(a)+3992)) = Q
	cs = 1
	*(*int64)(unsafe.Add(b, uint32(a)+4024)) = cs
	*(*int64)(unsafe.Add(b, uint32(a)+4008)) = Q
	*(*float64)(unsafe.Add(b, uint32(a)+3984)) = base.F64_convert_i32_u(t)
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = cs
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = Q
	nO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = nO
	nP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = nP
	nQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = nQ
	nR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = nR
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = aw
	nS = *(*int64)(unsafe.Add(b, uint32(a)+4000))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = nS
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = Q
	nT = *(*int64)(unsafe.Add(b, uint32(a)+3984))
	*(*int64)(unsafe.Add(b, uint32(a))) = nT
	Fn1935(m, a+6848, a+64, a+48, a+32, a+ba, a)
	b = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	nU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80]))) = nU
	nV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81]))) = nV
bT:
	dm = base.F64_add(d, float64(-1))
	goto ai
bG:
	nf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = nf
	ng = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = ng
	nh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = nh
	ni = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = ni
	nj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = nj
	nk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = nk
	Fn1764(m, a+6848, a+336, a+320, a+304)
	b = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	nl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82]))) = nl
	nm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = nm
	d = base.F64_add(d, float64(1))
	goto k
bF:
	qW = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[79])))
	if base.F64_gt(d, float64(-1)) == 0 {
		goto al
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto al
	}
	I = base.I32_trunc_sat_f64_u(d)
bU:
	if 2147483646 < uint32(I) {
		goto am
	}
	if base.F64_ne(d, base.F64_convert_i32_u(I)) != 0 {
		goto am
	}
	m1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = m1
	m2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = m2
	Fn3771(m, base.I32_trunc_sat_f64_u(qW), I, a+352)
	b = m.M
	m3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = m3
	m4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85]))) = m4
bV:
	nd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82]))) = nd
	ne = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = ne
	d = base.F64_add(d, float64(1))
	goto k
al:
	if base.F64_gt(d, float64(0)) != 0 {
		goto bW
	}
	a5 = 0
bX:
	I = a5
	goto bU
bW:
	a5 = -1
	goto bX
am:
	m5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = m5
	m6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = m6
	m7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = m7
	m8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = m8
	m9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = m9
	na = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = na
	Fn1764(m, a+6848, a+400, a+384, a+368)
	b = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	nb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = nb
	nc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85]))) = nc
	goto bV
bN:
	nv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = nv
	nw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = nw
	fV = Fn3786(m, a+240, 371528, 1)
	b = m.M
	if fV == 0 {
		goto ak
	}
	nx = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78]))) = nx
	ny = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79]))) = ny
	nz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = nz
	nA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = nA
	Fn2370(m, a+6848, a+224)
	b = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	nB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80]))) = nB
	nC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81]))) = nC
	fX = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	if fX == 0 {
		goto bq
	}
	nD = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = nD
	nE = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = nE
	nF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = nF
	nG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = nG
	Fn1559(m, a+6848, a+208, 370832, a+192, 1705472, 1)
	b = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	nH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82]))) = nH
	nI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = nI
	goto ak
bO:
	ct = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[88]))) = ct
	cu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[89]))) = cu
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = cu
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = ct
	Fn3806(m, a+6848, a+160, 495608, 1720096)
	b = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[90]))) = ax
	ay = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91]))) = ay
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = d
	R = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[94]))) = R
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93]))) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92]))) = ax
	cv = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+3968)) = cv
	*(*int64)(unsafe.Add(b, uint32(a)+3976)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = ax
	nW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = nW
	nX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = nX
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = R
	nY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = nY
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = cv
	Fn2469(m, a+6848, a+144, a+128, a+112, a+96)
	b = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	nZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80]))) = nZ
	n0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81]))) = n0
	goto bT
bP:
	f2 = Fn3696(m, a7, a6)
	b = m.M
	K = f2
	goto bQ
bR:
	f5 = Fn3696(m, a9, a8)
	b = m.M
	t = f5
	goto bS
bY:
	Fn3694(m, 42, 363568)
	b = m.M
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
an:
	T = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[102]))) = T
	cO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[103]))) = cO
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = cO
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[74]))) = T
	if 1 < uint64(T+-1) {
		goto bZ
	}
	dv = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[77])))
	dw = float64(0)
	if base.F64_gt(dv, dw)|base.F64_lt(dv, dw) == 1 {
		goto ao
	}
D:
	aC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = aC
	pK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77]))) = pK
	if 1 < uint64(aC+-1) {
		goto b0
	}
	dx = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	dy = float64(0)
	if base.F64_gt(dx, dy)|base.F64_lt(dx, dy) != 1 {
		goto E
	}
ap:
	aD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78]))) = aD
	pT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79]))) = pT
	if 1 < uint64(aD+-1) {
		goto b1
	}
	dz = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[77])))
	dA = float64(0)
	if base.F64_gt(dz, dA)|base.F64_lt(dz, dA) != 1 {
		goto F
	}
aq:
	aF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80]))) = aF
	qd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81]))) = qd
	if 1 < uint64(aF+-1) {
		goto b2
	}
	dD = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[79])))
	dE = float64(0)
	if base.F64_gt(dD, dE)|base.F64_lt(dD, dE) != 1 {
		goto h
	}
ar:
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[70]))) = c7
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = c8
	qi = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = qi
	qj = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[74]))) = qj
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = c7
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = c8
	Fn2370(m, a+6848, a+880)
	b = m.M
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	qk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = qk
	ql = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77]))) = ql
	g6 = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[74])))
	if g6 == 0 {
		goto bY
	}
	qm = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = qm
	qn = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = qn
	qo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = qo
	qp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = qp
	Fn1559(m, a+6848, a+864, 370832, a+848, 1706696, 1)
	b = m.M
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	qq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78]))) = qq
	qr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79]))) = qr
	goto d
G:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77]))) = 0
	goto an
b3:
	Fn3694(m, 42, 363568)
	b = m.M
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b4:
	Fn3694(m, 42, 363568)
	b = m.M
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	n6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = n6
	n7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = n7
	Fn3806(m, a+6848, a+1840, 370912, 1705688)
	b = m.M
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	n8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[74]))) = n8
	n9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = n9
	oa = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = oa
	ob = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = ob
	Fn3806(m, a+6848, a+1824, 370912, 1705760)
	b = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	cw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = cw
	cx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77]))) = cx
	oc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = oc
	od = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = od
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = cx
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = cw
	Fn2471(m, a+3952, a+1808, a+1792)
	b = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	cy = *(*int64)(unsafe.Add(b, uint32(a)+3960))
	if 1 < uint64(cy+-1) {
		goto b5
	}
	dp = *(*float64)(unsafe.Add(b, uint32(a)+3952))
	dq = float64(0)
	if base.F64_gt(dp, dq)|base.F64_lt(dp, dq) == 1 {
		goto as
	}
	goto c
aO:
	if az == 0 {
		goto c
	}
	n4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = n4
	n5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = n5
	gj = Fn3680(m, a+1856)
	b = m.M
	if gj == 0 {
		goto c
	}
	goto T
as:
	og = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[74]))) = og
	oh = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = oh
	oi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = oi
	oj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = oj
	Fn3806(m, a+6848, a+1760, 370912, 1705832)
	b = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	ok = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = ok
	ol = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77]))) = ol
	om = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = om
	on = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = on
	Fn3806(m, a+6848, a+1744, 370912, 1705904)
	b = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	cz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78]))) = cz
	cA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79]))) = cA
	oo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = oo
	op = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = op
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = cA
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = cz
	Fn2471(m, a+6848, a+1728, a+1712)
	b = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	oq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80]))) = oq
	or = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81]))) = or
	gs = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[74])))
	if gs == 0 {
		goto b4
	}
	os = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = os
	ot = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = ot
	ou = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = ou
	ov = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = ov
	Fn1559(m, a+6848, a+1696, 370912, a+1680, 1705976, 1)
	b = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	ow = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82]))) = ow
	ox = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = ox
	goto c
b5:
	if cy == 0 {
		goto c
	}
	oe = *(*int64)(unsafe.Add(b, uint32(a)+3960))
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = oe
	of = *(*int64)(unsafe.Add(b, uint32(a)+3952))
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = of
	gn = Fn3680(m, a+1776)
	b = m.M
	if gn == 0 {
		goto c
	}
	goto as
U:
	oD = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = oD
	oE = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = oE
	Fn3806(m, a+6848, a+1632, 370832, 1706120)
	b = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	cB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[74]))) = cB
	cC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = cC
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = cC
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = cB
	Fn2371(m, a+4528, a+1616)
	b = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	oF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = oF
	oG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = oG
	Fn3806(m, a+6848, a+1600, 370832, 1706192)
	b = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	cD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[74]))) = cD
	cE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = cE
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = cE
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = cD
	oH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = oH
	oI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = oI
	Fn2471(m, a+6848, a+1584, a+1568)
	b = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	cF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[70]))) = cF
	oJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = oJ
	if base.I32_wrap_i64(cF) != 0 {
		goto b6
	}
	qX = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	if base.I32_trunc_sat_f64_u(qX) == 0 {
		goto b7
	}
b6:
	oK = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[74]))) = oK
	oL = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = oL
	oM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = oM
	oN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = oN
	Fn2370(m, a+6848, a+1552)
	b = m.M
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	oO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = oO
	oP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77]))) = oP
	gB = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[74])))
	if gB == 0 {
		goto b3
	}
	oQ = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = oQ
	oR = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = oR
	oS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = oS
	oT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = oT
	Fn1559(m, a+6848, a+1536, 370832, a+1520, 1706264, 1)
	b = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	oU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78]))) = oU
	oV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79]))) = oV
	goto d
aP:
	if aA == 0 {
		goto d
	}
	oB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = oB
	oC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = oC
	gv = Fn3680(m, a+1648)
	b = m.M
	if gv == 0 {
		goto d
	}
	goto U
b7:
	oW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = oW
	oX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = oX
	Fn3806(m, a+6848, a+1504, 370848, 1706336)
	b = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	cG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[74]))) = cG
	cH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = cH
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = cH
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = cG
	oY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = oY
	oZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = oZ
	Fn2471(m, a+4512, a+1488, a+1472)
	b = m.M
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	gF = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[100])))
	if gF != 0 {
		goto b8
	}
	qY = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[101])))
	if base.I32_trunc_sat_f64_u(qY) == 0 {
		goto d
	}
b8:
	o0 = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = o0
	o1 = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = o1
	Fn3806(m, a+6848, a+1456, 370912, 1706408)
	b = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[74]))) = aB
	o2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = o2
	if 1 < uint64(aB+-1) {
		goto b9
	}
	dt = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	du = float64(0)
	if base.F64_gt(dt, du)|base.F64_lt(dt, du) != 1 {
		goto G
	}
ca:
	o5 = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = o5
	o6 = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = o6
	Fn3806(m, a+6848, a+1424, 370912, 1706480)
	b = m.M
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	cI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78]))) = cI
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79]))) = cJ
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = cJ
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = cI
	cK = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[161]))) = cK
	S = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[162]))) = S
	cL = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[163]))) = cL
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[164]))) = S
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = cK
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = cL
	Fn2467(m, a+6848, a+1408, a+1392, a+1376)
	b = m.M
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	o7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = o7
	o8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = o8
	Fn2371(m, a+8960, a+1360)
	b = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	cM = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[165]))) = cM
	cN = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[166]))) = cN
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = cN
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = cM
	o9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = o9
	pa = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = pa
	Fn2470(m, a+8944, a+1344, a+1328)
	b = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	pb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[114])))
	if pb != 1 {
		goto at
	}
	pc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	if pc != 1 {
		goto at
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3944)) = 1
	qZ = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[115])))
	q0 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	*(*float64)(unsafe.Add(b, uint32(a)+3936)) = base.F64_add(qZ, q0)
cb:
	ph = *(*int64)(unsafe.Add(b, uint32(a)+3936))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77]))) = ph
	pi = *(*int64)(unsafe.Add(b, uint32(a)+3944))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = pi
	goto an
b9:
	if aB == 0 {
		goto G
	}
	o3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = o3
	o4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = o4
	gH = Fn3680(m, a+1440)
	b = m.M
	if gH == 0 {
		goto G
	}
	goto ca
at:
	pd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = pd
	pe = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = pe
	pf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = pf
	pg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = pg
	Fn1974(m, a+3936, a+1312, a+1296)
	b = m.M
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	goto cb
ao:
	pl = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = pl
	pm = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = pm
	Fn3806(m, a+6848, a+1264, 370808, 1706552)
	b = m.M
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	cP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = cP
	pn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77]))) = pn
	al = base.I32_wrap_i64(cP)
	if al < 6 {
		goto H
	}
	q1 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[77])))
	if base.B2i32(al == 7)&base.B2i32(base.I32_trunc_sat_f64_u(q1) == 0) != 0 {
		goto H
	}
	if al|128 == 195 {
		goto H
	}
	cQ = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+3920)) = cQ
	cR = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3928)) = cR
	po = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = po
	pp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = pp
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = cQ
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = cR
	Fn1765(m, a+6848, a+1248, a+1232)
	b = m.M
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	pq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78]))) = pq
	pr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79]))) = pr
cc:
	cS = 4690118031127347200
	*(*int64)(unsafe.Add(b, uint32(a)+3904)) = cS
	cT = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3912)) = cT
	pu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = pu
	pv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = pv
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = cS
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = cT
	Fn1710(m, a+6848, a+1216, a+1200)
	b = m.M
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	cU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80]))) = cU
	pw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81]))) = pw
	if cU != 1 {
		goto au
	}
	px = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[102])))
	if px != 1 {
		goto au
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82]))) = 1
	q2 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[81])))
	q3 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[103])))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = base.F64_add(q2, q3)
cd:
	pE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = pE
	pF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = pF
	pG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = pG
	pH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = pH
	Fn2471(m, a+6848, a+1152, a+1136)
	b = m.M
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	pI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[74]))) = pI
	pJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = pJ
	goto D
bZ:
	if T == 0 {
		goto D
	}
	pj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = pj
	pk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = pk
	gP = Fn3680(m, a+1280)
	b = m.M
	if gP == 0 {
		goto D
	}
	goto ao
H:
	ps = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78]))) = ps
	pt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79]))) = pt
	goto cc
au:
	py = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = py
	pz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = pz
	pA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = pA
	pB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = pB
	Fn1974(m, a+6848, a+1184, a+1168)
	b = m.M
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	pC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82]))) = pC
	pD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = pD
	goto cd
E:
	pN = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = pN
	pO = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = pO
	Fn3806(m, a+6848, a+1104, 370808, 1706624)
	b = m.M
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	cV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78]))) = cV
	cW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79]))) = cW
	pP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = pP
	pQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = pQ
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = cW
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = cV
	Fn2471(m, a+6848, a+1088, a+1072)
	b = m.M
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	pR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = pR
	pS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77]))) = pS
	goto ap
b0:
	if aC == 0 {
		goto E
	}
	pL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = pL
	pM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = pM
	gV = Fn3680(m, a+1120)
	b = m.M
	if gV != 0 {
		goto ap
	}
	goto E
F:
	aE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80]))) = aE
	pW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81]))) = pW
	if 1 < uint64(aE+-1) {
		goto ce
	}
	dB = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[103])))
	dC = float64(0)
	if base.F64_gt(dB, dC)|base.F64_lt(dB, dC) == 1 {
		goto av
	}
I:
	qb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78]))) = qb
	qc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79]))) = qc
	goto aq
b1:
	if aD == 0 {
		goto F
	}
	pU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = pU
	pV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = pV
	gY = Fn3680(m, a+1056)
	b = m.M
	if gY != 0 {
		goto aq
	}
	goto F
av:
	am = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[102])))
	if am < 6 {
		goto J
	}
	q4 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[103])))
	if base.B2i32(am == 7)&base.B2i32(base.I32_trunc_sat_f64_u(q4) == 0) != 0 {
		goto J
	}
	if am|128 == 195 {
		goto J
	}
	cX = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+3888)) = cX
	cY = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3896)) = cY
	pZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = pZ
	p0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = p0
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = cX
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = cY
	Fn1765(m, a+6848, a+1024, a+1008)
	b = m.M
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	p1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82]))) = p1
	p2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = p2
cf:
	cZ = 4690126552342462464
	*(*int64)(unsafe.Add(b, uint32(a)+3872)) = cZ
	c0 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3880)) = c0
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = cZ
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = c0
	p5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = p5
	p6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = p6
	Fn1710(m, a+6848, a+992, a+976)
	b = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = c1
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85]))) = c2
	p7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = p7
	p8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = p8
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = c2
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = c1
	Fn2471(m, a+6848, a+960, a+944)
	b = m.M
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	p9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80]))) = p9
	qa = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81]))) = qa
	goto I
ce:
	if aE == 0 {
		goto I
	}
	pX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = pX
	pY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = pY
	gZ = Fn3680(m, a+1040)
	b = m.M
	if gZ == 0 {
		goto I
	}
	goto av
J:
	p3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82]))) = p3
	p4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = p4
	goto cf
h:
	c3 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3856)) = c3
	c4 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3864)) = c4
	qg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = qg
	qh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = qh
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = c3
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = c4
	Fn1759(m, a+6848, a+912, a+896)
	b = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82]))) = c5
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = c6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81]))) = c6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80]))) = c5
	goto ar
b2:
	if aF == 0 {
		goto h
	}
	qe = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = qe
	qf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = qf
	g3 = Fn3680(m, a+928)
	b = m.M
	if g3 != 0 {
		goto ar
	}
	goto h
	goto h
}
func Fn2260(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var eW, b, eX, eY, eZ, bF, bG, aX, af, e0, e1, e2, e3, T, e4, bH int32
	var ag, bI, e5, c, e6, bJ, e7, e8, e9, fa, g, fb, ah, fc, fd, fe int32
	var ff, fg, bK, p, bL, aY, fh, fi, fj, fk, fl, fm, fn, fo, bM, fp int32
	var fq, fr, ai, bN, bO, aZ, aj, fs, ft, fu, U, ak, bP, fv, fw, q int32
	var fx, fy, bQ, al, bR, bS, r, fz, fA, fB, fC, fD, s, fE, fF, bT int32
	var bU, a0, bV, N, am, a1, bW, bX, bY, bZ, a2, b0, V, a3, b1, b2 int32
	var b3, b4, an, a4, W, b5, b6, b7, a5, a6, b8, b9, ca, cb, cc, a7 int32
	var ao, cd, ce, fG, cf, ap, a8, fH, cg, a9, ch, ci, cj, X, ck, cl int32
	var cm, ba, fI, cn, bb, fJ, fK, fL, fM, fN, fO, co, fP, fQ, fR, fS int32
	var fT, cp, cq, bc, aq, fU, fV, fW, Y, ar, cr, fX, cs, fY, fZ, f0 int32
	var f1, f2, f3, f4, ct, as, f5, f6, O, f7, h, f8, cu, bd, f9, ga int32
	var gb, gc, gd, ge, gf, cv, cw, gg, at, gh, gi, gj, gk, cx, cy, be int32
	var au, gl, gm, gn, Z, av, cz, gp, cA, cB, t, cC, bf, gq, gr, gs int32
	var gt, gu, gv, gw, aw, gx, cD, cE, bg, ax, gy, gz, gA, gB, i, cF int32
	var gC, ay, az, gD, gE, gF, gG, gH, gI, gJ, gK, gL, gM, gN, gO, cG int32
	var cH, bh, aA, gP, gQ, gR, aa, aB, cI, gS, gT, gU, gV, gW, gX, cJ int32
	var gY, gZ, g0, g1, g2, cK, cL, bi, aC, g3, g4, g5, g6, u, cM, g7 int32
	var aD, cN, g8, g9, ha, hb, hc, hd, he, hf, cO, cP, v, cQ, bj, hg int32
	var hh, hi, hj, hk, hl, hm, bk, hn, ho, cR, cS, bl, aE, hp, hq, hr int32
	var hs, w, cT, ht, aF, cU, cV, hu, hv, hw, hx, hy, hz, cW, cX, bm int32
	var aG, hA, hB, hC, hD, P, cY, hE, aH, bn, cZ, hF, hG, hH, hI, hJ int32
	var hK, hL, hM, hN, hO, hP, Q, hQ, hR, hS, hT, hU, c0, x, c1, bo int32
	var hV, hW, hX, hY, hZ, h0, h1, h2, h3, c2, y, c3, bp, h4, h5, h6 int32
	var h7, h8, h9, ia, ib, ic, c4, bq, c5, id, ie, c6, z, ig, ih, ii int32
	var ij, ik, il, im, c7, c8, br, aI, in, io, ip, ab, aJ, c9, iq, ir int32
	var aK, is, it, iu, iv, iw, ix, j, iy, iz, iA, iB, iC, iD, iE, iF int32
	var iG, iH, iI, iJ, iK, iL, iM, iN, da, bs, iO, iP, iQ, iR, iS, iT int32
	var iU, k, iV, iW, iX, iY, iZ, i0, i1, i2, i3, i4, i5, i6, i7, i8 int32
	var i9, ja, jb, jc, db, dc, bt, aL, jd, je, jf, jg, R, dd, jh, aM int32
	var aN, l, ji, jj, jk, jl, jm, jn, jo, jp, jq, jr, js, jt, ju, jv int32
	var jw, jx, jy, jz, jA, jB, jC, jD, de, df, bu, aO, jE, jF, jG, jH int32
	var A, dg, jI, aP, dh, di, jJ, jK, jL, jM, jN int32
	var d, jO, jP, jQ, jR, jS, jT, jU, jV, jW, jX, jY, jZ, j0, j1, j2 int64
	var j3, j4, bv, j5, j6, j7, j8, j9, B, ka, kb, kc, kd, ke, kf, kg int64
	var kh, ki, kj, kk, kl, km, kn, ko, kp, dj, dk, kq, dl, kr, ks, kt int64
	var ku, kv, kw, kx, ky, kz, bw, kA, kB, kC, kD, kE, dm, kF, kG, kH int64
	var kI, dn, kJ, do, dp, aQ, kK, kL, kM, kN, kO, dq, kP, kQ, C, kR int64
	var kS, kT, kU, kV, kW, dr, ds, kX, dt, kY, kZ, k0, k1, k2, bx, du int64
	var k3, k4, dv, k5, k6, k7, k8, k9, la, lb, D, lc, ld, le, lf, lg int64
	var lh, li, lj, lk, ll, dw, dx, lm, dy, ln, lo, lp, lq, lr, aR, ls int64
	var lt, lu, lv, lw, lx, dz, ly, lz, lA, lB, lC, lD, lE, lF, dA, lG int64
	var lH, lI, by, lJ, lK, lL, lM, lN, lO, lP, lQ, lR, lS, lT, lU, lV int64
	var lW, lX, lY, lZ, l3, l4, l5, l6, l7, l8, l9, ma, mb, mc, md, me int64
	var mf, mg, mh, mi, mj, mk, ml, mm, mn, mo, mp, mq, mr, ms, mt, mu int64
	var mv, bz, mw, mx, my, mz, mA, mB, mC, mD, dB, mE, mF, mG, mH, mI int64
	var dC, mJ, mK, mL, mM, mN, dD, mO, mP, mQ, mR, mS, dE, mT, mU, dF int64
	var dG, mV, mW, mX, mY, dH, mZ, m0, m1, m2, m3, dI, m4, m5, m6, m7 int64
	var m8, m9, na, dJ, nb, nc, nd, ne, E, nf, ng, nh, ni, nj, nk, nl int64
	var nm, nn, no, np, nq, nr, ns, nt, nu, nv, nw, nx, dK, dL, ny, dM int64
	var nz, nA, nB, nC, nD, nE, nF, dN, nG, dO, bA, nH, nI, nJ, nK, nL int64
	var nM, nN, nO, nP, nQ, nR, nS, nT, nU, dP, dQ, nV, nW, nX, nY, aS int64
	var nZ, n0, n1, n2, n3, n4, dR, n5, n6, n7, n8, n9, oa, ob, oc, dS int64
	var od, oe, of, og, oh, oi, dT, oj, ok, ol, om, on, oo, op, oq, or int64
	var os, ot, ou, dU, ov, ow, ox, oy, oz, oA, oB, oC, oD, oE, oF, oG int64
	var oH, oI, oJ, dV, dW, oK, oL, oM, dX, oN, oO, oP, oQ, oR, oS, oT int64
	var oU, F, oV, oW, oX, oY, oZ, o0, o1, o2, o3, o4, o5, o6, o7, o8 int64
	var o9, pa, pb, pc, dY, dZ, pd, d0, pe, pf, pg, ph, pi, d1, ac, pj int64
	var pk, pl, pm, pn, po, pp, d2, pq, pr, ps, pt, pu, pv, pw, px, py int64
	var pz, pA, pB, pC, d3, pD, pE, pF, pG, pH, pI, pJ, pK, pL, pM, bB int64
	var pN, pO, pP, d4, pQ, pR, pS, pT, pU, d5, pV, pW, pX, pY, pZ, d6 int64
	var p0, p1, p2, p3, p4, p5, p6, p7, p8, p9, G, qa, qb, qc, qd, qe int64
	var qf, qg, qh, qi, qj, qk, ql, qm, qn, qo, qp, qq, qr, d7, d8, qs int64
	var d9, qt, qu, qv, qw, qx, ea, qy, qz, qA, qB, qC, H, qD, qE, qF int64
	var qG, qH, qI, qJ, qK, qL, qM, qN, qO, qP, qQ, qR, qS, qT, qU, eb int64
	var ec, qV, ed, qW, qX, qY, qZ, q0, ee, q1, q2, q3, q4, q5, q6, ef int64
	var q7, q8, q9, ra, I, rb, rc, rd, re, rf, rg, rh, ri, rj, rk, rl int64
	var rm, rn, ro, rp, rq, rr, rs, eg, eh, rt, ei, ru, rv, rw, rx, ry int64
	var rz, rA, ej, rB, bC, rC, ek, rD, rE, rF, rG, rH, rI, rJ, rK, rL int64
	var rM, rN, rO, rP, rQ, rR, rS, n, rT, rU, rV, rW, el, rX, rY, rZ int64
	var r0, r1, aT, J, em, en, r2, r3, r4, r5, eo, ep, r6, r7, r8, r9 int64
	var eq, er, sa, es, sb, sc, sd, se, sf, sg, sh, et, eu, si, ev, sj int64
	var sk, sl, sm, ew, sn, so, sp, sq, sr, ss, st, su, sv, sw, sx, sy int64
	var sz, sA, sB, ex, sC, sD, sE, sF, sG, sH, sI, sJ int64
	var aU, ey, ez, aV, e, sK, sL, bD, sM, sN, eA, eB, eC, eD, sO, eE float64
	var eF, sP, eG, S, sQ, sR, eH, eI, sS, sT, sU, sV, sW, ad, sX, sY float64
	var eJ, sZ, s0, s1, eK, eL, eM, s2, s3, ae, s4, s5, eN, eO, s6, s7 float64
	var s8, eP, K, s9, eQ, aW, ta, tb, eR, eS, tc, td, f, te, tf, tg float64
	var th, ti, tj, tk, tl, o, tm, tn, to, tp, eT, tq, eU, eV, L, bE float64
	var tr, ts float64
	_, _, _, _, _, _, _ = fb, fc, fE, hn, hQ, is, ix
	eW = m.G0
	b = eW - 8064
	m.G0 = b
	if 33030144 <= uint32(b+3920) {
		goto Q
	}
	eX = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(eX-(b+3920)) < 131073 {
		goto Q
	}
	Fn1427(m, b+3920)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
Q:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = d
	jO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = jP
	Fn2259(m, b+3904, b+3248)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	bF = int32(*(*uint8)(unsafe.Add(a, _consts[63])))
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(bF<<1)+uint32(_consts[64]))))
	aX = bF * 12
	af = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[65])))
	e0 = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[66])))
	if uint32(e0) <= uint32(af) {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[65]))) = af + bG
	e1 = *(*int32)(unsafe.Add(a, _consts[67]))
	e2 = 72
	*(*uint8)(unsafe.Add(a, uint32(e1+int32(uint32(af)>>4)))) = uint8(e2)
	T = af
aW:
	e4 = 0
	bH = *(*int32)(unsafe.Add(a, _consts[0]))
	ag = bH + T
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = e4
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = 4
	bI = T + 16
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = bI
	*(*int32)(unsafe.Add(a, uint32(ag))) = 0
	base.MemoryFill(m, bH+bI, int32(0), int32(32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(T)
	e5 = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(T+c))) = e5
	jQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = jR
	Fn3806(m, b+3888, b+3232, 457200, 1716704)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	jS = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = jS
	jT = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = jT
	bJ = Fn3786(m, b+3216, 457312, 2)
	a = m.M
	if bJ != 0 {
		goto aX
	}
	aV = base.F64_convert_i32_u(bJ)
R:
	g = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	fb = base.B2i32(33030144 <= uint32(b+6016))
	e = float64(0)
f:
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3888)) = e
	ah = *(*int32)(unsafe.Add(a, uint32(b)+3912))
	fc = base.B2i32(ah != 72)
	if ah != 72 {
		goto aY
	}
	sK = *(*float64)(unsafe.Add(a, uint32(b)+3904))
	fd = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(sK))))
	bD = base.F64_convert_i32_u(fd)
	bv = 1
aZ:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = bv
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = bD
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	if j5 != 1 {
		goto S
	}
	if bv != 1 {
		goto S
	}
	sM = *(*float64)(unsafe.Add(a, uint32(b)+3888))
	if base.F64_lt(sM, bD) != 0 {
		goto T
	}
a0:
	m.G0 = b + 8064
	return
a:
	return
aV:
	e3 = Fn3696(m, bG, 72)
	a = m.M
	T = e3
	goto aW
aX:
	jU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = jV
	Fn3806(m, b+3872, b+3200, 402056, 1716776)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	jW = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = jW
	jX = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = jX
	e8 = Fn3786(m, b+3184, 374456, 7)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = 2
	aU = base.F64_convert_i32_s(e8)
	*(*float64)(unsafe.Add(a, uint32(b)+3856)) = aU
	ey = float64(0)
	if base.F64_gt(aU, ey)|base.F64_lt(aU, ey) != 0 {
		aV = aU
		goto R
	}
	jY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = jY
	jZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = jZ
	Fn3806(m, b+3840, b+3168, 457216, 1716848)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+3848))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = j0
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+3840))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = j1
	fa = Fn3786(m, b+3152, 457320, 6)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = 2
	ez = base.F64_convert_i32_s(fa)
	*(*float64)(unsafe.Add(a, uint32(b)+3856)) = ez
	aV = ez
	goto R
aY:
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = j2
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = j3
	Fn2465(m, b+6016, b+3136)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
	sL = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	bD = sL
	bv = j4
	goto aZ
T:
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3872)) = e
	if ah != 72 {
		goto a1
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto U
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto U
	}
	p = base.I32_trunc_sat_f64_u(e)
a2:
	if 2147483646 < uint32(p) {
		goto V
	}
	if base.F64_ne(e, base.F64_convert_i32_u(p)) != 0 {
		goto V
	}
	sN = *(*float64)(unsafe.Add(a, uint32(b)+3904))
	bL = base.I32_trunc_sat_f64_u(sN)
	aY = c + bL
	fh = *(*int32)(unsafe.Add(a, uint32(aY)))
	if uint32(fh) <= uint32(p) {
		goto i
	}
	fi = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	if uint32(fi) <= uint32(p) {
		goto i
	}
	fj = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	B = *(*int64)(unsafe.Add(a, uint32(c+fj+p<<3)))
	if B == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(B) {
		goto a3
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = B
j:
	dk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = dk
	kq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = kq
	if base.I32_wrap_i64(dk) != 0 {
		goto a4
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3616)) = base.F64_convert_i32_u(bL)
	dl = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = dl
	kr = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = kr
	Fn2157(m, b+6016, b+2992, p)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	ks = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = ks
	kt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = kt
a4:
	ku = *(*int64)(unsafe.Add(a, uint32(b)+3848))
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = ku
	kv = *(*int64)(unsafe.Add(a, uint32(b)+3840))
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = kv
k:
	kw = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = kw
	kx = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = kx
	ky = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = kz
	Fn3806(m, b+6016, b+2976, 457232, 1716920)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = bw
	kA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = kA
	if 1 < uint64(bw+-1) {
		goto a5
	}
	eA = *(*float64)(unsafe.Add(a, uint32(b)+3872))
	eB = float64(0)
	if base.F64_gt(eA, eB)|base.F64_lt(eA, eB) == 1 {
		goto W
	}
	q = 0
c:
	kN = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = kN
	kO = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = kO
	Fn2383(m, b+3552, b+2832)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	dq = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	if 1 < uint64(dq+-1) {
		goto a6
	}
	eE = *(*float64)(unsafe.Add(a, uint32(b)+3552))
	eF = float64(0)
	if base.F64_gt(eE, eF)|base.F64_lt(eE, eF) == 1 {
		goto X
	}
Y:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = 4629700416936869888
	dB = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = dB
	mE = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	if mE != dB {
		goto a7
	}
	sZ = *(*float64)(unsafe.Add(a, uint32(b)+3824))
	if base.F64_lt(sZ, float64(32)) != 0 {
		goto Z
	}
l:
	eK = *(*float64)(unsafe.Add(a, uint32(b)+3824))
	dE = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	if dE != 1 {
		goto a8
	}
	if base.F64_ne(eK, float64(127)) != 0 {
		goto m
	}
b:
	e = base.F64_add(e, float64(1))
	goto f
S:
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = j6
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = j7
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = j8
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = j9
	ff = Fn3800(m, b+3120, b+3104)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	if ff != -1 {
		goto a0
	}
	goto T
i:
	dj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = dj
	goto j
a1:
	if ah&-129 != 67 {
		goto a9
	}
	ke = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = kf
	kg = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = kg
	kh = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = kh
	Fn1679(m, b+6016, b+3056, b+3040)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	ki = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = kj
	goto k
U:
	if base.F64_gt(e, float64(0)) != 0 {
		goto ba
	}
	bK = 0
bb:
	p = bK
	goto a2
ba:
	bK = -1
	goto bb
V:
	ka = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = kb
	kc = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = kc
	kd = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = kd
	Fn2471(m, b+3856, b+3024, b+3008)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	goto k
a3:
	if B&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(B)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = int64(uint64(B)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = base.F64_convert_i32_u(base.I32_wrap_i64(B))
	goto j
a9:
	kk = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = kk
	kl = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = kl
	km = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = km
	kn = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = kn
	Fn2471(m, b+6016, b+3088, b+3072)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	ko = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = ko
	kp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = kp
	goto k
W:
	kD = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = kD
	kE = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = kE
	Fn2384(m, b+3600, b+2944)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	dm = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	if 1 < uint64(dm+-1) {
		goto bc
	}
	eC = *(*float64)(unsafe.Add(a, uint32(b)+3600))
	eD = float64(0)
	ai = base.F64_gt(eC, eD) | base.F64_lt(eC, eD)
bd:
	if ai != 0 {
		goto be
	}
	q = 0
	goto c
a5:
	bM = 0
	if bw == 0 {
		q = bM
		goto c
	}
	kB = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = kB
	kC = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = kC
	fp = Fn3680(m, b+2960)
	a = m.M
	if fp == 0 {
		q = bM
		goto c
	}
	goto W
bc:
	if base.B2i32(dm == 0) != 0 {
		q = 0
		goto c
	}
	kF = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = kF
	kG = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = kG
	fr = Fn3680(m, b+2928)
	a = m.M
	ai = fr
	goto bd
be:
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = 4691600585118449664
	bN = 72
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(g<<1)+uint32(_consts[64]))))
	aZ = g * 12
	aj = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[65])))
	fs = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[66])))
	if uint32(fs) <= uint32(aj) {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[65]))) = aj + bO
	ft = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*uint8)(unsafe.Add(a, uint32(ft+int32(uint32(aj)>>4)))) = uint8(bN)
	U = aj
bg:
	ak = c + U
	*(*int64)(unsafe.Add(a, uint32(ak)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = U + 16
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(ak))) = bP
	kH = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = kH
	kI = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = kI
	Fn3768(m, U, bP, b+2912)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3584)) = base.F64_convert_i32_u(U)
	dn = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = dn
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = kJ
	Fn2214(m, b+6016, b+2896)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	do = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = dp
	aQ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = aQ
	kK = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = kK
	kL = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = kL
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = do
	Fn1665(m, b+3808, b+2880, b+2864, b+2848)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	kM = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	if kM != 1 {
		q = ai
		goto c
	}
	sO = *(*float64)(unsafe.Add(a, uint32(b)+3808))
	if base.F64_eq(sO, float64(-1)) != 0 {
		goto b
	}
	q = ai
	goto c
bf:
	fu = Fn3696(m, bO, bN)
	a = m.M
	U = fu
	goto bg
X:
	sP = *(*float64)(unsafe.Add(a, uint32(l0)))
	bQ = base.I32_trunc_sat_f64_u(sP)
	al = c + bQ
	bR = *(*int32)(unsafe.Add(a, uint32(al)))
	if bR == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = 1
	eG = float64(-1)
	S = base.F64_add(base.F64_convert_i32_u(bR), eG)
	*(*float64)(unsafe.Add(a, uint32(b)+3872)) = S
	if base.F64_gt(S, eG) == 0 {
		goto aa
	}
	if base.F64_lt(S, float64(4.294967296e+09)) == 0 {
		goto aa
	}
	r = base.I32_trunc_sat_f64_u(S)
bh:
	if 2147483646 < uint32(r) {
		goto ab
	}
	if base.F64_ne(S, base.F64_convert_i32_u(r)) != 0 {
		goto ab
	}
	fz = *(*int32)(unsafe.Add(a, uint32(al)))
	if uint32(fz) <= uint32(r) {
		goto n
	}
	fA = *(*int32)(unsafe.Add(a, uint32(al)+8))
	if uint32(fA) <= uint32(r) {
		goto n
	}
	fB = *(*int32)(unsafe.Add(a, uint32(al)+4))
	C = *(*int64)(unsafe.Add(a, uint32(c+fB+r<<3)))
	if C == 0 {
		goto n
	}
	if 18444492273895866367 < uint64(C) {
		goto bi
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = C
o:
	ds = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = ds
	kX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = kX
	if base.I32_wrap_i64(ds) != 0 {
		goto bj
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3536)) = base.F64_convert_i32_u(bQ)
	dt = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = dt
	kY = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = kY
	Fn2157(m, b+6016, b+2768, r)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	kZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = kZ
	k0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = k0
bj:
	k1 = *(*int64)(unsafe.Add(a, uint32(b)+3848))
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = k1
	k2 = *(*int64)(unsafe.Add(a, uint32(b)+3840))
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = k2
bk:
	bx = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = bx
	du = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = 4607182418800017408
	s = base.I32_wrap_i64(bx)
	fE = base.B2i32(s != 7)
	if s != 7 {
		goto bl
	}
	k3 = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = k3
	k4 = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = k4
	Fn1539(m, b+6016, b+2672)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	dv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = dv
	k5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = k5
	if base.I32_wrap_i64(dv) == 5 {
		ba = 0
		goto bm
	}
	k6 = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = k6
	k7 = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = k7
	bT = b + 2656
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	if bU == 5 {
		cj = 0
		goto ac
	}
	sQ = *(*float64)(unsafe.Add(a, uint32(bT)))
	a0 = base.I32_trunc_sat_f64_u(sQ)
	bV = 2147483647
	if uint32(a0) < uint32(bV) {
		goto bn
	}
	N = bV
bo:
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	a1 = *(*int32)(unsafe.Add(a, uint32(am+a0)))
	if bU != 67 {
		goto bp
	}
	bW = 1
	bX = a1 << (uint(bW) % 32)
	if bW <= bX {
		goto bq
	}
	X = 374761393
p:
	ck = (int32(uint32(X)>>15) ^ X) * -2048144777
	cl = (int32(uint32(ck)>>13) ^ ck) * -1028477379
	cm = int32(uint32(cl)>>16) ^ cl
br:
	ba = cm
bm:
	k8 = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = k8
	k9 = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = k9
	la = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = la
	lb = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = lb
	Fn2160(m, b+3776, b+2640, b+2624, ba, 0)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	co = ba
bs:
	if 33030144 <= uint32(b+6016) {
		goto ad
	}
	fP = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(fP-(b+6016)) < 131073 {
		goto ad
	}
	Fn1427(m, b+6016)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
ad:
	aR = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = aR
	ls = *(*int64)(unsafe.Add(a, _consts[171]))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = ls
	lt = *(*int64)(unsafe.Add(a, _consts[172]))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = lt
	Fn2475(m, b+6000, b+2608, b+2592)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	lu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = lu
	lv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[174])))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = lv
	lw = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = lw
	lx = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = lx
	Fn2471(m, b+5968, b+2576, b+2560)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	dz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	if 1 < uint64(dz+-1) {
		goto bt
	}
	eH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	eI = float64(0)
	if base.F64_gt(eH, eI)|base.F64_lt(eH, eI) != 1 {
		goto q
	}
ae:
	lC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = lC
	lD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = lD
	cp = 72
	cq = int32(*(*uint16)(unsafe.Add(a, uint32(g<<1)+uint32(_consts[64]))))
	bc = g * 12
	aq = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[65])))
	fU = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[66])))
	if uint32(fU) <= uint32(aq) {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[65]))) = aq + cq
	fV = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*uint8)(unsafe.Add(a, uint32(fV+int32(uint32(aq)>>4)))) = uint8(cp)
	Y = aq
bv:
	ar = c + Y
	*(*int64)(unsafe.Add(a, uint32(ar)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = Y + 16
	cr = 0
	*(*int32)(unsafe.Add(a, uint32(ar))) = cr
	lE = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = lE
	lF = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = lF
	Fn3768(m, Y, cr, b+2528)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3504)) = base.F64_convert_i32_u(Y)
	dA = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = dA
	lG = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = lG
	Fn2214(m, b+6016, b+2512)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	lH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = lH
	lI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = lI
	by = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	if s != 7 {
		goto bw
	}
	cs = base.I32_wrap_i64(by)
	switch cs + -58 {
	case 0, 9:
		goto bx
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto af
	default:
	}
	if cs != 195 {
		goto af
	}
bx:
	lJ = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = lJ
	lK = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = lK
	lL = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = lL
	lM = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = lM
	Fn1990(m, b+3728, b+2352, b+2336)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
ag:
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+3736))
	if f0 != 58 {
		goto by
	}
	lU = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = lU
	lV = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = lV
	lW = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = lW
	lX = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = lX
	lY = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = lY
	lZ = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = lZ
	Fn1983(m, b+6016, b+2240, b+2224, co, b+2208, 1)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
r:
	mv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
	sY = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	eJ = sY
	bz = mv
bz:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = eJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = bz
	if base.I32_wrap_i64(bz) != 58 {
		goto b
	}
	mw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = mw
	mx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = mx
	O = b + 2192
	f7 = m.G0
	h = f7 - 32
	m.G0 = h
	f8 = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if f8 != 58 {
		bd = O
		goto bA
	}
	my = *(*int64)(unsafe.Add(a, uint32(O)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = my
	mz = *(*int64)(unsafe.Add(a, uint32(O)))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = mz
	mA = *(*int64)(unsafe.Add(a, uint32(O)))
	*(*int64)(unsafe.Add(a, uint32(h))) = mA
	mB = *(*int64)(unsafe.Add(a, uint32(O)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = mB
	cu = h + 16
	Fn3784(m, cu, h)
	a = m.M
	bd = cu
bA:
	mC = *(*int64)(unsafe.Add(a, uint32(bd)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = mC
	mD = *(*int64)(unsafe.Add(a, uint32(bd)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = mD
	m.G0 = h + 32
	e = base.F64_add(e, float64(1))
	goto f
a6:
	if dq == 0 {
		goto Y
	}
	kP = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = kP
	kQ = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = kQ
	fy = Fn3680(m, b+2816)
	a = m.M
	if fy == 0 {
		goto Y
	}
	goto X
aa:
	if base.F64_gt(S, float64(0)) != 0 {
		goto bB
	}
	bS = 0
bC:
	r = bS
	goto bh
bB:
	bS = -1
	goto bC
n:
	dr = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = dr
	goto o
ab:
	kR = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = kR
	kS = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = kS
	kT = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = kT
	kU = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = kU
	Fn1759(m, b+6016, b+2800, b+2784)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	kV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = kV
	kW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = kW
	goto bk
bi:
	if C&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(C)), float64(2.251799813685248e+15))
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = int64(uint64(C)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = base.F64_convert_i32_u(base.I32_wrap_i64(C))
	goto o
bl:
	if s != 72 {
		goto bD
	}
	sR = *(*float64)(unsafe.Add(a, uint32(b)+3808))
	cn = base.I32_trunc_sat_f64_u(sR)
	bb = c + cn
	fJ = *(*int32)(unsafe.Add(a, uint32(bb)))
	if uint32(fJ) < 2 {
		goto s
	}
	fK = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	if uint32(fK) <= 1 {
		goto s
	}
	fL = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	D = *(*int64)(unsafe.Add(a, uint32(c+fL)+8))
	if D == 0 {
		goto s
	}
	if 18444492273895866367 < uint64(D) {
		goto bE
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = D
t:
	dx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = dx
	lm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = lm
	if base.I32_wrap_i64(dx) != 0 {
		goto bF
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = base.F64_convert_i32_u(cn)
	dy = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = dy
	ln = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = ln
	Fn2157(m, b+3744, b+2688, 1)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
bF:
	lo = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = lo
	lp = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = lp
ah:
	lq = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = lq
	lr = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = lr
	co = q
	goto bs
ac:
	cm = cj
	goto br
bn:
	N = a0
	goto bo
bp:
	a7 = N + a1
	if a1 < 4 {
		ap = N
		a8 = 374761393
		goto bG
	}
	ao = N
	cd = 374761393
bH:
	ce = ao + 4
	fG = *(*int32)(unsafe.Add(a, uint32(am+4+ao)))
	cf = base.I32_rotl(fG*-1028477379+cd, int32(17)) * 668265263
	if ao+8 <= a7 {
		ao = ce
		cd = cf
		goto bH
	}
	ap = ce
	a8 = cf
bG:
	if a7 == ap {
		a9 = a8
		goto bI
	}
	fH = *(*int32)(unsafe.Add(a, uint32(am+ap)+4))
	cg = -1
	a9 = base.I32_rotl(fH&int32(int64(cg<<(uint((a7-ap)<<3)%32))^int64(cg))*-1028477379+a8, int32(17)) * 668265263
bI:
	ch = (int32(uint32(a9)>>15) ^ a9) * -2048144777
	ci = (int32(uint32(ch)>>13) ^ ch) * -1028477379
	cj = int32(uint32(ci)>>16) ^ ci
	goto ac
bq:
	bY = bX + N
	bZ = 0
	a2 = bZ
	b0 = bZ
	V = N + 2
	a3 = 374761393
bJ:
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(am+V+2))))
	b2 = int32(int64(b1&255<<(uint(a2)%32)) | int64(b0))
	b3 = a2 + 8
	if b3 != 32 {
		an = b3
		a4 = b2
		W = a3
		goto bK
	}
	b4 = 0
	an = b4
	a4 = b4
	W = base.I32_rotl(b2*-1028477379+a3, int32(17)) * 668265263
bK:
	b5 = int32(uint32(b1) >> 8)
	if b5 == 0 {
		a5 = an
		a6 = a4
		goto bL
	}
	b6 = int32(int64(b5<<(uint(an)%32)) | int64(a4))
	b7 = an + 8
	if b7 == 32 {
		goto bM
	}
	a5 = b7
	a6 = b6
bL:
	if bY <= V {
		goto bN
	}
	ca = a5
	cb = a6
	cc = W
bO:
	a2 = ca
	b0 = cb
	V = V + 2
	a3 = cc
	goto bJ
bN:
	if a5 == 0 {
		X = W
		goto p
	}
	X = base.I32_rotl(a6*-1028477379+W, int32(17)) * 668265263
	goto p
bM:
	b8 = base.I32_rotl(b6*-1028477379+W, int32(17)) * 668265263
	b9 = 0
	if V < bY {
		ca = b9
		cb = b9
		cc = b8
		goto bO
	}
	X = b8
	goto p
s:
	dw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = dw
	goto t
bD:
	if s&-129 != 67 {
		goto bP
	}
	lc = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = lc
	ld = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = ld
	le = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = le
	lf = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = lf
	Fn1679(m, b+3760, b+2720, b+2704)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	goto ah
bE:
	if D&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(D)), float64(2.251799813685248e+15))
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = int64(uint64(D)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = base.F64_convert_i32_u(base.I32_wrap_i64(D))
	goto t
bP:
	lg = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = lg
	lh = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = lh
	li = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = li
	lj = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = lj
	Fn2471(m, b+6016, b+2752, b+2736)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	lk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = lk
	ll = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = ll
	goto ah
q:
	lA = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = lA
	lB = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = lB
	goto ae
bt:
	if dz == 0 {
		goto q
	}
	ly = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = ly
	lz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = lz
	fT = Fn3680(m, b+2544)
	a = m.M
	if fT != 0 {
		goto ae
	}
	goto q
bu:
	fW = Fn3696(m, cq, cp)
	a = m.M
	Y = fW
	goto bv
bw:
	if by != 1 {
		goto ai
	}
	l9 = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	if l9 != 1 {
		goto ai
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = 1
	sU = *(*float64)(unsafe.Add(a, uint32(b)+3776))
	sV = *(*float64)(unsafe.Add(a, uint32(b)+3744))
	*(*float64)(unsafe.Add(a, uint32(b)+3728)) = base.F64_add(sU, sV)
bQ:
	if s == 72 {
		goto bR
	}
	if s != 0 {
		goto bS
	}
	Fn3694(m, 42, 363568)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
af:
	if by != 1 {
		goto bT
	}
	lN = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	if lN == 1 {
		*(*int64)(unsafe.Add(a, uint32(b)+3736)) = 1
		sS = *(*float64)(unsafe.Add(a, uint32(b)+3776))
		sT = *(*float64)(unsafe.Add(a, uint32(b)+3744))
		*(*float64)(unsafe.Add(a, uint32(b)+3728)) = base.F64_add(sS, sT)
		goto ag
	}
bT:
	lO = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = lO
	lP = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = lP
	lQ = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = lQ
	lR = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = lR
	Fn1974(m, b+6016, b+2320, b+2304)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	lS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = lS
	lT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = lT
	goto ag
by:
	l3 = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = l3
	l4 = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = l4
	l5 = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = l5
	l6 = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = l6
	l7 = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = l7
	l8 = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = l8
	Fn1764(m, b+6016, b+2288, b+2272, b+2256)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	goto r
ai:
	ma = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = ma
	mb = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = mb
	mc = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = mc
	md = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = md
	Fn1974(m, b+6016, b+2496, b+2480)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	me = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = me
	mf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = mf
	goto bQ
bS:
	mp = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = mp
	mq = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = mq
	mr = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = mr
	ms = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = ms
	mt = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = mt
	mu = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = mu
	Fn1764(m, b+6016, b+2400, b+2384, b+2368)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	goto r
bR:
	sW = *(*float64)(unsafe.Add(a, uint32(b)+3808))
	ad = *(*float64)(unsafe.Add(a, uint32(b)+3792))
	if base.F64_gt(ad, float64(-1)) == 0 {
		goto aj
	}
	if base.F64_lt(ad, float64(4.294967296e+09)) == 0 {
		goto aj
	}
	as = base.I32_trunc_sat_f64_u(ad)
bU:
	if 2147483646 < uint32(as) {
		goto ak
	}
	if base.F64_ne(ad, base.F64_convert_i32_u(as)) != 0 {
		goto ak
	}
	mg = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = mg
	mh = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = mh
	Fn3771(m, base.I32_trunc_sat_f64_u(sW), as, b+2416)
	a = m.M
	mi = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	sX = *(*float64)(unsafe.Add(a, uint32(b)+3728))
	eJ = sX
	bz = mi
	goto bz
aj:
	if base.F64_gt(ad, float64(0)) != 0 {
		goto bV
	}
	ct = 0
bW:
	as = ct
	goto bU
bV:
	ct = -1
	goto bW
ak:
	mj = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = mj
	mk = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = mk
	ml = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = ml
	mm = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = mm
	mn = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = mn
	mo = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = mo
	Fn1764(m, b+6016, b+2464, b+2448, b+2432)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	goto r
Z:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = 4621256167635550208
	dC = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = dC
	mJ = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	if mJ != dC {
		goto bX
	}
	s0 = *(*float64)(unsafe.Add(a, uint32(b)+3824))
	if base.F64_lt(s0, float64(9)) == 0 {
		goto al
	}
	goto b
a7:
	mF = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = mF
	mG = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = mG
	mH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = mH
	mI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = mI
	f9 = Fn3800(m, b+2176, b+2160)
	a = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	if f9 != -1 {
		goto l
	}
	goto Z
al:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = 4623507967449235456
	dD = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = dD
	mO = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	if mO != dD {
		goto bY
	}
	s1 = *(*float64)(unsafe.Add(a, uint32(b)+3824))
	if base.F64_gt(s1, float64(13)) == 0 {
		goto l
	}
	goto b
bX:
	mK = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = mK
	mL = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = mL
	mM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = mM
	mN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = mN
	gb = Fn3800(m, b+2144, b+2128)
	a = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	if gb == -1 {
		goto b
	}
	goto al
bY:
	mP = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = mP
	mQ = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = mQ
	mR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = mR
	mS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = mS
	gd = Fn3800(m, b+2112, b+2096)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	if gd == 1 {
		goto b
	}
	goto l
m:
	mT = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = mT
	mU = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = mU
	Fn2347(m, b+3712, b+2080)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	eL = *(*float64)(unsafe.Add(a, uint32(b)+3712))
	dF = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	eM = *(*float64)(unsafe.Add(a, uint32(b)+3824))
	dG = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	if dG != 1 {
		goto bZ
	}
	at = base.B2i32(dF != 1) | base.F64_ne(eL, eM)
u:
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+3696)) = base.F64_convert_i32_u(at)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = 4642050131540049920
	dH = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = dH
	mZ = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	if mZ != dH {
		goto b0
	}
	s2 = *(*float64)(unsafe.Add(a, uint32(b)+3712))
	if base.F64_ge(s2, float64(223)) != 0 {
		goto am
	}
v:
	dN = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = dN
b1:
	nG = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = nG
	dO = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = dO
	s5 = *(*float64)(unsafe.Add(a, uint32(b)+3680))
	aw = base.I32_trunc_sat_f64_u(s5)
	bA = dO & 4294967295
	if bA != 0 {
		goto b2
	}
	if aw == 0 {
		goto b3
	}
b2:
	nH = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = nH
	nI = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = nI
	gx = 3
	cD = int32(*(*uint8)(unsafe.Add(a, _consts[177])))
	cE = int32(*(*uint16)(unsafe.Add(a, uint32(cD<<1)+uint32(_consts[64]))))
	bg = cD * 12
	ax = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[65])))
	gy = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[66])))
	if uint32(gy) <= uint32(ax) {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[65]))) = ax + cE
	gz = *(*int32)(unsafe.Add(a, _consts[67]))
	gA = 72
	*(*uint8)(unsafe.Add(a, uint32(gz+int32(uint32(ax)>>4)))) = uint8(gA)
	i = ax
b5:
	cF = 0
	gC = *(*int32)(unsafe.Add(a, _consts[0]))
	ay = gC + i
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = cF
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = gx
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = i + 16
	*(*int32)(unsafe.Add(a, uint32(ay))) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = 0
	if bA != 195 {
		goto b6
	}
	az = c + aw
	gD = *(*int32)(unsafe.Add(a, uint32(az)))
	if gD < 1 {
		goto b7
	}
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(az)+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3840)) = base.F64_convert_i32_u(gE)
b8:
	nP = *(*int64)(unsafe.Add(a, uint32(b)+3848))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = nP
	nQ = *(*int64)(unsafe.Add(a, uint32(b)+3840))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = nQ
	Fn3771(m, i, 0, b+1744)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = 4607182418800017408
	gG = *(*int32)(unsafe.Add(a, uint32(az)))
	if gG < 2 {
		goto an
	}
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(az)+5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3792)) = base.F64_convert_i32_u(gH)
b9:
	if 33030144 <= uint32(b+6016) {
		goto ao
	}
	gK = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(gK-(b+6016)) < 131073 {
		goto ao
	}
	Fn1427(m, b+6016)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
ao:
	aS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = aS
	nZ = *(*int64)(unsafe.Add(a, _consts[171]))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = nZ
	n0 = *(*int64)(unsafe.Add(a, _consts[172]))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = n0
	Fn2475(m, b+6000, b+1696, b+1680)
	a = m.M
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	n1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = n1
	n2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[174])))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = n2
	n3 = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = n3
	n4 = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = n4
	Fn2471(m, b+5968, b+1664, b+1648)
	a = m.M
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	dR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	if 1 < uint64(dR+-1) {
		goto ca
	}
	eN = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	eO = float64(0)
	if base.F64_gt(eN, eO)|base.F64_lt(eN, eO) != 1 {
		goto w
	}
ap:
	n9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = n9
	oa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = oa
	cG = 72
	cH = int32(*(*uint16)(unsafe.Add(a, uint32(g<<1)+uint32(_consts[64]))))
	bh = g * 12
	aA = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[65])))
	gP = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[66])))
	if uint32(gP) <= uint32(aA) {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[65]))) = aA + cH
	gQ = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*uint8)(unsafe.Add(a, uint32(gQ+int32(uint32(aA)>>4)))) = uint8(cG)
	aa = aA
cc:
	aB = c + aa
	*(*int64)(unsafe.Add(a, uint32(aB)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = aa + 16
	cI = 0
	*(*int32)(unsafe.Add(a, uint32(aB))) = cI
	ob = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = ob
	oc = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = oc
	Fn3768(m, aa, cI, b+1616)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aB))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3440)) = base.F64_convert_i32_u(aa)
	dS = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = dS
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = dS
	od = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = od
	Fn2214(m, b+3456, b+1600)
	a = m.M
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	oe = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = oe
	of = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = of
	Fn3771(m, i, 1, b+1584)
	a = m.M
	og = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = og
	oh = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = oh
	Fn3771(m, i, 2, b+1568)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = base.F64_convert_i32_u(i)
	s6 = *(*float64)(unsafe.Add(a, uint32(l0)))
	oi = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+8)))
	if 33030144 <= uint32(b+6016) {
		goto aq
	}
	gT = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(gT-(b+6016)) < 131073 {
		goto aq
	}
	Fn1427(m, b+6016)
	a = m.M
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
aq:
	dT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = dT
	if oi != 72 {
		goto cd
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = 1
	gV = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(s6))))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = base.F64_convert_i32_u(gV)
ce:
	ol = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = ol
	om = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = om
	on = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[174])))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = on
	oo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = oo
	op = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = op
	oq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = oq
	Fn2466(m, b+5984, b+1536, b+1520, b+1504)
	a = m.M
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	cJ = base.I32_wrap_i64(bA)
	if cJ != 72 {
		goto cf
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = 1
	gY = *(*int32)(unsafe.Add(a, uint32(c+aw)))
	*(*float64)(unsafe.Add(a, uint32(b)+3872)) = base.F64_convert_i32_u(gY)
cg:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = 4611686018427387904
	dU = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = dU
	ov = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	if ov != dU {
		goto ch
	}
	s7 = *(*float64)(unsafe.Add(a, uint32(b)+3872))
	if base.F64_gt(s7, float64(2)) != 0 {
		goto ar
	}
	goto b
a8:
	if base.I32_wrap_i64(dE) != 1 {
		goto m
	}
	if base.I32_trunc_sat_f64_u(eK) == 127 {
		goto b
	}
	goto m
bZ:
	cv = base.I32_wrap_i64(dF)
	cw = base.I32_wrap_i64(dG)
	if cw&-129 != 67 {
		goto ci
	}
	if cv&-129 == 67 {
		mV = *(*int64)(unsafe.Add(a, uint32(b)+3720))
		*(*int64)(unsafe.Add(a, uint32(b)+2072)) = mV
		mW = *(*int64)(unsafe.Add(a, uint32(b)+3712))
		*(*int64)(unsafe.Add(a, uint32(b)+2064)) = mW
		mX = *(*int64)(unsafe.Add(a, uint32(b)+3824))
		*(*int64)(unsafe.Add(a, uint32(b)+2048)) = mX
		mY = *(*int64)(unsafe.Add(a, uint32(b)+3832))
		*(*int64)(unsafe.Add(a, uint32(b)+2056)) = mY
		gg = Fn3787(m, b+2064, b+2048)
		a = m.M
		at = base.B2i32(gg == 0)
		goto u
	}
ci:
	if cw != cv {
		at = 1
		goto u
	}
	at = base.B2i32(base.I32_trunc_sat_f64_u(eL) != base.I32_trunc_sat_f64_u(eM))
	goto u
am:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = 4645463015632666624
	dI = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = dI
	m4 = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	if m4 != dI {
		goto cj
	}
	s3 = *(*float64)(unsafe.Add(a, uint32(b)+3712))
	if base.F64_lt(s3, float64(384)) == 0 {
		goto v
	}
ck:
	cx = 72
	cy = int32(*(*uint16)(unsafe.Add(a, uint32(g<<1)+uint32(_consts[64]))))
	be = g * 12
	au = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[65])))
	gl = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[66])))
	if uint32(gl) <= uint32(au) {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[65]))) = au + cy
	gm = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*uint8)(unsafe.Add(a, uint32(gm+int32(uint32(au)>>4)))) = uint8(cx)
	Z = au
cm:
	av = c + Z
	*(*int64)(unsafe.Add(a, uint32(av)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = Z + 16
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(av))) = cz
	m9 = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = m9
	na = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = na
	Fn3768(m, Z, cz, b+1968)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(av))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3488)) = base.F64_convert_i32_u(Z)
	dJ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = dJ
	nb = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = nb
	Fn2214(m, b+6016, b+1952)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	nc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = nc
	nd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = nd
	cA = *(*int32)(unsafe.Add(a, _consts[178]))
	if cA != 72 {
		goto cn
	}
	ne = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	if ne != 1 {
		goto x
	}
	ae = *(*float64)(unsafe.Add(a, uint32(b)+3856))
	if base.F64_gt(ae, float64(-1)) == 0 {
		goto as
	}
	if base.F64_lt(ae, float64(4.294967296e+09)) == 0 {
		goto as
	}
	t = base.I32_trunc_sat_f64_u(ae)
co:
	if 2147483646 < uint32(t) {
		goto at
	}
	if base.F64_ne(ae, base.F64_convert_i32_u(t)) != 0 {
		goto at
	}
	s4 = *(*float64)(unsafe.Add(a, _consts[179]))
	cC = base.I32_trunc_sat_f64_u(s4)
	bf = c + cC
	gq = *(*int32)(unsafe.Add(a, uint32(bf)))
	if uint32(gq) <= uint32(t) {
		goto y
	}
	gr = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	if uint32(gr) <= uint32(t) {
		goto y
	}
	gs = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	E = *(*int64)(unsafe.Add(a, uint32(c+gs+t<<3)))
	if E == 0 {
		goto y
	}
	if 18444492273895866367 < uint64(E) {
		goto cp
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = E
z:
	dL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = dL
	ny = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = ny
	if base.I32_wrap_i64(dL) != 0 {
		goto cq
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3472)) = base.F64_convert_i32_u(cC)
	dM = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = dM
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = dM
	nz = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = nz
	Fn2157(m, b+6016, b+1840, t)
	a = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	nA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = nA
	nB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = nB
cq:
	nC = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = nC
	nD = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = nD
A:
	nE = *(*int64)(unsafe.Add(a, uint32(b)+3848))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = nE
	nF = *(*int64)(unsafe.Add(a, uint32(b)+3840))
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = nF
	goto b1
b0:
	m0 = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = m0
	m1 = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = m1
	m2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = m2
	m3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = m3
	gh = Fn3800(m, b+2032, b+2016)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	if 1 < uint32(gh) {
		goto v
	}
	goto am
cj:
	m5 = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = m5
	m6 = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = m6
	m7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = m7
	m8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = m8
	gj = Fn3800(m, b+2000, b+1984)
	a = m.M
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	if gj != -1 {
		goto v
	}
	goto ck
cl:
	gn = Fn3696(m, cy, cx)
	a = m.M
	Z = gn
	goto cm
y:
	dK = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = dK
	goto z
x:
	ns = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = ns
	nt = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = nt
	nu = *(*int64)(unsafe.Add(a, _consts[179]))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = nu
	nv = *(*int64)(unsafe.Add(a, _consts[178]))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = nv
	Fn2471(m, b+6016, b+1904, b+1888)
	a = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	nw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = nw
	nx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = nx
	goto A
cn:
	if cA&-129 != 67 {
		goto x
	}
	nl = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	if nl != 1 {
		goto x
	}
	nm = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = nm
	nn = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = nn
	no = *(*int64)(unsafe.Add(a, _consts[179]))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = no
	np = *(*int64)(unsafe.Add(a, _consts[178]))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = np
	Fn1679(m, b+6016, b+1936, b+1920)
	a = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	nq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = nq
	nr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = nr
	goto A
as:
	if base.F64_gt(ae, float64(0)) != 0 {
		goto cr
	}
	cB = 0
cs:
	t = cB
	goto co
cr:
	cB = -1
	goto cs
at:
	nf = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = nf
	ng = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = ng
	nh = *(*int64)(unsafe.Add(a, _consts[179]))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = nh
	ni = *(*int64)(unsafe.Add(a, _consts[178]))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = ni
	Fn2471(m, b+6016, b+1872, b+1856)
	a = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	nj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = nj
	nk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = nk
	goto A
cp:
	if E&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(E)), float64(2.251799813685248e+15))
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = int64(uint64(E)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = base.F64_convert_i32_u(base.I32_wrap_i64(E))
	goto z
b3:
	eP = float64(0)
	if base.F64_gt(aV, eP)|base.F64_lt(aV, eP) != 1 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = 1
	K = base.F64_add(e, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+3872)) = K
	cO = *(*int32)(unsafe.Add(a, uint32(b)+3912))
	if cO != 72 {
		goto ct
	}
	if base.F64_gt(K, float64(-1)) == 0 {
		goto au
	}
	if base.F64_lt(K, float64(4.294967296e+09)) == 0 {
		goto au
	}
	v = base.I32_trunc_sat_f64_u(K)
cu:
	if 2147483646 < uint32(v) {
		goto av
	}
	if base.F64_ne(K, base.F64_convert_i32_u(v)) != 0 {
		goto av
	}
	s9 = *(*float64)(unsafe.Add(a, uint32(b)+3904))
	cQ = base.I32_trunc_sat_f64_u(s9)
	bj = c + cQ
	hg = *(*int32)(unsafe.Add(a, uint32(bj)))
	if uint32(hg) <= uint32(v) {
		goto B
	}
	hh = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	if uint32(hh) <= uint32(v) {
		goto B
	}
	hi = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	F = *(*int64)(unsafe.Add(a, uint32(c+hi+v<<3)))
	if F == 0 {
		goto B
	}
	if 18444492273895866367 < uint64(F) {
		goto cv
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = F
C:
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = dZ
	pd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = pd
	if base.I32_wrap_i64(dZ) != 0 {
		goto cw
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3408)) = base.F64_convert_i32_u(cQ)
	d0 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = d0
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = d0
	pe = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = pe
	Fn2157(m, b+6016, b+1200, v)
	a = m.M
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	pf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = pf
	pg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = pg
cw:
	ph = *(*int64)(unsafe.Add(a, uint32(b)+3848))
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = ph
	pi = *(*int64)(unsafe.Add(a, uint32(b)+3840))
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = pi
D:
	eQ = *(*float64)(unsafe.Add(a, uint32(b)+3856))
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	if d1 != 1 {
		goto cx
	}
	if base.F64_eq(eQ, float64(776)) != 0 {
		goto aw
	}
d:
	pL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = pL
	pM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = pM
	Fn3806(m, b+6016, b+1008, 402440, 1716992)
	a = m.M
	hK = m.ExcPending
	if hK != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = bB
	pN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = pN
	if 1 < uint64(bB+-1) {
		goto cy
	}
	eR = *(*float64)(unsafe.Add(a, uint32(b)+3872))
	eS = float64(0)
	if base.F64_gt(eR, eS)|base.F64_lt(eR, eS) == 1 {
		goto ax
	}
e:
	sv = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = sv
	sw = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = sw
	jD = 3
	de = int32(*(*uint8)(unsafe.Add(a, _consts[177])))
	df = int32(*(*uint16)(unsafe.Add(a, uint32(de<<1)+uint32(_consts[64]))))
	bu = de * 12
	aO = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[65])))
	jE = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[66])))
	if uint32(jE) <= uint32(aO) {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[65]))) = aO + df
	jF = *(*int32)(unsafe.Add(a, _consts[67]))
	jG = 72
	*(*uint8)(unsafe.Add(a, uint32(jF+int32(uint32(aO)>>4)))) = uint8(jG)
	A = aO
cA:
	dg = 0
	jI = *(*int32)(unsafe.Add(a, _consts[0]))
	aP = jI + A
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = dg
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = jD
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = A + 16
	*(*int32)(unsafe.Add(a, uint32(aP))) = dg
	sx = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = sx
	sy = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = sy
	Fn3768(m, A, 0, b+80)
	a = m.M
	dh = c + A
	di = 2
	*(*int32)(unsafe.Add(a, uint32(dh))) = di
	*(*int64)(unsafe.Add(a, uint32(dh)+24)) = -536561674354688
	sz = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = sz
	sA = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = sA
	Fn3768(m, A, di, b+64)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+3856)) = base.F64_convert_i32_u(A)
	ts = *(*float64)(unsafe.Add(a, uint32(l0)))
	sB = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+8)))
	if 33030144 <= uint32(b+6016) {
		goto ay
	}
	jJ = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(jJ-(b+6016)) < 131073 {
		goto ay
	}
	Fn1427(m, b+6016)
	a = m.M
	jK = m.ExcPending
	if jK != 0 {
		goto a
	}
ay:
	ex = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = ex
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = ex
	if sB != 72 {
		goto cB
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = 1
	jL = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(ts))))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = base.F64_convert_i32_u(jL)
az:
	sE = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = sE
	sF = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = sF
	sG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[174])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = sG
	sH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = sH
	sI = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b))) = sI
	sJ = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = sJ
	Fn2466(m, b+5984, b+32, b+16, b)
	a = m.M
	jN = m.ExcPending
	if jN != 0 {
		goto a
	}
	goto b
b4:
	gB = Fn3696(m, cE, 72)
	a = m.M
	i = gB
	goto b5
an:
	nV = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = nV
	nW = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = nW
	nX = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = nX
	nY = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = nY
	Fn2462(m, b+3792, b+1728, b+1712)
	a = m.M
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	goto b9
b6:
	nR = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = nR
	nS = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = nS
	nT = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = nT
	nU = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = nU
	Fn2462(m, b+6016, b+1824, b+1808)
	a = m.M
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	dP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = dQ
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = dQ
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = dP
	Fn3771(m, i, 0, b+1792)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = 4607182418800017408
	goto an
b7:
	nJ = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = nJ
	nK = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = nK
	nL = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = nL
	nM = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = nM
	Fn2462(m, b+6016, b+1776, b+1760)
	a = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	nN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = nN
	nO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = nO
	goto b8
w:
	n7 = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = n7
	n8 = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = n8
	goto ap
ca:
	if dR == 0 {
		goto w
	}
	n5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = n5
	n6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = n6
	gO = Fn3680(m, b+1632)
	a = m.M
	if gO != 0 {
		goto ap
	}
	goto w
cb:
	gR = Fn3696(m, cH, cG)
	a = m.M
	aa = gR
	goto cc
cd:
	oj = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = oj
	ok = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = ok
	Fn2465(m, b+6000, b+1552)
	a = m.M
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	goto ce
cf:
	or = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = or
	os = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = os
	Fn2465(m, b+6016, b+1488)
	a = m.M
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	ot = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = ot
	ou = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = ou
	goto cg
ar:
	oA = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = oA
	oB = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = oB
	g2 = 3
	cK = int32(*(*uint8)(unsafe.Add(a, _consts[177])))
	cL = int32(*(*uint16)(unsafe.Add(a, uint32(cK<<1)+uint32(_consts[64]))))
	bi = cK * 12
	aC = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[65])))
	g3 = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[66])))
	if uint32(g3) <= uint32(aC) {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[65]))) = aC + cL
	g4 = *(*int32)(unsafe.Add(a, _consts[67]))
	g5 = 72
	*(*uint8)(unsafe.Add(a, uint32(g4+int32(uint32(aC)>>4)))) = uint8(g5)
	u = aC
cD:
	cM = 0
	g7 = *(*int32)(unsafe.Add(a, _consts[0]))
	aD = g7 + u
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = cM
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = g2
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = u + 16
	*(*int32)(unsafe.Add(a, uint32(aD))) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = 4611686018427387904
	if cJ != 195 {
		goto aA
	}
	cN = c + aw
	g8 = *(*int32)(unsafe.Add(a, uint32(cN)))
	if g8 < 3 {
		goto aA
	}
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(cN)+6)))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3808)) = base.F64_convert_i32_u(g9)
cE:
	oI = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = oI
	oJ = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = oJ
	Fn3771(m, u, 0, b+1408)
	a = m.M
	dV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = dV
	dW = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = dW
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = dW
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = dV
	Fn3771(m, u, 1, b+1392)
	a = m.M
	oK = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = oK
	oL = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = oL
	Fn3771(m, u, 2, b+1376)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+3792)) = base.F64_convert_i32_u(u)
	s8 = *(*float64)(unsafe.Add(a, uint32(l0)))
	oM = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+8)))
	if 33030144 <= uint32(b+6016) {
		goto aB
	}
	hb = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(hb-(b+6016)) < 131073 {
		goto aB
	}
	Fn1427(m, b+6016)
	a = m.M
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
aB:
	dX = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = dX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = dX
	if oM != 72 {
		goto cF
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = 1
	hd = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(s8))))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = base.F64_convert_i32_u(hd)
cG:
	oP = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = oP
	oQ = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = oQ
	oR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[174])))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = oR
	oS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = oS
	oT = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = oT
	oU = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = oU
	Fn2466(m, b+5984, b+1344, b+1328, b+1312)
	a = m.M
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	e = base.F64_add(e, float64(1))
	goto f
ch:
	ow = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = ow
	ox = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = ox
	oy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = oy
	oz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = oz
	g0 = Fn3800(m, b+1472, b+1456)
	a = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	if g0 != 1 {
		goto b
	}
	goto ar
cC:
	g6 = Fn3696(m, cL, 72)
	a = m.M
	u = g6
	goto cD
aA:
	oC = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = oC
	oD = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = oD
	oE = *(*int64)(unsafe.Add(a, uint32(b)+3840))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = oE
	oF = *(*int64)(unsafe.Add(a, uint32(b)+3848))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = oF
	Fn2462(m, b+6016, b+1440, b+1424)
	a = m.M
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	oG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = oG
	oH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = oH
	goto cE
cF:
	oN = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = oN
	oO = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = oO
	Fn2465(m, b+6000, b+1360)
	a = m.M
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	goto cG
B:
	dY = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = dY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = dY
	goto C
ct:
	if cO&-129 != 67 {
		goto cH
	}
	o1 = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = o1
	o2 = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = o2
	o3 = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = o3
	o4 = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = o4
	Fn1679(m, b+6016, b+1264, b+1248)
	a = m.M
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	o5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = o5
	o6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = o6
	goto D
au:
	if base.F64_gt(K, float64(0)) != 0 {
		goto cI
	}
	cP = 0
cJ:
	v = cP
	goto cu
cI:
	cP = -1
	goto cJ
av:
	oV = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = oV
	oW = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = oW
	oX = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = oX
	oY = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = oY
	Fn2471(m, b+6016, b+1232, b+1216)
	a = m.M
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
	oZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = oZ
	o0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = o0
	goto D
cv:
	if F&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(F)), float64(2.251799813685248e+15))
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = int64(uint64(F)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = base.F64_convert_i32_u(base.I32_wrap_i64(F))
	goto C
cH:
	o7 = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = o7
	o8 = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = o8
	o9 = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = o9
	pa = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = pa
	Fn2471(m, b+6016, b+1296, b+1280)
	a = m.M
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	pb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = pb
	pc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = pc
	goto D
aw:
	aW = *(*float64)(unsafe.Add(a, uint32(b)+3712))
	ac = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	if ac != 1 {
		goto cK
	}
	if base.F64_eq(aW, float64(97)) != 0 {
		goto g
	}
	if base.F64_eq(aW, float64(111)) != 0 {
		goto g
	}
	if base.F64_ne(aW, float64(117)) != 0 {
		goto d
	}
g:
	pj = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = pj
	pk = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = pk
	ho = 3
	cR = int32(*(*uint8)(unsafe.Add(a, _consts[177])))
	cS = int32(*(*uint16)(unsafe.Add(a, uint32(cR<<1)+uint32(_consts[64]))))
	bl = cR * 12
	aE = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[65])))
	hp = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[66])))
	if uint32(hp) <= uint32(aE) {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[65]))) = aE + cS
	hq = *(*int32)(unsafe.Add(a, _consts[67]))
	hr = 72
	*(*uint8)(unsafe.Add(a, uint32(hq+int32(uint32(aE)>>4)))) = uint8(hr)
	w = aE
cM:
	cT = 0
	ht = *(*int32)(unsafe.Add(a, _consts[0]))
	aF = ht + w
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = cT
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = ho
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = w + 16
	*(*int32)(unsafe.Add(a, uint32(aF))) = cT
	pl = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = pl
	pm = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = pm
	Fn3768(m, w, 0, b+1184)
	a = m.M
	cU = c + w
	cV = 2
	*(*int32)(unsafe.Add(a, uint32(cU))) = cV
	*(*int64)(unsafe.Add(a, uint32(cU)+24)) = -536561674354688
	pn = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = pn
	po = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = po
	Fn3768(m, w, cV, b+1168)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+3856)) = base.F64_convert_i32_u(w)
	ta = *(*float64)(unsafe.Add(a, uint32(l0)))
	pp = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+8)))
	if 33030144 <= uint32(b+6016) {
		goto aC
	}
	hu = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(hu-(b+6016)) < 131073 {
		goto aC
	}
	Fn1427(m, b+6016)
	a = m.M
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
aC:
	d2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = d2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = d2
	if pp != 72 {
		goto cN
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = 1
	hw = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(ta))))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = base.F64_convert_i32_u(hw)
cO:
	ps = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = ps
	pt = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = pt
	pu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[174])))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = pu
	pv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = pv
	pw = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = pw
	px = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = px
	Fn2466(m, b+5984, b+1136, b+1120, b+1104)
	a = m.M
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
	py = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = py
	pz = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = pz
	hz = 3
	cW = int32(*(*uint8)(unsafe.Add(a, _consts[177])))
	cX = int32(*(*uint16)(unsafe.Add(a, uint32(cW<<1)+uint32(_consts[64]))))
	bm = cW * 12
	aG = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[65])))
	hA = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[66])))
	if uint32(hA) <= uint32(aG) {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[65]))) = aG + cX
	hB = *(*int32)(unsafe.Add(a, _consts[67]))
	hC = 72
	*(*uint8)(unsafe.Add(a, uint32(hB+int32(uint32(aG)>>4)))) = uint8(hC)
	P = aG
cQ:
	cY = 0
	hE = *(*int32)(unsafe.Add(a, _consts[0]))
	aH = hE + P
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = cY
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = hz
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = P + 16
	*(*int32)(unsafe.Add(a, uint32(aH))) = cY
	bn = c + P
	*(*int64)(unsafe.Add(a, uint32(bn)+24)) = -1662461580739960
	*(*int64)(unsafe.Add(a, uint32(bn)+16)) = 4636807660098813952
	cZ = 2
	*(*int32)(unsafe.Add(a, uint32(bn))) = cZ
	pA = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = pA
	pB = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = pB
	Fn3768(m, P, cZ, b+1088)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+3856)) = base.F64_convert_i32_u(P)
	tb = *(*float64)(unsafe.Add(a, uint32(l0)))
	pC = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+8)))
	if 33030144 <= uint32(b+6016) {
		goto aD
	}
	hF = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(hF-(b+6016)) < 131073 {
		goto aD
	}
	Fn1427(m, b+6016)
	a = m.M
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
aD:
	d3 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = d3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = d3
	if pC != 72 {
		goto cR
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = 1
	hH = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(tb))))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = base.F64_convert_i32_u(hH)
cS:
	pF = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = pF
	pG = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = pG
	pH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[174])))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = pH
	pI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = pI
	pJ = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = pJ
	pK = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = pK
	Fn2466(m, b+5984, b+1056, b+1040, b+1024)
	a = m.M
	hJ = m.ExcPending
	if hJ != 0 {
		goto a
	}
	e = base.F64_add(K, float64(1))
	goto f
cx:
	if base.I32_wrap_i64(d1) != 1 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(eQ) != 776 {
		goto d
	}
	goto aw
cK:
	bk = base.I32_trunc_sat_f64_u(aW)
	hn = base.B2i32(base.I32_wrap_i64(ac) != 1)
	if base.I32_wrap_i64(ac) != 1 {
		goto cT
	}
	if bk == 97 {
		goto g
	}
cT:
	if base.I32_wrap_i64(ac) != 1 {
		goto cU
	}
	if bk == 111 {
		goto g
	}
cU:
	if base.I32_wrap_i64(ac) != 1 {
		goto d
	}
	if bk != 117 {
		goto d
	}
	goto g
cL:
	hs = Fn3696(m, cS, 72)
	a = m.M
	w = hs
	goto cM
cN:
	pq = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = pq
	pr = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = pr
	Fn2465(m, b+6000, b+1152)
	a = m.M
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	goto cO
cP:
	hD = Fn3696(m, cX, 72)
	a = m.M
	P = hD
	goto cQ
cR:
	pD = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = pD
	pE = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = pE
	Fn2465(m, b+6000, b+1072)
	a = m.M
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	goto cS
ax:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = 4631952216750555136
	d4 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = d4
	pQ = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	if pQ != d4 {
		goto cV
	}
	tc = *(*float64)(unsafe.Add(a, uint32(b)+3824))
	if base.F64_ge(tc, float64(48)) == 0 {
		goto e
	}
cW:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = 4633218854145753088
	d5 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = d5
	pV = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	if pV != d5 {
		goto cX
	}
	td = *(*float64)(unsafe.Add(a, uint32(b)+3824))
	if base.F64_le(td, float64(57)) == 0 {
		goto e
	}
cY:
	f = e
cZ:
	*(*float64)(unsafe.Add(a, uint32(b)+3664)) = f
	d6 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = d6
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = d6
	p0 = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = p0
	Q = *(*int32)(unsafe.Add(a, uint32(b)+3912))
	hQ = base.B2i32(Q != 72)
	if Q != 72 {
		goto c0
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = 1
	te = *(*float64)(unsafe.Add(a, uint32(b)+3904))
	hR = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(te))))
	*(*float64)(unsafe.Add(a, uint32(b)+3840)) = base.F64_convert_i32_u(hR)
c1:
	p5 = *(*int64)(unsafe.Add(a, uint32(b)+3848))
	if p5 != 1 {
		goto c2
	}
	tf = *(*float64)(unsafe.Add(a, uint32(b)+3840))
	if base.F64_lt(f, tf) != 0 {
		goto aE
	}
h:
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = 0
	tk = *(*float64)(unsafe.Add(a, uint32(b)+3904))
	c4 = base.I32_trunc_sat_f64_u(tk)
	bq = c + c4
	tl = *(*float64)(unsafe.Add(a, uint32(b)+3664))
	q6 = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+3912))
	o = e
c3:
	*(*float64)(unsafe.Add(a, uint32(b)+3632)) = o
	ef = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = ef
	if q6 != ef {
		goto c4
	}
	if base.F64_lt(o, tl) != 0 {
		goto aF
	}
aG:
	n = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	aK = base.I32_wrap_i64(n)
	is = base.B2i32(aK != 72)
	if aK != 72 {
		goto c5
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = 1
	tp = *(*float64)(unsafe.Add(a, uint32(b)+3648))
	it = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(tp))))
	*(*float64)(unsafe.Add(a, uint32(b)+3856)) = base.F64_convert_i32_u(it)
c6:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = 4607182418800017408
	el = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = el
	rX = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	if rX != el {
		goto c7
	}
	eT = *(*float64)(unsafe.Add(a, uint32(b)+3648))
	tq = *(*float64)(unsafe.Add(a, uint32(b)+3856))
	if base.F64_gt(tq, float64(1)) == 0 {
		eV = eT
		goto aH
	}
	L = eT
c8:
	aT = n & -129
	ix = base.B2i32(aT != 67)
	if aT != 67 {
		goto aI
	}
	j = base.I32_trunc_sat_f64_u(L)
	iy = *(*int32)(unsafe.Add(a, _consts[180]))
	if iy != j {
		goto c9
	}
	iz = 0
	*(*int32)(unsafe.Add(a, _consts[181])) = iz
c9:
	iA = *(*int32)(unsafe.Add(a, _consts[182]))
	if iA != j {
		goto da
	}
	iB = 0
	*(*int32)(unsafe.Add(a, _consts[183])) = iB
da:
	iC = *(*int32)(unsafe.Add(a, _consts[184]))
	if iC != j {
		goto db
	}
	iD = 0
	*(*int32)(unsafe.Add(a, _consts[185])) = iD
db:
	iE = *(*int32)(unsafe.Add(a, _consts[186]))
	if iE != j {
		goto dc
	}
	iF = 0
	*(*int32)(unsafe.Add(a, _consts[187])) = iF
dc:
	iG = *(*int32)(unsafe.Add(a, _consts[188]))
	if iG != j {
		goto dd
	}
	iH = 0
	*(*int32)(unsafe.Add(a, _consts[189])) = iH
dd:
	iI = *(*int32)(unsafe.Add(a, _consts[190]))
	if iI != j {
		goto de
	}
	iJ = 0
	*(*int32)(unsafe.Add(a, _consts[191])) = iJ
de:
	iK = *(*int32)(unsafe.Add(a, _consts[192]))
	if iK != j {
		goto df
	}
	iL = 0
	*(*int32)(unsafe.Add(a, _consts[193])) = iL
df:
	iM = *(*int32)(unsafe.Add(a, _consts[194]))
	if iM != j {
		goto aI
	}
	iN = 0
	*(*int32)(unsafe.Add(a, _consts[195])) = iN
aI:
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+3840)) = L
	if aK != 72 {
		goto dg
	}
	da = base.I32_trunc_sat_f64_u(L)
	bs = c + da
	iO = *(*int32)(unsafe.Add(a, uint32(bs)))
	if iO == 0 {
		goto E
	}
	iP = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	if iP == 0 {
		goto E
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	J = *(*int64)(unsafe.Add(a, uint32(c+iQ)))
	if J == 0 {
		goto E
	}
	if 18444492273895866367 < uint64(J) {
		goto dh
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = J
F:
	er = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = er
	sa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = sa
	if base.I32_wrap_i64(er) != 0 {
		goto di
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3328)) = base.F64_convert_i32_u(da)
	es = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = es
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = es
	sb = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = sb
	Fn2157(m, b+6016, b+432, 0)
	a = m.M
	iT = m.ExcPending
	if iT != 0 {
		goto a
	}
	sc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = sc
	sd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = sd
di:
	se = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = se
	sf = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = sf
aJ:
	sg = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = sg
	sh = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = sh
	iU = Fn3786(m, b+416, 3016, 1)
	a = m.M
	if iU == 0 {
		bE = L
		ev = aT
		goto aK
	}
	if aT != 67 {
		goto aL
	}
	k = base.I32_trunc_sat_f64_u(L)
	iV = *(*int32)(unsafe.Add(a, _consts[180]))
	if iV != k {
		goto dj
	}
	iW = 0
	*(*int32)(unsafe.Add(a, _consts[181])) = iW
dj:
	iX = *(*int32)(unsafe.Add(a, _consts[182]))
	if iX != k {
		goto dk
	}
	iY = 0
	*(*int32)(unsafe.Add(a, _consts[183])) = iY
dk:
	iZ = *(*int32)(unsafe.Add(a, _consts[184]))
	if iZ != k {
		goto dl
	}
	i0 = 0
	*(*int32)(unsafe.Add(a, _consts[185])) = i0
dl:
	i1 = *(*int32)(unsafe.Add(a, _consts[186]))
	if i1 != k {
		goto dm
	}
	i2 = 0
	*(*int32)(unsafe.Add(a, _consts[187])) = i2
dm:
	i3 = *(*int32)(unsafe.Add(a, _consts[188]))
	if i3 != k {
		goto dn
	}
	i4 = 0
	*(*int32)(unsafe.Add(a, _consts[189])) = i4
dn:
	i5 = *(*int32)(unsafe.Add(a, _consts[190]))
	if i5 != k {
		goto do
	}
	i6 = 0
	*(*int32)(unsafe.Add(a, _consts[191])) = i6
do:
	i7 = *(*int32)(unsafe.Add(a, _consts[192]))
	if i7 != k {
		goto dp
	}
	i8 = 0
	*(*int32)(unsafe.Add(a, _consts[193])) = i8
dp:
	i9 = *(*int32)(unsafe.Add(a, _consts[194]))
	if i9 != k {
		goto aL
	}
	ja = 0
	*(*int32)(unsafe.Add(a, _consts[195])) = ja
aL:
	*(*float64)(unsafe.Add(a, uint32(b)+3840)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = n
	et = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = et
	eu = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = eu
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = et
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = eu
	si = *(*int64)(unsafe.Add(a, uint32(b)+3840))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = si
	Fn2470(m, b+3648, b+400, b+384)
	a = m.M
	jb = m.ExcPending
	if jb != 0 {
		goto a
	}
	goto aG
cy:
	if bB == 0 {
		goto e
	}
	pO = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = pO
	pP = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = pP
	hL = Fn3680(m, b+992)
	a = m.M
	if hL == 0 {
		goto e
	}
	goto ax
cV:
	pR = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = pR
	pS = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = pS
	pT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = pT
	pU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = pU
	hM = Fn3800(m, b+976, b+960)
	a = m.M
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	if 1 < uint32(hM) {
		goto e
	}
	goto cW
cX:
	pW = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = pW
	pX = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = pX
	pY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = pY
	pZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = pZ
	hO = Fn3800(m, b+944, b+928)
	a = m.M
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
	if 0 < hO {
		goto e
	}
	goto cY
c0:
	p1 = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = p1
	p2 = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = p2
	Fn2465(m, b+6016, b+912)
	a = m.M
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	p3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = p3
	p4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = p4
	goto c1
aE:
	if Q != 72 {
		goto dq
	}
	if base.F64_gt(f, float64(-1)) == 0 {
		goto aM
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto aM
	}
	x = base.I32_trunc_sat_f64_u(f)
dr:
	if 2147483646 < uint32(x) {
		goto aN
	}
	if base.F64_ne(f, base.F64_convert_i32_u(x)) != 0 {
		goto aN
	}
	tg = *(*float64)(unsafe.Add(a, uint32(b)+3904))
	c1 = base.I32_trunc_sat_f64_u(tg)
	bo = c + c1
	hV = *(*int32)(unsafe.Add(a, uint32(bo)))
	if uint32(hV) <= uint32(x) {
		goto G
	}
	hW = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	if uint32(hW) <= uint32(x) {
		goto G
	}
	hX = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	G = *(*int64)(unsafe.Add(a, uint32(c+hX+x<<3)))
	if G == 0 {
		goto G
	}
	if 18444492273895866367 < uint64(G) {
		goto ds
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = G
H:
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = d8
	qs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = qs
	if base.I32_wrap_i64(d8) != 0 {
		goto dt
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3392)) = base.F64_convert_i32_u(c1)
	d9 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = d9
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = d9
	qt = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = qt
	Fn2157(m, b+6016, b+768, x)
	a = m.M
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	qu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = qu
	qv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = qv
dt:
	qw = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = qw
	qx = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = qx
I:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = 4631952216750555136
	ea = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = ea
	qy = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	if qy != ea {
		goto du
	}
	th = *(*float64)(unsafe.Add(a, uint32(b)+3808))
	if base.F64_ge(th, float64(48)) == 0 {
		goto h
	}
dv:
	if Q != 72 {
		goto dw
	}
	if base.F64_gt(f, float64(-1)) == 0 {
		goto aO
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto aO
	}
	y = base.I32_trunc_sat_f64_u(f)
dx:
	if 2147483646 < uint32(y) {
		goto aP
	}
	if base.F64_ne(f, base.F64_convert_i32_u(y)) != 0 {
		goto aP
	}
	ti = *(*float64)(unsafe.Add(a, uint32(b)+3904))
	c3 = base.I32_trunc_sat_f64_u(ti)
	bp = c + c3
	h4 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if uint32(h4) <= uint32(y) {
		goto J
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	if uint32(h5) <= uint32(y) {
		goto J
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	H = *(*int64)(unsafe.Add(a, uint32(c+h6+y<<3)))
	if H == 0 {
		goto J
	}
	if 18444492273895866367 < uint64(H) {
		goto dy
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = H
K:
	ec = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = ec
	qV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = qV
	if base.I32_wrap_i64(ec) != 0 {
		goto dz
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = base.F64_convert_i32_u(c3)
	ed = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = ed
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ed
	qW = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = qW
	Fn2157(m, b+6016, b+624, y)
	a = m.M
	ia = m.ExcPending
	if ia != 0 {
		goto a
	}
	qX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = qX
	qY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = qY
dz:
	qZ = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = qZ
	q0 = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = q0
L:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = 4633218854145753088
	ee = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = ee
	q1 = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	if q1 != ee {
		goto dA
	}
	tj = *(*float64)(unsafe.Add(a, uint32(b)+3808))
	if base.F64_le(tj, float64(57)) == 0 {
		goto h
	}
dB:
	f = base.F64_add(f, float64(1))
	goto cZ
c2:
	p6 = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = p6
	p7 = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = p7
	p8 = *(*int64)(unsafe.Add(a, uint32(b)+3840))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = p8
	p9 = *(*int64)(unsafe.Add(a, uint32(b)+3848))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = p9
	hT = Fn3800(m, b+896, b+880)
	a = m.M
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	if hT != -1 {
		goto h
	}
	goto aE
G:
	d7 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = d7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = d7
	goto H
dq:
	if Q&-129 != 67 {
		goto dC
	}
	qg = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = qg
	qh = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = qh
	qi = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = qi
	qj = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = qj
	Fn1679(m, b+6016, b+832, b+816)
	a = m.M
	hZ = m.ExcPending
	if hZ != 0 {
		goto a
	}
	qk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = qk
	ql = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = ql
	goto I
aM:
	if base.F64_gt(f, float64(0)) != 0 {
		goto dD
	}
	c0 = 0
dE:
	x = c0
	goto dr
dD:
	c0 = -1
	goto dE
aN:
	qa = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = qa
	qb = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = qb
	qc = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = qc
	qd = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = qd
	Fn2471(m, b+6016, b+800, b+784)
	a = m.M
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
	qe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = qe
	qf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = qf
	goto I
ds:
	if G&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(G)), float64(2.251799813685248e+15))
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = int64(uint64(G)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = base.F64_convert_i32_u(base.I32_wrap_i64(G))
	goto H
dC:
	qm = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = qm
	qn = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = qn
	qo = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = qo
	qp = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = qp
	Fn2471(m, b+6016, b+864, b+848)
	a = m.M
	h0 = m.ExcPending
	if h0 != 0 {
		goto a
	}
	qq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = qq
	qr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = qr
	goto I
du:
	qz = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = qz
	qA = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = qA
	qB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = qB
	qC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = qC
	h2 = Fn3800(m, b+752, b+736)
	a = m.M
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
	if 1 < uint32(h2) {
		goto h
	}
	goto dv
J:
	eb = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = eb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = eb
	goto K
dw:
	if Q&-129 != 67 {
		goto dF
	}
	qJ = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = qJ
	qK = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = qK
	qL = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = qL
	qM = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = qM
	Fn1679(m, b+6016, b+688, b+672)
	a = m.M
	h8 = m.ExcPending
	if h8 != 0 {
		goto a
	}
	qN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = qN
	qO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = qO
	goto L
aO:
	if base.F64_gt(f, float64(0)) != 0 {
		goto dG
	}
	c2 = 0
dH:
	y = c2
	goto dx
dG:
	c2 = -1
	goto dH
aP:
	qD = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = qD
	qE = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = qE
	qF = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = qF
	qG = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = qG
	Fn2471(m, b+6016, b+656, b+640)
	a = m.M
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
	qH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = qH
	qI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = qI
	goto L
dy:
	if H&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(H)), float64(2.251799813685248e+15))
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = int64(uint64(H)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = base.F64_convert_i32_u(base.I32_wrap_i64(H))
	goto K
dF:
	qP = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = qP
	qQ = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = qQ
	qR = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = qR
	qS = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = qS
	Fn2471(m, b+6016, b+720, b+704)
	a = m.M
	h9 = m.ExcPending
	if h9 != 0 {
		goto a
	}
	qT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = qT
	qU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = qU
	goto L
dA:
	q2 = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = q2
	q3 = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = q3
	q4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = q4
	q5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = q5
	ib = Fn3800(m, b+608, b+592)
	a = m.M
	ic = m.ExcPending
	if ic != 0 {
		goto a
	}
	if 0 < ib {
		goto h
	}
	goto dB
aF:
	if c5 != 72 {
		goto dI
	}
	if base.F64_gt(o, float64(-1)) == 0 {
		goto aQ
	}
	if base.F64_lt(o, float64(4.294967296e+09)) == 0 {
		goto aQ
	}
	z = base.I32_trunc_sat_f64_u(o)
dJ:
	if 2147483646 < uint32(z) {
		goto aR
	}
	if base.F64_ne(o, base.F64_convert_i32_u(z)) != 0 {
		goto aR
	}
	ig = *(*int32)(unsafe.Add(a, uint32(bq)))
	if uint32(ig) <= uint32(z) {
		goto M
	}
	ih = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	if uint32(ih) <= uint32(z) {
		goto M
	}
	ii = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	I = *(*int64)(unsafe.Add(a, uint32(c+ii+z<<3)))
	if I == 0 {
		goto M
	}
	if 18444492273895866367 < uint64(I) {
		goto dK
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = I
N:
	eh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = eh
	rt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = rt
	if base.I32_wrap_i64(eh) != 0 {
		goto dL
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3360)) = base.F64_convert_i32_u(c4)
	ei = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = ei
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ei
	ru = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ru
	Fn2157(m, b+6016, b+192, z)
	a = m.M
	im = m.ExcPending
	if im != 0 {
		goto a
	}
	rv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = rv
	rw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = rw
dL:
	rx = *(*int64)(unsafe.Add(a, uint32(b)+3848))
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = rx
	ry = *(*int64)(unsafe.Add(a, uint32(b)+3840))
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = ry
O:
	c7 = 72
	c8 = int32(*(*uint16)(unsafe.Add(a, uint32(g<<1)+uint32(_consts[64]))))
	br = g * 12
	aI = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[65])))
	in = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[66])))
	if uint32(in) <= uint32(aI) {
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[65]))) = aI + c8
	io = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*uint8)(unsafe.Add(a, uint32(io+int32(uint32(aI)>>4)))) = uint8(c7)
	ab = aI
dN:
	aJ = c + ab
	*(*int64)(unsafe.Add(a, uint32(aJ)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = ab + 16
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(aJ))) = c9
	rz = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = rz
	rA = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = rA
	Fn3768(m, ab, c9, b+176)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aJ))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3344)) = base.F64_convert_i32_u(ab)
	ej = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = ej
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ej
	rB = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = rB
	Fn2214(m, b+6016, b+160)
	a = m.M
	iq = m.ExcPending
	if iq != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = bC
	rC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = rC
	ek = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	if ek&4294967167 != 67 {
		goto dO
	}
	if bC&4294967167 != 67 {
		goto P
	}
	rD = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = rD
	rE = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = rE
	rF = *(*int64)(unsafe.Add(a, uint32(b)+3840))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = rF
	rG = *(*int64)(unsafe.Add(a, uint32(b)+3848))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = rG
	Fn3780(m, b+6016, b+112, b+96)
	a = m.M
	rH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = rH
	rI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = rI
aS:
	rP = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = rP
	rQ = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = rQ
	rR = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = rR
	rS = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = rS
	to = *(*float64)(unsafe.Add(a, uint32(b)+3856))
	o = base.F64_add(to, float64(1))
	goto c3
c4:
	q7 = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = q7
	q8 = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = q8
	q9 = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = q9
	ra = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ra
	id = Fn3800(m, b+576, b+560)
	a = m.M
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	if id != -1 {
		goto aG
	}
	goto aF
M:
	eg = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = eg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = eg
	goto N
dI:
	if c5&-129 != 67 {
		goto dP
	}
	rh = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = rh
	ri = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ri
	rj = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = rj
	rk = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = rk
	Fn1679(m, b+6016, b+256, b+240)
	a = m.M
	ik = m.ExcPending
	if ik != 0 {
		goto a
	}
	rl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = rl
	rm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = rm
	goto O
aQ:
	if base.F64_gt(o, float64(0)) != 0 {
		goto dQ
	}
	c6 = 0
dR:
	z = c6
	goto dJ
dQ:
	c6 = -1
	goto dR
aR:
	rb = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = rb
	rc = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = rc
	rd = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = rd
	re = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = re
	Fn2471(m, b+6016, b+224, b+208)
	a = m.M
	ij = m.ExcPending
	if ij != 0 {
		goto a
	}
	rf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = rf
	rg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = rg
	goto O
dK:
	if I&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(I)), float64(2.251799813685248e+15))
		goto N
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = int64(uint64(I)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = base.F64_convert_i32_u(base.I32_wrap_i64(I))
	goto N
dP:
	rn = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = rn
	ro = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ro
	rp = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = rp
	rq = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = rq
	Fn2471(m, b+6016, b+288, b+272)
	a = m.M
	il = m.ExcPending
	if il != 0 {
		goto a
	}
	rr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = rr
	rs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = rs
	goto O
dM:
	ip = Fn3696(m, c8, c7)
	a = m.M
	ab = ip
	goto dN
P:
	rJ = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = rJ
	rK = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = rK
	rL = *(*int64)(unsafe.Add(a, uint32(b)+3840))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = rL
	rM = *(*int64)(unsafe.Add(a, uint32(b)+3848))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = rM
	Fn1593(m, b+6016, b+144, b+128)
	a = m.M
	ir = m.ExcPending
	if ir != 0 {
		goto a
	}
	rN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = rN
	rO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = rO
	goto aS
dO:
	if ek != 1 {
		goto P
	}
	if bC != 1 {
		goto P
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = 1
	tm = *(*float64)(unsafe.Add(a, uint32(b)+3648))
	tn = *(*float64)(unsafe.Add(a, uint32(b)+3840))
	*(*float64)(unsafe.Add(a, uint32(b)+3808)) = base.F64_add(tm, tn)
	goto aS
dS:
	sj = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = sj
	sk = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = sk
	jc = 4
	db = int32(*(*uint8)(unsafe.Add(a, _consts[63])))
	dc = int32(*(*uint16)(unsafe.Add(a, uint32(db<<1)+uint32(_consts[64]))))
	bt = db * 12
	aL = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[65])))
	jd = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[66])))
	if uint32(jd) <= uint32(aL) {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[65]))) = aL + dc
	je = *(*int32)(unsafe.Add(a, _consts[67]))
	jf = 72
	*(*uint8)(unsafe.Add(a, uint32(je+int32(uint32(aL)>>4)))) = uint8(jf)
	R = aL
dU:
	dd = 0
	jh = *(*int32)(unsafe.Add(a, _consts[0]))
	aM = jh + R
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = dd
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = jc
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = R + 16
	*(*int32)(unsafe.Add(a, uint32(aM))) = dd
	aN = c + R
	*(*int64)(unsafe.Add(a, uint32(aN)+32)) = -2234207627640832
	*(*int64)(unsafe.Add(a, uint32(aN)+24)) = -536561674354688
	*(*int64)(unsafe.Add(a, uint32(aN)+16)) = 4631952216750555136
	*(*int32)(unsafe.Add(a, uint32(aN))) = 3
	if ev != 67 {
		goto aT
	}
	l = base.I32_trunc_sat_f64_u(bE)
	ji = *(*int32)(unsafe.Add(a, _consts[180]))
	if ji != l {
		goto dV
	}
	jj = 0
	*(*int32)(unsafe.Add(a, _consts[181])) = jj
dV:
	jk = *(*int32)(unsafe.Add(a, _consts[182]))
	if jk != l {
		goto dW
	}
	jl = 0
	*(*int32)(unsafe.Add(a, _consts[183])) = jl
dW:
	jm = *(*int32)(unsafe.Add(a, _consts[184]))
	if jm != l {
		goto dX
	}
	jn = 0
	*(*int32)(unsafe.Add(a, _consts[185])) = jn
dX:
	jo = *(*int32)(unsafe.Add(a, _consts[186]))
	if jo != l {
		goto dY
	}
	jp = 0
	*(*int32)(unsafe.Add(a, _consts[187])) = jp
dY:
	jq = *(*int32)(unsafe.Add(a, _consts[188]))
	if jq != l {
		goto dZ
	}
	jr = 0
	*(*int32)(unsafe.Add(a, _consts[189])) = jr
dZ:
	js = *(*int32)(unsafe.Add(a, _consts[190]))
	if js != l {
		goto d0
	}
	jt = 0
	*(*int32)(unsafe.Add(a, _consts[191])) = jt
d0:
	ju = *(*int32)(unsafe.Add(a, _consts[192]))
	if ju != l {
		goto d1
	}
	jv = 0
	*(*int32)(unsafe.Add(a, _consts[193])) = jv
d1:
	jw = *(*int32)(unsafe.Add(a, _consts[194]))
	if jw != l {
		goto aT
	}
	jx = 0
	*(*int32)(unsafe.Add(a, _consts[195])) = jx
aT:
	*(*float64)(unsafe.Add(a, uint32(b)+3264)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = n
	sl = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = sl
	Fn3771(m, R, 3, b+368)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+3840)) = base.F64_convert_i32_u(R)
	tr = *(*float64)(unsafe.Add(a, uint32(l0)))
	sm = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+8)))
	if 33030144 <= uint32(b+6016) {
		goto aU
	}
	jy = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(jy-(b+6016)) < 131073 {
		goto aU
	}
	Fn1427(m, b+6016)
	a = m.M
	jz = m.ExcPending
	if jz != 0 {
		goto a
	}
aU:
	ew = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = ew
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = ew
	if sm != 72 {
		goto d2
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = 1
	jA = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(tr))))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = base.F64_convert_i32_u(jA)
d3:
	sp = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = sp
	sq = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = sq
	sr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[174])))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = sr
	ss = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ss
	st = *(*int64)(unsafe.Add(a, uint32(b)+3840))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = st
	su = *(*int64)(unsafe.Add(a, uint32(b)+3848))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = su
	Fn2466(m, b+5984, b+336, b+320, b+304)
	a = m.M
	jC = m.ExcPending
	if jC != 0 {
		goto a
	}
	e = base.F64_add(base.F64_add(f, float64(-1)), float64(1))
	goto f
c5:
	rT = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = rT
	rU = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = rU
	Fn2465(m, b+6016, b+544)
	a = m.M
	iu = m.ExcPending
	if iu != 0 {
		goto a
	}
	rV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = rV
	rW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = rW
	goto c6
aK:
	goto dS
aH:
	bE = eV
	ev = n & -129
	goto aK
c7:
	rY = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = rY
	rZ = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = rZ
	r0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = r0
	r1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = r1
	iv = Fn3800(m, b+528, b+512)
	a = m.M
	iw = m.ExcPending
	if iw != 0 {
		goto a
	}
	eU = *(*float64)(unsafe.Add(a, uint32(b)+3648))
	if iv == 1 {
		L = eU
		goto c8
	}
	eV = eU
	goto aH
E:
	eq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = eq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = eq
	goto F
dg:
	if aK&-129 != 67 {
		goto d4
	}
	em = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = em
	en = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = en
	r2 = *(*int64)(unsafe.Add(a, uint32(b)+3840))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = r2
	r3 = *(*int64)(unsafe.Add(a, uint32(b)+3848))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = r3
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = em
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = en
	Fn1679(m, b+6016, b+464, b+448)
	a = m.M
	iR = m.ExcPending
	if iR != 0 {
		goto a
	}
	r4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = r4
	r5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = r5
	goto aJ
dh:
	if J&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(J)), float64(2.251799813685248e+15))
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = int64(uint64(J)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = base.F64_convert_i32_u(base.I32_wrap_i64(J))
	goto F
d4:
	eo = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = eo
	ep = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = ep
	r6 = *(*int64)(unsafe.Add(a, uint32(b)+3840))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = r6
	r7 = *(*int64)(unsafe.Add(a, uint32(b)+3848))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = r7
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = eo
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ep
	Fn2471(m, b+6016, b+496, b+480)
	a = m.M
	iS = m.ExcPending
	if iS != 0 {
		goto a
	}
	r8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = r8
	r9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = r9
	goto aJ
dT:
	jg = Fn3696(m, dc, 72)
	a = m.M
	R = jg
	goto dU
d2:
	sn = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = sn
	so = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = so
	Fn2465(m, b+6000, b+352)
	a = m.M
	jB = m.ExcPending
	if jB != 0 {
		goto a
	}
	goto d3
cz:
	jH = Fn3696(m, df, 72)
	a = m.M
	A = jH
	goto cA
cB:
	sC = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = sC
	sD = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = sD
	Fn2465(m, b+6000, b+48)
	a = m.M
	jM = m.ExcPending
	if jM != 0 {
		goto a
	}
	goto az
	goto az
}
func Fn3764(m *base.Module, l0 int64) {
	b := m.M
	var e, c, a, f, g, d, h int32
	_ = h
	e = m.G0
	c = 16
	a = e - c
	m.G0 = a
	*(*int64)(unsafe.Add(b, uint32(a))) = l0
	f = *(*int32)(unsafe.Add(b, _consts[196]))
	g = m.G0
	d = g - c
	m.G0 = d
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = a
	h = Fn3653(m, f, 33562151, a)
	b = m.M
	m.G0 = d + c
	base.Wasm_trap_unreachable()
	for {
	}
}
