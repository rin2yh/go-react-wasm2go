package p93

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p92"
	"unsafe"
)

func Fn3000(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, ai, e2, e3, e4, e5, e6, e7, e8, e9, bu, fa, fb, fc, fd, fe int64
	var ff, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu int64
	var fv, aJ, bv, bw, fw, fx, fy, fz, aK, fA, fB, fC, fD, fE, aL, bx int64
	var ax, by, fF, fG, bz, fH, fI, bA, bB, fJ, fK, fL, fM, fN, fO, bC int64
	var bD, fP, fQ, bE, fR, fS, fT, fU, bF, aM, fV, fW, fX, fY, bG, bH int64
	var fZ, f0, bI, bJ, bK, bL, bM, f1, f2, f3, f4, f5, f6, f7, f8, f9 int64
	var aN, bN, bO, ga, gb, gc, gd, bP, bQ, ge, gf, bR, bS, bT, bU, bV int64
	var gg, gh, gi, gj, gk, gl, gm, gn, gp, bW, bX, G, bY, gq, gr, gs int64
	var bZ, b0, aO, b1, b2, gt, gu, b3, b4, s, b5, b6, t, gv, gw, gx int64
	var gy, u, b7, b8, gz, gA, b9, ca, gB, cb, gC, cc, aP, aQ, cd, gD int64
	var gE, ce, cf, aR, cg, ay, v, aS, ch, gF, gG, ci, gH, gI, gJ, gK int64
	var gL, gM, cj, ck, gN, gO, gP, gQ, cl, cm, gR, gS, gT, gU, cn, co int64
	var gV, gW, gX, gY, cp, cq, gZ, cr, g0, g1, g2, w, cs, ct, g3, cu int64
	var g4, g5, g6, aT, g7, g8, cv, g9, ha, hb, hc, hd, he, aU, cw, cx int64
	var hf, hg, hh, hi, cy, x, cz, cA, hj, hk, hl, hm, hn, y, ho, hp int64
	var cB, cC, hq, hr, aV, aW, cD, cE, hs, ht, hu, hv, hw, hx, hy, hz int64
	var hA, hB, hC, hD, hE, cF, cG, hF, hG, hH, hI, az, hJ, hK, hL, hM int64
	var hN, hO, hP, cH, hQ, hR, hS, hT, hU, hV, hW, hX, hY, hZ, h0, h1 int64
	var h2, h3, aX, cI, cJ, h4, h5, cK, cL, z, h6, h7, A, cM, cN, h8 int64
	var h9, cO, cP, ia, cQ, ib, ic, id, aA, cR, ie, ig, ih, H, cS, cT int64
	var cU, cV, ii, aY, cW, ij, aZ, cX, cY, cZ, ik, a0, il, im, in, io int64
	var ip, iq, aB, ir, is, it, iu, iv, iw, c0, ix, iy, iz, iA, iB, iC int64
	var iD, B, c1, c2, iE, iF, iG, iH, iI, iJ, iK, iL, iM, iN, iO, iP int64
	var iQ, iR, iS, iT, a1, a2, c3, c4, c5, c6, c7, c8, iU, iV, iW, iX int64
	var c9, da, iY, iZ, i0, i1, i2, i3, i4, i5, i6, i7, db, dc, dd, de int64
	var i8, i9, ja, jb, df, jc, jd, je, jf, jg, jh, ji, dg, dh, di, dj int64
	var dk, dl, jj, jk, jl, dm, jm, jn, jo, jp, jq, jr, js, jt, ju, jv int64
	var jw, dn, do, dp, dq, dr, ds, dt, C, du, dv, jx, jy, jz, dw, dx int64
	var jA, jB, jC, jD, dy, jE, jF, I, jG, jH, jI, jJ, jK, jL, jM, jN int64
	var jO, jP, jQ, jR, jS, jT, jU, jV, jW, jX, jY, jZ, j0, j1, j2, j3 int64
	var dz int64
	var j4, b, dA, aj, j5, j6, dB, a3, a4, a5, dC, dD, j7, a6, j8, aC int32
	var j9, ka, kb, kc, kd, ke, dE, kf, kg, kh, ki, kj, kk, kl, km, kn int32
	var a7, ko, a8, kp, dF, kq, kr, ks, kt, dG, ku, dH, kv, kw, kx, ky int32
	var kz, kA, a9, dI, dJ, dK, J, kB, dL, dM, kC, dN, kD, aD, dO, ba int32
	var aE, l, K, L, N, dP, dQ, kE, kF, kG, kH, kI, bb, dR, dS, dT int32
	var O, kJ, dU, dV, kK, dW, kL, P, Q, R, S, kM, bc, kN, dX, kO int32
	var kP, kQ, n, dY, dZ, d0, T, D, d1, g, kR, kS, d, d2, bd, kT int32
	var o, p, q, e, kU, kV, d3, kW, kX, d4, kY, be, kZ, k0, k1, d5 int32
	var k2, k3, ak, al, k4, d6, bf, U, k5, k6, k7, d7, d8, k8, k9, la int32
	var lb, lc, ld, le, lf, lg, lh, d9, li, ea, lj, lk, ll, eb, ec, lm int32
	var ed, ee, ef, ln, lo, am, h, bg, lp, lq, j, eg, bh, lr, ls, lt int32
	var lu, lv, lw, bi, lx, ly, lz, eh, lA, lB, aF, lC, lD, lE, ei, bj int32
	var ej, ek, lF, lG, lH, el, lI, lJ, lK, lL, lM, lN, em, V, lO, en int32
	var lP, lQ, lR, lS, lT, lU, eo, an, r, ep, W, bk, f, lV, lW, eq int32
	var lX, lY, er, lZ, bl, l2, l3, l4, es, et, l5, l6, ao, ap, l7, l8 int32
	var l9, ma, mb, eu, ev, mc, ew, ex, ey, md, bm, me, mf, bn, aG, mg int32
	var bo, mh, mi, mj, ez, mk, E, F, ml, eA, aq, ar, as, X, at, mm int32
	var mn, mo, mp, mq, mr, ms, mt, mu, mv, mw, mx, my, aH, aI, eB, mz int32
	var bp, bq, eC, mA, mB, mC, eD, Y, mD, eE, eF, mE, eG, mF, mG, mH int32
	var mI, k, eH, eI, br, mJ, mK, mL, mM, mN, mO, Z, aa, ab, ac, ad int32
	var ae, af, ag, au, mP, eJ, mQ, eK, eL, mR, mS int32
	var eM, mT, bs, eN, eO, mU, mV, eP, bt, eQ, eR, eS, mW, mX, mY, mZ float64
	var i, m0, eT, eU, m1, m2, m3, m4, eV, eW, m5, eX, m6, m7, m8, m9 float64
	var na, eY, eZ, nb, av, aw, nc, nd, e0, e1, ne, nf, ng, nh, ni, nj float64
	var ah float64
	_, _ = ka, kR
	c = 0
	j4 = m.G0
	b = j4 - 3200
	m.G0 = b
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
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = c
	dA = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if dA != 0 {
		goto ac
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	j5 = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	if 1 <= j5 {
		goto ad
	}
	aJ = -2251799813685248
ae:
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = int64(uint64(aJ)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2704)) = base.F64_convert_i32_u(base.I32_wrap_i64(aJ))
I:
	bv = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = bv
	Fn10157(m, b+3168, b+2072, 621496, 4791984)
	a = m.M
	km = m.ExcPending
	if km != 0 {
		goto a
	}
	fw = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = fx
	kn = Fn10129(m, b+2056, 637464, 9)
	a = m.M
	if kn != 0 {
		goto af
	}
	a7 = 0
	P = aj
	Q = a7
	R = a7
	S = a7
b:
	bW = 4680770533023809536
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = bW
	bX = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = bX
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = G
	bY = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = G
	Fn9121(m, b+2704, b+1592, b+1576, b+1560)
	a = m.M
	kM = m.ExcPending
	if kM != 0 {
		goto a
	}
	gq = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	mY = *(*float64)(unsafe.Add(a, uint32(b)+2704))
	bc = 0
	kN = *(*int32)(unsafe.Add(a, _consts[0]))
	dX = Fn10106(m, bc, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kN+dX))) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = base.F64_convert_i32_u(dX)
	gr = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = gs
	Fn10157(m, b+2704, b+1544, 127048, 4792560)
	a = m.M
	kO = m.ExcPending
	if kO != 0 {
		goto a
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = bZ
	Fn10157(m, b+2704, b+1528, 622128, 4792632)
	a = m.M
	kP = m.ExcPending
	if kP != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = aO
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = b1
	b2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = b1
	if base.I32_wrap_i64(aO) == 72 {
		goto ag
	}
	gt = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = gu
	Fn9115(m, b+2704, b+1512)
	a = m.M
	kQ = m.ExcPending
	if kQ != 0 {
		goto a
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = b3
	Fn10116(m, b+1496)
	a = m.M
ag:
	mZ = *(*float64)(unsafe.Add(a, uint32(b)+3136))
	n = P
	s = gq
	i = mY
	dY = Q
	dZ = R
	d0 = S
	T = 0
	D = base.I32_trunc_sat_f64_u(mZ)
	d1 = bc
ah:
	b5 = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(b5) {
		goto ai
	}
	b6 = b5
aj:
	g = l1 + 64
	kR = 0
	kS = *(*int32)(unsafe.Add(a, _consts[1]))
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	d2 = d + n
	bd = d + D
	kT = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	o = dY
	p = dZ
	q = d0
	e = d1
i:
	kU = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	switch kU + -3 {
	case 0:
		ed = p
		ee = q
		ef = e
		goto ak
	case 1:
		an = o
		r = p
		ep = q
		W = e
		goto J
	default:
	}
	kV = *(*int32)(unsafe.Add(a, uint32(b)+3144))
	if kV != 72 {
		goto al
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if d3 <= e {
		aq = o
		ar = p
		as = q
		X = T
		at = e
		goto d
	}
	if uint32(d3) <= uint32(e) {
		goto j
	}
	kW = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	if uint32(kW) <= uint32(e) {
		goto j
	}
	kX = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	t = *(*int64)(unsafe.Add(a, uint32(d+kX+e<<3)))
	if t == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(t) {
		goto am
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = t
k:
	ca = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = ca
	gB = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = gB
	if base.I32_wrap_i64(ca) != 0 {
		goto an
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = base.F64_convert_i32_u(D)
	cb = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = cb
	gC = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = gC
	Fn9424(m, b+3040, b+1448, e)
	a = m.M
	k3 = m.ExcPending
	if k3 != 0 {
		goto a
	}
an:
	ak = e + 1
l:
	cc = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = cc
	aP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = aQ
	al = base.I32_wrap_i64(aQ)
	if uint32(al+-80) < 12 {
		aS = aP
		goto K
	}
	m1 = *(*float64)(unsafe.Add(a, uint32(b)+3056))
	cd = 0
	if al == 72 {
		ay = cd
		goto L
	}
	if al == 195 {
		ay = cd
		goto L
	}
	gD = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = gE
	Fn9115(m, b+2704, b+1432)
	a = m.M
	k4 = m.ExcPending
	if k4 != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = ce
	Fn10116(m, b+1416)
	a = m.M
	m2 = *(*float64)(unsafe.Add(a, uint32(b)+3040))
	d6 = base.I32_trunc_sat_f64_u(m2)
	aR = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	cg = aR & 4294967295
	if cg != 0 {
		goto M
	}
	if d6 != 0 {
		goto M
	}
	ay = aR
L:
	if al != 72 {
		aS = ay
		goto K
	}
	bf = base.I32_trunc_sat_f64_u(m1)
	U = d + bf
	k5 = *(*int32)(unsafe.Add(a, uint32(U)))
	if k5 == 0 {
		goto m
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if k6 == 0 {
		goto m
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	v = *(*int64)(unsafe.Add(a, uint32(d+k7)))
	if v == 0 {
		goto m
	}
	if 18444492273895866367 < uint64(v) {
		goto ao
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = v
n:
	cq = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = cq
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = gZ
	if base.I32_wrap_i64(cq) != 0 {
		goto ap
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = base.F64_convert_i32_u(bf)
	cr = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = cr
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = g0
	Fn9424(m, b+2976, b+1400, 0)
	a = m.M
	le = m.ExcPending
	if le != 0 {
		goto a
	}
ap:
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = g2
	lf = *(*int32)(unsafe.Add(a, uint32(U)))
	if uint32(lf) < 2 {
		goto o
	}
	lg = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if uint32(lg) <= 1 {
		goto o
	}
	lh = *(*int32)(unsafe.Add(a, uint32(U)+4))
	w = *(*int64)(unsafe.Add(a, uint32(d+lh)+8))
	if w == 0 {
		goto o
	}
	if 18444492273895866367 < uint64(w) {
		goto aq
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = w
p:
	ct = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = ct
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = g3
	if base.I32_wrap_i64(ct) != 0 {
		goto ar
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = base.F64_convert_i32_u(bf)
	cu = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = cu
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = g4
	Fn9424(m, b+2944, b+1384, 1)
	a = m.M
	li = m.ExcPending
	if li != 0 {
		goto a
	}
ar:
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = g6
	aT = ay
N:
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = g8
	ea = 0
	cv = aT
as:
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = ha
	if cv != 0 {
		goto at
	}
	if ea == 0 {
		goto au
	}
at:
	Fn10117(m)
	a = m.M
	hb = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = hc
	Fn9116(m, b+2704, b+1208)
	a = m.M
	lj = m.ExcPending
	if lj != 0 {
		goto a
	}
au:
	hd = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = he
	Fn10157(m, b+2704, b+1192, 623648, 4792704)
	a = m.M
	lk = m.ExcPending
	if lk != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = aU
	cw = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = cw
	cx = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = cw
	if base.I32_wrap_i64(aU) == 72 {
		goto av
	}
	hf = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = hg
	Fn9115(m, b+2928, b+1176)
	a = m.M
	ll = m.ExcPending
	if ll != 0 {
		goto a
	}
	hh = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = hi
	Fn10116(m, b+1160)
	a = m.M
av:
	m3 = *(*float64)(unsafe.Add(a, uint32(b)+2944))
	eb = base.I32_trunc_sat_f64_u(m3)
	ec = 0
	lm = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if lm != 3 {
		am = eb
		h = ec
		bg = ak
		goto aw
	}
	ed = eb
	ee = ec
	ef = ak
ak:
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = 0
	ln = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if ln != 0 {
		goto ax
	}
	lo = 0
	*(*int32)(unsafe.Add(a, _consts[3])) = lo
	am = ed
	h = ee
	bg = ef
aw:
	lp = *(*int32)(unsafe.Add(a, uint32(b)+2952))
	if lp != 72 {
		goto ay
	}
	lq = *(*int32)(unsafe.Add(a, uint32(d+am)))
	if lq <= h {
		goto q
	}
	j = b + 2880
	eg = *(*int32)(unsafe.Add(a, _consts[0]))
	bh = eg + am
	lr = *(*int32)(unsafe.Add(a, uint32(bh)))
	if uint32(lr) <= uint32(h) {
		goto az
	}
	ls = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	if uint32(h) < uint32(ls) {
		goto aA
	}
az:
	cy = 0
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = cy
	*(*int64)(unsafe.Add(a, uint32(j))) = cy
e:
	lu = *(*int32)(unsafe.Add(a, uint32(b)+2888))
	if lu != 0 {
		goto aB
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = base.F64_convert_i32_u(am)
	cA = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cA
	hj = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = hj
	Fn9424(m, b+2704, b+296, h)
	a = m.M
	lv = m.ExcPending
	if lv != 0 {
		goto a
	}
	hk = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = hl
aB:
	aF = h + 1
r:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aV
	Fn10157(m, b+2704, b+280, 594416, 4792776)
	a = m.M
	lC = m.ExcPending
	if lC != 0 {
		goto a
	}
	cD = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cD
	Fn10157(m, b+2864, b+264, 183536, 4792848)
	a = m.M
	lD = m.ExcPending
	if lD != 0 {
		goto a
	}
	hs = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ht
	Fn10157(m, b+2704, b+248, 97528, 4792920)
	a = m.M
	lE = m.ExcPending
	if lE != 0 {
		goto a
	}
	hu = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = hu
	m5 = *(*float64)(unsafe.Add(a, uint32(b)+2704))
	*(*float64)(unsafe.Add(a, uint32(b)+2848)) = m5
	ei = 0
	bj = *(*int32)(unsafe.Add(a, _consts[0]))
	ej = Fn10106(m, ei, 2)
	a = m.M
	ek = bj + ej
	*(*int32)(unsafe.Add(a, uint32(ek))) = ei
	hv = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = hw
	Fn10157(m, b+2832, b+232, 623672, 4792992)
	a = m.M
	lF = m.ExcPending
	if lF != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = 72
	eX = base.F64_convert_i32_u(ej)
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = eX
	hx = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = hy
	Fn9920(m, b+2400, b+216)
	a = m.M
	lG = m.ExcPending
	if lG != 0 {
		goto a
	}
	hz = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = hC
	Fn9212(m, b+2704, b+200, b+184)
	a = m.M
	lH = m.ExcPending
	if lH != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = eX
	el = 0
	lI = *(*int32)(unsafe.Add(a, _consts[1]))
	lJ = Fn10113(m, lI+8326, el)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = base.F64_convert_i32_u(lJ)
	lK = *(*int32)(unsafe.Add(a, uint32(ek)+12))
	if lK == el {
		goto aC
	}
	hD = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = hE
	Fn10157(m, b+2768, b+168, 97256, 4793208)
	a = m.M
	lL = m.ExcPending
	if lL != 0 {
		goto a
	}
	cF = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cF
	hF = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = hI
	Fn9870(m, b+2784, b+152, b+136, b+120)
	a = m.M
	lM = m.ExcPending
	if lM != 0 {
		goto a
	}
aD:
	m6 = *(*float64)(unsafe.Add(a, uint32(b)+2784))
	hN = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	em = 2
	Fn9120(m, b+2704, em)
	a = m.M
	hO = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = hP
	m7 = *(*float64)(unsafe.Add(a, uint32(b)+2768))
	V = bj + base.I32_trunc_sat_f64_u(m7)
	lO = 195
	*(*uint8)(unsafe.Add(a, uint32(V)+16)) = uint8(lO)
	*(*uint8)(unsafe.Add(a, uint32(V)+17)) = uint8(hN)
	*(*float64)(unsafe.Add(a, uint32(V)+32)) = m6
	*(*int64)(unsafe.Add(a, uint32(V)+24)) = 4688649221031591936
	*(*uint16)(unsafe.Add(a, uint32(V))) = uint16(em)
	en = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[4])))
	if en != 0 {
		goto aE
	}
	lP = Fn10115(m, 637576)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = base.F64_convert_i32_u(lP)
	cH = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cH
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = hS
	Fn9394(m, b+2704, b+56, 2390928, b+40)
	a = m.M
	lQ = m.ExcPending
	if lQ != 0 {
		goto a
	}
aF:
	hT = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = hW
	Fn2999(m, b+2704, b+24, b+8)
	a = m.M
	lR = m.ExcPending
	if lR != 0 {
		goto a
	}
	hX = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(g))) = hY
	Z = 3
	aa = n
	I = s
	ah = i
	ab = o
	ac = am
	ad = aF
	ae = T
	af = D
	ag = bg
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = Z
	jG = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(l1)+168)) = jG
	jH = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(l1)+176)) = jH
	jI = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(l1)+184)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(l1)+192)) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(l1)+200)) = jK
	jL = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(l1)+208)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(l1)+216)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(l1)+224)) = jN
	*(*int64)(unsafe.Add(a, uint32(l1)+240)) = I
	*(*float64)(unsafe.Add(a, uint32(l1)+232)) = ah
	jO = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(l1)+256)) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(l1)+248)) = jP
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(l1)+264)) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(l1)+272)) = jR
	jS = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(l1)+280)) = jS
	jT = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(l1)+288)) = jT
	jU = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(l1)+296)) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(l1)+304)) = jV
	jW = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(l1)+320)) = jW
	jX = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(l1)+312)) = jX
	*(*int32)(unsafe.Add(a, uint32(l1)+384)) = ab
	*(*int32)(unsafe.Add(a, uint32(l1)+380)) = ac
	*(*int32)(unsafe.Add(a, uint32(l1)+376)) = ad
	*(*int32)(unsafe.Add(a, uint32(l1)+372)) = ae
	*(*int32)(unsafe.Add(a, uint32(l1)+368)) = af
	*(*int32)(unsafe.Add(a, uint32(l1)+364)) = ag
	*(*int32)(unsafe.Add(a, uint32(l1)+360)) = aa
	jY = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(l1)+336)) = jY
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(l1)+328)) = jZ
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(l1)+352)) = j0
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(l1)+344)) = j1
	au = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	if au == 0 {
		goto s
	}
	mP = 0
	eJ = *(*int32)(unsafe.Add(a, _consts[5]))
	if eJ == mP {
		goto s
	}
	if uint32(au) < uint32(eJ) {
		goto aG
	}
	mQ = *(*int32)(unsafe.Add(a, _consts[6]))
	eK = int32(uint32(au) >> 5)
	eL = mQ + eK&134217472 + eK&224
	j2 = *(*int64)(unsafe.Add(a, uint32(eL)))
	j3 = *(*int64)(unsafe.Add(a, uint32(eL)+16))
	if j2&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(au)>>4)))%64))&(j3^-1) == 0 {
		goto s
	}
aG:
	mR = *(*int32)(unsafe.Add(a, _consts[7]))
	mS = 1
	*(*uint8)(unsafe.Add(a, uint32(mR+int32(uint32(au)>>9)))) = uint8(mS)
s:
	dz = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dz
	*(*int64)(unsafe.Add(a, uint32(l0))) = dz
O:
	m.G0 = b + 3200
	return
t:
	jE = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(g))) = jF
	Z = 4
	aa = n
	I = s
	ah = i
	ab = an
	ac = r
	ad = aG
	ae = T
	af = D
	ag = W
	goto c
P:
	dy = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dy
	*(*int64)(unsafe.Add(a, uint32(l0))) = dy
	goto O
Q:
	bO = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	if 1 < uint64(bO+-1) {
		goto aH
	}
	eR = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	eS = float64(0)
	if base.F64_gt(eR, eS)|base.F64_lt(eR, eS) == 1 {
		goto R
	}
	P = l
	Q = K
	R = L
	S = N
	goto b
ac:
	e2 = *(*int64)(unsafe.Add(a, uint32(l1)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(l1)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(l1)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(l1)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(l1)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(l1)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(l1)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(l1)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = e9
	bu = *(*int64)(unsafe.Add(a, uint32(l1)+240))
	eM = *(*float64)(unsafe.Add(a, uint32(l1)+232))
	fa = *(*int64)(unsafe.Add(a, uint32(l1)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(l1)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(l1)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(l1)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(l1)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(l1)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(l1)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(l1)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(l1)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(l1)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(l1)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(l1)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(l1)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(l1)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = fn
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+384))
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+380))
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+376))
	dC = *(*int32)(unsafe.Add(a, uint32(l1)+372))
	dD = *(*int32)(unsafe.Add(a, uint32(l1)+368))
	j7 = *(*int32)(unsafe.Add(a, uint32(l1)+364))
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+360))
	switch dA + -1 {
	case 0:
		goto aI
	case 1:
		goto aJ
	case 2, 3:
		n = a6
		s = bu
		i = eM
		dY = a3
		dZ = a4
		d0 = a5
		T = dC
		D = dD
		d1 = j7
		goto ah
	case 4:
		goto aK
	case 5:
		goto aL
	default:
	}
	j8 = m.G0
	aC = j8 - 16
	m.G0 = aC
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = 33554495
	*(*int32)(unsafe.Add(a, uint32(aC))) = 33554836
	j9 = *(*int32)(unsafe.Add(a, _consts[8]))
	ka = Fn9991(m, j9, 33554854, aC)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	j6 = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	ai = *(*int64)(unsafe.Add(a, uint32(l1+j6)+168))
	if !(18444492273895866367 < uint64(ai)) {
		*(*int64)(unsafe.Add(a, uint32(b)+2712)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+2704)) = ai
		goto I
	}
	if ai&4398046511104 == 0 {
		aJ = ai
		goto ae
	}
	dB = b + 2704
	*(*int64)(unsafe.Add(a, uint32(dB)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(dB))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(ai)), float64(2.251799813685248e+15))
	goto I
aM:
	*(*int32)(unsafe.Add(a, uint32(l1)+144)) = 0
	fu = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(l1)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = fv
	Fn10015(m, b+2136)
	a = m.M
	kl = m.ExcPending
	if kl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	*(*int32)(unsafe.Add(a, uint32(l1)+144)) = 0
	fs = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(l1)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = ft
	Fn10015(m, b+2104)
	a = m.M
	kk = m.ExcPending
	if kk != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	*(*int32)(unsafe.Add(a, uint32(l1)+144)) = 0
	fq = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(l1)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = fr
	Fn10015(m, b+2088)
	a = m.M
	kj = m.ExcPending
	if kj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	ki = 0
	*(*int32)(unsafe.Add(a, _consts[3])) = ki
	goto P
aL:
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = 0
	kh = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if kh != 0 {
		goto aM
	}
	goto S
aK:
	dE = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = dE
	kf = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if kf == dE {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+144)) = 0
	fo = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(l1)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = fp
	Fn10015(m, b+2120)
	a = m.M
	kg = m.ExcPending
	if kg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = 0
	kd = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if kd != 0 {
		goto aN
	}
	ke = 0
	*(*int32)(unsafe.Add(a, _consts[3])) = ke
	P = a6
	Q = a3
	R = a4
	S = a5
	goto b
aI:
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = 0
	kb = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if kb != 0 {
		goto aO
	}
	kc = 0
	*(*int32)(unsafe.Add(a, _consts[3])) = kc
	l = a6
	bN = bu
	eQ = eM
	K = a3
	L = a4
	N = a5
	dP = dC
	dQ = dD
	goto Q
a:
	return
af:
	fy = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = fz
	Fn10157(m, b+3152, b+2040, 135176, 4792056)
	a = m.M
	ko = m.ExcPending
	if ko != 0 {
		goto a
	}
	aK = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = aK
	fA = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	a8 = base.I32_wrap_i64(fA)
	if uint32(a8+-80) < 12 {
		ax = aK
		goto u
	}
	if a8 == 72 {
		ax = 0
		goto u
	}
	if a8 == 195 {
		ax = 0
		goto u
	}
	fB = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = fC
	Fn9115(m, b+3136, b+2024)
	a = m.M
	kp = m.ExcPending
	if kp != 0 {
		goto a
	}
	fD = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = fE
	Fn10116(m, b+2008)
	a = m.M
	mT = *(*float64)(unsafe.Add(a, uint32(b)+3136))
	dF = base.I32_trunc_sat_f64_u(mT)
	aL = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	bx = aL & 4294967295
	if bx != 0 {
		goto T
	}
	if dF != 0 {
		goto T
	}
	ax = aL
u:
	by = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = by
	fF = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = fG
	bz = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = by
	Fn9878(m, b+3104, b+1960, b+1944)
	a = m.M
	kq = m.ExcPending
	if kq != 0 {
		goto a
	}
	fH = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = fI
	bA = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = bA
	bB = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = bB
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = fK
	Fn9878(m, b+2704, b+1928, b+1912)
	a = m.M
	kr = m.ExcPending
	if kr != 0 {
		goto a
	}
	fL = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = fM
	dG = 0
	bE = ax
aP:
	fR = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = fS
	if bE != 0 {
		goto aQ
	}
	if dG == 0 {
		goto aR
	}
aQ:
	Fn10117(m)
	a = m.M
	fT = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = fU
	Fn9116(m, b+2704, b+1896)
	a = m.M
	ku = m.ExcPending
	if ku != 0 {
		goto a
	}
aR:
	bF = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	if 1 < uint64(bF+-1) {
		goto aS
	}
	bs = float64(0)
	eN = *(*float64)(unsafe.Add(a, uint32(b)+3120))
	if base.F64_gt(eN, bs)|base.F64_lt(eN, bs) == 1 {
		goto U
	}
	eP = bs
	dO = 0
aT:
	aN = 0
	bt = eP
	ba = dO
V:
	aE = 0
	l = aj
	bN = aN
	eQ = bt
	K = aE
	L = aE
	N = aE
	dP = aE
	dQ = ba
	goto Q
T:
	fN = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = fO
	Fn9207(m, b+2704, b+1992)
	a = m.M
	ks = m.ExcPending
	if ks != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = bC
	fP = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = fQ
	Fn9207(m, b+3072, b+1976)
	a = m.M
	kt = m.ExcPending
	if kt != 0 {
		goto a
	}
	dG = base.B2i32(bx == 0) | base.B2i32(dF != 0)
	bE = aL
	goto aP
U:
	fX = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = fY
	Fn10157(m, b+2704, b+1864, 139696, 4792128)
	a = m.M
	kw = m.ExcPending
	if kw != 0 {
		goto a
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = bG
	kx = Fn10129(m, b+1848, 102208, 10)
	a = m.M
	if kx != 0 {
		goto aU
	}
	eP = float64(0)
	dO = 0
	goto aT
aS:
	dH = 0
	eO = float64(0)
	aM = 0
	if bF == aM {
		aN = aM
		bt = eO
		ba = dH
		goto V
	}
	fV = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = fW
	kv = Fn10003(m, b+1880)
	a = m.M
	if kv == 0 {
		aN = aM
		bt = eO
		ba = dH
		goto V
	}
	goto U
aU:
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = f0
	Fn10157(m, b+2704, b+1832, 183536, 4792200)
	a = m.M
	ky = m.ExcPending
	if ky != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = bI
	Fn10157(m, b+2704, b+1816, 97528, 4792272)
	a = m.M
	kz = m.ExcPending
	if kz != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = bL
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = base.F64_convert_i32_u(aj)
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = 37
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = bK
	kA = 0
	a9 = *(*int32)(unsafe.Add(a, _consts[0]))
	dI = a9 + aj
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(dI)+uint32(_consts[9]))))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = base.I64_extend_i32_u(dJ) & 255
	mU = *(*float64)(unsafe.Add(a, uint32(dI)+uint32(_consts[10])))
	dK = 2
	Fn9120(m, b+3040, dK)
	a = m.M
	mV = *(*float64)(unsafe.Add(a, uint32(b)+3040))
	J = a9 + base.I32_trunc_sat_f64_u(mV)
	kB = 195
	*(*uint8)(unsafe.Add(a, uint32(J)+16)) = uint8(kB)
	*(*uint8)(unsafe.Add(a, uint32(J)+17)) = uint8(dJ)
	*(*float64)(unsafe.Add(a, uint32(J)+32)) = mU
	*(*int64)(unsafe.Add(a, uint32(J)+24)) = 4676843077489393664
	*(*uint16)(unsafe.Add(a, uint32(J))) = uint16(dK)
	dL = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[11])))
	if dL != 0 {
		goto aV
	}
	dM = Fn10115(m, 637512)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = base.F64_convert_i32_u(dM)
	bM = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = bM
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = f3
	Fn9394(m, b+2704, b+1800, 2390784, b+1784)
	a = m.M
	kC = m.ExcPending
	if kC != 0 {
		goto a
	}
	dN = dM
aW:
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = f7
	Fn2999(m, b+2704, b+1768, b+1752)
	a = m.M
	kD = m.ExcPending
	if kD != 0 {
		goto a
	}
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(l1)+72)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(l1)+64)) = f9
	aD = 0
	Z = 1
	aa = aj
	I = 0
	ah = float64(0)
	ab = aD
	ac = aD
	ad = aD
	ae = aD
	af = dN
	ag = 2390784
	goto c
aV:
	*(*uint16)(unsafe.Add(a, uint32(J)+6)) = uint16(dL)
	dN = kA
	goto aW
R:
	gc = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = gd
	Fn10157(m, b+2704, b+1720, 139696, 4792344)
	a = m.M
	kF = m.ExcPending
	if kF != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = bP
	kG = Fn10129(m, b+1704, 102208, 10)
	a = m.M
	if kG == 0 {
		P = l
		Q = K
		R = L
		S = N
		goto b
	}
	ge = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = gf
	Fn10157(m, b+2704, b+1688, 183536, 4792416)
	a = m.M
	kH = m.ExcPending
	if kH != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = bR
	Fn10157(m, b+2704, b+1672, 97528, 4792488)
	a = m.M
	kI = m.ExcPending
	if kI != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = bU
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = base.F64_convert_i32_u(l)
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = 37
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = bT
	bb = *(*int32)(unsafe.Add(a, _consts[0]))
	dR = bb + l
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(dR)+uint32(_consts[12]))))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = base.I64_extend_i32_u(dS) & 255
	mW = *(*float64)(unsafe.Add(a, uint32(dR)+uint32(_consts[13])))
	dT = 2
	Fn9120(m, b+3040, dT)
	a = m.M
	mX = *(*float64)(unsafe.Add(a, uint32(b)+3040))
	O = bb + base.I32_trunc_sat_f64_u(mX)
	kJ = 195
	*(*uint8)(unsafe.Add(a, uint32(O)+16)) = uint8(kJ)
	*(*uint8)(unsafe.Add(a, uint32(O)+17)) = uint8(dS)
	*(*float64)(unsafe.Add(a, uint32(O)+32)) = mW
	*(*int64)(unsafe.Add(a, uint32(O)+24)) = 4676843077489393664
	*(*uint16)(unsafe.Add(a, uint32(O))) = uint16(dT)
	dU = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[14])))
	if dU != 0 {
		goto aX
	}
	dV = Fn10115(m, 637544)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = base.F64_convert_i32_u(dV)
	bV = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = bV
	gg = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = gi
	Fn9394(m, b+2704, b+1656, 2390856, b+1640)
	a = m.M
	kK = m.ExcPending
	if kK != 0 {
		goto a
	}
	dW = dV
