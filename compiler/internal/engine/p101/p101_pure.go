package p101

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p100"
	"unsafe"
)

func Fn1394(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var dJ, b, dK, dL, c, d, dM, dN, dO, dP, dQ, dR, dS, dT, aD, n int32
	var dU, o, X, dV, aE, aF, aG, dW, dX, dY, dZ, d0, Y, d1, aH, p int32
	var d2, q, Z, d3, aI, aJ, aK, d4, aL, aa, d5, d6, aM, r, d7, s int32
	var ab, d8, aN, aO, aP, d9, ea, eb, ec, ed, ee, aQ, t, ef, u, ac int32
	var eg, aR, aS, aT, eh, ei, ej, ek, el, aU, v, em, w, ad, en, aV int32
	var aW, aX, eo, ep, eq, aY, x, er, y, ae, es, aZ, a0, a1, et, eu int32
	var ev, a2, z, ew, A, af, ex, a3, a4, a5, ey, ez, eA, eB, eC, a6 int32
	var B, eD, C, ag, eE, a7, a8, a9, eF, eG, eH, eI, eJ, ba, D, eK int32
	var E, ah, eL, bb, bc, bd, eM, eN, eO, be, F, eP, G, ai, eQ, bf int32
	var bg, bh, eR, eS, eT, bi, H, eU, I, aj, eV, bj, bk, bl, eW, bm int32
	var ak, eX, eY, eZ, e0, e1, e2, bn, J, e3, K, al, e4, bo, bp, bq int32
	var e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, br, l, fh, L int32
	var am, fi, bs, bt, bu, bv, fj, fk, fl, fm, fn, fo, fp, fq, fr, bw int32
	var N, fs, O, an, ft, bx, by, bz, fu, fv, ao, fw, fx, bA, fy, fz int32
	var fA, ap, aq, fB, fC, fD, fE, fF int32
	var e, bB, fG, fH, fI, bC, fJ, fK, bD, bE, bF, bG, fL, fM, fN, fO int64
	var bH, bI, fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2 int64
	var f3, f4, f5, f6, ar, f7, f8, f9, ga, gb, bJ, gc, bK, bL, gd, ge int64
	var gf, gg, P, bM, gh, gi, gj, gk, gl, gm, as, gn, bN, gp, gq, gr int64
	var gs, gt, gu, gv, gw, gx, gy, gz, gA, bO, bP, gB, gC, bQ, gD, gE int64
	var bR, Q, gF, gG, gH, bS, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR int64
	var gS, at, au, bT, bU, gT, gU, bV, gV, gW, bW, R, gX, gY, gZ, bX int64
	var g0, g1, g2, g3, g4, g5, bY, bZ, g6, g7, b0, g8, g9, ha, hb, hc int64
	var hd, he, hf, av, aw, hg, hh, hi, hj, b1, hk, hl, hm, hn, ho, hp int64
	var b2, b3, b4, b5, hq, hr, b6, hs, ht, b7, S, hu, hv, hw, hx, hy int64
	var hz, hA, hB, hC, hD, hE, ax, ay, b8, b9, hF, hG, ca, hH, hI, cb int64
	var T, hJ, hK, hL, cc, hM, hN, hO, hP, hQ, hR, cd, ce, hS, hT, cf int64
	var hU, hV, hW, hX, hY, hZ, h0, h1, az, aA, h2, h3, h4, h5, cg, h6 int64
	var h7, h8, h9, ia, ib, ic, id, ch, ci, ie, ig, cj, ih, ii, ij, ik int64
	var il, im, in, io, ip, iq, ir, is, it, ck, g, cl, cm, cn, co, iu int64
	var iv, cp, h, cq, cr, cs, ct, iw, ix, iy, iz, iA, iB, U, cu, iC int64
	var iD, cv, V, iE, iF, iG, iH, iI, cw, W, iJ, iK, iL, cx, iM, iN int64
	var cy, iO, iP, cz, cA, aB, aC, iQ, iR, iS, iT, iU, iV, iW, iX, iY int64
	var iZ, cB, cC, i0, i1, i2, i3, i4, i5, i6, i7, cD, cE, i8, i9, ja int64
	var jb, jc, jd, je, jf, jg, jh, ji, jj, jk, cF, jl, jm, jn, jo, jp int64
	var jq, cG, jr, cH, js, jt, ju, cI, jv, jw, cJ, cK, cL, cM, jx, jy int64
	var jz, jA, jB, jC, jD, jE, cN, cO, jF, jG, jH, jI, jJ, jK, jL, jM int64
	var jN, jO, jP, jQ, jR, jS, jT, jU, jV, jW, cP, cQ, jX, jY, cR, jZ int64
	var j0, j1, j2, j3, j4, j5, j6, j7, j8, j9, ka, kb, kc, kd, ke, cS int64
	var i, cT, cU, cV, cW, kf, kg, kh, ki, kj, kk, kl, km, kn, ko, cX int64
	var j, cY, cZ, c0, c1, kp, kq, c2, k, c3, c4, c5, c6, kr, ks int64
	var f, kt, c7, c8, ku, kv, c9, da, kw, kx, db, dc, ky, kz, dd, de float64
	var kA, kB, df, dg, kC, dh, di, kD, kE, kF, dj, dk, kG, dl, dm, kH float64
	var kI, dn, do, kJ, kK, dp, dq, kL, kM, dr, ds, kN, kO, kP, dt, du float64
	var kQ, dv, dw, kR, kS, dx, dy, kT, kU, dz, dA, kV, kW, kX, kY, dB float64
	var dC, kZ, k0, k1, dD, dE, k2, k3, k4, dF, dG, k5, k6, dH, dI float64
	dJ = m.G0
	b = dJ - 5600
	m.G0 = b
	if 33030144 <= uint32(b+3536) {
		goto n
	}
	dK = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(dK-(b+3536)) < 131073 {
		goto n
	}
	Fn8678(m, b+3536)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
n:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = e
	f = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = 37
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	d = c + l1
	bB = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	kt = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3504)) = kt
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = bB
	fG = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = fG
	Fn10157(m, b+3488, b+2576, 455016, 4087968)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	dN = *(*int32)(unsafe.Add(a, uint32(b)+3496))
	if dN != 6 {
		goto U
	}
	fH = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = fI
	Fn8778(m, b+3328, b+2496)
	a = m.M
	bC = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	if 1 < uint64(bC+-1) {
		goto V
	}
	c7 = *(*float64)(unsafe.Add(a, uint32(b)+3328))
	c8 = float64(0)
	if base.F64_gt(c7, c8)|base.F64_lt(c7, c8) == 1 {
		goto o
	}
p:
	fV = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = fY
	Fn9881(m, b+5584, b+2400, b+2384)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = f0
W:
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = f2
X:
	aD = 0
	ku = *(*float64)(unsafe.Add(a, uint32(l3)))
	f3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if f3 == 7 {
		goto Y
	}
	n = aD
Z:
	if n == 0 {
		o = aD
		goto aa
	}
	dU = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = dU
