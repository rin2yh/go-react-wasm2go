package p97

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p96"
	"unsafe"
)

func Fn159(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var cl, a, cm, cn, co, cp, ao, cq, cr, cs, ct, cu, cv, cw, cx, ap int32
	var C, cy, cz, p, cA, cB, cC, aq, cD, cE, cF, cG, cH, cI, cJ, cK int32
	var cL, cM, cN, cO, ar, D, cP, cQ, q, cR, cS, e, cT, cU, cV, cW int32
	var cX, cY, r, v, as, cZ, c0, at, au, g, av, E, c1, c2, c3, c4 int32
	var c5, c6, c7, c8, c9, da, db, dc, aw, F, dd, de, df, dg, dh, di int32
	var dj, dk, dl, dm, dn, ax, do, dp, dq, ay, dr, ds, dt, du, dv, dw int32
	var dx, dy, dz, dA, dB, dC, dD, az, dE, aA, dF, aB, dG, dH, dI, dJ int32
	var dK, dL, dM, dN, dO, dP, dQ, dR, dS, aC, dT, aD, dU, dV, dW, dX int32
	var dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, aE, aF, h, aG, G int32
	var d9, ea, eb, ec, ed, ee, ef, eg, aH, H, eh, ei, ej, aI, aJ, i int32
	var aK, I, ek, el, em, en, eo, ep, eq, er, es, aL, aM, j, aN, J int32
	var et, eu, ev, ew, ex, ey, ez, eA, aO, K, eB, eC int32
	var c, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, L, eP, eQ int64
	var eR, eS, eT, aP, aQ, eU, eV, eW, eX, eY, eZ, aR, aS, e0, e1, e2 int64
	var e3, e4, e5, e6, e7, N, e8, e9, fa, fb, fc, aT, aU, fd, fe, ff int64
	var fg, aV, aW, fh, fi, O, fj, fk, fl, fm, fn, aX, aY, fo, fp, fq int64
	var fr, fs, ft, fu, fv, fw, fx, fy, fz, fA, fB, aZ, a0, fC, fD, fE int64
	var fF, fG, fH, fI, fJ, fK, fL, a1, fM, fN, fO, fP, a2, fQ, fR, fS int64
	var fT, fU, fV, fW, a3, fX, fY, fZ, f0, f1, f2, f3, f4, f5, a4, f6 int64
	var f7, f8, a5, f9, k, ga, gb, gc, gd, ge, gf, gg, gh, gi, gj, gk int64
	var gl, gm, gn, gp, gq, gr, gs, gt, gu, a6, gv, gw, gx, gy, gz, gA int64
	var gB, gC, gD, a7, gE, gF, gG, gH, gI, a8, a9, gJ, gK, gL, gM, gN int64
	var gO, gP, gQ, gR, gS, ba, gT, gU, gV, gW, gX, gY, gZ, g0, g1, bb int64
	var g2, g3, g4, g5, g6, g7, g8, g9, ha, hb, hc, hd, he, s, bc, bd int64
	var be, P, Q, hf, hg, hh, hi, hj, hk, w, hl, hm, hn, ho, hp, hq int64
	var hr, hs, ht, hu, bf, hv, hw, bg, bh, R, S, hx, hy, hz, hA, hB int64
	var hC, hD, hE, hF, hG, hH, hI, hJ, hK, hL, hM, x, hN, hO, hP, hQ int64
	var hR, hS, hT, hU, bi, hV, hW, hX, hY, t, bj, bk, bl, T, U, hZ int64
	var h0, h1, h2, h3, h4, y, h5, h6, h7, h8, h9, ia, ib, ic, id, ie int64
	var bm, ig, ih, bn, bo, V, W, ii, ij, ik, il, im, in, io, ip, bp int64
	var bq, iq, ir, is, it, iu, iv, z, iw, ix, iy, iz, iA, iB, iC, iD int64
	var br, iE, iF, iG, iH, u, bs, bt, bu, X, Y, iI, iJ, iK, iL, iM int64
	var iN, A, iO, iP, iQ, iR, iS, iT, iU, iV, iW, iX, bv, iY, iZ, bw int64
	var bx, Z, aa, i0, i1, i2, i3, i4, i5, i6, i7, by, bz, i8, i9, ja int64
	var jb, jc, jd, B, je, jf, jg, jh, ji, jj, jk, jl, bA, jm, jn, bB int64
	var bC, jo, bD, jp, jq, jr, js, jt, ju, jv, bE, bF, jw, jx, bG, jy int64
	var l, jz, jA, jB, jC, jD, jE, jF, jG, jH, jI, jJ, jK, jL, jM, jN int64
	var jO, bH, bI, jP, bJ, jQ, jR, jS, jT, jU, jV, jW, ab, jX, bK, jY int64
	var jZ, j0, j1, j2, j3, j4, j5, j6, j7, bL, j8, n, j9, ac, bM, ka int64
	var kb, ad, kc, kd, ke, kf, kg, kh, ki, kj, kk, kl, km, kn, ko, kp int64
	var kq, kr, ks, kt, ku, kv, ae, kw, kx, o, ky, af, bN, kz, kA, ag int64
	var kB, kC, kD, kE, kF, kG, kH, kI, kJ, kK, kL, kM, kN, kO, kP, kQ int64
	var kR, kS, ah, kT, kU, kV, kW, kX, kY, kZ, k0 int64
	var bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, d, k1, k2 float64
	var k3, k4, k5, k6, b1, b2, k7, k8, k9, la, lb, b3, b4, ai, b5, b6 float64
	var lc, b7, b8, b9, ca, ld, cb, cc, cd, ce, le, cf, cg, ch, aj, lf float64
	var lg, ci, lh, ak, al, li, lj, cj, lk, am, an, ck, f float64
	cl = m.G0
	a = cl - 5328
	m.G0 = a
	if 33030144 <= uint32(a+3248) {
		goto C
	}
	cm = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(cm-(a+3248)) < 131073 {
		goto C
	}
	Fn8678(m, a+3248)
	b = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
C:
	c = 0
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
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2928)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2920)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2912)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2896)) = c
	eD = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = eD
	eE = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = eE
	Fn10157(m, a+3232, a+2656, 481304, 6172080)
	b = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	eF = *(*int64)(unsafe.Add(b, uint32(a)+3240))
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = eF
	eG = *(*int64)(unsafe.Add(b, uint32(a)+3232))
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = eG
	Fn10157(m, a+3216, a+2640, 139696, 6172152)
	b = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	eH = *(*int64)(unsafe.Add(b, uint32(a)+3224))
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = eH
	eI = *(*int64)(unsafe.Add(b, uint32(a)+3216))
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = eI
	ao = Fn10129(m, a+2624, 593960, 6)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = 2
	*(*float64)(unsafe.Add(b, uint32(a)+3200)) = base.F64_convert_i32_s(ao)
	if ao == 0 {
		goto ag
	}
	eJ = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = eJ
	eK = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = eK
	Fn10157(m, a+3184, a+2608, 481304, 6172224)
	b = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	eL = *(*int64)(unsafe.Add(b, uint32(a)+3192))
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = eL
	eM = *(*int64)(unsafe.Add(b, uint32(a)+3184))
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = eM
	Fn10157(m, a+3168, a+2592, 139696, 6172296)
	b = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	eN = *(*int64)(unsafe.Add(b, uint32(a)+3176))
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = eN
	eO = *(*int64)(unsafe.Add(b, uint32(a)+3168))
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = eO
	cs = Fn10129(m, a+2576, 593960, 6)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = 2
	*(*float64)(unsafe.Add(b, uint32(a)+3200)) = base.F64_convert_i32_s(cs)
ag:
	L = *(*int64)(unsafe.Add(b, uint32(a)+3208))
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = L
	eP = *(*int64)(unsafe.Add(b, uint32(a)+3200))
	*(*int64)(unsafe.Add(b, uint32(a)+3184)) = eP
	if 1 < uint64(L+-1) {
		goto ah
	}
	bO = *(*float64)(unsafe.Add(b, uint32(a)+3200))
	bP = float64(0)
	if base.F64_gt(bO, bP)|base.F64_lt(bO, bP) == 1 {
		goto D
	}
k:
	N = *(*int64)(unsafe.Add(b, uint32(a)+3192))
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = N
	e8 = *(*int64)(unsafe.Add(b, uint32(a)+3184))
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = e8
	if 1 < uint64(N+-1) {
		goto ai
	}
	bS = *(*float64)(unsafe.Add(b, uint32(a)+3184))
	bT = float64(0)
	if base.F64_gt(bS, bT)|base.F64_lt(bS, bT) != 1 {
		goto l
	}
E:
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+3176))
	if 1 < uint64(a1+-1) {
		goto aj
	}
	bY = *(*float64)(unsafe.Add(b, uint32(a)+3168))
	bZ = float64(0)
	if base.F64_gt(bY, bZ)|base.F64_lt(bY, bZ) == 1 {
		goto F
	}
	f = float64(1)
b:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(b, uint32(l0))) = f
	m.G0 = a + 5328
	return
a:
	return
D:
	eS = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = eS
	eT = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = eT
	Fn10157(m, a+5312, a+2544, 481304, 6172368)
	b = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = aP
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = aP
	Fn10157(m, a+3152, a+2528, 222320, 6172440)
	b = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	eU = *(*int64)(unsafe.Add(b, uint32(a)+3160))
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = eU
	eV = *(*int64)(unsafe.Add(b, uint32(a)+3152))
	*(*int64)(unsafe.Add(b, uint32(a)+3136)) = eV
	eW = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = eW
	eX = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = eX
	Fn10157(m, a+3120, a+2512, 481304, 6172512)
	b = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	eY = *(*int64)(unsafe.Add(b, uint32(a)+3128))
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = eY
	eZ = *(*int64)(unsafe.Add(b, uint32(a)+3120))
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = eZ
	Fn10157(m, a+3104, a+2496, 222320, 6172584)
	b = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	bQ = *(*float64)(unsafe.Add(b, uint32(a)+3152))
	aR = *(*int64)(unsafe.Add(b, uint32(a)+3112))
	bR = *(*float64)(unsafe.Add(b, uint32(a)+3104))
	aS = *(*int64)(unsafe.Add(b, uint32(a)+3160))
	if aS != 1 {
		goto ak
	}
	p = base.B2i32(aR == 1) & base.F64_eq(bQ, bR)
f:
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = 2
	*(*float64)(unsafe.Add(b, uint32(a)+3184)) = base.F64_convert_i32_s(p)
	goto k
ah:
	if L == 0 {
		goto k
	}
	eQ = *(*int64)(unsafe.Add(b, uint32(a)+3208))
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = eQ
	eR = *(*int64)(unsafe.Add(b, uint32(a)+3200))
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = eR
	ct = Fn10003(m, a+2560)
	b = m.M
	if ct == 0 {
		goto k
	}
	goto D
ak:
	ap = base.I32_wrap_i64(aR)
	C = base.I32_wrap_i64(aS)
	if C&-129 != 67 {
		goto al
	}
	if ap&-129 == 67 {
		e0 = *(*int64)(unsafe.Add(b, uint32(a)+3160))
		*(*int64)(unsafe.Add(b, uint32(a)+2456)) = e0
		e1 = *(*int64)(unsafe.Add(b, uint32(a)+3152))
		*(*int64)(unsafe.Add(b, uint32(a)+2448)) = e1
		e2 = *(*int64)(unsafe.Add(b, uint32(a)+3104))
		*(*int64)(unsafe.Add(b, uint32(a)+2432)) = e2
		e3 = *(*int64)(unsafe.Add(b, uint32(a)+3112))
		*(*int64)(unsafe.Add(b, uint32(a)+2440)) = e3
		cy = Fn10130(m, a+2448, a+2432)
		b = m.M
		p = cy
		goto f
	}
al:
	if C != ap {
		p = 0
		goto f
	}
	if C == 4 {
		e4 = *(*int64)(unsafe.Add(b, uint32(a)+3160))
		*(*int64)(unsafe.Add(b, uint32(a)+2488)) = e4
		e5 = *(*int64)(unsafe.Add(b, uint32(a)+3152))
		*(*int64)(unsafe.Add(b, uint32(a)+2480)) = e5
		e6 = *(*int64)(unsafe.Add(b, uint32(a)+3104))
		*(*int64)(unsafe.Add(b, uint32(a)+2464)) = e6
		e7 = *(*int64)(unsafe.Add(b, uint32(a)+3112))
		*(*int64)(unsafe.Add(b, uint32(a)+2472)) = e7
		cz = Fn10146(m, a+2480, a+2464)
		b = m.M
		p = base.B2i32(cz == 0)
		goto f
	}
	p = base.B2i32(base.I32_trunc_sat_f64_u(bQ) == base.I32_trunc_sat_f64_u(bR))
	goto f
l:
	fb = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = fb
	fc = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = fc
	Fn10157(m, a+5312, a+2400, 481304, 6172656)
	b = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = aT
	aU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3152)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = aT
	Fn10157(m, a+3136, a+2384, 139696, 6172728)
	b = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	fd = *(*int64)(unsafe.Add(b, uint32(a)+3144))
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = fd
	fe = *(*int64)(unsafe.Add(b, uint32(a)+3136))
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = fe
	aq = Fn10129(m, a+2368, 628312, 10)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = 2
	*(*float64)(unsafe.Add(b, uint32(a)+3120)) = base.F64_convert_i32_s(aq)
	if aq == 0 {
		goto am
	}
	ff = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = ff
	fg = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = fg
	Fn10157(m, a+5312, a+2352, 481304, 6172800)
	b = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = aV
	aW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = aW
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = aW
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = aV
	Fn10157(m, a+3088, a+2336, 139696, 6172872)
	b = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	fh = *(*int64)(unsafe.Add(b, uint32(a)+3096))
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = fh
	fi = *(*int64)(unsafe.Add(b, uint32(a)+3088))
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = fi
	cF = Fn10129(m, a+2320, 628312, 10)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = 2
	*(*float64)(unsafe.Add(b, uint32(a)+3120)) = base.F64_convert_i32_s(cF)
am:
	O = *(*int64)(unsafe.Add(b, uint32(a)+3128))
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = O
	fj = *(*int64)(unsafe.Add(b, uint32(a)+3120))
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = fj
	if 1 < uint64(O+-1) {
		goto an
	}
	bU = *(*float64)(unsafe.Add(b, uint32(a)+3120))
	bV = float64(0)
	if base.F64_gt(bU, bV)|base.F64_lt(bU, bV) == 1 {
		goto G
	}
m:
	fK = *(*int64)(unsafe.Add(b, uint32(a)+3112))
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = fK
	fL = *(*int64)(unsafe.Add(b, uint32(a)+3104))
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = fL
	goto E
ai:
	if N == 0 {
		goto l
	}
	e9 = *(*int64)(unsafe.Add(b, uint32(a)+3192))
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = e9
	fa = *(*int64)(unsafe.Add(b, uint32(a)+3184))
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = fa
	cA = Fn10003(m, a+2416)
	b = m.M
	if cA != 0 {
		goto E
	}
	goto l
G:
	fm = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = fm
	fn = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = fn
	Fn10157(m, a+5312, a+2288, 481304, 6172944)
	b = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = aX
	aY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3088)) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = aX
	Fn10157(m, a+3072, a+2272, 3152, 6173016)
	b = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	fo = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = fo
	fp = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = fp
	Fn10157(m, a+3056, a+2256, 183536, 6173088)
	b = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	fq = *(*int64)(unsafe.Add(b, uint32(a)+3064))
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = fq
	fr = *(*int64)(unsafe.Add(b, uint32(a)+3056))
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = fr
	Fn10157(m, a+3040, a+2240, 111736, 6173160)
	b = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	fs = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = fs
	ft = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+3024)) = ft
	fu = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = fu
	fv = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = fv
	Fn10157(m, a+3008, a+2224, 481304, 6173232)
	b = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	fw = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = fw
	fx = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = fx
	Fn10157(m, a+2992, a+2208, 3152, 6173304)
	b = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	fy = *(*int64)(unsafe.Add(b, uint32(a)+3000))
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = fy
	fz = *(*int64)(unsafe.Add(b, uint32(a)+2992))
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = fz
	Fn10157(m, a+2976, a+2192, 183536, 6173376)
	b = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	fA = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = fA
	fB = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = fB
	Fn10157(m, a+2960, a+2176, 111736, 6173448)
	b = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	bW = *(*float64)(unsafe.Add(b, uint32(a)+3040))
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+2968))
	bX = *(*float64)(unsafe.Add(b, uint32(a)+2960))
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	if a0 != 1 {
		goto ao
	}
	q = base.B2i32(aZ == 1) & base.F64_eq(bW, bX)
g:
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = 2
	*(*float64)(unsafe.Add(b, uint32(a)+3104)) = base.F64_convert_i32_s(q)
	goto m
an:
	if O == 0 {
		goto m
	}
	fk = *(*int64)(unsafe.Add(b, uint32(a)+3128))
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = fk
	fl = *(*int64)(unsafe.Add(b, uint32(a)+3120))
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = fl
	cG = Fn10003(m, a+2304)
	b = m.M
	if cG == 0 {
		goto m
	}
	goto G
ao:
	ar = base.I32_wrap_i64(aZ)
	D = base.I32_wrap_i64(a0)
	if D&-129 != 67 {
		goto ap
	}
	if ar&-129 == 67 {
		fC = *(*int64)(unsafe.Add(b, uint32(a)+3048))
		*(*int64)(unsafe.Add(b, uint32(a)+2136)) = fC
		fD = *(*int64)(unsafe.Add(b, uint32(a)+3040))
		*(*int64)(unsafe.Add(b, uint32(a)+2128)) = fD
		fE = *(*int64)(unsafe.Add(b, uint32(a)+2960))
		*(*int64)(unsafe.Add(b, uint32(a)+2112)) = fE
		fF = *(*int64)(unsafe.Add(b, uint32(a)+2968))
		*(*int64)(unsafe.Add(b, uint32(a)+2120)) = fF
		cP = Fn10130(m, a+2128, a+2112)
		b = m.M
		q = cP
		goto g
	}
ap:
	if D != ar {
		q = 0
		goto g
	}
	if D == 4 {
		fG = *(*int64)(unsafe.Add(b, uint32(a)+3048))
		*(*int64)(unsafe.Add(b, uint32(a)+2168)) = fG
		fH = *(*int64)(unsafe.Add(b, uint32(a)+3040))
		*(*int64)(unsafe.Add(b, uint32(a)+2160)) = fH
		fI = *(*int64)(unsafe.Add(b, uint32(a)+2960))
		*(*int64)(unsafe.Add(b, uint32(a)+2144)) = fI
		fJ = *(*int64)(unsafe.Add(b, uint32(a)+2968))
		*(*int64)(unsafe.Add(b, uint32(a)+2152)) = fJ
		cQ = Fn10146(m, a+2160, a+2144)
		b = m.M
		q = base.B2i32(cQ == 0)
		goto g
	}
	q = base.B2i32(base.I32_trunc_sat_f64_u(bW) == base.I32_trunc_sat_f64_u(bX))
	goto g
F:
	cS = int32(*(*uint8)(unsafe.Add(b, _consts[3])))
	e = *(*int32)(unsafe.Add(b, _consts[4]))
	d = float64(0)
aq:
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+3232)) = d
	fO = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = fO
	fP = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = fP
	Fn10157(m, a+5312, a+2080, 430584, 6173520)
	b = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = a2
	fQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3216)) = fQ
	if base.I32_wrap_i64(a2) != 72 {
		goto ar
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = 1
	k1 = *(*float64)(unsafe.Add(b, uint32(a)+3216))
	cU = *(*int32)(unsafe.Add(b, uint32(e+base.I32_trunc_sat_f64_u(k1))))
	*(*float64)(unsafe.Add(b, uint32(a)+3200)) = base.F64_convert_i32_u(cU)
as:
	fT = *(*int64)(unsafe.Add(b, uint32(a)+3208))
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = fT
	fU = *(*int64)(unsafe.Add(b, uint32(a)+3200))
	*(*int64)(unsafe.Add(b, uint32(a)+3184)) = fU
	fV = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = fV
	fW = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = fW
	Fn10157(m, a+5312, a+2048, 430584, 6173592)
	b = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = a3
	fX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = fX
	if base.I32_wrap_i64(a3) != 72 {
		goto at
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = 1
	k2 = *(*float64)(unsafe.Add(b, uint32(a)+3168))
	cX = *(*int32)(unsafe.Add(b, uint32(e+base.I32_trunc_sat_f64_u(k2))))
	*(*float64)(unsafe.Add(b, uint32(a)+3152)) = base.F64_convert_i32_u(cX)
au:
	r = Fn10049(m, cS, 72)
	b = m.M
	v = e + r
	*(*int64)(unsafe.Add(b, uint32(v)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(v)+4)) = r + 16
	as = 0
	*(*int32)(unsafe.Add(b, uint32(v))) = as
	f2 = *(*int64)(unsafe.Add(b, uint32(a)+3208))
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = f2
	f3 = *(*int64)(unsafe.Add(b, uint32(a)+3200))
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = f3
	Fn10109(m, r, as, a+2016)
	b = m.M
	f4 = *(*int64)(unsafe.Add(b, uint32(a)+3160))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = f4
	f5 = *(*int64)(unsafe.Add(b, uint32(a)+3152))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = f5
	Fn10109(m, r, 1, a+2000)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(v))) = 2
	*(*float64)(unsafe.Add(b, uint32(a)+2880)) = base.F64_convert_i32_u(r)
	a4 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2888)) = a4
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = a4
	f6 = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = f6
	Fn8762(m, a+5312, a+1984)
	b = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	k3 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	if base.F64_lt(d, k3) == 0 {
		goto av
	}
	f7 = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = f7
	f8 = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = f8
	Fn10157(m, a+5312, a+1968, 430584, 6173664)
	b = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = a5
	f9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3136)) = f9
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+3120)) = d
	at = base.I32_wrap_i64(a5)
	if at != 72 {
		goto aw
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto H
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto H
	}
	g = base.I32_trunc_sat_f64_u(d)
ax:
	if 2147483646 < uint32(g) {
		goto I
	}
	if base.F64_ne(d, base.F64_convert_i32_u(g)) != 0 {
		goto I
	}
	k4 = *(*float64)(unsafe.Add(b, uint32(a)+3136))
	av = base.I32_trunc_sat_f64_u(k4)
	E = e + av
	c1 = *(*int32)(unsafe.Add(b, uint32(E)))
	if uint32(c1) <= uint32(g) {
		goto n
	}
	c2 = *(*int32)(unsafe.Add(b, uint32(E)+8))
	if uint32(c2) <= uint32(g) {
		goto n
	}
	c3 = *(*int32)(unsafe.Add(b, uint32(E)+4))
	k = *(*int64)(unsafe.Add(b, uint32(e+c3+g<<3)))
	if k == 0 {
		goto n
	}
	if 18444492273895866367 < uint64(k) {
		goto ay
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = k
o:
	bC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = bC
	jo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3088)) = jo
	if base.I32_wrap_i64(bC) != 0 {
		goto az
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2864)) = base.F64_convert_i32_u(av)
	bD = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = bD
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = bD
	jp = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = jp
	Fn9424(m, a+5312, a+1856, g)
	b = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	jq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = jq
	jr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3088)) = jr
az:
	js = *(*int64)(unsafe.Add(b, uint32(a)+3096))
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = js
	jt = *(*int64)(unsafe.Add(b, uint32(a)+3088))
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = jt
p:
	ju = *(*int64)(unsafe.Add(b, uint32(a)+3104))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = ju
	jv = *(*int64)(unsafe.Add(b, uint32(a)+3112))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = jv
	Fn10157(m, a+5312, a+1840, 111688, 6173736)
	b = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = bE
	bF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3088)) = bF
	*(*int64)(unsafe.Add(b, uint32(a)+3072)) = bF
	*(*int64)(unsafe.Add(b, uint32(a)+3080)) = bE
	jw = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = jw
	jx = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = jx
	Fn10157(m, a+5312, a+1824, 430584, 6173808)
	b = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	bG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = bG
	jy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = jy
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+3040)) = d
	aE = base.I32_wrap_i64(bG)
	if aE != 72 {
		goto aA
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto J
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto J
	}
	h = base.I32_trunc_sat_f64_u(d)
aB:
	if 2147483646 < uint32(h) {
		goto K
	}
	if base.F64_ne(d, base.F64_convert_i32_u(h)) != 0 {
		goto K
	}
	le = *(*float64)(unsafe.Add(b, uint32(a)+3056))
	aG = base.I32_trunc_sat_f64_u(le)
	G = e + aG
	d9 = *(*int32)(unsafe.Add(b, uint32(G)))
	if uint32(d9) <= uint32(h) {
		goto q
	}
	ea = *(*int32)(unsafe.Add(b, uint32(G)+8))
	if uint32(ea) <= uint32(h) {
		goto q
	}
	eb = *(*int32)(unsafe.Add(b, uint32(G)+4))
	l = *(*int64)(unsafe.Add(b, uint32(e+eb+h<<3)))
	if l == 0 {
		goto q
	}
	if 18444492273895866367 < uint64(l) {
		goto aC
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = l
r:
	bI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = bI
	jP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = jP
	if base.I32_wrap_i64(bI) != 0 {
		goto aD
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2848)) = base.F64_convert_i32_u(aG)
	bJ = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = bJ
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = bJ
	jQ = *(*int64)(unsafe.Add(b, uint32(a)+2848))
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = jQ
	Fn9424(m, a+5312, a+1712, h)
	b = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	jR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = jR
	jS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = jS
aD:
	jT = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = jT
	jU = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+3024)) = jU
s:
	jV = *(*int64)(unsafe.Add(b, uint32(a)+3024))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = jV
	jW = *(*int64)(unsafe.Add(b, uint32(a)+3032))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = jW
	Fn10157(m, a+5312, a+1696, 111688, 6173880)
	b = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = ab
	jX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = jX
	cf = *(*float64)(unsafe.Add(b, uint32(a)+3088))
	cg = *(*float64)(unsafe.Add(b, uint32(a)+3008))
	bK = *(*int64)(unsafe.Add(b, uint32(a)+3096))
	if bK != 1 {
		goto aE
	}
	ch = float64(2)
	if ab != 1 {
		f = ch
		goto b
	}
	if base.F64_eq(cf, cg) != 0 {
		goto h
	}
	f = ch
	goto b
aj:
	b0 = float64(1)
	if a1 == 0 {
		f = b0
		goto b
	}
	fM = *(*int64)(unsafe.Add(b, uint32(a)+3176))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = fM
	fN = *(*int64)(unsafe.Add(b, uint32(a)+3168))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = fN
	cR = Fn10003(m, a+2096)
	b = m.M
	if cR == 0 {
		f = b0
		goto b
	}
	goto F
aF:
	f = float64(2)
	goto b
ar:
	fR = *(*int64)(unsafe.Add(b, uint32(a)+3224))
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = fR
	fS = *(*int64)(unsafe.Add(b, uint32(a)+3216))
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = fS
	Fn9872(m, a+3200, a+2064)
	b = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	goto as
at:
	fY = *(*int64)(unsafe.Add(b, uint32(a)+3168))
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = fY
	fZ = *(*int64)(unsafe.Add(b, uint32(a)+3176))
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = fZ
	Fn9872(m, a+5312, a+2032)
	b = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	f0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = f0
	f1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3152)) = f1
	goto au
n:
	bB = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1]))) = bB
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = bB
	goto o
av:
	gt = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = gt
	gu = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = gu
	Fn10157(m, a+5312, a+1264, 430584, 6174240)
	b = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = a6
	gv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3232)) = gv
	if base.I32_wrap_i64(a6) != 72 {
		goto aG
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = 1
	k5 = *(*float64)(unsafe.Add(b, uint32(a)+3232))
	c8 = *(*int32)(unsafe.Add(b, uint32(e+base.I32_trunc_sat_f64_u(k5))))
	*(*float64)(unsafe.Add(b, uint32(a)+3216)) = base.F64_convert_i32_u(c8)
aH:
	gA = *(*int64)(unsafe.Add(b, uint32(a)+3224))
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = gA
	gB = *(*int64)(unsafe.Add(b, uint32(a)+3216))
	*(*int64)(unsafe.Add(b, uint32(a)+3200)) = gB
	gC = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = gC
	gD = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = gD
	Fn10157(m, a+5312, a+1232, 430584, 6174312)
	b = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = a7
	gE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3184)) = gE
	if base.I32_wrap_i64(a7) != 72 {
		goto aI
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = 1
	k6 = *(*float64)(unsafe.Add(b, uint32(a)+3184))
	db = *(*int32)(unsafe.Add(b, uint32(e+base.I32_trunc_sat_f64_u(k6))))
	*(*float64)(unsafe.Add(b, uint32(a)+3168)) = base.F64_convert_i32_u(db)
aJ:
	b1 = *(*float64)(unsafe.Add(b, uint32(a)+3216))
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+3176))
	b2 = *(*float64)(unsafe.Add(b, uint32(a)+3168))
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+3224))
	if a9 != 1 {
		goto aK
	}
	if a8 != 1 {
		goto c
	}
	if base.F64_ne(b1, b2) != 0 {
		goto c
	}
t:
	f = float64(0)
	goto b
aw:
	if at&-129 != 67 {
		goto aL
	}
	gg = *(*int64)(unsafe.Add(b, uint32(a)+3136))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = gg
	gh = *(*int64)(unsafe.Add(b, uint32(a)+3144))
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = gh
	gi = *(*int64)(unsafe.Add(b, uint32(a)+3120))
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = gi
	gj = *(*int64)(unsafe.Add(b, uint32(a)+3128))
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = gj
	Fn9060(m, a+5312, a+1920, a+1904)
	b = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	gk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = gk
	gl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = gl
	goto p
H:
	if base.F64_gt(d, float64(0)) != 0 {
		goto aM
	}
	au = 0
aN:
	g = au
	goto ax
aM:
	au = -1
	goto aN
I:
	ga = *(*int64)(unsafe.Add(b, uint32(a)+3136))
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = ga
	gb = *(*int64)(unsafe.Add(b, uint32(a)+3144))
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = gb
	gc = *(*int64)(unsafe.Add(b, uint32(a)+3120))
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = gc
	gd = *(*int64)(unsafe.Add(b, uint32(a)+3128))
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = gd
	Fn9878(m, a+5312, a+1888, a+1872)
	b = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	ge = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = ge
	gf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = gf
	goto p
ay:
	if k&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto o
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1]))) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto o
aL:
	gm = *(*int64)(unsafe.Add(b, uint32(a)+3136))
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = gm
	gn = *(*int64)(unsafe.Add(b, uint32(a)+3144))
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = gn
	gp = *(*int64)(unsafe.Add(b, uint32(a)+3120))
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = gp
	gq = *(*int64)(unsafe.Add(b, uint32(a)+3128))
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = gq
	Fn9878(m, a+5312, a+1952, a+1936)
	b = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	gr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = gr
	gs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = gs
	goto p
aG:
	gw = *(*int64)(unsafe.Add(b, uint32(a)+3232))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = gw
	gx = *(*int64)(unsafe.Add(b, uint32(a)+3240))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = gx
	Fn9872(m, a+5312, a+1248)
	b = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	gy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = gy
	gz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3216)) = gz
	goto aH
aI:
	gF = *(*int64)(unsafe.Add(b, uint32(a)+3184))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = gF
	gG = *(*int64)(unsafe.Add(b, uint32(a)+3192))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = gG
	Fn9872(m, a+5312, a+1216)
	b = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	gH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = gH
	gI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = gI
	goto aJ
c:
	gR = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = gR
	gS = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = gS
	Fn10157(m, a+5312, a+1136, 430584, 6174384)
	b = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = ba
	gT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3152)) = gT
	if base.I32_wrap_i64(ba) != 72 {
		goto aO
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = 1
	k7 = *(*float64)(unsafe.Add(b, uint32(a)+3152))
	dg = *(*int32)(unsafe.Add(b, uint32(e+base.I32_trunc_sat_f64_u(k7))))
	*(*float64)(unsafe.Add(b, uint32(a)+3136)) = base.F64_convert_i32_u(dg)
aP:
	gY = *(*int64)(unsafe.Add(b, uint32(a)+3144))
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = gY
	gZ = *(*int64)(unsafe.Add(b, uint32(a)+3136))
	*(*int64)(unsafe.Add(b, uint32(a)+3120)) = gZ
	g0 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = g0
	g1 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = g1
	Fn10157(m, a+5312, a+1104, 430584, 6174456)
	b = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = bb
	g2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = g2
	if base.I32_wrap_i64(bb) != 72 {
		goto aQ
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = 1
	k8 = *(*float64)(unsafe.Add(b, uint32(a)+3104))
	dj = *(*int32)(unsafe.Add(b, uint32(e+base.I32_trunc_sat_f64_u(k8))))
	*(*float64)(unsafe.Add(b, uint32(a)+3088)) = base.F64_convert_i32_u(dj)
aR:
	g7 = *(*int64)(unsafe.Add(b, uint32(a)+3144))
	if g7 != 1 {
		goto L
	}
	g8 = *(*int64)(unsafe.Add(b, uint32(a)+3096))
	if g8 != 1 {
		goto L
	}
	k9 = *(*float64)(unsafe.Add(b, uint32(a)+3136))
	la = *(*float64)(unsafe.Add(b, uint32(a)+3088))
	if base.F64_ge(k9, la) != 0 {
		goto M
	}
u:
	hX = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = hX
	hY = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = hY
	Fn10157(m, a+5312, a+688, 430584, 6174816)
	b = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = t
	bj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3232)) = bj
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+3216)) = bj
	if t == 0 {
		goto N
	}
	lc = *(*float64)(unsafe.Add(b, uint32(a)+3216))
	az = base.I32_trunc_sat_f64_u(lc)
	if t != 7 {
		goto aS
	}
	if az == 0 {
		goto N
	}