aY:
	gj = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = gm
	Fn2999(m, b+2704, b+1624, b+1608)
	a = m.M
	kL = m.ExcPending
	if kL != 0 {
		goto a
	}
	gn = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(l1)+72)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(l1)+64)) = gp
	Z = 2
	aa = l
	I = bN
	ah = eQ
	ab = K
	ac = L
	ad = N
	ae = dP
	af = dW
	ag = 2390856
	goto c
aH:
	if bO == 0 {
		P = l
		Q = K
		R = L
		S = N
		goto b
	}
	ga = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = gb
	kE = Fn10003(m, b+1736)
	a = m.M
	if kE == 0 {
		P = l
		Q = K
		R = L
		S = N
		goto b
	}
	goto R
aX:
	*(*uint16)(unsafe.Add(a, uint32(O)+6)) = uint16(dU)
	dW = dQ
	goto aY
ai:
	b6 = 9221120237041090560
	goto aj
aZ:
	bp = *(*int32)(unsafe.Add(a, _consts[0]))
	nh = *(*float64)(unsafe.Add(a, uint32(b)+3024))
	bq = base.I32_trunc_sat_f64_u(nh)
	eC = *(*int32)(unsafe.Add(a, uint32(bp+bq)))
	if uint32(eC) < 2 {
		goto a0
	}
	jh = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ji
	Fn10157(m, b+2704, b+408, 621896, 4807032)
	a = m.M
	mA = m.ExcPending
	if mA != 0 {
		goto a
	}
	dg = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dg
	Fn10157(m, b+2704, b+392, 183536, 4807104)
	a = m.M
	mB = m.ExcPending
	if mB != 0 {
		goto a
	}
	di = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = di
	Fn10157(m, b+2704, b+376, 97528, 4807176)
	a = m.M
	mC = m.ExcPending
	if mC != 0 {
		goto a
	}
	dk = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = dk
	jj = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = jk
	eD = 2
	Fn9120(m, b+3056, eD)
	a = m.M
	ni = *(*float64)(unsafe.Add(a, uint32(b)+3056))
	Y = bp + base.I32_trunc_sat_f64_u(ni)
	mD = 195
	*(*uint8)(unsafe.Add(a, uint32(Y)+16)) = uint8(mD)
	*(*int64)(unsafe.Add(a, uint32(Y)+24)) = 4688649221031591936
	nj = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	*(*float64)(unsafe.Add(a, uint32(Y)+32)) = nj
	jl = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*uint8)(unsafe.Add(a, uint32(Y)+17)) = uint8(jl)
	*(*uint16)(unsafe.Add(a, uint32(Y))) = uint16(eD)
	eE = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[15])))
	if eE != 0 {
		goto a1
	}
	eF = Fn10115(m, 638872)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2168)) = base.F64_convert_i32_u(eF)
	dm = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dm
	jm = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = jo
	Fn9394(m, b+2704, b+360, 2393304, b+344)
	a = m.M
	mE = m.ExcPending
	if mE != 0 {
		goto a
	}
	eG = eF
a2:
	jp = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = jp
	jq = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = jr
	js = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = js
	Fn2999(m, b+2704, b+328, b+312)
	a = m.M
	mF = m.ExcPending
	if mF != 0 {
		goto a
	}
	jt = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(g))) = ju
	Z = 5
	aa = n
	I = s
	ah = i
	ab = aq
	ac = ar
	ad = as
	ae = X
	af = eG
	ag = at
	goto c
a3:
	iS = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = iT
	Fn10157(m, b+2704, b+792, 622144, 4806456)
	a = m.M
	mn = m.ExcPending
	if mn != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = a1
	Fn10157(m, b+2704, b+776, 139696, 4806528)
	a = m.M
	mo = m.ExcPending
	if mo != 0 {
		goto a
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = c3
	mp = Fn10129(m, b+760, 5712, 6)
	a = m.M
	if mp == 0 {
		o = E
		p = r
		q = F
		e = W
		goto i
	}
	ng = *(*float64)(unsafe.Add(a, uint32(b)+3024))
	mq = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(ng))+12))
	if mq == 0 {
		goto a4
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = c6
	c7 = 4682411004372451328
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = c7
	c8 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = c8
	Fn9303(m, b+2912, b+744, b+728, -378767545)
	a = m.M
	mr = m.ExcPending
	if mr != 0 {
		goto a
	}
	iU = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = iV
	Fn10157(m, b+2896, b+712, 3152, 4806600)
	a = m.M
	ms = m.ExcPending
	if ms != 0 {
		goto a
	}
	iW = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = iX
	Fn10157(m, b+2704, b+696, 183536, 4806672)
	a = m.M
	mt = m.ExcPending
	if mt != 0 {
		goto a
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = c9
	Fn10157(m, b+2864, b+680, 97528, 4806744)
	a = m.M
	mu = m.ExcPending
	if mu != 0 {
		goto a
	}
	iY = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = i3
	Fn9870(m, b+2704, b+664, b+648, b+632)
	a = m.M
	mv = m.ExcPending
	if mv != 0 {
		goto a
	}
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = i5
	o = E
	p = r
	q = F
	e = W
	goto i
d:
	iN = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	if iN != 0 {
		goto a5
	}
	nf = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	if base.I32_trunc_sat_f64_u(nf) == 0 {
		goto a6
	}
a5:
	Fn10117(m)
	a = m.M
	iO = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = iP
	Fn9116(m, b+2704, b+520)
	a = m.M
	mm = m.ExcPending
	if mm != 0 {
		goto a
	}
a6:
	if X != 2 {
		goto aZ
	}
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(l0))) = iR
	goto O
J:
	bk = d + r
	f = ep
a7:
	lV = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if lV == 4 {
		eu = f
		goto W
	}
	lW = *(*int32)(unsafe.Add(a, uint32(b)+2952))
	if lW != 72 {
		goto a8
	}
	eq = *(*int32)(unsafe.Add(a, uint32(bk)))
	if eq <= f {
		E = an
		F = f
		goto f
	}
	if uint32(eq) <= uint32(f) {
		goto v
	}
	lX = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	if uint32(lX) <= uint32(f) {
		goto v
	}
	lY = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	z = *(*int64)(unsafe.Add(a, uint32(d+lY+f<<3)))
	if z == 0 {
		goto v
	}
	if 18444492273895866367 < uint64(z) {
		goto a9
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = z
w:
	cP = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = cP
	ia = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = ia
	if base.I32_wrap_i64(cP) != 0 {
		goto ba
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = base.F64_convert_i32_u(r)
	cQ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cQ
	ib = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ib
	Fn9424(m, b+2704, b+1000, f)
	a = m.M
	l6 = m.ExcPending
	if l6 != 0 {
		goto a
	}
	ic = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = id
ba:
	ao = b + 2880
	ap = f + 1
x:
	aA = *(*int64)(unsafe.Add(a, uint32(ao)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = aA
	cR = *(*int64)(unsafe.Add(a, uint32(ao)))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = cR
	*(*float64)(unsafe.Add(a, uint32(b)+2880)) = base.F64_convert_i32_u(n)
	ie = int64(*(*uint8)(unsafe.Add(a, uint32(d2)+uint32(_consts[16]))))
	nb = *(*float64)(unsafe.Add(a, uint32(d2)+uint32(_consts[17])))
	*(*float64)(unsafe.Add(a, uint32(b)+2864)) = nb
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = ie
	av = *(*float64)(unsafe.Add(a, uint32(b)+2912))
	ig = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ih
	Fn10157(m, b+2704, b+984, 316048, 4806384)
	a = m.M
	l7 = m.ExcPending
	if l7 != 0 {
		goto a
	}
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = H
	aw = *(*float64)(unsafe.Add(a, uint32(b)+2704))
	cS = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	cT = cS + -1
	if 3 < uint64(cT) {
		goto y
	}
	switch base.I32_wrap_i64(cT) {
	default:
	case 1, 2:
		goto y
	case 3:
		goto bb
	}
	cU = base.I64_reinterpret_f64(aw)
	if 18444492273895866367 < uint64(cU) {
		goto bc
	}
	cV = cU
bd:
	aY = cV
X:
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = aY
	cW = s + -1
	if 3 < uint64(cW) {
		goto z
	}
	switch base.I32_wrap_i64(cW) {
	default:
		aZ = b6
	case 1, 2:
		goto z
	case 3:
		goto be
	}
Y:
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = aZ
	cX = aA + -1
	if 3 < uint64(cX) {
		goto A
	}
	switch base.I32_wrap_i64(cX) {
	default:
	case 1, 2:
		goto A
	case 3:
		goto bf
	}
	cY = base.I64_reinterpret_f64(av)
	if 18444492273895866367 < uint64(cY) {
		goto bg
	}
	cZ = cY
bh:
	a0 = cZ
Z:
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = a0
	il = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = il
	im = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = im
	in = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = in
	io = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = iq
	Fn9927(m, b+2848, 2, kS+8329, b+968, n, b+952, b+936, 3, b+2264)
	a = m.M
	l8 = m.ExcPending
	if l8 != 0 {
		goto a
	}
	aB = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = aB
	ir = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = is
	it = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = iu
	Fn9870(m, b+2248, b+920, b+904, b+888)
	a = m.M
	l9 = m.ExcPending
	if l9 != 0 {
		goto a
	}
	iv = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = iw
	Fn9115(m, b+2832, b+872)
	a = m.M
	ma = m.ExcPending
	if ma != 0 {
		goto a
	}
	c0 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = c0
	mb = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if mb != 4 {
		bn = 0
		aG = ap
		goto bi
	}
	eu = ap
W:
	ev = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = ev
	mc = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if mc == ev {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+144)) = 0
	ix = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	if ix == 38 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 1
bl:
	bm = g
bm:
	iy = *(*int64)(unsafe.Add(a, uint32(bm)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(bm)))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = iz
	me = *(*int32)(unsafe.Add(a, _consts[3]))
	mf = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if mf == 4 {
		goto W
	}
	bn = me
	aG = eu
bi:
	iA = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = iD
	Fn9150(m, b+2800, b+856, b+840, bn)
	a = m.M
	mg = m.ExcPending
	if mg != 0 {
		goto a
	}
	nd = *(*float64)(unsafe.Add(a, uint32(b)+2832))
	bo = d + base.I32_trunc_sat_f64_u(nd)
	mh = *(*int32)(unsafe.Add(a, uint32(bo)))
	if uint32(mh) < 3 {
		goto B
	}
	mi = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	if uint32(mi) <= 2 {
		goto B
	}
	mj = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	B = *(*int64)(unsafe.Add(a, uint32(d+mj)+16))
	if B == 0 {
		goto B
	}
	if 18444492273895866367 < uint64(B) {
		goto bn
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = B
C:
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	if 1 < uint64(c2+-1) {
		goto bo
	}
	e0 = *(*float64)(unsafe.Add(a, uint32(b)+2216))
	e1 = float64(0)
	if base.F64_gt(e0, e1)|base.F64_lt(e0, e1) == 1 {
		goto aa
	}
	goto t
q:
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	if hZ != 0 {
		goto bp
	}
	m8 = *(*float64)(unsafe.Add(a, uint32(b)+2928))
	if base.I32_trunc_sat_f64_u(m8) == 0 {
		goto bq
	}
bp:
	Fn10117(m)
	a = m.M
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = h1
	Fn9116(m, b+2704, b+1096)
	a = m.M
	lS = m.ExcPending
	if lS != 0 {
		goto a
	}
bq:
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = h3
	Fn10157(m, b+2704, b+1080, 622176, 4793280)
	a = m.M
	lT = m.ExcPending
	if lT != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = aX
	cI = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = cI
	cJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = cI
	if base.I32_wrap_i64(aX) == 72 {
		goto br
	}
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = h5
	Fn9115(m, b+2704, b+1064)
	a = m.M
	lU = m.ExcPending
	if lU != 0 {
		goto a
	}
	cK = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cK
	Fn10116(m, b+1048)
	a = m.M
br:
	m9 = *(*float64)(unsafe.Add(a, uint32(b)+2944))
	eo = 0
	an = eo
	r = base.I32_trunc_sat_f64_u(m9)
	ep = eo
	W = bg
	goto J
g:
	cC = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	if 1 < uint64(cC+-1) {
		goto bs
	}
	eV = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	eW = float64(0)
	if base.F64_gt(eV, eW)|base.F64_lt(eV, eW) != 1 {
		aF = h
		goto r
	}
	goto q
D:
	cB = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = cB
	goto g
ax:
	*(*int32)(unsafe.Add(a, uint32(l1)+144)) = 0
	ho = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = hp
	Fn10015(m, b+1144)
	a = m.M
	lA = m.ExcPending
	if lA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	b9 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = b9
	goto k
al:
	gv = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = gw
	Fn9207(m, b+2704, b+1480)
	a = m.M
	kY = m.ExcPending
	if kY != 0 {
		goto a
	}
	gx = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = gy
	m0 = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	be = d + base.I32_trunc_sat_f64_u(m0)
	kZ = *(*int32)(unsafe.Add(a, uint32(be)))
	if uint32(kZ) < 3 {
		goto E
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(be)+8))
	if uint32(k0) <= 2 {
		goto E
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(be)+4))
	u = *(*int64)(unsafe.Add(a, uint32(d+k1)+16))
	if u == 0 {
		goto E
	}
	if 18444492273895866367 < uint64(u) {
		goto bt
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = u
F:
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	if 1 < uint64(b8+-1) {
		goto bu
	}
	eT = *(*float64)(unsafe.Add(a, uint32(b)+2560))
	eU = float64(0)
	if base.F64_gt(eT, eU)|base.F64_lt(eT, eU) != 1 {
		ak = e
		goto l
	}
	aq = o
	ar = p
	as = q
	X = T
	at = e
	goto d
am:
	if t&4398046511104 != 0 {
		d4 = b + 2704
		*(*int64)(unsafe.Add(a, uint32(d4)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(d4))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = int64(uint64(t)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2704)) = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto k
E:
	b7 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = b7
	goto F
bt:
	if u&4398046511104 != 0 {
		d5 = b + 2560
		*(*int64)(unsafe.Add(a, uint32(d5)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(d5))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(u)), float64(2.251799813685248e+15))
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = int64(uint64(u)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = base.F64_convert_i32_u(base.I32_wrap_i64(u))
	goto F
bu:
	if b8 == 0 {
		ak = e
		goto l
	}
	gz = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = gA
	k2 = Fn10003(m, b+1464)
	a = m.M
	if k2 != 0 {
		aq = o
		ar = p
		as = q
		X = T
		at = e
		goto d
	}
	ak = e
	goto l
m:
	cp = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = cp
	goto n
ab:
	if d8 != 67 {
		goto bv
	}
	cl = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = cl
	cm = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = cm
	gR = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = gS
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = cm
	Fn9060(m, b+2704, b+1240, b+1224)
	a = m.M
	lc = m.ExcPending
	if lc != 0 {
		goto a
	}
	gT = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = gU
	aT = aS
	goto N
bw:
	cj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = cj
	ck = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = ck
	gN = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = gO
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = ck
	Fn9060(m, b+2704, b+1304, b+1288)
	a = m.M
	lb = m.ExcPending
	if lb != 0 {
		goto a
	}
	gP = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = gQ
	goto ab
M:
	gH = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = gI
	Fn9207(m, b+2704, b+1368)
	a = m.M
	k9 = m.ExcPending
	if k9 != 0 {
		goto a
	}
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = gK
	Fn9207(m, b+2704, b+1352)
	a = m.M
	la = m.ExcPending
	if la != 0 {
		goto a
	}
	gL = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = gM
	ea = base.B2i32(cg == 0) | base.B2i32(d6 != 0)
	cv = aR
	goto as
K:
	d8 = al & -129
	if d8 == 67 {
		goto bw
	}
	ch = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = ch
	gF = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = gG
	ci = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = ch
	Fn9878(m, b+2992, b+1336, b+1320)
	a = m.M
	k8 = m.ExcPending
	if k8 != 0 {
		goto a
	}
	goto ab
ao:
	if v&4398046511104 != 0 {
		d7 = b + 2704
		*(*int64)(unsafe.Add(a, uint32(d7)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(d7))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(v)), float64(2.251799813685248e+15))
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = int64(uint64(v)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2704)) = base.F64_convert_i32_u(base.I32_wrap_i64(v))
	goto n
bv:
	cn = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = cn
	co = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = co
	gV = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = gW
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = co
	Fn9878(m, b+2704, b+1272, b+1256)
	a = m.M
	ld = m.ExcPending
	if ld != 0 {
		goto a
	}
	gX = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = gY
	aT = aS
	goto N
o:
	cs = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = cs
	goto p
aq:
	if w&4398046511104 != 0 {
		d9 = b + 2704
		*(*int64)(unsafe.Add(a, uint32(d9)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(d9))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(w)), float64(2.251799813685248e+15))
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = int64(uint64(w)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2704)) = base.F64_convert_i32_u(base.I32_wrap_i64(w))
	goto p
ay:
	hm = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = hn
	Fn9207(m, b+2880, b+1128)
	a = m.M
	lw = m.ExcPending
	if lw != 0 {
		goto a
	}
	m4 = *(*float64)(unsafe.Add(a, uint32(b)+2928))
	bi = d + base.I32_trunc_sat_f64_u(m4)
	lx = *(*int32)(unsafe.Add(a, uint32(bi)))
	if uint32(lx) < 3 {
		goto D
	}
	ly = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	if uint32(ly) <= 2 {
		goto D
	}
	lz = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	y = *(*int64)(unsafe.Add(a, uint32(d+lz)+16))
	if y == 0 {
		goto D
	}
	if 18444492273895866367 < uint64(y) {
		goto bx
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = y
	goto g
aA:
	lt = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	x = *(*int64)(unsafe.Add(a, uint32(eg+lt+h<<3)))
	if x == 0 {
		cz = 0
		*(*int64)(unsafe.Add(a, uint32(j)+8)) = cz
		*(*int64)(unsafe.Add(a, uint32(j))) = cz
		goto e
	}
	if !(18444492273895866367 < uint64(x)) {
		*(*int64)(unsafe.Add(a, uint32(j)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(j))) = x
		goto e
	}
	if x&4398046511104 != 0 {
		Fn9998(m, j, x)
		a = m.M
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = int64(uint64(x)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(j))) = base.F64_convert_i32_u(base.I32_wrap_i64(x))
	goto e
bx:
	if y&4398046511104 != 0 {
		eh = b + 2432
		*(*int64)(unsafe.Add(a, uint32(eh)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(eh))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(y)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = int64(uint64(y)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = base.F64_convert_i32_u(base.I32_wrap_i64(y))
	goto g
bs:
	if cC == 0 {
		aF = h
		goto r
	}
	hq = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = hr
	lB = Fn10003(m, b+1112)
	a = m.M
	if lB != 0 {
		goto q
	}
	aF = h
	goto r
aC:
	az = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = az
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = hM
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = az
	Fn8733(m, b+2784, b+104, b+88, b+72)
	a = m.M
	lN = m.ExcPending
	if lN != 0 {
		goto a
	}
	goto aD
aE:
	*(*uint16)(unsafe.Add(a, uint32(V)+6)) = uint16(en)
	goto aF
f:
	iI = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	if iI != 0 {
		goto by
	}
	ne = *(*float64)(unsafe.Add(a, uint32(b)+2928))
	if base.I32_trunc_sat_f64_u(ne) == 0 {
		goto bz
	}
by:
	Fn10117(m)
	a = m.M
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = iK
	Fn9116(m, b+2704, b+808)
	a = m.M
	ml = m.ExcPending
	if ml != 0 {
		goto a
	}
bz:
	if E != 2 {
		goto a3
	}
	iL = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = iM
	eA = 2
	aq = eA
	ar = r
	as = F
	X = eA
	at = W
	goto d
bA:
	iG = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = iH
	E = 2
	F = aG
	goto f
v:
	cO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = cO
	goto w
a8:
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = h7
	Fn9207(m, b+2752, b+1032)
	a = m.M
	lZ = m.ExcPending
	if lZ != 0 {
		goto a
	}
	na = *(*float64)(unsafe.Add(a, uint32(b)+2928))
	bl = d + base.I32_trunc_sat_f64_u(na)
	l2 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if uint32(l2) < 3 {
		goto G
	}
	l3 = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	if uint32(l3) <= 2 {
		goto G
	}
	l4 = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	A = *(*int64)(unsafe.Add(a, uint32(d+l4)+16))
	if A == 0 {
		goto G
	}
	if 18444492273895866367 < uint64(A) {
		goto bB
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = A
H:
	cN = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	if 1 < uint64(cN+-1) {
		goto bC
	}
	eY = *(*float64)(unsafe.Add(a, uint32(b)+2336))
	eZ = float64(0)
	if base.F64_gt(eY, eZ)|base.F64_lt(eY, eZ) != 1 {
		ao = b + 2752
		ap = f
		goto x
	}
	E = an
	F = f
	goto f
a9:
	if z&4398046511104 != 0 {
		er = b + 2704
		*(*int64)(unsafe.Add(a, uint32(er)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(er))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(z)), float64(2.251799813685248e+15))
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = int64(uint64(z)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2704)) = base.F64_convert_i32_u(base.I32_wrap_i64(z))
	goto w
G:
	cM = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = cM
	goto H
bB:
	if A&4398046511104 != 0 {
		es = b + 2336
		*(*int64)(unsafe.Add(a, uint32(es)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(es))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(A)), float64(2.251799813685248e+15))
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = int64(uint64(A)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = base.F64_convert_i32_u(base.I32_wrap_i64(A))
	goto H
bC:
	et = b + 2752
	if cN == 0 {
		ao = et
		ap = f
		goto x
	}
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = h9
	l5 = Fn10003(m, b+1016)
	a = m.M
	if l5 != 0 {
		E = an
		F = f
		goto f
	}
	ao = et
	ap = f
	goto x
y:
	aY = cS<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(aw)) | -2251799813685248
	goto X
bb:
	if base.F64_ge(aw, float64(0)) == 0 {
		goto bD
	}
	if base.F64_lt(aw, float64(4.294967296e+09)) != 0 {
		goto y
	}
bD:
	ii = Fn9997(m, aw)
	a = m.M
	aY = ii
	goto X
bc:
	cV = 9221120237041090560
	goto bd
z:
	aZ = s<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto Y
be:
	if base.F64_ge(i, float64(0))&base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto z
	}
	ij = Fn9997(m, i)
	a = m.M
	aZ = ij
	goto Y
A:
	a0 = aA<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(av)) | -2251799813685248
	goto Z
bf:
	if base.F64_ge(av, float64(0)) == 0 {
		goto bE
	}
	if base.F64_lt(av, float64(4.294967296e+09)) != 0 {
		goto A
	}
bE:
	ik = Fn9997(m, av)
	a = m.M
	a0 = ik
	goto Z
bg:
	cZ = 9221120237041090560
	goto bh
bj:
	md = 0
	*(*int32)(unsafe.Add(a, _consts[3])) = md
	goto bl
bk:
	nc = *(*float64)(unsafe.Add(a, uint32(g)))
	ew = base.I32_trunc_sat_f64_u(nc)
	if ew != 0 {
		goto bF
	}
	ex = 2
bG:
	*(*int32)(unsafe.Add(a, _consts[3])) = ex
	if ew != 0 {
		goto bH
	}
	ey = l1 + 48
bI:
	bm = ey
	goto bm
bF:
	ex = 1
	goto bG
bH:
	ey = g
	goto bI
B:
	c1 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = c1
	goto C
bn:
	if B&4398046511104 != 0 {
		ez = b + 2216
		*(*int64)(unsafe.Add(a, uint32(ez)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ez))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(B)), float64(2.251799813685248e+15))
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = int64(uint64(B)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2216)) = base.F64_convert_i32_u(base.I32_wrap_i64(B))
	goto C
aa:
	if bn != 2 {
		f = aG
		goto a7
	}
	goto bA
bo:
	if c2 == 0 {
		goto t
	}
	iE = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = iF
	mk = Fn10003(m, b+824)
	a = m.M
	if mk == 0 {
		goto t
	}
	goto aa
a4:
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = i7
	Fn10157(m, b+2704, b+616, 3152, 4806816)
	a = m.M
	mw = m.ExcPending
	if mw != 0 {
		goto a
	}
	db = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = db
	Fn10157(m, b+2704, b+600, 183536, 4806888)
	a = m.M
	mx = m.ExcPending
	if mx != 0 {
		goto a
	}
	dd = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dd
	Fn10157(m, b+2704, b+584, 97528, 4806960)
	a = m.M
	my = m.ExcPending
	if my != 0 {
		goto a
	}
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = i9
	aH = Fn10049(m, kT, 72)
	a = m.M
	aI = d + aH
	*(*int64)(unsafe.Add(a, uint32(aI)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = aH + 16
	eB = 0
	*(*int32)(unsafe.Add(a, uint32(aI))) = eB
	ja = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = jb
	Fn10109(m, aH, eB, b+568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aI))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2184)) = base.F64_convert_i32_u(aH)
	df = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = df
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = df
	jc = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = jd
	je = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = je
	Fn9301(m, b+2704, b+552, b+536)
	a = m.M
	mz = m.ExcPending
	if mz != 0 {
		goto a
	}
	jf = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = jg
	o = E
	p = r
	q = F
	e = W
	goto i
a0:
	if eC != 1 {
		goto P
	}
	jv = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = jv
	jw = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = jw
	Fn10157(m, b+2704, b+504, 621896, 4807248)
	a = m.M
	mG = m.ExcPending
	if mG != 0 {
		goto a
	}
	dn = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dn
	Fn10157(m, b+2704, b+488, 183536, 4807320)
	a = m.M
	mH = m.ExcPending
	if mH != 0 {
		goto a
	}
	dp = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dp
	Fn10157(m, b+2704, b+472, 97528, 4807392)
	a = m.M
	mI = m.ExcPending
	if mI != 0 {
		goto a
	}
	dr = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = dr
	k = b + 3056
	eH = 0
	eI = *(*int32)(unsafe.Add(a, _consts[0]))
	br = eI + bq
	mJ = *(*int32)(unsafe.Add(a, uint32(br)))
	if uint32(mJ) <= uint32(eH) {
		goto bJ
	}
	mK = *(*int32)(unsafe.Add(a, uint32(br)+8))
	if uint32(eH) < uint32(mK) {
		goto bK
	}
bJ:
	dt = 0
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = dt
	*(*int64)(unsafe.Add(a, uint32(k))) = dt
h:
	mM = *(*int32)(unsafe.Add(a, uint32(b)+3064))
	if mM != 0 {
		goto bL
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2152)) = base.F64_convert_i32_u(bq)
	dv = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dv
	jx = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = jx
	Fn9424(m, b+2704, b+456, 0)
	a = m.M
	mN = m.ExcPending
	if mN != 0 {
		goto a
	}
	jy = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = jy
	jz = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = jz
bL:
	dw = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = dx
	jA = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = jA
	jB = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = jB
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dw
	Fn2999(m, b+2704, b+440, b+424)
	a = m.M
	mO = m.ExcPending
	if mO != 0 {
		goto a
	}
	jC = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = jC
	jD = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(g))) = jD
	Z = 6
	aa = n
	I = s
	ah = i
	ab = aq
	ac = ar
	ad = as
	ae = X
	af = D
	ag = at
	goto c
a1:
	*(*uint16)(unsafe.Add(a, uint32(Y)+6)) = uint16(eE)
	eG = D
	goto a2
bK:
	mL = *(*int32)(unsafe.Add(a, uint32(br)+4))
	C = *(*int64)(unsafe.Add(a, uint32(eI+mL+0)))
	if C == 0 {
		du = 0
		*(*int64)(unsafe.Add(a, uint32(k)+8)) = du
		*(*int64)(unsafe.Add(a, uint32(k))) = du
		goto h
	}
	if !(18444492273895866367 < uint64(C)) {
		*(*int64)(unsafe.Add(a, uint32(k)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(k))) = C
		goto h
	}
	if C&4398046511104 != 0 {
		Fn9998(m, k, C)
		a = m.M
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = int64(uint64(C)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(k))) = base.F64_convert_i32_u(base.I32_wrap_i64(C))
	goto h
}
func Fn4004(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var b1, b, b2, b3, b4, b5, b6, b7, b8, d, e, b9, Z, k, ca, cb int32
	var aa, cc, cd, ce, cf, w, cg, ch, ab, ci, cj, ck, ac, v, cl, ad int32
	var cm, cn, co, cp, ae, r, cq, af, cr, cs, ct, ag, f, cu, ah, cv int32
	var cw, cx, cy, cz, cA, x, y, ai, cB, cC, cD, cE, cF, cG, cH, cI int32
	var cJ, aj, l, cK, cL, ak, cM, cN, cO, al, cP, z, cQ, cR, am, cS int32
	var cT, cU, cV, cW, cX, cY, cZ, c0, an, p, ao, ap, c1, c2, c3, aq int32
	var g, c4, ar, c5, c6, c7, c8, c9, da, A, B, as, db, dc, dd, de int32
	var df, dg, dh, di, dj, at, n, dk, dl, au, dm, dn, do, av, dp, C int32
	var dq, dr, aw, ds, dt, du, dv, dw, ax, s, dx, ay, dy, dz, dA, az int32
	var h, dB, aA, dC, dD, dE, dF, dG, dH, D, E, aB, dI, dJ, dK, dL int32
	var dM, dN, dO, dP, dQ, aC, o, dR, dS, aD, dT, dU, dV, aE, dW, F int32
	var dX, dY, aF, dZ, d0, d1, d2, d3, W, d4, d5, d6, aG, i, d7, d8 int32
	var aH, d9, ea, eb, aI, j, ec, aJ, ed, ee, aK, t, ef, aL, eg, eh int32
	var aM, ei, G, ej, ek, aN, el, em, en, aO, q, aP, aQ, eo, ep, eq int32
	var er, es, et, H, I, aR, aS, eu, ev, ew int32
	var c, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL int64
	var aT, eM, eN, eO, eP, eQ, aU, aV, eR, eS, eT, J, eU, eV, eW, eX int64
	var eY, eZ, aW, e0, e1, e2, K, e3, e4, e5, e6, e7, e8, aX, e9, fa int64
	var fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, aY, fm, fn, fo, fp int64
	var fq, fr, fs, ft, fu, fv, fw, fx, aZ, fy, fz, fA, fB, fC, L, fD int64
	var fE, fF, fG, a0, fH, fI, fJ, fK, fL, fM, fN, a1, fO, fP, fQ, fR int64
	var fS, fT, fU, fV, fW, X, Y, fX, fY, fZ, f0, f1, f2, f3, f4, f5 int64
	var a2, a3, f6, f7, f8, f9, ga, gb, gc, gd, a4, ge, gf, gg, gh, gi int64
	var a5, a6, gj, gk, gl, a7, a8, N, gm, gn, gp, gq, gr, gs, gt, gu int64
	var a9, gv, gw, gx, O, gy, gz, gA, gB, gC, gD, gE, gF, gG, ba, bb int64
	var gH, gI, P, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, gS, bc, bd, gT int64
	var gU, gV, gW, be, gX, gY, gZ, g0, g1, g2, g3, g4, bf, g5, g6, g7 int64
	var g8, g9, ha, hb, hc, hd, bg, he, hf, hg, hh, hi, hj, hk, hl, hm int64
	var bh, hn, ho, hp, hq, hr, hs, ht, bi, bj, hu, hv, hw, hx, hy, hz int64
	var hA, hB, hC, bk, bl, hD, hE, hF, hG, hH, hI, hJ, hK, bm, hL, hM int64
	var hN, hO, hP, bn, bo, hQ, hR, hS, bp, bq, Q, hT, hU, hV, hW, hX int64
	var hY, hZ, h0, br, h1, h2, h3, R, h4, h5, h6, h7, h8, h9, ia, ib int64
	var ic, id, ie, ig, ih, ii, bs, bt, ij, ik, il, im, bu, in, io, ip int64
	var iq, ir, is, it, iu, iv, iw, ix, iy, iz, iA, bv, iB, iC, iD, iE int64
	var iF, iG, iH, iI, iJ, bw, iK, iL, iM, iN, iO, iP, iQ, iR, iS, bx int64
	var iT, iU, iV, iW, iX, iY, iZ, by, bz, i0, i1, i2, i3, i4, i5, i6 int64
	var i7, i8, bA, bB, i9, ja, jb, jc, jd, je, jf, jg, bC, jh, ji, jj int64
	var jk, jl, bD, bE, jm, jn, jo, bF, bG, S, jp, jq, jr, js, jt, ju int64
	var jv, jw, bH, jx, jy, jz, T, jA, jB, jC, jD, jE, jF, jG, jH, jI int64
	var jJ, jK, jL, jM, jN, jO, jP, jQ, jR, jS, jT, jU, jV, bI, bJ, bK int64
	var bL, jW, jX, jY, jZ, j0, bM, j1, j2, j3, j4, j5, j6, j7, bN, bO int64
	var j8, j9, ka, kb, kc, bP, kd, ke, kf, kg, kh, ki, kj, kk, bQ, kl int64
	var km, kn, ko, kp, kq, kr, bR, bS, U, ks, kt, ku, kv, kw, kx, ky int64
	var kz, bT, kA, kB, kC, V, kD, kE, kF, kG, kH, kI, kJ, kK, kL, kM int64
	var kN, kO, bU, kP, kQ, kR, kS, kT, kU, kV, kW, kX, bV, kY, kZ, k0 int64
	var k1, k2, k3, k4, bW, k5, k6, k7, k8, k9, bX, bY, la, lb, lc, ld int64
	var le, lf, lg, lh, li, u, lj, lk, ll, lm, ln, lo, lp, lq, lr, ls float64
	var lt, lu, lv, lw, lx, ly, lz, lA, lB, lC, lD, lE, lF, lG, bZ, lH float64
	var lI, lJ, lK, lL, lM, lN, lO, lP, lQ, lR, lS, lT, lU, lV, lW, lX float64
	var lY, lZ, l7, l8, l9, ma, mb, mc, md, me, mf, mg, mh, mi, mj, mk float64
	var ml, b0, mm, mn, mo, mp, mq, mr, ms, mt, mu, mv, mw, mx, my, mz float64
	var mA, mB, mC, mD float64
	b1 = m.G0
	b = b1 - 7952
	m.G0 = b
	if 33030144 <= uint32(b+3808) {
		goto c
	}
	b2 = *(*int32)(unsafe.Add(a, _consts[20]))
	if uint32(b2-(b+3808)) < 131073 {
		goto c
	}
	Fn8678(m, b+3808)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = c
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
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = c
	ex = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = ey
	Fn10157(m, b+5856, b+2752, 316048, 5257824)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	ez = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = ez
	le = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*float64)(unsafe.Add(a, uint32(b)+3776)) = le
	eA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = eB
	Fn10157(m, b+3760, b+2736, 3152, 5257896)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	eC = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = eD
	Fn10157(m, b+5856, b+2720, 128032, 5257968)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	lf = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	eE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = eE
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = lf
	eF = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = eG
	Fn10157(m, b+5856, b+2704, 621792, 4642224)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	eH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = eK
	Fn2987(m, b+7936, l1, b+2688, b+2672)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	lg = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	eL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	e = d + l1
	lh = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[25])))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[26]))))
	Z = 5
	Fn9120(m, b+3344, Z)
	a = m.M
	li = *(*float64)(unsafe.Add(a, uint32(b)+3344))
	k = d + base.I32_trunc_sat_f64_u(li)
	ca = 49922
	*(*uint16)(unsafe.Add(a, uint32(k)+18)) = uint16(ca)
	cb = 195
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(cb)
	*(*uint8)(unsafe.Add(a, uint32(k)+17)) = uint8(eL)
	*(*uint8)(unsafe.Add(a, uint32(k)+20)) = uint8(b9)
	*(*float64)(unsafe.Add(a, uint32(k)+32)) = lg
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = 4681760093488807936
	*(*int64)(unsafe.Add(a, uint32(k)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(k)+48)) = 4693342142817370112
	*(*float64)(unsafe.Add(a, uint32(k)+56)) = lh
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(Z)
	aa = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[27])))
	if aa != 0 {
		goto h
	}
	cc = Fn10115(m, 621816)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = base.F64_convert_i32_u(cc)
	aT = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = aT
	eM = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = eO
	Fn9394(m, b+7920, b+2656, 2378112, b+2640)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