aa:
	if o == 0 {
		goto q
	}
	X = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[4])))
	if int32(uint32(X)>>16) != o {
		goto q
	}
	dV = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	aE = c + dV
	aF = X & 65535
	aG = aF << 3
	f4 = int64(*(*uint8)(unsafe.Add(a, uint32(aE+aF+aG&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = f4
	kv = *(*float64)(unsafe.Add(a, uint32(aE+aG+X&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = kv
ab:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = ar
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = f7
	if 1 < uint64(ar+-1) {
		goto ac
	}
	c9 = *(*float64)(unsafe.Add(a, uint32(b)+3520))
	da = float64(0)
	if base.F64_gt(c9, da)|base.F64_lt(c9, da) != 1 {
		goto h
	}
ad:
	c2 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = c2
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = k
	c3 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = c3
	c4 = 4691593300853915648
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = c4
	c5 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = k
	c6 = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = k
	Fn9118(m, b+3312, b+2336, b+2320, b+2304, b+2288)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	kr = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = kr
	ks = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = ks
	Fn10015(m, b+2272)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
U:
	bH = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = bH
	Fn10157(m, b+3360, b+2560, 96720, 6232344)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	fP = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = fU
	Fn9870(m, b+3472, b+2544, b+2528, b+2512)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	goto X
o:
	bD = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = bD
	Fn10157(m, b+3424, b+2464, 96720, 4088040)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = bG
	fL = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = fO
	Fn9870(m, b+3456, b+2448, b+2432, b+2416)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	goto W
V:
	if bC == 0 {
		goto p
	}
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = fK
	dO = Fn10003(m, b+2480)
	a = m.M
	if dO == 0 {
		goto p
	}
	goto o
Y:
	n = base.I32_trunc_sat_f64_u(ku)
	goto Z
q:
	f5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = f6
	Fn9162(m, b+5584, b+2368, 454784, 4088112)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	goto ab
h:
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3504)) = f
	ga = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = gb
	bJ = int64(*(*uint8)(unsafe.Add(a, uint32(d)+144)))
	kw = *(*float64)(unsafe.Add(a, uint32(d)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+3488)) = kw
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = bJ
	gc = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = gc
	Fn10157(m, b+5584, b+2256, 6328, 4088184)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = bL
	gd = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = ge
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = bK
	Fn9164(m, b+5584, b+2240, b+2224)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	kx = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	if base.F64_eq(kx, float64(0)) != 0 {
		Y = l4
		goto ae
	}
	gf = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = gg
	Fn10157(m, b+3440, b+2208, 214592, 4088256)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	Y = b + 3440
ae:
	P = *(*int64)(unsafe.Add(a, uint32(Y)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = P
	bM = *(*int64)(unsafe.Add(a, uint32(Y)))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = P
	if 1 < uint64(P+-1) {
		goto af
	}
	db = *(*float64)(unsafe.Add(a, uint32(b)+3456))
	dc = float64(0)
	if base.F64_gt(db, dc)|base.F64_lt(db, dc) == 1 {
		goto r
	}
s:
	cX = 6
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = cX
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = j
	cY = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = cY
	cZ = 4691594400365543424
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = cZ
	c0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = j
	c1 = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	Fn9118(m, b+3232, b+64, b+48, b+32, b+16)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	kp = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = kp
	kq = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b))) = kq
	Fn10015(m, b)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	if ar == 0 {
		goto h
	}
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = f9
	dX = Fn10003(m, b+2352)
	a = m.M
	if dX != 0 {
		goto ad
	}
	goto h
r:
	aH = 0
	ky = *(*float64)(unsafe.Add(a, uint32(l3)))
	gj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if gj == 7 {
		goto ag
	}
	p = aH
ah:
	if p == 0 {
		q = aH
		goto ai
	}
	d2 = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = d2
ai:
	if q == 0 {
		goto t
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[5])))
	if int32(uint32(Z)>>16) != q {
		goto t
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	aI = c + d3
	aJ = Z & 65535
	aK = aJ << 3
	gk = int64(*(*uint8)(unsafe.Add(a, uint32(aI+aJ+aK&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = gk
	kz = *(*float64)(unsafe.Add(a, uint32(aI+aK+Z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = kz
aj:
	as = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = as
	gn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = gn
	bN = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	dd = *(*float64)(unsafe.Add(a, uint32(b)+3456))
	de = *(*float64)(unsafe.Add(a, uint32(b)+3520))
	if as != 1 {
		goto ak
	}
	if bN != 1 {
		goto d
	}
	if base.F64_eq(de, dd) != 0 {
		goto f
	}
d:
	aM = 0
	kA = *(*float64)(unsafe.Add(a, uint32(l3)))
	gx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if gx == 7 {
		goto al
	}
	r = aM
am:
	if r == 0 {
		s = aM
		goto an
	}
	d7 = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = d7
an:
	if s == 0 {
		goto u
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[6])))
	if int32(uint32(ab)>>16) != s {
		goto u
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	aN = c + d8
	aO = ab & 65535
	aP = aO << 3
	gy = int64(*(*uint8)(unsafe.Add(a, uint32(aN+aO+aP&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = gy
	kB = *(*float64)(unsafe.Add(a, uint32(aN+aP+ab&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = kB
ao:
	bO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = bO
	gB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = gC
	Fn9881(m, b+3152, b+2032, b+2016)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	if 1 < uint64(bQ+-1) {
		goto ap
	}
	df = *(*float64)(unsafe.Add(a, uint32(b)+3152))
	dg = float64(0)
	if base.F64_gt(df, dg)|base.F64_lt(df, dg) == 1 {
		goto v
	}
g:
	gK = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = gL
	Fn8719(m, b+5584, b+1840)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	kD = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	if base.F64_ne(kD, float64(0)) != 0 {
		goto aq
	}
	gM = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	if gM&4294967167 == 67 {
		goto ar
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = 0
	gN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = gO
	aQ = 0
	kE = *(*float64)(unsafe.Add(a, uint32(l3)))
	gP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if gP == 7 {
		goto as
	}
	t = aQ
at:
	if t == 0 {
		u = aQ
		goto au
	}
	ef = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = ef
au:
	if u == 0 {
		goto w
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[7])))
	if int32(uint32(ac)>>16) != u {
		goto w
	}
	eg = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	aR = c + eg
	aS = ac & 65535
	aT = aS << 3
	gQ = int64(*(*uint8)(unsafe.Add(a, uint32(aR+aS+aT&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = gQ
	kF = *(*float64)(unsafe.Add(a, uint32(aR+aT+ac&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = kF
av:
	at = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = at
	bT = 4682116885012021248
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = bT
	bU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = at
	gT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	gU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = gU
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = gT
	Fn9870(m, b+2864, b+1808, b+1792, b+1776)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	if 1 < uint64(bV+-1) {
		goto aw
	}
	dj = *(*float64)(unsafe.Add(a, uint32(b)+2864))
	dk = float64(0)
	if base.F64_gt(dj, dk)|base.F64_lt(dj, dk) == 1 {
		goto x
	}
b:
	hz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = hA
	a6 = 0
	kO = *(*float64)(unsafe.Add(a, uint32(l3)))
	hB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if hB == 7 {
		goto ax
	}
	B = a6
ay:
	if B == 0 {
		C = a6
		goto az
	}
	eD = int32(*(*uint16)(unsafe.Add(a, uint32(c+B)+6)))
	C = eD
az:
	if C == 0 {
		goto y
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c+C<<2&28)+uint32(_consts[8])))
	if int32(uint32(ag)>>16) != C {
		goto y
	}
	eE = *(*int32)(unsafe.Add(a, uint32(c+B)+12))
	a7 = c + eE
	a8 = ag & 65535
	a9 = a8 << 3
	hC = int64(*(*uint8)(unsafe.Add(a, uint32(a7+a8+a9&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = hC
	kP = *(*float64)(unsafe.Add(a, uint32(a7+a9+ag&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = kP
aA:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = ax
	b8 = 4681790330058571776
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = b8
	b9 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = ax
	hF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	hG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = hG
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = hF
	Fn9870(m, b+2736, b+1392, b+1376, b+1360)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	if 1 < uint64(ca+-1) {
		goto aB
	}
	dt = *(*float64)(unsafe.Add(a, uint32(b)+2736))
	du = float64(0)
	if base.F64_gt(dt, du)|base.F64_lt(dt, du) == 1 {
		goto z
	}
c:
	bn = 0
	kX = *(*float64)(unsafe.Add(a, uint32(l3)))
	iy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if iy == 7 {
		goto aC
	}
	J = bn
aD:
	if J == 0 {
		K = bn
		goto aE
	}
	e3 = int32(*(*uint16)(unsafe.Add(a, uint32(c+J)+6)))
	K = e3
aE:
	if K == 0 {
		goto A
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+K<<2&28)+uint32(_consts[9])))
	if int32(uint32(al)>>16) != K {
		goto A
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(c+J)+12))
	bo = c + e4
	bp = al & 65535
	bq = bp << 3
	iz = int64(*(*uint8)(unsafe.Add(a, uint32(bo+bp+bq&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = iz
	kY = *(*float64)(unsafe.Add(a, uint32(bo+bq+al&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = kY
aF:
	U = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = U
	cu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = U
	if 1 < uint64(U+-1) {
		goto aG
	}
	dB = *(*float64)(unsafe.Add(a, uint32(b)+3520))
	dC = float64(0)
	if base.F64_gt(dB, dC)|base.F64_lt(dB, dC) == 1 {
		goto B
	}
i:
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = f
	cx = int64(*(*uint8)(unsafe.Add(a, uint32(d)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = cx
	k1 = *(*float64)(unsafe.Add(a, uint32(d)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+3504)) = k1
	if cx != 6 {
		goto aH
	}
	iM = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = iN
	Fn8778(m, b+2608, b+784)
	a = m.M
	cy = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	if 1 < uint64(cy+-1) {
		goto aI
	}
	dD = *(*float64)(unsafe.Add(a, uint32(b)+2608))
	dE = float64(0)
	if base.F64_gt(dD, dE)|base.F64_lt(dD, dE) == 1 {
		goto C
	}
D:
	cD = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cD
	i8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	i9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	ja = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = jb
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = i9
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = i8
	Fn9870(m, b+5584, b+672, b+656, b+640)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	jc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = jd
aJ:
	je = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = je
	jf = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = jf
aK:
	jg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = jj
	Fn10157(m, b+3504, b+624, 97528, 4089264)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	fg = *(*int32)(unsafe.Add(a, uint32(b)+3528))
	if fg == 0 {
		goto aL
	}
	br = 0
	k2 = *(*float64)(unsafe.Add(a, uint32(l3)))
	jk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if jk == 7 {
		goto aM
	}
	l = br
aN:
	if l == 0 {
		L = br
		goto aO
	}
	fh = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	L = fh
aO:
	if L == 0 {
		goto E
	}
	am = *(*int32)(unsafe.Add(a, uint32(c+L<<2&28)+uint32(_consts[10])))
	if int32(uint32(am)>>16) != L {
		goto E
	}
	cF = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	fi = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	bs = c + fi
	bt = am & 65535
	bu = 3
	bv = bt << (uint(bu) % 32)
	k3 = *(*float64)(unsafe.Add(a, uint32(b)+3504))
	*(*float64)(unsafe.Add(a, uint32(bs+bv+am&65528)+8)) = k3
	*(*uint8)(unsafe.Add(a, uint32(bs+bt+bv&524224))) = uint8(cF)
	if uint32(base.I32_wrap_i64(cF)) < uint32(bu) {
		goto F
	}
	Fn10056(m, l)
	a = m.M
F:
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = 37
	jp = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = jp
	jq = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = jq
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = f
	cG = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	k4 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3504)) = k4
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cG
	jr = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = jr
	Fn10157(m, b+5584, b+576, 455760, 4089408)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	cH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = cH
	js = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = js
	if base.I32_wrap_i64(cH) != 6 {
		goto aP
	}
	jt = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ju
	Fn8778(m, b+2592, b+496)
	a = m.M
	cI = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	if 1 < uint64(cI+-1) {
		goto aQ
	}
	dF = *(*float64)(unsafe.Add(a, uint32(b)+2592))
	dG = float64(0)
	if base.F64_gt(dF, dG)|base.F64_lt(dF, dG) == 1 {
		goto G
	}
H:
	jL = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = jN
	jO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = jO
	Fn9881(m, b+5584, b+400, b+384)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	jP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = jP
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = jQ
aR:
	jR = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = jR
	jS = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = jS
aS:
	bw = 0
	k5 = *(*float64)(unsafe.Add(a, uint32(l3)))
	jT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if jT == 7 {
		goto aT
	}
	N = bw
aU:
	if N == 0 {
		O = bw
		goto aV
	}
	fs = int32(*(*uint16)(unsafe.Add(a, uint32(c+N)+6)))
	O = fs
aV:
	if O == 0 {
		goto I
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+O<<2&28)+uint32(_consts[11])))
	if int32(uint32(an)>>16) != O {
		goto I
	}
	ft = *(*int32)(unsafe.Add(a, uint32(c+N)+12))
	bx = c + ft
	by = an & 65535
	bz = by << 3
	jU = int64(*(*uint8)(unsafe.Add(a, uint32(bx+by+bz&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = jU
	k6 = *(*float64)(unsafe.Add(a, uint32(bx+bz+an&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = k6
aW:
	cP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cP
	jX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = jX
	jY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = jY
	Fn9881(m, b+5584, b+352, b+336)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	ao = Fn10106(m, 0, 2)
	a = m.M
	cR = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	if 1 < uint64(cR+-1) {
		goto aX
	}
	dH = *(*float64)(unsafe.Add(a, uint32(b)+3376))
	dI = float64(0)
	if base.F64_gt(dH, dI)|base.F64_lt(dH, dI) == 1 {
		goto J
	}
K:
	j5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = j5
	j6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = j6
aY:
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = j7
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = j8
	bA = 0
	Fn10112(m, ao, bA, b+272)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+ao))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+3504)) = base.F64_convert_i32_u(ao)
	fy = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if fy == bA {
		goto aZ
	}
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j9
	ka = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = kb
	kc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = kc
	Fn10004(m, l0, b+256, b+240)
	a = m.M
e:
	m.G0 = b + 5600
	return
af:
	if P == 0 {
		goto s
	}
	gh = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = gi
	d1 = Fn10003(m, b+2192)
	a = m.M
	if d1 == 0 {
		goto s
	}
	goto r
ag:
	p = base.I32_trunc_sat_f64_u(ky)
	goto ah
t:
	gl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = gm
	Fn9162(m, b+5584, b+2176, 214592, 4088328)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	goto aj
f:
	ap = 0
	aq = Fn10106(m, ap, 2)
	a = m.M
	kh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = kh
	ki = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = ki
	Fn10109(m, aq, ap, b+2096)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+aq))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+3504)) = base.F64_convert_i32_u(aq)
	fB = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if fB == ap {
		goto a0
	}
	kj = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = kj
	kk = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = kk
	kl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = kl
	km = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = km
	Fn10004(m, l0, b+2080, b+2064)
	a = m.M
	goto e
ak:
	aL = base.I32_wrap_i64(bN)
	aa = base.I32_wrap_i64(as)
	if aa&-129 != 67 {
		goto a1
	}
	if aL&-129 == 67 {
		goto a2
	}
a1:
	if aa != aL {
		goto d
	}
	if aa != 4 {
		goto a3
	}
	gp = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = gs
	d5 = Fn10146(m, b+2160, b+2144)
	a = m.M
	if d5 == 0 {
		goto f
	}
	goto d
a3:
	if base.I32_trunc_sat_f64_u(de) == base.I32_trunc_sat_f64_u(dd) {
		goto f
	}
	goto d
a2:
	gt = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = gw
	d6 = Fn10130(m, b+2128, b+2112)
	a = m.M
	if d6 == 0 {
		goto d
	}
	goto f
al:
	r = base.I32_trunc_sat_f64_u(kA)
	goto am
u:
	gz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = gA
	Fn9162(m, b+5584, b+2048, 106808, 4088400)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	goto ao
j:
	cS = 6
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = cS
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = i
	cT = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = cT
	cU = 4691595774755078144
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = cU
	cV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = i
	cW = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = i
	Fn9118(m, b+3104, b+1920, b+1904, b+1888, b+1872)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	kf = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = kf
	kg = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = kg
	Fn10015(m, b+1856)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3504)) = f
	bR = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	kC = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+3488)) = kC
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = Q
	gF = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = gH
	Fn9870(m, b+3136, b+1984, b+1968, b+1952)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	if 1 < uint64(bS+-1) {
		goto a4
	}
	dh = *(*float64)(unsafe.Add(a, uint32(b)+3136))
	di = float64(0)
	if base.F64_gt(dh, di)|base.F64_lt(dh, di) == 1 {
		goto g
	}
	goto j
ap:
	if bQ == 0 {
		goto g
	}
	gD = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = gE
	eb = Fn10003(m, b+2000)
	a = m.M
	if eb == 0 {
		goto g
	}
	goto v
a4:
	if bS == 0 {
		goto j
	}
	gI = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = gJ
	ed = Fn10003(m, b+1936)
	a = m.M
	if ed == 0 {
		goto j
	}
	goto g
ar:
	cp = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = cp
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = h
	cq = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = cq
	cr = 4691598660973101056
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = cr
	cs = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = h
	ct = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = h
	Fn9118(m, b+2944, b+224, b+208, b+192, b+176)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	iw = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ix
	Fn10015(m, b+160)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	ck = 6
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = ck
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = g
	cl = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = cl
	cm = 4691597011705659392
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = cm
	cn = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = g
	co = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = g
	Fn9118(m, b+3024, b+144, b+128, b+112, b+96)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	iu = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = iv
	Fn10015(m, b+80)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
as:
	t = base.I32_trunc_sat_f64_u(kE)
	goto at
w:
	gR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = gS
	Fn9162(m, b+5584, b+1824, 456088, 4088472)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	goto av
x:
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3472)) = f
	bW = int64(*(*uint8)(unsafe.Add(a, uint32(d)+176)))
	kG = *(*float64)(unsafe.Add(a, uint32(d)+168))
	*(*float64)(unsafe.Add(a, uint32(b)+3456)) = kG
	R = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = R
	gX = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = gZ
	Fn9870(m, b+2832, b+1744, b+1728, b+1712)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	if 1 < uint64(bX+-1) {
		goto a5
	}
	dl = *(*float64)(unsafe.Add(a, uint32(b)+2832))
	dm = float64(0)
	if base.F64_gt(dl, dm)|base.F64_lt(dl, dm) == 1 {
		goto L
	}
	goto b
aw:
	if bV == 0 {
		goto b
	}
	gV = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = gW
	ej = Fn10003(m, b+1760)
	a = m.M
	if ej == 0 {
		goto b
	}
	goto x
L:
	aU = 0
	kH = *(*float64)(unsafe.Add(a, uint32(l3)))
	g2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if g2 == 7 {
		goto a6
	}
	v = aU
a7:
	if v == 0 {
		w = aU
		goto a8
	}
	em = int32(*(*uint16)(unsafe.Add(a, uint32(c+v)+6)))
	w = em
a8:
	if w == 0 {
		goto M
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c+w<<2&28)+uint32(_consts[12])))
	if int32(uint32(ad)>>16) != w {
		goto M
	}
	en = *(*int32)(unsafe.Add(a, uint32(c+v)+12))
	aV = c + en
	aW = ad & 65535
	aX = aW << 3
	g3 = int64(*(*uint8)(unsafe.Add(a, uint32(aV+aW+aX&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g3
	kI = *(*float64)(unsafe.Add(a, uint32(aV+aX+ad&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = kI
a9:
	bY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = bY
	g6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = g7
	Fn9881(m, b+2800, b+1664, b+1648)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	if 1 < uint64(b0+-1) {
		goto ba
	}
	dn = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	do = float64(0)
	if base.F64_gt(dn, do)|base.F64_lt(dn, do) != 1 {
		goto k
	}
	goto b
a5:
	if bX == 0 {
		goto b
	}
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = g1
	el = Fn10003(m, b+1696)
	a = m.M
	if el == 0 {
		goto b
	}
	goto L
a6:
	v = base.I32_trunc_sat_f64_u(kH)
	goto a7
M:
	g4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = g5
	Fn9162(m, b+5584, b+1680, 457320, 4088544)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	goto a9
k:
	ha = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = hb
	aY = 0
	kJ = *(*float64)(unsafe.Add(a, uint32(l3)))
	hc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if hc == 7 {
		goto bb
	}
	x = aY
bc:
	if x == 0 {
		y = aY
		goto bd
	}
	er = int32(*(*uint16)(unsafe.Add(a, uint32(c+x)+6)))
	y = er
bd:
	if y == 0 {
		goto N
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c+y<<2&28)+uint32(_consts[13])))
	if int32(uint32(ae)>>16) != y {
		goto N
	}
	es = *(*int32)(unsafe.Add(a, uint32(c+x)+12))
	aZ = c + es
	a0 = ae & 65535
	a1 = a0 << 3
	hd = int64(*(*uint8)(unsafe.Add(a, uint32(aZ+a0+a1&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = hd
	kK = *(*float64)(unsafe.Add(a, uint32(aZ+a1+ae&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = kK
be:
	av = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = av
	hg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = hj
	Fn9870(m, b+2784, b+1600, b+1584, b+1568)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	if 1 < uint64(b1+-1) {
		goto bf
	}
	dp = *(*float64)(unsafe.Add(a, uint32(b)+2784))
	dq = float64(0)
	if base.F64_gt(dp, dq)|base.F64_lt(dp, dq) != 1 {
		goto l
	}
	goto b
ba:
	if b0 == 0 {
		goto k
	}
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = g9
	eq = Fn10003(m, b+1632)
	a = m.M
	if eq != 0 {
		goto b
	}
	goto k
bb:
	x = base.I32_trunc_sat_f64_u(kJ)
	goto bc
N:
	he = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = hf
	Fn9162(m, b+5584, b+1616, 457368, 4088616)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	goto be
l:
	a2 = 0
	kL = *(*float64)(unsafe.Add(a, uint32(l3)))
	hm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if hm == 7 {
		goto bg
	}
	z = a2
bh:
	if z == 0 {
		A = a2
		goto bi
	}
	ew = int32(*(*uint16)(unsafe.Add(a, uint32(c+z)+6)))
	A = ew
bi:
	if A == 0 {
		goto O
	}
	af = *(*int32)(unsafe.Add(a, uint32(c+A<<2&28)+uint32(_consts[14])))
	if int32(uint32(af)>>16) != A {
		goto O
	}
	ex = *(*int32)(unsafe.Add(a, uint32(c+z)+12))
	a3 = c + ex
	a4 = af & 65535
	a5 = a4 << 3
	hn = int64(*(*uint8)(unsafe.Add(a, uint32(a3+a4+a5&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = hn
	kM = *(*float64)(unsafe.Add(a, uint32(a3+a5+af&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = kM
bj:
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = b2
	Fn10157(m, b+5584, b+1520, 101488, 4088760)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = b4
	hq = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = hr
	Fn9881(m, b+2768, b+1504, b+1488)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	if 1 < uint64(b6+-1) {
		goto bk
	}
	dr = *(*float64)(unsafe.Add(a, uint32(b)+2768))
	ds = float64(0)
	if base.F64_gt(dr, ds)|base.F64_lt(dr, ds) != 1 {
		goto m
	}
	goto b
bf:
	if b1 == 0 {
		goto l
	}
	hk = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = hl
	ev = Fn10003(m, b+1552)
	a = m.M
	if ev != 0 {
		goto b
	}
	goto l
bg:
	z = base.I32_trunc_sat_f64_u(kL)
	goto bh
O:
	ho = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = hp
	Fn9162(m, b+5584, b+1536, 428544, 4088688)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	goto bj
m:
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3456)) = f
	b7 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+192)))
	kN = *(*float64)(unsafe.Add(a, uint32(d)+184))
	*(*float64)(unsafe.Add(a, uint32(b)+3440)) = kN
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = b7
	S = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = S
	hu = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = hw
	Fn9870(m, b+5584, b+1456, b+1440, b+1424)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	hx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = hy
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = 4683840094610653184
	goto b
bk:
	if b6 == 0 {
		goto m
	}
	hs = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = ht
	eB = Fn10003(m, b+1472)
	a = m.M
	if eB != 0 {
		goto b
	}
	goto m
ax:
	B = base.I32_trunc_sat_f64_u(kO)
	goto ay
y:
	hD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = hE
	Fn9162(m, b+5584, b+1408, 456088, 4088832)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	goto aA
z:
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3472)) = f
	cb = int64(*(*uint8)(unsafe.Add(a, uint32(d)+208)))
	kQ = *(*float64)(unsafe.Add(a, uint32(d)+200))
	*(*float64)(unsafe.Add(a, uint32(b)+3456)) = kQ
	T = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = T
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = hL
	Fn9870(m, b+2704, b+1328, b+1312, b+1296)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	cc = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	if 1 < uint64(cc+-1) {
		goto bl
	}
	dv = *(*float64)(unsafe.Add(a, uint32(b)+2704))
	dw = float64(0)
	if base.F64_gt(dv, dw)|base.F64_lt(dv, dw) != 1 {
		goto c
	}
bm:
	ba = 0
	kR = *(*float64)(unsafe.Add(a, uint32(l3)))
	hO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if hO == 7 {
		goto bn
	}
	D = ba
bo:
	if D == 0 {
		E = ba
		goto bp
	}
	eK = int32(*(*uint16)(unsafe.Add(a, uint32(c+D)+6)))
	E = eK
bp:
	if E == 0 {
		goto P
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c+E<<2&28)+uint32(_consts[15])))
	if int32(uint32(ah)>>16) != E {
		goto P
	}
	eL = *(*int32)(unsafe.Add(a, uint32(c+D)+12))
	bb = c + eL
	bc = ah & 65535
	bd = bc << 3
	hP = int64(*(*uint8)(unsafe.Add(a, uint32(bb+bc+bd&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = hP
	kS = *(*float64)(unsafe.Add(a, uint32(bb+bd+ah&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = kS
bq:
	cd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = cd
	hS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = hT
	Fn9881(m, b+2672, b+1248, b+1232)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	if 1 < uint64(cf+-1) {
		goto br
	}
	dx = *(*float64)(unsafe.Add(a, uint32(b)+2672))
	dy = float64(0)
	if base.F64_gt(dx, dy)|base.F64_lt(dx, dy) == 1 {
		goto c
	}
Q:
	hW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = hX
	be = 0
	kT = *(*float64)(unsafe.Add(a, uint32(l3)))
	hY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if hY == 7 {
		goto bs
	}
	F = be
bt:
	if F == 0 {
		G = be
		goto bu
	}
	eP = int32(*(*uint16)(unsafe.Add(a, uint32(c+F)+6)))
	G = eP
bu:
	if G == 0 {
		goto R
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c+G<<2&28)+uint32(_consts[16])))
	if int32(uint32(ai)>>16) != G {
		goto R
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(c+F)+12))
	bf = c + eQ
	bg = ai & 65535
	bh = bg << 3
	hZ = int64(*(*uint8)(unsafe.Add(a, uint32(bf+bg+bh&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = hZ
	kU = *(*float64)(unsafe.Add(a, uint32(bf+bh+ai&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = kU
bv:
	az = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = az
	h2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = h5
	Fn9870(m, b+2656, b+1184, b+1168, b+1152)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	cg = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	if 1 < uint64(cg+-1) {
		goto bw
	}
	dz = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	dA = float64(0)
	if base.F64_gt(dz, dA)|base.F64_lt(dz, dA) == 1 {
		goto c
	}
S:
	h8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = h9
	bi = 0
	kV = *(*float64)(unsafe.Add(a, uint32(l3)))
	ia = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ia == 7 {
		goto bx
	}
	H = bi
by:
	if H == 0 {
		I = bi
		goto bz
	}
	eU = int32(*(*uint16)(unsafe.Add(a, uint32(c+H)+6)))
	I = eU
bz:
	if I == 0 {
		goto T
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c+I<<2&28)+uint32(_consts[17])))
	if int32(uint32(aj)>>16) != I {
		goto T
	}
	eV = *(*int32)(unsafe.Add(a, uint32(c+H)+12))
	bj = c + eV
	bk = aj & 65535
	bl = bk << 3
	ib = int64(*(*uint8)(unsafe.Add(a, uint32(bj+bk+bl&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ib
	kW = *(*float64)(unsafe.Add(a, uint32(bj+bl+aj&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = kW
bA:
	ch = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = ch
	bm = 0
	ak = Fn10106(m, bm, 2)
	a = m.M
	ie = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = ig
	Fn10109(m, ak, bm, b+1104)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+ak))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3408)) = base.F64_convert_i32_u(ak)
	cj = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = cj
	ih = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ik = *(*int64)(unsafe.Add(a, uint32(l3)))
	il = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = il
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ik
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ij
	Fn9870(m, b+5584, b+1088, b+1072, b+1056)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	im = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = im
	in = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = in
	eY = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if eY == 0 {
		goto bB
	}
	io = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ir
	Fn10004(m, l0, b+1040, b+1024)
	a = m.M
	goto e
aB:
	if ca == 0 {
		goto c
	}
	hH = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = hI
	eH = Fn10003(m, b+1344)
	a = m.M
	if eH == 0 {
		goto c
	}
	goto z
bl:
	if cc == 0 {
		goto c
	}
	hM = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = hN
	eJ = Fn10003(m, b+1280)
	a = m.M
	if eJ == 0 {
		goto c
	}
	goto bm
bn:
	D = base.I32_trunc_sat_f64_u(kR)
	goto bo
P:
	hQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = hR
	Fn9162(m, b+5584, b+1264, 457320, 4088904)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	goto bq
br:
	if cf == 0 {
		goto Q
	}
	hU = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = hV
	eO = Fn10003(m, b+1216)
	a = m.M
	if eO != 0 {
		goto c
	}
	goto Q
bs:
	F = base.I32_trunc_sat_f64_u(kT)
	goto bt
R:
	h0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = h1
	Fn9162(m, b+5584, b+1200, 457368, 4088976)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	goto bv
bw:
	if cg == 0 {
		goto S
	}
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = h7
	eT = Fn10003(m, b+1136)
	a = m.M
	if eT != 0 {
		goto c
	}
	goto S
bx:
	H = base.I32_trunc_sat_f64_u(kV)
	goto by
T:
	ic = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = id
	Fn9162(m, b+5584, b+1120, 456152, 4089048)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	goto bA
bB:
	is = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = is
	it = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(l0))) = it
	goto e
aC:
	J = base.I32_trunc_sat_f64_u(kX)
	goto aD
A:
	iA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = iB
	Fn9162(m, b+5584, b+1008, 214592, 4089120)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	goto aF
B:
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = f
	cv = int64(*(*uint8)(unsafe.Add(a, uint32(d)+224)))
	kZ = *(*float64)(unsafe.Add(a, uint32(d)+216))
	*(*float64)(unsafe.Add(a, uint32(b)+3504)) = kZ
	V = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = V
	iE = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = iI
	Fn9876(m, b+5584, b+976, b+960, b+944, b+928)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = 37
	cw = int64(*(*uint8)(unsafe.Add(a, uint32(d)+240)))
	k0 = *(*float64)(unsafe.Add(a, uint32(d)+232))
	*(*float64)(unsafe.Add(a, uint32(b)+3504)) = k0
	W = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = W
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = iL
	Fn9870(m, b+5584, b+912, b+896, b+880)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	goto i
aG:
	if U == 0 {
		goto i
	}
	iC = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = iD
	e6 = Fn10003(m, b+992)
	a = m.M
	if e6 == 0 {
		goto i
	}
	goto B
aH:
	iY = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = iZ
	Fn10157(m, b+5584, b+864, 96720, 6232416)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	cB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cB
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = i5
	Fn9876(m, b+5584, b+848, b+832, b+816, b+800)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = i7
	goto aK
C:
	cz = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cz
	Fn10157(m, b+5584, b+752, 96720, 4089192)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = aB
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = iR
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aB
	iS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = iV
	Fn9876(m, b+5584, b+736, b+720, b+704, b+688)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	iW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = iX
	goto aJ
aI:
	if cy == 0 {
		goto D
	}
	iO = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = iP
	e9 = Fn10003(m, b+768)
	a = m.M
	if e9 == 0 {
		goto D
	}
	goto C
aL:
	Fn10017(m, 42, 96824)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	l = base.I32_trunc_sat_f64_u(k2)
	goto aN
E:
	jl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = jl
	jm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = jo
	Fn9166(m, b+5584, b+608, 97528, b+592, 4089336, 1)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	goto F
aP:
	jD = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = jD
	jE = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = jE
	Fn10157(m, b+5584, b+560, 96720, 6232488)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	cN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cN
	jF = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = jG
	jH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = jH
	jI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = jI
	Fn9870(m, b+5584, b+544, b+528, b+512)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = jK
	goto aS
G:
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cJ
	Fn10157(m, b+5584, b+464, 96720, 4089480)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	cL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cL
	jx = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = jy
	jz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = jA
	Fn9870(m, b+5584, b+448, b+432, b+416)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	jB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = jC
	goto aR
aQ:
	if cI == 0 {
		goto H
	}
	jv = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = jv
	jw = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = jw
	fl = Fn10003(m, b+480)
	a = m.M
	if fl == 0 {
		goto H
	}
	goto G
aT:
	N = base.I32_trunc_sat_f64_u(k5)
	goto aU
I:
	jV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = jV
	jW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = jW
	Fn9162(m, b+5584, b+368, 457408, 4089552)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	goto aW
J:
	j1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = j1
	j2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = j2
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = j3
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = j4
	Fn9900(m, b+3520, b+304, b+288)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	goto aY
aX:
	if cR == 0 {
		goto K
	}
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = jZ
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = j0
	fw = Fn10003(m, b+320)
	a = m.M
	if fw == 0 {
		goto K
	}
	goto J
aZ:
	kd = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kd
	ke = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ke
	goto e
a0:
	kn = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ko
	goto e
}
func Fn3185(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, F, dN, dO, dP, dQ, dR, dS, aZ, a0, a1, dT, dU, dV, dW, dX int64
	var dY, a2, aq, dZ, d0, ar, d1, d2, a3, p, a4, a5, a6, a7, d3, d4 int64
	var a8, d5, d6, a9, d7, ba, bb, P, bc, bd, d8, d9, ea, eb, Q, ec int64
	var ed, be, bf, ee, bg, bh, R, ef, S, eg, eh, as, bi, ei, ej, bj int64
	var ek, el, em, at, bk, en, eo, ep, eq, er, es, bl, G, et, T, bm int64
	var bn, au, av, eu, ev, ew, ex, bo, U, ey, bp, bq, aw, ax, ez, eA int64
	var eB, eC, eD, eE, br, bs, eF, eG, eH, eI, V, bt, eJ, bu, W, eK int64
	var bv, bw, bx, by, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW int64
	var bz, eX, bA, ay, az, bB, eY, aA, aB, X, eZ, e0, e1, e2, e3, e4 int64
	var bC, bD, bE, bF, bG, bH, e5, e6, e7, h, q, j, r, e8, e9, fa int64
	var fb, bI, l, bJ, bK, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, bL int64
	var fm, fn, fo, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, bM, fz, fA int64
	var fB, bN, fC, fD, fE, aC, aD, Y, fF, fG, fH, fI, fJ, fK, fL, fM int64
	var bO, bP, bQ, bR, bS, fN, fO, fP, Z, aa, ab, s, fQ, fR, fS, fT int64
	var fU, fV, bT, n, bU, bV, fW, fX, fY, fZ, aE, f0, f1, f2, bW, f3 int64
	var f4, bX, f5, f6, f7, f8, aF, f9, ga, aG, bY, gb, gc, gd, ge, gf int64
	var gg, bZ, gh, aH, aI, ac, gi, gj, gk, gl, gm, gn, gp, gq, gr, gs int64
	var gt, gu, gv, gw, gx, gy, gz, gA, b0, gB, gC, aJ, b1, b2, b3, b4 int64
	var gD, gE, gF, gG, ad, gH, gI, gJ, gK, gL, gM, b5, gN, gO, b6, b7 int64
	var b8, b9, gP, gQ, gR, gS, gT, gU, ca, cb, gV, gW, gX, gY, ae, gZ int64
	var g0, g1, g2, g3, g4, g5, af, g6, cc, cd, g7, g8, g9, ha, hb, hc int64
	var ag, hd, he, hf, hg, hh, hi, hj, hk, ce, hl, hm, cf, cg, hn, ho int64
	var hp, hq, hr, hs, ht, hu, hv, hw, hx, hy, hz, hA, hB, hC, ah, hD int64
	var hE, hF, hG, hH, hI, hJ, hK, hL, ai, hM, ch, hN, hO, hP, hQ, hR int64
	var hS, hT, ci, hU, hV, hW, hX, hY, hZ, h0, h1, cj, ck, h2, h3, cl int64
	var cm, h4, h5, cn, co, h6, h7, cp, h8, h9, ia, ib, ic, id, ie, ig int64
	var ih, ii, cq, ij, ik, il, im, in, t, u, v, w, io, ip, iq, ir int64
	var is, it, iu, iv, iw, ix, iy, iz, iA, iB, iC, iD, cr int64
	var iE, b, cs, iF, iG, iH, ct, iI, aj, iJ, iK, ak, cu, iL, iM, iN int32
	var iO, cv, cw, cx, iP, iQ, iR, cy, cz, cA, iS, iT, iU, iV, iW, iX int32
	var iY, H, I, iZ, cB, i0, i1, i2, i3, cC, i4, i5, i6, i7, i8, i9 int32
	var cD, ja, cE, cF, jb, jc, jd, je, jf, cG, jg, jh, ji, jj, aK, cH int32
	var jk, cI, cJ, cK, jl, aL, jm, jn, jo, aM, jp, x, aN, jq, jr, js int32
	var cL, cM, cN, jt, cO, aO, ju, jv, J, cP, f, jw, cQ, jx, jy, jz int32
	var cR, jA, jB, jC, jD, aP, cS, jE, cT, cU, cV, jF, aQ, jG, jH, aR int32
	var jI, g, aS, jJ, jK, jL, cW, cX, jM, jN, cY, cZ, al, jO, c0, jP int32
	var jQ, K, aT, jR, jS, aU, jT, jU, c1, c2, c3, jV, jW, jX, jY, jZ int32
	var j0, j1, j2, c4, j3, c5, j4, c6, j5, j6, j7, j8, j9, ka, kb, kc int32
	var kd, ke, kf, kg, kh, c7, ki, c8, kj, kk, kl, km, kn, ko, kp, kq int32
	var kr, ks, kt, c9, d, ku, da, kv, kw, kx, L, am, db, ky, kz, kA int32
	var kB, kC, kD, dc, e, dd, kE, kF, y, N, kG, de, kH, df, dg, kI int32
	var kJ int32
	var dh, di, dj, dk, kK, kL, dl, dm, kM, kN, kO, dn, kP, aV, kQ, kR float64
	var an, kS, kT, kU, kV, aW, kW, do, kX, kY, aX, dp, aY, kZ, dq, dr float64
	var ds, dt, k0, o, k, z, i, k1, du, dv, dw, dx, k2, k3, k4, k5 float64
	var k6, dy, dz, dA, dB, k7, O, ao, A, ap, k8, dC, dD, dE, dF, dG float64
	var k9, la, dH, lb, lc, ld, le, lf, lg, dI, lh, dJ, dK, li, lj, dL float64
	var dM, lk, ll, lm, ln, lo, lp, lq, lr, ls, lt, lu, B, C, D, E float64
	_, _ = iK, ja
	c = 0
	iE = m.G0
	b = iE - 3200
	m.G0 = b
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
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = c
	cs = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if cs != 0 {
		goto I
	}
	iF = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	iG = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	if 1 <= iG {
		goto J
	}
	aq = -2251799813685248
K:
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = int64(uint64(aq)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3184)) = base.F64_convert_i32_u(base.I32_wrap_i64(aq))
m:
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = d0
	ak = Fn10114(m, iF, 1)
	a = m.M
	ar = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	if ar == 0 {
		goto h
	}
	if ar != 7 {
		goto L
	}
	kK = *(*float64)(unsafe.Add(a, uint32(b)+3168))
	if base.I32_trunc_sat_f64_u(kK) == 0 {
		goto h
	}
L:
	cu = base.I32_wrap_i64(ar)
	if uint32(cu&-5) < 3 {
		goto n
	}
	if cu&-129 == 67 {
		goto n
	}
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = d2
	Fn8719(m, b+3184, b+2208)
	a = m.M
	iL = m.ExcPending
	if iL != 0 {
		goto a
	}
	kL = *(*float64)(unsafe.Add(a, uint32(b)+3184))
	if base.F64_eq(kL, float64(0)) != 0 {
		goto h
	}
n:
	a3 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = a3
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = p
	a4 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = a4
	a5 = 4692625742272397312
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = a5
	a6 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = p
	a7 = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = p
	Fn9118(m, b+2688, b+2192, b+2176, b+2160, b+2144)
	a = m.M
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = d4
	Fn10015(m, b+2128)
	a = m.M
	iN = m.ExcPending
	if iN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = b + 3200
	return
b:
	io = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(l1)+72)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(l1)+64)) = ip
	*(*int64)(unsafe.Add(a, uint32(l1)+176)) = u
	*(*float64)(unsafe.Add(a, uint32(l1)+168)) = B
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = y
	iq = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(l1)+184)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(l1)+192)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(l1)+200)) = is
	it = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(l1)+208)) = it
	*(*int64)(unsafe.Add(a, uint32(l1)+224)) = v
	*(*float64)(unsafe.Add(a, uint32(l1)+216)) = C
	*(*float64)(unsafe.Add(a, uint32(l1)+248)) = D
	*(*int64)(unsafe.Add(a, uint32(l1)+256)) = w
	*(*float64)(unsafe.Add(a, uint32(l1)+296)) = E
	*(*int64)(unsafe.Add(a, uint32(l1)+304)) = t
	iu = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(l1)+240)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(l1)+232)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(l1)+264)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(l1)+272)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(l1)+280)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(l1)+288)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(l1)+312)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(l1)+320)) = iB
	N = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	if N == 0 {
		goto i
	}
	kG = 0
	de = *(*int32)(unsafe.Add(a, _consts[19]))
	if de == kG {
		goto i
	}
	if uint32(N) < uint32(de) {
		goto M
	}
	kH = *(*int32)(unsafe.Add(a, _consts[20]))
	df = int32(uint32(N) >> 5)
	dg = kH + df&134217472 + df&224
	iC = *(*int64)(unsafe.Add(a, uint32(dg)))
	iD = *(*int64)(unsafe.Add(a, uint32(dg)+16))
	if iC&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(N)>>4)))%64))&(iD^-1) == 0 {
		goto i
	}
M:
	kI = *(*int32)(unsafe.Add(a, _consts[21]))
	kJ = 1
	*(*uint8)(unsafe.Add(a, uint32(kI+int32(uint32(N)>>9)))) = uint8(kJ)
i:
	cr = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cr
	*(*int64)(unsafe.Add(a, uint32(l0))) = cr
	goto c
o:
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = fT
	Fn9150(m, b+3184, b+1168, b+1152, aR)
	a = m.M
	jI = m.ExcPending
	if jI != 0 {
		goto a
	}
	fU = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = fV
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	k8 = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	aS = g + base.I32_trunc_sat_f64_u(k8)
	jJ = *(*int32)(unsafe.Add(a, uint32(aS)))
	if uint32(jJ) < 3 {
		goto N
	}
	jK = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	if 2 < uint32(jK) {
		goto O
	}
N:
	bT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = bT
d:
	bV = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	if 1 < uint64(bV+-1) {
		goto P
	}
	dC = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	dD = float64(0)
	if base.F64_gt(dC, dD)|base.F64_lt(dC, dD) == 1 {
		goto p
	}
	t = Z
	u = aa
	B = O
	C = ao
	v = ab
	w = s
	D = A
	E = ap
	y = 2
	goto b
q:
	aP = l1 + 64
Q:
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = cS
	jE = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if jE == cS {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+144)) = 0
	fN = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	if fN == 38 {
		goto S
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = 1
T:
	aQ = aP
U:
	fO = *(*int64)(unsafe.Add(a, uint32(aQ)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(aQ)))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = fP
	jG = *(*int32)(unsafe.Add(a, _consts[18]))
	jH = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if jH == 2 {
		goto Q
	}
	aR = jG
	Z = bP
	aa = bQ
	O = dy
	ao = dz
	ab = bR
	s = bS
	A = dA
	ap = dB
	goto o
r:
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = fb
	Fn9150(m, b+2960, b+1408, b+1392, aM)
	a = m.M
	jp = m.ExcPending
	if jp != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	k1 = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	aN = x + base.I32_trunc_sat_f64_u(k1)
	jq = *(*int32)(unsafe.Add(a, uint32(aN)))
	if uint32(jq) < 3 {
		goto V
	}
	jr = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	if 2 < uint32(jr) {
		goto W
	}
V:
	bI = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = bI
e:
	bK = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	if 1 < uint64(bK+-1) {
		goto X
	}
	cM = 1
	du = *(*float64)(unsafe.Add(a, uint32(b)+2480))
	dv = float64(0)
	if base.F64_gt(du, dv)|base.F64_lt(du, dv) == cM {
		goto s
	}
	t = h
	u = q
	B = o
	C = k
	v = j
	w = r
	D = z
	E = i
	y = cM
	goto b
t:
	Fn10017(m, 42, 96968)
	a = m.M
	jo = m.ExcPending
	if jo != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	aK = l1 + 64
Y:
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = cH
	jk = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if jk == cH {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+144)) = 0
	e5 = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	if e5 == 38 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = 1
ab:
	aL = aK
ac:
	e6 = *(*int64)(unsafe.Add(a, uint32(aL)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(aL)))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = e7
	jm = *(*int32)(unsafe.Add(a, _consts[18]))
	jn = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if jn == 1 {
		goto Y
	}
	aM = jm
	h = bE
	q = bF
	o = dq
	k = dr
	j = bG
	r = bH
	z = ds
	i = dt
	goto r
I:
	dN = *(*int64)(unsafe.Add(a, uint32(l1)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(l1)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(l1)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(l1)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(l1)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(l1)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = dS
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)+176))
	dh = *(*float64)(unsafe.Add(a, uint32(l1)+168))
	di = *(*float64)(unsafe.Add(a, uint32(l1)+216))
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)+224))
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)+256))
	dj = *(*float64)(unsafe.Add(a, uint32(l1)+248))
	dT = *(*int64)(unsafe.Add(a, uint32(l1)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(l1)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(l1)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(l1)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(l1)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(l1)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = dY
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)+304))
	dk = *(*float64)(unsafe.Add(a, uint32(l1)+296))
	switch cs + -1 {
	case 0:
		bE = a2
		bF = aZ
		dq = dh
		dr = di
		bG = a0
		bH = a1
		ds = dj
		dt = dk
		goto u
	case 1:
		bP = a2
		bQ = aZ
		dy = dh
		dz = di
		bR = a0
		bS = a1
		dA = dj
		dB = dk
		goto q
	default:
	}
	iI = m.G0
	aj = iI - 16
	m.G0 = aj
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = 33554495
	*(*int32)(unsafe.Add(a, uint32(aj))) = 33554836
	iJ = *(*int32)(unsafe.Add(a, _consts[22]))
	iK = Fn9991(m, iJ, 33554854, aj)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	iH = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	F = *(*int64)(unsafe.Add(a, uint32(l1+iH)+168))
	if !(18444492273895866367 < uint64(F)) {
		*(*int64)(unsafe.Add(a, uint32(b)+3192)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+3184)) = F
		goto m
	}
	if F&4398046511104 == 0 {
		aq = F
		goto K
	}
	ct = b + 3184
	*(*int64)(unsafe.Add(a, uint32(ct)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(ct))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(F)), float64(2.251799813685248e+15))
	goto m
h:
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	if 1 < uint64(a8+-1) {
		goto ad
	}
	dl = *(*float64)(unsafe.Add(a, uint32(b)+3168))
	dm = float64(0)
	if base.F64_gt(dl, dm)|base.F64_lt(dl, dm) == 1 {
		goto v
	}
w:
	Fn9120(m, b+3136, 2)
	a = m.M
	eb = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	kO = *(*float64)(unsafe.Add(a, uint32(b)+3136))
	Q = eb
	dn = kO
ae:
	*(*float64)(unsafe.Add(a, uint32(b)+3152)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = Q
	if Q == 0 {
		goto t
	}
	if Q != 7 {
		goto af
	}
	kP = *(*float64)(unsafe.Add(a, uint32(b)+3152))
	if base.I32_trunc_sat_f64_u(kP) == 0 {
		goto t
	}
af:
	ec = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = ed
	Fn10157(m, b+3184, b+2016, 511240, 4425504)
	a = m.M
	iR = m.ExcPending
	if iR != 0 {
		goto a
	}
	aV = *(*float64)(unsafe.Add(a, uint32(b)+3184))
	be = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	if be != 0 {
		an = aV
		S = be
		goto x
	}
	if base.I32_trunc_sat_f64_u(aV) != 0 {
		an = aV
		S = 0
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = 37
	cy = *(*int32)(unsafe.Add(a, _consts[0]))
	cz = *(*int32)(unsafe.Add(a, uint32(cy+ak)))
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = base.F64_convert_i32_u(cz)
	cA = cy + cz
	bf = int64(*(*uint8)(unsafe.Add(a, uint32(cA)+64)))
	kQ = *(*float64)(unsafe.Add(a, uint32(cA)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = kQ
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = bf
	ee = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = ee
	Fn10157(m, b+3184, b+2000, 482744, 4425576)
	a = m.M
	iS = m.ExcPending
	if iS != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = bh
	R = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = bg
	Fn9881(m, b+3184, b+1984, b+1968)
	a = m.M
	iT = m.ExcPending
	if iT != 0 {
		goto a
	}
	ef = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	kR = *(*float64)(unsafe.Add(a, uint32(b)+3184))
	an = kR
	S = ef
x:
	eg = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = eh
	Fn10157(m, b+3184, b+1952, 511176, 4425648)
	a = m.M
	iU = m.ExcPending
	if iU != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = as
	bi = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = bi
	if as != 0 {
		goto y
	}
	kS = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	if base.I32_trunc_sat_f64_u(kS) != 0 {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = 4682408805349195776
y:
	ei = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = ej
	Fn10157(m, b+3120, b+1936, 481304, 4425720)
	a = m.M
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = bj
	ek = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = ek
	if bj != 0 {
		goto z
	}
	kT = *(*float64)(unsafe.Add(a, uint32(b)+3056))
	if base.I32_trunc_sat_f64_u(kT) != 0 {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = 4682408805349195776
z:
	el = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = em
	Fn10157(m, b+3184, b+1920, 511184, 4425792)
	a = m.M
	iW = m.ExcPending
	if iW != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = at
	bk = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = bk
	if at != 0 {
		goto A
	}
	kU = *(*float64)(unsafe.Add(a, uint32(b)+3040))
	if base.I32_trunc_sat_f64_u(kU) != 0 {
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = 4692012352223051776
A:
	en = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = eo
	Fn10157(m, b+3088, b+1904, 511200, 4425864)
	a = m.M
	iX = m.ExcPending
	if iX != 0 {
		goto a
	}
	ep = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = es
	Fn10157(m, b+3008, b+1888, 511216, 4425936)
	a = m.M
	iY = m.ExcPending
	if iY != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	I = H + ak
	iZ = *(*int32)(unsafe.Add(a, uint32(I)))
	cB = H + iZ
	bl = int64(*(*uint8)(unsafe.Add(a, uint32(cB)+16)))
	kV = *(*float64)(unsafe.Add(a, uint32(cB)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = kV
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = bl
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = G
	et = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = et
	T = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	aW = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	Fn9881(m, b+3184, b+1872, b+1856)
	a = m.M
	i0 = m.ExcPending
	if i0 != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = bm
	Fn10157(m, b+3184, b+1840, 317072, 4426008)
	a = m.M
	i1 = m.ExcPending
	if i1 != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = au
	eu = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = ex
	Fn9870(m, b+2992, b+1824, b+1808, b+1792)
	a = m.M
	i2 = m.ExcPending
	if i2 != 0 {
		goto a
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(I)))
	cC = H + i3
	bo = int64(*(*uint8)(unsafe.Add(a, uint32(cC)+16)))
	kW = *(*float64)(unsafe.Add(a, uint32(cC)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = kW
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = bo
	U = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = U
	ey = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = ey
	Fn9881(m, b+3184, b+1776, b+1760)
	a = m.M
	i4 = m.ExcPending
	if i4 != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = bp
	Fn10157(m, b+3184, b+1744, 317072, 4426440)
	a = m.M
	i5 = m.ExcPending
	if i5 != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = aw
	ez = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = eE
	Fn9876(m, b+3184, b+1728, b+1712, b+1696, b+1680)
	a = m.M
	i6 = m.ExcPending
	if i6 != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = bs
	i7 = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = bs
	eF = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = eG
	Fn3184(m, b+2976, i7, b+1664, b+1648)
	a = m.M
	i8 = m.ExcPending
	if i8 != 0 {
		goto a
	}
	eH = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = eI
	Fn10157(m, b+3184, b+1632, 222304, 4426512)
	a = m.M
	i9 = m.ExcPending
	if i9 != 0 {
		goto a
	}
	cD = base.I32_trunc_sat_f64_u(aW)
	if cD != 0 {
		goto ag
	}
	do = float64(1)
ah:
	V = 0
	ja = base.B2i32(T == V)
	if cD != 0 {
		goto ai
	}
	bt = 2
aj:
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	if eJ&4294967167 != 67 {
		goto ak
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = 37
	cE = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = base.F64_convert_i32_u(cE)
	cF = H + cE
	bu = int64(*(*uint8)(unsafe.Add(a, uint32(cF)+16)))
	kX = *(*float64)(unsafe.Add(a, uint32(cF)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = kX
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = bu
	W = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = bu
	eK = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = eK
	Fn9881(m, b+3184, b+1616, b+1600)
	a = m.M
	jb = m.ExcPending
	if jb != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = bv
	Fn10157(m, b+3184, b+1584, 317072, 4426584)
	a = m.M
	jc = m.ExcPending
	if jc != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = bx
	eL = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = eO
	Fn10157(m, b+2928, b+1568, 222304, 4426656)
	a = m.M
	jd = m.ExcPending
	if jd != 0 {
		goto a
	}
	eP = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = eW
	Fn9876(m, b+3184, b+1552, b+1536, b+1520, b+1504)
	a = m.M
	je = m.ExcPending
	if je != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = bz
	eX = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = eX
	kY = *(*float64)(unsafe.Add(a, uint32(b)+3136))
	ay = bz
	aX = kY
al:
	dp = base.F64_convert_i32_u(ak)
	if T == V {
		goto am
	}
	aY = aW
an:
	if T == V {
		goto ao
	}
	az = T
ap:
	jf = *(*int32)(unsafe.Add(a, uint32(I)))
	cG = H + jf
	bB = int64(*(*uint8)(unsafe.Add(a, uint32(cG)+32)))
	kZ = *(*float64)(unsafe.Add(a, uint32(cG)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = kZ
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = bB
	eY = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = eY
	Fn10157(m, b+3184, b+1488, 482600, 4426728)
	a = m.M
	jg = m.ExcPending
	if jg != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = aA
	X = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = aA
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = e0
	Fn9870(m, b+2512, b+1472, b+1456, b+1440)
	a = m.M
	jh = m.ExcPending
	if jh != 0 {
		goto a
	}
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = e2
	Fn9115(m, b+3184, b+1424)
	a = m.M
	ji = m.ExcPending
	if ji != 0 {
		goto a
	}
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = e4
	bC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = bC
	bD = 37
	jj = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if jj != 1 {
		aM = 0
		h = ay
		q = bD
		o = dp
		k = an
		j = S
		r = az
		z = aY
		i = aX
		goto r
	}
	bE = ay
	bF = bD
	dq = dp
	dr = an
	bG = S
	bH = az
	ds = aY
	dt = aX
	goto u
a:
	return
v:
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = 37
	cv = *(*int32)(unsafe.Add(a, _consts[0]))
	cw = *(*int32)(unsafe.Add(a, uint32(cv+ak)))
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = base.F64_convert_i32_u(cw)
	cx = cv + cw
	a9 = int64(*(*uint8)(unsafe.Add(a, uint32(cx)+48)))
	kM = *(*float64)(unsafe.Add(a, uint32(cx)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = kM
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = a9
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = d7
	Fn10157(m, b+3104, b+2096, 129600, 4425432)
	a = m.M
	iP = m.ExcPending
	if iP != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = bb
	P = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = P
	bc = 4683291163430486016
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = bc
	bd = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = ba
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = d9
	Fn9876(m, b+3184, b+2080, b+2064, b+2048, b+2032)
	a = m.M
	iQ = m.ExcPending
	if iQ != 0 {
		goto a
	}
	ea = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	kN = *(*float64)(unsafe.Add(a, uint32(b)+3184))
	Q = ea
	dn = kN
	goto ae
ad:
	if a8 == 0 {
		goto w
	}
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = d6
	iO = Fn10003(m, b+2112)
	a = m.M
	if iO == 0 {
		goto w
	}
	goto v
ag:
	do = aW
	goto ah
ai:
	bt = V
	goto aj
ak:
	bA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = bA
	ay = G
	aX = float64(0)
	goto al
am:
	aY = do
	goto an
ao:
	az = bt
	goto ap
Z:
	jl = 0
	*(*int32)(unsafe.Add(a, _consts[18])) = jl
	goto ab
aa:
	k0 = *(*float64)(unsafe.Add(a, uint32(aK)))
	cI = base.I32_trunc_sat_f64_u(k0)
	if cI != 0 {
		goto aq
	}
	cJ = 2
ar:
	*(*int32)(unsafe.Add(a, _consts[18])) = cJ
	if cI != 0 {
		goto as
	}
	cK = l1 + 48
at:
	aL = cK
	goto ac
aq:
	cJ = 1
	goto ar
as:
	cK = aK
	goto at
W:
	js = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	l = *(*int64)(unsafe.Add(a, uint32(x+js)+16))
	if l == 0 {
		bJ = 0
		*(*int64)(unsafe.Add(a, uint32(b)+2488)) = bJ
		*(*int64)(unsafe.Add(a, uint32(b)+2480)) = bJ
		goto e
	}
	if !(18444492273895866367 < uint64(l)) {
		*(*int64)(unsafe.Add(a, uint32(b)+2488)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+2480)) = l
		goto e
	}
	if l&4398046511104 != 0 {
		cL = b + 2480
		*(*int64)(unsafe.Add(a, uint32(cL)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(cL))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto e
s:
	if aM != 2 {
		goto au
	}
	fe = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ff
	goto c
X:
	cN = 1
	if bK == 0 {
		t = h
		u = q
		B = o
		C = k
		v = j
		w = r
		D = z
		E = i
		y = cN
		goto b
	}
	fc = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = fd
	jt = Fn10003(m, b+1376)
	a = m.M
	if jt == 0 {
		t = h
		u = q
		B = o
		C = k
		v = j
		w = r
		D = z
		E = i
		y = cN
		goto b
	}
	goto s
au:
	fg = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = fj
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = k
	fk = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = fl
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+3184)) = i
	dw = *(*float64)(unsafe.Add(a, uint32(b)+2960))
	bL = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	if bL != 1 {
		goto av
	}
	J = base.B2i32(h == 1) & base.F64_eq(dw, i)
f:
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = 2
	dx = base.F64_convert_i32_s(J)
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = dx
	cP = 6
	Fn9120(m, b+3184, cP)
	a = m.M
	fu = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = fv
	k2 = *(*float64)(unsafe.Add(a, uint32(b)+2960))
	f = x + base.I32_trunc_sat_f64_u(k2)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = i
	k3 = *(*float64)(unsafe.Add(a, uint32(b)+3136))
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = k3
	fw = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(fw)
	k4 = *(*float64)(unsafe.Add(a, uint32(b)+3120))
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = k4
	fx = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*float64)(unsafe.Add(a, uint32(f)+48)) = k
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(fx)
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(j)
	k5 = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	*(*float64)(unsafe.Add(a, uint32(f)+56)) = k5
	fy = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(fy)
	jw = 2
	*(*uint8)(unsafe.Add(a, uint32(f)+21)) = uint8(jw)
	*(*float64)(unsafe.Add(a, uint32(f)+64)) = dx
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(cP)
	cQ = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[23])))
	if cQ != 0 {
		goto aw
	}
	jx = Fn10115(m, 517352)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = base.F64_convert_i32_u(jx)
	bM = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = bM
	fz = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = fB
	Fn9394(m, b+3184, b+1296, 2313888, b+1280)
	a = m.M
	jy = m.ExcPending
	if jy != 0 {
		goto a
	}
ax:
	jz = *(*int32)(unsafe.Add(a, uint32(x+base.I32_trunc_sat_f64_u(o))))
	cR = x + jz
	bN = int64(*(*uint8)(unsafe.Add(a, uint32(cR)+80)))
	k6 = *(*float64)(unsafe.Add(a, uint32(cR)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = k6
	fC = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = fD
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = bN
	fE = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = fE
	Fn10157(m, b+3184, b+1264, 513936, 4426800)
	a = m.M
	jA = m.ExcPending
	if jA != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = aC
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = aC
	fF = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = fI
	Fn9876(m, b+2448, b+1248, b+1232, b+1216, b+1200)
	a = m.M
	jB = m.ExcPending
	if jB != 0 {
		goto a
	}
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = fK
	Fn9115(m, b+3184, b+1184)
	a = m.M
	jC = m.ExcPending
	if jC != 0 {
		goto a
	}
	fL = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = fM
	bO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = bO
	jD = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if jD != 2 {
		aR = 0
		Z = h
		aa = q
		O = o
		ao = k
		ab = j
		s = r
		A = z
		ap = i
		goto o
	}
	bP = h
	bQ = q
	dy = o
	dz = k
	bR = j
	bS = r
	dA = z
	dB = i
	goto q
av:
	cO = base.I32_wrap_i64(h)
	aO = base.I32_wrap_i64(bL)
	if aO&-129 != 67 {
		goto ay
	}
	if cO&-129 == 67 {
		fm = *(*int64)(unsafe.Add(a, uint32(b)+2968))
		*(*int64)(unsafe.Add(a, uint32(b)+1336)) = fm
		fn = *(*int64)(unsafe.Add(a, uint32(b)+2960))
		*(*int64)(unsafe.Add(a, uint32(b)+1328)) = fn
		fo = *(*int64)(unsafe.Add(a, uint32(b)+3184))
		*(*int64)(unsafe.Add(a, uint32(b)+1312)) = fo
		fp = *(*int64)(unsafe.Add(a, uint32(b)+3192))
		*(*int64)(unsafe.Add(a, uint32(b)+1320)) = fp
		ju = Fn10130(m, b+1328, b+1312)
		a = m.M
		J = ju
		goto f
	}
ay:
	if aO != cO {
		J = 0
		goto f
	}
	if aO == 4 {
		fq = *(*int64)(unsafe.Add(a, uint32(b)+2968))
		*(*int64)(unsafe.Add(a, uint32(b)+1368)) = fq
		fr = *(*int64)(unsafe.Add(a, uint32(b)+2960))
		*(*int64)(unsafe.Add(a, uint32(b)+1360)) = fr
		fs = *(*int64)(unsafe.Add(a, uint32(b)+3184))
		*(*int64)(unsafe.Add(a, uint32(b)+1344)) = fs
		ft = *(*int64)(unsafe.Add(a, uint32(b)+3192))
		*(*int64)(unsafe.Add(a, uint32(b)+1352)) = ft
		jv = Fn10146(m, b+1360, b+1344)
		a = m.M
		J = base.B2i32(jv == 0)
		goto f
	}
	J = base.B2i32(base.I32_trunc_sat_f64_u(dw) == base.I32_trunc_sat_f64_u(i))
	goto f
aw:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(cQ)
	goto ax
R:
	jF = 0
	*(*int32)(unsafe.Add(a, _consts[18])) = jF
	goto T
S:
	k7 = *(*float64)(unsafe.Add(a, uint32(aP)))
	cT = base.I32_trunc_sat_f64_u(k7)
	if cT != 0 {
		goto az
	}
	cU = 2
aA:
	*(*int32)(unsafe.Add(a, _consts[18])) = cU
	if cT != 0 {
		goto aB
	}
	cV = l1 + 48
aC:
	aQ = cV
	goto U
az:
	cU = 1
	goto aA
aB:
	cV = aP
	goto aC
O:
	jL = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	n = *(*int64)(unsafe.Add(a, uint32(g+jL)+16))
	if n == 0 {
		bU = 0
		*(*int64)(unsafe.Add(a, uint32(b)+2424)) = bU
		*(*int64)(unsafe.Add(a, uint32(b)+2416)) = bU
		goto d
	}
	if !(18444492273895866367 < uint64(n)) {
		*(*int64)(unsafe.Add(a, uint32(b)+2424)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+2416)) = n
		goto d
	}
	if n&4398046511104 != 0 {
		cW = b + 2416
		*(*int64)(unsafe.Add(a, uint32(cW)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(cW))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto d
p:
	if aR != 2 {
		goto aD
	}
	fY = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fZ
	goto c
P:
	cX = 2
	if bV == 0 {
		t = Z
		u = aa
		B = O
		C = ao
		v = ab
		w = s
		D = A
		E = ap
		y = cX
		goto b
	}
	fW = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = fX
	jM = Fn10003(m, b+1136)
	a = m.M
	if jM == 0 {
		t = Z
		u = aa
		B = O
		C = ao
		v = ab
		w = s
		D = A
		E = ap
		y = cX
		goto b
	}
	goto p
aD:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = aE
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = f0
	if 1 < uint64(aE+-1) {
		goto aE
	}
	dE = *(*float64)(unsafe.Add(a, uint32(b)+2960))
	dF = float64(0)
	if base.F64_gt(dE, dF)|base.F64_lt(dE, dF) != 1 {
		goto j
	}
aF:
	cY = b + 3184
	cZ = 2
	Fn9120(m, cY, cZ)
	a = m.M
	bW = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = bW
	dG = *(*float64)(unsafe.Add(a, uint32(b)+3184))
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = dG
	Fn9120(m, cY, cZ)
	a = m.M
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = f4
	k9 = *(*float64)(unsafe.Add(a, uint32(b)+3120))
	al = g + base.I32_trunc_sat_f64_u(k9)
	*(*uint8)(unsafe.Add(a, uint32(al)+16)) = uint8(bW)
	*(*float64)(unsafe.Add(a, uint32(al)+24)) = dG
	jO = 1
	*(*uint16)(unsafe.Add(a, uint32(al))) = uint16(jO)
	c0 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[24])))
	if c0 != 0 {
		goto aG
	}
	jP = Fn10115(m, 517416)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = base.F64_convert_i32_u(jP)
	bX = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bX
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = f7
	Fn9394(m, b+3184, b+1104, 2313960, b+1088)
	a = m.M
	jQ = m.ExcPending
	if jQ != 0 {
		goto a
	}
aH:
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = f8
	aF = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	K = base.I32_trunc_sat_f64_u(O)
	aT = g + K
	la = *(*float64)(unsafe.Add(a, uint32(b)+2880))
	*(*float64)(unsafe.Add(a, uint32(aT)+8)) = la
	*(*uint8)(unsafe.Add(a, uint32(aT)+16)) = uint8(aF)
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = aF
	if uint32(base.I32_wrap_i64(aF)) < 3 {
		goto aI
	}
	Fn10056(m, K)
	a = m.M
aI:
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ga
	Fn10157(m, b+3184, b+1072, 149184, 4426872)
	a = m.M
	jR = m.ExcPending
	if jR != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = aG
	dH = *(*float64)(unsafe.Add(a, uint32(b)+3184))
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = dH
	if aG == 0 {
		goto B
	}
	if aG != 7 {
		goto aJ
	}
	if base.I32_trunc_sat_f64_u(dH) == 0 {
		goto B
	}
aJ:
	jS = 0
	aU = *(*int32)(unsafe.Add(a, _consts[25]))
	jT = Fn10113(m, aU+4570, K)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = base.F64_convert_i32_u(jT)
	bY = 6
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bY
	gb = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = gd
	Fn9892(m, b+3184, b+1056, b+1040)
	a = m.M
	jU = m.ExcPending
	if jU != 0 {
		goto a
	}
	c1 = b + 3184
	Fn9120(m, c1, 2)
	a = m.M
	ge = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = gf
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = 37
	gg = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = gg
	lb = *(*float64)(unsafe.Add(a, uint32(b)+3184))
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = lb
	c2 = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = base.F64_convert_i32_u(c2)
	c3 = g + c2
	bZ = int64(*(*uint8)(unsafe.Add(a, uint32(c3)+112)))
	lc = *(*float64)(unsafe.Add(a, uint32(c3)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = lc
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bZ
	gh = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = gh
	Fn10157(m, c1, b+1024, 503176, 4427016)
	a = m.M
	jV = m.ExcPending
	if jV != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = aI
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aH
	gi = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = gl
	Fn9876(m, b+2944, b+1008, b+992, b+976, b+960)
	a = m.M
	jW = m.ExcPending
	if jW != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = A
	gm = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = gn
	Fn10157(m, b+3184, b+944, 511240, 2314032)
	a = m.M
	jX = m.ExcPending
	if jX != 0 {
		goto a
	}
	gp = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	ld = *(*float64)(unsafe.Add(a, uint32(b)+3184))
	Fn10157(m, b+3184, b+928, 511176, 2314104)
	a = m.M
	jY = m.ExcPending
	if jY != 0 {
		goto a
	}
	gs = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	le = *(*float64)(unsafe.Add(a, uint32(b)+3184))
	Fn10157(m, b+3184, b+912, 481304, 2314176)
	a = m.M
	jZ = m.ExcPending
	if jZ != 0 {
		goto a
	}
	gv = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	lf = *(*float64)(unsafe.Add(a, uint32(b)+3184))
	Fn10157(m, b+2368, b+896, 222304, 2314248)
	a = m.M
	j0 = m.ExcPending
	if j0 != 0 {
		goto a
	}
	gy = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	if gy&4294967167 != 67 {
		goto aK
	}
	gz = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = gA
	Fn10157(m, b+2864, b+880, 222304, 2314320)
	a = m.M
	j1 = m.ExcPending
	if j1 != 0 {
		goto a
	}
	j2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2872)))
	lg = *(*float64)(unsafe.Add(a, uint32(b)+2864))
	c4 = j2
	dI = lg
aL:
	gB = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = gC
	Fn10157(m, b+2848, b+864, 262352, 4427088)
	a = m.M
	j3 = m.ExcPending
	if j3 != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	if aJ == 0 {
		goto C
	}
	lh = *(*float64)(unsafe.Add(a, uint32(b)+2848))
	c5 = base.I32_trunc_sat_f64_u(lh)
	if aJ != 7 {
		goto aM
	}
	if c5 == 0 {
		goto C
	}
aM:
	j4 = Fn10113(m, aU+4571, K)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2832)) = base.F64_convert_i32_u(j4)
	c6 = base.I32_wrap_i64(aJ)
	if c6 == 81 {
		goto aN
	}
	if c6 != 72 {
		goto aO
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(g+c5)+12))
	if j5 == 0 {
		goto aP
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = b1
	Fn10157(m, b+2800, b+704, 97256, 4427232)
	a = m.M
	j6 = m.ExcPending
	if j6 != 0 {
		goto a
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = b3
	gD = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = gG
	Fn9870(m, b+3184, b+688, b+672, b+656)
	a = m.M
	j7 = m.ExcPending
	if j7 != 0 {
		goto a
	}
g:
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	li = *(*float64)(unsafe.Add(a, uint32(b)+3184))
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = g5
	Fn10157(m, b+2816, b+528, 503448, 4427376)
	a = m.M
	kh = m.ExcPending
	if kh != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = af
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = g6
	if af == 0 {
		goto D
	}
	lj = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	c7 = base.I32_trunc_sat_f64_u(lj)
	if af != 7 {
		goto aQ
	}
	if c7 == 0 {
		goto D
	}
aQ:
	ki = Fn10113(m, aU+4572, K)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = base.F64_convert_i32_u(ki)
	c8 = base.I32_wrap_i64(af)
	if c8 == 81 {
		goto aR
	}
	if c8 != 72 {
		goto aS
	}
	kj = *(*int32)(unsafe.Add(a, uint32(g+c7)+12))
	if kj == 0 {
		goto aT
	}
	cc = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cc
	Fn10157(m, b+2720, b+368, 97256, 4427520)
	a = m.M
	kk = m.ExcPending
	if kk != 0 {
		goto a
	}
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = hc
	Fn9870(m, b+2752, b+352, b+336, b+320)
	a = m.M
	kl = m.ExcPending
	if kl != 0 {
		goto a
	}
aU:
	hh = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = hi
E:
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = hK
	c9 = 13
	Fn9120(m, b+2736, c9)
	a = m.M
	lk = *(*float64)(unsafe.Add(a, uint32(b)+2736))
	d = g + base.I32_trunc_sat_f64_u(lk)
	ll = *(*float64)(unsafe.Add(a, uint32(b)+2944))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = ll
	hL = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = A
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(hL)
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = ai
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(s)
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = ai
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = ai
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = ai
	*(*float64)(unsafe.Add(a, uint32(d)+72)) = ld
	*(*int32)(unsafe.Add(a, uint32(d)+18)) = 33686018
	*(*float64)(unsafe.Add(a, uint32(d)+80)) = le
	*(*uint8)(unsafe.Add(a, uint32(d)+22)) = uint8(gr)
	*(*float64)(unsafe.Add(a, uint32(d)+96)) = lf
	*(*uint8)(unsafe.Add(a, uint32(d)+23)) = uint8(gu)
	*(*int64)(unsafe.Add(a, uint32(d)+104)) = 4692012352223051776
	*(*uint8)(unsafe.Add(a, uint32(d)+88)) = uint8(gx)
	*(*float64)(unsafe.Add(a, uint32(d)+112)) = dI
	ku = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+89)) = uint8(ku)
	*(*float64)(unsafe.Add(a, uint32(d)+120)) = li
	*(*uint8)(unsafe.Add(a, uint32(d)+90)) = uint8(c4)
	*(*uint8)(unsafe.Add(a, uint32(d)+91)) = uint8(g3)
	lm = *(*float64)(unsafe.Add(a, uint32(b)+2752))
	*(*float64)(unsafe.Add(a, uint32(d)+128)) = lm
	hM = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*uint8)(unsafe.Add(a, uint32(d)+92)) = uint8(hM)
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(c9)
	da = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[26])))
	if da != 0 {
		goto aV
	}
	kv = Fn10115(m, 517440)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = base.F64_convert_i32_u(kv)
	ch = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ch
	hN = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = hP
	Fn9394(m, b+3184, b+192, 2314392, b+176)
	a = m.M
	kw = m.ExcPending
	if kw != 0 {
		goto a
	}
aW:
	kx = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	L = Fn10049(m, kx, 72)
	a = m.M
	am = g + L
	*(*int64)(unsafe.Add(a, uint32(am)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = L + 16
	db = 0
	*(*int32)(unsafe.Add(a, uint32(am))) = db
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = hR
	Fn10109(m, L, db, b+160)
	a = m.M
	hS = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = hT
	Fn10109(m, L, 1, b+144)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = base.F64_convert_i32_u(L)
	ci = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ci
	hU = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = hW
	Fn9309(m, b+3184, b+128, b+112)
	a = m.M
	ky = m.ExcPending
	if ky != 0 {
		goto a
	}
	hX = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h0
	ln = *(*float64)(unsafe.Add(a, uint32(b)+3184))
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	Fn10157(m, b+3184, b+96, 514464, 4427664)
	a = m.M
	kz = m.ExcPending
	if kz != 0 {
		goto a
	}
	cj = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = cj
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h3
	Fn10157(m, b+3184, b+80, 451688, 4427736)
	a = m.M
	kA = m.ExcPending
	if kA != 0 {
		goto a
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = cl
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h5
	Fn10157(m, b+3184, b+64, 511360, 4427808)
	a = m.M
	kB = m.ExcPending
	if kB != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = cn
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h7
	Fn10157(m, b+3184, b+48, 482320, 4427880)
	a = m.M
	kC = m.ExcPending
	if kC != 0 {
		goto a
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = cp
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ia
	lo = *(*float64)(unsafe.Add(a, uint32(b)+2928))
	Fn10157(m, b+3184, b+32, 513840, 4427952)
	a = m.M
	kD = m.ExcPending
	if kD != 0 {
		goto a
	}
	lp = *(*float64)(unsafe.Add(a, uint32(b)+3184))
	ib = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	dc = 7
	Fn9120(m, b+3184, dc)
	a = m.M
	ic = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = id
	lq = *(*float64)(unsafe.Add(a, uint32(b)+2864))
	e = g + base.I32_trunc_sat_f64_u(lq)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(h1)
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = ln
	lr = *(*float64)(unsafe.Add(a, uint32(b)+3136))
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = lr
	ie = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(ie)
	ls = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = ls
	ig = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(ig)
	lt = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = lt
	ih = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(ih)
	lu = *(*float64)(unsafe.Add(a, uint32(b)+2944))
	*(*float64)(unsafe.Add(a, uint32(e)+56)) = lu
	ii = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*uint8)(unsafe.Add(a, uint32(e)+21)) = uint8(cp)
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(ii)
	*(*uint8)(unsafe.Add(a, uint32(e)+22)) = uint8(ib)
	*(*float64)(unsafe.Add(a, uint32(e)+64)) = lo
	*(*float64)(unsafe.Add(a, uint32(e)+72)) = lp
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(dc)
	dd = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[28])))
	if dd != 0 {
		goto aX
	}
	kE = Fn10115(m, 517560)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = base.F64_convert_i32_u(kE)
	cq = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cq
	ij = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b))) = il
	Fn9394(m, b+3184, b+16, 2314464, b)
	a = m.M
	kF = m.ExcPending
	if kF != 0 {
		goto a
	}
aY:
	im = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = im
	in = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(l0))) = in
	goto c
j:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
aE:
	if aE == 0 {
		goto j
	}
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = f2
	jN = Fn10003(m, b+1120)
	a = m.M
	if jN != 0 {
		goto aF
	}
	goto j
aG:
	*(*uint16)(unsafe.Add(a, uint32(al)+6)) = uint16(c0)
	goto aH
k:
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = ae
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = g2
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ae
	Fn9106(m, b+3184, b+752, b+736, b+720)
	a = m.M
	kg = m.ExcPending
	if kg != 0 {
		goto a
	}
	goto g
C:
	Fn10017(m, 42, 97192)
	a = m.M
	kf = m.ExcPending
	if kf != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn10017(m, 42, 97192)
	a = m.M
	ke = m.ExcPending
	if ke != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	b0 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = b0
	c4 = jS
	dI = float64(0)
	goto aL
aO:
	gT = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = gU
	Fn10157(m, b+2768, b+592, 97256, 6250272)
	a = m.M
	kc = m.ExcPending
	if kc != 0 {
		goto a
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ca
	gV = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = gY
	Fn9870(m, b+3184, b+576, b+560, b+544)
	a = m.M
	kd = m.ExcPending
	if kd != 0 {
		goto a
	}
	goto g
aN:
	gL = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = gM
	Fn8778(m, b+2336, b+848)
	a = m.M
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	if 1 < uint64(b5+-1) {
		goto aZ
	}
	dJ = *(*float64)(unsafe.Add(a, uint32(b)+2336))
	dK = float64(0)
	if base.F64_gt(dJ, dK)|base.F64_lt(dJ, dK) == 1 {
		goto F
	}
	goto k
aP:
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = ad
	gH = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = gK
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ad
	Fn8733(m, b+3184, b+640, b+624, b+608)
	a = m.M
	j8 = m.ExcPending
	if j8 != 0 {
		goto a
	}
	goto g
F:
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = b6
	Fn10157(m, b+2800, b+816, 97256, 4427304)
	a = m.M
	ka = m.ExcPending
	if ka != 0 {
		goto a
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = b8
	gP = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = gS
	Fn9870(m, b+3184, b+800, b+784, b+768)
	a = m.M
	kb = m.ExcPending
	if kb != 0 {
		goto a
	}
	goto g
aZ:
	if b5 == 0 {
		goto k
	}
	gN = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = gO
	j9 = Fn10003(m, b+832)
	a = m.M
	if j9 == 0 {
		goto k
	}
	goto F
G:
	hH = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = hI
	goto E
l:
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = ah
	hD = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = hG
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ah
	Fn9106(m, b+2752, b+416, b+400, b+384)
	a = m.M
	kt = m.ExcPending
	if kt != 0 {
		goto a
	}
	goto G
D:
	Fn10017(m, 42, 97192)
	a = m.M
	ks = m.ExcPending
	if ks != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	ht = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = hu
	Fn10157(m, b+2704, b+256, 97256, 6250344)
	a = m.M
	kq = m.ExcPending
	if kq != 0 {
		goto a
	}
	hv = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = hA
	Fn9870(m, b+3184, b+240, b+224, b+208)
	a = m.M
	kr = m.ExcPending
	if kr != 0 {
		goto a
	}
	hB = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = hC
	goto E
aR:
	hj = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = hk
	Fn8778(m, b+2288, b+512)
	a = m.M
	ce = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	if 1 < uint64(ce+-1) {
		goto a0
	}
	dL = *(*float64)(unsafe.Add(a, uint32(b)+2288))
	dM = float64(0)
	if base.F64_gt(dL, dM)|base.F64_lt(dL, dM) == 1 {
		goto H
	}
	goto l
aT:
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = ag
	hd = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = hg
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ag
	Fn8733(m, b+2752, b+304, b+288, b+272)
	a = m.M
	km = m.ExcPending
	if km != 0 {
		goto a
	}
	goto aU
H:
	cf = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cf
	Fn10157(m, b+2720, b+480, 97256, 4427592)
	a = m.M
	ko = m.ExcPending
	if ko != 0 {
		goto a
	}
	hn = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = hs
	Fn9870(m, b+2752, b+464, b+448, b+432)
	a = m.M
	kp = m.ExcPending
	if kp != 0 {
		goto a
	}
	goto G
a0:
	if ce == 0 {
		goto l
	}
	hl = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = hm
	kn = Fn10003(m, b+496)
	a = m.M
	if kn == 0 {
		goto l
	}
	goto H
aV:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(da)
	goto aW
aX:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(dd)
	goto aY
}
func Fn3308(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.M
	var dl, a, dm, dn, do, dp, dq, d, n, c, dr, ds, dt, f, du, dv int32
	var dw, dx, dy, dz, dA, dB, dC, dD, p, dE, dF, dG, dH, dI, dJ, h int32
	var dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, q, dV, dW, dX, dY int32
	var r, s, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec int32
	var t, u, ed, ee, ef, eg, eh, ei, ej, ek, el, i, e, em, en, eo int32
	var v, ep, eq, er, es, w, et, eu, ev, ew, ex, ey, ez, x, y, eA int32
	var eB, eC, eD, eE, z, eF, eG, eH, A, j, eI, eJ, eK, eL, eM, eN int32
	var eO, B, C, eP, eQ, eR, eS, eT, eU, D, E, eV, eW, eX, eY, F int32
	var G, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, H, e9, fa, fb, I int32
	var J, fc, fd, fe, ff, K, o, fg, fh, fi, fj, fk, fl, L, N, fm int32
	var fn, fo, fp, fq, O, fr, fs, ft, P, fu, fv, fw, Q, fx, fy, fz int32
	var R, fA, fB, fC, S, fD, fE, fF, T, fG, fH, fI, fJ, fK, fL, fM int32
	var fN, U, fO, fP, fQ int32
	var g, V, fR, fS, W, X, fT, fU, fV, fW, Y, fX, fY, Z, aa, fZ int64
	var f0, ab, ac, f1, f2, ad, ae, f3, f4, af, ag, f5, f6, ah, ai, f7 int64
	var f8, aj, ak, f9, ga, al, am, gb, gc, an, ao, gd, ge, ap, aq, gf int64
	var gg, ar, as, gh, gi, at, au, gj, gk, av, aw, gl, gm, ax, ay, gn int64
	var gp, az, aA, gq, gr, aB, aC, gs, gt, aD, aE, gu, gv, aF, aG, gw int64
	var gx, aH, aI, gy, gz, aJ, aK, gA, gB, aL, aM, gC, gD, aN, aO, gE int64
	var gF, aP, aQ, gG, gH, aR, aS, gI, gJ, aT, aU, gK, gL, aV, aW, gM int64
	var gN, aX, aY, gO, gP, aZ, a0, gQ, gR, a1, a2, gS, gT, a3, a4, gU int64
	var gV, a5, a6, gW, gX, a7, a8, gY, gZ, a9, ba, g0, g1, bb, bc, g2 int64
	var g3, bd, be, g4, g5, bf, bg, g6, g7, bh, bi, g8, g9, bj, bk, ha int64
	var hb, bl, bm, hc, hd, bn, bo, he, hf, bp, bq, hg, hh, br, bs, hi int64
	var hj, bt, bu, hk, hl, bv, hm, hn, bw, bx, ho, hp, by, bz, hq, hr int64
	var bA, bB, hs, ht, bC, bD, hu, hv, bE, bF, hw, hx, bG, bH, hy, hz int64
	var bI, bJ, hA, hB, bK, bL, hC, hD, bM, bN, hE, hF, bO, bP, hG, hH int64
	var bQ, bR, hI, hJ, bS, bT, hK, hL, bU, bV, hM, hN, bW, bX, hO, hP int64
	var bY, bZ, hQ, hR, b0, b1, hS, hT, b2, b3, hU, hV, b4, b5, hW, hX int64
	var b6, b7, hY, hZ, b8, b9, h0, h1, ca, cb, h2, h3, cc, cd, h4, h5 int64
	var ce, cf, h6, h7, cg, ch, h8, h9, ci, cj, ia, ib, ck, cl, ic, id int64
	var cm, cn, ie, ig, co, cp, ih, ii, cq, cr, ij, ik, cs, ct, il, im int64
	var cu, cv, in, io, cw, cx, ip, iq, cy, cz, ir, is, cA, cB, it, iu int64
	var cC, cD, iv, iw, cE, cF, ix, iy, cG, cH, iz, iA, cI, cJ, iB, iC int64
	var cK, cL, iD, iE, cM, cN, iF, iG, cO, cP, iH, iI, cQ, cR, iJ, iK int64
	var cS, cT, iL, iM, cU, cV, iN, iO, cW, cX, iP, iQ, cY, cZ, iR, iS int64
	var c0, c1, c2, iT, iU, c3, iV, iW, c4, c5, iX, iY, c6, c7, iZ, i0 int64
	var c8, c9, i1, i2, da, db, i3, i4, dc, dd, de, i5, i6, df, dg, i7 int64
	var k, i8, i9, ja, jb, jc, jd, je, jf, jg, jh, ji, jj, jk, jl int64
	var dh, di, jm, dj, jn, l, dk, jo float64
	dl = m.G0
	a = dl - 6960
	m.G0 = a
	if 33030144 <= uint32(a+4912) {
		goto m
	}
	dm = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(dm-(a+4912)) < 131073 {
		goto m
	}
	Fn8678(m, a+4912)
	b = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto e
	}
m:
	g = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = g
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = g
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = g
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = g
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = g
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = g
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = g
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = g
	V = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	if 1 < uint64(V+-1) {
		goto t
	}
	dh = *(*float64)(unsafe.Add(b, uint32(l4)))
	di = float64(0)
	if base.F64_gt(dh, di)|base.F64_lt(dh, di) != 1 {
		goto g
	}
u:
	fV = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = fV
	fW = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+3232)) = fW
	Fn10157(m, a+4896, a+3232, 97528, 2665608)
	b = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto e
	}
	d = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	if d|128 != 195 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, _consts[0]))
	jm = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	c = n + base.I32_trunc_sat_f64_u(jm)
	dr = *(*int32)(unsafe.Add(b, uint32(c)))
	switch dr + -4 {
	case 0:
		goto v
	case 1:
		goto w
	case 2:
		goto x
	case 3:
		goto y
	default:
	case 5:
		goto z
	case 6:
		goto A
	case 7:
		goto B
	case 8:
		goto C
	case 9:
		goto D
	case 10:
		goto E
	case 11:
		goto F
	case 12:
		goto G
	case 13:
		goto H
	case 14:
		goto I
	case 15:
		goto J
	case 16:
		goto K
	case 17:
		goto L
	case 18:
		goto M
	case 19:
		goto N
	case 20:
		goto O
	}
a:
	fN = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if fN == 0 {
		goto P
	}
	dd = 2
	*(*int64)(unsafe.Add(b, uint32(a)+3288)) = dd
	de = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3280)) = de
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = de
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = dd
	i5 = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = i5
	i6 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = i6
	Fn10004(m, l0, a+48, a+32)
	b = m.M