aS:
	dE = 0
	aA = *(*int32)(unsafe.Add(b, _consts[5]))
	dF = Fn10113(m, aA+8402, dE)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+3200)) = base.F64_convert_i32_u(dF)
	aB = base.I32_wrap_i64(t)
	if aB == 81 {
		goto aT
	}
	if aB != 72 {
		goto aU
	}
	dG = *(*int32)(unsafe.Add(b, uint32(e+az)+12))
	if dG == 0 {
		goto aV
	}
	bk = *(*int64)(unsafe.Add(b, uint32(a)+3240))
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = bk
	bl = *(*int64)(unsafe.Add(b, uint32(a)+3232))
	*(*int64)(unsafe.Add(b, uint32(a)+3152)) = bl
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = bl
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = bk
	Fn10157(m, a+5312, a+528, 266656, 6174960)
	b = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = T
	U = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3136)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+3120)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = T
	hZ = *(*int64)(unsafe.Add(b, uint32(a)+3232))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = hZ
	h0 = *(*int64)(unsafe.Add(b, uint32(a)+3240))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = h0
	h1 = *(*int64)(unsafe.Add(b, uint32(a)+3208))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = h1
	h2 = *(*int64)(unsafe.Add(b, uint32(a)+3200))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = h2
	Fn9870(m, a+5312, a+512, a+496, a+480)
	b = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	h3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = h3
	h4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = h4
aW:
	ib = *(*int64)(unsafe.Add(b, uint32(a)+3176))
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = ib
	ic = *(*int64)(unsafe.Add(b, uint32(a)+3168))
	*(*int64)(unsafe.Add(b, uint32(a)+3184)) = ic
O:
	br = *(*int64)(unsafe.Add(b, uint32(a)+3192))
	if 1 < uint64(br+-1) {
		goto aX
	}
	b9 = *(*float64)(unsafe.Add(b, uint32(a)+3184))
	ca = float64(0)
	if base.F64_gt(b9, ca)|base.F64_lt(b9, ca) != 1 {
		goto v
	}
w:
	f = float64(4)
	goto b
aK:
	aw = base.I32_wrap_i64(a8)
	F = base.I32_wrap_i64(a9)
	if F&-129 != 67 {
		goto aY
	}
	if aw&-129 == 67 {
		goto aZ
	}
aY:
	if F != aw {
		goto c
	}
	if F != 4 {
		goto a0
	}
	gJ = *(*int64)(unsafe.Add(b, uint32(a)+3224))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = gJ
	gK = *(*int64)(unsafe.Add(b, uint32(a)+3216))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = gK
	gL = *(*int64)(unsafe.Add(b, uint32(a)+3168))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = gL
	gM = *(*int64)(unsafe.Add(b, uint32(a)+3176))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = gM
	dd = Fn10146(m, a+1200, a+1184)
	b = m.M
	if dd == 0 {
		goto t
	}
	goto c
aZ:
	gN = *(*int64)(unsafe.Add(b, uint32(a)+3224))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = gN
	gO = *(*int64)(unsafe.Add(b, uint32(a)+3216))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = gO
	gP = *(*int64)(unsafe.Add(b, uint32(a)+3168))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = gP
	gQ = *(*int64)(unsafe.Add(b, uint32(a)+3176))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = gQ
	de = Fn10130(m, a+1168, a+1152)
	b = m.M
	if de != 0 {
		goto t
	}
	goto c
a0:
	if base.I32_trunc_sat_f64_u(b1) == base.I32_trunc_sat_f64_u(b2) {
		goto t
	}
	goto c
aO:
	gU = *(*int64)(unsafe.Add(b, uint32(a)+3152))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = gU
	gV = *(*int64)(unsafe.Add(b, uint32(a)+3160))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = gV
	Fn9872(m, a+5312, a+1120)
	b = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	gW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = gW
	gX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3136)) = gX
	goto aP
aQ:
	g3 = *(*int64)(unsafe.Add(b, uint32(a)+3104))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = g3
	g4 = *(*int64)(unsafe.Add(b, uint32(a)+3112))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = g4
	Fn9872(m, a+5312, a+1088)
	b = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	g5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = g5
	g6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3088)) = g6
	goto aR
M:
	hd = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = hd
	he = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = he
	Fn10157(m, a+5312, a+1040, 430584, 6174528)
	b = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+3080)) = s
	bc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3072)) = bc
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = bc
	if s == 0 {
		goto P
	}
	lb = *(*float64)(unsafe.Add(b, uint32(a)+3056))
	ax = base.I32_trunc_sat_f64_u(lb)
	if s != 7 {
		goto a1
	}
	if ax == 0 {
		goto P
	}
a1:
	do = 0
	dp = *(*int32)(unsafe.Add(b, _consts[5]))
	dq = Fn10113(m, dp+8401, do)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+3040)) = base.F64_convert_i32_u(dq)
	ay = base.I32_wrap_i64(s)
	if ay == 81 {
		goto a2
	}
	if ay != 72 {
		goto a3
	}
	dr = *(*int32)(unsafe.Add(b, uint32(e+ax)+12))
	if dr == 0 {
		goto a4
	}
	bd = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = bd
	be = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+2992)) = be
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = be
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = bd
	Fn10157(m, a+5312, a+880, 266656, 6174672)
	b = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = P
	hf = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = hf
	hg = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = hg
	hh = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = hh
	hi = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = hi
	Fn9870(m, a+5312, a+864, a+848, a+832)
	b = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	hj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = hj
	hk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = hk
a5:
	hr = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = hr
	hs = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+3024)) = hs
Q:
	bi = *(*int64)(unsafe.Add(b, uint32(a)+3032))
	if 1 < uint64(bi+-1) {
		goto a6
	}
	ai = float64(0)
	b5 = *(*float64)(unsafe.Add(b, uint32(a)+3024))
	if base.F64_gt(b5, ai)|base.F64_lt(b5, ai) == 1 {
		goto u
	}
	f = ai
	goto b
L:
	g9 = *(*int64)(unsafe.Add(b, uint32(a)+3144))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = g9
	ha = *(*int64)(unsafe.Add(b, uint32(a)+3136))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = ha
	hb = *(*int64)(unsafe.Add(b, uint32(a)+3088))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = hb
	hc = *(*int64)(unsafe.Add(b, uint32(a)+3096))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = hc
	dl = Fn10149(m, a+1072, a+1056)
	b = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	if 1 < uint32(dl) {
		goto u
	}
	goto M
R:
	hT = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = hT
	hU = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+3024)) = hU
	goto Q
x:
	x = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = x
	hN = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = hN
	hO = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = hO
	hP = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = hP
	hQ = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = hQ
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = x
	Fn9629(m, a+5312, a+928, a+912, a+896)
	b = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	hR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = hR
	hS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = hS
	goto R
P:
	Fn10017(m, 42, 97192)
	b = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	hD = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = hD
	hE = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = hE
	Fn10157(m, a+2896, a+768, 266656, 6328176)
	b = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	hF = *(*int64)(unsafe.Add(b, uint32(a)+2896))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = hF
	hG = *(*int64)(unsafe.Add(b, uint32(a)+2904))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = hG
	hH = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = hH
	hI = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = hI
	hJ = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = hJ
	hK = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = hK
	Fn9870(m, a+5312, a+752, a+736, a+720)
	b = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	hL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = hL
	hM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3024)) = hM
	goto Q
a2:
	ht = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = ht
	hu = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = hu
	Fn8778(m, a+2784, a+1024)
	b = m.M
	bf = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	if 1 < uint64(bf+-1) {
		goto a7
	}
	b3 = *(*float64)(unsafe.Add(b, uint32(a)+2784))
	b4 = float64(0)
	if base.F64_gt(b3, b4)|base.F64_lt(b3, b4) == 1 {
		goto S
	}
	goto x
a4:
	w = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = w
	hl = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = hl
	hm = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = hm
	hn = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = hn
	ho = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = ho
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = w
	Fn9195(m, a+5312, a+816, a+800, a+784)
	b = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	hp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = hp
	hq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = hq
	goto a5
S:
	bg = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = bg
	bh = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+2992)) = bh
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = bh
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = bg
	Fn10157(m, a+5312, a+992, 266656, 6174744)
	b = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = R
	hx = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = hx
	hy = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = hy
	hz = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = hz
	hA = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = hA
	Fn9870(m, a+5312, a+976, a+960, a+944)
	b = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	hB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = hB
	hC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = hC
	goto R
a7:
	if bf == 0 {
		goto x
	}
	hv = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = hv
	hw = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = hw
	dv = Fn10003(m, a+1008)
	b = m.M
	if dv == 0 {
		goto x
	}
	goto S
a6:
	b6 = float64(0)
	if bi == 0 {
		f = b6
		goto b
	}
	hV = *(*int64)(unsafe.Add(b, uint32(a)+3032))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = hV
	hW = *(*int64)(unsafe.Add(b, uint32(a)+3024))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = hW
	dC = Fn10003(m, a+704)
	b = m.M
	if dC == 0 {
		f = b6
		goto b
	}
	goto u
T:
	iC = *(*int64)(unsafe.Add(b, uint32(a)+3176))
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = iC
	iD = *(*int64)(unsafe.Add(b, uint32(a)+3168))
	*(*int64)(unsafe.Add(b, uint32(a)+3184)) = iD
	goto O
y:
	z = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = z
	iw = *(*int64)(unsafe.Add(b, uint32(a)+3232))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = iw
	ix = *(*int64)(unsafe.Add(b, uint32(a)+3240))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = ix
	iy = *(*int64)(unsafe.Add(b, uint32(a)+3200))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = iy
	iz = *(*int64)(unsafe.Add(b, uint32(a)+3208))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = iz
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = z
	Fn9629(m, a+5312, a+576, a+560, a+544)
	b = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	iA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = iA
	iB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = iB
	goto T
N:
	Fn10017(m, 42, 97192)
	b = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	io = *(*int64)(unsafe.Add(b, uint32(a)+3232))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = io
	ip = *(*int64)(unsafe.Add(b, uint32(a)+3240))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = ip
	Fn10157(m, a+5312, a+416, 266656, 6328248)
	b = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = bp
	bq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+2896)) = bq
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = bq
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = bp
	iq = *(*int64)(unsafe.Add(b, uint32(a)+3232))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = iq
	ir = *(*int64)(unsafe.Add(b, uint32(a)+3240))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = ir
	is = *(*int64)(unsafe.Add(b, uint32(a)+3200))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = is
	it = *(*int64)(unsafe.Add(b, uint32(a)+3208))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = it
	Fn9870(m, a+5312, a+400, a+384, a+368)
	b = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	iu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = iu
	iv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3184)) = iv
	goto O
aT:
	id = *(*int64)(unsafe.Add(b, uint32(a)+3240))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = id
	ie = *(*int64)(unsafe.Add(b, uint32(a)+3232))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = ie
	Fn8778(m, a+2736, a+672)
	b = m.M
	bm = *(*int64)(unsafe.Add(b, uint32(a)+2744))
	if 1 < uint64(bm+-1) {
		goto a8
	}
	b7 = *(*float64)(unsafe.Add(b, uint32(a)+2736))
	b8 = float64(0)
	if base.F64_gt(b7, b8)|base.F64_lt(b7, b8) == 1 {
		goto U
	}
	goto y
aV:
	y = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = y
	h5 = *(*int64)(unsafe.Add(b, uint32(a)+3232))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = h5
	h6 = *(*int64)(unsafe.Add(b, uint32(a)+3240))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = h6
	h7 = *(*int64)(unsafe.Add(b, uint32(a)+3200))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = h7
	h8 = *(*int64)(unsafe.Add(b, uint32(a)+3208))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = h8
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = y
	Fn9195(m, a+5312, a+464, a+448, a+432)
	b = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	h9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = h9
	ia = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = ia
	goto aW
U:
	bn = *(*int64)(unsafe.Add(b, uint32(a)+3240))
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = bn
	bo = *(*int64)(unsafe.Add(b, uint32(a)+3232))
	*(*int64)(unsafe.Add(b, uint32(a)+3152)) = bo
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = bo
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = bn
	Fn10157(m, a+5312, a+640, 266656, 6175032)
	b = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = V
	W = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3136)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+3120)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = V
	ii = *(*int64)(unsafe.Add(b, uint32(a)+3232))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = ii
	ij = *(*int64)(unsafe.Add(b, uint32(a)+3240))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = ij
	ik = *(*int64)(unsafe.Add(b, uint32(a)+3208))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = ik
	il = *(*int64)(unsafe.Add(b, uint32(a)+3200))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = il
	Fn9870(m, a+5312, a+624, a+608, a+592)
	b = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	im = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = im
	in = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = in
	goto T
a8:
	if bm == 0 {
		goto y
	}
	ig = *(*int64)(unsafe.Add(b, uint32(a)+2744))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = ig
	ih = *(*int64)(unsafe.Add(b, uint32(a)+2736))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = ih
	dK = Fn10003(m, a+656)
	b = m.M
	if dK == 0 {
		goto y
	}
	goto U
v:
	iG = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = iG
	iH = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = iH
	Fn10157(m, a+5312, a+336, 430584, 6175104)
	b = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = u
	bs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = bs
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+3152)) = bs
	if u == 0 {
		goto V
	}
	ld = *(*float64)(unsafe.Add(b, uint32(a)+3152))
	aC = base.I32_trunc_sat_f64_u(ld)
	if u != 7 {
		goto a9
	}
	if aC == 0 {
		goto V
	}
a9:
	dT = Fn10113(m, aA+8403, 0)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+3136)) = base.F64_convert_i32_u(dT)
	aD = base.I32_wrap_i64(u)
	if aD == 81 {
		goto ba
	}
	if aD != 72 {
		goto bb
	}
	dU = *(*int32)(unsafe.Add(b, uint32(e+aC)+12))
	if dU == 0 {
		goto bc
	}
	bt = *(*int64)(unsafe.Add(b, uint32(a)+3176))
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = bt
	bu = *(*int64)(unsafe.Add(b, uint32(a)+3168))
	*(*int64)(unsafe.Add(b, uint32(a)+3088)) = bu
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = bu
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = bt
	Fn10157(m, a+5312, a+176, 266656, 6175248)
	b = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+3080)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3072)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = X
	iI = *(*int64)(unsafe.Add(b, uint32(a)+3168))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = iI
	iJ = *(*int64)(unsafe.Add(b, uint32(a)+3176))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = iJ
	iK = *(*int64)(unsafe.Add(b, uint32(a)+3144))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = iK
	iL = *(*int64)(unsafe.Add(b, uint32(a)+3136))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = iL
	Fn9870(m, a+5312, a+160, a+144, a+128)
	b = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	iM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = iM
	iN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = iN
bd:
	iU = *(*int64)(unsafe.Add(b, uint32(a)+3112))
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = iU
	iV = *(*int64)(unsafe.Add(b, uint32(a)+3104))
	*(*int64)(unsafe.Add(b, uint32(a)+3120)) = iV
W:
	bA = *(*int64)(unsafe.Add(b, uint32(a)+3128))
	if 1 < uint64(bA+-1) {
		goto be
	}
	cd = *(*float64)(unsafe.Add(b, uint32(a)+3120))
	ce = float64(0)
	if base.F64_gt(cd, ce)|base.F64_lt(cd, ce) == 1 {
		goto w
	}
X:
	f = float64(3)
	goto b
aX:
	if br == 0 {
		goto v
	}
	iE = *(*int64)(unsafe.Add(b, uint32(a)+3192))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = iE
	iF = *(*int64)(unsafe.Add(b, uint32(a)+3184))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = iF
	dR = Fn10003(m, a+352)
	b = m.M
	if dR != 0 {
		goto w
	}
	goto v
Y:
	jk = *(*int64)(unsafe.Add(b, uint32(a)+3112))
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = jk
	jl = *(*int64)(unsafe.Add(b, uint32(a)+3104))
	*(*int64)(unsafe.Add(b, uint32(a)+3120)) = jl
	goto W
z:
	B = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = B
	je = *(*int64)(unsafe.Add(b, uint32(a)+3168))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = je
	jf = *(*int64)(unsafe.Add(b, uint32(a)+3176))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = jf
	jg = *(*int64)(unsafe.Add(b, uint32(a)+3136))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = jg
	jh = *(*int64)(unsafe.Add(b, uint32(a)+3144))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = jh
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = B
	Fn9629(m, a+5312, a+224, a+208, a+192)
	b = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	ji = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = ji
	jj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = jj
	goto Y
V:
	Fn10017(m, 42, 97192)
	b = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	i6 = *(*int64)(unsafe.Add(b, uint32(a)+3168))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = i6
	i7 = *(*int64)(unsafe.Add(b, uint32(a)+3176))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = i7
	Fn10157(m, a+5312, a+64, 266656, 6328320)
	b = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = by
	bz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+2896)) = bz
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = bz
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = by
	i8 = *(*int64)(unsafe.Add(b, uint32(a)+3168))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = i8
	i9 = *(*int64)(unsafe.Add(b, uint32(a)+3176))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = i9
	ja = *(*int64)(unsafe.Add(b, uint32(a)+3136))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = ja
	jb = *(*int64)(unsafe.Add(b, uint32(a)+3144))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = jb
	Fn9870(m, a+5312, a+48, a+32, a+16)
	b = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	jc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = jc
	jd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3120)) = jd
	goto W
ba:
	iW = *(*int64)(unsafe.Add(b, uint32(a)+3176))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = iW
	iX = *(*int64)(unsafe.Add(b, uint32(a)+3168))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = iX
	Fn8778(m, a+2688, a+320)
	b = m.M
	bv = *(*int64)(unsafe.Add(b, uint32(a)+2696))
	if 1 < uint64(bv+-1) {
		goto bf
	}
	cb = *(*float64)(unsafe.Add(b, uint32(a)+2688))
	cc = float64(0)
	if base.F64_gt(cb, cc)|base.F64_lt(cb, cc) == 1 {
		goto Z
	}
	goto z
bc:
	A = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = A
	iO = *(*int64)(unsafe.Add(b, uint32(a)+3168))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = iO
	iP = *(*int64)(unsafe.Add(b, uint32(a)+3176))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = iP
	iQ = *(*int64)(unsafe.Add(b, uint32(a)+3136))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = iQ
	iR = *(*int64)(unsafe.Add(b, uint32(a)+3144))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = iR
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = A
	Fn9195(m, a+5312, a+112, a+96, a+80)
	b = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	iS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = iS
	iT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = iT
	goto bd
Z:
	bw = *(*int64)(unsafe.Add(b, uint32(a)+3176))
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = bw
	bx = *(*int64)(unsafe.Add(b, uint32(a)+3168))
	*(*int64)(unsafe.Add(b, uint32(a)+3088)) = bx
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = bx
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = bw
	Fn10157(m, a+5312, a+288, 266656, 6175320)
	b = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+3080)) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3072)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = Z
	i0 = *(*int64)(unsafe.Add(b, uint32(a)+3168))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = i0
	i1 = *(*int64)(unsafe.Add(b, uint32(a)+3176))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = i1
	i2 = *(*int64)(unsafe.Add(b, uint32(a)+3144))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = i2
	i3 = *(*int64)(unsafe.Add(b, uint32(a)+3136))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = i3
	Fn9870(m, a+5312, a+272, a+256, a+240)
	b = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	i4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = i4
	i5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = i5
	goto Y
bf:
	if bv == 0 {
		goto z
	}
	iY = *(*int64)(unsafe.Add(b, uint32(a)+2696))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = iY
	iZ = *(*int64)(unsafe.Add(b, uint32(a)+2688))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = iZ
	dY = Fn10003(m, a+304)
	b = m.M
	if dY == 0 {
		goto z
	}
	goto Z
be:
	if bA == 0 {
		goto X
	}
	jm = *(*int64)(unsafe.Add(b, uint32(a)+3128))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = jm
	jn = *(*int64)(unsafe.Add(b, uint32(a)+3120))
	*(*int64)(unsafe.Add(b, uint32(a))) = jn
	d5 = Fn10003(m, a)
	b = m.M
	if d5 != 0 {
		goto w
	}
	goto X
q:
	bH = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1]))) = bH
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = bH
	goto r
aA:
	if aE&-129 != 67 {
		goto bg
	}
	jD = *(*int64)(unsafe.Add(b, uint32(a)+3056))
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = jD
	jE = *(*int64)(unsafe.Add(b, uint32(a)+3064))
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = jE
	jF = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = jF
	jG = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = jG
	Fn9060(m, a+5312, a+1776, a+1760)
	b = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	jH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = jH
	jI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3024)) = jI
	goto s
J:
	if base.F64_gt(d, float64(0)) != 0 {
		goto bh
	}
	aF = 0
bi:
	h = aF
	goto aB
bh:
	aF = -1
	goto bi
K:
	jz = *(*int64)(unsafe.Add(b, uint32(a)+3064))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = jz
	jA = *(*int64)(unsafe.Add(b, uint32(a)+3056))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = jA
	jB = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = jB
	jC = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = jC
	Fn9878(m, a+3024, a+1744, a+1728)
	b = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	goto s
aC:
	if l&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto r
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1]))) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto r
bg:
	jJ = *(*int64)(unsafe.Add(b, uint32(a)+3056))
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = jJ
	jK = *(*int64)(unsafe.Add(b, uint32(a)+3064))
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = jK
	jL = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = jL
	jM = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = jM
	Fn9878(m, a+5312, a+1808, a+1792)
	b = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	jN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = jN
	jO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+3024)) = jO
	goto s
d:
	goto aF
h:
	j6 = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = j6
	j7 = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = j7
	Fn10157(m, a+5312, a+1616, 430584, 6173952)
	b = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	bL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = bL
	j8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+2992)) = j8
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2976)) = d
	aI = base.I32_wrap_i64(bL)
	if aI != 72 {
		goto bj
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto aa
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto aa
	}
	i = base.I32_trunc_sat_f64_u(d)
bk:
	if 2147483646 < uint32(i) {
		goto ab
	}
	if base.F64_ne(d, base.F64_convert_i32_u(i)) != 0 {
		goto ab
	}
	lf = *(*float64)(unsafe.Add(b, uint32(a)+2992))
	aK = base.I32_trunc_sat_f64_u(lf)
	I = e + aK
	ek = *(*int32)(unsafe.Add(b, uint32(I)))
	if uint32(ek) <= uint32(i) {
		goto i
	}
	el = *(*int32)(unsafe.Add(b, uint32(I)+8))
	if uint32(el) <= uint32(i) {
		goto i
	}
	em = *(*int32)(unsafe.Add(b, uint32(I)+4))
	n = *(*int64)(unsafe.Add(b, uint32(e+em+i<<3)))
	if n == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(n) {
		goto bl
	}
	ad = 1
	ak = base.F64_reinterpret_i64(n)
ac:
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = ad
	*(*float64)(unsafe.Add(b, uint32(a)+2960)) = ak
A:
	ku = *(*int64)(unsafe.Add(b, uint32(a)+2960))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = ku
	kv = *(*int64)(unsafe.Add(b, uint32(a)+2968))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = kv
	Fn10157(m, a+5312, a+1488, 128088, 6174024)
	b = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	al = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	kw = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = kw
	kx = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = kx
	Fn10157(m, a+2944, a+1472, 430584, 6174096)
	b = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2928)) = d
	aL = *(*int32)(unsafe.Add(b, uint32(a)+2952))
	if aL != 72 {
		goto bm
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto ad
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto ad
	}
	j = base.I32_trunc_sat_f64_u(d)
bn:
	if 2147483646 < uint32(j) {
		goto ae
	}
	if base.F64_ne(d, base.F64_convert_i32_u(j)) != 0 {
		goto ae
	}
	li = *(*float64)(unsafe.Add(b, uint32(a)+2944))
	aN = base.I32_trunc_sat_f64_u(li)
	J = e + aN
	et = *(*int32)(unsafe.Add(b, uint32(J)))
	if uint32(et) <= uint32(j) {
		goto j
	}
	eu = *(*int32)(unsafe.Add(b, uint32(J)+8))
	if uint32(eu) <= uint32(j) {
		goto j
	}
	ev = *(*int32)(unsafe.Add(b, uint32(J)+4))
	o = *(*int64)(unsafe.Add(b, uint32(e+ev+j<<3)))
	if o == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(o) {
		goto bo
	}
	ag = 1
	am = base.F64_reinterpret_i64(o)
af:
	*(*int64)(unsafe.Add(b, uint32(a)+2920)) = ag
	*(*float64)(unsafe.Add(b, uint32(a)+2912)) = am
B:
	kR = *(*int64)(unsafe.Add(b, uint32(a)+2912))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = kR
	kS = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = kS
	Fn10157(m, a+5312, a+1344, 128088, 6174168)
	b = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	an = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	ah = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[6]))) = al
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1]))) = ah
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = an
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7]))) = ae
	if ae != 1 {
		goto bp
	}
	ck = float64(2)
	if ah != 1 {
		f = ck
		goto b
	}
	if base.F64_eq(al, an) != 0 {
		goto e
	}
	f = ck
	goto b
aE:
	aH = base.I32_wrap_i64(ab)
	H = base.I32_wrap_i64(bK)
	if H&-129 != 67 {
		goto bq
	}
	if aH&-129 == 67 {
		goto br
	}
bq:
	aj = float64(2)
	if H != aH {
		f = aj
		goto b
	}
	if H != 4 {
		goto bs
	}
	jY = *(*int64)(unsafe.Add(b, uint32(a)+3096))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = jY
	jZ = *(*int64)(unsafe.Add(b, uint32(a)+3088))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = jZ
	j0 = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = j0
	j1 = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = j1
	eh = Fn10146(m, a+1680, a+1664)
	b = m.M
	if eh == 0 {
		goto h
	}
	f = aj
	goto b
bs:
	if base.I32_trunc_sat_f64_u(cf) != base.I32_trunc_sat_f64_u(cg) {
		f = aj
		goto b
	}
	goto h
br:
	j2 = *(*int64)(unsafe.Add(b, uint32(a)+3096))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = j2
	j3 = *(*int64)(unsafe.Add(b, uint32(a)+3088))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = j3
	j4 = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = j4
	j5 = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = j5
	ei = Fn10130(m, a+1648, a+1632)
	b = m.M
	if ei != 0 {
		goto h
	}
	goto d
bj:
	if aI&-129 != 67 {
		goto bt
	}
	ki = *(*int64)(unsafe.Add(b, uint32(a)+2992))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = ki
	kj = *(*int64)(unsafe.Add(b, uint32(a)+3000))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = kj
	kk = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = kk
	kl = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = kl
	Fn9060(m, a+5312, a+1568, a+1552)
	b = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	km = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = km
	kn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = kn
	goto A
aa:
	if base.F64_gt(d, float64(0)) != 0 {
		goto bu
	}
	aJ = 0
bv:
	i = aJ
	goto bk
bu:
	aJ = -1
	goto bv
ab:
	kc = *(*int64)(unsafe.Add(b, uint32(a)+2992))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = kc
	kd = *(*int64)(unsafe.Add(b, uint32(a)+3000))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = kd
	ke = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = ke
	kf = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = kf
	Fn9878(m, a+5312, a+1536, a+1520)
	b = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	kg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = kg
	kh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = kh
	goto A
i:
	*(*float64)(unsafe.Add(b, uint32(a)+2832)) = base.F64_convert_i32_u(aK)
	bM = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = bM
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = bM
	ka = *(*int64)(unsafe.Add(b, uint32(a)+2832))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = ka
	Fn9424(m, a+5312, a+1504, i)
	b = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	kb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	lh = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	ad = kb
	ak = lh
	goto ac
bl:
	if n&4398046511104 == 0 {
		goto bw
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1]))) = 4
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
	j9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	lg = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	ac = j9
	ci = lg
bx:
	if base.I32_wrap_i64(ac) != 0 {
		ad = ac
		ak = ci
		goto ac
	}
	goto i
bw:
	ac = int64(uint64(n)>>43) & 255
	ci = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto bx
bt:
	ko = *(*int64)(unsafe.Add(b, uint32(a)+2992))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = ko
	kp = *(*int64)(unsafe.Add(b, uint32(a)+3000))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = kp
	kq = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = kq
	kr = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = kr
	Fn9878(m, a+5312, a+1600, a+1584)
	b = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	ks = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = ks
	kt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = kt
	goto A
bm:
	if aL&-129 != 67 {
		goto by
	}
	kF = *(*int64)(unsafe.Add(b, uint32(a)+2944))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = kF
	kG = *(*int64)(unsafe.Add(b, uint32(a)+2952))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = kG
	kH = *(*int64)(unsafe.Add(b, uint32(a)+2928))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = kH
	kI = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = kI
	Fn9060(m, a+5312, a+1424, a+1408)
	b = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	kJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+2920)) = kJ
	kK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+2912)) = kK
	goto B
ad:
	if base.F64_gt(d, float64(0)) != 0 {
		goto bz
	}
	aM = 0
bA:
	j = aM
	goto bn
bz:
	aM = -1
	goto bA
ae:
	kB = *(*int64)(unsafe.Add(b, uint32(a)+2952))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = kB
	kC = *(*int64)(unsafe.Add(b, uint32(a)+2944))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = kC
	kD = *(*int64)(unsafe.Add(b, uint32(a)+2928))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = kD
	kE = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = kE
	Fn9878(m, a+2912, a+1392, a+1376)
	b = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	goto B
j:
	*(*float64)(unsafe.Add(b, uint32(a)+2816)) = base.F64_convert_i32_u(aN)
	bN = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = bN
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = bN
	kz = *(*int64)(unsafe.Add(b, uint32(a)+2816))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = kz
	Fn9424(m, a+5312, a+1360, j)
	b = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	kA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	lk = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	ag = kA
	am = lk
	goto af
bo:
	if o&4398046511104 == 0 {
		goto bB
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1]))) = 4
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[2]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
	ky = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	lj = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	af = ky
	cj = lj
bC:
	if base.I32_wrap_i64(af) != 0 {
		ag = af
		am = cj
		goto af
	}
	goto j
bB:
	af = int64(uint64(o)>>43) & 255
	cj = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto bC
by:
	kL = *(*int64)(unsafe.Add(b, uint32(a)+2944))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = kL
	kM = *(*int64)(unsafe.Add(b, uint32(a)+2952))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = kM
	kN = *(*int64)(unsafe.Add(b, uint32(a)+2928))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = kN
	kO = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = kO
	Fn9878(m, a+5312, a+1456, a+1440)
	b = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	kP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+2920)) = kP
	kQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+2912)) = kQ
	goto B
e:
	d = base.F64_add(d, float64(1))
	goto aq
bp:
	aO = base.I32_wrap_i64(ah)
	K = base.I32_wrap_i64(ae)
	if K&-129 != 67 {
		goto bD
	}
	if aO&-129 == 67 {
		goto bE
	}
bD:
	if K != aO {
		goto d
	}
	if K != 4 {
		goto bF
	}
	kT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = kT
	kU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = kU
	kV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = kV
	kW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = kW
	eB = Fn10146(m, a+1328, a+1312)
	b = m.M
	if eB != 0 {
		goto d
	}
	goto e
bE:
	kX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = kX
	kY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = kY
	kZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = kZ
	k0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = k0
	eC = Fn10130(m, a+1296, a+1280)
	b = m.M
	if eC == 0 {
		goto d
	}
	goto e
bF:
	if base.I32_trunc_sat_f64_u(al) != base.I32_trunc_sat_f64_u(an) {
		goto d
	}
	goto e
	goto e
}
func Fn3596(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ei, b, ej, ek, aA, e, h, el, i, W, em, aB, aC, aD, en, eo int32
	var ep, d, aE, j, eq, k, X, er, aF, aG, aH, es, aI, l, et, n int32
	var Y, eu, aJ, aK, aL, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF int32
	var eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, Z, g, aM, eS int32
	var eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8 int32
	var e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, fo int32
	var fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD, fE int32
	var fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO, aN, aO, aP, fP, fQ, fR int32
	var fS, fT, fU, fV, fW, fX, fY, fZ, f0, o, p, aQ, f1, f2, f3, f4 int32
	var f5, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf, gg, q, r, s, t int32
	var u, v, w, x, y, gh, gi, gj, gk, gl, gm int32
	var c, gn, gp, gq, gr, aR, aS, aT, gs, gt, gu, gv, gw, gx, gy, gz int64
	var gA, aU, aV, gB, gC, gD, gE, aW, aX, z, gF, gG, gH, gI, aY, gJ int64
	var gK, aZ, gL, gM, gN, gO, a0, gP, gQ, a1, A, a2, a3, a4, a5, gR int64
	var gS, a6, a7, a8, a9, gT, gU, gV, gW, gX, gY, gZ, g0, g1, g2, g3 int64
	var g4, ba, g5, g6, bb, bc, g7, g8, bd, g9, ha, be, bf, hb, hc, bg int64
	var hd, he, bh, bi, hf, hg, bj, bk, hh, hi, bl, B, bm, hj, bn, bo int64
	var hk, hl, hm, hn, bp, bq, C, ho, hp, br, D, hq, hr, hs, ht, hu int64
	var hv, hw, hx, bs, bt, E, hy, hz, hA, hB, hC, hD, hE, hF, hG, bu int64
	var hH, hI, hJ, hK, hL, bv, hM, hN, aa, ab, ac, ad, hO, hP, hQ, hR int64
	var bw, hS, hT, hU, hV, bx, by, bz, bA, hW, hX, hY, hZ, ae, af, ag int64
	var ah, h0, h1, h2, h3, bB, h4, h5, bC, bD, bE, bF, h6, h7, h8, h9 int64
	var bG, ia, ib, ic, id, ie, ig, ai, aj, bH, ih, ii, ij, ik, il, im int64
	var in, bI, io, ip, iq, ir, bJ, is, it, iu, iv, iw, ix, iy, bK, iz int64
	var iA, iB, iC, iD, iE, bL, bM, iF, iG, bN, bO, iH, iI, iJ, iK, bP int64
	var bQ, bR, bS, iL, iM, iN, iO, bT, bU, bV, bW, iP, iQ, bX, bY, iR int64
	var iS, iT, iU, bZ, iV, iW, b0, b1, b2, b3, iX, iY, iZ, i0, i1, i2 int64
	var i3, i4, b4, i5, i6, b5, b6, b7, b8, i7, i8, b9, ca, i9, ja, jb int64
	var jc, jd, je, jf, jg, jh, ji, jj, jk, jl, jm, jn, jo, cb, cc, jp int64
	var jq, cd, ce, jr, js, cf, cg, ch, ci, jt, ju, jv, jw, jx, jy, jz int64
	var cj, ck, F, jA, jB, cl, jC, jD, cm, cn, jE, jF, co, cp, cq, cr int64
	var jG, jH, cs, ct, jI, jJ, jK, jL, jM, jN, cu, cv, jO, cw, jP, jQ int64
	var jR, jS, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, jT, jU, jV, jW int64
	var jX, jY, jZ, j0, j1, j2, cH, cI, ak, al, cJ, cK, j3, j4, j5, j6 int64
	var j7, j8, cL, j9, ka, kb, kc, kd, am, ke, cM, cN, kf, kg, kh, ki int64
	var kj, kk, kl, km, cO, kn, cP, cQ, an, ao, cR, cS, cT, cU, ko, kp int64
	var cV, kq, G, H, cW, kr, ks, kt, I, cX, ku, kv, kw, J, cY, kx int64
	var ky, kz, kA, kB, kC, K, kD, kE, kF, kG, cZ, kH, kI, c0, c1, c2 int64
	var c3, kJ, ap, kK, kL, c4, c5, c6, c7, kM, aq, kN, kO, c8, c9, da int64
	var db, kP, ar, kQ, kR, dc, dd, de, df, kS, as, kT, kU, dg, dh, di int64
	var dj, kV, at, kW, kX, dk, dl, dm, dn, kY, au, kZ, k0, do, dp, dq int64
	var dr, k1, av, k2, k3, ds, dt, du, dv, k4, aw, k5, k6, dw, dx, dy int64
	var dz, k7, ax, k8, k9, la, lb, lc, ld, le, lf, lg, lh, ay, az, li int64
	var lj, lk, ll, dA, dB, dC, dD, dE, dF, lm, ln, lo, lp, lq, lr, ls int64
	var lt, lu, lv int64
	var lw, lx, dG, dH, f, ly, lz, lA, lB, lC, lD, lE, dI, dJ, dK, dL float64
	var dM, dN, dO, dP, dQ, dR, lF, lG, lH, lI, lJ, lK, dS, dT, dU, dV float64
	var dW, dX, lL, dY, dZ, d0, d1, d2, d3, d4, d5, lM, d6, d7, d8, lN float64
	var L, lO, lP, lQ, lR, lS, lT, N, lU, d9, O, lV, ea, P, lW, eb float64
	var Q, lX, ec, R, lY, ed, S, lZ, ee, T, l5, ef, U, l6, eg, V float64
	var l7, eh float64
	ei = m.G0
	b = ei - 6416
	m.G0 = b
	if 33030144 <= uint32(b+4352) {
		goto p
	}
	ej = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ej-(b+4352)) < 131073 {
		goto p
	}
	Fn8678(m, b+4352)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