i:
	eP = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = eQ
	aU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = aU
	aV = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = aV
	Fn3492(m, b+5856, l1, b+2624)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = 37
	u = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+3776)) = u
	eR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	lj = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	eS = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1600)))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = eS
	lk = *(*float64)(unsafe.Add(a, uint32(e)+1592))
	*(*float64)(unsafe.Add(a, uint32(b)+3760)) = lk
	eT = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = eT
	ll = *(*float64)(unsafe.Add(a, uint32(e)+1608))
	*(*float64)(unsafe.Add(a, uint32(b)+3728)) = ll
	Fn9120(m, b+3712, 2)
	a = m.M
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = J
	eU = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = eZ
	Fn9876(m, b+3696, b+2608, b+2592, b+2576, b+2560)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	Fn9120(m, b+3680, 2)
	a = m.M
	lm = *(*float64)(unsafe.Add(a, uint32(b)+3680))
	w = d + base.I32_trunc_sat_f64_u(lm)
	cg = 195
	*(*uint8)(unsafe.Add(a, uint32(w)+16)) = uint8(cg)
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = 4693897258750443520
	ch = 1
	*(*uint16)(unsafe.Add(a, uint32(w))) = uint16(ch)
	ab = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[28])))
	if ab != 0 {
		goto j
	}
	ci = Fn10115(m, 691016)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3296)) = base.F64_convert_i32_u(ci)
	aW = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = aW
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = e2
	Fn9394(m, b+5856, b+2544, 2451552, b+2528)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
k:
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = K
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = e4
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = K
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = e8
	Fn9876(m, b+3664, b+2512, b+2496, b+2480, b+2464)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	ac = 2
	Fn9120(m, b+3648, ac)
	a = m.M
	ln = *(*float64)(unsafe.Add(a, uint32(b)+3648))
	v = d + base.I32_trunc_sat_f64_u(ln)
	cl = 50115
	*(*uint16)(unsafe.Add(a, uint32(v)+16)) = uint16(cl)
	*(*int64)(unsafe.Add(a, uint32(v)+32)) = 4676876062838226944
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = 4693349289642950656
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(ac)
	ad = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[29])))
	if ad != 0 {
		goto l
	}
	cm = Fn10115(m, 691040)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3264)) = base.F64_convert_i32_u(cm)
	aX = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = aX
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = fb
	Fn9394(m, b+5856, b+2448, 2451624, b+2432)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
m:
	fc = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = ff
	Fn10157(m, b+3616, b+2416, 3152, 5258040)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	fg = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = fh
	Fn10157(m, b+3600, b+2400, 128032, 5258112)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	fi = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = fj
	ae = 3
	Fn9120(m, b+3568, ae)
	a = m.M
	lo = *(*float64)(unsafe.Add(a, uint32(b)+3568))
	r = d + base.I32_trunc_sat_f64_u(lo)
	cq = 195
	*(*uint8)(unsafe.Add(a, uint32(r)+16)) = uint8(cq)
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = 4693365232561553408
	lp = *(*float64)(unsafe.Add(a, uint32(b)+3632))
	*(*float64)(unsafe.Add(a, uint32(r)+32)) = lp
	fk = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*uint8)(unsafe.Add(a, uint32(r)+17)) = uint8(fk)
	lq = *(*float64)(unsafe.Add(a, uint32(b)+3584))
	*(*float64)(unsafe.Add(a, uint32(r)+40)) = lq
	fl = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*uint8)(unsafe.Add(a, uint32(r)+18)) = uint8(fl)
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(ae)
	af = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[30])))
	if af != 0 {
		goto n
	}
	cr = Fn10115(m, 691072)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3248)) = base.F64_convert_i32_u(cr)
	aY = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = aY
	fm = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = fo
	Fn9394(m, b+5856, b+2384, 2451696, b+2368)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
o:
	fp = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = fs
	Fn10157(m, b+3536, b+2352, 128032, 5258184)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	ft = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = fu
	ag = 5
	Fn9120(m, b+3504, ag)
	a = m.M
	lr = *(*float64)(unsafe.Add(a, uint32(b)+3504))
	f = d + base.I32_trunc_sat_f64_u(lr)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(eR)
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = lj
	ls = *(*float64)(unsafe.Add(a, uint32(b)+3664))
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = ls
	fv = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(fv)
	lt = *(*float64)(unsafe.Add(a, uint32(b)+3552))
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = lt
	fw = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(fw)
	cu = 7
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(cu)
	lu = *(*float64)(unsafe.Add(a, uint32(b)+3520))
	*(*float64)(unsafe.Add(a, uint32(f)+56)) = lu
	fx = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(fx)
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(ag)
	ah = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[31])))
	if ah != 0 {
		goto p
	}
	cv = Fn10115(m, 691112)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3232)) = base.F64_convert_i32_u(cv)
	aZ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = aZ
	fy = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = fA
	Fn9394(m, b+5856, b+2336, 2451768, b+2320)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
q:
	fB = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = fC
	L = int64(*(*uint32)(unsafe.Add(a, uint32(l4)+8)))
	if L != 72 {
		goto r
	}
	lv = *(*float64)(unsafe.Add(a, uint32(l4)))
	cx = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(lv))+12))
	if cx == 0 {
		goto s
	}
	fD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = fG
	Fn10157(m, b+5856, b+2240, 111680, 5258256)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	lw = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*float64)(unsafe.Add(a, uint32(b)+3728)) = lw
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = a0
	fH = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	fJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	fK = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = fL
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = fJ
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = fI
	Fn9870(m, b+3776, b+2224, b+2208, b+2192)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
d:
	f1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = f2
	Fn10157(m, b+5856, b+2128, 316048, 5258328)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = f3
	lx = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*float64)(unsafe.Add(a, uint32(b)+3776)) = lx
	f4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = f5
	Fn10157(m, b+5856, b+2112, 3152, 5258400)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = a2
	Fn10157(m, b+5856, b+2096, 128032, 5258472)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	ly = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = f6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = ly
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = f8
	Fn10157(m, b+5856, b+2080, 621792, 4642224)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = gc
	Fn2987(m, b+7936, l1, b+2064, b+2048)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	lz = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	gd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	lA = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[25])))
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[26]))))
	aj = 5
	Fn9120(m, b+3344, aj)
	a = m.M
	lB = *(*float64)(unsafe.Add(a, uint32(b)+3344))
	l = d + base.I32_trunc_sat_f64_u(lB)
	cK = 49922
	*(*uint16)(unsafe.Add(a, uint32(l)+18)) = uint16(cK)
	cL = 195
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(cL)
	*(*uint8)(unsafe.Add(a, uint32(l)+17)) = uint8(gd)
	*(*uint8)(unsafe.Add(a, uint32(l)+20)) = uint8(cJ)
	*(*float64)(unsafe.Add(a, uint32(l)+32)) = lz
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = 4681760093488807936
	*(*int64)(unsafe.Add(a, uint32(l)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(l)+48)) = 4693342142817370112
	*(*float64)(unsafe.Add(a, uint32(l)+56)) = lA
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(aj)
	ak = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[27])))
	if ak != 0 {
		goto t
	}
	cM = Fn10115(m, 621816)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = base.F64_convert_i32_u(cM)
	a4 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = a4
	ge = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = gg
	Fn9394(m, b+7920, b+2032, 2378112, b+2016)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
u:
	gh = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = gi
	a5 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = a5
	a6 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = a6
	Fn3492(m, b+5856, l1, b+2000)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3776)) = u
	gj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	lC = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	gk = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1600)))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = gk
	lD = *(*float64)(unsafe.Add(a, uint32(e)+1592))
	*(*float64)(unsafe.Add(a, uint32(b)+3760)) = lD
	gl = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = gl
	lE = *(*float64)(unsafe.Add(a, uint32(e)+1608))
	*(*float64)(unsafe.Add(a, uint32(b)+3728)) = lE
	al = b + 5856
	Fn9120(m, al, 2)
	a = m.M
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = a8
	N = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = N
	gm = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = gn
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = a8
	gp = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = gq
	Fn9876(m, al, b+1984, b+1968, b+1952, b+1936)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	gr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = gs
	Fn9120(m, b+5856, 2)
	a = m.M
	gt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = gu
	lF = *(*float64)(unsafe.Add(a, uint32(b)+3680))
	z = d + base.I32_trunc_sat_f64_u(lF)
	cQ = 195
	*(*uint8)(unsafe.Add(a, uint32(z)+16)) = uint8(cQ)
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = 4691818425859702784
	cR = 1
	*(*uint16)(unsafe.Add(a, uint32(z))) = uint16(cR)
	am = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[32])))
	if am != 0 {
		goto v
	}
	cS = Fn10115(m, 691168)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3168)) = base.F64_convert_i32_u(cS)
	a9 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = a9
	gv = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = gx
	Fn9394(m, b+5856, b+1920, 2451840, b+1904)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
w:
	O = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = O
	gy = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = gz
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = O
	gA = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = gD
	Fn9876(m, b+5856, b+1888, b+1872, b+1856, b+1840)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	gE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = gF
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3648)) = u
	gG = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = gG
	lG = *(*float64)(unsafe.Add(a, uint32(e)+1608))
	*(*float64)(unsafe.Add(a, uint32(b)+3632)) = lG
	Fn9120(m, b+5856, 2)
	a = m.M
	ba = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = ba
	gH = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = gI
	Fn10157(m, b+3584, b+1824, 594632, 2451912)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	P = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = P
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = gO
	Fn9876(m, b+5856, b+1808, b+1792, b+1776, b+1760)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	gP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = gQ
	if 33030144 <= uint32(b+5856) {
		goto e
	}
	cX = *(*int32)(unsafe.Add(a, _consts[20]))
	if uint32(cX-(b+5856)) < 131073 {
		goto e
	}
	Fn8678(m, b+5856)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
e:
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = 4683238386872352768
	gR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = gS
	Fn10157(m, b+5856, b+1744, 3152, 5258544)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = bc
	Fn10157(m, b+3520, b+1728, 128032, 5258616)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	gT = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = gU
	an = 4
	Fn9120(m, b+3456, an)
	a = m.M
	bZ = *(*float64)(unsafe.Add(a, uint32(b)+3456))
	p = d + base.I32_trunc_sat_f64_u(bZ)
	ao = 195
	*(*uint8)(unsafe.Add(a, uint32(p)+16)) = uint8(ao)
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = 4693390796206899200
	lH = *(*float64)(unsafe.Add(a, uint32(b)+3568))
	*(*float64)(unsafe.Add(a, uint32(p)+32)) = lH
	gV = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(p)+40)) = 4683238386872352768
	*(*uint8)(unsafe.Add(a, uint32(p)+17)) = uint8(gV)
	*(*uint8)(unsafe.Add(a, uint32(p)+18)) = uint8(ao)
	lI = *(*float64)(unsafe.Add(a, uint32(b)+3504))
	*(*float64)(unsafe.Add(a, uint32(p)+48)) = lI
	gW = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*uint8)(unsafe.Add(a, uint32(p)+19)) = uint8(gW)
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(an)
	ap = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[33])))
	if ap != 0 {
		goto x
	}
	c1 = Fn10115(m, 691192)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = base.F64_convert_i32_u(c1)
	be = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = be
	gX = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = gZ
	Fn9394(m, b+5856, b+1712, 2451984, b+1696)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
y:
	g0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	Fn10157(m, b+3440, b+1680, 128032, 5258688)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	lJ = *(*float64)(unsafe.Add(a, uint32(b)+3440))
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	aq = 5
	Fn9120(m, b+3424, aq)
	a = m.M
	lK = *(*float64)(unsafe.Add(a, uint32(b)+3424))
	g = d + base.I32_trunc_sat_f64_u(lK)
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(gj)
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = lC
	lL = *(*float64)(unsafe.Add(a, uint32(b)+3664))
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = lL
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	c4 = 7
	*(*uint8)(unsafe.Add(a, uint32(g)+19)) = uint8(c4)
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(g4)
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(g2)
	*(*uint8)(unsafe.Add(a, uint32(g)+20)) = uint8(g3)
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = bZ
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = 0
	*(*float64)(unsafe.Add(a, uint32(g)+56)) = lJ
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(aq)
	ar = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[34])))
	if ar != 0 {
		goto z
	}
	c5 = Fn10115(m, 691240)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = base.F64_convert_i32_u(c5)
	bf = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = bf
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = g7
	Fn9394(m, b+5856, b+1664, 2452056, b+1648)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
A:
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = g9
	if L != 72 {
		goto B
	}
	lM = *(*float64)(unsafe.Add(a, uint32(l4)))
	c7 = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(lM))+12))
	if c7 == 0 {
		goto C
	}
	ha = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = hd
	Fn10157(m, b+5856, b+1568, 111680, 5258760)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	lN = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*float64)(unsafe.Add(a, uint32(b)+3728)) = lN
	bg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = bg
	he = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	hg = *(*int64)(unsafe.Add(a, uint32(l4)))
	hh = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = hi
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = hg
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = hf
	Fn9870(m, b+5856, b+1552, b+1536, b+1520)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	hj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = hk
f:
	hy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = hz
	Fn10157(m, b+5856, b+1456, 316048, 5258832)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	hA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = hA
	lO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*float64)(unsafe.Add(a, uint32(b)+3776)) = lO
	hB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = hC
	Fn10157(m, b+5856, b+1440, 3152, 5258904)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = bk
	Fn10157(m, b+5856, b+1424, 128032, 5258976)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	lP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	hD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = hD
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = lP
	hE = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = hF
	Fn10157(m, b+5856, b+1408, 621792, 4642224)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	hG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = hJ
	Fn2987(m, b+7936, l1, b+1392, b+1376)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	lQ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	hK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	lR = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[25])))
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[26]))))
	at = 5
	Fn9120(m, b+3344, at)
	a = m.M
	lS = *(*float64)(unsafe.Add(a, uint32(b)+3344))
	n = d + base.I32_trunc_sat_f64_u(lS)
	dk = 49922
	*(*uint16)(unsafe.Add(a, uint32(n)+18)) = uint16(dk)
	dl = 195
	*(*uint8)(unsafe.Add(a, uint32(n)+16)) = uint8(dl)
	*(*uint8)(unsafe.Add(a, uint32(n)+17)) = uint8(hK)
	*(*uint8)(unsafe.Add(a, uint32(n)+20)) = uint8(dj)
	*(*float64)(unsafe.Add(a, uint32(n)+32)) = lQ
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = 4681760093488807936
	*(*int64)(unsafe.Add(a, uint32(n)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(n)+48)) = 4693342142817370112
	*(*float64)(unsafe.Add(a, uint32(n)+56)) = lR
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(at)
	au = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[27])))
	if au != 0 {
		goto D
	}
	dm = Fn10115(m, 621816)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = base.F64_convert_i32_u(dm)
	bm = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = bm
	hL = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = hN
	Fn9394(m, b+7920, b+1360, 2378112, b+1344)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
E:
	hO = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = hP
	bn = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = bn
	bo = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = bo
	Fn3492(m, b+5856, l1, b+1328)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3776)) = u
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	lT = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	hR = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1600)))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = hR
	lU = *(*float64)(unsafe.Add(a, uint32(e)+1592))
	*(*float64)(unsafe.Add(a, uint32(b)+3760)) = lU
	hS = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = hS
	lV = *(*float64)(unsafe.Add(a, uint32(e)+1608))
	*(*float64)(unsafe.Add(a, uint32(b)+3728)) = lV
	av = b + 5856
	Fn9120(m, av, 2)
	a = m.M
	bp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = bq
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = Q
	hT = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = hU
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = bq
	hV = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = hW
	Fn9876(m, av, b+1312, b+1296, b+1280, b+1264)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	hX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = hY
	Fn9120(m, b+5856, 2)
	a = m.M
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = h0
	lW = *(*float64)(unsafe.Add(a, uint32(b)+3680))
	C = d + base.I32_trunc_sat_f64_u(lW)
	dq = 195
	*(*uint8)(unsafe.Add(a, uint32(C)+16)) = uint8(dq)
	*(*int64)(unsafe.Add(a, uint32(C)+24)) = 4693897258750443520
	dr = 1
	*(*uint16)(unsafe.Add(a, uint32(C))) = uint16(dr)
	aw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[35])))
	if aw != 0 {
		goto F
	}
	ds = Fn10115(m, 691296)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = base.F64_convert_i32_u(ds)
	br = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = br
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = h3
	Fn9394(m, b+5856, b+1248, 2452128, b+1232)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
G:
	R = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = R
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = h5
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = R
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = h9
	Fn9876(m, b+5856, b+1216, b+1200, b+1184, b+1168)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	ia = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ig
	Fn10157(m, b+3632, b+1152, 3152, 5259048)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	ih = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ii
	Fn10157(m, b+5856, b+1136, 128032, 5259120)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = bs
	ax = 3
	Fn9120(m, b+5856, ax)
	a = m.M
	ij = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = ik
	lX = *(*float64)(unsafe.Add(a, uint32(b)+3584))
	s = d + base.I32_trunc_sat_f64_u(lX)
	dx = 195
	*(*uint8)(unsafe.Add(a, uint32(s)+16)) = uint8(dx)
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = 4693366194634227712
	lY = *(*float64)(unsafe.Add(a, uint32(b)+3648))
	*(*float64)(unsafe.Add(a, uint32(s)+32)) = lY
	il = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*uint8)(unsafe.Add(a, uint32(s)+17)) = uint8(il)
	lZ = *(*float64)(unsafe.Add(a, uint32(b)+3600))
	*(*float64)(unsafe.Add(a, uint32(s)+40)) = lZ
	im = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*uint8)(unsafe.Add(a, uint32(s)+18)) = uint8(im)
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(ax)
	ay = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[36])))
	if ay != 0 {
		goto H
	}
	dy = Fn10115(m, 691320)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = base.F64_convert_i32_u(dy)
	bu = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bu
	in = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = in
	io = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = ip
	Fn9394(m, b+5856, b+1120, 2452200, b+1104)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
I:
	iq = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = is
	it = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = it
	Fn10157(m, b+3552, b+1088, 128032, 5259192)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	iu = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = iv
	az = 5
	Fn9120(m, b+5856, az)
	a = m.M
	iw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = ix
	l7 = *(*float64)(unsafe.Add(a, uint32(b)+3520))
	h = d + base.I32_trunc_sat_f64_u(l7)
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(hQ)
	*(*float64)(unsafe.Add(a, uint32(h)+24)) = lT
	l8 = *(*float64)(unsafe.Add(a, uint32(b)+3664))
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = l8
	iy = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(iy)
	l9 = *(*float64)(unsafe.Add(a, uint32(b)+3568))
	*(*float64)(unsafe.Add(a, uint32(h)+40)) = l9
	iz = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+18)) = uint8(iz)
	dB = 7
	*(*uint8)(unsafe.Add(a, uint32(h)+19)) = uint8(dB)
	ma = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	*(*float64)(unsafe.Add(a, uint32(h)+56)) = ma
	iA = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*uint8)(unsafe.Add(a, uint32(h)+20)) = uint8(iA)
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(az)
	aA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[37])))
	if aA != 0 {
		goto J
	}
	dC = Fn10115(m, 691360)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2992)) = base.F64_convert_i32_u(dC)
	bv = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bv
	iB = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = iD
	Fn9394(m, b+5856, b+1072, 2452272, b+1056)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
K:
	iE = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = iF
	if L != 72 {
		goto L
	}
	mb = *(*float64)(unsafe.Add(a, uint32(l4)))
	dE = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(mb))+12))
	if dE == 0 {
		goto M
	}
	iG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = iJ
	Fn10157(m, b+5856, b+976, 111680, 5259264)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	mc = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*float64)(unsafe.Add(a, uint32(b)+3728)) = mc
	bw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bw
	iK = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	iM = *(*int64)(unsafe.Add(a, uint32(l4)))
	iN = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = iO
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = iM
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = iL
	Fn9870(m, b+5856, b+960, b+944, b+928)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	iP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = iQ
g:
	i4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = i5
	Fn10157(m, b+5856, b+864, 316048, 5259336)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = i6
	md = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*float64)(unsafe.Add(a, uint32(b)+3776)) = md
	i7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = i8
	Fn10157(m, b+5856, b+848, 3152, 5259408)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bA
	Fn10157(m, b+5856, b+832, 128032, 5259480)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	me = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = i9
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = me
	ja = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = jb
	Fn10157(m, b+5856, b+816, 621792, 4642224)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	jc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = jd
	je = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = je
	jf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = jf
	Fn2987(m, b+7936, l1, b+800, b+784)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	mf = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	jg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	mg = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[25])))
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[26]))))
	aC = 5
	Fn9120(m, b+3344, aC)
	a = m.M
	mh = *(*float64)(unsafe.Add(a, uint32(b)+3344))
	o = d + base.I32_trunc_sat_f64_u(mh)
	dR = 49922
	*(*uint16)(unsafe.Add(a, uint32(o)+18)) = uint16(dR)
	dS = 195
	*(*uint8)(unsafe.Add(a, uint32(o)+16)) = uint8(dS)
	*(*uint8)(unsafe.Add(a, uint32(o)+17)) = uint8(jg)
	*(*uint8)(unsafe.Add(a, uint32(o)+20)) = uint8(dQ)
	*(*float64)(unsafe.Add(a, uint32(o)+32)) = mf
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = 4681760093488807936
	*(*int64)(unsafe.Add(a, uint32(o)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(o)+48)) = 4693342142817370112
	*(*float64)(unsafe.Add(a, uint32(o)+56)) = mg
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(aC)
	aD = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[27])))
	if aD != 0 {
		goto N
	}
	dT = Fn10115(m, 621816)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = base.F64_convert_i32_u(dT)
	bC = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bC
	jh = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = jj
	Fn9394(m, b+7920, b+768, 2378112, b+752)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
O:
	jk = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = jl
	bD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = bD
	bE = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bE
	Fn3492(m, b+5856, l1, b+736)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3776)) = u
	jm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	mi = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	jn = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1600)))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = jn
	mj = *(*float64)(unsafe.Add(a, uint32(e)+1592))
	*(*float64)(unsafe.Add(a, uint32(b)+3760)) = mj
	jo = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = jo
	mk = *(*float64)(unsafe.Add(a, uint32(e)+1608))
	*(*float64)(unsafe.Add(a, uint32(b)+3728)) = mk
	aE = b + 5856
	Fn9120(m, aE, 2)
	a = m.M
	bF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = bG
	S = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = S
	jp = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = jp
	jq = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = jq
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bG
	jr = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = jr
	js = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = js
	Fn9876(m, aE, b+720, b+704, b+688, b+672)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	jt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = ju
	Fn9120(m, b+5856, 2)
	a = m.M
	jv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = jv
	jw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = jw
	ml = *(*float64)(unsafe.Add(a, uint32(b)+3680))
	F = d + base.I32_trunc_sat_f64_u(ml)
	dX = 195
	*(*uint8)(unsafe.Add(a, uint32(F)+16)) = uint8(dX)
	*(*int64)(unsafe.Add(a, uint32(F)+24)) = 4693897258750443520
	dY = 1
	*(*uint16)(unsafe.Add(a, uint32(F))) = uint16(dY)
	aF = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[38])))
	if aF != 0 {
		goto P
	}
	dZ = Fn10115(m, 691416)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = base.F64_convert_i32_u(dZ)
	bH = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bH
	jx = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = jy
	jz = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = jz
	Fn9394(m, b+5856, b+656, 2452344, b+640)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
Q:
	T = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = T
	jA = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = jA
	jB = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = jB
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = T
	jC = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = jC
	jD = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = jD
	jE = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = jF
	Fn9876(m, b+5856, b+624, b+608, b+592, b+576)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	jG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = jG
	jH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = jH
	jI = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = jJ
	Fn10157(m, b+5856, b+560, 594632, 2452416)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	jK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = jK
	jL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = jN
	Fn10157(m, b+5856, b+544, 594632, 2452488)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	jO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = jP
	W = Fn10106(m, 0, 2)
	a = m.M
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = jR
	Fn10157(m, b+2896, b+528, 594632, 2452560)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	jS = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = jS
	jT = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = jT
	Fn10112(m, W, 0, b+512)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+W))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = 72
	b0 = base.F64_convert_i32_u(W)
	*(*float64)(unsafe.Add(a, uint32(b)+3616)) = b0
	jU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = jV
	Fn10157(m, b+5856, b+496, 3152, 5259552)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bI
	Fn10157(m, b+5856, b+480, 128032, 5259624)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = bK
	aG = 5
	Fn9120(m, b+5856, aG)
	a = m.M
	jW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = jW
	jX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = jX
	mm = *(*float64)(unsafe.Add(a, uint32(b)+3552))
	i = d + base.I32_trunc_sat_f64_u(mm)
	d7 = 195
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(d7)
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4693396568642945024
	mn = *(*float64)(unsafe.Add(a, uint32(b)+3648))
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = mn
	jY = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*uint8)(unsafe.Add(a, uint32(i)+17)) = uint8(jY)
	mo = *(*float64)(unsafe.Add(a, uint32(b)+3632))
	*(*float64)(unsafe.Add(a, uint32(i)+40)) = mo
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*float64)(unsafe.Add(a, uint32(i)+48)) = b0
	*(*uint8)(unsafe.Add(a, uint32(i)+18)) = uint8(jZ)
	d8 = 72
	*(*uint8)(unsafe.Add(a, uint32(i)+19)) = uint8(d8)
	mp = *(*float64)(unsafe.Add(a, uint32(b)+3568))
	*(*float64)(unsafe.Add(a, uint32(i)+56)) = mp
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*uint8)(unsafe.Add(a, uint32(i)+20)) = uint8(j0)
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(aG)
	aH = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[39])))
	if aH != 0 {
		goto R
	}
	d9 = Fn10115(m, 691440)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2880)) = base.F64_convert_i32_u(d9)
	bM = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bM
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = j1
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = j2
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = j3
	Fn9394(m, b+5856, b+464, 2452632, b+448)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
S:
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = j4
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = j5
	j6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = j6
	j7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = j7
	Fn10157(m, b+5856, b+432, 128032, 5259696)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = bN
	aI = 5
	Fn9120(m, b+5856, aI)
	a = m.M
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = j8
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = j9
	mq = *(*float64)(unsafe.Add(a, uint32(b)+3456))
	j = d + base.I32_trunc_sat_f64_u(mq)
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(jm)
	*(*float64)(unsafe.Add(a, uint32(j)+24)) = mi
	mr = *(*float64)(unsafe.Add(a, uint32(b)+3664))
	*(*float64)(unsafe.Add(a, uint32(j)+32)) = mr
	ka = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*uint8)(unsafe.Add(a, uint32(j)+17)) = uint8(ka)
	ms = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	*(*float64)(unsafe.Add(a, uint32(j)+40)) = ms
	kb = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(j)+48)) = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+18)) = uint8(kb)
	ec = 7
	*(*uint8)(unsafe.Add(a, uint32(j)+19)) = uint8(ec)
	mt = *(*float64)(unsafe.Add(a, uint32(b)+3504))
	*(*float64)(unsafe.Add(a, uint32(j)+56)) = mt
	kc = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*uint8)(unsafe.Add(a, uint32(j)+20)) = uint8(kc)
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(aI)
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[40])))
	if aJ != 0 {
		goto T
	}
	ed = Fn10115(m, 691496)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2864)) = base.F64_convert_i32_u(ed)
	bP = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bP
	kd = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = kd
	ke = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = kf
	Fn9394(m, b+5856, b+416, 2452704, b+400)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
U:
	kg = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = kg
	kh = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = kh
	mu = *(*float64)(unsafe.Add(a, uint32(l5)))
	ki = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	aK = 2
	Fn9120(m, b+5856, aK)
	a = m.M
	kj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = kj
	kk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = kk
	mv = *(*float64)(unsafe.Add(a, uint32(b)+3776))
	t = d + base.I32_trunc_sat_f64_u(mv)
	*(*uint8)(unsafe.Add(a, uint32(t)+16)) = uint8(ki)
	ef = 195
	*(*uint8)(unsafe.Add(a, uint32(t)+17)) = uint8(ef)
	*(*int64)(unsafe.Add(a, uint32(t)+32)) = 4658498825491578880
	*(*float64)(unsafe.Add(a, uint32(t)+24)) = mu
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(aK)
	aL = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[41])))
	if aL != 0 {
		goto V
	}
	eg = Fn10115(m, 691552)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2848)) = base.F64_convert_i32_u(eg)
	bQ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bQ
	kl = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = kl
	km = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = km
	kn = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = kn
	Fn9394(m, b+5856, b+384, 2452776, b+368)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
W:
	ko = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = ko
	kp = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = kp
	kq = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1600)))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = 37
	mw = *(*float64)(unsafe.Add(a, uint32(e)+1592))
	*(*float64)(unsafe.Add(a, uint32(b)+3712)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = kq
	*(*float64)(unsafe.Add(a, uint32(b)+3728)) = mw
	kr = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1616)))
	mx = *(*float64)(unsafe.Add(a, uint32(e)+1608))
	*(*float64)(unsafe.Add(a, uint32(b)+3696)) = mx
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = kr
	aM = b + 5856
	Fn9120(m, aM, 2)
	a = m.M
	bR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = bS
	U = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = U
	ks = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ks
	kt = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = kt
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bS
	ku = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ku
	kv = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = kv
	Fn9876(m, aM, b+352, b+336, b+320, b+304)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	kw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = kw
	kx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = kx
	Fn9120(m, b+5856, 2)
	a = m.M
	ky = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = kz
	my = *(*float64)(unsafe.Add(a, uint32(b)+3648))
	G = d + base.I32_trunc_sat_f64_u(my)
	ej = 195
	*(*uint8)(unsafe.Add(a, uint32(G)+16)) = uint8(ej)
	*(*int64)(unsafe.Add(a, uint32(G)+24)) = 4693811153246093312
	ek = 1
	*(*uint16)(unsafe.Add(a, uint32(G))) = uint16(ek)
	aN = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[42])))
	if aN != 0 {
		goto X
	}
	el = Fn10115(m, 691584)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = base.F64_convert_i32_u(el)
	bT = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bT
	kA = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = kA
	kB = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = kB
	kC = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = kC
	Fn9394(m, b+5856, b+288, 2452848, b+272)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