d:
	m.G0 = a + 6960
	return
e:
	return
g:
	dp = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if dp == 0 {
		goto Q
	}
	W = 2
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = W
	X = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = X
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = W
	fT = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = fT
	fU = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = fU
	Fn10004(m, l0, a+16, a)
	b = m.M
	goto d
t:
	if V == 0 {
		goto g
	}
	fR = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+3256)) = fR
	fS = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+3248)) = fS
	do = Fn10003(m, a+3248)
	b = m.M
	if do != 0 {
		goto u
	}
	goto g
Q:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(b, uint32(l0))) = 0
	goto d
b:
	df = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	if base.B2i32(df == 0) == 0 {
		goto R
	}
	l = float64(1)
S:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = 2
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = l
	dk = float64(0)
	if base.F64_gt(l, dk)|base.F64_lt(l, dk) != 0 {
		goto T
	}
	U = n + l1
	jo = *(*float64)(unsafe.Add(b, uint32(U)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[34]))) = jo
	dg = int64(*(*uint8)(unsafe.Add(b, uint32(U)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = dg
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = dg
	i7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = i7
	Fn10157(m, a+4848, a+160, 6328, 2665752)
	b = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto e
	}
	k = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+3264)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = k
	i8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = i8
	i9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = i9
	ja = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = ja
	jb = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = jb
	jc = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = jc
	jd = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = jd
	Fn9876(m, a+3376, a+144, a+128, a+112, a+96)
	b = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto e
	}
	je = *(*int64)(unsafe.Add(b, uint32(a)+3384))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = je
	jf = *(*int64)(unsafe.Add(b, uint32(a)+3376))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = jf
T:
	fQ = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if fQ == 0 {
		goto U
	}
	jg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = jg
	jh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = jh
	ji = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = ji
	jj = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = jj
	Fn10004(m, l0, a+80, a+64)
	b = m.M
	goto d
n:
	c9 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = c9
	i1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = i1
	i2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = i2
	da = 4682104790384115712
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = da
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = da
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = c9
	fL = Fn10130(m, a+288, a+272)
	b = m.M
	if fL != 0 {
		goto b
	}
	db = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = db
	i3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = i3
	i4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = i4
	dc = 4681729856919044096
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = dc
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = dc
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = db
	fM = Fn10130(m, a+256, a+240)
	b = m.M
	if fM != 0 {
		goto b
	}
	goto a