p:
	c = 0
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
	aA = 0
	e = *(*int32)(unsafe.Add(a, _consts[4]))
	lw = *(*float64)(unsafe.Add(a, uint32(l3)))
	gn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if gn == 7 {
		goto ah
	}
	h = aA
ai:
	if h == 0 {
		i = aA
		goto aj
	}
	el = int32(*(*uint16)(unsafe.Add(a, uint32(e+h)+6)))
	i = el
aj:
	if i == 0 {
		goto q
	}
	W = *(*int32)(unsafe.Add(a, uint32(e+i<<2&28)+uint32(_consts[40])))
	if int32(uint32(W)>>16) != i {
		goto q
	}
	em = *(*int32)(unsafe.Add(a, uint32(e+h)+12))
	aB = e + em
	aC = W & 65535
	aD = aC << 3
	gp = int64(*(*uint8)(unsafe.Add(a, uint32(aB+aC+aD&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = gp
	lx = *(*float64)(unsafe.Add(a, uint32(aB+aD+W&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = lx
ak:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = aR
	Fn10157(m, b+4320, b+3128, 111736, 4125768)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	if 1 < uint64(aT+-1) {
		goto al
	}
	dG = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	dH = float64(0)
	if base.F64_gt(dG, dH)|base.F64_lt(dG, dH) == 1 {
		goto r
	}
s:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = 37
	f = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = f
	d = e + l1
	gw = int64(*(*uint8)(unsafe.Add(a, uint32(d)+592)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = gw
	ly = *(*float64)(unsafe.Add(a, uint32(d)+584))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ly
	aE = 0
	lz = *(*float64)(unsafe.Add(a, uint32(l3)))
	gx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if gx == 7 {
		goto am
	}
	j = aE
an:
	if j == 0 {
		k = aE
		goto ao
	}
	eq = int32(*(*uint16)(unsafe.Add(a, uint32(e+j)+6)))
	k = eq
ao:
	if k == 0 {
		goto t
	}
	X = *(*int32)(unsafe.Add(a, uint32(e+k<<2&28)+uint32(_consts[43])))
	if int32(uint32(X)>>16) != k {
		goto t
	}
	er = *(*int32)(unsafe.Add(a, uint32(e+j)+12))
	aF = e + er
	aG = X & 65535
	aH = aG << 3
	gy = int64(*(*uint8)(unsafe.Add(a, uint32(aF+aG+aH&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = gy
	lA = *(*float64)(unsafe.Add(a, uint32(aF+aH+X&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = lA
ap:
	aU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aU
	aI = 0
	lB = *(*float64)(unsafe.Add(a, uint32(l3)))
	gB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if gB == 7 {
		goto aq
	}
	l = aI
ar:
	if l == 0 {
		n = aI
		goto as
	}
	et = int32(*(*uint16)(unsafe.Add(a, uint32(e+l)+6)))
	n = et
as:
	if n == 0 {
		goto u
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e+n<<2&28)+uint32(_consts[44])))
	if int32(uint32(Y)>>16) != n {
		goto u
	}
	eu = *(*int32)(unsafe.Add(a, uint32(e+l)+12))
	aJ = e + eu
	aK = Y & 65535
	aL = aK << 3
	gC = int64(*(*uint8)(unsafe.Add(a, uint32(aJ+aK+aL&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = gC
	lC = *(*float64)(unsafe.Add(a, uint32(aJ+aL+Y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = lC
at:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aX
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = z
	gF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = gG
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = z
	gH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = gI
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = aX
	Fn9876(m, b+4304, b+3064, b+3048, b+3032, b+3016)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	if aY == 0 {
		goto au
	}
	if aY != 7 {
		goto v
	}
	lD = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	if base.I32_trunc_sat_f64_u(lD) != 0 {
		goto v
	}
au:
	gJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gK
b:
	m.G0 = b + 6416
	return
a:
	return
ah:
	h = base.I32_trunc_sat_f64_u(lw)
	goto ai
q:
	gq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = gr
	Fn9162(m, b+6400, b+3144, 214592, 4125696)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	goto ak
r:
	gu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gv
	goto b
al:
	if aT == 0 {
		goto s
	}
	gs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = gt
	ep = Fn10003(m, b+3112)
	a = m.M
	if ep == 0 {
		goto s
	}
	goto r
am:
	j = base.I32_trunc_sat_f64_u(lz)
	goto an
t:
	gz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = gA
	Fn9162(m, b+6400, b+3096, 214592, 4125840)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	goto ap
aq:
	l = base.I32_trunc_sat_f64_u(lB)
	goto ar
u:
	gD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = gE
	Fn9162(m, b+6400, b+3080, 317016, 4125912)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	goto at
v:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	if aZ == 0 {
		goto w
	}
	if aZ != 7 {
		goto av
	}
	lE = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	if base.I32_trunc_sat_f64_u(lE) == 0 {
		goto w
	}
av:
	gL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = gM
	Fn10157(m, b+4336, b+3000, 368, 4125984)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	gN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = gO
	a0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(a0+-1) {
		goto aw
	}
	dI = *(*float64)(unsafe.Add(a, uint32(l4)))
	dJ = float64(0)
	if base.F64_gt(dI, dJ)|base.F64_lt(dI, dJ) != 1 {
		goto f
	}
d:
	bd = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = bd
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = ha
	be = 4686604266842882048
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = bd
	Fn9903(m, b+3776, b+2760, b+2744)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	if 1 < uint64(bf+-1) {
		goto ax
	}
	dO = *(*float64)(unsafe.Add(a, uint32(b)+3776))
	dP = float64(0)
	if base.F64_gt(dO, dP)|base.F64_lt(dO, dP) != 1 {
		goto g
	}
h:
	eL = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if eL == 0 {
		goto ay
	}
	bj = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = bj
	bk = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = bj
	hh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = hi
	Fn10004(m, l0, b+2664, b+2648)
	a = m.M
	goto b
x:
	ba = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	if 1 < uint64(ba+-1) {
		goto az
	}
	dM = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	dN = float64(0)
	if base.F64_gt(dM, dN)|base.F64_lt(dM, dN) != 1 {
		goto d
	}
aA:
	eG = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if eG == 0 {
		goto aB
	}
	bb = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = bb
	bc = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = bb
	g7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = g8
	Fn10004(m, l0, b+2792, b+2776)
	a = m.M
	goto b
i:
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = g2
	Fn8800(m, b+6400, b+2840, b+2824)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = g4
	goto x
w:
	Fn10017(m, 42, 96968)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a1 = 4688773740723437568
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = a1
	A = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = A
	a2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = A
	Fn9329(m, b+6400, b+2968, b+2952)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = a3
	Fn8778(m, b+3808, b+2936)
	a = m.M
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	if 1 < uint64(a5+-1) {
		goto aC
	}
	dK = *(*float64)(unsafe.Add(a, uint32(b)+3808))
	dL = float64(0)
	if base.F64_gt(dK, dL)|base.F64_lt(dK, dL) == 1 {
		goto y
	}
	goto i
aw:
	if a0 == 0 {
		goto f
	}
	gP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = gQ
	ey = Fn10003(m, b+2984)
	a = m.M
	if ey != 0 {
		goto d
	}
	goto f
y:
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = a6
	Fn10157(m, b+4272, b+2904, 97168, 4126056)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = a8
	gT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = gW
	Fn9870(m, b+6400, b+2888, b+2872, b+2856)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	gX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = gY
	goto x
aC:
	if a5 == 0 {
		goto i
	}
	gR = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = gS
	eA = Fn10003(m, b+2920)
	a = m.M
	if eA == 0 {
		goto i
	}
	goto y
az:
	if ba == 0 {
		goto d
	}
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = g6
	eF = Fn10003(m, b+2808)
	a = m.M
	if eF == 0 {
		goto d
	}
	goto aA
aB:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
j:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = f
	bl = 4691652537042862080
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = bl
	B = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = B
	bm = 4686004483249930240
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = B
	hj = int64(*(*uint8)(unsafe.Add(a, uint32(d)+608)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = hj
	lF = *(*float64)(unsafe.Add(a, uint32(d)+600))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = lF
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = B
	Fn9329(m, b+4288, b+2632, b+2616)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	bn = 4686476173738246144
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = bn
	bo = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = bo
	hk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = hn
	Fn9898(m, b+6400, b+2600, b+2584, b+2568)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = bq
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = C
	ho = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = hp
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = bp
	Fn9870(m, b+4240, b+2552, b+2536, b+2520)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = f
	br = int64(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	lG = *(*float64)(unsafe.Add(a, uint32(d)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = lG
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = br
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = D
	hq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = hs
	Fn9870(m, b+4224, b+2504, b+2488, b+2472)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = f
	ht = int64(*(*uint8)(unsafe.Add(a, uint32(d)+624)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ht
	lH = *(*float64)(unsafe.Add(a, uint32(d)+616))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = lH
	hu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = hx
	Fn10157(m, b+6400, b+2456, 214256, 4126128)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = bt
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = E
	hy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = hB
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = bt
	Fn9876(m, b+6400, b+2440, b+2424, b+2408, b+2392)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	hC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = hD
	Z = 2
	Fn9120(m, b+6400, Z)
	a = m.M
	hE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = hF
	lI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	g = e + base.I32_trunc_sat_f64_u(lI)
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(Z)
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 0
	lJ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = lJ
	hG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(hG)
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(Z)
	aM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[45])))
	if aM != 0 {
		goto aD
	}
	eS = Fn10115(m, 460384)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3600)) = base.F64_convert_i32_u(eS)
	bu = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = bu
	hH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = hJ
	Fn9394(m, b+6400, b+2376, 2272704, b+2360)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
aE:
	hK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = hL
	bv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if bv == 0 {
		goto z
	}
	if bv != 7 {
		goto aF
	}
	lK = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(lK) == 0 {
		goto z
	}
aF:
	hM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = hN
	Fn10157(m, b+6400, b+2344, 268120, 4126200)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = aa
	Fn10157(m, b+6400, b+2328, 430216, 4126272)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = ac
	hO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = hR
	Fn9870(m, b+4176, b+2312, b+2296, b+2280)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	if 1 < uint64(bw+-1) {
		goto aG
	}
	dS = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	dT = float64(0)
	if base.F64_gt(dS, dT)|base.F64_lt(dS, dT) == 1 {
		goto A
	}
B:
	hY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = hZ
	Fn10157(m, b+6400, b+2184, 317016, 4126416)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = af
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = af
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = ae
	Fn10157(m, b+6400, b+2168, 433872, 4126488)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = ag
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = h3
	Fn9870(m, b+3568, b+2152, b+2136, b+2120)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	if 1 < uint64(bB+-1) {
		goto aH
	}
	dU = *(*float64)(unsafe.Add(a, uint32(b)+3568))
	dV = float64(0)
	if base.F64_gt(dU, dV)|base.F64_lt(dU, dV) != 1 {
		goto k
	}
l:
	ic = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ic
	id = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = id
	ie = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = ig
	Fn10155(m, b+6400, b+2008, 217536, 4126632, 1)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = aj
	bH = int64(*(*uint8)(unsafe.Add(a, uint32(d)+640)))
	lL = *(*float64)(unsafe.Add(a, uint32(d)+632))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = lL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = ai
	ih = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = ij
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = bH
	ik = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = il
	Fn9876(m, b+6400, b+1992, b+1976, b+1960, b+1944)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
c:
	im = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = im
	in = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = in
	Fn10157(m, b+3536, b+1928, 460368, 2272848)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	if 1 < uint64(bI+-1) {
		goto aI
	}
	dY = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	dZ = float64(0)
	if base.F64_gt(dY, dZ)|base.F64_lt(dY, dZ) != 1 {
		goto m
	}
aJ:
	bT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = bT
	Fn10157(m, b+6400, b+1896, 433872, 4127208)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = bV
	iP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = iQ
	Fn10157(m, b+6400, b+1880, 368, 4127280)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = bY
	iR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = iU
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = bX
	Fn9870(m, b+3504, b+1864, b+1848, b+1832)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	if 1 < uint64(bZ+-1) {
		goto aK
	}
	d2 = *(*float64)(unsafe.Add(a, uint32(b)+3504))
	d3 = float64(0)
	if base.F64_gt(d2, d3)|base.F64_lt(d2, d3) == 1 {
		goto C
	}
e:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = f
	jx = int64(*(*uint8)(unsafe.Add(a, uint32(d)+656)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = jx
	lM = *(*float64)(unsafe.Add(a, uint32(d)+648))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = lM
	jy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = jy
	jz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = jz
	Fn10155(m, b+6400, b+1432, 214592, 4128000, 1)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	cj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ck
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = F
	jA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = jA
	jB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = jB
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = cj
	Fn9870(m, b+3456, b+1416, b+1400, b+1384)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	if 1 < uint64(cl+-1) {
		goto aL
	}
	d6 = *(*float64)(unsafe.Add(a, uint32(b)+3456))
	d7 = float64(0)
	if base.F64_gt(d6, d7)|base.F64_lt(d6, d7) != 1 {
		goto n
	}
aM:
	co = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = co
	Fn10157(m, b+6400, b+1352, 433736, 4128072)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = cq
	jG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = jG
	jH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = jH
	Fn10157(m, b+6400, b+1336, 368, 4128144)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	cs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ct
	jI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = jK
	jL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = jL
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = cs
	Fn9870(m, b+4096, b+1320, b+1304, b+1288)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	aN = 0
	aO = Fn10106(m, aN, 2)
	a = m.M
	aP = e + aO
	*(*int32)(unsafe.Add(a, uint32(aP))) = aN
	jM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = jN
	Fn10155(m, b+6400, b+1272, 214592, 4128504, 1)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	cu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = cu
	Fn3597(m, b+4080, l1, b+1256)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	d8 = base.F64_convert_i32_u(aO)
	fR = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	jO = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	lN = *(*float64)(unsafe.Add(a, uint32(b)+4080))
	L = float64(0)
aN:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = L
	cw = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = cw
	if jO != cw {
		goto aO
	}
	if base.F64_lt(L, lN) != 0 {
		goto D
	}
aP:
	f2 = *(*int32)(unsafe.Add(a, _consts[46]))
	if f2 != 0 {
		goto aQ
	}
	f3 = Fn10115(m, 460672)
	a = m.M
	am = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = am
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = base.F64_convert_i32_u(f3)
	f4 = Fn10115(m, 460760)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = base.F64_convert_i32_u(f4)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = am
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = am
	ke = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ke
	Fn9552(m, b+6400, b+1208)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	cM = 4684437129424535552
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = cM
	cN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = cN
	kf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = kf
	kg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = kg
	kh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = kh
	ki = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ki
	Fn9136(m, b+6400, b+1192, b+1176, b+1160, 0)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	kj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = kj
	kk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = kk
	Fn9552(m, b+6400, b+1144)
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	kl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, _consts[46])) = kl
	km = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, _consts[47])) = km
aQ:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = f
	cO = int64(*(*uint8)(unsafe.Add(a, uint32(d)+672)))
	lO = *(*float64)(unsafe.Add(a, uint32(d)+664))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = lO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = cO
	kn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = kn
	Fn10157(m, b+6400, b+1128, 6328, 4128792)
	a = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	cP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cP
	Fn10157(m, b+6400, b+1112, 133880, 4128864)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = an
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = an
	Fn10157(m, b+6400, b+1096, 317152, 4128936)
	a = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	cR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = cR
	ko = *(*int64)(unsafe.Add(a, _consts[47]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ko
	kp = *(*int64)(unsafe.Add(a, _consts[46]))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = kp
	*(*float64)(unsafe.Add(a, uint32(b)+4048)) = d8
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = 72
	cV = int64(*(*uint8)(unsafe.Add(a, uint32(d)+512)))
	lP = *(*float64)(unsafe.Add(a, uint32(d)+504))
	*(*float64)(unsafe.Add(a, uint32(b)+4032)) = lP
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cV
	kq = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = kq
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cU
	Fn9870(m, b+4016, b+1080, b+1064, b+1048)
	a = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	lQ = *(*float64)(unsafe.Add(a, uint32(d)+504))
	*(*float64)(unsafe.Add(a, uint32(b)+4000)) = lQ
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = H
	cW = int64(*(*uint8)(unsafe.Add(a, uint32(d)+512)))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = H
	kr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = kr
	ks = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ks
	kt = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = kt
	Fn9870(m, b+3984, b+1032, b+1016, b+1000)
	a = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	lR = *(*float64)(unsafe.Add(a, uint32(d)+504))
	*(*float64)(unsafe.Add(a, uint32(b)+3968)) = lR
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = I
	cX = int64(*(*uint8)(unsafe.Add(a, uint32(d)+512)))
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = I
	ku = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ku
	kv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = kv
	kw = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = kw
	Fn9870(m, b+3952, b+984, b+968, b+952)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	lS = *(*float64)(unsafe.Add(a, uint32(d)+504))
	*(*float64)(unsafe.Add(a, uint32(b)+3936)) = lS
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = J
	cY = int64(*(*uint8)(unsafe.Add(a, uint32(d)+512)))
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = J
	kx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = kx
	ky = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = kz
	Fn9870(m, b+3920, b+936, b+920, b+904)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	kA = int64(*(*uint8)(unsafe.Add(a, uint32(d)+208)))
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = kA
	lT = *(*float64)(unsafe.Add(a, uint32(d)+200))
	*(*float64)(unsafe.Add(a, uint32(b)+3904)) = lT
	kB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = kB
	kC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = kC
	Fn10155(m, b+3888, b+888, 214592, 4129008, 1)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = K
	kD = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = kD
	kE = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = kE
	kF = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = kF
	kG = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = kG
	Fn9870(m, b+3872, b+872, b+856, b+840)
	a = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	cZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = cZ
	kH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = kH
	kI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = kI
	q = b + 824
	c0 = *(*int64)(unsafe.Add(a, uint32(q)+8))
	c1 = c0 + -1
	if 3 < uint64(c1) {
		goto E
	}
	switch base.I32_wrap_i64(c1) {
	default:
	case 1, 2:
		goto E
	case 3:
		goto aR
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(q)))
	if 18444492273895866367 < uint64(c2) {
		goto aS
	}
	c3 = c2
aT:
	ap = c3
F:
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = ap
	kK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = kK
	kL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = kL
	r = b + 808
	c4 = *(*int64)(unsafe.Add(a, uint32(r)+8))
	c5 = c4 + -1
	if 3 < uint64(c5) {
		goto G
	}
	switch base.I32_wrap_i64(c5) {
	default:
	case 1, 2:
		goto G
	case 3:
		goto aU
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(r)))
	if 18444492273895866367 < uint64(c6) {
		goto aV
	}
	c7 = c6
aW:
	aq = c7
H:
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = aq
	kN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = kN
	kO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = kO
	s = b + 792
	c8 = *(*int64)(unsafe.Add(a, uint32(s)+8))
	c9 = c8 + -1
	if 3 < uint64(c9) {
		goto I
	}
	switch base.I32_wrap_i64(c9) {
	default:
	case 1, 2:
		goto I
	case 3:
		goto aX
	}
	da = *(*int64)(unsafe.Add(a, uint32(s)))
	if 18444492273895866367 < uint64(da) {
		goto aY
	}
	db = da
aZ:
	ar = db
J:
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = ar
	kQ = *(*int64)(unsafe.Add(a, uint32(b)+4048))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = kQ
	kR = *(*int64)(unsafe.Add(a, uint32(b)+4056))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = kR
	t = b + 776
	dc = *(*int64)(unsafe.Add(a, uint32(t)+8))
	dd = dc + -1
	if 3 < uint64(dd) {
		goto K
	}
	switch base.I32_wrap_i64(dd) {
	default:
	case 1, 2:
		goto K
	case 3:
		goto a0
	}
	de = *(*int64)(unsafe.Add(a, uint32(t)))
	if 18444492273895866367 < uint64(de) {
		goto a1
	}
	df = de
a2:
	as = df
L:
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = as
	kT = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = kT
	kU = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = kU
	u = b + 760
	dg = *(*int64)(unsafe.Add(a, uint32(u)+8))
	dh = dg + -1
	if 3 < uint64(dh) {
		goto M
	}
	switch base.I32_wrap_i64(dh) {
	default:
	case 1, 2:
		goto M
	case 3:
		goto a3
	}
	di = *(*int64)(unsafe.Add(a, uint32(u)))
	if 18444492273895866367 < uint64(di) {
		goto a4
	}
	dj = di
a5:
	at = dj
N:
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = at
	kW = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = kW
	kX = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = kX
	v = b + 744
	dk = *(*int64)(unsafe.Add(a, uint32(v)+8))
	dl = dk + -1
	if 3 < uint64(dl) {
		goto O
	}
	switch base.I32_wrap_i64(dl) {
	default:
	case 1, 2:
		goto O
	case 3:
		goto a6
	}
	dm = *(*int64)(unsafe.Add(a, uint32(v)))
	if 18444492273895866367 < uint64(dm) {
		goto a7
	}
	dn = dm
a8:
	au = dn
P:
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = au
	kZ = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = kZ
	k0 = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = k0
	w = b + 728
	do = *(*int64)(unsafe.Add(a, uint32(w)+8))
	dp = do + -1
	if 3 < uint64(dp) {
		goto Q
	}
	switch base.I32_wrap_i64(dp) {
	default:
	case 1, 2:
		goto Q
	case 3:
		goto a9
	}
	dq = *(*int64)(unsafe.Add(a, uint32(w)))
	if 18444492273895866367 < uint64(dq) {
		goto ba
	}
	dr = dq
bb:
	av = dr
R:
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = av
	k2 = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = k2
	k3 = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = k3
	x = b + 712
	ds = *(*int64)(unsafe.Add(a, uint32(x)+8))
	dt = ds + -1
	if 3 < uint64(dt) {
		goto S
	}
	switch base.I32_wrap_i64(dt) {
	default:
	case 1, 2:
		goto S
	case 3:
		goto bc
	}
	du = *(*int64)(unsafe.Add(a, uint32(x)))
	if 18444492273895866367 < uint64(du) {
		goto bd
	}
	dv = du
be:
	aw = dv
T:
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = aw
	k5 = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = k5
	k6 = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = k6
	y = b + 696
	dw = *(*int64)(unsafe.Add(a, uint32(y)+8))
	dx = dw + -1
	if 3 < uint64(dx) {
		goto U
	}
	switch base.I32_wrap_i64(dx) {
	default:
	case 1, 2:
		goto U
	case 3:
		goto bf
	}
	dy = *(*int64)(unsafe.Add(a, uint32(y)))
	if 18444492273895866367 < uint64(dy) {
		goto bg
	}
	dz = dy
bh:
	ax = dz
V:
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = ax
	k8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = k8
	k9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = k9
	la = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = la
	lb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = lb
	lc = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = lc
	ld = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ld
	Fn9895(m, b+4064, b+680, b+664, b+648, 9, b+3192)
	a = m.M
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	le = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = le
	lf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = lf
	lg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = lg
	lh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = lh
	Fn10155(m, b+6400, b+632, 435256, 4129080, 1)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = az
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = az
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ay
	li = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = li
	lj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = lj
	lk = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = lk
	ll = *(*int64)(unsafe.Add(a, uint32(b)+4064))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ll
	Fn9870(m, b+6400, b+616, b+600, b+584)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	dA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = dB
	dC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = dC
	dD = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dA
	Fn9878(m, b+4256, b+568, b+552)
	a = m.M
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	dE = 4691646352289955840
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = dE
	dF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dF
	lm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = lm
	ln = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ln
	Fn9900(m, b+6400, b+536, b+520)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	lo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = lo
	lp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = lp
	gm = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if gm == 0 {
		goto bi
	}
	lq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = lq
	lr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = lr
	ls = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ls
	lt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = lt
	Fn10004(m, l0, b+504, b+488)
	a = m.M
	goto b
g:
	bg = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = bg
	hd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = he
	bh = 4686604541720788992
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = bg
	Fn9903(m, b+3744, b+2712, b+2696)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	if 1 < uint64(bi+-1) {
		goto bj
	}
	dQ = *(*float64)(unsafe.Add(a, uint32(b)+3744))
	dR = float64(0)
	if base.F64_gt(dQ, dR)|base.F64_lt(dQ, dR) == 1 {
		goto h
	}
	goto j
ax:
	if bf == 0 {
		goto g
	}
	hb = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = hc
	eI = Fn10003(m, b+2728)
	a = m.M
	if eI != 0 {
		goto h
	}
	goto g
bj:
	if bi == 0 {
		goto j
	}
	hf = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = hg
	eK = Fn10003(m, b+2680)
	a = m.M
	if eK == 0 {
		goto j
	}
	goto h
ay:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
aD:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(aM)
	goto aE
z:
	Fn10017(m, 42, 96968)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	hU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = hV
	Fn10157(m, b+6400, b+2248, 139696, 4126344)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = by
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = bx
	eZ = Fn10129(m, b+2232, 132904, 5)
	a = m.M
	if eZ == 0 {
		goto c
	}
	bz = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = bz
	bA = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = bA
	hW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = hX
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = bz
	Fn9166(m, b+6400, b+2216, 460368, b+2200, 2272776, 1)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	goto c
aG:
	if bw == 0 {
		goto B
	}
	hS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = hT
	eX = Fn10003(m, b+2264)
	a = m.M
	if eX == 0 {
		goto B
	}
	goto A
k:
	bC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = bC
	Fn10157(m, b+4160, b+2088, 433888, 4126560)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = bE
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = h9
	Fn9870(m, b+3552, b+2072, b+2056, b+2040)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	if 1 < uint64(bG+-1) {
		goto bk
	}
	dW = *(*float64)(unsafe.Add(a, uint32(b)+3552))
	dX = float64(0)
	if base.F64_gt(dW, dX)|base.F64_lt(dW, dX) == 1 {
		goto l
	}
	goto c
aH:
	if bB == 0 {
		goto k
	}
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = h5
	e5 = Fn10003(m, b+2104)
	a = m.M
	if e5 != 0 {
		goto l
	}
	goto k
bk:
	if bG == 0 {
		goto c
	}
	ia = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = ib
	e8 = Fn10003(m, b+2024)
	a = m.M
	if e8 == 0 {
		goto c
	}
	goto l
m:
	iq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ir
	Fn10155(m, b+6400, b+200, 214592, 4126704, 1)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = bJ
	is = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = is
	if base.I32_wrap_i64(bJ) == 0 {
		goto bl
	}
	it = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = iw
	Fn9166(m, b+6400, b+184, 111736, b+168, 4126776, 1)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	ix = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = iy
	bK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	if 1 < uint64(bK+-1) {
		goto bm
	}
	d0 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	d1 = float64(0)
	if base.F64_gt(d0, d1)|base.F64_lt(d0, d1) != 1 {
		goto o
	}
W:
	iD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = iE
	Fn10157(m, b+6400, b+120, 433024, 4126992)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bL
	iF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = iG
	Fn9881(m, b+6400, b+104, b+88)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bN
	Fn10157(m, b+6400, b+72, 431216, 4127064)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	iH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = iK
	Fn10157(m, b+6400, b+56, 368, 4127136)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = bQ
	bR = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = bR
	bS = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bS
	iL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = iM
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bP
	Fn9873(m, b+6400, b+40, b+24, b+8)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	iN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = iO
	goto b
aI:
	if bI == 0 {
		goto m
	}
	io = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = ip
	fc = Fn10003(m, b+1912)
	a = m.M
	if fc != 0 {
		goto aJ
	}
	goto m
bl:
	Fn10017(m, 42, 96824)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	iB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = iC
	Fn3595(m, b+6400, b+136)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	goto W
bm:
	if bK == 0 {
		goto o
	}
	iz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = iA
	ff = Fn10003(m, b+152)
	a = m.M
	if ff != 0 {
		goto W
	}
	goto o
C:
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = b0
	Fn10157(m, b+6400, b+1800, 433888, 4127352)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = b2
	iX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = iY
	Fn10157(m, b+4128, b+1784, 368, 4127424)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = i4
	Fn9870(m, b+3488, b+1768, b+1752, b+1736)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	if 1 < uint64(b4+-1) {
		goto bn
	}
	d4 = *(*float64)(unsafe.Add(a, uint32(b)+3488))
	d5 = float64(0)
	if base.F64_gt(d4, d5)|base.F64_lt(d4, d5) == 1 {
		goto e
	}
X:
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = b5
	Fn10157(m, b+6400, b+1704, 430568, 4127496)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = b7
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = i8
	Fn10157(m, b+6400, b+1688, 368, 4127568)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ca
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = jc
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = b9
	Fn9870(m, b+6400, b+1672, b+1656, b+1640)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	jd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = jd
	je = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = je
	Fn10155(m, b+4256, b+1624, 214592, 4127640, 1)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	fz = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	if fz == 0 {
		goto bo
	}
	jf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = ji
	Fn9166(m, b+6400, b+1608, 111736, b+1592, 4127712, 1)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	jj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = jl
	jm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = jm
	Fn3595(m, b+6400, b+1576)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	jn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = jo
	Fn10157(m, b+6400, b+1560, 433024, 4127784)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = cb
	jp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = jp
	jq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = jq
	Fn9881(m, b+6400, b+1544, b+1528)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	cd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = cd
	Fn10157(m, b+4144, b+1512, 431216, 4127856)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	jr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = jr
	js = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = js
	Fn10157(m, b+6400, b+1496, 368, 4127928)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = cg
	ch = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = ch
	ci = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = ci
	jt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = ju
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = cf
	Fn9873(m, b+6400, b+1480, b+1464, b+1448)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	jv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jv
	jw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = jw
	goto b
aK:
	if bZ == 0 {
		goto e
	}
	iV = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = iW
	fq = Fn10003(m, b+1816)
	a = m.M
	if fq == 0 {
		goto e
	}
	goto C
bn:
	if b4 == 0 {
		goto X
	}
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = i6
	fu = Fn10003(m, b+1720)
	a = m.M
	if fu != 0 {
		goto e
	}
	goto X
bo:
	Fn10017(m, 42, 96824)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fL = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if fL == 0 {
		goto bp
	}
	cm = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = cm
	cn = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cm
	jE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = jF
	Fn10004(m, l0, b+232, b+216)
	a = m.M
	goto b
aL:
	if cl == 0 {
		goto n
	}
	jC = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = jC
	jD = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = jD
	fK = Fn10003(m, b+1368)
	a = m.M
	if fK != 0 {
		goto aM
	}
	goto n
bp:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
D:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = d8
	fU = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	if fU == 0 {
		goto bq
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cx
	Fn10157(m, b+6400, b+472, 111680, 4128576)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	cz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = cz
	cB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cC
	Fn10157(m, b+4144, b+456, 433736, 4128648)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	cD = 4691653773993443328
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = cD
	cE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cF
	jT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = jT
	jU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = jU
	Fn9870(m, b+4112, b+440, b+424, b+408)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	jV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = jV
	jW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = jW
	jX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = jX
	jY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = jY
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = jZ
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = j0
	Fn9870(m, b+6400, b+392, b+376, b+360)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = j1
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = j2
br:
	L = base.F64_add(L, float64(1))
	goto aN
aO:
	jP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = jP
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = jR
	jS = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = jS
	fS = Fn10149(m, b+1240, b+1224)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	if fS != -1 {
		goto aP
	}
	goto D
bq:
	cH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cH
	Fn10157(m, b+6400, b+344, 433736, 4128720)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = al
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = al
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ak
	cJ = 4691653773993443328
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = cJ
	cK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ak
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = j3
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = j4
	Fn9870(m, b+6400, b+328, b+312, b+296)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = j5
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = j6
	o = Fn10049(m, fR, 72)
	a = m.M
	p = e + o
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = o + 16
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = aQ
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = j7
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = j8
	Fn10109(m, o, aQ, b+280)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = base.F64_convert_i32_u(o)
	cL = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cL
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j9
	ka = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = kb
	Fn9301(m, b+6400, b+264, b+248)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	kc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = kc
	kd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = kd
	goto br
Y:
	ap = c0<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d9)) | -2251799813685248
	goto F
E:
	lU = *(*float64)(unsafe.Add(a, uint32(q)))
	d9 = lU
	goto Y
aR:
	N = *(*float64)(unsafe.Add(a, uint32(q)))
	if base.F64_ge(N, float64(0)) == 0 {
		goto bs
	}
	if base.F64_lt(N, float64(4.294967296e+09)) != 0 {
		d9 = N
		goto Y
	}
bs:
	kJ = Fn9997(m, N)
	a = m.M
	ap = kJ
	goto F
aS:
	c3 = 9221120237041090560
	goto aT
Z:
	aq = c4<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(ea)) | -2251799813685248
	goto H
G:
	lV = *(*float64)(unsafe.Add(a, uint32(r)))
	ea = lV
	goto Z
aU:
	O = *(*float64)(unsafe.Add(a, uint32(r)))
	if base.F64_ge(O, float64(0)) == 0 {
		goto bt
	}
	if base.F64_lt(O, float64(4.294967296e+09)) != 0 {
		ea = O
		goto Z
	}
bt:
	kM = Fn9997(m, O)
	a = m.M
	aq = kM
	goto H
aV:
	c7 = 9221120237041090560
	goto aW
aa:
	ar = c8<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(eb)) | -2251799813685248
	goto J
I:
	lW = *(*float64)(unsafe.Add(a, uint32(s)))
	eb = lW
	goto aa
aX:
	P = *(*float64)(unsafe.Add(a, uint32(s)))
	if base.F64_ge(P, float64(0)) == 0 {
		goto bu
	}
	if base.F64_lt(P, float64(4.294967296e+09)) != 0 {
		eb = P
		goto aa
	}
bu:
	kP = Fn9997(m, P)
	a = m.M
	ar = kP
	goto J
aY:
	db = 9221120237041090560
	goto aZ
ab:
	as = dc<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(ec)) | -2251799813685248
	goto L
K:
	lX = *(*float64)(unsafe.Add(a, uint32(t)))
	ec = lX
	goto ab
a0:
	Q = *(*float64)(unsafe.Add(a, uint32(t)))
	if base.F64_ge(Q, float64(0)) == 0 {
		goto bv
	}
	if base.F64_lt(Q, float64(4.294967296e+09)) != 0 {
		ec = Q
		goto ab
	}
bv:
	kS = Fn9997(m, Q)
	a = m.M
	as = kS
	goto L
a1:
	df = 9221120237041090560
	goto a2
ac:
	at = dg<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(ed)) | -2251799813685248
	goto N
M:
	lY = *(*float64)(unsafe.Add(a, uint32(u)))
	ed = lY
	goto ac
a3:
	R = *(*float64)(unsafe.Add(a, uint32(u)))
	if base.F64_ge(R, float64(0)) == 0 {
		goto bw
	}
	if base.F64_lt(R, float64(4.294967296e+09)) != 0 {
		ed = R
		goto ac
	}
bw:
	kV = Fn9997(m, R)
	a = m.M
	at = kV
	goto N
a4:
	dj = 9221120237041090560
	goto a5
ad:
	au = dk<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(ee)) | -2251799813685248
	goto P
O:
	lZ = *(*float64)(unsafe.Add(a, uint32(v)))
	ee = lZ
	goto ad
a6:
	S = *(*float64)(unsafe.Add(a, uint32(v)))
	if base.F64_ge(S, float64(0)) == 0 {
		goto bx
	}
	if base.F64_lt(S, float64(4.294967296e+09)) != 0 {
		ee = S
		goto ad
	}
bx:
	kY = Fn9997(m, S)
	a = m.M
	au = kY
	goto P
a7:
	dn = 9221120237041090560
	goto a8
ae:
	av = do<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(ef)) | -2251799813685248
	goto R
Q:
	l5 = *(*float64)(unsafe.Add(a, uint32(w)))
	ef = l5
	goto ae
a9:
	T = *(*float64)(unsafe.Add(a, uint32(w)))
	if base.F64_ge(T, float64(0)) == 0 {
		goto by
	}
	if base.F64_lt(T, float64(4.294967296e+09)) != 0 {
		ef = T
		goto ae
	}
by:
	k1 = Fn9997(m, T)
	a = m.M
	av = k1
	goto R
ba:
	dr = 9221120237041090560
	goto bb
af:
	aw = ds<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(eg)) | -2251799813685248
	goto T
S:
	l6 = *(*float64)(unsafe.Add(a, uint32(x)))
	eg = l6
	goto af
bc:
	U = *(*float64)(unsafe.Add(a, uint32(x)))
	if base.F64_ge(U, float64(0)) == 0 {
		goto bz
	}
	if base.F64_lt(U, float64(4.294967296e+09)) != 0 {
		eg = U
		goto af
	}
bz:
	k4 = Fn9997(m, U)
	a = m.M
	aw = k4
	goto T
bd:
	dv = 9221120237041090560
	goto be
ag:
	ax = dw<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(eh)) | -2251799813685248
	goto V
U:
	l7 = *(*float64)(unsafe.Add(a, uint32(y)))
	eh = l7
	goto ag
bf:
	V = *(*float64)(unsafe.Add(a, uint32(y)))
	if base.F64_ge(V, float64(0)) == 0 {
		goto bA
	}
	if base.F64_lt(V, float64(4.294967296e+09)) != 0 {
		eh = V
		goto ag
	}
bA:
	k7 = Fn9997(m, V)
	a = m.M
	ax = k7
	goto V
bg:
	dz = 9221120237041090560
	goto bh
bi:
	lu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = lu
	lv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = lv
	goto b
}
func Fn3693(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var dq, b, dr, ds, ag, dt, aA, aB, du, dv, dw, dx, dy, d, i, aC int32
	var ah, aD, e, aE, dz, dA, aF, dB, ai, dC, dD, dE, aG, dF, dG, dH int32
	var f, aH, dI, dJ, dK, dL, dM, dN, dO, dP, aI, aj, aJ, dQ, aK, dR int32
	var dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, aL, aM, d4, I int32
	var d5, aN, d6, d7, d8, d9, ea, eb, aO, aP, ec, J, ed, aQ, ee, ef int32
	var eg, eh, aR, aS, h, ei, ej, ek, ak, el, aT, em, aU, aV, aW, en int32
	var eo, ep, eq, K, L, aX, aY, er, es, et, aZ, eu, a0, j, ev, ew int32
	var ex, a1, ey, ez, eA, eB, eC, eD, eE, eF, a2, a3, a4, N, eG, eH int32
	var a5, eI, eJ, eK, al, eL, a6, O, eM, eN, eO, a7, P, a8, a9, am int32
	var eP, eQ, v, ba, bb, eR, eS, eT, bc, bd, be, bf, bg, eU, bh, bi int32
	var eV, eW, w, eX, eY, eZ, an, bj, e0, e1, e2, bk, bl, k, bm, ao int32
	var e3, e4, e5, bn, e6, e7, e8, e9, fa, fb, fc, bo, bp, bq, Q, fd int32
	var fe, br, ff, fg, fh, ap, fi, bs, R, fj, fk, fl, bt, S, bu, bv int32
	var aq, fm, fn, x, bw, bx, fo, fp, fq, by, bz, bA, bB, bC, fr, bD int32
	var bE, fs, ft, y, fu, bF, bG, l, bH, ar, fv, fw, fx, bI, fy, fz int32
	var fA, fB, fC, fD, bJ, bK, bL, fE, fF, fG, fH, T, U, bM, fI, fJ int32
	var fK, fL, fM, fN int32
	var c, fO, fP, bN, bO, fQ, fR, fS, fT, n, fU, fV, fW, fX, o, bP int64
	var bQ, fY, fZ, f0, f1, f2, bR, bS, bT, f3, bU, f4, bV, V, f5, f6 int64
	var bW, bX, f7, f8, f9, ga, bY, gb, gc, gd, ge, z, bZ, b0, b1, b2 int64
	var b3, gf, gg, gh, gi, W, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt int64
	var b4, gu, gv, b5, b6, as, at, gw, gx, gy, gz, gA, gB, b7, b8, b9 int64
	var ca, gC, gD, gE, gF, X, gG, gH, gI, gJ, gK, gL, gM, gN, gO, gP int64
	var cb, cc, gQ, gR, gS, gT, gU, gV, gW, gX, cd, gY, gZ, g0, g1, g2 int64
	var g3, g4, ce, cf, Y, g5, g6, g7, g8, g9, ha, cg, ch, hb, hc, hd int64
	var ci, cj, he, ck, hf, hg, hh, hi, hj, hk, hl, Z, hm, hn, ho, hp int64
	var hq, hr, cl, hs, ht, hu, hv, hw, cm, hx, hy, hz, cn, hA, A, co int64
	var cp, aa, hB, hC, hD, hE, hF, cq, cr, cs, ct, hG, hH, hI, hJ, hK int64
	var hL, cu, hM, hN, hO, hP, hQ, hR, hS, cv, cw, hT, hU, hV, hW, hX int64
	var hY, hZ, h0, h1, p, h2, h3, h4, h5, h6, h7, cx, cy, h8, cz, h9 int64
	var ia, ib, ic, id, u, ie, ig, ih, ab, ii, ij, ik, il, im, in, io int64
	var ip, iq, cA, cB, ir, is, cC, cD, it, iu, ac, iv, iw, ix, iy, iz int64
	var iA, iB, cE, iC, iD, iE, cF, iF, iG, iH, iI, iJ, iK, iL, iM, iN int64
	var iO, iP, iQ, iR, iS, iT, iU, iV, iW, iX, iY, iZ, i0, i1, i2, i3 int64
	var i4, i5, i6, i7, i8, i9, ja, jb, jc, jd, je, jf, cG, cH, jg, jh int64
	var cI, cJ, ji, jj, jk, jl, jm, jn, ad, jo, jp, jq, jr, js, jt, ju int64
	var cK, cL, jv, jw, cM, jx, q, jy, jz, jA, jB, jC, jD, jE, jF, jG int64
	var jH, jI, jJ, jK, jL, jM, jN, jO, jP, cN, cO, jQ, cP, jR, jS, jT int64
	var jU, jV, au, jW, jX, jY, jZ, j0, j1, cQ, j2, j3, j4, cR, j5, j6 int64
	var j7, j8, j9, ka, kb, kc, kd, ke, kf, kg, kh, ki, kj, kk, kl, km int64
	var kn, ko, kp, kq, kr, ks, kt, ku, kv, kw, kx, ky, kz, kA, kB, kC int64
	var kD, kE, kF, kG, kH, kI, kJ, cS, cT, kK, kL, cU, kM, r, kN, kO int64
	var kP, kQ, kR, kS, kT, kU, kV, kW, kX, kY, kZ, k0, k1, k2, k3, k4 int64
	var cV, cW, k5, cX, k6, k7, k8, k9, la, lb, lc, ld, le, B, cY, cZ int64
	var ae, lf, lg, lh, li, lj, c0, c1, av, aw, lk, ll, lm, ln, lo, lp int64
	var lq, lr, c2, ls, lt, lu, lv, lw, lx, ly, c3, c4, c5, c6, lz, lA int64
	var lB, lC, lD, lE int64
	var lF, lG, c7, c8, lH, c9, lI, da, db, lJ, dc, dd, lK, lL, lM, lN float64
	var lO, lP, af, lQ, lR, lS, lT, g, de, df, dg, dh, lU, C, lV, s float64
	var D, lW, lX, di, ax, dj, dk, lY, E, dl, dm, dn, lZ, F, l4, t float64
	var G, l5, l6, do, ay, dp, H, l7, l8, l9, az float64
	dq = m.G0
	b = dq - 5104
	m.G0 = b
	if 33030144 <= uint32(b+3056) {
		goto w
	}
	dr = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(dr-(b+3056)) < 131073 {
		goto w
	}
	Fn8678(m, b+3056)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
w:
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
	ag = Fn10114(m, l1, 1)
	a = m.M
	dt = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if dt != 0 {
		goto W
	}
	aA = 0
	aB = Fn10106(m, aA, 2)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l3))) = base.F64_convert_i32_u(aB)
	du = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(aB+du))) = aA
W:
	fO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = fP
	Fn10157(m, b+3040, b+2336, 710344, 5499816)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	bN = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = bN
	lF = *(*float64)(unsafe.Add(a, uint32(b)+3040))
	bO = int64(*(*uint32)(unsafe.Add(a, uint32(b)+3048)))
	if bO == 72 {
		goto X
	}
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = fR
	Fn9115(m, b+3024, b+2320)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	fS = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = fT
	Fn10116(m, b+2304)
	a = m.M
X:
	dx = 0
	dy = *(*int32)(unsafe.Add(a, _consts[5]))
	d = *(*int32)(unsafe.Add(a, _consts[4]))
	i = d + ag
	aC = base.I32_trunc_sat_f64_u(lF)
	ah = d + aC
	aD = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	e = dx
b:
	if bO != 72 {
		goto Y
	}
	aE = *(*int32)(unsafe.Add(a, uint32(ah)))
	if aE <= e {
		goto h
	}
	if uint32(aE) <= uint32(e) {
		goto i
	}
	dz = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	if uint32(dz) <= uint32(e) {
		goto i
	}
	dA = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	n = *(*int64)(unsafe.Add(a, uint32(d+dA+e<<3)))
	if n == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(n) {
		goto Z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = n
j:
	bT = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = bT
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = f3
	if base.I32_wrap_i64(bT) != 0 {
		goto aa
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = base.F64_convert_i32_u(aC)
	bU = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = bU
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = f4
	Fn9424(m, b+2992, b+2240, e)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
aa:
	f = e + 1
k:
	bV = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	V = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(V)
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = bV
	c9 = *(*float64)(unsafe.Add(a, uint32(b)+2976))
	*(*float64)(unsafe.Add(a, uint32(i)+8)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = V
	aH = base.I32_wrap_i64(V)
	if uint32(aH) < 3 {
		goto ab
	}
	Fn10056(m, ag)
	a = m.M
ab:
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = f6
	Fn10157(m, b+2672, b+2224, 125304, 5499888)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = bW
	dJ = Fn10129(m, b+2208, 710520, 13)
	a = m.M
	if dJ == 0 {
		goto l
	}
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = f8
	Fn10157(m, b+2960, b+2192, 262976, 5499960)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	dL = *(*int32)(unsafe.Add(a, uint32(b)+2968))
	if dL != 72 {
		goto ac
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = 1
	lI = *(*float64)(unsafe.Add(a, uint32(b)+2960))
	dM = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(lI))))
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = base.F64_convert_i32_u(dM)
ad:
	bY = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	if 1 < uint64(bY+-1) {
		goto ae
	}
	da = *(*float64)(unsafe.Add(a, uint32(b)+2944))
	db = float64(0)
	if base.F64_gt(da, db)|base.F64_lt(da, db) == 1 {
		goto x
	}
l:
	gO = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = gP
	Fn10157(m, b+2672, b+1808, 125304, 5500320)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = cb
	d3 = Fn10129(m, b+1792, 723016, 11)
	a = m.M
	if d3 == 0 {
		goto af
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = 37
	aL = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = base.F64_convert_i32_u(aL)
	aM = d + aL
	gQ = int64(*(*uint8)(unsafe.Add(a, uint32(aM)+16)))
	lK = *(*float64)(unsafe.Add(a, uint32(aM)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = lK
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = gS
	Fn10157(m, b+2912, b+1776, 710344, 5500392)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	gT = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = gU
	Fn9120(m, b+2672, 2)
	a = m.M
	gV = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = gW
	lL = *(*float64)(unsafe.Add(a, uint32(b)+2880))
	I = d + base.I32_trunc_sat_f64_u(lL)
	lM = *(*float64)(unsafe.Add(a, uint32(b)+2896))
	*(*float64)(unsafe.Add(a, uint32(I)+24)) = lM
	gX = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*uint8)(unsafe.Add(a, uint32(I)+16)) = uint8(gX)
	d5 = 1
	*(*uint16)(unsafe.Add(a, uint32(I))) = uint16(d5)
	aN = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[48])))
	if aN != 0 {
		goto ag
	}
	d6 = Fn10115(m, 726840)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = base.F64_convert_i32_u(d6)
	cd = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = cd
	gY = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = g0
	Fn9394(m, b+2672, b+1760, 2484384, b+1744)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
ah:
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = g4
	Fn10157(m, b+2672, b+1728, 430584, 5500464)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = cf
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = Y
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = g8
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = cf
	Fn9876(m, b+2672, b+1712, b+1696, b+1680, b+1664)
	a = m.M
	d9 = m.ExcPending
	if d9 == 0 {
		e = f
		goto b
	}
a:
	return
y:
	Fn10017(m, 42, 97192)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	Fn10017(m, 42, 97192)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = bS
	goto j
h:
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	if f0 != 0 {
		goto aj
	}
	lH = *(*float64)(unsafe.Add(a, uint32(b)+3024))
	if base.I32_trunc_sat_f64_u(lH) == 0 {
		goto ak
	}
aj:
	Fn10117(m)
	a = m.M
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = f2
	Fn9116(m, b+2672, b+2256)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
ak:
	bR = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bR
	*(*int64)(unsafe.Add(a, uint32(l0))) = bR
	m.G0 = b + 5104
	return
Y:
	fU = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = fV
	Fn9207(m, b+2672, b+2288)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	fW = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = fX
	lG = *(*float64)(unsafe.Add(a, uint32(b)+3024))
	ai = d + base.I32_trunc_sat_f64_u(lG)
	dC = *(*int32)(unsafe.Add(a, uint32(ai)))
	if uint32(dC) < 3 {
		goto m
	}
	dD = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	if uint32(dD) <= 2 {
		goto m
	}
	dE = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	o = *(*int64)(unsafe.Add(a, uint32(d+dE)+16))
	if o == 0 {
		goto m
	}
	if 18444492273895866367 < uint64(o) {
		goto al
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = o
n:
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	if 1 < uint64(bQ+-1) {
		goto am
	}
	c7 = *(*float64)(unsafe.Add(a, uint32(b)+2640))
	c8 = float64(0)
	if base.F64_gt(c7, c8)|base.F64_lt(c7, c8) != 1 {
		f = e
		goto k
	}
	goto h
Z:
	if n&4398046511104 != 0 {
		aF = b + 2672
		*(*int64)(unsafe.Add(a, uint32(aF)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aF))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto j
m:
	bP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = bP
	goto n
al:
	if o&4398046511104 != 0 {
		aG = b + 2640
		*(*int64)(unsafe.Add(a, uint32(aG)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aG))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto n
am:
	if bQ == 0 {
		f = e
		goto k
	}
	fY = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = fZ
	dF = Fn10003(m, b+2272)
	a = m.M
	if dF == 0 {
		f = e
		goto k
	}
	goto h
ac:
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = ga
	Fn9872(m, b+2944, b+2176)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	goto ad
x:
	gd = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = ge
	Fn10157(m, b+2672, b+2144, 262976, 5500032)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = z
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = bZ
	if z == 0 {
		goto z
	}
	lJ = *(*float64)(unsafe.Add(a, uint32(b)+2944))
	aI = base.I32_trunc_sat_f64_u(lJ)
	if z != 7 {
		goto an
	}
	if aI == 0 {
		goto z
	}
an:
	aj = Fn10114(m, ag, 1)
	a = m.M
	aJ = d + aj
	*(*uint8)(unsafe.Add(a, uint32(aJ)+16)) = uint8(aH)
	*(*float64)(unsafe.Add(a, uint32(aJ)+8)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = base.F64_convert_i32_u(aj)
	dQ = Fn10113(m, dy+5977, aj)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = base.F64_convert_i32_u(dQ)
	aK = base.I32_wrap_i64(z)
	if aK == 81 {
		goto ao
	}
	if aK != 72 {
		goto ap
	}
	dR = *(*int32)(unsafe.Add(a, uint32(d+aI)+12))
	if dR == 0 {
		goto aq
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = b0
	Fn10157(m, b+2848, b+1984, 97256, 5500176)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = b2
	gf = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = gi
	Fn9870(m, b+2880, b+1968, b+1952, b+1936)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
ar:
	gq = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = gr
	e = f
	goto b
ae:
	if bY == 0 {
		goto l
	}
	gb = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = gc
	dO = Fn10003(m, b+2160)
	a = m.M
	if dO == 0 {
		goto l
	}
	goto x
A:
	gM = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = gN
	e = f
	goto b
o:
	X = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = X
	gG = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = gJ
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = X
	Fn9106(m, b+2672, b+2032, b+2016, b+2000)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	gK = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = gL
	goto A
z:
	Fn10017(m, 42, 97192)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = b7
	Fn10157(m, b+2800, b+1872, 97256, 6291888)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = b9
	gC = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = gF
	Fn9870(m, b+2896, b+1856, b+1840, b+1824)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	e = f
	goto b
ao:
	gs = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = gt
	Fn8778(m, b+2608, b+2128)
	a = m.M
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	if 1 < uint64(b4+-1) {
		goto as
	}
	dc = *(*float64)(unsafe.Add(a, uint32(b)+2608))
	dd = float64(0)
	if base.F64_gt(dc, dd)|base.F64_lt(dc, dd) == 1 {
		goto B
	}
	goto o
aq:
	W = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = W
	gj = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = gm
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = W
	Fn8733(m, b+2672, b+1920, b+1904, b+1888)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	gn = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = gp
	goto ar
B:
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = b5
	Fn10157(m, b+2672, b+2096, 97256, 5500248)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = as
	gw = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = gz
	Fn9870(m, b+2672, b+2080, b+2064, b+2048)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	gA = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = gB
	goto A
as:
	if b4 == 0 {
		goto o
	}
	gu = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = gv
	dV = Fn10003(m, b+2112)
	a = m.M
	if dV == 0 {
		goto o
	}
	goto B
af:
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = ha
	Fn10157(m, b+2672, b+1648, 125304, 5500536)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	cg = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = cg
	eb = Fn10129(m, b+1632, 723056, 15)
	a = m.M
	if eb == 0 {
		goto at
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = 37
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = base.F64_convert_i32_u(aO)
	aP = d + aO
	hb = int64(*(*uint8)(unsafe.Add(a, uint32(aP)+16)))
	lN = *(*float64)(unsafe.Add(a, uint32(aP)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = lN
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = hd
	Fn10157(m, b+2672, b+1616, 710344, 5500608)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	ci = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = ci
	Fn9120(m, b+2864, 2)
	a = m.M
	lO = *(*float64)(unsafe.Add(a, uint32(b)+2864))
	J = d + base.I32_trunc_sat_f64_u(lO)
	lP = *(*float64)(unsafe.Add(a, uint32(b)+2880))
	*(*float64)(unsafe.Add(a, uint32(J)+24)) = lP
	he = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*uint8)(unsafe.Add(a, uint32(J)+16)) = uint8(he)
	ed = 1
	*(*uint16)(unsafe.Add(a, uint32(J))) = uint16(ed)
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[49])))
	if aQ != 0 {
		goto au
	}
	ee = Fn10115(m, 726864)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = base.F64_convert_i32_u(ee)
	ck = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = ck
	hf = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = hh
	Fn9394(m, b+2672, b+1600, 2484456, b+1584)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
av:
	hi = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = hl
	Fn10157(m, b+2832, b+1568, 430584, 5500680)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = Z
	hm = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = hr
	Fn9876(m, b+2672, b+1552, b+1536, b+1520, b+1504)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	e = f
	goto b
ag:
	*(*uint16)(unsafe.Add(a, uint32(I)+6)) = uint16(aN)
	goto ah
at:
	aR = 0
	aS = Fn10106(m, aR, 2)
	a = m.M
	h = d + aS
	*(*int32)(unsafe.Add(a, uint32(h))) = aR
	af = base.F64_convert_i32_u(aS)
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = af
	cl = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = cl
	hs = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = hu
	Fn9212(m, b+2672, b+1488, b+1472)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	hv = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = hw
	Fn10157(m, b+2928, b+1456, 430584, 5500752)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = af
	cm = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = cm
	hx = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = hz
	Fn9212(m, b+2672, b+1440, b+1424)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = af
	ak = *(*int32)(unsafe.Add(a, uint32(i)))
	el = *(*int32)(unsafe.Add(a, uint32(h)))
	if el != 0 {
		goto aw
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = base.F64_convert_i32_u(ak)
	aT = d + ak
	cn = int64(*(*uint8)(unsafe.Add(a, uint32(aT)+32)))
	lQ = *(*float64)(unsafe.Add(a, uint32(aT)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = lQ
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cn
	hA = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = hA
	Fn10157(m, b+2672, b+224, 262976, 5500824)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = A
	co = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = co
	if A == 0 {
		goto y
	}
	lR = *(*float64)(unsafe.Add(a, uint32(b)+2880))
	aU = base.I32_trunc_sat_f64_u(lR)
	if A != 7 {
		goto ax
	}
	if aU == 0 {
		goto y
	}
ax:
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = 37
	aV = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*float64)(unsafe.Add(a, uint32(b)+2864)) = base.F64_convert_i32_u(aV)
	aW = d + aV
	cp = int64(*(*uint8)(unsafe.Add(a, uint32(aW)+48)))
	lS = *(*float64)(unsafe.Add(a, uint32(aW)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+2848)) = lS
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = cp
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aa
	hB = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = hD
	Fn9870(m, b+2672, b+208, b+192, b+176)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	hE = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = hF
	if base.I32_wrap_i64(A) != 72 {
		goto ay
	}
	eo = *(*int32)(unsafe.Add(a, uint32(d+aU)+12))
	if eo == 0 {
		goto az
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cq
	Fn10157(m, b+2752, b+96, 111680, 5500896)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	cs = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cs
	hG = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = hJ
	Fn9870(m, b+2784, b+80, b+64, b+48)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
aA:
	hR = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = hS
	e = f
	goto b
au:
	*(*uint16)(unsafe.Add(a, uint32(J)+6)) = uint16(aQ)
	goto av
aw:
	aZ = d + ak
	h1 = int64(*(*uint8)(unsafe.Add(a, uint32(aZ)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = h1
	lT = *(*float64)(unsafe.Add(a, uint32(aZ)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2720)) = lT
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = 0
	eu = *(*int32)(unsafe.Add(a, uint32(h)))
	if eu == 0 {
		e = f
		goto b
	}
	g = float64(0)
aB:
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = g
	if base.F64_gt(g, float64(-1)) == 0 {
		goto C
	}
	if base.F64_lt(g, float64(4.294967296e+09)) == 0 {
		goto C
	}
	j = base.I32_trunc_sat_f64_u(g)
aC:
	if 2147483646 < uint32(j) {
		goto D
	}
	if base.F64_ne(g, base.F64_convert_i32_u(j)) != 0 {
		goto D
	}
	ev = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(ev) <= uint32(j) {
		goto p
	}
	ew = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(ew) <= uint32(j) {
		goto p
	}
	ex = *(*int32)(unsafe.Add(a, uint32(h)+4))
	p = *(*int64)(unsafe.Add(a, uint32(d+ex+j<<3)))
	if p == 0 {
		goto p
	}
	if 18444492273895866367 < uint64(p) {
		goto aD
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = p
q:
	cy = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = cy
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = h8
	if base.I32_wrap_i64(cy) != 0 {
		goto aE
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = af
	cz = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = cz
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = h9
	Fn9424(m, b+2672, b+1376, j)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	ia = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = ib
aE:
	ic = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = id
aF:
	u = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = u
	ie = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = ie
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = g
	eA = *(*int32)(unsafe.Add(a, uint32(h)))
	if u&4294967167 != 67 {
		goto aG
	}
	ig = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ih
	Fn10157(m, b+2672, b+832, 130624, 5500968)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = ab
	ii = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = ii
	if ab == 0 {
		goto E
	}
	de = *(*float64)(unsafe.Add(a, uint32(b)+2912))
	if ab != 7 {
		goto aH
	}
	if base.I32_trunc_sat_f64_u(de) == 0 {
		goto E
	}
aH:
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = ab
	*(*float64)(unsafe.Add(a, uint32(b)+2896)) = de
aI:
	ir = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = is
	Fn10157(m, b+2672, b+784, 130624, 5501112)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cC
	it = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = iu
	Fn9878(m, b+2672, b+768, b+752)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = ac
	iv = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = iv
	if ac == 0 {
		goto F
	}
	df = *(*float64)(unsafe.Add(a, uint32(b)+2896))
	if ac != 7 {
		goto aJ
	}
	if base.I32_trunc_sat_f64_u(df) == 0 {
		goto F
	}
aJ:
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = ac
	*(*float64)(unsafe.Add(a, uint32(b)+2880)) = df
aK:
	jg = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = jh
	Fn10157(m, b+2672, b+512, 130624, 5501184)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cI
	ji = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = jj
	Fn9878(m, b+2672, b+496, b+480)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	jk = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = jl
c:
	lb = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = lb
	lc = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = lc
	if base.F64_ne(g, base.F64_add(base.F64_convert_i32_u(eA), float64(-1))) != 0 {
		goto G
	}
	ld = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ld
	le = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = le
	Fn10157(m, b+2672, b+464, 262976, 5501544)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = B
	cY = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = cY
	if B == 0 {
		goto H
	}
	l8 = *(*float64)(unsafe.Add(a, uint32(b)+2896))
	bJ = base.I32_trunc_sat_f64_u(l8)
	if B != 7 {
		goto aL
	}
	if bJ == 0 {
		goto H
	}
aL:
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = 37
	bK = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*float64)(unsafe.Add(a, uint32(b)+2880)) = base.F64_convert_i32_u(bK)
	bL = d + bK
	cZ = int64(*(*uint8)(unsafe.Add(a, uint32(bL)+48)))
	l9 = *(*float64)(unsafe.Add(a, uint32(bL)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+2864)) = l9
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = cZ
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ae
	lf = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = lf
	lg = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = lg
	lh = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = lh
	Fn9870(m, b+2672, b+448, b+432, b+416)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	li = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = li
	lj = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = lj
	if base.I32_wrap_i64(B) != 72 {
		goto aM
	}
	fF = *(*int32)(unsafe.Add(a, uint32(d+bJ)+12))
	if fF == 0 {
		goto aN
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c0
	Fn10157(m, b+2672, b+336, 111680, 5501616)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = av
	lk = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = lk
	ll = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ll
	lm = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = lm
	ln = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ln
	Fn9870(m, b+2672, b+320, b+304, b+288)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	lo = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = lo
	lp = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = lp
aO:
	lx = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = lx
	ly = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = ly
G:
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = 1
	az = base.F64_add(g, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = az
	fL = *(*int32)(unsafe.Add(a, uint32(h)))
	if base.F64_lt(az, base.F64_convert_i32_u(fL)) == 0 {
		e = f
		goto b
	}
	g = az
	goto aB
ay:
	cv = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cv
	Fn10157(m, b+2688, b+160, 111680, 6291960)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	hT = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = hY
	Fn9870(m, b+2672, b+144, b+128, b+112)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = h0
	e = f
	goto b
az:
	K = Fn10049(m, aD, 72)
	a = m.M
	L = d + K
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = 2
	aX = 16
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = K + aX
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(L))) = aY
	hK = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = hL
	Fn10109(m, K, aY, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = base.F64_convert_i32_u(K)
	cu = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cu
	hM = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b))) = hO
	Fn9301(m, b+2672, b+aX, b)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	hP = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = hQ
	goto aA
C:
	if base.F64_gt(g, float64(0)) != 0 {
		goto aP
	}
	a0 = 0
aQ:
	j = a0
	goto aC
aP:
	a0 = -1
	goto aQ
p:
	cx = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = cx
	goto q
D:
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = h5
	Fn9290(m, b+2672, b+1408, b+1392)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = h7
	goto aF
aD:
	if p&4398046511104 != 0 {
		a1 = b + 2672
		*(*int64)(unsafe.Add(a, uint32(a1)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(a1))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto q
d:
	au = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	if au == 0 {
		goto I
	}
	dl = *(*float64)(unsafe.Add(a, uint32(b)+2896))
	if au != 7 {
		goto aR
	}
	if base.I32_trunc_sat_f64_u(dl) == 0 {
		goto I
	}
aR:
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = au
	*(*float64)(unsafe.Add(a, uint32(b)+2880)) = dl
aS:
	kK = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = kK
	kL = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = kL
	Fn10157(m, b+2672, b+960, 611128, 5501472)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	cU = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = cU
	kM = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = kM
	bF = base.I32_wrap_i64(cU)
	if bF != 72 {
		goto aT
	}
	if u != 1 {
		goto r
	}
	H = *(*float64)(unsafe.Add(a, uint32(b)+2704))
	if base.F64_gt(H, float64(-1)) == 0 {
		goto J
	}
	if base.F64_lt(H, float64(4.294967296e+09)) == 0 {
		goto J
	}
	l = base.I32_trunc_sat_f64_u(H)
aU:
	if 2147483646 < uint32(l) {
		goto K
	}
	if base.F64_ne(H, base.F64_convert_i32_u(l)) != 0 {
		goto K
	}
	l7 = *(*float64)(unsafe.Add(a, uint32(b)+2912))
	bH = base.I32_trunc_sat_f64_u(l7)
	ar = d + bH
	fv = *(*int32)(unsafe.Add(a, uint32(ar)))
	if uint32(fv) <= uint32(l) {
		goto s
	}
	fw = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	if uint32(fw) <= uint32(l) {
		goto s
	}
	fx = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	r = *(*int64)(unsafe.Add(a, uint32(d+fx+l<<3)))
	if r == 0 {
		goto s
	}
	if 18444492273895866367 < uint64(r) {
		goto aV
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = r
t:
	cW = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = cW
	k5 = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = k5
	if base.I32_wrap_i64(cW) != 0 {
		goto aW
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = base.F64_convert_i32_u(bH)
	cX = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cX
	k6 = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = k6
	Fn9424(m, b+2672, b+848, l)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	k7 = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = k7
	k8 = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = k8
aW:
	k9 = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = k9
	la = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = la
	goto c
e:
	cO = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = cO
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = jQ
	if base.I32_wrap_i64(cO) != 0 {
		goto aX
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = base.F64_convert_i32_u(bm)
	cP = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = cP
	jR = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = jR
	Fn9424(m, b+2672, b+1200, k)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	jS = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = jS
	jT = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = jT
aX:
	jU = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = jV
	goto d
u:
	cN = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = cN
	goto e
aY:
	Fn10017(m, 42, 96824)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	Fn10017(m, 42, 96824)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	Fn10017(m, 42, 96824)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	jm = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = jn
	Fn10157(m, b+2672, b+1360, 611128, 5501256)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = ad
	jo = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = jo
	if ad == 0 {
		goto L
	}
	dk = *(*float64)(unsafe.Add(a, uint32(b)+2912))
	if ad != 7 {
		goto a1
	}
	if base.I32_trunc_sat_f64_u(dk) == 0 {
		goto L
	}
a1:
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = ad
	*(*float64)(unsafe.Add(a, uint32(b)+2896)) = dk
a2:
	jv = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = jv
	jw = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = jw
	Fn10157(m, b+2672, b+1312, 611128, 5501400)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	cM = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = cM
	jx = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = jx
	bk = base.I32_wrap_i64(cM)
	if bk != 72 {
		goto a3
	}
	if u != 1 {
		goto v
	}
	lY = *(*float64)(unsafe.Add(a, uint32(b)+2912))
	E = *(*float64)(unsafe.Add(a, uint32(b)+2704))
	if base.F64_gt(E, float64(-1)) == 0 {
		goto M
	}
	if base.F64_lt(E, float64(4.294967296e+09)) == 0 {
		goto M
	}
	k = base.I32_trunc_sat_f64_u(E)
a4:
	if 2147483646 < uint32(k) {
		goto N
	}
	if base.F64_ne(E, base.F64_convert_i32_u(k)) != 0 {
		goto N
	}
	bm = base.I32_trunc_sat_f64_u(lY)
	ao = d + bm
	e3 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if uint32(e3) <= uint32(k) {
		goto u
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	if uint32(e4) <= uint32(k) {
		goto u
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	q = *(*int64)(unsafe.Add(a, uint32(d+e5+k<<3)))
	if q == 0 {
		goto u
	}
	if 18444492273895866367 < uint64(q) {
		goto a5
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = q
	goto e
E:
	ij = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = ik
	Fn9120(m, b+2672, 2)
	a = m.M
	il = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = il
	im = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = im
	eC = *(*int32)(unsafe.Add(a, uint32(b)+2888))
	if eC == 0 {
		goto a0
	}
	in = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = in
	io = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = iq
	Fn9166(m, b+2672, b+816, 130624, b+800, 5501040, 1)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	cA = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = cA
	goto aI
F:
	iw = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = iz
	a2 = 0
	a3 = 2
	a4 = Fn10106(m, a2, a3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+a4))) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = 72
	dg = base.F64_convert_i32_u(a4)
	*(*float64)(unsafe.Add(a, uint32(b)+2832)) = dg
	Fn9120(m, b+2672, a3)
	a = m.M
	iA = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = iB
	dh = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	N = d + base.I32_trunc_sat_f64_u(dh)
	eG = 72
	*(*uint8)(unsafe.Add(a, uint32(N)+16)) = uint8(eG)
	*(*float64)(unsafe.Add(a, uint32(N)+24)) = dg
	eH = 1
	*(*uint16)(unsafe.Add(a, uint32(N))) = uint16(eH)
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[50])))
	if a5 != 0 {
		goto a6
	}
	eI = Fn10115(m, 726888)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = base.F64_convert_i32_u(eI)
	cE = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cE
	iC = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = iE
	Fn9394(m, b+2672, b+736, 2484528, b+720)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
a7:
	cF = int64(*(*uint32)(unsafe.Add(a, uint32(b)+2872)))
	eK = *(*int32)(unsafe.Add(a, uint32(b)+2856))
	if eK != 1 {
		goto a8
	}
	al = base.I32_wrap_i64(cF)
	if al == 72 {
		goto a9
	}
	if al == 81 {
		goto ba
	}
	if al != 0 {
		goto bb
	}
	Fn10017(m, 42, 96824)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	*(*uint16)(unsafe.Add(a, uint32(N)+6)) = uint16(a5)
	goto a7
f:
	cG = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = cG
	goto aK
a8:
	if cF == 0 {
		goto aZ
	}
	ja = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = jd
	je = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = je
	jf = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = jf
	Fn9292(m, b+2736, b+704, b+688, b+672)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	w = b + 2736
	goto f
bb:
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = i9
	Fn9292(m, b+2768, b+560, b+544, b+528)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	w = b + 2768
	goto f
ba:
	iT = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	if iT == 1 {
		s = dh
		goto bc
	}
	eN = *(*int32)(unsafe.Add(a, uint32(b)+2808))
	if eN != 1 {
		goto bd
	}
	iU = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = iV
be:
	lV = *(*float64)(unsafe.Add(a, uint32(b)+2672))
	s = lV
bc:
	D = *(*float64)(unsafe.Add(a, uint32(b)+2848))
	if base.F64_gt(D, float64(-1)) == 0 {
		goto O
	}
	if base.F64_lt(D, float64(4.294967296e+09)) == 0 {
		goto O
	}
	P = base.I32_trunc_sat_f64_u(D)
bf:
	if base.F64_ne(D, base.F64_convert_i32_u(P)) != 0 {
		goto P
	}
	lW = *(*float64)(unsafe.Add(a, uint32(b)+2864))
	a8 = d + base.I32_trunc_sat_f64_u(lW)
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if a9 != -1 {
		bg = a9
		goto bg
	}
	iY = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = iZ
	am = b + 640
	eP = 0
	eQ = m.G0
	v = eQ - 16
	m.G0 = v
	ba = *(*int32)(unsafe.Add(a, _consts[4]))
	lX = *(*float64)(unsafe.Add(a, uint32(am)))
	bb = ba + base.I32_trunc_sat_f64_u(lX)
	eR = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	eS = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	eT = *(*int32)(unsafe.Add(a, uint32(eR-eS+ba)))
	if eT&2147483647 == 2147483646 {
		bf = eP
		goto bh
	}
	i0 = *(*int64)(unsafe.Add(a, uint32(am)+8))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(am)))
	*(*int64)(unsafe.Add(a, uint32(v))) = i1
	bc = Fn9061(m, v)
	a = m.M
	bd = 0
	if bd < bc {
		goto bi
	}
	be = bd
bj:
	bf = be
bh:
	m.G0 = v + 16
	bg = bf
bg:
	if uint32(bg) <= uint32(P) {
		goto P
	}
	eU = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	if base.F64_lt(base.F64_abs(s), float64(9.223372036854776e+18)) == 0 {
		goto bk
	}
	bi = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(s))
bl:
	*(*uint8)(unsafe.Add(a, uint32(d+eU+P)+4)) = uint8(bi)
P:
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = i3
	w = b + 2768
	goto f
a9:
	lU = *(*float64)(unsafe.Add(a, uint32(b)+2864))
	C = *(*float64)(unsafe.Add(a, uint32(b)+2848))
	if base.F64_gt(C, float64(-1)) == 0 {
		goto Q
	}
	if base.F64_lt(C, float64(4.294967296e+09)) == 0 {
		goto Q
	}
	O = base.I32_trunc_sat_f64_u(C)
bm:
	if 2147483646 < uint32(O) {
		goto R
	}
	if base.F64_ne(C, base.F64_convert_i32_u(O)) != 0 {
		goto R
	}
	iF = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = iG
	Fn10112(m, base.I32_trunc_sat_f64_u(lU), O, b+576)
	a = m.M
	iH = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = iI
bn:
	iR = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = iS
	w = b + 2768
	goto f
Q:
	if base.F64_gt(C, float64(0)) != 0 {
		goto bo
	}
	a6 = 0
bp:
	O = a6
	goto bm
bo:
	a6 = -1
	goto bp
R:
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = iO
	Fn9292(m, b+2672, b+624, b+608, b+592)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	iP = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = iQ
	goto bn
bd:
	iW = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = iX
	Fn9062(m, b+2672, b+656)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	goto be
O:
	if base.F64_gt(D, float64(0)) != 0 {
		goto bq
	}
	a7 = 0
br:
	P = a7
	goto bf
bq:
	a7 = -1
	goto br
bi:
	be = bc
	goto bj
bk:
	if 9218868437227405311 < base.I64_reinterpret_f64(s)&9223372036854775807 {
		bh = 0
		goto bs
	}
	di = float64(4.294967296e+09)
	ax = base.F64_copysign(base.F64_sub(s, base.F64_mul(base.F64_trunc(base.F64_mul(s, float64(2.3283064365386963e-10))), di)), s)
	if base.F64_lt(ax, float64(0)) != 0 {
		goto bt
	}
	dj = ax
bu:
	bh = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dj))
bs:
	bi = bh
	goto bl
bt:
	dj = base.F64_add(ax, di)
	goto bu
L:
	jp = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = jp
	jq = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = jq
	an = 0
	bj = Fn10106(m, an, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+bj))) = an
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+2864)) = base.F64_convert_i32_u(bj)
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+2888))
	if e0 == an {
		goto aY
	}
	jr = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = jr
	js = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = ju
	Fn9166(m, b+2672, b+1344, 611128, b+1328, 5501328, 1)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	cK = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = cK
	goto a2
v:
	jK = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = jK
	jL = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = jN
	Fn9878(m, b+2672, b+1264, b+1248)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	jO = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = jP
	goto d
a3:
	if u != 1 {
		goto v
	}
	if bk&-129 != 67 {
		goto v
	}
	jE = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = jG
	jH = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = jH
	Fn9060(m, b+2672, b+1296, b+1280)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	jI = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = jJ
	goto d
M:
	if base.F64_gt(E, float64(0)) != 0 {
		goto bv
	}
	bl = 0
bw:
	k = bl
	goto a4
bv:
	bl = -1
	goto bw
N:
	jy = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = jy
	jz = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = jA
	jB = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = jB
	Fn9878(m, b+2672, b+1232, b+1216)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	jC = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = jC
	jD = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = jD
	goto d
a5:
	if q&4398046511104 != 0 {
		bn = b + 2672
		*(*int64)(unsafe.Add(a, uint32(bn)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bn))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto e
s:
	cV = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = cV
	goto t
bx:
	Fn10017(m, 42, 96824)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	jW = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = jW
	jX = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = jX
	jY = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = jY
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = jZ
	bo = 0
	bp = 2
	bq = Fn10106(m, bo, bp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+bq))) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = 72
	dm = base.F64_convert_i32_u(bq)
	*(*float64)(unsafe.Add(a, uint32(b)+2832)) = dm
	Fn9120(m, b+2672, bp)
	a = m.M
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = j0
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = j1
	dn = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	Q = d + base.I32_trunc_sat_f64_u(dn)
	fd = 72
	*(*uint8)(unsafe.Add(a, uint32(Q)+16)) = uint8(fd)
	*(*float64)(unsafe.Add(a, uint32(Q)+24)) = dm
	fe = 1
	*(*uint16)(unsafe.Add(a, uint32(Q))) = uint16(fe)
	br = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[51])))
	if br != 0 {
		goto by
	}
	ff = Fn10115(m, 726912)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = base.F64_convert_i32_u(ff)
	cQ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cQ
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = j2
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = j3
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = j4
	Fn9394(m, b+2672, b+1184, 2484600, b+1168)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
bz:
	cR = int64(*(*uint32)(unsafe.Add(a, uint32(b)+2872)))
	fh = *(*int32)(unsafe.Add(a, uint32(b)+2856))
	if fh != 1 {
		goto bA
	}
	ap = base.I32_wrap_i64(cR)
	if ap == 72 {
		goto bB
	}
	if ap == 81 {
		goto bC
	}
	if ap != 0 {
		goto bD
	}
	Fn10017(m, 42, 96824)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
by:
	*(*uint16)(unsafe.Add(a, uint32(Q)+6)) = uint16(br)
	goto bz
g:
	cS = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = cS
	goto aS
bA:
	if cR == 0 {
		goto bx
	}
	kC = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = kC
	kD = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = kD
	kE = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = kE
	kF = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = kF
	kG = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = kG
	kH = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = kH
	Fn9292(m, b+2672, b+1152, b+1136, b+1120)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	kI = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = kI
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = kJ
	y = b + 2736
	goto g
bD:
	ku = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ku
	kv = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = kv
	kw = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = kw
	kx = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = kx
	ky = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = kz
	Fn9292(m, b+2672, b+1008, b+992, b+976)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	kA = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = kA
	kB = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = kB
	y = b + 2768
	goto g
bC:
	kj = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	if kj == 1 {
		t = dn
		goto bE
	}
	fk = *(*int32)(unsafe.Add(a, uint32(b)+2808))
	if fk != 1 {
		goto bF
	}
	kk = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = kk
	kl = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = kl
bG:
	l4 = *(*float64)(unsafe.Add(a, uint32(b)+2672))
	t = l4
bE:
	G = *(*float64)(unsafe.Add(a, uint32(b)+2848))
	if base.F64_gt(G, float64(-1)) == 0 {
		goto S
	}
	if base.F64_lt(G, float64(4.294967296e+09)) == 0 {
		goto S
	}
	S = base.I32_trunc_sat_f64_u(G)
bH:
	if base.F64_ne(G, base.F64_convert_i32_u(S)) != 0 {
		goto T
	}
	l5 = *(*float64)(unsafe.Add(a, uint32(b)+2864))
	bu = d + base.I32_trunc_sat_f64_u(l5)
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	if bv != -1 {
		bC = bv
		goto bI
	}
	ko = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ko
	kp = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = kp
	aq = b + 1088
	fm = 0
	fn = m.G0
	x = fn - 16
	m.G0 = x
	bw = *(*int32)(unsafe.Add(a, _consts[4]))
	l6 = *(*float64)(unsafe.Add(a, uint32(aq)))
	bx = bw + base.I32_trunc_sat_f64_u(l6)
	fo = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	fp = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	fq = *(*int32)(unsafe.Add(a, uint32(fo-fp+bw)))
	if fq&2147483647 == 2147483646 {
		bB = fm
		goto bJ
	}
	kq = *(*int64)(unsafe.Add(a, uint32(aq)+8))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = kq
	kr = *(*int64)(unsafe.Add(a, uint32(aq)))
	*(*int64)(unsafe.Add(a, uint32(x))) = kr
	by = Fn9061(m, x)
	a = m.M
	bz = 0
	if bz < by {
		goto bK
	}
	bA = bz
bL:
	bB = bA
bJ:
	m.G0 = x + 16
	bC = bB
bI:
	if uint32(bC) <= uint32(S) {
		goto T
	}
	fr = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	if base.F64_lt(base.F64_abs(t), float64(9.223372036854776e+18)) == 0 {
		goto bM
	}
	bE = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(t))
bN:
	*(*uint8)(unsafe.Add(a, uint32(d+fr+S)+4)) = uint8(bE)
T:
	ks = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = ks
	kt = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = kt
	y = b + 2768
	goto g
bB:
	lZ = *(*float64)(unsafe.Add(a, uint32(b)+2864))
	F = *(*float64)(unsafe.Add(a, uint32(b)+2848))
	if base.F64_gt(F, float64(-1)) == 0 {
		goto U
	}
	if base.F64_lt(F, float64(4.294967296e+09)) == 0 {
		goto U
	}
	R = base.I32_trunc_sat_f64_u(F)
bO:
	if 2147483646 < uint32(R) {
		goto V
	}
	if base.F64_ne(F, base.F64_convert_i32_u(R)) != 0 {
		goto V
	}
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = j5
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = j6
	Fn10112(m, base.I32_trunc_sat_f64_u(lZ), R, b+1024)
	a = m.M
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = j7
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = j8
bP:
	kh = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = kh
	ki = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = ki
	y = b + 2768
	goto g
U:
	if base.F64_gt(F, float64(0)) != 0 {
		goto bQ
	}
	bs = 0
bR:
	R = bs
	goto bO
bQ:
	bs = -1
	goto bR
V:
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = j9
	ka = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = kb
	kc = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = kc
	kd = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = kd
	ke = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ke
	Fn9292(m, b+2672, b+1072, b+1056, b+1040)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	kf = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = kf
	kg = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = kg
	goto bP
bF:
	km = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = km
	kn = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = kn
	Fn9062(m, b+2672, b+1104)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	goto bG
S:
	if base.F64_gt(G, float64(0)) != 0 {
		goto bS
	}
	bt = 0
bT:
	S = bt
	goto bH
bS:
	bt = -1
	goto bT
bK:
	bA = by
	goto bL
bM:
	if 9218868437227405311 < base.I64_reinterpret_f64(t)&9223372036854775807 {
		bD = 0
		goto bU
	}
	do = float64(4.294967296e+09)
	ay = base.F64_copysign(base.F64_sub(t, base.F64_mul(base.F64_trunc(base.F64_mul(t, float64(2.3283064365386963e-10))), do)), t)
	if base.F64_lt(ay, float64(0)) != 0 {
		goto bV
	}
	dp = ay
bW:
	bD = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dp))
bU:
	bE = bD
	goto bN
bV:
	dp = base.F64_add(ay, do)
	goto bW
r:
	kZ = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = kZ
	k0 = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = k0
	k1 = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = k1
	k2 = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = k2
	Fn9878(m, b+2672, b+912, b+896)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	k3 = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = k3
	k4 = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = k4
	goto c
aT:
	if bF&-129 != 67 {
		goto r
	}
	if u != 1 {
		goto r
	}
	kT = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = kT
	kU = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = kU
	kV = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = kV
	kW = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = kW
	Fn9060(m, b+2672, b+944, b+928)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	kX = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = kX
	kY = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = kY
	goto c
J:
	if base.F64_gt(H, float64(0)) != 0 {
		goto bX
	}
	bG = 0
bY:
	l = bG
	goto aU
bX:
	bG = -1
	goto bY
K:
	kN = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = kN
	kO = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = kO
	kP = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = kP
	kQ = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = kQ
	Fn9878(m, b+2672, b+880, b+864)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	kR = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = kR
	kS = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = kS
	goto c
aV:
	if r&4398046511104 != 0 {
		bI = b + 2672
		*(*int64)(unsafe.Add(a, uint32(bI)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bI))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto t
H:
	goto ai
aM:
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c3
	Fn10157(m, b+2672, b+400, 111680, 6292032)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c5
	lz = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = lz
	lA = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = lA
	lB = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = lB
	lC = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = lC
	Fn9870(m, b+2672, b+384, b+368, b+352)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	lD = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = lD
	lE = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = lE
	goto G
aN:
	T = Fn10049(m, aD, 72)
	a = m.M
	U = d + T
	*(*int64)(unsafe.Add(a, uint32(U)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = T + 16
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(U))) = bM
	lq = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = lq
	lr = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = lr
	Fn10109(m, T, bM, b+272)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = base.F64_convert_i32_u(T)
	c2 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c2
	ls = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ls
	lt = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = lt
	lu = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = lu
	Fn9301(m, b+2672, b+256, b+240)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	lv = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = lv
	lw = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = lw
	goto aO
}
func Fn5812(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var dI, a, dJ, dK, B, dL, f, u, C, dM, dN, dO, dP, X, D, g int32
	var Y, dQ, dR, dS, E, dT, dU, dV, Z, dW, dX, v, p, dY, aa, dZ int32
	var d0, ab, F, d1, d2, d3, d4, d5, d6, G, d7, d8, d9, ac, H, d int32
	var ad, ea, eb, ec, I, ed, ee, ef, ae, eg, eh, e, ei, ej, ek, el int32
	var em, en, eo, ep, eq, er, es, et, eu, ev, ew, ex, ey, ez, eA, eB int32
	var eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR int32
	var eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7 int32
	var e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn int32
	var fo, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD int32
	var fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO, fP, fQ, fR, fS, fT int32
	var fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8, f9 int32
	var af, ga, w, gb, x, gc int32
	var c, ag, ah, ai, aj, gd, ge, gf, gg, ak, al, gh, gi, gj, gk, am int64
	var h, gl, gm, gn, gp, i, an, ao, gq, gr, ap, aq, gs, ar, gt, gu int64
	var J, as, at, gv, gw, au, av, K, aw, gx, gy, gz, gA, gB, y, j int64
	var ax, ay, az, gC, gD, aA, aB, gE, gF, gG, aC, L, gH, aD, gI, gJ int64
	var aE, N, O, gK, gL, gM, gN, aF, aG, aH, gO, gP, gQ, gR, k, gS int64
	var gT, gU, gV, l, aI, aJ, gW, gX, aK, aL, gY, aM, gZ, aN, aO, g0 int64
	var g1, aP, aQ, aR, g2, g3, g4, g5, n, aS, aT, aU, aV, g6, P, g7 int64
	var g8, g9, ha, hb, hc, hd, he, hf, hg, aW, hh, hi, o, aX, aY, aZ int64
	var a0, hj, Q, hk, hl, hm, hn, ho, hp, a1, a2, a3, a4, z, hq, hr int64
	var hs, ht, hu, hv, hw, hx, hy, hz, hA, hB, hC, hD, a5, hE, hF, a6 int64
	var a7, a8, a9, hG, hH, hI, hJ, hK, hL, hM, hN, hO, hP, hQ, hR, hS int64
	var hT, ba, bb, hU, hV, hW, hX, A, hY, hZ, h0, h1, h2, h3, h4, bc int64
	var bd, be, bf, h5, h6, h7, h8, bg, bh, h9, ia, bi, bj, bk, bl, bm int64
	var bn, bo, ib, ic, id, ie, bp, bq, br, bs, bt, bu, bv, ig, ih, ii int64
	var ij, bw, ik, il, bx, by, bz, bA, im, in, io, ip, bB, bC, bD, bE int64
	var bF, bG, iq, ir, is, it, iu, iv, iw, ix, bH, bI, bJ, bK, bL, bM int64
	var iy, iz, iA, iB, iC, iD, bN, bO, bP, bQ, iE, iF, iG, iH, iI, iJ int64
	var bR, bS, R, bT, bU, bV, bW, iK, iL, bX, bY, bZ, b0, b1, b2, b3 int64
	var b4, iM, iN, b5, iO, iP, iQ, iR, b6, b7, b8, b9, ca, cb, iS, iT int64
	var cc, cd, iU, iV, iW, iX, iY, iZ, i0, i1, ce, cf, cg, ch, ci, cj int64
	var ck, cl, i2, i3, cm, i4, i5, i6, i7, cn, co, cp, cq, cr, cs, ct int64
	var cu, cv, cw, i8, i9, ja, jb, jc, jd, je, jf, jg, jh, ji, jj, cx int64
	var cy, cz, cA, cB, cC, jk, jl, cD, cE, cF, cG, jm, jn, jo, jp, jq int64
	var jr, js, jt, cH, cI, cJ, cK, ju, jv, cL, jw, jx, jy, jz, cM, cN int64
	var S, jA, jB, jC, jD, jE, cO, cP, cQ, cR, cS, cT, cU, jF, jG, jH int64
	var cV, cW, jI, jJ, cX, jK, jL, cY, cZ, c0, c1, jM, jN, jO, jP, c2 int64
	var c3, c4, c5, jQ, jR, jS, jT, jU, jV, jW, jX, c6, c7, c8, c9, jY int64
	var jZ, j0, j1, da, j2, j3, q, j4, j5, j6, T, j7, j8, j9, db int64
	var ka, kb, dc, kc, U, dd, kd, ke, kf, kg, kh, V, de, ki, df, dg float64
	var dh, di, r, dj, dk, s, dl, dm, kj, dn, do, dp, dq, dr, ds, kk float64
	var dt, du, dv, dw, dx, dy, dz, dA, dB, dC, kl, dD, dE, dF, dG, t float64
	var km, W, kn, dH float64
	dI = m.G0
	a = dI - 5728
	m.G0 = a
	if 33030144 <= uint32(a+3664) {
		goto A
	}
	dJ = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(dJ-(a+3664)) < 131073 {
		goto A
	}
	Fn8678(m, a+3664)
	b = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
A:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3640)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3632)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3624)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3616)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3608)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3600)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3592)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3584)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3576)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3568)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3560)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3552)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3544)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3536)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3528)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3520)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3512)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3504)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3496)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3488)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3480)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3472)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3464)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3456)) = c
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
	B = Fn10114(m, l1, 1)
	b = m.M
	ag = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+3184)) = c
	ah = 7
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = c
	ai = 4680774931070320640
	*(*int64)(unsafe.Add(b, uint32(a)+3200)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = c
	Fn8869(m, a+3648, a+2752, a+2736, a+2720)
	b = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, _consts[4]))
	u = B + f
	ka = *(*float64)(unsafe.Add(b, uint32(a)+3648))
	*(*float64)(unsafe.Add(b, uint32(u)+8)) = ka
	aj = *(*int64)(unsafe.Add(b, uint32(a)+3656))
	*(*uint8)(unsafe.Add(b, uint32(u)+16)) = uint8(aj)
	if uint32(base.I32_wrap_i64(aj)) < 3 {
		goto Q
	}
	Fn10056(m, B)
	b = m.M