Y:
	V = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = V
	kD = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = kD
	kE = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = kE
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = V
	kF = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = kF
	kG = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = kG
	kH = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = kH
	kI = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = kI
	Fn9876(m, b+5856, b+256, b+240, b+224, b+208)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = kJ
	kK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = kK
	aO = 4
	Fn9120(m, b+5856, aO)
	a = m.M
	kL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = kL
	kM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = kM
	mz = *(*float64)(unsafe.Add(a, uint32(b)+3616))
	q = d + base.I32_trunc_sat_f64_u(mz)
	aP = 195
	*(*uint8)(unsafe.Add(a, uint32(q)+16)) = uint8(aP)
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = 4682032222616682496
	mA = *(*float64)(unsafe.Add(a, uint32(b)+3760))
	*(*float64)(unsafe.Add(a, uint32(q)+32)) = mA
	kN = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(q)+40)) = 4682411554128265216
	*(*uint8)(unsafe.Add(a, uint32(q)+17)) = uint8(kN)
	*(*uint8)(unsafe.Add(a, uint32(q)+18)) = uint8(aP)
	mB = *(*float64)(unsafe.Add(a, uint32(b)+3632))
	*(*float64)(unsafe.Add(a, uint32(q)+48)) = mB
	kO = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*uint8)(unsafe.Add(a, uint32(q)+19)) = uint8(kO)
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(aO)
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[43])))
	if aQ != 0 {
		goto Z
	}
	eo = Fn10115(m, 691608)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = base.F64_convert_i32_u(eo)
	bU = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bU
	kP = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = kP
	kQ = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = kQ
	kR = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = kR
	Fn9394(m, b+5856, b+192, 2452920, b+176)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
aa:
	kS = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kS
	kT = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kT
	if L != 72 {
		goto ab
	}
	mC = *(*float64)(unsafe.Add(a, uint32(l4)))
	eq = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(mC))+12))
	if eq == 0 {
		goto ac
	}
	kU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = kU
	kV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = kV
	kW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = kW
	kX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = kX
	Fn10157(m, b+5856, b+96, 111680, 5259768)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	mD = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*float64)(unsafe.Add(a, uint32(b)+3728)) = mD
	bV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bV
	kY = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = kY
	kZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	k0 = *(*int64)(unsafe.Add(a, uint32(l4)))
	k1 = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k1
	k2 = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k2
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = k0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = kZ
	Fn9870(m, b+5856, b+80, b+64, b+48)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
b:
	m.G0 = b + 7952
	return
a:
	return
h:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(aa)
	goto i
j:
	*(*uint16)(unsafe.Add(a, uint32(w)+6)) = uint16(ab)
	goto k
l:
	*(*uint16)(unsafe.Add(a, uint32(v)+6)) = uint16(ad)
	goto m
n:
	*(*uint16)(unsafe.Add(a, uint32(r)+6)) = uint16(af)
	goto o
p:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(ah)
	goto q
r:
	fT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = fW
	Fn10157(m, b+5856, b+2304, 111680, 6283536)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = X
	fX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = f0
	Fn9870(m, b+5856, b+2288, b+2272, b+2256)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	goto d
s:
	cA = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	x = Fn10049(m, cA, 72)
	a = m.M
	y = d + x
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = x + 16
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(y))) = ai
	fM = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = fN
	Fn10109(m, x, ai, b+2176)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y))) = 1
	a1 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = a1
	*(*float64)(unsafe.Add(a, uint32(b)+3216)) = base.F64_convert_i32_u(x)
	fO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	fP = *(*int64)(unsafe.Add(a, uint32(l4)))
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = fQ
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = fP
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = fO
	Fn9301(m, b+5856, b+2160, b+2144)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	fR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = fS
	goto d
t:
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(ak)
	goto u
v:
	*(*uint16)(unsafe.Add(a, uint32(z)+6)) = uint16(am)
	goto w
x:
	*(*uint16)(unsafe.Add(a, uint32(p)+6)) = uint16(ap)
	goto y
z:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(ar)
	goto A
B:
	hs = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = ht
	Fn10157(m, b+5856, b+1632, 111680, 6283608)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = bi
	hu = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	hv = *(*int64)(unsafe.Add(a, uint32(l4)))
	hw = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = hx
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = hv
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = hu
	Fn9870(m, b+5856, b+1616, b+1600, b+1584)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	goto f
C:
	da = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	A = Fn10049(m, da, 72)
	a = m.M
	B = d + A
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = A + 16
	as = 0
	*(*int32)(unsafe.Add(a, uint32(B))) = as
	hl = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = hm
	Fn10109(m, A, as, b+1504)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B))) = 1
	bh = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = bh
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = base.F64_convert_i32_u(A)
	hn = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	ho = *(*int64)(unsafe.Add(a, uint32(l4)))
	hp = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = hp
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = ho
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = hn
	Fn9301(m, b+5856, b+1488, b+1472)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	hq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = hr
	goto f
D:
	*(*uint16)(unsafe.Add(a, uint32(n)+6)) = uint16(au)
	goto E
F:
	*(*uint16)(unsafe.Add(a, uint32(C)+6)) = uint16(aw)
	goto G
H:
	*(*uint16)(unsafe.Add(a, uint32(s)+6)) = uint16(ay)
	goto I
J:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(aA)
	goto K
L:
	iY = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = iZ
	Fn10157(m, b+5856, b+1040, 111680, 6283680)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = by
	i0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	i1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = i3
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = i1
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = i0
	Fn9870(m, b+5856, b+1024, b+1008, b+992)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	goto g
M:
	dH = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	D = Fn10049(m, dH, 72)
	a = m.M
	E = d + D
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = D + 16
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(E))) = aB
	iR = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = iS
	Fn10109(m, D, aB, b+912)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E))) = 1
	bx = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = bx
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = base.F64_convert_i32_u(D)
	iT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	iU = *(*int64)(unsafe.Add(a, uint32(l4)))
	iV = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = iV
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = iU
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = iT
	Fn9301(m, b+5856, b+896, b+880)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	iW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = iX
	goto g
N:
	*(*uint16)(unsafe.Add(a, uint32(o)+6)) = uint16(aD)
	goto O
P:
	*(*uint16)(unsafe.Add(a, uint32(F)+6)) = uint16(aF)
	goto Q
R:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(aH)
	goto S
T:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(aJ)
	goto U
V:
	*(*uint16)(unsafe.Add(a, uint32(t)+6)) = uint16(aL)
	goto W
X:
	*(*uint16)(unsafe.Add(a, uint32(G)+6)) = uint16(aN)
	goto Y
Z:
	*(*uint16)(unsafe.Add(a, uint32(q)+6)) = uint16(aQ)
	goto aa
ab:
	k8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = k8
	k9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = k9
	Fn10157(m, b+5856, b+160, 111680, 6283752)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bX
	la = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	lb = *(*int64)(unsafe.Add(a, uint32(l4)))
	lc = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = lc
	ld = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ld
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = lb
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = la
	Fn9870(m, b+5856, b+144, b+128, b+112)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	goto b
ac:
	et = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	H = Fn10049(m, et, 72)
	a = m.M
	I = d + H
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = 2
	aR = 16
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = H + aR
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(I))) = aS
	k3 = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k3
	k4 = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k4
	Fn10109(m, H, aS, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I))) = 1
	bW = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = bW
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = base.F64_convert_i32_u(H)
	k5 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	k6 = *(*int64)(unsafe.Add(a, uint32(l4)))
	k7 = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b))) = k7
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k6
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k5
	Fn9301(m, b+5856, b+aR, b)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4532(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var f, b, g, h, i, j, k int32
	var c, l, n, o, p, q, r, s, t, u, v, w, x, y, z, A int64
	var d, e float64
	f = m.G0
	b = f - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, _consts[20]))
	if uint32(g-(b+112)) < 131073 {
		goto d
	}
	Fn8678(m, b+112)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
d:
	c = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(c+-1) {
		goto e
	}
	d = *(*float64)(unsafe.Add(a, uint32(l2)))
	e = float64(0)
	if base.F64_gt(d, e)|base.F64_lt(d, e) == 1 {
		goto b
	}
c:
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
f:
	m.G0 = b + 2160
	return
a:
	return
b:
	o = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = p
	Fn10157(m, b+96, b+64, 97528, 2902560)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+104))
	if q&4294967167 != 67 {
		goto c
	}
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = x
	y = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	Fn4533(m, l0, l1, b+48, b+32, b+16, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto f
e:
	if c == 0 {
		goto c
	}
	l = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = n
	i = Fn10003(m, b+80)
	a = m.M
	if i == 0 {
		goto c
	}
	goto b
	goto b
}
func Fn4533(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var cs, b, ct, cu, cv, cw, cx, cy, cz, f, u, cA, Z, cB, cC, d int32
	var cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS int32
	var cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8 int32
	var c9, aa, ab, h, ac, K, da, db, dc, ad, dd, de, df, dg, dh, ae int32
	var v, af, s, L, ag, di, dj, ah, dk, dl, dm, dn, do, dp, dq, dr int32
	var ds, dt, ai, aj, i, ak, N, du, dv, dw, al, dx, dy, dz, dA, dB int32
	var dC, dD, am, an, j, ao, O, dE, dF, dG, ap, dH, dI, dJ, dK, dL int32
	var dM, aq, ar, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ int32
	var d0, d1, d2, d3, d4, d5, d6, d7, d8, as, d9, at, ea, eb, w, x int32
	var au, ec, ed, p int32
	var c, av, ee, ef, aw, eg, eh, P, ei, ej, ek, ax, el, em, en, eo int64
	var ep, ay, eq, Q, R, y, er, es, az, et, eu, ev, ew, ex, ey, ez int64
	var eA, aA, z, aB, aC, eB, eC, eD, aD, eE, eF, eG, eH, eI, eJ, eK int64
	var eL, eM, eN, eO, eP, aE, A, aF, aG, eQ, eR, eS, aH, eT, eU, eV int64
	var eW, aI, eX, eY, eZ, e0, aJ, aK, e1, e2, e3, e4, e5, e6, e7, e8 int64
	var e9, fa, aL, aM, fb, fc, fd, fe, aN, B, aO, aP, ff, fg, fh, aQ int64
	var fi, fj, fk, fl, aR, fm, fn, fo, fp, aS, aT, aU, aV, fq, fr, fs int64
	var ft, fu, fv, fw, fx, aW, aX, fy, fz, fA, fB, fC, aY, aZ, fD, a0 int64
	var a1, C, fE, fF, fG, fH, a2, fI, fJ, fK, fL, fM, fN, fO, a3, fP int64
	var a4, q, a5, a6, fQ, fR, fS, fT, a7, fU, k, fV, S, a8, fW, fX int64
	var T, fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, gc int64
	var gd, ge, gf, l, gg, U, a9, gh, gi, g, D, ba, gj, gk, gl, gm int64
	var bb, gn, gp, bc, gq, gr, bd, gs, E, gt, gu, gv, gw, be, gx, gy int64
	var gz, gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK, n, gL, V, bf int64
	var gM, gN, W, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX, gY, gZ, g0 int64
	var g1, g2, g3, g4, g5, bg, bh, g6, g7, g8, g9, ha, hb, hc, hd, he int64
	var hf, hg, hh, hi, hj, hk, hl, hm, hn, ho, hp, hq, hr, o, hs, ht int64
	var hu, hv, hw, hx, hy, hz, hA, hB, hC, hD, hE, hF, hG, hH, bi, bj int64
	var hI, bk, hJ, hK, hL, hM, hN, hO, hP, hQ, hR, hS, hT, hU, hV, hW int64
	var hX, hY, hZ, h0, h1, F, bl, bm, bn, h2, h3, h4, bo, h5, h6, bp int64
	var h7, h8, bq, br, h9, ia, ib, ic, id, ie, ig, ih, ii, ij, G, bs int64
	var bt, bu, ik, il, im, bv, in, io, ip, iq, ir, is, bw, bx, it, iu int64
	var iv, iw, ix, iy, iz, iA, iB, iC, H, by, bz, bA, iD, iE, iF, bB int64
	var iG, iH, iI, iJ, iK, iL, bC, bD, iM, iN, iO, iP, iQ, iR, iS, iT int64
	var iU, iV, I, bE, bF, bG, iW, iX, iY, bH, iZ, i0, i1, i2, i3, i4 int64
	var bI, bJ, i5, i6, i7, i8, i9, ja, jb, jc, jd, je, J, bK, bL, bM int64
	var jf, jg, jh, bN, ji, jj, jk, jl, jm, jn, jo, jp, jq, jr, js, jt int64
	var bO, ju, jv, jw, bP, bQ, jx, jy, jz, jA int64
	var bR, bS, jB, r, jC, jD, jE, t, bT, bU, jF, bV, bW, jG, bX, bY float64
	var bZ, b0, jH, b1, b2, b3, b4, jI, jJ, b5, b6, jK, jL, jM, jN, b7 float64
	var jO, X, jP, jQ, b8, jR, e, jS, b9, ca, cb, cc, jT, cd, ce, jU float64
	var jV, cf, jW, Y, jX, jY, cg, ch, ci, cj, jZ, ck, cl, j0, cm, cn float64
	var j1, co, cp, j2, cq, cr float64
	cs = m.G0
	b = cs - 6000
	m.G0 = b
	if 33030144 <= uint32(b+3952) {
		goto A
	}
	ct = *(*int32)(unsafe.Add(a, _consts[20]))
	if uint32(ct-(b+3952)) < 131073 {
		goto A
	}
	Fn8678(m, b+3952)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
A:
	c = 0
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
	cv = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cv != 0 {
		goto ae
	}
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l3))) = 4607182418800017408
ae:
	cw = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if cw != 0 {
		goto af
	}
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l4))) = 0
af:
	av = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(av+-1) {
		goto ag
	}
	bR = *(*float64)(unsafe.Add(a, uint32(l2)))
	bS = float64(0)
	if base.F64_gt(bR, bS)|base.F64_lt(bR, bS) != 1 {
		goto k
	}
ah:
	aw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aw == 0 {
		goto B
	}
	if aw != 7 {
		goto ai
	}
	jB = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(jB) == 0 {
		goto B
	}
ai:
	eg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = eh
	Fn10157(m, b+3616, b+2800, 97528, 2902128)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = P
	r = *(*float64)(unsafe.Add(a, uint32(b)+3616))
	*(*float64)(unsafe.Add(a, uint32(b)+3936)) = r
	ei = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = ej
	Fn10157(m, b+3616, b+2784, 97528, 2902200)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	jC = *(*float64)(unsafe.Add(a, uint32(b)+3616))
	ek = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	Fn9120(m, b+3888, 2)
	a = m.M
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	jD = *(*float64)(unsafe.Add(a, uint32(b)+3888))
	u = f + base.I32_trunc_sat_f64_u(jD)
	*(*uint8)(unsafe.Add(a, uint32(u)+16)) = uint8(ek)
	*(*float64)(unsafe.Add(a, uint32(u)+24)) = jC
	cA = 1
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(cA)
	Z = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[44])))
	if Z != 0 {
		goto aj
	}
	cB = Fn10115(m, 207368)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3600)) = base.F64_convert_i32_u(cB)
	ax = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = ax
	el = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = en
	Fn9394(m, b+3616, b+2768, 2184792, b+2752)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
ak:
	d = f + l1
	jE = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3904)) = jE
	eo = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = ep
	ay = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = ay
	eq = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = eq
	Fn10157(m, b+3616, b+2736, 104176, 2902272)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = R
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = Q
	er = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = er
	es = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = es
	Fn9870(m, b+3584, b+2720, b+2704, b+2688)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	t = base.F64_convert_i32_u(l1)
	az = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	if 1 < uint64(az+-1) {
		goto al
	}
	bT = *(*float64)(unsafe.Add(a, uint32(b)+3584))
	bU = float64(0)
	if base.F64_gt(bT, bU)|base.F64_lt(bT, bU) == 1 {
		goto C
	}
D:
	fC = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = fC
	aY = 37
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = aY
	jI = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+3840)) = jI
	*(*float64)(unsafe.Add(a, uint32(b)+3824)) = t
	aZ = int64(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	jJ = *(*float64)(unsafe.Add(a, uint32(d)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+3808)) = jJ
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = aY
	*(*float64)(unsafe.Add(a, uint32(b)+3856)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = aZ
	fD = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = fD
	Fn10157(m, b+3616, b+2016, 128488, 2902992)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = a1
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = C
	fE = *(*int64)(unsafe.Add(a, uint32(b)+3840))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+3848))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = fF
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = a0
	fG = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = fH
	Fn9876(m, b+3376, b+2000, b+1984, b+1968, b+1952)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	if 1 < uint64(a2+-1) {
		goto am
	}
	b5 = *(*float64)(unsafe.Add(a, uint32(b)+3376))
	b6 = float64(0)
	if base.F64_gt(b5, b6)|base.F64_lt(b5, b6) != 1 {
		goto l
	}
an:
	a7 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	jL = *(*float64)(unsafe.Add(a, uint32(d)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+3776)) = jL
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = a7
	fU = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = fU
	Fn10157(m, b+3760, b+1920, 128488, 2903064)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+3768))
	if aa != 72 {
		goto ao
	}
	if P != 1 {
		goto m
	}
	if base.F64_gt(r, float64(-1)) == 0 {
		goto E
	}
	if base.F64_lt(r, float64(4.294967296e+09)) == 0 {
		goto E
	}
	h = base.I32_trunc_sat_f64_u(r)
ap:
	if 2147483646 < uint32(h) {
		goto F
	}
	if base.F64_ne(r, base.F64_convert_i32_u(h)) != 0 {
		goto F
	}
	jM = *(*float64)(unsafe.Add(a, uint32(b)+3760))
	ac = base.I32_trunc_sat_f64_u(jM)
	K = f + ac
	da = *(*int32)(unsafe.Add(a, uint32(K)))
	if uint32(da) <= uint32(h) {
		goto d
	}
	db = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if uint32(db) <= uint32(h) {
		goto d
	}
	dc = *(*int32)(unsafe.Add(a, uint32(K)+4))
	k = *(*int64)(unsafe.Add(a, uint32(f+dc+h<<3)))
	if k == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(k) {
		goto aq
	}
	T = 1
	X = base.F64_reinterpret_i64(k)
G:
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = T
	*(*float64)(unsafe.Add(a, uint32(b)+3744)) = X
n:
	ge = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = gf
	Fn9551(m, b+3616, b+1792)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	jP = *(*float64)(unsafe.Add(a, uint32(b)+3616))
	ae = base.I32_trunc_sat_f64_u(jP)
	v = f + ae
	af = *(*int32)(unsafe.Add(a, uint32(v)))
	if af < 1 {
		goto c
	}
	s = 0
	L = f
	ag = af
ar:
	if uint32(ag) <= uint32(s) {
		goto e
	}
	di = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if uint32(di) <= uint32(s) {
		goto e
	}
	dj = *(*int32)(unsafe.Add(a, uint32(v)+4))
	l = *(*int64)(unsafe.Add(a, uint32(L+dj)))
	if l == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(l) {
		goto as
	}
	g = 1
	e = base.F64_reinterpret_i64(l)
H:
	jS = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+3712)) = jS
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+3728)) = e
	ba = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = D
	gj = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = gm
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = g
	Fn9876(m, b+3200, b+1760, b+1744, b+1728, b+1712)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	if 1 < uint64(bb+-1) {
		goto at
	}
	b9 = *(*float64)(unsafe.Add(a, uint32(b)+3200))
	ca = float64(0)
	if base.F64_gt(b9, ca)|base.F64_lt(b9, ca) == 1 {
		goto I
	}
b:
	aq = s + 1
	ar = *(*int32)(unsafe.Add(a, uint32(v)))
	if aq < ar {
		s = aq
		L = L + 8
		ag = ar
		goto ar
	}
c:
	jY = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+3904)) = jY
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = F
	bl = 4683534705256038400
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = bl
	bm = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = bm
	bn = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = F
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	h4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = h4
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = h3
	Fn9876(m, b+3088, b+1008, b+992, b+976, b+960)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	if 1 < uint64(bo+-1) {
		goto au
	}
	cg = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	ch = float64(0)
	if base.F64_gt(cg, ch)|base.F64_lt(cg, ch) == 1 {
		goto J
	}
f:
	jZ = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+3904)) = jZ
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = G
	bs = 4683478080407207936
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = bs
	bt = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = bt
	bu = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = G
	ik = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	im = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = im
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = il
	Fn9876(m, b+3024, b+832, b+816, b+800, b+784)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	if 1 < uint64(bv+-1) {
		goto av
	}
	ck = *(*float64)(unsafe.Add(a, uint32(b)+3024))
	cl = float64(0)
	if base.F64_gt(ck, cl)|base.F64_lt(ck, cl) == 1 {
		goto K
	}
o:
	j0 = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+3904)) = j0
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = H
	by = 4683481378942091264
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = by
	bz = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = bz
	bA = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = H
	iD = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	iF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = iF
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = iE
	Fn9876(m, b+2976, b+640, b+624, b+608, b+592)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	if 1 < uint64(bB+-1) {
		goto aw
	}
	cm = *(*float64)(unsafe.Add(a, uint32(b)+2976))
	cn = float64(0)
	if base.F64_gt(cm, cn)|base.F64_lt(cm, cn) == 1 {
		goto L
	}
p:
	j1 = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+3904)) = j1
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = I
	bE = 4683479729674649600
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = bE
	bF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = bF
	bG = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = I
	iW = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	iY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = iY
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = iX
	Fn9876(m, b+2928, b+448, b+432, b+416, b+400)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	if 1 < uint64(bH+-1) {
		goto ax
	}
	co = *(*float64)(unsafe.Add(a, uint32(b)+2928))
	cp = float64(0)
	if base.F64_gt(co, cp)|base.F64_lt(co, cp) == 1 {
		goto M
	}
q:
	j2 = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+3904)) = j2
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = J
	bK = 4686368146720817152
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = bK
	bL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = bL
	bM = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = J
	jf = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	jh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = jh
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = jg
	Fn9876(m, b+2880, b+256, b+240, b+224, b+208)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	if 1 < uint64(bN+-1) {
		goto ay
	}
	cq = *(*float64)(unsafe.Add(a, uint32(b)+2880))
	cr = float64(0)
	if base.F64_gt(cq, cr)|base.F64_lt(cq, cr) == 1 {
		goto r
	}
	p = b + 3920
g:
	jz = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = jA
	m.G0 = b + 6000
	return
a:
	return
k:
	p = l2
	goto g
ag:
	if av == 0 {
		goto k
	}
	ee = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = ef
	cx = Fn10003(m, b+2816)
	a = m.M
	if cx == 0 {
		goto k
	}
	goto ah
h:
	aN = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	jH = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+3840)) = jH
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3856)) = t
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = B
	aO = 4683920084081573888
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = aO
	aP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = aN
	ff = *(*int64)(unsafe.Add(a, uint32(b)+3840))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = fh
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = aO
	Fn9876(m, b+3440, b+2240, b+2224, b+2208, b+2192)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	if 1 < uint64(aQ+-1) {
		goto az
	}
	b1 = *(*float64)(unsafe.Add(a, uint32(b)+3440))
	b2 = float64(0)
	if base.F64_gt(b1, b2)|base.F64_lt(b1, b2) == 1 {
		goto N
	}
	goto c
O:
	fb = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = fe
	Fn9166(m, b+3616, b+2272, 127912, b+2256, 2185008, 1)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	goto h
s:
	e9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = fa
	Fn10157(m, b+3616, b+2288, 127912, 2902776)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = aL
	goto O
B:
	Fn10017(m, 42, 96968)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	*(*uint16)(unsafe.Add(a, uint32(u)+6)) = uint16(Z)
	goto ak
C:
	ev = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = ew
	Fn10157(m, b+3840, b+2656, 368, 2902344)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	ex = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+3840))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+3848))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = eA
	Fn9166(m, b+3616, b+2640, 368, b+2624, 2184864, 1)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	aA = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	jF = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+3840)) = jF
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3856)) = t
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = z
	aB = 4683538553546735616
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = aB
	aC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = aA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+3840))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = eD
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = aB
	Fn9876(m, b+3552, b+2608, b+2592, b+2576, b+2560)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	if 1 < uint64(aD+-1) {
		goto aA
	}
	bV = *(*float64)(unsafe.Add(a, uint32(b)+3552))
	bW = float64(0)
	if base.F64_gt(bV, bW)|base.F64_lt(bV, bW) == 1 {
		goto P
	}
i:
	aE = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	jG = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+3840)) = jG
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = A
	aF = 4683526458918830080
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = aF
	aG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = A
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+3840))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	eS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = eS
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = eR
	Fn9876(m, b+3504, b+2464, b+2448, b+2432, b+2416)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	if 1 < uint64(aH+-1) {
		goto aB
	}
	bX = *(*float64)(unsafe.Add(a, uint32(b)+3504))
	bY = float64(0)
	if base.F64_gt(bX, bY)|base.F64_lt(bX, bY) == 1 {
		goto Q
	}
	goto h
al:
	if az == 0 {
		goto D
	}
	et = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = eu
	cF = Fn10003(m, b+2672)
	a = m.M
	if cF == 0 {
		goto D
	}
	goto C
P:
	eG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = eH
	Fn10157(m, b+3824, b+2528, 128088, 2902416)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	cL = *(*int32)(unsafe.Add(a, uint32(b)+3832))
	if cL != 2 {
		goto i
	}
	eI = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = eL
	Fn10157(m, b+3808, b+2512, 128088, 2902488)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	eM = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = eP
	Fn9166(m, b+3616, b+2496, 128088, b+2480, 2184936, 1)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	goto i
aA:
	if aD == 0 {
		goto i
	}
	eE = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = eF
	cJ = Fn10003(m, b+2544)
	a = m.M
	if cJ == 0 {
		goto i
	}
	goto P
Q:
	eV = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = eW
	aI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(aI+-1) {
		goto aC
	}
	bZ = *(*float64)(unsafe.Add(a, uint32(l3)))
	b0 = float64(0)
	if base.F64_gt(bZ, b0)|base.F64_lt(bZ, b0) == 1 {
		goto R
	}
	goto s
aB:
	if aH == 0 {
		goto h
	}
	eT = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = eU
	cP = Fn10003(m, b+2400)
	a = m.M
	if cP == 0 {
		goto h
	}
	goto Q
R:
	eZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = e0
	Fn10157(m, b+3792, b+2368, 127912, 2902704)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	aJ = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = aJ
	aK = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = aK
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = e6
	Fn4534(m, b+3616, l1, b+2352, b+2336, b+2320, b+2304)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = e8
	goto O
aC:
	if aI == 0 {
		goto s
	}
	eX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = eY
	cQ = Fn10003(m, b+2384)
	a = m.M
	if cQ == 0 {
		goto s
	}
	goto R
N:
	fk = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = fl
	aR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(aR+-1) {
		goto aD
	}
	b3 = *(*float64)(unsafe.Add(a, uint32(l3)))
	b4 = float64(0)
	if base.F64_gt(b3, b4)|base.F64_lt(b3, b4) == 1 {
		goto S
	}
T:
	fw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = fx
	Fn10157(m, b+3616, b+2064, 136208, 2902920)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = aW
aE:
	fy = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = fB
	Fn9166(m, b+3616, b+2048, 136208, b+2032, 2185080, 1)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	goto c
az:
	if aQ == 0 {
		goto c
	}
	fi = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = fj
	cX = Fn10003(m, b+2176)
	a = m.M
	if cX == 0 {
		goto c
	}
	goto N
S:
	fo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = fp
	Fn10157(m, b+3616, b+2144, 136208, 2902848)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = aT
	aU = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = aU
	aV = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = aS
	fq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = ft
	Fn4534(m, b+3616, l1, b+2128, b+2112, b+2096, b+2080)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	fu = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = fv
	goto aE
aD:
	if aR == 0 {
		goto T
	}
	fm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = fn
	cY = Fn10003(m, b+2160)
	a = m.M
	if cY == 0 {
		goto T
	}
	goto S
l:
	fK = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	if fK&4294967167 != 67 {
		goto aF
	}
	fL = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = fM
aG:
	a3 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = 4683926956029247488
	fP = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = fP
	jK = *(*float64)(unsafe.Add(a, uint32(b)+3616))
	*(*float64)(unsafe.Add(a, uint32(b)+3328)) = jK
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = 4686365947697561600
	Fn10143(m, b+3776, 3, b+3312)
	a = m.M
	a4 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = a4
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = q
	a5 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = q
	a6 = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fR
	Fn9118(m, b+3296, b+64, b+48, b+32, b+16)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	fS = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b))) = fT
	Fn10015(m, b)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
am:
	if a2 == 0 {
		goto l
	}
	fI = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = fJ
	c5 = Fn10003(m, b+1936)
	a = m.M
	if c5 != 0 {
		goto an
	}
	goto l
aF:
	fN = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fO
	Fn9072(m, b+3616, b+80)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	goto aG
m:
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = gb
	Fn9878(m, b+3616, b+1872, b+1856)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	gc = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = gd
	goto n
ao:
	if aa&-129 != 67 {
		goto m
	}
	if P != 1 {
		goto m
	}
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = f5
	Fn9060(m, b+3616, b+1904, b+1888)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = f7
	goto n
E:
	if base.F64_gt(r, float64(0)) != 0 {
		goto aH
	}
	ab = 0
aI:
	h = ab
	goto ap
aH:
	ab = -1
	goto aI
F:
	fY = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = f1
	Fn9878(m, b+3744, b+1840, b+1824)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	goto n
d:
	*(*float64)(unsafe.Add(a, uint32(b)+3232)) = base.F64_convert_i32_u(ac)
	a8 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = a8
	fW = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = fW
	Fn9424(m, b+3616, b+1808, h)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	fX = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	jO = *(*float64)(unsafe.Add(a, uint32(b)+3616))
	T = fX
	X = jO
	goto G
aq:
	if k&4398046511104 == 0 {
		goto aJ
	}
	ad = b + 3616
	*(*int64)(unsafe.Add(a, uint32(ad)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(ad))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
	fV = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	jN = *(*float64)(unsafe.Add(a, uint32(b)+3616))
	S = fV
	b7 = jN
aK:
	if base.I32_wrap_i64(S) != 0 {
		T = S
		X = b7
		goto G
	}
	goto d
aJ:
	S = int64(uint64(k)>>43) & 255
	b7 = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto aK
e:
	*(*float64)(unsafe.Add(a, uint32(b)+3216)) = base.F64_convert_i32_u(ae)
	a9 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = a9
	gh = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = gh
	Fn9424(m, b+3616, b+1776, s)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	gi = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	jR = *(*float64)(unsafe.Add(a, uint32(b)+3616))
	g = gi
	e = jR
	goto H
as:
	if l&4398046511104 == 0 {
		goto aL
	}
	ah = b + 3616
	*(*int64)(unsafe.Add(a, uint32(ah)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(ah))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
	gg = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	jQ = *(*float64)(unsafe.Add(a, uint32(b)+3616))
	U = gg
	b8 = jQ
aM:
	if base.I32_wrap_i64(U) != 0 {
		g = U
		e = b8
		goto H
	}
	goto e
aL:
	U = int64(uint64(l)>>43) & 255
	b8 = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto aM
I:
	bc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(bc+-1) {
		goto aN
	}
	cb = *(*float64)(unsafe.Add(a, uint32(l3)))
	cc = float64(0)
	if base.F64_gt(cb, cc)|base.F64_lt(cb, cc) == 1 {
		goto U
	}
V:
	am = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if am != 72 {
		goto aO
	}
	if g != 1 {
		goto t
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto W
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto W
	}
	j = base.I32_trunc_sat_f64_u(e)
aP:
	if 2147483646 < uint32(j) {
		goto X
	}
	if base.F64_ne(e, base.F64_convert_i32_u(j)) != 0 {
		goto X
	}
	jX = *(*float64)(unsafe.Add(a, uint32(l2)))
	ao = base.I32_trunc_sat_f64_u(jX)
	O = f + ao
	dE = *(*int32)(unsafe.Add(a, uint32(O)))
	if uint32(dE) <= uint32(j) {
		goto u
	}
	dF = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if uint32(dF) <= uint32(j) {
		goto u
	}
	dG = *(*int32)(unsafe.Add(a, uint32(O)+4))
	o = *(*int64)(unsafe.Add(a, uint32(f+dG+j<<3)))
	if o == 0 {
		goto u
	}
	if 18444492273895866367 < uint64(o) {
		goto aQ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = o
v:
	bj = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = bj
	hI = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = hI
	if base.I32_wrap_i64(bj) != 0 {
		goto aR
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = base.F64_convert_i32_u(ao)
	bk = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bk
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = hJ
	Fn9424(m, b+3680, b+1120, j)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
aR:
	hK = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = hL
w:
	if base.I32_wrap_i64(g) != 1 {
		goto aS
	}
	hM = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = hR
	Fn9292(m, b+3616, b+1056, b+1040, b+1024)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	hS = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = hT
	goto b
at:
	if bb == 0 {
		goto b
	}
	gn = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = gp
	dm = Fn10003(m, b+1696)
	a = m.M
	if dm == 0 {
		goto b
	}
	goto I
U:
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3696)) = t
	bd = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	jT = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3680)) = jT
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = bd
	gs = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = gs
	Fn10157(m, b+3664, b+1664, 102744, 2903136)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = E
	gt = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = gw
	Fn9870(m, b+3168, b+1648, b+1632, b+1616)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	if 1 < uint64(be+-1) {
		goto aT
	}
	cd = *(*float64)(unsafe.Add(a, uint32(b)+3168))
	ce = float64(0)
	if base.F64_gt(cd, ce)|base.F64_lt(cd, ce) == 1 {
		goto Y
	}
x:
	ai = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ai != 72 {
		goto aU
	}
	if g != 1 {
		goto y
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto Z
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto Z
	}
	i = base.I32_trunc_sat_f64_u(e)
aV:
	if 2147483646 < uint32(i) {
		goto aa
	}
	if base.F64_ne(e, base.F64_convert_i32_u(i)) != 0 {
		goto aa
	}
	jU = *(*float64)(unsafe.Add(a, uint32(l2)))
	ak = base.I32_trunc_sat_f64_u(jU)
	N = f + ak
	du = *(*int32)(unsafe.Add(a, uint32(N)))
	if uint32(du) <= uint32(i) {
		goto j
	}
	dv = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if uint32(dv) <= uint32(i) {
		goto j
	}
	dw = *(*int32)(unsafe.Add(a, uint32(N)+4))
	n = *(*int64)(unsafe.Add(a, uint32(f+dw+i<<3)))
	if n == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(n) {
		goto aW
	}
	Y = base.F64_reinterpret_i64(n)
	W = 1