o:
	if f != 84 {
		goto a
	}
	goto n
V:
	c7 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3528)) = c7
	iZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+2992)) = iZ
	i0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = i0
	c8 = 4681926119744602112
	*(*int64)(unsafe.Add(b, uint32(a)+3520)) = c8
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = c8
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = c7
	fK = Fn10130(m, a+2992, a+2976)
	b = m.M
	if fK == 0 {
		goto a
	}
	goto b
p:
	c5 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = c5
	iX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = iX
	iY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = iY
	c6 = 4681512153616744448
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = c6
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = c6
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = c5
	fJ = Fn10130(m, a+320, a+304)
	b = m.M
	if fJ == 0 {
		goto o
	}
	goto b
W:
	c3 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = c3
	iV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = iV
	iW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = iW
	c4 = 4681731506186485760
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = c4
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = c4
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = c3
	fI = Fn10130(m, a+544, a+528)
	b = m.M
	if fI != 0 {
		goto b
	}
	goto a
c:
	fH = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if fH == 0 {
		goto X
	}
	c1 = 2
	*(*int64)(unsafe.Add(b, uint32(a)+3304)) = c1
	c2 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3296)) = c2
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = c2
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = c1
	iT = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = iT
	iU = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = iU
	Fn10004(m, l0, a+1600, a+1584)
	b = m.M
	goto d
Y:
	if i != 195 {
		goto Z
	}
	fE = int32(*(*uint8)(unsafe.Add(b, uint32(e)+4)))
	T = fE
aa:
	if T != 67 {
		goto c
	}
	cZ = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3320)) = cZ
	iR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = iR
	iS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = iS
	c0 = 4681544039453949952
	*(*int64)(unsafe.Add(b, uint32(a)+3312)) = c0
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = c0
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = cZ
	fG = Fn10130(m, a+1728, a+1712)
	b = m.M
	if fG != 0 {
		goto b
	}
	goto c
ab:
	if i != 195 {
		goto ac
	}
	fB = int32(*(*uint8)(unsafe.Add(b, uint32(e)+4)))
	S = fB
ad:
	if S != 66 {
		goto c
	}
	cX = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3336)) = cX
	iP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = iP
	iQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = iQ
	cY = 4681486864849305600
	*(*int64)(unsafe.Add(b, uint32(a)+3328)) = cY
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = cY
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = cX
	fD = Fn10130(m, a+1696, a+1680)
	b = m.M
	if fD == 0 {
		goto c
	}
	goto b
ae:
	if i != 195 {
		goto af
	}
	fy = int32(*(*uint8)(unsafe.Add(b, uint32(e)+4)))
	R = fy
ag:
	if R != 83 {
		goto c
	}
	cV = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3352)) = cV
	iN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = iN
	iO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = iO
	cW = 4681762292512063488
	*(*int64)(unsafe.Add(b, uint32(a)+3344)) = cW
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = cW
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = cV
	fA = Fn10130(m, a+1664, a+1648)
	b = m.M
	if fA == 0 {
		goto c
	}
	goto b
ah:
	if i != 195 {
		goto ai
	}
	fv = int32(*(*uint8)(unsafe.Add(b, uint32(e)+4)))
	Q = fv
aj:
	if Q != 73 {
		goto c
	}
	cT = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3368)) = cT
	iL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = iL
	iM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = iM
	cU = 4681760093488807936
	*(*int64)(unsafe.Add(b, uint32(a)+3360)) = cU
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = cU
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = cT
	fx = Fn10130(m, a+1632, a+1616)
	b = m.M
	if fx == 0 {
		goto c
	}
	goto b
x:
	if d != 195 {
		goto ak
	}
	fs = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	P = fs
al:
	if P != 73 {
		goto a
	}
	cR = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3400)) = cR
	iJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+3216)) = iJ
	iK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = iK
	cS = 4681780434453921792
	*(*int64)(unsafe.Add(b, uint32(a)+3392)) = cS
	*(*int64)(unsafe.Add(b, uint32(a)+3200)) = cS
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = cR
	fu = Fn10130(m, a+3216, a+3200)
	b = m.M
	if fu == 0 {
		goto a
	}
	goto b
w:
	if d != 195 {
		goto am
	}
	fp = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	O = fp
an:
	if O != 83 {
		goto a
	}
	cP = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3416)) = cP
	iH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+3184)) = iH
	iI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = iI
	cQ = 4681774936895782912
	*(*int64)(unsafe.Add(b, uint32(a)+3408)) = cQ
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = cQ
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = cP
	fr = Fn10130(m, a+3184, a+3168)
	b = m.M
	if fr == 0 {
		goto a
	}
	goto b
M:
	if d != 195 {
		goto ao
	}
	fk = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	L = fk
ap:
	N = L & 65535
	switch N + -69 {
	case 0:
		goto aq
	case 1, 2, 3:
		goto a
	case 4:
		goto ar
	default:
	}
	if N != 79 {
		goto a
	}
	cN = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3432)) = cN
	iF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+3152)) = iF
	iG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = iG
	cO = 4681781533965549568
	*(*int64)(unsafe.Add(b, uint32(a)+3424)) = cO
	*(*int64)(unsafe.Add(b, uint32(a)+3136)) = cO
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = cN
	fo = Fn10130(m, a+3152, a+3136)
	b = m.M
	if fo == 0 {
		goto a
	}
	goto b
O:
	if d != 195 {
		goto as
	}
	fe = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	K = fe
at:
	o = K & 65535
	switch o + -69 {
	case 0:
		goto au
	case 1, 2, 3:
		goto a
	case 4:
		goto V
	default:
	}
	if o == 79 {
		goto av
	}
	if o != 84 {
		goto a
	}
	cB = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3512)) = cB
	it = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+3024)) = it
	iu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = iu
	cC = 4681776036407410688
	*(*int64)(unsafe.Add(b, uint32(a)+3504)) = cC
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = cC
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = cB
	fg = Fn10130(m, a+3024, a+3008)
	b = m.M
	if fg == 0 {
		goto a
	}
	goto b
N:
	if d != 195 {
		goto aw
	}
	fa = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	I = fa
ax:
	J = I & 65535
	if J == 65 {
		goto ay
	}
	if J != 80 {
		goto a
	}
	cx = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3576)) = cx
	ip = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = ip
	iq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = iq
	cy = 4681769439337644032
	*(*int64)(unsafe.Add(b, uint32(a)+3568)) = cy
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = cy
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = cx
	fc = Fn10130(m, a+2864, a+2848)
	b = m.M
	if fc == 0 {
		goto a
	}
	goto b
y:
	if d != 195 {
		goto az
	}
	e7 = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	H = e7
aA:
	if H != 80 {
		goto a
	}
	cv = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3592)) = cv
	in = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = in
	io = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = io
	cw = 4681488514116747264
	*(*int64)(unsafe.Add(b, uint32(a)+3584)) = cw
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = cw
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = cv
	e9 = Fn10130(m, a+2832, a+2816)
	b = m.M
	if e9 == 0 {
		goto a
	}
	goto b
D:
	if d != 195 {
		goto aB
	}
	eX = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	F = eX
aC:
	G = F & 65535
	switch G + -78 {
	case 0:
		goto aD
	case 1:
		goto aE
	case 2, 3, 6, 7, 8:
		goto a
	case 4:
		goto aF
	case 5:
		goto aG
	case 9:
		goto aH
	default:
	}
	switch G + -66 {
	case 0:
		goto aI
	case 1:
		goto aJ
	default:
		goto a
	}
A:
	if d != 195 {
		goto aK
	}
	eT = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	D = eT
aL:
	E = D & 65535
	if E == 83 {
		goto aM
	}
	if E != 73 {
		goto a
	}
	cb = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3752)) = cb
	h2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = h2
	h3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = h3
	cc = 4681760093488807936
	*(*int64)(unsafe.Add(b, uint32(a)+3744)) = cc
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = cc
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = cb
	eV = Fn10130(m, a+2512, a+2496)
	b = m.M
	if eV == 0 {
		goto a
	}
	goto b
I:
	if d != 195 {
		goto aN
	}
	eN = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	B = eN
aO:
	C = B & 65535
	switch C + -67 {
	case 0:
		goto aP
	case 1, 2:
		goto a
	case 3:
		goto aQ
	default:
	}
	switch C + -83 {
	case 0:
		goto aR
	default:
		goto a
	case 3:
		goto aS
	}
C:
	if d != 195 {
		goto aT
	}
	eG = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	A = eG
aU:
	j = A & 65535
	if 76 < j {
		goto aV
	}
	if j == 65 {
		goto aW
	}
	if j != 70 {
		goto a
	}
	bT = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3896)) = bT
	hK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = hK
	hL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = hL
	bU = 4681505006791163904
	*(*int64)(unsafe.Add(b, uint32(a)+3888)) = bU
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = bU
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = bT
	eI = Fn10130(m, a+2224, a+2208)
	b = m.M
	if eI == 0 {
		goto a
	}
	goto b
v:
	if d != 195 {
		goto aX
	}
	eD = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	z = eD
aY:
	if z != 70 {
		goto a
	}
	bR = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3912)) = bR
	hI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = hI
	hJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = hJ
	bS = 4681798026639966208
	*(*int64)(unsafe.Add(b, uint32(a)+3904)) = bS
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = bS
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = bR
	eF = Fn10130(m, a+2192, a+2176)
	b = m.M
	if eF == 0 {
		goto a
	}
	goto b
J:
	if d != 195 {
		goto aZ
	}
	ey = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	x = ey
a0:
	y = x & 65535
	switch y + -69 {
	case 0:
		goto a1
	case 1:
		goto a2
	default:
	}
	if y != 86 {
		goto a
	}
	bP = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3928)) = bP
	hG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = hG
	hH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = hH
	bQ = 4681586370651619328
	*(*int64)(unsafe.Add(b, uint32(a)+3920)) = bQ
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = bQ
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = bP
	eC = Fn10130(m, a+2160, a+2144)
	b = m.M
	if eC == 0 {
		goto a
	}
	goto b
H:
	if d != 195 {
		goto a3
	}
	er = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	w = er
a4:
	switch w&65535 + -65 {
	case 0:
		goto a5
	default:
		goto a
	case 2:
		goto a6
	case 3:
		goto a7
	case 8:
		goto a8
	case 11:
		goto a9
	}
L:
	if d != 195 {
		goto ba
	}
	en = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	v = en
bb:
	if v != 67 {
		goto a
	}
	bx = 195
	*(*int64)(unsafe.Add(b, uint32(a)+4072)) = bx
	ho = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = ho
	hp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = hp
	by = 4681570977488830464
	*(*int64)(unsafe.Add(b, uint32(a)+4064)) = by
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = by
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = bx
	ep = Fn10130(m, a+1904, a+1888)
	b = m.M
	if ep != 0 {
		goto b
	}
	bz = 195
	*(*int64)(unsafe.Add(b, uint32(a)+4056)) = bz
	hq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = hq
	hr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = hr
	bA = 4681439036093497344
	*(*int64)(unsafe.Add(b, uint32(a)+4048)) = bA
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = bA
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = bz
	eq = Fn10130(m, a+1872, a+1856)
	b = m.M
	if eq == 0 {
		goto a
	}
	goto b
B:
	if d != 195 {
		goto bc
	}
	eb = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	t = eb
bd:
	u = t & 65535
	switch u + -73 {
	case 0:
		goto be
	case 1, 2, 3, 4, 6, 8:
		goto a
	case 5:
		goto bf
	case 7:
		goto bg
	case 9:
		goto bh
	case 10:
		goto bi
	default:
	}
	if u != 67 {
		goto a
	}
	bg = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[47]))) = bg
	g6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = g6
	g7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = g7
	bh = 4681500058988838912
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[48]))) = bh
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = bh
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = bg
	ed = Fn10130(m, a+1472, a+1456)
	b = m.M
	if ed != 0 {
		goto b
	}
	bi = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[49]))) = bi
	g8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = g8
	g9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = g9
	bj = 4681501158500466688
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[50]))) = bj
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = bj
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = bi
	ee = Fn10130(m, a+1440, a+1424)
	b = m.M
	if ee == 0 {
		goto a
	}
	goto b
E:
	if d != 195 {
		goto bj
	}
	dX = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	r = dX
bk:
	s = r & 65535
	switch s + -66 {
	case 0:
		goto bl
	case 1:
		goto bm
	case 2, 5, 6, 7, 8, 9, 10, 11:
		goto a
	case 3:
		goto bn
	case 4:
		goto bo
	case 12:
		goto bp
	case 13:
		goto bq
	default:
	}
	switch s + -84 {
	case 0:
		goto br
	default:
		goto a
	case 3:
		goto bs
	}
z:
	if d != 195 {
		goto bt
	}
	dT = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	q = dT
bu:
	switch q&65535 + -67 {
	case 0:
		goto bv
	case 1:
		goto bw
	default:
		goto a
	}
G:
	if d != 195 {
		goto bx
	}
	dI = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	h = dI
by:
	switch h + -66 {
	case 0:
		goto bz
	case 1:
		goto h
	case 2:
		goto bA
	default:
		goto a
	case 7:
		goto f
	case 10:
		goto bB
	case 11:
		goto q
	case 13:
		goto i
	case 19:
		goto j
	}
K:
	if d != 195 {
		goto bC
	}
	dC = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	p = dC
bD:
	switch p&65535 + -65 {
	case 0:
		goto bE
	default:
		goto a
	case 2:
		goto bF
	case 4:
		goto bG
	case 8:
		goto bH
	}
F:
	if d != 195 {
		goto bI
	}
	ds = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	f = ds
bJ:
	if f != 65 {
		goto bK
	}
	Y = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51]))) = Y
	fX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = fX
	fY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = fY
	Z = 4681450031209775104
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = Y
	du = Fn10130(m, a+224, a+208)
	b = m.M
	if du != 0 {
		goto b
	}
	aa = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53]))) = aa
	fZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = fZ
	f0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = f0
	ab = 4681471471686516736
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[54]))) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = aa
	dv = Fn10130(m, a+192, a+176)
	b = m.M
	if dv == 0 {
		goto a
	}
	goto b
bI:
	dt = int32(*(*uint16)(unsafe.Add(b, uint32(c)+4)))
	f = dt
	goto bJ
bK:
	switch f + -82 {
	case 0:
		goto bL
	case 1:
		goto p
	case 2:
		goto n
	case 3:
		goto r
	case 4, 5, 6:
		goto a
	case 7:
		goto W
	default:
	}
	switch f + -67 {
	case 0:
		goto s
	default:
		goto a
	case 2:
		goto k
	case 6:
		goto l
	}
r:
	am = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55]))) = am
	gb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = gb
	gc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = gc
	an = 4681728207651602432
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[56]))) = an
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = am
	dB = Fn10130(m, a+352, a+336)
	b = m.M
	if dB != 0 {
		goto b
	}
	goto o
l:
	ai = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57]))) = ai
	f7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = f7
	f8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = f8
	aj = 4681932167058554880
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[58]))) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = ai
	dz = Fn10130(m, a+416, a+400)
	b = m.M
	if dz != 0 {
		goto b
	}
	ak = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[59]))) = ak
	f9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = f9
	ga = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = ga
	al = 4681914574872510464
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[60]))) = al
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = ak
	dA = Fn10130(m, a+384, a+368)
	b = m.M
	if dA == 0 {
		goto a
	}
	goto b
k:
	ag = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[61]))) = ag
	f5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = f5
	f6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = f6
	ah = 4681725458872532992
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[62]))) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = ag
	dy = Fn10130(m, a+448, a+432)
	b = m.M
	if dy != 0 {
		goto b
	}
	if f != 73 {
		goto a
	}
	goto l
s:
	ae = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[63]))) = ae
	f3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = f3
	f4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = f4
	af = 4681537442384183296
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[64]))) = af
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = ae
	dx = Fn10130(m, a+480, a+464)
	b = m.M
	if dx != 0 {
		goto b
	}
	switch f + -69 {
	case 0:
		goto k
	default:
		goto a
	case 4:
		goto l
	}
bL:
	ac = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[65]))) = ac
	f1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = f1
	f2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = f2
	ad = 4681567678953947136
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[66]))) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = ac
	dw = Fn10130(m, a+512, a+496)
	b = m.M
	if dw != 0 {
		goto b
	}
	switch base.I32_rotl(f+-67, int32(31)) {
	case 0:
		goto s
	case 1:
		goto k
	default:
		goto a
	case 8:
		goto p
	case 9:
		goto r
	}
bC:
	dD = int32(*(*uint16)(unsafe.Add(b, uint32(c)+4)))
	p = dD
	goto bD
bF:
	au = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67]))) = au
	gj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = gj
	gk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = gk
	av = 4681557233593483264
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[68]))) = av
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = au
	dH = Fn10130(m, a+672, a+656)
	b = m.M
	if dH == 0 {
		goto a
	}
	goto b
bG:
	as = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[69]))) = as
	gh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = gh
	gi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = gi
	at = 4681592967721385984
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[70]))) = at
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = as
	dG = Fn10130(m, a+640, a+624)
	b = m.M
	if dG == 0 {
		goto a
	}
	goto b
bH:
	aq = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[71]))) = aq
	gf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = gf
	gg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = gg
	ar = 4681945361198088192
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[72]))) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = aq
	dF = Fn10130(m, a+608, a+592)
	b = m.M
	if dF == 0 {
		goto a
	}
	goto b
bE:
	ao = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[73]))) = ao
	gd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = gd
	ge = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = ge
	ap = 4681464874616750080
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[74]))) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = ao
	dE = Fn10130(m, a+576, a+560)
	b = m.M
	if dE == 0 {
		goto a
	}
	goto b
bx:
	dJ = int32(*(*uint16)(unsafe.Add(b, uint32(c)+4)))
	h = dJ
	goto by
f:
	aM = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[75]))) = aM
	gC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = gC
	gD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = gD
	aN = 4681743051058577408
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[76]))) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = aM
	dS = Fn10130(m, a+864, a+848)
	b = m.M
	if dS == 0 {
		goto a
	}
	goto b
h:
	aK = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[77]))) = aK
	gA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = gA
	gB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = gB
	aL = 4681539091651624960
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[78]))) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = aK
	dR = Fn10130(m, a+896, a+880)
	b = m.M
	if dR != 0 {
		goto b
	}
	if h != 73 {
		goto a
	}
	goto f
j:
	aI = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[79]))) = aI
	gy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = gy
	gz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = gz
	aJ = 4681741401791135744
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[80]))) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = aI
	dQ = Fn10130(m, a+832, a+816)
	b = m.M
	if dQ == 0 {
		goto a
	}
	goto b
i:
	aG = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[81]))) = aG
	gw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = gw
	gx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = gx
	aH = 4681739752523694080
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[82]))) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = aG
	dP = Fn10130(m, a+800, a+784)
	b = m.M
	if dP == 0 {
		goto a
	}
	goto b
q:
	aE = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[83]))) = aE
	gu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = gu
	gv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = gv
	aF = 4681738103256252416
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[84]))) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = aE
	dO = Fn10130(m, a+928, a+912)
	b = m.M
	if dO != 0 {
		goto b
	}
	switch base.I32_rotl(h+-67, int32(31)) {
	case 0:
		goto h
	default:
		goto a
	case 3:
		goto f
	case 6:
		goto i
	case 9:
		goto j
	}
bB:
	aC = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[85]))) = aC
	gs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = gs
	gt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = gt
	aD = 4681988791907385344
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[86]))) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = aC
	dN = Fn10130(m, a+960, a+944)
	b = m.M
	if dN != 0 {
		goto b
	}
	switch base.I32_rotl(h+-67, int32(31)) {
	case 0:
		goto h
	default:
		goto a
	case 3:
		goto f
	case 5:
		goto q
	case 6:
		goto i
	case 9:
		goto j
	}
bA:
	ay = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[87]))) = ay
	gn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = gn
	gp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = gp
	az = 4681658938419052544
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[88]))) = az
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = ay
	dL = Fn10130(m, a+768, a+752)
	b = m.M
	if dL != 0 {
		goto b
	}
	aA = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[89]))) = aA
	gq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = gq
	gr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = gr
	aB = 4681503357523722240
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[90]))) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = aA
	dM = Fn10130(m, a+736, a+720)
	b = m.M
	if dM == 0 {
		goto a
	}
	goto b
bz:
	aw = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[91]))) = aw
	gl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = gl
	gm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = gm
	ax = 4681477519000469504
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[92]))) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = aw
	dK = Fn10130(m, a+704, a+688)
	b = m.M
	if dK == 0 {
		goto a
	}
	goto b
bt:
	dU = int32(*(*uint16)(unsafe.Add(b, uint32(c)+4)))
	q = dU
	goto bu
bv:
	aQ = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[93]))) = aQ
	gG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = gG
	gH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = gH
	aR = 4681544039453949952
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[94]))) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = aQ
	dW = Fn10130(m, a+1024, a+1008)
	b = m.M
	if dW == 0 {
		goto a
	}
	goto b
bw:
	aO = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[95]))) = aO
	gE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = gE
	gF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = gF
	aP = 4681656189639983104
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[96]))) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = aO
	dV = Fn10130(m, a+992, a+976)
	b = m.M
	if dV == 0 {
		goto a
	}
	goto b
bj:
	dY = int32(*(*uint16)(unsafe.Add(b, uint32(c)+4)))
	r = dY
	goto bk
bo:
	bc = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[97]))) = bc
	g2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = g2
	g3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = g3
	bd = 4681495111186513920
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[98]))) = bd
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = bd
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = bc
	d9 = Fn10130(m, a+1248, a+1232)
	b = m.M
	if d9 != 0 {
		goto b
	}
	be = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[99]))) = be
	g4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = g4
	g5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = g5
	bf = 4681498409721397248
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[100]))) = bf
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = bf
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = be
	ea = Fn10130(m, a+1216, a+1200)
	b = m.M
	if ea == 0 {
		goto a
	}
	goto b
bs:
	ba = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[101]))) = ba
	g0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = g0
	g1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = g1
	bb = 4681496760453955584
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[102]))) = bb
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = bb
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = ba
	d8 = Fn10130(m, a+1408, a+1392)
	b = m.M
	if d8 == 0 {
		goto a
	}
	goto b
br:
	a6 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[103]))) = a6
	gW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = gW
	gX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = gX
	a7 = 4681749648128344064
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[104]))) = a7
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = a7
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = a6
	d6 = Fn10130(m, a+1376, a+1360)
	b = m.M
	if d6 != 0 {
		goto b
	}
	a8 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[105]))) = a8
	gY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = gY
	gZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = gZ
	a9 = 4681564380419063808
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[106]))) = a9
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = a9
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = a8
	d7 = Fn10130(m, a+1344, a+1328)
	b = m.M
	if d7 == 0 {
		goto a
	}
	goto b
bq:
	a4 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[107]))) = a4
	gU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = gU
	gV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = gV
	a5 = 4682032222616682496
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[108]))) = a5
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = a5
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = a4
	d5 = Fn10130(m, a+1312, a+1296)
	b = m.M
	if d5 == 0 {
		goto a
	}
	goto b
bp:
	a2 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[109]))) = a2
	gS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = gS
	gT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = gT
	a3 = 4681747998860902400
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[110]))) = a3
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = a3
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = a2
	d4 = Fn10130(m, a+1280, a+1264)
	b = m.M
	if d4 == 0 {
		goto a
	}
	goto b
bn:
	a0 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[111]))) = a0
	gQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = gQ
	gR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = gR
	a1 = 4681666635000446976
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[112]))) = a1
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = a1
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = a0
	d3 = Fn10130(m, a+1184, a+1168)
	b = m.M
	if d3 == 0 {
		goto a
	}
	goto b
bm:
	aY = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[113]))) = aY
	gO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = gO
	gP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = gP
	aZ = 4681533044337672192
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[114]))) = aZ
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = aZ
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = aY
	d2 = Fn10130(m, a+1152, a+1136)
	b = m.M
	if d2 == 0 {
		goto a
	}
	goto b
bl:
	aS = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[115]))) = aS
	gI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = gI
	gJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = gJ
	aT = 4681486864849305600
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[116]))) = aT
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = aT
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = aS
	dZ = Fn10130(m, a+1120, a+1104)
	b = m.M
	if dZ != 0 {
		goto b
	}
	aU = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[117]))) = aU
	gK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = gK
	gL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = gL
	aV = 4681529745802788864
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[118]))) = aV
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = aV
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = aU
	d0 = Fn10130(m, a+1088, a+1072)
	b = m.M
	if d0 != 0 {
		goto b
	}
	aW = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[119]))) = aW
	gM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = gM
	gN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = gN
	aX = 4681517101419069440
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[120]))) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = aW
	d1 = Fn10130(m, a+1056, a+1040)
	b = m.M
	if d1 == 0 {
		goto a
	}
	goto b
bc:
	ec = int32(*(*uint16)(unsafe.Add(b, uint32(c)+4)))
	t = ec
	goto bd
bg:
	bs = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[121]))) = bs
	hi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = hi
	hj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = hj
	bt = 4682073454302724096
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[122]))) = bt
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = bt
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = bs
	ej = Fn10130(m, a+1808, a+1792)
	b = m.M
	if ej != 0 {
		goto b
	}
	bu = 195
	*(*int64)(unsafe.Add(b, uint32(a)+4088)) = bu
	hk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = hk
	hl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = hl
	bv = 4681491262895816704
	*(*int64)(unsafe.Add(b, uint32(a)+4080)) = bv
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = bv
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = bu
	ek = Fn10130(m, a+1776, a+1760)
	b = m.M
	if ek == 0 {
		goto a
	}
	hm = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = hm
	hn = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = hn
	Fn10157(m, a+3376, a+1744, 98312, 2665680)
	b = m.M
	el = m.ExcPending
	if el != 0 {
		goto e
	}
	bw = *(*int64)(unsafe.Add(b, uint32(a)+3384))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = bw
	dj = *(*float64)(unsafe.Add(b, uint32(a)+3376))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = dj
	i = base.I32_wrap_i64(bw)
	if i|128 != 195 {
		goto c
	}
	e = n + base.I32_trunc_sat_f64_u(dj)
	em = *(*int32)(unsafe.Add(b, uint32(e)))
	switch em + -9 {
	case 0:
		goto Y
	case 1:
		goto ah
	default:
		goto c
	case 4:
		goto ae
	case 5:
		goto ab
	}
bi:
	bq = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[123]))) = bq
	hg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = hg
	hh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = hh
	br = 4681502258012094464
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[124]))) = br
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = br
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = bq
	ei = Fn10130(m, a+1840, a+1824)
	b = m.M
	if ei == 0 {
		goto a
	}
	goto b
bh:
	bo = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[125]))) = bo
	he = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = he
	hf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = hf
	bp = 4681883788546932736
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[126]))) = bp
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = bp
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = bo
	eh = Fn10130(m, a+1568, a+1552)
	b = m.M
	if eh == 0 {
		goto a
	}
	goto b
bf:
	bm = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[127]))) = bm
	hc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = hc
	hd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = hd
	bn = 4681767240314388480
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[128]))) = bn
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = bn
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = bm
	eg = Fn10130(m, a+1536, a+1520)
	b = m.M
	if eg == 0 {
		goto a
	}
	goto b
be:
	bk = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[129]))) = bk
	ha = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = ha
	hb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = hb
	bl = 4681573176512086016
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[130]))) = bl
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = bl
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = bk
	ef = Fn10130(m, a+1504, a+1488)
	b = m.M
	if ef == 0 {
		goto a
	}
	goto b
ba:
	eo = int32(*(*uint16)(unsafe.Add(b, uint32(c)+4)))
	v = eo
	goto bb
a3:
	es = int32(*(*uint16)(unsafe.Add(b, uint32(c)+4)))
	w = es
	goto a4
a8:
	bJ = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3976)) = bJ
	hA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = hA
	hB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = hB
	bK = 4681608910639988736
	*(*int64)(unsafe.Add(b, uint32(a)+3968)) = bK
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = bK
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = bJ
	ex = Fn10130(m, a+2064, a+2048)
	b = m.M
	if ex == 0 {
		goto a
	}
	goto b
a5:
	bH = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3992)) = bH
	hy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = hy
	hz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = hz
	bI = 4681468173151633408
	*(*int64)(unsafe.Add(b, uint32(a)+3984)) = bI
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = bI
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = bH
	ew = Fn10130(m, a+2032, a+2016)
	b = m.M
	if ew == 0 {
		goto a
	}
	goto b
a9:
	bF = 195
	*(*int64)(unsafe.Add(b, uint32(a)+4008)) = bF
	hw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = hw
	hx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = hx
	bG = 4681479168267911168
	*(*int64)(unsafe.Add(b, uint32(a)+4000)) = bG
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = bG
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = bF
	ev = Fn10130(m, a+2000, a+1984)
	b = m.M
	if ev == 0 {
		goto a
	}
	goto b
a7:
	bD = 195
	*(*int64)(unsafe.Add(b, uint32(a)+4024)) = bD
	hu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = hu
	hv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = hv
	bE = 4681579773581852672
	*(*int64)(unsafe.Add(b, uint32(a)+4016)) = bE
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = bE
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = bD
	eu = Fn10130(m, a+1968, a+1952)
	b = m.M
	if eu == 0 {
		goto a
	}
	goto b
a6:
	bB = 195
	*(*int64)(unsafe.Add(b, uint32(a)+4040)) = bB
	hs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = hs
	ht = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = ht
	bC = 4681566029686505472
	*(*int64)(unsafe.Add(b, uint32(a)+4032)) = bC
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = bC
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = bB
	et = Fn10130(m, a+1936, a+1920)
	b = m.M
	if et == 0 {
		goto a
	}
	goto b
aZ:
	ez = int32(*(*uint16)(unsafe.Add(b, uint32(c)+4)))
	x = ez
	goto a0
a2:
	bN = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3944)) = bN
	hE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = hE
	hF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = hF
	bO = 4681507205814419456
	*(*int64)(unsafe.Add(b, uint32(a)+3936)) = bO
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = bO
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = bN
	eB = Fn10130(m, a+2128, a+2112)
	b = m.M
	if eB == 0 {
		goto a
	}
	goto b
a1:
	bL = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3960)) = bL
	hC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = hC
	hD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = hD
	bM = 4681793628593455104
	*(*int64)(unsafe.Add(b, uint32(a)+3952)) = bM
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = bM
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = bL
	eA = Fn10130(m, a+2096, a+2080)
	b = m.M
	if eA == 0 {
		goto a
	}
	goto b
aX:
	eE = int32(*(*uint16)(unsafe.Add(b, uint32(c)+4)))
	z = eE
	goto aY
aT:
	eH = int32(*(*uint16)(unsafe.Add(b, uint32(c)+4)))
	A = eH
	goto aU
bM:
	b1 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3832)) = b1
	hS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = hS
	hT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = hT
	b2 = 4681773837384155136
	*(*int64)(unsafe.Add(b, uint32(a)+3824)) = b2
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = b2
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = b1
	eM = Fn10130(m, a+2352, a+2336)
	b = m.M
	if eM == 0 {
		goto a
	}
	goto b
aW:
	bZ = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3848)) = bZ
	hQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = hQ
	hR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = hR
	b0 = 4681453329744658432
	*(*int64)(unsafe.Add(b, uint32(a)+3840)) = b0
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = b0
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = bZ
	eL = Fn10130(m, a+2320, a+2304)
	b = m.M
	if eL == 0 {
		goto a
	}
	goto b
aV:
	switch j + -77 {
	case 0:
		goto bM
	case 1:
		goto a
	case 2:
		goto bN
	default:
	}
	if j != 84 {
		goto a
	}
	bX = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3864)) = bX
	hO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = hO
	hP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = hP
	bY = 4682106439651557376
	*(*int64)(unsafe.Add(b, uint32(a)+3856)) = bY
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = bY
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = bX
	eK = Fn10130(m, a+2288, a+2272)
	b = m.M
	if eK == 0 {
		goto a
	}
	goto b
bN:
	bV = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3880)) = bV
	hM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = hM
	hN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = hN
	bW = 4681506106302791680
	*(*int64)(unsafe.Add(b, uint32(a)+3872)) = bW
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = bW
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = bV
	eJ = Fn10130(m, a+2256, a+2240)
	b = m.M
	if eJ == 0 {
		goto a
	}
	goto b
aN:
	eO = int32(*(*uint16)(unsafe.Add(b, uint32(c)+4)))
	B = eO
	goto aO
aP:
	b9 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3768)) = b9
	h0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = h0
	h1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = h1
	ca = 4681510504349302784
	*(*int64)(unsafe.Add(b, uint32(a)+3760)) = ca
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = ca
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = b9
	eS = Fn10130(m, a+2480, a+2464)
	b = m.M
	if eS == 0 {
		goto a
	}
	goto b