Q:
	C = *(*int32)(unsafe.Add(b, _consts[5]))
	dM = Fn10113(m, C+8426, B)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+3640)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+3632)) = base.F64_convert_i32_u(dM)
	gd = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = gd
	ge = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = ge
	Fn10157(m, a+3616, a+2704, 127048, 5063784)
	b = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	gf = *(*int64)(unsafe.Add(b, uint32(a)+3624))
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = gf
	gg = *(*int64)(unsafe.Add(b, uint32(a)+3616))
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = gg
	Fn10157(m, a+3600, a+2688, 622128, 5063856)
	b = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	ak = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3584)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+3592)) = ak
	kb = *(*float64)(unsafe.Add(b, uint32(a)+3600))
	al = int64(*(*uint32)(unsafe.Add(b, uint32(a)+3608)))
	if al == 72 {
		goto R
	}
	gh = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = gh
	gi = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = gi
	Fn9115(m, a+3584, a+2672)
	b = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	gj = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = gj
	gk = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = gk
	Fn10116(m, a+2656)
	b = m.M
R:
	X = base.I32_trunc_sat_f64_u(kb)
	D = f + X
	am = 0
	dc = float64(0)
	g = 0
S:
	if al != 72 {
		goto T
	}
	Y = *(*int32)(unsafe.Add(b, uint32(D)))
	if Y <= g {
		goto B
	}
	if uint32(Y) <= uint32(g) {
		goto g
	}
	dQ = *(*int32)(unsafe.Add(b, uint32(D)+8))
	if uint32(dQ) <= uint32(g) {
		goto g
	}
	dR = *(*int32)(unsafe.Add(b, uint32(D)+4))
	h = *(*int64)(unsafe.Add(b, uint32(f+dR+g<<3)))
	if h == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(h) {
		goto U
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53]))) = h
h:
	aq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+3560)) = aq
	gs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+3552)) = gs
	if base.I32_wrap_i64(aq) != 0 {
		goto V
	}
	*(*float64)(unsafe.Add(b, uint32(a)+3152)) = base.F64_convert_i32_u(X)
	ar = 72
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = ar
	gt = *(*int64)(unsafe.Add(b, uint32(a)+3152))
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = gt
	Fn9424(m, a+3552, a+2608, g)
	b = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