ab:
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = W
	*(*float64)(unsafe.Add(a, uint32(b)+3632)) = Y
z:
	bg = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = bg
	bh = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = bh
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = g7
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = bg
	g8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = hb
	Fn4534(m, b+3648, l1, b+1376, b+1360, b+1344, b+1328)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
aX:
	if base.I32_wrap_i64(g) != 1 {
		goto aY
	}
	hc = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = hh
	Fn9292(m, b+3616, b+1264, b+1248, b+1232)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	hi = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = hj
	goto b
aN:
	if bc == 0 {
		goto V
	}
	gq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = gr
	dn = Fn10003(m, b+1680)
	a = m.M
	if dn == 0 {
		goto V
	}
	goto U
Y:
	gz = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = gA
	dr = Fn10129(m, b+1584, 134080, 8)
	a = m.M
	if dr == 0 {
		goto x
	}
	gB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = gC
	Fn10157(m, b+3632, b+1568, 134080, 2903496)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	gD = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = gK
	Fn4535(m, b+3648, b+1552, b+1536, b+1520, b+1504)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	goto aX
aT:
	if be == 0 {
		goto x
	}
	gx = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = gy
	dq = Fn10003(m, b+1600)
	a = m.M
	if dq == 0 {
		goto x
	}
	goto Y
y:
	g0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = g3
	Fn9878(m, b+3616, b+1456, b+1440)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = g5
	goto z
aU:
	if ai&-129 != 67 {
		goto y
	}
	if g != 1 {
		goto y
	}
	gU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = gX
	Fn9060(m, b+3616, b+1488, b+1472)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	gY = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = gZ
	goto z
Z:
	if base.F64_gt(e, float64(0)) != 0 {
		goto aZ
	}
	aj = 0
a0:
	i = aj
	goto aV
aZ:
	aj = -1
	goto a0
aa:
	gO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = gR
	Fn9878(m, b+3616, b+1424, b+1408)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	gS = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = gT
	goto z
j:
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = base.F64_convert_i32_u(ak)
	bf = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = bf
	gM = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = gM
	Fn9424(m, b+3616, b+1392, i)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	gN = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	jW = *(*float64)(unsafe.Add(a, uint32(b)+3616))
	Y = jW
	W = gN
	goto ab
aW:
	if n&4398046511104 == 0 {
		goto a1
	}
	al = b + 3616
	*(*int64)(unsafe.Add(a, uint32(al)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(al))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
	gL = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	jV = *(*float64)(unsafe.Add(a, uint32(b)+3616))
	cf = jV
	V = gL
a2:
	if base.I32_wrap_i64(V) != 0 {
		Y = cf
		W = V
		goto ab
	}
	goto j
a1:
	cf = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	V = int64(uint64(n)>>43) & 255
	goto a2
aY:
	hk = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = hp
	Fn9292(m, b+3616, b+1312, b+1296, b+1280)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	hq = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = hr
	goto b
u:
	bi = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = bi
	goto v
t:
	hC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = hF
	Fn9878(m, b+3616, b+1184, b+1168)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	hG = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = hH
	goto w
aO:
	if am&-129 != 67 {
		goto t
	}
	if g != 1 {
		goto t
	}
	hw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = hz
	Fn9060(m, b+3616, b+1216, b+1200)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	hA = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = hB
	goto w
W:
	if base.F64_gt(e, float64(0)) != 0 {
		goto a3
	}
	an = 0
a4:
	j = an
	goto aP
a3:
	an = -1
	goto a4
X:
	hs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = hv
	Fn9878(m, b+3696, b+1152, b+1136)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	goto w
aQ:
	if o&4398046511104 != 0 {
		ap = b + 3616
		*(*int64)(unsafe.Add(a, uint32(ap)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ap))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3616)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto v
aS:
	hU = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = hZ
	Fn9292(m, b+3616, b+1104, b+1088, b+1072)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = h1
	goto b
J:
	bp = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(bp+-1) {
		goto a5
	}
	ci = *(*float64)(unsafe.Add(a, uint32(l4)))
	cj = float64(0)
	if base.F64_gt(ci, cj)|base.F64_lt(ci, cj) == 1 {
		goto ac
	}
ad:
	ib = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ie
	Fn10157(m, b+3872, b+880, 128032, 2903568)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	ig = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ij
	Fn9166(m, b+3616, b+864, 128032, b+848, 2185368, 1)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	goto f
au:
	if bo == 0 {
		goto f
	}
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = h6
	dO = Fn10003(m, b+944)
	a = m.M
	if dO == 0 {
		goto f
	}
	goto J
ac:
	bq = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = bq
	br = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = br
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ia
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bq
	Fn9166(m, b+3616, b+912, 128032, b+896, 2185296, 1)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	goto f
a5:
	if bp == 0 {
		goto ad
	}
	h7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = h8
	dP = Fn10003(m, b+928)
	a = m.M
	if dP == 0 {
		goto ad
	}
	goto ac
K:
	ip = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = is
	Fn10157(m, b+3616, b+752, 127208, 2903640)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bx
	it = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = iy
	Fn4535(m, b+3856, b+736, b+720, b+704, b+688)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	iz = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = iC
	Fn9166(m, b+3616, b+672, 127208, b+656, 2185440, 1)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	goto o
av:
	if bv == 0 {
		goto o
	}
	in = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = in
	io = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = io
	dU = Fn10003(m, b+768)
	a = m.M
	if dU == 0 {
		goto o
	}
	goto K
L:
	iI = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = iL
	Fn10157(m, b+3616, b+560, 127256, 2903712)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bD
	iM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = iR
	Fn4535(m, b+3856, b+544, b+528, b+512, b+496)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	iS = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = iV
	Fn9166(m, b+3616, b+480, 127256, b+464, 2185512, 1)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	goto p
aw:
	if bB == 0 {
		goto p
	}
	iG = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = iH
	dZ = Fn10003(m, b+576)
	a = m.M
	if dZ == 0 {
		goto p
	}
	goto L
M:
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = i4
	Fn10157(m, b+3616, b+368, 127232, 2903784)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bJ
	i5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ja
	Fn4535(m, b+3856, b+352, b+336, b+320, b+304)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	jb = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = jd
	je = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = je
	Fn9166(m, b+3616, b+288, 127232, b+272, 2185584, 1)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	goto q
ax:
	if bH == 0 {
		goto q
	}
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = i0
	d4 = Fn10003(m, b+384)
	a = m.M
	if d4 == 0 {
		goto q
	}
	goto M
r:
	jk = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = jl
	at = b + 3616
	Fn9120(m, at, 2)
	a = m.M
	jm = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = jp
	Fn10157(m, at, b+176, 207456, 2903856)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	jq = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = jr
	eb = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	w = Fn10049(m, eb, 72)
	a = m.M
	x = f + w
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = w + 16
	au = 0
	*(*int32)(unsafe.Add(a, uint32(x))) = au
	js = *(*int64)(unsafe.Add(a, uint32(b)+3848))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(b)+3840))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = jt
	Fn10109(m, w, au, b+160)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2832)) = base.F64_convert_i32_u(w)
	bO = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bO
	ju = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = jv
	jw = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = jw
	Fn9309(m, b+3616, b+144, b+128)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = bQ
	jx = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = jy
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bP
	Fn9166(m, b+3616, b+112, 207456, b+96, 2185656, 1)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	p = b + 3920
	goto g
ay:
	as = b + 3920
	if bN == 0 {
		p = as
		goto g
	}
	ji = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = jj
	d9 = Fn10003(m, b+192)
	a = m.M
	if d9 == 0 {
		p = as
		goto g
	}
	goto r
	goto r
}
func Fn4534(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var t, b, u, v, i, j, e, d, w, k, x, y, l, z, A, B int32
	var C, D, E, F, G, H, I, J, K, L int32
	var c, n, o, p, N, O, h, P, Q, R, S, T, U, V, W, f int64
	var X, Y, Z, aa, ab, ac, ad, ae, q, af, ag, ah, ai, aj, ak, al int64
	var am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB int64
	var aC, aD, aE, g, aF, aG, aH, aI, aJ, aK, aL, aM int64
	var aN, aO, aP, aQ, aR, r, s float64
	t = m.G0
	b = t - 2624
	m.G0 = b
	if 33030144 <= uint32(b+576) {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, _consts[20]))
	if uint32(u-(b+576)) < 131073 {
		goto d
	}
	Fn8678(m, b+576)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	j = 3
	e = Fn10114(m, l1, j)
	a = m.M
	d = i + e
	aN = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = aN
	n = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(n)
	if uint32(base.I32_wrap_i64(n)) < uint32(j) {
		goto h
	}
	Fn10056(m, e)
	a = m.M
h:
	aO = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = aO
	o = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(o)
	if uint32(base.I32_wrap_i64(o)) < 3 {
		goto i
	}
	Fn10056(m, e)
	a = m.M
i:
	aP = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = aP
	p = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+48)) = uint8(p)
	if uint32(base.I32_wrap_i64(p)) < 3 {
		goto j
	}
	Fn10056(m, e)
	a = m.M
j:
	N = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = O
	Fn8719(m, b+448, b+384)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+448))
	if base.F64_eq(aQ, float64(0)) != 0 {
		goto k
	}
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if h == 0 {
		goto e
	}
	aR = *(*float64)(unsafe.Add(a, uint32(l2)))
	k = base.I32_trunc_sat_f64_u(aR)
	if h != 7 {
		goto l
	}
	if k == 0 {
		goto e
	}
l:
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	y = Fn10113(m, x+1092, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_u(y)
	l = base.I32_wrap_i64(h)
	if l == 81 {
		goto m
	}
	if l != 72 {
		goto n
	}
	z = *(*int32)(unsafe.Add(a, uint32(i+k)+12))
	if z == 0 {
		goto o
	}
	P = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Q
	Fn10157(m, b+512, b+160, 97256, 2902632)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	U = *(*int64)(unsafe.Add(a, uint32(l2)))
	V = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = T
	Fn9870(m, b+528, b+144, b+128, b+112)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
p:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ac
f:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aM
q:
	m.G0 = b + 2624
	return
a:
	return
g:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aK
	goto f
b:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = g
	aF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g
	Fn9106(m, b+496, b+208, b+192, b+176)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto g
e:
	Fn10017(m, 42, 97192)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aE
	Fn4532(m, l0, I, b+368, b+352, b+336, b+320)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto q
n:
	ap = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aq
	Fn10157(m, b+480, b+48, 97256, 6192528)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	au = *(*int64)(unsafe.Add(a, uint32(l2)))
	av = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b))) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = at
	Fn9870(m, b+544, b+32, b+16, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto f
m:
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ae
	Fn8778(m, b+416, b+304)
	a = m.M
	q = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if 1 < uint64(q+-1) {
		goto r
	}
	r = *(*float64)(unsafe.Add(a, uint32(b)+416))
	s = float64(0)
	if base.F64_gt(r, s)|base.F64_lt(r, s) == 1 {
		goto c
	}
	goto b
o:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = f
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f
	Fn8733(m, b+528, b+96, b+80, b+64)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto p
c:
	ah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ai
	Fn10157(m, b+464, b+272, 97256, 6192456)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	am = *(*int64)(unsafe.Add(a, uint32(l2)))
	an = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = al
	Fn9870(m, b+496, b+256, b+240, b+224)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto g
r:
	if q == 0 {
		goto b
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ag
	D = Fn10003(m, b+288)
	a = m.M
	if D == 0 {
		goto b
	}
	goto c
	goto c
}
func Fn4617(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var de, a, df, dg, dh, di, dj, d, f, dk, aJ, aj, aK, e, aL, dl int32
	var dm, dn, ak, do, dp, dq, aM, dr, ds, dt, g, du, dv, dw, dx, dy int32
	var dz, dA, dB, aN, dC, aO, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM int32
	var dN, dO, dP, dQ, Q, dR, aP, dS, dT, dU, dV, dW, dX, R, dY, aQ int32
	var dZ, d0, d1, d2, d3, d4, d5, d6, aR, d7, d8, d9, ea, S, T, aS int32
	var aT, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, aU, aV, j, aW, al int32
	var el, em, en, eo, ep, eq, er, es, et, eu, ev, ew, am, i, aX, k int32
	var aY, an, ex, ey, ez, eA, eB, eC, eD, aZ, l, a0, ao, eE, eF, eG int32
	var eH, eI, eJ, eK, eL, a1, a2, a3, U, eM, eN, a4, eO, eP, eQ, ap int32
	var eR, a5, V, eS, eT, eU, a6, W, a7, a8, aq, eV, eW, z, a9, ba int32
	var eX, eY, eZ, bb, bc, bd, be, bf, e0, bg, bh, e1, e2, A, bi, n int32
	var bj, ar, e3, e4, e5, e6, e7, e8, e9, fa, fb, bk, fc, fd, fe, ff int32
	var X, Y, bl, fg, fh, fi, fj, fk, fl, bm, bn, bo, Z, fm, fn, bp int32
	var fo, fp, fq, as, fr, bq, aa, fs, ft, fu, br, ab, bs, bt, at, fv int32
	var fw, B, bu, bv, fx, fy, fz, bw, bx, by, bz, bA, fA, bB, bC, fB int32
	var fC, bD, o, bE, au, fD, fE, fF, fG, fH, fI, fJ, fK int32
	var c, fL, fM, bF, bG, fN, fO, fP, fQ, p, fR, fS, fT, fU, q, bH int64
	var bI, fV, fW, fX, fY, fZ, bJ, bK, bL, f0, bM, f1, av, aw, bN, bO int64
	var f2, f3, f4, f5, bP, f6, f7, f8, f9, C, bQ, bR, bS, bT, bU, ga int64
	var gb, gc, gd, ac, ge, gf, gg, gh, gi, gj, gk, bV, gl, gm, bW, bX int64
	var ax, ay, gn, gp, gq, gr, bY, bZ, b0, b1, gs, gt, gu, gv, ad, gw int64
	var gx, gy, gz, gA, gB, gC, b2, b3, gD, gE, gF, b4, gG, b5, gH, gI int64
	var gJ, ae, gK, gL, gM, gN, gO, gP, b6, b7, gQ, gR, gS, b8, gT, gU int64
	var b9, gV, gW, gX, af, gY, gZ, g0, g1, g2, g3, g4, g5, az, g6, ca int64
	var g7, D, cb, cc, ag, g8, g9, ha, cd, ce, cf, cg, hb, hc, hd, he int64
	var hf, hg, ch, hh, hi, hj, hk, hl, hm, hn, ci, cj, ho, hp, hq, hr int64
	var hs, ht, hu, hv, hw, ck, hx, hy, hz, hA, hB, cl, hC, hD, hE, hF int64
	var hG, hH, hI, r, hJ, hK, hL, hM, hN, hO, hP, hQ, hR, hS, hT, hU int64
	var hV, hW, hX, hY, cm, cn, hZ, co, h0, h1, h2, h3, h4, h5, h6, h7 int64
	var h8, cp, h9, ia, ib, aA, ic, cq, cr, id, ie, ig, ih, ii, ij, cs int64
	var ik, il, im, ct, s, in, io, ip, iq, ir, is, aB, it, iu, iv, iw int64
	var ix, iy, aC, iz, iA, iB, iC, iD, iE, cu, t, iF, iG, iH, iI, iJ int64
	var iK, aD, iL, iM, iN, iO, iP, iQ, aE, iR, iS, iT, iU, iV, iW, cv int64
	var cw, iX, cx, iY, iZ, i0, i1, i2, u, aF, i3, i4, i5, i6, i7, cy int64
	var i8, i9, ja, jb, jc, cz, jd, je, jf, jg, jh, ji, jj, jk, jl, jm int64
	var jn, jo, jp, jq, jr, js, jt, ju, jv, jw, jx, jy, jz, jA, jB, jC int64
	var jD, jE, jF, jG, jH, jI, jJ, jK, jL, jM, jN, jO, jP, jQ, jR, jS int64
	var jT, v, jU, jV, jW, jX, jY, jZ, j0, j1, j2, j3, j4, j5, j6, j7 int64
	var j8, j9, ka, kb, cA, cB, kc, cC, kd, ke, kf, kg, kh, ki, kj, E int64
	var cD, cE, ah, kk, kl, km, kn, ko, cF, cG, cH, cI, kp, kq, kr, ks int64
	var kt, ku, kv, kw, cJ, kx, ky, kz, kA, kB, kC, kD, kE, kF, kG, kH int64
	var kI, kJ, kK, kL, kM, kN, cK, cL, kO, cM, kP, kQ, kR, kS, kT, F int64
	var aG, kU, kV, kW, kX, kY, cN, kZ, k0, k1, k2, k3, cO, k4, k5, k6 int64
	var k7, k8, k9, la, lb, lc, ld, le, lf, lg, lh, li, lj, lk, ll, lm int64
	var ln, lo, lp, lq, lr, ls, lt, lu, lv, lw, lx, ly, lz, lA, lB, lC int64
	var lD, lE, lF, lG, lH, lI, G, w, lJ, lK, lL, lM, lN, lO, lP, lQ int64
	var lR, lS, lT, lU, lV, lW, lX, lY, lZ, l3, cP, cQ, l4, cR, l5, l6 int64
	var l7, l8, l9, ma, mb int64
	var mc, ai, md, cS, cT, me, mf, cU, cV, mg, mh, cW, cX, mi, mj, mk float64
	var ml, mm, cY, mn, mo, cZ, c0, c1, mp, mq, mr, ms, h, mt, mu, mv float64
	var mw, mx, my, c2, c3, H, mz, I, mA, c4, c5, c6, mB, mC, J, mD float64
	var mE, x, K, mF, mG, c7, aH, c8, L, mH, mI, mJ, c9, da, db, mK float64
	var mL, N, mM, mN, y, O, mO, mP, dc, aI, dd, P, mQ float64
	_ = eD
	de = m.G0
	a = de - 5280
	m.G0 = a
	if 33030144 <= uint32(a+3216) {
		goto I
	}
	df = *(*int32)(unsafe.Add(b, _consts[20]))
	if uint32(df-(a+3216)) < 131073 {
		goto I
	}
	Fn8678(m, a+3216)
	b = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
I:
	c = 0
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
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2928)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2920)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2912)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2896)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2888)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2880)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = c
	fL = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = fL
	fM = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = fM
	Fn10157(m, a+3200, a+2480, 710344, 5488152)
	b = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	bF = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3184)) = bF
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = bF
	mc = *(*float64)(unsafe.Add(b, uint32(a)+3200))
	bG = int64(*(*uint32)(unsafe.Add(b, uint32(a)+3208)))
	if bG == 72 {
		goto am
	}
	fN = *(*int64)(unsafe.Add(b, uint32(a)+3208))
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = fN
	fO = *(*int64)(unsafe.Add(b, uint32(a)+3200))
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = fO
	Fn9115(m, a+3184, a+2464)
	b = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	fP = *(*int64)(unsafe.Add(b, uint32(a)+3192))
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = fP
	fQ = *(*int64)(unsafe.Add(b, uint32(a)+3184))
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = fQ
	Fn10116(m, a+2448)
	b = m.M
am:
	dj = 0
	d = *(*int32)(unsafe.Add(b, _consts[0]))
	f = d + l1
	dk = *(*int32)(unsafe.Add(b, _consts[1]))
	aJ = base.I32_trunc_sat_f64_u(mc)
	aj = d + aJ
	aK = int32(*(*uint8)(unsafe.Add(b, _consts[2])))
	ai = base.F64_convert_i32_u(l1)
	e = dj
b:
	if bG != 72 {
		goto an
	}
	aL = *(*int32)(unsafe.Add(b, uint32(aj)))
	if aL <= e {
		goto i
	}
	if uint32(aL) <= uint32(e) {
		goto j
	}
	dl = *(*int32)(unsafe.Add(b, uint32(aj)+8))
	if uint32(dl) <= uint32(e) {
		goto j
	}
	dm = *(*int32)(unsafe.Add(b, uint32(aj)+4))
	p = *(*int64)(unsafe.Add(b, uint32(d+dm+e<<3)))
	if p == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(p) {
		goto ao
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = p
k:
	bL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = bL
	f0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+3152)) = f0
	if base.I32_wrap_i64(bL) != 0 {
		goto ap
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2816)) = base.F64_convert_i32_u(aJ)
	bM = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = bM
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = bM
	f1 = *(*int64)(unsafe.Add(b, uint32(a)+2816))
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = f1
	Fn9424(m, a+3152, a+2384, e)
	b = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
ap:
	g = e + 1
l:
	av = *(*int64)(unsafe.Add(b, uint32(a)+3160))
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = av
	aw = *(*int64)(unsafe.Add(b, uint32(a)+3152))
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+3136)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = av
	Fn10157(m, a+5264, a+2368, 125304, 5488224)
	b = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = bN
	bO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+3152)) = bO
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = bO
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = bN
	dv = Fn10129(m, a+2352, 710520, 13)
	b = m.M
	if dv == 0 {
		goto m
	}
	f2 = *(*int64)(unsafe.Add(b, uint32(a)+3176))
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = f2
	f3 = *(*int64)(unsafe.Add(b, uint32(a)+3168))
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = f3
	Fn10157(m, a+3120, a+2336, 262976, 5488296)
	b = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	dx = *(*int32)(unsafe.Add(b, uint32(a)+3128))
	if dx != 72 {
		goto aq
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = 1
	mf = *(*float64)(unsafe.Add(b, uint32(a)+3120))
	dy = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(mf))))
	*(*float64)(unsafe.Add(b, uint32(a)+3104)) = base.F64_convert_i32_u(dy)
ar:
	bP = *(*int64)(unsafe.Add(b, uint32(a)+3112))
	if 1 < uint64(bP+-1) {
		goto as
	}
	cU = *(*float64)(unsafe.Add(b, uint32(a)+3104))
	cV = float64(0)
	if base.F64_gt(cU, cV)|base.F64_lt(cU, cV) == 1 {
		goto J
	}
m:
	gB = *(*int64)(unsafe.Add(b, uint32(a)+3168))
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = gB
	gC = *(*int64)(unsafe.Add(b, uint32(a)+3176))
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = gC
	Fn10157(m, a+5264, a+1952, 125304, 5488584)
	b = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = b2
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+3120)) = b3
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = b3
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = b2
	dP = Fn10129(m, a+1936, 723016, 11)
	b = m.M
	if dP == 0 {
		goto at
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+3104)) = ai
	gD = int64(*(*uint8)(unsafe.Add(b, uint32(f)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = gD
	mj = *(*float64)(unsafe.Add(b, uint32(f)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+3088)) = mj
	gE = *(*int64)(unsafe.Add(b, uint32(a)+3168))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = gE
	gF = *(*int64)(unsafe.Add(b, uint32(a)+3176))
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = gF
	Fn10157(m, a+5264, a+1920, 710344, 5488656)
	b = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+3080)) = b4
	gG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+3072)) = gG
	mk = *(*float64)(unsafe.Add(b, uint32(a)+3072))
	Fn9120(m, a+3056, 2)
	b = m.M
	ml = *(*float64)(unsafe.Add(b, uint32(a)+3056))
	Q = d + base.I32_trunc_sat_f64_u(ml)
	*(*uint8)(unsafe.Add(b, uint32(Q)+16)) = uint8(b4)
	*(*float64)(unsafe.Add(b, uint32(Q)+24)) = mk
	dR = 1
	*(*uint16)(unsafe.Add(b, uint32(Q))) = uint16(dR)
	aP = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[47])))
	if aP != 0 {
		goto au
	}
	dS = Fn10115(m, 723032)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2736)) = base.F64_convert_i32_u(dS)
	b5 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = b5
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = b5
	gH = *(*int64)(unsafe.Add(b, uint32(a)+3056))
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = gH
	gI = *(*int64)(unsafe.Add(b, uint32(a)+3064))
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = gI
	gJ = *(*int64)(unsafe.Add(b, uint32(a)+2736))
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = gJ
	Fn9394(m, a+5264, a+1904, 2478048, a+1888)
	b = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
av:
	ae = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = ae
	gK = *(*int64)(unsafe.Add(b, uint32(a)+3088))
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = gK
	gL = *(*int64)(unsafe.Add(b, uint32(a)+3096))
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = gL
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = ae
	gM = *(*int64)(unsafe.Add(b, uint32(a)+3056))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = gM
	gN = *(*int64)(unsafe.Add(b, uint32(a)+3064))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = gN
	Fn9870(m, a+5264, a+1872, a+1856, a+1840)
	b = m.M
	dU = m.ExcPending
	if dU == 0 {
		e = g
		goto b
	}
a:
	return
j:
	bK = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = bK
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = bK
	goto k
i:
	fX = *(*int64)(unsafe.Add(b, uint32(a)+3192))
	if fX != 0 {
		goto aw
	}
	me = *(*float64)(unsafe.Add(b, uint32(a)+3184))
	if base.I32_trunc_sat_f64_u(me) == 0 {
		goto ax
	}
aw:
	Fn10117(m)
	b = m.M
	fY = *(*int64)(unsafe.Add(b, uint32(a)+3184))
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = fY
	fZ = *(*int64)(unsafe.Add(b, uint32(a)+3192))
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = fZ
	Fn9116(m, a+5264, a+2400)
	b = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
ax:
	bJ = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = bJ
	*(*int64)(unsafe.Add(b, uint32(l0))) = bJ
	m.G0 = a + 5280
	return
an:
	fR = *(*int64)(unsafe.Add(b, uint32(a)+3184))
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = fR
	fS = *(*int64)(unsafe.Add(b, uint32(a)+3192))
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = fS
	Fn9207(m, a+5264, a+2432)
	b = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	fT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = fT
	fU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+3152)) = fU
	md = *(*float64)(unsafe.Add(b, uint32(a)+3184))
	ak = d + base.I32_trunc_sat_f64_u(md)
	do = *(*int32)(unsafe.Add(b, uint32(ak)))
	if uint32(do) < 3 {
		goto n
	}
	dp = *(*int32)(unsafe.Add(b, uint32(ak)+8))
	if uint32(dp) <= 2 {
		goto n
	}
	dq = *(*int32)(unsafe.Add(b, uint32(ak)+4))
	q = *(*int64)(unsafe.Add(b, uint32(d+dq)+16))
	if q == 0 {
		goto n
	}
	if 18444492273895866367 < uint64(q) {
		goto ay
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = q
o:
	bI = *(*int64)(unsafe.Add(b, uint32(a)+2808))
	if 1 < uint64(bI+-1) {
		goto az
	}
	cS = *(*float64)(unsafe.Add(b, uint32(a)+2800))
	cT = float64(0)
	if base.F64_gt(cS, cT)|base.F64_lt(cS, cT) != 1 {
		g = e
		goto l
	}
	goto i
ao:
	if p&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto k
n:
	bH = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = bH
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = bH
	goto o
ay:
	if q&4398046511104 != 0 {
		aM = a + 2800
		*(*int64)(unsafe.Add(b, uint32(aM)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(aM))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto o
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2800)) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto o
az:
	if bI == 0 {
		g = e
		goto l
	}
	fV = *(*int64)(unsafe.Add(b, uint32(a)+2808))
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = fV
	fW = *(*int64)(unsafe.Add(b, uint32(a)+2800))
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = fW
	dr = Fn10003(m, a+2416)
	b = m.M
	if dr == 0 {
		g = e
		goto l
	}
	goto i
aq:
	f4 = *(*int64)(unsafe.Add(b, uint32(a)+3128))
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = f4
	f5 = *(*int64)(unsafe.Add(b, uint32(a)+3120))
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = f5
	Fn9872(m, a+3104, a+2320)
	b = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	goto ar
J:
	f8 = *(*int64)(unsafe.Add(b, uint32(a)+3168))
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = f8
	f9 = *(*int64)(unsafe.Add(b, uint32(a)+3176))
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = f9
	Fn10157(m, a+5264, a+2288, 262976, 5488368)
	b = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = C
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+3120)) = bQ
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = bQ
	if C == 0 {
		goto K
	}
	mg = *(*float64)(unsafe.Add(b, uint32(a)+3104))
	aN = base.I32_trunc_sat_f64_u(mg)
	if C != 7 {
		goto aA
	}
	if aN == 0 {
		goto K
	}
aA:
	dC = Fn10113(m, dk+5973, l1)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+3088)) = base.F64_convert_i32_u(dC)
	aO = base.I32_wrap_i64(C)
	if aO == 81 {
		goto aB
	}
	if aO != 72 {
		goto aC
	}
	dD = *(*int32)(unsafe.Add(b, uint32(d+aN)+12))
	if dD == 0 {
		goto aD
	}
	bR = *(*int64)(unsafe.Add(b, uint32(a)+3128))
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = bR
	bS = *(*int64)(unsafe.Add(b, uint32(a)+3120))
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = bS
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = bS
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = bR
	Fn10157(m, a+3040, a+2128, 97256, 5488440)
	b = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = bT
	bU = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+3024)) = bU
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = bU
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = bT
	ga = *(*int64)(unsafe.Add(b, uint32(a)+3120))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = ga
	gb = *(*int64)(unsafe.Add(b, uint32(a)+3128))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = gb
	gc = *(*int64)(unsafe.Add(b, uint32(a)+3088))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = gc
	gd = *(*int64)(unsafe.Add(b, uint32(a)+3096))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = gd
	Fn9870(m, a+5264, a+2112, a+2096, a+2080)
	b = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
aE:
	mh = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	gi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+3080)) = gi
	*(*float64)(unsafe.Add(b, uint32(a)+3072)) = mh
	e = g
	goto b
as:
	if bP == 0 {
		goto m
	}
	f6 = *(*int64)(unsafe.Add(b, uint32(a)+3112))
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = f6
	f7 = *(*int64)(unsafe.Add(b, uint32(a)+3104))
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = f7
	dA = Fn10003(m, a+2304)
	b = m.M
	if dA == 0 {
		goto m
	}
	goto J
L:
	mi = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	gA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+3080)) = gA
	*(*float64)(unsafe.Add(b, uint32(a)+3072)) = mi
	e = g
	goto b
p:
	ad = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = ad
	gw = *(*int64)(unsafe.Add(b, uint32(a)+3120))
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = gw
	gx = *(*int64)(unsafe.Add(b, uint32(a)+3128))
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = gx
	gy = *(*int64)(unsafe.Add(b, uint32(a)+3088))
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = gy
	gz = *(*int64)(unsafe.Add(b, uint32(a)+3096))
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = gz
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = ad
	Fn9106(m, a+5264, a+2176, a+2160, a+2144)
	b = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	goto L
K:
	Fn10017(m, 42, 97192)
	b = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	bY = *(*int64)(unsafe.Add(b, uint32(a)+3128))
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = bY
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+3120))
	*(*int64)(unsafe.Add(b, uint32(a)+3024)) = bZ
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = bZ
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = bY
	Fn10157(m, a+3008, a+2016, 97256, 6291384)
	b = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = b0
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+2992)) = b1
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = b1
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = b0
	gs = *(*int64)(unsafe.Add(b, uint32(a)+3120))
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = gs
	gt = *(*int64)(unsafe.Add(b, uint32(a)+3128))
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = gt
	gu = *(*int64)(unsafe.Add(b, uint32(a)+3088))
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = gu
	gv = *(*int64)(unsafe.Add(b, uint32(a)+3096))
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = gv
	Fn9870(m, a+3072, a+2000, a+1984, a+1968)
	b = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	e = g
	goto b
aB:
	gj = *(*int64)(unsafe.Add(b, uint32(a)+3128))
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = gj
	gk = *(*int64)(unsafe.Add(b, uint32(a)+3120))
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = gk
	Fn8778(m, a+2768, a+2272)
	b = m.M
	bV = *(*int64)(unsafe.Add(b, uint32(a)+2776))
	if 1 < uint64(bV+-1) {
		goto aF
	}
	cW = *(*float64)(unsafe.Add(b, uint32(a)+2768))
	cX = float64(0)
	if base.F64_gt(cW, cX)|base.F64_lt(cW, cX) == 1 {
		goto M
	}
	goto p
aD:
	ac = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = ac
	ge = *(*int64)(unsafe.Add(b, uint32(a)+3120))
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = ge
	gf = *(*int64)(unsafe.Add(b, uint32(a)+3128))
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = gf
	gg = *(*int64)(unsafe.Add(b, uint32(a)+3088))
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = gg
	gh = *(*int64)(unsafe.Add(b, uint32(a)+3096))
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = gh
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = ac
	Fn8733(m, a+5264, a+2064, a+2048, a+2032)
	b = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	goto aE
M:
	bW = *(*int64)(unsafe.Add(b, uint32(a)+3128))
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = bW
	bX = *(*int64)(unsafe.Add(b, uint32(a)+3120))
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = bX
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = bX
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = bW
	Fn10157(m, a+5264, a+2240, 97256, 5488512)
	b = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = ax
	ay = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+3024)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = ax
	gn = *(*int64)(unsafe.Add(b, uint32(a)+3120))
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = gn
	gp = *(*int64)(unsafe.Add(b, uint32(a)+3128))
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = gp
	gq = *(*int64)(unsafe.Add(b, uint32(a)+3096))
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = gq
	gr = *(*int64)(unsafe.Add(b, uint32(a)+3088))
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = gr
	Fn9870(m, a+5264, a+2224, a+2208, a+2192)
	b = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	goto L