aS:
	b7 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3784)) = b7
	hY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = hY
	hZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = hZ
	b8 = 4682107539163185152
	*(*int64)(unsafe.Add(b, uint32(a)+3776)) = b8
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = b8
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = b7
	eR = Fn10130(m, a+2448, a+2432)
	b = m.M
	if eR == 0 {
		goto a
	}
	goto b
aR:
	b5 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3800)) = b5
	hW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = hW
	hX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = hX
	b6 = 4681756794953924608
	*(*int64)(unsafe.Add(b, uint32(a)+3792)) = b6
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = b6
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = b5
	eQ = Fn10130(m, a+2416, a+2400)
	b = m.M
	if eQ == 0 {
		goto a
	}
	goto b
aQ:
	b3 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3816)) = b3
	hU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = hU
	hV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = hV
	b4 = 4681508855081861120
	*(*int64)(unsafe.Add(b, uint32(a)+3808)) = b4
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = b4
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = b3
	eP = Fn10130(m, a+2384, a+2368)
	b = m.M
	if eP == 0 {
		goto a
	}
	goto b
aK:
	eU = int32(*(*uint16)(unsafe.Add(b, uint32(c)+4)))
	D = eU
	goto aL
aM:
	cd = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3736)) = cd
	h4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = h4
	h5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = h5
	ce = 4682109188430626816
	*(*int64)(unsafe.Add(b, uint32(a)+3728)) = ce
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = ce
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = cd
	eW = Fn10130(m, a+2544, a+2528)
	b = m.M
	if eW == 0 {
		goto a
	}
	goto b
aB:
	eY = int32(*(*uint16)(unsafe.Add(b, uint32(c)+4)))
	F = eY
	goto aC
aJ:
	ct = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3608)) = ct
	il = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = il
	im = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = im
	cu = 4681560532128366592
	*(*int64)(unsafe.Add(b, uint32(a)+3600)) = cu
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = cu
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = ct
	e6 = Fn10130(m, a+2800, a+2784)
	b = m.M
	if e6 == 0 {
		goto a
	}
	goto b
aI:
	cr = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3624)) = cr
	ij = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = ij
	ik = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = ik
	cs = 4681474770221400064
	*(*int64)(unsafe.Add(b, uint32(a)+3616)) = cs
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = cs
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = cr
	e5 = Fn10130(m, a+2768, a+2752)
	b = m.M
	if e5 == 0 {
		goto a
	}
	goto b
aG:
	cn = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3720)) = cn
	ie = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = ie
	ig = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = ig
	co = 4681762292512063488
	*(*int64)(unsafe.Add(b, uint32(a)+3712)) = co
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = co
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = cn
	e3 = Fn10130(m, a+2608, a+2592)
	b = m.M
	if e3 != 0 {
		goto b
	}
	cp = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3640)) = cp
	ih = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = ih
	ii = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = ii
	cq = 4682098193314349056
	*(*int64)(unsafe.Add(b, uint32(a)+3632)) = cq
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = cq
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = cp
	e4 = Fn10130(m, a+2576, a+2560)
	b = m.M
	if e4 == 0 {
		goto a
	}
	goto b
aE:
	cl = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3656)) = cl
	ic = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = ic
	id = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = id
	cm = 4681885987570188288
	*(*int64)(unsafe.Add(b, uint32(a)+3648)) = cm
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = cm
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = cl
	e2 = Fn10130(m, a+2736, a+2720)
	b = m.M
	if e2 == 0 {
		goto a
	}
	goto b
aH:
	cj = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3672)) = cj
	ia = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = ia
	ib = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = ib
	ck = 4682110287942254592
	*(*int64)(unsafe.Add(b, uint32(a)+3664)) = ck
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = ck
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = cj
	e1 = Fn10130(m, a+2704, a+2688)
	b = m.M
	if e1 == 0 {
		goto a
	}
	goto b
aD:
	ch = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3688)) = ch
	h8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = h8
	h9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = h9
	ci = 4681765591046946816
	*(*int64)(unsafe.Add(b, uint32(a)+3680)) = ci
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = ci
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = ch
	e0 = Fn10130(m, a+2672, a+2656)
	b = m.M
	if e0 == 0 {
		goto a
	}
	goto b
aF:
	cf = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3704)) = cf
	h6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = h6
	h7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = h7
	cg = 4681763941779505152
	*(*int64)(unsafe.Add(b, uint32(a)+3696)) = cg
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = cg
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = cf
	eZ = Fn10130(m, a+2640, a+2624)
	b = m.M
	if eZ == 0 {
		goto a
	}
	goto b
az:
	e8 = int32(*(*uint16)(unsafe.Add(b, uint32(c)+4)))
	H = e8
	goto aA
aw:
	fb = int32(*(*uint16)(unsafe.Add(b, uint32(c)+4)))
	I = fb
	goto ax
ay:
	cz = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3560)) = cz
	ir = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+2896)) = ir
	is = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = is
	cA = 4681460476570238976
	*(*int64)(unsafe.Add(b, uint32(a)+3552)) = cA
	*(*int64)(unsafe.Add(b, uint32(a)+2880)) = cA
	*(*int64)(unsafe.Add(b, uint32(a)+2888)) = cz
	fd = Fn10130(m, a+2896, a+2880)
	b = m.M
	if fd == 0 {
		goto a
	}
	goto b
as:
	ff = int32(*(*uint16)(unsafe.Add(b, uint32(c)+4)))
	K = ff
	goto at
av:
	cH = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3480)) = cH
	iz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = iz
	iA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = iA
	cI = 4681778235430666240
	*(*int64)(unsafe.Add(b, uint32(a)+3472)) = cI
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = cI
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = cH
	fj = Fn10130(m, a+3056, a+3040)
	b = m.M
	if fj == 0 {
		goto a
	}
	goto b
au:
	cD = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3544)) = cD
	iv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = iv
	iw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = iw
	cE = 4681597915523710976
	*(*int64)(unsafe.Add(b, uint32(a)+3536)) = cE
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = cE
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = cD
	fh = Fn10130(m, a+2960, a+2944)
	b = m.M
	if fh != 0 {
		goto b
	}
	cF = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3496)) = cF
	ix = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+2928)) = ix
	iy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = iy
	cG = 4681721610581835776
	*(*int64)(unsafe.Add(b, uint32(a)+3488)) = cG
	*(*int64)(unsafe.Add(b, uint32(a)+2912)) = cG
	*(*int64)(unsafe.Add(b, uint32(a)+2920)) = cF
	fi = Fn10130(m, a+2928, a+2912)
	b = m.M
	if fi == 0 {
		goto a
	}
	goto b
ao:
	fl = int32(*(*uint16)(unsafe.Add(b, uint32(c)+4)))
	L = fl
	goto ap
ar:
	cL = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3448)) = cL
	iD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+3120)) = iD
	iE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = iE
	cM = 4681920072430649344
	*(*int64)(unsafe.Add(b, uint32(a)+3440)) = cM
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = cM
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = cL
	fn = Fn10130(m, a+3120, a+3104)
	b = m.M
	if fn == 0 {
		goto a
	}
	goto b
aq:
	cJ = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3464)) = cJ
	iB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+3088)) = iB
	iC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = iC
	cK = 4681602313570222080
	*(*int64)(unsafe.Add(b, uint32(a)+3456)) = cK
	*(*int64)(unsafe.Add(b, uint32(a)+3072)) = cK
	*(*int64)(unsafe.Add(b, uint32(a)+3080)) = cJ
	fm = Fn10130(m, a+3088, a+3072)
	b = m.M
	if fm == 0 {
		goto a
	}
	goto b
am:
	fq = int32(*(*uint16)(unsafe.Add(b, uint32(c)+4)))
	O = fq
	goto an
ak:
	ft = int32(*(*uint16)(unsafe.Add(b, uint32(c)+4)))
	P = ft
	goto al
ai:
	fw = int32(*(*uint16)(unsafe.Add(b, uint32(e)+4)))
	Q = fw
	goto aj
af:
	fz = int32(*(*uint16)(unsafe.Add(b, uint32(e)+4)))
	R = fz
	goto ag
ac:
	fC = int32(*(*uint16)(unsafe.Add(b, uint32(e)+4)))
	S = fC
	goto ad
Z:
	fF = int32(*(*uint16)(unsafe.Add(b, uint32(e)+4)))
	T = fF
	goto aa
X:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(b, uint32(l0))) = 0
	goto d
P:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(b, uint32(l0))) = 0
	goto d
R:
	jn = *(*float64)(unsafe.Add(b, uint32(l5)))
	l = base.F64_convert_i32_u(base.B2i32(df == 7) & base.B2i32(base.I32_trunc_sat_f64_u(jn) == 0))
	goto S
U:
	jk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = jk
	jl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(l0))) = jl
	goto d
}
func Fn3964(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var aW, a, aX, aY, d, h, c, i, aZ, a0, a1, a2, j, a3, a4, a5 int32
	var a6, f, g, a7, e, k, a8, a9, ba, bb, bc, l, n, bd, be, bf int32
	var bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv int32
	var bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL int32
	var bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1 int32
	var b2 int32
	var o, p, b3, q, b4, b5, r, s, b6, b7, b8, b9, ca, cb, cc, cd int64
	var t, ce, cf, cg, ch, ci, cj, u, ck, cl, cm, cn, co, cp, cq, cr int64
	var cs, ct, v, w, cu, cv, cw, cx, x, y, z, cy, cz, cA, A, B int64
	var C, cB, cC, cD, D, E, F, cE, cF, cG, G, H, I, cH, cI, cJ int64
	var J, K, L, cK, cL, cM, N, O, P, cN, cO, cP, Q, R, S, cQ int64
	var cR, cS, T, U, V, cT, cU, cV, W, X, Y, cW, cX, cY, Z, aa int64
	var ab, cZ, c0, c1, ac, ad, ae, c2, c3, c4, af, ag, ah, c5, c6, c7 int64
	var ai, aj, ak, c8, c9, da, al, am, an, db, dc, dd, ao, ap, aq, de int64
	var df, dg, ar, as, at, dh, di, dj, au, av, aw, dk, dl, dm, ax, ay int64
	var az, dn, do, dp, aA, aB, aC, dq, dr, ds, aD, aE, aF, dt, du, dv int64
	var aG, aH, aI, dw, dx, dy, aJ, aK, aL, dz, dA, dB, aM, aN, aO, dC int64
	var dD, dE int64
	var aP, aQ, aR, dF, aS, aT, aU, aV float64
	_ = aZ
	aW = m.G0
	a = aW - 4256
	m.G0 = a
	if 33030144 <= uint32(a+2208) {
		goto e
	}
	aX = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(aX-(a+2208)) < 131073 {
		goto e
	}
	Fn8678(m, a+2208)
	b = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
e:
	o = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = o
	d = Fn10114(m, l1, 1)
	b = m.M
	h = 0
	c = *(*int32)(unsafe.Add(b, _consts[25]))
	i = c + 8624
	aZ = Fn10113(m, i, h)
	b = m.M
	a0 = Fn10113(m, i, h)
	b = m.M
	p = 6
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = p
	aP = base.F64_convert_i32_u(a0)
	*(*float64)(unsafe.Add(b, uint32(l0))) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = p
	b3 = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = b3
	Fn10157(m, a+2192, a+1344, 376, 3247152)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = *(*int32)(unsafe.Add(b, _consts[0]))
	j = d + a2
	a3 = 6
	*(*uint8)(unsafe.Add(b, uint32(j)+16)) = uint8(a3)
	*(*float64)(unsafe.Add(b, uint32(j)+8)) = aP
	Fn10056(m, d)
	b = m.M
	a4 = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if a4 != 7 {
		goto f
	}
	q = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	if 1 < uint64(q+-1) {
		goto k
	}
	aQ = *(*float64)(unsafe.Add(b, uint32(l2)))
	aR = float64(0)
	if base.F64_gt(aQ, aR)|base.F64_lt(aQ, aR) != 1 {
		goto b
	}
f:
	b8 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = b8
	b9 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = b9
	f = a + 2128
	g = a + 1312
	a7 = m.G0
	e = a7 - 48
	m.G0 = e
	k = *(*int32)(unsafe.Add(b, uint32(g)+8))
	if k == 6 {
		goto l
	}
	if k != 33 {
		goto m
	}
	ca = *(*int64)(unsafe.Add(b, uint32(g)+8))
	*(*int64)(unsafe.Add(b, uint32(e)+24)) = ca
	cb = *(*int64)(unsafe.Add(b, uint32(g)))
	*(*int64)(unsafe.Add(b, uint32(e)+16)) = cb
	Fn8721(m, e+32, e+16)
	b = m.M
	cc = *(*int64)(unsafe.Add(b, uint32(e)+40))
	*(*int64)(unsafe.Add(b, uint32(e)+8)) = cc
	cd = *(*int64)(unsafe.Add(b, uint32(e)+32))
	*(*int64)(unsafe.Add(b, uint32(e))) = cd
	Fn8779(m, f, e)
	b = m.M
g:
	m.G0 = e + 48
	t = *(*int64)(unsafe.Add(b, uint32(a)+2136))
	if 1 < uint64(t+-1) {
		goto n
	}
	aS = *(*float64)(unsafe.Add(b, uint32(a)+2128))
	aT = float64(0)
	if base.F64_gt(aS, aT)|base.F64_lt(aS, aT) == 1 {
		goto h
	}
i:
	Fn10017(m, 42, 243928)
	b = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	Fn10017(m, 42, 243984)
	b = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	v = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = v
	w = 4645322278144311296
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = w
	cu = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = cu
	cv = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = cv
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = v
	cw = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = cw
	cx = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = cx
	Fn9136(m, a+2144, a+1136, a+1120, a+1104, 0)
	b = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = Fn10113(m, c+1893, d)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2064)) = base.F64_convert_i32_u(bh)
	x = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = x
	y = 4688707220269957120
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = y
	z = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = z
	cy = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = cy
	cz = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = cz
	cA = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = cA
	Fn9430(m, a+2144, a+1088, a+1072, a+1056)
	b = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = Fn10113(m, c+1894, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2032)) = base.F64_convert_i32_u(bj)
	A = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = A
	B = 4688707907464724480
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = B
	C = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = C
	cB = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = cB
	cC = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = cC
	cD = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = cD
	Fn9430(m, a+2144, a+1040, a+1024, a+1008)
	b = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bl = Fn10113(m, c+1895, d)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2000)) = base.F64_convert_i32_u(bl)
	D = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = D
	E = 4688708457220538368
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = E
	F = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = F
	cE = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = cE
	cF = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = cF
	cG = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = cG
	Fn9430(m, a+2144, a+992, a+976, a+960)
	b = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	bn = Fn10113(m, c+1896, d)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1968)) = base.F64_convert_i32_u(bn)
	G = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = G
	H = 4688707495147864064
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = H
	I = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = I
	cH = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = cH
	cI = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = cI
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = cJ
	Fn9430(m, a+2144, a+944, a+928, a+912)
	b = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	bp = Fn10113(m, c+1897, d)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1936)) = base.F64_convert_i32_u(bp)
	J = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = J
	K = 4688708869537398784
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = K
	L = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = L
	cK = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = cK
	cL = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = cL
	cM = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = cM
	Fn9430(m, a+2144, a+896, a+880, a+864)
	b = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	br = Fn10113(m, c+1898, d)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1904)) = base.F64_convert_i32_u(br)
	N = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = N
	O = 4688709144415305728
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = O
	P = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = P
	cN = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = cN
	cO = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = cO
	cP = *(*int64)(unsafe.Add(b, uint32(a)+1904))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = cP
	Fn9430(m, a+2144, a+848, a+832, a+816)
	b = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	bt = Fn10113(m, c+1899, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1872)) = base.F64_convert_i32_u(bt)
	Q = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = Q
	R = 4688709556732166144
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = R
	S = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = S
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = cQ
	cR = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = cR
	cS = *(*int64)(unsafe.Add(b, uint32(a)+1872))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = cS
	Fn9430(m, a+2144, a+800, a+784, a+768)
	b = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	bv = Fn10113(m, c+1900, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1840)) = base.F64_convert_i32_u(bv)
	T = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = T
	U = 4688710106487980032
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = U
	V = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = V
	cT = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = cT
	cU = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = cU
	cV = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = cV
	Fn9430(m, a+2144, a+752, a+736, a+720)
	b = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	bx = Fn10113(m, c+1901, d)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1808)) = base.F64_convert_i32_u(bx)
	W = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = W
	X = 4688710518804840448
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = X
	Y = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = Y
	cW = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = cW
	cX = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = cX
	cY = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = cY
	Fn9430(m, a+2144, a+704, a+688, a+672)
	b = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	bz = Fn10113(m, c+1902, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1776)) = base.F64_convert_i32_u(bz)
	Z = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = Z
	aa = 4688711893194375168
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = aa
	ab = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = ab
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = cZ
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = c0
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+1776))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = c1
	Fn9430(m, a+2144, a+656, a+640, a+624)
	b = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	bB = Fn10113(m, c+1903, d)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1744)) = base.F64_convert_i32_u(bB)
	ac = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = ac
	ad = 4688712442950189056
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = ad
	ae = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = ae
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = c2
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = c3
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+1744))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = c4
	Fn9430(m, a+2144, a+608, a+592, a+576)
	b = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	bD = Fn10113(m, c+1904, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1712)) = base.F64_convert_i32_u(bD)
	af = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = af
	ag = 4688711343438561280
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = ag
	ah = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = ah
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = c5
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = c6
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+1712))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = c7
	Fn9430(m, a+2144, a+560, a+544, a+528)
	b = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	bF = Fn10113(m, c+1905, d)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1680)) = base.F64_convert_i32_u(bF)
	ai = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = ai
	aj = 4688712855267049472
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = aj
	ak = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = ak
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = c8
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = c9
	da = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = da
	Fn9430(m, a+2144, a+512, a+496, a+480)
	b = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	bH = Fn10113(m, c+1906, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1648)) = base.F64_convert_i32_u(bH)
	al = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = al
	am = 4688713267583909888
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = am
	an = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = an
	db = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = db
	dc = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = dc
	dd = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = dd
	Fn9430(m, a+2144, a+464, a+448, a+432)
	b = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bJ = Fn10113(m, c+1907, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1616)) = base.F64_convert_i32_u(bJ)
	ao = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = ao
	ap = 4688602216909504512
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = ap
	aq = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = aq
	de = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = de
	df = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = df
	dg = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = dg
	Fn9430(m, a+2144, a+416, a+400, a+384)
	b = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	bL = Fn10113(m, c+1908, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1584)) = base.F64_convert_i32_u(bL)
	ar = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = ar
	as = 4688713817339723776
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = as
	at = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = at
	dh = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = dh
	di = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = di
	dj = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = dj
	Fn9430(m, a+2144, a+368, a+352, a+336)
	b = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	bN = Fn10113(m, c+1909, d)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1552)) = base.F64_convert_i32_u(bN)
	au = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = au
	av = 4688714367095537664
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = av
	aw = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = aw
	dk = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = dk
	dl = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = dl
	dm = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = dm
	Fn9430(m, a+2144, a+320, a+304, a+288)
	b = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	bP = Fn10113(m, c+1910, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1520)) = base.F64_convert_i32_u(bP)
	ax = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = ax
	ay = 4688716153801932800
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = ay
	az = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = az
	dn = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = dn
	do = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = do
	dp = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = dp
	Fn9430(m, a+2144, a+272, a+256, a+240)
	b = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	bR = Fn10113(m, c+1911, 0)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1488)) = base.F64_convert_i32_u(bR)
	aA = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = aA
	aB = 4688711068560654336
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = aB
	aC = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = aC
	dq = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = dq
	dr = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = dr
	ds = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = ds
	Fn9430(m, a+2144, a+224, a+208, a+192)
	b = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	bT = Fn10113(m, c+1912, d)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1456)) = base.F64_convert_i32_u(bT)
	aD = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = aD
	aE = 4688513293906608128
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = aE
	aF = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = aF
	dt = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = dt
	du = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = du
	dv = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = dv
	Fn9430(m, a+2144, a+176, a+160, a+144)
	b = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	bV = Fn10113(m, c+1913, d)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1424)) = base.F64_convert_i32_u(bV)
	aG = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = aG
	aH = 4688295865482215424
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = aH
	aI = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = aI
	dw = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = dw
	dx = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = dx
	dy = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = dy
	Fn9430(m, a+2144, a+128, a+112, a+96)
	b = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	bX = Fn10113(m, c+1914, d)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1392)) = base.F64_convert_i32_u(bX)
	aJ = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = aJ
	aK = 4688296415238029312
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = aK
	aL = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = aL
	dz = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = dz
	dA = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = dA
	dB = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = dB
	Fn9430(m, a+2144, a+80, a+64, a+48)
	b = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	bZ = Fn10113(m, c+1915, d)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1360)) = base.F64_convert_i32_u(bZ)
	aM = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = aM
	aN = 4687699105546240000
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = aN
	aO = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = aM
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = aO
	dC = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = dC
	dD = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = dD
	dE = *(*int64)(unsafe.Add(b, uint32(a)+1360))
	*(*int64)(unsafe.Add(b, uint32(a))) = dE
	Fn9430(m, a+2144, a+32, a+16, a)
	b = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	m.G0 = a + 4256
	return
b:
	r = 7
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = r
	s = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = s
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = b6
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = b7
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = r
	Fn9306(m, a+2144, a+1168, a+1152)
	b = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto j
k:
	if q == 0 {
		goto b
	}
	b4 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = b4
	b5 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = b5
	a5 = Fn10003(m, a+1328)
	b = m.M
	if a5 != 0 {
		goto f
	}
	goto b
l:
	*(*int64)(unsafe.Add(b, uint32(f)+8)) = 2
	a8 = *(*int32)(unsafe.Add(b, _consts[0]))
	dF = *(*float64)(unsafe.Add(b, uint32(g)))
	a9 = *(*int32)(unsafe.Add(b, uint32(a8+base.I32_trunc_sat_f64_u(dF))))
	ba = int32(*(*uint8)(unsafe.Add(b, uint32(a9)+uint32(_consts[131]))))
	*(*float64)(unsafe.Add(b, uint32(f))) = base.F64_convert_i32_u(int32(uint32(ba)>>4) & 1)
	goto g
m:
	*(*int64)(unsafe.Add(b, uint32(f)+8)) = 2
	*(*int64)(unsafe.Add(b, uint32(f))) = 0
	goto g
h:
	cg = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = cg
	ch = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = ch
	Fn10157(m, a+2176, a+1280, 376, 3247224)
	b = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	ci = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = ci
	cj = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = cj
	l = a + 2112
	*(*int64)(unsafe.Add(b, uint32(l)+8)) = 2
	n = *(*int32)(unsafe.Add(b, uint32(a+1264)+8))
	*(*float64)(unsafe.Add(b, uint32(l))) = base.F64_convert_i32_u(base.B2i32(5 < n) & base.B2i32(n&-129 != 67))
	u = *(*int64)(unsafe.Add(b, uint32(a)+2120))
	if 1 < uint64(u+-1) {
		goto o
	}
	aU = *(*float64)(unsafe.Add(b, uint32(a)+2112))
	aV = float64(0)
	if base.F64_gt(aU, aV)|base.F64_lt(aU, aV) == 1 {
		goto d
	}
	goto c
n:
	if t == 0 {
		goto i
	}
	ce = *(*int64)(unsafe.Add(b, uint32(a)+2136))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = ce
	cf = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = cf
	bb = Fn10003(m, a+1296)
	b = m.M
	if bb == 0 {
		goto i
	}
	goto h
d:
	cm = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = cm
	cn = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = cn
	co = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = co
	cp = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = cp
	Fn9306(m, a+2144, a+1232, a+1216)
	b = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	cq = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = cq
	cr = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = cr
	cs = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = cs
	ct = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = ct
	Fn9306(m, a+2144, a+1200, a+1184)
	b = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto j
o:
	if u == 0 {
		goto c
	}
	ck = *(*int64)(unsafe.Add(b, uint32(a)+2120))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = ck
	cl = *(*int64)(unsafe.Add(b, uint32(a)+2112))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = cl
	bd = Fn10003(m, a+1248)
	b = m.M
	if bd == 0 {
		goto c
	}
	goto d
	goto d
}
func Fn4406(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c0, b, c1, c2, c3, d, i, c4, S, c5, c6, c7, T, c8, c9, da int32
	var aN, ad, f, aO, db, dc, dd, de, ae, df, dg, dh, aP, di, H, dj int32
	var dk, dl, aQ, B, af, dm, aR, U, dn, V, do, dp, dq, dr, ds, aS int32
	var ag, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH int32
	var dI, n, dJ, dK, dL, dM, dN, dO, aT, o, aU, ah, dP, dQ, dR, dS int32
	var dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, aV, p, aW, ai, d3, d4 int32
	var d5, d6, d7, d8, d9, ea, eb, aX, aY, ec, aZ, a0, a1, a2, aj, ed int32
	var ee, I, ak, a3, a4, a5, a6, j, ef, eg, a7, eh, ei, a8, q, ej int32
	var ek, a9, el, em, en, eo, J, ep, ba, r, bb, al, eq, er, es, et int32
	var eu, ev, ew, ex, ey, ez, bc, C, bd, eA, eB, eC, be, s, bf, am int32
	var eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN int32
	var c, bg, eO, eP, bh, bi, D, bj, eQ, eR, W, eS, eT, eU, eV, eW int64
	var eX, eY, eZ, e0, e1, e2, e3, bk, bl, bm, E, bn, bo, X, e4, e5 int64
	var e6, e7, e8, e9, bp, bq, fa, fb, fc, fd, t, fe, an, br, ff, fg int64
	var ao, fh, fi, ap, u, bs, bt, fj, fk, v, fl, fm, fn, aq, fo, fp int64
	var fq, fr, K, L, bu, Y, bv, bw, Z, fs, ft, fu, fv, ar, fw, fx int64
	var bx, by, fy, aa, fz, fA, fB, fC, fD, bz, bA, fE, fF, fG, fH, w int64
	var fI, as, bB, fJ, fK, at, bC, fL, fM, bD, bE, bF, fN, fO, fP, fQ int64
	var fR, fS, au, fT, fU, fV, fW, bG, fX, fY, fZ, f0, bH, bI, bJ, f1 int64
	var av, bK, bL, bM, f2, aw, bN, bO, bP, bQ, f3, ax, bR, bS, bT, bU int64
	var f4, ay, f5, f6, f7, f8, f9, ga, gb, gc, bV, bW, bX, gd, az, bY int64
	var bZ, b0, ge, aA, b1, b2, b3, b4, gf, aB, b5, b6, b7, b8, gg, aC int64
	var gh, gi, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt, gu, gv, gw, gx int64
	var gy, gz, gA, b9, gB, gC, gD, aD, gE, gF, gG, gH, gI, gJ, gK, x int64
	var gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX, gY, gZ, g0 int64
	var ca, cb, g1, cc, g2, g3, g4, g5, g6, cd, ce, g7, g8, aE, cf, g9 int64
	var ha, hb, k, hc, hd, he, hf, hg, hh, hi, hj, y, hk, hl, hm, hn int64
	var ho, hp, hq, hr, hs, ht, hu, hv, hw, hx, hy, hz, hA, hB, cg, ch int64
	var hC, ci, hD, hE, hF, hG, hH, aF, hI, hJ, hK, cj, ck, cl, hL, hM int64
	var cm, cn, co, hN, hO, hP, hQ, hR, hS, hT, hU, cp, cq, hV, hW, hX int64
	var hY, hZ, cr, h0, h1, h2, h3, h4, h5, h6, h7, h8, h9, ia, ib, ic int64
	var id, ie, cs, z, ig, ih, ii, ij, ik, il, im, in, io, ip, iq, ir int64
	var is, it, iu, iv, iw, ix, ct, cu, iy, cv, iz, iA, iB, iC, iD, iE int64
	var iF, cw, cx, iG, iH, cy, cz, cA, F, cB, iI, iJ, iK, iL, iM, iN int64
	var iO, iP, cC, iQ, iR, iS, iT, iU, iV, iW, iX, iY, A, iZ, i0, i1 int64
	var i2, i3, i4, i5, i6, i7, i8, i9, ja, jb, jc, jd, je, jf, jg, cD int64
	var cE, jh, cF, ji, jj, jk, jl, jm, jn, jo, cG, cH, jp, jq, jr, js int64
	var jt, ju, jv, jw, jx, jy, jz int64
	var cI, cJ, jA, jB, jC, jD, jE, N, jF, cK, jG, aG, aH, jH, cL, cM float64
	var ab, jI, aI, g, jJ, h, cN, jK, jL, jM, jN, jO, cO, cP, jP, cQ float64
	var jQ, aJ, aK, cR, ac, cS, cT, O, P, Q, R, jR, e, jS, jT, aL float64
	var jU, jV, cU, jW, jX, G, l, jY, jZ, j0, j1, cV, cW, cX, j2, cY float64
	var aM, cZ, j3, j4, j5, j6, j7, j8, j9, ka, kb float64
	_, _, _ = do, dJ, ep
	c0 = m.G0
	b = c0 - 5136
	m.G0 = b
	if 33030144 <= uint32(b+3056) {
		goto C
	}
	c1 = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(c1-(b+3056)) < 131073 {
		goto C
	}
	Fn8678(m, b+3056)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
C:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = c
	bg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(bg+-1) {
		goto an
	}
	cI = *(*float64)(unsafe.Add(a, uint32(l2)))
	cJ = float64(0)
	if base.F64_gt(cI, cJ)|base.F64_lt(cI, cJ) == 1 {
		goto D
	}
E:
	Fn10017(m, 42, 896472)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
D:
	bh = 4680770533023809536
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = bh
	bi = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = bi
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = D
	bj = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = D
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	i = d + l1
	c4 = *(*int32)(unsafe.Add(a, uint32(i)))
	S = d + c4
	eQ = int64(*(*uint8)(unsafe.Add(a, uint32(S)+1536)))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = eQ
	jA = *(*float64)(unsafe.Add(a, uint32(S)+1528))
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = jA
	eR = int64(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[132]))))
	jB = *(*float64)(unsafe.Add(a, uint32(S)+uint32(_consts[133])))
	*(*float64)(unsafe.Add(a, uint32(b)+2992)) = jB
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = eR
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = D
	Fn9121(m, b+2976, b+2048, b+2032, b+2016)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	W = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = W
	eS = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	eV = *(*int64)(unsafe.Add(a, uint32(l3)))
	eW = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = eX
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = eV
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = eU
	eY = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = eZ
	Fn9933(m, b+5120, b+2000, b+1984, b+1968, b+1952, b+1936)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	e0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = e1
	c7 = *(*int32)(unsafe.Add(a, uint32(i)))
	T = d + c7
	e2 = int64(*(*uint8)(unsafe.Add(a, uint32(T)+1536)))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = e2
	jC = *(*float64)(unsafe.Add(a, uint32(T)+1528))
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = jC
	e3 = int64(*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[134]))))
	jD = *(*float64)(unsafe.Add(a, uint32(T)+uint32(_consts[135])))
	*(*float64)(unsafe.Add(a, uint32(b)+2992)) = jD
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = e3
	bk = 4680770533023809536
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = bk
	bl = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = bl
	bm = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = bm
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = E
	Fn9121(m, b+5120, b+1920, b+1904, b+1888)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = bo
	X = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = X
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = e9
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = bn
	Fn9933(m, b+5120, b+1872, b+1856, b+1840, b+1824, b+1808)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	bp = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = bp
	jE = *(*float64)(unsafe.Add(a, uint32(l4)))
	bq = int64(*(*uint32)(unsafe.Add(a, uint32(l4)+8)))
	if bq == 72 {
		goto ao
	}
	fa = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = fb
	Fn9115(m, b+3040, b+1792)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	fc = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = fd
	Fn10116(m, b+1776)
	a = m.M
ao:
	N = base.F64_convert_i32_u(l1)
	aN = base.I32_trunc_sat_f64_u(jE)
	ad = d + aN
	f = 0
F:
	if bq != 72 {
		goto ap
	}
	aO = *(*int32)(unsafe.Add(a, uint32(ad)))
	if aO <= f {
		goto g
	}
	if uint32(aO) <= uint32(f) {
		goto b
	}
	db = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	if uint32(db) <= uint32(f) {
		goto b
	}
	dc = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	t = *(*int64)(unsafe.Add(a, uint32(d+dc+f<<3)))
	if t == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(t) {
		goto aq
	}
	ao = 1
	aG = base.F64_reinterpret_i64(t)
G:
	v = ao
	ab = aG
	H = f + 1
h:
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = v
	fl = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = fl
	if v == 0 {
		goto H
	}
	if v != 7 {
		goto ar
	}
	jI = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	if base.I32_trunc_sat_f64_u(jI) == 0 {
		goto H
	}