V:
	v = g + 1
i:
	gu = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+3568)) = gu
	J = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3552)) = J
	as = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+3560)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+3576)) = as
	p = base.I32_wrap_i64(as)
	if uint32(p+-80) < 12 {
		ax = J
		goto C
	}
	kd = *(*float64)(unsafe.Add(b, uint32(a)+3568))
	at = 0
	if p == 72 {
		y = at
		goto j
	}
	if p == 195 {
		y = at
		goto j
	}
	gv = *(*int64)(unsafe.Add(b, uint32(a)+3568))
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = gv
	gw = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = gw
	Fn9115(m, a+5712, a+2592)
	b = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+3560)) = au
	av = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+3552)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = au
	Fn10116(m, a+2576)
	b = m.M
	ke = *(*float64)(unsafe.Add(b, uint32(a)+3552))
	aa = base.I32_trunc_sat_f64_u(ke)
	K = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	aw = K & 4294967295
	if aw != 0 {
		goto W
	}
	if aa == 0 {
		y = K
		goto j
	}
W:
	gx = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = gx
	gy = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = gy
	Fn8912(m, a+5712, a+2544)
	b = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	gz = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = gz
	gA = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = gA
	Fn9207(m, a+5712, a+2528)
	b = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	gB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	kf = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	G = base.B2i32(aw == 0) | base.B2i32(aa != 0)
	N = gB
	V = kf
	O = K
D:
	*(*int64)(unsafe.Add(b, uint32(a)+3544)) = N
	*(*float64)(unsafe.Add(b, uint32(a)+3536)) = V
	if O != 0 {
		goto X
	}
	if G == 0 {
		goto Y
	}
X:
	Fn10117(m)
	b = m.M
	gK = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = gK
	gL = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = gL
	Fn9116(m, a+5712, a+2448)
	b = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
Y:
	gM = *(*int64)(unsafe.Add(b, uint32(a)+3536))
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = gM
	gN = *(*int64)(unsafe.Add(b, uint32(a)+3544))
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = gN
	Fn10157(m, a+5712, a+2432, 622176, 5063928)
	b = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	aF = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3504)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+3512)) = aF
	aG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+3528)) = aG
	de = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*float64)(unsafe.Add(b, uint32(a)+3520)) = de
	aH = aG & 4294967295
	if aH == 72 {
		goto Z
	}
	gO = *(*int64)(unsafe.Add(b, uint32(a)+3528))
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = gO
	gP = *(*int64)(unsafe.Add(b, uint32(a)+3520))
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = gP
	Fn9115(m, a+3504, a+2416)
	b = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	gQ = *(*int64)(unsafe.Add(b, uint32(a)+3512))
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = gQ
	gR = *(*int64)(unsafe.Add(b, uint32(a)+3504))
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = gR
	Fn10116(m, a+2400)
	b = m.M
Z:
	ac = base.I32_trunc_sat_f64_u(de)
	H = f + ac
	d = 0
b:
	if aH != 72 {
		goto aa
	}
	ad = *(*int32)(unsafe.Add(b, uint32(H)))
	if ad <= d {
		goto k
	}
	if uint32(ad) <= uint32(d) {
		goto l
	}
	ea = *(*int32)(unsafe.Add(b, uint32(H)+8))
	if uint32(ea) <= uint32(d) {
		goto l
	}
	eb = *(*int32)(unsafe.Add(b, uint32(H)+4))
	k = *(*int64)(unsafe.Add(b, uint32(f+eb+d<<3)))
	if k == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(k) {
		goto ab
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53]))) = k
m:
	aL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+3480)) = aL
	gY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+3472)) = gY
	if base.I32_wrap_i64(aL) != 0 {
		goto ac
	}
	*(*float64)(unsafe.Add(b, uint32(a)+3072)) = base.F64_convert_i32_u(ac)
	aM = 72
	*(*int64)(unsafe.Add(b, uint32(a)+3080)) = aM
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = aM
	gZ = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = gZ
	Fn9424(m, a+3472, a+2352, d)
	b = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
ac:
	e = d + 1
n:
	aN = *(*int64)(unsafe.Add(b, uint32(a)+3480))
	*(*int64)(unsafe.Add(b, uint32(a)+3496)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(a)+3472))
	*(*int64)(unsafe.Add(b, uint32(a)+3488)) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+3456)) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+3464)) = aN
	g0 = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = g0
	g1 = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = g1
	Fn10157(m, a+5712, a+2336, 482320, 5064000)
	b = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+3480)) = aP
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+3472)) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = aP
	Fn10157(m, a+3440, a+2320, 670856, 5064072)
	b = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(b, uint32(a)+3448))
	if 1 < uint64(aR+-1) {
		goto ad
	}
	dh = *(*float64)(unsafe.Add(b, uint32(a)+3440))
	di = float64(0)
	if base.F64_gt(dh, di)|base.F64_lt(dh, di) == 1 {
		goto E
	}
c:
	iC = *(*int64)(unsafe.Add(b, uint32(a)+3456))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = iC
	iD = *(*int64)(unsafe.Add(b, uint32(a)+3464))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = iD
	Fn10157(m, a+5712, a+1264, 3152, 5065656)
	b = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+3480)) = bN
	bO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+3472)) = bO
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = bO
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = bN
	Fn10157(m, a+5712, a+1248, 139696, 5065728)
	b = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+3448)) = bP
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+3440)) = bQ
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = bQ
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = bP
	fc = Fn10129(m, a+1232, 594400, 9)
	b = m.M
	if fc != 0 {
		goto ae
	}
	iE = *(*int64)(unsafe.Add(b, uint32(a)+3448))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = iE
	iF = *(*int64)(unsafe.Add(b, uint32(a)+3440))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = iF
	fd = Fn10129(m, a+976, 595240, 10)
	b = m.M
	if fd != 0 {
		goto af
	}
	iG = *(*int64)(unsafe.Add(b, uint32(a)+3448))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = iG
	iH = *(*int64)(unsafe.Add(b, uint32(a)+3440))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = iH
	fe = Fn10129(m, a+560, 98904, 14)
	b = m.M
	if fe == 0 {
		d = e
		goto b
	}
	iI = *(*int64)(unsafe.Add(b, uint32(a)+3456))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = iI
	iJ = *(*int64)(unsafe.Add(b, uint32(a)+3464))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = iJ
	Fn10157(m, a+5712, a+544, 3152, 5067600)
	b = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+3416)) = bR
	bS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+3408)) = bS
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = bS
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = bR
	Fn10157(m, a+5712, a+528, 129200, 5067672)
	b = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+3400)) = R
	bT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+3392)) = bT
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = bT
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = R
	kk = *(*float64)(unsafe.Add(b, uint32(a)+3392))
	Fn10157(m, a+5712, a+512, 183536, 5067744)
	b = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	bU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+3416)) = bU
	bV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+3408)) = bV
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = bV
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = bU
	Fn5793(m, a+5712, a+496)
	b = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	bW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	if 1 < uint64(bW+-1) {
		goto ag
	}
	dt = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	du = float64(0)
	if base.F64_gt(dt, du)|base.F64_lt(dt, du) != 1 {
		goto o
	}