aF:
	if bV == 0 {
		goto p
	}
	gl = *(*int64)(unsafe.Add(b, uint32(a)+2776))
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = gl
	gm = *(*int64)(unsafe.Add(b, uint32(a)+2768))
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = gm
	dH = Fn10003(m, a+2256)
	b = m.M
	if dH == 0 {
		goto p
	}
	goto M
at:
	gO = *(*int64)(unsafe.Add(b, uint32(a)+3168))
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = gO
	gP = *(*int64)(unsafe.Add(b, uint32(a)+3176))
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = gP
	Fn10157(m, a+5264, a+1824, 125304, 5488728)
	b = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = b6
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = b7
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = b7
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = b6
	dW = Fn10129(m, a+1808, 723056, 15)
	b = m.M
	if dW == 0 {
		goto aG
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+3088)) = ai
	gQ = int64(*(*uint8)(unsafe.Add(b, uint32(f)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+3080)) = gQ
	mm = *(*float64)(unsafe.Add(b, uint32(f)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+3072)) = mm
	gR = *(*int64)(unsafe.Add(b, uint32(a)+3168))
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = gR
	gS = *(*int64)(unsafe.Add(b, uint32(a)+3176))
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = gS
	Fn10157(m, a+5264, a+1792, 710344, 5488800)
	b = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = b8
	cY = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*float64)(unsafe.Add(b, uint32(a)+3056)) = cY
	Fn9120(m, a+5264, 2)
	b = m.M
	gT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = gT
	gU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = gU
	mn = *(*float64)(unsafe.Add(b, uint32(a)+3040))
	R = d + base.I32_trunc_sat_f64_u(mn)
	*(*uint8)(unsafe.Add(b, uint32(R)+16)) = uint8(b8)
	*(*float64)(unsafe.Add(b, uint32(R)+24)) = cY
	dY = 1
	*(*uint16)(unsafe.Add(b, uint32(R))) = uint16(dY)
	aQ = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[48])))
	if aQ != 0 {
		goto aH
	}
	dZ = Fn10115(m, 723080)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2704)) = base.F64_convert_i32_u(dZ)
	b9 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = b9
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = b9
	gV = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = gV
	gW = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = gW
	gX = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = gX
	Fn9394(m, a+5264, a+1776, 2478120, a+1760)
	b = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
aI:
	af = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = af
	gY = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = gY
	gZ = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = gZ
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = af
	g0 = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = g0
	g1 = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = g1
	Fn9870(m, a+5264, a+1744, a+1728, a+1712)
	b = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	e = g
	goto b
au:
	*(*uint16)(unsafe.Add(b, uint32(Q)+6)) = uint16(aP)
	goto av
aG:
	g2 = *(*int64)(unsafe.Add(b, uint32(a)+3176))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = g2
	g3 = *(*int64)(unsafe.Add(b, uint32(a)+3168))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = g3
	Fn10157(m, a+3088, a+1696, 430584, 5488872)
	b = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	d3 = *(*int32)(unsafe.Add(b, uint32(a)+3096))
	if d3 != 72 {
		goto aJ
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3080)) = 1
	mo = *(*float64)(unsafe.Add(b, uint32(a)+3088))
	d4 = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(mo))))
	cZ = base.F64_convert_i32_u(d4)
	*(*float64)(unsafe.Add(b, uint32(a)+3072)) = cZ
	c1 = cZ
aK:
	if base.F64_eq(c1, float64(0)) != 0 {
		goto N
	}
O:
	hu = int64(*(*uint8)(unsafe.Add(b, uint32(f)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+2888)) = hu
	ms = *(*float64)(unsafe.Add(b, uint32(f)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+2880)) = ms
	h = float64(0)
aL:
	hv = *(*int64)(unsafe.Add(b, uint32(a)+3136))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = hv
	hw = *(*int64)(unsafe.Add(b, uint32(a)+3144))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = hw
	Fn10157(m, a+5264, a+1664, 430584, 5489088)
	b = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	ck = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = ck
	hx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = hx
	if base.I32_wrap_i64(ck) != 72 {
		goto aM
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = 1
	mt = *(*float64)(unsafe.Add(b, uint32(a)+3056))
	eg = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(mt))))
	*(*float64)(unsafe.Add(b, uint32(a)+3040)) = base.F64_convert_i32_u(eg)
aN:
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = h
	cl = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = cl
	hC = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	if hC != cl {
		goto aO
	}
	mu = *(*float64)(unsafe.Add(b, uint32(a)+3040))
	if base.F64_lt(h, mu) == 0 {
		e = g
		goto b
	}
aP:
	hH = *(*int64)(unsafe.Add(b, uint32(a)+3144))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = hH
	hI = *(*int64)(unsafe.Add(b, uint32(a)+3136))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = hI
	Fn10157(m, a+3024, a+1600, 430584, 5489160)
	b = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+3008)) = h
	aU = *(*int32)(unsafe.Add(b, uint32(a)+3032))
	if aU != 72 {
		goto aQ
	}
	if base.F64_gt(h, float64(-1)) == 0 {
		goto P
	}
	if base.F64_lt(h, float64(4.294967296e+09)) == 0 {
		goto P
	}
	j = base.I32_trunc_sat_f64_u(h)
aR:
	if 2147483646 < uint32(j) {
		goto Q
	}
	if base.F64_ne(h, base.F64_convert_i32_u(j)) != 0 {
		goto Q
	}
	mv = *(*float64)(unsafe.Add(b, uint32(a)+3024))
	aW = base.I32_trunc_sat_f64_u(mv)
	al = d + aW
	el = *(*int32)(unsafe.Add(b, uint32(al)))
	if uint32(el) <= uint32(j) {
		goto q
	}
	em = *(*int32)(unsafe.Add(b, uint32(al)+8))
	if uint32(em) <= uint32(j) {
		goto q
	}
	en = *(*int32)(unsafe.Add(b, uint32(al)+4))
	r = *(*int64)(unsafe.Add(b, uint32(d+en+j<<3)))
	if r == 0 {
		goto q
	}
	if 18444492273895866367 < uint64(r) {
		goto aS
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = r
r:
	cn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = cn
	hZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = hZ
	if base.I32_wrap_i64(cn) != 0 {
		goto aT
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2640)) = base.F64_convert_i32_u(aW)
	co = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = co
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = co
	h0 = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = h0
	Fn9424(m, a+5264, a+1488, j)
	b = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	h1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = h1
	h2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = h2
aT:
	h3 = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = h3
	h4 = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(a)+2992)) = h4
s:
	h5 = *(*int64)(unsafe.Add(b, uint32(a)+3000))
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = h5
	h6 = *(*int64)(unsafe.Add(b, uint32(a)+2992))
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = h6
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+3024)) = h
	h7 = *(*int64)(unsafe.Add(b, uint32(a)+3136))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = h7
	h8 = *(*int64)(unsafe.Add(b, uint32(a)+3144))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = h8
	Fn10157(m, a+5264, a+1472, 430584, 5489232)
	b = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	cp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = cp
	h9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = h9
	if base.I32_wrap_i64(cp) != 72 {
		goto aU
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = 1
	mw = *(*float64)(unsafe.Add(b, uint32(a)+3008))
	et = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(mw))))
	*(*float64)(unsafe.Add(b, uint32(a)+2992)) = base.F64_convert_i32_u(et)
	am = a + 2992
R:
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = 1
	my = *(*float64)(unsafe.Add(b, uint32(am)))
	c2 = base.F64_add(my, float64(-1))
	*(*float64)(unsafe.Add(b, uint32(a)+2976)) = c2
	c3 = c2
aV:
	cs = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = cs
	ik = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+3024)) = ik
	il = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = il
	im = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = im
	i = base.I32_wrap_i64(cs)
	if base.F64_eq(h, c3) != 0 {
		goto aW
	}
	if i != 72 {
		goto aX
	}
	ct = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	if ct != 1 {
		aC = ct
		goto t
	}
	H = *(*float64)(unsafe.Add(b, uint32(a)+2864))
	if base.F64_gt(H, float64(-1)) == 0 {
		goto S
	}
	if base.F64_lt(H, float64(4.294967296e+09)) == 0 {
		goto S
	}
	k = base.I32_trunc_sat_f64_u(H)
aY:
	if 2147483646 < uint32(k) {
		goto T
	}
	if base.F64_ne(H, base.F64_convert_i32_u(k)) != 0 {
		goto T
	}
	mz = *(*float64)(unsafe.Add(b, uint32(a)+2880))
	aY = base.I32_trunc_sat_f64_u(mz)
	an = d + aY
	ex = *(*int32)(unsafe.Add(b, uint32(an)))
	if uint32(ex) <= uint32(k) {
		goto u
	}
	ey = *(*int32)(unsafe.Add(b, uint32(an)+8))
	if uint32(ey) <= uint32(k) {
		goto u
	}
	ez = *(*int32)(unsafe.Add(b, uint32(an)+4))
	s = *(*int64)(unsafe.Add(b, uint32(d+ez+k<<3)))
	if s == 0 {
		goto u
	}
	if 18444492273895866367 < uint64(s) {
		goto aZ
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = s
v:
	cL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = cL
	kO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = kO
	if base.I32_wrap_i64(cL) != 0 {
		goto a0
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2608)) = base.F64_convert_i32_u(aY)
	cM = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = cM
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = cM
	kP = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = kP
	Fn9424(m, a+5264, a+1296, k)
	b = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	kQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = kQ
	kR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = kR
a0:
	kS = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = kS
	kT = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(a)+2992)) = kT
	F = 1
w:
	aG = *(*int64)(unsafe.Add(b, uint32(a)+3000))
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = aG
	kU = *(*int64)(unsafe.Add(b, uint32(a)+2992))
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = kU
	if 1 < uint64(aG+-1) {
		goto a1
	}
	c9 = *(*float64)(unsafe.Add(b, uint32(a)+2992))
	da = float64(0)
	if base.F64_gt(c9, da)|base.F64_lt(c9, da) != 1 {
		goto x
	}
U:
	cO = int64(*(*uint32)(unsafe.Add(b, uint32(a)+3032)))
	fq = *(*int32)(unsafe.Add(b, uint32(a)+3016))
	if fq != 1 {
		goto a2
	}
	as = base.I32_wrap_i64(cO)
	if as == 72 {
		goto a3
	}
	if as == 81 {
		goto a4
	}
	if as != 0 {
		goto a5
	}
	Fn10017(m, 42, 96824)
	b = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	*(*uint16)(unsafe.Add(b, uint32(R)+6)) = uint16(aQ)
	goto aI
N:
	ca = int64(*(*uint8)(unsafe.Add(b, uint32(f)+32)))
	mp = *(*float64)(unsafe.Add(b, uint32(f)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+3056)) = mp
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = ca
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = ca
	g7 = *(*int64)(unsafe.Add(b, uint32(a)+3056))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = g7
	Fn10157(m, a+5264, a+224, 722952, 5488944)
	b = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = D
	cb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = cb
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+3024)) = cb
	if D == 0 {
		goto V
	}
	mq = *(*float64)(unsafe.Add(b, uint32(a)+3024))
	aR = base.I32_trunc_sat_f64_u(mq)
	if D != 7 {
		goto a6
	}
	if aR == 0 {
		goto V
	}
a6:
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+3008)) = ai
	cc = int64(*(*uint8)(unsafe.Add(b, uint32(f)+48)))
	mr = *(*float64)(unsafe.Add(b, uint32(f)+40))
	*(*float64)(unsafe.Add(b, uint32(a)+2992)) = mr
	ag = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = cc
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = cc
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = ag
	g8 = *(*int64)(unsafe.Add(b, uint32(a)+3168))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = g8
	g9 = *(*int64)(unsafe.Add(b, uint32(a)+3176))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = g9
	ha = *(*int64)(unsafe.Add(b, uint32(a)+2992))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = ha
	Fn9870(m, a+2976, a+208, a+192, a+176)
	b = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	if base.I32_wrap_i64(D) != 72 {
		goto a7
	}
	d8 = *(*int32)(unsafe.Add(b, uint32(d+aR)+12))
	if d8 == 0 {
		goto a8
	}
	cd = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = cd
	ce = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+2928)) = ce
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = ce
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = cd
	Fn10157(m, a+2912, a+96, 111680, 5489016)
	b = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	cf = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = cf
	cg = *(*int64)(unsafe.Add(b, uint32(a)+2912))
	*(*int64)(unsafe.Add(b, uint32(a)+2896)) = cg
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = cg
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = cf
	hb = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = hb
	hc = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = hc
	hd = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = hd
	he = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = he
	Fn9870(m, a+2944, a+80, a+64, a+48)
	b = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
a9:
	hm = *(*int64)(unsafe.Add(b, uint32(a)+2952))
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = hm
	hn = *(*int64)(unsafe.Add(b, uint32(a)+2944))
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = hn
	e = g
	goto b
ba:
	if base.I32_wrap_i64(az) != 1 {
		goto O
	}
	if base.I32_trunc_sat_f64_u(c0) != 0 {
		goto O
	}
	goto N
aJ:
	g4 = *(*int64)(unsafe.Add(b, uint32(a)+3088))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = g4
	g5 = *(*int64)(unsafe.Add(b, uint32(a)+3096))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = g5
	Fn9872(m, a+5264, a+1680)
	b = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+3080)) = az
	g6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+3072)) = g6
	c0 = *(*float64)(unsafe.Add(b, uint32(a)+3072))
	if az != 1 {
		goto ba
	}
	c1 = c0
	goto aK
V:
	Fn10017(m, 42, 97192)
	b = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	ci = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = ci
	cj = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+2896)) = cj
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = cj
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = ci
	Fn10157(m, a+2848, a+160, 111680, 6291456)
	b = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	ho = *(*int64)(unsafe.Add(b, uint32(a)+2856))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = ho
	hp = *(*int64)(unsafe.Add(b, uint32(a)+2848))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = hp
	hq = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = hq
	hr = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = hr
	hs = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = hs
	ht = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = ht
	Fn9870(m, a+2960, a+144, a+128, a+112)
	b = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	e = g
	goto b
a8:
	S = Fn10049(m, aK, 72)
	b = m.M
	T = d + S
	*(*int64)(unsafe.Add(b, uint32(T)+8)) = 2
	aS = 16
	*(*int32)(unsafe.Add(b, uint32(T)+4)) = S + aS
	aT = 0
	*(*int32)(unsafe.Add(b, uint32(T))) = aT
	hf = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = hf
	hg = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = hg
	Fn10109(m, S, aT, a+32)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(T))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2656)) = base.F64_convert_i32_u(S)
	ch = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = ch
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = ch
	hh = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = hh
	hi = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = hi
	hj = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a))) = hj
	Fn9301(m, a+5264, a+aS, a)
	b = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	hk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = hk
	hl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = hl
	goto a9
aM:
	hy = *(*int64)(unsafe.Add(b, uint32(a)+3056))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = hy
	hz = *(*int64)(unsafe.Add(b, uint32(a)+3064))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = hz
	Fn9872(m, a+5264, a+1648)
	b = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	hA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = hA
	hB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = hB
	goto aN
aO:
	hD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = hD
	hE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = hE
	hF = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = hF
	hG = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = hG
	ei = Fn10149(m, a+1632, a+1616)
	b = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	if ei != -1 {
		e = g
		goto b
	}
	goto aP
q:
	cm = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = cm
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = cm
	goto r
aQ:
	if aU&-129 != 67 {
		goto bb
	}
	hN = *(*int64)(unsafe.Add(b, uint32(a)+3024))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = hN
	hO = *(*int64)(unsafe.Add(b, uint32(a)+3032))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = hO
	hP = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = hP
	hQ = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = hQ
	Fn9060(m, a+5264, a+1552, a+1536)
	b = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	hR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = hR
	hS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+2992)) = hS
	goto s
P:
	if base.F64_gt(h, float64(0)) != 0 {
		goto bc
	}
	aV = 0
bd:
	j = aV
	goto aR
bc:
	aV = -1
	goto bd
Q:
	hJ = *(*int64)(unsafe.Add(b, uint32(a)+3032))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = hJ
	hK = *(*int64)(unsafe.Add(b, uint32(a)+3024))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = hK
	hL = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = hL
	hM = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = hM
	Fn9878(m, a+2992, a+1520, a+1504)
	b = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	goto s
aS:
	if r&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
		goto r
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto r
bb:
	hT = *(*int64)(unsafe.Add(b, uint32(a)+3024))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = hT
	hU = *(*int64)(unsafe.Add(b, uint32(a)+3032))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = hU
	hV = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = hV
	hW = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = hW
	Fn9878(m, a+5264, a+1584, a+1568)
	b = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	hX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = hX
	hY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+2992)) = hY
	goto s
aU:
	ia = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = ia
	ib = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = ib
	Fn9872(m, a+5264, a+1456)
	b = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = aA
	ic = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+2992)) = ic
	if base.I32_wrap_i64(aA) != 4 {
		goto be
	}
	cq = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = cq
	cr = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = cr
	id = *(*int64)(unsafe.Add(b, uint32(a)+2992))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = id
	ie = *(*int64)(unsafe.Add(b, uint32(a)+3000))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = ie
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = cq
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = cr
	Fn9070(m, a+5264, 1, a+1424, a+1408)
	b = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	ig = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = ig
	ih = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = ih
	mx = *(*float64)(unsafe.Add(b, uint32(a)+2976))
	c3 = mx
	goto aV
be:
	if aA == 1 {
		am = a + 2992
		goto R
	}
	ii = *(*int64)(unsafe.Add(b, uint32(a)+3000))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = ii
	ij = *(*int64)(unsafe.Add(b, uint32(a)+2992))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = ij
	Fn9067(m, a+5264, a+1440)
	b = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	am = a + 5264
	goto R
c:
	ma = *(*int64)(unsafe.Add(b, uint32(a)+3032))
	*(*int64)(unsafe.Add(b, uint32(a)+2888)) = ma
	mb = *(*int64)(unsafe.Add(b, uint32(a)+3024))
	*(*int64)(unsafe.Add(b, uint32(a)+2880)) = mb
	h = base.F64_add(h, float64(1))
	goto aL
d:
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = cQ
	l4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = l4
	if base.I32_wrap_i64(cQ) != 0 {
		goto bf
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2496)) = base.F64_convert_i32_u(bE)
	cR = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = cR
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = cR
	l5 = *(*int64)(unsafe.Add(b, uint32(a)+2496))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = l5
	Fn9424(m, a+5264, a+240, o)
	b = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	l6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = l6
	l7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = l7
bf:
	l8 = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = l8
	l9 = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+3024)) = l9
	goto c
y:
	cP = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = cP
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = cP
	goto d
bg:
	Fn10017(m, 42, 96824)
	b = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if i != 72 {
		goto bh
	}
	if G != 1 {
		goto z
	}
	P = *(*float64)(unsafe.Add(b, uint32(a)+2864))
	if base.F64_gt(P, float64(-1)) == 0 {
		goto W
	}
	if base.F64_lt(P, float64(4.294967296e+09)) == 0 {
		goto W
	}
	o = base.I32_trunc_sat_f64_u(P)
bi:
	if 2147483646 < uint32(o) {
		goto X
	}
	if base.F64_ne(P, base.F64_convert_i32_u(o)) != 0 {
		goto X
	}
	mQ = *(*float64)(unsafe.Add(b, uint32(a)+2880))
	bE = base.I32_trunc_sat_f64_u(mQ)
	au = d + bE
	fD = *(*int32)(unsafe.Add(b, uint32(au)))
	if uint32(fD) <= uint32(o) {
		goto y
	}
	fE = *(*int32)(unsafe.Add(b, uint32(au)+8))
	if uint32(fE) <= uint32(o) {
		goto y
	}
	fF = *(*int32)(unsafe.Add(b, uint32(au)+4))
	w = *(*int64)(unsafe.Add(b, uint32(d+fF+o<<3)))
	if w == 0 {
		goto y
	}
	if 18444492273895866367 < uint64(w) {
		goto bj
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = w
	goto d
u:
	cK = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = cK
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = cK
	goto v
aW:
	eD = base.B2i32(i != 72)
	if i != 72 {
		goto bk
	}
	cu = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	if cu != 1 {
		aE = cu
		goto A
	}
	I = *(*float64)(unsafe.Add(b, uint32(a)+2864))
	if base.F64_gt(I, float64(-1)) == 0 {
		goto Y
	}
	if base.F64_lt(I, float64(4.294967296e+09)) == 0 {
		goto Y
	}
	l = base.I32_trunc_sat_f64_u(I)
bl:
	if 2147483646 < uint32(l) {
		goto Z
	}
	if base.F64_ne(I, base.F64_convert_i32_u(l)) != 0 {
		goto Z
	}
	mA = *(*float64)(unsafe.Add(b, uint32(a)+2880))
	a0 = base.I32_trunc_sat_f64_u(mA)
	ao = d + a0
	eE = *(*int32)(unsafe.Add(b, uint32(ao)))
	if uint32(eE) <= uint32(l) {
		goto B
	}
	eF = *(*int32)(unsafe.Add(b, uint32(ao)+8))
	if uint32(eF) <= uint32(l) {
		goto B
	}
	eG = *(*int32)(unsafe.Add(b, uint32(ao)+4))
	t = *(*int64)(unsafe.Add(b, uint32(d+eG+l<<3)))
	if t == 0 {
		goto B
	}
	if 18444492273895866367 < uint64(t) {
		goto bm
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = t
C:
	cw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = cw
	iX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = iX
	if base.I32_wrap_i64(cw) != 0 {
		goto bn
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2576)) = base.F64_convert_i32_u(a0)
	cx = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = cx
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = cx
	iY = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = iY
	Fn9424(m, a+5264, a+944, l)
	b = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	iZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = iZ
	i0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = i0
bn:
	i1 = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = i1
	i2 = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(a)+2992)) = i2
	u = 1
D:
	aF = *(*int64)(unsafe.Add(b, uint32(a)+3000))
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = aF
	i3 = *(*int64)(unsafe.Add(b, uint32(a)+2992))
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = i3
	if 1 < uint64(aF+-1) {
		goto bo
	}
	c4 = *(*float64)(unsafe.Add(b, uint32(a)+2992))
	c5 = float64(0)
	if base.F64_gt(c4, c5)|base.F64_lt(c4, c5) != 1 {
		goto E
	}
aa:
	cz = int64(*(*uint32)(unsafe.Add(b, uint32(a)+3032)))
	eQ = *(*int32)(unsafe.Add(b, uint32(a)+3016))
	if eQ != 1 {
		goto bp
	}
	ap = base.I32_wrap_i64(cz)
	if ap == 72 {
		goto bq
	}
	if ap == 81 {
		goto br
	}
	if ap != 0 {
		goto bs
	}
	Fn10017(m, 42, 96824)
	b = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	iz = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = iz
	iA = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = iA
	iB = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = iB
	iC = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = iC
	Fn9878(m, a+5264, a+1360, a+1344)
	b = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	iD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = iD
	iE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+2992)) = iE
	F = aC
	goto w
aX:
	aB = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	if i&-129 != 67 {
		aC = aB
		goto t
	}
	if aB != 1 {
		aC = aB
		goto t
	}
	it = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = it
	iu = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = iu
	iv = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = iv
	iw = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = iw
	Fn9060(m, a+5264, a+1392, a+1376)
	b = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	ix = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = ix
	iy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+2992)) = iy
	F = 1
	goto w
S:
	if base.F64_gt(H, float64(0)) != 0 {
		goto bt
	}
	aX = 0
bu:
	k = aX
	goto aY
bt:
	aX = -1
	goto bu
T:
	in = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = in
	io = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = io
	ip = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = ip
	iq = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = iq
	Fn9878(m, a+5264, a+1328, a+1312)
	b = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	ir = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = ir
	is = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+2992)) = is
	F = 1
	goto w
aZ:
	if s&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(s)), float64(2.251799813685248e+15))
		goto v
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = int64(uint64(s)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto v
B:
	cv = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = cv
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = cv
	goto C
A:
	iR = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = iR
	iS = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = iS
	iT = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = iT
	iU = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = iU
	Fn9878(m, a+5264, a+1008, a+992)
	b = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	iV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = iV
	iW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+2992)) = iW
	u = aE
	goto D
bk:
	aD = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	if i&-129 != 67 {
		aE = aD
		goto A
	}
	if aD != 1 {
		aE = aD
		goto A
	}
	iL = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = iL
	iM = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = iM
	iN = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = iN
	iO = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = iO
	Fn9060(m, a+5264, a+1040, a+1024)
	b = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	iP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = iP
	iQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+2992)) = iQ
	u = 1
	goto D
Y:
	if base.F64_gt(I, float64(0)) != 0 {
		goto bv
	}
	aZ = 0
bw:
	l = aZ
	goto bl
bv:
	aZ = -1
	goto bw
Z:
	iF = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = iF
	iG = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = iG
	iH = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = iH
	iI = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = iI
	Fn9878(m, a+5264, a+976, a+960)
	b = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	iJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = iJ
	iK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+2992)) = iK
	u = 1
	goto D
bm:
	if t&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
		goto C
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = int64(uint64(t)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto C
E:
	a1 = 0
	a2 = 2
	a3 = Fn10106(m, a1, a2)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(d+a3))) = a1
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = 72
	c6 = base.F64_convert_i32_u(a3)
	*(*float64)(unsafe.Add(b, uint32(a)+2960)) = c6
	Fn9120(m, a+5264, a2)
	b = m.M
	i6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = i6
	i7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = i7
	mB = *(*float64)(unsafe.Add(b, uint32(a)+2944))
	U = d + base.I32_trunc_sat_f64_u(mB)
	eM = 72
	*(*uint8)(unsafe.Add(b, uint32(U)+16)) = uint8(eM)
	*(*float64)(unsafe.Add(b, uint32(U)+24)) = c6
	eN = 1
	*(*uint16)(unsafe.Add(b, uint32(U))) = uint16(eN)
	a4 = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[49])))
	if a4 != 0 {
		goto bx
	}
	eO = Fn10115(m, 723128)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2560)) = base.F64_convert_i32_u(eO)
	cy = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = cy
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = cy
	i8 = *(*int64)(unsafe.Add(b, uint32(a)+2944))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = i8
	i9 = *(*int64)(unsafe.Add(b, uint32(a)+2952))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = i9
	ja = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = ja
	Fn9394(m, a+5264, a+912, 2478264, a+896)
	b = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
by:
	jb = *(*int64)(unsafe.Add(b, uint32(a)+2952))
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = jb
	jc = *(*int64)(unsafe.Add(b, uint32(a)+2944))
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = jc
	goto aa
bo:
	if aF == 0 {
		goto E
	}
	i4 = *(*int64)(unsafe.Add(b, uint32(a)+3000))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = i4
	i5 = *(*int64)(unsafe.Add(b, uint32(a)+2992))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = i5
	eL = Fn10003(m, a+928)
	b = m.M
	if eL != 0 {
		goto aa
	}
	goto E
bx:
	*(*uint16)(unsafe.Add(b, uint32(U)+6)) = uint16(a4)
	goto by
f:
	ki = *(*int64)(unsafe.Add(b, uint32(a)+3024))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = ki
	kj = *(*int64)(unsafe.Add(b, uint32(a)+3032))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = kj
	Fn10157(m, a+5264, a+576, 722952, 5489304)
	b = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = E
	cD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = cD
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+2992)) = cD
	if E == 0 {
		goto ab
	}
	mI = *(*float64)(unsafe.Add(b, uint32(a)+2992))
	bk = base.I32_trunc_sat_f64_u(mI)
	if E != 7 {
		goto bz
	}
	if bk == 0 {
		goto ab
	}
bz:
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+2976)) = ai
	cE = int64(*(*uint8)(unsafe.Add(b, uint32(f)+48)))
	mJ = *(*float64)(unsafe.Add(b, uint32(f)+40))
	*(*float64)(unsafe.Add(b, uint32(a)+2960)) = mJ
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = cE
	ah = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = cE
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = ah
	kk = *(*int64)(unsafe.Add(b, uint32(a)+3136))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = kk
	kl = *(*int64)(unsafe.Add(b, uint32(a)+3144))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = kl
	km = *(*int64)(unsafe.Add(b, uint32(a)+2960))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = km
	Fn9870(m, a+5264, a+560, a+544, a+528)
	b = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	kn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = kn
	ko = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = ko
	if base.I32_wrap_i64(E) != 72 {
		goto bA
	}
	fd = *(*int32)(unsafe.Add(b, uint32(d+bk)+12))
	if fd == 0 {
		goto bB
	}
	cF = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = cF
	cG = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+2896)) = cG
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = cG
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = cF
	Fn10157(m, a+5264, a+448, 111680, 5489376)
	b = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	cH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = cH
	cI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = cI
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = cI
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = cH
	kp = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = kp
	kq = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = kq
	kr = *(*int64)(unsafe.Add(b, uint32(a)+2944))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = kr
	ks = *(*int64)(unsafe.Add(b, uint32(a)+2952))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = ks
	Fn9870(m, a+5264, a+432, a+416, a+400)
	b = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	kt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+2920)) = kt
	ku = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+2912)) = ku
bC:
	kC = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = kC
	kD = *(*int64)(unsafe.Add(b, uint32(a)+2912))
	*(*int64)(unsafe.Add(b, uint32(a)+2928)) = kD
	G = u
	goto e
g:
	cB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = cB
	kc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = kc
	if base.I32_wrap_i64(cB) != 0 {
		goto bD
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2544)) = base.F64_convert_i32_u(bj)
	cC = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = cC
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = cC
	kd = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = kd
	Fn9424(m, a+5264, a+592, n)
	b = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	ke = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = ke
	kf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = kf
bD:
	kg = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = kg
	kh = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+3024)) = kh
	goto f
F:
	cA = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = cA
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = cA
	goto g
bE:
	Fn10017(m, 42, 96824)
	b = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	jS = *(*int64)(unsafe.Add(b, uint32(A)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = jS
	jT = *(*int64)(unsafe.Add(b, uint32(A)))
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = jT
	if i != 72 {
		goto bF
	}
	if u != 1 {
		goto G
	}
	L = *(*float64)(unsafe.Add(b, uint32(a)+2864))
	if base.F64_gt(L, float64(-1)) == 0 {
		goto ac
	}
	if base.F64_lt(L, float64(4.294967296e+09)) == 0 {
		goto ac
	}
	n = base.I32_trunc_sat_f64_u(L)
bG:
	if 2147483646 < uint32(n) {
		goto ad
	}
	if base.F64_ne(L, base.F64_convert_i32_u(n)) != 0 {
		goto ad
	}
	mH = *(*float64)(unsafe.Add(b, uint32(a)+2880))
	bj = base.I32_trunc_sat_f64_u(mH)
	ar = d + bj
	e3 = *(*int32)(unsafe.Add(b, uint32(ar)))
	if uint32(e3) <= uint32(n) {
		goto F
	}
	e4 = *(*int32)(unsafe.Add(b, uint32(ar)+8))
	if uint32(e4) <= uint32(n) {
		goto F
	}
	e5 = *(*int32)(unsafe.Add(b, uint32(ar)+4))
	v = *(*int64)(unsafe.Add(b, uint32(d+e5+n<<3)))
	if v == 0 {
		goto F
	}
	if 18444492273895866367 < uint64(v) {
		goto bH
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = v
	goto g
bp:
	if cz == 0 {
		goto bE
	}
	jK = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = jK
	jL = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = jL
	jM = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = jM
	jN = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = jN
	jO = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = jO
	jP = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = jP
	Fn9292(m, a+5264, a+880, a+864, a+848)
	b = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	jQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = jQ
	jR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+2896)) = jR
	A = a + 2896
	goto h
bs:
	jC = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = jC
	jD = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = jD
	jE = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = jE
	jF = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = jF
	jG = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = jG
	jH = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = jH
	Fn9292(m, a+5264, a+736, a+720, a+704)
	b = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	jI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = jI
	jJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = jJ
	A = a + 2944
	goto h
br:
	jr = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	if jr != 1 {
		goto bI
	}
	mD = *(*float64)(unsafe.Add(b, uint32(a)+2976))
	x = mD
bJ:
	K = *(*float64)(unsafe.Add(b, uint32(a)+3008))
	if base.F64_gt(K, float64(-1)) == 0 {
		goto ae
	}
	if base.F64_lt(K, float64(4.294967296e+09)) == 0 {
		goto ae
	}
	W = base.I32_trunc_sat_f64_u(K)
bK:
	if base.F64_ne(K, base.F64_convert_i32_u(W)) != 0 {
		goto af
	}
	mF = *(*float64)(unsafe.Add(b, uint32(a)+3024))
	a7 = d + base.I32_trunc_sat_f64_u(mF)
	a8 = *(*int32)(unsafe.Add(b, uint32(a7)))
	if a8 != -1 {
		bf = a8
		goto bL
	}
	jw = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = jw
	jx = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = jx
	aq = a + 816
	eV = 0
	eW = m.G0
	z = eW - 16
	m.G0 = z
	a9 = *(*int32)(unsafe.Add(b, _consts[0]))
	mG = *(*float64)(unsafe.Add(b, uint32(aq)))
	ba = a9 + base.I32_trunc_sat_f64_u(mG)
	eX = *(*int32)(unsafe.Add(b, uint32(ba)+4))
	eY = *(*int32)(unsafe.Add(b, uint32(ba)+8))
	eZ = *(*int32)(unsafe.Add(b, uint32(eX-eY+a9)))
	if eZ&2147483647 == 2147483646 {
		be = eV
		goto bM
	}
	jy = *(*int64)(unsafe.Add(b, uint32(aq)+8))
	*(*int64)(unsafe.Add(b, uint32(z)+8)) = jy
	jz = *(*int64)(unsafe.Add(b, uint32(aq)))
	*(*int64)(unsafe.Add(b, uint32(z))) = jz
	bb = Fn9061(m, z)
	b = m.M
	bc = 0
	if bc < bb {
		goto bN
	}
	bd = bc
bO:
	be = bd
bM:
	m.G0 = z + 16
	bf = be
bL:
	if uint32(bf) <= uint32(W) {
		goto af
	}
	e0 = *(*int32)(unsafe.Add(b, uint32(a7)+4))
	if base.F64_lt(base.F64_abs(x), float64(9.223372036854776e+18)) == 0 {
		goto bP
	}
	bh = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(x))