ar:
	fm = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = fn
	Fn10157(m, b+5120, b+1696, 430584, 6123840)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = aq
	aI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = aI
	fo = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = fp
	Fn10157(m, b+5120, b+1680, 183536, 6123912)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	fq = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = fr
	K = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	g = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	Fn10157(m, b+2992, b+1664, 593160, 6123984)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	L = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = L
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = N
	aQ = *(*int32)(unsafe.Add(a, uint32(i)))
	B = d + aQ
	bu = int64(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[138]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = bu
	jJ = *(*float64)(unsafe.Add(a, uint32(B)+uint32(_consts[139])))
	*(*float64)(unsafe.Add(a, uint32(b)+2896)) = jJ
	*(*float64)(unsafe.Add(a, uint32(b)+2880)) = N
	af = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = L
	h = *(*float64)(unsafe.Add(a, uint32(i)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2864)) = N
	cN = base.F64_convert_i32_u(aQ)
	*(*float64)(unsafe.Add(a, uint32(b)+2848)) = cN
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = h
	Y = base.I64_extend_i32_u(af)
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = Y
	bv = int64(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[140]))))
	jK = *(*float64)(unsafe.Add(a, uint32(B)+uint32(_consts[141])))
	*(*float64)(unsafe.Add(a, uint32(b)+2832)) = jK
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = L
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = cN
	jL = *(*float64)(unsafe.Add(a, uint32(B)+uint32(_consts[142])))
	bw = int64(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[143]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = bw
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = jL
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = bu
	fs = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = fs
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = Y
	ft = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = ft
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = bv
	fu = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = fu
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = bw
	fv = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = fv
	Fn9933(m, b+2784, b+1648, b+1632, b+1616, b+1600, b+1584)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	if ar == 0 {
		goto I
	}
	if ar != 7 {
		goto as
	}
	jM = *(*float64)(unsafe.Add(a, uint32(b)+2784))
	if base.I32_trunc_sat_f64_u(jM) == 0 {
		goto I
	}
as:
	fw = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = fx
	aR = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*float64)(unsafe.Add(a, uint32(b)+2736)) = base.F64_convert_i32_u(aR)
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = K
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = g
	U = d + aR
	jN = *(*float64)(unsafe.Add(a, uint32(U)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+2720)) = jN
	bx = int64(*(*uint8)(unsafe.Add(a, uint32(U)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = bx
	jO = *(*float64)(unsafe.Add(a, uint32(U)+uint32(_consts[133])))
	*(*float64)(unsafe.Add(a, uint32(b)+2704)) = jO
	by = int64(*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[132]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = bx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = fy
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = aa
	fz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = by
	fB = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = fB
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = fA
	Fn9876(m, b+2688, b+1568, b+1552, b+1536, b+1520)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	V = base.I32_wrap_i64(aq)
	do = base.B2i32(V != 72)
	if V != 72 {
		goto at
	}
	dp = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(aI))))
	cP = base.F64_convert_i32_u(dp)
au:
	if base.F64_gt(cP, float64(0)) != 0 {
		goto J
	}
c:
	ac = float64(896056)
av:
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = 195
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = ac
	if base.I32_wrap_i64(ar) != 6 {
		goto aw
	}
	fV = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = fW
	Fn8778(m, b+2352, b+1280)
	a = m.M
	bG = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	if 1 < uint64(bG+-1) {
		goto ax
	}
	cS = *(*float64)(unsafe.Add(a, uint32(b)+2352))
	cT = float64(0)
	if base.F64_gt(cS, cT)|base.F64_lt(cS, cT) == 1 {
		goto K
	}
L:
	gn = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = gz
	Fn9924(m, b+5120, b+1184, b+1168, b+1152, b+1136, b+1120, b+1104)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
M:
	jR = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	gA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = gA
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = jR
	b9 = aq
	e = float64(0)
ay:
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = e
	n = base.I32_wrap_i64(b9)
	dJ = base.B2i32(n != 72)
	if n != 72 {
		goto az
	}
	jS = *(*float64)(unsafe.Add(a, uint32(b)+2928))
	dK = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(jS))))
	aD = 1
	aL = base.F64_convert_i32_u(dK)
aA:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = aD
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = aL
	gE = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	if gE != 1 {
		goto N
	}
	if aD != 1 {
		goto N
	}
	jU = *(*float64)(unsafe.Add(a, uint32(b)+2976))
	if base.F64_lt(jU, aL) == 0 {
		f = H
		goto F
	}
aB:
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = gK
	Fn10157(m, b+2896, b+1040, 130624, 6124200)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2880)) = e
	if n != 72 {
		goto aC
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto O
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto O
	}
	o = base.I32_trunc_sat_f64_u(e)
aD:
	if 2147483646 < uint32(o) {
		goto P
	}
	if base.F64_ne(e, base.F64_convert_i32_u(o)) != 0 {
		goto P
	}
	jV = *(*float64)(unsafe.Add(a, uint32(b)+2928))
	aU = base.I32_trunc_sat_f64_u(jV)
	ah = d + aU
	dP = *(*int32)(unsafe.Add(a, uint32(ah)))
	if uint32(dP) <= uint32(o) {
		goto i
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	if uint32(dQ) <= uint32(o) {
		goto i
	}
	dR = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	x = *(*int64)(unsafe.Add(a, uint32(d+dR+o<<3)))
	if x == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(x) {
		goto aE
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = x
j:
	cb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = cb
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = g1
	if base.I32_wrap_i64(cb) != 0 {
		goto aF
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = base.F64_convert_i32_u(aU)
	cc = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cc
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = g2
	Fn9424(m, b+2848, b+928, o)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
aF:
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = g4
k:
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = g6
	Fn10157(m, b+5120, b+912, 111688, 6124272)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	cd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = ce
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = g8
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cd
	Fn9900(m, b+2944, b+896, b+880)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	aE = 0
	cU = float64(0)
	cf = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	if cf == aE {
		k = aE
		G = cU
		goto Q
	}
	if cf != 7 {
		goto aG
	}
	jW = *(*float64)(unsafe.Add(a, uint32(b)+2944))
	if base.I32_trunc_sat_f64_u(jW) == 0 {
		k = aE
		G = cU
		goto Q
	}
aG:
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ha
	Fn10157(m, b+5120, b+864, 896072, 6124344)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	hb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	jX = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	k = hb
	G = jX
Q:
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+2832)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = 1
	l = base.F64_add(e, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+2896)) = l
	if n != 72 {
		goto aH
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = 1
	jY = *(*float64)(unsafe.Add(a, uint32(b)+2928))
	dZ = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(jY))))
	*(*float64)(unsafe.Add(a, uint32(b)+2880)) = base.F64_convert_i32_u(dZ)
aI:
	he = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	if he != 1 {
		goto R
	}
	hf = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	if hf != 1 {
		goto R
	}
	jZ = *(*float64)(unsafe.Add(a, uint32(b)+2896))
	j0 = *(*float64)(unsafe.Add(a, uint32(b)+2880))
	if base.F64_lt(jZ, j0) != 0 {
		goto S
	}
d:
	cX = float64(896056)
aJ:
	cj = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = cj
	ck = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = ck
	*(*float64)(unsafe.Add(a, uint32(b)+2864)) = cX
	*(*float64)(unsafe.Add(a, uint32(b)+2896)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = cj
	aX = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*float64)(unsafe.Add(a, uint32(b)+2880)) = base.F64_convert_i32_u(aX)
	aY = d + aX
	cl = int64(*(*uint8)(unsafe.Add(a, uint32(aY)+1120)))
	hL = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	j2 = *(*float64)(unsafe.Add(a, uint32(aY)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+2864)) = j2
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = hL
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cl
	hM = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = hM
	Fn10157(m, b+5120, b+656, 487464, 6124488)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = cm
	if base.B2i32(k == 0) == 0 {
		goto aK
	}
	aM = float64(1)
T:
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = aM
	ak = Fn10106(m, 0, 2)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = base.F64_convert_i32_u(a3)
	cp = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = cp
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = N
	a4 = d + a3
	cZ = *(*float64)(unsafe.Add(a, uint32(a4)+uint32(_consts[144])))
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = cZ
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+uint32(_consts[145]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = base.I64_extend_i32_u(a5) & 255
	a6 = 3
	Fn9120(m, b+2752, a6)
	a = m.M
	j3 = *(*float64)(unsafe.Add(a, uint32(b)+2752))
	j = d + base.I32_trunc_sat_f64_u(j3)
	*(*uint8)(unsafe.Add(a, uint32(j)+17)) = uint8(a5)
	ef = 195
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(ef)
	eg = 7
	*(*uint8)(unsafe.Add(a, uint32(j)+18)) = uint8(eg)
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 4688354277037441024
	*(*float64)(unsafe.Add(a, uint32(j)+32)) = cZ
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = 0
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(a6)
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[146])))
	if a7 != 0 {
		goto aL
	}
	eh = Fn10115(m, 896120)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = base.F64_convert_i32_u(eh)
	cq = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cq
	hV = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = hX
	Fn9394(m, b+5120, b+576, 2614200, b+560)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
aM:
	hY = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = hZ
	Fn10112(m, ak, 0, b+544)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+ak))) = 1
	a8 = 3
	Fn9120(m, b+2736, a8)
	a = m.M
	j4 = *(*float64)(unsafe.Add(a, uint32(b)+2736))
	q = d + base.I32_trunc_sat_f64_u(j4)
	ej = 195
	*(*uint8)(unsafe.Add(a, uint32(q)+16)) = uint8(ej)
	ek = 18439
	*(*uint16)(unsafe.Add(a, uint32(q)+17)) = uint16(ek)
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = 4695944549401362432
	*(*int64)(unsafe.Add(a, uint32(q)+32)) = 0
	*(*float64)(unsafe.Add(a, uint32(q)+40)) = base.F64_convert_i32_u(ak)
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(a8)
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[147])))
	if a9 != 0 {
		goto aN
	}
	el = Fn10115(m, 896160)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = base.F64_convert_i32_u(el)
	cr = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cr
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = h2
	Fn9394(m, b+5120, b+528, 2614272, b+512)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
aO:
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ia
	Fn9876(m, b+5120, b+496, b+480, b+464, b+448)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	ib = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ic
	Fn10157(m, b+5120, b+432, 130624, 6124560)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	id = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = ie
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2880)) = e
	cs = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	J = base.I32_wrap_i64(cs)
	ep = base.B2i32(J != 72)
	if J != 72 {
		goto aP
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto U
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto U
	}
	r = base.I32_trunc_sat_f64_u(e)
aQ:
	if 2147483646 < uint32(r) {
		goto V
	}
	if base.F64_ne(e, base.F64_convert_i32_u(r)) != 0 {
		goto V
	}
	j5 = *(*float64)(unsafe.Add(a, uint32(b)+2928))
	bb = base.I32_trunc_sat_f64_u(j5)
	al = d + bb
	eq = *(*int32)(unsafe.Add(a, uint32(al)))
	if uint32(eq) <= uint32(r) {
		goto l
	}
	er = *(*int32)(unsafe.Add(a, uint32(al)+8))
	if uint32(er) <= uint32(r) {
		goto l
	}
	es = *(*int32)(unsafe.Add(a, uint32(al)+4))
	z = *(*int64)(unsafe.Add(a, uint32(d+es+r<<3)))
	if z == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(z) {
		goto aR
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = z
m:
	cu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = cu
	iy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = iy
	if base.I32_wrap_i64(cu) != 0 {
		goto aS
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = base.F64_convert_i32_u(bb)
	cv = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cv
	iz = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = iz
	Fn9424(m, b+5120, b+320, r)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	iA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = iB
aS:
	iC = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = iD
n:
	iE = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = iF
	Fn10157(m, b+5120, b+304, 111688, 6124632)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = cx
	iG = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = iH
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cw
	Fn9900(m, b+2624, b+288, b+272)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	if cy == 0 {
		goto aT
	}
	if cy != 7 {
		goto W
	}
	j6 = *(*float64)(unsafe.Add(a, uint32(b)+2624))
	if base.I32_trunc_sat_f64_u(j6) != 0 {
		goto W
	}
aT:
	cz = 4680770533023809536
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = cz
	cA = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = cA
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = F
	cB = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = F
	Fn9121(m, b+5120, b+256, b+240, b+224)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	iI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = iL
	bc = 2
	Fn9120(m, b+5120, bc)
	a = m.M
	iM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = iN
	j7 = *(*float64)(unsafe.Add(a, uint32(b)+2864))
	C = d + base.I32_trunc_sat_f64_u(j7)
	j8 = *(*float64)(unsafe.Add(a, uint32(b)+2896))
	*(*float64)(unsafe.Add(a, uint32(C)+24)) = j8
	iO = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*uint8)(unsafe.Add(a, uint32(C)+16)) = uint8(iO)
	j9 = *(*float64)(unsafe.Add(a, uint32(b)+2880))
	*(*float64)(unsafe.Add(a, uint32(C)+32)) = j9
	iP = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*uint8)(unsafe.Add(a, uint32(C)+17)) = uint8(iP)
	*(*uint16)(unsafe.Add(a, uint32(C))) = uint16(bc)
	bd = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[148])))
	if bd != 0 {
		goto aU
	}
	eA = Fn10115(m, 896200)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2096)) = base.F64_convert_i32_u(eA)
	cC = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cC
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = iS
	Fn9394(m, b+5120, b+208, 2614344, b+192)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
aV:
	iT = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = iW
	Fn10157(m, b+5120, b+176, 130624, 6124704)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	iX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = iY
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2880)) = e
	if J != 72 {
		goto aW
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto X
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto X
	}
	s = base.I32_trunc_sat_f64_u(e)
aX:
	if 2147483646 < uint32(s) {
		goto Y
	}
	if base.F64_ne(e, base.F64_convert_i32_u(s)) != 0 {
		goto Y
	}
	ka = *(*float64)(unsafe.Add(a, uint32(b)+2928))
	bf = base.I32_trunc_sat_f64_u(ka)
	am = d + bf
	eD = *(*int32)(unsafe.Add(a, uint32(am)))
	if uint32(eD) <= uint32(s) {
		goto o
	}
	eE = *(*int32)(unsafe.Add(a, uint32(am)+8))
	if uint32(eE) <= uint32(s) {
		goto o
	}
	eF = *(*int32)(unsafe.Add(a, uint32(am)+4))
	A = *(*int64)(unsafe.Add(a, uint32(d+eF+s<<3)))
	if A == 0 {
		goto o
	}
	if 18444492273895866367 < uint64(A) {
		goto aY
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = A
p:
	cE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = cE
	jh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = jh
	if base.I32_wrap_i64(cE) != 0 {
		goto aZ
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = base.F64_convert_i32_u(bf)
	cF = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cF
	ji = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ji
	Fn9424(m, b+5120, b+64, s)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	jj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = jk
aZ:
	jl = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = jl
	jm = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = jm
q:
	jn = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = jo
	Fn10157(m, b+5120, b+48, 111688, 6124776)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	cG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = cH
	jp = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = jp
	jq = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = jq
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cG
	jr = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b))) = jr
	js = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = js
	Fn9901(m, b+5120, b+32, b+16, b)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
W:
	jt = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = ju
	b9 = cs
	e = l
	goto ay
an:
	if bg == 0 {
		goto E
	}
	eO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = eP
	c3 = Fn10003(m, b+2064)
	a = m.M
	if c3 == 0 {
		goto E
	}
	goto D
g:
	jv = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	if jv != 0 {
		goto a0
	}
	kb = *(*float64)(unsafe.Add(a, uint32(b)+3040))
	if base.I32_trunc_sat_f64_u(kb) == 0 {
		goto a1
	}
a0:
	Fn10117(m)
	a = m.M
	jw = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = jx
	Fn9116(m, b+5120, b+1728)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
a1:
	jy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jy
	jz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = jz
	m.G0 = b + 5136
	return
ap:
	fh = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = fi
	Fn9207(m, b+5120, b+1760)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	aH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	jH = *(*float64)(unsafe.Add(a, uint32(b)+3040))
	ae = d + base.I32_trunc_sat_f64_u(jH)
	df = *(*int32)(unsafe.Add(a, uint32(ae)))
	if uint32(df) < 3 {
		goto r
	}
	dg = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if uint32(dg) <= 2 {
		goto r
	}
	dh = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	u = *(*int64)(unsafe.Add(a, uint32(d+dh)+16))
	if u == 0 {
		goto r
	}
	if 18444492273895866367 < uint64(u) {
		goto a2
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = u
s:
	bt = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	if 1 < uint64(bt+-1) {
		goto a3
	}
	cL = *(*float64)(unsafe.Add(a, uint32(b)+2448))
	cM = float64(0)
	if base.F64_gt(cL, cM)|base.F64_lt(cL, cM) != 1 {
		v = ap
		ab = aH
		H = f
		goto h
	}
	goto g
b:
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = base.F64_convert_i32_u(aN)
	br = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = br
	ff = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = ff
	Fn9424(m, b+5120, b+1712, f)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	fg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	jG = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	ao = fg
	aG = jG
	goto G
aq:
	if t&4398046511104 == 0 {
		goto a4
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
	fe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	jF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	an = fe
	cK = jF
a5:
	if base.I32_wrap_i64(an) != 0 {
		ao = an
		aG = cK
		goto G
	}
	goto b
a4:
	an = int64(uint64(t)>>43) & 255
	cK = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto a5
r:
	bs = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = bs
	goto s
a2:
	if u&4398046511104 != 0 {
		aP = b + 2448
		*(*int64)(unsafe.Add(a, uint32(aP)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aP))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(u)), float64(2.251799813685248e+15))
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = int64(uint64(u)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = base.F64_convert_i32_u(base.I32_wrap_i64(u))
	goto s
a3:
	if bt == 0 {
		v = ap
		ab = aH
		H = f
		goto h
	}
	fj = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = fk
	di = Fn10003(m, b+1744)
	a = m.M
	if di != 0 {
		goto g
	}
	v = ap
	ab = aH
	H = f
	goto h
Z:
	ac = float64(861632)
	goto av
I:
	Fn10017(m, 42, 97192)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	Fn10017(m, 42, 96968)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	if V != 72 {
		goto a6
	}
	aS = base.I32_trunc_sat_f64_u(aI)
	ag = d + aS
	dt = *(*int32)(unsafe.Add(a, uint32(ag)))
	if dt == 0 {
		goto e
	}
	du = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	if du == 0 {
		goto e
	}
	dv = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	w = *(*int64)(unsafe.Add(a, uint32(d+dv)))
	if w == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(w) {
		goto a7
	}
	aJ = base.F64_reinterpret_i64(w)
	at = 1
aa:
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = at
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = aJ
ab:
	fR = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = fS
	Fn10157(m, b+5120, b+1376, 128088, 6124056)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	aK = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	au = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = au
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = aK
	if 1 < uint64(au+-1) {
		goto a8
	}
	cR = float64(0)
	if base.F64_gt(aK, cR)|base.F64_lt(aK, cR) != 1 {
		goto c
	}
	goto Z
a9:
	fE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = fH
	dr = Fn10149(m, b+1488, b+1472)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	if dr != 1 {
		goto c
	}
	goto J
at:
	fC = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = fD
	Fn9872(m, b+5120, b+1504)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	cO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	bz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = bz
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = 0
	bA = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = bA
	if bz != bA {
		goto a9
	}
	cP = cO
	goto au
a6:
	if V&-129 != 67 {
		goto ba
	}
	bC = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = bC
	fL = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = fM
	bD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = bC
	Fn9060(m, b+2672, b+1424, b+1408)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	goto ab
e:
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = base.F64_convert_i32_u(aS)
	bB = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = bB
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = fJ
	Fn9424(m, b+5120, b+1392, 0)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	fK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	jQ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	aJ = jQ
	at = fK
	goto aa
a7:
	if w&4398046511104 == 0 {
		goto bb
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(w)), float64(2.251799813685248e+15))
	fI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	jP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	cQ = jP
	as = fI
bc:
	if base.I32_wrap_i64(as) != 0 {
		aJ = cQ
		at = as
		goto aa
	}
	goto e
bb:
	cQ = base.F64_convert_i32_u(base.I32_wrap_i64(w))
	as = int64(uint64(w)>>43) & 255
	goto bc
ba:
	bE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = bE
	bF = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = bF
	fN = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = fO
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = bF
	Fn9878(m, b+5120, b+1456, b+1440)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	fP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = fQ
	goto ab
a8:
	if au == 0 {
		goto c
	}
	fT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = fU
	dA = Fn10003(m, b+1360)
	a = m.M
	if dA != 0 {
		goto Z
	}
	goto c
aw:
	gb = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = gc
	Fn10157(m, b+2608, b+1344, 96720, 6324216)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	bV = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = bV
	switch af + -1 {
	case 0:
		goto bd
	default:
	case 3:
		goto be
	}
bf:
	az = Y<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
ac:
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = az
	bY = K + -1
	if 3 < uint64(bY) {
		goto t
	}
	switch base.I32_wrap_i64(bY) {
	default:
	case 1, 2:
		goto t
	case 3:
		goto bg
	}
	bZ = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(bZ) {
		goto bh
	}
	b0 = bZ
bi:
	aA = b0
ad:
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = aA
	Q = *(*float64)(unsafe.Add(a, uint32(b)+2752))
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	b2 = b1 + -1
	if 3 < uint64(b2) {
		goto u
	}
	switch base.I32_wrap_i64(b2) {
	default:
	case 1, 2:
		goto u
	case 3:
		goto bj
	}
	b3 = base.I64_reinterpret_f64(Q)
	if 18444492273895866367 < uint64(b3) {
		goto bk
	}
	b4 = b3
bl:
	aB = b4
ae:
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = aB
	R = *(*float64)(unsafe.Add(a, uint32(b)+2688))
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	b6 = b5 + -1
	if 3 < uint64(b6) {
		goto v
	}
	switch base.I32_wrap_i64(b6) {
	default:
	case 1, 2:
		goto v
	case 3:
		goto bm
	}
	b7 = base.I64_reinterpret_f64(R)
	if 18444492273895866367 < uint64(b7) {
		goto bn
	}
	b8 = b7
bo:
	aC = b8
af:
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = aC
	gh = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = gm
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(ac)) | -536561674354688
	Fn9895(m, b+5120, b+1328, b+1312, b+1296, 5, b+2240)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	goto M
K:
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = f0
	Fn10157(m, b+2656, b+1248, 96720, 6124128)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	bH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = bH
	switch af + -1 {
	case 0:
		goto bp
	default:
	case 3:
		goto bq
	}
br:
	av = Y<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
ag:
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = av
	bK = K + -1
	if 3 < uint64(bK) {
		goto w
	}
	switch base.I32_wrap_i64(bK) {
	default:
	case 1, 2:
		goto w
	case 3:
		goto bs
	}
	bL = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(bL) {
		goto bt
	}
	bM = bL
bu:
	aw = bM
ah:
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = aw
	O = *(*float64)(unsafe.Add(a, uint32(b)+2752))
	bN = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	bO = bN + -1
	if 3 < uint64(bO) {
		goto x
	}
	switch base.I32_wrap_i64(bO) {
	default:
	case 1, 2:
		goto x
	case 3:
		goto bv
	}
	bP = base.I64_reinterpret_f64(O)
	if 18444492273895866367 < uint64(bP) {
		goto bw
	}
	bQ = bP
bx:
	ax = bQ
ai:
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = ax
	P = *(*float64)(unsafe.Add(a, uint32(b)+2688))
	bR = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	bS = bR + -1
	if 3 < uint64(bS) {
		goto y
	}
	switch base.I32_wrap_i64(bS) {
	default:
	case 1, 2:
		goto y
	case 3:
		goto by
	}
	bT = base.I64_reinterpret_f64(P)
	if 18444492273895866367 < uint64(bT) {
		goto bz
	}
	bU = bT
bA:
	ay = bU
aj:
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = ay
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ga
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(ac)) | -536561674354688
	Fn9895(m, b+5120, b+1232, b+1216, b+1200, 5, b+2296)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	goto M
ax:
	if bG == 0 {
		goto L
	}
	fX = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = fY
	dD = Fn10003(m, b+1264)
	a = m.M
	if dD == 0 {
		goto L
	}
	goto K
bq:
	if base.F64_ge(h, float64(0)) == 0 {
		goto bB
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto br
	}
bB:
	f1 = Fn9997(m, h)
	a = m.M
	av = f1
	goto ag
bp:
	bI = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(bI) {
		goto bC
	}
	bJ = bI
bD:
	av = bJ
	goto ag
bC:
	bJ = 9221120237041090560
	goto bD
w:
	aw = K<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto ah
bs:
	if base.F64_ge(g, float64(0)) == 0 {
		goto bE
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto w
	}
bE:
	f2 = Fn9997(m, g)
	a = m.M
	aw = f2
	goto ah
bt:
	bM = 9221120237041090560
	goto bu
x:
	ax = bN<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(O)) | -2251799813685248
	goto ai
bv:
	if base.F64_ge(O, float64(0)) == 0 {
		goto bF
	}
	if base.F64_lt(O, float64(4.294967296e+09)) != 0 {
		goto x
	}
bF:
	f3 = Fn9997(m, O)
	a = m.M
	ax = f3
	goto ai
bw:
	bQ = 9221120237041090560
	goto bx
y:
	ay = bR<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(P)) | -2251799813685248
	goto aj
by:
	if base.F64_ge(P, float64(0)) == 0 {
		goto bG
	}
	if base.F64_lt(P, float64(4.294967296e+09)) != 0 {
		goto y
	}
bG:
	f4 = Fn9997(m, P)
	a = m.M
	ay = f4
	goto aj
bz:
	bU = 9221120237041090560
	goto bA
be:
	if base.F64_ge(h, float64(0)) == 0 {
		goto bH
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto bf
	}
bH:
	gd = Fn9997(m, h)
	a = m.M
	az = gd
	goto ac
bd:
	bW = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(bW) {
		goto bI
	}
	bX = bW
bJ:
	az = bX
	goto ac
bI:
	bX = 9221120237041090560
	goto bJ
t:
	aA = K<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto ad
bg:
	if base.F64_ge(g, float64(0)) == 0 {
		goto bK
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto t
	}
bK:
	ge = Fn9997(m, g)
	a = m.M
	aA = ge
	goto ad
bh:
	b0 = 9221120237041090560
	goto bi
u:
	aB = b1<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(Q)) | -2251799813685248
	goto ae
bj:
	if base.F64_ge(Q, float64(0)) == 0 {
		goto bL
	}
	if base.F64_lt(Q, float64(4.294967296e+09)) != 0 {
		goto u
	}
bL:
	gf = Fn9997(m, Q)
	a = m.M
	aB = gf
	goto ae
bk:
	b4 = 9221120237041090560
	goto bl
v:
	aC = b5<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(R)) | -2251799813685248
	goto af
bm:
	if base.F64_ge(R, float64(0)) == 0 {
		goto bM
	}
	if base.F64_lt(R, float64(4.294967296e+09)) != 0 {
		goto v
	}
bM:
	gg = Fn9997(m, R)
	a = m.M
	aC = gg
	goto af
bn:
	b8 = 9221120237041090560
	goto bo
az:
	gB = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = gC
	Fn9872(m, b+5120, b+1088)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	gD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	jT = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	aD = gD
	aL = jT
	goto aA
N:
	gF = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = gI
	dM = Fn10149(m, b+1072, b+1056)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	if dM != -1 {
		f = H
		goto F
	}
	goto aB
i:
	ca = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = ca
	goto j
aC:
	if n&-129 != 67 {
		goto bN
	}
	gP = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = gS
	Fn9060(m, b+5120, b+992, b+976)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	gT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = gU
	goto k
O:
	if base.F64_gt(e, float64(0)) != 0 {
		goto bO
	}
	aT = 0
bP:
	o = aT
	goto aD
bO:
	aT = -1
	goto bP
P:
	gL = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = gO
	Fn9878(m, b+2864, b+960, b+944)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	goto k
aE:
	if x&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(x)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = int64(uint64(x)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = base.F64_convert_i32_u(base.I32_wrap_i64(x))
	goto j
bN:
	gV = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = gY
	Fn9878(m, b+5120, b+1024, b+1008)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = g0
	goto k
aH:
	hc = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = hd
	Fn9872(m, b+2880, b+848)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	goto aI
ak:
	cX = float64(861632)
	goto aJ
S:
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2864)) = l
	if n != 72 {
		goto bQ
	}
	if base.F64_gt(l, float64(-1)) == 0 {
		goto al
	}
	if base.F64_lt(l, float64(4.294967296e+09)) == 0 {
		goto al
	}
	p = base.I32_trunc_sat_f64_u(l)