p:
	jy = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = jy
	jz = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = jz
	Fn10157(m, a+5712, a+384, 482320, 5067960)
	b = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	cM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+3400)) = cM
	cN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+3392)) = cN
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = cN
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = cM
	Fn10157(m, a+5712, a+368, 670856, 5068032)
	b = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+3384)) = S
	jA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+3376)) = jA
	if 1 < uint64(S+-1) {
		goto ah
	}
	dB = *(*float64)(unsafe.Add(b, uint32(a)+3376))
	dC = float64(0)
	if base.F64_gt(dB, dC)|base.F64_lt(dB, dC) == 1 {
		goto F
	}
d:
	w = 1
	q = R
	t = kk
q:
	j4 = *(*int64)(unsafe.Add(b, uint32(a)+3512))
	if j4 != 0 {
		goto ai
	}
	km = *(*float64)(unsafe.Add(b, uint32(a)+3504))
	if base.I32_trunc_sat_f64_u(km) == 0 {
		goto aj
	}
ai:
	Fn10117(m)
	b = m.M
	j5 = *(*int64)(unsafe.Add(b, uint32(a)+3504))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = j5
	j6 = *(*int64)(unsafe.Add(b, uint32(a)+3512))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = j6
	Fn9116(m, a+5712, a+16)
	b = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
aj:
	if w == 0 {
		am = q
		dc = t
		g = v
		goto S
	}
	x = 1
	T = q
	W = t
G:
	j7 = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	if j7 != 0 {
		goto ak
	}
	kn = *(*float64)(unsafe.Add(b, uint32(a)+3584))
	if base.I32_trunc_sat_f64_u(kn) == 0 {
		goto al
	}
ak:
	Fn10117(m)
	b = m.M
	j8 = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a))) = j8
	j9 = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = j9
	Fn9116(m, a+5712, a)
	b = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
al:
	if x != 0 {
		goto am
	}
	db = 7
an:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = db
	if x != 0 {
		goto ao
	}
	dH = float64(0)
ap:
	*(*float64)(unsafe.Add(b, uint32(l0))) = dH
	m.G0 = a + 5728
	return
a:
	return
B:
	x = 0
	T = 0
	W = float64(0)
	goto G
g:
	ap = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53]))) = ap
	goto h
T:
	gl = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = gl
	gm = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = gm
	Fn9207(m, a+5712, a+2640)
	b = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	gn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+3560)) = gn
	gp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+3552)) = gp
	kc = *(*float64)(unsafe.Add(b, uint32(a)+3584))
	E = f + base.I32_trunc_sat_f64_u(kc)
	dT = *(*int32)(unsafe.Add(b, uint32(E)))
	if uint32(dT) < 3 {
		goto r
	}
	dU = *(*int32)(unsafe.Add(b, uint32(E)+8))
	if uint32(dU) <= 2 {
		goto r
	}
	dV = *(*int32)(unsafe.Add(b, uint32(E)+4))
	i = *(*int64)(unsafe.Add(b, uint32(f+dV)+16))
	if i == 0 {
		goto r
	}
	if 18444492273895866367 < uint64(i) {
		goto aq
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3136)) = i
s:
	ao = *(*int64)(unsafe.Add(b, uint32(a)+3144))
	if 1 < uint64(ao+-1) {
		goto ar
	}
	U = float64(0)
	dd = *(*float64)(unsafe.Add(b, uint32(a)+3136))
	if base.F64_gt(dd, U)|base.F64_lt(dd, U) != 1 {
		v = g
		goto i
	}
	x = 0
	T = 0
	W = U
	goto G
U:
	if h&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[53]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[53]))) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto h
r:
	an = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+3136)) = an
	goto s
aq:
	if i&4398046511104 != 0 {
		Z = a + 3136
		*(*int64)(unsafe.Add(b, uint32(Z)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(Z))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto s
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+3136)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto s
ar:
	if ao == 0 {
		v = g
		goto i
	}
	gq = *(*int64)(unsafe.Add(b, uint32(a)+3144))
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = gq
	gr = *(*int64)(unsafe.Add(b, uint32(a)+3136))
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = gr
	dW = Fn10003(m, a+2624)
	b = m.M
	if dW != 0 {
		goto B
	}
	v = g
	goto i
e:
	L = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+3528)) = L
	gH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+3520)) = gH
	if base.I32_wrap_i64(L) != 0 {
		aE = L
		goto as
	}
	*(*float64)(unsafe.Add(b, uint32(a)+3120)) = base.F64_convert_i32_u(ab)
	aD = 72
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = aD
	gI = *(*int64)(unsafe.Add(b, uint32(a)+3120))
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = gI
	Fn9424(m, a+3520, a+2560, 1)
	b = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	gJ = *(*int64)(unsafe.Add(b, uint32(a)+3528))
	aE = gJ
as:
	kh = *(*float64)(unsafe.Add(b, uint32(a)+3520))
	G = 0
	N = aE
	V = kh
	O = y
	goto D
t:
	aC = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53]))) = aC
	goto e
C:
	if p&-129 != 67 {
		goto at
	}
	ay = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = ay
	az = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = az
	gC = *(*int64)(unsafe.Add(b, uint32(a)+3568))
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = gC
	gD = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = gD
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = az
	Fn9060(m, a+5712, a+2480, a+2464)
	b = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
au:
	gG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	kg = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	G = 0
	N = gG
	V = kg
	O = ax
	goto D
j:
	if p != 72 {
		ax = y
		goto C
	}
	ab = base.I32_trunc_sat_f64_u(kd)
	F = f + ab
	d1 = *(*int32)(unsafe.Add(b, uint32(F)))
	if uint32(d1) < 2 {
		goto t
	}
	d2 = *(*int32)(unsafe.Add(b, uint32(F)+8))
	if uint32(d2) <= 1 {
		goto t
	}
	d3 = *(*int32)(unsafe.Add(b, uint32(F)+4))
	j = *(*int64)(unsafe.Add(b, uint32(f+d3)+8))
	if j == 0 {
		goto t
	}
	if !(18444492273895866367 < uint64(j)) {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = 1
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53]))) = j
		goto e
	}
	if j&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[53]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[53]))) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto e
at:
	aA = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+3088)) = aA
	aB = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = aB
	gE = *(*int64)(unsafe.Add(b, uint32(a)+3568))
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = gE
	gF = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = gF
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = aB
	Fn9878(m, a+5712, a+2512, a+2496)
	b = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	goto au
k:
	w = 0
	q = am
	t = dc
	goto q
l:
	aK = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53]))) = aK
	goto m
aa:
	gS = *(*int64)(unsafe.Add(b, uint32(a)+3504))
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = gS
	gT = *(*int64)(unsafe.Add(b, uint32(a)+3512))
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = gT
	Fn9207(m, a+5712, a+2384)
	b = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	gU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+3480)) = gU
	gV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+3472)) = gV
	ki = *(*float64)(unsafe.Add(b, uint32(a)+3504))
	I = f + base.I32_trunc_sat_f64_u(ki)
	ed = *(*int32)(unsafe.Add(b, uint32(I)))
	if uint32(ed) < 3 {
		goto u
	}
	ee = *(*int32)(unsafe.Add(b, uint32(I)+8))
	if uint32(ee) <= 2 {
		goto u
	}
	ef = *(*int32)(unsafe.Add(b, uint32(I)+4))
	l = *(*int64)(unsafe.Add(b, uint32(f+ef)+16))
	if l == 0 {
		goto u
	}
	if 18444492273895866367 < uint64(l) {
		goto av
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = l
v:
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+3064))
	if 1 < uint64(aJ+-1) {
		goto aw
	}
	df = *(*float64)(unsafe.Add(b, uint32(a)+3056))
	dg = float64(0)
	if base.F64_gt(df, dg)|base.F64_lt(df, dg) == 1 {
		goto k
	}
	e = d
	goto n
ab:
	if k&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[53]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[53]))) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto m
u:
	aI = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = aI
	goto v
av:
	if l&4398046511104 != 0 {
		ae = a + 3056
		*(*int64)(unsafe.Add(b, uint32(ae)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(ae))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto v
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+3056)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto v
aw:
	if aJ == 0 {
		e = d
		goto n
	}
	gW = *(*int64)(unsafe.Add(b, uint32(a)+3064))
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = gW
	gX = *(*int64)(unsafe.Add(b, uint32(a)+3056))
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = gX
	eg = Fn10003(m, a+2368)
	b = m.M
	if eg != 0 {
		goto k
	}
	e = d
	goto n
E:
	g4 = *(*int64)(unsafe.Add(b, uint32(a)+3496))
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = g4
	g5 = *(*int64)(unsafe.Add(b, uint32(a)+3488))
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = g5
	Fn10157(m, a+3408, a+2288, 3152, 5064144)
	b = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	n = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+3024)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = n
	em = *(*int32)(unsafe.Add(b, uint32(u)))
	r = *(*float64)(unsafe.Add(b, uint32(a)+3408))
	aS = *(*int64)(unsafe.Add(b, uint32(a)+3416))
	aT = aS + -1
	if 3 < uint64(aT) {
		goto w
	}
	switch base.I32_wrap_i64(aT) {
	default:
	case 1, 2:
		goto w
	case 3:
		goto ax
	}
	aU = base.I64_reinterpret_f64(r)
	if 18444492273895866367 < uint64(aU) {
		goto ay
	}
	aV = aU
az:
	P = aV
H:
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = P
	g7 = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = g7
	g8 = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = g8
	g9 = *(*int64)(unsafe.Add(b, uint32(a)+3024))
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = g9
	ha = *(*int64)(unsafe.Add(b, uint32(a)+3032))
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = ha
	hb = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = hb
	hc = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = hc
	Fn9927(m, a+3392, 2, C+7352, a+2272, em, a+2256, a+2240, 1, a+3000)
	b = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	hd = *(*int64)(unsafe.Add(b, uint32(a)+3400))
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = hd
	he = *(*int64)(unsafe.Add(b, uint32(a)+3392))
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = he
	hf = *(*int64)(unsafe.Add(b, uint32(a)+3632))
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = hf
	hg = *(*int64)(unsafe.Add(b, uint32(a)+3640))
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = hg
	Fn5872(m, a+3424, a+2224, a+2208)
	b = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	if 1 < uint64(aW+-1) {
		goto aA
	}
	dj = *(*float64)(unsafe.Add(b, uint32(a)+3424))
	dk = float64(0)
	if base.F64_gt(dj, dk)|base.F64_lt(dj, dk) == 1 {
		goto I
	}
f:
	h3 = *(*int64)(unsafe.Add(b, uint32(a)+3456))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = h3
	h4 = *(*int64)(unsafe.Add(b, uint32(a)+3464))
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = h4
	Fn10157(m, a+5712, a+1760, 3152, 5064504)
	b = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+3416)) = bc
	bd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+3408)) = bd
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = bd
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = bc
	Fn10157(m, a+5712, a+1744, 139696, 5064576)
	b = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+3400)) = be
	bf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+3392)) = bf
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = bf
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = be
	eM = Fn10129(m, a+1728, 598792, 12)
	b = m.M
	if eM == 0 {
		goto c
	}
	h5 = *(*int64)(unsafe.Add(b, uint32(a)+3464))
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = h5
	h6 = *(*int64)(unsafe.Add(b, uint32(a)+3456))
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = h6
	Fn10157(m, a+3376, a+1712, 3152, 5064648)
	b = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	h7 = *(*int64)(unsafe.Add(b, uint32(a)+3376))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = h7
	h8 = *(*int64)(unsafe.Add(b, uint32(a)+3384))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = h8
	Fn10157(m, a+5712, a+1696, 111688, 5064720)
	b = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+3368)) = bg
	bh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+3360)) = bh
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = bh
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = bg
	eP = Fn10129(m, a+1680, 266856, 7)
	b = m.M
	if eP == 0 {
		goto c
	}
	h9 = *(*int64)(unsafe.Add(b, uint32(a)+3456))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = h9
	ia = *(*int64)(unsafe.Add(b, uint32(a)+3464))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = ia
	Fn10157(m, a+5712, a+1664, 3152, 5064792)
	b = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+3384)) = bi
	bj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+3376)) = bj
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = bj
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = bi
	Fn10157(m, a+5712, a+1648, 111656, 5064864)
	b = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+3368)) = bk
	bl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+3360)) = bl
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = bl
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = bk
	Fn10157(m, a+5712, a+1632, 183536, 5064936)
	b = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+3352)) = bm
	bn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+3344)) = bn
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = bn
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = bm
	Fn5790(m, a+5712, a+1616)
	b = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	if 1 < uint64(bo+-1) {
		goto aB
	}
	dn = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	do = float64(0)
	if base.F64_gt(dn, do)|base.F64_lt(dn, do) != 1 {
		goto x
	}
y:
	ii = *(*int64)(unsafe.Add(b, uint32(a)+3656))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = ii
	ij = *(*int64)(unsafe.Add(b, uint32(a)+3648))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = ij
	Fn8778(m, a+2880, a+1504)
	b = m.M
	bw = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	if 1 < uint64(bw+-1) {
		goto aC
	}
	dr = *(*float64)(unsafe.Add(b, uint32(a)+2880))
	ds = float64(0)
	if base.F64_gt(dr, ds)|base.F64_lt(dr, ds) == 1 {
		goto J
	}
K:
	iw = *(*int64)(unsafe.Add(b, uint32(a)+3456))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = iw
	ix = *(*int64)(unsafe.Add(b, uint32(a)+3464))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = ix
	Fn10157(m, a+5712, a+1344, 594632, 5065440)
	b = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+3368)) = bH
	bI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+3360)) = bI
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = bI
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = bH
	Fn10157(m, a+5712, a+1328, 183536, 5065512)
	b = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+3352)) = bJ
	bK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+3344)) = bK
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = bK
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = bJ
	Fn10157(m, a+5712, a+1312, 111736, 5065584)
	b = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	bL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+3336)) = bL
	bM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+3328)) = bM
	iy = *(*int64)(unsafe.Add(b, uint32(a)+3648))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = iy
	iz = *(*int64)(unsafe.Add(b, uint32(a)+3656))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = iz
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = bM
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = bL
	Fn8871(m, a+5712, a+1296, a+1280)
	b = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	iA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+3384)) = iA
	iB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+3376)) = iB
	goto c
ad:
	if aR == 0 {
		goto c
	}
	g2 = *(*int64)(unsafe.Add(b, uint32(a)+3448))
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = g2
	g3 = *(*int64)(unsafe.Add(b, uint32(a)+3440))
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = g3
	ek = Fn10003(m, a+2304)
	b = m.M
	if ek == 0 {
		goto c
	}
	goto E
w:
	P = aS<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(r)) | -2251799813685248
	goto H
ax:
	if base.F64_ge(r, float64(0)) == 0 {
		goto aD
	}
	if base.F64_lt(r, float64(4.294967296e+09)) != 0 {
		goto w
	}
aD:
	g6 = Fn9997(m, r)
	b = m.M
	P = g6
	goto H
ay:
	aV = 9221120237041090560
	goto az
I:
	o = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+2992)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = o
	eq = *(*int32)(unsafe.Add(b, uint32(u)))
	s = *(*float64)(unsafe.Add(b, uint32(a)+3456))
	aX = *(*int64)(unsafe.Add(b, uint32(a)+3464))
	aY = aX + -1
	if 3 < uint64(aY) {
		goto z
	}
	switch base.I32_wrap_i64(aY) {
	default:
	case 1, 2:
		goto z
	case 3:
		goto aE
	}
	aZ = base.I64_reinterpret_f64(s)
	if 18444492273895866367 < uint64(aZ) {
		goto aF
	}
	a0 = aZ
aG:
	Q = a0
L:
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = Q
	hk = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = hk
	hl = *(*int64)(unsafe.Add(b, uint32(a)+2992))
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = hl
	hm = *(*int64)(unsafe.Add(b, uint32(a)+2968))
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = hm
	hn = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = hn
	ho = *(*int64)(unsafe.Add(b, uint32(a)+2952))
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = ho
	hp = *(*int64)(unsafe.Add(b, uint32(a)+2960))
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = hp
	Fn9927(m, a+5712, 2, C+7349, a+2176, eq, a+2160, a+2144, 1, a+2944)
	b = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+3416)) = a1
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+3408)) = a2
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = a2
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = a1
	Fn9115(m, a+5712, a+2128)
	b = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+3400)) = a3
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+3392)) = a4
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = a4
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = a3
	Fn10116(m, a+2112)
	b = m.M
	z = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+2928)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = z
	hq = *(*int64)(unsafe.Add(b, uint32(a)+3408))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = hq
	hr = *(*int64)(unsafe.Add(b, uint32(a)+3416))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = hr
	et = Fn9956(m, a+2096, a+2080, 0)
	b = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	if et != 0 {
		goto aH
	}
aI:
	hs = *(*int64)(unsafe.Add(b, uint32(a)+3416))
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = hs
	ht = *(*int64)(unsafe.Add(b, uint32(a)+3408))
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = ht
	Fn9957(m, a+3360, a+2064)
	b = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	hu = *(*int64)(unsafe.Add(b, uint32(a)+3416))
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = hu
	hv = *(*int64)(unsafe.Add(b, uint32(a)+3408))
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = hv
	ew = Fn9958(m, a+2048)
	b = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	if ew == 0 {
		goto aJ
	}
	hw = *(*int64)(unsafe.Add(b, uint32(a)+3408))
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = hw
	hx = *(*int64)(unsafe.Add(b, uint32(a)+3416))
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = hx
	Fn9477(m, a+5712, a+2032)
	b = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	hy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+3368)) = hy
	hz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+3360)) = hz
aJ:
	hA = *(*int64)(unsafe.Add(b, uint32(a)+3368))
	*(*int64)(unsafe.Add(b, uint32(a)+3384)) = hA
	hB = *(*int64)(unsafe.Add(b, uint32(a)+3360))
	*(*int64)(unsafe.Add(b, uint32(a)+3376)) = hB
	hC = *(*int64)(unsafe.Add(b, uint32(a)+3648))
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = hC
	hD = *(*int64)(unsafe.Add(b, uint32(a)+3656))
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = hD
	Fn8778(m, a+2912, a+2016)
	b = m.M
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	if 1 < uint64(a5+-1) {
		goto aK
	}
	dl = *(*float64)(unsafe.Add(b, uint32(a)+2912))
	dm = float64(0)
	if base.F64_gt(dl, dm)|base.F64_lt(dl, dm) == 1 {
		goto M
	}
N:
	hQ = *(*int64)(unsafe.Add(b, uint32(a)+3368))
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = hQ
	hR = *(*int64)(unsafe.Add(b, uint32(a)+3360))
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = hR
	Fn10157(m, a+3328, a+1872, 183536, 5064360)
	b = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	hS = *(*int64)(unsafe.Add(b, uint32(a)+3328))
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = hS
	hT = *(*int64)(unsafe.Add(b, uint32(a)+3336))
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = hT
	Fn10157(m, a+5712, a+1856, 111736, 5064432)
	b = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+3320)) = ba
	bb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+3312)) = bb
	hU = *(*int64)(unsafe.Add(b, uint32(a)+3648))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = hU
	hV = *(*int64)(unsafe.Add(b, uint32(a)+3656))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = hV
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = bb
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = ba
	Fn8871(m, a+5712, a+1840, a+1824)
	b = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	hW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+3352)) = hW
	hX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+3344)) = hX
aL:
	A = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+2928)) = A
	hY = *(*int64)(unsafe.Add(b, uint32(a)+3408))
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = hY
	hZ = *(*int64)(unsafe.Add(b, uint32(a)+3416))
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = hZ
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = A
	eH = Fn9956(m, a+1808, a+1792, 0)
	b = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	if eH == 0 {
		goto aI
	}
aH:
	h0 = *(*int64)(unsafe.Add(b, uint32(a)+3400))
	if h0 != 0 {
		goto aM
	}
	kj = *(*float64)(unsafe.Add(b, uint32(a)+3392))
	if base.I32_trunc_sat_f64_u(kj) == 0 {
		goto f
	}
aM:
	Fn10117(m)
	b = m.M
	h1 = *(*int64)(unsafe.Add(b, uint32(a)+3392))
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = h1
	h2 = *(*int64)(unsafe.Add(b, uint32(a)+3400))
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = h2
	Fn9116(m, a+5712, a+1776)
	b = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	goto f
aA:
	if aW == 0 {
		goto f
	}
	hh = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = hh
	hi = *(*int64)(unsafe.Add(b, uint32(a)+3424))
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = hi
	ep = Fn10003(m, a+2192)
	b = m.M
	if ep == 0 {
		goto f
	}
	goto I
z:
	Q = aX<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(s)) | -2251799813685248
	goto L
aE:
	if base.F64_ge(s, float64(0)) == 0 {
		goto aN
	}
	if base.F64_lt(s, float64(4.294967296e+09)) != 0 {
		goto z
	}
aN:
	hj = Fn9997(m, s)
	b = m.M
	Q = hj
	goto L
aF:
	a0 = 9221120237041090560
	goto aG
M:
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+3656))
	*(*int64)(unsafe.Add(b, uint32(a)+3336)) = a6
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+3648))
	*(*int64)(unsafe.Add(b, uint32(a)+3328)) = a7
	a8 = 4676515423024316416
	*(*int64)(unsafe.Add(b, uint32(a)+2896)) = a8
	a9 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = a9
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = a7
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = a6
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = a8
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = a9
	Fn9303(m, a+3312, a+1984, a+1968, -130334799)
	b = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	hG = *(*int64)(unsafe.Add(b, uint32(a)+3368))
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = hG
	hH = *(*int64)(unsafe.Add(b, uint32(a)+3360))
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = hH
	Fn10157(m, a+3296, a+1952, 183536, 5064216)
	b = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	hI = *(*int64)(unsafe.Add(b, uint32(a)+3304))
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = hI
	hJ = *(*int64)(unsafe.Add(b, uint32(a)+3296))
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = hJ
	Fn10157(m, a+3280, a+1936, 111736, 5064288)
	b = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	hK = *(*int64)(unsafe.Add(b, uint32(a)+3320))
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = hK
	hL = *(*int64)(unsafe.Add(b, uint32(a)+3312))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = hL
	hM = *(*int64)(unsafe.Add(b, uint32(a)+3648))
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = hM
	hN = *(*int64)(unsafe.Add(b, uint32(a)+3656))
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = hN
	hO = *(*int64)(unsafe.Add(b, uint32(a)+3280))
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = hO
	hP = *(*int64)(unsafe.Add(b, uint32(a)+3288))
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = hP
	Fn9870(m, a+3344, a+1920, a+1904, a+1888)
	b = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	goto aL
aK:
	if a5 == 0 {
		goto N
	}
	hE = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = hE
	hF = *(*int64)(unsafe.Add(b, uint32(a)+2912))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = hF
	ez = Fn10003(m, a+2000)
	b = m.M
	if ez == 0 {
		goto N
	}
	goto M
x:
	id = *(*int64)(unsafe.Add(b, uint32(a)+3456))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = id
	ie = *(*int64)(unsafe.Add(b, uint32(a)+3464))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = ie
	Fn10157(m, a+5712, a+1584, 3152, 5065008)
	b = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+3336)) = bp
	bq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+3328)) = bq
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = bq
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = bp
	Fn10157(m, a+5712, a+1568, 111656, 5065080)
	b = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+3320)) = br
	bs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+3312)) = bs
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = bs
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = br
	Fn10157(m, a+5712, a+1552, 183536, 5065152)
	b = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+3304)) = bt
	bu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+3296)) = bu
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = bu
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = bt
	Fn5789(m, a+5712, a+1536)
	b = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	if 1 < uint64(bv+-1) {
		goto aO
	}
	dp = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	dq = float64(0)
	if base.F64_gt(dp, dq)|base.F64_lt(dp, dq) == 1 {
		goto y
	}
	goto c
aB:
	if bo == 0 {
		goto x
	}
	ib = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = ib
	ic = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = ic
	eU = Fn10003(m, a+1600)
	b = m.M
	if eU != 0 {
		goto y
	}
	goto x
aO:
	if bv == 0 {
		goto c
	}
	ig = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = ig
	ih = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = ih
	eZ = Fn10003(m, a+1520)
	b = m.M
	if eZ == 0 {
		goto c
	}
	goto y
J:
	bx = *(*int64)(unsafe.Add(b, uint32(a)+3656))
	*(*int64)(unsafe.Add(b, uint32(a)+3368)) = bx
	by = *(*int64)(unsafe.Add(b, uint32(a)+3648))
	*(*int64)(unsafe.Add(b, uint32(a)+3360)) = by
	bz = 4676515423024316416
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = bz
	bA = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = bA
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = by
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = bx
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = bz
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = bA
	Fn9303(m, a+5712, a+1472, a+1456, -130334799)
	b = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	im = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+3352)) = im
	in = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+3344)) = in
	io = *(*int64)(unsafe.Add(b, uint32(a)+3456))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = io
	ip = *(*int64)(unsafe.Add(b, uint32(a)+3464))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = ip
	Fn10157(m, a+5712, a+1440, 594632, 5065224)
	b = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+3336)) = bB
	bC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+3328)) = bC
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = bC
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = bB
	Fn10157(m, a+5712, a+1424, 183536, 5065296)
	b = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+3320)) = bD
	bE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+3312)) = bE
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = bE
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = bD
	Fn10157(m, a+5712, a+1408, 111736, 5065368)
	b = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+3304)) = bF
	bG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+3296)) = bG
	iq = *(*int64)(unsafe.Add(b, uint32(a)+3344))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = iq
	ir = *(*int64)(unsafe.Add(b, uint32(a)+3352))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = ir
	is = *(*int64)(unsafe.Add(b, uint32(a)+3648))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = is
	it = *(*int64)(unsafe.Add(b, uint32(a)+3656))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = it
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = bG
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = bF
	Fn9870(m, a+5712, a+1392, a+1376, a+1360)
	b = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	iu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+3384)) = iu
	iv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+3376)) = iv
	goto c
aC:
	if bw == 0 {
		goto K
	}
	ik = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = ik
	il = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = il
	e0 = Fn10003(m, a+1488)
	b = m.M
	if e0 == 0 {
		goto K
	}
	goto J
o:
	js = *(*int64)(unsafe.Add(b, uint32(a)+3392))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = js
	jt = *(*int64)(unsafe.Add(b, uint32(a)+3400))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = jt
	Fn10157(m, a+5712, a+464, 183536, 5067816)
	b = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	cH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+3400)) = cH
	cI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+3392)) = cI
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = cI
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = cH
	Fn10157(m, a+5712, a+448, 111736, 5067888)
	b = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+3384)) = cJ
	cK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+3376)) = cK
	ju = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = ju
	jv = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = jv
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = cK
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = cJ
	Fn9886(m, a+2816, a+432, a+416)
	b = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	cL = *(*int64)(unsafe.Add(b, uint32(a)+2824))
	if 1 < uint64(cL+-1) {
		goto aP
	}
	dz = *(*float64)(unsafe.Add(b, uint32(a)+2816))
	dA = float64(0)
	if base.F64_gt(dz, dA)|base.F64_lt(dz, dA) != 1 {
		d = e
		goto b
	}
	goto p
ag:
	if bW == 0 {
		goto o
	}
	jq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = jq
	jr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = jr
	fP = Fn10003(m, a+480)
	b = m.M
	if fP != 0 {
		goto p
	}
	goto o
af:
	i0 = *(*int64)(unsafe.Add(b, uint32(a)+3456))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = i0
	i1 = *(*int64)(unsafe.Add(b, uint32(a)+3464))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = i1
	Fn10157(m, a+5712, a+960, 3152, 5066448)
	b = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+3416)) = ce
	cf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+3408)) = cf
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = cf
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = ce
	Fn10157(m, a+5712, a+944, 3152, 5066520)
	b = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	cg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+3400)) = cg
	ch = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+3392)) = ch
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = ch
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = cg
	Fn10157(m, a+5712, a+928, 183536, 5066592)
	b = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	ci = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+3384)) = ci
	cj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+3376)) = cj
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = cj
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = ci
	Fn10157(m, a+5712, a+912, 111736, 5066664)
	b = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	ck = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+3368)) = ck
	cl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+3360)) = cl
	i2 = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = i2
	i3 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = i3
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = cl
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = ck
	Fn9886(m, a+2832, a+896, a+880)
	b = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	cm = *(*int64)(unsafe.Add(b, uint32(a)+2840))
	if 1 < uint64(cm+-1) {
		goto aQ
	}
	dx = *(*float64)(unsafe.Add(b, uint32(a)+2832))
	dy = float64(0)
	if base.F64_gt(dx, dy)|base.F64_lt(dx, dy) != 1 {
		d = e
		goto b
	}
aR:
	i6 = *(*int64)(unsafe.Add(b, uint32(a)+3456))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = i6
	i7 = *(*int64)(unsafe.Add(b, uint32(a)+3464))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = i7
	Fn10157(m, a+5712, a+848, 3152, 5066736)
	b = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+3352)) = cn
	co = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+3344)) = co
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = co
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = cn
	Fn10157(m, a+5712, a+832, 594632, 5066808)
	b = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	cp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+3336)) = cp
	cq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+3328)) = cq
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = cq
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = cp
	Fn10157(m, a+5712, a+816, 594416, 5066880)
	b = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	cr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+3320)) = cr
	cs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+3312)) = cs
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = cs
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = cr
	Fn10157(m, a+5712, a+800, 183536, 5066952)
	b = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	ct = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+3304)) = ct
	cu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+3296)) = cu
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = cu
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = ct
	Fn10157(m, a+5712, a+784, 111736, 5067024)
	b = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	cv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+3288)) = cv
	cw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+3280)) = cw
	*(*int64)(unsafe.Add(b, uint32(a)+3264)) = cw
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = cv
	i8 = *(*int64)(unsafe.Add(b, uint32(a)+3456))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = i8
	i9 = *(*int64)(unsafe.Add(b, uint32(a)+3464))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = i9
	Fn10157(m, a+3248, a+768, 3152, 5067096)
	b = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	ja = *(*int64)(unsafe.Add(b, uint32(a)+3256))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = ja
	jb = *(*int64)(unsafe.Add(b, uint32(a)+3248))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = jb
	Fn10157(m, a+3232, a+752, 3152, 5067168)
	b = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	jc = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = jc
	jd = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = jd
	je = *(*int64)(unsafe.Add(b, uint32(a)+3280))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = je
	jf = *(*int64)(unsafe.Add(b, uint32(a)+3288))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = jf
	jg = *(*int64)(unsafe.Add(b, uint32(a)+3232))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = jg
	jh = *(*int64)(unsafe.Add(b, uint32(a)+3240))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = jh
	Fn9901(m, a+5712, a+736, a+720, a+704)
	b = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	ji = *(*int64)(unsafe.Add(b, uint32(a)+3456))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = ji
	jj = *(*int64)(unsafe.Add(b, uint32(a)+3464))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = jj
	Fn10157(m, a+5712, a+688, 594632, 5067240)
	b = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	cx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+3352)) = cx
	cy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+3344)) = cy
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = cy
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = cx
	Fn10157(m, a+5712, a+672, 183536, 5067312)
	b = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	cz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+3336)) = cz
	cA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+3328)) = cA
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = cA
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = cz
	Fn10157(m, a+5712, a+656, 111736, 5067384)
	b = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	cB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+3320)) = cB
	cC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+3312)) = cC
	*(*int64)(unsafe.Add(b, uint32(a)+3296)) = cC
	*(*int64)(unsafe.Add(b, uint32(a)+3304)) = cB
	jk = *(*int64)(unsafe.Add(b, uint32(a)+3456))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = jk
	jl = *(*int64)(unsafe.Add(b, uint32(a)+3464))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = jl
	Fn10157(m, a+5712, a+640, 3152, 5067456)
	b = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	cD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+3288)) = cD
	cE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+3280)) = cE
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = cE
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = cD
	Fn10157(m, a+5712, a+624, 3152, 5067528)
	b = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	cF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = cF
	cG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+3264)) = cG
	jm = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = jm
	jn = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = jn
	jo = *(*int64)(unsafe.Add(b, uint32(a)+3312))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = jo
	jp = *(*int64)(unsafe.Add(b, uint32(a)+3320))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = jp
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = cG
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = cF
	Fn9901(m, a+5712, a+608, a+592, a+576)
	b = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	d = e
	goto b
ae:
	iK = *(*int64)(unsafe.Add(b, uint32(a)+3456))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = iK
	iL = *(*int64)(unsafe.Add(b, uint32(a)+3464))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = iL
	Fn10157(m, a+5712, a+1216, 3152, 5065800)
	b = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+3416)) = bX
	bY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+3408)) = bY
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = bY
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = bX
	Fn10157(m, a+5712, a+1200, 594416, 5065872)
	b = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+3400)) = bZ
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+3392)) = b0
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = b0
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = bZ
	Fn10157(m, a+5712, a+1184, 183536, 5065944)
	b = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+3384)) = b1
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+3376)) = b2
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = b2
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = b1
	Fn10157(m, a+5712, a+1168, 111736, 5066016)
	b = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+3368)) = b3
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+3360)) = b4
	iM = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = iM
	iN = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = iN
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = b4
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = b3
	Fn9886(m, a+2848, a+1152, a+1136)
	b = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+2856))
	if 1 < uint64(b5+-1) {
		goto aS
	}
	dv = *(*float64)(unsafe.Add(b, uint32(a)+2848))
	dw = float64(0)
	if base.F64_gt(dv, dw)|base.F64_lt(dv, dw) != 1 {
		d = e
		goto b
	}
