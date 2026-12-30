package p20

import (
	base "github.com/rin2yh/go-react-wasm2go/wasm2go-spa/go/engine/base"
	_ "github.com/rin2yh/go-react-wasm2go/wasm2go-spa/go/engine/p19"
	"unsafe"
)

func Fn16(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn61(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var O, ca, cb, P, Q, R, S, cc, cd, T, U, ce, cf, V, W, X int64
	var cg, ch, ci, Y, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu int64
	var cv, cw, cx, w, cy, cz, cA, cB, Z, aa, cC, cD, cE, cF, cG, ab int64
	var cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW int64
	var f, g, ac, ad, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, r, c7 int64
	var c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn int64
	var h, i, ae, af, do, dp, dq, dr, ds, dt, du, dv, dw, dx, s, dy int64
	var dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO int64
	var t, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, ag int64
	var ah, d3, d4, ai, d5, d6, d7, aj, d8, d9, ea, eb, ec, ed, ee, ef int64
	var eg, ak, eh, ei, ej, ek, el, em, en, eo, ep, al, eq, er, es, am int64
	var et, eu, ev, ew, ex, ey, ez, eA, eB, an, ao, eC, eD, eE, eF, eG int64
	var eH, ap, eI, aq, eJ, eK, ar, eL, eM, eN, x, eO, eP, eQ, eR, eS int64
	var eT, eU, as, y, eV, at, eW, eX, eY, au, av, eZ, e0, e1, e2, e3 int64
	var e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, u, aw, ff, fg, ax int64
	var fh, fi, ay, az, aA, fj, fk, aB, aC, aD, aE, fl, fm, aF, aG, aH int64
	var fn, fo, aI, fp, fq, aJ, aK, aL, aM, fr, fs, ft, fu, aN, fv, fw int64
	var z, aO, fx, fy, fz, fA, fB, fC, fD, fE, aP, aQ, aR, aS, fF, fG int64
	var fH, fI, fJ, fK, fL, fM, fN, fO, aT, aU, fP, fQ, fR, fS, fT, fU int64
	var fV, fW, fX, fY, fZ, f0, aV, aW, aX, aY, f1, f2, f3, f4, f5, f6 int64
	var f7, f8, aZ, a0, a1, a2, f9, ga, gb, gc, gd, ge, gf, gg, a3, gh int64
	var gi, a4, a5, a6, gj, gk, gl, gm, a7, gn, gp, a8, d, a9, v, gq int64
	var gr, gs, gt, gu, gv, gw, gx, ba, bb, bc, gy, gz, bd, be, bf, bg int64
	var gA, gB, gC, gD, gE, gF, bh, bi, bj, bk, gG, gH, gI, gJ, gK, gL int64
	var bl, bm, gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX, bn, bo int64
	var gY, b, gZ, g0, g1, g2, bp, c, g3, bq, g4, g5, g6, br, bs, bt int32
	var g7, g8, bu, bv, bw, bx, g9, by, bz, bA, ha, hb, bB, bC, bD, hc int32
	var hd, bE, bF, bG, A, he, hf, hg, hh, hi, hj, hk, hl, hm, hn, ho int32
	var hp, hq, hr, hs, B, ht, hu, hv, hw, hx, hy, hz, hA, bH, bI, bJ int32
	var hB, hC, hD, hE, bK, hF, hG, hH, hI, hJ, hK, hL, hM, bL, bM, hN int32
	var hO, bN, hP, hQ, bO, hR, hS, hT, hU, hV, hW, hX, hY, hZ, C, q int32
	var e, h0, h1, h2, bP, h3, h4, h5, h6, h7, h8, h9, bQ, ia, ib, ic int32
	var id, ie, ig, ih, ii, ij, ik, il, im, in, io, ip, iq, ir, is, it int32
	var iu, bR, iv, iw, ix, iy, iz, bS, iA, iB, iC, iD, iE, iF, iG, iH int32
	var iI, iJ, iK, iL int32
	var D, iM, j, bT, E, bU, k, bV, F, bW, l, bX, G, bY, n, bZ float64
	var H, b0, o, b1, I, b2, iN, iO, iP, iQ, iR, iS, iT, J, K, iU float64
	var L, iV, p, b3, N, b4, iW, iX, iY, b5, iZ, i0, b6, b7, b8, i1 float64
	var i2, b9, i3, i4, i5, i6, i7, i8 float64
	O = 0
	gY = m.G0
	b = gY - 2944
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = O
	ca = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = cb
	Fn2612(m, b+2816, b+2352, 87904, 1416752)
	a = m.M
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = P
	Fn2612(m, b+2928, b+2336, 109632, 1416824)
	a = m.M
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = R
	cc = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = cd
	Fn2612(m, b+2928, b+2320, 109432, 1416896)
	a = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = T
	ce = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = cf
	Fn2612(m, b+2928, b+2304, 69488, 1416968)
	a = m.M
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = 37
	D = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = D
	bp = *(*int32)(unsafe.Add(a, _consts[0]))
	c = bp + l1
	X = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2672)))
	iM = *(*float64)(unsafe.Add(a, uint32(c)+2664))
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = iM
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = X
	cg = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = cg
	Fn2612(m, b+2736, b+2288, 69792, 1417040)
	a = m.M
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = ci
	Y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bq = base.I32_wrap_i64(Y)
	if bq != 9 {
		goto v
	}
	cj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = ck
	Fn1099(m, b+2928, b+2256)
	a = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = cm
w:
	cr = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	if cr == 1 {
		br = b + 2816
		goto x
	}
	cs = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = ct
	Fn1001(m, b+2928, b+2240)
	a = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	br = b + 2928
x:
	j = *(*float64)(unsafe.Add(a, uint32(br)))
	if base.F64_lt(base.F64_abs(j), float64(9.223372036854776e+18)) == 0 {
		goto y
	}
	bt = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(j))
z:
	if bt&128 == 0 {
		goto A
	}
	cu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = cx
	Fn56(m, b+2928, l1, b+2224, b+2208)
	a = m.M
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
B:
	m.G0 = b + 2944
	return
a:
	return
v:
	cn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = co
	Fn2612(m, b+2928, b+2272, 32800, 1417112)
	a = m.M
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = cq
	goto w
y:
	if 9218868437227405311 < base.I64_reinterpret_f64(j)&9223372036854775807 {
		bs = 0
		goto C
	}
	bT = float64(4.294967296e+09)
	E = base.F64_copysign(base.F64_sub(j, base.F64_mul(base.F64_trunc(base.F64_mul(j, float64(2.3283064365386963e-10))), bT)), j)
	if base.F64_lt(E, float64(0)) != 0 {
		goto D
	}
	bU = E
E:
	bs = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bU))
C:
	bt = bs
	goto z
D:
	bU = base.F64_add(E, bT)
	goto E
F:
	Fn2501(m, 42, 67560)
	a = m.M
	iL = m.ExcPending
	if iL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	Fn2501(m, 42, 67560)
	a = m.M
	iK = m.ExcPending
	if iK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	w = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	if w == 1 {
		bu = b + 2768
		goto H
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = cz
	Fn1001(m, b+2928, b+2192)
	a = m.M
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	bu = b + 2928
H:
	k = *(*float64)(unsafe.Add(a, uint32(bu)))
	if base.F64_lt(base.F64_abs(k), float64(9.223372036854776e+18)) == 0 {
		goto I
	}
	bw = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(k))
J:
	bx = bw & 2
	if bx == 0 {
		goto K
	}
	if w == 1 {
		by = b + 2768
		goto L
	}
	cA = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = cB
	Fn1001(m, b+2928, b+2176)
	a = m.M
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	by = b + 2928
L:
	l = *(*float64)(unsafe.Add(a, uint32(by)))
	if base.F64_lt(base.F64_abs(l), float64(9.223372036854776e+18)) == 0 {
		goto M
	}
	bA = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l))
N:
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = base.F64_convert_i32_u(bA&1 | 2)
	if bq == 0 {
		goto O
	}
	Z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = Z
	aa = 4674740811257085952
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = aa
	cC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = Z
	Fn1139(m, b+2720, b+2160, b+2144, -1554927784)
	a = m.M
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	if cE == 1 {
		bB = b + 2720
		goto P
	}
	cF = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = cG
	Fn1001(m, b+2928, b+2128)
	a = m.M
	hb = m.ExcPending
	if hb != 0 {
		goto a
	}
	bB = b + 2928
P:
	n = *(*float64)(unsafe.Add(a, uint32(bB)))
	if base.F64_lt(base.F64_abs(n), float64(9.223372036854776e+18)) == 0 {
		goto Q
	}
	bD = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(n))
R:
	ab = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = ab
	*(*float64)(unsafe.Add(a, uint32(b)+2688)) = base.F64_convert_i32_s(bD | 128)
	cH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = ab
	Fn1531(m, b+2752, b+2112, 32800, b+2096, 1417184, 1)
	a = m.M
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	A = b + 2752
S:
	cM = *(*int64)(unsafe.Add(a, uint32(A)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = cR
	Fn56(m, b+2928, l1, b+2064, b+2048)
	a = m.M
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	cS = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = cT
	hf = Fn2593(m, b+2032, 110376, 9)
	a = m.M
	if hf == 0 {
		goto j
	}
	hg = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if hg != 7 {
		goto T
	}
	iN = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(iN) == 0 {
		goto j
	}
T:
	cU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = cV
	Fn459(m, b+2928, b+2016)
	a = m.M
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
	cW = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	iO = *(*float64)(unsafe.Add(a, uint32(l2)))
	hi = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = f
	if hi != 7 {
		goto k
	}
	if base.I32_trunc_sat_f64_u(iO) != 0 {
		goto k
	}
	iP = *(*float64)(unsafe.Add(a, uint32(c)+3400))
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = iP
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = g
	ac = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = ac
	ad = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3408)))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = g
	cX = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	cZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = cY
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = c3
	Fn2440(m, b+2928, b+1888, b+1872, b+1856, b+1840, b+1824, b+1808)
	a = m.M
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
U:
	if cW == 0 {
		goto V
	}
	dh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = dk
	Fn1531(m, b+2848, b+1792, 87840, b+1776, 1404224, 1)
	a = m.M
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	dl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = dm
	Fn459(m, b+2928, b+1760)
	a = m.M
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
W:
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = D
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2048)))
	J = *(*float64)(unsafe.Add(a, uint32(c)+2040))
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = base.I64_extend_i32_u(B) & 255
	if 1 < uint32((B+-1)&255) {
		goto X
	}
	K = float64(0)
	if base.F64_gt(J, K)|base.F64_lt(J, K) == 1 {
		goto l
	}
	t = 1
	L = K
m:
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = t
	dP = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = dP
	if bx != 0 {
		goto b
	}
	hx = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	switch hx + -7 {
	case 0:
		goto Y
	default:
	case 2:
		goto Z
	}
aa:
	dU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = dV
	Fn2612(m, b+2928, b+1472, 32800, 1417688)
	a = m.M
	hz = m.ExcPending
	if hz != 0 {
		goto a
	}
	dW = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = dX
ab:
	dY = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	if dY == 1 {
		bH = b + 2816
		goto ac
	}
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = d0
	Fn1001(m, b+2928, b+1456)
	a = m.M
	hA = m.ExcPending
	if hA != 0 {
		goto a
	}
	bH = b + 2928
ac:
	p = *(*float64)(unsafe.Add(a, uint32(bH)))
	if base.F64_lt(base.F64_abs(p), float64(9.223372036854776e+18)) == 0 {
		goto ad
	}
	bJ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(p))
ae:
	if bJ&128 == 0 {
		goto b
	}
	d1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = d2
	Fn2612(m, b+2928, b+1440, 87840, 1417760)
	a = m.M
	hB = m.ExcPending
	if hB != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = ah
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = ag
	*(*int64)(unsafe.Add(a, uint32(l2))) = ah
af:
	hC = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if hC != 7 {
		goto ag
	}
	iW = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(iW) == 0 {
		goto b
	}
ag:
	d3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = d4
	Fn2612(m, b+2928, b+1424, 87784, 1417832)
	a = m.M
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = ai
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = d5
	if ai != 1 {
		goto n
	}
	iX = *(*float64)(unsafe.Add(a, uint32(b)+2816))
	if base.F64_ne(iX, float64(13)) != 0 {
		goto n
	}
	d6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = d7
	Fn2612(m, b+2928, b+1408, 87936, 1417904)
	a = m.M
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = aj
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = d8
	if base.I32_wrap_i64(aj) == 7 {
		goto ah
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = 4607182418800017408
ai:
	d9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = ee
	Fn458(m, b+2928, l1, b+1392, b+1376, b+1360)
	a = m.M
	hF = m.ExcPending
	if hF != 0 {
		goto a
	}
g:
	b6 = *(*float64)(unsafe.Add(a, uint32(l2)))
	an = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	b7 = *(*float64)(unsafe.Add(a, uint32(l3)))
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ao != 1 {
		goto aj
	}
	if an != 1 {
		goto d
	}
	if base.F64_ne(b6, b7) != 0 {
		goto d
	}
b:
	u = Y & 4294967295
	q = *(*int32)(unsafe.Add(a, uint32(b)+2808))
	if q|128 != 195 {
		goto c
	}
	i3 = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	e = bp + base.I32_trunc_sat_f64_u(i3)
	h0 = *(*int32)(unsafe.Add(a, uint32(e)))
	switch h0 + -8 {
	case 0:
		goto ak
	case 1:
		goto al
	default:
	case 3:
		goto am
	case 17:
		goto an
	}
c:
	gw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = gx
	Fn2612(m, b+2928, b+224, 87840, 1420856)
	a = m.M
	iC = m.ExcPending
	if iC != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ba
	Fn60(m, l4, l1, b+208)
	a = m.M
	iD = m.ExcPending
	if iD != 0 {
		goto a
	}
	bc = int64(*(*uint32)(unsafe.Add(a, uint32(l4)+8)))
	if bc != 7 {
		goto o
	}
	i8 = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(i8) != 0 {
		goto o
	}
	gy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = gz
	Fn2612(m, b+2928, b+144, 87840, 1420928)
	a = m.M
	iE = m.ExcPending
	if iE != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = bd
	if u == 0 {
		goto G
	}
	bf = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = bf
	bg = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = bg
	gA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	gB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gB
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = gA
	Fn1531(m, b+2928, b+128, 87840, b+112, 1421000, 1)
	a = m.M
	iF = m.ExcPending
	if iF != 0 {
		goto a
	}
	gC = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = gD
ao:
	gK = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = gL
	bl = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = bl
	bm = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = bm
	gM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	gN = *(*int64)(unsafe.Add(a, uint32(l3)))
	gO = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gP
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gN
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gM
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bm
	gQ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gV
	Fn274(m, b+2928, b+96, b+80, b+64, b+48, b+32, b+16)
	a = m.M
	iI = m.ExcPending
	if iI != 0 {
		goto a
	}
f:
	gW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gX
	Fn2612(m, b+2928, b, 87840, 1421216)
	a = m.M
	iJ = m.ExcPending
	if iJ != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = bo
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bn
	*(*int64)(unsafe.Add(a, uint32(l0))) = bo
	goto B
I:
	if 9218868437227405311 < base.I64_reinterpret_f64(k)&9223372036854775807 {
		bv = 0
		goto ap
	}
	bV = float64(4.294967296e+09)
	F = base.F64_copysign(base.F64_sub(k, base.F64_mul(base.F64_trunc(base.F64_mul(k, float64(2.3283064365386963e-10))), bV)), k)
	if base.F64_lt(F, float64(0)) != 0 {
		goto aq
	}
	bW = F
ar:
	bv = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bW))
ap:
	bw = bv
	goto J
aq:
	bW = base.F64_add(F, bV)
	goto ar
p:
	t = 1
	L = float64(0)
	goto m
as:
	Fn2501(m, 42, 67560)
	a = m.M
	hw = m.ExcPending
	if hw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	Fn2501(m, 42, 67560)
	a = m.M
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	Fn2501(m, 42, 67560)
	a = m.M
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	if w == 1 {
		bE = b + 2768
		goto at
	}
	cK = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = cL
	Fn1001(m, b+2928, b+2080)
	a = m.M
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	bE = b + 2928
at:
	o = *(*float64)(unsafe.Add(a, uint32(bE)))
	if base.F64_lt(base.F64_abs(o), float64(9.223372036854776e+18)) == 0 {
		goto au
	}
	bG = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(o))
av:
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = base.F64_convert_i32_u(bG & 1)
	A = b + 2768
	goto S
M:
	if 9218868437227405311 < base.I64_reinterpret_f64(l)&9223372036854775807 {
		bz = 0
		goto aw
	}
	bX = float64(4.294967296e+09)
	G = base.F64_copysign(base.F64_sub(l, base.F64_mul(base.F64_trunc(base.F64_mul(l, float64(2.3283064365386963e-10))), bX)), l)
	if base.F64_lt(G, float64(0)) != 0 {
		goto ax
	}
	bY = G
ay:
	bz = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bY))
aw:
	bA = bz
	goto N
ax:
	bY = base.F64_add(G, bX)
	goto ay
Q:
	if 9218868437227405311 < base.I64_reinterpret_f64(n)&9223372036854775807 {
		bC = 0
		goto az
	}
	bZ = float64(4.294967296e+09)
	H = base.F64_copysign(base.F64_sub(n, base.F64_mul(base.F64_trunc(base.F64_mul(n, float64(2.3283064365386963e-10))), bZ)), n)
	if base.F64_lt(H, float64(0)) != 0 {
		goto aA
	}
	b0 = H
aB:
	bC = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(b0))
az:
	bD = bC
	goto R
aA:
	b0 = base.F64_add(H, bZ)
	goto aB
au:
	if 9218868437227405311 < base.I64_reinterpret_f64(o)&9223372036854775807 {
		bF = 0
		goto aC
	}
	b1 = float64(4.294967296e+09)
	I = base.F64_copysign(base.F64_sub(o, base.F64_mul(base.F64_trunc(base.F64_mul(o, float64(2.3283064365386963e-10))), b1)), o)
	if base.F64_lt(I, float64(0)) != 0 {
		goto aD
	}
	b2 = I
aE:
	bF = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(b2))
aC:
	bG = bF
	goto av
aD:
	b2 = base.F64_add(I, b1)
	goto aE
j:
	dn = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	iR = *(*float64)(unsafe.Add(a, uint32(l2)))
	ho = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = h
	if ho != 7 {
		goto q
	}
	if base.I32_trunc_sat_f64_u(iR) != 0 {
		goto q
	}
	iS = *(*float64)(unsafe.Add(a, uint32(c)+3400))
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = iS
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = i
	ae = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = ae
	af = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3408)))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = i
	do = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	dq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = dp
	dr = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = du
	Fn2440(m, b+2928, b+1632, b+1616, b+1600, b+1584, b+1568, b+1552)
	a = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
aF:
	if dn == 0 {
		goto as
	}
	dI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = dL
	Fn1531(m, b+2848, b+1536, 87840, b+1520, 1404224, 1)
	a = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	goto W
k:
	c4 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3424)))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = c4
	iQ = *(*float64)(unsafe.Add(a, uint32(c)+3416))
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = iQ
	c5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = c6
	Fn2612(m, b+2896, b+2000, 87840, 1404152)
	a = m.M
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = r
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	da = *(*int64)(unsafe.Add(a, uint32(l3)))
	db = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = c9
	dd = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = de
	df = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = dg
	Fn2440(m, b+2928, b+1984, b+1968, b+1952, b+1936, b+1920, b+1904)
	a = m.M
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	goto U
q:
	dv = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3424)))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = dv
	iT = *(*float64)(unsafe.Add(a, uint32(c)+3416))
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = iT
	dw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = dx
	Fn2612(m, b+2896, b+1744, 87840, 1404152)
	a = m.M
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = s
	dy = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	dB = *(*int64)(unsafe.Add(a, uint32(l3)))
	dC = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = dA
	dE = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = dH
	Fn2440(m, b+2928, b+1728, b+1712, b+1696, b+1680, b+1664, b+1648)
	a = m.M
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	goto aF
l:
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2736)) = D
	dO = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1840)))
	iU = *(*float64)(unsafe.Add(a, uint32(c)+1832))
	t = dO
	L = iU
	goto m
X:
	if B&255 == 0 {
		goto p
	}
	dM = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = dN
	ht = Fn2487(m, b+1504)
	a = m.M
	if ht == 0 {
		goto p
	}
	goto l
Y:
	iV = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(iV) == 0 {
		goto b
	}
	goto aa
Z:
	dQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = dR
	Fn1099(m, b+2928, b+1488)
	a = m.M
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
	dS = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = dT
	goto ab
ad:
	if 9218868437227405311 < base.I64_reinterpret_f64(p)&9223372036854775807 {
		bI = 0
		goto aG
	}
	b3 = float64(4.294967296e+09)
	N = base.F64_copysign(base.F64_sub(p, base.F64_mul(base.F64_trunc(base.F64_mul(p, float64(2.3283064365386963e-10))), b3)), p)
	if base.F64_lt(N, float64(0)) != 0 {
		goto aH
	}
	b4 = N
aI:
	bI = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(b4))
aG:
	bJ = bI
	goto ae
aH:
	b4 = base.F64_add(N, b3)
	goto aI
r:
	fd = *(*int64)(unsafe.Add(a, uint32(C)+8))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = fe
	goto af
n:
	ef = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = eg
	Fn2612(m, b+2928, b+1344, 87784, 1418264)
	a = m.M
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = ak
	eh = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = eh
	if ak != 1 {
		goto s
	}
	iZ = *(*float64)(unsafe.Add(a, uint32(b)+2752))
	if base.F64_ne(iZ, float64(19)) != 0 {
		goto s
	}
	ei = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = el
	em = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = em
	en = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = en
	Fn458(m, b+2928, l1, b+1328, b+1312, b+1296)
	a = m.M
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
	goto g
ah:
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = 2
	iY = *(*float64)(unsafe.Add(a, uint32(b)+2752))
	bK = base.I32_trunc_sat_f64_u(iY)
	if bK != 0 {
		goto aJ
	}
	b5 = float64(0)
aK:
	*(*float64)(unsafe.Add(a, uint32(b)+2736)) = b5
	if bK == 0 {
		goto g
	}
	goto ai
aJ:
	b5 = float64(1)
	goto aK
s:
	eo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = ep
	Fn2612(m, b+2928, b+1280, 87840, 1418336)
	a = m.M
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = al
	eq = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = eq
	if base.I32_wrap_i64(al) != 7 {
		goto aL
	}
	i0 = *(*float64)(unsafe.Add(a, uint32(b)+2736))
	if base.I32_trunc_sat_f64_u(i0) == 0 {
		goto g
	}
aL:
	er = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = er
	es = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = es
	Fn2612(m, b+2928, b+1264, 87840, 1418408)
	a = m.M
	hJ = m.ExcPending
	if hJ != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = am
	et = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = et
	if base.I32_wrap_i64(am) == 0 {
		goto aM
	}
	eu = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = ex
	Fn1531(m, b+2928, b+1248, 4488, b+1232, 1418480, 1)
	a = m.M
	hK = m.ExcPending
	if hK != 0 {
		goto a
	}
	ey = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ez
	Fn2612(m, b+2928, b+1216, 87840, 1418552)
	a = m.M
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
	eA = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = eB
	C = b + 2720
	goto r
aM:
	Fn2501(m, 42, 67560)
	a = m.M
	hM = m.ExcPending
	if hM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	eG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = eH
	Fn2612(m, b+2928, b+1168, 87808, 1418624)
	a = m.M
	hO = m.ExcPending
	if hO != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = ap
	eI = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = eI
	if base.I32_wrap_i64(ap) != 7 {
		goto h
	}
	b8 = *(*float64)(unsafe.Add(a, uint32(l3)))
	aq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bN = base.I32_wrap_i64(aq)
aN:
	i1 = *(*float64)(unsafe.Add(a, uint32(b)+2816))
	if base.I32_trunc_sat_f64_u(i1) != 0 {
		goto h
	}
	eJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = eK
	Fn2612(m, b+2928, b+1152, 4488, 1418696)
	a = m.M
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = ar
	eL = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = eL
	if base.I32_wrap_i64(ar) != 7 {
		goto aO
	}
	i2 = *(*float64)(unsafe.Add(a, uint32(b)+2752))
	if base.I32_trunc_sat_f64_u(i2) == 0 {
		goto b
	}
aO:
	eM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = eN
	Fn2612(m, b+2928, b+1136, 4488, 1418768)
	a = m.M
	hQ = m.ExcPending
	if hQ != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = x
	eO = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = eO
	b9 = *(*float64)(unsafe.Add(a, uint32(b)+2736))
	if x != 1 {
		goto aP
	}
	if aq != 1 {
		goto e
	}
	if base.F64_ne(b9, b8) != 0 {
		goto e
	}
	goto b
aj:
	bL = base.I32_wrap_i64(an)
	bM = base.I32_wrap_i64(ao)
	if bM&-129 != 67 {
		goto aQ
	}
	if bL&-129 == 67 {
		goto aR
	}
aQ:
	if bM != bL {
		goto d
	}
	if base.I32_trunc_sat_f64_u(b6) != base.I32_trunc_sat_f64_u(b7) {
		goto d
	}
	goto b
aR:
	eC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = eF
	hN = Fn2594(m, b+1200, b+1184)
	a = m.M
	if hN != 0 {
		goto b
	}
	goto d
h:
	eX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = eY
	Fn2612(m, b+2928, b+1056, 87808, 1418912)
	a = m.M
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = au
	eZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = e0
	Fn2612(m, b+2928, b+1040, 4488, 1418984)
	a = m.M
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = e2
	hW = *(*int32)(unsafe.Add(a, uint32(b)+2760))
	if hW == 0 {
		goto aS
	}
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = e6
	Fn1531(m, b+2928, b+1024, 4488, b+1008, 1419056, 1)
	a = m.M
	hX = m.ExcPending
	if hX != 0 {
		goto a
	}
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = fa
	Fn2612(m, b+2928, b+992, 87808, 1419128)
	a = m.M
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
	fb = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = fc
	C = b + 2816
	goto r
e:
	eT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = eU
	Fn2612(m, b+2928, b+1088, 4488, 1418840)
	a = m.M
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = as
	y = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = y
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = as
	*(*int64)(unsafe.Add(a, uint32(l2))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = y
	eV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = eV
	Fn2612(m, b+2928, b+1072, 87808, 1418624)
	a = m.M
	hT = m.ExcPending
	if hT != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = at
	eW = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = eW
	if base.I32_wrap_i64(at) == 7 {
		goto aN
	}
	goto h
aP:
	bO = base.I32_wrap_i64(x)
	if bO&-129 != 67 {
		goto aT
	}
	if bN&-129 == 67 {
		goto aU
	}
aT:
	if bO != bN {
		goto e
	}
	if base.I32_trunc_sat_f64_u(b9) != base.I32_trunc_sat_f64_u(b8) {
		goto e
	}
	goto b
aU:
	eP = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = eS
	hR = Fn2594(m, b+1120, b+1104)
	a = m.M
	if hR != 0 {
		goto b
	}
	goto e
aS:
	Fn2501(m, 42, 67560)
	a = m.M
	hZ = m.ExcPending
	if hZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	if q != 195 {
		goto aV
	}
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	bS = iy
aW:
	if bS != 116 {
		goto c
	}
	a7 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = a7
	gn = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = gp
	a8 = 4682324692709670912
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = a7
	iA = Fn2594(m, b+912, b+896)
	a = m.M
	if iA == 0 {
		goto c
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = d
	a9 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = d
	v = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = d
	gq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = gt
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = d
	gu = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = gv
	Fn274(m, b+2928, b+880, b+864, b+848, b+832, b+816, b+800)
	a = m.M
	iB = m.ExcPending
	if iB != 0 {
		goto a
	}
	goto f
am:
	if q != 195 {
		goto aX
	}
	it = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	bR = it
aY:
	if bR != 105 {
		goto c
	}
	a3 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = a3
	gh = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = gi
	a4 = 4682271366395723776
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = a3
	iv = Fn2594(m, b+976, b+960)
	a = m.M
	if iv == 0 {
		goto c
	}
	if u == 0 {
		goto aZ
	}
	a5 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = a5
	a6 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = a6
	gj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	gk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = gk
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = gj
	Fn1531(m, b+2928, b+944, 87936, b+928, 1420784, 1)
	a = m.M
	iw = m.ExcPending
	if iw != 0 {
		goto a
	}
	gl = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = gm
	goto f
a0:
	Fn2501(m, 42, 67560)
	a = m.M
	is = m.ExcPending
	if is != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	aZ = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = aZ
	a0 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = a0
	a1 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = a1
	a2 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = a2
	f9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ga
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aZ
	gb = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = gc
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = a2
	gd = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = gg
	Fn274(m, b+2928, b+320, b+304, b+288, b+272, b+256, b+240)
	a = m.M
	ir = m.ExcPending
	if ir != 0 {
		goto a
	}
	goto f
u:
	fZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = f0
	Fn2612(m, b+2928, b+432, 87808, 1419560)
	a = m.M
	io = m.ExcPending
	if io != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = aV
	if aA == 0 {
		goto a0
	}
	aX = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = aX
	aY = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = aY
	f1 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	f2 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = f2
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = f1
	Fn1531(m, b+2928, b+416, 87808, b+400, 1419632, 1)
	a = m.M
	ip = m.ExcPending
	if ip != 0 {
		goto a
	}
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = f6
	Fn459(m, b+2928, b+384)
	a = m.M
	iq = m.ExcPending
	if iq != 0 {
		goto a
	}
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = f8
	goto t
a1:
	Fn2501(m, 42, 67560)
	a = m.M
	in = m.ExcPending
	if in != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	Fn2501(m, 42, 67560)
	a = m.M
	im = m.ExcPending
	if im != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	Fn2501(m, 42, 67560)
	a = m.M
	il = m.ExcPending
	if il != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
an:
	if q != 195 {
		goto a4
	}
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	bQ = h8
a5:
	if bQ != 117 {
		goto c
	}
	aH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = aH
	fn = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = fo
	aI = 4682322493686415360
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aH
	ia = Fn2594(m, b+784, b+768)
	a = m.M
	if ia == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l4))) = 0
	fp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = fq
	Fn2612(m, b+2928, b+752, 87840, 1420352)
	a = m.M
	ib = m.ExcPending
	if ib != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = aJ
	if u == 0 {
		goto a2
	}
	aL = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = aL
	aM = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = aM
	fr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	fs = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = fs
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = fr
	Fn1531(m, b+2928, b+736, 87840, b+720, 1420424, 1)
	a = m.M
	ic = m.ExcPending
	if ic != 0 {
		goto a
	}
	ft = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = fu
a6:
	aN = int64(*(*uint32)(unsafe.Add(a, uint32(b)+2808)))
	if aN != 7 {
		goto a7
	}
	i5 = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	if base.I32_trunc_sat_f64_u(i5) == 0 {
		goto a8
	}
a7:
	fv = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = fw
	Fn2612(m, b+2928, b+704, 87824, 1420496)
	a = m.M
	id = m.ExcPending
	if id != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = z
	aO = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = aO
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(l2))) = aO
	if base.I32_wrap_i64(z) != 7 {
		goto a9
	}
	i6 = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(i6) == 0 {
		goto i
	}
a9:
	fx = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = fy
	Fn31(m, b+2528, l1, b+688)
	a = m.M
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	ig = *(*int32)(unsafe.Add(a, uint32(b)+2536))
	if ig != 7 {
		goto i
	}
	i7 = *(*float64)(unsafe.Add(a, uint32(b)+2528))
	if base.I32_trunc_sat_f64_u(i7) != 0 {
		goto i
	}
	fz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = fC
	Fn1531(m, b+2928, b+672, 87840, b+656, 1420568, 1)
	a = m.M
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
	fD = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = fE
a8:
	aP = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = aP
	aQ = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = aQ
	aR = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = aR
	aS = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = aS
	fF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = fG
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aP
	fH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	fI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = fI
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = fH
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = fM
	Fn274(m, b+2928, b+592, b+576, b+560, b+544, b+528, b+512)
	a = m.M
	ii = m.ExcPending
	if ii != 0 {
		goto a
	}
	goto f
al:
	if q != 195 {
		goto ba
	}
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	bP = h1
bb:
	if bP != 98 {
		goto c
	}
	aw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = aw
	ff = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = fg
	ax = 4682321394174787584
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aw
	h3 = Fn2594(m, b+496, b+480)
	a = m.M
	if h3 == 0 {
		goto c
	}
	fh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = fi
	Fn2612(m, b+2928, b+464, 87840, 1419344)
	a = m.M
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ay
	Fn60(m, l4, l1, b+448)
	a = m.M
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
	aA = int64(*(*uint32)(unsafe.Add(a, uint32(l4)+8)))
	if aA != 7 {
		goto u
	}
	i4 = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(i4) != 0 {
		goto u
	}
	fj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = fk
	Fn2612(m, b+2928, b+368, 87840, 1419416)
	a = m.M
	h6 = m.ExcPending
	if h6 != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = aB
	if u == 0 {
		goto a3
	}
	aD = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = aD
	aE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = aE
	fl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	fm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = fm
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = fl
	Fn1531(m, b+2928, b+352, 87840, b+336, 1419488, 1)
	a = m.M
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = aF
	goto t
ba:
	h2 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	bP = h2
	goto bb
a4:
	h9 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	bQ = h9
	goto a5
i:
	fN = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = fO
	Fn2612(m, b+2928, b+640, 87808, 1420640)
	a = m.M
	ij = m.ExcPending
	if ij != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = aU
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = aT
	*(*int64)(unsafe.Add(a, uint32(l2))) = aU
	if aN == 0 {
		goto a1
	}
	fP = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = fS
	Fn1531(m, b+2928, b+624, 87808, b+608, 1420712, 1)
	a = m.M
	ik = m.ExcPending
	if ik != 0 {
		goto a
	}
	fT = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(l4))) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = fY
	goto a6
aX:
	iu = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	bR = iu
	goto aY
aZ:
	Fn2501(m, 42, 67560)
	a = m.M
	ix = m.ExcPending
	if ix != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	iz = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	bS = iz
	goto aW
o:
	gE = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = gF
	Fn2612(m, b+2928, b+192, 87808, 1421072)
	a = m.M
	iG = m.ExcPending
	if iG != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = bh
	if bc == 0 {
		goto F
	}
	bj = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = bj
	bk = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = bk
	gG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	gH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = gH
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = gG
	Fn1531(m, b+2928, b+176, 87808, b+160, 1421144, 1)
	a = m.M
	iH = m.ExcPending
	if iH != 0 {
		goto a
	}
	gI = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = gJ
	goto ao
}
func Fn175(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var c, aR, dS, aS, dT, dU, dV, dW, aq, dX, dY, dZ, aT, aU, d0, d1 int64
	var d2, d3, aV, aW, d4, d5, ar, aX, aY, aZ, a0, d6, d7, a1, a2, d8 int64
	var d9, ea, eb, ec, ed, ee, ef, eg, eh, a3, a4, ei, ej, a5, a6, ek int64
	var el, em, en, as, eo, ep, at, a7, eq, er, es, et, eu, ev, ew, ex int64
	var ey, ez, eA, eB, eC, au, a8, eD, eE, eF, a9, ba, bb, bc, eG, eH int64
	var eI, eJ, eK, eL, eM, eN, eO, eP, eQ, bd, eR, eS, eT, be, bf, eU int64
	var eV, eW, eX, av, aw, eY, eZ, ax, e0, e1, e2, e3, e4, I, bg, e5 int64
	var e6, e7, e8, e9, fa, bh, bi, fb, fc, fd, fe, bj, bk, ff, fg, fh int64
	var bl, bm, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv int64
	var bn, fw, fx, fy, fz, ay, fA, fB, fC, fD, fE, fF, fG, fH, bo, fI int64
	var fJ, bp, bq, fK, fL, fM, fN, fO, fP, br, r, bs, bt, fQ, fR, fS int64
	var fT, fU, fV, fW, fX, fY, bu, bv, bw, bx, fZ, f0, az, f1, f2, f3 int64
	var f4, aA, by, f5, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf, bz, bA int64
	var gg, gh, bB, bC, gi, gj, l, bD, bE, bF, gk, bG, bH, g, gl, gm int64
	var bI, bJ, bK, bL, n, bM, bN, bO, gn, bP, bQ, h, gp, gq, bR, gr int64
	var gs, gt, J, bS, gu, gv, gw, gx, gy, gz, gA, gB, gC, gD, gE, gF int64
	var gG, gH, gI, gJ, gK, gL, gM, gN, gO, gP, bT, gQ, gR, gS, bU, bV int64
	var bW, gT, gU, gV, gW, gX, gY, gZ, g0, g1, g2, g3, g4, g5, g6, g7 int64
	var bX, g8, g9, bY, bZ, ha, hb, b0, hc, hd, he, hf, hg, hh, hi, b1 int64
	var b2, b3, b4, o, b5, b6, b7, hj, b8, b9, i, hk, hl, aB, ca, hm int64
	var hn, ho, cb, cc, cd, ce, p, cf, cg, ch, hp, j, hq, hr, hs, ht int64
	var hu, b, e, x, hv, hw, hx, hy, K, s, hz, hA, hB, ci, hC, hD int32
	var cj, hE, hF, ck, hG, hH, hI, hJ, hK, hL, hM, hN, hO, hP, hQ, hR int32
	var hS, cl, hT, cm, cn, aC, L, hU, hV, hW, hX, N, hY, hZ, O, co int32
	var cp, cq, t, h0, cr, h1, h2, h3, h4, cs, h5, ct, cu, aD, P, h6 int32
	var h7, h8, h9, Q, ia, ib, R, cv, cw, cx, u, ic, cy, id, ie, ig int32
	var y, ih, ii, ij, ik, il, im, in, io, ip, iq, ir, is, it, cz, iu int32
	var cA, cB, aE, S, iv, iw, ix, iy, T, iz, iA, U, cC, cD, cE, F int32
	var iB, iC, cF, iD, iE, iF, cG, iG, cH, cI, aF, V, iH, iI, iJ, iK int32
	var W, iL, iM, X, cJ, cK, cL, k, iN, iO, iP, cM, iQ, iR, iS, iT int32
	var iU, iV, iW, iX, iY, iZ, i0, i1, i2, i3, i4, i5, i6, aG, z, i7 int32
	var i8, d, cN, aH, i9, ja, jb, cO, cP, jc, jd, je, jf, jg, cQ, jh int32
	var cR, cS, aI, Y, ji, jj, jk, jl, Z, jm, jn, aa, cT, cU, cV, v int32
	var jo, cW, jp, jq, jr, js, jt, cX, cY, cZ, aJ, ab, ju, jv, jw, A int32
	var ac, c0, jx, jy, jz, jA, jB, jC, c1, c2, c3, aK, ad, jD, jE, jF int32
	var B, ae, c4, jG, jH, jI, jJ, jK, jL, jM, jN, jO, jP, jQ, jR, jS int32
	var c5, jT, c6, c7, aL, af, jU, jV, jW, jX, ag, jY, jZ, ah, c8, c9 int32
	var da, f, j0, j1, db, j2, j3, j4, j5, j6, j7, j8, G, C, j9, q int32
	var dc, dd, ka, ai, de, df, dg, aM, aj, kb, kc, kd, D, ak, dh, ke int32
	var kf, kg, kh, ki, di, kj, dj, dk, aN, al, kk, kl, km, kn, am, ko int32
	var kp, an, dl, dm, dn, w, kq, do, kr, ks, kt, E, dp, dq, dr, aO int32
	var ao, ku, kv, kw, H, ap, ds, kx, ky, kz, kA int32
	var kB, dt, du, dv, dw, kC, dx, dy, aP, dz, kD, kE, dA, dB, dC, dD float64
	var dE, kF, dF, dG, kG, dH, dI, dJ, dK, kH, dL, kI, kJ, dM, aQ, dN float64
	var kK, kL, dO, dP, kM, kN, kO, kP, kQ, kR, kS, kT, dQ, dR, kU, kV float64
	var kW, kX, kY float64
	c = 0
	hu = m.G0
	b = hu - 3488
	m.G0 = b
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
	*(*float64)(unsafe.Add(a, uint32(b)+3440)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = 37
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	x = e + l1
	aR = int64(*(*uint8)(unsafe.Add(a, uint32(x)+400)))
	kB = *(*float64)(unsafe.Add(a, uint32(x)+392))
	*(*float64)(unsafe.Add(a, uint32(b)+3424)) = kB
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = aR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = dS
	Fn2612(m, b+3408, b+2336, 69792, 1447496)
	a = m.M
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	if 1 < uint64(aS+-1) {
		goto H
	}
	dt = *(*float64)(unsafe.Add(a, uint32(b)+3408))
	du = float64(0)
	if base.F64_gt(dt, du)|base.F64_lt(dt, du) == 1 {
		goto t
	}
u:
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = 0
I:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = aq
	dX = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = dX
	if 1 < uint64(aq+-1) {
		goto J
	}
	dv = *(*float64)(unsafe.Add(a, uint32(b)+3392))
	dw = float64(0)
	if base.F64_gt(dv, dw)|base.F64_lt(dv, dw) == 1 {
		goto v
	}
w:
	dp = 72
	dq = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	dr = int32(*(*uint16)(unsafe.Add(a, uint32(dq<<1)+uint32(_consts[2]))))
	aO = dq * 12
	ao = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[3])))
	ku = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[4])))
	if uint32(ku) <= uint32(ao) {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[3]))) = ao + dr
	kv = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(kv+int32(uint32(ao)>>4)))) = uint8(dp)
	H = ao
L:
	ap = e + H
	*(*int64)(unsafe.Add(a, uint32(ap)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = H + 16
	ds = 0
	*(*int32)(unsafe.Add(a, uint32(ap))) = ds
	cd = 4646553731167420416
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = cd
	ce = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cd
	Fn2574(m, H, ds, b+144)
	a = m.M
	kx = m.ExcPending
	if kx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = 1
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = p
	cf = 4646553731167420416
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = p
	cg = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = cg
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = base.F64_convert_i32_u(H)
	ch = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ch
	hp = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = hp
	Fn776(m, b+3440, b+128, b+112, b+96, b+80)
	a = m.M
	ky = m.ExcPending
	if ky != 0 {
		goto a
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	hq = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = hr
	Fn984(m, b+3104, b+64, b+48, b+32, b+16)
	a = m.M
	kz = m.ExcPending
	if kz != 0 {
		goto a
	}
	hs = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b))) = ht
	Fn2499(m, b)
	a = m.M
	kA = m.ExcPending
	if kA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
t:
	dV = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = dW
	Fn166(m, b+3392, b+2304)
	a = m.M
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	goto I
H:
	if aS == 0 {
		goto u
	}
	dT = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = dU
	hw = Fn2487(m, b+2320)
	a = m.M
	if hw == 0 {
		goto u
	}
	goto t
v:
	K = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if K|128 != 195 {
		goto b
	}
	kC = *(*float64)(unsafe.Add(a, uint32(l2)))
	s = e + base.I32_trunc_sat_f64_u(kC)
	hz = *(*int32)(unsafe.Add(a, uint32(s)))
	switch hz + -4 {
	case 0:
		goto M
	case 1:
		goto N
	case 2:
		goto O
	default:
	}
b:
	cX = 72
	cY = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	cZ = int32(*(*uint16)(unsafe.Add(a, uint32(cY<<1)+uint32(_consts[2]))))
	aJ = cY * 12
	ab = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[3])))
	ju = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[4])))
	if uint32(ju) <= uint32(ab) {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[3]))) = ab + cZ
	jv = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(jv+int32(uint32(ab)>>4)))) = uint8(cX)
	A = ab
Q:
	ac = e + A
	*(*int64)(unsafe.Add(a, uint32(ac)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = A + 16
	c0 = 0
	*(*int32)(unsafe.Add(a, uint32(ac))) = c0
	bB = 4646518546795331584
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = bB
	bC = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bB
	Fn2574(m, A, c0, b+320)
	a = m.M
	jx = m.ExcPending
	if jx != 0 {
		goto a
	}
	gi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = gj
	Fn2575(m, A, 1, b+304)
	a = m.M
	jy = m.ExcPending
	if jy != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = 2
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = l
	bD = 4646518546795331584
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = bD
	bE = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = bE
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = base.F64_convert_i32_u(A)
	bF = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bF
	gk = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = gk
	Fn776(m, b+3472, b+288, b+272, b+256, b+240)
	a = m.M
	jz = m.ExcPending
	if jz != 0 {
		goto a
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = bH
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g
	Fn984(m, b+2400, b+224, b+208, b+192, b+176)
	a = m.M
	jA = m.ExcPending
	if jA != 0 {
		goto a
	}
	gl = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gm
	Fn2499(m, b+160)
	a = m.M
	jB = m.ExcPending
	if jB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	if aq == 0 {
		goto w
	}
	dY = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = dZ
	hy = Fn2487(m, b+2288)
	a = m.M
	if hy == 0 {
		goto w
	}
	goto v
e:
	m.G0 = b + 3488
	return
f:
	cb = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(E)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = cb
	goto e
c:
	di = b + 3392
	kj = 4
	dj = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	dk = int32(*(*uint16)(unsafe.Add(a, uint32(dj<<1)+uint32(_consts[2]))))
	aN = dj * 12
	al = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[3])))
	kk = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[4])))
	if uint32(kk) <= uint32(al) {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[3]))) = al + dk
	kl = *(*int32)(unsafe.Add(a, _consts[5]))
	km = 7
	*(*uint8)(unsafe.Add(a, uint32(kl+int32(uint32(al)>>4)))) = uint8(km)
	am = al
S:
	*(*int64)(unsafe.Add(a, uint32(di)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(di))) = base.F64_convert_i32_u(am)
	ko = 0
	kp = *(*int32)(unsafe.Add(a, _consts[0]))
	an = kp + am
	*(*uint16)(unsafe.Add(a, uint32(an)+2)) = uint16(kj)
	*(*uint16)(unsafe.Add(a, uint32(an))) = uint16(ko)
	*(*int64)(unsafe.Add(a, uint32(an)+4)) = 65536
	dl = am + 16
	dm = 2147483647
	if uint32(dl) < uint32(dm) {
		goto T
	}
	dn = dm
U:
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = dn
	kY = *(*float64)(unsafe.Add(a, uint32(b)+3392))
	w = e + base.I32_trunc_sat_f64_u(kY)
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = 117508035
	aB = 0
	*(*int64)(unsafe.Add(a, uint32(w)+32)) = aB
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = 4681470372174888960
	*(*int64)(unsafe.Add(a, uint32(w)+40)) = aB
	*(*int64)(unsafe.Add(a, uint32(w)+48)) = aB
	kq = 4
	*(*uint16)(unsafe.Add(a, uint32(w))) = uint16(kq)
	do = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[7])))
	if do != 0 {
		goto V
	}
	kr = Fn2581(m, 111576)
	a = m.M
	ks = m.ExcPending
	if ks != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = base.F64_convert_i32_u(kr)
	ca = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = ca
	hm = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = ho
	Fn1456(m, b+3472, b+1984, 1073816, b+1968)
	a = m.M
	kt = m.ExcPending
	if kt != 0 {
		goto a
	}
	E = b + 3392
	goto f
x:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto e
d:
	bX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(bX+-1) {
		goto W
	}
	dQ = *(*float64)(unsafe.Add(a, uint32(l3)))
	dR = float64(0)
	if base.F64_gt(dQ, dR)|base.F64_lt(dQ, dR) == 1 {
		goto y
	}
i:
	hh = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hi
	goto e
j:
	kL = *(*float64)(unsafe.Add(a, uint32(x)+uint32(_consts[8])))
	*(*float64)(unsafe.Add(a, uint32(b)+3280)) = kL
	bR = int64(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[9]))))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bR
	gr = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = gt
	Fn1680(m, b+3472, b+1072, b+1056)
	a = m.M
	jL = m.ExcPending
	if jL != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = J
	bS = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = J
	if 1 < uint64(J+-1) {
		goto X
	}
	dO = *(*float64)(unsafe.Add(a, uint32(b)+3344))
	dP = float64(0)
	if base.F64_gt(dO, dP)|base.F64_lt(dO, dP) != 1 {
		goto k
	}
z:
	gW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = gZ
	Fn2612(m, b+3232, b+848, 97256, 1073672)
	a = m.M
	j6 = m.ExcPending
	if j6 != 0 {
		goto a
	}
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	g3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = g7
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = g3
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = g2
	Fn390(m, b+3472, l1, b+832, b+816, b+800, b+784)
	a = m.M
	j7 = m.ExcPending
	if j7 != 0 {
		goto a
	}
	goto d
A:
	c1 = 72
	c2 = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	c3 = int32(*(*uint16)(unsafe.Add(a, uint32(c2<<1)+uint32(_consts[2]))))
	aK = c2 * 12
	ad = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[3])))
	jD = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[4])))
	if uint32(jD) <= uint32(ad) {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[3]))) = ad + c3
	jE = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(jE+int32(uint32(ad)>>4)))) = uint8(c1)
	B = ad
Z:
	ae = e + B
	*(*int64)(unsafe.Add(a, uint32(ae)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = B + 16
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(ae))) = c4
	bI = 4647864349027729408
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = bI
	bJ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bI
	Fn2574(m, B, c4, b+528)
	a = m.M
	jG = m.ExcPending
	if jG != 0 {
		goto a
	}
	bK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = bK
	bL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bK
	Fn2574(m, B, 1, b+512)
	a = m.M
	jH = m.ExcPending
	if jH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = 2
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = n
	bM = 4647864349027729408
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = bM
	bN = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = bN
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = base.F64_convert_i32_u(B)
	bO = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bO
	gn = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = gn
	Fn776(m, b+3472, b+496, b+480, b+464, b+448)
	a = m.M
	jI = m.ExcPending
	if jI != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = bQ
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = h
	Fn984(m, b+2592, b+432, b+416, b+400, b+384)
	a = m.M
	jJ = m.ExcPending
	if jJ != 0 {
		goto a
	}
	gp = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = gq
	Fn2499(m, b+368)
	a = m.M
	jK = m.ExcPending
	if jK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	Fn2501(m, 42, 67560)
	a = m.M
	jC = m.ExcPending
	if jC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	bz = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = bz
	bA = 4680791973500551168
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = bA
	gg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = gh
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bz
	jt = Fn2594(m, b+352, b+336)
	a = m.M
	if jt != 0 {
		goto x
	}
	goto b
B:
	aG = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aG == 33 {
		goto ac
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = 2
	if aG != 6 {
		goto ad
	}
	dL = float64(0)
ae:
	*(*float64)(unsafe.Add(a, uint32(b)+3408)) = dL
	if 4294967294 <= uint32(aG+-7) {
		goto c
	}
af:
	fV = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = fW
	Fn176(m, l4, l1, b+2160)
	a = m.M
	jc = m.ExcPending
	if jc != 0 {
		goto a
	}
	fX = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = fY
	Fn155(m, b+3472, l1, b+2144)
	a = m.M
	jd = m.ExcPending
	if jd != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = bu
	Fn2612(m, b+3472, b+2128, 104480, 1450016)
	a = m.M
	je = m.ExcPending
	if je != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = bw
	fZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = f0
	Fn1680(m, l5, b+2112, b+2096)
	a = m.M
	jf = m.ExcPending
	if jf != 0 {
		goto a
	}
	aQ = *(*float64)(unsafe.Add(a, uint32(l5)))
	az = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = az
	*(*float64)(unsafe.Add(a, uint32(b)+3472)) = aQ
	if 1 < uint64(az+-1) {
		goto ag
	}
	dN = float64(0)
	if base.F64_gt(aQ, dN)|base.F64_lt(aQ, dN) != 1 {
		goto l
	}
	E = l5
	goto f
ah:
	if aY == 0 {
		goto c
	}
	fM = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = fN
	i6 = Fn2487(m, b+2208)
	a = m.M
	if i6 == 0 {
		goto c
	}
	goto B
ai:
	bb = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = bb
	bc = 4680792523256365056
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = bc
	eG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = eH
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = bb
	ih = Fn2594(m, b+1632, b+1616)
	a = m.M
	if ih == 0 {
		goto b
	}
	eI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = eJ
	Fn2612(m, b+3440, b+1600, 88160, 1447856)
	a = m.M
	ii = m.ExcPending
	if ii != 0 {
		goto a
	}
	eK = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = eL
	ij = Fn2593(m, b+1584, 88200, 10)
	a = m.M
	if ij == 0 {
		goto m
	}
	eM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = eN
	Fn2612(m, b+3424, b+1568, 88152, 1447928)
	a = m.M
	ik = m.ExcPending
	if ik != 0 {
		goto a
	}
	eO = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	if eO&4294967167 != 67 {
		goto m
	}
	eP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = eQ
	Fn2612(m, b+3472, b+1552, 72968, 1448000)
	a = m.M
	il = m.ExcPending
	if il != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = bd
	eR = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = eR
	if bd&4294967167 != 67 {
		goto m
	}
	eS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = eT
	Fn2612(m, b+3472, b+1536, 88152, 1448072)
	a = m.M
	im = m.ExcPending
	if im != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = be
	Fn167(m, l2, l1, b+1520)
	a = m.M
	in = m.ExcPending
	if in != 0 {
		goto a
	}
	eU = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = eV
	Fn155(m, b+3424, l1, b+1504)
	a = m.M
	io = m.ExcPending
	if io != 0 {
		goto a
	}
	eW = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = eX
	Fn2612(m, b+3472, b+1488, 104456, 1448144)
	a = m.M
	ip = m.ExcPending
	if ip != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = av
	eY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = eZ
	Fn1680(m, b+3328, b+1472, b+1456)
	a = m.M
	iq = m.ExcPending
	if iq != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = ax
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = e0
	if 1 < uint64(ax+-1) {
		goto aj
	}
	dA = *(*float64)(unsafe.Add(a, uint32(b)+3328))
	dB = float64(0)
	if base.F64_gt(dA, dB)|base.F64_lt(dA, dB) != 1 {
		goto n
	}
	goto d
ak:
	a1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = a1
	a2 = 4679749636477419520
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = a2
	d8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = d9
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = a1
	hK = Fn2594(m, b+1952, b+1936)
	a = m.M
	if hK == 0 {
		goto b
	}
	ea = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = eb
	Fn2612(m, b+3440, b+1920, 72968, 1447568)
	a = m.M
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
	ec = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	if ec&4294967167 != 67 {
		goto C
	}
	ed = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = ee
	Fn2612(m, b+3424, b+1904, 88152, 1447640)
	a = m.M
	hM = m.ExcPending
	if hM != 0 {
		goto a
	}
	ef = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	if ef&4294967167 != 67 {
		goto C
	}
	eg = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = eh
	Fn2612(m, b+3472, b+1856, 88152, 1447712)
	a = m.M
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = a3
	Fn167(m, l4, l1, b+1840)
	a = m.M
	hO = m.ExcPending
	if hO != 0 {
		goto a
	}
	ei = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = ej
	Fn155(m, b+3472, l1, b+1824)
	a = m.M
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = a5
	Fn2612(m, b+3376, b+1808, 104456, 1447784)
	a = m.M
	hQ = m.ExcPending
	if hQ != 0 {
		goto a
	}
	ek = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = el
	em = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = em
	en = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = en
	Fn1680(m, l5, b+1792, b+1776)
	a = m.M
	hR = m.ExcPending
	if hR != 0 {
		goto a
	}
	aP = *(*float64)(unsafe.Add(a, uint32(l5)))
	as = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = as
	*(*float64)(unsafe.Add(a, uint32(b)+3472)) = aP
	if 1 < uint64(as+-1) {
		goto al
	}
	dz = float64(0)
	if base.F64_gt(aP, dz)|base.F64_lt(aP, dz) != 1 {
		goto o
	}
	y = l5
g:
	a9 = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = a9
	goto e
am:
	aZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = aZ
	a0 = 4680793073012178944
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = a0
	d6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = d7
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = aZ
	hJ = Fn2594(m, b+1664, b+1648)
	a = m.M
	if hJ == 0 {
		goto b
	}
	goto x
O:
	if K != 195 {
		goto an
	}
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	ck = hE
ao:
	if ck != 115 {
		goto b
	}
	aT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = aT
	aU = 4679754584279744512
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = aU
	d0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = d1
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = aT
	hG = Fn2594(m, b+2272, b+2256)
	a = m.M
	if hG == 0 {
		goto b
	}
	d2 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = d3
	Fn2612(m, b+3472, b+2240, 88232, 1449872)
	a = m.M
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = aW
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = aV
	*(*int64)(unsafe.Add(a, uint32(l3))) = aW
	d4 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = d5
	Fn2612(m, b+3472, b+2224, 88248, 1449944)
	a = m.M
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = ar
	aX = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = aX
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = ar
	*(*int64)(unsafe.Add(a, uint32(l4))) = aX
	if ar&4294967167 != 67 {
		goto c
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	if 1 < uint64(aY+-1) {
		goto ah
	}
	dx = *(*float64)(unsafe.Add(a, uint32(b)+3440))
	dy = float64(0)
	if base.F64_gt(dx, dy)|base.F64_lt(dx, dy) == 1 {
		goto B
	}
	goto c
N:
	if K != 195 {
		goto ap
	}
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	cj = hC
aq:
	switch cj&65535 + -115 {
	case 0:
		goto ak
	case 1:
		goto am
	default:
		goto b
	}
M:
	if K != 195 {
		goto ar
	}
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	ci = hA
as:
	switch ci&65535 + -108 {
	case 0:
		goto ai
	case 1:
		goto ab
	default:
		goto b
	}
ar:
	hB = int32(*(*uint16)(unsafe.Add(a, uint32(s)+4)))
	ci = hB
	goto as
ap:
	hD = int32(*(*uint16)(unsafe.Add(a, uint32(s)+4)))
	cj = hD
	goto aq
an:
	hF = int32(*(*uint16)(unsafe.Add(a, uint32(s)+4)))
	ck = hF
	goto ao
C:
	cs = b + 3472
	h5 = 4
	ct = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(ct<<1)+uint32(_consts[2]))))
	aD = ct * 12
	P = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[3])))
	h6 = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[4])))
	if uint32(h6) <= uint32(P) {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[3]))) = P + cu
	h7 = *(*int32)(unsafe.Add(a, _consts[5]))
	h8 = 7
	*(*uint8)(unsafe.Add(a, uint32(h7+int32(uint32(P)>>4)))) = uint8(h8)
	Q = P
au:
	*(*int64)(unsafe.Add(a, uint32(cs)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(cs))) = base.F64_convert_i32_u(Q)
	ia = 0
	ib = *(*int32)(unsafe.Add(a, _consts[0]))
	R = ib + Q
	*(*uint16)(unsafe.Add(a, uint32(R)+2)) = uint16(h5)
	*(*uint16)(unsafe.Add(a, uint32(R))) = uint16(ia)
	*(*int64)(unsafe.Add(a, uint32(R)+4)) = 65536
	cv = Q + 16
	cw = 2147483647
	if uint32(cv) < uint32(cw) {
		goto av
	}
	cx = cw
aw:
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = cx
	eB = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = eC
	kE = *(*float64)(unsafe.Add(a, uint32(b)+3408))
	u = e + base.I32_trunc_sat_f64_u(kE)
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = 117508035
	au = 0
	*(*int64)(unsafe.Add(a, uint32(u)+32)) = au
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = 4681470372174888960
	*(*int64)(unsafe.Add(a, uint32(u)+40)) = au
	*(*int64)(unsafe.Add(a, uint32(u)+48)) = au
	ic = 4
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(ic)
	cy = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[10])))
	if cy != 0 {
		goto ax
	}
	id = Fn2581(m, 111264)
	a = m.M
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = base.F64_convert_i32_u(id)
	a8 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = a8
	eD = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = eF
	Fn1456(m, b+3472, b+1888, 1073240, b+1872)
	a = m.M
	ig = m.ExcPending
	if ig != 0 {
		goto a
	}
	y = b + 3408
	goto g
o:
	cl = b + 3360
	hT = 4
	cm = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(cm<<1)+uint32(_consts[2]))))
	aC = cm * 12
	L = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[3])))
	hU = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[4])))
	if uint32(hU) <= uint32(L) {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[3]))) = L + cn
	hV = *(*int32)(unsafe.Add(a, _consts[5]))
	hW = 7
	*(*uint8)(unsafe.Add(a, uint32(hV+int32(uint32(L)>>4)))) = uint8(hW)
	N = L
az:
	*(*int64)(unsafe.Add(a, uint32(cl)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(cl))) = base.F64_convert_i32_u(N)
	hY = 0
	hZ = *(*int32)(unsafe.Add(a, _consts[0]))
	O = hZ + N
	*(*uint16)(unsafe.Add(a, uint32(O)+2)) = uint16(hT)
	*(*uint16)(unsafe.Add(a, uint32(O))) = uint16(hY)
	*(*int64)(unsafe.Add(a, uint32(O)+4)) = 65536
	co = N + 16
	cp = 2147483647
	if uint32(co) < uint32(cp) {
		goto aA
	}
	cq = cp
aB:
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = cq
	kD = *(*float64)(unsafe.Add(a, uint32(b)+3360))
	t = e + base.I32_trunc_sat_f64_u(kD)
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = 117508035
	at = 0
	*(*int64)(unsafe.Add(a, uint32(t)+32)) = at
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = 4679749636477419520
	*(*int64)(unsafe.Add(a, uint32(t)+40)) = at
	*(*int64)(unsafe.Add(a, uint32(t)+48)) = at
	h0 = 4
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(h0)
	cr = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[11])))
	if cr != 0 {
		goto aC
	}
	h1 = Fn2581(m, 111216)
	a = m.M
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = base.F64_convert_i32_u(h1)
	a7 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = a7
	eq = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = es
	Fn1456(m, b+3472, b+1744, 1073168, b+1728)
	a = m.M
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
aD:
	et = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(l5))) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	ey = *(*int64)(unsafe.Add(a, uint32(l4)))
	ez = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = eA
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = ey
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = ex
	Fn1687(m, b+3472, b+1712, b+1696, b+1680)
	a = m.M
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	y = l5
	goto g
al:
	if as == 0 {
		goto o
	}
	eo = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = ep
	hS = Fn2487(m, b+1760)
	a = m.M
	if hS != 0 {
		y = l5
		goto g
	}
	goto o
ay:
	hX = Fn2503(m, cn, 7)
	a = m.M
	N = hX
	goto az
aA:
	cq = co
	goto aB
aC:
	*(*uint16)(unsafe.Add(a, uint32(t)+6)) = uint16(cr)
	goto aD
at:
	h9 = Fn2503(m, cu, 7)
	a = m.M
	Q = h9
	goto au
av:
	cx = cv
	goto aw
ax:
	*(*uint16)(unsafe.Add(a, uint32(u)+6)) = uint16(cy)
	y = b + 3408
	goto g
m:
	bq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(bq+-1) {
		goto aE
	}
	dJ = *(*float64)(unsafe.Add(a, uint32(l3)))
	dK = float64(0)
	if base.F64_gt(dJ, dK)|base.F64_lt(dJ, dK) == 1 {
		goto D
	}
p:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto e
n:
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = e4
	Fn2612(m, b+3472, b+1424, 94816, 1448216)
	a = m.M
	is = m.ExcPending
	if is != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = I
	bg = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = I
	if 1 < uint64(I+-1) {
		goto aF
	}
	dC = *(*float64)(unsafe.Add(a, uint32(b)+3408))
	dD = float64(0)
	if base.F64_gt(dC, dD)|base.F64_lt(dC, dD) != 1 {
		goto q
	}
E:
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = fa
	cz = b + 3376
	iu = 2
	cA = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	cB = int32(*(*uint16)(unsafe.Add(a, uint32(cA<<1)+uint32(_consts[2]))))
	aE = cA * 12
	S = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[3])))
	iv = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[4])))
	if uint32(iv) <= uint32(S) {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[3]))) = S + cB
	iw = *(*int32)(unsafe.Add(a, _consts[5]))
	ix = 7
	*(*uint8)(unsafe.Add(a, uint32(iw+int32(uint32(S)>>4)))) = uint8(ix)
	T = S
aH:
	*(*int64)(unsafe.Add(a, uint32(cz)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(cz))) = base.F64_convert_i32_u(T)
	iz = 0
	iA = *(*int32)(unsafe.Add(a, _consts[0]))
	U = iA + T
	*(*uint16)(unsafe.Add(a, uint32(U)+2)) = uint16(iu)
	*(*uint16)(unsafe.Add(a, uint32(U))) = uint16(iz)
	*(*int64)(unsafe.Add(a, uint32(U)+4)) = 65536
	cC = T + 16
	cD = 2147483647
	if uint32(cC) < uint32(cD) {
		goto aI
	}
	cE = cD
aJ:
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = cE
	dE = *(*float64)(unsafe.Add(a, uint32(b)+3376))
	F = e + base.I32_trunc_sat_f64_u(dE)
	iB = 1793
	*(*uint16)(unsafe.Add(a, uint32(F)+16)) = uint16(iB)
	bh = 0
	*(*int64)(unsafe.Add(a, uint32(F)+32)) = bh
	*(*int64)(unsafe.Add(a, uint32(F)+24)) = bh
	iC = 2
	*(*uint16)(unsafe.Add(a, uint32(F))) = uint16(iC)
	cF = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[13])))
	if cF != 0 {
		goto aK
	}
	iD = Fn2581(m, 111312)
	a = m.M
	iE = m.ExcPending
	if iE != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = base.F64_convert_i32_u(iD)
	bi = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = bi
	fb = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = fd
	Fn1456(m, b+3472, b+1392, 1073312, b+1376)
	a = m.M
	iF = m.ExcPending
	if iF != 0 {
		goto a
	}
aL:
	fe = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	cG = b + 3360
	iG = 4
	cH = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	cI = int32(*(*uint16)(unsafe.Add(a, uint32(cH<<1)+uint32(_consts[2]))))
	aF = cH * 12
	V = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[3])))
	iH = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[4])))
	if uint32(iH) <= uint32(V) {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[3]))) = V + cI
	iI = *(*int32)(unsafe.Add(a, _consts[5]))
	iJ = 7
	*(*uint8)(unsafe.Add(a, uint32(iI+int32(uint32(V)>>4)))) = uint8(iJ)
	W = V
aN:
	*(*int64)(unsafe.Add(a, uint32(cG)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(cG))) = base.F64_convert_i32_u(W)
	iL = 0
	iM = *(*int32)(unsafe.Add(a, _consts[0]))
	X = iM + W
	*(*uint16)(unsafe.Add(a, uint32(X)+2)) = uint16(iG)
	*(*uint16)(unsafe.Add(a, uint32(X))) = uint16(iL)
	*(*int64)(unsafe.Add(a, uint32(X)+4)) = 65536
	cJ = W + 16
	cK = 2147483647
	if uint32(cJ) < uint32(cK) {
		goto aO
	}
	cL = cK
aP:
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = cL
	kF = *(*float64)(unsafe.Add(a, uint32(b)+3360))
	k = e + base.I32_trunc_sat_f64_u(kF)
	iN = 263
	*(*uint16)(unsafe.Add(a, uint32(k)+17)) = uint16(iN)
	iO = 195
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(iO)
	*(*uint8)(unsafe.Add(a, uint32(k)+19)) = uint8(fe)
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = 4680797471058690048
	bj = 0
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = bj
	*(*int64)(unsafe.Add(a, uint32(k)+40)) = bj
	*(*float64)(unsafe.Add(a, uint32(k)+48)) = dE
	iP = 4
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(iP)
	cM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[14])))
	if cM != 0 {
		goto aQ
	}
	iQ = Fn2581(m, 111344)
	a = m.M
	iR = m.ExcPending
	if iR != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = base.F64_convert_i32_u(iQ)
	bk = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = bk
	ff = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = fh
	Fn1456(m, b+3472, b+1360, 1073384, b+1344)
	a = m.M
	iS = m.ExcPending
	if iS != 0 {
		goto a
	}
aR:
	bl = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = bm
	fi = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	fl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = fl
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = fk
	Fn1687(m, b+3472, b+1328, b+1312, b+1296)
	a = m.M
	iT = m.ExcPending
	if iT != 0 {
		goto a
	}
	fm = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = fn
	Fn2612(m, b+3312, b+1280, 97888, 1448288)
	a = m.M
	iU = m.ExcPending
	if iU != 0 {
		goto a
	}
	fo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = fp
	Fn168(m, b+3296, b+1264)
	a = m.M
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
	fq = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = fv
	Fn1682(m, b+3344, b+1248, b+1232, b+1216)
	a = m.M
	iW = m.ExcPending
	if iW != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	if 1 < uint64(bn+-1) {
		goto aS
	}
	dF = *(*float64)(unsafe.Add(a, uint32(b)+3344))
	dG = float64(0)
	if base.F64_gt(dF, dG)|base.F64_lt(dF, dG) == 1 {
		goto F
	}
	goto j
aj:
	if ax == 0 {
		goto n
	}
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = e2
	ir = Fn2487(m, b+1440)
	a = m.M
	if ir != 0 {
		goto d
	}
	goto n
q:
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = e8
	goto E
aF:
	if I == 0 {
		goto q
	}
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = e6
	it = Fn2487(m, b+1408)
	a = m.M
	if it != 0 {
		goto E
	}
	goto q
aG:
	iy = Fn2503(m, cB, 7)
	a = m.M
	T = iy
	goto aH
aI:
	cE = cC
	goto aJ
aK:
	*(*uint16)(unsafe.Add(a, uint32(F)+6)) = uint16(cF)
	goto aL
aM:
	iK = Fn2503(m, cI, 7)
	a = m.M
	W = iK
	goto aN
aO:
	cL = cJ
	goto aP
aQ:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(cM)
	goto aR
F:
	fy = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = fz
	Fn2612(m, b+3472, b+1184, 98312, 1448360)
	a = m.M
	iY = m.ExcPending
	if iY != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = ay
	kG = *(*float64)(unsafe.Add(a, uint32(b)+3472))
	*(*float64)(unsafe.Add(a, uint32(b)+3280)) = kG
	if 1 < uint64(ay+-1) {
		goto aT
	}
	dH = *(*float64)(unsafe.Add(a, uint32(b)+3280))
	dI = float64(0)
	if base.F64_gt(dH, dI)|base.F64_lt(dH, dI) != 1 {
		goto r
	}
	goto d
aS:
	if bn == 0 {
		goto j
	}
	fw = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = fx
	iX = Fn2487(m, b+1200)
	a = m.M
	if iX == 0 {
		goto j
	}
	goto F
r:
	fC = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = fF
	Fn1531(m, b+3472, b+1152, 92000, b+1136, 1073456, 1)
	a = m.M
	i0 = m.ExcPending
	if i0 != 0 {
		goto a
	}
	fG = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = fH
	Fn2612(m, b+3264, b+1120, 97256, 1073528)
	a = m.M
	i1 = m.ExcPending
	if i1 != 0 {
		goto a
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(b)+3272))
	if i2 == 0 {
		goto aa
	}
	bo = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = bo
	fI = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = fJ
	bp = 4617315517961601024
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bo
	Fn1531(m, b+3248, b+1104, 98264, b+1088, 1448432, 1)
	a = m.M
	i3 = m.ExcPending
	if i3 != 0 {
		goto a
	}
	goto d
aT:
	if ay == 0 {
		goto r
	}
	fA = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = fB
	iZ = Fn2487(m, b+1168)
	a = m.M
	if iZ != 0 {
		goto d
	}
	goto r
D:
	i5 = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if i5 != 7 {
		goto A
	}
	kH = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(kH) != 0 {
		goto A
	}
	goto p
aE:
	if bq == 0 {
		goto p
	}
	fK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = fL
	i4 = Fn2487(m, b+544)
	a = m.M
	if i4 == 0 {
		goto p
	}
	goto D
ac:
	fO = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = fP
	z = b + 2528
	i7 = 0
	i8 = m.G0
	d = i8 - 48
	m.G0 = d
	cN = *(*int32)(unsafe.Add(a, _consts[0]))
	kI = *(*float64)(unsafe.Add(a, uint32(b+2192)))
	aH = cN + base.I32_trunc_sat_f64_u(kI)
	i9 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if i9 == i7 {
		goto aU
	}
	ja = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	if ja != 0 {
		goto aV
	}
aU:
	br = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = br
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = br
h:
	bt = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bt
	fQ = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = fQ
	cO = base.I32_wrap_i64(bt)
	if cO == 33 {
		goto aW
	}
	if cO != 6 {
		goto aX
	}
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(z))) = 4665034322607079424
G:
	m.G0 = d + 48
	fT = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = fU
	cP = Fn2593(m, b+2176, 7560, 8)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = 2
	if cP != 0 {
		goto aY
	}
	dM = float64(1)
aZ:
	*(*float64)(unsafe.Add(a, uint32(b)+3408)) = dM
	if cP != 0 {
		goto c
	}
	goto af
ad:
	dL = float64(1)
	goto ae
aV:
	jb = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	r = *(*int64)(unsafe.Add(a, uint32(cN+jb)))
	if r == 0 {
		bs = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = bs
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = bs
		goto h
	}
	if !(18444492273895866367 < uint64(r)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = r
		goto h
	}
	if r&4398046511104 != 0 {
		Fn2482(m, d+32, r)
		a = m.M
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto h
aX:
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(z))) = 4665051914793123840
	goto G
aW:
	fR = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = fS
	Fn1283(m, d+32, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 195
	kJ = *(*float64)(unsafe.Add(a, uint32(d)+32))
	*(*float64)(unsafe.Add(a, uint32(z))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(kJ))
	goto G
aY:
	dM = float64(0)
	goto aZ
l:
	cQ = b + 3472
	jh = 4
	cR = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	cS = int32(*(*uint16)(unsafe.Add(a, uint32(cR<<1)+uint32(_consts[2]))))
	aI = cR * 12
	Y = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[3])))
	ji = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[4])))
	if uint32(ji) <= uint32(Y) {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[3]))) = Y + cS
	jj = *(*int32)(unsafe.Add(a, _consts[5]))
	jk = 7
	*(*uint8)(unsafe.Add(a, uint32(jj+int32(uint32(Y)>>4)))) = uint8(jk)
	Z = Y
a1:
	*(*int64)(unsafe.Add(a, uint32(cQ)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(cQ))) = base.F64_convert_i32_u(Z)
	jm = 0
	jn = *(*int32)(unsafe.Add(a, _consts[0]))
	aa = jn + Z
	*(*uint16)(unsafe.Add(a, uint32(aa)+2)) = uint16(jh)
	*(*uint16)(unsafe.Add(a, uint32(aa))) = uint16(jm)
	*(*int64)(unsafe.Add(a, uint32(aa)+4)) = 65536
	cT = Z + 16
	cU = 2147483647
	if uint32(cT) < uint32(cU) {
		goto a2
	}
	cV = cU
a3:
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = cV
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = f4
	kK = *(*float64)(unsafe.Add(a, uint32(b)+3360))
	v = e + base.I32_trunc_sat_f64_u(kK)
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = 117508035
	aA = 0
	*(*int64)(unsafe.Add(a, uint32(v)+32)) = aA
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = 4679754584279744512
	*(*int64)(unsafe.Add(a, uint32(v)+40)) = aA
	*(*int64)(unsafe.Add(a, uint32(v)+48)) = aA
	jo = 4
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(jo)
	cW = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[15])))
	if cW != 0 {
		goto a4
	}
	jp = Fn2581(m, 111528)
	a = m.M
	jq = m.ExcPending
	if jq != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = base.F64_convert_i32_u(jp)
	by = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = by
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = f7
	Fn1456(m, b+3472, b+2064, 1073744, b+2048)
	a = m.M
	jr = m.ExcPending
	if jr != 0 {
		goto a
	}
a5:
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(l5))) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	gd = *(*int64)(unsafe.Add(a, uint32(l4)))
	ge = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = gf
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = gd
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = gc
	Fn1687(m, b+3472, b+2032, b+2016, b+2000)
	a = m.M
	js = m.ExcPending
	if js != 0 {
		goto a
	}
	E = l5
	goto f
ag:
	if az == 0 {
		goto l
	}
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = f2
	jg = Fn2487(m, b+2080)
	a = m.M
	if jg != 0 {
		E = l5
		goto f
	}
	goto l
a0:
	jl = Fn2503(m, cS, 7)
	a = m.M
	Z = jl
	goto a1
a2:
	cV = cT
	goto a3
a4:
	*(*uint16)(unsafe.Add(a, uint32(v)+6)) = uint16(cW)
	goto a5
P:
	jw = Fn2503(m, cZ, cX)
	a = m.M
	A = jw
	goto Q
Y:
	jF = Fn2503(m, c3, c1)
	a = m.M
	B = jF
	goto Z
k:
	gw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = gx
	Fn2612(m, b+3248, b+1024, 88152, 1448504)
	a = m.M
	jN = m.ExcPending
	if jN != 0 {
		goto a
	}
	gy = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = gB
	Fn2612(m, b+3472, b+1008, 72824, 1448576)
	a = m.M
	jO = m.ExcPending
	if jO != 0 {
		goto a
	}
	kM = *(*float64)(unsafe.Add(a, uint32(b)+3472))
	gC = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	gD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = gE
	Fn2612(m, b+3472, b+992, 72912, 1448648)
	a = m.M
	jP = m.ExcPending
	if jP != 0 {
		goto a
	}
	kN = *(*float64)(unsafe.Add(a, uint32(b)+3472))
	gF = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	gG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = gH
	Fn2612(m, b+3472, b+976, 73248, 1448720)
	a = m.M
	jQ = m.ExcPending
	if jQ != 0 {
		goto a
	}
	kO = *(*float64)(unsafe.Add(a, uint32(b)+3472))
	gI = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	gJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = gK
	Fn2612(m, b+3472, b+960, 111392, 1448792)
	a = m.M
	jR = m.ExcPending
	if jR != 0 {
		goto a
	}
	kP = *(*float64)(unsafe.Add(a, uint32(b)+3472))
	gL = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	gM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = gN
	Fn2612(m, b+3472, b+944, 73192, 1448864)
	a = m.M
	jS = m.ExcPending
	if jS != 0 {
		goto a
	}
	kQ = *(*float64)(unsafe.Add(a, uint32(b)+3472))
	gO = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	c5 = b + 3216
	jT = 8
	c6 = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	c7 = int32(*(*uint16)(unsafe.Add(a, uint32(c6<<1)+uint32(_consts[2]))))
	aL = c6 * 12
	af = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[3])))
	jU = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[4])))
	if uint32(jU) <= uint32(af) {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[3]))) = af + c7
	jV = *(*int32)(unsafe.Add(a, _consts[5]))
	jW = 7
	*(*uint8)(unsafe.Add(a, uint32(jV+int32(uint32(af)>>4)))) = uint8(jW)
	ag = af
a7:
	*(*int64)(unsafe.Add(a, uint32(c5)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(c5))) = base.F64_convert_i32_u(ag)
	jY = 0
	jZ = *(*int32)(unsafe.Add(a, _consts[0]))
	ah = jZ + ag
	*(*uint16)(unsafe.Add(a, uint32(ah)+2)) = uint16(jT)
	*(*uint16)(unsafe.Add(a, uint32(ah))) = uint16(jY)
	*(*int64)(unsafe.Add(a, uint32(ah)+4)) = 65536
	c8 = ag + 16
	c9 = 2147483647
	if uint32(c8) < uint32(c9) {
		goto a8
	}
	da = c9
a9:
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = da
	kR = *(*float64)(unsafe.Add(a, uint32(b)+3216))
	f = e + base.I32_trunc_sat_f64_u(kR)
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = 4679749636477419520
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4679765029640208384
	j0 = 50115
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(j0)
	kS = *(*float64)(unsafe.Add(a, uint32(b)+3232))
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = kS
	gP = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*uint8)(unsafe.Add(a, uint32(f)+22)) = uint8(gL)
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(gP)
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(gC)
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(gF)
	*(*uint8)(unsafe.Add(a, uint32(f)+21)) = uint8(gI)
	*(*uint8)(unsafe.Add(a, uint32(f)+23)) = uint8(gO)
	*(*float64)(unsafe.Add(a, uint32(f)+48)) = kM
	*(*float64)(unsafe.Add(a, uint32(f)+56)) = kN
	*(*float64)(unsafe.Add(a, uint32(f)+64)) = kO
	*(*float64)(unsafe.Add(a, uint32(f)+72)) = kP
	*(*float64)(unsafe.Add(a, uint32(f)+80)) = kQ
	j1 = 8
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(j1)
	db = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[17])))
	if db != 0 {
		goto ba
	}
	j2 = Fn2581(m, 111408)
	a = m.M
	j3 = m.ExcPending
	if j3 != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2880)) = base.F64_convert_i32_u(j2)
	bT = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bT
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = gS
	Fn1456(m, b+3472, b+928, 1073600, b+912)
	a = m.M
	j4 = m.ExcPending
	if j4 != 0 {
		goto a
	}
bb:
	bU = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = bV
	kT = *(*float64)(unsafe.Add(a, uint32(x)+uint32(_consts[8])))
	*(*float64)(unsafe.Add(a, uint32(b)+3200)) = kT
	bW = int64(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[9]))))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = bW
	gT = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = gV
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bU
	Fn1687(m, b+3264, b+896, b+880, b+864)
	a = m.M
	j5 = m.ExcPending
	if j5 != 0 {
		goto a
	}
	goto z
X:
	if J == 0 {
		goto k
	}
	gu = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = gv
	jM = Fn2487(m, b+1040)
	a = m.M
	if jM != 0 {
		goto z
	}
	goto k
a6:
	jX = Fn2503(m, c7, 7)
	a = m.M
	ag = jX
	goto a7
a8:
	da = c8
	goto a9
ba:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(db)
	goto bb
bc:
	de = 72
	df = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	dg = int32(*(*uint16)(unsafe.Add(a, uint32(df<<1)+uint32(_consts[2]))))
	aM = df * 12
	aj = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[3])))
	kb = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[4])))
	if uint32(kb) <= uint32(aj) {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[3]))) = aj + dg
	kc = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(kc+int32(uint32(aj)>>4)))) = uint8(de)
	D = aj
be:
	ak = e + D
	*(*int64)(unsafe.Add(a, uint32(ak)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = D + 16
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(ak))) = dh
	b1 = 4647855552934707200
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = b1
	b2 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = b1
	Fn2574(m, D, dh, b+720)
	a = m.M
	ke = m.ExcPending
	if ke != 0 {
		goto a
	}
	b3 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = b3
	b4 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = b3
	Fn2574(m, D, 1, b+704)
	a = m.M
	kf = m.ExcPending
	if kf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = 2
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = o
	b5 = 4647855552934707200
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = b5
	b6 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = b6
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = base.F64_convert_i32_u(D)
	b7 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = b7
	hj = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = hj
	Fn776(m, b+3472, b+688, b+672, b+656, b+640)
	a = m.M
	kg = m.ExcPending
	if kg != 0 {
		goto a
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = b9
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = i
	Fn984(m, b+2752, b+624, b+608, b+592, b+576)
	a = m.M
	kh = m.ExcPending
	if kh != 0 {
		goto a
	}
	hk = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = hl
	Fn2499(m, b+560)
	a = m.M
	ki = m.ExcPending
	if ki != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	bY = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = bY
	bZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bY
	ha = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = hb
	G = b + 752
	C = b + 736
	j9 = m.G0
	q = j9 - 32
	m.G0 = q
	b0 = *(*int64)(unsafe.Add(a, uint32(G)+8))
	if b0 != 1 {
		goto bf
	}
	hc = *(*int64)(unsafe.Add(a, uint32(C)+8))
	kU = *(*float64)(unsafe.Add(a, uint32(G)))
	kV = *(*float64)(unsafe.Add(a, uint32(C)))
	ai = base.B2i32(hc == 1) & base.F64_eq(kU, kV)
s:
	m.G0 = q + 32
	if ai != 0 {
		goto bc
	}
	goto i
W:
	if bX == 0 {
		goto i
	}
	g8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = g9
	j8 = Fn2487(m, b+768)
	a = m.M
	if j8 == 0 {
		goto i
	}
	goto y
bf:
	dc = *(*int32)(unsafe.Add(a, uint32(C)+8))
	dd = base.I32_wrap_i64(b0)
	if dd&-129 != 67 {
		goto bg
	}
	if dc&-129 == 67 {
		hd = *(*int64)(unsafe.Add(a, uint32(G)+8))
		*(*int64)(unsafe.Add(a, uint32(q)+24)) = hd
		he = *(*int64)(unsafe.Add(a, uint32(G)))
		*(*int64)(unsafe.Add(a, uint32(q)+16)) = he
		hf = *(*int64)(unsafe.Add(a, uint32(C)))
		*(*int64)(unsafe.Add(a, uint32(q))) = hf
		hg = *(*int64)(unsafe.Add(a, uint32(C)+8))
		*(*int64)(unsafe.Add(a, uint32(q)+8)) = hg
		ka = Fn2594(m, q+16, q)
		a = m.M
		ai = ka
		goto s
	}
bg:
	if dd != dc {
		ai = 0
		goto s
	}
	kW = *(*float64)(unsafe.Add(a, uint32(G)))
	kX = *(*float64)(unsafe.Add(a, uint32(C)))
	ai = base.B2i32(base.I32_trunc_sat_f64_u(kW) == base.I32_trunc_sat_f64_u(kX))
	goto s
bd:
	kd = Fn2503(m, dg, de)
	a = m.M
	D = kd
	goto be
R:
	kn = Fn2503(m, dk, 7)
	a = m.M
	am = kn
	goto S
T:
	dn = dl
	goto U
V:
	*(*uint16)(unsafe.Add(a, uint32(w)+6)) = uint16(do)
	E = b + 3392
	goto f
K:
	kw = Fn2503(m, dr, dp)
	a = m.M
	H = kw
	goto L
}
func Fn351(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var c, aJ, cu, cv, aa, cw, cx, aK, cy, cz, cA, aL, cB, cC, aM, cD int64
	var cE, aN, aO, cF, cG, cH, cI, aP, cJ, aQ, cK, cL, cM, cN, cO, cP int64
	var h, aR, aS, cQ, cR, cS, cT, cU, cV, aT, cW, cX, cY, cZ, aU, c0 int64
	var c1, aV, c2, c3, aW, aX, c4, c5, aY, c6, c7, c8, c9, da, aZ, a0 int64
	var db, dc, dd, de, df, dg, dh, di, a1, a2, dj, dk, dl, dm, dn, do int64
	var dp, dq, ab, dr, ds, dt, du, dv, ac, dw, dx, dy, u, dz, dA, dB int64
	var dC, a3, a4, dD, dE, s, dF, dG, dH, dI, ad, i, dJ, ae, a5, dK int64
	var dL, af, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ int64
	var d0, d1, a6, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee int64
	var ef, eg, eh, ei, ej, ek, el, em, en, eo, ep, eq, er, g, a7, es int64
	var et, eu, a8, j, ev, ew, ex, ey, ez, eA, a9, ba, eB, bb, eC, eD int64
	var eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, bc, eP, eQ, eR, eS int64
	var eT, eU, eV, eW, eX, eY, eZ, e0, bd, e1, e2, e3, e4, ag, e5, e6 int64
	var e7, e8, e9, E, ah, be, fa, fb, fc, fd, fe, ff, k, bf, bg, fg int64
	var fh, fi, fj, fk, fl, bh, fm, fn, fo, fp, bi, l, fq, ai, bj, fr int64
	var fs, aj, ft, fu, fv, fw, fx, fy, ak, fz, fA, fB, fC, fD, fE, al int64
	var fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO, n, fP, fQ, fR, fS, fT int64
	var fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6, bk, bl, f7 int64
	var bm, f8, f9, ga, bn, gb, gc, gd, ge, gf, gg, gh, gi, gj, gk, gl int64
	var gm, gn, gp, gq, gr, gs, gt, bo, gu, gv, gw, gx, gy, gz, gA, gB int64
	var gC, gD, gE, gF, gG, gH, gI, gJ, gK, gL, gM, gN, gO int64
	var gP, b, bp, gQ, bq, br, am, F, gR, gS, gT, gU, G, gV, gW, H int32
	var bs, bt, bu, an, bv, gX, bw, gY, ao, gZ, g0, bx, e, v, by, I int32
	var g1, g2, g3, g4, g5, g6, J, g7, g8, g9, ha, hb, hc, hd, ap, bz int32
	var aq, ar, he, as, bA, bB, at, K, au, av, hf, hg, hh, bC, aw, hi int32
	var hj, hk, hl, hm, hn, ho, hp, hq, hr, hs, ht, hu, hv, hw, hx, hy int32
	var hz, hA, bD, o, hB, hC, hD, bE, hE, hF, hG, hH, bF, hI, bG, L int32
	var hJ, hK, hL, hM, bH, bI, N, d, bJ, O, hN, hO, hP, P, hQ, Q int32
	var bK, hR, hS, bL, p, hT, hU, hV, bM, hW, hX, bN, hY, bO, R, hZ int32
	var h0, h1, h2, h3, h4, h5, h6, w, bP, S, h7, h8, h9, ia, ib, ic int32
	var T, id, ie, ig, ih, ii, ij, ik, ax, bQ, bR, ay, il, az, U, x int32
	var aA, im, in, io, bS, bT, ip, iq, ir, is, it, iu, bU, bV, q, bW int32
	var aB, iv, iw, ix, bX, iy, iz, iA, iB, y, iC, bY, bZ, r, b0, aC int32
	var iD, iE, iF, b1, iG, iH, iI, iJ, iK, b2, iL, b3, V, iM, iN, iO int32
	var iP, b4, iQ, iR, aD, aE, aF, iS, iT int32
	var iU, iV, b5, iW, iX, iY, iZ, b6, b7, i0, b8, b9, i1, ca, cb, cc float64
	var cd, ce, W, aG, X, cf, cg, Y, ch, ci, z, A, i2, cj, i3, aH float64
	var i4, i5, Z, f, t, i6, i7, i8, ck, cl, cm, cn, co, cp, i9, ja float64
	var jb, cq, cr, B, jc, jd, cs, je, aI, jf, C, jg, jh, D, ji, jj float64
	var ct, jk, jl float64
	_, _, _, _ = g3, ha, h9, ih
	c = 0
	gP = m.G0
	b = gP - 2176
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = c
	bp = b + 2112
	gQ = 2
	bq = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	br = int32(*(*uint16)(unsafe.Add(a, uint32(bq<<1)+uint32(_consts[2]))))
	am = bq * 12
	F = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[3])))
	gR = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[4])))
	if uint32(gR) <= uint32(F) {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[3]))) = F + br
	gS = *(*int32)(unsafe.Add(a, _consts[5]))
	gT = 7
	*(*uint8)(unsafe.Add(a, uint32(gS+int32(uint32(F)>>4)))) = uint8(gT)
	G = F
ae:
	*(*int64)(unsafe.Add(a, uint32(bp)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(bp))) = base.F64_convert_i32_u(G)
	gV = 0
	gW = *(*int32)(unsafe.Add(a, _consts[0]))
	H = gW + G
	*(*uint16)(unsafe.Add(a, uint32(H)+2)) = uint16(gQ)
	*(*uint16)(unsafe.Add(a, uint32(H))) = uint16(gV)
	*(*int64)(unsafe.Add(a, uint32(H)+4)) = 65536
	bs = G + 16
	bt = 2147483647
	if uint32(bs) < uint32(bt) {
		goto af
	}
	bu = bt
ag:
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = 7
	aJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = aJ
	cu = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = cv
	aa = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if aa == aJ {
		N = 0
		goto i
	}
	iU = *(*float64)(unsafe.Add(a, uint32(l5)))
	an = base.I32_trunc_sat_f64_u(iU)
	if aa != 7 {
		goto ah
	}
	bv = 0
	if an == bv {
		N = bv
		goto i
	}
ah:
	cw = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = cx
	Fn2612(m, b+2160, b+1680, 68296, 1082456)
	a = m.M
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = aK
	cy = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = cy
	if base.I32_wrap_i64(aK) == 0 {
		goto ai
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = 4607182418800017408
aj:
	cz = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = cA
	Fn2612(m, b+2064, b+1664, 68296, 1082528)
	a = m.M
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+2072))
	if ao < 6 {
		goto j
	}
	iW = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	if base.B2i32(ao == 7)&base.B2i32(base.I32_trunc_sat_f64_u(iW) == 0) != 0 {
		goto j
	}
	if ao|128 == 195 {
		goto j
	}
	aL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = aL
	cB = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = cC
	aM = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = aL
	Fn1127(m, b+2048, b+1648, b+1632)
	a = m.M
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
ak:
	aN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = aN
	aO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = aN
	cF = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = cG
	Fn1168(m, b+2096, b+1616, b+1600)
	a = m.M
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	cH = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = cI
al:
	aP = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = aP
	cJ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = cJ
	bx = 0
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	aQ = aP & 4294967295
	if aQ != 7 {
		J = bx
		goto k
	}
	iX = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	v = base.I32_trunc_sat_f64_u(iX)
	by = e + v
	I = int32(*(*uint16)(unsafe.Add(a, uint32(by)+6)))
	if I == 0 {
		J = v
		goto k
	}
	cK = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = cL
	g1 = Fn1158(m, b+1584)
	a = m.M
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	if g1 != 0 {
		J = v
		goto k
	}
	g3 = 0
	g4 = *(*int32)(unsafe.Add(a, _consts[0]))
	g5 = *(*int32)(unsafe.Add(a, _consts[18]))
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(g4+g5+I*24)+22)))
	if g6 == 0 {
		goto am
	}
	J = v
k:
	cM = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = cN
	Fn1005(m, b+2160, b+1568)
	a = m.M
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	cO = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = cP
	iY = *(*float64)(unsafe.Add(a, uint32(b)+2048))
	g8 = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(iY))))
	ap = bx
	bz = J
	aq = g8
	ar = 65536
an:
	he = *(*int32)(unsafe.Add(a, _consts[19]))
	if aq == 0 {
		N = ap
		goto i
	}
	as = e + an
	bA = e + l1
	bB = base.I32_wrap_i64(aa)
	at = ap
	K = 0
	au = e
ao:
	if ar != 65536 {
		goto ap
	}
	iZ = *(*float64)(unsafe.Add(a, uint32(b)+2048))
	av = e + base.I32_trunc_sat_f64_u(iZ)
	hf = *(*int32)(unsafe.Add(a, uint32(av)))
	if uint32(hf) <= uint32(K) {
		goto l
	}
	hg = *(*int32)(unsafe.Add(a, uint32(av)+8))
	if uint32(hg) <= uint32(K) {
		goto l
	}
	hh = *(*int32)(unsafe.Add(a, uint32(av)+4))
	h = *(*int64)(unsafe.Add(a, uint32(au+hh)))
	if h == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(h) {
		goto aq
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = h
m:
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = cR
ar:
	hk = int32(*(*uint16)(unsafe.Add(a, uint32(e+bz)+6)))
	if ar == hk {
		goto e
	}
	if aQ != 7 {
		goto as
	}
	hl = *(*int32)(unsafe.Add(a, _consts[19]))
	if hl == he {
		goto e
	}
as:
	cS = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = cV
	Fn1523(m, b+1840, b+1552, b+1536)
	a = m.M
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	if 1 < uint64(aT+-1) {
		goto at
	}
	b6 = *(*float64)(unsafe.Add(a, uint32(b)+1840))
	b7 = float64(0)
	if base.F64_gt(b6, b7)|base.F64_lt(b6, b7) == 1 {
		goto e
	}
b:
	bH = at + 12
	bI = K + 1
	if aq != bI {
		at = bH
		K = bI
		au = au + 8
		goto ao
	}
	N = bH
i:
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = 1
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	i5 = *(*float64)(unsafe.Add(a, uint32(l7)))
	bJ = base.I32_trunc_sat_f64_u(i5)
	O = d + bJ
	hN = *(*int32)(unsafe.Add(a, uint32(O)))
	Z = base.F64_add(base.F64_convert_i32_u(hN), float64(-2))
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = Z
	if base.F64_ne(Z, float64(1)) != 0 {
		goto au
	}
	em = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ep
	Fn1531(m, b+2160, b+624, 69488, b+608, 1053584, 1)
	a = m.M
	hO = m.ExcPending
	if hO != 0 {
		goto a
	}
C:
	bd = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(bd+-1) {
		goto av
	}
	cm = *(*float64)(unsafe.Add(a, uint32(l4)))
	cn = float64(0)
	if base.F64_gt(cm, cn)|base.F64_lt(cm, cn) == 1 {
		goto D
	}
d:
	gB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = gG
	Fn341(m, b+2112, l1, b+64, b+48, b+32)
	a = m.M
	iQ = m.ExcPending
	if iQ != 0 {
		goto a
	}
	iR = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if iR == 0 {
		goto aw
	}
	gH = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gK
	aD = b + 16
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	if aE < 6 {
		goto E
	}
	if aE&2147483519 == 67 {
		goto E
	}
	jl = *(*float64)(unsafe.Add(a, uint32(aD)))
	if base.B2i32(aE != 7)|base.B2i32(base.I32_trunc_sat_f64_u(jl) != 0) != 0 {
		aF = aD
		goto ax
	}
E:
	aF = b
ax:
	gL = *(*int64)(unsafe.Add(a, uint32(aF)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(aF)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gM
ay:
	m.G0 = b + 2176
	return
ad:
	gU = Fn2503(m, br, 7)
	a = m.M
	G = gU
	goto ae
af:
	bu = bs
	goto ag
az:
	Fn2501(m, 42, 67560)
	a = m.M
	iT = m.ExcPending
	if iT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
ai:
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = 2
	iV = *(*float64)(unsafe.Add(a, uint32(b)+2112))
	bw = base.I32_trunc_sat_f64_u(iV)
	if bw != 0 {
		goto aA
	}
	b5 = float64(0)
aB:
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = b5
	if bw == 0 {
		goto al
	}
	goto aj
aA:
	b5 = float64(1)
	goto aB
j:
	cD = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = cE
	goto ak
am:
	g9 = int32(*(*uint16)(unsafe.Add(a, uint32(by))))
	ha = 0
	hb = *(*int32)(unsafe.Add(a, _consts[0]))
	hc = *(*int32)(unsafe.Add(a, _consts[18]))
	hd = *(*int32)(unsafe.Add(a, uint32(hb+hc+I*24)+8))
	ap = hd + 8
	bz = v
	aq = g9
	ar = I
	goto an
l:
	aS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = aS
	goto m
ap:
	aw = e + at
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(aw+8))))
	if hi&4 == 0 {
		goto b
	}
	aR = int64(*(*uint8)(unsafe.Add(a, uint32(aw+9))))
	if aR == 5 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = aR
	hj = *(*int32)(unsafe.Add(a, uint32(aw+4)))
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = base.F64_convert_i32_u(hj)
	goto ar
aq:
	if h&4398046511104 != 0 {
		bC = b + 2160
		*(*int64)(unsafe.Add(a, uint32(bC)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bC))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto m
e:
	cY = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = cZ
	aU = int64(*(*uint8)(unsafe.Add(a, uint32(bA)+288)))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = aU
	i0 = *(*float64)(unsafe.Add(a, uint32(bA)+280))
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = i0
	if aU != 6 {
		goto aC
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = c1
	Fn1507(m, b+1824, b+1424)
	a = m.M
	aV = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	if 1 < uint64(aV+-1) {
		goto aD
	}
	b8 = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	b9 = float64(0)
	if base.F64_gt(b8, b9)|base.F64_lt(b8, b9) == 1 {
		goto F
	}
G:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = a1
	dj = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	dk = *(*int64)(unsafe.Add(a, uint32(l5)))
	dl = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = dj
	Fn1682(m, b+2160, b+1312, b+1296, b+1280)
	a = m.M
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	dn = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = do
aE:
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = dq
aF:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = ab
	dr = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = dr
	if 1 < uint64(ab+-1) {
		goto aG
	}
	ca = *(*float64)(unsafe.Add(a, uint32(b)+2000))
	cb = float64(0)
	if base.F64_gt(ca, cb)|base.F64_lt(ca, cb) == 1 {
		goto H
	}
n:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = ac
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = dw
	if 1 < uint64(ac+-1) {
		goto aH
	}
	cd = *(*float64)(unsafe.Add(a, uint32(b)+1984))
	ce = float64(0)
	if base.F64_gt(cd, ce)|base.F64_lt(cd, ce) != 1 {
		goto o
	}
aI:
	dB = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = dC
	a3 = 2
	hy = Fn2593(m, b+1216, 69456, 6)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = a3
	if hy != 0 {
		goto aJ
	}
	aG = float64(1)
aK:
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = aG
	a4 = a3
	X = aG
aL:
	cf = float64(0)
	if base.F64_gt(X, cf)|base.F64_lt(X, cf) != 1 {
		s = a4
		Y = X
		goto p
	}
aM:
	dD = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = dE
	hz = Fn2593(m, b+1184, 69472, 8)
	a = m.M
	if hz != 0 {
		goto aN
	}
	cg = float64(1)
aO:
	s = 2
	Y = cg
p:
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = s
	if 1 < uint64(s+-1) {
		goto aP
	}
	ch = *(*float64)(unsafe.Add(a, uint32(b)+1952))
	ci = float64(0)
	if base.F64_gt(ch, ci)|base.F64_lt(ch, ci) == 1 {
		goto I
	}
	goto b
at:
	if aT == 0 {
		goto b
	}
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = cX
	hn = Fn2487(m, b+1520)
	a = m.M
	if hn == 0 {
		goto b
	}
	goto e
aC:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = aZ
	Fn2612(m, b+1936, b+1504, 67040, 1467440)
	a = m.M
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	db = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = de
	df = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	dg = *(*int64)(unsafe.Add(a, uint32(l5)))
	dh = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = df
	Fn1689(m, b+2000, b+1488, b+1472, b+1456, b+1440)
	a = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	goto aF
F:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = aW
	Fn2612(m, b+2160, b+1392, 67040, 1082600)
	a = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	i1 = *(*float64)(unsafe.Add(a, uint32(b)+2160))
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = i1
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = c5
	aY = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = aY
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = da
	Fn1689(m, b+1984, b+1376, b+1360, b+1344, b+1328)
	a = m.M
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	goto aE
aD:
	if aV == 0 {
		goto G
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = c3
	ho = Fn2487(m, b+1408)
	a = m.M
	if ho == 0 {
		goto G
	}
	goto F
H:
	du = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = dv
	hv = Fn2593(m, b+1248, 68296, 3)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = 2
	if hv != 0 {
		goto aQ
	}
	cc = float64(1)
aR:
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = cc
	goto n
aG:
	if ab == 0 {
		goto n
	}
	ds = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = dt
	hu = Fn2487(m, b+1264)
	a = m.M
	if hu == 0 {
		goto n
	}
	goto H
aQ:
	cc = float64(0)
	goto aR
o:
	W = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	u = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = W
	if uint64(u+-1) < 2 {
		a4 = u
		X = W
		goto aL
	}
	if u != 0 {
		goto aS
	}
	s = 0
	Y = W
	goto p
aH:
	if ac == 0 {
		goto o
	}
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = dy
	hw = Fn2487(m, b+1232)
	a = m.M
	if hw != 0 {
		goto aI
	}
	goto o
aS:
	dz = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = dA
	hx = Fn2487(m, b+1200)
	a = m.M
	if hx == 0 {
		s = u
		Y = W
		goto p
	}
	goto aM
aJ:
	aG = float64(0)
	goto aK
aN:
	cg = float64(0)
	goto aO
I:
	dH = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = dI
	ad = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	z = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	if bB != 72 {
		goto aT
	}
	if ad != 1 {
		goto q
	}
	A = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	if base.F64_gt(A, float64(-1)) == 0 {
		goto J
	}
	if base.F64_lt(A, float64(4.294967296e+09)) == 0 {
		goto J
	}
	o = base.I32_trunc_sat_f64_u(A)
aU:
	if 2147483646 < uint32(o) {
		goto K
	}
	if base.F64_ne(A, base.F64_convert_i32_u(o)) != 0 {
		goto K
	}
	hB = *(*int32)(unsafe.Add(a, uint32(as)))
	if uint32(hB) <= uint32(o) {
		goto f
	}
	hC = *(*int32)(unsafe.Add(a, uint32(as)+8))
	if uint32(hC) <= uint32(o) {
		goto f
	}
	hD = *(*int32)(unsafe.Add(a, uint32(as)+4))
	i = *(*int64)(unsafe.Add(a, uint32(e+hD+o<<3)))
	if i == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(i) {
		goto aV
	}
	af = 1
	aH = base.F64_reinterpret_i64(i)
L:
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = af
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = aH
r:
	a6 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1944)))
	if base.I32_wrap_i64(ad) != 1 {
		goto aW
	}
	bF = base.I32_wrap_i64(a6)
	if bF == 72 {
		goto aX
	}
	if bF != 0 {
		goto aY
	}
	Fn2501(m, 42, 67560)
	a = m.M
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	if s == 0 {
		goto b
	}
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = dG
	hA = Fn2487(m, b+1168)
	a = m.M
	if hA == 0 {
		goto b
	}
	goto I
q:
	dW = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = dZ
	Fn1683(m, b+2160, b+1120, b+1104)
	a = m.M
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = d1
	goto r
aT:
	if bB&-129 != 67 {
		goto q
	}
	if ad != 1 {
		goto q
	}
	dQ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = dT
	Fn1086(m, b+2160, b+1152, b+1136)
	a = m.M
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	dU = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = dV
	goto r
J:
	if base.F64_gt(A, float64(0)) != 0 {
		goto aZ
	}
	bD = 0
a0:
	o = bD
	goto aU
aZ:
	bD = -1
	goto a0
K:
	dM = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = dP
	Fn1683(m, b+1920, b+1088, b+1072)
	a = m.M
	hF = m.ExcPending
	if hF != 0 {
		goto a
	}
	goto r
f:
	*(*float64)(unsafe.Add(a, uint32(b)+1808)) = base.F64_convert_i32_u(an)
	a5 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = a5
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = dK
	Fn1583(m, b+2160, b+1056, o)
	a = m.M
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
	dL = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	i3 = *(*float64)(unsafe.Add(a, uint32(b)+2160))
	af = dL
	aH = i3
	goto L
aV:
	if i&4398046511104 == 0 {
		goto a1
	}
	bE = b + 2160
	*(*int64)(unsafe.Add(a, uint32(bE)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(bE))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	i2 = *(*float64)(unsafe.Add(a, uint32(b)+2160))
	ae = dJ
	cj = i2
a2:
	if base.I32_wrap_i64(ae) != 0 {
		af = ae
		aH = cj
		goto L
	}
	goto f
a1:
	ae = int64(uint64(i)>>43) & 255
	cj = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto a2
aW:
	if a6 == 0 {
		goto az
	}
	eg = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = el
	Fn1126(m, b+2160, b+1040, b+1024, b+1008)
	a = m.M
	hM = m.ExcPending
	if hM != 0 {
		goto a
	}
	goto b
aY:
	ea = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ef
	Fn1126(m, b+2160, b+928, b+912, b+896)
	a = m.M
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
	goto b
aX:
	i4 = *(*float64)(unsafe.Add(a, uint32(b)+1936))
	if base.F64_gt(z, float64(-1)) == 0 {
		goto M
	}
	if base.F64_lt(z, float64(4.294967296e+09)) == 0 {
		goto M
	}
	L = base.I32_trunc_sat_f64_u(z)
a3:
	if 2147483646 < uint32(L) {
		goto N
	}
	if base.F64_ne(z, base.F64_convert_i32_u(L)) != 0 {
		goto N
	}
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = d3
	Fn2578(m, base.I32_trunc_sat_f64_u(i4), L, b+944)
	a = m.M
	hJ = m.ExcPending
	if hJ != 0 {
		goto a
	}
	goto b
M:
	if base.F64_gt(z, float64(0)) != 0 {
		goto a4
	}
	bG = 0
a5:
	L = bG
	goto a3
a4:
	bG = -1
	goto a5
N:
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = d9
	Fn1126(m, b+2160, b+992, b+976, b+960)
	a = m.M
	hK = m.ExcPending
	if hK != 0 {
		goto a
	}
	goto b
au:
	if base.F64_gt(Z, float64(1)) == 0 {
		goto C
	}
	hP = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	P = Fn2481(m, hP, 72)
	a = m.M
	hQ = m.ExcPending
	if hQ != 0 {
		goto a
	}
	Q = d + P
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = P + 16
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(Q))) = bK
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = er
	Fn2575(m, P, bK, b+880)
	a = m.M
	hR = m.ExcPending
	if hR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = 1
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = base.F64_convert_i32_u(P)
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = g
	a7 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = g
	es = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = es
	Fn1361(m, b+1888, b+864, b+848, b+832)
	a = m.M
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	f = float64(0)
a6:
	et = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = eu
	a8 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = a8
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = f
	t = base.F64_add(f, float64(2))
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = t
	if base.F64_gt(t, float64(-1)) == 0 {
		goto O
	}
	if base.F64_lt(t, float64(4.294967296e+09)) == 0 {
		goto O
	}
	p = base.I32_trunc_sat_f64_u(t)
a7:
	if 2147483646 < uint32(p) {
		goto P
	}
	if base.F64_ne(t, base.F64_convert_i32_u(p)) != 0 {
		goto P
	}
	hT = *(*int32)(unsafe.Add(a, uint32(O)))
	if uint32(hT) <= uint32(p) {
		goto s
	}
	hU = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if uint32(hU) <= uint32(p) {
		goto s
	}
	hV = *(*int32)(unsafe.Add(a, uint32(O)+4))
	j = *(*int64)(unsafe.Add(a, uint32(d+hV+p<<3)))
	if j == 0 {
		goto s
	}
	if 18444492273895866367 < uint64(j) {
		goto a8
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = j
t:
	ba = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = ba
	eB = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = eB
	if base.I32_wrap_i64(ba) != 0 {
		goto a9
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = base.F64_convert_i32_u(bJ)
	bb = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bb
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = eC
	Fn1583(m, b+2032, b+784, p)
	a = m.M
	hX = m.ExcPending
	if hX != 0 {
		goto a
	}
a9:
	eD = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = eE
ba:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+2120))
	if bN == 72 {
		goto bb
	}
	if bN != 0 {
		goto bc
	}
	Fn2501(m, 42, 67560)
	a = m.M
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	eX = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = e0
	Fn1531(m, b+2160, b+656, 69488, b+640, 1053656, 1)
	a = m.M
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	goto C
O:
	if base.F64_gt(t, float64(0)) != 0 {
		goto be
	}
	bL = 0
bf:
	p = bL
	goto a7
be:
	bL = -1
	goto bf
s:
	a9 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = a9
	goto t
P:
	ev = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ey
	Fn1121(m, b+2160, b+816, b+800)
	a = m.M
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	ez = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = eA
	goto ba
a8:
	if j&4398046511104 != 0 {
		bM = b + 2160
		*(*int64)(unsafe.Add(a, uint32(bM)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bM))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto t
Q:
	cl = base.F64_add(f, float64(1))
	if base.F64_lt(cl, Z) != 0 {
		f = cl
		goto a6
	}
	goto bd
bc:
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = eU
	Fn1126(m, b+2160, b+704, b+688, b+672)
	a = m.M
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	eV = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = eW
	goto Q
bb:
	i6 = *(*float64)(unsafe.Add(a, uint32(b)+2112))
	if base.F64_gt(f, float64(-1)) == 0 {
		goto R
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto R
	}
	R = base.I32_trunc_sat_f64_u(f)
bg:
	if 2147483646 < uint32(R) {
		goto S
	}
	if base.F64_ne(f, base.F64_convert_i32_u(R)) != 0 {
		goto S
	}
	eF = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = eG
	Fn2578(m, base.I32_trunc_sat_f64_u(i6), R, b+720)
	a = m.M
	hZ = m.ExcPending
	if hZ != 0 {
		goto a
	}
	eH = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	i7 = *(*float64)(unsafe.Add(a, uint32(b)+2048))
	bc = eH
	ck = i7
bh:
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = bc
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = ck
	goto Q
R:
	if base.F64_gt(f, float64(0)) != 0 {
		goto bi
	}
	bO = 0
bj:
	R = bO
	goto bg
bi:
	bO = -1
	goto bj
S:
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = eN
	Fn1126(m, b+2160, b+768, b+752, b+736)
	a = m.M
	h0 = m.ExcPending
	if h0 != 0 {
		goto a
	}
	eO = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	i8 = *(*float64)(unsafe.Add(a, uint32(b)+2160))
	bc = eO
	ck = i8
	goto bh
bk:
	Fn2501(m, 42, 67560)
	a = m.M
	iS = m.ExcPending
	if iS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	e3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = e4
	Fn2612(m, b+2160, b+576, 69760, 1082672)
	a = m.M
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = ag
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = e5
	if 1 < uint64(ag+-1) {
		goto bl
	}
	co = *(*float64)(unsafe.Add(a, uint32(b)+2112))
	cp = float64(0)
	if base.F64_gt(co, cp)|base.F64_lt(co, cp) == 1 {
		goto T
	}
	goto d
av:
	if bd == 0 {
		goto d
	}
	e1 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = e2
	h3 = Fn2487(m, b+592)
	a = m.M
	if h3 == 0 {
		goto d
	}
	goto D
T:
	e8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = e9
	Fn2612(m, b+2160, b+544, 69760, 1082744)
	a = m.M
	h6 = m.ExcPending
	if h6 != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = E
	ah = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = ah
	be = E & 4294967295
	if be != 7 {
		T = 0
		goto u
	}
	i9 = *(*float64)(unsafe.Add(a, uint32(b)+2080))
	w = base.I32_trunc_sat_f64_u(i9)
	bP = d + w
	S = int32(*(*uint16)(unsafe.Add(a, uint32(bP)+6)))
	if S == 0 {
		T = w
		goto u
	}
	fa = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = fb
	h7 = Fn1158(m, b+528)
	a = m.M
	h8 = m.ExcPending
	if h8 != 0 {
		goto a
	}
	if h7 != 0 {
		T = w
		goto u
	}
	h9 = 0
	ia = *(*int32)(unsafe.Add(a, _consts[0]))
	ib = *(*int32)(unsafe.Add(a, _consts[18]))
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(ia+ib+S*24)+22)))
	if ic == 0 {
		goto bm
	}
	T = w
u:
	fc = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = fd
	Fn1005(m, b+2160, b+512)
	a = m.M
	id = m.ExcPending
	if id != 0 {
		goto a
	}
	fe = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = ff
	ja = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	ie = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(ja))))
	ax = ie
	bQ = N
	bR = T
	ay = 65536
bn:
	il = *(*int32)(unsafe.Add(a, _consts[19]))
	if ax == 0 {
		goto d
	}
	az = d
	U = 0
	x = bQ + d + 4
bo:
	if ay != 65536 {
		goto bp
	}
	jb = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	aA = d + base.I32_trunc_sat_f64_u(jb)
	im = *(*int32)(unsafe.Add(a, uint32(aA)))
	if uint32(im) <= uint32(U) {
		goto v
	}
	in = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	if uint32(in) <= uint32(U) {
		goto v
	}
	io = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	k = *(*int64)(unsafe.Add(a, uint32(az+io)))
	if k == 0 {
		goto v
	}
	if 18444492273895866367 < uint64(k) {
		goto bq
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = k
w:
	fg = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = fh
br:
	ir = int32(*(*uint16)(unsafe.Add(a, uint32(d+bR)+6)))
	if ay == ir {
		goto g
	}
	if be != 7 {
		goto bs
	}
	is = *(*int32)(unsafe.Add(a, _consts[19]))
	if is == il {
		goto g
	}
bs:
	fi = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = fl
	Fn1523(m, b+1728, b+496, b+480)
	a = m.M
	it = m.ExcPending
	if it != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	if 1 < uint64(bh+-1) {
		goto bt
	}
	cq = *(*float64)(unsafe.Add(a, uint32(b)+1728))
	cr = float64(0)
	if base.F64_gt(cq, cr)|base.F64_lt(cq, cr) == 1 {
		goto g
	}
c:
	b4 = U + 1
	if ax != b4 {
		az = az + 8
		U = b4
		x = x + 12
		goto bo
	}
	goto d
bl:
	if ag == 0 {
		goto d
	}
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = e7
	h5 = Fn2487(m, b+560)
	a = m.M
	if h5 == 0 {
		goto d
	}
	goto T
bm:
	ig = int32(*(*uint16)(unsafe.Add(a, uint32(bP))))
	ih = 0
	ii = *(*int32)(unsafe.Add(a, _consts[0]))
	ij = *(*int32)(unsafe.Add(a, _consts[18]))
	ik = *(*int32)(unsafe.Add(a, uint32(ii+ij+S*24)+8))
	ax = ig
	bQ = ik + 8
	bR = w
	ay = S
	goto bn
v:
	bg = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = bg
	goto w
bp:
	bT = 4
	ip = int32(*(*uint8)(unsafe.Add(a, uint32(x+bT))))
	if ip&bT == 0 {
		goto c
	}
	bf = int64(*(*uint8)(unsafe.Add(a, uint32(x+5))))
	if bf == 5 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = bf
	iq = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*float64)(unsafe.Add(a, uint32(b)+2048)) = base.F64_convert_i32_u(iq)
	goto br
bq:
	if k&4398046511104 != 0 {
		bS = b + 2160
		*(*int64)(unsafe.Add(a, uint32(bS)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bS))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto w
g:
	fo = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = fp
	bU = *(*int32)(unsafe.Add(a, uint32(b)+2136))
	if bU != 72 {
		goto bu
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	if bi != 1 {
		al = bi
		goto x
	}
	B = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	if base.F64_gt(B, float64(-1)) == 0 {
		goto U
	}
	if base.F64_lt(B, float64(4.294967296e+09)) == 0 {
		goto U
	}
	q = base.I32_trunc_sat_f64_u(B)
bv:
	if 2147483646 < uint32(q) {
		goto V
	}
	if base.F64_ne(B, base.F64_convert_i32_u(q)) != 0 {
		goto V
	}
	jc = *(*float64)(unsafe.Add(a, uint32(b)+2128))
	bW = base.I32_trunc_sat_f64_u(jc)
	aB = d + bW
	iv = *(*int32)(unsafe.Add(a, uint32(aB)))
	if uint32(iv) <= uint32(q) {
		goto h
	}
	iw = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	if uint32(iw) <= uint32(q) {
		goto h
	}
	ix = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	l = *(*int64)(unsafe.Add(a, uint32(d+ix+q<<3)))
	if l == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(l) {
		goto bw
	}
	aj = 1
	aI = base.F64_reinterpret_i64(l)
W:
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = aj
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = aI
	y = 1
y:
	iC = *(*int32)(unsafe.Add(a, uint32(b)+2040))
	if iC != 0 {
		goto c
	}
	jf = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	if base.I32_trunc_sat_f64_u(jf) != 0 {
		goto c
	}
	fL = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = fO
	bY = *(*int32)(unsafe.Add(a, uint32(b)+1912))
	if bY != 72 {
		goto bx
	}
	if y == 0 {
		goto X
	}
	C = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	if base.F64_gt(C, float64(-1)) == 0 {
		goto Y
	}
	if base.F64_lt(C, float64(4.294967296e+09)) == 0 {
		goto Y
	}
	r = base.I32_trunc_sat_f64_u(C)
by:
	if 2147483646 < uint32(r) {
		goto Z
	}
	if base.F64_ne(C, base.F64_convert_i32_u(r)) != 0 {
		goto Z
	}
	jg = *(*float64)(unsafe.Add(a, uint32(b)+1904))
	b0 = base.I32_trunc_sat_f64_u(jg)
	aC = d + b0
	iD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if uint32(iD) <= uint32(r) {
		goto z
	}
	iE = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	if uint32(iE) <= uint32(r) {
		goto z
	}
	iF = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	n = *(*int64)(unsafe.Add(a, uint32(d+iF+r<<3)))
	if n == 0 {
		goto z
	}
	if 18444492273895866367 < uint64(n) {
		goto bz
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = n
A:
	bl = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = bl
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = f7
	if base.I32_wrap_i64(bl) != 0 {
		goto bA
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_u(b0)
	bm = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bm
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = f8
	Fn1583(m, b+1968, b+240, r)
	a = m.M
	iJ = m.ExcPending
	if iJ != 0 {
		goto a
	}
bA:
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = ga
B:
	bn = int64(*(*uint32)(unsafe.Add(a, uint32(b)+2024)))
	iK = *(*int32)(unsafe.Add(a, uint32(b)+2008))
	if iK != 1 {
		goto bB
	}
	b2 = base.I32_wrap_i64(bn)
	if b2 == 72 {
		goto bC
	}
	if b2 != 0 {
		goto bD
	}
	Fn2501(m, 42, 67560)
	a = m.M
	iL = m.ExcPending
	if iL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bt:
	if bh == 0 {
		goto c
	}
	fm = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = fn
	iu = Fn2487(m, b+464)
	a = m.M
	if iu == 0 {
		goto c
	}
	goto g
x:
	fF = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = fI
	Fn1683(m, b+2160, b+416, b+400)
	a = m.M
	iB = m.ExcPending
	if iB != 0 {
		goto a
	}
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = fK
	y = base.B2i32(al == 1)
	goto y
bu:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	if bU&-129 != 67 {
		al = ak
		goto x
	}
	if ak != 1 {
		al = ak
		goto x
	}
	fz = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = fC
	Fn1086(m, b+2160, b+448, b+432)
	a = m.M
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
	fD = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = fE
	y = 1
	goto y
U:
	if base.F64_gt(B, float64(0)) != 0 {
		goto bE
	}
	bV = 0
bF:
	q = bV
	goto bv
bE:
	bV = -1
	goto bF
V:
	ft = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = fw
	Fn1683(m, b+2160, b+384, b+368)
	a = m.M
	iz = m.ExcPending
	if iz != 0 {
		goto a
	}
	fx = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = fy
	y = 1
	goto y
h:
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = base.F64_convert_i32_u(bW)
	bj = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bj
	fr = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = fr
	Fn1583(m, b+2160, b+352, q)
	a = m.M
	iy = m.ExcPending
	if iy != 0 {
		goto a
	}
	fs = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	je = *(*float64)(unsafe.Add(a, uint32(b)+2160))
	aj = fs
	aI = je
	goto W
bw:
	if l&4398046511104 == 0 {
		goto bG
	}
	bX = b + 2160
	*(*int64)(unsafe.Add(a, uint32(bX)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(bX))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
	fq = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	jd = *(*float64)(unsafe.Add(a, uint32(b)+2160))
	ai = fq
	cs = jd
bH:
	if base.I32_wrap_i64(ai) != 0 {
		aj = ai
		aI = cs
		goto W
	}
	goto h
bG:
	ai = int64(uint64(l)>>43) & 255
	cs = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto bH
z:
	bk = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = bk
	goto A
X:
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = f4
	Fn1683(m, b+2160, b+304, b+288)
	a = m.M
	iI = m.ExcPending
	if iI != 0 {
		goto a
	}
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = f6
	goto B
bx:
	if base.B2i32(bY&-129 == 67)&y != 1 {
		goto X
	}
	fV = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = fY
	Fn1086(m, b+2160, b+336, b+320)
	a = m.M
	iH = m.ExcPending
	if iH != 0 {
		goto a
	}
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = f0
	goto B
Y:
	if base.F64_gt(C, float64(0)) != 0 {
		goto bI
	}
	bZ = 0
bJ:
	r = bZ
	goto by
bI:
	bZ = -1
	goto bJ
Z:
	fP = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = fS
	Fn1683(m, b+2160, b+272, b+256)
	a = m.M
	iG = m.ExcPending
	if iG != 0 {
		goto a
	}
	fT = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = fU
	goto B
bz:
	if n&4398046511104 != 0 {
		b1 = b + 2160
		*(*int64)(unsafe.Add(a, uint32(b1)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(b1))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto A
bB:
	if bn == 0 {
		goto bk
	}
	gu = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = gz
	Fn1126(m, b+2160, b+224, b+208, b+192)
	a = m.M
	iP = m.ExcPending
	if iP != 0 {
		goto a
	}
	gA = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = gA
	jk = *(*float64)(unsafe.Add(a, uint32(b)+2160))
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = jk
	goto c
aa:
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = bo
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = ct
	goto c
bD:
	gm = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gs
	Fn1126(m, b+2160, b+112, b+96, b+80)
	a = m.M
	iO = m.ExcPending
	if iO != 0 {
		goto a
	}
	gt = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	jj = *(*float64)(unsafe.Add(a, uint32(b)+2160))
	bo = gt
	ct = jj
	goto aa
bC:
	jh = *(*float64)(unsafe.Add(a, uint32(b)+2016))
	D = *(*float64)(unsafe.Add(a, uint32(b)+2000))
	if base.F64_gt(D, float64(-1)) == 0 {
		goto ab
	}
	if base.F64_lt(D, float64(4.294967296e+09)) == 0 {
		goto ab
	}
	V = base.I32_trunc_sat_f64_u(D)
bK:
	if 2147483646 < uint32(V) {
		goto ac
	}
	if base.F64_ne(D, base.F64_convert_i32_u(V)) != 0 {
		goto ac
	}
	gb = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gc
	Fn2578(m, base.I32_trunc_sat_f64_u(jh), V, b+128)
	a = m.M
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
	gd = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = ge
bL:
	gl = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	ji = *(*float64)(unsafe.Add(a, uint32(b)+1952))
	bo = gl
	ct = ji
	goto aa
ab:
	if base.F64_gt(D, float64(0)) != 0 {
		goto bM
	}
	b3 = 0
bN:
	V = b3
	goto bK
bM:
	b3 = -1
	goto bN
ac:
	gf = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = gk
	Fn1126(m, b+1952, b+176, b+160, b+144)
	a = m.M
	iN = m.ExcPending
	if iN != 0 {
		goto a
	}
	goto bL
aw:
	gN = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gO
	goto ay
}
func Fn672(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var c, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, Z, aa, cG, cH int64
	var cI, cJ, ab, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, ac, cU, cV int64
	var cW, cX, cY, cZ, ad, ae, c0, c1, x, c2, c3, c4, af, c5, c6, ag int64
	var c7, c8, ah, ai, c9, da, db, dc, dd, de, df, dg, aj, ak, dh, di int64
	var dj, dk, y, z, al, am, dl, dm, an, ao, dn, do, dp, dq, dr, ds int64
	var dt, du, e, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH int64
	var dI, dJ, dK, dL, dM, ap, aq, dN, ar, dO, dP, dQ, dR, dS, as, dT int64
	var dU, at, au, dV, dW, dX, dY, dZ, d0, av, aw, ax, d1, d2, d3, ay int64
	var az, aA, d4, d5, d6, d7, d8, d9, aB, aC, aD, ea, eb, ec, aE, aF int64
	var ed, ee, aG, aH, aI, ef, eg, eh, ei, ej, ek, aJ, aK, aL, el, em int64
	var en, eo, ep, eq, er, es, et, aM, aN, aO, eu, ev, ew, aP, ex, ey int64
	var ez, eA, eB, eC, A, aQ, eD, eE, eF, eG, eH, eI, eJ, eK, aR, aS int64
	var aT, aU, eL, eM, eN, eO, B, aV, eP, eQ, eR, eS, eT, eU, eV, h int64
	var aW, eW, eX, eY, eZ, e0, e1, e2, e3, C, D, aX, aY, e4, e5, e6 int64
	var e7, e8, e9, aZ, a0, fa, fb, fc, l, a1, fd, fe, ff, fg, fh, fi int64
	var fj, fk, E, F, a2, a3, fl, fm, fn, fo, fp, fq, a4, a5, fr, fs int64
	var ft, t, fu, fv, fw, a6, fx, fy, fz, fA, fB, fC, fD, fE, fF, fG int64
	var fH, fI, fJ, a7, a8, a9, ba, fK, fL, fM, fN, fO, fP, fQ, fR, bb int64
	var bc, bd, be, fS, fT, fU, fV, G, H, fW, bf, fX, fY, fZ, n, f0 int64
	var f1, f2, f3, f4, f5, f6, f7, I, J, bg, bh, f8, f9, ga, gb, K int64
	var L, gc, bi, gd, ge, gf, o, gg, gh, gi, gj, bj, gk, gl, gm, gn int64
	var gp, gq, N, O, bk, bl, gr, gs, bm, gt, gu, gv, gw, gx, gy, P int64
	var Q, bn, bo, gz, gA, bp, gB, gC, gD, gE, bq, br, gF, gG, gH, gI int64
	var gJ, gK, gL, gM, bs, bt, bu, gN, gO, gP, bv, gQ, gR, gS, gT, gU int64
	var gV, bw, bx int64
	var gW, b, u, by, gX, gY, gZ, g0, bz, bA, g1, g2, g3, g4, g5, g6 int32
	var g7, g8, g9, ha, bB, hb, hc, R, hd, he, hf, hg, hh, hi, bC, bD int32
	var hj, S, bE, bF, f, bG, T, hk, hl, hm, bH, hn, ho, hp, hq, hr int32
	var v, g, hs, ht, hu, bI, hv, hw, bJ, hx, hy, hz, hA, hB, bK, hC int32
	var hD, hE, hF, hG, hH, hI, hJ, hK, hL, hM, hN, bL, bM, hO, hP, hQ int32
	var hR, hS, bN, hT, hU, bO, bP, hV, hW, hX, hY, hZ, bQ, bR, h0, h1 int32
	var h2, h3, h4, p, i, h5, d, bS, bT, h6, w, h7, h8, bU, bV, h9 int32
	var ia, ib, ic, id, bW, bX, ie, ig, ih, ii, ij, bY, bZ, ik, il, im int32
	var in, io, ip, iq, ir, is, it, iu, iv, iw, ix, iy int32
	var iz, b0, b1, b2, b3, b4, b5, iA, iB, b6, b7, j, iC, b8, b9, iD float64
	var iE, ca, cb, iF, iG, iH, iI, cc, cd, U, ce, V, iJ, iK, k, cf float64
	var cg, iL, iM, q, ch, ci, iN, iO, W, iP, iQ, iR, iS, cj, ck, X float64
	var cl, iT, iU, r, Y, cm, iV, iW, s, cn, co, cp, cq, cr, cs, iX float64
	var ct, cu, iY float64
	c = 0
	gW = m.G0
	b = gW - 2768
	m.G0 = b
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
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = c
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	by = u + l1
y:
	cv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = cw
	Fn2612(m, b+2752, b+2080, 72672, 1451672)
	a = m.M
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	if cx != 1 {
		goto g
	}
	iz = *(*float64)(unsafe.Add(a, uint32(b)+2752))
	if base.F64_ne(iz, float64(1)) != 0 {
		goto g
	}
	cy = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = cB
	Fn2612(m, b+2704, b+2064, 94288, 1451744)
	a = m.M
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = cD
	Fn1699(m, b+2688, b+2048)
	a = m.M
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	cE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = cF
	Fn1699(m, b+2512, b+2032)
	a = m.M
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	b0 = *(*float64)(unsafe.Add(a, uint32(b)+2688))
	Z = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	b1 = *(*float64)(unsafe.Add(a, uint32(b)+2512))
	aa = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	if aa != 1 {
		goto P
	}
	if Z != 1 {
		goto h
	}
	if base.F64_eq(b0, b1) != 0 {
		goto i
	}
h:
	ab = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(ab+-1) {
		goto Q
	}
	b2 = *(*float64)(unsafe.Add(a, uint32(l5)))
	b3 = float64(0)
	if base.F64_gt(b2, b3)|base.F64_lt(b2, b3) != 1 {
		goto j
	}
b:
	gU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gV
	Fn2612(m, b+2752, b+16, 97008, 1454192)
	a = m.M
	iw = m.ExcPending
	if iw != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = bx
	*(*int64)(unsafe.Add(a, uint32(b))) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bw
	Fn638(m, l2, b)
	a = m.M
	ix = m.ExcPending
	if ix != 0 {
		goto a
	}
	iy = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if iy != 7 {
		goto y
	}
	iY = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(iY) != 0 {
		goto y
	}
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
f:
	m.G0 = b + 2768
	return
a:
	return
i:
	ac = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(ac+-1) {
		goto R
	}
	b4 = *(*float64)(unsafe.Add(a, uint32(l5)))
	b5 = float64(0)
	if base.F64_gt(b4, b5)|base.F64_lt(b4, b5) != 1 {
		goto k
	}
S:
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = base.F64_convert_i32_u(l1)
	S = int32(*(*uint8)(unsafe.Add(a, uint32(by)+784)))
	j = *(*float64)(unsafe.Add(a, uint32(by)+776))
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = base.I64_extend_i32_u(S) & 255
	bE = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bE != 72 {
		goto T
	}
	if S&255 != 1 {
		goto l
	}
	if base.F64_gt(j, float64(-1)) == 0 {
		goto z
	}
	if base.F64_lt(j, float64(4.294967296e+09)) == 0 {
		goto z
	}
	f = base.I32_trunc_sat_f64_u(j)
U:
	if 2147483646 < uint32(f) {
		goto A
	}
	if base.F64_ne(j, base.F64_convert_i32_u(f)) != 0 {
		goto A
	}
	iC = *(*float64)(unsafe.Add(a, uint32(l2)))
	bG = base.I32_trunc_sat_f64_u(iC)
	T = u + bG
	hk = *(*int32)(unsafe.Add(a, uint32(T)))
	if uint32(hk) <= uint32(f) {
		goto m
	}
	hl = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if uint32(hl) <= uint32(f) {
		goto m
	}
	hm = *(*int32)(unsafe.Add(a, uint32(T)+4))
	e = *(*int64)(unsafe.Add(a, uint32(u+hm+f<<3)))
	if e == 0 {
		goto m
	}
	if 18444492273895866367 < uint64(e) {
		goto V
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = e
n:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = aq
	dN = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = dN
	if base.I32_wrap_i64(aq) != 0 {
		goto W
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = base.F64_convert_i32_u(bG)
	ar = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = ar
	dO = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = dO
	Fn1583(m, b+2752, b+1872, f)
	a = m.M
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	dP = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = dQ
W:
	dR = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = dS
o:
	as = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	if 1 < uint64(as+-1) {
		goto X
	}
	b8 = *(*float64)(unsafe.Add(a, uint32(b)+2624))
	b9 = float64(0)
	if base.F64_gt(b8, b9)|base.F64_lt(b8, b9) != 1 {
		goto p
	}
	goto b
P:
	bz = base.I32_wrap_i64(Z)
	bA = base.I32_wrap_i64(aa)
	if bA&-129 != 67 {
		goto Y
	}
	if bz&-129 == 67 {
		goto Z
	}
Y:
	if bA != bz {
		goto h
	}
	if base.I32_trunc_sat_f64_u(b0) != base.I32_trunc_sat_f64_u(b1) {
		goto h
	}
	goto i
Z:
	cG = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = cJ
	g1 = Fn2594(m, b+2016, b+2000)
	a = m.M
	if g1 != 0 {
		goto i
	}
	goto h
j:
	cM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cN
	Fn2612(m, b+2672, b+80, 94288, 1451816)
	a = m.M
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	cO = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cP
	g4 = Fn2593(m, b+64, 109808, 5)
	a = m.M
	if g4 == 0 {
		goto g
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cR
	Fn2612(m, b+2656, b+48, 68448, 1451888)
	a = m.M
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	cS = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cT
	g6 = Fn2593(m, b+32, 92728, 6)
	a = m.M
	if g6 != 0 {
		goto b
	}
	goto g
Q:
	if ab == 0 {
		goto j
	}
	cK = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cL
	g2 = Fn2487(m, b+96)
	a = m.M
	if g2 != 0 {
		goto b
	}
	goto j
k:
	cW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cX
	g8 = Fn2593(m, b+368, 30872, 5)
	a = m.M
	if g8 == 0 {
		goto B
	}
	cY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cZ
	Fn2612(m, b+2752, b+352, 68448, 1451960)
	a = m.M
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ad
	ha = Fn2593(m, b+336, 92728, 6)
	a = m.M
	if ha == 0 {
		goto B
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c1
	bB = 320
	Fn2612(m, b+2752, b+bB, bB, 1452032)
	a = m.M
	hb = m.ExcPending
	if hb != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = x
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = c2
	if x == 0 {
		goto aa
	}
	if x != 7 {
		goto C
	}
	iA = *(*float64)(unsafe.Add(a, uint32(b)+2672))
	if base.I32_trunc_sat_f64_u(iA) != 0 {
		goto C
	}
aa:
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = 0
ab:
	dd = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dg
	Fn2612(m, b+2752, b+224, 68448, 1452176)
	a = m.M
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aj
	hg = Fn2593(m, b+208, 92728, 6)
	a = m.M
	if hg == 0 {
		goto b
	}
	dh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dk
	Fn2612(m, b+2752, b+192, 95928, 1452248)
	a = m.M
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = z
	al = 4644337115725824000
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = al
	am = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = y
	dl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dl
	Fn1682(m, b+2464, b+176, b+160, b+144)
	a = m.M
	hi = m.ExcPending
	if hi != 0 {
		goto a
	}
	b6 = *(*float64)(unsafe.Add(a, uint32(b)+2464))
	an = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	b7 = *(*float64)(unsafe.Add(a, uint32(b)+2640))
	ao = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	if ao != 1 {
		goto ac
	}
	if an != 1 {
		goto b
	}
	if base.F64_eq(b6, b7) != 0 {
		goto q
	}
	goto b
R:
	if ac == 0 {
		goto k
	}
	cU = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = cV
	g7 = Fn2487(m, b+1984)
	a = m.M
	if g7 != 0 {
		goto S
	}
	goto k
B:
	dt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = du
	goto f
C:
	c3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c4
	Fn2612(m, b+2624, b+304, 320, 1452104)
	a = m.M
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+2632))
	if R < 6 {
		goto r
	}
	iB = *(*float64)(unsafe.Add(a, uint32(b)+2624))
	if base.B2i32(R == 7)&base.B2i32(base.I32_trunc_sat_f64_u(iB) == 0) != 0 {
		goto r
	}
	if R|128 == 195 {
		goto r
	}
	af = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = af
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c6
	ag = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = af
	Fn1127(m, b+2608, b+288, b+272)
	a = m.M
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
ad:
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = ah
	ai = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ai
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = da
	Fn1168(m, b+2752, b+256, b+240)
	a = m.M
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	db = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = dc
	goto ab
r:
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = c8
	goto ad
q:
	dr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ds
	goto f
ac:
	bC = base.I32_wrap_i64(an)
	bD = base.I32_wrap_i64(ao)
	if bD&-129 != 67 {
		goto ae
	}
	if bC&-129 == 67 {
		goto af
	}
ae:
	if bD != bC {
		goto b
	}
	if base.I32_trunc_sat_f64_u(b6) == base.I32_trunc_sat_f64_u(b7) {
		goto q
	}
	goto b
af:
	dn = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dq
	hj = Fn2594(m, b+128, b+112)
	a = m.M
	if hj == 0 {
		goto b
	}
	goto q
m:
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = ap
	goto n
l:
	dH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = dK
	Fn1683(m, b+2752, b+1936, b+1920)
	a = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	dL = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = dM
	goto o
T:
	if bE&-129 != 67 {
		goto l
	}
	if S&255 != 1 {
		goto l
	}
	dB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = dE
	Fn1086(m, b+2752, b+1968, b+1952)
	a = m.M
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	dF = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = dG
	goto o
z:
	if base.F64_gt(j, float64(0)) != 0 {
		goto ag
	}
	bF = 0
ah:
	f = bF
	goto U
ag:
	bF = -1
	goto ah
A:
	dv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = dy
	Fn1683(m, b+2752, b+1904, b+1888)
	a = m.M
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	dz = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = dA
	goto o
V:
	if e&4398046511104 != 0 {
		bH = b + 2752
		*(*int64)(unsafe.Add(a, uint32(bH)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bH))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto n
p:
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v|128 != 195 {
		goto e
	}
	iD = *(*float64)(unsafe.Add(a, uint32(l3)))
	g = u + base.I32_trunc_sat_f64_u(iD)
	hs = *(*int32)(unsafe.Add(a, uint32(g)))
	switch hs + -4 {
	case 0:
		goto ai
	case 1:
		goto aj
	case 2:
		goto ak
	default:
	}
e:
	gH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gI
	goto f
X:
	if as == 0 {
		goto p
	}
	dT = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = dU
	hr = Fn2487(m, b+1856)
	a = m.M
	if hr != 0 {
		goto b
	}
	goto p
al:
	gJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = gM
	Fn2612(m, b+2752, b+448, 97112, 1452320)
	a = m.M
	it = m.ExcPending
	if it != 0 {
		goto a
	}
	iX = *(*float64)(unsafe.Add(a, uint32(b)+2752))
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = iX
	bs = 4681462125837680640
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = bs
	bt = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bu
	gN = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	gP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = gP
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = gO
	Fn1682(m, b+2352, b+432, b+416, b+400)
	a = m.M
	iu = m.ExcPending
	if iu != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	if 1 < uint64(bv+-1) {
		goto am
	}
	ct = *(*float64)(unsafe.Add(a, uint32(b)+2352))
	cu = float64(0)
	if base.F64_gt(ct, cu)|base.F64_lt(ct, cu) != 1 {
		goto b
	}
D:
	gS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gT
	goto f
an:
	bq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = bq
	br = 4680791973500551168
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = br
	gF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = gG
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bq
	is = Fn2594(m, b+480, b+464)
	a = m.M
	if is != 0 {
		goto al
	}
	goto e
E:
	cj = *(*float64)(unsafe.Add(a, uint32(b)+2640))
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	ck = *(*float64)(unsafe.Add(a, uint32(b)+2592))
	ba = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	if ba != 1 {
		goto ao
	}
	if a9 != 1 {
		goto c
	}
	if base.F64_eq(cj, ck) != 0 {
		goto s
	}
c:
	bj = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	if 1 < uint64(bj+-1) {
		goto ap
	}
	cn = *(*float64)(unsafe.Add(a, uint32(b)+2640))
	co = float64(0)
	if base.F64_gt(cn, co)|base.F64_lt(cn, co) == 1 {
		goto F
	}
d:
	gD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gE
	goto f
G:
	fI = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = fJ
	Fn2612(m, b+2752, b+1728, 88248, 1453544)
	a = m.M
	h8 = m.ExcPending
	if h8 != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = a7
	goto E
t:
	fG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fH
	goto f
aq:
	if ay == 0 {
		goto t
	}
	fE = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = fF
	h7 = Fn2487(m, b+1152)
	a = m.M
	if h7 != 0 {
		goto b
	}
	goto t
ar:
	aH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = aH
	aI = 4680792523256365056
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = aI
	ef = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = eg
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = aH
	hG = Fn2594(m, b+1136, b+1120)
	a = m.M
	if hG == 0 {
		goto e
	}
	eh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ek
	Fn2612(m, b+2752, b+1104, 95928, 1452392)
	a = m.M
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
	iH = *(*float64)(unsafe.Add(a, uint32(b)+2752))
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = iH
	aJ = 4680794722279620608
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = aJ
	aK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aL
	el = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = el
	em = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	en = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = en
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = em
	Fn1682(m, b+2640, b+1088, b+1072, b+1056)
	a = m.M
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	eo = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ep
	hJ = Fn2593(m, b+1040, 88200, 10)
	a = m.M
	if hJ == 0 {
		goto u
	}
	eq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = er
	es = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = es
	et = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = et
	Fn2612(m, b+2752, b+1024, 97112, 1452464)
	a = m.M
	hK = m.ExcPending
	if hK != 0 {
		goto a
	}
	iI = *(*float64)(unsafe.Add(a, uint32(b)+2752))
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = iI
	aM = 4681474220465586176
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = aM
	aN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aO
	eu = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ew = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ew
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ev
	Fn1682(m, b+2304, b+1008, b+992, b+976)
	a = m.M
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	if 1 < uint64(aP+-1) {
		goto as
	}
	cc = *(*float64)(unsafe.Add(a, uint32(b)+2304))
	cd = float64(0)
	if base.F64_gt(cc, cd)|base.F64_lt(cc, cd) == 1 {
		goto b
	}
u:
	ez = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = eC
	Fn2612(m, b+2752, b+944, 88160, 1452536)
	a = m.M
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	U = *(*float64)(unsafe.Add(a, uint32(b)+2752))
	A = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = U
	ce = *(*float64)(unsafe.Add(a, uint32(b)+2640))
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	if aQ != 1 {
		goto at
	}
	if A != 1 {
		goto b
	}
	if base.F64_ne(ce, U) != 0 {
		goto b
	}
H:
	eH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = eK
	Fn2612(m, b+2576, b+896, 95928, 1452608)
	a = m.M
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
	aR = 4680794172523806720
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = aR
	aS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aU
	eL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	eM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = eM
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = eL
	Fn1682(m, b+2544, b+880, b+864, b+848)
	a = m.M
	hQ = m.ExcPending
	if hQ != 0 {
		goto a
	}
	eN = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = eO
	Fn2612(m, b+2752, b+832, 88152, 1452680)
	a = m.M
	hR = m.ExcPending
	if hR != 0 {
		goto a
	}
	V = float64(0)
	B = 7
	aV = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	if aV == 0 {
		k = V
		h = B
		goto v
	}
	if aV != 7 {
		goto au
	}
	iJ = *(*float64)(unsafe.Add(a, uint32(b)+2752))
	if base.I32_trunc_sat_f64_u(iJ) == 0 {
		k = V
		h = B
		goto v
	}
au:
	eP = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = eQ
	Fn2612(m, b+2528, b+816, 88152, 1452752)
	a = m.M
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	eR = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = eS
	bN = 0
	hT = Fn2593(m, b+800, bN, bN)
	a = m.M
	if hT != 0 {
		k = V
		h = B
		goto v
	}
	eT = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = eU
	Fn2612(m, b+2752, b+784, 88152, 1452824)
	a = m.M
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	eV = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	iK = *(*float64)(unsafe.Add(a, uint32(b)+2752))
	k = iK
	h = eV
v:
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = k
	cf = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	aW = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	if aW != 1 {
		goto av
	}
	if h != 1 {
		goto b
	}
	if base.F64_ne(cf, k) != 0 {
		goto b
	}
I:
	e0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = e3
	Fn2612(m, b+2752, b+736, 95928, 1452896)
	a = m.M
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = C
	aX = 4679937103209955328
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = aX
	aY = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = C
	e4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	e5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = e5
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = e4
	Fn1682(m, b+2752, b+720, b+704, b+688)
	a = m.M
	hX = m.ExcPending
	if hX != 0 {
		goto a
	}
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = e9
	Fn2612(m, b+2752, b+672, 72824, 1452968)
	a = m.M
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
	cg = float64(0)
	aZ = 7
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	if a0 == 0 {
		q = cg
		l = aZ
		goto J
	}
	if a0 != 7 {
		goto aw
	}
	iL = *(*float64)(unsafe.Add(a, uint32(b)+2752))
	if base.I32_trunc_sat_f64_u(iL) == 0 {
		q = cg
		l = aZ
		goto J
	}
aw:
	fa = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = fb
	Fn2612(m, b+2752, b+656, 72824, 1453040)
	a = m.M
	hZ = m.ExcPending
	if hZ != 0 {
		goto a
	}
	fc = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	iM = *(*float64)(unsafe.Add(a, uint32(b)+2752))
	q = iM
	l = fc
J:
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = q
	ch = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	if a1 != 1 {
		goto ax
	}
	if l != 1 {
		goto b
	}
	if base.F64_ne(ch, q) != 0 {
		goto b
	}
K:
	fh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = fk
	Fn2612(m, b+2752, b+608, 95928, 1453112)
	a = m.M
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = E
	a2 = 4680793073012178944
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = a2
	a3 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = E
	fl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	fm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = fm
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = fl
	Fn1682(m, b+2752, b+592, b+576, b+560)
	a = m.M
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	fn = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = fq
	Fn2612(m, b+2752, b+544, 88136, 1453184)
	a = m.M
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
	ci = float64(0)
	a4 = 7
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	if a5 == 0 {
		W = ci
		t = a4
		goto L
	}
	if a5 != 7 {
		goto ay
	}
	iN = *(*float64)(unsafe.Add(a, uint32(b)+2752))
	if base.I32_trunc_sat_f64_u(iN) == 0 {
		W = ci
		t = a4
		goto L
	}
ay:
	fr = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = fs
	Fn2612(m, b+2752, b+528, 88136, 1453256)
	a = m.M
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	ft = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	iO = *(*float64)(unsafe.Add(a, uint32(b)+2752))
	W = iO
	t = ft
L:
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = t
	fu = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = fv
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = t
	fw = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = fw
	p = b + 512
	i = b + 496
	h5 = m.G0
	d = h5 - 32
	m.G0 = d
	a6 = *(*int64)(unsafe.Add(a, uint32(p)+8))
	if a6 != 1 {
		goto az
	}
	fx = *(*int64)(unsafe.Add(a, uint32(i)+8))
	iP = *(*float64)(unsafe.Add(a, uint32(p)))
	iQ = *(*float64)(unsafe.Add(a, uint32(i)))
	w = base.B2i32(fx == 1) & base.F64_eq(iP, iQ)
w:
	m.G0 = d + 32
	if w == 0 {
		goto b
	}
	fC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fD
	goto f
ak:
	if v != 195 {
		goto aA
	}
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	bK = hA
aB:
	if bK != 115 {
		goto e
	}
	az = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = az
	aA = 4679754584279744512
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = aA
	d4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = d5
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = az
	hC = Fn2594(m, b+1840, b+1824)
	a = m.M
	if hC == 0 {
		goto e
	}
	d6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = d9
	Fn2612(m, b+2752, b+1808, 95928, 1453400)
	a = m.M
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	iF = *(*float64)(unsafe.Add(a, uint32(b)+2752))
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = iF
	aB = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = aB
	aC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = aC
	aD = 4680800769593573376
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = aB
	ea = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ec = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = ec
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = eb
	Fn1682(m, b+2752, b+1792, b+1776, b+1760)
	a = m.M
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = aE
	ed = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = ee
	Fn2612(m, b+2752, b+1744, 88248, 1453472)
	a = m.M
	hF = m.ExcPending
	if hF != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	if aG == 0 {
		goto aC
	}
	if aG != 7 {
		goto G
	}
	iG = *(*float64)(unsafe.Add(a, uint32(b)+2752))
	if base.I32_trunc_sat_f64_u(iG) != 0 {
		goto G
	}
aC:
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = 0
	goto E
aj:
	if v != 195 {
		goto aD
	}
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	bJ = hv
aE:
	if bJ != 115 {
		goto e
	}
	at = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = at
	au = 4679749636477419520
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = au
	dV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = dW
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = at
	hx = Fn2594(m, b+1248, b+1232)
	a = m.M
	if hx == 0 {
		goto e
	}
	dX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = d0
	Fn2612(m, b+2752, b+1216, 97112, 1453328)
	a = m.M
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
	iE = *(*float64)(unsafe.Add(a, uint32(b)+2752))
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = iE
	av = 4681474220465586176
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = av
	aw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ax
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	d3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = d3
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = d2
	Fn1682(m, b+2224, b+1200, b+1184, b+1168)
	a = m.M
	hz = m.ExcPending
	if hz != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	if 1 < uint64(ay+-1) {
		goto aq
	}
	ca = *(*float64)(unsafe.Add(a, uint32(b)+2224))
	cb = float64(0)
	if base.F64_gt(ca, cb)|base.F64_lt(ca, cb) == 1 {
		goto b
	}
	goto t
ai:
	if v != 195 {
		goto aF
	}
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	bI = ht
aG:
	switch bI&65535 + -108 {
	case 0:
		goto ar
	case 1:
		goto an
	default:
		goto e
	}
aF:
	hu = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	bI = hu
	goto aG
aD:
	hw = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	bJ = hw
	goto aE
aA:
	hB = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	bK = hB
	goto aB
as:
	if aP == 0 {
		goto u
	}
	ex = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ey
	hM = Fn2487(m, b+960)
	a = m.M
	if hM != 0 {
		goto b
	}
	goto u
at:
	bL = base.I32_wrap_i64(A)
	bM = base.I32_wrap_i64(aQ)
	if bM&-129 != 67 {
		goto aH
	}
	if bL&-129 == 67 {
		goto aI
	}
aH:
	if bM != bL {
		goto b
	}
	if base.I32_trunc_sat_f64_u(ce) != base.I32_trunc_sat_f64_u(U) {
		goto b
	}
	goto H
aI:
	eD = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = eG
	hO = Fn2594(m, b+928, b+912)
	a = m.M
	if hO == 0 {
		goto b
	}
	goto H
av:
	bO = base.I32_wrap_i64(h)
	bP = base.I32_wrap_i64(aW)
	if bP&-129 != 67 {
		goto aJ
	}
	if bO&-129 == 67 {
		goto aK
	}
aJ:
	if bP != bO {
		goto b
	}
	if base.I32_trunc_sat_f64_u(cf) != base.I32_trunc_sat_f64_u(k) {
		goto b
	}
	goto I
aK:
	eW = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = eZ
	hV = Fn2594(m, b+768, b+752)
	a = m.M
	if hV == 0 {
		goto b
	}
	goto I
ax:
	bQ = base.I32_wrap_i64(l)
	bR = base.I32_wrap_i64(a1)
	if bR&-129 != 67 {
		goto aL
	}
	if bQ&-129 == 67 {
		goto aM
	}
aL:
	if bR != bQ {
		goto b
	}
	if base.I32_trunc_sat_f64_u(ch) != base.I32_trunc_sat_f64_u(q) {
		goto b
	}
	goto K
aM:
	fd = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = fg
	h0 = Fn2594(m, b+640, b+624)
	a = m.M
	if h0 == 0 {
		goto b
	}
	goto K
az:
	bS = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bT = base.I32_wrap_i64(a6)
	if bT&-129 != 67 {
		goto aN
	}
	if bS&-129 == 67 {
		fy = *(*int64)(unsafe.Add(a, uint32(p)+8))
		*(*int64)(unsafe.Add(a, uint32(d)+24)) = fy
		fz = *(*int64)(unsafe.Add(a, uint32(p)))
		*(*int64)(unsafe.Add(a, uint32(d)+16)) = fz
		fA = *(*int64)(unsafe.Add(a, uint32(i)))
		*(*int64)(unsafe.Add(a, uint32(d))) = fA
		fB = *(*int64)(unsafe.Add(a, uint32(i)+8))
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = fB
		h6 = Fn2594(m, d+16, d)
		a = m.M
		w = h6
		goto w
	}
aN:
	if bT != bS {
		w = 0
		goto w
	}
	iR = *(*float64)(unsafe.Add(a, uint32(p)))
	iS = *(*float64)(unsafe.Add(a, uint32(i)))
	w = base.B2i32(base.I32_trunc_sat_f64_u(iR) == base.I32_trunc_sat_f64_u(iS))
	goto w
s:
	fO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = fR
	Fn2612(m, b+2560, b+1680, 95928, 1453616)
	a = m.M
	ia = m.ExcPending
	if ia != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = bc
	bd = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = bd
	be = 4679440123954200576
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = bb
	fS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	fT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = fT
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = fS
	Fn1682(m, b+2752, b+1664, b+1648, b+1632)
	a = m.M
	ib = m.ExcPending
	if ib != 0 {
		goto a
	}
	fU = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = fV
	G = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	X = *(*float64)(unsafe.Add(a, uint32(b)+2752))
	Fn2612(m, b+2752, b+1616, 68448, 1453688)
	a = m.M
	ic = m.ExcPending
	if ic != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = H
	fW = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = fW
	cl = float64(0)
	bf = 7
	if H == 0 {
		r = cl
		n = bf
		goto M
	}
	if H != 7 {
		goto aO
	}
	iT = *(*float64)(unsafe.Add(a, uint32(b)+2528))
	if base.I32_trunc_sat_f64_u(iT) == 0 {
		r = cl
		n = bf
		goto M
	}
aO:
	fX = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = fY
	Fn2612(m, b+2752, b+1600, 68448, 1453760)
	a = m.M
	id = m.ExcPending
	if id != 0 {
		goto a
	}
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	iU = *(*float64)(unsafe.Add(a, uint32(b)+2752))
	r = iU
	n = fZ
M:
	*(*float64)(unsafe.Add(a, uint32(b)+2736)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = G
	if G != 1 {
		goto aP
	}
	if n != 1 {
		goto c
	}
	if base.F64_eq(X, r) != 0 {
		goto x
	}
	goto c
ao:
	bU = base.I32_wrap_i64(a9)
	bV = base.I32_wrap_i64(ba)
	if bV&-129 != 67 {
		goto aQ
	}
	if bU&-129 == 67 {
		goto aR
	}
aQ:
	if bV != bU {
		goto c
	}
	if base.I32_trunc_sat_f64_u(cj) == base.I32_trunc_sat_f64_u(ck) {
		goto s
	}
	goto c
aR:
	fK = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = fN
	h9 = Fn2594(m, b+1712, b+1696)
	a = m.M
	if h9 == 0 {
		goto c
	}
	goto s
x:
	f4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = f7
	Fn2612(m, b+2752, b+1552, 95928, 1453832)
	a = m.M
	ig = m.ExcPending
	if ig != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = I
	bg = 4679937103209955328
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = bg
	bh = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = I
	f8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	f9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = f9
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = f8
	Fn1682(m, b+2752, b+1536, b+1520, b+1504)
	a = m.M
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
	ga = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = gb
	K = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	Y = *(*float64)(unsafe.Add(a, uint32(b)+2752))
	Fn2612(m, b+2752, b+1488, 72824, 1453904)
	a = m.M
	ii = m.ExcPending
	if ii != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = L
	gc = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = gc
	cm = float64(0)
	bi = 7
	if L == 0 {
		s = cm
		o = bi
		goto N
	}
	if L != 7 {
		goto aS
	}
	iV = *(*float64)(unsafe.Add(a, uint32(b)+2528))
	if base.I32_trunc_sat_f64_u(iV) == 0 {
		s = cm
		o = bi
		goto N
	}
aS:
	gd = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = ge
	Fn2612(m, b+2752, b+1472, 72824, 1453976)
	a = m.M
	ij = m.ExcPending
	if ij != 0 {
		goto a
	}
	gf = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	iW = *(*float64)(unsafe.Add(a, uint32(b)+2752))
	s = iW
	o = gf
N:
	*(*float64)(unsafe.Add(a, uint32(b)+2736)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = K
	if K != 1 {
		goto aT
	}
	if o != 1 {
		goto c
	}
	if base.F64_ne(Y, s) != 0 {
		goto c
	}
	goto d
aP:
	bW = base.I32_wrap_i64(n)
	bX = base.I32_wrap_i64(G)
	if bX&-129 != 67 {
		goto aU
	}
	if bW&-129 == 67 {
		goto aV
	}
aU:
	if bX != bW {
		goto c
	}
	if base.I32_trunc_sat_f64_u(X) == base.I32_trunc_sat_f64_u(r) {
		goto x
	}
	goto c
aV:
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = f3
	ie = Fn2594(m, b+1584, b+1568)
	a = m.M
	if ie == 0 {
		goto c
	}
	goto x
aT:
	bY = base.I32_wrap_i64(o)
	bZ = base.I32_wrap_i64(K)
	if bZ&-129 != 67 {
		goto aW
	}
	if bY&-129 == 67 {
		goto aX
	}
aW:
	if bZ != bY {
		goto c
	}
	if base.I32_trunc_sat_f64_u(Y) != base.I32_trunc_sat_f64_u(s) {
		goto c
	}
	goto d
aX:
	gg = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = gj
	ik = Fn2594(m, b+1456, b+1440)
	a = m.M
	if ik != 0 {
		goto d
	}
	goto c
F:
	gm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = gq
	Fn2612(m, b+2752, b+1408, 97112, 1454048)
	a = m.M
	im = m.ExcPending
	if im != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = O
	bk = 4680799670081945600
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = bk
	bl = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = N
	gr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	gs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = gs
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = gr
	Fn1682(m, b+2144, b+1392, b+1376, b+1360)
	a = m.M
	in = m.ExcPending
	if in != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	if 1 < uint64(bm+-1) {
		goto aY
	}
	cp = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	cq = float64(0)
	if base.F64_gt(cp, cq)|base.F64_lt(cp, cq) == 1 {
		goto O
	}
	goto d
ap:
	if bj == 0 {
		goto d
	}
	gk = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = gl
	il = Fn2487(m, b+1424)
	a = m.M
	if il == 0 {
		goto d
	}
	goto F
O:
	gv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = gy
	Fn2612(m, b+2752, b+1328, 97112, 1454120)
	a = m.M
	ip = m.ExcPending
	if ip != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = Q
	bn = 4681462125837680640
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = bn
	bo = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = P
	gz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	gA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = gA
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = gz
	Fn1682(m, b+2112, b+1312, b+1296, b+1280)
	a = m.M
	iq = m.ExcPending
	if iq != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	if 1 < uint64(bp+-1) {
		goto aZ
	}
	cr = *(*float64)(unsafe.Add(a, uint32(b)+2112))
	cs = float64(0)
	if base.F64_gt(cr, cs)|base.F64_lt(cr, cs) != 1 {
		goto b
	}
	goto d
aY:
	if bm == 0 {
		goto d
	}
	gt = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = gu
	io = Fn2487(m, b+1344)
	a = m.M
	if io == 0 {
		goto d
	}
	goto O
aZ:
	if bp == 0 {
		goto b
	}
	gB = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = gC
	ir = Fn2487(m, b+1264)
	a = m.M
	if ir == 0 {
		goto b
	}
	goto d
am:
	if bv == 0 {
		goto b
	}
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = gR
	iv = Fn2487(m, b+384)
	a = m.M
	if iv == 0 {
		goto b
	}
	goto D
	goto D
}
func Fn730(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) {
	a := m.M
	var f, O, P, bA, bB, t, bC, bD, Q, g, R, S, bE, bF, bG, bH int64
	var bI, bJ, bK, bL, bM, T, U, V, W, bN, bO, bP, bQ, bR, bS, bT int64
	var bU, bV, bW, j, bX, bY, bZ, b0, X, Y, b1, b2, Z, aa, b3, b4 int64
	var b5, b6, b7, b8, b9, ca, cb, cc, ab, ac, cd, ce, cf, cg, ch, ci int64
	var ad, ae, cj, ck, cl, cm, cn, co, cp, cq, af, ag, cr, cs, ah, ai int64
	var ct, cu, cv, cw, cx, cy, aj, ak, cz, cA, al, am, cB, cC, cD, cE int64
	var cF, cG, cH, cI, an, cJ, cK, ao, cL, cM, ap, aq, cN, cO, cP, cQ int64
	var cR, cS, cT, cU, cV, cW, u, cX, cY, cZ, c0, c1, c2, c3, v, w int64
	var ar, as, c4, c5, c6, c7, c8, c9, at, au, da, db, dc, dd, de, df int64
	var dg, dh, di, dj, av, aw, dk, dl, dm, dn, do, dp, dq, dr, ds, dt int64
	var du, dv, ax, dw, dx, dy, dz, dA, dB, dC, dD, ay, dE, dF, dG, dH int64
	var x, y, az, aA, dI, dJ, dK, dL, dM, dN, dO, dP, k, aB, z, dQ int64
	var dR, dS, dT, dU, aC, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5 int64
	var A, d6, d7, d8, d9, aD, h, aE, aF, ea, eb, ec, ed, ee, aG, ef int64
	var B, eg, eh, ei, ej, ek, el, em, en, eo, C, ep, eq, aH, i, aI int64
	var aJ, er, es, et, eu, ev, ew, ex, ey, ez, D, E, aK, aL, eA, eB int64
	var eC, eD, eE, eF, aM, aN, eG, eH, eI, eJ, eK, eL, aO, aP, eM, eN int64
	var eO, eP, eQ, eR, eS, eT, aQ int64
	var eU, b, eV, eW, p, l, eX, eY, c, aR, F, eZ, e0, e1, aS, aT int32
	var e2, e3, e4, e5, e6, e7, e8, aU, e9, fa, aV, fb, fc, aW, G, fd int32
	var fe, ff, fg, fh, H, fi, fj, aX, aY, aZ, fk, a0, I, fl, fm, fn int32
	var fo, a1, fp, fq, fr, fs, ft, fu, a2, fv, fw, a3, fx, fy, fz, fA int32
	var a4, fB, fC, a5, fD, fE, J, fF, fG, a6, fH, a7, n, fI, fJ, d int32
	var a8, K, fK, fL, fM, a9, fN, ba, fO, fP, fQ, q, fR, o, fS, fT int32
	var e, bb, L, fU, fV, fW, bc, bd, fX, fY, fZ, f0, f1, f2, N, f3 int32
	var f4, f5, f6, f7 int32
	var f8, f9, ga, be, bf, bg, gb, gc, r, s, bh, bi, gd, bj, bk, bl float64
	var bm, ge, gf, gg, bn, gh, bo, bp, bq, br, bs, bt, bu, gi, gj, bv float64
	var bw, bx, gk, by, gl, gm, bz, gn float64
	_, _ = e6, fk
	f = 0
	eU = m.G0
	b = eU - 1872
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = f
	eV = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if eV == 0 {
		goto G
	}
	O = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = O
	P = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = P
	bA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = O
	Fn1531(m, b+1856, b+1424, 320, b+1408, 1162088, 1)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	if t == 0 {
		goto c
	}
	if t != 7 {
		goto H
	}
	f8 = *(*float64)(unsafe.Add(a, uint32(l8)))
	if base.I32_trunc_sat_f64_u(f8) == 0 {
		goto c
	}
H:
	p = base.I32_wrap_i64(t)
	if p != 33 {
		goto I
	}
	bC = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = bD
	l = b + 1696
	eX = 0
	eY = m.G0
	c = eY - 48
	m.G0 = c
	aR = *(*int32)(unsafe.Add(a, _consts[0]))
	f9 = *(*float64)(unsafe.Add(a, uint32(b+1392)))
	F = aR + base.I32_trunc_sat_f64_u(f9)
	eZ = *(*int32)(unsafe.Add(a, uint32(F)))
	if eZ == eX {
		goto J
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if e0 != 0 {
		goto K
	}
J:
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = Q
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = Q
e:
	S = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = S
	bE = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bE
	aS = base.I32_wrap_i64(S)
	if aS == 33 {
		goto L
	}
	if aS != 6 {
		goto M
	}
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l))) = 4665034322607079424
r:
	m.G0 = c + 48
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = bI
	aT = Fn2593(m, b+1376, 7560, 8)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = 2
	if aT != 0 {
		goto N
	}
	be = float64(1)
O:
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = be
	if aT != 0 {
		goto c
	}
P:
	bR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = bU
	Fn1531(m, b+1840, b+1360, 68448, b+1344, 1162160, 1)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = bW
Q:
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	e6 = base.B2i32(j == 0)
	if j == 0 {
		goto s
	}
	bg = *(*float64)(unsafe.Add(a, uint32(l3)))
	if j != 7 {
		goto R
	}
	if base.I32_trunc_sat_f64_u(bg) == 0 {
		goto s
	}
R:
	bX = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = bY
	e7 = Fn2593(m, b+1264, 2784, 6)
	a = m.M
	if e7 == 0 {
		goto S
	}
	if j != 1 {
		goto t
	}
	if base.F64_ne(bg, float64(0)) != 0 {
		goto t
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = b0
	Fn2612(m, b+1680, b+1248, 4392, 1162304)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = X
	aU = 0
	e9 = Fn2593(m, b+1232, aU, aU)
	a = m.M
	if e9 != 0 {
		goto T
	}
t:
	b1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = b2
	Fn2612(m, b+1680, b+1216, 4392, 1162376)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = Z
	b3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = b4
	aV = Fn2607(m, b+1200, b+1184)
	a = m.M
	if aV != 2 {
		aW = aV
		goto U
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = b8
	fb = Fn1003(m, b+1168, b+1152)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	aW = fb
U:
	if aW != 0 {
		goto b
	}
T:
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = cc
	Fn726(m, b+1840, b+1136)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(b)+1848))
	if G < 6 {
		goto i
	}
	gb = *(*float64)(unsafe.Add(a, uint32(b)+1840))
	if base.B2i32(G == 7)&base.B2i32(base.I32_trunc_sat_f64_u(gb) == 0) != 0 {
		goto i
	}
	if G|128 == 195 {
		goto i
	}
	ab = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = ab
	ac = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = ac
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ac
	Fn1127(m, b+1680, b+1120, b+1104)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = cg
V:
	ad = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = ad
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ad
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ck
	Fn1168(m, b+1808, b+1088, b+1072)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	ff = *(*int32)(unsafe.Add(a, uint32(b)+1864))
	if ff == 0 {
		goto W
	}
	cl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = co
	Fn1531(m, b+1792, b+1056, 4392, b+1040, 1162448, 1)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
b:
	if j != 7 {
		goto X
	}
	ge = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(ge) == 0 {
		goto u
	}
X:
	c6 = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = c7
	ft = Fn2593(m, b+672, 2784, 6)
	a = m.M
	if ft == 0 {
		goto v
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = c9
	Fn2612(m, b+1680, b+656, 4392, 1162736)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = at
	da = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = da
	db = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = db
	a2 = Fn2607(m, b+640, b+624)
	a = m.M
	if a2 != 2 {
		a3 = a2
		goto Y
	}
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = de
	df = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = df
	fv = Fn1003(m, b+608, b+592)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	a3 = fv
Y:
	if a3 == 0 {
		goto v
	}
	dg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = dj
	Fn2612(m, b+1680, b+576, 4392, 1162952)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = av
	Fn726(m, b+1792, b+560)
	a = m.M
	dk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dn
	Fn731(m, b+1840, b+544, b+528)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
j:
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = dP
	bn = *(*float64)(unsafe.Add(a, uint32(l6)))
	k = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if k == 0 {
		goto Z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = 2
	a5 = base.B2i32(k == 7) & base.B2i32(base.I32_trunc_sat_f64_u(bn) == 0)
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = base.F64_convert_i32_u(a5)
	if a5 != 1 {
		goto aa
	}
Z:
	aB = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	if base.B2i32(aB == 0) == 0 {
		goto ab
	}
	bo = float64(0)
ac:
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = bo
aa:
	z = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = z
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = dQ
	if 1 < uint64(z+-1) {
		goto ad
	}
	bp = *(*float64)(unsafe.Add(a, uint32(b)+1856))
	bq = float64(0)
	if base.F64_gt(bp, bq)|base.F64_lt(bp, bq) == 1 {
		goto w
	}
k:
	if k != 0 {
		goto ae
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = 0
x:
	C = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	if C == 0 {
		goto d
	}
	if C != 7 {
		goto af
	}
	gk = *(*float64)(unsafe.Add(a, uint32(l9)))
	if base.I32_trunc_sat_f64_u(gk) == 0 {
		goto d
	}
af:
	q = base.I32_wrap_i64(C)
	if q == 33 {
		goto ag
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = 2
	fR = base.B2i32(q != 6)
	if q != 6 {
		goto ah
	}
	by = float64(0)
ai:
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = by
	if fR == 0 {
		goto d
	}
	switch q + -2 {
	case 0, 3:
		goto d
	default:
	}
aj:
	eC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eF
	Fn726(m, b+1824, b+160)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(b)+1832))
	if N < 6 {
		goto l
	}
	gn = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	if base.B2i32(N == 7)&base.B2i32(base.I32_trunc_sat_f64_u(gn) == 0) != 0 {
		goto l
	}
	if N|128 == 195 {
		goto l
	}
	aM = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = aM
	aN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = aN
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eH
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aN
	Fn1127(m, b+1680, b+144, b+128)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = eJ
ak:
	aO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = aO
	aP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aP
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eN
	Fn1168(m, b+1680, b+112, b+96)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = eP
	f5 = *(*int32)(unsafe.Add(a, uint32(b)+1848))
	if f5 == 0 {
		goto al
	}
	eQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eT
	Fn1531(m, b+1776, b+80, 320, b+64, 1163240, 1)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
am:
	aQ = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aQ
	*(*int64)(unsafe.Add(a, uint32(l0))) = aQ
	m.G0 = b + 1872
	return
G:
	Fn2501(m, 42, 67560)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = bM
	Fn2612(m, b+1824, b+1328, 93352, 1162232)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = U
	V = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = V
	W = 4679440123954200576
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = T
	bN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = bN
	Fn1682(m, b+1680, b+1312, b+1296, b+1280)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = bQ
	goto Q
I:
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = 2
	if p != 6 {
		goto an
	}
	bf = float64(0)
ao:
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = bf
	if p == 6 {
		goto c
	}
	switch p + -2 {
	case 0, 3:
		goto c
	default:
		goto P
	}
K:
	e1 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	g = *(*int64)(unsafe.Add(a, uint32(aR+e1)))
	if g == 0 {
		R = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = R
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = R
		goto e
	}
	if !(18444492273895866367 < uint64(g)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = g
		goto e
	}
	if g&4398046511104 != 0 {
		Fn2482(m, c+32, g)
		a = m.M
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto e
M:
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l))) = 4665051914793123840
	goto r
L:
	bF = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bG
	Fn1283(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 195
	ga = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(l))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(ga))
	goto r
N:
	be = float64(0)
	goto O
an:
	bf = float64(1)
	goto ao
al:
	Fn2501(m, 42, 67560)
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	Fn2501(m, 42, 67560)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	Fn2501(m, 42, 67560)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	Fn2501(m, 42, 67560)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
W:
	Fn2501(m, 42, 67560)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	ax = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if ax == 0 {
		goto y
	}
	if ax != 7 {
		goto as
	}
	gf = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(gf) == 0 {
		goto y
	}
as:
	dw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dz
	Fn726(m, b+1808, b+464)
	a = m.M
	dA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dD
	Fn731(m, b+1840, b+448, b+432)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	goto j
s:
	cT = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cU
	a1 = Fn2593(m, b+784, 89384, 6)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = 2
	if a1 != 0 {
		goto at
	}
	bj = float64(1)
au:
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = bj
	if a1 != 0 {
		goto av
	}
	cV = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cW
	fp = Fn2593(m, b+768, 89544, 5)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = 2
	if fp != 0 {
		goto aw
	}
	bk = float64(1)
ax:
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = bk
av:
	u = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = u
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = cX
	if 1 < uint64(u+-1) {
		goto ay
	}
	bl = *(*float64)(unsafe.Add(a, uint32(b)+1856))
	bm = float64(0)
	if base.F64_gt(bl, bm)|base.F64_lt(bl, bm) != 1 {
		goto m
	}
z:
	if j == 0 {
		goto u
	}
	goto b
S:
	cp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cq
	Fn2612(m, b+1680, b+1024, 4392, 1162520)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = af
	cr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cs
	Fn726(m, b+1824, b+1008)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(b)+1832))
	if H < 6 {
		goto n
	}
	gc = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	if base.B2i32(H == 7)&base.B2i32(base.I32_trunc_sat_f64_u(gc) == 0) != 0 {
		goto n
	}
	if H|128 == 195 {
		goto n
	}
	ah = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = ah
	ai = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = ai
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ai
	Fn1127(m, b+1680, b+992, b+976)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = cw
az:
	aj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = aj
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aj
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cA
	Fn1168(m, b+1600, b+960, b+944)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	r = *(*float64)(unsafe.Add(a, uint32(b)+1856))
	al = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	s = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	am = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	if am != 1 {
		goto aA
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = 2
	aX = base.B2i32(al != 1) | base.F64_ne(r, s)
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = base.F64_convert_i32_u(aX)
	if aX != 0 {
		goto f
	}
	goto b
i:
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = ci
	goto V
n:
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = cy
	goto az
f:
	cF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cI
	Fn726(m, b+1760, b+896)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(b)+1768))
	if I < 6 {
		goto o
	}
	gd = *(*float64)(unsafe.Add(a, uint32(b)+1760))
	if base.B2i32(I == 7)&base.B2i32(base.I32_trunc_sat_f64_u(gd) == 0) != 0 {
		goto o
	}
	if I|128 == 195 {
		goto o
	}
	an = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = an
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cK
	ao = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = an
	Fn1127(m, b+1744, b+880, b+864)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
aB:
	ap = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = ap
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ap
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cO
	Fn1168(m, b+1728, b+848, b+832)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	fn = *(*int32)(unsafe.Add(a, uint32(b)+1784))
	if fn == 0 {
		goto ar
	}
	cP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cS
	Fn1531(m, b+1680, b+816, 4392, b+800, 1162592, 1)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	goto b
aA:
	aY = base.I32_wrap_i64(al)
	aZ = base.I32_wrap_i64(am)
	if aZ&-129 != 67 {
		goto aC
	}
	if aY&-129 == 67 {
		goto aD
	}
aC:
	if aZ == aY {
		goto aE
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = 4607182418800017408
	goto f
aD:
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cE
	a0 = Fn2594(m, b+928, b+912)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = 2
	if a0 != 0 {
		goto aF
	}
	bi = float64(1)
aG:
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = bi
	if a0 != 0 {
		goto b
	}
	goto f
aE:
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = 2
	fk = base.B2i32(base.I32_trunc_sat_f64_u(r) != base.I32_trunc_sat_f64_u(s))
	if base.I32_trunc_sat_f64_u(r) != base.I32_trunc_sat_f64_u(s) {
		goto aH
	}
	bh = float64(0)
aI:
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = bh
	if base.I32_trunc_sat_f64_u(r) != base.I32_trunc_sat_f64_u(s) {
		goto f
	}
	goto b
aH:
	bh = float64(1)
	goto aI
aF:
	bi = float64(0)
	goto aG
o:
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = cM
	goto aB
at:
	bj = float64(0)
	goto au
aw:
	bk = float64(0)
	goto ax
m:
	c0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = c3
	Fn2612(m, b+1680, b+736, 93352, 1162664)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = w
	ar = 4661551069770285056
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = v
	as = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = v
	c4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	c5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = c4
	Fn1682(m, b+1680, b+720, b+704, b+688)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	goto z
ay:
	if u == 0 {
		goto m
	}
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cZ
	fq = Fn2487(m, b+752)
	a = m.M
	if fq != 0 {
		goto z
	}
	goto m
v:
	do = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dr
	Fn726(m, b+1808, b+512)
	a = m.M
	ds = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dv
	Fn731(m, b+1840, b+496, b+480)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	goto j
y:
	ay = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if ay != 0 {
		goto aJ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = 0
A:
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = dN
	goto j
aJ:
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = 2
	gg = *(*float64)(unsafe.Add(a, uint32(l5)))
	a4 = base.B2i32(ay != 7) | base.B2i32(base.I32_trunc_sat_f64_u(gg) != 0)
	*(*float64)(unsafe.Add(a, uint32(b)+1824)) = base.F64_convert_i32_u(a4)
	if a4 != 1 {
		goto A
	}
	dE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dH
	Fn2612(m, b+1680, b+416, 93352, 1163024)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = x
	az = 4661551069770285056
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = az
	aA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = x
	dI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dI
	Fn1682(m, b+1680, b+400, b+384, b+368)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = dL
	goto A
ab:
	gh = *(*float64)(unsafe.Add(a, uint32(l7)))
	bo = base.F64_convert_i32_u(base.B2i32(aB != 7) | base.B2i32(base.I32_trunc_sat_f64_u(gh) != 0))
	goto ac
w:
	dT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = dU
	aC = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	if 1 < uint64(aC+-1) {
		goto aK
	}
	br = *(*float64)(unsafe.Add(a, uint32(l7)))
	bs = float64(0)
	J = base.F64_gt(br, bs) | base.F64_lt(br, bs)
B:
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1808)) = base.F64_convert_i32_s(J)
	fF = *(*int32)(unsafe.Add(a, uint32(b)+1832))
	if fF == 0 {
		goto aq
	}
	dX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d0
	Fn1531(m, b+1680, b+320, 93072, b+304, 1163096, 1)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = d2
	goto k
ad:
	if z == 0 {
		goto k
	}
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dS
	fD = Fn2487(m, b+352)
	a = m.M
	if fD == 0 {
		goto k
	}
	goto w
aK:
	if base.B2i32(aC == 0) != 0 {
		J = 0
		goto B
	}
	dV = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dW
	fE = Fn2487(m, b+336)
	a = m.M
	J = fE
	goto B
ae:
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = 2
	a6 = base.B2i32(k != 7) | base.B2i32(base.I32_trunc_sat_f64_u(bn) != 0)
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = base.F64_convert_i32_u(a6)
	if a6 != 1 {
		goto x
	}
	d3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = d5
	A = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = A
	if 1 < uint64(A+-1) {
		goto aL
	}
	bt = *(*float64)(unsafe.Add(a, uint32(l6)))
	bu = float64(0)
	if base.F64_gt(bt, bu)|base.F64_lt(bt, bu) == 1 {
		goto C
	}
p:
	B = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = B
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = eg
	if 1 < uint64(B+-1) {
		goto aM
	}
	bv = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	bw = float64(0)
	if base.F64_gt(bv, bw)|base.F64_lt(bv, bw) == 1 {
		goto D
	}
q:
	fP = *(*int32)(unsafe.Add(a, uint32(b)+1848))
	if fP == 0 {
		goto ap
	}
	ej = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = em
	Fn1531(m, b+1680, b+224, 94136, b+208, 1163168, 1)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	en = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = eo
	goto x
C:
	a7 = base.I32_wrap_i64(k)
	if a7 != 33 {
		goto aN
	}
	d8 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d9
	n = b + 1504
	fI = 0
	fJ = m.G0
	d = fJ - 48
	m.G0 = d
	a8 = *(*int32)(unsafe.Add(a, _consts[0]))
	gi = *(*float64)(unsafe.Add(a, uint32(b+272)))
	K = a8 + base.I32_trunc_sat_f64_u(gi)
	fK = *(*int32)(unsafe.Add(a, uint32(K)))
	if fK == fI {
		goto aO
	}
	fL = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if fL != 0 {
		goto aP
	}
aO:
	aD = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = aD
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = aD
g:
	aF = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aF
	ea = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ea
	a9 = base.I32_wrap_i64(aF)
	if a9 == 33 {
		goto aQ
	}
	if a9 != 6 {
		goto aR
	}
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(n))) = 4665034322607079424
E:
	m.G0 = d + 48
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ee
	fN = Fn2593(m, b+256, 7560, 8)
	a = m.M
	ba = base.B2i32(fN == 0)
aS:
	*(*float64)(unsafe.Add(a, uint32(b)+1808)) = base.F64_convert_i32_u(ba)
	aG = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = aG
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = ef
	goto p
aL:
	if A == 0 {
		goto p
	}
	d6 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d7
	fH = Fn2487(m, b+288)
	a = m.M
	if fH == 0 {
		goto p
	}
	goto C
aN:
	ba = base.B2i32(a7 != 6)
	goto aS
aP:
	fM = *(*int32)(unsafe.Add(a, uint32(K)+4))
	h = *(*int64)(unsafe.Add(a, uint32(a8+fM)))
	if h == 0 {
		aE = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = aE
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = aE
		goto g
	}
	if !(18444492273895866367 < uint64(h)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = h
		goto g
	}
	if h&4398046511104 != 0 {
		Fn2482(m, d+32, h)
		a = m.M
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto g
aR:
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(n))) = 4665051914793123840
	goto E
aQ:
	eb = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ec
	Fn1283(m, d+32, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 195
	gj = *(*float64)(unsafe.Add(a, uint32(d)+32))
	*(*float64)(unsafe.Add(a, uint32(n))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(gj))
	goto E
D:
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = 2
	if base.I32_wrap_i64(k) != 5 {
		goto aT
	}
	bx = float64(0)
aU:
	*(*float64)(unsafe.Add(a, uint32(b)+1808)) = bx
	goto q
aM:
	if B == 0 {
		goto q
	}
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ei
	fO = Fn2487(m, b+240)
	a = m.M
	if fO == 0 {
		goto q
	}
	goto D
aT:
	bx = float64(1)
	goto aU
d:
	ew = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ez
	Fn2612(m, b+1680, b+48, 93352, 1163312)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = D
	aK = 4644337115725824000
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = aK
	aL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	eA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	eB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aL
	*(*int64)(unsafe.Add(a, uint32(b))) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eB
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eA
	Fn1682(m, b+1680, b+32, b+16, b)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	goto am
ag:
	ep = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eq
	o = b + 1488
	fS = 0
	fT = m.G0
	e = fT - 48
	m.G0 = e
	bb = *(*int32)(unsafe.Add(a, _consts[0]))
	gl = *(*float64)(unsafe.Add(a, uint32(b+192)))
	L = bb + base.I32_trunc_sat_f64_u(gl)
	fU = *(*int32)(unsafe.Add(a, uint32(L)))
	if fU == fS {
		goto aV
	}
	fV = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if fV != 0 {
		goto aW
	}
aV:
	aH = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = aH
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = aH
h:
	aJ = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aJ
	er = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = er
	bc = base.I32_wrap_i64(aJ)
	if bc == 33 {
		goto aX
	}
	if bc != 6 {
		goto aY
	}
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(o))) = 4665034322607079424
F:
	m.G0 = e + 48
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ev
	bd = Fn2593(m, b+176, 7560, 8)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = 2
	if bd != 0 {
		goto aZ
	}
	bz = float64(1)
a0:
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = bz
	if bd == 0 {
		goto aj
	}
	goto d
ah:
	by = float64(1)
	goto ai
aW:
	fW = *(*int32)(unsafe.Add(a, uint32(L)+4))
	i = *(*int64)(unsafe.Add(a, uint32(bb+fW)))
	if i == 0 {
		aI = 0
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = aI
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = aI
		goto h
	}
	if !(18444492273895866367 < uint64(i)) {
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = i
		goto h
	}
	if i&4398046511104 != 0 {
		Fn2482(m, e+32, i)
		a = m.M
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto h
aY:
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(o))) = 4665051914793123840
	goto F
aX:
	es = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = es
	et = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = et
	Fn1283(m, e+32, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 195
	gm = *(*float64)(unsafe.Add(a, uint32(e)+32))
	*(*float64)(unsafe.Add(a, uint32(o))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(gm))
	goto F
aZ:
	bz = float64(0)
	goto a0
l:
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = eL
	goto ak
}
func Fn1360(m *base.Module) int32 {
	b := m.M
	var cc, cd, a, ce, cf, cg, ch, ci, cj, ck, cl, g, cm, i, p, q int32
	var r, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB int32
	var cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR int32
	var cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7 int32
	var c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn int32
	var do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD int32
	var dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT int32
	var dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9 int32
	var ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em, en, eo, ep int32
	var eq, er, es, et, eu, ev, ew, ex, ey int32
	var c, d, e, f float64
	var s, t, u, v, ez, j, w, x, y, z, eA, k, A, B, C, eB int64
	var eC, eD, D, l, E, F, G, H, I, J, eE, eF, K, L, N, O int64
	var eG, eH, P, Q, h, eI, eJ, R, S, eK, eL, eM, eN, T, U, V int64
	var W, eO, eP, eQ, eR, eS, X, Y, eT, eU, eV, eW, Z, aa, eX, eY int64
	var eZ, e0, ab, ac, e1, e2, e3, e4, ad, ae, e5, e6, e7, e8, af, ag int64
	var e9, fa, fb, fc, ah, ai, fd, fe, ff, fg, aj, ak, fh, fi, fj, fk int64
	var al, am, fl, fm, fn, fo, an, ao, fp, fq, fr, fs, ap, aq, ar, as int64
	var ft, fu, fv, fw, fx, at, au, fy, fz, fA, fB, av, aw, ax, ay, fC int64
	var fD, az, aA, aB, aC, fE, fF, aD, aE, fG, fH, fI, fJ, aF, aG, fK int64
	var fL, fM, fN, aH, aI, fO, fP, fQ, fR, aJ, aK, aL, aM, fS, fT, aN int64
	var aO, fU, fV, fW, fX, aP, aQ, aR, aS, fY, fZ, aT, aU, aV, aW, f0 int64
	var f1, aX, aY, f2, f3, f4, f5, aZ, a0, a1, a2, f6, f7, a3, a4, a5 int64
	var a6, f8, f9, a7, a8, a9, ba, ga, gb, bb, bc, bd, be, gc, gd, bf int64
	var bg, bh, bi, ge, gf, bj, bk, bl, bm, gg, gh, bn, bo, bp, bq, gi int64
	var gj, gk, gl, br, bs, gm, gn, gp, gq, bt, bu, gr, gs, gt, gu, bv int64
	var bw, gv, gw, gx, gy, bx, by, gz, gA, gB, gC, bz, bA, bB, bC, gD int64
	var gE, bD, bE, bF, bG, gF, gG, bH, bI, bJ, bK, gH, gI, gJ, gK, gL int64
	var bL, bM, gM, gN, gO, gP, bN, bO, bP, bQ, gQ, gR, gS, gT, gU, bR int64
	var bS, gV, gW, gX, gY, bT, bU, bV, bW, gZ, g0, g1, g2, g3, bX, bY int64
	var g4, g5, g6, g7, bZ, g8, g9, ha, hb, hc, b0, hd, he, hf, hg, hh int64
	var b1, b2, b3, b4, hi, n, b5, b6, b7, b8, hj, o, b9, ca, cb, hk int64
	var hl, hm, hn, ho int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ch, cs, cC, cG, cK, cO, cS, cW, c0, c4, dg, dk, do, dt, dz, dM
	_, _, _, _, _, _ = dQ, dU, dY, et, ew, ex
	cc = 0
	cd = m.G0
	a = cd - 4016
	m.G0 = a
	ce = *(*int32)(unsafe.Add(b, _consts[20]))
	if ce == cc {
		goto k
	}
	c = *(*float64)(unsafe.Add(b, _consts[22]))
	s = *(*int64)(unsafe.Add(b, _consts[23]))
	t = s + -1
	if 3 < uint64(t) {
		goto b
	}
	switch base.I32_wrap_i64(t) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto l
	}
	u = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(u) {
		goto m
	}
	v = u
n:
	j = v
f:
	d = *(*float64)(unsafe.Add(b, _consts[24]))
	w = *(*int64)(unsafe.Add(b, _consts[25]))
	x = w + -1
	if 3 < uint64(x) {
		goto c
	}
	switch base.I32_wrap_i64(x) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto o
	}
	y = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(y) {
		goto p
	}
	z = y
q:
	k = z
g:
	if j == k {
		goto h
	}
	ch = 0
	ci = *(*int32)(unsafe.Add(b, _consts[20]))
	*(*float64)(unsafe.Add(b, uint32(a)+3904)) = base.F64_convert_i32_u(ci)
	A = 7
	*(*int64)(unsafe.Add(b, uint32(a)+3912)) = A
	B = 4675957970629033984
	*(*int64)(unsafe.Add(b, uint32(a)+3888)) = B
	C = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3896)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = C
	eB = *(*int64)(unsafe.Add(b, _consts[22]))
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = eB
	eC = *(*int64)(unsafe.Add(b, _consts[23]))
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = eC
	eD = *(*int64)(unsafe.Add(b, uint32(a)+3904))
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = eD
	Fn1160(m, a+4000, a+2480, a+2464, a+2448)
	b = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
r:
	ew = 8
	hn = *(*int64)(unsafe.Add(b, _consts[23]))
	*(*int64)(unsafe.Add(b, _consts[25])) = hn
	ex = 0
	ho = *(*int64)(unsafe.Add(b, _consts[22]))
	*(*int64)(unsafe.Add(b, _consts[24])) = ho
h:
	ey = *(*int32)(unsafe.Add(b, _consts[20]))
	m.G0 = a + 4016
	return ey
k:
	ck = *(*int32)(unsafe.Add(b, _consts[0]))
	cl = int32(*(*uint8)(unsafe.Add(b, _consts[21])))
	g = Fn2481(m, cl, 7)
	b = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	i = ck + g
	*(*int32)(unsafe.Add(b, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(i))) = 281474984050688
	p = g + 16
	q = 2147483647
	if uint32(p) < uint32(q) {
		goto s
	}
	r = q
t:
	*(*int32)(unsafe.Add(b, uint32(i)+12)) = r
	*(*int32)(unsafe.Add(b, _consts[20])) = g
	*(*float64)(unsafe.Add(b, uint32(a)+3920)) = base.F64_convert_i32_u(g)
	D = 4675959070140661760
	*(*int64)(unsafe.Add(b, uint32(a)+3872)) = D
	l = 7
	*(*int64)(unsafe.Add(b, uint32(a)+3928)) = l
	E = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3880)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = l
	F = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = F
	Fn1312(m, a+4000, a+2432, a+2416, a+2400, 10)
	b = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	G = 4675961269163917312
	*(*int64)(unsafe.Add(b, uint32(a)+3856)) = G
	H = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3864)) = H
	I = 9218868437227405312
	*(*int64)(unsafe.Add(b, uint32(a)+3840)) = I
	J = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3848)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = J
	eE = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = eE
	eF = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = eF
	Fn1312(m, a+4000, a+2384, a+2368, a+2352, 0)
	b = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	K = 4675963468187172864
	*(*int64)(unsafe.Add(b, uint32(a)+3824)) = K
	L = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3832)) = L
	N = 9221120237041090560
	*(*int64)(unsafe.Add(b, uint32(a)+3808)) = N
	O = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3816)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = O
	eG = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = eG
	eH = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = eH
	Fn1312(m, a+4000, a+2336, a+2320, a+2304, 0)
	b = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	P = 4657900691166068736
	*(*int64)(unsafe.Add(b, uint32(a)+3792)) = P
	Q = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3800)) = Q
	h = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3784)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+3776)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = h
	eI = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = eI
	eJ = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = eJ
	Fn1312(m, a+4000, a+2288, a+2272, a+2256, 0)
	b = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3768)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3760)) = 4674569287443152896
	cr = *(*int32)(unsafe.Add(b, _consts[26]))
	if cr != 0 {
		goto u
	}
	cs = Fn1314(m)
	b = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
u:
	R = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3752)) = R
	S = 4678142700233424896
	*(*int64)(unsafe.Add(b, uint32(a)+3744)) = S
	eK = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = eK
	eL = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = eL
	eM = *(*int64)(unsafe.Add(b, uint32(a)+3760))
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = eM
	eN = *(*int64)(unsafe.Add(b, uint32(a)+3768))
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = eN
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = R
	Fn1312(m, a+4000, a+2240, a+2224, a+2208, 10)
	b = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3736)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3728)) = 4674589078652452864
	cv = *(*int32)(unsafe.Add(b, _consts[27]))
	if cv != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(b, _consts[27])) = 1
	T = 4678143799745052672
	*(*int64)(unsafe.Add(b, uint32(a)+3984)) = T
	U = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3992)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = U
	V = 0
	*(*int64)(unsafe.Add(b, uint32(a)+4008)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+4000)) = V
	Fn1129(m, a+4000, a+2192)
	b = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3976)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3968)) = 4644477853214179328
	cx = Fn1316(m)
	b = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+3952)) = base.F64_convert_i32_u(cx)
	W = 7
	*(*int64)(unsafe.Add(b, uint32(a)+3960)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = W
	eO = *(*int64)(unsafe.Add(b, uint32(a)+4000))
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = eO
	eP = *(*int64)(unsafe.Add(b, uint32(a)+4008))
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = eP
	eQ = *(*int64)(unsafe.Add(b, uint32(a)+3968))
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = eQ
	eR = *(*int64)(unsafe.Add(b, uint32(a)+3976))
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = eR
	eS = *(*int64)(unsafe.Add(b, uint32(a)+3952))
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = eS
	Fn1516(m, a+3936, a+2176, a+2160, a+2144, 0)
	b = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
v:
	X = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3720)) = X
	Y = 4678143799745052672
	*(*int64)(unsafe.Add(b, uint32(a)+3712)) = Y
	eT = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = eT
	eU = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = eU
	eV = *(*int64)(unsafe.Add(b, uint32(a)+3728))
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = eV
	eW = *(*int64)(unsafe.Add(b, uint32(a)+3736))
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = eW
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = X
	Fn1312(m, a+4000, a+2128, a+2112, a+2096, 10)
	b = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3704)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3696)) = 4674602272791986176
	cB = *(*int32)(unsafe.Add(b, _consts[28]))
	if cB != 0 {
		goto w
	}
	cC = Fn1317(m)
	b = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
w:
	Z = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3688)) = Z
	aa = 4678144899256680448
	*(*int64)(unsafe.Add(b, uint32(a)+3680)) = aa
	eX = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = eX
	eY = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = eY
	eZ = *(*int64)(unsafe.Add(b, uint32(a)+3696))
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = eZ
	e0 = *(*int64)(unsafe.Add(b, uint32(a)+3704))
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = e0
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = Z
	Fn1312(m, a+4000, a+2080, a+2064, a+2048, 10)
	b = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3672)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3664)) = 4674584680605941760
	cF = *(*int32)(unsafe.Add(b, _consts[29]))
	if cF != 0 {
		goto x
	}
	cG = Fn1311(m)
	b = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
x:
	ab = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3656)) = ab
	ac = 4678145998768308224
	*(*int64)(unsafe.Add(b, uint32(a)+3648)) = ac
	e1 = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = e1
	e2 = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = e2
	e3 = *(*int64)(unsafe.Add(b, uint32(a)+3664))
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = e3
	e4 = *(*int64)(unsafe.Add(b, uint32(a)+3672))
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = e4
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = ab
	Fn1312(m, a+4000, a+2032, a+2016, a+2000, 10)
	b = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3640)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3632)) = 4675964567698800640
	cJ = *(*int32)(unsafe.Add(b, _consts[30]))
	if cJ != 0 {
		goto y
	}
	cK = Fn1309(m)
	b = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
y:
	ad = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3624)) = ad
	ae = 4678141600721797120
	*(*int64)(unsafe.Add(b, uint32(a)+3616)) = ae
	e5 = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = e5
	e6 = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = e6
	e7 = *(*int64)(unsafe.Add(b, uint32(a)+3632))
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = e7
	e8 = *(*int64)(unsafe.Add(b, uint32(a)+3640))
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = e8
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = ad
	Fn1312(m, a+4000, a+1984, a+1968, a+1952, 10)
	b = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3608)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3600)) = 4675967866233683968
	cN = *(*int32)(unsafe.Add(b, _consts[31]))
	if cN != 0 {
		goto z
	}
	cO = Fn1346(m)
	b = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
z:
	af = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3592)) = af
	ag = 4678162491442724864
	*(*int64)(unsafe.Add(b, uint32(a)+3584)) = ag
	e9 = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = e9
	fa = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = fa
	fb = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = fb
	fc = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = fc
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = af
	Fn1312(m, a+4000, a+1936, a+1920, a+1904, 10)
	b = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3576)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3568)) = 4675970065256939520
	cR = *(*int32)(unsafe.Add(b, _consts[32]))
	if cR != 0 {
		goto A
	}
	cS = Fn1333(m)
	b = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
A:
	ah = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3560)) = ah
	ai = 4678155894372958208
	*(*int64)(unsafe.Add(b, uint32(a)+3552)) = ai
	fd = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = fd
	fe = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = fe
	ff = *(*int64)(unsafe.Add(b, uint32(a)+3568))
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = ff
	fg = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = fg
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = ah
	Fn1312(m, a+4000, a+1888, a+1872, a+1856, 10)
	b = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3544)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3536)) = 4675973363791822848
	cV = *(*int32)(unsafe.Add(b, _consts[33]))
	if cV != 0 {
		goto B
	}
	cW = Fn1344(m)
	b = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
B:
	aj = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3528)) = aj
	ak = 4678161391931097088
	*(*int64)(unsafe.Add(b, uint32(a)+3520)) = ak
	fh = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = fh
	fi = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = fi
	fj = *(*int64)(unsafe.Add(b, uint32(a)+3536))
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = fj
	fk = *(*int64)(unsafe.Add(b, uint32(a)+3544))
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = fk
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = aj
	Fn1312(m, a+4000, a+1840, a+1824, a+1808, 10)
	b = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3512)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3504)) = 4675975562815078400
	cZ = *(*int32)(unsafe.Add(b, _consts[34]))
	if cZ != 0 {
		goto C
	}
	c0 = Fn1331(m)
	b = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
C:
	al = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3496)) = al
	am = 4678154794861330432
	*(*int64)(unsafe.Add(b, uint32(a)+3488)) = am
	fl = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = fl
	fm = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = fm
	fn = *(*int64)(unsafe.Add(b, uint32(a)+3504))
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = fn
	fo = *(*int64)(unsafe.Add(b, uint32(a)+3512))
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = fo
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = al
	Fn1312(m, a+4000, a+1792, a+1776, a+1760, 10)
	b = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3480)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3472)) = 4675977761838333952
	c3 = *(*int32)(unsafe.Add(b, _consts[35]))
	if c3 != 0 {
		goto D
	}
	c4 = Fn1348(m)
	b = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
D:
	an = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3464)) = an
	ao = 4678163590954352640
	*(*int64)(unsafe.Add(b, uint32(a)+3456)) = ao
	fp = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = fp
	fq = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = fq
	fr = *(*int64)(unsafe.Add(b, uint32(a)+3472))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = fr
	fs = *(*int64)(unsafe.Add(b, uint32(a)+3480))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = fs
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = an
	Fn1312(m, a+4000, a+1744, a+1728, a+1712, 10)
	b = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3448)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3440)) = 4674580282559430656
	c7 = *(*int32)(unsafe.Add(b, _consts[36]))
	if c7 != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(b, _consts[36])) = 1
	ap = 4678147098279936000
	*(*int64)(unsafe.Add(b, uint32(a)+3984)) = ap
	aq = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3992)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = aq
	ar = 0
	*(*int64)(unsafe.Add(b, uint32(a)+4008)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+4000)) = ar
	Fn1129(m, a+4000, a+1696)
	b = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3976)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3968)) = 4644477853214179328
	c9 = Fn1319(m)
	b = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+3952)) = base.F64_convert_i32_u(c9)
	as = 7
	*(*int64)(unsafe.Add(b, uint32(a)+3960)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = as
	ft = *(*int64)(unsafe.Add(b, uint32(a)+4000))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = ft
	fu = *(*int64)(unsafe.Add(b, uint32(a)+4008))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = fu
	fv = *(*int64)(unsafe.Add(b, uint32(a)+3968))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = fv
	fw = *(*int64)(unsafe.Add(b, uint32(a)+3976))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = fw
	fx = *(*int64)(unsafe.Add(b, uint32(a)+3952))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = fx
	Fn1516(m, a+3936, a+1680, a+1664, a+1648, 0)
	b = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
E:
	at = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3432)) = at
	au = 4678147098279936000
	*(*int64)(unsafe.Add(b, uint32(a)+3424)) = au
	fy = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = fy
	fz = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = fz
	fA = *(*int64)(unsafe.Add(b, uint32(a)+3440))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = fA
	fB = *(*int64)(unsafe.Add(b, uint32(a)+3448))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = fB
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = at
	Fn1312(m, a+4000, a+1632, a+1616, a+1600, 10)
	b = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	av = 4675979960861589504
	*(*int64)(unsafe.Add(b, uint32(a)+3408)) = av
	aw = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3416)) = aw
	ax = 4678067933442736128
	*(*int64)(unsafe.Add(b, uint32(a)+3392)) = ax
	ay = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3400)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = ay
	fC = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = fC
	fD = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = fD
	Fn1312(m, a+4000, a+1584, a+1568, a+1552, 10)
	b = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	az = 4675983259396472832
	*(*int64)(unsafe.Add(b, uint32(a)+3376)) = az
	aA = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3384)) = aA
	aB = 4678069032954363904
	*(*int64)(unsafe.Add(b, uint32(a)+3360)) = aB
	aC = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3368)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = aC
	fE = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = fE
	fF = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = fF
	Fn1312(m, a+4000, a+1536, a+1520, a+1504, 10)
	b = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3352)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3344)) = 4675878805791834112
	df = *(*int32)(unsafe.Add(b, _consts[37]))
	if df != 0 {
		goto F
	}
	dg = Fn1320(m)
	b = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
F:
	aD = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3336)) = aD
	aE = 4678148197791563776
	*(*int64)(unsafe.Add(b, uint32(a)+3328)) = aE
	fG = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = fG
	fH = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = fH
	fI = *(*int64)(unsafe.Add(b, uint32(a)+3344))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = fI
	fJ = *(*int64)(unsafe.Add(b, uint32(a)+3352))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = fJ
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = aD
	Fn1312(m, a+4000, a+1488, a+1472, a+1456, 10)
	b = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3320)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3312)) = 4674608869861752832
	dj = *(*int32)(unsafe.Add(b, _consts[38]))
	if dj != 0 {
		goto G
	}
	dk = Fn1322(m)
	b = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
G:
	aF = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3304)) = aF
	aG = 4678149297303191552
	*(*int64)(unsafe.Add(b, uint32(a)+3296)) = aG
	fK = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = fK
	fL = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = fL
	fM = *(*int64)(unsafe.Add(b, uint32(a)+3312))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = fM
	fN = *(*int64)(unsafe.Add(b, uint32(a)+3320))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = fN
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = aF
	Fn1312(m, a+4000, a+1440, a+1424, a+1408, 10)
	b = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3288)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3280)) = 4674593476698963968
	dn = *(*int32)(unsafe.Add(b, _consts[39]))
	if dn != 0 {
		goto H
	}
	do = Fn1325(m)
	b = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
H:
	aH = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = aH
	aI = 4678150396814819328
	*(*int64)(unsafe.Add(b, uint32(a)+3264)) = aI
	fO = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = fO
	fP = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = fP
	fQ = *(*int64)(unsafe.Add(b, uint32(a)+3280))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = fQ
	fR = *(*int64)(unsafe.Add(b, uint32(a)+3288))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = fR
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = aH
	Fn1312(m, a+4000, a+1392, a+1376, a+1360, 10)
	b = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	aJ = 4675986557931356160
	*(*int64)(unsafe.Add(b, uint32(a)+3248)) = aJ
	aK = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3256)) = aK
	aL = 4678993722233323520
	*(*int64)(unsafe.Add(b, uint32(a)+3232)) = aL
	aM = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = aM
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = aM
	fS = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = fS
	fT = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = fT
	Fn1312(m, a+4000, a+1344, a+1328, a+1312, 10)
	b = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3216)) = 4674564889396641792
	ds = *(*int32)(unsafe.Add(b, _consts[40]))
	if ds != 0 {
		goto I
	}
	dt = Fn1327(m)
	b = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
I:
	aN = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = aN
	aO = 4678151496326447104
	*(*int64)(unsafe.Add(b, uint32(a)+3200)) = aO
	fU = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = fU
	fV = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = fV
	fW = *(*int64)(unsafe.Add(b, uint32(a)+3216))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = fW
	fX = *(*int64)(unsafe.Add(b, uint32(a)+3224))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = fX
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = aN
	Fn1312(m, a+4000, a+1296, a+1280, a+1264, 10)
	b = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	aP = 4675988756954611712
	*(*int64)(unsafe.Add(b, uint32(a)+3184)) = aP
	aQ = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = aQ
	aR = 4678070132465991680
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = aR
	aS = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = aS
	fY = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = fY
	fZ = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = fZ
	Fn1312(m, a+4000, a+1248, a+1232, a+1216, 10)
	b = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	aT = 4675992055489495040
	*(*int64)(unsafe.Add(b, uint32(a)+3152)) = aT
	aU = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = aU
	aV = 4678071231977619456
	*(*int64)(unsafe.Add(b, uint32(a)+3136)) = aV
	aW = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = aW
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = aT
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = aV
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = aW
	f0 = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = f0
	f1 = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = f1
	Fn1312(m, a+4000, a+1200, a+1184, a+1168, 10)
	b = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3120)) = 4674626462047797248
	dy = *(*int32)(unsafe.Add(b, _consts[41]))
	if dy != 0 {
		goto J
	}
	dz = Fn1329(m)
	b = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
J:
	aX = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = aX
	aY = 4678152595838074880
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = aY
	f2 = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = f2
	f3 = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = f3
	f4 = *(*int64)(unsafe.Add(b, uint32(a)+3120))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = f4
	f5 = *(*int64)(unsafe.Add(b, uint32(a)+3128))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = f5
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = aX
	Fn1312(m, a+4000, a+1152, a+1136, a+1120, 10)
	b = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	aZ = 4675995354024378368
	*(*int64)(unsafe.Add(b, uint32(a)+3088)) = aZ
	a0 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = a0
	a1 = 4678072331489247232
	*(*int64)(unsafe.Add(b, uint32(a)+3072)) = a1
	a2 = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3080)) = a2
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = aZ
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = a0
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = a1
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = a2
	f6 = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = f6
	f7 = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = f7
	Fn1312(m, a+4000, a+1104, a+1088, a+1072, 10)
	b = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	a3 = 4675998652559261696
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = a3
	a4 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = a4
	a5 = 4678073431000875008
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = a5
	a6 = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = a6
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = a3
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = a4
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = a5
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = a6
	f8 = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = f8
	f9 = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = f9
	Fn1312(m, a+4000, a+1056, a+1040, a+1024, 10)
	b = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	a7 = 4676001951094145024
	*(*int64)(unsafe.Add(b, uint32(a)+3024)) = a7
	a8 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = a8
	a9 = 4678074530512502784
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = a9
	ba = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = ba
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = a7
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = a8
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = a9
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = ba
	ga = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = ga
	gb = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = gb
	Fn1312(m, a+4000, a+1008, a+992, a+976, 10)
	b = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	bb = 4676005249629028352
	*(*int64)(unsafe.Add(b, uint32(a)+2992)) = bb
	bc = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = bc
	bd = 4678075630024130560
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = bd
	be = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = be
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = bb
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = bc
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = bd
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = be
	gc = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = gc
	gd = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = gd
	Fn1312(m, a+4000, a+960, a+944, a+928, 10)
	b = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	bf = 4676008548163911680
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = bf
	bg = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = bg
	bh = 4678076729535758336
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = bh
	bi = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = bi
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = bf
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = bg
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = bh
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = bi
	ge = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = ge
	gf = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = gf
	Fn1312(m, a+4000, a+912, a+896, a+880, 10)
	b = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	bj = 4676011846698795008
	*(*int64)(unsafe.Add(b, uint32(a)+2928)) = bj
	bk = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = bk
	bl = 4678077829047386112
	*(*int64)(unsafe.Add(b, uint32(a)+2912)) = bl
	bm = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2920)) = bm
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = bj
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = bk
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = bl
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = bm
	gg = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = gg
	gh = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = gh
	Fn1312(m, a+4000, a+864, a+848, a+832, 10)
	b = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2896)) = 4676015145233678336
	dI = *(*int32)(unsafe.Add(b, _consts[42]))
	if dI != 0 {
		goto K
	}
	*(*int32)(unsafe.Add(b, _consts[42])) = 1
	bn = 4678153695349702656
	*(*int64)(unsafe.Add(b, uint32(a)+3984)) = bn
	bo = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3992)) = bo
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = bn
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = bo
	Fn1129(m, a+4000, a+816)
	b = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
K:
	bp = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2888)) = bp
	bq = 4678153695349702656
	*(*int64)(unsafe.Add(b, uint32(a)+2880)) = bq
	gi = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = gi
	gj = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = gj
	gk = *(*int64)(unsafe.Add(b, uint32(a)+2896))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = gk
	gl = *(*int64)(unsafe.Add(b, uint32(a)+2904))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = gl
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = bq
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = bp
	Fn1312(m, a+4000, a+800, a+784, a+768, 10)
	b = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = 4674604471815241728
	dL = *(*int32)(unsafe.Add(b, _consts[43]))
	if dL != 0 {
		goto L
	}
	dM = Fn1336(m)
	b = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
L:
	br = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = br
	bs = 4678156993884585984
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = bs
	gm = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = gm
	gn = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = gn
	gp = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = gp
	gq = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = gq
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = bs
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = br
	Fn1312(m, a+4000, a+752, a+736, a+720, 10)
	b = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = 4674611068885008384
	dP = *(*int32)(unsafe.Add(b, _consts[44]))
	if dP != 0 {
		goto M
	}
	dQ = Fn1338(m)
	b = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
M:
	bt = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = bt
	bu = 4678158093396213760
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = bu
	gr = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = gr
	gs = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = gs
	gt = *(*int64)(unsafe.Add(b, uint32(a)+2832))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = gt
	gu = *(*int64)(unsafe.Add(b, uint32(a)+2840))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = gu
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = bu
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = bt
	Fn1312(m, a+4000, a+704, a+688, a+672, 10)
	b = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = 4674597874745475072
	dT = *(*int32)(unsafe.Add(b, _consts[45]))
	if dT != 0 {
		goto N
	}
	dU = Fn1340(m)
	b = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
N:
	bv = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = bv
	bw = 4678159192907841536
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = bw
	gv = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = gv
	gw = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = gw
	gx = *(*int64)(unsafe.Add(b, uint32(a)+2800))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = gx
	gy = *(*int64)(unsafe.Add(b, uint32(a)+2808))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = gy
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = bw
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = bv
	Fn1312(m, a+4000, a+656, a+640, a+624, 10)
	b = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = 4674630860094308352
	dX = *(*int32)(unsafe.Add(b, _consts[46]))
	if dX != 0 {
		goto O
	}
	dY = Fn1342(m)
	b = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
O:
	bx = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = bx
	by = 4678160292419469312
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = by
	gz = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = gz
	gA = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = gA
	gB = *(*int64)(unsafe.Add(b, uint32(a)+2768))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = gB
	gC = *(*int64)(unsafe.Add(b, uint32(a)+2776))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = gC
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = by
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = bx
	Fn1312(m, a+4000, a+608, a+592, a+576, 10)
	b = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	bz = 4676017344256933888
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = bz
	bA = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = bA
	bB = 4678992622721695744
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = bB
	bC = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = bC
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = bz
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = bA
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = bB
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = bC
	gD = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = gD
	gE = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = gE
	Fn1312(m, a+4000, a+560, a+544, a+528, 10)
	b = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	bD = 4676019543280189440
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = bD
	bE = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = bE
	bF = 4678991523210067968
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = bF
	bG = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = bG
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = bD
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = bE
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = bF
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = bG
	gF = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = gF
	gG = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = gG
	Fn1312(m, a+4000, a+512, a+496, a+480, 10)
	b = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = 4674613267908263936
	d3 = *(*int32)(unsafe.Add(b, _consts[47]))
	if d3 != 0 {
		goto P
	}
	*(*int32)(unsafe.Add(b, _consts[47])) = 1
	bH = 4678164690465980416
	*(*int64)(unsafe.Add(b, uint32(a)+3984)) = bH
	bI = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3992)) = bI
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = bH
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = bI
	bJ = 0
	*(*int64)(unsafe.Add(b, uint32(a)+4008)) = bJ
	*(*int64)(unsafe.Add(b, uint32(a)+4000)) = bJ
	Fn1129(m, a+4000, a+464)
	b = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3976)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3968)) = 4644477853214179328
	d5 = Fn1351(m)
	b = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+3952)) = base.F64_convert_i32_u(d5)
	bK = 7
	*(*int64)(unsafe.Add(b, uint32(a)+3960)) = bK
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = bK
	gH = *(*int64)(unsafe.Add(b, uint32(a)+4000))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = gH
	gI = *(*int64)(unsafe.Add(b, uint32(a)+4008))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = gI
	gJ = *(*int64)(unsafe.Add(b, uint32(a)+3968))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = gJ
	gK = *(*int64)(unsafe.Add(b, uint32(a)+3976))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = gK
	gL = *(*int64)(unsafe.Add(b, uint32(a)+3952))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = gL
	Fn1516(m, a+3936, a+448, a+432, a+416, 0)
	b = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
P:
	bL = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = bL
	bM = 4678164690465980416
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = bM
	gM = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = gM
	gN = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = gN
	gO = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = gO
	gP = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = gP
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = bM
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = bL
	Fn1312(m, a+4000, a+400, a+384, a+368, 10)
	b = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = 4674622064001286144
	d9 = *(*int32)(unsafe.Add(b, _consts[48]))
	if d9 != 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(b, _consts[48])) = 1
	bN = 4678165789977608192
	*(*int64)(unsafe.Add(b, uint32(a)+3984)) = bN
	bO = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3992)) = bO
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = bN
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = bO
	bP = 0
	*(*int64)(unsafe.Add(b, uint32(a)+4008)) = bP
	*(*int64)(unsafe.Add(b, uint32(a)+4000)) = bP
	Fn1129(m, a+4000, a+352)
	b = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3976)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3968)) = 4644477853214179328
	eb = Fn1352(m)
	b = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+3952)) = base.F64_convert_i32_u(eb)
	bQ = 7
	*(*int64)(unsafe.Add(b, uint32(a)+3960)) = bQ
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = bQ
	gQ = *(*int64)(unsafe.Add(b, uint32(a)+4000))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = gQ
	gR = *(*int64)(unsafe.Add(b, uint32(a)+4008))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = gR
	gS = *(*int64)(unsafe.Add(b, uint32(a)+3968))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = gS
	gT = *(*int64)(unsafe.Add(b, uint32(a)+3976))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = gT
	gU = *(*int64)(unsafe.Add(b, uint32(a)+3952))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = gU
	Fn1516(m, a+3936, a+336, a+320, a+304, 0)
	b = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
Q:
	bR = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = bR
	bS = 4678165789977608192
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = bS
	gV = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = gV
	gW = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = gW
	gX = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = gX
	gY = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = gY
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = bS
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = bR
	Fn1312(m, a+4000, a+288, a+272, a+256, 10)
	b = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = 4674617665954775040
	ef = *(*int32)(unsafe.Add(b, _consts[49]))
	if ef != 0 {
		goto R
	}
	*(*int32)(unsafe.Add(b, _consts[49])) = 1
	bT = 4678166889489235968
	*(*int64)(unsafe.Add(b, uint32(a)+3984)) = bT
	bU = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3992)) = bU
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = bT
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = bU
	bV = 0
	*(*int64)(unsafe.Add(b, uint32(a)+4008)) = bV
	*(*int64)(unsafe.Add(b, uint32(a)+4000)) = bV
	Fn1129(m, a+4000, a+240)
	b = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3976)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3968)) = 4644477853214179328
	eh = Fn1354(m)
	b = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+3952)) = base.F64_convert_i32_u(eh)
	bW = 7
	*(*int64)(unsafe.Add(b, uint32(a)+3960)) = bW
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = bW
	gZ = *(*int64)(unsafe.Add(b, uint32(a)+4000))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = gZ
	g0 = *(*int64)(unsafe.Add(b, uint32(a)+4008))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = g0
	g1 = *(*int64)(unsafe.Add(b, uint32(a)+3968))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = g1
	g2 = *(*int64)(unsafe.Add(b, uint32(a)+3976))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = g2
	g3 = *(*int64)(unsafe.Add(b, uint32(a)+3952))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = g3
	Fn1516(m, a+3936, a+224, a+208, a+192, 0)
	b = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
R:
	bX = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = bX
	bY = 4678166889489235968
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = bY
	g4 = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = g4
	g5 = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = g5
	g6 = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = g6
	g7 = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = g7
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = bY
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = bX
	Fn1312(m, a+4000, a+176, a+160, a+144, 10)
	b = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = 4674061313071120384
	el = Fn1324(m)
	b = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2560)) = base.F64_convert_i32_u(el)
	bZ = 7
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = bZ
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = bZ
	g8 = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = g8
	g9 = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = g9
	ha = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = ha
	hb = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = hb
	hc = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = hc
	Fn1312(m, a+4000, a+128, a+112, a+96, 10)
	b = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = 4675470886977929216
	eo = Fn1335(m)
	b = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2528)) = base.F64_convert_i32_u(eo)
	b0 = 7
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = b0
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = b0
	hd = *(*int64)(unsafe.Add(b, uint32(a)+3920))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = hd
	he = *(*int64)(unsafe.Add(b, uint32(a)+3928))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = he
	hf = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = hf
	hg = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = hg
	hh = *(*int64)(unsafe.Add(b, uint32(a)+2528))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = hh
	Fn1312(m, a+4000, a+80, a+64, a+48, 10)
	b = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	e = *(*float64)(unsafe.Add(b, _consts[22]))
	b1 = *(*int64)(unsafe.Add(b, _consts[23]))
	b2 = b1 + -1
	if 3 < uint64(b2) {
		goto d
	}
	switch base.I32_wrap_i64(b2) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto S
	}
	b3 = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(b3) {
		goto T
	}
	b4 = b3
U:
	n = b4
i:
	f = *(*float64)(unsafe.Add(b, _consts[24]))
	b5 = *(*int64)(unsafe.Add(b, _consts[25]))
	b6 = b5 + -1
	if 3 < uint64(b6) {
		goto e
	}
	switch base.I32_wrap_i64(b6) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto V
	}
	b7 = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(b7) {
		goto W
	}
	b8 = b7
X:
	o = b8
j:
	if n == o {
		goto h
	}
	et = 0
	eu = *(*int32)(unsafe.Add(b, _consts[20]))
	*(*float64)(unsafe.Add(b, uint32(a)+2512)) = base.F64_convert_i32_u(eu)
	b9 = 7
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = b9
	ca = 4675957970629033984
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = ca
	cb = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = cb
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = b9
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = ca
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = cb
	hk = *(*int64)(unsafe.Add(b, _consts[22]))
	*(*int64)(unsafe.Add(b, uint32(a))) = hk
	hl = *(*int64)(unsafe.Add(b, _consts[23]))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = hl
	hm = *(*int64)(unsafe.Add(b, uint32(a)+2512))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = hm
	Fn1160(m, a+4000, a+32, a+16, a)
	b = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	goto r
b:
	j = s<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto f
l:
	if base.F64_ge(c, float64(0)) == 0 {
		goto Y
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto b
	}
Y:
	ez = Fn2603(m, c)
	b = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	j = ez
	goto f
m:
	v = 9221120237041090560
	goto n
a:
	return 0
c:
	k = w<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto g
o:
	if base.F64_ge(d, float64(0)) == 0 {
		goto Z
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto c
	}
Z:
	eA = Fn2603(m, d)
	b = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	k = eA
	goto g
p:
	z = 9221120237041090560
	goto q
s:
	r = p
	goto t
d:
	n = b1<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto i
S:
	if base.F64_ge(e, float64(0)) == 0 {
		goto aa
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto d
	}
aa:
	hi = Fn2603(m, e)
	b = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	n = hi
	goto i
T:
	b4 = 9221120237041090560
	goto U
e:
	o = b5<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto j
V:
	if base.F64_ge(f, float64(0)) == 0 {
		goto ab
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto e
	}
ab:
	hj = Fn2603(m, f)
	b = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	o = hj
	goto j
W:
	b8 = 9221120237041090560
	goto X
}
func Fn2461(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var fJ, mx, b, A, fK, fL, al, y, fM, fN, fO, g, j, k, l, e int32
	var fP, aA, fQ, fR, b8, de, my, fS, df, mz, T, dg, b9, fT, mA, mB int32
	var fU, fV, dh, fW, mC, mD, bi, bj, aB, bk, fX, fY, fZ, f0, bl, f1 int32
	var di, dj, f2, f3, f4, L, bm, U, mE, dk, mF, mG, f5, f6, f7, f8 int32
	var mH, dl, dm, ca, f9, ga, aC, aD, cb, cc, mI, dn, mJ, gb, gc, mK int32
	var gd, ge, mL, gf, gg, gh, gi, gj, gk, gl, gm, gn, N, do, mM, gp int32
	var s, h, am, c, mN, gq, mO, dp, mP, gr, gs, gt, gu, gv, gw, gx int32
	var gy, dq, dr, gz, gA, ds, gB, dt, mQ, gC, an, d, O, cd, ce, gD int32
	var n, aE, gE, gF, cf, cg, i, gG, du, gH, B, V, mR, mS, mT, mU int32
	var mV, mW, mX, gI, gJ, ch, bn, dv, dw, gK, gL, ci, mY, mZ, gM, dx int32
	var m0, cj, dy, gN, gO, gP, gQ, gR, bo, bp, gS, dz, m1, dA, ck, gT int32
	var dB, gU, gV, m2, W, X, G, Y, Z, dC, gW, gX, m3, m4, gY, gZ int32
	var g0, g1, g2, m5, m6, m7, g3, g4, bq, g5, cl, dD, cm, m8, g6, br int32
	var dE, g7, g8, m9, na, dF, nb, bs, aF, cn, nc, dG, g9, nd, ne, dH int32
	var ha, nf, ng, hb, dI, dJ, bt, dK, hc, hd, nh, co, dL, C, ni, bu int32
	var aG, cp, nj, dM, he, nk, nl, dN, hf, nm, nn, hg, dO, hh, hi, no int32
	var dP, dQ, np, nq, aa, nr, bv, aH, cq, ns, dR, hj, nt, nu, dS, hk int32
	var nv, nw, hl, nx, dT, hm, ab, cr, aI, hn, ho, hp, hq, hr, aJ, hs int32
	var ht, hu, hv, hw, aK, aL, cs, ny, dU, hx, nz, nA, dV, nB, hy, dW int32
	var nC, nD, bw, nE, nF, hz, hA, hB, hC, hD, nG, aM, ct, nH, dX, hE int32
	var nI, nJ, dY, hF, nK, nL, hG, hH, nM, bx, nN, hI, hJ, hK, hL, by int32
	var cu, nO, bz, hM, nP, hN, bA, hO, hP, hQ, hR, hS, aN, hT, hU, hV int32
	var hW, hX, nQ, hY, hZ, ao, ap, bB, cv, nR, h0, D, dZ, h1, nS, cw int32
	var h2, h3, nT, aq, h4, nU, bC, h5, h6, nV, h7, bD, d0, h8, h9, ia int32
	var ib, ic, aO, id, d1, aP, d2, ie, d3, ig, cx, ih, ii, bE, bF, ij int32
	var nW, nX, cy, d4, d5, d6, nY, ik, ar, aQ, il, im, in, bG, nZ, io int32
	var ip, cz, iq, ir, d7, is, n0, d8, cA, d9, n1, ea, eb, ec, it, ed int32
	var ac, H, iu, iv, iw, ix, iy, iz, aR, iA, n2, iB, ee, iC, iD, iE int32
	var iF, P, ef, iG, iH, iI, iJ, iK, eg, iL, iM, iN, iO, iP, iQ, as int32
	var iR, eh, iS, cB, n3, iT, n4, iU, iV, n5, iW, bH, iX, iY, iZ, i0 int32
	var i1, i2, i3, at, i4, i5, au, cC, i6, ei, n6, i7, bI, ej, i8, i9 int32
	var ja, jb, jc, jd, cD, cE, cF, je, jf, ek, I, z, J, el, n7, jg int32
	var jh, n8, ji, em, jj, jk, bJ, jl, cG, jm, jn, en, n9, jo, jp, jq int32
	var jr, oa, bK, js, eo, jt, ep, ju, eq, jv, er, jw, t, av, bL, es int32
	var jx, et, ob, jy, jz, jA, cH, jB, jC, jD, eu, jE, jF, oc, jG, ev int32
	var cI, ew, jH, cJ, ex, jI, jJ, jK, ey, jL, ad, ez, aS, cK, od, eA int32
	var jM, oe, of, eB, jN, og, oh, oi, oj, aT, cL, ok, eC, jO, ol, om int32
	var eD, jP, on, oo, cM, bM, jQ, cN, bN, jR, jS, op, jT, jU, jV, oq int32
	var eE, eF, jW, bO, jX, aU, or, os, cO, ot, ou, bP, eG, jY, cP, jZ int32
	var j0, j1, bQ, j2, j3, ov, j4, j5, eH, j6, eI, j7, eJ, ow, j8, j9 int32
	var ox, eK, ka, cQ, eL, kb, oy, bR, aV, cR, oz, eM, kc, oA, oB, eN int32
	var kd, oC, oD, ke, bS, cS, kf, cT, kg, eO, eP, kh, oE, oF, aW, ki int32
	var oG, oH, eQ, oI, oJ, aX, eR, oK, kj, oL, cU, kk, eS, eT, kl, oM int32
	var bT, aY, cV, oN, eU, km, oO, oP, eV, kn, oQ, oR, oS, oT, aZ, cW int32
	var oU, eW, ko, oV, oW, eX, kp, oX, oY, kq, kr, ks, kt, ku, kv, kw int32
	var kx, ky, kz, kA, kB, oZ, kC, o0, kD, bU, kE, o1, kF, bV, kG, o2 int32
	var kH, bW, kI, o3, kJ, bX, cX, kK, cY, kL, eY, eZ, kM, o4, o5, e0 int32
	var kN, e1, o6, kO, bY, o7, cZ, kP, kQ, kR, kS, aw, o8, o9, kT, pa int32
	var bZ, kU, kV, kW, kX, e2, kY, pb, b0, kZ, k0, k1, k2, k3, a0, k4 int32
	var k5, e3, pc, c0, k6, k7, k8, k9, la, a1, lb, lc, ld, b1, le, e4 int32
	var ae, e5, a2, c1, pd, e6, lf, pe, pf, e7, lg, pg, ph, pi, pj, a3 int32
	var c2, pk, e8, lh, pl, pm, e9, li, pn, po, pp, pq, ax, c3, pr, fa int32
	var lj, ps, pt, fb, lk, pu, pv, pw, px, a4, c4, py, fc, ll, pz, pA int32
	var fd, lm, pB, pC, ln, lo, a5, ay, af, ag, a6, a7, b2, c5, ah, Q int32
	var fe, a8, c6, pD, ff, lp, pE, pF, fg, lq, pG, pH, pI, pJ, a9, c7 int32
	var pK, fh, lr, pL, pM, fi, ls, pN, pO, ba, c8, pP, fj, lt, pQ, pR int32
	var fk, lu, pS, pT, pU, pV, bb, c9, pW, fl, lv, pX, pY, fm, lw, pZ int32
	var p0, bc int32
	var p1, p2, p3, lx, fn, ly, lz, fo, lA, da, lB, bd, db, lC, fp, fq int64
	var lD, lE, o, dc, f, be, R, fr, lF, lG, lH, lI, lJ, lK, lL, lM int64
	var lN, lO, p4, lP, p5, lQ, b3, b4, lR, lS, p6, p7, E, u, v, fs int64
	var lT, lU, p8, p9, lV, lW, b5, ft, lX, qa, qb, lY, lZ, qc, qd, qe int64
	var qf, qg, qh, q, az, S, fu, l5, l6, l7, qi, fv, l8, fw, qj, fx int64
	var fy, K, bf, l9, ma, dd, mb, F, fz, qk, ql, bg, ai, fA, mc, fB int64
	var md, me, mf, mg, mh, mi, fC, fD, mj, mk, aj, ak, qm, qn, qo, qp int64
	var qq, qr, qs, qt, qu, qv, qw, qx, qy, qz, ml, mm, b6, b7, mn, qA int64
	var qB, qC, qD, qE, qF, qG, qH, qI, qJ, qK, qL, qM, qN, qO, qP, fE int64
	var fF, bh, fG, mo, mp, qQ, mq, qR, mr, ms, qS, qT, qU, qV, qW, qX int64
	var r, w, p, fH, mt, mu, x, fI, mv, mw int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = mB, mI, m4, nc, ne, ng, nj, nl, nn, nq, ns, nu, nw, ny, nA, nC
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = nE, nG, nH, nJ, nL, nO, nR, n7, ob, od, of, oh, oj, ok, om, oo
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = os, ou, ox, oz, oB, oD, oH, oJ, oL, oN, oP, oR, oT, oU, oW, oY
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = pd, pf, ph, pj, pk, pm, po, pq, pr, pt, pv, px, py, pA, pC, pD
	_, _, _, _, _, _, _, _, _, _, _, _, _ = pF, pH, pJ, pK, pM, pO, pP, pR, pT, pV, pW, pY, p0
	fJ = 0
	mx = m.G0
	b = mx - 8128
	m.G0 = b
	A = b + 448
	fK = b + 447
	fL = A | 8
	al = A | 9
	y = b + 408
	fM = l1
	fN = fJ
	fO = fJ
ay:
	g = fM
	j = fN
	k = fO
	l = 0
a:
	if k^2147483647 < l {
		goto b
	}
	e = l + k
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if fP == 0 {
		goto az
	}
	aA = g
	fQ = fP
aA:
	fR = fQ & 255
	if fR == 0 {
		goto aB
	}
	if fR != 37 {
		goto aC
	}
	b8 = aA
	de = aA
aD:
	my = int32(*(*uint8)(unsafe.Add(a, uint32(b8+1))))
	if my != 37 {
		T = b8
		dg = de
		goto R
	}
	fS = de + 1
	df = b8 + 2
	mz = int32(*(*uint8)(unsafe.Add(a, uint32(df))))
	if mz == 37 {
		b8 = df
		de = fS
		goto aD
	}
	T = df
	dg = fS
R:
	b9 = dg - g
	fT = e ^ 2147483647
	if fT < b9 {
		goto b
	}
	if l0 == 0 {
		goto S
	}
	mA = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if mA&32 != 0 {
		goto S
	}
	mB = Fn2453(m, g, b9, l0)
	a = m.M
S:
	if b9 != 0 {
		g = T
		k = e
		l = b9
		goto a
	}
	fU = T + 1
	fV = -1
	dh = int32(*(*int8)(unsafe.Add(a, uint32(T)+1)))
	fW = dh + -48
	if 9 < uint32(fW) {
		bi = j
		bj = fU
		aB = fV
		bk = dh
		goto T
	}
	mC = int32(*(*uint8)(unsafe.Add(a, uint32(T)+2)))
	if mC != 36 {
		bi = j
		bj = fU
		aB = fV
		bk = dh
		goto T
	}
	mD = int32(*(*int8)(unsafe.Add(a, uint32(T)+3)))
	bi = 1
	bj = T + 3
	aB = fW
	bk = mD
T:
	fX = 0
	fY = bk + -32
	if uint32(fY) <= 31 {
		goto aE
	}
	L = bj
	bm = bk
	U = fX
v:
	if bm != 42 {
		goto aF
	}
	mE = int32(*(*int8)(unsafe.Add(a, uint32(L)+1)))
	dk = mE + -48
	if 9 < uint32(dk) {
		goto U
	}
	mF = int32(*(*uint8)(unsafe.Add(a, uint32(L)+2)))
	if mF != 36 {
		goto U
	}
	if l0 != 0 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(l4+dk<<2))) = 10
	f5 = 0
aH:
	dl = L + 3
	dm = 1
	ca = f5
aI:
	if -1 < ca {
		s = dl
		h = dm
		am = U
		c = ca
		goto p
	}
	s = dl
	h = dm
	am = U | 8192
	c = 0 - ca
p:
	mN = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if mN == 46 {
		goto aJ
	}
	an = s
	d = -1
	O = 0
e:
	cd = an
	ce = 0
aK:
	gD = int32(*(*int8)(unsafe.Add(a, uint32(cd))))
	if uint32(gD+-123) < 4294967238 {
		goto f
	}
	n = cd + 1
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(ce*58+gD)+uint32(_consts[50]))))
	if uint32((aE+-1)&255) < 8 {
		cd = n
		ce = aE
		goto aK
	}
	if aE == 27 {
		goto aL
	}
	if aE == 0 {
		goto f
	}
	if aB < 0 {
		goto aM
	}
	if l0 != 0 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(l4+aB<<2))) = aE
	fM = n
	fN = h
	fO = e
	goto ay
g:
	m.G0 = b + 8128
	return bc
q:
	bc = -1
	goto g
aO:
	*(*int32)(unsafe.Add(a, _consts[51])) = 61
	goto q
b:
	goto aO
h:
	b2 = a5 - ay
	if b2 < ag {
		goto aP
	}
	c5 = b2
aQ:
	if af^2147483647 < c5 {
		goto b
	}
	ah = af + c5
	if ah < c {
		goto aR
	}
	Q = ah
aS:
	if uint32(fT) < uint32(Q) {
		goto b
	}
	fe = a6 & 73728
	if fe != 0 {
		goto w
	}
	if c <= ah {
		goto w
	}
	a8 = Q - ah
	c6 = 256
	pD = base.B2i32(uint32(a8) < uint32(c6))
	if uint32(a8) < uint32(c6) {
		goto aT
	}
	ff = c6
aU:
	if ff == 0 {
		goto aV
	}
	base.MemoryFill(m, b+496, int32(32), ff)
aV:
	if uint32(a8) < uint32(c6) {
		lq = a8
		goto aW
	}
	lp = a8
aX:
	pE = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if pE&32 != 0 {
		goto aY
	}
	pF = Fn2453(m, b+496, 256, l0)
	a = m.M
aY:
	fg = lp + -256
	if 255 < uint32(fg) {
		lp = fg
		goto aX
	}
	lq = fg
aW:
	pG = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if pG&32 != 0 {
		goto w
	}
	pH = Fn2453(m, b+496, lq, l0)
	a = m.M
w:
	pI = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if pI&32 != 0 {
		goto aZ
	}
	pJ = Fn2453(m, a7, af, l0)
	a = m.M
aZ:
	if fe != 65536 {
		goto x
	}
	if c <= ah {
		goto x
	}
	a9 = Q - ah
	c7 = 256
	pK = base.B2i32(uint32(a9) < uint32(c7))
	if uint32(a9) < uint32(c7) {
		goto a0
	}
	fh = c7
a1:
	if fh == 0 {
		goto a2
	}
	base.MemoryFill(m, b+496, int32(48), fh)
a2:
	if uint32(a9) < uint32(c7) {
		ls = a9
		goto a3
	}
	lr = a9
a4:
	pL = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if pL&32 != 0 {
		goto a5
	}
	pM = Fn2453(m, b+496, 256, l0)
	a = m.M
a5:
	fi = lr + -256
	if 255 < uint32(fi) {
		lr = fi
		goto a4
	}
	ls = fi
a3:
	pN = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if pN&32 != 0 {
		goto x
	}
	pO = Fn2453(m, b+496, ls, l0)
	a = m.M
x:
	if ag <= b2 {
		goto V
	}
	ba = c5 - b2
	c8 = 256
	pP = base.B2i32(uint32(ba) < uint32(c8))
	if uint32(ba) < uint32(c8) {
		goto a6
	}
	fj = c8
a7:
	if fj == 0 {
		goto a8
	}
	base.MemoryFill(m, b+496, int32(48), fj)
a8:
	if uint32(ba) < uint32(c8) {
		lu = ba
		goto a9
	}
	lt = ba
ba:
	pQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if pQ&32 != 0 {
		goto bb
	}
	pR = Fn2453(m, b+496, 256, l0)
	a = m.M
bb:
	fk = lt + -256
	if 255 < uint32(fk) {
		lt = fk
		goto ba
	}
	lu = fk
a9:
	pS = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if pS&32 != 0 {
		goto V
	}
	pT = Fn2453(m, b+496, lu, l0)
	a = m.M
V:
	pU = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if pU&32 != 0 {
		goto bc
	}
	pV = Fn2453(m, ay, b2, l0)
	a = m.M
bc:
	if fe != 8192 {
		g = n
		j = h
		k = e
		l = Q
		goto a
	}
	if c <= ah {
		g = n
		j = h
		k = e
		l = Q
		goto a
	}
	bb = Q - ah
	c9 = 256
	pW = base.B2i32(uint32(bb) < uint32(c9))
	if uint32(bb) < uint32(c9) {
		goto bd
	}
	fl = c9
be:
	if fl == 0 {
		goto bf
	}
	base.MemoryFill(m, b+496, int32(32), fl)
bf:
	if uint32(bb) < uint32(c9) {
		lw = bb
		goto bg
	}
	lv = bb
bh:
	pX = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if pX&32 != 0 {
		goto bi
	}
	pY = Fn2453(m, b+496, 256, l0)
	a = m.M
bi:
	fm = lv + -256
	if 255 < uint32(fm) {
		lv = fm
		goto bh
	}
	lw = fm
bg:
	pZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if pZ&32 != 0 {
		g = n
		j = h
		k = e
		l = Q
		goto a
	}
	p0 = Fn2453(m, b+496, lw, l0)
	a = m.M
	g = n
	j = h
	k = e
	l = Q
	goto a
W:
	*(*uint8)(unsafe.Add(a, uint32(b)+407)) = uint8(lo)
	a5 = y
	ay = b + 407
	af = 0
	ag = 1
	a6 = cg
	a7 = 16784227
	goto h
X:
	kr = 26
	ks = aI + B<<(uint(kr)%32)>>31&9
	if uint32(kr) < uint32(d) {
		fE = u
		fF = E
		goto Y
	}
	kt = 27 - d
	ku = kt & 7
	if ku != 0 {
		goto bj
	}
	kz = kt
	fC = 4612530443357519872
	fD = 0
bk:
	if 19 < uint32(d) {
		b6 = fC
		b7 = fD
		goto bl
	}
	kA = kz
	mj = fC
	mk = fD
bm:
	aj = 0
	ak = 4612530443357519872
	Fn2653(m, b+224, mk, mj, aj, ak)
	a = m.M
	qm = *(*int64)(unsafe.Add(a, uint32(b)+224))
	qn = *(*int64)(unsafe.Add(a, uint32(b)+232))
	Fn2653(m, b+208, qm, qn, aj, ak)
	a = m.M
	qo = *(*int64)(unsafe.Add(a, uint32(b)+208))
	qp = *(*int64)(unsafe.Add(a, uint32(b)+216))
	Fn2653(m, b+192, qo, qp, aj, ak)
	a = m.M
	qq = *(*int64)(unsafe.Add(a, uint32(b)+192))
	qr = *(*int64)(unsafe.Add(a, uint32(b)+200))
	Fn2653(m, b+176, qq, qr, aj, ak)
	a = m.M
	qs = *(*int64)(unsafe.Add(a, uint32(b)+176))
	qt = *(*int64)(unsafe.Add(a, uint32(b)+184))
	Fn2653(m, b+160, qs, qt, aj, ak)
	a = m.M
	qu = *(*int64)(unsafe.Add(a, uint32(b)+160))
	qv = *(*int64)(unsafe.Add(a, uint32(b)+168))
	Fn2653(m, b+144, qu, qv, aj, ak)
	a = m.M
	qw = *(*int64)(unsafe.Add(a, uint32(b)+144))
	qx = *(*int64)(unsafe.Add(a, uint32(b)+152))
	Fn2653(m, b+128, qw, qx, aj, ak)
	a = m.M
	qy = *(*int64)(unsafe.Add(a, uint32(b)+128))
	qz = *(*int64)(unsafe.Add(a, uint32(b)+136))
	Fn2653(m, b+112, qy, qz, aj, ak)
	a = m.M
	ml = *(*int64)(unsafe.Add(a, uint32(b)+120))
	mm = *(*int64)(unsafe.Add(a, uint32(b)+112))
	kB = kA + -8
	if kB != 0 {
		kA = kB
		mj = ml
		mk = mm
		goto bm
	}
	b6 = ml
	b7 = mm
bl:
	oZ = int32(*(*uint8)(unsafe.Add(a, uint32(ks))))
	if oZ != 45 {
		goto bn
	}
	kC = b + 64
	mn = int64(-9223372036854775807 - 1)
	o0 = m.G0
	kD = 16
	bU = o0 - kD
	m.G0 = bU
	Fn2655(m, bU, E, u^mn, b7, b6^mn)
	a = m.M
	qA = *(*int64)(unsafe.Add(a, uint32(bU)+8))
	qB = *(*int64)(unsafe.Add(a, uint32(bU)))
	*(*int64)(unsafe.Add(a, uint32(kC))) = qB
	*(*int64)(unsafe.Add(a, uint32(kC)+8)) = qA
	m.G0 = bU + kD
	kE = b + 48
	qC = *(*int64)(unsafe.Add(a, uint32(b)+64))
	qD = *(*int64)(unsafe.Add(a, uint32(b)+72))
	o1 = m.G0
	kF = 16
	bV = o1 - kF
	m.G0 = bV
	Fn2655(m, bV, b7, b6, qC, qD)
	a = m.M
	qE = *(*int64)(unsafe.Add(a, uint32(bV)+8))
	qF = *(*int64)(unsafe.Add(a, uint32(bV)))
	*(*int64)(unsafe.Add(a, uint32(kE))) = qF
	*(*int64)(unsafe.Add(a, uint32(kE)+8)) = qE
	m.G0 = bV + kF
	qG = *(*int64)(unsafe.Add(a, uint32(b)+56))
	qH = *(*int64)(unsafe.Add(a, uint32(b)+48))
	fE = qG ^ int64(-9223372036854775807-1)
	fF = qH
Y:
	cX = *(*int32)(unsafe.Add(a, uint32(b)+492))
	if cX == 0 {
		goto bo
	}
	kK = cX >> 31
	cY = cX ^ kK - kK
	kL = A
bp:
	eY = kL + -1
	eZ = 10
	kM = base.I32_div_u_s(cY, eZ)
	o4 = cY - kM*eZ | 48
	*(*uint8)(unsafe.Add(a, uint32(eY))) = uint8(o4)
	if base.B2i32(uint32(cY) < uint32(eZ)) == 0 {
		cY = kM
		kL = eY
		goto bp
	}
	e0 = eY
bq:
	kN = ab | 2
	e1 = e0 + -2
	o6 = B + 15
	*(*uint8)(unsafe.Add(a, uint32(e1))) = uint8(o6)
	if cX < 0 {
		goto br
	}
	kO = 43
bs:
	*(*uint8)(unsafe.Add(a, uint32(e0+-1))) = uint8(kO)
	bY = b + 448
	bh = fE
	fG = fF
bt:
	o7 = m.G0
	cZ = o7 - 16
	m.G0 = cZ
	kP = base.I32_wrap_i64(int64(uint64(bh) >> 48))
	kQ = kP & 32767
	if uint32(kQ) < 16383 {
		aw = 0
		goto Z
	}
	if 4294967264 < uint32(kQ+-16414) {
		goto bu
	}
	aw = base.I32_wrap_i64(bh>>63) ^ 2147483647
Z:
	m.G0 = cZ + 16
	o8 = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+uint32(_consts[52]))))
	o9 = o8 | B&32
	*(*uint8)(unsafe.Add(a, uint32(bY))) = uint8(o9)
	kT = b + 32
	pa = m.G0
	bZ = pa - 16
	m.G0 = bZ
	if aw != 0 {
		goto bv
	}
	mo = 0
	mr = mo
	ms = mo
bw:
	*(*int64)(unsafe.Add(a, uint32(kT))) = mr
	*(*int64)(unsafe.Add(a, uint32(kT)+8)) = ms
	m.G0 = bZ + 16
	e2 = 16
	kY = b + e2
	qS = *(*int64)(unsafe.Add(a, uint32(b)+32))
	qT = *(*int64)(unsafe.Add(a, uint32(b)+40))
	pb = m.G0
	b0 = pb - e2
	m.G0 = b0
	Fn2655(m, b0, fG, bh, qS, qT^int64(-9223372036854775807-1))
	a = m.M
	qU = *(*int64)(unsafe.Add(a, uint32(b0)+8))
	qV = *(*int64)(unsafe.Add(a, uint32(b0)))
	*(*int64)(unsafe.Add(a, uint32(kY))) = qV
	*(*int64)(unsafe.Add(a, uint32(kY)+8)) = qU
	m.G0 = b0 + e2
	qW = *(*int64)(unsafe.Add(a, uint32(b)+16))
	qX = *(*int64)(unsafe.Add(a, uint32(b)+24))
	r = 0
	Fn2653(m, b, qW, qX, r, 4612530443357519872)
	a = m.M
	w = *(*int64)(unsafe.Add(a, uint32(b)))
	p = *(*int64)(unsafe.Add(a, uint32(b)+8))
	fH = p & 9223372036854775807
	mt = 9223090561878065152
	if fH == mt {
		goto bx
	}
	kZ = base.B2i32(uint64(mt) < uint64(fH))
by:
	if kZ != 0 {
		a0 = 16998400
		goto j
	}
	if base.B2i32(r|w|(0|fH) == 0) == 0 {
		goto bz
	}
	a0 = 16998408
j:
	mu = *(*int64)(unsafe.Add(a, uint32(a0)))
	if mu&4294967296 == 0 {
		goto bA
	}
	k4 = base.I32_wrap_i64(mu)
bB:
	k5 = 1
	e3 = bY + k5
	if e3-(b+448) != k5 {
		c0 = e3
		goto aa
	}
	if base.B2i32(i&8 == 0)&base.B2i32(d < 1)&base.B2i32(k4 == 0) != 0 {
		c0 = e3
		goto aa
	}
	pc = 46
	*(*uint8)(unsafe.Add(a, uint32(bY)+1)) = uint8(pc)
	c0 = bY + 2
aa:
	x = 0
	fI = p & 9223372036854775807
	mv = 9223090561878065152
	if fI == mv {
		goto bC
	}
	k6 = base.B2i32(uint64(mv) < uint64(fI))
bD:
	if k6 != 0 {
		a1 = 16998400
		goto k
	}
	if base.B2i32(x|w|(0|fI) == 0) == 0 {
		goto bE
	}
	a1 = 16998408
k:
	mw = *(*int64)(unsafe.Add(a, uint32(a1)))
	if mw&4294967296 == 0 {
		goto bF
	}
	lb = base.I32_wrap_i64(mw)
bG:
	if lb != 0 {
		bY = c0
		bh = p
		fG = w
		goto bt
	}
	lc = A - e1
	ld = lc + kN
	if 2147483645-ld < d {
		goto b
	}
	b1 = c0 - (b + 448)
	if b1+-2 < d {
		goto bH
	}
	le = b1
bI:
	if d != 0 {
		goto bJ
	}
	e4 = b1
bK:
	ae = e4 + ld
	e5 = i & 73728
	if e5 != 0 {
		goto y
	}
	if c <= ae {
		goto y
	}
	a2 = c - ae
	c1 = 256
	pd = base.B2i32(uint32(a2) < uint32(c1))
	if uint32(a2) < uint32(c1) {
		goto bL
	}
	e6 = c1
bM:
	if e6 == 0 {
		goto bN
	}
	base.MemoryFill(m, b+7872, int32(32), e6)
bN:
	if uint32(a2) < uint32(c1) {
		lg = a2
		goto bO
	}
	lf = a2
bP:
	pe = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if pe&32 != 0 {
		goto bQ
	}
	pf = Fn2453(m, b+7872, 256, l0)
	a = m.M
bQ:
	e7 = lf + -256
	if 255 < uint32(e7) {
		lf = e7
		goto bP
	}
	lg = e7
bO:
	pg = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if pg&32 != 0 {
		goto y
	}
	ph = Fn2453(m, b+7872, lg, l0)
	a = m.M
y:
	pi = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if pi&32 != 0 {
		goto bR
	}
	pj = Fn2453(m, ks, kN, l0)
	a = m.M
bR:
	if e5 != 65536 {
		goto z
	}
	if c <= ae {
		goto z
	}
	a3 = c - ae
	c2 = 256
	pk = base.B2i32(uint32(a3) < uint32(c2))
	if uint32(a3) < uint32(c2) {
		goto bS
	}
	e8 = c2
bT:
	if e8 == 0 {
		goto bU
	}
	base.MemoryFill(m, b+7872, int32(48), e8)
bU:
	if uint32(a3) < uint32(c2) {
		li = a3
		goto bV
	}
	lh = a3
bW:
	pl = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if pl&32 != 0 {
		goto bX
	}
	pm = Fn2453(m, b+7872, 256, l0)
	a = m.M
bX:
	e9 = lh + -256
	if 255 < uint32(e9) {
		lh = e9
		goto bW
	}
	li = e9
bV:
	pn = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if pn&32 != 0 {
		goto z
	}
	po = Fn2453(m, b+7872, li, l0)
	a = m.M
z:
	pp = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if pp&32 != 0 {
		goto bY
	}
	pq = Fn2453(m, b+448, b1, l0)
	a = m.M
bY:
	ax = e4 - b1
	if ax < 1 {
		goto ab
	}
	c3 = 256
	pr = base.B2i32(uint32(ax) < uint32(c3))
	if uint32(ax) < uint32(c3) {
		goto bZ
	}
	fa = c3
b0:
	if fa == 0 {
		goto b1
	}
	base.MemoryFill(m, b+7872, int32(48), fa)
b1:
	if uint32(ax) < uint32(c3) {
		lk = ax
		goto b2
	}
	lj = ax
b3:
	ps = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ps&32 != 0 {
		goto b4
	}
	pt = Fn2453(m, b+7872, 256, l0)
	a = m.M
b4:
	fb = lj + -256
	if 255 < uint32(fb) {
		lj = fb
		goto b3
	}
	lk = fb
b2:
	pu = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if pu&32 != 0 {
		goto ab
	}
	pv = Fn2453(m, b+7872, lk, l0)
	a = m.M
ab:
	pw = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if pw&32 != 0 {
		goto b5
	}
	px = Fn2453(m, e1, lc, l0)
	a = m.M
b5:
	if e5 != 8192 {
		goto A
	}
	if c <= ae {
		goto A
	}
	a4 = c - ae
	c4 = 256
	py = base.B2i32(uint32(a4) < uint32(c4))
	if uint32(a4) < uint32(c4) {
		goto b6
	}
	fc = c4
b7:
	if fc == 0 {
		goto b8
	}
	base.MemoryFill(m, b+7872, int32(32), fc)
b8:
	if uint32(a4) < uint32(c4) {
		lm = a4
		goto b9
	}
	ll = a4
ca:
	pz = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if pz&32 != 0 {
		goto cb
	}
	pA = Fn2453(m, b+7872, 256, l0)
	a = m.M
cb:
	fd = ll + -256
	if 255 < uint32(fd) {
		ll = fd
		goto ca
	}
	lm = fd
b9:
	pB = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if pB&32 != 0 {
		goto A
	}
	pC = Fn2453(m, b+7872, lm, l0)
	a = m.M
A:
	if ae < c {
		goto cc
	}
	ln = ae
cd:
	g = n
	j = h
	k = e
	l = ln
	goto a
B:
	if ez != 8192 {
		goto C
	}
	if c <= ad {
		goto C
	}
	aZ = c - ad
	cW = 256
	oU = base.B2i32(uint32(aZ) < uint32(cW))
	if uint32(aZ) < uint32(cW) {
		goto ce
	}
	eW = cW
cf:
	if eW == 0 {
		goto cg
	}
	base.MemoryFill(m, b+7872, int32(32), eW)
cg:
	if uint32(aZ) < uint32(cW) {
		kp = aZ
		goto ch
	}
	ko = aZ
ci:
	oV = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if oV&32 != 0 {
		goto cj
	}
	oW = Fn2453(m, b+7872, 256, l0)
	a = m.M
cj:
	eX = ko + -256
	if 255 < uint32(eX) {
		ko = eX
		goto ci
	}
	kp = eX
ch:
	oX = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if oX&32 != 0 {
		goto C
	}
	oY = Fn2453(m, b+7872, kp, l0)
	a = m.M
C:
	if ad < c {
		goto ck
	}
	kq = ad
cl:
	g = n
	j = h
	k = e
	l = kq
	goto a
cm:
	if t < 0 {
		eS = t
		goto ac
	}
	if uint32(I) < uint32(J) {
		goto cn
	}
	ke = I + 4
co:
	bS = t
	cS = I
cp:
	kf = *(*int32)(unsafe.Add(a, uint32(cS)))
	if kf == 0 {
		goto cq
	}
	cT = kf
	kg = al
cr:
	eO = kg + -1
	eP = 10
	kh = base.I32_div_u_s(cT, eP)
	oE = cT - kh*eP | 48
	*(*uint8)(unsafe.Add(a, uint32(eO))) = uint8(oE)
	if base.B2i32(uint32(cT) < uint32(eP)) == 0 {
		cT = kh
		kg = eO
		goto cr
	}
	aW = eO
cs:
	if cS == I {
		goto ct
	}
	if uint32(aW) <= uint32(b+448) {
		aX = aW
		goto r
	}
	ki = aW - (b + 448)
	if ki == 0 {
		goto cu
	}
	base.MemoryFill(m, b+448, int32(48), ki)
cu:
	aX = b + 448
r:
	eR = al - aX
	oK = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if oK&32 != 0 {
		goto cv
	}
	if eR < bS {
		goto cw
	}
	kj = bS
cx:
	oL = Fn2453(m, aX, kj, l0)
	a = m.M
cv:
	cU = bS - eR
	kk = cS + 4
	if uint32(ke) <= uint32(kk) {
		eS = cU
		goto ac
	}
	if -1 < cU {
		bS = cU
		cS = kk
		goto cp
	}
	eS = cU
ac:
	eT = 18
	kl = eS + eT
	oM = m.G0
	bT = oM - 256
	m.G0 = bT
	if kl <= eT {
		goto ad
	}
	aY = kl - eT
	cV = 256
	oN = base.B2i32(uint32(aY) < uint32(cV))
	if uint32(aY) < uint32(cV) {
		goto cy
	}
	eU = cV
cz:
	if eU == 0 {
		goto cA
	}
	base.MemoryFill(m, bT, int32(48), eU)
cA:
	if uint32(aY) < uint32(cV) {
		kn = aY
		goto cB
	}
	km = aY
cC:
	oO = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if oO&32 != 0 {
		goto cD
	}
	oP = Fn2453(m, bT, 256, l0)
	a = m.M
cD:
	eV = km + -256
	if 255 < uint32(eV) {
		km = eV
		goto cC
	}
	kn = eV
cB:
	oQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if oQ&32 != 0 {
		goto ad
	}
	oR = Fn2453(m, bT, kn, l0)
	a = m.M
ad:
	m.G0 = bT + 256
	oS = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if oS&32 != 0 {
		goto B
	}
	oT = Fn2453(m, ey, A-ey, l0)
	a = m.M
	goto B
cE:
	a5 = y
	ay = g
	af = 0
	ag = d
	a6 = i
	a7 = 16784227
	goto h
f:
	*(*int32)(unsafe.Add(a, _consts[51])) = 28
	goto q
az:
	if l0 != 0 {
		bc = e
		goto g
	}
	if j != 0 {
		goto cF
	}
	bc = 0
	goto g
aC:
	ge = aA + 1
	mL = int32(*(*uint8)(unsafe.Add(a, uint32(ge))))
	aA = ge
	fQ = mL
	goto aA
aB:
	T = aA
	dg = aA
	goto R
aE:
	fZ = int32(1) << (uint(fY) % 32)
	if fZ&75913 == 0 {
		L = bj
		bm = bk
		U = fX
		goto v
	}
	f0 = fZ
	bl = bj + 1
	f1 = 0
cG:
	di = f0 | f1
	dj = int32(*(*int8)(unsafe.Add(a, uint32(bl))))
	f2 = dj + -32
	if 32 <= uint32(f2) {
		L = bl
		bm = dj
		U = di
		goto v
	}
	f3 = 1
	f4 = f3 << (uint(f2) % 32)
	if f4&75913 != 0 {
		f0 = f4
		bl = bl + f3
		f1 = di
		goto cG
	}
	L = bl
	bm = dj
	U = di
	goto v
aF:
	f9 = 0
	ga = bm + -48
	if 9 < uint32(ga) {
		s = L
		h = bi
		am = U
		c = f9
		goto p
	}
	aC = L
	aD = ga
	cb = f9
ae:
	if 214748364 < uint32(cb) {
		goto cH
	}
	cc = cb * 10
	mI = base.B2i32(uint32(cc^2147483647) < uint32(aD))
	if uint32(cc^2147483647) < uint32(aD) {
		goto cI
	}
	dn = cc + aD
cJ:
	mJ = int32(*(*int8)(unsafe.Add(a, uint32(aC)+1)))
	gb = aC + 1
	gc = mJ + -48
	if uint32(gc) < 10 {
		aC = gb
		aD = gc
		cb = dn
		goto ae
	}
	if uint32(cc^2147483647) < uint32(aD) {
		goto b
	}
	s = gb
	h = bi
	am = U
	c = dn
	goto p
U:
	if bi != 0 {
		goto f
	}
	f6 = L + 1
	if l0 != 0 {
		goto cK
	}
	f7 = 0
	s = f6
	h = f7
	am = U
	c = f7
	goto p
aG:
	mG = *(*int32)(unsafe.Add(a, uint32(l3+dk<<4)))
	f5 = mG
	goto aH
cK:
	f8 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = f8 + 4
	mH = *(*int32)(unsafe.Add(a, uint32(f8)))
	dl = f6
	dm = 0
	ca = mH
	goto aI
cH:
	mK = int32(*(*int8)(unsafe.Add(a, uint32(aC)+1)))
	gd = mK + -48
	if uint32(gd) < 10 {
		aC = aC + 1
		aD = gd
		cb = -1
		goto ae
	}
	goto b
cI:
	dn = -1
	goto cJ
cF:
	gf = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if gf != 0 {
		goto cL
	}
	N = 1
c:
	do = N << 2
cM:
	mM = *(*int32)(unsafe.Add(a, uint32(l4+do)))
	if mM != 0 {
		goto f
	}
	gp = do + 4
	if gp != 40 {
		do = gp
		goto cM
	}
	bc = 1
	goto g
cL:
	Fn2462(m, l3+16, gf, l2)
	a = m.M
	gg = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if gg == 0 {
		N = 2
		goto c
	}
	Fn2462(m, l3+32, gg, l2)
	a = m.M
	gh = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	if gh == 0 {
		N = 3
		goto c
	}
	Fn2462(m, l3+48, gh, l2)
	a = m.M
	gi = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	if gi == 0 {
		N = 4
		goto c
	}
	Fn2462(m, l3+64, gi, l2)
	a = m.M
	gj = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	if gj == 0 {
		N = 5
		goto c
	}
	Fn2462(m, l3+80, gj, l2)
	a = m.M
	gk = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	if gk == 0 {
		N = 6
		goto c
	}
	Fn2462(m, l3+96, gk, l2)
	a = m.M
	gl = *(*int32)(unsafe.Add(a, uint32(l4)+28))
	if gl == 0 {
		N = 7
		goto c
	}
	Fn2462(m, l3+112, gl, l2)
	a = m.M
	gm = *(*int32)(unsafe.Add(a, uint32(l4)+32))
	if gm == 0 {
		N = 8
		goto c
	}
	Fn2462(m, l3+128, gm, l2)
	a = m.M
	gn = *(*int32)(unsafe.Add(a, uint32(l4)+36))
	if gn == 0 {
		N = 9
		goto c
	}
	Fn2462(m, l3+144, gn, l2)
	a = m.M
	bc = 1
	goto g
aJ:
	gq = int32(*(*int8)(unsafe.Add(a, uint32(s)+1)))
	if gq != 42 {
		goto cN
	}
	mO = int32(*(*int8)(unsafe.Add(a, uint32(s)+2)))
	dp = mO + -48
	if 9 < uint32(dp) {
		goto af
	}
	mP = int32(*(*uint8)(unsafe.Add(a, uint32(s)+3)))
	if mP != 36 {
		goto af
	}
	if l0 != 0 {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(l4+dp<<2))) = 10
	an = s + 4
	d = 0
	O = 1
	goto e
cN:
	gw = s + 1
	gx = gq + -48
	if uint32(gx) <= 9 {
		goto cP
	}
	an = gw
	d = 0
	O = 1
	goto e
af:
	if h != 0 {
		goto f
	}
	gt = s + 2
	if l0 != 0 {
		goto cQ
	}
	an = gt
	d = 0
	O = 1
	goto e
cO:
	gr = 4
	gs = *(*int32)(unsafe.Add(a, uint32(l3+dp<<(uint(gr)%32))))
	an = s + gr
	d = gs
	O = base.B2i32(-1 < gs)
	goto e
cQ:
	gu = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = gu + 4
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	an = gt
	d = gv
	O = base.B2i32(-1 < gv)
	goto e
cP:
	gy = gw
	dq = 0
	dr = gx
cR:
	if 214748364 < uint32(dq) {
		ds = -1
		goto cS
	}
	gz = dq * 10
	if uint32(gz^2147483647) < uint32(dr) {
		goto cT
	}
	gA = gz + dr
cU:
	ds = gA
cS:
	gB = 1
	dt = gy + gB
	mQ = int32(*(*int8)(unsafe.Add(a, uint32(dt))))
	gC = mQ + -48
	if uint32(gC) < 10 {
		gy = dt
		dq = ds
		dr = gC
		goto cR
	}
	an = dt
	d = ds
	O = gB
	goto e
cT:
	gA = -1
	goto cU
D:
	cf = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cf&32 != 0 {
		goto q
	}
	cg = am & -65537
	if am&8192 != 0 {
		goto cV
	}
	i = am
cW:
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(cd+0))))
	du = base.I32_extend8_s(gG)
	if gG&15 == 3 {
		goto cX
	}
	gH = du
cY:
	if ce != 0 {
		goto cZ
	}
	B = du
c0:
	switch B + -65 {
	case 0, 4, 5, 6, 32, 36, 37, 38:
		goto c1
	default:
		goto cE
	case 2:
		goto c2
	case 18:
		goto c3
	case 23, 55:
		ch = d
		bn = i
		dv = B
		goto ag
	case 34:
		goto c4
	case 35, 40:
		goto c5
	case 44:
		goto c6
	case 45:
		goto c7
	case 46:
		goto c8
	case 47:
		goto c9
	case 50:
		goto da
	case 52:
		goto db
	}
aL:
	if -1 < aB {
		goto f
	}
	gF = 0
	if l0 == gF {
		g = n
		j = h
		k = e
		l = gF
		goto a
	}
	goto D
aM:
	if l0 != 0 {
		goto dc
	}
	bc = 0
	goto g
aN:
	gE = l3 + aB<<4
	p1 = *(*int64)(unsafe.Add(a, uint32(gE)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = p1
	p2 = *(*int64)(unsafe.Add(a, uint32(gE)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = p2
	goto D
dc:
	Fn2462(m, b+416, aE, l2)
	a = m.M
	goto D
cV:
	i = cg
	goto cW
c1:
	nx = base.B2i32(d < 0)
	if O&nx != 0 {
		goto b
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+416))
	dc = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = 0
	if -1 < dc {
		goto dd
	}
	f = dc ^ int64(-9223372036854775807-1)
	ab = 1
	cr = 0
	aI = 16784237
ah:
	be = 0
	R = 9223090561878065152
	fr = f & 9223372036854775807
	if fr == R {
		goto de
	}
	hn = base.B2i32(uint64(R) < uint64(fr))
df:
	if hn != 0 {
		aJ = 16998400
		goto l
	}
	if base.B2i32(be|o|(9223090561878065152|fr) == 0) == 0 {
		goto dg
	}
	aJ = 16998408
l:
	lF = *(*int64)(unsafe.Add(a, uint32(aJ)))
	if lF&4294967296 == 0 {
		goto dh
	}
	hs = base.I32_wrap_i64(lF)
di:
	lG = 9223090561878065152
	lH = f & 9223372036854775807
	if lH == lG {
		goto dj
	}
	ht = base.B2i32(uint64(lG) < uint64(lH))
dk:
	hu = 0
	if base.B2i32(ht|0 == hu)&base.B2i32(hs != hu) != 0 {
		goto dl
	}
	lI = f & 9223372036854775807
	lJ = 9223090561878065152
	if lI == lJ {
		goto dm
	}
	hv = base.B2i32(uint64(lJ) < uint64(lI))
dn:
	lK = f & 9223372036854775807
	lL = 9223090561878065152
	if lK == lL {
		goto do
	}
	hw = base.B2i32(uint64(lL) < uint64(lK))
dp:
	aK = ab + 3
	if i&8192 != 0 {
		bw = cf
		goto E
	}
	if uint32(c) <= uint32(aK) {
		bw = cf
		goto E
	}
	aL = c - aK
	cs = 256
	ny = base.B2i32(uint32(aL) < uint32(cs))
	if uint32(aL) < uint32(cs) {
		goto dq
	}
	dU = cs
dr:
	if dU == 0 {
		goto ds
	}
	base.MemoryFill(m, b+7872, int32(32), dU)
ds:
	if uint32(aL) < uint32(cs) {
		hy = aL
		dW = cf
		goto dt
	}
	hx = aL
du:
	nz = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if nz&32 != 0 {
		goto dv
	}
	nA = Fn2453(m, b+7872, 256, l0)
	a = m.M
dv:
	dV = hx + -256
	if 255 < uint32(dV) {
		hx = dV
		goto du
	}
	nB = *(*int32)(unsafe.Add(a, uint32(l0)))
	hy = dV
	dW = nB
dt:
	if dW&32 != 0 {
		bw = dW
		goto E
	}
	nC = Fn2453(m, b+7872, hy, l0)
	a = m.M
	nD = *(*int32)(unsafe.Add(a, uint32(l0)))
	bw = nD
E:
	if bw&32 != 0 {
		hz = bw
		goto dw
	}
	nE = Fn2453(m, aI, ab, l0)
	a = m.M
	nF = *(*int32)(unsafe.Add(a, uint32(l0)))
	hz = nF
dw:
	if hz&32 != 0 {
		goto dx
	}
	hA = B & 32
	if hA != 0 {
		goto dy
	}
	hB = 16784539
dz:
	if hA != 0 {
		goto dA
	}
	hC = 16784543
dB:
	if hv|hw != 0 {
		goto dC
	}
	hD = hC
dD:
	nG = Fn2453(m, hD, 3, l0)
	a = m.M
dx:
	if i&73728 != 8192 {
		goto F
	}
	if uint32(c) <= uint32(aK) {
		goto F
	}
	aM = c - aK
	ct = 256
	nH = base.B2i32(uint32(aM) < uint32(ct))
	if uint32(aM) < uint32(ct) {
		goto dE
	}
	dX = ct
dF:
	if dX == 0 {
		goto dG
	}
	base.MemoryFill(m, b+7872, int32(32), dX)
dG:
	if uint32(aM) < uint32(ct) {
		hF = aM
		goto dH
	}
	hE = aM
dI:
	nI = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if nI&32 != 0 {
		goto dJ
	}
	nJ = Fn2453(m, b+7872, 256, l0)
	a = m.M
dJ:
	dY = hE + -256
	if 255 < uint32(dY) {
		hE = dY
		goto dI
	}
	hF = dY
dH:
	nK = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if nK&32 != 0 {
		goto F
	}
	nL = Fn2453(m, b+7872, hF, l0)
	a = m.M
F:
	if uint32(aK) < uint32(c) {
		goto dK
	}
	hG = aK
dL:
	g = n
	j = h
	k = e
	l = hG
	goto a
m:
	nr = m.G0
	bv = nr - 256
	m.G0 = bv
	if c <= aa {
		goto G
	}
	if (i^8192)&73728 != 0 {
		goto G
	}
	aH = c - aa
	cq = 256
	ns = base.B2i32(uint32(aH) < uint32(cq))
	if uint32(aH) < uint32(cq) {
		goto dM
	}
	dR = cq
dN:
	if dR == 0 {
		goto dO
	}
	base.MemoryFill(m, bv, int32(32), dR)
dO:
	if uint32(aH) < uint32(cq) {
		hk = aH
		goto dP
	}
	hj = aH
dQ:
	nt = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if nt&32 != 0 {
		goto dR
	}
	nu = Fn2453(m, bv, 256, l0)
	a = m.M
dR:
	dS = hj + -256
	if 255 < uint32(dS) {
		hj = dS
		goto dQ
	}
	hk = dS
dP:
	nv = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if nv&32 != 0 {
		goto G
	}
	nw = Fn2453(m, bv, hk, l0)
	a = m.M
G:
	m.G0 = bv + 256
	if aa < c {
		goto dS
	}
	hl = aa
dT:
	g = n
	j = h
	k = e
	l = hl
	goto a
ai:
	bt = 0
	dK = dI
dU:
	hc = *(*int32)(unsafe.Add(a, uint32(dK)))
	if hc == 0 {
		C = bt
		goto aj
	}
	hd = b + 372
	if hd != 0 {
		goto dV
	}
	co = 0
dW:
	if co < 0 {
		goto q
	}
	if uint32(dJ-bt) < uint32(co) {
		C = bt
		goto aj
	}
	dL = co + bt
	if uint32(dL) < uint32(dJ) {
		bt = dL
		dK = dK + 4
		goto dU
	}
	C = dL
aj:
	if C < 0 {
		goto b
	}
	ni = m.G0
	bu = ni - 256
	m.G0 = bu
	if c <= C {
		goto H
	}
	if i&73728 != 0 {
		goto H
	}
	aG = c - C
	cp = 256
	nj = base.B2i32(uint32(aG) < uint32(cp))
	if uint32(aG) < uint32(cp) {
		goto dX
	}
	dM = cp
dY:
	if dM == 0 {
		goto dZ
	}
	base.MemoryFill(m, bu, int32(32), dM)
dZ:
	if uint32(aG) < uint32(cp) {
		hf = aG
		goto d0
	}
	he = aG
d1:
	nk = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if nk&32 != 0 {
		goto d2
	}
	nl = Fn2453(m, bu, 256, l0)
	a = m.M
d2:
	dN = he + -256
	if 255 < uint32(dN) {
		he = dN
		goto d1
	}
	hf = dN
d0:
	nm = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if nm&32 != 0 {
		goto H
	}
	nn = Fn2453(m, bu, hf, l0)
	a = m.M
H:
	m.G0 = bu + 256
	if C != 0 {
		goto d3
	}
	aa = 0
	goto m
d4:
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = 0
	*(*uint32)(unsafe.Add(a, uint32(b)+376)) = uint32(lE)
	hb = b + 376
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = hb
	dI = hb
	dJ = -1
	goto ai
c3:
	if d == 0 {
		goto d5
	}
	na = *(*int32)(unsafe.Add(a, uint32(b)+416))
	dI = na
	dJ = d
	goto ai
c2:
	lE = *(*int64)(unsafe.Add(a, uint32(b)+416))
	if base.B2i32(lE == 0) == 0 {
		goto d4
	}
	lo = 0
	goto W
ak:
	g5 = 2147483647
	if uint32(d) < uint32(g5) {
		goto d6
	}
	cl = g5
d7:
	dD = 0
	if cl == dD {
		br = dD
		goto al
	}
	cm = dD
d8:
	m8 = int32(*(*uint8)(unsafe.Add(a, uint32(bq+cm))))
	if m8 == 0 {
		br = cm
		goto al
	}
	g6 = cm + 1
	if cl != g6 {
		cm = g6
		goto d8
	}
	br = cl
al:
	dE = bq + br
	g7 = 0
	g8 = 16784227
	if -1 < d {
		a5 = dE
		ay = bq
		af = g7
		ag = br
		a6 = cg
		a7 = g8
		goto h
	}
	m9 = int32(*(*uint8)(unsafe.Add(a, uint32(dE))))
	if m9 == 0 {
		a5 = dE
		ay = bq
		af = g7
		ag = br
		a6 = cg
		a7 = g8
		goto h
	}
	goto b
da:
	g3 = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if g3 != 0 {
		goto d9
	}
	g4 = 16784553
ea:
	bq = g4
	goto ak
c6:
	m4 = 0
	gY = *(*int32)(unsafe.Add(a, _consts[51]))
	gZ = *(*int32)(unsafe.Add(a, _consts[53]))
	if gZ != 0 {
		g1 = gZ
		goto eb
	}
	g0 = 16998892
	*(*int32)(unsafe.Add(a, _consts[53])) = g0
	g1 = g0
eb:
	if 76 < uint32(gY) {
		goto ec
	}
	g2 = gY
ed:
	m5 = int32(*(*uint16)(unsafe.Add(a, uint32(g2<<1)+uint32(_consts[54]))))
	m6 = *(*int32)(unsafe.Add(a, uint32(g1)+20))
	m7 = Fn2456(m, m5+16981488, m6)
	a = m.M
	bq = m7
	goto ak
c4:
	m3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+416)))
	lo = m3
	goto W
d:
	if O&base.B2i32(G < 0) != 0 {
		goto b
	}
	if O != 0 {
		goto ee
	}
	dC = Y
ef:
	lD = *(*int64)(unsafe.Add(a, uint32(b)+416))
	if lD != 0 {
		goto am
	}
	if G != 0 {
		goto am
	}
	a5 = y
	ay = y
	af = X
	ag = 0
	a6 = dC
	a7 = Z
	goto h
s:
	if 4294967296 <= uint64(bd) {
		goto eg
	}
	dA = y
	fq = bd
eh:
	if fq == 0 {
		W = dA
		X = bo
		G = d
		Y = i
		Z = bp
		goto d
	}
	ck = base.I32_wrap_i64(fq)
	gT = dA
ei:
	dB = gT + -1
	gU = 10
	gV = base.I32_div_u_s(ck, gU)
	m2 = ck - gV*gU | 48
	*(*uint8)(unsafe.Add(a, uint32(dB))) = uint8(m2)
	if 9 < uint32(ck) {
		ck = gV
		gT = dB
		goto ei
	}
	W = dB
	X = bo
	G = d
	Y = i
	Z = bp
	goto d
c5:
	da = *(*int64)(unsafe.Add(a, uint32(b)+416))
	if -1 < da {
		goto ej
	}
	lB = 0 - da
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = lB
	bo = 1
	bp = 16784227
	bd = lB
	goto s
c8:
	lz = *(*int64)(unsafe.Add(a, uint32(b)+416))
	if lz == 0 {
		cj = y
		goto ek
	}
	gM = y
	fo = lz
el:
	dx = gM + -1
	m0 = base.I32_wrap_i64(fo)&7 | 48
	*(*uint8)(unsafe.Add(a, uint32(dx))) = uint8(m0)
	lA = int64(uint64(fo) >> 3)
	if lA != 0 {
		gM = dx
		fo = lA
		goto el
	}
	cj = dx
ek:
	dy = 0
	gN = 16784227
	if i&8 == dy {
		W = cj
		X = dy
		G = d
		Y = i
		Z = gN
		goto d
	}
	gO = b + 409 - cj
	if gO < d {
		goto em
	}
	gP = gO
en:
	W = cj
	X = dy
	G = gP
	Y = i
	Z = gN
	goto d
ag:
	dw = 0
	gK = 16784227
	lx = *(*int64)(unsafe.Add(a, uint32(b)+416))
	if base.B2i32(lx == 0) == dw {
		goto eo
	}
	W = y
	X = dw
	G = ch
	Y = bn
	Z = gK
	goto d
c9:
	gI = 8
	if uint32(gI) < uint32(d) {
		goto ep
	}
	gJ = gI
eq:
	ch = gJ
	bn = i | 8
	dv = 120
	goto ag
c7:
	V = 0
	switch ce {
	case 0:
		goto er
	case 1:
		goto es
	case 2:
		goto et
	case 3:
		goto eu
	case 4:
		goto ev
	default:
		g = n
		j = h
		k = e
		l = V
		goto a
	case 6:
		goto ew
	case 7:
		goto ex
	}
db:
	p3 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	bo = 0
	bp = 16784227
	bd = p3
	goto s
cX:
	gH = du & -45
	goto cY
cZ:
	B = gH
	goto c0
ex:
	mX = *(*int32)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(mX))) = base.I64_extend_i32_s(e)
	g = n
	j = h
	k = e
	l = V
	goto a
ew:
	mW = *(*int32)(unsafe.Add(a, uint32(b)+416))
	*(*int32)(unsafe.Add(a, uint32(mW))) = e
	g = n
	j = h
	k = e
	l = V
	goto a
ev:
	mV = *(*int32)(unsafe.Add(a, uint32(b)+416))
	*(*uint8)(unsafe.Add(a, uint32(mV))) = uint8(e)
	g = n
	j = h
	k = e
	l = V
	goto a
eu:
	mU = *(*int32)(unsafe.Add(a, uint32(b)+416))
	*(*uint16)(unsafe.Add(a, uint32(mU))) = uint16(e)
	g = n
	j = h
	k = e
	l = V
	goto a
et:
	mT = *(*int32)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(mT))) = base.I64_extend_i32_s(e)
	g = n
	j = h
	k = e
	l = V
	goto a
es:
	mS = *(*int32)(unsafe.Add(a, uint32(b)+416))
	*(*int32)(unsafe.Add(a, uint32(mS))) = e
	g = n
	j = h
	k = e
	l = V
	goto a
er:
	mR = *(*int32)(unsafe.Add(a, uint32(b)+416))
	*(*int32)(unsafe.Add(a, uint32(mR))) = e
	g = n
	j = h
	k = e
	l = V
	goto a
ep:
	gJ = d
	goto eq
eo:
	gL = y
	fn = lx
ey:
	ci = gL + -1
	mY = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(fn)&15)+uint32(_consts[52]))))
	mZ = mY | dv&32
	*(*uint8)(unsafe.Add(a, uint32(ci))) = uint8(mZ)
	ly = int64(uint64(fn) >> 4)
	if ly != 0 {
		gL = ci
		fn = ly
		goto ey
	}
	if bn&8 == 0 {
		W = ci
		X = dw
		G = ch
		Y = bn
		Z = gK
		goto d
	}
	W = ci
	X = 2
	G = ch
	Y = bn
	Z = int32(uint32(dv)>>4) + 16784227
	goto d
em:
	gP = d
	goto en
ej:
	if i&2048 != 0 {
		bo = 1
		bp = 16784228
		bd = da
		goto s
	}
	gQ = i & 1
	if gQ != 0 {
		goto ez
	}
	gR = 16784227
eA:
	bo = gQ
	bp = gR
	bd = da
	goto s
ez:
	gR = 16784229
	goto eA
eg:
	gS = y
	db = bd
eB:
	dz = gS + -1
	lC = 10
	fp = base.I64_div_u_s(db, lC)
	m1 = base.I32_wrap_i64(db-fp*lC) | 48
	*(*uint8)(unsafe.Add(a, uint32(dz))) = uint8(m1)
	if 42949672959 < uint64(db) {
		gS = dz
		db = fp
		goto eB
	}
	dA = dz
	fq = fp
	goto eh
ee:
	dC = Y & -65537
	goto ef
am:
	gW = y - W + base.B2i32(lD == 0)
	if gW < G {
		goto eC
	}
	gX = gW
eD:
	a5 = y
	ay = W
	af = X
	ag = gX
	a6 = dC
	a7 = Z
	goto h
eC:
	gX = G
	goto eD
ec:
	g2 = 0
	goto ed
d9:
	g4 = g3
	goto ea
d6:
	cl = d
	goto d7
d5:
	dF = 0
	nb = m.G0
	bs = nb - 256
	m.G0 = bs
	if c <= dF {
		goto I
	}
	if i&73728 != 0 {
		goto I
	}
	aF = c - dF
	cn = 256
	nc = base.B2i32(uint32(aF) < uint32(cn))
	if uint32(aF) < uint32(cn) {
		goto eE
	}
	dG = cn
eF:
	if dG == 0 {
		goto eG
	}
	base.MemoryFill(m, bs, int32(32), dG)
eG:
	if uint32(aF) < uint32(cn) {
		ha = aF
		goto eH
	}
	g9 = aF
eI:
	nd = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if nd&32 != 0 {
		goto eJ
	}
	ne = Fn2453(m, bs, 256, l0)
	a = m.M
eJ:
	dH = g9 + -256
	if 255 < uint32(dH) {
		g9 = dH
		goto eI
	}
	ha = dH
eH:
	nf = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if nf&32 != 0 {
		goto I
	}
	ng = Fn2453(m, bs, ha, l0)
	a = m.M
I:
	m.G0 = bs + 256
	aa = dF
	goto m
eE:
	dG = aF
	goto eF
dV:
	nh = Fn2458(m, hd, hc, 0)
	a = m.M
	co = nh
	goto dW
dX:
	dM = aG
	goto dY
d3:
	hg = 0
	dO = dI
eK:
	hh = *(*int32)(unsafe.Add(a, uint32(dO)))
	if hh == 0 {
		aa = C
		goto m
	}
	hi = b + 372
	if hi != 0 {
		goto eL
	}
	dP = 0
eM:
	dQ = dP + hg
	if uint32(C) < uint32(dQ) {
		aa = C
		goto m
	}
	np = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if np&32 != 0 {
		goto eN
	}
	nq = Fn2453(m, b+372, dP, l0)
	a = m.M
eN:
	if uint32(dQ) < uint32(C) {
		hg = dQ
		dO = dO + 4
		goto eK
	}
	aa = C
	goto m
eL:
	no = Fn2458(m, hi, hh, 0)
	a = m.M
	dP = no
	goto eM
dM:
	dR = aH
	goto dN
dS:
	hl = c
	goto dT
dd:
	if i&2048 != 0 {
		f = dc
		ab = 1
		cr = 0
		aI = 16784240
		goto ah
	}
	dT = i & 1
	if dT != 0 {
		goto eO
	}
	hm = 16784238
eP:
	f = dc
	ab = dT
	cr = base.B2i32(dT == 0)
	aI = hm
	goto ah
eO:
	hm = 16784243
	goto eP
de:
	hn = base.B2i32(o != be)
	goto df
dg:
	if R&f < 0 {
		goto eQ
	}
	if f == R {
		goto eR
	}
	ho = base.B2i32(f < R)
eS:
	if ho == 0 {
		goto eT
	}
	aJ = 16998416
	goto l
eU:
	if o^be|(f^R) == 0 {
		goto eV
	}
	hr = 16998424
eW:
	aJ = hr
	goto l
eT:
	if o^be|(f^R) == 0 {
		goto eX
	}
	hq = 16998424
eY:
	aJ = hq
	goto l
eQ:
	if f == R {
		goto eZ
	}
	hp = base.B2i32(R < f)
e0:
	if hp == 0 {
		goto eU
	}
	aJ = 16998416
	goto l
eR:
	ho = base.B2i32(uint64(o) < uint64(be))
	goto eS
eZ:
	hp = base.B2i32(uint64(be) < uint64(o))
	goto e0
eX:
	hq = 16998408
	goto eY
eV:
	hr = 16998408
	goto eW
dh:
	hs = 1
	goto di
dl:
	hH = b + 352
	nM = m.G0
	bx = nM - 16
	m.G0 = bx
	nN = Fn2657(m, o, f, o, f)
	a = m.M
	if nN == 0 {
		goto e1
	}
	b3 = o
	b4 = f
	bz = 0
t:
	*(*int32)(unsafe.Add(a, uint32(b+492))) = bz
	*(*int64)(unsafe.Add(a, uint32(hH)+8)) = b4
	*(*int64)(unsafe.Add(a, uint32(hH))) = b3
	m.G0 = bx + 16
	hM = b + 336
	lR = *(*int64)(unsafe.Add(a, uint32(b)+352))
	lS = *(*int64)(unsafe.Add(a, uint32(b)+360))
	nP = m.G0
	hN = 16
	bA = nP - hN
	m.G0 = bA
	Fn2655(m, bA, lR, lS, lR, lS)
	a = m.M
	p6 = *(*int64)(unsafe.Add(a, uint32(bA)+8))
	p7 = *(*int64)(unsafe.Add(a, uint32(bA)))
	*(*int64)(unsafe.Add(a, uint32(hM))) = p7
	*(*int64)(unsafe.Add(a, uint32(hM)+8)) = p6
	m.G0 = bA + hN
	E = *(*int64)(unsafe.Add(a, uint32(b)+336))
	u = *(*int64)(unsafe.Add(a, uint32(b)+344))
	v = 0
	fs = u & 9223372036854775807
	lT = 9223090561878065152
	if fs == lT {
		goto e2
	}
	hO = base.B2i32(uint64(lT) < uint64(fs))
e3:
	if hO != 0 {
		aN = 16998400
		goto n
	}
	if base.B2i32(v|E|(0|fs) == 0) == 0 {
		goto e4
	}
	aN = 16998408
n:
	lU = *(*int64)(unsafe.Add(a, uint32(aN)))
	if lU&4294967296 == 0 {
		goto e5
	}
	hT = base.I32_wrap_i64(lU)
e6:
	if hT == 0 {
		goto e7
	}
	hU = *(*int32)(unsafe.Add(a, uint32(b)+492))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = hU + -1
	hV = B | 32
	if hV != 97 {
		goto e8
	}
	goto X
dj:
	ht = base.B2i32(o != 0)
	goto dk
dm:
	hv = base.B2i32(o != 0)
	goto dn
do:
	hw = base.B2i32(o != 0)
	goto dp
dq:
	dU = aL
	goto dr
dy:
	hB = 16784341
	goto dz
dA:
	hC = 16784377
	goto dB
dC:
	hD = hB
	goto dD
dE:
	dX = aM
	goto dF
dK:
	hG = c
	goto dL
e1:
	hI = 0
	hJ = base.I32_wrap_i64(int64(uint64(f) >> 48))
	hK = 32767
	hL = hJ & hK
	if hL == hK {
		b3 = o
		b4 = f
		bz = hI
		goto t
	}
	if hL != 0 {
		goto e9
	}
	if o|f&281474976710655 == 0 {
		b3 = o
		b4 = f
		bz = hI
		goto t
	}
	lM = 16
	lN = f<<(uint(lM)%64) | int64(uint64(o)>>48)
	if lN != 0 {
		goto fa
	}
	lO = base.I64_clz(o<<(uint(lM)%64)) + 64
fb:
	by = base.I32_wrap_i64(lO)
	cu = 127
	Fn2670(m, bx, o, f, (by+1)&cu)
	a = m.M
	p4 = *(*int64)(unsafe.Add(a, uint32(bx)))
	nO = base.B2i32(uint32(by&cu) < 111)
	if uint32(by&cu) < 111 {
		goto fc
	}
	lP = 0
fd:
	p5 = *(*int64)(unsafe.Add(a, uint32(bx)+8))
	if uint32(by&cu) < 111 {
		goto fe
	}
	lQ = 0
ff:
	b3 = lP
	b4 = f&int64(-9223372036854775807-1) | lQ | 4611123068473966592
	bz = -16382 - by
	goto t
e9:
	b3 = o
	b4 = f&-9223090561878065153 | 4611123068473966592
	bz = hJ&32767 + -16382
	goto t
fa:
	lO = base.I64_clz(lN)
	goto fb
fc:
	lP = p4
	goto fd
fe:
	lQ = p5 & 281474976710655
	goto ff
an:
	cv = 0
	nR = base.B2i32(ao < cv)
	if ao < cv {
		goto fg
	}
	h0 = 6912
fh:
	D = b + 496 + h0
	dZ = D
	b5 = lV
	ft = lW
fi:
	h1 = 0
	nS = m.G0
	cw = nS - 16
	m.G0 = cw
	if b5 < 0 {
		aq = h1
		goto J
	}
	h2 = base.I32_wrap_i64(int64(uint64(b5) >> 48))
	h3 = h2 & 32767
	if uint32(h3) < 16383 {
		aq = h1
		goto J
	}
	if uint32(h3+-16415) < 4294967264 {
		aq = -1
		goto J
	}
	Fn2669(m, cw, ft, b5&281474976710655|281474976710656, (111-h2)&127)
	a = m.M
	nT = *(*int32)(unsafe.Add(a, uint32(cw)))
	aq = nT
J:
	m.G0 = cw + 16
	*(*int32)(unsafe.Add(a, uint32(dZ))) = aq
	h4 = b + 304
	nU = m.G0
	bC = nU - 16
	m.G0 = bC
	if aq != 0 {
		goto fj
	}
	lX = 0
	lY = lX
	lZ = lX
fk:
	*(*int64)(unsafe.Add(a, uint32(h4))) = lY
	*(*int64)(unsafe.Add(a, uint32(h4)+8)) = lZ
	m.G0 = bC + 16
	h6 = b + 288
	qc = *(*int64)(unsafe.Add(a, uint32(b)+304))
	qd = *(*int64)(unsafe.Add(a, uint32(b)+312))
	nV = m.G0
	h7 = 16
	bD = nV - h7
	m.G0 = bD
	Fn2655(m, bD, ft, b5, qc, qd^int64(-9223372036854775807-1))
	a = m.M
	qe = *(*int64)(unsafe.Add(a, uint32(bD)+8))
	qf = *(*int64)(unsafe.Add(a, uint32(bD)))
	*(*int64)(unsafe.Add(a, uint32(h6))) = qf
	*(*int64)(unsafe.Add(a, uint32(h6)+8)) = qe
	m.G0 = bD + h7
	qg = *(*int64)(unsafe.Add(a, uint32(b)+288))
	qh = *(*int64)(unsafe.Add(a, uint32(b)+296))
	q = 0
	Fn2653(m, b+272, qg, qh, q, 4619810130798575616)
	a = m.M
	d0 = dZ + 4
	az = *(*int64)(unsafe.Add(a, uint32(b)+272))
	S = *(*int64)(unsafe.Add(a, uint32(b)+280))
	fu = S & 9223372036854775807
	l5 = 9223090561878065152
	if fu == l5 {
		goto fl
	}
	h8 = base.B2i32(uint64(l5) < uint64(fu))
fm:
	if h8 != 0 {
		aO = 16998400
		goto o
	}
	if base.B2i32(q|az|(0|fu) == 0) == 0 {
		goto fn
	}
	aO = 16998408
o:
	l6 = *(*int64)(unsafe.Add(a, uint32(aO)))
	if l6&4294967296 == 0 {
		goto fo
	}
	id = base.I32_wrap_i64(l6)
fp:
	if id != 0 {
		dZ = d0
		b5 = S
		ft = az
		goto fi
	}
	if 1 <= ao {
		goto fq
	}
	d4 = d0
	d5 = D
	d6 = ao
fr:
	if -1 < d6 {
		ac = d4
		H = d5
		goto fs
	}
	nY = base.I32_div_u_s(ap+45, int32(9))
	ik = nY + 1
	ar = d4
	aQ = d5
	il = d6
ft:
	im = 0 - il
	in = 9
	if uint32(im) < uint32(in) {
		goto fu
	}
	bG = in
fv:
	if uint32(aQ) < uint32(ar) {
		goto fw
	}
	nZ = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if nZ != 0 {
		goto fx
	}
	io = 4
fy:
	cA = ar
	d9 = io
ao:
	n1 = *(*int32)(unsafe.Add(a, uint32(b)+492))
	ea = n1 + bG
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = ea
	eb = aQ + d9
	if bB == 102 {
		goto fz
	}
	ec = eb
fA:
	it = 2
	if ik < (cA-ec)>>(uint(it)%32) {
		goto fB
	}
	ed = cA
fC:
	if ea < 0 {
		ar = ed
		aQ = eb
		il = ea
		goto ft
	}
	ac = ed
	H = eb
fs:
	if uint32(ac) <= uint32(H) {
		aR = 0
		goto ap
	}
	iu = (D - H) >> 2 * 9
	iv = *(*int32)(unsafe.Add(a, uint32(H)))
	if uint32(iv) < 10 {
		aR = iu
		goto ap
	}
	iw = 10
	ix = iu
fD:
	iy = ix + 1
	iz = iw * 10
	if uint32(iz) <= uint32(iv) {
		iw = iz
		ix = iy
		goto fD
	}
	aR = iy
ap:
	if bB == 102 {
		goto fE
	}
	iA = aR
fF:
	n2 = base.B2i32(bB == 103)
	iB = ap - iA - base.B2i32(ap != 0)&n2
	if (ac-D)>>2*9+-9 <= iB {
		ek = ac
		I = H
		z = aR
		goto fG
	}
	if ao < cv {
		goto fH
	}
	ee = -58620
fI:
	iC = iB + 147456
	iD = 9
	iE = base.I32_div_s(iC, iD)
	iF = iE << 2
	P = b + 496 + ee + iF
	ef = iC - iE*iD
	if 7 < ef {
		as = 10
		goto aq
	}
	iG = 8 - ef
	iH = 7
	iI = iG & iH
	if uint32(ef+-1) < uint32(iH) {
		iM = 10
		goto fJ
	}
	iJ = 10
	iK = iG & -8
fK:
	eg = iJ * 100000000
	iL = iK + -8
	if iL != 0 {
		iJ = eg
		iK = iL
		goto fK
	}
	if iI == 0 {
		as = eg
		goto aq
	}
	iM = eg
fJ:
	iN = iM
	iO = iI
fL:
	iP = iN * 10
	iQ = iO + -1
	if iQ != 0 {
		iN = iP
		iO = iQ
		goto fL
	}
	as = iP
aq:
	iR = P + 4
	eh = *(*int32)(unsafe.Add(a, uint32(P)))
	iS = base.I32_div_u_s(eh, as)
	cB = eh - iS*as
	if cB != 0 {
		goto fM
	}
	if iR == ac {
		cD = H
		cE = aR
		cF = P
		goto K
	}
fM:
	if iS&1 != 0 {
		goto fN
	}
	fx = 4643211215818981376
	fy = 0
	if as != 1000000000 {
		K = fy
		bf = fx
		goto L
	}
	if uint32(P) <= uint32(H) {
		K = fy
		bf = fx
		goto L
	}
	n3 = int32(*(*uint8)(unsafe.Add(a, uint32(P+-4))))
	if n3&1 == 0 {
		K = fy
		bf = fx
		goto L
	}
fN:
	K = 1
	bf = 4643211215818981376
L:
	if iR == ac {
		goto fO
	}
	l9 = 4611545280939032576
fP:
	iT = int32(uint32(as) >> 1)
	if cB == iT {
		goto fQ
	}
	ma = 4611545280939032576
fR:
	if uint32(cB) < uint32(iT) {
		goto fS
	}
	dd = ma
fT:
	if cr != 0 {
		F = bf
		fz = dd
		goto ar
	}
	n4 = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	if n4 != 45 {
		F = bf
		fz = dd
		goto ar
	}
	mb = int64(-9223372036854775807 - 1)
	F = bf ^ mb
	fz = dd | mb
ar:
	iU = eh - cB
	*(*int32)(unsafe.Add(a, uint32(P))) = iU
	iV = b + 256
	n5 = m.G0
	iW = 16
	bH = n5 - iW
	m.G0 = bH
	Fn2655(m, bH, K, F, 0, fz)
	a = m.M
	qk = *(*int64)(unsafe.Add(a, uint32(bH)+8))
	ql = *(*int64)(unsafe.Add(a, uint32(bH)))
	*(*int64)(unsafe.Add(a, uint32(iV))) = ql
	*(*int64)(unsafe.Add(a, uint32(iV)+8)) = qk
	m.G0 = bH + iW
	bg = *(*int64)(unsafe.Add(a, uint32(b)+256))
	ai = *(*int64)(unsafe.Add(a, uint32(b)+264))
	iX = 16998400
	fA = ai & 9223372036854775807
	mc = 9223090561878065152
	if fA == mc {
		goto fU
	}
	iY = base.B2i32(uint64(mc) < uint64(fA))
fV:
	if iY != 0 {
		at = iX
		goto i
	}
	fB = F & 9223372036854775807
	md = 9223090561878065152
	if fB == md {
		goto fW
	}
	iZ = base.B2i32(uint64(md) < uint64(fB))
fX:
	if iZ != 0 {
		at = iX
		goto i
	}
	if base.B2i32(K|bg|(fB|fA) == 0) == 0 {
		goto fY
	}
	at = 16998408
i:
	me = *(*int64)(unsafe.Add(a, uint32(at)))
	if me&4294967296 == 0 {
		goto fZ
	}
	i4 = base.I32_wrap_i64(me)
f0:
	if i4 == 0 {
		cD = H
		cE = aR
		cF = P
		goto K
	}
	i5 = iU + as
	*(*int32)(unsafe.Add(a, uint32(P))) = i5
	if uint32(i5) < 1000000000 {
		bI = H
		ej = P
		goto f1
	}
	au = b + 492 + (ee + iF)
	cC = H
f2:
	*(*int32)(unsafe.Add(a, uint32(au+4))) = 0
	if uint32(cC) <= uint32(au) {
		ei = cC
		goto f3
	}
	i6 = cC + -4
	*(*int32)(unsafe.Add(a, uint32(i6))) = 0
	ei = i6
f3:
	n6 = *(*int32)(unsafe.Add(a, uint32(au)))
	i7 = n6 + 1
	*(*int32)(unsafe.Add(a, uint32(au))) = i7
	if 999999999 < uint32(i7) {
		au = au + -4
		cC = ei
		goto f2
	}
	bI = ei
	ej = au + 0
f1:
	i8 = (D - bI) >> 2 * 9
	i9 = *(*int32)(unsafe.Add(a, uint32(bI)))
	if uint32(i9) < 10 {
		cD = bI
		cE = i8
		cF = ej
		goto K
	}
	ja = 10
	jb = i8
f4:
	jc = jb + 1
	jd = ja * 10
	if uint32(jd) <= uint32(i9) {
		ja = jd
		jb = jc
		goto f4
	}
	cD = bI
	cE = jc
	cF = ej
K:
	je = cF + 4
	if uint32(je) < uint32(ac) {
		goto f5
	}
	jf = ac
f6:
	ek = jf
	I = cD
	z = cE
fG:
	J = ek
	el = ek - D
f7:
	n7 = base.B2i32(uint32(J) <= uint32(I))
	if uint32(J) <= uint32(I) {
		goto f8
	}
	jg = -4
	jh = J + jg
	n8 = *(*int32)(unsafe.Add(a, uint32(jh)))
	if n8 == 0 {
		J = jh
		el = el + jg
		goto f7
	}
f8:
	if bB == 103 {
		goto f9
	}
	t = ap
	av = B
	bL = i & 8
M:
	es = t | bL
	if es != 0 {
		goto ga
	}
	jx = 2147483646
gb:
	if jx < t {
		goto b
	}
	et = t + base.B2i32(es != 0) + 1
	ob = base.B2i32(av&-33 != 70)
	if av&-33 != 70 {
		goto gc
	}
	if et^2147483647 < z {
		goto b
	}
	jy = 0
	if jy < z {
		goto gd
	}
	jz = jy
ge:
	jK = jz
	ey = cr
gf:
	jL = jK + et
	if ab^2147483647 < jL {
		goto b
	}
	ad = jL + ab
	ez = i & 73728
	if ez != 0 {
		goto N
	}
	if c <= ad {
		goto N
	}
	aS = c - ad
	cK = 256
	od = base.B2i32(uint32(aS) < uint32(cK))
	if uint32(aS) < uint32(cK) {
		goto gg
	}
	eA = cK
gh:
	if eA == 0 {
		goto gi
	}
	base.MemoryFill(m, b+7872, int32(32), eA)
gi:
	if uint32(aS) < uint32(cK) {
		jN = aS
		goto gj
	}
	jM = aS
gk:
	oe = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if oe&32 != 0 {
		goto gl
	}
	of = Fn2453(m, b+7872, 256, l0)
	a = m.M
gl:
	eB = jM + -256
	if 255 < uint32(eB) {
		jM = eB
		goto gk
	}
	jN = eB
gj:
	og = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if og&32 != 0 {
		goto N
	}
	oh = Fn2453(m, b+7872, jN, l0)
	a = m.M
N:
	oi = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if oi&32 != 0 {
		goto gm
	}
	oj = Fn2453(m, aI, ab, l0)
	a = m.M
gm:
	if ez != 65536 {
		goto O
	}
	if c <= ad {
		goto O
	}
	aT = c - ad
	cL = 256
	ok = base.B2i32(uint32(aT) < uint32(cL))
	if uint32(aT) < uint32(cL) {
		goto gn
	}
	eC = cL
gp:
	if eC == 0 {
		goto gq
	}
	base.MemoryFill(m, b+7872, int32(48), eC)
gq:
	if uint32(aT) < uint32(cL) {
		jP = aT
		goto gr
	}
	jO = aT
gs:
	ol = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ol&32 != 0 {
		goto gt
	}
	om = Fn2453(m, b+7872, 256, l0)
	a = m.M
gt:
	eD = jO + -256
	if 255 < uint32(eD) {
		jO = eD
		goto gs
	}
	jP = eD
gr:
	on = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if on&32 != 0 {
		goto O
	}
	oo = Fn2453(m, b+7872, jP, l0)
	a = m.M
O:
	if av&-33 != 70 {
		goto cm
	}
	if uint32(D) < uint32(I) {
		goto gu
	}
	cM = I
gv:
	bM = cM
gw:
	jQ = *(*int32)(unsafe.Add(a, uint32(bM)))
	if jQ == 0 {
		goto gx
	}
	cN = jQ
	bN = 8
gy:
	jR = 10
	jS = base.I32_div_u_s(cN, jR)
	op = cN - jS*jR | 48
	*(*uint8)(unsafe.Add(a, uint32(b+448+bN))) = uint8(op)
	jT = bN + -1
	if 9 < uint32(cN) {
		cN = jS
		bN = jT
		goto gy
	}
	jU = bN + 0
	jV = jU + (b + 448)
	if bM == cM {
		goto gz
	}
	if bN+1 < 2 {
		aU = jV
		goto u
	}
	eE = jU
gA:
	eF = b + 448
	jW = fK + eE
	if uint32(eF) < uint32(jW) {
		goto gB
	}
	bO = jW
gC:
	jX = eE + eF - bO
	if jX == 0 {
		aU = bO
		goto u
	}
	base.MemoryFill(m, bO, int32(48), jX)
	aU = bO
u:
	or = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if or&32 != 0 {
		goto gD
	}
	os = Fn2453(m, aU, al-aU, l0)
	a = m.M
gD:
	cO = bM + 4
	if uint32(cO) <= uint32(D) {
		bM = cO
		goto gw
	}
	if es == 0 {
		goto as
	}
	ot = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ot&32 != 0 {
		goto as
	}
	ou = Fn2453(m, 16784551, 1, l0)
	a = m.M
as:
	if 1 <= t {
		goto gE
	}
	cQ = t
P:
	eL = 9
	kb = cQ + eL
	oy = m.G0
	bR = oy - 256
	m.G0 = bR
	if kb <= eL {
		goto at
	}
	aV = kb - eL
	cR = 256
	oz = base.B2i32(uint32(aV) < uint32(cR))
	if uint32(aV) < uint32(cR) {
		goto gF
	}
	eM = cR
gG:
	if eM == 0 {
		goto gH
	}
	base.MemoryFill(m, bR, int32(48), eM)
gH:
	if uint32(aV) < uint32(cR) {
		kd = aV
		goto gI
	}
	kc = aV
gJ:
	oA = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if oA&32 != 0 {
		goto gK
	}
	oB = Fn2453(m, bR, 256, l0)
	a = m.M
gK:
	eN = kc + -256
	if 255 < uint32(eN) {
		kc = eN
		goto gJ
	}
	kd = eN
gI:
	oC = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if oC&32 != 0 {
		goto at
	}
	oD = Fn2453(m, bR, kd, l0)
	a = m.M
at:
	m.G0 = bR + 256
	goto B
e8:
	Fn2653(m, b+320, E, u, 0, 4619285842798575616)
	a = m.M
	hY = hU + -29
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = hY
	if d < 0 {
		goto gL
	}
	hZ = d
gM:
	p8 = *(*int64)(unsafe.Add(a, uint32(b)+328))
	p9 = *(*int64)(unsafe.Add(a, uint32(b)+320))
	ao = hY
	ap = hZ
	lV = p8
	lW = p9
	bB = hV
	goto an
e7:
	hW = B | 32
	if hW == 97 {
		goto X
	}
	if d < 0 {
		goto gN
	}
	hX = d
gO:
	nQ = *(*int32)(unsafe.Add(a, uint32(b)+492))
	ao = nQ
	ap = hX
	lV = u
	lW = E
	bB = hW
	goto an
e2:
	hO = base.B2i32(E != v)
	goto e3
e4:
	if v&u < 0 {
		goto gP
	}
	if u == v {
		goto gQ
	}
	hP = base.B2i32(u < v)
gR:
	if hP == 0 {
		goto gS
	}
	aN = 16998416
	goto n
gT:
	if E^v|(u^v) == 0 {
		goto gU
	}
	hS = 16998424
gV:
	aN = hS
	goto n
gS:
	if E^v|(u^v) == 0 {
		goto gW
	}
	hR = 16998424
gX:
	aN = hR
	goto n
gP:
	if u == v {
		goto gY
	}
	hQ = base.B2i32(v < u)
gZ:
	if hQ == 0 {
		goto gT
	}
	aN = 16998416
	goto n
gQ:
	hP = base.B2i32(uint64(E) < uint64(v))
	goto gR
gY:
	hQ = base.B2i32(uint64(v) < uint64(E))
	goto gZ
gW:
	hR = 16998408
	goto gX
gU:
	hS = 16998408
	goto gV
e5:
	hT = 1
	goto e6
gN:
	hX = 6
	goto gO
gL:
	hZ = 6
	goto gM
fg:
	h0 = cv
	goto fh
fj:
	h5 = base.I32_clz(aq) ^ 31
	Fn2670(m, bC, base.I64_extend_i32_u(aq), 0, 112-h5)
	a = m.M
	qa = *(*int64)(unsafe.Add(a, uint32(bC)+8))
	qb = *(*int64)(unsafe.Add(a, uint32(bC)))
	lY = qb
	lZ = base.I64_extend_i32_u(h5)<<48 + (qa ^ 281474976710656) + 4611404543450677248
	goto fk
fl:
	h8 = base.B2i32(az != q)
	goto fm
fn:
	if q&S < 0 {
		goto g0
	}
	if S == q {
		goto g1
	}
	h9 = base.B2i32(S < q)
g2:
	if h9 == 0 {
		goto g3
	}
	aO = 16998416
	goto o
g4:
	if az^q|(S^q) == 0 {
		goto g5
	}
	ic = 16998424
g6:
	aO = ic
	goto o
g3:
	if az^q|(S^q) == 0 {
		goto g7
	}
	ib = 16998424
g8:
	aO = ib
	goto o
g0:
	if S == q {
		goto g9
	}
	ia = base.B2i32(q < S)
ha:
	if ia == 0 {
		goto g4
	}
	aO = 16998416
	goto o
g1:
	h9 = base.B2i32(uint64(az) < uint64(q))
	goto g2
g9:
	ia = base.B2i32(uint64(q) < uint64(az))
	goto ha
g7:
	ib = 16998408
	goto g8
g5:
	ic = 16998408
	goto g6
fo:
	id = 1
	goto fp
fq:
	d1 = d0
	aP = D
	d2 = ao
hb:
	ie = 29
	if uint32(d2) < uint32(ie) {
		goto hc
	}
	d3 = ie
hd:
	ig = d1 + -4
	if uint32(ig) < uint32(aP) {
		bE = aP
		goto au
	}
	cx = ig
	l7 = 0
he:
	qi = int64(*(*uint32)(unsafe.Add(a, uint32(cx))))
	fv = qi<<(uint(base.I64_extend_i32_u(d3))%64) + l7
	l8 = 1000000000
	fw = base.I64_div_u_s(fv, l8)
	qj = fv - fw*l8
	*(*uint32)(unsafe.Add(a, uint32(cx))) = uint32(qj)
	ih = cx + -4
	if uint32(aP) <= uint32(ih) {
		cx = ih
		l7 = fw
		goto he
	}
	if uint64(fv) < 1000000000 {
		bE = aP
		goto au
	}
	ii = aP + -4
	*(*uint32)(unsafe.Add(a, uint32(ii))) = uint32(fw)
	bE = ii
au:
	bF = d1
hf:
	if uint32(bF) <= uint32(bE) {
		goto hg
	}
	ij = bF + -4
	nW = *(*int32)(unsafe.Add(a, uint32(ij)))
	if nW == 0 {
		bF = ij
		goto hf
	}
hg:
	nX = *(*int32)(unsafe.Add(a, uint32(b)+492))
	cy = nX - d3
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = cy
	if 0 < cy {
		d1 = bF
		aP = bE
		d2 = cy
		goto hb
	}
	d4 = bF
	d5 = bE
	d6 = cy
	goto fr
hc:
	d3 = d2
	goto hd
fu:
	bG = im
	goto fv
fw:
	ip = -1
	cz = aQ
	iq = 0
hh:
	ir = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = int32(uint32(ir)>>(uint(bG)%32)) + iq
	d7 = ir & int32(int64(ip<<(uint(bG)%32))^int64(ip)) * int32(base.Ui32(int32(1000000000))>>(uint(bG)%32))
	is = cz + 4
	if uint32(is) < uint32(ar) {
		cz = is
		iq = d7
		goto hh
	}
	n0 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if n0 != 0 {
		goto hi
	}
	d8 = 4
hj:
	if d7 == 0 {
		cA = ar
		d9 = d8
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = d7
	cA = ar + 4
	d9 = d8
	goto ao
fx:
	io = 0
	goto fy
hi:
	d8 = 0
	goto hj
fz:
	ec = D
	goto fA
fB:
	ed = ec + ik<<(uint(it)%32)
	goto fC
fE:
	iA = 0
	goto fF
fH:
	ee = -65532
	goto fI
fO:
	l9 = 4611404543450677248
	goto fP
fQ:
	ma = l9
	goto fR
fS:
	dd = 4611123068473966592
	goto fT
fU:
	iY = base.B2i32(bg != 0)
	goto fV
fW:
	iZ = base.B2i32(K != 0)
	goto fX
fY:
	if F&ai < 0 {
		goto hk
	}
	if ai == F {
		goto hl
	}
	i0 = base.B2i32(ai < F)
hm:
	if i0 == 0 {
		goto hn
	}
	at = 16998416
	goto i
ho:
	if bg^K|(ai^F) == 0 {
		goto hp
	}
	i3 = 16998424
hq:
	at = i3
	goto i
hn:
	if bg^K|(ai^F) == 0 {
		goto hr
	}
	i2 = 16998424
hs:
	at = i2
	goto i
hk:
	if ai == F {
		goto ht
	}
	i1 = base.B2i32(F < ai)
hu:
	if i1 == 0 {
		goto ho
	}
	at = 16998416
	goto i
hl:
	i0 = base.B2i32(uint64(bg) < uint64(K))
	goto hm
ht:
	i1 = base.B2i32(uint64(K) < uint64(bg))
	goto hu
hr:
	i2 = 16998408
	goto hs
hp:
	i3 = 16998408
	goto hq
fZ:
	i4 = 1
	goto f0
f5:
	jf = je
	goto f6
f9:
	ji = -1
	if ap != 0 {
		goto hv
	}
	em = 1
hw:
	jj = base.B2i32(z < em) & base.B2i32(-5 < z)
	if jj != 0 {
		goto hx
	}
	jk = ji
hy:
	bJ = jk + em
	if jj != 0 {
		goto hz
	}
	jl = -2
hA:
	cG = jl + B
	jm = i & 8
	if jm != 0 {
		t = bJ
		av = cG
		bL = jm
		goto M
	}
	jn = -9
	if uint32(J) <= uint32(I) {
		bK = jn
		goto Q
	}
	en = *(*int32)(unsafe.Add(a, uint32(J+-4)))
	if en == 0 {
		bK = jn
		goto Q
	}
	n9 = base.I32_rem_u_s(en, int32(10))
	if n9 != 0 {
		bK = 0
		goto Q
	}
	jo = 0
	jp = 10
hB:
	jq = jo + -1
	jr = jp * 10
	oa = base.I32_rem_u_s(en, jr)
	if oa == 0 {
		jo = jq
		jp = jr
		goto hB
	}
	bK = jq
Q:
	js = el >> 2 * 9
	if cG&-33 != 70 {
		goto hC
	}
	eo = 0
	jt = js + bK + -9
	if eo < jt {
		goto hD
	}
	ep = eo
hE:
	if bJ < ep {
		goto hF
	}
	ju = ep
hG:
	t = ju
	av = cG
	bL = eo
	goto M
hv:
	em = ap
	goto hw
hx:
	jk = z ^ ji
	goto hy
hz:
	jl = -1
	goto hA
hC:
	eq = 0
	jv = z + js + bK + -9
	if eq < jv {
		goto hH
	}
	er = eq
hI:
	if bJ < er {
		goto hJ
	}
	jw = er
hK:
	t = jw
	av = cG
	bL = eq
	goto M
hD:
	ep = jt
	goto hE
hF:
	ju = bJ
	goto hG
hH:
	er = jv
	goto hI
hJ:
	jw = bJ
	goto hK
ga:
	jx = 2147483645
	goto gb
gc:
	if z != 0 {
		goto hL
	}
	ev = A
	cI = A
hM:
	if 1 < A-cI {
		cJ = ev
		goto av
	}
	ew = ev + (b + 446 - cI)
	jH = cI - (b + 436) + -10
	if jH == 0 {
		cJ = ew
		goto av
	}
	base.MemoryFill(m, ew, int32(48), jH)
	cJ = ew
av:
	ex = cJ + -2
	*(*uint8)(unsafe.Add(a, uint32(ex))) = uint8(av)
	if z < 0 {
		goto hN
	}
	jI = 43
hO:
	*(*uint8)(unsafe.Add(a, uint32(cJ+-1))) = uint8(jI)
	jJ = A - ex
	if et^2147483647 < jJ {
		goto b
	}
	jK = jJ
	ey = ex
	goto gf
gd:
	jz = z
	goto ge
hL:
	jA = z >> 31
	cH = z ^ jA - jA
	jB = A
	jC = A
hP:
	jD = -1
	eu = jB + jD
	jE = 10
	jF = base.I32_div_u_s(cH, jE)
	oc = cH - jF*jE | 48
	*(*uint8)(unsafe.Add(a, uint32(eu))) = uint8(oc)
	jG = jC + jD
	if 9 < uint32(cH) {
		cH = jF
		jB = eu
		jC = jG
		goto hP
	}
	ev = eu
	cI = jG
	goto hM
hN:
	jI = 45
	goto hO
gg:
	eA = aS
	goto gh
gn:
	eC = aT
	goto gp
gu:
	cM = D
	goto gv
aw:
	oq = 48
	*(*uint8)(unsafe.Add(a, uint32(b)+456)) = uint8(oq)
	aU = fL
	goto u
gx:
	if bM != cM {
		eE = 9
		goto gA
	}
	goto aw
gz:
	if jT != 8 {
		aU = jV
		goto u
	}
	goto aw
gB:
	bO = eF
	goto gC
gE:
	if !(uint32(cO) < uint32(J)) {
		cQ = t
		goto P
	}
	bP = t
	eG = cO
hQ:
	jY = *(*int32)(unsafe.Add(a, uint32(eG)))
	if jY != 0 {
		goto hR
	}
	j5 = al
	eH = al
hS:
	j6 = b + 448
	eI = j5 + j6 - eH
	j7 = eH - j6
	if j7 == 0 {
		eJ = eI
		goto ax
	}
	base.MemoryFill(m, eI, int32(48), j7)
	eJ = eI
ax:
	ow = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ow&32 != 0 {
		goto hT
	}
	j8 = 9
	if uint32(bP) < uint32(j8) {
		goto hU
	}
	j9 = j8
hV:
	ox = Fn2453(m, eJ, j9, l0)
	a = m.M
hT:
	eK = bP + -9
	ka = eG + 4
	if uint32(J) <= uint32(ka) {
		cQ = eK
		goto P
	}
	if 9 < bP {
		bP = eK
		eG = ka
		goto hQ
	}
	cQ = eK
	goto P
hR:
	cP = jY
	jZ = al
	j0 = al
hW:
	j1 = -1
	bQ = jZ + j1
	j2 = 10
	j3 = base.I32_div_u_s(cP, j2)
	ov = cP - j3*j2 | 48
	*(*uint8)(unsafe.Add(a, uint32(bQ))) = uint8(ov)
	j4 = j0 + j1
	if 9 < uint32(cP) {
		cP = j3
		jZ = bQ
		j0 = j4
		goto hW
	}
	if uint32(bQ) <= uint32(b+448) {
		eJ = bQ
		goto ax
	}
	j5 = bQ
	eH = j4
	goto hS
hU:
	j9 = bP
	goto hV
gF:
	eM = aV
	goto gG
cn:
	ke = J
	goto co
cq:
	oF = 48
	*(*uint8)(unsafe.Add(a, uint32(b)+456)) = uint8(oF)
	aW = fL
	goto cs
ct:
	oG = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if oG&32 != 0 {
		goto hX
	}
	oH = Fn2453(m, aW, 1, l0)
	a = m.M
hX:
	eQ = aW + 1
	if bS|bL == 0 {
		aX = eQ
		goto r
	}
	oI = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if oI&32 != 0 {
		aX = eQ
		goto r
	}
	oJ = Fn2453(m, 16784551, 1, l0)
	a = m.M
	aX = eQ
	goto r
cw:
	kj = eR
	goto cx
cy:
	eU = aY
	goto cz
ce:
	eW = aZ
	goto cf
ck:
	kq = c
	goto cl
bj:
	kv = d + -27
	kw = ku
	mf = 4612530443357519872
	mg = 0
hY:
	Fn2653(m, b+240, mg, mf, 0, 4612530443357519872)
	a = m.M
	kx = kv + 1
	mh = *(*int64)(unsafe.Add(a, uint32(b)+248))
	mi = *(*int64)(unsafe.Add(a, uint32(b)+240))
	ky = kw + -1
	if ky != 0 {
		kv = kx
		kw = ky
		mf = mh
		mg = mi
		goto hY
	}
	kz = 0 - kx
	fC = mh
	fD = mi
	goto bk
bn:
	kG = b + 96
	o2 = m.G0
	kH = 16
	bW = o2 - kH
	m.G0 = bW
	Fn2655(m, bW, E, u, b7, b6)
	a = m.M
	qI = *(*int64)(unsafe.Add(a, uint32(bW)+8))
	qJ = *(*int64)(unsafe.Add(a, uint32(bW)))
	*(*int64)(unsafe.Add(a, uint32(kG))) = qJ
	*(*int64)(unsafe.Add(a, uint32(kG)+8)) = qI
	m.G0 = bW + kH
	kI = b + 80
	qK = *(*int64)(unsafe.Add(a, uint32(b)+96))
	qL = *(*int64)(unsafe.Add(a, uint32(b)+104))
	o3 = m.G0
	kJ = 16
	bX = o3 - kJ
	m.G0 = bX
	Fn2655(m, bX, qK, qL, b7, b6^int64(-9223372036854775807-1))
	a = m.M
	qM = *(*int64)(unsafe.Add(a, uint32(bX)+8))
	qN = *(*int64)(unsafe.Add(a, uint32(bX)))
	*(*int64)(unsafe.Add(a, uint32(kI))) = qN
	*(*int64)(unsafe.Add(a, uint32(kI)+8)) = qM
	m.G0 = bX + kJ
	qO = *(*int64)(unsafe.Add(a, uint32(b)+88))
	qP = *(*int64)(unsafe.Add(a, uint32(b)+80))
	fE = qO
	fF = qP
	goto Y
bo:
	o5 = 48
	*(*uint8)(unsafe.Add(a, uint32(b)+447)) = uint8(o5)
	e0 = fK
	goto bq
br:
	kO = 45
	goto bs
bu:
	Fn2669(m, cZ, fG, bh&281474976710655|281474976710656, (111-kP)&127)
	a = m.M
	kR = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if -1 < bh {
		goto hZ
	}
	kS = 0 - kR
h0:
	aw = kS
	goto Z
hZ:
	kS = kR
	goto h0
bv:
	kU = 31
	kV = aw >> (uint(kU) % 32)
	kW = aw ^ kV - kV
	mp = 0
	kX = base.I32_clz(kW) ^ kU
	Fn2670(m, bZ, base.I64_extend_i32_u(kW), mp, 112-kX)
	a = m.M
	qQ = *(*int64)(unsafe.Add(a, uint32(bZ)+8))
	if aw < 0 {
		goto h1
	}
	mq = mp
h2:
	qR = *(*int64)(unsafe.Add(a, uint32(bZ)))
	mr = qR
	ms = base.I64_extend_i32_u(kX)<<48 + (qQ ^ 281474976710656) + 4611404543450677248 | mq
	goto bw
h1:
	mq = int64(-9223372036854775807 - 1)
	goto h2
bx:
	kZ = base.B2i32(w != r)
	goto by
bz:
	if r&p < 0 {
		goto h3
	}
	if p == r {
		goto h4
	}
	k0 = base.B2i32(p < r)
h5:
	if k0 == 0 {
		goto h6
	}
	a0 = 16998416
	goto j
h7:
	if w^r|(p^r) == 0 {
		goto h8
	}
	k3 = 16998424
h9:
	a0 = k3
	goto j
h6:
	if w^r|(p^r) == 0 {
		goto ia
	}
	k2 = 16998424
ib:
	a0 = k2
	goto j
h3:
	if p == r {
		goto ic
	}
	k1 = base.B2i32(r < p)
id:
	if k1 == 0 {
		goto h7
	}
	a0 = 16998416
	goto j
h4:
	k0 = base.B2i32(uint64(w) < uint64(r))
	goto h5
ic:
	k1 = base.B2i32(uint64(r) < uint64(w))
	goto id
ia:
	k2 = 16998408
	goto ib
h8:
	k3 = 16998408
	goto h9
bA:
	k4 = 1
	goto bB
bC:
	k6 = base.B2i32(w != x)
	goto bD
bE:
	if x&p < 0 {
		goto ie
	}
	if p == x {
		goto ig
	}
	k7 = base.B2i32(p < x)
ih:
	if k7 == 0 {
		goto ii
	}
	a1 = 16998416
	goto k
ij:
	if w^x|(p^x) == 0 {
		goto ik
	}
	la = 16998424
il:
	a1 = la
	goto k
ii:
	if w^x|(p^x) == 0 {
		goto im
	}
	k9 = 16998424
in:
	a1 = k9
	goto k
ie:
	if p == x {
		goto io
	}
	k8 = base.B2i32(x < p)
ip:
	if k8 == 0 {
		goto ij
	}
	a1 = 16998416
	goto k
ig:
	k7 = base.B2i32(uint64(w) < uint64(x))
	goto ih
io:
	k8 = base.B2i32(uint64(x) < uint64(w))
	goto ip
im:
	k9 = 16998408
	goto in
ik:
	la = 16998408
	goto il
bF:
	lb = 1
	goto bG
bH:
	le = d + 2
	goto bI
bJ:
	e4 = le
	goto bK
bL:
	e6 = a2
	goto bM
bS:
	e8 = a3
	goto bT
bZ:
	fa = ax
	goto b0
b6:
	fc = a4
	goto b7
cc:
	ln = c
	goto cd
aP:
	c5 = ag
	goto aQ
aR:
	Q = c
	goto aS
aT:
	ff = a8
	goto aU
a0:
	fh = a9
	goto a1
a6:
	fj = ba
	goto a7
bd:
	fl = bb
	goto be
}