bR:
	if 2147483646 < uint32(p) {
		goto am
	}
	if base.F64_ne(l, base.F64_convert_i32_u(p)) != 0 {
		goto am
	}
	j1 = *(*float64)(unsafe.Add(a, uint32(b)+2928))
	aW = base.I32_trunc_sat_f64_u(j1)
	ai = d + aW
	d3 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if uint32(d3) <= uint32(p) {
		goto z
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	if uint32(d4) <= uint32(p) {
		goto z
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	y = *(*int64)(unsafe.Add(a, uint32(d+d5+p<<3)))
	if y == 0 {
		goto z
	}
	if 18444492273895866367 < uint64(y) {
		goto bS
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = y
A:
	ch = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = ch
	hC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = hC
	if base.I32_wrap_i64(ch) != 0 {
		goto bT
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = base.F64_convert_i32_u(aW)
	ci = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ci
	hD = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = hD
	Fn9424(m, b+2832, b+704, p)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
bT:
	hE = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = hF
B:
	hG = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = hH
	Fn10157(m, b+5120, b+688, 128088, 6124416)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = aF
	hI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = hI
	if 1 < uint64(aF+-1) {
		goto bU
	}
	cV = *(*float64)(unsafe.Add(a, uint32(b)+2832))
	cW = float64(0)
	if base.F64_gt(cV, cW)|base.F64_lt(cV, cW) != 1 {
		goto d
	}
	goto ak
R:
	hg = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = hj
	d1 = Fn10149(m, b+832, b+816)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	if d1 != -1 {
		goto d
	}
	goto S
z:
	cg = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = cg
	goto A
bQ:
	if n&-129 != 67 {
		goto bV
	}
	hq = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ht
	Fn9060(m, b+5120, b+768, b+752)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	hu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = hv
	goto B
al:
	if base.F64_gt(l, float64(0)) != 0 {
		goto bW
	}
	aV = 0
bX:
	p = aV
	goto bR
bW:
	aV = -1
	goto bX
am:
	hk = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = hn
	Fn9878(m, b+5120, b+736, b+720)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	ho = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = hp
	goto B
bS:
	if y&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(y)), float64(2.251799813685248e+15))
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = int64(uint64(y)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = base.F64_convert_i32_u(base.I32_wrap_i64(y))
	goto A
bV:
	hw = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = hz
	Fn9878(m, b+5120, b+800, b+784)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	hA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = hB
	goto B
bU:
	if aF == 0 {
		goto d
	}
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = hK
	eb = Fn10003(m, b+672)
	a = m.M
	if eb != 0 {
		goto ak
	}
	goto d
aK:
	aZ = base.I32_trunc_sat_f64_u(G)
	a0 = 0
	a1 = base.B2i32(k == 7) & base.B2i32(aZ == a0)
	if a1 != a0 {
		aM = base.F64_convert_i32_u(a1)
		goto T
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = k
	co = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	cY = *(*float64)(unsafe.Add(a, uint32(b)+2640))
	if k != 1 {
		goto bY
	}
	I = base.B2i32(co == 1) & base.F64_eq(G, cY)
f:
	aM = base.F64_convert_i32_s(I)
	goto T
bY:
	a2 = base.I32_wrap_i64(co)
	aj = base.I32_wrap_i64(k)
	if aj&-129 != 67 {
		goto bZ
	}
	if a2&-129 == 67 {
		hN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
		*(*int64)(unsafe.Add(a, uint32(b)+616)) = hN
		hO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
		*(*int64)(unsafe.Add(a, uint32(b)+608)) = hO
		hP = *(*int64)(unsafe.Add(a, uint32(b)+2640))
		*(*int64)(unsafe.Add(a, uint32(b)+592)) = hP
		hQ = *(*int64)(unsafe.Add(a, uint32(b)+2648))
		*(*int64)(unsafe.Add(a, uint32(b)+600)) = hQ
		ed = Fn10130(m, b+608, b+592)
		a = m.M
		I = ed
		goto f
	}
bZ:
	if aj != a2 {
		I = 0
		goto f
	}
	if aj == 4 {
		hR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
		*(*int64)(unsafe.Add(a, uint32(b)+648)) = hR
		hS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
		*(*int64)(unsafe.Add(a, uint32(b)+640)) = hS
		hT = *(*int64)(unsafe.Add(a, uint32(b)+2640))
		*(*int64)(unsafe.Add(a, uint32(b)+624)) = hT
		hU = *(*int64)(unsafe.Add(a, uint32(b)+2648))
		*(*int64)(unsafe.Add(a, uint32(b)+632)) = hU
		ee = Fn10146(m, b+640, b+624)
		a = m.M
		I = base.B2i32(ee == 0)
		goto f
	}
	I = base.B2i32(aZ == base.I32_trunc_sat_f64_u(cY))
	goto f
aL:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(a7)
	goto aM
aN:
	*(*uint16)(unsafe.Add(a, uint32(q)+6)) = uint16(a9)
	goto aO
l:
	ct = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = ct
	goto m
aP:
	if J&-129 != 67 {
		goto b0
	}
	im = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = im
	in = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = in
	io = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ip
	Fn9060(m, b+5120, b+384, b+368)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	iq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = ir
	goto n
U:
	if base.F64_gt(e, float64(0)) != 0 {
		goto b1
	}
	ba = 0
b2:
	r = ba
	goto aQ
b1:
	ba = -1
	goto b2
V:
	ig = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ij
	Fn9878(m, b+5120, b+352, b+336)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	ik = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = il
	goto n
aR:
	if z&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(z)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = int64(uint64(z)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = base.F64_convert_i32_u(base.I32_wrap_i64(z))
	goto m
b0:
	is = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = is
	it = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = iv
	Fn9878(m, b+5120, b+416, b+400)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	iw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = ix
	goto n
aU:
	*(*uint16)(unsafe.Add(a, uint32(C)+6)) = uint16(bd)
	goto aV
o:
	cD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = cD
	goto p
aW:
	if J&-129 != 67 {
		goto b3
	}
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i8
	Fn9060(m, b+5120, b+128, b+112)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = ja
	goto q
X:
	if base.F64_gt(e, float64(0)) != 0 {
		goto b4
	}
	be = 0
b5:
	s = be
	goto aX
b4:
	be = -1
	goto b5
Y:
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = i2
	Fn9878(m, b+5120, b+96, b+80)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = i4
	goto q
aY:
	if A&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(A)), float64(2.251799813685248e+15))
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = int64(uint64(A)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = base.F64_convert_i32_u(base.I32_wrap_i64(A))
	goto p
b3:
	jb = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = jd
	je = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = je
	Fn9878(m, b+5120, b+160, b+144)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	jf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = jg
	goto q
}
func Fn4520(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var d6, a, d7, d8, d, e, f, d9, ea, eb, ec, ed, ee, ef, eg, aL int32
	var ac, g, aM, eh, ei, ej, ad, ek, el, em, aN, en, eo, ep, aO, aP int32
	var aQ, eq, er, es, et, eu, ev, ew, ex, aR, aS, aT, ey, ae, ez, aU int32
	var aV, aW, j, eA, eB, aX, eC, eD, aY, p, eE, eF, aZ, eG, eH, eI int32
	var eJ, eK, eL, a0, af, O, i, a1, eM, eN, eO, ag, eP, eQ, eR, a2 int32
	var eS, eT, eU, eV, eW, eX, a3, P, a4, a5, K, ah, eY, eZ, e0, L int32
	var e1, a6, e2, a7, ai, e3, e4, e5, e6, e7, e8, a8, e9, fa, fb, fc int32
	var a9, ba, fd, fe, ff, fg, fh, fi, C, bb, N, fj, bc, fk, bd, aj int32
	var fl, fm, fn, fo, fp, fq, be, fr, fs, ft, fu, fv, Q, q, fw, bf int32
	var bg, ak, fx, fy, fz, fA, fB, fC, fD, fE, bh, al, fF, fG, fH, fI int32
	var fJ, fK, bi, fL, fM, bj, fN, am, an, bk, ao, h, bl, fO, fP, fQ int32
	var fR, fS, fT, bm, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5 int32
	var f6, R, f7, f8, f9 int32
	var c, bn, bo, ap, bp, D, bq, aq, br, E, bs, bt, ga, gb, gc, gd int64
	var bu, bv, ge, bw, gf, gg, gh, gi, r, gj, gk, gl, gm, s, bx, by int64
	var gn, gp, gq, gr, gs, gt, bz, F, bA, bB, gu, gv, bC, bD, bE, bF int64
	var bG, gw, bH, bI, gx, gy, bJ, bK, gz, gA, gB, gC, bL, gD, gE, gF int64
	var gG, gH, bM, gI, gJ, gK, gL, gM, gN, gO, bN, gP, gQ, gR, gS, gT int64
	var gU, gV, gW, gX, gY, gZ, g0, g1, bO, bP, ar, bQ, bR, bS, g2, g3 int64
	var bT, bU, g4, k, S, T, t, g5, g6, g7, g8, u, bV, bW, g9, ha int64
	var hb, hc, hd, he, hf, hg, bX, hh, hi, bY, bZ, hj, hk, b0, b1, hl int64
	var hm, hn, ho, hp, hq, hr, as, G, v, b2, b3, hs, b4, ht, hu, hv int64
	var hw, at, b5, b6, hx, hy, b7, b8, au, b9, hz, hA, U, w, ca, cb int64
	var cc, hB, hC, cd, ce, hD, hE, hF, cf, av, hG, cg, hH, ch, hI, ci int64
	var cj, ck, cl, hJ, hK, cm, cn, l, co, cp, hL, hM, hN, hO, hP, hQ int64
	var hR, hS, hT, V, W, hU, hV, cq, hW, hX, cr, cs, hY, hZ, ct, cu int64
	var h0, h1, h2, h3, h4, h5, h6, h7, h8, h9, cv, cw, aw, ia, cx, ib int64
	var cy, ic, cz, ax, ay, cA, id, ie, cB, cC, az, cD, ig, ih, ii, ij int64
	var X, x, cE, cF, cG, ik, il, cH, cI, im, in, io, cJ, aA, ip, cK int64
	var iq, cL, ir, cM, cN, cO, cP, is, it, cQ, H, n, cR, cS, iu, iv int64
	var iw, ix, iy, iz, aB, iA, iB, cT, aC, iC, cU, iD, iE, cV, aD, aE int64
	var cW, iF, iG, cX, cY, aF, cZ, Y, y, c0, c1, c2, iH, iI, c3, c4 int64
	var iJ, iK, iL, iM, iN, iO, iP, iQ, iR, iS, c5, aG, iT, c6, iU, iV int64
	var c7, aH, c8, iW, z, c9, da, iX, iY, iZ, i0, db, dc, i1, i2, i3 int64
	var i4, dd, de, i5, df, i6, i7, i8, i9, dg, dh, ja, jb, jc, jd, aI int64
	var di, dj, dk, je, jf, jg, jh, A, ji, jj, jk, jl, B, dl, dm, jm int64
	var jn, jo, jp, jq, jr, js, dn, do, dp, dq, jt, ju, dr, ds, jv, jw int64
	var jx, jy, dt, jz, jA, du, dv, dw, dx, jB, jC, jD, jE, jF, jG, jH int64
	var jI, jJ, jK, jL, jM, jN, jO, dy, dz, jP, dA, jQ, dB, dC, dD, dE int64
	var I, dF, jR, jS, jT, jU, jV, jW, jX, jY, jZ, j0 int64
	var j1, j2, dG, dH, j3, j4, dI, dJ, j5, dK, Z, j6, dL, dM, j7, j8 float64
	var dN, j9, o, ka, dO, dP, kb, dQ, dR, kc, J, kd, ke, kf, kg, dS float64
	var kh, dT, aa, ab, dU, dV, dW, dX, ki, kj, kk, dY, aJ, dZ, aK, kl float64
	var km, kn, ko, d0, kp, d1, kq, kr, d2, d3, d4, d5 float64
	d6 = m.G0
	a = d6 - 5344
	m.G0 = a
	if 33030144 <= uint32(a+3280) {
		goto J
	}
	d7 = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(d7-(a+3280)) < 131073 {
		goto J
	}
	Fn8678(m, a+3280)
	b = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
J:
	c = 0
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
	*(*int64)(unsafe.Add(b, uint32(a)+3080)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3072)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3024)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2992)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = c
	d = *(*int32)(unsafe.Add(b, _consts[0]))
	e = Fn10114(m, l1, 4)
	b = m.M
	f = d + e
	j1 = *(*float64)(unsafe.Add(b, uint32(l3)))
	*(*float64)(unsafe.Add(b, uint32(f)+8)) = j1
	bn = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*uint8)(unsafe.Add(b, uint32(f)+16)) = uint8(bn)
	if uint32(base.I32_wrap_i64(bn)) < 3 {
		goto ab
	}
	Fn10056(m, e)
	b = m.M
ab:
	j2 = *(*float64)(unsafe.Add(b, uint32(l4)))
	*(*float64)(unsafe.Add(b, uint32(f)+56)) = j2
	bo = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*uint8)(unsafe.Add(b, uint32(f)+64)) = uint8(bo)
	if uint32(base.I32_wrap_i64(bo)) < 3 {
		goto ac
	}
	Fn10056(m, e)
	b = m.M
ac:
	d9 = *(*int32)(unsafe.Add(b, _consts[25]))
	ea = Fn10113(m, d9+8179, e)
	b = m.M
	eb = 6
	*(*uint8)(unsafe.Add(b, uint32(f)+48)) = uint8(eb)
	dG = base.F64_convert_i32_u(ea)
	*(*float64)(unsafe.Add(b, uint32(f)+40)) = dG
	ap = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = ap
	*(*float64)(unsafe.Add(b, uint32(a)+3264)) = dG
	Fn10056(m, e)
	b = m.M
	bp = 4680770533023809536
	*(*int64)(unsafe.Add(b, uint32(a)+2928)) = bp
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = ap
	D = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2912)) = D
	bq = 7
	*(*int64)(unsafe.Add(b, uint32(a)+2920)) = bq
	*(*int64)(unsafe.Add(b, uint32(a)+2896)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = bp
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = bq
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = D
	Fn9121(m, a+5328, a+2176, a+2160, a+2144)
	b = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	dH = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[151])))
	aq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[152])))
	*(*uint8)(unsafe.Add(b, uint32(f)+32)) = uint8(aq)
	*(*float64)(unsafe.Add(b, uint32(f)+24)) = dH
	if uint32(base.I32_wrap_i64(aq)) < 3 {
		goto ad
	}
	Fn10056(m, e)
	b = m.M
ad:
	br = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2888)) = br
	E = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = E
	bs = 7
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = bs
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = E
	bt = 4680774931070320640
	*(*int64)(unsafe.Add(b, uint32(a)+2880)) = bt
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = bt
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = br
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = bs
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = E
	Fn8869(m, a+3248, a+2128, a+2112, a+2096)
	b = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	ga = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = ga
	gb = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = gb
	Fn10157(m, a+3232, a+2080, 127048, 5198712)
	b = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	gc = *(*int64)(unsafe.Add(b, uint32(a)+3240))
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = gc
	gd = *(*int64)(unsafe.Add(b, uint32(a)+3232))
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = gd
	Fn10157(m, a+3216, a+2064, 622128, 5198784)
	b = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	bu = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3184)) = bu
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = bu
	bv = *(*int64)(unsafe.Add(b, uint32(a)+3224))
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = bv
	ge = *(*int64)(unsafe.Add(b, uint32(a)+3216))
	*(*int64)(unsafe.Add(b, uint32(a)+3200)) = ge
	bw = bv & 4294967295
	if bw == 72 {
		goto ae
	}
	gf = *(*int64)(unsafe.Add(b, uint32(a)+3224))
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = gf
	gg = *(*int64)(unsafe.Add(b, uint32(a)+3216))
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = gg
	Fn9115(m, a+3184, a+2048)
	b = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	gh = *(*int64)(unsafe.Add(b, uint32(a)+3192))
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = gh
	gi = *(*int64)(unsafe.Add(b, uint32(a)+3184))
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = gi
	Fn10116(m, a+2032)
	b = m.M
ae:
	j3 = *(*float64)(unsafe.Add(b, uint32(a)+3200))
	aL = base.I32_trunc_sat_f64_u(j3)
	ac = d + aL
	g = 0
d:
	if bw != 72 {
		goto af
	}
	aM = *(*int32)(unsafe.Add(b, uint32(ac)))
	if aM <= g {
		goto e
	}
	if uint32(aM) <= uint32(g) {
		goto f
	}
	eh = *(*int32)(unsafe.Add(b, uint32(ac)+8))
	if uint32(eh) <= uint32(g) {
		goto f
	}
	ei = *(*int32)(unsafe.Add(b, uint32(ac)+4))
	r = *(*int64)(unsafe.Add(b, uint32(d+ei+g<<3)))
	if r == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(r) {
		goto ag
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[152]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[151]))) = r
g:
	aC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = aC
	iC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(b, uint32(a)+3152)) = iC
	if base.I32_wrap_i64(aC) != 0 {
		cV = aC
		goto ah
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2832)) = base.F64_convert_i32_u(aL)
	cU = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = cU
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = cU
	iD = *(*int64)(unsafe.Add(b, uint32(a)+2832))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = iD
	Fn9424(m, a+3152, a+720, g)
	b = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	iE = *(*int64)(unsafe.Add(b, uint32(a)+3160))
	cV = iE
ah:
	aD = cV
	Q = g + 1
ai:
	aK = *(*float64)(unsafe.Add(b, uint32(a)+3152))
	*(*float64)(unsafe.Add(b, uint32(a)+3168)) = aK
	aE = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3152)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = aD
	q = base.I32_wrap_i64(aD)
	if uint32(q+-80) < 12 {
		c0 = aE
		goto K
	}
	cW = 0
	if q == 72 {
		Y = cW
		goto L
	}
	if q == 195 {
		Y = cW
		goto L
	}
	iF = *(*int64)(unsafe.Add(b, uint32(a)+3168))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = iF
	iG = *(*int64)(unsafe.Add(b, uint32(a)+3176))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = iG
	Fn9115(m, a+5328, a+704)
	b = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	cX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = cX
	cY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(b, uint32(a)+3152)) = cY
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = cY
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = cX
	Fn10116(m, a+688)
	b = m.M
	kl = *(*float64)(unsafe.Add(b, uint32(a)+3152))
	bf = base.I32_trunc_sat_f64_u(kl)
	aF = *(*int64)(unsafe.Add(b, uint32(a)+3160))
	cZ = aF & 4294967295
	if cZ != 0 {
		goto M
	}
	if bf != 0 {
		goto M
	}
	Y = aF
L:
	if q != 72 {
		c0 = Y
		goto K
	}
	bg = base.I32_trunc_sat_f64_u(aK)
	ak = d + bg
	fx = *(*int32)(unsafe.Add(b, uint32(ak)))
	if fx == 0 {
		goto h
	}
	fy = *(*int32)(unsafe.Add(b, uint32(ak)+8))
	if fy == 0 {
		goto h
	}
	fz = *(*int32)(unsafe.Add(b, uint32(ak)+4))
	y = *(*int64)(unsafe.Add(b, uint32(d+fz)))
	if y == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(y) {
		goto aj
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[152]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[151]))) = y
i:
	aG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = aG
	iT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = iT
	if base.I32_wrap_i64(aG) != 0 {
		c7 = aG
		goto ak
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2800)) = base.F64_convert_i32_u(bg)
	c6 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = c6
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = c6
	iU = *(*int64)(unsafe.Add(b, uint32(a)+2800))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = iU
	Fn9424(m, a+3104, a+672, 0)
	b = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	iV = *(*int64)(unsafe.Add(b, uint32(a)+3112))
	c7 = iV
ak:
	ko = *(*float64)(unsafe.Add(b, uint32(a)+3104))
	aH = c7
	d0 = ko
	c8 = Y
al:
	*(*float64)(unsafe.Add(b, uint32(a)+3120)) = d0
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = aH
	iW = *(*int64)(unsafe.Add(b, uint32(a)+3120))
	*(*int64)(unsafe.Add(b, uint32(a)+3136)) = iW
	if q != 72 {
		goto am
	}
	bh = base.I32_trunc_sat_f64_u(aK)
	al = d + bh
	fF = *(*int32)(unsafe.Add(b, uint32(al)))
	if uint32(fF) < 2 {
		goto j
	}
	fG = *(*int32)(unsafe.Add(b, uint32(al)+8))
	if uint32(fG) <= 1 {
		goto j
	}
	fH = *(*int32)(unsafe.Add(b, uint32(al)+4))
	z = *(*int64)(unsafe.Add(b, uint32(d+fH)+8))
	if z == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(z) {
		goto an
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[152]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[151]))) = z
k:
	de = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(b, uint32(a)+3080)) = de
	i5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(b, uint32(a)+3072)) = i5
	if base.I32_wrap_i64(de) != 0 {
		goto ao
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2752)) = base.F64_convert_i32_u(bh)
	df = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = df
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = df
	i6 = *(*int64)(unsafe.Add(b, uint32(a)+2752))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = i6
	Fn9424(m, a+3072, a+496, 1)
	b = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
ao:
	i7 = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = i7
	i8 = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = i8
N:
	i9 = *(*int64)(unsafe.Add(b, uint32(a)+3112))
	kp = *(*float64)(unsafe.Add(b, uint32(a)+3104))
	bi = 0
	dg = i9
	d1 = kp
	dh = c8
ap:
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = dg
	*(*float64)(unsafe.Add(b, uint32(a)+3088)) = d1
	if dh != 0 {
		goto aq
	}
	if bi == 0 {
		goto ar
	}
aq:
	Fn10117(m)
	b = m.M
	ja = *(*int64)(unsafe.Add(b, uint32(a)+3152))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = ja
	jb = *(*int64)(unsafe.Add(b, uint32(a)+3160))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = jb
	Fn9116(m, a+5328, a+480)
	b = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
ar:
	jc = *(*int64)(unsafe.Add(b, uint32(a)+3088))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = jc
	jd = *(*int64)(unsafe.Add(b, uint32(a)+3096))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = jd
	Fn10157(m, a+5328, a+464, 622760, 5198856)
	b = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = aI
	di = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = di
	dj = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = dj
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = dj
	*(*int64)(unsafe.Add(b, uint32(a)+3080)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+3072)) = di
	bj = 0
	dk = aI & 4294967295
	if dk == 72 {
		am = bj
		goto as
	}
	je = *(*int64)(unsafe.Add(b, uint32(a)+3112))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = je
	jf = *(*int64)(unsafe.Add(b, uint32(a)+3104))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = jf
	Fn9115(m, a+3056, a+448)
	b = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	jg = *(*int64)(unsafe.Add(b, uint32(a)+3064))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = jg
	jh = *(*int64)(unsafe.Add(b, uint32(a)+3056))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = jh
	Fn10116(m, a+432)
	b = m.M
	kq = *(*float64)(unsafe.Add(b, uint32(a)+3056))
	am = base.I32_trunc_sat_f64_u(kq)
as:
	an = d + am
	kr = *(*float64)(unsafe.Add(b, uint32(a)+3072))
	bk = base.I32_trunc_sat_f64_u(kr)
	ao = d + bk
	h = bj
at:
	if dk != 72 {
		goto au
	}
	bl = *(*int32)(unsafe.Add(b, uint32(ao)))
	if bl <= h {
		goto l
	}
	if uint32(bl) <= uint32(h) {
		goto m
	}
	fO = *(*int32)(unsafe.Add(b, uint32(ao)+8))
	if uint32(fO) <= uint32(h) {
		goto m
	}
	fP = *(*int32)(unsafe.Add(b, uint32(ao)+4))
	A = *(*int64)(unsafe.Add(b, uint32(d+fP+h<<3)))
	if A == 0 {
		goto m
	}
	if 18444492273895866367 < uint64(A) {
		goto av
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[152]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[151]))) = A
n:
	dz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = dz
	jP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = jP
	if base.I32_wrap_i64(dz) != 0 {
		goto aw
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2704)) = base.F64_convert_i32_u(bk)
	dA = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = dA
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = dA
	jQ = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = jQ
	Fn9424(m, a+3008, a+128, h)
	b = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
aw:
	R = h + 1
o:
	dB = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = dB
	dC = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+3024)) = dC
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = dC
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = dB
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = aq
	*(*float64)(unsafe.Add(b, uint32(a)+3008)) = dH
	dD = 4680774931070320640
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = dD
	dE = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = dE
	I = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = I
	dF = 7
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = dF
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = dD
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = dE
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = dF
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = I
	Fn8869(m, a+2992, a+112, a+96, a+80)
	b = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	jR = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = jR
	jS = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = jS
	jT = *(*int64)(unsafe.Add(b, uint32(a)+3024))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = jT
	jU = *(*int64)(unsafe.Add(b, uint32(a)+3032))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = jU
	jV = *(*int64)(unsafe.Add(b, uint32(a)+2992))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = jV
	jW = *(*int64)(unsafe.Add(b, uint32(a)+3000))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = jW
	Fn4507(m, a+2976, a+64, a+48, a+32)
	b = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	jX = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = jX
	jY = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = jY
	jZ = *(*int64)(unsafe.Add(b, uint32(a)+3136))
	*(*int64)(unsafe.Add(b, uint32(a))) = jZ
	j0 = *(*int64)(unsafe.Add(b, uint32(a)+3144))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = j0
	Fn9887(m, a+5328, a+16, a)
	b = m.M
	f9 = m.ExcPending
	if f9 == 0 {
		h = R
		goto at
	}
a:
	return
f:
	cT = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[152]))) = cT
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[151]))) = cT
	goto g
e:
	gr = *(*int64)(unsafe.Add(b, uint32(a)+3192))
	if gr != 0 {
		goto ax
	}
	j5 = *(*float64)(unsafe.Add(b, uint32(a)+3184))
	if base.I32_trunc_sat_f64_u(j5) == 0 {
		goto ay
	}
ax:
	Fn10117(m)
	b = m.M
	gs = *(*int64)(unsafe.Add(b, uint32(a)+3184))
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = gs
	gt = *(*int64)(unsafe.Add(b, uint32(a)+3192))
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = gt
	Fn9116(m, a+5328, a+1984)
	b = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
ay:
	bz = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = bz
	F = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = F
	bA = 7
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = bA
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = F
	bB = 4680770533023809536
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = bB
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = bB
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = bz
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = bA
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = F
	Fn9121(m, a+2960, a+1968, a+1952, a+1936)
	b = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	aO = 0
	aP = Fn10106(m, aO, 2)
	b = m.M
	aQ = d + aP
	*(*int32)(unsafe.Add(b, uint32(aQ))) = aO
	gu = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = gu
	gv = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = gv
	Fn10157(m, a+5328, a+1920, 127048, 5199216)
	b = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = bC
	bD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(b, uint32(a)+3232)) = bD
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = bD
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = bC
	Fn10157(m, a+5328, a+1904, 622128, 5199288)
	b = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	dK = base.F64_convert_i32_u(aP)
	*(*float64)(unsafe.Add(b, uint32(a)+2544)) = dK
	bE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = bE
	bF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(b, uint32(a)+3216)) = bF
	bG = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = bG
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = bG
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = bF
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = bE
	gw = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = gw
	Fn9212(m, a+5328, a+1888, a+1872)
	b = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = 72
	*(*float64)(unsafe.Add(b, uint32(a)+2944)) = dK
	et = *(*int32)(unsafe.Add(b, uint32(aQ)+12))
	if et == 0 {
		goto az
	}
	bH = 4689201175868735488
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = bH
	bI = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = bI
	gx = *(*int64)(unsafe.Add(b, uint32(a)+2944))
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = gx
	gy = *(*int64)(unsafe.Add(b, uint32(a)+2952))
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = gy
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = bH
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = bI
	Fn9303(m, a+5328, a+1856, a+1840, -1178754091)
	b = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = bJ
	bK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(b, uint32(a)+3216)) = bK
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = bK
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = bJ
	gz = *(*int64)(unsafe.Add(b, uint32(a)+2944))
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = gz
	gA = *(*int64)(unsafe.Add(b, uint32(a)+2952))
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = gA
	Fn9881(m, a+5328, a+1824, a+1808)
	b = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
aA:
	ex = *(*int32)(unsafe.Add(b, _consts[25]))
	aR = ex + 8179
	Z = float64(0)
O:
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = 37
	aS = *(*int32)(unsafe.Add(b, uint32(f)))
	*(*float64)(unsafe.Add(b, uint32(a)+3232)) = base.F64_convert_i32_u(aS)
	aT = d + aS
	bL = int64(*(*uint8)(unsafe.Add(b, uint32(aT)+1120)))
	j6 = *(*float64)(unsafe.Add(b, uint32(aT)+1112))
	*(*float64)(unsafe.Add(b, uint32(a)+3216)) = j6
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = bL
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = bL
	gD = *(*int64)(unsafe.Add(b, uint32(a)+3216))
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = gD
	Fn10157(m, a+3200, a+1776, 487464, 5199360)
	b = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = 2
	if base.F64_lt(Z, float64(100)) != 0 {
		goto aB
	}
	dL = float64(0)
aC:
	*(*float64)(unsafe.Add(b, uint32(a)+3168)) = dL
	gE = *(*int64)(unsafe.Add(b, uint32(a)+3208))
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = gE
	gF = *(*int64)(unsafe.Add(b, uint32(a)+3200))
	*(*int64)(unsafe.Add(b, uint32(a)+3184)) = gF
	ae = Fn10106(m, 0, 2)
	b = m.M
	ez = *(*int32)(unsafe.Add(b, uint32(f)))
	aU = d + ez
	aV = int32(*(*uint8)(unsafe.Add(b, uint32(aU)+uint32(_consts[145]))))
	dM = *(*float64)(unsafe.Add(b, uint32(aU)+uint32(_consts[144])))
	*(*float64)(unsafe.Add(b, uint32(a)+3152)) = dM
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = base.I64_extend_i32_u(aV) & 255
	aW = 3
	Fn9120(m, a+5328, aW)
	b = m.M
	gG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(b, uint32(a)+3120)) = gG
	gH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = gH
	j7 = *(*float64)(unsafe.Add(b, uint32(a)+3120))
	j = d + base.I32_trunc_sat_f64_u(j7)
	*(*uint8)(unsafe.Add(b, uint32(j)+17)) = uint8(aV)
	eA = 195
	*(*uint8)(unsafe.Add(b, uint32(j)+16)) = uint8(eA)
	eB = 7
	*(*uint8)(unsafe.Add(b, uint32(j)+18)) = uint8(eB)
	*(*int64)(unsafe.Add(b, uint32(j)+24)) = 4688354277037441024
	*(*float64)(unsafe.Add(b, uint32(j)+32)) = dM
	*(*int64)(unsafe.Add(b, uint32(j)+40)) = 0
	*(*uint16)(unsafe.Add(b, uint32(j))) = uint16(aW)
	aX = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[153])))
	if aX != 0 {
		goto aD
	}
	eC = Fn10115(m, 682824)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2512)) = base.F64_convert_i32_u(eC)
	bM = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = bM
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = bM
	gI = *(*int64)(unsafe.Add(b, uint32(a)+3120))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = gI
	gJ = *(*int64)(unsafe.Add(b, uint32(a)+3128))
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = gJ
	gK = *(*int64)(unsafe.Add(b, uint32(a)+2512))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = gK
	Fn9394(m, a+5328, a+1760, 2440176, a+1744)
	b = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
aE:
	gL = *(*int64)(unsafe.Add(b, uint32(a)+3128))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = gL
	gM = *(*int64)(unsafe.Add(b, uint32(a)+3120))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = gM
	Fn10112(m, ae, 0, a+1728)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(d+ae))) = 1
	aY = 3
	Fn9120(m, a+5328, aY)
	b = m.M
	gN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = gN
	gO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = gO
	j8 = *(*float64)(unsafe.Add(b, uint32(a)+3104))
	p = d + base.I32_trunc_sat_f64_u(j8)
	eE = 195
	*(*uint8)(unsafe.Add(b, uint32(p)+16)) = uint8(eE)
	eF = 18439
	*(*uint16)(unsafe.Add(b, uint32(p)+17)) = uint16(eF)
	*(*int64)(unsafe.Add(b, uint32(p)+24)) = 4694111800956813312
	*(*int64)(unsafe.Add(b, uint32(p)+32)) = 0
	*(*float64)(unsafe.Add(b, uint32(p)+40)) = base.F64_convert_i32_u(ae)
	*(*uint16)(unsafe.Add(b, uint32(p))) = uint16(aY)
	aZ = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[154])))
	if aZ != 0 {
		goto aF
	}
	eG = Fn10115(m, 682864)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2496)) = base.F64_convert_i32_u(eG)
	bN = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = bN
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = bN
	gP = *(*int64)(unsafe.Add(b, uint32(a)+3104))
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = gP
	gQ = *(*int64)(unsafe.Add(b, uint32(a)+3112))
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = gQ
	gR = *(*int64)(unsafe.Add(b, uint32(a)+2496))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = gR
	Fn9394(m, a+5328, a+1712, 2440248, a+1696)
	b = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
aG:
	gS = *(*int64)(unsafe.Add(b, uint32(a)+3200))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = gS
	gT = *(*int64)(unsafe.Add(b, uint32(a)+3208))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = gT
	gU = *(*int64)(unsafe.Add(b, uint32(a)+3216))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = gU
	gV = *(*int64)(unsafe.Add(b, uint32(a)+3224))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = gV
	gW = *(*int64)(unsafe.Add(b, uint32(a)+3168))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = gW
	gX = *(*int64)(unsafe.Add(b, uint32(a)+3176))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = gX
	gY = *(*int64)(unsafe.Add(b, uint32(a)+3104))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = gY
	gZ = *(*int64)(unsafe.Add(b, uint32(a)+3112))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = gZ
	Fn9876(m, a+5328, a+1680, a+1664, a+1648, a+1632)
	b = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	g0 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = g0
	g1 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = g1
	Fn10157(m, a+5328, a+1616, 127048, 5199432)
	b = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = bO
	bP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(b, uint32(a)+3232)) = bP
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = bP
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = bO
	Fn10157(m, a+5328, a+1600, 622128, 5199504)
	b = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = ar
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(b, uint32(a)+3216)) = bQ
	bR = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3184)) = bR
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = bR
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+3200)) = bQ
	bS = ar & 4294967295
	if bS == 72 {
		goto aH
	}
	g2 = *(*int64)(unsafe.Add(b, uint32(a)+3216))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = g2
	g3 = *(*int64)(unsafe.Add(b, uint32(a)+3224))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = g3
	Fn9115(m, a+5328, a+1584)
	b = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = bT
	bU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(b, uint32(a)+3184)) = bU
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = bU
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = bT
	Fn10116(m, a+1568)
	b = m.M
aH:
	dN = base.F64_add(Z, float64(1))
	j9 = *(*float64)(unsafe.Add(b, uint32(a)+3200))
	a0 = base.I32_trunc_sat_f64_u(j9)
	af = d + a0
	g4 = int64(*(*uint32)(unsafe.Add(b, uint32(a)+3272)))
	O = 0
	k = 2
	S = g4
	o = float64(0)
p:
	i = O
	T = S
P:
	if bS != 72 {
		goto aI
	}
	a1 = *(*int32)(unsafe.Add(b, uint32(af)))
	if a1 <= i {
		goto q
	}
	if uint32(a1) <= uint32(i) {
		goto r
	}
	eM = *(*int32)(unsafe.Add(b, uint32(af)+8))
	if uint32(eM) <= uint32(i) {
		goto r
	}
	eN = *(*int32)(unsafe.Add(b, uint32(af)+4))
	t = *(*int64)(unsafe.Add(b, uint32(d+eN+i<<3)))
	if t == 0 {
		goto r
	}
	if 18444492273895866367 < uint64(t) {
		goto aJ
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[152]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[151]))) = t
s:
	aw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = aw
	ia = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(b, uint32(a)+3152)) = ia
	if base.I32_wrap_i64(aw) != 0 {
		cz = aw
		goto aK
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2480)) = base.F64_convert_i32_u(a0)
	cx = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = cx
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = cx
	ib = *(*int64)(unsafe.Add(b, uint32(a)+2480))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = ib
	Fn9424(m, a+5328, a+992, i)
	b = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	cy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = cy
	ic = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(b, uint32(a)+3152)) = ic
	cz = cy
aK:
	C = i + 1
	bb = a + 3152
	ax = cz
aL:
	dX = *(*float64)(unsafe.Add(b, uint32(bb)))
	*(*float64)(unsafe.Add(b, uint32(a)+3168)) = dX
	ay = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3152)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = ax
	N = base.I32_wrap_i64(ax)
	if uint32(N+-80) < 12 {
		cE = ay
		goto Q
	}
	cA = 0
	if N == 72 {
		X = cA
		goto t
	}
	if N == 195 {
		X = cA
		goto t
	}
	id = *(*int64)(unsafe.Add(b, uint32(a)+3168))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = id
	ie = *(*int64)(unsafe.Add(b, uint32(a)+3176))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = ie
	Fn9115(m, a+5328, a+976)
	b = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	cB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = cB
	cC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(b, uint32(a)+3152)) = cC
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = cC
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = cB
	Fn10116(m, a+960)
	b = m.M
	ki = *(*float64)(unsafe.Add(b, uint32(a)+3152))
	bc = base.I32_trunc_sat_f64_u(ki)
	az = *(*int64)(unsafe.Add(b, uint32(a)+3160))
	cD = az & 4294967295
	if cD != 0 {
		goto aM
	}
	if bc == 0 {
		X = az
		goto t
	}