aT:
	iQ = *(*int64)(unsafe.Add(b, uint32(a)+3456))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = iQ
	iR = *(*int64)(unsafe.Add(b, uint32(a)+3464))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = iR
	Fn10157(m, a+5712, a+1104, 594632, 5066088)
	b = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+3352)) = b6
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+3344)) = b7
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = b7
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = b6
	Fn10157(m, a+5712, a+1088, 183536, 5066160)
	b = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+3336)) = b8
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+3328)) = b9
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = b9
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = b8
	Fn10157(m, a+5712, a+1072, 111736, 5066232)
	b = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	ca = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+3320)) = ca
	cb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+3312)) = cb
	*(*int64)(unsafe.Add(b, uint32(a)+3296)) = cb
	*(*int64)(unsafe.Add(b, uint32(a)+3304)) = ca
	iS = *(*int64)(unsafe.Add(b, uint32(a)+3456))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = iS
	iT = *(*int64)(unsafe.Add(b, uint32(a)+3464))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = iT
	Fn10157(m, a+5712, a+1056, 3152, 5066304)
	b = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	cc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+3288)) = cc
	cd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+3280)) = cd
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = cd
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = cc
	Fn10157(m, a+3264, a+1040, 594416, 5066376)
	b = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	iU = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = iU
	iV = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = iV
	iW = *(*int64)(unsafe.Add(b, uint32(a)+3312))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = iW
	iX = *(*int64)(unsafe.Add(b, uint32(a)+3320))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = iX
	iY = *(*int64)(unsafe.Add(b, uint32(a)+3264))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = iY
	iZ = *(*int64)(unsafe.Add(b, uint32(a)+3272))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = iZ
	Fn9901(m, a+5712, a+1024, a+1008, a+992)
	b = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	d = e
	goto b
aS:
	if b5 == 0 {
		d = e
		goto b
	}
	iO = *(*int64)(unsafe.Add(b, uint32(a)+2856))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = iO
	iP = *(*int64)(unsafe.Add(b, uint32(a)+2848))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = iP
	fo = Fn10003(m, a+1120)
	b = m.M
	if fo == 0 {
		d = e
		goto b
	}
	goto aT
aQ:
	if cm == 0 {
		d = e
		goto b
	}
	i4 = *(*int64)(unsafe.Add(b, uint32(a)+2840))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = i4
	i5 = *(*int64)(unsafe.Add(b, uint32(a)+2832))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = i5
	fA = Fn10003(m, a+864)
	b = m.M
	if fA == 0 {
		d = e
		goto b
	}
	goto aR
aP:
	if cL == 0 {
		d = e
		goto b
	}
	jw = *(*int64)(unsafe.Add(b, uint32(a)+2824))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = jw
	jx = *(*int64)(unsafe.Add(b, uint32(a)+2816))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = jx
	fT = Fn10003(m, a+400)
	b = m.M
	if fT == 0 {
		d = e
		goto b
	}
	goto p
F:
	jD = *(*int64)(unsafe.Add(b, uint32(a)+3456))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = jD
	jE = *(*int64)(unsafe.Add(b, uint32(a)+3464))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = jE
	Fn10157(m, a+5712, a+336, 3152, 5068104)
	b = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	cO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+3368)) = cO
	cP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+3360)) = cP
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = cP
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = cO
	Fn10157(m, a+5712, a+320, 459608, 5068176)
	b = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+3352)) = cQ
	cR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+3344)) = cR
	cS = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = cS
	cT = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = cT
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = cS
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = cT
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = cR
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = cQ
	Fn9940(m, a+3216, a+304, a+288)
	b = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	cU = *(*int64)(unsafe.Add(b, uint32(a)+3224))
	*(*int64)(unsafe.Add(b, uint32(a)+3368)) = cU
	jF = *(*int64)(unsafe.Add(b, uint32(a)+3216))
	*(*int64)(unsafe.Add(b, uint32(a)+3360)) = jF
	if base.I32_wrap_i64(cU) != 0 {
		goto aU
	}
	kl = *(*float64)(unsafe.Add(b, uint32(a)+3360))
	if base.I32_trunc_sat_f64_u(kl) == 0 {
		goto d
	}
aU:
	jG = *(*int64)(unsafe.Add(b, uint32(a)+3216))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = jG
	jH = *(*int64)(unsafe.Add(b, uint32(a)+3224))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = jH
	Fn10157(m, a+5712, a+272, 139696, 5068248)
	b = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	cV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+3352)) = cV
	cW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+3344)) = cW
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = cW
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = cV
	f1 = Fn10129(m, a+256, 102208, 10)
	b = m.M
	if f1 == 0 {
		goto d
	}
	jI = *(*int64)(unsafe.Add(b, uint32(a)+3656))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = jI
	jJ = *(*int64)(unsafe.Add(b, uint32(a)+3648))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = jJ
	Fn8778(m, a+2784, a+240)
	b = m.M
	cX = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	if 1 < uint64(cX+-1) {
		goto aV
	}
	dD = *(*float64)(unsafe.Add(b, uint32(a)+2784))
	dE = float64(0)
	if base.F64_gt(dD, dE)|base.F64_lt(dD, dE) == 1 {
		goto O
	}
P:
	jW = *(*int64)(unsafe.Add(b, uint32(a)+3216))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = jW
	jX = *(*int64)(unsafe.Add(b, uint32(a)+3224))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = jX
	Fn10157(m, a+5712, a+96, 183536, 5068464)
	b = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+3336)) = c6
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+3328)) = c7
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = c7
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = c6
	Fn10157(m, a+5712, a+80, 111736, 5068536)
	b = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+3320)) = c8
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+3312)) = c9
	jY = *(*int64)(unsafe.Add(b, uint32(a)+3648))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = jY
	jZ = *(*int64)(unsafe.Add(b, uint32(a)+3656))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = jZ
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c9
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c8
	Fn8803(m, a+5712, a+64, a+48)
	b = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	j0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+3352)) = j0
	j1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+3344)) = j1
aW:
	da = *(*int64)(unsafe.Add(b, uint32(a)+3352))
	if 1 < uint64(da+-1) {
		goto aX
	}
	af = 1
	dF = *(*float64)(unsafe.Add(b, uint32(a)+3344))
	dG = float64(0)
	if base.F64_gt(dF, dG)|base.F64_lt(dF, dG) != af {
		goto d
	}
	w = af
	q = 7
	t = float64(0)
	goto q
ah:
	if S == 0 {
		goto d
	}
	jB = *(*int64)(unsafe.Add(b, uint32(a)+3384))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = jB
	jC = *(*int64)(unsafe.Add(b, uint32(a)+3376))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = jC
	fW = Fn10003(m, a+352)
	b = m.M
	if fW == 0 {
		goto d
	}
	goto F
O:
	cY = *(*int64)(unsafe.Add(b, uint32(a)+3656))
	*(*int64)(unsafe.Add(b, uint32(a)+3336)) = cY
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+3648))
	*(*int64)(unsafe.Add(b, uint32(a)+3328)) = cZ
	c0 = 4686342583075471360
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = c0
	c1 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = c1
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = cZ
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = cY
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = c0
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = c1
	Fn9303(m, a+5712, a+208, a+192, -1535856657)
	b = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	jM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+3320)) = jM
	jN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+3312)) = jN
	jO = *(*int64)(unsafe.Add(b, uint32(a)+3216))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = jO
	jP = *(*int64)(unsafe.Add(b, uint32(a)+3224))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = jP
	Fn10157(m, a+5712, a+176, 183536, 5068320)
	b = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+3304)) = c2
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+3296)) = c3
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = c3
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = c2
	Fn10157(m, a+5712, a+160, 111736, 5068392)
	b = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+3288)) = c4
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+3280)) = c5
	jQ = *(*int64)(unsafe.Add(b, uint32(a)+3312))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = jQ
	jR = *(*int64)(unsafe.Add(b, uint32(a)+3320))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = jR
	jS = *(*int64)(unsafe.Add(b, uint32(a)+3648))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = jS
	jT = *(*int64)(unsafe.Add(b, uint32(a)+3656))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = jT
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = c5
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = c4
	Fn9870(m, a+5712, a+144, a+128, a+112)
	b = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	jU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+3352)) = jU
	jV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+3344)) = jV
	goto aW
aV:
	if cX == 0 {
		goto P
	}
	jK = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = jK
	jL = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = jL
	f2 = Fn10003(m, a+224)
	b = m.M
	if f2 == 0 {
		goto P
	}
	goto O
aX:
	if da == 0 {
		goto d
	}
	j2 = *(*int64)(unsafe.Add(b, uint32(a)+3352))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = j2
	j3 = *(*int64)(unsafe.Add(b, uint32(a)+3344))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = j3
	ga = Fn10003(m, a+32)
	b = m.M
	if ga == 0 {
		goto d
	}
	w = 1
	q = 7
	t = float64(0)
	goto q
am:
	db = T
	goto an
ao:
	dH = W
	goto ap
}
func Fn9812(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var dr, b, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF int32
	var dG, dH, dI, dJ, dK, dL, c, dM, dN, dO, bz, dP, dQ, dR, dS, bA int32
	var dT, dU, dV, bB, aF, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6 int32
	var d7, d8, d9, ea, eb, ag, bC, v, bD, aG, ec, ed, ee, ef, eg, eh int32
	var ei, bE, w, bF, aH, ej, ek, el, em, en, bG, eo, ep, eq, bH, aI int32
	var er, es, x, et, bI, y, bJ, aJ, eu, ev, ew, ex, ey, ez, eA, bK int32
	var z, bL, aK, eB, eC, eD, eE, eF, bM, eG, eH, bN, aL, eI, eJ, bO int32
	var A, bP, aM, eK, eL, eM, eN, eO, eP, eQ, bQ, bR, B, bS, aN, eR int32
	var eS, eT, eU, eV, eW, eX, eY, eZ, bT, C, e0, bU, D, bV, aO, e1 int32
	var e2, e3, e4, e5, e6, e7, bW, E, bX, aP, e8, e9, fa, fb, fc, bY int32
	var fd, fe, bZ, aQ, ff, fg, b0, F, b1, aR, fh, fi, fj, fk, fl, fm int32
	var fn, fo, fp, fq, b2, fr, fs, ft, fu, fv, fw, b3, aS, fx, fy, fz int32
	var fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, ah, fO int32
	var fP, b4, fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3 int32
	var f4, f5, f6, f7, f8, f9, b5 int32
	var d, ga, gb, aT, b6, gc, gd, b7, b8, ge, gf, b9, ca, gg, gh, cb int64
	var gi, gj, gk, aU, cc, gl, gm, gn, aV, gp, gq, gr, gs, cd, gt, gu int64
	var gv, ce, gw, gx, cf, gy, ai, cg, r, ch, gz, gA, gB, gC, gD, gE int64
	var gF, gG, gH, gI, s, gJ, gK, gL, gM, gN, n, ci, gO, gP, gQ, gR int64
	var gS, gT, gU, gV, cj, gW, gX, gY, gZ, g0, ck, g1, g2, g3, g4, g5 int64
	var cl, g6, g7, aW, g8, g9, ha, cm, hb, hc, hd, he, hf, cn, hg, hh int64
	var hi, hj, hk, co, hl, hm, hn, ho, hp, cp, hq, hr, hs, ht, hu, cq int64
	var G, hv, aX, cr, hw, hx, aY, hy, hz, hA, hB, cs, ct, hC, hD, hE int64
	var hF, hG, hH, hI, hJ, hK, hL, hM, hN, cu, cv, H, hO, aZ, cw, hP int64
	var hQ, hR, hS, hT, hU, hV, hW, hX, hY, hZ, h0, h1, h2, h3, h4, h5 int64
	var h6, h7, h8, h9, o, ia, cx, cy, cz, ib, ic, id, ie, ig, ih, ii int64
	var ij, I, ik, a0, cA, il, im, aj, in, io, ip, iq, cB, ir, is, it int64
	var iu, iv, a1, iw, ix, iy, iz, iA, cC, iB, J, K, iC, a2, cD, iD int64
	var iE, iF, iG, iH, ak, iI, iJ, iK, iL, a3, iM, iN, iO, iP, al, iQ int64
	var V, W, iR, iS, iT, iU, iV, iW, iX, iY, L, iZ, a4, cE, i0, i1 int64
	var a5, i2, i3, i4, i5, i6, i7, i8, i9, ja, jb, jc, jd, je, jf, jg int64
	var jh, ji, jj, cF, N, jk, a6, cG, jl, jm, jn, jo, jp, jq, jr, js int64
	var jt, ju, jv, jw, jx, jy, am, jz, jA, jB, jC, t, cH, O, jD, a7 int64
	var cI, jE, jF, an, a8, jG, jH, jI, jJ, cJ, jK, ao, jL, jM, jN, jO int64
	var a9, jP, jQ, jR, jS, jT, cK, jU, P, Q, jV, R, jW, ba, cL, jX int64
	var jY, jZ, j0, j1, ap, aq, j2, j3, j4, j5, j6, bb, bc, j7, j8, j9 int64
	var ka, ar, as, kb, X, at, Y, kc, kd, ke, kf, kg, kh, ki, kj, S int64
	var kk, bd, cM, kl, km, be, kn, ko, kp, kq, kr, ks, kt, ku, kv, kw int64
	var kx, ky, kz, kA, kB, kC, kD, kE, cN, kF, kG, cO, i, kH, kI, kJ int64
	var kK, kL, kM, bf, cP, kN, kO, cQ, kP, au, cR, kQ, kR, kS, av, kT int64
	var kU, kV, kW, kX, kY, kZ, k0, k1, k2, k3, k4, k5, k6, k7, k8, k9 int64
	var la, lb, lc, ld, le, cS, cT, lf, lg, lh, bg, li, lj, lk, bh, ll int64
	var lm, ln, lo, lp, cU, lq, lr, ls, lt, lu, lv, lw, bi, cV, lx, ly int64
	var lz, lA, lB, lC, lD, lE, lF, lG, lH, bj, lI, lJ, cW, lK, lL, lM int64
	var lN, lO, cX, lP, lQ, lR, lS, lT, cY, lU, lV, lW, cZ, lX, lY, lZ int64
	var bk, l4, l5, l6, l7, l8 int64
	var l9, c0, ma, bl, mb, mc, bm, md, me, mf, bn, j, u, g, mg, mh float64
	var mi, f, mj, mk, e, c1, ml, mm, c2, c3, mn, mo, mp, mq, mr, ms float64
	var c4, mt, bo, mu, mv, c5, mw, mx, p, my, c6, mz, mA, c7, mB, aw float64
	var mC, c8, mD, T, mE, mF, c9, ax, bp, ay, mG, Z, aa, mH, mI, da float64
	var mJ, bq, db, mK, mL, dc, mM, az, dd, h, q, ab, mN, mO, de, mP float64
	var aA, mQ, df, mR, U, ac, mS, mT, dg, aB, br, aC, mU, ad, ae, af float64
	var mV, mW, dh, mX, bs, di, dj, bt, k, l, mY, dk, mZ, dl, m0, aD float64
	var m1, m2, aE, dm, m3, bu, m4, m5, bv, m6, bw, m7, m8, dn, m9, na float64
	var bx, do, nb, nc, nd, ne, dp, nf, ng, by, nh, dq float64
	_, _, _ = eq, et, e0
	dr = m.G0
	b = dr - 4896
	m.G0 = b
	if 33030144 <= uint32(b+2816) {
		goto W
	}
	ds = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ds-(b+2816)) < 131073 {
		goto W
	}
	Fn8678(m, b+2816)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
W:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = d
	ga = *(*int64)(unsafe.Add(a, _consts[54]))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = ga
	gb = *(*int64)(unsafe.Add(a, _consts[55]))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = gb
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = d
	Fn9881(m, b+2800, b+2400, b+2384)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	aT = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = aT
	b6 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = aT
	gc = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = gd
	Fn9878(m, b+2784, b+2368, b+2352)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	b7 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = b7
	b8 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = b7
	ge = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = gf
	Fn9878(m, b+2768, b+2336, b+2320)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	b9 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = b9
	ca = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = b9
	gg = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = gh
	Fn9878(m, b+2752, b+2304, b+2288)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	cb = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if cb != 72 {
		goto aW
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = 1
	dy = *(*int32)(unsafe.Add(a, _consts[4]))
	l9 = *(*float64)(unsafe.Add(a, uint32(l2)))
	dz = *(*int32)(unsafe.Add(a, uint32(dy+base.I32_trunc_sat_f64_u(l9))))
	c0 = base.F64_convert_i32_u(dz)
	*(*float64)(unsafe.Add(a, uint32(b)+2720)) = c0
	aU = aT
	bl = c0
aX:
	cc = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	if cc != 72 {
		goto aY
	}
	dB = *(*int32)(unsafe.Add(a, _consts[4]))
	mb = *(*float64)(unsafe.Add(a, uint32(l3)))
	dC = *(*int32)(unsafe.Add(a, uint32(dB+base.I32_trunc_sat_f64_u(mb))))
	bm = base.F64_convert_i32_u(dC)
	aV = 1
aZ:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = aV
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = aU
	if aU != 1 {
		goto X
	}
	if aV != 1 {
		goto X
	}
	if base.F64_lt(bl, bm) != 0 {
		goto Y
	}
a0:
	if cc != 72 {
		goto a1
	}
	ce = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = ce
	dJ = *(*int32)(unsafe.Add(a, _consts[4]))
	me = *(*float64)(unsafe.Add(a, uint32(l3)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ+base.I32_trunc_sat_f64_u(me))))
	*(*float64)(unsafe.Add(a, uint32(b)+2704)) = base.F64_convert_i32_u(dK)
	ai = ce
z:
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = ai
	mf = *(*float64)(unsafe.Add(a, uint32(b)+2704))
	*(*float64)(unsafe.Add(a, uint32(b)+2736)) = mf
	cg = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = 0
	c = *(*int32)(unsafe.Add(a, _consts[4]))
	bn = float64(0)
	r = cg
	j = bn
	u = bn
	g = bn
a2:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = j
	ch = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = ch
	gz = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	if gz != ch {
		goto a3
	}
	mg = *(*float64)(unsafe.Add(a, uint32(b)+2736))
	if base.F64_lt(j, mg) != 0 {
		goto Z
	}
a4:
	bf = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if bf != 72 {
		goto a5
	}
	cP = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = cP
	fr = *(*int32)(unsafe.Add(a, _consts[4]))
	mZ = *(*float64)(unsafe.Add(a, uint32(l2)))
	fs = *(*int32)(unsafe.Add(a, uint32(fr+base.I32_trunc_sat_f64_u(mZ))))
	dl = base.F64_convert_i32_u(fs)
	*(*float64)(unsafe.Add(a, uint32(b)+2720)) = dl
	au = cP
	aD = dl
a6:
	cR = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	if cR != 72 {
		goto a7
	}
	fu = *(*int32)(unsafe.Add(a, _consts[4]))
	m1 = *(*float64)(unsafe.Add(a, uint32(l3)))
	fv = *(*int32)(unsafe.Add(a, uint32(fu+base.I32_trunc_sat_f64_u(m1))))
	aE = base.F64_convert_i32_u(fv)
	av = 1
a8:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = av
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = au
	if au != 1 {
		goto a9
	}
	if av != 1 {
		goto e
	}
	if base.F64_ne(aD, aE) != 0 {
		goto e
	}
A:
	k1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = k1
	k2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = k2
	Fn10157(m, b+4880, b+2048, 1196888, 6350648)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	k3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = k3
	k4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = k4
	if base.F64_eq(g, float64(0)) != 0 {
		goto aa
	}
	k5 = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = k5
	k6 = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = k6
	fA = Fn10129(m, b+2032, 1197512, 6)
	a = m.M
	if fA != 0 {
		goto ba
	}
	k7 = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = k7
	k8 = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = k8
	fB = Fn10129(m, b+2016, 1110368, 7)
	a = m.M
	if fB == 0 {
		goto aa
	}
ba:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = g
c:
	m.G0 = b + 4896
	return
a:
	return
aW:
	gi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = gj
	Fn9872(m, b+2720, b+2272)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	gk = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	ma = *(*float64)(unsafe.Add(a, uint32(b)+2720))
	aU = gk
	bl = ma
	goto aX
aY:
	gl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = gm
	Fn9872(m, b+4880, b+2256)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	gn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	mc = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	bm = mc
	aV = gn
	goto aZ
Y:
	if cb != 72 {
		goto bb
	}
	cd = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = cd
	dG = *(*int32)(unsafe.Add(a, _consts[4]))
	md = *(*float64)(unsafe.Add(a, uint32(l2)))
	dH = *(*int32)(unsafe.Add(a, uint32(dG+base.I32_trunc_sat_f64_u(md))))
	*(*float64)(unsafe.Add(a, uint32(b)+2704)) = base.F64_convert_i32_u(dH)
	ai = cd
	goto z
X:
	gp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = gs
	dE = Fn10149(m, b+2240, b+2224)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	if dE != -1 {
		goto a0
	}
	goto Y
bb:
	gt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = gu
	Fn9872(m, b+2704, b+2192)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	gv = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	ai = gv
	goto z
a1:
	gw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = gx
	Fn9872(m, b+4880, b+2208)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = cf
	gy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = gy
	ai = cf
	goto z
bc:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = p
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = o
	if o != 1 {
		goto ab
	}
	kH = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	if kH != 1 {
		goto ab
	}
	mY = *(*float64)(unsafe.Add(a, uint32(b)+2640))
	b2 = base.F64_lt(mY, p)
bd:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	if b2 != 0 {
		goto be
	}
	dk = float64(1)
bf:
	*(*float64)(unsafe.Add(a, uint32(b)+2720)) = dk
	kM = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kM
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = 1
	goto c
Z:
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2720)) = j
	dO = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if dO != 195 {
		goto B
	}
	if base.F64_ge(j, float64(0)) == 0 {
		goto B
	}
	mh = *(*float64)(unsafe.Add(a, uint32(l2)))
	bz = c + base.I32_trunc_sat_f64_u(mh)
	dP = *(*int32)(unsafe.Add(a, uint32(bz)))
	if base.F64_lt(j, base.F64_convert_i32_s(dP)) == 0 {
		goto B
	}
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(bz+base.I32_trunc_sat_f64_u(j))+4)))
	s = 1
	f = base.F64_convert_i32_u(dQ)
bg:
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2720)) = j
	dS = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if dS != 195 {
		goto C
	}
	if base.F64_ge(j, float64(0)) == 0 {
		goto C
	}
	mj = *(*float64)(unsafe.Add(a, uint32(l3)))
	bA = c + base.I32_trunc_sat_f64_u(mj)
	dT = *(*int32)(unsafe.Add(a, uint32(bA)))
	if base.F64_lt(j, base.F64_convert_i32_s(dT)) == 0 {
		goto C
	}
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(bA+base.I32_trunc_sat_f64_u(j))+4)))
	n = 1
	e = base.F64_convert_i32_u(dU)
bh:
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = e
	c1 = *(*float64)(unsafe.Add(a, uint32(b)+2672))
	ci = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	if ci != 1 {
		goto bi
	}
	if n != 1 {
		goto f
	}
	if base.F64_ne(c1, e) != 0 {
		goto f
	}
	i = r
	k = u
	l = g
b:
	r = i
	j = base.F64_add(j, float64(1))
	u = k
	g = l
	goto a2
a3:
	gA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = gD
	dM = Fn10149(m, b+2176, b+2160)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	if dM != -1 {
		goto a4
	}
	goto Z
B:
	gE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = gH
	Fn9869(m, b+4880, b+1616, b+1600)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	gI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	mi = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	s = gI
	f = mi
	goto bg
C:
	gJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = gM
	Fn9869(m, b+4880, b+1584, b+1568)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	gN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	mk = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	n = gN
	e = mk
	goto bh
g:
	goto bc
f:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = 4648418502888128512
	cj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = cj
	gW = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	if gW != cj {
		goto bj
	}
	ml = *(*float64)(unsafe.Add(a, uint32(b)+2672))
	if base.F64_ge(ml, float64(592)) == 0 {
		goto ac
	}
D:
	cl = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cl
	*(*int64)(unsafe.Add(a, uint32(l0))) = cl
	goto c
bi:
	bB = base.I32_wrap_i64(n)
	aF = base.I32_wrap_i64(ci)
	if aF&-129 != 67 {
		goto bk
	}
	if bB&-129 == 67 {
		goto bl
	}
bk:
	if aF != bB {
		goto f
	}
	if aF != 4 {
		goto bm
	}
	gO = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = gR
	dW = Fn10146(m, b+1552, b+1536)
	a = m.M
	if dW != 0 {
		goto f
	}
	i = r
	k = u
	l = g
	goto b
bl:
	gS = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = gV
	dX = Fn10130(m, b+1520, b+1504)
	a = m.M
	if dX != 0 {
		i = r
		k = u
		l = g
		goto b
	}
	goto f
bm:
	if base.I32_trunc_sat_f64_u(c1) != base.I32_trunc_sat_f64_u(e) {
		goto f
	}
	i = r
	k = u
	l = g
	goto b
ad:
	g6 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = g7
	Fn10157(m, b+4880, b+1424, 1141936, 6350504)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = aW
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = g8
	if 1 < uint64(aW+-1) {
		goto bn
	}
	c2 = *(*float64)(unsafe.Add(a, uint32(b)+2720))
	c3 = float64(0)
	if base.F64_gt(c2, c3)|base.F64_lt(c2, c3) == 1 {
		goto ae
	}
h:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+2792))
	if ag != 72 {
		goto bo
	}
	if s != 1 {
		goto E
	}
	if base.F64_gt(f, float64(-1)) == 0 {
		goto af
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto af
	}
	v = base.I32_trunc_sat_f64_u(f)
bp:
	if 2147483646 < uint32(v) {
		goto ag
	}
	if base.F64_ne(f, base.F64_convert_i32_u(v)) != 0 {
		goto ag
	}
	mr = *(*float64)(unsafe.Add(a, uint32(b)+2784))
	bD = base.I32_trunc_sat_f64_u(mr)
	aG = c + bD
	ec = *(*int32)(unsafe.Add(a, uint32(aG)))
	if uint32(ec) <= uint32(v) {
		goto l
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	if uint32(ed) <= uint32(v) {
		goto l
	}
	ee = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	G = *(*int64)(unsafe.Add(a, uint32(c+ee+v<<3)))
	if G == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(G) {
		goto bq
	}
	aY = 1
	bo = base.F64_reinterpret_i64(G)
ah:
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = aY
	*(*float64)(unsafe.Add(a, uint32(b)+2720)) = bo
br:
	hI = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = hJ
bs:
	if n != 1 {
		goto F
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto ai
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto ai
	}
	w = base.I32_trunc_sat_f64_u(e)
bt:
	if 2147483646 < uint32(w) {
		goto aj
	}
	if base.F64_ne(e, base.F64_convert_i32_u(w)) != 0 {
		goto aj
	}
	mu = *(*float64)(unsafe.Add(a, uint32(b)+2784))
	bF = base.I32_trunc_sat_f64_u(mu)
	aH = c + bF
	ej = *(*int32)(unsafe.Add(a, uint32(aH)))
	if uint32(ej) <= uint32(w) {
		goto m
	}
	ek = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	if uint32(ek) <= uint32(w) {
		goto m
	}
	el = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	H = *(*int64)(unsafe.Add(a, uint32(c+el+w<<3)))
	if H == 0 {
		goto m
	}
	if 18444492273895866367 < uint64(H) {
		goto bu
	}
	o = 1
	p = base.F64_reinterpret_i64(H)
G:
	ia = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = ia
	cx = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = cx
	if cx != 1 {
		goto bv
	}
	my = *(*float64)(unsafe.Add(a, uint32(b)+2720))
	if base.F64_eq(my, float64(-1)) != 0 {
		goto bw
	}
bv:
	eq = base.B2i32(o != 1)
	if o != 1 {
		goto ak
	}
	if base.F64_ne(p, float64(-1)) != 0 {
		goto ak
	}
bw:
	cy = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cy
	*(*int64)(unsafe.Add(a, uint32(l0))) = cy
	goto c
ac:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = 4648418502888128512
	ck = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = ck
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	if g1 != ck {
		goto bx
	}
	mm = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	if base.F64_ge(mm, float64(592)) != 0 {
		goto D
	}
	goto ad
bj:
	gX = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = g0
	dY = Fn10149(m, b+1488, b+1472)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	if uint32(dY) < 2 {
		goto D
	}
	goto ac
bx:
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = g5
	d0 = Fn10149(m, b+1456, b+1440)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	if 1 < uint32(d0) {
		goto ad
	}
	goto D
ae:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = 4631952216750555136
	cm = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = cm
	hb = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	if hb != cm {
		goto by
	}
	mn = *(*float64)(unsafe.Add(a, uint32(b)+2672))
	if base.F64_ge(mn, float64(48)) != 0 {
		goto al
	}
H:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = 4631952216750555136
	co = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = co
	hl = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	if hl != co {
		goto bz
	}
	mp = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	if base.F64_ge(mp, float64(48)) == 0 {
		goto h
	}
bA:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = 4633218854145753088
	cp = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = cp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	if hq != cp {
		goto bB
	}
	mq = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	if base.F64_le(mq, float64(57)) == 0 {
		goto h
	}
I:
	cq = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cq
	*(*int64)(unsafe.Add(a, uint32(l0))) = cq
	goto c
bn:
	if aW == 0 {
		goto h
	}
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = ha
	d3 = Fn10003(m, b+1408)
	a = m.M
	if d3 == 0 {
		goto h
	}
	goto ae
al:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = 4633218854145753088
	cn = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = cn
	hg = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	if hg != cn {
		goto bC
	}
	mo = *(*float64)(unsafe.Add(a, uint32(b)+2672))
	if base.F64_le(mo, float64(57)) == 0 {
		goto H
	}
	goto I
by:
	hc = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = hf
	d4 = Fn10149(m, b+1392, b+1376)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	if 1 < uint32(d4) {
		goto H
	}
	goto al
bC:
	hh = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = hk
	d6 = Fn10149(m, b+1360, b+1344)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	if d6 < 1 {
		goto I
	}
	goto H
bz:
	hm = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = hp
	d8 = Fn10149(m, b+1328, b+1312)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	if 1 < uint32(d8) {
		goto h
	}
	goto bA
bB:
	hr = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = hu
	ea = Fn10149(m, b+1296, b+1280)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	if 0 < ea {
		goto h
	}
	goto I
J:
	mx = *(*float64)(unsafe.Add(a, uint32(b)+2720))
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	o = h9
	p = mx
	goto G
F:
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = h6
	Fn9878(m, b+4880, b+1120, b+1104)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = h8
	goto J
am:
	if bG == 0 {
		goto F
	}
	if n != 1 {
		goto F
	}
	hX = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = h0
	Fn9060(m, b+4880, b+1200, b+1184)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = h2
	goto J
E:
	hK = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = hN
	Fn9878(m, b+4880, b+1232, b+1216)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	cu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = cu
	if ag == 72 {
		goto bs
	}
	bG = base.B2i32(ag&-129 == 67)
	goto am
ag:
	hC = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = hF
	Fn9878(m, b+4880, b+1168, b+1152)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	hG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = hH
	goto br
bo:
	if ag&-129 != 67 {
		goto E
	}
	if s != 1 {
		goto E
	}
	hy = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = hB
	Fn9060(m, b+4880, b+1264, b+1248)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	cs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = cs
	bG = 1
	goto am
af:
	if base.F64_gt(f, float64(0)) != 0 {
		goto bD
	}
	bC = 0
bE:
	v = bC
	goto bp
bD:
	bC = -1
	goto bE
l:
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = base.F64_convert_i32_u(bD)
	cr = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = cr
	hw = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = hw
	Fn9424(m, b+4880, b+1136, v)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	hx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	mt = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	aY = hx
	bo = mt
	goto ah
bq:
	if G&4398046511104 == 0 {
		goto bF
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(G)), float64(2.251799813685248e+15))
	hv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	ms = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	aX = hv
	c4 = ms
bG:
	if base.I32_wrap_i64(aX) != 0 {
		aY = aX
		bo = c4
		goto ah
	}
	goto l
bF:
	aX = int64(uint64(G)>>43) & 255
	c4 = base.F64_convert_i32_u(base.I32_wrap_i64(G))
	goto bG
ai:
	if base.F64_gt(e, float64(0)) != 0 {
		goto bH
	}
	bE = 0
bI:
	w = bE
	goto bt
bH:
	bE = -1
	goto bI
aj:
	hR = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = hU
	Fn9878(m, b+4880, b+1088, b+1072)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	hV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = hW
	goto J
m:
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = base.F64_convert_i32_u(bF)
	cw = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cw
	hP = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = hP
	Fn9424(m, b+4880, b+1056, w)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	mw = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	o = hQ
	p = mw
	goto G
bu:
	if H&4398046511104 == 0 {
		goto bJ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(H)), float64(2.251799813685248e+15))
	hO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	mv = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	aZ = hO
	c5 = mv
bK:
	if base.I32_wrap_i64(aZ) != 0 {
		o = aZ
		p = c5
		goto G
	}
	goto m
bJ:
	aZ = int64(uint64(H)>>43) & 255
	c5 = base.F64_convert_i32_u(base.I32_wrap_i64(H))
	goto bK
ak:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = o
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = p
	c6 = *(*float64)(unsafe.Add(a, uint32(b)+2640))
	cz = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	if cz != 1 {
		goto bL
	}
	if o != 1 {
		goto g
	}
	if base.F64_ne(c6, p) != 0 {
		goto g
	}
K:
	if base.F64_ne(g, float64(0)) != 0 {
		h = g
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+2776))
	et = base.B2i32(x != 72)
	if x != 72 {
		goto bM
	}
	if s != 1 {
		goto L
	}
	if base.F64_gt(f, float64(-1)) == 0 {
		goto an
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto an
	}
	y = base.I32_trunc_sat_f64_u(f)