bQ:
	*(*uint8)(unsafe.Add(b, uint32(d+e0+W)+4)) = uint8(bh)
af:
	jA = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = jA
	jB = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = jB
	A = a + 2944
	goto h
bq:
	mC = *(*float64)(unsafe.Add(b, uint32(a)+3024))
	J = *(*float64)(unsafe.Add(b, uint32(a)+3008))
	if base.F64_gt(J, float64(-1)) == 0 {
		goto ag
	}
	if base.F64_lt(J, float64(4.294967296e+09)) == 0 {
		goto ag
	}
	V = base.I32_trunc_sat_f64_u(J)
bR:
	if 2147483646 < uint32(V) {
		goto ah
	}
	if base.F64_ne(J, base.F64_convert_i32_u(V)) != 0 {
		goto ah
	}
	jd = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = jd
	je = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = je
	Fn10112(m, base.I32_trunc_sat_f64_u(mC), V, a+752)
	b = m.M
	jf = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = jf
	jg = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(a)+2928)) = jg
bS:
	jp = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = jp
	jq = *(*int64)(unsafe.Add(b, uint32(a)+2928))
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = jq
	A = a + 2944
	goto h
ag:
	if base.F64_gt(J, float64(0)) != 0 {
		goto bT
	}
	a5 = 0
bU:
	V = a5
	goto bR
bT:
	a5 = -1
	goto bU
ah:
	jh = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = jh
	ji = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = ji
	jj = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = jj
	jk = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = jk
	jl = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = jl
	jm = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = jm
	Fn9292(m, a+5264, a+800, a+784, a+768)
	b = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	jn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = jn
	jo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+2928)) = jo
	goto bS
bI:
	eT = *(*int32)(unsafe.Add(b, uint32(a)+2984))
	if eT != 1 {
		goto bV
	}
	js = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = js
	jt = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = jt
bW:
	mE = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	x = mE
	goto bJ
bV:
	ju = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = ju
	jv = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = jv
	Fn9062(m, a+5264, a+832)
	b = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	goto bW
ae:
	if base.F64_gt(K, float64(0)) != 0 {
		goto bX
	}
	a6 = 0
bY:
	W = a6
	goto bK
bX:
	a6 = -1
	goto bY
bN:
	bd = bb
	goto bO
bP:
	if 9218868437227405311 < base.I64_reinterpret_f64(x)&9223372036854775807 {
		bg = 0
		goto bZ
	}
	c7 = float64(4.294967296e+09)
	aH = base.F64_copysign(base.F64_sub(x, base.F64_mul(base.F64_trunc(base.F64_mul(x, float64(2.3283064365386963e-10))), c7)), x)
	if base.F64_lt(aH, float64(0)) != 0 {
		goto b0
	}
	c8 = aH
b1:
	bg = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c8))
bZ:
	bh = bg
	goto bQ
b0:
	c8 = base.F64_add(aH, c7)
	goto b1
G:
	j6 = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = j6
	j7 = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = j7
	j8 = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = j8
	j9 = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = j9
	Fn9878(m, a+5264, a+656, a+640)
	b = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	ka = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = ka
	kb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+3024)) = kb
	goto f
bF:
	if i&-129 != 67 {
		goto G
	}
	if u != 1 {
		goto G
	}
	j0 = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = j0
	j1 = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = j1
	j2 = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = j2
	j3 = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = j3
	Fn9060(m, a+5264, a+688, a+672)
	b = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	j4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = j4
	j5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+3024)) = j5
	goto f
ac:
	if base.F64_gt(L, float64(0)) != 0 {
		goto b2
	}
	bi = 0
b3:
	n = bi
	goto bG
b2:
	bi = -1
	goto b3
ad:
	jU = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = jU
	jV = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = jV
	jW = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = jW
	jX = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = jX
	Fn9878(m, a+5264, a+624, a+608)
	b = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	jY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = jY
	jZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+3024)) = jZ
	goto f
bH:
	if v&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(v)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = int64(uint64(v)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = base.F64_convert_i32_u(base.I32_wrap_i64(v))
	goto g
ab:
	Fn10017(m, 42, 97192)
	b = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bA:
	kE = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = kE
	kF = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = kF
	Fn10157(m, a+2832, a+512, 111680, 6291528)
	b = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	kG = *(*int64)(unsafe.Add(b, uint32(a)+2832))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = kG
	kH = *(*int64)(unsafe.Add(b, uint32(a)+2840))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = kH
	kI = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = kI
	kJ = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = kJ
	kK = *(*int64)(unsafe.Add(b, uint32(a)+2944))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = kK
	kL = *(*int64)(unsafe.Add(b, uint32(a)+2952))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = kL
	Fn9870(m, a+5264, a+496, a+480, a+464)
	b = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	kM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = kM
	kN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+2928)) = kN
	G = u
	goto e
bB:
	X = Fn10049(m, aK, 72)
	b = m.M
	Y = d + X
	*(*int64)(unsafe.Add(b, uint32(Y)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(Y)+4)) = X + 16
	bl = 0
	*(*int32)(unsafe.Add(b, uint32(Y))) = bl
	kv = *(*int64)(unsafe.Add(b, uint32(a)+2952))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = kv
	kw = *(*int64)(unsafe.Add(b, uint32(a)+2944))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = kw
	Fn10109(m, X, bl, a+384)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(Y))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2512)) = base.F64_convert_i32_u(X)
	cJ = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = cJ
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = cJ
	kx = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = kx
	ky = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = ky
	kz = *(*int64)(unsafe.Add(b, uint32(a)+2512))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = kz
	Fn9301(m, a+5264, a+368, a+352)
	b = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	kA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+2920)) = kA
	kB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+2912)) = kB
	goto bC
x:
	bm = 0
	bn = 2
	bo = Fn10106(m, bm, bn)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(d+bo))) = bm
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = 72
	db = base.F64_convert_i32_u(bo)
	*(*float64)(unsafe.Add(b, uint32(a)+2960)) = db
	Fn9120(m, a+5264, bn)
	b = m.M
	kX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = kX
	kY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = kY
	mK = *(*float64)(unsafe.Add(b, uint32(a)+2944))
	Z = d + base.I32_trunc_sat_f64_u(mK)
	fm = 72
	*(*uint8)(unsafe.Add(b, uint32(Z)+16)) = uint8(fm)
	*(*float64)(unsafe.Add(b, uint32(Z)+24)) = db
	fn = 1
	*(*uint16)(unsafe.Add(b, uint32(Z))) = uint16(fn)
	bp = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[50])))
	if bp != 0 {
		goto b4
	}
	fo = Fn10115(m, 723104)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2592)) = base.F64_convert_i32_u(fo)
	cN = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = cN
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = cN
	kZ = *(*int64)(unsafe.Add(b, uint32(a)+2944))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = kZ
	k0 = *(*int64)(unsafe.Add(b, uint32(a)+2952))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = k0
	k1 = *(*int64)(unsafe.Add(b, uint32(a)+2592))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = k1
	Fn9394(m, a+5264, a+1264, 2478192, a+1248)
	b = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
b5:
	k2 = *(*int64)(unsafe.Add(b, uint32(a)+2952))
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = k2
	k3 = *(*int64)(unsafe.Add(b, uint32(a)+2944))
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = k3
	goto U
a1:
	if aG == 0 {
		goto x
	}
	kV = *(*int64)(unsafe.Add(b, uint32(a)+3000))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = kV
	kW = *(*int64)(unsafe.Add(b, uint32(a)+2992))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = kW
	fl = Fn10003(m, a+1280)
	b = m.M
	if fl != 0 {
		goto U
	}
	goto x
b4:
	*(*uint16)(unsafe.Add(b, uint32(Z)+6)) = uint16(bp)
	goto b5
a2:
	if cO == 0 {
		goto bg
	}
	lB = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = lB
	lC = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = lC
	lD = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = lD
	lE = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = lE
	lF = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = lF
	lG = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = lG
	Fn9292(m, a+2896, a+1232, a+1216, a+1200)
	b = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	lH = *(*int64)(unsafe.Add(b, uint32(a)+2904))
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = lH
	lI = *(*int64)(unsafe.Add(b, uint32(a)+2896))
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = lI
	G = F
	goto e
H:
	lz = *(*int64)(unsafe.Add(b, uint32(a)+2952))
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = lz
	lA = *(*int64)(unsafe.Add(b, uint32(a)+2944))
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = lA
	G = F
	goto e
a5:
	lr = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = lr
	ls = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = ls
	lt = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = lt
	lu = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = lu
	lv = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = lv
	lw = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = lw
	Fn9292(m, a+5264, a+1088, a+1072, a+1056)
	b = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	lx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = lx
	ly = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = ly
	goto H
a4:
	lg = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	if lg != 1 {
		goto b6
	}
	mM = *(*float64)(unsafe.Add(b, uint32(a)+2976))
	y = mM
b7:
	O = *(*float64)(unsafe.Add(b, uint32(a)+3008))
	if base.F64_gt(O, float64(-1)) == 0 {
		goto ai
	}
	if base.F64_lt(O, float64(4.294967296e+09)) == 0 {
		goto ai
	}
	ab = base.I32_trunc_sat_f64_u(O)
b8:
	if base.F64_ne(O, base.F64_convert_i32_u(ab)) != 0 {
		goto aj
	}
	mO = *(*float64)(unsafe.Add(b, uint32(a)+3024))
	bs = d + base.I32_trunc_sat_f64_u(mO)
	bt = *(*int32)(unsafe.Add(b, uint32(bs)))
	if bt != -1 {
		bA = bt
		goto b9
	}
	ll = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = ll
	lm = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = lm
	at = a + 1168
	fv = 0
	fw = m.G0
	B = fw - 16
	m.G0 = B
	bu = *(*int32)(unsafe.Add(b, _consts[0]))
	mP = *(*float64)(unsafe.Add(b, uint32(at)))
	bv = bu + base.I32_trunc_sat_f64_u(mP)
	fx = *(*int32)(unsafe.Add(b, uint32(bv)+4))
	fy = *(*int32)(unsafe.Add(b, uint32(bv)+8))
	fz = *(*int32)(unsafe.Add(b, uint32(fx-fy+bu)))
	if fz&2147483647 == 2147483646 {
		bz = fv
		goto ca
	}
	ln = *(*int64)(unsafe.Add(b, uint32(at)+8))
	*(*int64)(unsafe.Add(b, uint32(B)+8)) = ln
	lo = *(*int64)(unsafe.Add(b, uint32(at)))
	*(*int64)(unsafe.Add(b, uint32(B))) = lo
	bw = Fn9061(m, B)
	b = m.M
	bx = 0
	if bx < bw {
		goto cb
	}
	by = bx
cc:
	bz = by
ca:
	m.G0 = B + 16
	bA = bz
b9:
	if uint32(bA) <= uint32(ab) {
		goto aj
	}
	fA = *(*int32)(unsafe.Add(b, uint32(bs)+4))
	if base.F64_lt(base.F64_abs(y), float64(9.223372036854776e+18)) == 0 {
		goto cd
	}
	bC = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(y))
ce:
	*(*uint8)(unsafe.Add(b, uint32(d+fA+ab)+4)) = uint8(bC)
aj:
	lp = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = lp
	lq = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = lq
	goto H
a3:
	mL = *(*float64)(unsafe.Add(b, uint32(a)+3024))
	N = *(*float64)(unsafe.Add(b, uint32(a)+3008))
	if base.F64_gt(N, float64(-1)) == 0 {
		goto ak
	}
	if base.F64_lt(N, float64(4.294967296e+09)) == 0 {
		goto ak
	}
	aa = base.I32_trunc_sat_f64_u(N)
cf:
	if 2147483646 < uint32(aa) {
		goto al
	}
	if base.F64_ne(N, base.F64_convert_i32_u(aa)) != 0 {
		goto al
	}
	k4 = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = k4
	k5 = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = k5
	Fn10112(m, base.I32_trunc_sat_f64_u(mL), aa, a+1104)
	b = m.M
	k6 = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = k6
	k7 = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(a)+2928)) = k7
cg:
	le = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = le
	lf = *(*int64)(unsafe.Add(b, uint32(a)+2928))
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = lf
	goto H
ak:
	if base.F64_gt(N, float64(0)) != 0 {
		goto ch
	}
	bq = 0
ci:
	aa = bq
	goto cf
ch:
	bq = -1
	goto ci
al:
	k8 = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = k8
	k9 = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = k9
	la = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = la
	lb = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = lb
	lc = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = lc
	ld = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = ld
	Fn9292(m, a+2928, a+1152, a+1136, a+1120)
	b = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	goto cg
b6:
	ft = *(*int32)(unsafe.Add(b, uint32(a)+2984))
	if ft != 1 {
		goto cj
	}
	lh = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = lh
	li = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = li
ck:
	mN = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	y = mN
	goto b7
cj:
	lj = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = lj
	lk = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = lk
	Fn9062(m, a+5264, a+1184)
	b = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	goto ck
ai:
	if base.F64_gt(O, float64(0)) != 0 {
		goto cl
	}
	br = 0
cm:
	ab = br
	goto b8
cl:
	br = -1
	goto cm
cb:
	by = bw
	goto cc
cd:
	if 9218868437227405311 < base.I64_reinterpret_f64(y)&9223372036854775807 {
		bB = 0
		goto cn
	}
	dc = float64(4.294967296e+09)
	aI = base.F64_copysign(base.F64_sub(y, base.F64_mul(base.F64_trunc(base.F64_mul(y, float64(2.3283064365386963e-10))), dc)), y)
	if base.F64_lt(aI, float64(0)) != 0 {
		goto co
	}
	dd = aI
cp:
	bB = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dd))
cn:
	bC = bB
	goto ce
co:
	dd = base.F64_add(aI, dc)
	goto cp
z:
	lV = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = lV
	lW = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = lW
	lX = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = lX
	lY = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = lY
	Fn9878(m, a+5264, a+304, a+288)
	b = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	lZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = lZ
	l3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+3024)) = l3
	goto c
bh:
	if i&-129 != 67 {
		goto z
	}
	if G != 1 {
		goto z
	}
	lP = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = lP
	lQ = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = lQ
	lR = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = lR
	lS = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = lS
	Fn9060(m, a+5264, a+336, a+320)
	b = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	lT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = lT
	lU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+3024)) = lU
	goto c
W:
	if base.F64_gt(P, float64(0)) != 0 {
		goto cq
	}
	bD = 0
cr:
	o = bD
	goto bi
cq:
	bD = -1
	goto cr
X:
	lJ = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = lJ
	lK = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = lK
	lL = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = lL
	lM = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = lM
	Fn9878(m, a+5264, a+272, a+256)
	b = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	lN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = lN
	lO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(b, uint32(a)+3024)) = lO
	goto c
bj:
	if w&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(w)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = int64(uint64(w)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = base.F64_convert_i32_u(base.I32_wrap_i64(w))
	goto d
}
func Fn7785(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	b := m.M
	var cq, a, cr, cs, n, j, W, X, Y, ct, cu, cv, cw, cx, s, cy int32
	var cz, t, cA, cB, cC, cD, cE, u, cF, cG, cH, cI, v, cJ, cK, w int32
	var cL, cM, cN, x, cO, cP, cQ, y, cR, cS, cT, cU, cV, z, cW, cX int32
	var cY, Z, aa, cZ, A, c0, c1, B, c2, c3, c4, C, c5, c6, c7, D int32
	var c8, c9, da, E, db, dc, dd, F, de, df, dg, dh, di, G, dj, dk int32
	var H, dl, dm, I, dn, do, dp, J, dq, dr, ds, K, dt, du, dv, L int32
	var dw, dx, dy, dz, dA, N, dB, dC, ab, ac, dD, dE int32
	var c, O, dF, ad, ae, af, dG, P, ag, ah, ai, aj, dH, Q, e, ak int64
	var al, am, dI, R, k, an, ao, ap, dJ, S, o, aq, ar, as, dK, T int64
	var U, at, au, av, dL, V, dM, dN, dO, dP, dQ, dR, dS, dT, aw, dU int64
	var dV, dW, dX, ax, dY, dZ, ay, az, d0, d1, d2, d3, aA, aB, d4, d5 int64
	var aC, d6, d7, aD, d8, d9, aE, ea, eb, aF, ec, ed, ee, ef, aG, eg int64
	var eh, ei, ej, ek, aH, el, em, aI, en, eo, aJ, ep, eq, aK, er, es int64
	var aL, et, eu, aM, aN, ev, ew, ex, ey, aO, aP, ez, eA, aQ, eB, eC int64
	var aR, eD, eE, aS, eF, eG, aT, eH, eI, eJ, eK, eL, aU, eM, eN, aV int64
	var eO, eP, aW, eQ, eR, aX, eS, eT, eU, eV, eW, aY, eX, eY, aZ, eZ int64
	var e0, a0, e1, e2, a1, e3, e4, e5, e6, a2, e7, e8, e9, fa, fb, a3 int64
	var fc, fd, a4, fe, ff, a5, fg, fh, a6, a7, fi, fj, a8, a9, p, ba int64
	var bb, fk, fl, fm, bc, bd, fn, fo, fp, fq, fr, fs, be, bf, ft, fu int64
	var bg, fv, bh, fw, fx, bi, fy, fz, bj, fA, fB, bk, fC, fD, fE, fF int64
	var fG, bl, fH, fI, bm, fJ, fK, bn, fL, fM, bo, fN, fO, fP, fQ, fR int64
	var bp, fS, fT, bq, fU, fV, br, fW, fX, bs, fY, fZ, f0, f1, f2, bt int64
	var f3, f4, bu, f5, f6, bv, f7, f8, bw, f9, ga, gb, gc, gd, bx, ge int64
	var gf, by, gg, gh, bz, gi, gj, bA, gk, gl, gm, gn, bB, gp, gq, gr int64
	var gs, gt, bC, gu, gv, bD, gw, gx, bE, gy, gz, bF, bG, bH, gA, gB int64
	var gC, gD, gE, gF, bI, bJ, gG, gH, bK, gI, bL, bM, gJ, gK, gL, gM int64
	var gN, gO, bN, bO, gP, gQ, bP, gR, gS, gT, gU, gV, bQ, gW, bR, bS int64
	var gX, gY, gZ, g0, g1, g2, bT, bU, g3, g4, bV, g5, g6, g7, g8, g9 int64
	var bW, ha, bX, hb, hc, bY, hd, he, bZ, hf, hg, b0, hh, hi, hj, hk int64
	var hl, b1, hm, hn, b2, ho, hp, b3, hq, hr, b4, hs, ht, hu, hv, b5 int64
	var hw, hx, hy, hz, hA, b6, hB, hC, b7, hD, hE, b8, hF, hG, b9, ca int64
	var cb, q, cc, cd, hH, hI, hJ, hK, hL, hM, hN, hO, hP int64
	var r, hQ, h, l, d, f, g, i, ce, cf, cg, ch, hR, hS, ci, hT float64
	var hU, cj, ck, hV, hW, hX, hY, hZ, h0, cl, h1, h2, cm, cn, h3, h4 float64
	var h5, h6, h7, h8, h9, ia, ib, ic, id, co, ie, ig, ih, ii, ij, ik float64
	var il, im, in, io, cp, ip, iq, ir float64
	cq = m.G0
	a = cq - 5360
	m.G0 = a
	if 33030144 <= uint32(a+3296) {
		goto C
	}
	cr = *(*int32)(unsafe.Add(b, _consts[20]))
	if uint32(cr-(a+3296)) < 131073 {
		goto C
	}
	Fn8678(m, a+3296)
	b = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
C:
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
	O = 37
	*(*int64)(unsafe.Add(b, uint32(a)+3288)) = O
	r = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(b, uint32(a)+3280)) = r
	n = *(*int32)(unsafe.Add(b, _consts[0]))
	j = n + l1
	W = *(*int32)(unsafe.Add(b, uint32(j)))
	*(*float64)(unsafe.Add(b, uint32(a)+3264)) = base.F64_convert_i32_u(W)
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = O
	X = n + W
	hQ = *(*float64)(unsafe.Add(b, uint32(X)+120))
	dF = int64(*(*uint8)(unsafe.Add(b, uint32(X)+128)))
	*(*int64)(unsafe.Add(b, uint32(a)+3256)) = dF
	*(*float64)(unsafe.Add(b, uint32(a)+3248)) = hQ
	*(*float64)(unsafe.Add(b, uint32(a)+3232)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = O
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(j)+16)))
	h = *(*float64)(unsafe.Add(b, uint32(j)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+3216)) = h
	ad = base.I64_extend_i32_u(Y)
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2888)) = -536561674104528
	switch Y + -1 {
	case 0:
		goto aa
	default:
	case 3:
		goto ab
	}
ac:
	P = ad<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
D:
	*(*int64)(unsafe.Add(b, uint32(a)+2896)) = P
	l = *(*float64)(unsafe.Add(b, uint32(l4)))
	ag = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	ah = ag + -1
	if 3 < uint64(ah) {
		goto c
	}
	switch base.I32_wrap_i64(ah) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto ad
	}
	ai = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(ai) {
		goto ae
	}
	aj = ai
af:
	Q = aj
E:
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = Q
	d = *(*float64)(unsafe.Add(b, uint32(l5)))
	e = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	ak = e + -1
	if 3 < uint64(ak) {
		goto d
	}
	switch base.I32_wrap_i64(ak) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto ag
	}
	al = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(al) {
		goto ah
	}
	am = al
ai:
	R = am
F:
	*(*int64)(unsafe.Add(b, uint32(a)+2912)) = R
	f = *(*float64)(unsafe.Add(b, uint32(l6)))
	k = *(*int64)(unsafe.Add(b, uint32(l6)+8))
	an = k + -1
	if 3 < uint64(an) {
		goto e
	}
	switch base.I32_wrap_i64(an) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto aj
	}
	ao = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(ao) {
		goto ak
	}
	ap = ao
al:
	S = ap
G:
	*(*int64)(unsafe.Add(b, uint32(a)+2920)) = S
	g = *(*float64)(unsafe.Add(b, uint32(l7)))
	o = *(*int64)(unsafe.Add(b, uint32(l7)+8))
	aq = o + -1
	if 3 < uint64(aq) {
		goto f
	}
	switch base.I32_wrap_i64(aq) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto am
	}
	ar = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(ar) {
		goto an
	}
	as = ar
ao:
	T = as
H:
	*(*int64)(unsafe.Add(b, uint32(a)+2928)) = T
	i = *(*float64)(unsafe.Add(b, uint32(l8)))
	U = *(*int64)(unsafe.Add(b, uint32(l8)+8))
	at = U + -1
	if 3 < uint64(at) {
		goto g
	}
	switch base.I32_wrap_i64(at) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto ap
	}
	au = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(au) {
		goto aq
	}
	av = au
ar:
	V = av
I:
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = V
	dM = *(*int64)(unsafe.Add(b, uint32(a)+3248))
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = dM
	dN = *(*int64)(unsafe.Add(b, uint32(a)+3256))
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = dN
	dO = *(*int64)(unsafe.Add(b, uint32(a)+2960))
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = dO
	dP = *(*int64)(unsafe.Add(b, uint32(a)+2968))
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = dP
	dQ = *(*int64)(unsafe.Add(b, uint32(a)+2944))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = dQ
	dR = *(*int64)(unsafe.Add(b, uint32(a)+2952))
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = dR
	Fn9895(m, a+5344, a+2136, a+2120, a+2104, 7, a+2888)
	b = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	dS = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = dS
	dT = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = dT
	Fn7784(m, a+5344, a+2088)
	b = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	if 1 < uint64(aw+-1) {
		goto as
	}
	ce = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	cf = float64(0)
	if base.F64_gt(ce, cf)|base.F64_lt(ce, cf) == 1 {
		goto J
	}
K:
	dW = *(*int64)(unsafe.Add(b, uint32(l6)))
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = dW
	dX = *(*int64)(unsafe.Add(b, uint32(l6)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = dX
	Fn7784(m, a+5344, a+2056)
	b = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	if 1 < uint64(ax+-1) {
		goto at
	}
	cg = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	ch = float64(0)
	if base.F64_gt(cg, ch)|base.F64_lt(cg, ch) == 1 {
		goto L
	}
M:
	er = *(*int64)(unsafe.Add(b, uint32(l7)))
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = er
	es = *(*int64)(unsafe.Add(b, uint32(l7)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = es
	Fn7784(m, a+5344, a+1784)
	b = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	if 1 < uint64(aL+-1) {
		goto au
	}
	cj = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	ck = float64(0)
	if base.F64_gt(cj, ck)|base.F64_lt(cj, ck) == 1 {
		goto N
	}
O:
	a7 = *(*int64)(unsafe.Add(b, uint32(l8)+8))
	if 1 < uint64(a7+-1) {
		goto av
	}
	cm = *(*float64)(unsafe.Add(b, uint32(l8)))
	cn = float64(0)
	if base.F64_gt(cm, cn)|base.F64_lt(cm, cn) == 1 {
		goto P
	}
Q:
	H = base.I32_wrap_i64(e)
	if H < 6 {
		goto h
	}
	if base.I32_trunc_sat_f64_u(d) != 0 {
		goto aw
	}
	if H == 7 {
		goto h
	}
aw:
	if H|128 == 195 {
		goto h
	}
	bG = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = bG
	bH = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = bH
	gA = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	gB = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = bH
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = bG
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = gB
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = gA
	Fn9293(m, a+5344, a+616, a+600)
	b = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	gC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(b, uint32(a)+3288)) = gC
	gD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+3280)) = gD
ax:
	bI = 4683494573081624576
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = bI
	bJ = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = bJ
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = bI
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = bJ
	gG = *(*int64)(unsafe.Add(b, uint32(a)+3280))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = gG
	gH = *(*int64)(unsafe.Add(b, uint32(a)+3288))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = gH
	Fn9233(m, a+5344, a+584, a+568)
	b = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = bK
	gI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+3264)) = gI
	I = base.I32_wrap_i64(bK)
	if I < 6 {
		goto i
	}
	ih = *(*float64)(unsafe.Add(b, uint32(a)+3264))
	if base.B2i32(I == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ih) == 0) != 0 {
		goto i
	}
	if I|128 == 195 {
		goto i
	}
	bL = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = bL
	bM = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = bM
	gJ = *(*int64)(unsafe.Add(b, uint32(a)+3264))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = gJ
	gK = *(*int64)(unsafe.Add(b, uint32(a)+3272))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = gK
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = bL
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = bM
	Fn9293(m, a+5344, a+552, a+536)
	b = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	gL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(b, uint32(a)+3256)) = gL
	gM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+3248)) = gM
ay:
	bN = 4682408805349195776
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = bN
	bO = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = bO
	gP = *(*int64)(unsafe.Add(b, uint32(a)+3248))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = gP
	gQ = *(*int64)(unsafe.Add(b, uint32(a)+3256))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = gQ
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = bN
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = bO
	Fn9233(m, a+5344, a+520, a+504)
	b = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = bP
	gR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+3232)) = gR
	if k != 1 {
		goto R
	}
	if bP != 1 {
		goto R
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = 1
	ii = *(*float64)(unsafe.Add(b, uint32(a)+3232))
	*(*float64)(unsafe.Add(b, uint32(a)+3216)) = base.F64_add(f, ii)
j:
	g1 = *(*int64)(unsafe.Add(b, uint32(a)+3224))
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = g1
	g2 = *(*int64)(unsafe.Add(b, uint32(a)+3216))
	*(*int64)(unsafe.Add(b, uint32(a)+3184)) = g2
az:
	bT = 4682408805349195776
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = bT
	bU = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = bU
	g3 = *(*int64)(unsafe.Add(b, uint32(a)+3184))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = g3
	g4 = *(*int64)(unsafe.Add(b, uint32(a)+3192))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = g4
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = bT
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = bU
	Fn9233(m, a+5344, a+424, a+408)
	b = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	bV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = bV
	g5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = g5
	if bV != 1 {
		goto S
	}
	if o != 1 {
		goto S
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = 1
	ik = *(*float64)(unsafe.Add(b, uint32(a)+3168))
	*(*float64)(unsafe.Add(b, uint32(a)+3152)) = base.F64_add(ik, g)
k:
	hd = *(*int64)(unsafe.Add(b, uint32(a)+3160))
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = hd
	he = *(*int64)(unsafe.Add(b, uint32(a)+3152))
	*(*int64)(unsafe.Add(b, uint32(a)+3136)) = he
aA:
	bZ = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = bZ
	hf = *(*int64)(unsafe.Add(b, uint32(a)+3136))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = hf
	hg = *(*int64)(unsafe.Add(b, uint32(a)+3144))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = hg
	b0 = 4691801933185286144
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = b0
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = b0
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = bZ
	Fn9233(m, a+3120, a+328, a+312)
	b = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	hh = *(*int64)(unsafe.Add(b, uint32(a)+3128))
	if hh != 1 {
		goto T
	}
	if e != 1 {
		goto T
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = 1
	im = *(*float64)(unsafe.Add(b, uint32(a)+3120))
	*(*float64)(unsafe.Add(b, uint32(a)+3104)) = base.F64_add(im, d)
l:
	ho = *(*int64)(unsafe.Add(b, uint32(a)+3112))
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = ho
	hp = *(*int64)(unsafe.Add(b, uint32(a)+3104))
	*(*int64)(unsafe.Add(b, uint32(a)+3088)) = hp
aB:
	b3 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = b3
	hq = *(*int64)(unsafe.Add(b, uint32(a)+3088))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = hq
	hr = *(*int64)(unsafe.Add(b, uint32(a)+3096))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = hr
	b4 = 4682408805349195776
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = b4
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = b4
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = b3
	Fn9233(m, a+3072, a+232, a+216)
	b = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	dy = *(*int32)(unsafe.Add(b, uint32(l6)+8))
	if dy != 1 {
		goto aC
	}
	hs = *(*int64)(unsafe.Add(b, uint32(l6)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51]))) = hs
	ht = *(*int64)(unsafe.Add(b, uint32(l6)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = ht
aD:
	io = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	cp = base.F64_add(io, float64(1))
	*(*float64)(unsafe.Add(b, uint32(a)+3056)) = cp
	b5 = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = b5
	hw = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	if hw != b5 {
		goto aE
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = 1
	ip = *(*float64)(unsafe.Add(b, uint32(a)+3072))
	*(*float64)(unsafe.Add(b, uint32(a)+3040)) = base.F64_add(cp, ip)
m:
	hD = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = hD
	hE = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+3024)) = hE
aF:
	b8 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = b8
	hF = *(*int64)(unsafe.Add(b, uint32(a)+3024))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = hF
	hG = *(*int64)(unsafe.Add(b, uint32(a)+3032))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = hG
	b9 = 4691797535138775040
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = b9
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = b9
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = b8
	Fn9233(m, a+3200, a+120, a+104)
	b = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
b:
	ca = 37
	*(*int64)(unsafe.Add(b, uint32(a)+3288)) = ca
	*(*float64)(unsafe.Add(b, uint32(a)+3280)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = ca
	ab = *(*int32)(unsafe.Add(b, uint32(j)))
	*(*float64)(unsafe.Add(b, uint32(a)+3264)) = base.F64_convert_i32_u(ab)
	ac = n + ab
	cb = int64(*(*uint8)(unsafe.Add(b, uint32(ac)+128)))
	ir = *(*float64)(unsafe.Add(b, uint32(ac)+120))
	*(*float64)(unsafe.Add(b, uint32(a)+3248)) = ir
	q = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = q
	cc = 4691803032696913920
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = cc
	cd = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = cd
	*(*int64)(unsafe.Add(b, uint32(a)+3256)) = cb
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = cb
	hH = *(*int64)(unsafe.Add(b, uint32(a)+3248))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = hH
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = cc
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = cd
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = q
	hI = *(*int64)(unsafe.Add(b, uint32(a)+3208))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = hI
	hJ = *(*int64)(unsafe.Add(b, uint32(a)+3200))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = hJ
	Fn9876(m, a+5344, a+88, a+72, a+56, a+40)
	b = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	dE = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if dE == 0 {
		goto aG
	}
	hK = *(*int64)(unsafe.Add(b, uint32(a)+3208))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = hK
	hL = *(*int64)(unsafe.Add(b, uint32(a)+3200))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = hL
	hM = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = hM
	hN = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = hN
	Fn10004(m, l0, a+24, a+8)
	b = m.M
aH:
	m.G0 = a + 5360
	return
a:
	return
ab:
	if base.F64_ge(h, float64(0)) == 0 {
		goto aI
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto ac
	}
aI:
	dG = Fn9997(m, h)
	b = m.M
	P = dG
	goto D
aa:
	ae = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(ae) {
		goto aJ
	}
	af = ae
aK:
	P = af
	goto D
aJ:
	af = 9221120237041090560
	goto aK
c:
	Q = ag<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto E
ad:
	if base.F64_ge(l, float64(0)) == 0 {
		goto aL
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto c
	}
aL:
	dH = Fn9997(m, l)
	b = m.M
	Q = dH
	goto E
ae:
	aj = 9221120237041090560
	goto af
d:
	R = e<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto F
ag:
	if base.F64_ge(d, float64(0)) == 0 {
		goto aM
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto d
	}
aM:
	dI = Fn9997(m, d)
	b = m.M
	R = dI
	goto F
ah:
	am = 9221120237041090560
	goto ai
e:
	S = k<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto G
aj:
	if base.F64_ge(f, float64(0)) == 0 {
		goto aN
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto e
	}
aN:
	dJ = Fn9997(m, f)
	b = m.M
	S = dJ
	goto G
ak:
	ap = 9221120237041090560
	goto al
f:
	T = o<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto H
am:
	if base.F64_ge(g, float64(0)) == 0 {
		goto aO
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto f
	}
aO:
	dK = Fn9997(m, g)
	b = m.M
	T = dK
	goto H
an:
	as = 9221120237041090560
	goto ao
g:
	V = U<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto I
ap:
	if base.F64_ge(i, float64(0)) == 0 {
		goto aP
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto g
	}
aP:
	dL = Fn9997(m, i)
	b = m.M
	V = dL
	goto I
aq:
	av = 9221120237041090560
	goto ar
J:
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3200)) = 0
	goto b
as:
	if aw == 0 {
		goto K
	}
	dU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = dU
	dV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = dV
	cv = Fn10003(m, a+2072)
	b = m.M
	if cv == 0 {
		goto K
	}
	goto J
L:
	s = base.I32_wrap_i64(e)
	if s < 6 {
		goto n
	}
	if base.I32_trunc_sat_f64_u(d) != 0 {
		goto aQ
	}
	if s == 7 {
		goto n
	}
aQ:
	if s|128 == 195 {
		goto n
	}
	ay = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2880)) = ay
	az = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = az
	d0 = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = d0
	d1 = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = d1
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = ay
	Fn9293(m, a+3280, a+2024, a+2008)
	b = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