aM:
	ig = *(*int64)(unsafe.Add(b, uint32(a)+3152))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = ig
	ih = *(*int64)(unsafe.Add(b, uint32(a)+3160))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = ih
	Fn9207(m, a+5328, a+928)
	b = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	ii = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = ii
	ij = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(b, uint32(a)+3120)) = ij
	be = base.B2i32(cD == 0) | base.B2i32(bc != 0)
	cP = az
aN:
	if cP != 0 {
		goto aO
	}
	if be == 0 {
		goto aP
	}
aO:
	Fn10117(m)
	b = m.M
	is = *(*int64)(unsafe.Add(b, uint32(a)+3152))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = is
	it = *(*int64)(unsafe.Add(b, uint32(a)+3160))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = it
	Fn9116(m, a+5328, a+848)
	b = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
aP:
	if base.I32_wrap_i64(T) == 6 {
		H = T
		goto aQ
	}
	cQ = 6
	fs = Fn10113(m, aR, e)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = cQ
	*(*float64)(unsafe.Add(b, uint32(a)+3264)) = base.F64_convert_i32_u(fs)
	H = cQ
aQ:
	n = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = n
	cR = 4694115236930650112
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = cR
	cS = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = cS
	iu = *(*int64)(unsafe.Add(b, uint32(a)+3264))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = iu
	iv = *(*int64)(unsafe.Add(b, uint32(a)+3272))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = iv
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = n
	iw = *(*int64)(unsafe.Add(b, uint32(a)+3120))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = iw
	ix = *(*int64)(unsafe.Add(b, uint32(a)+3128))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = ix
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = cS
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = cR
	iy = *(*int64)(unsafe.Add(b, uint32(a)+2960))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = iy
	iz = *(*int64)(unsafe.Add(b, uint32(a)+2968))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = iz
	Fn6191(m, a+5328, a+832, e, a+816, a+800, a+784, a+768, a+752)
	b = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[152])))
	aJ = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[152]))) = k
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[151]))) = o
	if 1 < uint64(k+-1) {
		goto aR
	}
	dZ = float64(0)
	if base.F64_gt(o, dZ)|base.F64_lt(o, dZ) != 1 {
		O = C
		k = aB
		S = H
		o = aJ
		goto p
	}
	i = C
	T = H
	goto P
af:
	gj = *(*int64)(unsafe.Add(b, uint32(a)+3184))
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = gj
	gk = *(*int64)(unsafe.Add(b, uint32(a)+3192))
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = gk
	Fn9207(m, a+5328, a+2016)
	b = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	gl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = gl
	gm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(b, uint32(a)+3152)) = gm
	j4 = *(*float64)(unsafe.Add(b, uint32(a)+3184))
	ad = d + base.I32_trunc_sat_f64_u(j4)
	ek = *(*int32)(unsafe.Add(b, uint32(ad)))
	if uint32(ek) < 3 {
		goto u
	}
	el = *(*int32)(unsafe.Add(b, uint32(ad)+8))
	if uint32(el) <= 2 {
		goto u
	}
	em = *(*int32)(unsafe.Add(b, uint32(ad)+4))
	s = *(*int64)(unsafe.Add(b, uint32(d+em)+16))
	if s == 0 {
		goto u
	}
	if 18444492273895866367 < uint64(s) {
		goto aS
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = s
v:
	by = *(*int64)(unsafe.Add(b, uint32(a)+2824))
	if 1 < uint64(by+-1) {
		goto aT
	}
	dI = *(*float64)(unsafe.Add(b, uint32(a)+2816))
	dJ = float64(0)
	if base.F64_gt(dI, dJ)|base.F64_lt(dI, dJ) != 1 {
		goto w
	}
	goto e
ag:
	if r&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[152]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[151]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[152]))) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[151]))) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto g
u:
	bx = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = bx
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = bx
	goto v
aS:
	if s&4398046511104 != 0 {
		aN = a + 2816
		*(*int64)(unsafe.Add(b, uint32(aN)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(aN))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(s)), float64(2.251799813685248e+15))
		goto v
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = int64(uint64(s)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2816)) = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto v
w:
	gq = *(*int64)(unsafe.Add(b, uint32(a)+3160))
	aD = gq
	Q = g
	goto ai
aT:
	if by == 0 {
		goto w
	}
	gn = *(*int64)(unsafe.Add(b, uint32(a)+2824))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = gn
	gp = *(*int64)(unsafe.Add(b, uint32(a)+2816))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = gp
	en = Fn10003(m, a+2000)
	b = m.M
	if en != 0 {
		goto e
	}
	goto w
az:
	gB = *(*int64)(unsafe.Add(b, uint32(a)+2944))
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = gB
	gC = *(*int64)(unsafe.Add(b, uint32(a)+2952))
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = gC
	Fn9073(m, a+5328, a+1792)
	b = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	goto aA
aB:
	dL = float64(1)
	goto aC
aD:
	*(*uint16)(unsafe.Add(b, uint32(j)+6)) = uint16(aX)
	goto aE
aF:
	*(*uint16)(unsafe.Add(b, uint32(p)+6)) = uint16(aZ)
	goto aG
r:
	cw = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[152]))) = cw
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[151]))) = cw
	goto s
q:
	hc = *(*int64)(unsafe.Add(b, uint32(a)+3192))
	if hc != 0 {
		goto aU
	}
	kb = *(*float64)(unsafe.Add(b, uint32(a)+3184))
	if base.I32_trunc_sat_f64_u(kb) == 0 {
		goto aV
	}
aU:
	Fn10117(m)
	b = m.M
	hd = *(*int64)(unsafe.Add(b, uint32(a)+3184))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = hd
	he = *(*int64)(unsafe.Add(b, uint32(a)+3192))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = he
	Fn9116(m, a+5328, a+1520)
	b = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
aV:
	hf = *(*int64)(unsafe.Add(b, uint32(a)+2968))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = hf
	hg = *(*int64)(unsafe.Add(b, uint32(a)+2960))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = hg
	Fn8778(m, a+2352, a+1504)
	b = m.M
	bX = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	if 1 < uint64(bX+-1) {
		goto aW
	}
	dQ = *(*float64)(unsafe.Add(b, uint32(a)+2352))
	dR = float64(0)
	if base.F64_gt(dQ, dR)|base.F64_lt(dQ, dR) == 1 {
		goto R
	}
S:
	hn = *(*int64)(unsafe.Add(b, uint32(a)+2960))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = hn
	ho = *(*int64)(unsafe.Add(b, uint32(a)+2968))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = ho
	Fn8891(m, a+5328, a+1408)
	b = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
aX:
	hp = *(*int64)(unsafe.Add(b, uint32(a)+2944))
	*(*int64)(unsafe.Add(b, uint32(a)+3232)) = hp
	hq = *(*int64)(unsafe.Add(b, uint32(a)+2952))
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = hq
	kc = *(*float64)(unsafe.Add(b, uint32(a)+3232))
	a3 = base.I32_trunc_sat_f64_u(kc)
	P = d + a3
	a4 = *(*int32)(unsafe.Add(b, uint32(P)))
	if a4 < 1 {
		ab = o
		W = k
		goto aY
	}
	hr = int64(*(*uint32)(unsafe.Add(b, uint32(a)+3272)))
	a5 = a4
	K = 0
	J = o
	as = hr
	G = k
	ah = d
aZ:
	if uint32(a5) <= uint32(K) {
		goto x
	}
	eY = *(*int32)(unsafe.Add(b, uint32(P)+8))
	if uint32(eY) <= uint32(K) {
		goto x
	}
	eZ = *(*int32)(unsafe.Add(b, uint32(P)+4))
	v = *(*int64)(unsafe.Add(b, uint32(ah+eZ)))
	if v == 0 {
		goto x
	}
	if 18444492273895866367 < uint64(v) {
		goto a0
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[152]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[151]))) = v
y:
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = b3
	hs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(b, uint32(a)+3200)) = hs
	if base.I32_wrap_i64(b3) != 0 {
		goto a1
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2320)) = base.F64_convert_i32_u(a3)
	b4 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = b4
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = b4
	ht = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = ht
	Fn9424(m, a+5328, a+1392, K)
	b = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	hu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = hu
	hv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(b, uint32(a)+3200)) = hv
a1:
	hw = *(*int64)(unsafe.Add(b, uint32(a)+3200))
	*(*int64)(unsafe.Add(b, uint32(a)+3216)) = hw
	at = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3184)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = at
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+3208))
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = b5
	L = base.I32_wrap_i64(b5)
	if uint32(L+-80) < 12 {
		ca = at
		goto T
	}
	kd = *(*float64)(unsafe.Add(b, uint32(a)+3200))
	b6 = 0
	if L == 72 {
		U = b6
		goto z
	}
	if L == 195 {
		U = b6
		goto z
	}
	hx = *(*int64)(unsafe.Add(b, uint32(a)+3200))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = hx
	hy = *(*int64)(unsafe.Add(b, uint32(a)+3208))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = hy
	Fn9115(m, a+5328, a+1376)
	b = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = b7
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(b, uint32(a)+3184)) = b8
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = b8
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = b7
	Fn10116(m, a+1360)
	b = m.M
	ke = *(*float64)(unsafe.Add(b, uint32(a)+3184))
	a6 = base.I32_trunc_sat_f64_u(ke)
	au = *(*int64)(unsafe.Add(b, uint32(a)+3192))
	b9 = au & 4294967295
	if b9 != 0 {
		goto a2
	}
	if a6 == 0 {
		U = au
		goto z
	}
a2:
	hz = *(*int64)(unsafe.Add(b, uint32(a)+3192))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = hz
	hA = *(*int64)(unsafe.Add(b, uint32(a)+3184))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = hA
	Fn9207(m, a+3168, a+1328)
	b = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	a8 = base.B2i32(b9 == 0) | base.B2i32(a6 != 0)
	cl = au
a3:
	if cl != 0 {
		goto a4
	}
	if a8 == 0 {
		goto a5
	}
a4:
	Fn10117(m)
	b = m.M
	hJ = *(*int64)(unsafe.Add(b, uint32(a)+3184))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = hJ
	hK = *(*int64)(unsafe.Add(b, uint32(a)+3192))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = hK
	Fn9116(m, a+5328, a+1248)
	b = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
a5:
	if base.I32_wrap_i64(as) == 6 {
		cn = as
		goto a6
	}
	cm = 6
	fa = Fn10113(m, aR, e)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = cm
	*(*float64)(unsafe.Add(b, uint32(a)+3264)) = base.F64_convert_i32_u(fa)
	cn = cm
a6:
	l = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = l
	co = 4694114412296929280
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = co
	cp = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = cp
	hL = *(*int64)(unsafe.Add(b, uint32(a)+3264))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = hL
	hM = *(*int64)(unsafe.Add(b, uint32(a)+3272))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = hM
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = l
	hN = *(*int64)(unsafe.Add(b, uint32(a)+3168))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = hN
	hO = *(*int64)(unsafe.Add(b, uint32(a)+3176))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = hO
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = cp
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = co
	hP = *(*int64)(unsafe.Add(b, uint32(a)+2960))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = hP
	hQ = *(*int64)(unsafe.Add(b, uint32(a)+2968))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = hQ
	Fn6191(m, a+5328, a+1232, e, a+1216, a+1200, a+1184, a+1168, a+1152)
	b = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	hR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[152])))
	kh = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[151])))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[151]))) = J
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[152]))) = G
	if 1 < uint64(G+-1) {
		goto a7
	}
	dT = float64(0)
	if base.F64_gt(J, dT)|base.F64_lt(J, dT) != 1 {
		goto A
	}
	aa = J
	V = G
U:
	a9 = K + 1
	ba = *(*int32)(unsafe.Add(b, uint32(P)))
	if a9 < ba {
		a5 = ba
		K = a9
		J = aa
		as = cn
		G = V
		ah = ah + 8
		goto aZ
	}
	ab = aa
	W = V
aY:
	hU = *(*int64)(unsafe.Add(b, uint32(a)+2968))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = hU
	hV = *(*int64)(unsafe.Add(b, uint32(a)+2960))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = hV
	Fn8778(m, a+2208, a+1120)
	b = m.M
	cq = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	if 1 < uint64(cq+-1) {
		goto a8
	}
	dU = *(*float64)(unsafe.Add(b, uint32(a)+2208))
	dV = float64(0)
	if base.F64_gt(dU, dV)|base.F64_lt(dU, dV) == 1 {
		goto V
	}
W:
	h4 = *(*int64)(unsafe.Add(b, uint32(a)+2960))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = h4
	h5 = *(*int64)(unsafe.Add(b, uint32(a)+2968))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = h5
	Fn8891(m, a+5328, a+1024)
	b = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	h6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = h6
	h7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(b, uint32(a)+3232)) = h7
a9:
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[151]))) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[152]))) = W
	if 1 < uint64(W+-1) {
		goto ba
	}
	dW = float64(0)
	if base.F64_gt(ab, dW)|base.F64_lt(ab, dW) == 1 {
		Z = dN
		goto O
	}
X:
	cv = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = cv
	*(*int64)(unsafe.Add(b, uint32(l0))) = cv
	m.G0 = a + 5344
	return
aI:
	g5 = *(*int64)(unsafe.Add(b, uint32(a)+3184))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = g5
	g6 = *(*int64)(unsafe.Add(b, uint32(a)+3192))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = g6
	Fn9207(m, a+5328, a+1552)
	b = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	g7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = g7
	g8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = g8
	ka = *(*float64)(unsafe.Add(b, uint32(a)+3184))
	ag = d + base.I32_trunc_sat_f64_u(ka)
	eP = *(*int32)(unsafe.Add(b, uint32(ag)))
	if uint32(eP) < 3 {
		goto B
	}
	eQ = *(*int32)(unsafe.Add(b, uint32(ag)+8))
	if uint32(eQ) <= 2 {
		goto B
	}
	eR = *(*int32)(unsafe.Add(b, uint32(ag)+4))
	u = *(*int64)(unsafe.Add(b, uint32(d+eR)+16))
	if u == 0 {
		goto B
	}
	if 18444492273895866367 < uint64(u) {
		goto bb
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = u
C:
	bW = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	if 1 < uint64(bW+-1) {
		goto bc
	}
	dO = *(*float64)(unsafe.Add(b, uint32(a)+2464))
	dP = float64(0)
	if base.F64_gt(dO, dP)|base.F64_lt(dO, dP) != 1 {
		goto D
	}
	goto q
aJ:
	if t&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[152]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[151]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
		goto s
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[152]))) = int64(uint64(t)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[151]))) = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto s
B:
	bV = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = bV
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = bV
	goto C
bb:
	if u&4398046511104 != 0 {
		a2 = a + 2464
		*(*int64)(unsafe.Add(b, uint32(a2)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(a2))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(u)), float64(2.251799813685248e+15))
		goto C
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = int64(uint64(u)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2464)) = base.F64_convert_i32_u(base.I32_wrap_i64(u))
	goto C
D:
	hb = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	C = i
	bb = a + 3008
	ax = hb
	goto aL
bc:
	if bW == 0 {
		goto D
	}
	g9 = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = g9
	ha = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = ha
	eS = Fn10003(m, a+1536)
	b = m.M
	if eS != 0 {
		goto q
	}
	goto D
R:
	bY = 4691157344493502464
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = bY
	bZ = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = bZ
	hj = *(*int64)(unsafe.Add(b, uint32(a)+2960))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = hj
	hk = *(*int64)(unsafe.Add(b, uint32(a)+2968))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = hk
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = bY
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = bZ
	Fn9303(m, a+5328, a+1472, a+1456, 2102771928)
	b = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = b0
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(b, uint32(a)+3216)) = b1
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = b1
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = b0
	hl = *(*int64)(unsafe.Add(b, uint32(a)+2960))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = hl
	hm = *(*int64)(unsafe.Add(b, uint32(a)+2968))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = hm
	Fn9881(m, a+5328, a+1440, a+1424)
	b = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	goto aX
aW:
	if bX == 0 {
		goto S
	}
	hh = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = hh
	hi = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = hi
	eU = Fn10003(m, a+1488)
	b = m.M
	if eU == 0 {
		goto S
	}
	goto R
x:
	b2 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[152]))) = b2
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[151]))) = b2
	goto y
a0:
	if v&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[152]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[151]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(v)), float64(2.251799813685248e+15))
		goto y
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[152]))) = int64(uint64(v)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[151]))) = base.F64_convert_i32_u(base.I32_wrap_i64(v))
	goto y
Y:
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = ck
	*(*float64)(unsafe.Add(b, uint32(a)+3168)) = dS
	a8 = 0
	cl = cj
	goto a3
b:
	av = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = av
	hG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(b, uint32(a)+3152)) = hG
	if base.I32_wrap_i64(av) != 0 {
		ci = av
		goto bd
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2304)) = base.F64_convert_i32_u(a7)
	cg = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = cg
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = cg
	hH = *(*int64)(unsafe.Add(b, uint32(a)+2304))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = hH
	Fn9424(m, a+5328, a+1344, 0)
	b = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = ch
	hI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(b, uint32(a)+3152)) = hI
	ci = ch
bd:
	kg = *(*float64)(unsafe.Add(b, uint32(a)+3152))
	cj = U
	dS = kg
	ck = ci
	goto Y
E:
	cf = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[152]))) = cf
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[151]))) = cf
	goto b
T:
	if L&-129 != 67 {
		goto be
	}
	cb = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = cb
	cc = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = cc
	hB = *(*int64)(unsafe.Add(b, uint32(a)+3200))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = hB
	hC = *(*int64)(unsafe.Add(b, uint32(a)+3208))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = hC
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = cb
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = cc
	Fn9060(m, a+5328, a+1280, a+1264)
	b = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
bf:
	hF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[152])))
	kf = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[151])))
	cj = ca
	dS = kf
	ck = hF
	goto Y
z:
	if L != 72 {
		ca = U
		goto T
	}
	a7 = base.I32_trunc_sat_f64_u(kd)
	ai = d + a7
	e3 = *(*int32)(unsafe.Add(b, uint32(ai)))
	if e3 == 0 {
		goto E
	}
	e4 = *(*int32)(unsafe.Add(b, uint32(ai)+8))
	if e4 == 0 {
		goto E
	}
	e5 = *(*int32)(unsafe.Add(b, uint32(ai)+4))
	w = *(*int64)(unsafe.Add(b, uint32(d+e5)))
	if w == 0 {
		goto E
	}
	if !(18444492273895866367 < uint64(w)) {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[152]))) = 1
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[151]))) = w
		goto b
	}
	if w&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[152]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[151]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(w)), float64(2.251799813685248e+15))
		goto b
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[152]))) = int64(uint64(w)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[151]))) = base.F64_convert_i32_u(base.I32_wrap_i64(w))
	goto b
be:
	cd = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = cd
	ce = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = ce
	hD = *(*int64)(unsafe.Add(b, uint32(a)+3200))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = hD
	hE = *(*int64)(unsafe.Add(b, uint32(a)+3208))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = hE
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = cd
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = ce
	Fn9878(m, a+5328, a+1312, a+1296)
	b = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	goto bf
A:
	aa = kh
	V = hR
	goto U
a7:
	if G == 0 {
		goto A
	}
	hS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = hS
	hT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = hT
	fc = Fn10003(m, a+1136)
	b = m.M
	if fc != 0 {
		aa = J
		V = G
		goto U
	}
	goto A
V:
	cr = 4691157344493502464
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = cr
	cs = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = cs
	hY = *(*int64)(unsafe.Add(b, uint32(a)+2960))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = hY
	hZ = *(*int64)(unsafe.Add(b, uint32(a)+2968))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = hZ
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = cr
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = cs
	Fn9303(m, a+5328, a+1088, a+1072, 2102771928)
	b = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	ct = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = ct
	cu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(b, uint32(a)+3216)) = cu
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = cu
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = ct
	h0 = *(*int64)(unsafe.Add(b, uint32(a)+2960))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = h0
	h1 = *(*int64)(unsafe.Add(b, uint32(a)+2968))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = h1
	Fn9881(m, a+5328, a+1056, a+1040)
	b = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	h2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = h2
	h3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(b, uint32(a)+3232)) = h3
	goto a9
a8:
	if cq == 0 {
		goto W
	}
	hW = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = hW
	hX = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = hX
	fd = Fn10003(m, a+1104)
	b = m.M
	if fd == 0 {
		goto W
	}
	goto V
ba:
	if W == 0 {
		goto X
	}
	h8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = h8
	h9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = h9
	fh = Fn10003(m, a+1008)
	b = m.M
	if fh != 0 {
		Z = dN
		goto O
	}
	goto X
Z:
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = cN
	*(*float64)(unsafe.Add(b, uint32(a)+3120)) = dY
	be = 0
	cP = cO
	goto aN
c:
	aA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = aA
	ip = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = ip
	if base.I32_wrap_i64(aA) != 0 {
		cM = aA
		goto bg
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2448)) = base.F64_convert_i32_u(bd)
	cK = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = cK
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = cK
	iq = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = iq
	Fn9424(m, a+5328, a+944, 0)
	b = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	cL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = cL
	ir = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = ir
	cM = cL
bg:
	kk = *(*float64)(unsafe.Add(b, uint32(a)+3104))
	cN = cM
	dY = kk
	cO = X
	goto Z
F:
	cJ = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[152]))) = cJ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[151]))) = cJ
	goto c
Q:
	if N&-129 != 67 {
		goto bh
	}
	cF = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = cF
	cG = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = cG
	ik = *(*int64)(unsafe.Add(b, uint32(a)+3168))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = ik
	il = *(*int64)(unsafe.Add(b, uint32(a)+3176))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = il
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = cF
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = cG
	Fn9060(m, a+5328, a+880, a+864)
	b = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
bi:
	io = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[152])))
	kj = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[151])))
	cN = io
	dY = kj
	cO = cE
	goto Z
t:
	if N != 72 {
		cE = X
		goto Q
	}
	bd = base.I32_trunc_sat_f64_u(dX)
	aj = d + bd
	fl = *(*int32)(unsafe.Add(b, uint32(aj)))
	if fl == 0 {
		goto F
	}
	fm = *(*int32)(unsafe.Add(b, uint32(aj)+8))
	if fm == 0 {
		goto F
	}
	fn = *(*int32)(unsafe.Add(b, uint32(aj)+4))
	x = *(*int64)(unsafe.Add(b, uint32(d+fn)))
	if x == 0 {
		goto F
	}
	if !(18444492273895866367 < uint64(x)) {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[152]))) = 1
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[151]))) = x
		goto c
	}
	if x&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[152]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[151]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(x)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[152]))) = int64(uint64(x)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[151]))) = base.F64_convert_i32_u(base.I32_wrap_i64(x))
	goto c
bh:
	cH = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = cH
	cI = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = cI
	im = *(*int64)(unsafe.Add(b, uint32(a)+3168))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = im
	in = *(*int64)(unsafe.Add(b, uint32(a)+3176))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = in
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = cH
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = cI
	Fn9878(m, a+5328, a+912, a+896)
	b = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	goto bi
aR:
	if k == 0 {
		O = C
		k = aB
		S = H
		o = aJ
		goto p
	}
	iA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = iA
	iB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = iB
	fu = Fn10003(m, a+736)
	b = m.M
	if fu == 0 {
		O = C
		k = aB
		S = H
		o = aJ
		goto p
	}
	i = C
	T = H
	goto P
h:
	c5 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[152]))) = c5
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[151]))) = c5
	goto i
M:
	iM = *(*int64)(unsafe.Add(b, uint32(a)+3160))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = iM
	iN = *(*int64)(unsafe.Add(b, uint32(a)+3152))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = iN
	Fn9207(m, a+3120, a+656)
	b = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	iO = *(*int64)(unsafe.Add(b, uint32(a)+3128))
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = iO
	iP = *(*int64)(unsafe.Add(b, uint32(a)+3120))
	*(*int64)(unsafe.Add(b, uint32(a)+3136)) = iP
	iQ = *(*int64)(unsafe.Add(b, uint32(a)+3152))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = iQ
	iR = *(*int64)(unsafe.Add(b, uint32(a)+3160))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = iR
	Fn9207(m, a+5328, a+640)
	b = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	iS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[152])))
	kn = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[151])))
	bi = base.B2i32(cZ == 0) | base.B2i32(bf != 0)
	dg = iS
	d1 = kn
	dh = aF
	goto ap
K:
	if q&-129 != 67 {
		goto bj
	}
	c1 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = c1
	c2 = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = c2
	iH = *(*int64)(unsafe.Add(b, uint32(a)+3168))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = iH
	iI = *(*int64)(unsafe.Add(b, uint32(a)+3176))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = iI
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = c1
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = c2
	Fn9060(m, a+5328, a+592, a+576)
	b = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
bk:
	iL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[152])))
	km = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[151])))
	aH = iL
	d0 = km
	c8 = c0
	goto al
aj:
	if y&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[152]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[151]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(y)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[152]))) = int64(uint64(y)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[151]))) = base.F64_convert_i32_u(base.I32_wrap_i64(y))
	goto i
bj:
	c3 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = c3
	c4 = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = c4
	iJ = *(*int64)(unsafe.Add(b, uint32(a)+3168))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = iJ
	iK = *(*int64)(unsafe.Add(b, uint32(a)+3176))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = iK
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = c3
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = c4
	Fn9878(m, a+5328, a+624, a+608)
	b = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	goto bk
j:
	dd = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[152]))) = dd
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[151]))) = dd
	goto k
am:
	if q&-129 != 67 {
		goto bl
	}
	c9 = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = c9
	da = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = da
	iX = *(*int64)(unsafe.Add(b, uint32(a)+3168))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = iX
	iY = *(*int64)(unsafe.Add(b, uint32(a)+3176))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = iY
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = c9
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = da
	Fn9060(m, a+5328, a+528, a+512)
	b = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	iZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = iZ
	i0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = i0
	goto N
an:
	if z&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[152]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[151]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(z)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[152]))) = int64(uint64(z)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[151]))) = base.F64_convert_i32_u(base.I32_wrap_i64(z))
	goto k
bl:
	db = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = db
	dc = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = dc
	i1 = *(*int64)(unsafe.Add(b, uint32(a)+3168))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = i1
	i2 = *(*int64)(unsafe.Add(b, uint32(a)+3176))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = i2
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = db
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = dc
	Fn9878(m, a+5328, a+560, a+544)
	b = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	i3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = i3
	i4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = i4
	goto N
m:
	dy = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[152]))) = dy
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[151]))) = dy
	goto n
l:
	jo = *(*int64)(unsafe.Add(b, uint32(a)+3064))
	if jo != 0 {
		goto bm
	}
	if am == 0 {
		goto bn
	}
bm:
	Fn10117(m)
	b = m.M
	jp = *(*int64)(unsafe.Add(b, uint32(a)+3056))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = jp
	jq = *(*int64)(unsafe.Add(b, uint32(a)+3064))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = jq
	Fn9116(m, a+5328, a+384)
	b = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
bn:
	jr = *(*int64)(unsafe.Add(b, uint32(a)+3088))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = jr
	js = *(*int64)(unsafe.Add(b, uint32(a)+3096))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = js
	Fn10157(m, a+5328, a+368, 622144, 5198928)
	b = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	dn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = dn
	do = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = do
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = do
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = dn
	Fn10157(m, a+5328, a+352, 139696, 5199000)
	b = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	dp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(b, uint32(a)+3080)) = dp
	dq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(b, uint32(a)+3072)) = dq
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = dq
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = dp
	fY = Fn10129(m, a+336, 123752, 5)
	b = m.M
	if fY != 0 {
		goto bo
	}
	jt = *(*int64)(unsafe.Add(b, uint32(a)+3088))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = jt
	ju = *(*int64)(unsafe.Add(b, uint32(a)+3096))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = ju
	Fn10157(m, a+5328, a+320, 622144, 5199072)
	b = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	dr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = dr
	ds = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = ds
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = ds
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = dr
	Fn10157(m, a+3040, a+304, 139696, 5199144)
	b = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	jv = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = jv
	jw = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = jw
	f1 = Fn10129(m, a+288, 5712, 6)
	b = m.M
	if f1 == 0 {
		g = Q
		goto d
	}
bo:
	jx = *(*int64)(unsafe.Add(b, uint32(a)+3256))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = jx
	jy = *(*int64)(unsafe.Add(b, uint32(a)+3248))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = jy
	Fn8778(m, a+2624, a+272)
	b = m.M
	dt = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	if 1 < uint64(dt+-1) {
		goto bp
	}
	d4 = *(*float64)(unsafe.Add(b, uint32(a)+2624))
	d5 = float64(0)
	if base.F64_gt(d4, d5)|base.F64_lt(d4, d5) == 1 {
		goto G
	}
aa:
	jJ = *(*int64)(unsafe.Add(b, uint32(a)+3248))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = jJ
	jK = *(*int64)(unsafe.Add(b, uint32(a)+3256))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = jK
	jL = *(*int64)(unsafe.Add(b, uint32(a)+3136))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = jL
	jM = *(*int64)(unsafe.Add(b, uint32(a)+3144))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = jM
	Fn8871(m, a+5328, a+160, a+144)
	b = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	jN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = jN
	jO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = jO
	g = Q
	goto d
au:
	ji = *(*int64)(unsafe.Add(b, uint32(a)+3056))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = ji
	jj = *(*int64)(unsafe.Add(b, uint32(a)+3064))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = jj
	Fn9207(m, a+5328, a+416)
	b = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	jk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = jk
	jl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = jl
	fR = *(*int32)(unsafe.Add(b, uint32(an)))
	if uint32(fR) < 3 {
		goto H
	}
	fS = *(*int32)(unsafe.Add(b, uint32(an)+8))
	if uint32(fS) <= 2 {
		goto H
	}
	fT = *(*int32)(unsafe.Add(b, uint32(an)+4))
	B = *(*int64)(unsafe.Add(b, uint32(d+fT)+16))
	if B == 0 {
		goto H
	}
	if 18444492273895866367 < uint64(B) {
		goto bq
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = B
I:
	dm = *(*int64)(unsafe.Add(b, uint32(a)+2696))
	if 1 < uint64(dm+-1) {
		goto br
	}
	d2 = *(*float64)(unsafe.Add(b, uint32(a)+2688))
	d3 = float64(0)
	if base.F64_gt(d2, d3)|base.F64_lt(d2, d3) != 1 {
		R = h
		goto o
	}
	goto l
av:
	if A&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[152]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[151]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(A)), float64(2.251799813685248e+15))
		goto n
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[152]))) = int64(uint64(A)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[151]))) = base.F64_convert_i32_u(base.I32_wrap_i64(A))
	goto n
H:
	dl = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = dl
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = dl
	goto I
bq:
	if B&4398046511104 != 0 {
		bm = a + 2688
		*(*int64)(unsafe.Add(b, uint32(bm)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(bm))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(B)), float64(2.251799813685248e+15))
		goto I
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = int64(uint64(B)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2688)) = base.F64_convert_i32_u(base.I32_wrap_i64(B))
	goto I
br:
	if dm == 0 {
		R = h
		goto o
	}
	jm = *(*int64)(unsafe.Add(b, uint32(a)+2696))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = jm
	jn = *(*int64)(unsafe.Add(b, uint32(a)+2688))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = jn
	fU = Fn10003(m, a+400)
	b = m.M
	if fU == 0 {
		R = h
		goto o
	}
	goto l
G:
	du = *(*int64)(unsafe.Add(b, uint32(a)+3256))
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = du
	dv = *(*int64)(unsafe.Add(b, uint32(a)+3248))
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = dv
	dw = 4676515423024316416
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = dw
	dx = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = dx
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = dv
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = du
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = dw
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = dx
	Fn9303(m, a+3024, a+240, a+224, -130334799)
	b = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	jB = *(*int64)(unsafe.Add(b, uint32(a)+3024))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = jB
	jC = *(*int64)(unsafe.Add(b, uint32(a)+3032))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = jC
	jD = *(*int64)(unsafe.Add(b, uint32(a)+3248))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = jD
	jE = *(*int64)(unsafe.Add(b, uint32(a)+3256))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = jE
	jF = *(*int64)(unsafe.Add(b, uint32(a)+3136))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = jF
	jG = *(*int64)(unsafe.Add(b, uint32(a)+3144))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = jG
	Fn9870(m, a+5328, a+208, a+192, a+176)
	b = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	jH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = jH
	jI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = jI
	g = Q
	goto d
bp:
	if dt == 0 {
		goto aa
	}
	jz = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = jz
	jA = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = jA
	f2 = Fn10003(m, a+256)
	b = m.M
	if f2 == 0 {
		goto aa
	}
	goto G
	goto G
}