bN:
	if 2147483646 < uint32(y) {
		goto ao
	}
	if base.F64_ne(f, base.F64_convert_i32_u(y)) != 0 {
		goto ao
	}
	mz = *(*float64)(unsafe.Add(a, uint32(b)+2768))
	bJ = base.I32_trunc_sat_f64_u(mz)
	aJ = c + bJ
	eu = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if uint32(eu) <= uint32(y) {
		goto n
	}
	ev = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	if uint32(ev) <= uint32(y) {
		goto n
	}
	ew = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	I = *(*int64)(unsafe.Add(a, uint32(c+ew+y<<3)))
	if I == 0 {
		goto n
	}
	if 18444492273895866367 < uint64(I) {
		goto bO
	}
	aj = 1
	aw = base.F64_reinterpret_i64(I)
ap:
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = aj
	*(*float64)(unsafe.Add(a, uint32(b)+2720)) = aw
	J = aj
	T = aw
aq:
	if n != 1 {
		a3 = J
		bp = T
		goto M
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto ar
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto ar
	}
	z = base.I32_trunc_sat_f64_u(e)
bP:
	if 2147483646 < uint32(z) {
		goto as
	}
	if base.F64_ne(e, base.F64_convert_i32_u(z)) != 0 {
		goto as
	}
	mE = *(*float64)(unsafe.Add(a, uint32(b)+2768))
	bL = base.I32_trunc_sat_f64_u(mE)
	aK = c + bL
	eB = *(*int32)(unsafe.Add(a, uint32(aK)))
	if uint32(eB) <= uint32(z) {
		goto o
	}
	eC = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	if uint32(eC) <= uint32(z) {
		goto o
	}
	eD = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	K = *(*int64)(unsafe.Add(a, uint32(c+eD+z<<3)))
	if K == 0 {
		goto o
	}
	if 18444492273895866367 < uint64(K) {
		goto bQ
	}
	V = 1
	W = J
	Z = base.F64_reinterpret_i64(K)
	aa = T
at:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = V
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = W
	if W != 1 {
		goto bR
	}
	if V != 1 {
		goto i
	}
	if base.F64_ne(aa, Z) != 0 {
		goto i
	}
	h = g
k:
	q = *(*float64)(unsafe.Add(a, uint32(b)+2688))
	t = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	if t != 1 {
		goto bS
	}
	if base.F64_eq(q, float64(0)) != 0 {
		goto au
	}
	i = 1
	k = q
	l = h
	goto b
bL:
	bH = base.I32_wrap_i64(o)
	aI = base.I32_wrap_i64(cz)
	if aI&-129 != 67 {
		goto bT
	}
	if bH&-129 == 67 {
		goto bU
	}
bT:
	if aI != bH {
		goto g
	}
	if aI != 4 {
		goto bV
	}
	ib = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ie
	er = Fn10146(m, b+1040, b+1024)
	a = m.M
	if er != 0 {
		goto g
	}
	goto K
bV:
	if base.I32_trunc_sat_f64_u(c6) != base.I32_trunc_sat_f64_u(p) {
		goto g
	}
	goto K
bU:
	ig = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ij
	es = Fn10130(m, b+1008, b+992)
	a = m.M
	if es != 0 {
		goto K
	}
	goto g
p:
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	mG = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	V = iQ
	W = al
	Z = mG
	aa = ay
	goto at
M:
	iM = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = iP
	Fn9878(m, b+4880, b+800, b+784)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	al = a3
	ay = bp
	goto p
av:
	if bM == 0 {
		a3 = ak
		bp = ax
		goto M
	}
	if n != 1 {
		a3 = ak
		bp = ax
		goto M
	}
	iI = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = iL
	Fn9060(m, b+4880, b+880, b+864)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	al = ak
	ay = ax
	goto p
ao:
	ix = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = iA
	Fn9878(m, b+4880, b+848, b+832)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = cC
	iB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = iB
	mD = *(*float64)(unsafe.Add(a, uint32(b)+2720))
	J = cC
	T = mD
	goto aq
L:
	is = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = is
	it = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = iv
	Fn9878(m, b+4880, b+912, b+896)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = a1
	iw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = iw
	c8 = *(*float64)(unsafe.Add(a, uint32(b)+2720))
	if x == 72 {
		J = a1
		T = c8
		goto aq
	}
	ak = a1
	ax = c8
	bM = base.B2i32(x&-129 == 67)
	goto av
bM:
	if x&-129 != 67 {
		goto L
	}
	if s != 1 {
		goto L
	}
	in = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = in
	io = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = iq
	Fn9060(m, b+4880, b+944, b+928)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	cB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = cB
	ir = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = ir
	mC = *(*float64)(unsafe.Add(a, uint32(b)+2720))
	ak = cB
	ax = mC
	bM = 1
	goto av
an:
	if base.F64_gt(f, float64(0)) != 0 {
		goto bW
	}
	bI = 0
bX:
	y = bI
	goto bN
bW:
	bI = -1
	goto bX
n:
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = base.F64_convert_i32_u(bJ)
	cA = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cA
	il = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = il
	Fn9424(m, b+4880, b+816, y)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	im = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	mB = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	aj = im
	aw = mB
	goto ap
bO:
	if I&4398046511104 == 0 {
		goto bY
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(I)), float64(2.251799813685248e+15))
	ik = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	mA = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	a0 = ik
	c7 = mA
bZ:
	if base.I32_wrap_i64(a0) != 0 {
		aj = a0
		aw = c7
		goto ap
	}
	goto n
bY:
	a0 = int64(uint64(I)>>43) & 255
	c7 = base.F64_convert_i32_u(base.I32_wrap_i64(I))
	goto bZ
ar:
	if base.F64_gt(e, float64(0)) != 0 {
		goto b0
	}
	bK = 0
b1:
	z = bK
	goto bP
b0:
	bK = -1
	goto b1
as:
	iE = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = iH
	Fn9878(m, b+4880, b+768, b+752)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	al = J
	ay = T
	goto p
o:
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = base.F64_convert_i32_u(bL)
	cD = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cD
	iD = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = iD
	Fn9424(m, b+4880, b+736, z)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	al = J
	ay = T
	goto p
bQ:
	if K&4398046511104 == 0 {
		goto b2
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(K)), float64(2.251799813685248e+15))
	iC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	mF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	a2 = iC
	c9 = mF
b3:
	if base.I32_wrap_i64(a2) != 0 {
		V = a2
		W = J
		Z = c9
		aa = T
		goto at
	}
	goto o
b2:
	a2 = int64(uint64(K)>>43) & 255
	c9 = base.F64_convert_i32_u(base.I32_wrap_i64(K))
	goto b3
i:
	if x != 72 {
		goto b4
	}
	if s != 1 {
		goto N
	}
	if base.F64_gt(f, float64(-1)) == 0 {
		goto aw
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto aw
	}
	A = base.I32_trunc_sat_f64_u(f)
b5:
	if 2147483646 < uint32(A) {
		goto ax
	}
	if base.F64_ne(f, base.F64_convert_i32_u(A)) != 0 {
		goto ax
	}
	mH = *(*float64)(unsafe.Add(a, uint32(b)+2768))
	bP = base.I32_trunc_sat_f64_u(mH)
	aM = c + bP
	eK = *(*int32)(unsafe.Add(a, uint32(aM)))
	if uint32(eK) <= uint32(A) {
		goto q
	}
	eL = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	if uint32(eL) <= uint32(A) {
		goto q
	}
	eM = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	L = *(*int64)(unsafe.Add(a, uint32(c+eM+A<<3)))
	if L == 0 {
		goto q
	}
	if 18444492273895866367 < uint64(L) {
		goto b6
	}
	a5 = 1
	bq = base.F64_reinterpret_i64(L)
ay:
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = a5
	*(*float64)(unsafe.Add(a, uint32(b)+2720)) = bq
O:
	cF = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	db = *(*float64)(unsafe.Add(a, uint32(b)+2720))
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+2776))
	if bQ != 72 {
		goto b7
	}
	if n != 1 {
		goto P
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto az
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto az
	}
	B = base.I32_trunc_sat_f64_u(e)
b8:
	if 2147483646 < uint32(B) {
		goto aA
	}
	if base.F64_ne(e, base.F64_convert_i32_u(B)) != 0 {
		goto aA
	}
	mK = *(*float64)(unsafe.Add(a, uint32(b)+2768))
	bS = base.I32_trunc_sat_f64_u(mK)
	aN = c + bS
	eR = *(*int32)(unsafe.Add(a, uint32(aN)))
	if uint32(eR) <= uint32(B) {
		goto r
	}
	eS = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	if uint32(eS) <= uint32(B) {
		goto r
	}
	eT = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	N = *(*int64)(unsafe.Add(a, uint32(c+eT+B<<3)))
	if N == 0 {
		goto r
	}
	if 18444492273895866367 < uint64(N) {
		goto b9
	}
	am = 1
	az = base.F64_reinterpret_i64(N)
aB:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = db
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = am
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = az
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = cF
	if cF != 1 {
		goto aC
	}
	if am != 1 {
		goto aC
	}
	bT = base.F64_lt(db, az)
ca:
	if bT != 0 {
		goto cb
	}
	dd = float64(1)
cc:
	h = dd
	goto k
bR:
	bN = base.I32_wrap_i64(V)
	aL = base.I32_wrap_i64(W)
	if aL&-129 != 67 {
		goto cd
	}
	if bN&-129 == 67 {
		goto ce
	}
cd:
	if aL != bN {
		goto i
	}
	if aL != 4 {
		goto cf
	}
	iR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = iU
	eI = Fn10146(m, b+720, b+704)
	a = m.M
	if eI != 0 {
		goto i
	}
	h = g
	goto k
ce:
	iV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = iY
	eJ = Fn10130(m, b+688, b+672)
	a = m.M
	if eJ != 0 {
		h = g
		goto k
	}
	goto i
cf:
	if base.I32_trunc_sat_f64_u(aa) != base.I32_trunc_sat_f64_u(Z) {
		goto i
	}
	h = g
	goto k
N:
	je = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = je
	jf = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = jh
	Fn9878(m, b+4880, b+624, b+608)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	ji = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = jj
	goto O
b4:
	if x&-129 != 67 {
		goto N
	}
	if s != 1 {
		goto N
	}
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = jb
	Fn9060(m, b+4880, b+656, b+640)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	jc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = jd
	goto O
aw:
	if base.F64_gt(f, float64(0)) != 0 {
		goto cg
	}
	bO = 0
ch:
	A = bO
	goto b5
cg:
	bO = -1
	goto ch
ax:
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = i5
	Fn9878(m, b+4880, b+592, b+576)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = i7
	goto O
q:
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = base.F64_convert_i32_u(bP)
	cE = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cE
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = i0
	Fn9424(m, b+4880, b+560, A)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	mJ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	a5 = i1
	bq = mJ
	goto ay
b6:
	if L&4398046511104 == 0 {
		goto ci
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(L)), float64(2.251799813685248e+15))
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	mI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	a4 = iZ
	da = mI
cj:
	if base.I32_wrap_i64(a4) != 0 {
		a5 = a4
		bq = da
		goto ay
	}
	goto q
ci:
	a4 = int64(uint64(L)>>43) & 255
	da = base.F64_convert_i32_u(base.I32_wrap_i64(L))
	goto cj
s:
	jy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	mM = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	am = jy
	az = mM
	goto aB
P:
	ju = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = jv
	jw = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = jx
	Fn9878(m, b+4880, b+512, b+496)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	goto s
b7:
	if bQ&-129 != 67 {
		goto P
	}
	if n != 1 {
		goto P
	}
	jq = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = jr
	js = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = jt
	Fn9060(m, b+4880, b+544, b+528)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	goto s
az:
	if base.F64_gt(e, float64(0)) != 0 {
		goto ck
	}
	bR = 0
cl:
	B = bR
	goto b8
ck:
	bR = -1
	goto cl
aA:
	jm = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = jp
	Fn9878(m, b+4880, b+480, b+464)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	goto s
r:
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = base.F64_convert_i32_u(bS)
	cG = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cG
	jl = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = jl
	Fn9424(m, b+4880, b+448, B)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	goto s
b9:
	if N&4398046511104 == 0 {
		goto cm
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(N)), float64(2.251799813685248e+15))
	jk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	mL = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	a6 = jk
	dc = mL
cn:
	if base.I32_wrap_i64(a6) != 0 {
		am = a6
		az = dc
		goto aB
	}
	goto r
cm:
	a6 = int64(uint64(N)>>43) & 255
	dc = base.F64_convert_i32_u(base.I32_wrap_i64(N))
	goto cn
aC:
	jz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = jA
	jB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = jC
	eY = Fn10149(m, b+432, b+416)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	bT = base.B2i32(eY == -1)
	goto ca
cb:
	dd = float64(-1)
	goto cc
au:
	C = *(*int32)(unsafe.Add(a, uint32(b)+2760))
	e0 = base.B2i32(C != 72)
	if C != 72 {
		goto co
	}
	cH = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	if cH != 1 {
		ao = cH
		goto Q
	}
	ab = *(*float64)(unsafe.Add(a, uint32(b)+2672))
	if base.F64_gt(ab, float64(-1)) == 0 {
		goto aD
	}
	if base.F64_lt(ab, float64(4.294967296e+09)) == 0 {
		goto aD
	}
	D = base.I32_trunc_sat_f64_u(ab)
cp:
	if 2147483646 < uint32(D) {
		goto aE
	}
	if base.F64_ne(ab, base.F64_convert_i32_u(D)) != 0 {
		goto aE
	}
	mN = *(*float64)(unsafe.Add(a, uint32(b)+2752))
	bV = base.I32_trunc_sat_f64_u(mN)
	aO = c + bV
	e1 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if uint32(e1) <= uint32(D) {
		goto t
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	if uint32(e2) <= uint32(D) {
		goto t
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	O = *(*int64)(unsafe.Add(a, uint32(c+e3+D<<3)))
	if O == 0 {
		goto t
	}
	if 18444492273895866367 < uint64(O) {
		goto cq
	}
	an = 1
	aA = base.F64_reinterpret_i64(O)
aF:
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = an
	*(*float64)(unsafe.Add(a, uint32(b)+2720)) = aA
	P = an
	Q = 1
	U = aA
aG:
	jV = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	if jV != 1 {
		bb = P
		bc = Q
		br = U
		goto R
	}
	ac = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	if base.F64_gt(ac, float64(-1)) == 0 {
		goto aH
	}
	if base.F64_lt(ac, float64(4.294967296e+09)) == 0 {
		goto aH
	}
	E = base.I32_trunc_sat_f64_u(ac)
cr:
	if 2147483646 < uint32(E) {
		goto aI
	}
	if base.F64_ne(ac, base.F64_convert_i32_u(E)) != 0 {
		goto aI
	}
	mS = *(*float64)(unsafe.Add(a, uint32(b)+2752))
	bX = base.I32_trunc_sat_f64_u(mS)
	aP = c + bX
	e8 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if uint32(e8) <= uint32(E) {
		goto u
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	if uint32(e9) <= uint32(E) {
		goto u
	}
	fa = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	R = *(*int64)(unsafe.Add(a, uint32(c+fa+E<<3)))
	if R == 0 {
		goto u
	}
	if 18444492273895866367 < uint64(R) {
		goto cs
	}
	X = P
	at = Q
	ad = U
	Y = 1
	ae = base.F64_reinterpret_i64(R)
aJ:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = Y
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = X
	if X != 1 {
		goto ct
	}
	if Y != 1 {
		goto j
	}
	if base.F64_ne(ad, ae) != 0 {
		goto j
	}
	i = t
	k = q
	l = h
	goto b
bS:
	if base.I32_wrap_i64(t) != 1 {
		i = t
		k = q
		l = h
		goto b
	}
	if base.I32_trunc_sat_f64_u(q) != 0 {
		i = t
		k = q
		l = h
		goto b
	}
	goto au
v:
	kb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	mU = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	X = ar
	at = as
	ad = aC
	Y = kb
	ae = mU
	goto aJ
R:
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = j7
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j8
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = j9
	ka = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ka
	Fn9878(m, b+4880, b+256, b+240)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	ar = bb
	as = bc
	aC = br
	goto v
aK:
	if bY == 0 {
		bb = ap
		bc = aq
		br = aB
		goto R
	}
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	if j2 != 1 {
		bb = ap
		bc = aq
		br = aB
		goto R
	}
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = j3
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = j4
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = j5
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = j6
	Fn9060(m, b+4880, b+336, b+320)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	ar = ap
	as = aq
	aC = aB
	goto v
aE:
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = jR
	jS = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = jS
	jT = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = jT
	Fn9878(m, b+4880, b+304, b+288)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	cK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = cK
	jU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = jU
	mR = *(*float64)(unsafe.Add(a, uint32(b)+2720))
	P = cK
	Q = 1
	U = mR
	goto aG
Q:
	jL = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = jN
	jO = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = jO
	Fn9878(m, b+4880, b+368, b+352)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = a9
	jP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = jP
	df = *(*float64)(unsafe.Add(a, uint32(b)+2720))
	if C == 72 {
		P = a9
		Q = ao
		U = df
		goto aG
	}
	ap = a9
	aq = ao
	aB = df
	bY = base.B2i32(C&-129 == 67)
	goto aK
co:
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	if C&-129 != 67 {
		ao = a8
		goto Q
	}
	if a8 != 1 {
		ao = a8
		goto Q
	}
	jG = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = jG
	jH = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = jH
	jI = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = jJ
	Fn9060(m, b+4880, b+400, b+384)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = cJ
	jK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = jK
	mQ = *(*float64)(unsafe.Add(a, uint32(b)+2720))
	ap = cJ
	aq = 1
	aB = mQ
	bY = 1
	goto aK
aD:
	if base.F64_gt(ab, float64(0)) != 0 {
		goto cu
	}
	bU = 0
cv:
	D = bU
	goto cp
cu:
	bU = -1
	goto cv
t:
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = base.F64_convert_i32_u(bV)
	cI = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cI
	jE = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = jE
	Fn9424(m, b+4880, b+272, D)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	jF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	mP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	an = jF
	aA = mP
	goto aF
cq:
	if O&4398046511104 == 0 {
		goto cw
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(O)), float64(2.251799813685248e+15))
	jD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	mO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	a7 = jD
	de = mO
cx:
	if base.I32_wrap_i64(a7) != 0 {
		an = a7
		aA = de
		goto aF
	}
	goto t
cw:
	a7 = int64(uint64(O)>>43) & 255
	de = base.F64_convert_i32_u(base.I32_wrap_i64(O))
	goto cx
aH:
	if base.F64_gt(ac, float64(0)) != 0 {
		goto cy
	}
	bW = 0
cz:
	E = bW
	goto cr
cy:
	bW = -1
	goto cz
aI:
	jY = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = jY
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = jZ
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = j0
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = j1
	Fn9878(m, b+4880, b+224, b+208)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	ar = P
	as = Q
	aC = U
	goto v
u:
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = base.F64_convert_i32_u(bX)
	cL = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cL
	jX = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = jX
	Fn9424(m, b+4880, b+192, E)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	ar = P
	as = Q
	aC = U
	goto v
cs:
	if R&4398046511104 == 0 {
		goto cA
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(R)), float64(2.251799813685248e+15))
	jW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	mT = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	ba = jW
	dg = mT
cB:
	if base.I32_wrap_i64(ba) != 0 {
		X = P
		at = Q
		ad = U
		Y = ba
		ae = dg
		goto aJ
	}
	goto u
cA:
	ba = int64(uint64(R)>>43) & 255
	dg = base.F64_convert_i32_u(base.I32_wrap_i64(R))
	goto cB
j:
	if C != 72 {
		goto cC
	}
	if at != 1 {
		goto S
	}
	af = *(*float64)(unsafe.Add(a, uint32(b)+2672))
	if base.F64_gt(af, float64(-1)) == 0 {
		goto aL
	}
	if base.F64_lt(af, float64(4.294967296e+09)) == 0 {
		goto aL
	}
	F = base.I32_trunc_sat_f64_u(af)
cD:
	if 2147483646 < uint32(F) {
		goto aM
	}
	if base.F64_ne(af, base.F64_convert_i32_u(F)) != 0 {
		goto aM
	}
	mV = *(*float64)(unsafe.Add(a, uint32(b)+2752))
	b1 = base.I32_trunc_sat_f64_u(mV)
	aR = c + b1
	fh = *(*int32)(unsafe.Add(a, uint32(aR)))
	if uint32(fh) <= uint32(F) {
		goto w
	}
	fi = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	if uint32(fi) <= uint32(F) {
		goto w
	}
	fj = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	S = *(*int64)(unsafe.Add(a, uint32(c+fj+F<<3)))
	if S == 0 {
		goto w
	}
	if 18444492273895866367 < uint64(S) {
		goto cE
	}
	be = 1
	bs = base.F64_reinterpret_i64(S)
aN:
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = be
	*(*float64)(unsafe.Add(a, uint32(b)+2720)) = bs
T:
	cN = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	if 1 < uint64(cN+-1) {
		goto cF
	}
	di = *(*float64)(unsafe.Add(a, uint32(b)+2720))
	dj = float64(0)
	if base.F64_gt(di, dj)|base.F64_lt(di, dj) != 1 {
		goto U
	}
cG:
	bt = float64(1)
cH:
	cO = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = cO
	*(*float64)(unsafe.Add(a, uint32(b)+2688)) = bt
	i = cO
	k = bt
	l = h
	goto b
ct:
	bZ = base.I32_wrap_i64(Y)
	aQ = base.I32_wrap_i64(X)
	if aQ&-129 != 67 {
		goto cI
	}
	if bZ&-129 == 67 {
		goto cJ
	}
cI:
	if aQ != bZ {
		goto j
	}
	if aQ != 4 {
		goto cK
	}
	kc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = kc
	kd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = kd
	ke = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = kf
	ff = Fn10146(m, b+176, b+160)
	a = m.M
	if ff != 0 {
		goto j
	}
	i = t
	k = q
	l = h
	goto b
cJ:
	kg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = kg
	kh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = kh
	ki = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = kj
	fg = Fn10130(m, b+144, b+128)
	a = m.M
	if fg != 0 {
		i = t
		k = q
		l = h
		goto b
	}
	goto j
cK:
	if base.I32_trunc_sat_f64_u(ad) != base.I32_trunc_sat_f64_u(ae) {
		goto j
	}
	i = t
	k = q
	l = h
	goto b
S:
	kz = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = kz
	kA = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = kA
	kB = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = kB
	kC = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = kC
	Fn9878(m, b+4880, b+80, b+64)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	kD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = kD
	kE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = kE
	goto T
cC:
	if C&-129 != 67 {
		goto S
	}
	if at != 1 {
		goto S
	}
	kt = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = kt
	ku = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ku
	kv = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = kv
	kw = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = kw
	Fn9060(m, b+4880, b+112, b+96)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	kx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = kx
	ky = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = ky
	goto T
aL:
	if base.F64_gt(af, float64(0)) != 0 {
		goto cL
	}
	b0 = 0
cM:
	F = b0
	goto cD
cL:
	b0 = -1
	goto cM
aM:
	kn = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ko
	kp = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = kp
	kq = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = kq
	Fn9878(m, b+4880, b+48, b+32)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	kr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = kr
	ks = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = ks
	goto T
w:
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = base.F64_convert_i32_u(b1)
	cM = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cM
	kl = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = kl
	Fn9424(m, b+4880, b+16, F)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	km = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	mX = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	be = km
	bs = mX
	goto aN
cE:
	if S&4398046511104 == 0 {
		goto cN
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(S)), float64(2.251799813685248e+15))
	kk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	mW = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	bd = kk
	dh = mW
cO:
	if base.I32_wrap_i64(bd) != 0 {
		be = bd
		bs = dh
		goto aN
	}
	goto w
cN:
	bd = int64(uint64(S)>>43) & 255
	dh = base.F64_convert_i32_u(base.I32_wrap_i64(S))
	goto cO
U:
	bt = float64(-1)
	goto cH
cF:
	if cN == 0 {
		goto U
	}
	kF = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = kF
	kG = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b))) = kG
	fo = Fn10003(m, b)
	a = m.M
	if fo != 0 {
		goto cG
	}
	goto U
ab:
	kI = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = kI
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = kJ
	kK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = kK
	kL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = kL
	fp = Fn10149(m, b+976, b+960)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	b2 = base.B2i32(fp == -1)
	goto bd
be:
	dk = float64(-1)
	goto bf
a5:
	kN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = kN
	kO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = kO
	Fn9872(m, b+4880, b+2144)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = cQ
	kP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = kP
	m0 = *(*float64)(unsafe.Add(a, uint32(b)+2720))
	au = cQ
	aD = m0
	goto a6
a7:
	kQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = kQ
	kR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = kR
	Fn9872(m, b+4880, b+2128)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	kS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	m2 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	aE = m2
	av = kS
	goto a8
e:
	if bf != 72 {
		goto cP
	}
	fJ = *(*int32)(unsafe.Add(a, _consts[4]))
	m4 = *(*float64)(unsafe.Add(a, uint32(l2)))
	fK = *(*int32)(unsafe.Add(a, uint32(fJ+base.I32_trunc_sat_f64_u(m4))))
	bh = 1
	bv = base.F64_convert_i32_u(fK)
cQ:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = bh
	if bh != 1 {
		goto aO
	}
	ll = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	if ll != 1 {
		goto aO
	}
	m6 = *(*float64)(unsafe.Add(a, uint32(b)+2736))
	if base.F64_gt(bv, m6) == 0 {
		goto aP
	}
	ah = l2
aQ:
	cU = *(*int64)(unsafe.Add(a, uint32(ah)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = cU
	lq = *(*int64)(unsafe.Add(a, uint32(ah)))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = lq
	if base.I32_wrap_i64(cU) != 195 {
		goto x
	}
	lr = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	if lr != 1 {
		goto x
	}
	bw = *(*float64)(unsafe.Add(a, uint32(b)+2736))
	if base.F64_ge(bw, float64(0)) == 0 {
		goto x
	}
	fO = 0
	fP = *(*int32)(unsafe.Add(a, _consts[4]))
	m7 = *(*float64)(unsafe.Add(a, uint32(b)+2704))
	b4 = fP + base.I32_trunc_sat_f64_u(m7)
	fQ = *(*int32)(unsafe.Add(a, uint32(b4)))
	if base.F64_lt(bw, base.F64_convert_i32_s(fQ)) == fO {
		goto x
	}
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(b4+base.I32_trunc_sat_f64_u(bw))+4)))
	bi = 1
	dn = base.F64_convert_i32_u(fR)
cR:
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = 4648418502888128512
	cV = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = cV
	if bi != cV {
		goto cS
	}
	m9 = *(*float64)(unsafe.Add(a, uint32(b)+2624))
	if base.F64_ge(m9, float64(592)) == 0 {
		goto aR
	}
y:
	cY = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cY
	*(*int64)(unsafe.Add(a, uint32(l0))) = cY
	goto c
a9:
	b3 = base.I32_wrap_i64(av)
	aS = base.I32_wrap_i64(au)
	if aS&-129 != 67 {
		goto cT
	}
	if b3&-129 == 67 {
		goto cU
	}
cT:
	if aS != b3 {
		goto e
	}
	if aS != 4 {
		goto cV
	}
	kT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = kT
	kU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = kU
	kV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = kV
	kW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = kW
	fx = Fn10146(m, b+2112, b+2096)
	a = m.M
	if fx != 0 {
		goto e
	}
	goto A
cV:
	if base.I32_trunc_sat_f64_u(aD) != base.I32_trunc_sat_f64_u(aE) {
		goto e
	}
	goto A
cU:
	kX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = kX
	kY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = kY
	kZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = kZ
	k0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = k0
	fy = Fn10130(m, b+2080, b+2064)
	a = m.M
	if fy != 0 {
		goto A
	}
	goto e
aa:
	if r != 1 {
		goto cW
	}
	if base.F64_ne(u, float64(0)) != 0 {
		goto V
	}
aS:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
V:
	k9 = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = k9
	la = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = la
	fC = Fn10129(m, b+2000, 1197528, 4)
	a = m.M
	if fC != 0 {
		goto cX
	}
	lb = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = lb
	lc = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = lc
	fD = Fn10129(m, b+1984, 1110368, 7)
	a = m.M
	if fD == 0 {
		goto aS
	}
cX:
	ld = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = ld
	le = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = le
	Fn10157(m, b+4880, b+1968, 1141864, 6350720)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	cS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = cS
	fF = Fn10129(m, b+1952, 1141880, 5)
	a = m.M
	if fF == 0 {
		bg = r
		bu = u
		goto aT
	}
	lf = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = lf
	lg = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = lg
	Fn9067(m, b+4880, b+1936)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	dm = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	fH = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	if fH != 4 {
		goto cY
	}
	Fn9010(m, b+4880, 1, float64(0), dm)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	lh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	m3 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	bg = lh
	bu = m3
aT:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bg
	*(*float64)(unsafe.Add(a, uint32(l0))) = bu
	goto c
cW:
	if base.I32_wrap_i64(r) != 1 {
		goto V
	}
	if base.I32_trunc_sat_f64_u(u) == 0 {
		goto aS
	}
	goto V
cY:
	bg = 1
	bu = base.F64_neg(dm)
	goto aT
cP:
	li = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = li
	lj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = lj
	Fn9872(m, b+4880, b+1920)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	lk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	m5 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	bh = lk
	bv = m5
	goto cQ
aP:
	ah = l3
	goto aQ
aO:
	lm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = lm
	ln = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = ln
	lo = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = lo
	lp = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = lp
	fM = Fn10149(m, b+1904, b+1888)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	if fM == 1 {
		ah = l2
		goto aQ
	}
	goto aP
x:
	ls = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = ls
	lt = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = lt
	lu = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = lu
	lv = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = lv
	Fn9869(m, b+4880, b+1872, b+1856)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	lw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	m8 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	bi = lw
	dn = m8
	goto cR
d:
	if bf != 72 {
		goto cZ
	}
	f2 = *(*int32)(unsafe.Add(a, _consts[4]))
	nd = *(*float64)(unsafe.Add(a, uint32(l2)))
	f3 = *(*int32)(unsafe.Add(a, uint32(f2+base.I32_trunc_sat_f64_u(nd))))
	cZ = 1
	dp = base.F64_convert_i32_u(f3)
c0:
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = cZ
	*(*float64)(unsafe.Add(a, uint32(b)+2704)) = dp
	if cR != 72 {
		goto c1
	}
	f5 = *(*int32)(unsafe.Add(a, _consts[4]))
	nf = *(*float64)(unsafe.Add(a, uint32(l3)))
	f6 = *(*int32)(unsafe.Add(a, uint32(f5+base.I32_trunc_sat_f64_u(nf))))
	bk = 1
	by = base.F64_convert_i32_u(f6)
c2:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = bk
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = by
	l4 = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	if l4 != 1 {
		goto aU
	}
	if bk != 1 {
		goto aU
	}
	nh = *(*float64)(unsafe.Add(a, uint32(b)+2704))
	b5 = base.F64_lt(nh, by)
c3:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	if b5 != 0 {
		goto c4
	}
	dq = float64(1)
c5:
	*(*float64)(unsafe.Add(a, uint32(l0))) = dq
	goto c
aR:
	lB = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = lB
	lC = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = lC
	lD = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = lD
	lE = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = lE
	Fn9878(m, b+4880, b+1808, b+1792)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	lF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	if lF != 1 {
		goto c6
	}
	na = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	if base.F64_eq(na, float64(-1)) != 0 {
		goto y
	}
c6:
	lG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = lG
	lH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = lH
	Fn10157(m, b+4880, b+1776, 1141936, 6350576)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	bx = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	bj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = bj
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = bx
	if 1 < uint64(bj+-1) {
		goto c7
	}
	do = float64(0)
	if base.F64_gt(bx, do)|base.F64_lt(bx, do) == 1 {
		goto aV
	}
	goto d
cS:
	lx = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = lx
	ly = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = ly
	lz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = lz
	lA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = lA
	fT = Fn10149(m, b+1840, b+1824)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	if uint32(fT) < 2 {
		goto y
	}
	goto aR
aV:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = 4631952216750555136
	cW = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = cW
	lK = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	if lK != cW {
		goto c8
	}
	nb = *(*float64)(unsafe.Add(a, uint32(b)+2624))
	if base.F64_ge(nb, float64(48)) == 0 {
		goto d
	}
c9:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = 4633218854145753088
	cX = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = cX
	lP = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	if lP != cX {
		goto da
	}
	nc = *(*float64)(unsafe.Add(a, uint32(b)+2624))
	if base.F64_le(nc, float64(57)) == 0 {
		goto d
	}
	goto y
c7:
	if bj == 0 {
		goto d
	}
	lI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = lI
	lJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = lJ
	fX = Fn10003(m, b+1760)
	a = m.M
	if fX == 0 {
		goto d
	}
	goto aV
c8:
	lL = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = lL
	lM = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = lM
	lN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = lN
	lO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = lO
	fY = Fn10149(m, b+1744, b+1728)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	if 1 < uint32(fY) {
		goto d
	}
	goto c9
da:
	lQ = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = lQ
	lR = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = lR
	lS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = lS
	lT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = lT
	f0 = Fn10149(m, b+1712, b+1696)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	if 0 < f0 {
		goto d
	}
	goto y
cZ:
	lU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = lU
	lV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = lV
	Fn9872(m, b+4880, b+1680)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	lW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	ne = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	cZ = lW
	dp = ne
	goto c0
c1:
	lX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = lX
	lY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = lY
	Fn9872(m, b+4880, b+1664)
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	lZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	ng = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	bk = lZ
	by = ng
	goto c2
aU:
	l5 = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = l5
	l6 = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = l6
	l7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = l7
	l8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = l8
	f8 = Fn10149(m, b+1648, b+1632)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	b5 = base.B2i32(f8 == -1)
	goto c3
c4:
	dq = float64(-1)
	goto c5
}
func Fn10183(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var b, d, c int32
	var e int64
	var f float64
	b = *(*int32)(unsafe.Add(a, _consts[4]))
	d = *(*int32)(unsafe.Add(a, uint32(b+base.I32_wrap_i64(l1))+4))
	c = b + d
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	f = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(l0))) = f
	return
}