aR:
	aA = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = aA
	aB = 4683494573081624576
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = aA
	d4 = *(*int64)(unsafe.Add(b, uint32(a)+3280))
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = d4
	d5 = *(*int64)(unsafe.Add(b, uint32(a)+3288))
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = d5
	Fn9233(m, a+3264, a+1992, a+1976)
	b = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(a)+3272))
	if t < 6 {
		goto o
	}
	hR = *(*float64)(unsafe.Add(b, uint32(a)+3264))
	if base.B2i32(t == 7)&base.B2i32(base.I32_trunc_sat_f64_u(hR) == 0) != 0 {
		goto o
	}
	if t|128 == 195 {
		goto o
	}
	aC = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = aC
	d6 = *(*int64)(unsafe.Add(b, uint32(a)+3264))
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = d6
	d7 = *(*int64)(unsafe.Add(b, uint32(a)+3272))
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = d7
	aD = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = aC
	Fn9293(m, a+3248, a+1960, a+1944)
	b = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
aS:
	aE = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = aE
	ea = *(*int64)(unsafe.Add(b, uint32(a)+3248))
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = ea
	eb = *(*int64)(unsafe.Add(b, uint32(a)+3256))
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = eb
	aF = 4691801108551565312
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = aE
	Fn9233(m, a+3232, a+1928, a+1912)
	b = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	cC = *(*int32)(unsafe.Add(b, uint32(l5)+8))
	if cC != 1 {
		goto aT
	}
	ec = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51]))) = ec
	ed = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = ed
aU:
	hS = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	ci = base.F64_add(hS, float64(1))
	*(*float64)(unsafe.Add(b, uint32(a)+3216)) = ci
	aG = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = aG
	eg = *(*int64)(unsafe.Add(b, uint32(a)+3240))
	if eg != aG {
		goto aV
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = 1
	hT = *(*float64)(unsafe.Add(b, uint32(a)+3232))
	*(*float64)(unsafe.Add(b, uint32(a)+3184)) = base.F64_add(ci, hT)
p:
	en = *(*int64)(unsafe.Add(b, uint32(a)+3192))
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = en
	eo = *(*int64)(unsafe.Add(b, uint32(a)+3184))
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = eo
aW:
	aJ = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = aJ
	ep = *(*int64)(unsafe.Add(b, uint32(a)+3168))
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = ep
	eq = *(*int64)(unsafe.Add(b, uint32(a)+3176))
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = eq
	aK = 4691797397699821568
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = aJ
	Fn9233(m, a+3200, a+1816, a+1800)
	b = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	goto b
at:
	if ax == 0 {
		goto M
	}
	dY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = dY
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = dZ
	cx = Fn10003(m, a+2040)
	b = m.M
	if cx == 0 {
		goto M
	}
	goto L
n:
	d2 = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+3288)) = d2
	d3 = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+3280)) = d3
	goto aR
o:
	d8 = *(*int64)(unsafe.Add(b, uint32(a)+3272))
	*(*int64)(unsafe.Add(b, uint32(a)+3256)) = d8
	d9 = *(*int64)(unsafe.Add(b, uint32(a)+3264))
	*(*int64)(unsafe.Add(b, uint32(a)+3248)) = d9
	goto aS
aT:
	ee = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = ee
	ef = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = ef
	Fn9062(m, a+5344, a+1896)
	b = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	goto aU
aV:
	eh = *(*int64)(unsafe.Add(b, uint32(a)+3240))
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = eh
	ei = *(*int64)(unsafe.Add(b, uint32(a)+3232))
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = ei
	ej = *(*int64)(unsafe.Add(b, uint32(a)+3216))
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = ej
	ek = *(*int64)(unsafe.Add(b, uint32(a)+3224))
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = ek
	Fn9558(m, a+3184, a+1880, a+1864)
	b = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(b, uint32(a)+3192))
	if u < 6 {
		goto p
	}
	hU = *(*float64)(unsafe.Add(b, uint32(a)+3184))
	if base.B2i32(u == 7)&base.B2i32(base.I32_trunc_sat_f64_u(hU) == 0) != 0 {
		goto p
	}
	if u|128 == 195 {
		goto p
	}
	aH = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = aH
	el = *(*int64)(unsafe.Add(b, uint32(a)+3184))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = el
	em = *(*int64)(unsafe.Add(b, uint32(a)+3192))
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = em
	aI = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = aH
	Fn9293(m, a+3168, a+1848, a+1832)
	b = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	goto aW
N:
	v = base.I32_wrap_i64(e)
	if v < 6 {
		goto q
	}
	if base.I32_trunc_sat_f64_u(d) != 0 {
		goto aX
	}
	if v == 7 {
		goto q
	}
aX:
	if v|128 == 195 {
		goto q
	}
	aM = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = aM
	aN = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = aN
	ev = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = ev
	ew = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = ew
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = aM
	Fn9293(m, a+3280, a+1752, a+1736)
	b = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
aY:
	aO = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = aO
	aP = 4683494573081624576
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = aO
	ez = *(*int64)(unsafe.Add(b, uint32(a)+3280))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = ez
	eA = *(*int64)(unsafe.Add(b, uint32(a)+3288))
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = eA
	Fn9233(m, a+3264, a+1720, a+1704)
	b = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(a)+3272))
	if w < 6 {
		goto r
	}
	hV = *(*float64)(unsafe.Add(b, uint32(a)+3264))
	if base.B2i32(w == 7)&base.B2i32(base.I32_trunc_sat_f64_u(hV) == 0) != 0 {
		goto r
	}
	if w|128 == 195 {
		goto r
	}
	aQ = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = aQ
	eB = *(*int64)(unsafe.Add(b, uint32(a)+3264))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = eB
	eC = *(*int64)(unsafe.Add(b, uint32(a)+3272))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = eC
	aR = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = aQ
	Fn9293(m, a+3248, a+1688, a+1672)
	b = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
aZ:
	aS = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = aS
	eF = *(*int64)(unsafe.Add(b, uint32(a)+3248))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = eF
	eG = *(*int64)(unsafe.Add(b, uint32(a)+3256))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = eG
	aT = 4682408805349195776
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = aT
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = aT
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = aS
	Fn9233(m, a+3232, a+1656, a+1640)
	b = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	if k != 1 {
		goto U
	}
	eH = *(*int64)(unsafe.Add(b, uint32(a)+3240))
	if eH != 1 {
		goto U
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = 1
	hW = *(*float64)(unsafe.Add(b, uint32(a)+3232))
	*(*float64)(unsafe.Add(b, uint32(a)+3216)) = base.F64_add(f, hW)
s:
	eO = *(*int64)(unsafe.Add(b, uint32(a)+3224))
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = eO
	eP = *(*int64)(unsafe.Add(b, uint32(a)+3216))
	*(*int64)(unsafe.Add(b, uint32(a)+3184)) = eP
a0:
	aW = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = aW
	eQ = *(*int64)(unsafe.Add(b, uint32(a)+3184))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = eQ
	eR = *(*int64)(unsafe.Add(b, uint32(a)+3192))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = eR
	aX = 4691801383429472256
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = aW
	Fn9233(m, a+3168, a+1560, a+1544)
	b = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	eS = *(*int64)(unsafe.Add(b, uint32(a)+3176))
	if eS != 1 {
		goto V
	}
	if e != 1 {
		goto V
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = 1
	hY = *(*float64)(unsafe.Add(b, uint32(a)+3168))
	*(*float64)(unsafe.Add(b, uint32(a)+3152)) = base.F64_add(hY, d)
t:
	eZ = *(*int64)(unsafe.Add(b, uint32(a)+3160))
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = eZ
	e0 = *(*int64)(unsafe.Add(b, uint32(a)+3152))
	*(*int64)(unsafe.Add(b, uint32(a)+3136)) = e0
a1:
	a0 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = a0
	e1 = *(*int64)(unsafe.Add(b, uint32(a)+3136))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = e1
	e2 = *(*int64)(unsafe.Add(b, uint32(a)+3144))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = e2
	a1 = 4682408805349195776
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = a1
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = a1
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = a0
	Fn9233(m, a+3120, a+1464, a+1448)
	b = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	cT = *(*int32)(unsafe.Add(b, uint32(l6)+8))
	if cT != 1 {
		goto a2
	}
	e3 = *(*int64)(unsafe.Add(b, uint32(l6)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51]))) = e3
	e4 = *(*int64)(unsafe.Add(b, uint32(l6)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = e4
a3:
	h0 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	cl = base.F64_add(h0, float64(1))
	*(*float64)(unsafe.Add(b, uint32(a)+3104)) = cl
	a2 = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = a2
	e7 = *(*int64)(unsafe.Add(b, uint32(a)+3128))
	if e7 != a2 {
		goto a4
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = 1
	h1 = *(*float64)(unsafe.Add(b, uint32(a)+3120))
	*(*float64)(unsafe.Add(b, uint32(a)+3088)) = base.F64_add(cl, h1)
u:
	fe = *(*int64)(unsafe.Add(b, uint32(a)+3096))
	*(*int64)(unsafe.Add(b, uint32(a)+3080)) = fe
	ff = *(*int64)(unsafe.Add(b, uint32(a)+3088))
	*(*int64)(unsafe.Add(b, uint32(a)+3072)) = ff
a5:
	a5 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = a5
	fg = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = fg
	fh = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = fh
	a6 = 4691797535138775040
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = a6
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = a6
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = a5
	Fn9233(m, a+3200, a+1352, a+1336)
	b = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	goto b
au:
	if aL == 0 {
		goto O
	}
	et = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = et
	eu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = eu
	cI = Fn10003(m, a+1768)
	b = m.M
	if cI == 0 {
		goto O
	}
	goto N
q:
	ex = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+3288)) = ex
	ey = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+3280)) = ey
	goto aY
r:
	eD = *(*int64)(unsafe.Add(b, uint32(a)+3272))
	*(*int64)(unsafe.Add(b, uint32(a)+3256)) = eD
	eE = *(*int64)(unsafe.Add(b, uint32(a)+3264))
	*(*int64)(unsafe.Add(b, uint32(a)+3248)) = eE
	goto aZ
U:
	eI = *(*int64)(unsafe.Add(b, uint32(a)+3240))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = eI
	eJ = *(*int64)(unsafe.Add(b, uint32(a)+3232))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = eJ
	eK = *(*int64)(unsafe.Add(b, uint32(l6)))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = eK
	eL = *(*int64)(unsafe.Add(b, uint32(l6)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = eL
	Fn9558(m, a+3216, a+1624, a+1608)
	b = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(b, uint32(a)+3224))
	if x < 6 {
		goto s
	}
	hX = *(*float64)(unsafe.Add(b, uint32(a)+3216))
	if base.B2i32(x == 7)&base.B2i32(base.I32_trunc_sat_f64_u(hX) == 0) != 0 {
		goto s
	}
	if x|128 == 195 {
		goto s
	}
	aU = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = aU
	eM = *(*int64)(unsafe.Add(b, uint32(a)+3216))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = eM
	eN = *(*int64)(unsafe.Add(b, uint32(a)+3224))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = eN
	aV = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = aV
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = aV
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = aU
	Fn9293(m, a+3184, a+1592, a+1576)
	b = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	goto a0
V:
	eT = *(*int64)(unsafe.Add(b, uint32(a)+3176))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = eT
	eU = *(*int64)(unsafe.Add(b, uint32(a)+3168))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = eU
	eV = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = eV
	eW = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = eW
	Fn9558(m, a+3152, a+1528, a+1512)
	b = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(b, uint32(a)+3160))
	if y < 6 {
		goto t
	}
	hZ = *(*float64)(unsafe.Add(b, uint32(a)+3152))
	if base.B2i32(y == 7)&base.B2i32(base.I32_trunc_sat_f64_u(hZ) == 0) != 0 {
		goto t
	}
	if y|128 == 195 {
		goto t
	}
	aY = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = aY
	eX = *(*int64)(unsafe.Add(b, uint32(a)+3152))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = eX
	eY = *(*int64)(unsafe.Add(b, uint32(a)+3160))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = eY
	aZ = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = aZ
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = aZ
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = aY
	Fn9293(m, a+3136, a+1496, a+1480)
	b = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	goto a1
a2:
	e5 = *(*int64)(unsafe.Add(b, uint32(l6)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = e5
	e6 = *(*int64)(unsafe.Add(b, uint32(l6)))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = e6
	Fn9062(m, a+5344, a+1432)
	b = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	goto a3
a4:
	e8 = *(*int64)(unsafe.Add(b, uint32(a)+3128))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = e8
	e9 = *(*int64)(unsafe.Add(b, uint32(a)+3120))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = e9
	fa = *(*int64)(unsafe.Add(b, uint32(a)+3104))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = fa
	fb = *(*int64)(unsafe.Add(b, uint32(a)+3112))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = fb
	Fn9558(m, a+3088, a+1416, a+1400)
	b = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(b, uint32(a)+3096))
	if z < 6 {
		goto u
	}
	h2 = *(*float64)(unsafe.Add(b, uint32(a)+3088))
	if base.B2i32(z == 7)&base.B2i32(base.I32_trunc_sat_f64_u(h2) == 0) != 0 {
		goto u
	}
	if z|128 == 195 {
		goto u
	}
	a3 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = a3
	fc = *(*int64)(unsafe.Add(b, uint32(a)+3088))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = fc
	fd = *(*int64)(unsafe.Add(b, uint32(a)+3096))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = fd
	a4 = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = a4
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = a4
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = a3
	Fn9293(m, a+3072, a+1384, a+1368)
	b = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	goto a5
P:
	a8 = 37
	*(*int64)(unsafe.Add(b, uint32(a)+3288)) = a8
	*(*float64)(unsafe.Add(b, uint32(a)+3280)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = a8
	Z = *(*int32)(unsafe.Add(b, uint32(j)))
	*(*float64)(unsafe.Add(b, uint32(a)+3264)) = base.F64_convert_i32_u(Z)
	aa = n + Z
	a9 = int64(*(*uint8)(unsafe.Add(b, uint32(aa)+128)))
	h3 = *(*float64)(unsafe.Add(b, uint32(aa)+120))
	*(*float64)(unsafe.Add(b, uint32(a)+3248)) = h3
	p = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = p
	ba = 4691802620380053504
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = ba
	bb = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = bb
	*(*int64)(unsafe.Add(b, uint32(a)+3256)) = a9
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = a9
	fk = *(*int64)(unsafe.Add(b, uint32(a)+3248))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = fk
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = bb
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = ba
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = p
	fl = *(*int64)(unsafe.Add(b, uint32(l8)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = fl
	fm = *(*int64)(unsafe.Add(b, uint32(l8)))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = fm
	Fn9876(m, a+5344, a+1304, a+1288, a+1272, a+1256)
	b = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	A = base.I32_wrap_i64(e)
	if A < 6 {
		goto v
	}
	if base.I32_trunc_sat_f64_u(d) != 0 {
		goto a6
	}
	if A == 7 {
		goto v
	}
a6:
	if A|128 == 195 {
		goto v
	}
	bc = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = bc
	bd = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = bd
	fn = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	fo = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = bd
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = bc
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = fo
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = fn
	Fn9293(m, a+5344, a+1240, a+1224)
	b = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	fp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(b, uint32(a)+3288)) = fp
	fq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+3280)) = fq
a7:
	be = 4683494573081624576
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = be
	bf = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = bf
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = be
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = bf
	ft = *(*int64)(unsafe.Add(b, uint32(a)+3280))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = ft
	fu = *(*int64)(unsafe.Add(b, uint32(a)+3288))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = fu
	Fn9233(m, a+5344, a+1208, a+1192)
	b = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = bg
	fv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+3264)) = fv
	B = base.I32_wrap_i64(bg)
	if B < 6 {
		goto w
	}
	h4 = *(*float64)(unsafe.Add(b, uint32(a)+3264))
	if base.B2i32(B == 7)&base.B2i32(base.I32_trunc_sat_f64_u(h4) == 0) != 0 {
		goto w
	}
	if B|128 == 195 {
		goto w
	}
	bh = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = bh
	fw = *(*int64)(unsafe.Add(b, uint32(a)+3264))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = fw
	fx = *(*int64)(unsafe.Add(b, uint32(a)+3272))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = fx
	bi = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = bi
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = bi
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = bh
	Fn9293(m, a+3248, a+1176, a+1160)
	b = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
a8:
	bj = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = bj
	fA = *(*int64)(unsafe.Add(b, uint32(a)+3248))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = fA
	fB = *(*int64)(unsafe.Add(b, uint32(a)+3256))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = fB
	bk = 4682408805349195776
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = bk
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = bk
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = bj
	Fn9233(m, a+3232, a+1144, a+1128)
	b = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	fC = *(*int64)(unsafe.Add(b, uint32(a)+3240))
	if fC != 1 {
		goto W
	}
	if k != 1 {
		goto W
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = 1
	h5 = *(*float64)(unsafe.Add(b, uint32(a)+3232))
	*(*float64)(unsafe.Add(b, uint32(a)+3216)) = base.F64_add(h5, f)
x:
	fJ = *(*int64)(unsafe.Add(b, uint32(a)+3224))
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = fJ
	fK = *(*int64)(unsafe.Add(b, uint32(a)+3216))
	*(*int64)(unsafe.Add(b, uint32(a)+3184)) = fK
a9:
	bn = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = bn
	fL = *(*int64)(unsafe.Add(b, uint32(a)+3184))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = fL
	fM = *(*int64)(unsafe.Add(b, uint32(a)+3192))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = fM
	bo = 4682408805349195776
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = bo
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = bo
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = bn
	Fn9233(m, a+3168, a+1048, a+1032)
	b = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	fN = *(*int64)(unsafe.Add(b, uint32(a)+3176))
	if fN != 1 {
		goto X
	}
	if o != 1 {
		goto X
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = 1
	h7 = *(*float64)(unsafe.Add(b, uint32(a)+3168))
	*(*float64)(unsafe.Add(b, uint32(a)+3152)) = base.F64_add(h7, g)
y:
	fU = *(*int64)(unsafe.Add(b, uint32(a)+3160))
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = fU
	fV = *(*int64)(unsafe.Add(b, uint32(a)+3152))
	*(*int64)(unsafe.Add(b, uint32(a)+3136)) = fV
ba:
	br = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = br
	fW = *(*int64)(unsafe.Add(b, uint32(a)+3136))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = fW
	fX = *(*int64)(unsafe.Add(b, uint32(a)+3144))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = fX
	bs = 4663697316467703808
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = bs
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = bs
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = br
	Fn9233(m, a+3120, a+952, a+936)
	b = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	fY = *(*int64)(unsafe.Add(b, uint32(a)+3128))
	if fY != 1 {
		goto Y
	}
	if U != 1 {
		goto Y
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = 1
	h9 = *(*float64)(unsafe.Add(b, uint32(a)+3120))
	*(*float64)(unsafe.Add(b, uint32(a)+3104)) = base.F64_add(h9, i)
z:
	f5 = *(*int64)(unsafe.Add(b, uint32(a)+3112))
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = f5
	f6 = *(*int64)(unsafe.Add(b, uint32(a)+3104))
	*(*int64)(unsafe.Add(b, uint32(a)+3088)) = f6
bb:
	bv = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = bv
	f7 = *(*int64)(unsafe.Add(b, uint32(a)+3088))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = f7
	f8 = *(*int64)(unsafe.Add(b, uint32(a)+3096))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = f8
	bw = 4691801933185286144
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = bw
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = bw
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = bv
	Fn9233(m, a+3072, a+856, a+840)
	b = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	f9 = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	if f9 != 1 {
		goto Z
	}
	if e != 1 {
		goto Z
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = 1
	ib = *(*float64)(unsafe.Add(b, uint32(a)+3072))
	*(*float64)(unsafe.Add(b, uint32(a)+3056)) = base.F64_add(ib, d)
A:
	gg = *(*int64)(unsafe.Add(b, uint32(a)+3064))
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = gg
	gh = *(*int64)(unsafe.Add(b, uint32(a)+3056))
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = gh
bc:
	bz = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = bz
	gi = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = gi
	gj = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = gj
	bA = 4682408805349195776
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = bA
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = bA
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = bz
	Fn9233(m, a+3024, a+760, a+744)
	b = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	dg = *(*int32)(unsafe.Add(b, uint32(l6)+8))
	if dg != 1 {
		goto bd
	}
	gk = *(*int64)(unsafe.Add(b, uint32(l6)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51]))) = gk
	gl = *(*int64)(unsafe.Add(b, uint32(l6)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = gl
be:
	id = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	co = base.F64_add(id, float64(1))
	*(*float64)(unsafe.Add(b, uint32(a)+3008)) = co
	bB = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = bB
	gp = *(*int64)(unsafe.Add(b, uint32(a)+3032))
	if gp != bB {
		goto bf
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = 1
	ie = *(*float64)(unsafe.Add(b, uint32(a)+3024))
	*(*float64)(unsafe.Add(b, uint32(a)+2992)) = base.F64_add(co, ie)
B:
	gw = *(*int64)(unsafe.Add(b, uint32(a)+3000))
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = gw
	gx = *(*int64)(unsafe.Add(b, uint32(a)+2992))
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = gx
bg:
	bE = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = bE
	gy = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = gy
	gz = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = gz
	bF = 4691797535138775040
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = bF
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = bF
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = bE
	Fn9233(m, a+3200, a+648, a+632)
	b = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	goto b
av:
	if a7 == 0 {
		goto Q
	}
	fi = *(*int64)(unsafe.Add(b, uint32(l8)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = fi
	fj = *(*int64)(unsafe.Add(b, uint32(l8)))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = fj
	cY = Fn10003(m, a+1320)
	b = m.M
	if cY == 0 {
		goto Q
	}
	goto P
v:
	fr = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+3288)) = fr
	fs = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+3280)) = fs
	goto a7
w:
	fy = *(*int64)(unsafe.Add(b, uint32(a)+3272))
	*(*int64)(unsafe.Add(b, uint32(a)+3256)) = fy
	fz = *(*int64)(unsafe.Add(b, uint32(a)+3264))
	*(*int64)(unsafe.Add(b, uint32(a)+3248)) = fz
	goto a8
W:
	fD = *(*int64)(unsafe.Add(b, uint32(a)+3240))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = fD
	fE = *(*int64)(unsafe.Add(b, uint32(a)+3232))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = fE
	fF = *(*int64)(unsafe.Add(b, uint32(l6)))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = fF
	fG = *(*int64)(unsafe.Add(b, uint32(l6)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = fG
	Fn9558(m, a+3216, a+1112, a+1096)
	b = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(b, uint32(a)+3224))
	if C < 6 {
		goto x
	}
	h6 = *(*float64)(unsafe.Add(b, uint32(a)+3216))
	if base.B2i32(C == 7)&base.B2i32(base.I32_trunc_sat_f64_u(h6) == 0) != 0 {
		goto x
	}
	if C|128 == 195 {
		goto x
	}
	bl = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = bl
	fH = *(*int64)(unsafe.Add(b, uint32(a)+3216))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = fH
	fI = *(*int64)(unsafe.Add(b, uint32(a)+3224))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = fI
	bm = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = bm
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = bm
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = bl
	Fn9293(m, a+3184, a+1080, a+1064)
	b = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	goto a9
X:
	fO = *(*int64)(unsafe.Add(b, uint32(a)+3176))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = fO
	fP = *(*int64)(unsafe.Add(b, uint32(a)+3168))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = fP
	fQ = *(*int64)(unsafe.Add(b, uint32(l7)))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = fQ
	fR = *(*int64)(unsafe.Add(b, uint32(l7)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = fR
	Fn9558(m, a+3152, a+1016, a+1000)
	b = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(b, uint32(a)+3160))
	if D < 6 {
		goto y
	}
	h8 = *(*float64)(unsafe.Add(b, uint32(a)+3152))
	if base.B2i32(D == 7)&base.B2i32(base.I32_trunc_sat_f64_u(h8) == 0) != 0 {
		goto y
	}
	if D|128 == 195 {
		goto y
	}
	bp = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = bp
	fS = *(*int64)(unsafe.Add(b, uint32(a)+3152))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = fS
	fT = *(*int64)(unsafe.Add(b, uint32(a)+3160))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = fT
	bq = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = bq
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = bq
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = bp
	Fn9293(m, a+3136, a+984, a+968)
	b = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	goto ba
Y:
	fZ = *(*int64)(unsafe.Add(b, uint32(a)+3128))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = fZ
	f0 = *(*int64)(unsafe.Add(b, uint32(a)+3120))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = f0
	f1 = *(*int64)(unsafe.Add(b, uint32(l8)))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = f1
	f2 = *(*int64)(unsafe.Add(b, uint32(l8)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = f2
	Fn9558(m, a+3104, a+920, a+904)
	b = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(b, uint32(a)+3112))
	if E < 6 {
		goto z
	}
	ia = *(*float64)(unsafe.Add(b, uint32(a)+3104))
	if base.B2i32(E == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ia) == 0) != 0 {
		goto z
	}
	if E|128 == 195 {
		goto z
	}
	bt = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = bt
	f3 = *(*int64)(unsafe.Add(b, uint32(a)+3104))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = f3
	f4 = *(*int64)(unsafe.Add(b, uint32(a)+3112))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = f4
	bu = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = bu
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = bu
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = bt
	Fn9293(m, a+3088, a+888, a+872)
	b = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	goto bb
Z:
	ga = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = ga
	gb = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = gb
	gc = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = gc
	gd = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = gd
	Fn9558(m, a+3056, a+824, a+808)
	b = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(b, uint32(a)+3064))
	if F < 6 {
		goto A
	}
	ic = *(*float64)(unsafe.Add(b, uint32(a)+3056))
	if base.B2i32(F == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ic) == 0) != 0 {
		goto A
	}
	if F|128 == 195 {
		goto A
	}
	bx = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = bx
	ge = *(*int64)(unsafe.Add(b, uint32(a)+3056))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = ge
	gf = *(*int64)(unsafe.Add(b, uint32(a)+3064))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = gf
	by = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = by
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = by
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = bx
	Fn9293(m, a+3040, a+792, a+776)
	b = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	goto bc
bd:
	gm = *(*int64)(unsafe.Add(b, uint32(l6)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = gm
	gn = *(*int64)(unsafe.Add(b, uint32(l6)))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = gn
	Fn9062(m, a+5344, a+728)
	b = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	goto be
bf:
	gq = *(*int64)(unsafe.Add(b, uint32(a)+3032))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = gq
	gr = *(*int64)(unsafe.Add(b, uint32(a)+3024))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = gr
	gs = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = gs
	gt = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = gt
	Fn9558(m, a+2992, a+712, a+696)
	b = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(b, uint32(a)+3000))
	if G < 6 {
		goto B
	}
	ig = *(*float64)(unsafe.Add(b, uint32(a)+2992))
	if base.B2i32(G == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ig) == 0) != 0 {
		goto B
	}
	if G|128 == 195 {
		goto B
	}
	bC = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = bC
	gu = *(*int64)(unsafe.Add(b, uint32(a)+2992))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = gu
	gv = *(*int64)(unsafe.Add(b, uint32(a)+3000))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = gv
	bD = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = bD
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = bD
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = bC
	Fn9293(m, a+2976, a+680, a+664)
	b = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	goto bg
h:
	gE = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+3288)) = gE
	gF = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+3280)) = gF
	goto ax
i:
	gN = *(*int64)(unsafe.Add(b, uint32(a)+3272))
	*(*int64)(unsafe.Add(b, uint32(a)+3256)) = gN
	gO = *(*int64)(unsafe.Add(b, uint32(a)+3264))
	*(*int64)(unsafe.Add(b, uint32(a)+3248)) = gO
	goto ay
R:
	gS = *(*int64)(unsafe.Add(b, uint32(a)+3232))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = gS
	gT = *(*int64)(unsafe.Add(b, uint32(a)+3240))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = gT
	gU = *(*int64)(unsafe.Add(b, uint32(l6)))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = gU
	gV = *(*int64)(unsafe.Add(b, uint32(l6)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = gV
	Fn9558(m, a+5344, a+488, a+472)
	b = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = bQ
	gW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+3216)) = gW
	J = base.I32_wrap_i64(bQ)
	if J < 6 {
		goto j
	}
	ij = *(*float64)(unsafe.Add(b, uint32(a)+3216))
	if base.B2i32(J == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ij) == 0) != 0 {
		goto j
	}
	if J|128 == 195 {
		goto j
	}
	bR = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = bR
	bS = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = bS
	gX = *(*int64)(unsafe.Add(b, uint32(a)+3216))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = gX
	gY = *(*int64)(unsafe.Add(b, uint32(a)+3224))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = gY
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = bR
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = bS
	Fn9293(m, a+5344, a+456, a+440)
	b = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	gZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = gZ
	g0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+3184)) = g0
	goto az
S:
	g6 = *(*int64)(unsafe.Add(b, uint32(a)+3168))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = g6
	g7 = *(*int64)(unsafe.Add(b, uint32(a)+3176))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = g7
	g8 = *(*int64)(unsafe.Add(b, uint32(l7)))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = g8
	g9 = *(*int64)(unsafe.Add(b, uint32(l7)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = g9
	Fn9558(m, a+5344, a+392, a+376)
	b = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	bW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = bW
	ha = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+3152)) = ha
	K = base.I32_wrap_i64(bW)
	if K < 6 {
		goto k
	}
	il = *(*float64)(unsafe.Add(b, uint32(a)+3152))
	if base.B2i32(K == 7)&base.B2i32(base.I32_trunc_sat_f64_u(il) == 0) != 0 {
		goto k
	}
	if K|128 == 195 {
		goto k
	}
	bX = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = bX
	hb = *(*int64)(unsafe.Add(b, uint32(a)+3152))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = hb
	hc = *(*int64)(unsafe.Add(b, uint32(a)+3160))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = hc
	bY = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = bY
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = bY
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = bX
	Fn9293(m, a+3136, a+360, a+344)
	b = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	goto aA
T:
	hi = *(*int64)(unsafe.Add(b, uint32(a)+3128))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = hi
	hj = *(*int64)(unsafe.Add(b, uint32(a)+3120))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = hj
	hk = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = hk
	hl = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = hl
	Fn9558(m, a+3104, a+296, a+280)
	b = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(b, uint32(a)+3112))
	if L < 6 {
		goto l
	}
	in = *(*float64)(unsafe.Add(b, uint32(a)+3104))
	if base.B2i32(L == 7)&base.B2i32(base.I32_trunc_sat_f64_u(in) == 0) != 0 {
		goto l
	}
	if L|128 == 195 {
		goto l
	}
	b1 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = b1
	hm = *(*int64)(unsafe.Add(b, uint32(a)+3104))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = hm
	hn = *(*int64)(unsafe.Add(b, uint32(a)+3112))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = hn
	b2 = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = b2
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = b2
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = b1
	Fn9293(m, a+3088, a+264, a+248)
	b = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	goto aB
aC:
	hu = *(*int64)(unsafe.Add(b, uint32(l6)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = hu
	hv = *(*int64)(unsafe.Add(b, uint32(l6)))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = hv
	Fn9062(m, a+5344, a+200)
	b = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	goto aD
aE:
	hx = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = hx
	hy = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = hy
	hz = *(*int64)(unsafe.Add(b, uint32(a)+3056))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = hz
	hA = *(*int64)(unsafe.Add(b, uint32(a)+3064))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = hA
	Fn9558(m, a+3040, a+184, a+168)
	b = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(b, uint32(a)+3048))
	if N < 6 {
		goto m
	}
	iq = *(*float64)(unsafe.Add(b, uint32(a)+3040))
	if base.B2i32(N == 7)&base.B2i32(base.I32_trunc_sat_f64_u(iq) == 0) != 0 {
		goto m
	}
	if N|128 == 195 {
		goto m
	}
	b6 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = b6
	hB = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = hB
	hC = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = hC
	b7 = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = b7
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = b7
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = b6
	Fn9293(m, a+3024, a+152, a+136)
	b = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	goto aF
aG:
	hO = *(*int64)(unsafe.Add(b, uint32(a)+3208))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = hO
	hP = *(*int64)(unsafe.Add(b, uint32(a)+3200))
	*(*int64)(unsafe.Add(b, uint32(l0))) = hP
	goto aH
}
