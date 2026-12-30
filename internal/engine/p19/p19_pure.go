package p19

import (
	base "github.com/rin2yh/go-react-wasm2go/internal/engine/base"
	_ "github.com/rin2yh/go-react-wasm2go/internal/engine/p18"
	"math"
	"unsafe"
)

func Fn37(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ca, b, cb, cc, cd, ce, cf, cg, P, c, ch, Q, ci, cj, ck, R int32
	var S, T, cl, cm, U, V, W, X, cn, Y, Z, aa, co, cp, ab, ac int32
	var ad, cq, cr, ae, af, ag, x, cs, ct, cu, cv, cw, cx, cy, cz, cA int32
	var cB, cC, cD, cE, cF, cG, y, cH, cI, cJ, cK, cL, cM, cN, cO, ah int32
	var ai, aj, cP, cQ, cR, cS, ak, cT, cU, cV, cW, cX, cY, cZ, c0, al int32
	var am, c1, c2, an, c3, c4, ao, c5, c6, c7, c8, c9, da, db, dc, dd int32
	var z, q, e, de, df, dg, ap, dh, di, dj, dk, dl, dm, dn, aq, do int32
	var dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE int32
	var dF, dG, dH, ar, dI, dJ, dK, dL, dM, as, dN, dO, dP, dQ, dR, dS int32
	var dT, dU, dV, dW, dX, dY int32
	var r, dZ, d0, at, au, av, aw, d1, d2, ax, ay, d3, d4, az, aA, aB int64
	var d5, d6, d7, aC, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej int64
	var ek, el, em, A, en, eo, ep, eq, aD, aE, er, es, et, eu, ev, aF int64
	var ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL int64
	var f, g, aG, aH, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, s, eW int64
	var eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc int64
	var h, i, aI, aJ, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, t, fn int64
	var fo, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD int64
	var u, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO, fP, fQ, fR, aK int64
	var aL, fS, fT, aM, fU, fV, fW, aN, fX, fY, fZ, f0, f1, f2, f3, f4 int64
	var f5, aO, f6, f7, f8, f9, ga, gb, gc, gd, ge, aP, gf, gg, gh, aQ int64
	var gi, gj, gk, gl, gm, gn, gp, gq, gr, aR, aS, gs, gt, gu, gv, gw int64
	var gx, aT, gy, aU, gz, gA, aV, gB, gC, gD, B, gE, gF, gG, gH, gI int64
	var gJ, gK, aW, C, gL, aX, gM, gN, gO, aY, aZ, gP, gQ, gR, gS, gT int64
	var gU, gV, gW, gX, gY, gZ, g0, g1, g2, g3, g4, v, a0, g5, g6, a1 int64
	var g7, g8, a2, a3, a4, g9, ha, a5, a6, a7, a8, hb, hc, a9, ba, bb int64
	var hd, he, bc, hf, hg, bd, be, bf, bg, hh, hi, hj, hk, bh, hl, hm int64
	var D, bi, hn, ho, hp, hq, hr, hs, ht, hu, bj, bk, bl, bm, hv, hw int64
	var hx, hy, hz, hA, hB, hC, hD, hE, bn, bo, hF, hG, hH, hI, hJ, hK int64
	var hL, hM, hN, hO, hP, hQ, bp, bq, br, bs, hR, hS, hT, hU, hV, hW int64
	var hX, hY, bt, bu, bv, bw, hZ, h0, h1, h2, h3, h4, h5, h6, bx, h7 int64
	var h8, by, bz, bA, h9, ia, ib, ic, bB, id, ie, bC, d, bD, w, ig int64
	var ih, ii, ij, ik, il, im, in, bE, bF, bG, io, ip, bH, bI, bJ, bK int64
	var iq, ir, is, it, iu, iv, bL, bM, bN, bO, iw, ix, iy, iz, iA, iB int64
	var bP, bQ, iC, iD, iE, iF, iG, iH, iI, iJ, iK, iL, iM, iN, bR, bS int64
	var E, iO, j, bT, F, bU, k, bV, G, bW, l, bX, H, bY, n, bZ float64
	var I, b0, o, b1, J, b2, iP, iQ, iR, iS, iT, iU, iV, K, L, iW float64
	var N, iX, p, b3, O, b4, iY, iZ, i0, b5, i1, i2, b6, b7, b8, i3 float64
	var i4, b9, i5, i6, i7, i8, i9, ja float64
	ca = m.G0
	b = ca - 4992
	m.G0 = b
	if 33030144 <= uint32(b+2848) {
		goto j
	}
	cb = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(cb-(b+2848)) < 131073 {
		goto j
	}
	Fn936(m, b+2848)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
j:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = r
	dZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = d0
	Fn2647(m, b+2816, b+2352, 87928, 1416824)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = at
	Fn2647(m, b+4976, b+2336, 109656, 1416896)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = av
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = d2
	Fn2647(m, b+4976, b+2320, 109456, 1416968)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = ax
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = d4
	Fn2647(m, b+4976, b+2304, 69512, 1417040)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = 37
	E = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = E
	P = *(*int32)(unsafe.Add(a, _consts[3]))
	c = P + l1
	aB = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2672)))
	iO = *(*float64)(unsafe.Add(a, uint32(c)+2664))
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = iO
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = aB
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = d5
	Fn2647(m, b+2736, b+2288, 69816, 1417112)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = d7
	aC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	Q = base.I32_wrap_i64(aC)
	if Q != 9 {
		goto w
	}
	d8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = d9
	Fn1132(m, b+4976, b+2256)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	ea = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = eb
x:
	eg = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	if eg == 1 {
		R = b + 2816
		goto y
	}
	eh = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = ei
	Fn1034(m, b+4976, b+2240)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	R = b + 4976
y:
	j = *(*float64)(unsafe.Add(a, uint32(R)))
	if base.F64_lt(base.F64_abs(j), float64(9.223372036854776e+18)) == 0 {
		goto z
	}
	T = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(j))
A:
	if T&128 == 0 {
		goto B
	}
	ej = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = em
	Fn32(m, b+4976, l1, b+2224, b+2208)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
C:
	m.G0 = b + 4992
	return
a:
	return
w:
	ec = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = ed
	Fn2647(m, b+4976, b+2272, 32888, 1417184)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	ee = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = ef
	goto x
z:
	if 9218868437227405311 < base.I64_reinterpret_f64(j)&9223372036854775807 {
		S = 0
		goto D
	}
	bT = float64(4.294967296e+09)
	F = base.F64_copysign(base.F64_sub(j, base.F64_mul(base.F64_trunc(base.F64_mul(j, float64(2.3283064365386963e-10))), bT)), j)
	if base.F64_lt(F, float64(0)) != 0 {
		goto E
	}
	bU = F
F:
	S = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bU))
D:
	T = S
	goto A
E:
	bU = base.F64_add(F, bT)
	goto F
G:
	Fn2536(m, 42, 67584)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	Fn2536(m, 42, 67584)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	A = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	if A == 1 {
		U = b + 2768
		goto I
	}
	en = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = eo
	Fn1034(m, b+4976, b+2192)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	U = b + 4976
I:
	k = *(*float64)(unsafe.Add(a, uint32(U)))
	if base.F64_lt(base.F64_abs(k), float64(9.223372036854776e+18)) == 0 {
		goto J
	}
	W = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(k))
K:
	X = W & 2
	if X == 0 {
		goto L
	}
	if A == 1 {
		Y = b + 2768
		goto M
	}
	ep = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = eq
	Fn1034(m, b+4976, b+2176)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	Y = b + 4976
M:
	l = *(*float64)(unsafe.Add(a, uint32(Y)))
	if base.F64_lt(base.F64_abs(l), float64(9.223372036854776e+18)) == 0 {
		goto N
	}
	aa = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l))
O:
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = base.F64_convert_i32_u(aa&1 | 2)
	if Q == 0 {
		goto P
	}
	aD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = aD
	aE = 4674752905884991488
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = aE
	er = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = er
	es = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = es
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = aD
	Fn1172(m, b+2720, b+2160, b+2144, -1554927784)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	et = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	if et == 1 {
		ab = b + 2720
		goto Q
	}
	eu = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = ev
	Fn1034(m, b+4976, b+2128)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	ab = b + 4976
Q:
	n = *(*float64)(unsafe.Add(a, uint32(ab)))
	if base.F64_lt(base.F64_abs(n), float64(9.223372036854776e+18)) == 0 {
		goto R
	}
	ad = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(n))
S:
	aF = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = aF
	*(*float64)(unsafe.Add(a, uint32(b)+2688)) = base.F64_convert_i32_s(ad | 128)
	ew = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = ey
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = aF
	Fn1564(m, b+2752, b+2112, 32888, b+2096, 1417256, 1)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	x = b + 2752
T:
	eB = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = eG
	Fn32(m, b+4976, l1, b+2064, b+2048)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	eH = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = eI
	ct = Fn2628(m, b+2032, 110400, 9)
	a = m.M
	if ct == 0 {
		goto k
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cu != 7 {
		goto U
	}
	iP = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(iP) == 0 {
		goto k
	}
U:
	eJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = eK
	Fn458(m, b+4976, b+2016)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	eL = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	iQ = *(*float64)(unsafe.Add(a, uint32(l2)))
	cw = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = f
	if cw != 7 {
		goto l
	}
	if base.I32_trunc_sat_f64_u(iQ) != 0 {
		goto l
	}
	iR = *(*float64)(unsafe.Add(a, uint32(c)+3400))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = iR
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = g
	aG = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aG
	aH = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3408)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = g
	eM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	eO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = eO
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = eN
	eP = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = eS
	Fn2475(m, b+4976, b+1888, b+1872, b+1856, b+1840, b+1824, b+1808)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
V:
	if eL == 0 {
		goto W
	}
	e6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = e9
	Fn1564(m, b+4896, b+1792, 87864, b+1776, 1404296, 1)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	fa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = fb
	Fn458(m, b+4976, b+1760)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
X:
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = E
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2048)))
	K = *(*float64)(unsafe.Add(a, uint32(c)+2040))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = base.I64_extend_i32_u(y) & 255
	if 1 < uint32((y+-1)&255) {
		goto Y
	}
	L = float64(0)
	if base.F64_gt(K, L)|base.F64_lt(K, L) == 1 {
		goto m
	}
	u = 1
	N = L
n:
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = u
	fE = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = fE
	if X != 0 {
		goto b
	}
	cL = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	switch cL + -7 {
	case 0:
		goto Z
	default:
	case 2:
		goto aa
	}
ab:
	fJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = fK
	Fn2647(m, b+4976, b+1472, 32888, 1417760)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	fL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = fM
ac:
	fN = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	if fN == 1 {
		ah = b + 2816
		goto ad
	}
	fO = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = fP
	Fn1034(m, b+4976, b+1456)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	ah = b + 4976
ad:
	p = *(*float64)(unsafe.Add(a, uint32(ah)))
	if base.F64_lt(base.F64_abs(p), float64(9.223372036854776e+18)) == 0 {
		goto ae
	}
	aj = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(p))
af:
	if aj&128 == 0 {
		goto b
	}
	fQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = fR
	Fn2647(m, b+4976, b+1440, 87864, 1417832)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = aL
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = aK
	*(*int64)(unsafe.Add(a, uint32(l2))) = aL
ag:
	cQ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cQ != 7 {
		goto ah
	}
	iY = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(iY) == 0 {
		goto b
	}
ah:
	fS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = fT
	Fn2647(m, b+4976, b+1424, 87808, 1417904)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = aM
	fU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = fU
	if aM != 1 {
		goto o
	}
	iZ = *(*float64)(unsafe.Add(a, uint32(b)+2816))
	if base.F64_ne(iZ, float64(13)) != 0 {
		goto o
	}
	fV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = fW
	Fn2647(m, b+4976, b+1408, 87960, 1417976)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = aN
	fX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = fX
	if base.I32_wrap_i64(aN) == 7 {
		goto ai
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = 4607182418800017408
aj:
	fY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = f3
	Fn493(m, b+4976, l1, b+1392, b+1376, b+1360)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
g:
	b6 = *(*float64)(unsafe.Add(a, uint32(l2)))
	aR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	b7 = *(*float64)(unsafe.Add(a, uint32(l3)))
	aS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aS != 1 {
		goto ak
	}
	if aR != 1 {
		goto d
	}
	if base.F64_ne(b6, b7) != 0 {
		goto d
	}
b:
	v = aC & 4294967295
	q = *(*int32)(unsafe.Add(a, uint32(b)+2808))
	if q|128 != 195 {
		goto c
	}
	i5 = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	e = P + base.I32_trunc_sat_f64_u(i5)
	de = *(*int32)(unsafe.Add(a, uint32(e)))
	switch de + -8 {
	case 0:
		goto al
	case 1:
		goto am
	default:
	case 3:
		goto an
	case 17:
		goto ao
	}
c:
	im = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = im
	in = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = in
	Fn2647(m, b+4976, b+224, 87864, 1420928)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bE
	Fn36(m, l4, l1, b+208)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	bG = int64(*(*uint32)(unsafe.Add(a, uint32(l4)+8)))
	if bG != 7 {
		goto p
	}
	ja = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(ja) != 0 {
		goto p
	}
	io = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ip
	Fn2647(m, b+4976, b+144, 87864, 1421000)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = bH
	if v == 0 {
		goto H
	}
	bJ = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = bJ
	bK = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = bK
	iq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ir = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ir
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = iq
	Fn1564(m, b+4976, b+128, 87864, b+112, 1421072, 1)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	is = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = is
	it = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = it
ap:
	iA = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = iB
	bP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = bP
	bQ = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = bQ
	iC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	iD = *(*int64)(unsafe.Add(a, uint32(l3)))
	iE = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = iF
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = iD
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = iC
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bQ
	iG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = iL
	Fn291(m, b+4976, b+96, b+80, b+64, b+48, b+32, b+16)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
f:
	iM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = iN
	Fn2647(m, b+4976, b, 87864, 1421288)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = bS
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bR
	*(*int64)(unsafe.Add(a, uint32(l0))) = bS
	goto C
J:
	if 9218868437227405311 < base.I64_reinterpret_f64(k)&9223372036854775807 {
		V = 0
		goto aq
	}
	bV = float64(4.294967296e+09)
	G = base.F64_copysign(base.F64_sub(k, base.F64_mul(base.F64_trunc(base.F64_mul(k, float64(2.3283064365386963e-10))), bV)), k)
	if base.F64_lt(G, float64(0)) != 0 {
		goto ar
	}
	bW = G
as:
	V = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bW))
aq:
	W = V
	goto K
ar:
	bW = base.F64_add(G, bV)
	goto as
q:
	u = 1
	N = float64(0)
	goto n
at:
	Fn2536(m, 42, 67584)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
W:
	Fn2536(m, 42, 67584)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	Fn2536(m, 42, 67584)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	if A == 1 {
		ae = b + 2768
		goto au
	}
	ez = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = eA
	Fn1034(m, b+4976, b+2080)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	ae = b + 4976
au:
	o = *(*float64)(unsafe.Add(a, uint32(ae)))
	if base.F64_lt(base.F64_abs(o), float64(9.223372036854776e+18)) == 0 {
		goto av
	}
	ag = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(o))
aw:
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = base.F64_convert_i32_u(ag & 1)
	x = b + 2768
	goto T
N:
	if 9218868437227405311 < base.I64_reinterpret_f64(l)&9223372036854775807 {
		Z = 0
		goto ax
	}
	bX = float64(4.294967296e+09)
	H = base.F64_copysign(base.F64_sub(l, base.F64_mul(base.F64_trunc(base.F64_mul(l, float64(2.3283064365386963e-10))), bX)), l)
	if base.F64_lt(H, float64(0)) != 0 {
		goto ay
	}
	bY = H
az:
	Z = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bY))
ax:
	aa = Z
	goto O
ay:
	bY = base.F64_add(H, bX)
	goto az
R:
	if 9218868437227405311 < base.I64_reinterpret_f64(n)&9223372036854775807 {
		ac = 0
		goto aA
	}
	bZ = float64(4.294967296e+09)
	I = base.F64_copysign(base.F64_sub(n, base.F64_mul(base.F64_trunc(base.F64_mul(n, float64(2.3283064365386963e-10))), bZ)), n)
	if base.F64_lt(I, float64(0)) != 0 {
		goto aB
	}
	b0 = I
aC:
	ac = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(b0))
aA:
	ad = ac
	goto S
aB:
	b0 = base.F64_add(I, bZ)
	goto aC
av:
	if 9218868437227405311 < base.I64_reinterpret_f64(o)&9223372036854775807 {
		af = 0
		goto aD
	}
	b1 = float64(4.294967296e+09)
	J = base.F64_copysign(base.F64_sub(o, base.F64_mul(base.F64_trunc(base.F64_mul(o, float64(2.3283064365386963e-10))), b1)), o)
	if base.F64_lt(J, float64(0)) != 0 {
		goto aE
	}
	b2 = J
aF:
	af = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(b2))
aD:
	ag = af
	goto aw
aE:
	b2 = base.F64_add(J, b1)
	goto aF
k:
	fc = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	iT = *(*float64)(unsafe.Add(a, uint32(l2)))
	cC = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = h
	if cC != 7 {
		goto r
	}
	if base.I32_trunc_sat_f64_u(iT) != 0 {
		goto r
	}
	iU = *(*float64)(unsafe.Add(a, uint32(c)+3400))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = iU
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = i
	aI = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aI
	aJ = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3408)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = i
	fd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ff = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = ff
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = fe
	fg = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = fj
	Fn2475(m, b+4976, b+1632, b+1616, b+1600, b+1584, b+1568, b+1552)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
aG:
	if fc == 0 {
		goto at
	}
	fx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = fA
	Fn1564(m, b+4896, b+1536, 87864, b+1520, 1404296, 1)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	goto X
l:
	eT = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3424)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = eT
	iS = *(*float64)(unsafe.Add(a, uint32(c)+3416))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = iS
	eU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = eV
	Fn2647(m, b+4944, b+2000, 87864, 1404224)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = s
	eW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	eZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = e1
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = eZ
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = eY
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = e5
	Fn2475(m, b+4976, b+1984, b+1968, b+1952, b+1936, b+1920, b+1904)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	goto V
r:
	fk = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3424)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = fk
	iV = *(*float64)(unsafe.Add(a, uint32(c)+3416))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = iV
	fl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = fm
	Fn2647(m, b+4944, b+1744, 87864, 1404224)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = t
	fn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	fq = *(*int64)(unsafe.Add(a, uint32(l3)))
	fr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = fs
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = fq
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = fp
	ft = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = fw
	Fn2475(m, b+4976, b+1728, b+1712, b+1696, b+1680, b+1664, b+1648)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	goto aG
m:
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2736)) = E
	fD = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1840)))
	iW = *(*float64)(unsafe.Add(a, uint32(c)+1832))
	u = fD
	N = iW
	goto n
Y:
	if y&255 == 0 {
		goto q
	}
	fB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = fC
	cH = Fn2522(m, b+1504)
	a = m.M
	if cH == 0 {
		goto q
	}
	goto m
Z:
	iX = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(iX) == 0 {
		goto b
	}
	goto ab
aa:
	fF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = fG
	Fn1132(m, b+4976, b+1488)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	fH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = fI
	goto ac
ae:
	if 9218868437227405311 < base.I64_reinterpret_f64(p)&9223372036854775807 {
		ai = 0
		goto aH
	}
	b3 = float64(4.294967296e+09)
	O = base.F64_copysign(base.F64_sub(p, base.F64_mul(base.F64_trunc(base.F64_mul(p, float64(2.3283064365386963e-10))), b3)), p)
	if base.F64_lt(O, float64(0)) != 0 {
		goto aI
	}
	b4 = O
aJ:
	ai = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(b4))
aH:
	aj = ai
	goto af
aI:
	b4 = base.F64_add(O, b3)
	goto aJ
s:
	g3 = *(*int64)(unsafe.Add(a, uint32(z)+8))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = g4
	goto ag
o:
	f4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = f5
	Fn2647(m, b+4976, b+1344, 87808, 1418336)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = aO
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = f6
	if aO != 1 {
		goto t
	}
	i1 = *(*float64)(unsafe.Add(a, uint32(b)+2752))
	if base.F64_ne(i1, float64(19)) != 0 {
		goto t
	}
	f7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = gc
	Fn493(m, b+4976, l1, b+1328, b+1312, b+1296)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	goto g
ai:
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = 2
	i0 = *(*float64)(unsafe.Add(a, uint32(b)+2752))
	ak = base.I32_trunc_sat_f64_u(i0)
	if ak != 0 {
		goto aK
	}
	b5 = float64(0)
aL:
	*(*float64)(unsafe.Add(a, uint32(b)+2736)) = b5
	if ak == 0 {
		goto g
	}
	goto aj
aK:
	b5 = float64(1)
	goto aL
t:
	gd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = ge
	Fn2647(m, b+4976, b+1280, 87864, 1418408)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = aP
	gf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = gf
	if base.I32_wrap_i64(aP) != 7 {
		goto aM
	}
	i2 = *(*float64)(unsafe.Add(a, uint32(b)+2736))
	if base.I32_trunc_sat_f64_u(i2) == 0 {
		goto g
	}
aM:
	gg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = gh
	Fn2647(m, b+4976, b+1264, 87864, 1418480)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = aQ
	gi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = gi
	if base.I32_wrap_i64(aQ) == 0 {
		goto aN
	}
	gj = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = gm
	Fn1564(m, b+4976, b+1248, 4488, b+1232, 1418552, 1)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	gn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = gp
	Fn2647(m, b+4976, b+1216, 87864, 1418624)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	gq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = gr
	z = b + 2720
	goto s
aN:
	Fn2536(m, 42, 67584)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	gw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = gx
	Fn2647(m, b+4976, b+1168, 87832, 1418696)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = aT
	gy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = gy
	if base.I32_wrap_i64(aT) != 7 {
		goto h
	}
	b8 = *(*float64)(unsafe.Add(a, uint32(l3)))
	aU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	an = base.I32_wrap_i64(aU)
aO:
	i3 = *(*float64)(unsafe.Add(a, uint32(b)+2816))
	if base.I32_trunc_sat_f64_u(i3) != 0 {
		goto h
	}
	gz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = gA
	Fn2647(m, b+4976, b+1152, 4488, 1418768)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = aV
	gB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = gB
	if base.I32_wrap_i64(aV) != 7 {
		goto aP
	}
	i4 = *(*float64)(unsafe.Add(a, uint32(b)+2752))
	if base.I32_trunc_sat_f64_u(i4) == 0 {
		goto b
	}
aP:
	gC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = gD
	Fn2647(m, b+4976, b+1136, 4488, 1418840)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = B
	gE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = gE
	b9 = *(*float64)(unsafe.Add(a, uint32(b)+2736))
	if B != 1 {
		goto aQ
	}
	if aU != 1 {
		goto e
	}
	if base.F64_ne(b9, b8) != 0 {
		goto e
	}
	goto b
ak:
	al = base.I32_wrap_i64(aR)
	am = base.I32_wrap_i64(aS)
	if am&-129 != 67 {
		goto aR
	}
	if al&-129 == 67 {
		goto aS
	}
aR:
	if am != al {
		goto d
	}
	if base.I32_trunc_sat_f64_u(b6) != base.I32_trunc_sat_f64_u(b7) {
		goto d
	}
	goto b
aS:
	gs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = gv
	c1 = Fn2629(m, b+1200, b+1184)
	a = m.M
	if c1 != 0 {
		goto b
	}
	goto d
h:
	gN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = gO
	Fn2647(m, b+4976, b+1056, 87832, 1418984)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = aY
	gP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = gQ
	Fn2647(m, b+4976, b+1040, 4488, 1419056)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	gR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = gS
	da = *(*int32)(unsafe.Add(a, uint32(b)+2760))
	if da == 0 {
		goto aT
	}
	gT = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = gW
	Fn1564(m, b+4976, b+1024, 4488, b+1008, 1419128, 1)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	gX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = g0
	Fn2647(m, b+4976, b+992, 87832, 1419200)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = g2
	z = b + 2816
	goto s
e:
	gJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = gK
	Fn2647(m, b+4976, b+1088, 4488, 1418912)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = aW
	C = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = C
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = aW
	*(*int64)(unsafe.Add(a, uint32(l2))) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = C
	gL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = gL
	Fn2647(m, b+4976, b+1072, 87832, 1418696)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = aX
	gM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = gM
	if base.I32_wrap_i64(aX) == 7 {
		goto aO
	}
	goto h
aQ:
	ao = base.I32_wrap_i64(B)
	if ao&-129 != 67 {
		goto aU
	}
	if an&-129 == 67 {
		goto aV
	}
aU:
	if ao != an {
		goto e
	}
	if base.I32_trunc_sat_f64_u(b9) != base.I32_trunc_sat_f64_u(b8) {
		goto e
	}
	goto b
aV:
	gF = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = gI
	c5 = Fn2629(m, b+1120, b+1104)
	a = m.M
	if c5 != 0 {
		goto b
	}
	goto e
aT:
	Fn2536(m, 42, 67584)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
al:
	if q != 195 {
		goto aW
	}
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	as = dL
aX:
	if as != 116 {
		goto c
	}
	bB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = bB
	id = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ie
	bC = 4682326341977112576
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bB
	dN = Fn2629(m, b+912, b+896)
	a = m.M
	if dN == 0 {
		goto c
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = d
	bD = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = d
	w = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = d
	ig = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ij
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = d
	ik = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = il
	Fn291(m, b+4976, b+880, b+864, b+848, b+832, b+816, b+800)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	goto f
an:
	if q != 195 {
		goto aY
	}
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	ar = dG
aZ:
	if ar != 105 {
		goto c
	}
	bx = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = bx
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = h8
	by = 4682273015663165440
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bx
	dI = Fn2629(m, b+976, b+960)
	a = m.M
	if dI == 0 {
		goto c
	}
	if v == 0 {
		goto a0
	}
	bz = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = bz
	bA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = bA
	h9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ia = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ia
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = h9
	Fn1564(m, b+4976, b+944, 87960, b+928, 1420856, 1)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	ib = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = ic
	goto f
a1:
	Fn2536(m, 42, 67584)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	bt = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = bt
	bu = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = bu
	bv = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = bv
	bw = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = bw
	hZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = h0
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bt
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = h2
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bw
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = h6
	Fn291(m, b+4976, b+320, b+304, b+288, b+272, b+256, b+240)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	goto f
v:
	hP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = hQ
	Fn2647(m, b+4976, b+432, 87832, 1419632)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = bp
	if a4 == 0 {
		goto a1
	}
	br = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = br
	bs = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = bs
	hR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	hS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = hS
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = hR
	Fn1564(m, b+4976, b+416, 87832, b+400, 1419704, 1)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	hT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = hW
	Fn458(m, b+4976, b+384)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	hX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = hY
	goto u
a2:
	Fn2536(m, 42, 67584)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	Fn2536(m, 42, 67584)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	Fn2536(m, 42, 67584)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	if q != 195 {
		goto a5
	}
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	aq = dm
a6:
	if aq != 117 {
		goto c
	}
	bb = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = bb
	hd = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = he
	bc = 4682324142953857024
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bb
	do = Fn2629(m, b+784, b+768)
	a = m.M
	if do == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l4))) = 0
	hf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = hg
	Fn2647(m, b+4976, b+752, 87864, 1420424)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = bd
	if v == 0 {
		goto a3
	}
	bf = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = bf
	bg = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = bg
	hh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	hi = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = hi
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = hh
	Fn1564(m, b+4976, b+736, 87864, b+720, 1420496, 1)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	hj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = hk
a7:
	bh = int64(*(*uint32)(unsafe.Add(a, uint32(b)+2808)))
	if bh != 7 {
		goto a8
	}
	i7 = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	if base.I32_trunc_sat_f64_u(i7) == 0 {
		goto a9
	}
a8:
	hl = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = hm
	Fn2647(m, b+4976, b+704, 87848, 1420568)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = D
	bi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = bi
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = D
	*(*int64)(unsafe.Add(a, uint32(l2))) = bi
	if base.I32_wrap_i64(D) != 7 {
		goto ba
	}
	i8 = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(i8) == 0 {
		goto i
	}
ba:
	hn = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ho
	Fn408(m, b+2528, l1, b+688)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	dt = *(*int32)(unsafe.Add(a, uint32(b)+2536))
	if dt != 7 {
		goto i
	}
	i9 = *(*float64)(unsafe.Add(a, uint32(b)+2528))
	if base.I32_trunc_sat_f64_u(i9) != 0 {
		goto i
	}
	hp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = hs
	Fn1564(m, b+4976, b+672, 87864, b+656, 1420640, 1)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	ht = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = hu
a9:
	bj = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = bj
	bk = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = bk
	bl = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = bl
	bm = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = bm
	hv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = hw
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bj
	hx = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	hy = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = hy
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = hx
	hz = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = hC
	Fn291(m, b+4976, b+592, b+576, b+560, b+544, b+528, b+512)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	goto f
am:
	if q != 195 {
		goto bb
	}
	df = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	ap = df
bc:
	if ap != 98 {
		goto c
	}
	a0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = a0
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = g6
	a1 = 4682323043442229248
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = a0
	dh = Fn2629(m, b+496, b+480)
	a = m.M
	if dh == 0 {
		goto c
	}
	g7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = g8
	Fn2647(m, b+4976, b+464, 87864, 1419416)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = a2
	Fn36(m, l4, l1, b+448)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	a4 = int64(*(*uint32)(unsafe.Add(a, uint32(l4)+8)))
	if a4 != 7 {
		goto v
	}
	i6 = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(i6) != 0 {
		goto v
	}
	g9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ha
	Fn2647(m, b+4976, b+368, 87864, 1419488)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = a5
	if v == 0 {
		goto a4
	}
	a7 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = a7
	a8 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = a8
	hb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	hc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = hc
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = hb
	Fn1564(m, b+4976, b+352, 87864, b+336, 1419560, 1)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = a9
	goto u
bb:
	dg = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	ap = dg
	goto bc
a5:
	dn = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	aq = dn
	goto a6
i:
	hD = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = hE
	Fn2647(m, b+4976, b+640, 87832, 1420712)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = bo
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = bn
	*(*int64)(unsafe.Add(a, uint32(l2))) = bo
	if bh == 0 {
		goto a2
	}
	hF = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = hI
	Fn1564(m, b+4976, b+624, 87832, b+608, 1420784, 1)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(l4))) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = hO
	goto a7
aY:
	dH = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	ar = dH
	goto aZ
a0:
	Fn2536(m, 42, 67584)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	dM = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	as = dM
	goto aX
p:
	iu = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = iv
	Fn2647(m, b+4976, b+192, 87832, 1421144)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = bL
	if bG == 0 {
		goto G
	}
	bN = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = bN
	bO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = bO
	iw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	ix = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ix
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = iw
	Fn1564(m, b+4976, b+176, 87832, b+160, 1421216, 1)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	iy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = iz
	goto ap
}
func Fn184(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c3, b, c4, c5, j, d, c6, c7, c8, c9, da, db, dc, dd, aA, aB int32
	var aa, y, de, df, dg, dh, t, di, aC, z, aD, u, aE, aF, dj, dk int32
	var dl, dm, dn, do, aG, dp, dq, dr, ds, dt, du, dv, aH, aI, aJ, ab int32
	var A, dw, dx, dy, v, B, aK, dz, aL, dA, ac, aM, aN, dB, dC, aO int32
	var dD, dE, dF, C, D, dG, dH, dI, dJ, dK, aP, p, aQ, ad, dL, dM int32
	var dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2 int32
	var d3, d4, d5, d6, d7, d8, d9, ea, eb, aR, o, ec, ed, ee, ef, eg int32
	var eh, ei, ej, ek, el, em, en, eo, ep, eq, er, aS, aT, es, et, aU int32
	var eu, ev, ae, ew, aV, aW, ex, ey, ez, eA, eB, aX, aY, af, E, eC int32
	var eD, eE, F, ag, eF, eG, eH, eI, eJ, aZ, a0, ah, G, eK, eL, eM int32
	var w, H, a1, eN, a2, eO, ai, a3, a4, eP, eQ, a5, eR, eS, eT, a6 int32
	var a7, aj, I, eU, eV, eW, eX, r, a8, eY, J, eZ, e0, e1, e2, ak int32
	var e3, a9, e4, ba, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, bb, bc int32
	var al, K, ff, fg, fh, fi, s, bd, fj, L, fk, fl, fm, fn, fo, fp int32
	var fq, fr, fs, ft, fu, fv, fw, am, an, ao, fx, fy, fz, fA, fB, fC int32
	var fD, ap, aq, ar int32
	var c, be, fE, bf, bg, as, fF, fG, fH, fI, fJ, bh, bi, fK, fL, bj int64
	var fM, fN, fO, bk, bl, fP, fQ, bm, N, fR, fS, fT, fU, fV, fW, fX int64
	var fY, bn, fZ, f0, f1, f2, f3, bo, bp, bq, br, bs, f4, f5, f6, f7 int64
	var f8, f9, ga, gb, gc, bt, gd, ge, gf, gg, gh, bu, bv, bw, bx, by int64
	var O, bz, bA, gi, gj, gk, gl, gm, gn, gp, at, gq, au, bB, bC, f int64
	var gr, gs, gt, gu, gv, gw, gx, gy, gz, gA, q, gB, gC, gD, gE, gF int64
	var gG, gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, bD, bE, gR, bF, gS int64
	var gT, gU, gV, gW, bG, bH, av, gX, gY, gZ, g0, g1, bI, bJ, g2, g3 int64
	var g4, g5, bK, g6, bL, g7, g8, g9, ha, hb, hc, bM, hd, bN, he, hf int64
	var hg, hh, hi, hj, bO, bP, hk, hl, hm, hn, ho, hp, hq, hr, hs, ht int64
	var bQ, bR, hu, hv, bS, hw, hx, hy, hz, hA, hB, hC, hD, bT, hE, hF int64
	var hG, hH, hI, hJ, hK, hL, hM, hN, hO, hP, hQ, x, bU, hR, hS, hT int64
	var hU, bV, hV, hW, hX, hY, hZ, bW, bX, bY, h0, h1, h2, h3, h4, bZ int64
	var b0, h5, h6, b1, h7, h8, b2, b3, aw, ax, h9, ia, ib, ic, id, ie int64
	var ig, ih, ii, ij, ik, il, im, in, io, ip, b4, iq, ir, is, it, iu int64
	var iv, iw, ix, iy, b5, b6, b7, b8, iz, iA, b9, ca, ay, az, iB, iC int64
	var iD, iE, iF, iG, iH, iI, cb, cc, cd, ce, cf, P, cg, ch, iJ, iK int64
	var iL, iM, iN, iO, iP, h, ci, iQ, iR, iS, iT, iU, Q, cj, ck, cl int64
	var iV, iW, iX, cm, iY, iZ, i0, cn, i1, co, R, i2, i3, i4, i5, i6 int64
	var i7, i8, i9, cp, cq, S, ja, jb, jc, jd, je, jf, cr, jg, jh, ji int64
	var jj, cs, ct, jk, jl, cu, jm, jn, jo, jp, jq, cv, T, jr, cw, js int64
	var jt, ju, jv, cx, jw, cy, U, jx, jy, jz, jA, jB, jC, cz, cA, V int64
	var jD, jE, jF, jG, jH, jI, jJ, jK, jL, jM, jN, jO, cB, W, jP, jQ int64
	var jR, cC, jS, jT, cD, X, jU, jV, jW, jX, jY, jZ, j0, j1, cE, cF int64
	var Y, j2, j3, j4, j5, j6, j7, j8, j9, ka, kb, kc, kd, ke, kf int64
	var e, kg, cG, cH, kh, ki, kj, kk, kl, km, k, cI, cJ, l, g, kn float64
	var ko, kp, kq, cK, cL, kr, ks, kt, ku, kv, kw, kx, Z, cM, ky, kz float64
	var cN, cO, n, i, cP, cQ, cR, cS, cT, cU, cV, cW, kA, cX, cY, cZ float64
	var c0, kB, kC, c1, c2, kD float64
	_ = dG
	c3 = m.G0
	b = c3 - 7120
	m.G0 = b
	if 33030144 <= uint32(b+3008) {
		goto m
	}
	c4 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(c4-(b+3008)) < 131073 {
		goto m
	}
	Fn936(m, b+3008)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
m:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = c
	e = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = 37
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	d = j + l1
	be = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	kg = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = kg
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = be
	fE = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = fE
	Fn2647(m, b+2944, b+2240, 94864, 1345400)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = bf
	Fn2647(m, b+2976, b+2224, 105912, 1345472)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = as
	fF = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = fF
	if 1 < uint64(as+-1) {
		goto Q
	}
	cG = *(*float64)(unsafe.Add(a, uint32(b)+2976))
	cH = float64(0)
	if base.F64_gt(cG, cH)|base.F64_lt(cG, cH) == 1 {
		goto n
	}
d:
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = e
	bj = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	fM = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	kh = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = kh
	fN = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = fN
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = fM
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = bj
	fO = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = fO
	Fn2647(m, b+5056, b+2160, 108040, 1345688)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = bk
	Fn2647(m, b+5056, b+2144, 68560, 1345760)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	fP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = fQ
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = e
	bm = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	ki = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = ki
	N = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = bm
	fR = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = fR
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = N
	Fn1726(m, b+5056, b+2128, b+2112)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	aA = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(aA<<1)+uint32(_consts[15]))))
	aa = aA * 12
	y = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[16])))
	de = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[17])))
	if uint32(de) <= uint32(y) {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[16]))) = y + aB
	df = *(*int32)(unsafe.Add(a, _consts[18]))
	dg = 72
	*(*uint8)(unsafe.Add(a, uint32(df+int32(uint32(y)>>4)))) = uint8(dg)
	t = y
S:
	di = 0
	aC = *(*int32)(unsafe.Add(a, _consts[3]))
	z = aC + t
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = di
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = 4
	aD = t + 16
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(z))) = 0
	base.MemoryFill(m, aC+aD, int32(0), int32(32))
	u = j + t
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(u))) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+2880)) = base.F64_convert_i32_u(t)
	fS = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = fT
	aF = Fn2628(m, b+2096, 108056, 6)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = base.F64_convert_i32_s(aF)
	if aF == aE {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = e
	fU = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = fU
	kj = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = kj
	if 33030144 <= uint32(b+5056) {
		goto p
	}
	dj = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(dj-(b+5056)) < 131073 {
		goto p
	}
	Fn936(m, b+5056)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
p:
	fV = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = fW
	Fn2647(m, b+7104, b+2080, 97192, 1345832)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	fX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = fY
	Fn2647(m, b+2560, b+2064, 108072, 1345904)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = e
	bn = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	kk = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2864)) = kk
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = bn
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = fZ
	Fn2647(m, b+2848, b+2048, 108040, 1345976)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = f1
	Fn2647(m, b+2832, b+2032, 68560, 1346048)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = f3
	aG = Fn2628(m, b+2016, 98288, 7)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = base.F64_convert_i32_s(aG)
	if aG == 0 {
		goto o
	}
	dp = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if dp == 0 {
		goto T
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = bp
	bq = 4679446171268153344
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = bq
	br = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = br
	Fn1172(m, b+2768, b+2000, b+1984, -378767545)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = e
	bs = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	kl = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2736)) = kl
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = bs
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = f4
	Fn2647(m, b+2720, b+1968, 108040, 1346120)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = f6
	Fn2647(m, b+2704, b+1952, 108088, 1346192)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = gc
	Fn1715(m, b+2800, b+1936, b+1920, b+1904)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
U:
	gn = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = gp
o:
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = 1
	dE = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*float64)(unsafe.Add(a, uint32(b)+2896)) = base.F64_convert_i32_u(dE)
	cI = *(*float64)(unsafe.Add(a, uint32(d)+40))
	at = int64(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	if at != 7 {
		goto V
	}
	if base.I32_trunc_sat_f64_u(cI) == 0 {
		goto e
	}
V:
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = at
	gq = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = gq
	Fn2647(m, b+5056, b+1808, 106960, 1346408)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = au
	bB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = bB
	bC = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = bB
	C = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	D = base.I32_wrap_i64(au)
	dG = base.B2i32(D != 72)
	cJ = float64(0)
	l = cJ
	g = cJ
	f = bC
W:
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = l
	if D != 72 {
		goto X
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = 1
	kn = *(*float64)(unsafe.Add(a, uint32(b)+2688))
	dH = *(*int32)(unsafe.Add(a, uint32(j+base.I32_trunc_sat_f64_u(kn))))
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = base.F64_convert_i32_u(dH)
Y:
	gv = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	if gv != 1 {
		goto q
	}
	gw = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	if gw != 1 {
		goto q
	}
	ko = *(*float64)(unsafe.Add(a, uint32(b)+2960))
	kp = *(*float64)(unsafe.Add(a, uint32(b)+2944))
	if base.F64_lt(ko, kp) != 0 {
		goto r
	}
e:
	eS = *(*int32)(unsafe.Add(a, uint32(u)))
	if eS == 0 {
		goto Z
	}
	eT = 2
	a6 = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(a6<<1)+uint32(_consts[15]))))
	aj = a6 * 12
	I = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[16])))
	eU = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[17])))
	if uint32(eU) <= uint32(I) {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[16]))) = I + a7
	eV = *(*int32)(unsafe.Add(a, _consts[18]))
	eW = 72
	*(*uint8)(unsafe.Add(a, uint32(eV+int32(uint32(I)>>4)))) = uint8(eW)
	r = I
ab:
	a8 = 0
	eY = *(*int32)(unsafe.Add(a, _consts[3]))
	J = eY + r
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = a8
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = eT
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = r + 16
	*(*int32)(unsafe.Add(a, uint32(J))) = a8
	cP = float64(57624)
	eZ = *(*int32)(unsafe.Add(a, _consts[22]))
	if eZ != 0 {
		cQ = cP
		goto ac
	}
	e0 = Fn1362(m)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	cQ = base.F64_convert_i32_u(e0)
ac:
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = cQ
	ci = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ci
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = iS
	Fn1317(m, b+2384, b+768, b+752)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	iT = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = iU
	ak = 0
	Fn2613(m, r, ak, b+736)
	a = m.M
	e3 = *(*int32)(unsafe.Add(a, _consts[23]))
	a9 = Fn2516(m, ak, 6)
	a = m.M
	e4 = *(*int32)(unsafe.Add(a, _consts[3]))
	ba = a9 + e4
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(ba))) = e3 + 728
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = base.F64_convert_i32_u(a9)
	Q = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = Q
	cj = 4678152595838074880
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = Q
	ck = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = ck
	cl = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = Q
	iV = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = iV
	Fn1399(m, b+2352, b+720, b+704, b+688)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	iW = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = iX
	Fn2613(m, r, 1, b+672)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = base.F64_convert_i32_u(r)
	e6 = *(*int32)(unsafe.Add(a, _consts[22]))
	if e6 != 0 {
		cR = cP
		goto ad
	}
	e7 = Fn1362(m)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	cR = base.F64_convert_i32_u(e7)
ad:
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = cR
	cm = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cm
	iY = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = i0
	Fn1321(m, b+5056, b+656, b+640)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = cn
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = i1
	if base.I32_wrap_i64(cn) != 32 {
		goto ae
	}
	co = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = co
	*(*float64)(unsafe.Add(a, uint32(b)+2864)) = e
	R = int64(*(*uint8)(unsafe.Add(a, uint32(d)+64)))
	cS = *(*float64)(unsafe.Add(a, uint32(d)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+2848)) = cS
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = co
	*(*float64)(unsafe.Add(a, uint32(b)+2832)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = R
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = i3
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = R
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = i5
	Fn1454(m, b+5056, b+544, b+528, b+512)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = i7
af:
	cr = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	if 1 < uint64(cr+-1) {
		goto ag
	}
	cU = *(*float64)(unsafe.Add(a, uint32(b)+2928))
	cV = float64(0)
	if base.F64_gt(cU, cV)|base.F64_lt(cU, cV) == 1 {
		goto s
	}
t:
	jS = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = jS
	jT = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = jT
ah:
	fz = *(*int32)(unsafe.Add(a, uint32(b)+2872))
	if fz != 32 {
		goto ai
	}
	cD = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = cD
	*(*float64)(unsafe.Add(a, uint32(b)+2832)) = e
	X = int64(*(*uint8)(unsafe.Add(a, uint32(d)+80)))
	c1 = *(*float64)(unsafe.Add(a, uint32(d)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = c1
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = cD
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = X
	jU = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = jV
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = X
	jW = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = jW
	jX = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = jX
	Fn1454(m, b+5056, b+320, b+304, b+288)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	jY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = jY
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = jZ
aj:
	fD = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if fD == 0 {
		goto ak
	}
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = j8
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = j9
	ka = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = kb
	ap = b + 272
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	if aq < 6 {
		goto u
	}
	if aq&2147483519 == 67 {
		goto u
	}
	kD = *(*float64)(unsafe.Add(a, uint32(ap)))
	if base.B2i32(aq != 7)|base.B2i32(base.I32_trunc_sat_f64_u(kD) != 0) != 0 {
		ar = ap
		goto al
	}
u:
	ar = b + 256
al:
	kc = *(*int64)(unsafe.Add(a, uint32(ar)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kc
	kd = *(*int64)(unsafe.Add(a, uint32(ar)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kd
c:
	m.G0 = b + 7120
	return
a:
	return
n:
	fI = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = fJ
	Fn2647(m, b+5056, b+2192, 105912, 1345544)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = bh
	Fn2647(m, b+2912, b+2176, 86792, 1345616)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	fK = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = fL
	goto d
Q:
	if as == 0 {
		goto d
	}
	fG = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = fH
	c8 = Fn2522(m, b+2208)
	a = m.M
	if c8 == 0 {
		goto d
	}
	goto n
R:
	dh = Fn2538(m, aB, 72)
	a = m.M
	t = dh
	goto S
T:
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = e
	bt = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	km = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = km
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = bt
	gd = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = gd
	Fn2647(m, b+2752, b+1888, 108040, 1346264)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	ge = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = gf
	Fn2647(m, b+2736, b+1872, 108088, 1346336)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	aH = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	aI = 72
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(aH<<1)+uint32(_consts[15]))))
	ab = aH * 12
	A = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[16])))
	dw = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[17])))
	if uint32(dw) <= uint32(A) {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[16]))) = A + aJ
	dx = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*uint8)(unsafe.Add(a, uint32(dx+int32(uint32(A)>>4)))) = uint8(aI)
	v = A
an:
	B = j + v
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = v + 16
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
	gg = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = gh
	aK = b + 1856
	k = *(*float64)(unsafe.Add(a, uint32(aK)))
	bu = *(*int64)(unsafe.Add(a, uint32(aK)+8))
	bv = bu + -1
	if 3 < uint64(bv) {
		goto f
	}
	switch base.I32_wrap_i64(bv) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto ao
	}
	bw = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(bw) {
		goto ap
	}
	bx = bw
aq:
	O = bx
v:
	dB = 0
	dC = *(*int32)(unsafe.Add(a, _consts[3]))
	aO = dC + v
	*(*int32)(unsafe.Add(a, uint32(aO))) = 1
	if O == 0 {
		goto ar
	}
	bz = O
as:
	*(*int64)(unsafe.Add(a, uint32(aO+dB)+16)) = bz
	*(*int32)(unsafe.Add(a, uint32(B))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = base.F64_convert_i32_u(v)
	bA = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = bA
	gi = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = gk
	Fn1169(m, b+5056, b+1840, b+1824)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	gl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = gm
	goto U
am:
	dy = Fn2538(m, aJ, aI)
	a = m.M
	v = dy
	goto an
f:
	O = bu<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto v
ao:
	if base.F64_ge(k, float64(0)) == 0 {
		goto at
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto f
	}
at:
	if base.F64_ge(k, float64(2.251799813685248e+15)) == 0 {
		goto w
	}
	if base.F64_lt(k, float64(2.251804108652544e+15)) == 0 {
		goto w
	}
	aN = base.I32_trunc_sat_f64_u(base.F64_add(k, float64(-2.251799813685248e+15)))
au:
	O = base.I64_extend_i32_u(aN) | -2212217395085312
	goto v
ap:
	bx = 9221120237041090560
	goto aq
w:
	dz = 0
	aL = Fn2516(m, dz, 4)
	a = m.M
	dA = *(*int32)(unsafe.Add(a, _consts[3]))
	ac = aL + dA
	by = base.I64_trunc_sat_f64_u(base.F64_abs(k))
	*(*int64)(unsafe.Add(a, uint32(ac)+8)) = by
	*(*int32)(unsafe.Add(a, uint32(ac))) = base.F64_lt(k, float64(0))
	if uint64(by) < 4294967296 {
		goto av
	}
	aM = 2
aw:
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = aM
	aN = aL
	goto au
av:
	aM = 1
	goto aw
ar:
	bz = -2243003720663040
	goto as
X:
	gr = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = gs
	Fn1723(m, b+5056, b+1792)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	gt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = gu
	goto Y
r:
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = l
	if D != 72 {
		goto ax
	}
	if base.F64_gt(l, float64(-1)) == 0 {
		goto x
	}
	if base.F64_lt(l, float64(4.294967296e+09)) == 0 {
		goto x
	}
	p = base.I32_trunc_sat_f64_u(l)
ay:
	if 2147483646 < uint32(p) {
		goto y
	}
	if base.F64_ne(l, base.F64_convert_i32_u(p)) != 0 {
		goto y
	}
	kq = *(*float64)(unsafe.Add(a, uint32(b)+2688))
	aQ = base.I32_trunc_sat_f64_u(kq)
	ad = j + aQ
	dL = *(*int32)(unsafe.Add(a, uint32(ad)))
	if uint32(dL) <= uint32(p) {
		goto g
	}
	dM = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	if uint32(dM) <= uint32(p) {
		goto g
	}
	dN = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	q = *(*int64)(unsafe.Add(a, uint32(j+dN+p<<3)))
	if q == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(q) {
		goto az
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = q
h:
	bE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = bE
	gR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = gR
	if base.I32_wrap_i64(bE) != 0 {
		goto aA
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = base.F64_convert_i32_u(aQ)
	bF = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = bF
	gS = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = gS
	Fn1616(m, b+5056, b+1648, p)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	gT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = gU
aA:
	gV = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = gW
i:
	bG = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = bG
	Fn2647(m, b+5056, b+1632, 107248, 1346480)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = av
	gX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = gX
	if 1 < uint64(av+-1) {
		goto aB
	}
	cK = *(*float64)(unsafe.Add(a, uint32(b)+2912))
	cL = float64(0)
	if base.F64_gt(cK, cL)|base.F64_lt(cK, cL) != 1 {
		goto j
	}
	i = g
	h = f
b:
	l = base.F64_add(l, float64(1))
	g = i
	f = h
	goto W
q:
	gx = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = gA
	dJ = Fn2641(m, b+1776, b+1760)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	if dJ != -1 {
		goto e
	}
	goto r
g:
	bD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = bD
	goto h
ax:
	if D&-129 != 67 {
		goto aC
	}
	gF = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = gI
	Fn1119(m, b+5056, b+1712, b+1696)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = gK
	goto i
x:
	if base.F64_gt(l, float64(0)) != 0 {
		goto aD
	}
	aP = 0
aE:
	p = aP
	goto ay
aD:
	aP = -1
	goto aE
y:
	gB = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = gE
	Fn1716(m, b+2864, b+1680, b+1664)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	goto i
az:
	if q&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto h
aC:
	gL = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = gO
	Fn1716(m, b+5056, b+1744, b+1728)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	gP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = gQ
	goto i
j:
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = g1
	Fn2647(m, b+5056, b+1600, 103928, 1346552)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = bI
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = g3
	Fn1726(m, b+2640, b+1584, b+1568)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = g5
	Fn2647(m, b+5056, b+1552, 104008, 1346624)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = bK
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = g6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = 0
	bL = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = bL
	if bK != bL {
		goto aF
	}
	kr = *(*float64)(unsafe.Add(a, uint32(b)+2864))
	if base.F64_gt(kr, float64(0)) != 0 {
		goto z
	}
	i = g
	h = f
	goto b
aB:
	if av == 0 {
		goto j
	}
	gY = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = gZ
	dT = Fn2522(m, b+1616)
	a = m.M
	if dT != 0 {
		i = g
		h = f
		goto b
	}
	goto j
z:
	hb = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = hc
	Fn2647(m, b+5056, b+1504, 107728, 1346696)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = bM
	hd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = hd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = 0
	bN = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = bN
	if bM != bN {
		goto aG
	}
	ks = *(*float64)(unsafe.Add(a, uint32(b)+2848))
	if base.F64_gt(ks, float64(0)) != 0 {
		goto A
	}
	i = g
	h = f
	goto b
aF:
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = ha
	dX = Fn2641(m, b+1536, b+1520)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	if dX != -1 {
		i = g
		h = f
		goto b
	}
	goto z
A:
	hi = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = hj
	Fn2647(m, b+5056, b+1456, 98944, 1346768)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = bO
	hk = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = hl
	Fn2647(m, b+2816, b+1440, 104024, 1346840)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	hm = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	if hm != 1 {
		goto B
	}
	hn = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	if hn != 1 {
		goto B
	}
	kt = *(*float64)(unsafe.Add(a, uint32(b)+2848))
	ku = *(*float64)(unsafe.Add(a, uint32(b)+2816))
	if base.F64_lt(kt, ku) != 0 {
		goto C
	}
	i = g
	h = f
	goto b
aG:
	he = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = hh
	d0 = Fn2641(m, b+1488, b+1472)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	if d0 != -1 {
		i = g
		h = f
		goto b
	}
	goto A
C:
	hs = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = ht
	Fn2647(m, b+5056, b+1392, 98936, 1346912)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = bQ
	hu = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = hv
	Fn2647(m, b+5056, b+1376, 107744, 1346984)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = bS
	hw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	if hx != 1 {
		goto D
	}
	if bS != 1 {
		goto D
	}
	kv = *(*float64)(unsafe.Add(a, uint32(b)+2848))
	kw = *(*float64)(unsafe.Add(a, uint32(b)+2816))
	if base.F64_lt(kv, kw) != 0 {
		goto E
	}
	i = g
	h = f
	goto b
B:
	ho = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = hr
	d4 = Fn2641(m, b+1424, b+1408)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	if d4 != -1 {
		i = g
		h = f
		goto b
	}
	goto C
E:
	hC = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = hD
	Fn182(m, b+2848, b+1328)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	if f&4294967167 != 67 {
		goto aH
	}
	if bT&4294967167 != 67 {
		goto k
	}
	hE = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = hH
	Fn2622(m, b+5056, b+1280, b+1264)
	a = m.M
	hI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = hJ
F:
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = hQ
	x = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = x
	bU = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = bU
	*(*float64)(unsafe.Add(a, uint32(b)+2848)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = bU
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+2832)) = base.F64_convert_i32_u(aR)
	Z = *(*float64)(unsafe.Add(a, uint32(b)+2672))
	if x&-129 != 67 {
		goto G
	}
	o = base.I32_trunc_sat_f64_u(Z)
	ec = *(*int32)(unsafe.Add(a, _consts[24]))
	if ec != o {
		goto aI
	}
	ed = 0
	*(*int32)(unsafe.Add(a, _consts[25])) = ed
aI:
	ee = *(*int32)(unsafe.Add(a, _consts[26]))
	if ee != o {
		goto aJ
	}
	ef = 0
	*(*int32)(unsafe.Add(a, _consts[27])) = ef
aJ:
	eg = *(*int32)(unsafe.Add(a, _consts[28]))
	if eg != o {
		goto aK
	}
	eh = 0
	*(*int32)(unsafe.Add(a, _consts[29])) = eh
aK:
	ei = *(*int32)(unsafe.Add(a, _consts[30]))
	if ei != o {
		goto aL
	}
	ej = 0
	*(*int32)(unsafe.Add(a, _consts[31])) = ej
aL:
	ek = *(*int32)(unsafe.Add(a, _consts[32]))
	if ek != o {
		goto aM
	}
	el = 0
	*(*int32)(unsafe.Add(a, _consts[33])) = el
aM:
	em = *(*int32)(unsafe.Add(a, _consts[34]))
	if em != o {
		goto aN
	}
	en = 0
	*(*int32)(unsafe.Add(a, _consts[35])) = en
aN:
	eo = *(*int32)(unsafe.Add(a, _consts[36]))
	if eo != o {
		goto aO
	}
	ep = 0
	*(*int32)(unsafe.Add(a, _consts[37])) = ep
aO:
	eq = *(*int32)(unsafe.Add(a, _consts[38]))
	if eq != o {
		goto G
	}
	er = 0
	*(*int32)(unsafe.Add(a, _consts[39])) = er
G:
	aS = j + aR
	cM = *(*float64)(unsafe.Add(a, uint32(aS)+uint32(_consts[40])))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+uint32(_consts[41]))))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = base.I64_extend_i32_u(aT) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = x
	if x != 1 {
		goto H
	}
	if aT&255 != 1 {
		goto H
	}
	if base.F64_gt(Z, cM) != 0 {
		goto I
	}
aP:
	bZ = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = bZ
	*(*float64)(unsafe.Add(a, uint32(b)+2848)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = bZ
	aV = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+2832)) = base.F64_convert_i32_u(aV)
	aW = j + aV
	b0 = int64(*(*uint8)(unsafe.Add(a, uint32(aW)+uint32(_consts[42]))))
	kz = *(*float64)(unsafe.Add(a, uint32(aW)+uint32(_consts[43])))
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = kz
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = b0
	if b0 != 6 {
		goto aQ
	}
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = h6
	Fn1540(m, b+2464, b+1152)
	a = m.M
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	if 1 < uint64(b1+-1) {
		goto aR
	}
	cN = *(*float64)(unsafe.Add(a, uint32(b)+2464))
	cO = float64(0)
	if base.F64_gt(cN, cO)|base.F64_lt(cN, cO) == 1 {
		goto J
	}
K:
	aX = 72
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(C<<1)+uint32(_consts[15]))))
	af = C * 12
	E = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[16])))
	eC = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[17])))
	if uint32(eC) <= uint32(E) {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[16]))) = E + aY
	eD = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*uint8)(unsafe.Add(a, uint32(eD+int32(uint32(E)>>4)))) = uint8(aX)
	F = E
aT:
	ag = j + F
	*(*int64)(unsafe.Add(a, uint32(ag)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = F + 16
	*(*int32)(unsafe.Add(a, uint32(ag))) = 0
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = base.F64_convert_i32_u(F)
	b4 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = b4
	iq = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = is
	it = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = iu
	Fn1171(m, b+5056, b+1056, b+1040, b+1024)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	iv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = iw
aU:
	ix = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = iy
aV:
	b5 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = b5
	b6 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = b6
	b7 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = b7
	b8 = 4678152595838074880
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = b7
	iz = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = iA
	Fn1399(m, b+2656, b+1008, b+992, b+976)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	eH = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if eH == 0 {
		goto aW
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = b9
	Fn2647(m, b+5056, b+960, 68536, 1347488)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ay
	iB = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = iE
	Fn1715(m, b+5056, b+944, b+928, b+912)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	iF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = iG
aX:
	iO = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = iP
	i = Z
	h = x
	goto b
D:
	hy = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = hB
	d8 = Fn2641(m, b+1360, b+1344)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	if d8 != -1 {
		i = g
		h = f
		goto b
	}
	goto E
k:
	hK = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = hN
	Fn1037(m, b+5056, b+1312, b+1296)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	hO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = hP
	goto F
aH:
	if f != 1 {
		goto k
	}
	if bT != 1 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = 1
	kx = *(*float64)(unsafe.Add(a, uint32(b)+2848))
	*(*float64)(unsafe.Add(a, uint32(b)+2832)) = base.F64_add(g, kx)
	goto F
I:
	bV = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = bV
	hV = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = hV
	aU = base.I32_wrap_i64(bV)
	if aU == 72 {
		goto aY
	}
	if aU == 0 {
		goto aZ
	}
	hW = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = hZ
	Fn1564(m, b+2784, b+800, 304, b+784, 1347200, 1)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	ae = b + 2784
a0:
	h3 = *(*int64)(unsafe.Add(a, uint32(ae)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(ae)))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = h4
	goto e
H:
	hR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = hU
	es = Fn2641(m, b+1248, b+1232)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	if es != 1 {
		goto aP
	}
	goto I
aZ:
	Fn2536(m, 42, 67584)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	ky = *(*float64)(unsafe.Add(a, uint32(b)+2816))
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(ky))
	bW = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = bW
	bX = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = bX
	bY = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bW
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = h1
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bY
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = h2
	Fn1117(m, b+5056, b+848, b+832, b+816)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	ae = b + 2896
	goto a0
aQ:
	ig = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = ih
	Fn2647(m, b+2624, b+1216, 69360, 1479176)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	ii = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = il
	im = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = im
	in = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = in
	Fn1715(m, b+5056, b+1200, b+1184, b+1168)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	io = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = ip
	goto aV
J:
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = b2
	Fn2647(m, b+5056, b+1120, 69360, 1347416)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aw
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ic
	Fn1715(m, b+5056, b+1104, b+1088, b+1072)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	id = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = ie
	goto aU
aR:
	if b1 == 0 {
		goto K
	}
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = h8
	ex = Fn2522(m, b+1136)
	a = m.M
	if ex == 0 {
		goto K
	}
	goto J
aS:
	eE = Fn2538(m, aY, aX)
	a = m.M
	F = eE
	goto aT
aW:
	aZ = 72
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(C<<1)+uint32(_consts[15]))))
	ah = C * 12
	G = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[16])))
	eK = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[17])))
	if uint32(eK) <= uint32(G) {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[16]))) = G + a0
	eL = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*uint8)(unsafe.Add(a, uint32(eL+int32(uint32(G)>>4)))) = uint8(aZ)
	w = G
a2:
	H = j + w
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = w + 16
	*(*int32)(unsafe.Add(a, uint32(H))) = 0
	iH = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = iI
	a1 = b + 896
	n = *(*float64)(unsafe.Add(a, uint32(a1)))
	cb = *(*int64)(unsafe.Add(a, uint32(a1)+8))
	cc = cb + -1
	if 3 < uint64(cc) {
		goto l
	}
	switch base.I32_wrap_i64(cc) {
	default:
	case 1, 2:
		goto l
	case 3:
		goto a3
	}
	cd = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(cd) {
		goto a4
	}
	ce = cd
a5:
	P = ce
L:
	eP = 0
	eQ = *(*int32)(unsafe.Add(a, _consts[3]))
	a5 = eQ + w
	*(*int32)(unsafe.Add(a, uint32(a5))) = 1
	if P == 0 {
		goto a6
	}
	cg = P
a7:
	*(*int64)(unsafe.Add(a, uint32(a5+eP)+16)) = cg
	*(*int32)(unsafe.Add(a, uint32(H))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = base.F64_convert_i32_u(w)
	ch = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ch
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = iL
	Fn1169(m, b+5056, b+880, b+864)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	iM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = iN
	goto aX
a1:
	eM = Fn2538(m, a0, aZ)
	a = m.M
	w = eM
	goto a2
l:
	P = cb<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
	goto L
a3:
	if base.F64_ge(n, float64(0)) == 0 {
		goto a8
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto l
	}
a8:
	if base.F64_ge(n, float64(2.251799813685248e+15)) == 0 {
		goto M
	}
	if base.F64_lt(n, float64(2.251804108652544e+15)) == 0 {
		goto M
	}
	a4 = base.I32_trunc_sat_f64_u(base.F64_add(n, float64(-2.251799813685248e+15)))
a9:
	P = base.I64_extend_i32_u(a4) | -2212217395085312
	goto L
a4:
	ce = 9221120237041090560
	goto a5
M:
	eN = 0
	a2 = Fn2516(m, eN, 4)
	a = m.M
	eO = *(*int32)(unsafe.Add(a, _consts[3]))
	ai = a2 + eO
	cf = base.I64_trunc_sat_f64_u(base.F64_abs(n))
	*(*int64)(unsafe.Add(a, uint32(ai)+8)) = cf
	*(*int32)(unsafe.Add(a, uint32(ai))) = base.F64_lt(n, float64(0))
	if uint64(cf) < 4294967296 {
		goto ba
	}
	a3 = 2
bb:
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = a3
	a4 = a2
	goto a9
ba:
	a3 = 1
	goto bb
a6:
	cg = -2243003720663040
	goto a7
Z:
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = e
	cv = int64(*(*uint8)(unsafe.Add(a, uint32(d)+64)))
	kA = *(*float64)(unsafe.Add(a, uint32(d)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = kA
	T = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = T
	jr = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = jr
	Fn1726(m, b+5056, b+240, b+224)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	if 1 < uint64(cw+-1) {
		goto bc
	}
	cX = *(*float64)(unsafe.Add(a, uint32(b)+2928))
	cY = float64(0)
	if base.F64_gt(cX, cY)|base.F64_lt(cX, cY) == 1 {
		goto N
	}
O:
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = e
	cB = int64(*(*uint8)(unsafe.Add(a, uint32(d)+80)))
	kC = *(*float64)(unsafe.Add(a, uint32(d)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = kC
	W = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cB
	*(*int64)(unsafe.Add(a, uint32(b))) = W
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = W
	jP = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = jP
	Fn1726(m, b+5056, b+16, b)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	fy = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if fy == 0 {
		goto bd
	}
	jQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = jR
	goto c
aa:
	eX = Fn2538(m, a7, 72)
	a = m.M
	r = eX
	goto ab
ae:
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = i9
	Fn2647(m, b+5056, b+624, 31320, 1479320)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = cq
	cT = *(*float64)(unsafe.Add(a, uint32(d)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = cT
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = cT
	S = int64(*(*uint8)(unsafe.Add(a, uint32(d)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cp
	ja = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = jb
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = S
	jc = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = jd
	Fn1722(m, b+5056, b+608, b+592, b+576, b+560)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	je = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = je
	jf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = jf
	goto af
s:
	fe = 2
	bb = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(bb<<1)+uint32(_consts[15]))))
	al = bb * 12
	K = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[16])))
	ff = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[17])))
	if uint32(ff) <= uint32(K) {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[16]))) = K + bc
	fg = *(*int32)(unsafe.Add(a, _consts[18]))
	fh = 72
	*(*uint8)(unsafe.Add(a, uint32(fg+int32(uint32(K)>>4)))) = uint8(fh)
	s = K
bf:
	bd = 0
	fj = *(*int32)(unsafe.Add(a, _consts[3]))
	L = fj + s
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = bd
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = fe
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = s + 16
	*(*int32)(unsafe.Add(a, uint32(L))) = bd
	ji = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = jj
	Fn2647(m, b+5056, b+480, 99560, 1347632)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	cs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cs
	fl = 0
	Fn2613(m, s, fl, b+464)
	a = m.M
	jk = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = jl
	Fn2613(m, s, 1, b+448)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+2832)) = base.F64_convert_i32_u(s)
	fm = *(*int32)(unsafe.Add(a, _consts[22]))
	if fm != 0 {
		cW = float64(57624)
		goto bg
	}
	fn = Fn1362(m)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	cW = base.F64_convert_i32_u(fn)
bg:
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = cW
	cu = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cu
	jm = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = jo
	Fn1318(m, b+5056, b+432, b+416)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	jp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = jp
	jq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = jq
	goto ah
ag:
	if cr == 0 {
		goto t
	}
	jg = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = jh
	fd = Fn2522(m, b+496)
	a = m.M
	if fd == 0 {
		goto t
	}
	goto s
be:
	fi = Fn2538(m, bc, 72)
	a = m.M
	s = fi
	goto bf
N:
	ju = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = jv
	Fn2647(m, b+5056, b+192, 99560, 1347704)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = cx
	jw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = jw
	if base.I32_wrap_i64(cx) != 32 {
		goto bh
	}
	cy = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = cy
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = e
	U = int64(*(*uint8)(unsafe.Add(a, uint32(d)+80)))
	cZ = *(*float64)(unsafe.Add(a, uint32(d)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = cZ
	*(*float64)(unsafe.Add(a, uint32(b)+2848)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = cy
	*(*float64)(unsafe.Add(a, uint32(b)+2864)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = U
	jx = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = jy
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = U
	jz = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = jA
	Fn1454(m, b+2960, b+96, b+80, b+64)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
bi:
	fw = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if fw == 0 {
		goto bj
	}
	jH = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = jH
	jI = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = jK
	am = b + 48
	an = *(*int32)(unsafe.Add(a, uint32(am)+8))
	if an < 6 {
		goto P
	}
	if an&2147483519 == 67 {
		goto P
	}
	kB = *(*float64)(unsafe.Add(a, uint32(am)))
	if base.B2i32(an != 7)|base.B2i32(base.I32_trunc_sat_f64_u(kB) != 0) != 0 {
		ao = am
		goto bk
	}
P:
	ao = b + 32
bk:
	jL = *(*int64)(unsafe.Add(a, uint32(ao)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(ao)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = jM
	goto c
bc:
	if cw == 0 {
		goto O
	}
	js = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = jt
	fr = Fn2522(m, b+208)
	a = m.M
	if fr == 0 {
		goto O
	}
	goto N
bh:
	jB = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = jC
	Fn2647(m, b+5056, b+176, 31320, 1479464)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	cz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = cA
	c0 = *(*float64)(unsafe.Add(a, uint32(d)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = c0
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = c0
	V = int64(*(*uint8)(unsafe.Add(a, uint32(d)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cz
	jD = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = jD
	jE = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = jE
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = V
	jF = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = jG
	Fn1722(m, b+2960, b+160, b+144, b+128, b+112)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	goto bi
bj:
	jN = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jN
	jO = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(l0))) = jO
	goto c
bd:
	cC = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cC
	*(*int64)(unsafe.Add(a, uint32(l0))) = cC
	goto c
ai:
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = j0
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = j1
	Fn2647(m, b+5056, b+400, 31320, 1479392)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = cF
	c2 = *(*float64)(unsafe.Add(a, uint32(d)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = c2
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = c2
	Y = int64(*(*uint8)(unsafe.Add(a, uint32(d)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cE
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = j2
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = j3
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = Y
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = j4
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = j5
	Fn1722(m, b+5056, b+384, b+368, b+352, b+336)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = j6
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = j7
	goto aj
ak:
	ke = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kf
	goto c
}
func Fn305(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aI, b, J, K, aJ, aK, aL, L, N, aM, aN, O, s, t, f, P int32
	var aO, aP, Q, aQ, R, aR, S, T, U, h, d, u, aS, aT, V, aU int32
	var aV, aW, W, aX, X, Y, v, i, aY, aZ, a0, a1, j, a2, a3, k int32
	var Z, aa, ab, ac, a4, ad, ae, w, l, a5, a6, a7, a8, n, a9, ba int32
	var o, af, ag, ah, p, bb, ai, bc, bd, e, be, g, x, aj, y, bf int32
	var bg, bh, z, A, B, bi, bj, ak, al, bk, bl, am, bm, an, ao, bn int32
	var bo, bp, bq, br, bs, C, D, E, bt, bu, bv, ap, bw, bx, by, aq int32
	var ar, F, as, at, bz, G, bA, bB, bC int32
	var c, bD, bE, H, q, au, bF, bG, av, aw, bH, bI, bJ, bK, bL, bM int64
	var bN, ax, ay, bO, az, bP, bQ, bR, aA, bS, bT, bU, bV, aB, r, bW int64
	var bX, bY, bZ, b0, aC, b1, b2, b3, b4, b5, b6, b7, aD, aE, b8, b9 int64
	var ca int64
	var I, aF, aG, cb, cc, aH, cd, ce, cf float64
	_, _, _, _, _ = aL, aN, aO, bt, bB
	aI = m.G0
	b = aI - 2672
	m.G0 = b
	J = -1
	K = 0
k:
	if J == 1 {
		U = K
		goto d
	}
	if 33030144 <= uint32(b+608) {
		goto e
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aJ-(b+608)) < 131073 {
		goto e
	}
	Fn936(m, b+608)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
e:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = c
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
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c
	aL = 0
	L = *(*int32)(unsafe.Add(a, _consts[44]))
	N = L + 1
	*(*int32)(unsafe.Add(a, _consts[44])) = N
	aM = *(*int32)(unsafe.Add(a, _consts[45]))
	if L < aM {
		R = N
		goto f
	}
	aN = 0
	O = *(*int32)(unsafe.Add(a, _consts[44]))
	s = *(*int32)(unsafe.Add(a, _consts[45]))
	if O <= s {
		P = s
		goto l
	}
	t = s
m:
	if t != 0 {
		goto n
	}
	f = 8
o:
	if f < O {
		t = f
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[45])) = f
	P = f
l:
	aO = 0
	aP = *(*int32)(unsafe.Add(a, _consts[46]))
	Q = Fn932(m, aP, P*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[46])) = Q
	if Q != 0 {
		goto p
	}
	Fn1336(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bB = 0
	bC = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, _consts[44])) = bC + -1
	m.G0 = b + 2672
	return
r:
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ca
	goto g
a:
	by = int32(m.ExcTag)
	b8 = int64(m.ExcVals[0])
	m.ExcPending = 0
	if by == 0 {
		goto s
	}
	m.ExcPending = 1
t:
	return
d:
	if U != 0 {
		goto u
	}
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	d = h + l1
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	I = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = base.I64_extend_i32_u(u) & 255
	if 1 < uint32((u+-1)&255) {
		goto v
	}
	aF = float64(0)
	if base.F64_gt(I, aF)|base.F64_lt(I, aF) != 1 {
		goto b
	}
h:
	aC = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aC
	ce = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aC
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b1
	Fn2647(m, b+576, b+40, 66984, 1074680)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bs == 0 {
		goto r
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b5
	C = b + 24
	D = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if D < 6 {
		goto i
	}
	if D&2147483519 == 67 {
		goto i
	}
	cf = *(*float64)(unsafe.Add(a, uint32(C)))
	if base.B2i32(D != 7)|base.B2i32(base.I32_trunc_sat_f64_u(cf) != 0) != 0 {
		E = C
		goto w
	}
i:
	E = b + 8
w:
	b6 = *(*int64)(unsafe.Add(a, uint32(E)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b7
	goto g
f:
	aR = *(*int32)(unsafe.Add(a, _consts[46]))
	S = aR + R*164 + -164
	T = b + 316
	if T == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(S))) = T
	U = 0
	goto d
p:
	aQ = *(*int32)(unsafe.Add(a, _consts[44]))
	R = aQ
	goto f
n:
	f = t << 1
	goto o
x:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	bt = 0
	bu = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, _consts[44])) = bu + -1
	aD = *(*int64)(unsafe.Add(a, _consts[47]))
	aE = *(*int64)(unsafe.Add(a, _consts[48]))
	bv = *(*int32)(unsafe.Add(a, _consts[3]))
	ap = bv + l1
	*(*int64)(unsafe.Add(a, uint32(ap)+8)) = 0
	bw = 1
	*(*uint8)(unsafe.Add(a, uint32(ap)+16)) = uint8(bw)
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aE
	Fn2534(m, b+296)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto q
b:
	H = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = 37
	aG = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_u(l1)
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = H
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = H
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = aG
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	V = h + aT
	au = int64(*(*uint8)(unsafe.Add(a, uint32(V)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = au
	cb = *(*float64)(unsafe.Add(a, uint32(V)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = au
	bF = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = q
	bG = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = H
	Fn1715(m, b+528, b+264, b+248, b+232)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	av = 1
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = av
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aw
	bH = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = av
	Fn1716(m, b+512, b+216, b+200)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bM
	Fn1716(m, b+496, b+184, b+168)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	W = b + 384
	aX = 2
	X = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(X<<1)+uint32(_consts[15]))))
	v = X * 12
	i = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[16])))
	aY = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[17])))
	if uint32(aY) <= uint32(i) {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[16]))) = i + Y
	aZ = *(*int32)(unsafe.Add(a, _consts[18]))
	a0 = 7
	*(*uint8)(unsafe.Add(a, uint32(aZ+int32(uint32(i)>>4)))) = uint8(a0)
	j = i
z:
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(W))) = base.F64_convert_i32_u(j)
	a2 = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[3]))
	k = a3 + j
	*(*uint16)(unsafe.Add(a, uint32(k)+2)) = uint16(aX)
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(a2)
	*(*int64)(unsafe.Add(a, uint32(k)+4)) = 65536
	Z = j + 16
	aa = 2147483647
	if uint32(Z) < uint32(aa) {
		goto A
	}
	ab = aa
B:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = ab
	bN = *(*int64)(unsafe.Add(a, uint32(b)+392))
	cc = *(*float64)(unsafe.Add(a, uint32(b)+384))
	ac = b + 480
	a4 = 2
	ad = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(ad<<1)+uint32(_consts[15]))))
	w = ad * 12
	l = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[16])))
	a5 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[17])))
	if uint32(a5) <= uint32(l) {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[16]))) = l + ae
	a6 = *(*int32)(unsafe.Add(a, _consts[18]))
	a7 = 7
	*(*uint8)(unsafe.Add(a, uint32(a6+int32(uint32(l)>>4)))) = uint8(a7)
	n = l
D:
	*(*int64)(unsafe.Add(a, uint32(ac)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(ac))) = base.F64_convert_i32_u(n)
	a9 = 0
	ba = *(*int32)(unsafe.Add(a, _consts[3]))
	o = ba + n
	*(*uint16)(unsafe.Add(a, uint32(o)+2)) = uint16(a4)
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(a9)
	*(*int64)(unsafe.Add(a, uint32(o)+4)) = 65536
	af = n + 16
	ag = 2147483647
	if uint32(af) < uint32(ag) {
		goto E
	}
	ah = ag
F:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = ah
	aH = *(*float64)(unsafe.Add(a, uint32(b)+480))
	p = h + base.I32_trunc_sat_f64_u(aH)
	*(*uint8)(unsafe.Add(a, uint32(p)+16)) = uint8(bN)
	*(*float64)(unsafe.Add(a, uint32(p)+24)) = cc
	bb = 1
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(bb)
	ai = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[50])))
	if ai != 0 {
		goto G
	}
	bc = 0
	bd = m.G0
	e = bd - 32
	m.G0 = e
	be = *(*int32)(unsafe.Add(a, _consts[3]))
	g = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[51])))
	x = Fn2607(m, g, g)
	a = m.M
	aj = g << 3
	if aj == bc {
		goto H
	}
	y = *(*int32)(unsafe.Add(a, _consts[3]))
	bf = *(*int32)(unsafe.Add(a, uint32(y+x)+4))
	base.MemoryCopy(m, y+bf, y+67120, aj)
H:
	if g < 1 {
		goto I
	}
	bg = 0
	bh = *(*int32)(unsafe.Add(a, _consts[3]))
	z = 67120
	A = bg
	B = bh
J:
	ax = *(*int64)(unsafe.Add(a, uint32(B+z)))
	if ax&-8796093022208 != -1618481116086272 {
		ak = B
		goto K
	}
	bi = Fn2616(m, base.I32_wrap_i64(ax))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = base.F64_convert_i32_u(bi)
	ay = 72
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = ay
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = ay
	bO = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = bO
	Fn2613(m, x, A, e)
	a = m.M
	bj = *(*int32)(unsafe.Add(a, _consts[3]))
	ak = bj
K:
	al = A + 1
	if g != al {
		z = z + 8
		A = al
		B = ak
		goto J
	}
I:
	m.G0 = e + 32
	az = 72
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = az
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(x)
	bP = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = az
	Fn1489(m, b+352, b+152, 1052360, b+136)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
L:
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = aH
	aA = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(aA)
	if uint32(base.I32_wrap_i64(aA)) < 3 {
		goto c
	}
	bl = 0
	am = *(*int32)(unsafe.Add(a, _consts[52]))
	if am == bl {
		goto c
	}
	if uint32(l1) < uint32(am) {
		goto M
	}
	bm = *(*int32)(unsafe.Add(a, _consts[53]))
	an = int32(uint32(l1) >> 5)
	ao = bm + an&134217472 + an&224
	bS = *(*int64)(unsafe.Add(a, uint32(ao)))
	bT = *(*int64)(unsafe.Add(a, uint32(ao)+16))
	if bS&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(bT^-1) == 0 {
		goto c
	}
M:
	bn = *(*int32)(unsafe.Add(a, _consts[54]))
	bo = 1
	*(*uint8)(unsafe.Add(a, uint32(bn+int32(uint32(l1)>>9)))) = uint8(bo)
c:
	bU = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bV
	Fn2647(m, b+464, b+120, 66984, 1052432)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	aB = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aB
	cd = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = cd
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = r
	bW = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = r
	bY = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aB
	Fn1722(m, b+336, b+104, b+88, b+72, b+56)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto h
v:
	if u&255 == 0 {
		goto b
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bE
	aS = Fn2522(m, b+280)
	a = m.M
	if aS != 0 {
		goto h
	}
	goto b
y:
	a1 = Fn2538(m, Y, 7)
	a = m.M
	j = a1
	goto z
A:
	ab = Z
	goto B
C:
	a8 = Fn2538(m, ae, 7)
	a = m.M
	n = a8
	goto D
E:
	ah = af
	goto F
G:
	*(*uint16)(unsafe.Add(a, uint32(p)+6)) = uint16(ai)
	goto L
s:
	aq = int32(b8)
	m.G0 = b
	ar = *(*int32)(unsafe.Add(a, uint32(aq+4)))
	F = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = b + 316
	at = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if at == 0 {
		goto j
	}
	if as == 0 {
		goto j
	}
	bz = *(*int32)(unsafe.Add(a, uint32(F)))
	if bz == as {
		goto N
	}
	G = 0
O:
	if G != 0 {
		goto P
	}
	Fn21(m, F, ar)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	J = G
	K = ar
	goto k
j:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	G = at
	goto O
}
func Fn416(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) {
	a := m.M
	var dR, b, dS, dT, dU, Z, dV, dW, dX, aI, aJ, aK, dY, dZ, d0, aL int32
	var aM, aN, d1, d2, d3, d4, d5, d6, d7, d8, d9, aO, aP, aQ, ea, eb int32
	var ec, ed, ee, aR, ef, aS, aT, aa, I, eg, eh, ei, ej, J, ek, el int32
	var K, aU, aV, aW, B, o, em, en, aX, eo, ep, f, eq, C, ab, aY int32
	var ac, er, es, et, ad, ae, af, eu, ev, aZ, a0, ew, ex, ey, ez, eA int32
	var eB, eC, eD, eE, eF, eG, eH, eI, eJ, a1, a2, a3, eK, eL, eM, eN int32
	var eO, eP, L, eQ, eR, eS, eT, eU, a4, a5, ag, N, eV, eW, eX, eY int32
	var O, eZ, e0, P, a6, a7, a8, p, e1, a9, e2, e3, g, e4, D, ah int32
	var ba, ai, e5, e6, e7, aj, ak, al, e8, e9, bb, bc, fa, fb, fc, fd int32
	var fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft int32
	var fu, fv, fw, fx, fy, fz, fA, bd, be, am, bf, bg, bh, an, Q, fB int32
	var fC, fD, R, S, fE, fF, fG, fH, fI, bi, bj, ao, T, fJ, fK, fL int32
	var fM, U, fN, fO, V, bk, bl, bm, n, fP, fQ, bn, fR, fS, h, fT int32
	var E, ap, bo, aq, fU, fV, fW, ar, as, at, fX, fY, bp, bq, fZ, f0 int32
	var f1, f2, c, au, f3, f4, f5, f6, br, bs, bt, f7, bu, bv, bw, bx int32
	var av, by, f8, aw, f9, ga, gb, gc, F, q, gd, i, bz, bA, ge, G int32
	var gf, H, r, gg, j, bB, bC, gh, W, gi, gj, gk, gl, gm, gn, gp int32
	var gq, gr, gs, gt, bD, bE, bF, gu, gv, gw, gx, gy, gz, gA, gB, gC int32
	var gD, gE, bG, gF, bH, bI, gG, gH, gI, bJ, gJ, bK, bL, gK, gL, gM int32
	var gN, gO, bM, gP, bN, bO, gQ, gR, gS, gT, bP, gU, gV, gW, gX, gY int32
	var gZ, bQ, bR, bS, g0, g1, g2, g3, g4, g5 int32
	var d, bT, g6, g7, bU, g8, g9, ha, hb, hc, hd, he, hf, hg, hh, hi int64
	var bV, bW, hj, hk, hl, hm, hn, bX, ho, hp, hq, hr, hs, ht, hu, hv int64
	var hw, hx, hy, bY, hz, hA, hB, hC, hD, hE, hF, hG, hH, bZ, b0, hI int64
	var hJ, hK, hL, hM, b1, hN, hO, hP, hQ, hR, b2, b3, hS, hT, b4, b5 int64
	var hU, hV, b6, b7, hW, b8, b9, hX, ca, hY, hZ, h0, h1, h2, cb, cc int64
	var cd, ce, h3, h4, h5, h6, cf, cg, h7, h8, h9, ia, ib, ic, ch, ci int64
	var id, ie, ig, ih, ii, ij, ik, il, im, in, io, ip, cj, ck, iq, ir int64
	var is, it, iu, cl, iv, iw, ix, iy, iz, iA, iB, iC, iD, iE, iF, iG int64
	var iH, iI, iJ, iK, iL, iM, iN, iO, iP, iQ, iR, iS, iT, iU, iV, iW int64
	var iX, iY, iZ, i0, s, cm, i1, i2, i3, i4, i5, i6, i7, i8, i9, ja int64
	var cn, co, jb, jc, cp, cq, jd, cr, je, jf, jg, jh, ji, jj, jk, jl int64
	var jm, jn, jo, jp, jq, jr, js, jt, ju, jv, jw, jx, jy, jz, jA, cs int64
	var jB, jC, jD, jE, jF, ct, cu, jG, jH, jI, jJ, jK, jL, cv, jM, jN int64
	var jO, jP, X, cw, jQ, jR, jS, jT, cx, cy, jU, jV, cz, jW, jX, jY int64
	var jZ, cA, cB, j0, j1, ax, k, cC, cD, j2, e, j3, j4, Y, cE, cF int64
	var j5, j6, cG, cH, j7, j8, j9, ka, kb, kc, kd, ke, kf, cI, cJ, cK int64
	var kg, cL, kh, ki, kj, kk, kl, km, kn, ko, kp, kq, kr, ks, kt, cM int64
	var cN, ku, kv, kw, kx, ky, kz, kA, kB, kC, kD, kE, kF, kG, kH, kI int64
	var kJ, kK, kL, cO, kM, kN, kO, kP, kQ, kR, kS, cP, kT, kU, kV, kW int64
	var ay, cQ, kX, kY, cR, kZ, k0, k1, k2, k3, k4, k5, k6, k7, cS, cT int64
	var k8, k9, cU, la, lb, lc, ld, le, cV, lf, lg, lh, li, lj, lk, ll int64
	var lm, ln, lo, lp, lq, lr, ls, lt, lu, lv, lw, cW, lx, ly, lz, cX int64
	var lA, lB, cY, cZ, lC, lD, lE, lF, lG, c0, lH, lI, lJ, lK, lL, lM int64
	var lN, lO, lP, lQ, lR, lS, lT, lU, lV, lW, lX, c1, c2, lY, lZ, c3 int64
	var c4, ma, mb, c5, mc, md, c6, me, mf, mg, mh, mi, mj, mk, ml, mm int64
	var mn, mo, mp, c7, c8, mq, mr, ms, mt, c9, da, mu, mv, mw, mx, my int64
	var db, mz, mA, mB, mC, mD, mE, mF, dc, mG, mH, mI, mJ, mK, mL, mM int64
	var mN int64
	var dd, de, t, df, az, dg, u, dh, aA, di, mO, v, dj, aB, dk, mP float64
	var mQ, w, dl, aC, dm, dn, mR, mS, mT, mU, mV, do, dp, dq, dr, ds float64
	var dt, du, mW, mX, l, mY, dv, dw, x, dx, aD, dy, y, dz, aE, dA float64
	var dB, aF, dC, mZ, m0, dD, m1, m2, m3, m4, dE, m5, m6, m7, m8, dF float64
	var dG, dH, m9, dI, dJ, z, dK, aG, dL, na, nb, nc, dM, A, dN, aH float64
	var dO, dP, dQ float64
	dR = m.G0
	b = dR - 7296
	m.G0 = b
	if 33030144 <= uint32(b+3120) {
		goto m
	}
	dS = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(dS-(b+3120)) < 131073 {
		goto m
	}
	Fn936(m, b+3120)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
m:
	d = 0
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
	bT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(bT+-1) {
		goto B
	}
	dd = *(*float64)(unsafe.Add(a, uint32(l4)))
	de = float64(0)
	if base.F64_gt(dd, de)|base.F64_lt(dd, de) == 1 {
		goto n
	}
o:
	jI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = jJ
	Fn121(m, b+5232, l1, b+1376)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	jK = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = jK
	jL = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = jL
	Fn345(m, b+2848, b+1360)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	cv = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	if 1 < uint64(cv+-1) {
		goto C
	}
	do = *(*float64)(unsafe.Add(a, uint32(b)+2848))
	dp = float64(0)
	if base.F64_gt(do, dp)|base.F64_lt(do, dp) == 1 {
		goto p
	}
q:
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = 37
	l = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = l
	f2 = *(*int32)(unsafe.Add(a, _consts[3]))
	c = f2 + l1
	au = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2928)))
	mY = *(*float64)(unsafe.Add(a, uint32(c)+2920))
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = mY
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = base.I64_extend_i32_u(au) & 255
	if 1 < uint32((au+-1)&255) {
		goto D
	}
	dv = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	dw = float64(0)
	if base.F64_gt(dv, dw)|base.F64_lt(dv, dw) != 1 {
		goto e
	}
r:
	kA = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = kA
	kB = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = kB
	kC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = kC
	kD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = kD
	Fn2647(m, b+3088, b+816, 88048, 1413224)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	kE = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	if kE == 1 {
		br = b + 3104
		goto E
	}
	kF = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = kF
	kG = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = kG
	Fn1034(m, b+5232, b+800)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	br = b + 5232
E:
	x = *(*float64)(unsafe.Add(a, uint32(br)))
	if base.F64_lt(base.F64_abs(x), float64(9.223372036854776e+18)) == 0 {
		goto F
	}
	bt = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(x))
G:
	kH = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	if kH == 1 {
		bu = b + 3088
		goto H
	}
	kI = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = kI
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = kJ
	Fn1034(m, b+7280, b+784)
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	bu = b + 7280
H:
	y = *(*float64)(unsafe.Add(a, uint32(bu)))
	if base.F64_lt(base.F64_abs(y), float64(9.223372036854776e+18)) == 0 {
		goto I
	}
	bw = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(y))
J:
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = 2
	bx = bw & bt
	if bx != 0 {
		goto K
	}
	dB = float64(0)
L:
	*(*float64)(unsafe.Add(a, uint32(l5))) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = l
	av = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2928)))
	aF = *(*float64)(unsafe.Add(a, uint32(c)+2920))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = base.I64_extend_i32_u(av) & 255
	by = 1
	if uint32(by) < uint32((av+-1)&255) {
		goto M
	}
	dC = float64(0)
	aw = base.F64_gt(aF, dC) | base.F64_lt(aF, dC) ^ 1
s:
	if aw == 0 {
		goto N
	}
	if bx == 0 {
		goto O
	}
N:
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = l
	cO = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2656)))
	mZ = *(*float64)(unsafe.Add(a, uint32(c)+2648))
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = mZ
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cO
	kM = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = kM
	Fn2647(m, b+3056, b+384, 69816, 1413296)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	ga = *(*int32)(unsafe.Add(a, uint32(b)+3064))
	if ga != 7 {
		goto P
	}
	m0 = *(*float64)(unsafe.Add(a, uint32(b)+3056))
	if base.I32_trunc_sat_f64_u(m0) == 0 {
		goto Q
	}
P:
	kN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = kN
	kO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = kO
	kP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = kP
	kQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = kQ
	kR = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = kR
	kS = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = kS
	Fn616(m, l0, l1, b+368, b+352, b+336)
	a = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
b:
	m.G0 = b + 7296
	return
a:
	return
n:
	bU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	Z = base.I32_wrap_i64(bU)
	if Z != 9 {
		goto R
	}
	g8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = g9
	Fn1132(m, b+3104, b+2512)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
S:
	he = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	if he == 1 {
		aI = b + 3104
		goto T
	}
	hf = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = hg
	Fn1034(m, b+5232, b+2496)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	aI = b + 5232
T:
	t = *(*float64)(unsafe.Add(a, uint32(aI)))
	if base.F64_lt(base.F64_abs(t), float64(9.223372036854776e+18)) == 0 {
		goto U
	}
	aK = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(t))
V:
	if aK&256 == 0 {
		goto W
	}
	hh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = hi
	Fn121(m, b+5232, l1, b+2480)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	if Z == 0 {
		goto X
	}
	bV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = bV
	bW = 4674752905884991488
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = bW
	hj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = hk
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = bV
	Fn1172(m, b+3072, b+2464, b+2448, -1554927784)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	hl = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	if hl == 1 {
		aL = b + 3072
		goto Y
	}
	hm = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = hn
	Fn1034(m, b+5232, b+2432)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	aL = b + 5232
Y:
	u = *(*float64)(unsafe.Add(a, uint32(aL)))
	if base.F64_lt(base.F64_abs(u), float64(9.223372036854776e+18)) == 0 {
		goto Z
	}
	aN = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(u))
aa:
	bX = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = bX
	*(*float64)(unsafe.Add(a, uint32(b)+2992)) = base.F64_convert_i32_s(aN & -257)
	ho = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = hq
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = bX
	Fn1564(m, b+3088, b+2416, 32888, b+2400, 1411280, 1)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	hr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = hw
	Fn616(m, l0, l1, b+2384, b+2368, b+2352)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	goto b
B:
	if bT == 0 {
		goto o
	}
	g6 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = g7
	dU = Fn2522(m, b+2544)
	a = m.M
	if dU == 0 {
		goto o
	}
	goto n
R:
	ha = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = hb
	Fn2647(m, b+5232, b+2528, 32888, 1411208)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	hc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = hd
	goto S
U:
	if 9218868437227405311 < base.I64_reinterpret_f64(t)&9223372036854775807 {
		aJ = 0
		goto ab
	}
	df = float64(4.294967296e+09)
	az = base.F64_copysign(base.F64_sub(t, base.F64_mul(base.F64_trunc(base.F64_mul(t, float64(2.3283064365386963e-10))), df)), t)
	if base.F64_lt(az, float64(0)) != 0 {
		goto ac
	}
	dg = az
ad:
	aJ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dg))
ab:
	aK = aJ
	goto V
ac:
	dg = base.F64_add(az, df)
	goto ad
ae:
	Fn2536(m, 42, 67584)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
af:
	Fn2536(m, 42, 67584)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	Fn2536(m, 42, 67584)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	Fn2536(m, 42, 67584)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	Fn2536(m, 42, 67584)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	Fn2536(m, 42, 67584)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	Fn2536(m, 42, 67584)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
al:
	Fn2536(m, 42, 67584)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
am:
	Fn2536(m, 42, 67584)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
X:
	Fn2536(m, 42, 67584)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
W:
	hx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = hy
	Fn2647(m, b+5232, b+2336, 87960, 1411712)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = bY
	hz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = hz
	if base.I32_wrap_i64(bY) != 7 {
		goto an
	}
	mO = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	if base.I32_trunc_sat_f64_u(mO) == 0 {
		goto ao
	}
an:
	Fn124(m, b+5232, l1)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	hA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = hD
	Fn2647(m, b+3072, b+2320, 87864, 1411784)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+3096))
	if d6 == 0 {
		goto am
	}
	hE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = hH
	Fn1564(m, b+3056, b+2304, 87864, b+2288, 1411856, 1)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	if Z == 0 {
		goto al
	}
	bZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = bZ
	b0 = 4674752905884991488
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = b0
	hI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = hJ
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = bZ
	Fn1172(m, b+3024, b+2272, b+2256, -1554927784)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	hK = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	if hK == 1 {
		aO = b + 3024
		goto ap
	}
	hL = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = hM
	Fn1034(m, b+7280, b+2240)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	aO = b + 7280
ap:
	v = *(*float64)(unsafe.Add(a, uint32(aO)))
	if base.F64_lt(base.F64_abs(v), float64(9.223372036854776e+18)) == 0 {
		goto aq
	}
	aQ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(v))
ar:
	b1 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = b1
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = base.F64_convert_i32_s(aQ | 128)
	hN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = hP
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = b1
	Fn1564(m, b+5232, b+2224, 32888, b+2208, 1411928, 1)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
Z:
	if 9218868437227405311 < base.I64_reinterpret_f64(u)&9223372036854775807 {
		aM = 0
		goto as
	}
	dh = float64(4.294967296e+09)
	aA = base.F64_copysign(base.F64_sub(u, base.F64_mul(base.F64_trunc(base.F64_mul(u, float64(2.3283064365386963e-10))), dh)), u)
	if base.F64_lt(aA, float64(0)) != 0 {
		goto at
	}
	di = aA
au:
	aM = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(di))
as:
	aN = aM
	goto aa
at:
	di = base.F64_add(aA, dh)
	goto au
ao:
	Fn124(m, b+5232, l1)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	hQ = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = hR
	Fn2647(m, b+5232, b+2192, 106728, 1412000)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = b3
	*(*int64)(unsafe.Add(a, uint32(l7)+8)) = b2
	*(*int64)(unsafe.Add(a, uint32(l7))) = b3
	hS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = hT
	Fn2647(m, b+5232, b+2176, 88024, 1412072)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = b5
	*(*int64)(unsafe.Add(a, uint32(l8)+8)) = b4
	*(*int64)(unsafe.Add(a, uint32(l8))) = b5
	hU = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = hV
	Fn2647(m, b+5232, b+2160, 69512, 1412144)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = b6
	aR = b + 3072
	ef = 2
	aS = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(aS<<1)+uint32(_consts[15]))))
	aa = aS * 12
	I = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[16])))
	eg = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[17])))
	if uint32(eg) <= uint32(I) {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[16]))) = I + aT
	eh = *(*int32)(unsafe.Add(a, _consts[18]))
	ei = 7
	*(*uint8)(unsafe.Add(a, uint32(eh+int32(uint32(I)>>4)))) = uint8(ei)
	J = I
aw:
	*(*int64)(unsafe.Add(a, uint32(aR)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(aR))) = base.F64_convert_i32_u(J)
	ek = 0
	el = *(*int32)(unsafe.Add(a, _consts[3]))
	K = el + J
	*(*uint16)(unsafe.Add(a, uint32(K)+2)) = uint16(ef)
	*(*uint16)(unsafe.Add(a, uint32(K))) = uint16(ek)
	*(*int64)(unsafe.Add(a, uint32(K)+4)) = 65536
	aU = J + 16
	aV = 2147483647
	if uint32(aU) < uint32(aV) {
		goto ax
	}
	aW = aV
ay:
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = aW
	B = *(*int32)(unsafe.Add(a, _consts[3]))
	mP = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	o = B + base.I32_trunc_sat_f64_u(mP)
	em = 195
	*(*uint8)(unsafe.Add(a, uint32(o)+16)) = uint8(em)
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = 4682135026953879552
	mQ = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	*(*float64)(unsafe.Add(a, uint32(o)+32)) = mQ
	hW = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*uint8)(unsafe.Add(a, uint32(o)+17)) = uint8(hW)
	en = 2
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(en)
	aX = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[57])))
	if aX != 0 {
		goto az
	}
	eo = 0
	ep = m.G0
	f = ep - 32
	m.G0 = f
	eq = *(*int32)(unsafe.Add(a, _consts[3]))
	C = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[58])))
	ab = Fn2607(m, C, C)
	a = m.M
	aY = C << 3
	if aY == eo {
		goto aA
	}
	ac = *(*int32)(unsafe.Add(a, _consts[3]))
	er = *(*int32)(unsafe.Add(a, uint32(ac+ab)+4))
	base.MemoryCopy(m, ac+er, ac+110192, aY)
aA:
	if C < 1 {
		goto aB
	}
	es = 0
	et = *(*int32)(unsafe.Add(a, _consts[3]))
	ad = 110192
	ae = es
	af = et
aC:
	b8 = *(*int64)(unsafe.Add(a, uint32(af+ad)))
	if b8&-8796093022208 != -1618481116086272 {
		aZ = af
		goto aD
	}
	eu = Fn2616(m, base.I32_wrap_i64(b8))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(f)+16)) = base.F64_convert_i32_u(eu)
	b9 = 72
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = b9
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = b9
	hX = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(f))) = hX
	Fn2613(m, ab, ae, f)
	a = m.M
	ev = *(*int32)(unsafe.Add(a, _consts[3]))
	aZ = ev
aD:
	a0 = ae + 1
	if C != a0 {
		ad = ad + 8
		ae = a0
		af = aZ
		goto aC
	}
aB:
	m.G0 = f + 32
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = base.F64_convert_i32_u(ab)
	ca = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = ca
	hY = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = h0
	Fn1489(m, b+5232, b+2144, 1072088, b+2128)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
aE:
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = h2
	if 33030144 <= uint32(b+5232) {
		goto t
	}
	ex = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ex-(b+5232)) < 131073 {
		goto t
	}
	Fn936(m, b+5232)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
t:
	cb = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = cb
	cc = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = cc
	cd = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = cd
	ce = 4626885667169763328
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = cb
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = h4
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = cc
	h5 = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = h6
	Fn808(m, b+5168, l1, b+2112, b+2096, b+2080, b+2064)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	eA = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	if eA == 0 {
		goto ak
	}
	cf = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = cf
	cg = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = cg
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = h8
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = cg
	Fn1564(m, b+5200, b+2048, 88064, b+2032, 1409624, 1)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(l6))) = ia
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = 0
	ib = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = ic
	if 33030144 <= uint32(b+5232) {
		goto u
	}
	eC = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(eC-(b+5232)) < 131073 {
		goto u
	}
	Fn936(m, b+5232)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
u:
	ch = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = ch
	ci = 4619567317775286272
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = ch
	id = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	ie = *(*int64)(unsafe.Add(a, uint32(l7)))
	ig = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = ih
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = ie
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = id
	ii = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = ij
	Fn808(m, b+5184, l1, b+2016, b+2000, b+1984, b+1968)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	eF = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	if eF == 0 {
		goto aj
	}
	ik = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = il
	im = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = im
	in = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = in
	Fn1564(m, b+5216, b+1952, 88064, b+1936, 1119464, 1)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	io = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(l7)+8)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(l7))) = ip
	eH = *(*int32)(unsafe.Add(a, uint32(l7)+8))
	if eH == 0 {
		goto ai
	}
	cj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = cj
	ck = 4674752905884991488
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = ck
	iq = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = ir
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = cj
	Fn1172(m, b+3024, b+1920, b+1904, -1554927784)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	is = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	if is == 1 {
		a1 = b + 3024
		goto aF
	}
	it = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = iu
	Fn1034(m, b+7280, b+1888)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	a1 = b + 7280
aF:
	w = *(*float64)(unsafe.Add(a, uint32(a1)))
	if base.F64_lt(base.F64_abs(w), float64(9.223372036854776e+18)) == 0 {
		goto aG
	}
	a3 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(w))
aH:
	cl = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = cl
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = base.F64_convert_i32_s(a3 | 2)
	iv = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = ix
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = cl
	Fn1564(m, b+5232, b+1872, 32888, b+1856, 1412216, 1)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	iy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = iz
	eL = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if eL == 0 {
		goto ah
	}
	iA = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = iD
	Fn1564(m, b+5232, b+1840, 4488, b+1824, 1412288, 1)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	iE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = iJ
	Fn1564(m, b+5232, b+1808, 4488, b+1792, 1412360, 1)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	iK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = iP
	Fn1564(m, b+5232, b+1776, 87832, b+1760, 1412432, 1)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = iR
	if bU&4294967295 == 0 {
		goto ag
	}
	iS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = iV
	Fn1564(m, b+5232, b+1744, 87864, b+1728, 1412504, 1)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = 37
	dn = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = dn
	L = B + l1
	iW = int64(*(*uint8)(unsafe.Add(a, uint32(L)+3424)))
	mR = *(*float64)(unsafe.Add(a, uint32(L)+3416))
	iX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = iY
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = mR
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = iW
	iZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = i0
	Fn2647(m, b+3056, b+1712, 87864, 1412576)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = s
	cm = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = s
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = i6
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = s
	i7 = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = i8
	Fn2475(m, b+5232, b+1696, b+1680, b+1664, b+1648, b+1632, b+1616)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	i9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = ja
	Fn2647(m, b+5232, b+1600, 87864, 1412648)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = co
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = cn
	*(*int64)(unsafe.Add(a, uint32(l6))) = co
	mS = *(*float64)(unsafe.Add(a, uint32(l9)))
	jb = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	Fn648(m, b+5232, l1)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	mT = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	jc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	eU = 2
	a4 = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(a4<<1)+uint32(_consts[15]))))
	ag = a4 * 12
	N = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[16])))
	eV = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[17])))
	if uint32(eV) <= uint32(N) {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[16]))) = N + a5
	eW = *(*int32)(unsafe.Add(a, _consts[18]))
	eX = 7
	*(*uint8)(unsafe.Add(a, uint32(eW+int32(uint32(N)>>4)))) = uint8(eX)
	O = N
aJ:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = base.F64_convert_i32_u(O)
	eZ = 0
	e0 = *(*int32)(unsafe.Add(a, _consts[3]))
	P = e0 + O
	*(*uint16)(unsafe.Add(a, uint32(P)+2)) = uint16(eU)
	*(*uint16)(unsafe.Add(a, uint32(P))) = uint16(eZ)
	*(*int64)(unsafe.Add(a, uint32(P)+4)) = 65536
	a6 = O + 16
	a7 = 2147483647
	if uint32(a6) < uint32(a7) {
		goto aK
	}
	a8 = a7
aL:
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = a8
	mU = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	p = B + base.I32_trunc_sat_f64_u(mU)
	*(*uint8)(unsafe.Add(a, uint32(p)+16)) = uint8(jb)
	*(*uint8)(unsafe.Add(a, uint32(p)+17)) = uint8(jc)
	*(*float64)(unsafe.Add(a, uint32(p)+32)) = mT
	*(*float64)(unsafe.Add(a, uint32(p)+24)) = mS
	e1 = 2
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(e1)
	a9 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[69])))
	if a9 != 0 {
		goto aM
	}
	e2 = 0
	e3 = m.G0
	g = e3 - 32
	m.G0 = g
	e4 = *(*int32)(unsafe.Add(a, _consts[3]))
	D = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[70])))
	ah = Fn2607(m, D, D)
	a = m.M
	ba = D << 3
	if ba == e2 {
		goto aN
	}
	ai = *(*int32)(unsafe.Add(a, _consts[3]))
	e5 = *(*int32)(unsafe.Add(a, uint32(ai+ah)+4))
	base.MemoryCopy(m, ai+e5, ai+110040, ba)
aN:
	if D < 1 {
		goto aO
	}
	e6 = 0
	e7 = *(*int32)(unsafe.Add(a, _consts[3]))
	aj = 110040
	ak = e6
	al = e7
aP:
	cp = *(*int64)(unsafe.Add(a, uint32(al+aj)))
	if cp&-8796093022208 != -1618481116086272 {
		bb = al
		goto aQ
	}
	e8 = Fn2616(m, base.I32_wrap_i64(cp))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(g)+16)) = base.F64_convert_i32_u(e8)
	cq = 72
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = cq
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = cq
	jd = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(g))) = jd
	Fn2613(m, ah, ak, g)
	a = m.M
	e9 = *(*int32)(unsafe.Add(a, _consts[3]))
	bb = e9
aQ:
	bc = ak + 1
	if D != bc {
		aj = aj + 8
		ak = bc
		al = bb
		goto aP
	}
aO:
	m.G0 = g + 32
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = base.F64_convert_i32_u(ah)
	cr = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = cr
	je = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = je
	jf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = jg
	Fn1489(m, b+7280, b+1584, 1071872, b+1568)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
aR:
	jh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = ji
	fb = *(*int32)(unsafe.Add(a, uint32(b)+3112))
	if fb == 0 {
		goto af
	}
	jj = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = jl
	jm = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = jm
	Fn1564(m, b+5232, b+1552, 87960, b+1536, 1412720, 1)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	jn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = jp
	jq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = jr
	js = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = ju
	Fn341(m, b+3088, l1, b+1520, b+1504, b+1488)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	fe = *(*int32)(unsafe.Add(a, uint32(b)+3112))
	if fe == 0 {
		goto ae
	}
	jv = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = jv
	jw = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = jy
	Fn1564(m, b+5232, b+1472, 88048, b+1456, 1412792, 1)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	jz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = jA
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = dn
	cs = int64(*(*uint8)(unsafe.Add(a, uint32(L)+3488)))
	mV = *(*float64)(unsafe.Add(a, uint32(L)+3480))
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = mV
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = cs
	jB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = jC
	jD = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = jD
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = cs
	Fn1564(m, b+5232, b+1440, 87960, b+1424, 1412864, 1)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	jE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = jF
	ct = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = ct
	cu = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = ct
	jG = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = jG
	jH = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = jH
	Fn653(m, l0, b+1408, b+1392)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	goto b
aq:
	if 9218868437227405311 < base.I64_reinterpret_f64(v)&9223372036854775807 {
		aP = 0
		goto aS
	}
	dj = float64(4.294967296e+09)
	aB = base.F64_copysign(base.F64_sub(v, base.F64_mul(base.F64_trunc(base.F64_mul(v, float64(2.3283064365386963e-10))), dj)), v)
	if base.F64_lt(aB, float64(0)) != 0 {
		goto aT
	}
	dk = aB
aU:
	aP = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dk))
aS:
	aQ = aP
	goto ar
aT:
	dk = base.F64_add(aB, dj)
	goto aU
av:
	ej = Fn2538(m, aT, 7)
	a = m.M
	J = ej
	goto aw
ax:
	aW = aU
	goto ay
az:
	*(*uint16)(unsafe.Add(a, uint32(o)+6)) = uint16(aX)
	goto aE
aG:
	if 9218868437227405311 < base.I64_reinterpret_f64(w)&9223372036854775807 {
		a2 = 0
		goto aV
	}
	dl = float64(4.294967296e+09)
	aC = base.F64_copysign(base.F64_sub(w, base.F64_mul(base.F64_trunc(base.F64_mul(w, float64(2.3283064365386963e-10))), dl)), w)
	if base.F64_lt(aC, float64(0)) != 0 {
		goto aW
	}
	dm = aC
aX:
	a2 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dm))
aV:
	a3 = a2
	goto aH
aW:
	dm = base.F64_add(aC, dl)
	goto aX
aI:
	eY = Fn2538(m, a5, 7)
	a = m.M
	O = eY
	goto aJ
aK:
	a8 = a6
	goto aL
aM:
	*(*uint16)(unsafe.Add(a, uint32(p)+6)) = uint16(a9)
	goto aR
p:
	jO = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = jP
	Fn2647(m, b+5232, b+1328, 97032, 1412936)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = X
	cw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = X
	if 1 < uint64(X+-1) {
		goto aY
	}
	dq = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	dr = float64(0)
	if base.F64_gt(dq, dr)|base.F64_lt(dq, dr) == 1 {
		goto v
	}
f:
	cz = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	if 1 < uint64(cz+-1) {
		goto aZ
	}
	ds = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	dt = float64(0)
	if base.F64_gt(ds, dt)|base.F64_lt(ds, dt) == 1 {
		goto w
	}
g:
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = j0
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = j1
	bd = 0
	be = Fn2628(m, b+1232, bd, bd)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = 2
	if be != 0 {
		goto a0
	}
	du = float64(1)
a1:
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = du
	if be != 0 {
		goto a2
	}
	am = *(*int32)(unsafe.Add(a, _consts[3]))
	bf = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	bg = 72
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(bf<<1)+uint32(_consts[15]))))
	an = bf * 12
	Q = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[16])))
	fB = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[17])))
	if uint32(fB) <= uint32(Q) {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[16]))) = Q + bh
	fC = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*uint8)(unsafe.Add(a, uint32(fC+int32(uint32(Q)>>4)))) = uint8(bg)
	R = Q
a4:
	S = am + R
	ax = 4646078742144221184
	*(*int64)(unsafe.Add(a, uint32(S)+16)) = ax
	*(*int64)(unsafe.Add(a, uint32(S)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = R + 16
	*(*int32)(unsafe.Add(a, uint32(S))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = ax
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = base.F64_convert_i32_u(R)
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = k
	cC = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = cC
	cD = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ax
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = j2
	Fn830(m, b+3088, b+1216, b+1200, b+1184, b+1168)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = e
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = j3
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = j4
	Fn1017(m, l6, b+1152, b+1136, b+1120, b+1104)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	Y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = Y
	cE = 4680982189012156416
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = cE
	cF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = Y
	j5 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = j5
	j6 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = j6
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = Y
	Fn1175(m, b+5232, b+1088, b+1072, b+1056, 1970251400)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	cG = 4682310399058509824
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = cG
	cH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = cH
	j7 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = j7
	j8 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = j8
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cH
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = j9
	ka = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ka
	Fn1175(m, b+5232, b+1040, b+1024, b+1008, 531796067)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	kb = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = kb
	kc = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = kc
	fI = 3
	bi = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(bi<<1)+uint32(_consts[15]))))
	ao = bi * 12
	T = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[16])))
	fJ = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[17])))
	if uint32(fJ) <= uint32(T) {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[16]))) = T + bj
	fK = *(*int32)(unsafe.Add(a, _consts[18]))
	fL = 7
	*(*uint8)(unsafe.Add(a, uint32(fK+int32(uint32(T)>>4)))) = uint8(fL)
	U = T
a6:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = base.F64_convert_i32_u(U)
	fN = 0
	fO = *(*int32)(unsafe.Add(a, _consts[3]))
	V = fO + U
	*(*uint16)(unsafe.Add(a, uint32(V)+2)) = uint16(fI)
	*(*uint16)(unsafe.Add(a, uint32(V))) = uint16(fN)
	*(*int64)(unsafe.Add(a, uint32(V)+4)) = 65536
	bk = U + 16
	bl = 2147483647
	if uint32(bk) < uint32(bl) {
		goto a7
	}
	bm = bl
a8:
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = bm
	kd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = kd
	ke = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = ke
	mW = *(*float64)(unsafe.Add(a, uint32(b)+3056))
	n = am + base.I32_trunc_sat_f64_u(mW)
	mX = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	*(*float64)(unsafe.Add(a, uint32(n)+24)) = mX
	kf = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*uint8)(unsafe.Add(a, uint32(n)+16)) = uint8(kf)
	fP = 1799
	*(*uint16)(unsafe.Add(a, uint32(n)+17)) = uint16(fP)
	cI = 0
	*(*int64)(unsafe.Add(a, uint32(n)+32)) = cI
	*(*int64)(unsafe.Add(a, uint32(n)+40)) = cI
	fQ = 3
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(fQ)
	bn = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[71])))
	if bn != 0 {
		goto a9
	}
	fR = 0
	fS = m.G0
	h = fS - 32
	m.G0 = h
	fT = *(*int32)(unsafe.Add(a, _consts[3]))
	E = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[72])))
	ap = Fn2607(m, E, E)
	a = m.M
	bo = E << 3
	if bo == fR {
		goto ba
	}
	aq = *(*int32)(unsafe.Add(a, _consts[3]))
	fU = *(*int32)(unsafe.Add(a, uint32(aq+ap)+4))
	base.MemoryCopy(m, aq+fU, aq+110248, bo)
ba:
	if E < 1 {
		goto bb
	}
	fV = 0
	fW = *(*int32)(unsafe.Add(a, _consts[3]))
	ar = 110248
	as = fV
	at = fW
bc:
	cJ = *(*int64)(unsafe.Add(a, uint32(at+ar)))
	if cJ&-8796093022208 != -1618481116086272 {
		bp = at
		goto bd
	}
	fX = Fn2616(m, base.I32_wrap_i64(cJ))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(h)+16)) = base.F64_convert_i32_u(fX)
	cK = 72
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = cK
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = cK
	kg = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(h))) = kg
	Fn2613(m, ap, as, h)
	a = m.M
	fY = *(*int32)(unsafe.Add(a, _consts[3]))
	bp = fY
bd:
	bq = as + 1
	if E != bq {
		ar = ar + 8
		as = bq
		at = bp
		goto bc
	}
bb:
	m.G0 = h + 32
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = base.F64_convert_i32_u(ap)
	cL = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cL
	kh = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = kh
	ki = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = kj
	Fn1489(m, b+5232, b+992, 1072160, b+976)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
be:
	kk = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = kk
	kl = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = kl
	Fn735(m, b+5232, l1, b+960)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
a2:
	km = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = km
	kn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ko
	kp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = kp
	kq = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = kq
	kr = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = kr
	Fn616(m, l0, l1, b+944, b+928, b+912)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	goto b
C:
	if cv == 0 {
		goto q
	}
	jM = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = jN
	fu = Fn2522(m, b+1344)
	a = m.M
	if fu == 0 {
		goto q
	}
	goto p
v:
	jS = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = jS
	jT = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = jT
	Fn2647(m, b+5232, b+1296, 97032, 1413008)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = cx
	Fn2647(m, b+3056, b+1280, 98216, 1413080)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	jU = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = jV
	goto f
aY:
	if X == 0 {
		goto f
	}
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = jR
	fw = Fn2522(m, b+1312)
	a = m.M
	if fw == 0 {
		goto f
	}
	goto v
w:
	jY = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = jY
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = jZ
	Fn2647(m, b+5232, b+1248, 110208, 1413152)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	cA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = cA
	goto g
aZ:
	if cz == 0 {
		goto g
	}
	jW = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = jW
	jX = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = jX
	fz = Fn2522(m, b+1264)
	a = m.M
	if fz == 0 {
		goto g
	}
	goto w
a0:
	du = float64(0)
	goto a1
a3:
	fD = Fn2538(m, bh, bg)
	a = m.M
	R = fD
	goto a4
a5:
	fM = Fn2538(m, bj, 7)
	a = m.M
	U = fM
	goto a6
a7:
	bm = bk
	goto a8
a9:
	*(*uint16)(unsafe.Add(a, uint32(n)+6)) = uint16(bn)
	goto be
e:
	cM = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = cM
	cN = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = cN
	ku = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ku
	kv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = kv
	kw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = kw
	kx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = kx
	ky = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	kz = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = kz
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ky
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cN
	Fn109(m, b+5232, l1, b+880, b+864, b+848, b+832)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	goto r
D:
	if au&255 == 0 {
		goto e
	}
	ks = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ks
	kt = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = kt
	f3 = Fn2522(m, b+896)
	a = m.M
	if f3 != 0 {
		goto r
	}
	goto e
F:
	if 9218868437227405311 < base.I64_reinterpret_f64(x)&9223372036854775807 {
		bs = 0
		goto bf
	}
	dx = float64(4.294967296e+09)
	aD = base.F64_copysign(base.F64_sub(x, base.F64_mul(base.F64_trunc(base.F64_mul(x, float64(2.3283064365386963e-10))), dx)), x)
	if base.F64_lt(aD, float64(0)) != 0 {
		goto bg
	}
	dy = aD
bh:
	bs = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dy))
bf:
	bt = bs
	goto G
bg:
	dy = base.F64_add(aD, dx)
	goto bh
I:
	if 9218868437227405311 < base.I64_reinterpret_f64(y)&9223372036854775807 {
		bv = 0
		goto bi
	}
	dz = float64(4.294967296e+09)
	aE = base.F64_copysign(base.F64_sub(y, base.F64_mul(base.F64_trunc(base.F64_mul(y, float64(2.3283064365386963e-10))), dz)), y)
	if base.F64_lt(aE, float64(0)) != 0 {
		goto bj
	}
	dA = aE
bk:
	bv = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dA))
bi:
	bw = bv
	goto J
bj:
	dA = base.F64_add(aE, dz)
	goto bk
K:
	dB = float64(1)
	goto L
M:
	if av&255 == 0 {
		aw = by
		goto s
	}
	kK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = kK
	kL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = kL
	f8 = Fn2522(m, b+768)
	a = m.M
	aw = base.B2i32(f8 == 0)
	goto s
c:
	mE = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = mE
	mF = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = mF
	Fn409(m, b+3088, b+64)
	a = m.M
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	dc = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	if 1 < uint64(dc+-1) {
		goto bl
	}
	dP = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	dQ = float64(0)
	if base.F64_gt(dP, dQ)|base.F64_lt(dP, dQ) != 1 {
		goto d
	}
x:
	mI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = mI
	mJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = mJ
	mK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = mK
	mL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = mL
	mM = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b))) = mM
	mN = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = mN
	Fn616(m, l0, l1, b+32, b+16, b)
	a = m.M
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	goto b
h:
	lW = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = lW
	lX = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = lX
	Fn2647(m, b+5232, b+592, 101744, 1413800)
	a = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = c2
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = c1
	*(*int64)(unsafe.Add(a, uint32(l2))) = c2
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = 37
	lY = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = lY
	lZ = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = lZ
	Fn2647(m, b+5232, b+576, 97032, 1413872)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c3
	Fn690(m, b+5232, b+560)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	ma = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = ma
	mb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = mb
	na = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	*(*float64)(unsafe.Add(a, uint32(c)+2056)) = na
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*uint8)(unsafe.Add(a, uint32(c)+2064)) = uint8(c5)
	if uint32(base.I32_wrap_i64(c5)) < 3 {
		goto i
	}
	gE = 0
	bG = *(*int32)(unsafe.Add(a, _consts[52]))
	if bG == gE {
		goto i
	}
	if uint32(l1) < uint32(bG) {
		goto bm
	}
	gF = *(*int32)(unsafe.Add(a, _consts[53]))
	bH = int32(uint32(l1) >> 5)
	bI = gF + bH&134217472 + bH&224
	mc = *(*int64)(unsafe.Add(a, uint32(bI)))
	md = *(*int64)(unsafe.Add(a, uint32(bI)+16))
	if mc&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(md^-1) == 0 {
		goto i
	}
bm:
	gG = *(*int32)(unsafe.Add(a, _consts[54]))
	gH = 1
	*(*uint8)(unsafe.Add(a, uint32(gG+int32(uint32(l1)>>9)))) = uint8(gH)
i:
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = l
	nb = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(c)+2008)) = nb
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = 37
	c6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+2016)) = uint8(c6)
	if uint32(base.I32_wrap_i64(c6)) < 3 {
		goto j
	}
	gI = 0
	bJ = *(*int32)(unsafe.Add(a, _consts[52]))
	if bJ == gI {
		goto j
	}
	if uint32(l1) < uint32(bJ) {
		goto bn
	}
	gJ = *(*int32)(unsafe.Add(a, _consts[53]))
	bK = int32(uint32(l1) >> 5)
	bL = gJ + bK&134217472 + bK&224
	me = *(*int64)(unsafe.Add(a, uint32(bL)))
	mf = *(*int64)(unsafe.Add(a, uint32(bL)+16))
	if me&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(mf^-1) == 0 {
		goto j
	}
bn:
	gK = *(*int32)(unsafe.Add(a, _consts[54]))
	gL = 1
	*(*uint8)(unsafe.Add(a, uint32(gK+int32(uint32(l1)>>9)))) = uint8(gL)
j:
	gM = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+2048)) = uint8(gM)
	*(*int64)(unsafe.Add(a, uint32(c)+2040)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = l
	gN = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+2096)) = uint8(gN)
	*(*int64)(unsafe.Add(a, uint32(c)+2088)) = 0
	gO = 0
	bM = *(*int32)(unsafe.Add(a, _consts[52]))
	if bM == gO {
		goto y
	}
	if uint32(l1) < uint32(bM) {
		goto bo
	}
	gP = *(*int32)(unsafe.Add(a, _consts[53]))
	bN = int32(uint32(l1) >> 5)
	bO = gP + bN&134217472 + bN&224
	mg = *(*int64)(unsafe.Add(a, uint32(bO)))
	mh = *(*int64)(unsafe.Add(a, uint32(bO)+16))
	if mg&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(mh^-1) == 0 {
		goto y
	}
bo:
	gQ = *(*int32)(unsafe.Add(a, _consts[54]))
	gR = 1
	*(*uint8)(unsafe.Add(a, uint32(gQ+int32(uint32(l1)>>9)))) = uint8(gR)
y:
	gS = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+2032)) = uint8(gS)
	*(*int64)(unsafe.Add(a, uint32(c)+2024)) = 0
	gT = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if gT == 7 {
		goto bp
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = 4607182418800017408
bq:
	mi = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = mi
	mj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = mj
	mk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = mk
	ml = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ml
	Fn201(m, b+5232, l1, b+544, b+528)
	a = m.M
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
br:
	mm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = mm
	mn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = mn
	mo = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = mo
	mp = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = mp
	Fn2647(m, b+5232, b+512, 69512, 1414088)
	a = m.M
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = c8
	mq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = mq
	mr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = mr
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c7
	Fn417(m, b+5232, l1, b+496, b+480)
	a = m.M
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	ms = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = ms
	mt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(l3))) = mt
	gX = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if gX == 0 {
		goto bs
	}
	c9 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = c9
	da = 4674752905884991488
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = da
	mu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = mu
	mv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = mv
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c9
	Fn1172(m, b+3024, b+464, b+448, -1554927784)
	a = m.M
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	mw = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	if mw == 1 {
		bQ = b + 3024
		goto bt
	}
	mx = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = mx
	my = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = my
	Fn1034(m, b+7280, b+432)
	a = m.M
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	bQ = b + 7280
bt:
	A = *(*float64)(unsafe.Add(a, uint32(bQ)))
	if base.F64_lt(base.F64_abs(A), float64(9.223372036854776e+18)) == 0 {
		goto bu
	}
	bS = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(A))
bv:
	db = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = db
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = base.F64_convert_i32_s(bS | 134221824)
	mz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = mz
	mA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = mA
	mB = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = mB
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = db
	Fn1564(m, b+5232, b+416, 32888, b+400, 1414160, 1)
	a = m.M
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	mC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = mC
	mD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = mD
	goto b
bw:
	Fn2536(m, 42, 67584)
	a = m.M
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bx:
	Fn2536(m, 42, 67584)
	a = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
by:
	Fn2536(m, 42, 67584)
	a = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	ly = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ly
	lz = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = lz
	Fn409(m, b+5232, b+752)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	cX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	if 1 < uint64(cX+-1) {
		goto bz
	}
	dI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	dJ = float64(0)
	if base.F64_gt(dI, dJ)|base.F64_lt(dI, dJ) == 1 {
		goto z
	}
	goto h
Q:
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = l
	cP = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2400)))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = cP
	dD = *(*float64)(unsafe.Add(a, uint32(c)+2392))
	*(*float64)(unsafe.Add(a, uint32(l5))) = dD
	if cP != 7 {
		goto bA
	}
	if base.I32_trunc_sat_f64_u(dD) == 0 {
		goto c
	}
bA:
	kT = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = kT
	kU = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = kU
	kV = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = kV
	kW = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = kW
	Fn730(m, l6, l1, b+320, b+304)
	a = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	ay = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = ay
	cQ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ay
	kX = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = kX
	kY = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = kY
	F = b + 288
	q = b + 272
	gd = m.G0
	i = gd - 32
	m.G0 = i
	cR = *(*int64)(unsafe.Add(a, uint32(F)+8))
	if cR != ay {
		goto bB
	}
	kZ = *(*int64)(unsafe.Add(a, uint32(q)+8))
	m1 = *(*float64)(unsafe.Add(a, uint32(F)))
	m2 = *(*float64)(unsafe.Add(a, uint32(q)))
	G = base.B2i32(kZ == 1) & base.F64_eq(m1, m2)
k:
	m.G0 = i + 32
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = 2
	if G != 0 {
		goto bC
	}
	dE = float64(1)
bD:
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = dE
	if G != 0 {
		goto bE
	}
	k4 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = k4
	k5 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = k5
	k6 = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k6
	k7 = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = k7
	Fn2647(m, b+5232, b+256, 96552, 1413440)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	cS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = cT
	k8 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = k8
	k9 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = k9
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cS
	H = b + 240
	r = b + 224
	gg = m.G0
	j = gg - 32
	m.G0 = j
	cU = *(*int64)(unsafe.Add(a, uint32(H)+8))
	if cU != 1 {
		goto bF
	}
	la = *(*int64)(unsafe.Add(a, uint32(r)+8))
	m5 = *(*float64)(unsafe.Add(a, uint32(H)))
	m6 = *(*float64)(unsafe.Add(a, uint32(r)))
	W = base.B2i32(la == 1) & base.F64_eq(m5, m6)
l:
	m.G0 = j + 32
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = 2
	if W != 0 {
		goto bG
	}
	dF = float64(1)
bH:
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = dF
bE:
	cV = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	if 1 < uint64(cV+-1) {
		goto bI
	}
	dG = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	dH = float64(0)
	if base.F64_gt(dG, dH)|base.F64_lt(dG, dH) == 1 {
		goto A
	}
	goto c
bB:
	bz = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bA = base.I32_wrap_i64(cR)
	if bA&-129 != 67 {
		goto bJ
	}
	if bz&-129 == 67 {
		k0 = *(*int64)(unsafe.Add(a, uint32(F)+8))
		*(*int64)(unsafe.Add(a, uint32(i)+24)) = k0
		k1 = *(*int64)(unsafe.Add(a, uint32(F)))
		*(*int64)(unsafe.Add(a, uint32(i)+16)) = k1
		k2 = *(*int64)(unsafe.Add(a, uint32(q)))
		*(*int64)(unsafe.Add(a, uint32(i))) = k2
		k3 = *(*int64)(unsafe.Add(a, uint32(q)+8))
		*(*int64)(unsafe.Add(a, uint32(i)+8)) = k3
		ge = Fn2629(m, i+16, i)
		a = m.M
		G = ge
		goto k
	}
bJ:
	if bA != bz {
		G = 0
		goto k
	}
	m3 = *(*float64)(unsafe.Add(a, uint32(F)))
	m4 = *(*float64)(unsafe.Add(a, uint32(q)))
	G = base.B2i32(base.I32_trunc_sat_f64_u(m3) == base.I32_trunc_sat_f64_u(m4))
	goto k
bC:
	dE = float64(0)
	goto bD
bF:
	bB = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bC = base.I32_wrap_i64(cU)
	if bC&-129 != 67 {
		goto bK
	}
	if bB&-129 == 67 {
		lb = *(*int64)(unsafe.Add(a, uint32(H)+8))
		*(*int64)(unsafe.Add(a, uint32(j)+24)) = lb
		lc = *(*int64)(unsafe.Add(a, uint32(H)))
		*(*int64)(unsafe.Add(a, uint32(j)+16)) = lc
		ld = *(*int64)(unsafe.Add(a, uint32(r)))
		*(*int64)(unsafe.Add(a, uint32(j))) = ld
		le = *(*int64)(unsafe.Add(a, uint32(r)+8))
		*(*int64)(unsafe.Add(a, uint32(j)+8)) = le
		gh = Fn2629(m, j+16, j)
		a = m.M
		W = gh
		goto l
	}
bK:
	if bC != bB {
		W = 0
		goto l
	}
	m7 = *(*float64)(unsafe.Add(a, uint32(H)))
	m8 = *(*float64)(unsafe.Add(a, uint32(r)))
	W = base.B2i32(base.I32_trunc_sat_f64_u(m7) == base.I32_trunc_sat_f64_u(m8))
	goto l
bG:
	dF = float64(0)
	goto bH
A:
	gj = *(*int32)(unsafe.Add(a, uint32(l8)+8))
	if gj == 0 {
		goto by
	}
	lh = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = lh
	li = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = li
	lj = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = lj
	lk = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = lk
	Fn1564(m, b+5232, b+192, 96552, b+176, 1413512, 1)
	a = m.M
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	ll = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = ll
	lm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = lm
	ln = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ln
	lo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = lo
	lp = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = lp
	lq = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = lq
	Fn396(m, b+5232, l1, b+160, b+144)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	lr = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = lr
	ls = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ls
	lt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = lt
	lu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = lu
	lv = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = lv
	lw = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = lw
	Fn749(m, b+5232, l1, b+128, b+112, b+96)
	a = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = 37
	m9 = *(*float64)(unsafe.Add(a, uint32(c)+3432))
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = m9
	cW = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3440)))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cW
	lx = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = lx
	Fn2534(m, b+80)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bI:
	if cV == 0 {
		goto c
	}
	lf = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = lf
	lg = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = lg
	gi = Fn2522(m, b+208)
	a = m.M
	if gi == 0 {
		goto c
	}
	goto A
z:
	gr = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if gr == 0 {
		goto bx
	}
	cY = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = cY
	cZ = 4674752905884991488
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = cZ
	lC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = lC
	lD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = lD
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cY
	Fn1172(m, b+3024, b+720, b+704, -1554927784)
	a = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	lE = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	if lE == 1 {
		bD = b + 3024
		goto bL
	}
	lF = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = lF
	lG = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = lG
	Fn1034(m, b+7280, b+688)
	a = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	bD = b + 7280
bL:
	z = *(*float64)(unsafe.Add(a, uint32(bD)))
	if base.F64_lt(base.F64_abs(z), float64(9.223372036854776e+18)) == 0 {
		goto bM
	}
	bF = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(z))
bN:
	c0 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = c0
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = base.F64_convert_i32_s(bF | 192)
	lH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = lH
	lI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = lI
	lJ = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = lJ
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = c0
	Fn1564(m, b+5232, b+672, 32888, b+656, 1413584, 1)
	a = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	lK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = lK
	lL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = lL
	lM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = lM
	lN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = lN
	lO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = lO
	lP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = lP
	Fn2647(m, b+5232, b+640, 87864, 1413656)
	a = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	lQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = lQ
	lR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = lR
	gw = *(*int32)(unsafe.Add(a, uint32(b)+3096))
	if gw == 0 {
		goto bw
	}
	lS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = lS
	lT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = lT
	lU = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = lU
	lV = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = lV
	Fn1564(m, b+3056, b+624, 87864, b+608, 1413728, 1)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
bz:
	if cX == 0 {
		goto h
	}
	lA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = lA
	lB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = lB
	gq = Fn2522(m, b+736)
	a = m.M
	if gq == 0 {
		goto h
	}
	goto z
bM:
	if 9218868437227405311 < base.I64_reinterpret_f64(z)&9223372036854775807 {
		bE = 0
		goto bO
	}
	dK = float64(4.294967296e+09)
	aG = base.F64_copysign(base.F64_sub(z, base.F64_mul(base.F64_trunc(base.F64_mul(z, float64(2.3283064365386963e-10))), dK)), z)
	if base.F64_lt(aG, float64(0)) != 0 {
		goto bP
	}
	dL = aG
bQ:
	bE = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dL))
bO:
	bF = bE
	goto bN
bP:
	dL = base.F64_add(aG, dK)
	goto bQ
bp:
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = 2
	nc = *(*float64)(unsafe.Add(a, uint32(l2)))
	bP = base.I32_trunc_sat_f64_u(nc)
	if bP != 0 {
		goto bR
	}
	dM = float64(0)
bS:
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = dM
	if bP == 0 {
		goto br
	}
	goto bq
bR:
	dM = float64(1)
	goto bS
bs:
	Fn2536(m, 42, 67584)
	a = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bu:
	if 9218868437227405311 < base.I64_reinterpret_f64(A)&9223372036854775807 {
		bR = 0
		goto bT
	}
	dN = float64(4.294967296e+09)
	aH = base.F64_copysign(base.F64_sub(A, base.F64_mul(base.F64_trunc(base.F64_mul(A, float64(2.3283064365386963e-10))), dN)), A)
	if base.F64_lt(aH, float64(0)) != 0 {
		goto bU
	}
	dO = aH
bV:
	bR = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dO))
bT:
	bS = bR
	goto bv
bU:
	dO = base.F64_add(aH, dN)
	goto bV
d:
	Fn155(m, b+5232, l1)
	a = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	goto x
bl:
	if dc == 0 {
		goto d
	}
	mG = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = mG
	mH = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = mH
	g3 = Fn2522(m, b+48)
	a = m.M
	if g3 != 0 {
		goto x
	}
	goto d
	goto d
}
func Fn1173(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, aN, bY, bZ, gt, gu, gv, I, gw, gx, gy, gz, gA, gB, gC, gD int64
	var gE, gF, gG, gH, gI, b0, gJ, gK, b1, gL, gM, gN, gO, gP, gQ, gR int64
	var b2, b3, gS, gT, b4, b5, gU, gV, gW, gX, gY, gZ, b6, g0, b7, b8 int64
	var g1, g2, b9, ca, g3, g4, cb, g5, g6, cc, g7, cd, ce, g8, g9, cf int64
	var cg, ha, hb, aO, hc, hd, he, ch, hf, ci, cj, hg, hh, aP, ck, cl int64
	var hi, hj, cm, cn, co, hk, hl, cp, cq, hm, hn, aQ, cr, cs, ho, hp int64
	var aR, hq, hr, hs, ct, ht, cu, cv, hu, hv, ag, cw, cx, hw, hx, ah int64
	var aS, cy, cz, hy, hz, ai, cA, cB, hA, hB, aj, aT, hC, hD, hE, hF int64
	var cC, cD, hG, hH, hI, hJ, hK, hL, cE, cF, hM, hN, hO, u, cG, hP int64
	var hQ, cH, hR, hS, cI, cJ, hT, hU, cK, cL, cM, cN, hV, hW, cO, cP int64
	var hX, hY, cQ, cR, cS, cT, hZ, h0, cU, cV, cW, cX, h1, h2, cY, cZ int64
	var c0, c1, h3, h4, c2, c3, j, c4, h5, h6, c5, h7, h8, c6, h9, ia int64
	var ib, ic, id, ie, ig, ih, ii, ij, ik, il, im, in, io, ip, iq, p int64
	var ir, c7, is, it, iu, iv, c8, c9, iw, ix, da, iy, iz, iA, iB, iC int64
	var iD, iE, iF, iG, iH, iI, iJ, iK, iL, iM, iN, iO, q, iP, db, iQ int64
	var iR, iS, iT, dc, dd, iU, iV, de, iW, iX, iY, iZ, i0, i1, i2, i3 int64
	var i4, i5, i6, i7, i8, df, i9, ja, jb, jc, jd, je, jf int64
	var jg, b, y, J, aU, jh, dg, ji, jj, jk, jl, jm, jn, jo, jp, jq int32
	var jr, K, js, dh, di, jt, ju, d, jv, jw, jx, aV, jy, jz, jA, aW int32
	var jB, jC, jD, jE, jF, aX, jG, jH, jI, jJ, dj, dk, dl, dm, dn, do int32
	var dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, jK, dD int32
	var jL, jM, aY, jN, aZ, jO, jP, jQ, jR, jS, jT, jU, jV, L, jW, n int32
	var jX, o, jY, v, jZ, a0, j0, dE, a1, dF, z, ak, a2, dG, dH, dI int32
	var dJ, a3, dK, N, a4, dL, dM, dN, dO, al, a5, O, dP, dQ, dR, a6 int32
	var a7, dS, dT, dU, dV, dW, j1, j2, j3, j4, j5, j6, e, a8, j7, j8 int32
	var j9, ka, kb, dX, a9, dY, A, ba, dZ, d0, d1, d2, bb, d3, P, bc int32
	var d4, d5, d6, d7, am, bd, Q, d8, d9, ea, be, bf, eb, ec, ed, ee int32
	var ef, bg, an, eg, eh, kc, ei, ao, bh, kd, ej, bi, ek, el, R, em int32
	var en, w, eo, B, ap, ke, bj, C, ep, eq, er, es, aq, et, kf, kg int32
	var eu, ev, S, bk, kh, ew, ki, ex, ey, kj, ez, ar, kk, bl, bm, as int32
	var eA, eB, kl, at, bn, au, km, eC, T, eD, eE, kn, eF, eG, ko, eH int32
	var bo, kp, kq, bp, eI, eJ, eK, U, kr, eL, eM, ks, kt, bq, eN, eO int32
	var br, bs, ku, eP, kv, V, kw, eQ, eR, kx, ky, bt, D, kz, eS, kA int32
	var kB, av, eT, kC, kD, eU, eV, eW, eX, eY, aw, kE, bu, bv, kF, eZ int32
	var e0, kG, e1, e2, kH, e3, e4, kI, e5, e6, e7, kJ, kK, W, kL, X int32
	var ax, bw, bx, by, e8, e9, kM, kN, bz, fa, bA, kO, kP, kQ, kR, bB int32
	var ay, fb, fc, kS, fd, az, bC, kT, fe, bD, ff, fg, Y, fh, fi, x int32
	var fj, f, E, aA, kU, bE, Z, fk, fl, fm, fn, aB, fo, kV, kW, fp int32
	var fq, aa, bF, kX, fr, kY, fs, ft, kZ, fu, aC, k0, bG, bH, aD, fv int32
	var fw, k1, aE, bI, aF, k2, fx, ab, fy, fz, k3, fA, fB, k4, fC, bJ int32
	var k5, k6, fD, bK, fE, fF, ac, fG, k7, k8, bL, bM, bN, k9, fH, la int32
	var F, lb, fI, fJ, lc, ld, le, aG, bO, lf, lg, fK, fL, fM, fN, fO int32
	var aH, lh, bP, bQ, li, fP, fQ, lj, aI, fR, lk, fS, fT, ll, fU, bR int32
	var fV, bS, bT, lm, ln, lo, lp, lq, ad, lr, fW, bU, fX, ls, fY, lt int32
	var lu, aJ, fZ, aK, lv, lw int32
	var lx, ly, bV, lz, aL, lA, lB, f0, f1, bW, f2, f3, f4, f5, f6, f7 float64
	var f8, f9, k, ga, l, gb, gc, gd, h, lC, i, lD, aM, ge, gf, gg float64
	var gh, lE, r, gi, g, gj, gk, gl, gm, gn, gp, gq, lF, lG, lH, gr float64
	var s, lI, ae, G, lJ, gs, t, lK, af, H, lL, lM, lN, lO, bX float64
	c = 0
	jg = m.G0
	b = jg - 2160
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = c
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
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if y&-129 == 67 {
		goto o
	}
	if y < 6 {
		goto o
	}
	lx = *(*float64)(unsafe.Add(a, uint32(l1)))
	J = base.I32_trunc_sat_f64_u(lx)
	if base.B2i32(y == 7)&base.B2i32(J == 0) != 0 {
		goto o
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aU&-129 == 67 {
		goto p
	}
	if aU < 6 {
		goto p
	}
	ly = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.B2i32(aU == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ly) == 0) != 0 {
		goto p
	}
	bV = *(*float64)(unsafe.Add(a, uint32(l2)))
	aN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(aN) != 7 {
		aL = bV
		I = aN
		goto u
	}
	if base.I32_trunc_sat_f64_u(bV) == 0 {
		aL = bV
		I = aN
		goto u
	}
	bY = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = bY
	bZ = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = bZ
	gt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = gu
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = bY
	Fn1160(m, b+2128, b+1568, b+1552)
	a = m.M
	jh = m.ExcPending
	if jh != 0 {
		goto a
	}
	lz = *(*float64)(unsafe.Add(a, uint32(b)+2128))
	gv = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	aL = lz
	I = gv
u:
	dg = base.I32_wrap_i64(I)
	if dg != 5 {
		goto ab
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = aL
v:
	gA = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = gB
	if y != 33 {
		goto ac
	}
	gC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gH
	Fn1276(m, b+2144, b+32, b+16, b)
	a = m.M
	jj = m.ExcPending
	if jj != 0 {
		goto a
	}
	lA = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	if base.F64_ne(lA, float64(0)) != 0 {
		goto d
	}
	Fn2536(m, 42, 48936)
	a = m.M
	jk = m.ExcPending
	if jk != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	Fn2536(m, 42, 6752)
	a = m.M
	lw = m.ExcPending
	if lw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	je = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = je
	jf = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = jf
	m.G0 = b + 2160
	return
q:
	gs = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	fj = base.I32_trunc_sat_f64_u(gs)
	if fj == 0 {
		goto c
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	t = *(*float64)(unsafe.Add(a, uint32(b)+2048))
	f = *(*int32)(unsafe.Add(a, _consts[3]))
	E = f + fj
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(E)+6)))
	if aA != 0 {
		goto ae
	}
	iP = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = iP
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = gs
	kU = *(*int32)(unsafe.Add(a, uint32(E)))
	bE = kU * 20
	Z = *(*int32)(unsafe.Add(a, uint32(E)+12))
	fk = bE + Z
	if base.I32_wrap_i64(q) != 5 {
		goto af
	}
	if bE < 1 {
		goto c
	}
	fl = base.I32_trunc_sat_f64_u(t)
	fm = 2147483647
	if uint32(fl) < uint32(fm) {
		goto ag
	}
	fn = fm
ah:
	aB = Z
ai:
	fo = f + aB
	kV = *(*int32)(unsafe.Add(a, uint32(fo+4)))
	if kV != fn {
		goto aj
	}
	kW = int32(*(*uint8)(unsafe.Add(a, uint32(fo+18))))
	if kW&255 == 5 {
		F = aB
		goto g
	}
aj:
	fp = aB + 20
	if fp < fk {
		aB = fp
		goto ai
	}
c:
	fV = *(*int32)(unsafe.Add(a, _consts[3]))
	lL = *(*float64)(unsafe.Add(a, uint32(l1)))
	bS = base.I32_trunc_sat_f64_u(lL)
	bT = fV + bS
	lm = *(*int32)(unsafe.Add(a, uint32(bT)))
	if uint32(lm) <= uint32(d) {
		goto w
	}
	ln = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	if uint32(ln) <= uint32(d) {
		goto w
	}
	lo = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	iY = *(*int64)(unsafe.Add(a, uint32(fV+lo+d<<3)))
	if iY != 0 {
		aJ = bS
		goto r
	}
w:
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = i0
	Fn1285(m, b+2144, b+272)
	a = m.M
	lp = m.ExcPending
	if lp != 0 {
		goto a
	}
	lM = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	if base.F64_eq(lM, float64(0)) != 0 {
		aJ = bS
		goto r
	}
	Fn2536(m, 42, 6784)
	a = m.M
	lq = m.ExcPending
	if lq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	fh = (int32(uint32(Y)>>15) ^ Y) * -2048144777
	fi = (int32(uint32(fh)>>13) ^ fh) * -1028477379
	x = int32(uint32(fi)>>16) ^ fi
	goto q
ak:
	bB = z + a2
	if a2 < 4 {
		az = z
		bC = 374761393
		goto al
	}
	ay = z
	fb = 374761393
am:
	fc = ay + 4
	kS = *(*int32)(unsafe.Add(a, uint32(ak+4+ay)))
	fd = base.I32_rotl(kS*-1028477379+fb, int32(17)) * 668265263
	if ay+8 <= bB {
		ay = fc
		fb = fd
		goto am
	}
	az = fc
	bC = fd
al:
	if bB == az {
		bD = bC
		goto an
	}
	kT = *(*int32)(unsafe.Add(a, uint32(ak+az)+4))
	fe = -1
	bD = base.I32_rotl(kT&int32(int64(fe<<(uint((bB-az)<<3)%32))^int64(fe))*-1028477379+bC, int32(17)) * 668265263
an:
	ff = (int32(uint32(bD)>>15) ^ bD) * -2048144777
	fg = (int32(uint32(ff)>>13) ^ ff) * -1028477379
	x = int32(uint32(fg)>>16) ^ fg
	goto q
b:
	Fn2536(m, 42, 6784)
	a = m.M
	kR = m.ExcPending
	if kR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if base.F64_eq(g, float64(0)) != 0 {
		goto ao
	}
	iA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = iH
	Fn1552(m, b+2144, b+144, b+128, b+112, b+96, v)
	a = m.M
	kJ = m.ExcPending
	if kJ != 0 {
		goto a
	}
ap:
	if d == -1 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = 72
	lJ = *(*float64)(unsafe.Add(a, uint32(l1)))
	W = base.I32_trunc_sat_f64_u(lJ)
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = base.F64_convert_i32_u(W)
	kL = *(*int32)(unsafe.Add(a, _consts[3]))
	iO = int64(*(*uint32)(unsafe.Add(a, uint32(kL+W))))
	if base.I64_extend_i32_s(d) < iO {
		goto aq
	}
	X = d + 1
	ax = *(*int32)(unsafe.Add(a, _consts[3]))
	bw = ax + W
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	if uint32(bx) <= uint32(X) {
		bz = ax
		goto x
	}
	by = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	if uint32(by) <= uint32(X) {
		bz = ax
		goto x
	}
	if uint32(bx) < uint32(by) {
		goto ar
	}
	e8 = by
as:
	e9 = (e8 - X) << 3
	if e9 == 0 {
		goto at
	}
	kM = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	base.MemoryFill(m, ax+kM+X<<3, int32(0), e9)
at:
	kN = *(*int32)(unsafe.Add(a, _consts[3]))
	bz = kN
x:
	*(*int32)(unsafe.Add(a, uint32(bz+W))) = X
aq:
	fa = *(*int32)(unsafe.Add(a, _consts[3]))
	bA = fa + W
	kO = *(*int32)(unsafe.Add(a, uint32(bA)))
	if uint32(kO) <= uint32(d) {
		goto y
	}
	kP = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	if uint32(kP) <= uint32(d) {
		goto y
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	*(*int64)(unsafe.Add(a, uint32(fa+kQ+d<<3))) = 0
y:
	goto d
z:
	e = *(*int32)(unsafe.Add(a, _consts[3]))
	a8 = e + J
	j7 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if uint32(j7) <= uint32(d) {
		goto A
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	if uint32(j8) <= uint32(d) {
		goto A
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	ik = *(*int64)(unsafe.Add(a, uint32(e+j9+d<<3)))
	if ik != 0 {
		goto f
	}
A:
	il = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = il
	im = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = im
	Fn1285(m, b+2144, b+576)
	a = m.M
	ka = m.ExcPending
	if ka != 0 {
		goto a
	}
	lG = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	if base.F64_eq(lG, float64(0)) != 0 {
		goto f
	}
	in = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = in
	io = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = io
	Fn1162(m, b+2064, b+560)
	a = m.M
	kb = m.ExcPending
	if kb != 0 {
		goto a
	}
	ip = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = iq
	dX = *(*int32)(unsafe.Add(a, uint32(b)+2104))
	if dX == 5 {
		w = 0
		goto B
	}
	lH = *(*float64)(unsafe.Add(a, uint32(b)+2096))
	a9 = base.I32_trunc_sat_f64_u(lH)
	dY = 2147483647
	if uint32(a9) < uint32(dY) {
		goto au
	}
	A = dY
av:
	ba = *(*int32)(unsafe.Add(a, uint32(e+a9)))
	if dX != 67 {
		goto aw
	}
	dZ = 1
	d0 = ba << (uint(dZ) % 32)
	if dZ <= d0 {
		goto ax
	}
	R = 374761393
s:
	em = (int32(uint32(R)>>15) ^ R) * -2048144777
	en = (int32(uint32(em)>>13) ^ em) * -1028477379
	w = int32(uint32(en)>>16) ^ en
B:
	gr = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	eo = base.I32_trunc_sat_f64_u(gr)
	if eo == 0 {
		goto b
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	s = *(*float64)(unsafe.Add(a, uint32(b)+2048))
	B = e + eo
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(B)+6)))
	if ap != 0 {
		goto ay
	}
	ir = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = ir
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = gr
	ke = *(*int32)(unsafe.Add(a, uint32(B)))
	bj = ke * 20
	C = *(*int32)(unsafe.Add(a, uint32(B)+12))
	ep = bj + C
	if base.I32_wrap_i64(p) != 5 {
		goto az
	}
	if bj < 1 {
		goto b
	}
	eq = base.I32_trunc_sat_f64_u(s)
	er = 2147483647
	if uint32(eq) < uint32(er) {
		goto aA
	}
	es = er
aB:
	aq = C
aC:
	et = e + aq
	kf = *(*int32)(unsafe.Add(a, uint32(et+4)))
	if kf != es {
		goto aD
	}
	kg = int32(*(*uint8)(unsafe.Add(a, uint32(et+18))))
	if kg&255 == 5 {
		D = aq
		goto h
	}
aD:
	eu = aq + 20
	if eu < ep {
		aq = eu
		goto aC
	}
	goto b
o:
	Fn2536(m, 42, 6360)
	a = m.M
	j6 = m.ExcPending
	if j6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn2536(m, 42, 6392)
	a = m.M
	j5 = m.ExcPending
	if j5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
ab:
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = aL
	if dg&-129 == 67 {
		gw = *(*int64)(unsafe.Add(a, uint32(b)+2152))
		*(*int64)(unsafe.Add(a, uint32(b)+2136)) = gw
		gx = *(*int64)(unsafe.Add(a, uint32(b)+2144))
		*(*int64)(unsafe.Add(a, uint32(b)+2128)) = gx
		goto v
	}
	gy = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = gz
	Fn1015(m, b+2128, b+1536)
	a = m.M
	ji = m.ExcPending
	if ji != 0 {
		goto a
	}
	goto v
ac:
	if 11 < uint32(y+-80) {
		goto aE
	}
	gI = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	if gI&4294967167 == 67 {
		goto aF
	}
	b0 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = b0
aG:
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = b1
	gL = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = gL
	if base.I32_wrap_i64(b1) == 1 {
		goto aH
	}
	d = -1
i:
	b7 = 4663591763351437312
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = b7
	b8 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = b8
	g1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = g2
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = b8
	Fn1123(m, b+2144, b+1408, b+1392)
	a = m.M
	jv = m.ExcPending
	if jv != 0 {
		goto a
	}
	bW = float64(0)
	f2 = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	if base.F64_eq(f2, bW) != 0 {
		f5 = bW
		goto aI
	}
	b9 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = b9
	ca = 4663591763351437312
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = ca
	g3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = g4
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = b9
	Fn1172(m, b+2048, b+1376, b+1360, -2091850227)
	a = m.M
	jw = m.ExcPending
	if jw != 0 {
		goto a
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	if 1 < uint64(cb+-1) {
		goto aJ
	}
	f3 = *(*float64)(unsafe.Add(a, uint32(b)+2048))
	f4 = float64(0)
	aV = base.F64_gt(f3, f4) | base.F64_lt(f3, f4)
C:
	f5 = base.F64_convert_i32_s(aV)
aI:
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = f5
	cc = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = cc
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = g7
	cd = 4663609355537481728
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = cd
	ce = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = ce
	g8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = g9
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = ce
	Fn1123(m, b+2144, b+1328, b+1312)
	a = m.M
	jy = m.ExcPending
	if jy != 0 {
		goto a
	}
	f6 = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	if base.F64_eq(f6, float64(0)) != 0 {
		f9 = bW
		goto aK
	}
	cf = 4663609355537481728
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = cf
	cg = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = cg
	ha = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = hb
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = cg
	Fn1172(m, b+2144, b+1296, b+1280, 378559351)
	a = m.M
	jz = m.ExcPending
	if jz != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = aO
	hc = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = hc
	if 1 < uint64(aO+-1) {
		goto aL
	}
	f7 = *(*float64)(unsafe.Add(a, uint32(b)+2048))
	f8 = float64(0)
	aW = base.F64_gt(f7, f8) | base.F64_lt(f7, f8)
D:
	f9 = base.F64_convert_i32_s(aW)
aK:
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = f9
	ch = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = ch
	hf = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = hf
	ci = 4661551069770285056
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = ci
	cj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = cj
	hg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = hh
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = cj
	Fn1123(m, b+2144, b+1248, b+1232)
	a = m.M
	jB = m.ExcPending
	if jB != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	k = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	if base.F64_eq(k, float64(0)) != 0 {
		goto aM
	}
	ck = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = ck
	cl = 4661551069770285056
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = cl
	hi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	hj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = hj
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = hi
	Fn1172(m, b+2144, b+1216, b+1200, 344506837)
	a = m.M
	jC = m.ExcPending
	if jC != 0 {
		goto a
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = cm
aN:
	hk = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = hl
	cp = 4663574171165392896
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = cp
	cq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = cq
	hm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = hn
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cq
	Fn1123(m, b+2144, b+1184, b+1168)
	a = m.M
	jD = m.ExcPending
	if jD != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	ga = float64(0)
	l = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	if base.F64_eq(l, ga) != 0 {
		gd = ga
		goto aO
	}
	cr = 4663574171165392896
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = cr
	cs = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = cs
	ho = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = hp
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = cs
	Fn1172(m, b+2144, b+1152, b+1136, 1217607948)
	a = m.M
	jE = m.ExcPending
	if jE != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = aR
	hq = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = hq
	if 1 < uint64(aR+-1) {
		goto aP
	}
	gb = *(*float64)(unsafe.Add(a, uint32(b)+2048))
	gc = float64(0)
	aX = base.F64_gt(gb, gc) | base.F64_lt(gb, gc)
E:
	gd = base.F64_convert_i32_s(aX)
aO:
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = gd
	ct = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = ct
	ht = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = ht
	cu = 4663626947723526144
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = cu
	cv = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = cv
	hu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = hv
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cv
	Fn1123(m, b+2144, b+1104, b+1088)
	a = m.M
	jG = m.ExcPending
	if jG != 0 {
		goto a
	}
	h = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	if base.F64_ne(h, float64(0)) != 0 {
		goto aQ
	}
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = ag
F:
	cy = 4663635743816548352
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = cy
	cz = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = cz
	hy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = hz
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cz
	Fn1123(m, b+2144, b+1040, b+1024)
	a = m.M
	jI = m.ExcPending
	if jI != 0 {
		goto a
	}
	i = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	if base.F64_ne(i, float64(0)) != 0 {
		goto aR
	}
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = ai
G:
	dj = base.F64_gt(h, float64(-2.147483649e+09)) & base.F64_lt(h, float64(2.147483648e+09))
	if dj != 1 {
		goto aS
	}
	dm = base.I32_trunc_sat_f64_s(h)
aT:
	dn = base.F64_gt(i, float64(-2.147483649e+09)) & base.F64_lt(i, float64(2.147483648e+09))
	if dn != 1 {
		goto aU
	}
	dq = base.I32_trunc_sat_f64_s(i)
aV:
	if dq|dm == 0 {
		goto aW
	}
	if base.F64_gt(k, float64(-2.147483649e+09)) == 0 {
		goto H
	}
	if base.F64_lt(k, float64(2.147483648e+09)) == 0 {
		goto H
	}
	dt = base.I32_trunc_sat_f64_s(k)
aX:
	if base.F64_gt(l, float64(-2.147483649e+09)) == 0 {
		goto I
	}
	if base.F64_lt(l, float64(2.147483648e+09)) == 0 {
		goto I
	}
	dw = base.I32_trunc_sat_f64_s(l)
aY:
	if dw|dt != 0 {
		goto aZ
	}
aW:
	if dj == 0 {
		goto a0
	}
	dz = base.I32_trunc_sat_f64_s(h)
a1:
	if dn == 0 {
		goto a2
	}
	dC = base.I32_trunc_sat_f64_s(i)
a3:
	hC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = hF
	Fn1174(m, b+1936, b+976, b+960)
	a = m.M
	jK = m.ExcPending
	if jK != 0 {
		goto a
	}
	dD = dC | dz
	aM = base.F64_convert_i32_s(dD)
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	if 1 < uint64(cC+-1) {
		goto a4
	}
	ge = *(*float64)(unsafe.Add(a, uint32(b)+1936))
	gf = float64(0)
	if base.F64_gt(ge, gf)|base.F64_lt(ge, gf) == 1 {
		goto J
	}
	j = 2
	g = aM
e:
	L = base.F64_ne(g, float64(0))
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	if 1 < uint64(c4+-1) {
		goto a5
	}
	gj = *(*float64)(unsafe.Add(a, uint32(b)+2016))
	gk = float64(0)
	if base.F64_gt(gj, gk)|base.F64_lt(gj, gk) != 1 {
		n = L
		goto l
	}
	n = L | 2
l:
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	if 1 < uint64(c5+-1) {
		goto a6
	}
	gl = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	gm = float64(0)
	if base.F64_gt(gl, gm)|base.F64_lt(gl, gm) != 1 {
		o = n
		goto m
	}
	o = n | 4
m:
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	if 1 < uint64(c6+-1) {
		goto a7
	}
	gn = *(*float64)(unsafe.Add(a, uint32(b)+1984))
	gp = float64(0)
	if base.F64_gt(gn, gp)|base.F64_lt(gn, gp) != 1 {
		v = o
		goto n
	}
	v = o | 8
n:
	if d == -1 {
		goto f
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = j
	if 1 < uint64(j+-1) {
		goto a8
	}
	gq = float64(0)
	a0 = base.F64_gt(g, gq) | base.F64_lt(g, gq) ^ 1
K:
	if v != 14 {
		goto z
	}
	if a0 == 0 {
		goto z
	}
	id = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ie
	Fn1162(m, b+1920, b+432)
	a = m.M
	j0 = m.ExcPending
	if j0 != 0 {
		goto a
	}
	ig = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = ij
	dE = *(*int32)(unsafe.Add(a, uint32(b)+2104))
	if dE == 5 {
		x = 0
		goto q
	}
	lF = *(*float64)(unsafe.Add(a, uint32(b)+2096))
	a1 = base.I32_trunc_sat_f64_u(lF)
	dF = 2147483647
	if uint32(a1) < uint32(dF) {
		goto a9
	}
	z = dF
ba:
	ak = *(*int32)(unsafe.Add(a, _consts[3]))
	a2 = *(*int32)(unsafe.Add(a, uint32(ak+a1)))
	if dE != 67 {
		goto ak
	}
	dG = 1
	dH = a2 << (uint(dG) % 32)
	if dG <= dH {
		goto bb
	}
	Y = 374761393
	goto k
bc:
	Fn2536(m, 42, 6552)
	a = m.M
	j4 = m.ExcPending
	if j4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	if y == 72 {
		goto bd
	}
	d = -1
	goto i
aF:
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = gK
	Fn1638(m, b+2144, b+1424)
	a = m.M
	jl = m.ExcPending
	if jl != 0 {
		goto a
	}
	goto aG
aH:
	gM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gR
	Fn1637(m, b+2144, b+80, b+64, b+48)
	a = m.M
	jm = m.ExcPending
	if jm != 0 {
		goto a
	}
	lB = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	if base.F64_ne(lB, float64(0)) != 0 {
		goto d
	}
	Fn2536(m, 42, 6424)
	a = m.M
	jn = m.ExcPending
	if jn != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	if base.I32_wrap_i64(b2) != 195 {
		goto t
	}
	f0 = *(*float64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = b2
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = f0
	jo = *(*int32)(unsafe.Add(a, _consts[3]))
	jp = *(*int32)(unsafe.Add(a, uint32(jo+base.I32_trunc_sat_f64_u(f0))))
	if jp != 6 {
		goto t
	}
	b3 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = b3
	gS = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = gT
	b4 = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = b3
	jq = Fn2629(m, b+1520, b+1504)
	a = m.M
	if jq == 0 {
		goto t
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = base.F64_convert_i32_u(J)
	b5 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = b5
	gU = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = gW
	Fn1535(m, b+2144, b+1488, b+1472)
	a = m.M
	jr = m.ExcPending
	if jr != 0 {
		goto a
	}
	goto d
t:
	gX = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = gY
	K = Fn1116(m, b+1456)
	a = m.M
	js = m.ExcPending
	if js != 0 {
		goto a
	}
	if K == -1 {
		d = -1
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = 72
	f1 = base.F64_convert_i32_u(J)
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = f1
	dh = *(*int32)(unsafe.Add(a, _consts[3]))
	gZ = int64(*(*uint32)(unsafe.Add(a, uint32(dh+J))))
	if !(gZ <= base.I64_extend_i32_s(K)) {
		d = K
		goto i
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2048)) = f1
	b6 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = b6
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = g0
	di = Fn1536(m, b+1440)
	a = m.M
	jt = m.ExcPending
	if jt != 0 {
		goto a
	}
	if di == 0 {
		d = K
		goto i
	}
	ju = int32(*(*uint8)(unsafe.Add(a, uint32(dh+di)+16)))
	if ju&8 == 0 {
		goto bc
	}
	d = K
	goto i
aJ:
	if base.B2i32(cb == 0) != 0 {
		aV = 0
		goto C
	}
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = g6
	jx = Fn2522(m, b+1344)
	a = m.M
	aV = jx
	goto C
aL:
	if base.B2i32(aO == 0) != 0 {
		aW = 0
		goto D
	}
	hd = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = he
	jA = Fn2522(m, b+1264)
	a = m.M
	aW = jA
	goto D
aM:
	co = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = co
	goto aN
aP:
	if base.B2i32(aR == 0) != 0 {
		aX = 0
		goto E
	}
	hr = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = hs
	jF = Fn2522(m, b+1120)
	a = m.M
	aX = jF
	goto E
L:
	Fn2536(m, 42, 6608)
	a = m.M
	j3 = m.ExcPending
	if j3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	cw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = cw
	cx = 4663626947723526144
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = cx
	hw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	hx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = hx
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = hw
	Fn1172(m, b+2144, b+1072, b+1056, -1892672149)
	a = m.M
	jH = m.ExcPending
	if jH != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = ah
	aS = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = aS
	switch base.I32_wrap_i64(ah) {
	case 0:
	default:
		goto L
	case 6:
		goto F
	}
	lC = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	if base.I32_trunc_sat_f64_u(lC) != 0 {
		goto L
	}
	goto F
M:
	Fn2536(m, 42, 6640)
	a = m.M
	j2 = m.ExcPending
	if j2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	cA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = cA
	cB = 4663635743816548352
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = cB
	hA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	hB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = hB
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = hA
	Fn1172(m, b+2144, b+1008, b+992, 1512546099)
	a = m.M
	jJ = m.ExcPending
	if jJ != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = aj
	aT = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = aT
	switch base.I32_wrap_i64(aj) {
	case 0:
	default:
		goto M
	case 6:
		goto G
	}
	lD = *(*float64)(unsafe.Add(a, uint32(b)+1952))
	if base.I32_trunc_sat_f64_u(lD) != 0 {
		goto M
	}
	goto G
aS:
	if base.F64_lt(h, float64(0)) != 0 {
		goto be
	}
	dk = 2147483647
bf:
	if base.F64_ne(h, h) != 0 {
		goto bg
	}
	dl = dk
bh:
	dm = dl
	goto aT
be:
	dk = -2147483648
	goto bf
bg:
	dl = 0
	goto bh
aU:
	if base.F64_lt(i, float64(0)) != 0 {
		goto bi
	}
	do = 2147483647
bj:
	if base.F64_ne(i, i) != 0 {
		goto bk
	}
	dp = do
bl:
	dq = dp
	goto aV
bi:
	do = -2147483648
	goto bj
bk:
	dp = 0
	goto bl
aZ:
	Fn2536(m, 42, 6672)
	a = m.M
	j1 = m.ExcPending
	if j1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	if base.F64_lt(k, float64(0)) != 0 {
		goto bm
	}
	dr = 2147483647
bn:
	if base.F64_ne(k, k) != 0 {
		goto bo
	}
	ds = dr
bp:
	dt = ds
	goto aX
bm:
	dr = -2147483648
	goto bn
bo:
	ds = 0
	goto bp
I:
	if base.F64_lt(l, float64(0)) != 0 {
		goto bq
	}
	du = 2147483647
br:
	if base.F64_ne(l, l) != 0 {
		goto bs
	}
	dv = du
bt:
	dw = dv
	goto aY
bq:
	du = -2147483648
	goto br
bs:
	dv = 0
	goto bt
a0:
	if base.F64_lt(h, float64(0)) != 0 {
		goto bu
	}
	dx = 2147483647
bv:
	if base.F64_ne(h, h) != 0 {
		goto bw
	}
	dy = dx
bx:
	dz = dy
	goto a1
bu:
	dx = -2147483648
	goto bv
bw:
	dy = 0
	goto bx
a2:
	if base.F64_lt(i, float64(0)) != 0 {
		goto by
	}
	dA = 2147483647
bz:
	if base.F64_ne(i, i) != 0 {
		goto bA
	}
	dB = dA
bB:
	dC = dB
	goto a3
by:
	dA = -2147483648
	goto bz
bA:
	dB = 0
	goto bB
J:
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = aP
	if 1 < uint64(aP+-1) {
		goto bC
	}
	gg = float64(0)
	aY = base.F64_gt(k, gg) | base.F64_lt(k, gg) ^ 1
N:
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = aQ
	if 1 < uint64(aQ+-1) {
		goto bD
	}
	gh = float64(0)
	aZ = base.F64_gt(l, gh) | base.F64_lt(l, gh) ^ 1
O:
	if base.B2i32(dD == 0)&aY&aZ != 1 {
		u = 2
		r = aM
		goto bE
	}
	cE = 4663626947723526144
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = cE
	cF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = cF
	hM = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = hN
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cF
	Fn1123(m, b+2144, b+896, b+880)
	a = m.M
	jO = m.ExcPending
	if jO != 0 {
		goto a
	}
	hO = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	lE = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	u = hO
	r = lE
bE:
	if base.F64_ne(f6, float64(0)) != 0 {
		goto bF
	}
	cG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = cG
	hP = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = hQ
	cH = 4663609355537481728
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cG
	Fn1172(m, b+2064, b+864, b+848, 378559351)
	a = m.M
	jP = m.ExcPending
	if jP != 0 {
		goto a
	}
	hR = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = hS
bF:
	if base.F64_ne(f2, float64(0)) != 0 {
		goto bG
	}
	cI = 4663591763351437312
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = cI
	cJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = cJ
	hT = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = hU
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cJ
	Fn1172(m, b+2144, b+832, b+816, -2091850227)
	a = m.M
	jQ = m.ExcPending
	if jQ != 0 {
		goto a
	}
	cK = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = cK
bG:
	cM = 4663626947723526144
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = cM
	cN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = cN
	hV = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = hW
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cN
	Fn1123(m, b+2144, b+800, b+784)
	a = m.M
	jR = m.ExcPending
	if jR != 0 {
		goto a
	}
	gi = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	if base.F64_eq(r, float64(0)) != 0 {
		goto bH
	}
	if base.F64_eq(gi, float64(0)) != 0 {
		j = u
		g = r
		goto e
	}
	if base.F64_ne(h, float64(0)) != 0 {
		goto bI
	}
	cO = 4663626947723526144
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = cO
	cP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = cP
	hX = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = hY
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cP
	Fn1172(m, b+2144, b+704, b+688, -1892672149)
	a = m.M
	jS = m.ExcPending
	if jS != 0 {
		goto a
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = cQ
bI:
	if base.F64_ne(i, float64(0)) != 0 {
		j = u
		g = r
		goto e
	}
	cS = 4663635743816548352
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = cS
	cT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = cT
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = h0
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cT
	Fn1172(m, b+2144, b+672, b+656, 1512546099)
	a = m.M
	jT = m.ExcPending
	if jT != 0 {
		goto a
	}
	cU = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = cU
	j = u
	g = r
	goto e
a4:
	cD = 2
	if cC == 0 {
		j = cD
		g = aM
		goto e
	}
	hG = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = hH
	jL = Fn2522(m, b+944)
	a = m.M
	if jL == 0 {
		j = cD
		g = aM
		goto e
	}
	goto J
bC:
	if base.B2i32(aP == 0) != 0 {
		aY = 1
		goto N
	}
	hI = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = hJ
	jM = Fn2522(m, b+928)
	a = m.M
	aY = base.B2i32(jM == 0)
	goto N
bD:
	if base.B2i32(aQ == 0) != 0 {
		aZ = 1
		goto O
	}
	hK = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = hL
	jN = Fn2522(m, b+912)
	a = m.M
	aZ = base.B2i32(jN == 0)
	goto O
bH:
	if base.F64_ne(gi, float64(0)) != 0 {
		j = u
		g = r
		goto e
	}
	if base.F64_ne(k, float64(0)) != 0 {
		goto bJ
	}
	cW = 4661551069770285056
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = cW
	cX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = cX
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = h2
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cX
	Fn1172(m, b+2144, b+768, b+752, 344506837)
	a = m.M
	jU = m.ExcPending
	if jU != 0 {
		goto a
	}
	cY = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = cY
bJ:
	if base.F64_ne(l, float64(0)) != 0 {
		j = u
		g = r
		goto e
	}
	c0 = 4663574171165392896
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = c0
	c1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = c1
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = h4
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = c1
	Fn1172(m, b+2144, b+736, b+720, 1217607948)
	a = m.M
	jV = m.ExcPending
	if jV != 0 {
		goto a
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = c2
	j = u
	g = r
	goto e
a5:
	if c4 == 0 {
		n = L
		goto l
	}
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = h6
	jW = Fn2522(m, b+640)
	a = m.M
	if jW == 0 {
		n = L
		goto l
	}
	n = L | 2
	goto l
a6:
	if c5 == 0 {
		o = n
		goto m
	}
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = h8
	jX = Fn2522(m, b+624)
	a = m.M
	if jX == 0 {
		o = n
		goto m
	}
	o = n | 4
	goto m
a7:
	if c6 == 0 {
		v = o
		goto n
	}
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ia
	jY = Fn2522(m, b+608)
	a = m.M
	if jY == 0 {
		v = o
		goto n
	}
	v = o | 8
	goto n
a8:
	if base.B2i32(j == 0) != 0 {
		a0 = 1
		goto K
	}
	ib = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ic
	jZ = Fn2522(m, b+592)
	a = m.M
	a0 = base.B2i32(jZ == 0)
	goto K
a9:
	z = a1
	goto ba
bb:
	dI = dH + z
	dJ = 0
	a3 = dJ
	dK = dJ
	N = z + 2
	a4 = 374761393
bK:
	dL = int32(*(*uint16)(unsafe.Add(a, uint32(ak+N+2))))
	dM = int32(int64(dL&255<<(uint(a3)%32)) | int64(dK))
	dN = a3 + 8
	if dN != 32 {
		al = dN
		a5 = dM
		O = a4
		goto bL
	}
	dO = 0
	al = dO
	a5 = dO
	O = base.I32_rotl(dM*-1028477379+a4, int32(17)) * 668265263
bL:
	dP = int32(uint32(dL) >> 8)
	if dP == 0 {
		a6 = al
		a7 = a5
		goto bM
	}
	dQ = int32(int64(dP<<(uint(al)%32)) | int64(a5))
	dR = al + 8
	if dR == 32 {
		goto bN
	}
	a6 = dR
	a7 = dQ
bM:
	if dI <= N {
		goto bO
	}
	dU = a6
	dV = a7
	dW = O
bP:
	a3 = dU
	dK = dV
	N = N + 2
	a4 = dW
	goto bK
bO:
	if a6 == 0 {
		Y = O
		goto k
	}
	Y = base.I32_rotl(a7*-1028477379+O, int32(17)) * 668265263
	goto k
bN:
	dS = base.I32_rotl(dQ*-1028477379+O, int32(17)) * 668265263
	dT = 0
	if N < dI {
		dU = dT
		dV = dT
		dW = dS
		goto bP
	}
	Y = dS
	goto k
au:
	A = a9
	goto av
aw:
	bg = A + ba
	if ba < 4 {
		ao = A
		bh = 374761393
		goto bQ
	}
	an = A
	eg = 374761393
bR:
	eh = an + 4
	kc = *(*int32)(unsafe.Add(a, uint32(e+4+an)))
	ei = base.I32_rotl(kc*-1028477379+eg, int32(17)) * 668265263
	if an+8 <= bg {
		an = eh
		eg = ei
		goto bR
	}
	ao = eh
	bh = ei
bQ:
	if bg == ao {
		bi = bh
		goto bS
	}
	kd = *(*int32)(unsafe.Add(a, uint32(e+ao)+4))
	ej = -1
	bi = base.I32_rotl(kd&int32(int64(ej<<(uint((bg-ao)<<3)%32))^int64(ej))*-1028477379+bh, int32(17)) * 668265263
bS:
	ek = (int32(uint32(bi)>>15) ^ bi) * -2048144777
	el = (int32(uint32(ek)>>13) ^ ek) * -1028477379
	w = int32(uint32(el)>>16) ^ el
	goto B
ax:
	d1 = A + d0
	d2 = 0
	bb = d2
	d3 = d2
	P = A + 2
	bc = 374761393
bT:
	d4 = int32(*(*uint16)(unsafe.Add(a, uint32(e+P+2))))
	d5 = int32(int64(d4&255<<(uint(bb)%32)) | int64(d3))
	d6 = bb + 8
	if d6 != 32 {
		am = d6
		bd = d5
		Q = bc
		goto bU
	}
	d7 = 0
	am = d7
	bd = d7
	Q = base.I32_rotl(d5*-1028477379+bc, int32(17)) * 668265263
bU:
	d8 = int32(uint32(d4) >> 8)
	if d8 == 0 {
		be = am
		bf = bd
		goto bV
	}
	d9 = int32(int64(d8<<(uint(am)%32)) | int64(bd))
	ea = am + 8
	if ea == 32 {
		goto bW
	}
	be = ea
	bf = d9
bV:
	if d1 <= P {
		goto bX
	}
	ed = be
	ee = bf
	ef = Q
bY:
	bb = ed
	d3 = ee
	P = P + 2
	bc = ef
	goto bT
bX:
	if be == 0 {
		R = Q
		goto s
	}
	R = base.I32_rotl(bf*-1028477379+Q, int32(17)) * 668265263
	goto s
bW:
	eb = base.I32_rotl(d9*-1028477379+Q, int32(17)) * 668265263
	ec = 0
	if P < d1 {
		ed = ec
		ee = ec
		ef = eb
		goto bY
	}
	R = eb
	goto s
P:
	if e7 == 0 {
		goto b
	}
	goto f
Q:
	if base.F64_lt(G, float64(0)) != 0 {
		goto bZ
	}
	e5 = 2147483647
b0:
	if base.F64_ne(G, G) != 0 {
		goto b1
	}
	e6 = e5
b2:
	e7 = e6
	goto P
ay:
	if base.I32_wrap_i64(p) != 5 {
		goto b3
	}
	eS = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	if eS == 0 {
		goto b
	}
	kA = *(*int32)(unsafe.Add(a, _consts[73]))
	kB = *(*int32)(unsafe.Add(a, uint32(e+kA+ap*24)+8))
	av = kB + e + 17
	eT = eS
b4:
	kC = *(*int32)(unsafe.Add(a, uint32(av+-5)))
	if kC != base.I32_trunc_sat_f64_u(s) {
		goto b5
	}
	kD = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if kD&255 == 5 {
		goto f
	}
b5:
	eU = eT + -1
	if eU == 0 {
		goto b
	}
	av = av + 12
	eT = eU
	goto b4
h:
	if D == 0 {
		goto b
	}
	kz = *(*int32)(unsafe.Add(a, uint32(B)+12))
	G = base.F64_add(base.F64_div(base.F64_convert_i32_s(D-kz), float64(20)), float64(1))
	if base.F64_gt(G, float64(-2.147483649e+09)) == 0 {
		goto Q
	}
	if base.F64_lt(G, float64(2.147483648e+09)) == 0 {
		goto Q
	}
	e7 = base.I32_trunc_sat_f64_s(G)
	goto P
az:
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(B)+4)))
	if ev&8 != 0 {
		goto b6
	}
	if bj < 1 {
		goto b
	}
	S = C
b7:
	bk = e + S
	kh = *(*int32)(unsafe.Add(a, uint32(bk)))
	if kh != w {
		goto b8
	}
	ew = *(*int32)(unsafe.Add(a, uint32(bk+4)))
	if ew == base.I32_trunc_sat_f64_u(s) {
		D = S
		goto h
	}
	c7 = int64(*(*uint8)(unsafe.Add(a, uint32(bk+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = base.F64_convert_i32_s(ew)
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = c7
	is = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = is
	it = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = it
	ki = Fn2629(m, b+464, b+448)
	a = m.M
	if ki != 0 {
		D = S
		goto h
	}
b8:
	ex = S + 20
	if ex < ep {
		S = ex
		goto b7
	}
	goto b
aA:
	es = eq
	goto aB
b6:
	if ev&32 == 0 {
		goto b9
	}
	iu = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = iv
	ey = b + 2144
	kj = 0
	ez = *(*int32)(unsafe.Add(a, _consts[3]))
	lI = *(*float64)(unsafe.Add(a, uint32(b+512)))
	ar = ez + base.I32_trunc_sat_f64_u(lI)
	kk = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	bl = ez + kk
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+19)))
	as = bm & 31
	eA = *(*int32)(unsafe.Add(a, uint32(ar)))
	eB = int32(1) << (uint(bm) % 32)
	if eB < 16 {
		at = kj
		goto R
	}
	if 15 < uint32(as) {
		goto ca
	}
	ae = base.F64_convert_i32_u(int32(5) << (uint(as) % 32))
cb:
	if base.F64_gt(ae, float64(-2.147483649e+09)) == 0 {
		goto S
	}
	if base.F64_lt(ae, float64(2.147483648e+09)) == 0 {
		goto S
	}
	at = base.I32_trunc_sat_f64_s(ae)
R:
	bn = int32(int64(bl) + int64(int32(20)<<(uint(bm)%32)))
	if at == 0 {
		goto cc
	}
	base.MemoryFill(m, bn, int32(0), at)
cc:
	if eA < 1 {
		goto cd
	}
	au = 0
ce:
	km = *(*int32)(unsafe.Add(a, uint32(bl+au*20)))
	eC = km
cf:
	T = eC & int32(int64(int32(2)<<(uint(as)%32))+int64(int32(-1)))
	if eB < 32769 {
		goto cg
	}
	eD = 2
	eE = bn + int32(uint32(T)>>(uint(eD)%32))*20 + T<<(uint(eD)%32)&12
	kn = *(*int32)(unsafe.Add(a, uint32(eE)))
	if kn != 0 {
		goto T
	}
	eF = au + 1
	*(*int32)(unsafe.Add(a, uint32(eE))) = eF
	bo = eF
ch:
	if bo != eA {
		au = bo
		goto ce
	}
cd:
	c8 = 0
	*(*int64)(unsafe.Add(a, uint32(ey))) = c8
	*(*int64)(unsafe.Add(a, uint32(ey)+8)) = c8
	kp = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+4)))
	kq = kp & 223
	*(*uint8)(unsafe.Add(a, uint32(ar)+4)) = uint8(kq)
b9:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(e+C)+19)))
	eI = int32(int64(int32(20)<<(uint(bp)%32)) + int64(C))
	eJ = int32(1) << (uint(bp) % 32)
	eK = int32(int64(int32(2)<<(uint(bp)%32)) + int64(int32(-1)))
	U = w & eK
	kr = *(*int32)(unsafe.Add(a, _consts[3]))
	eL = kr + eI
	if eJ < 32769 {
		goto ci
	}
	eM = 2
	ks = *(*int32)(unsafe.Add(a, uint32(eL+int32(uint32(U)>>(uint(eM)%32))*20+U<<(uint(eM)%32)&12)))
	bq = ks
cj:
	if bq == 0 {
		goto b
	}
	eN = bq
	eO = U
ck:
	br = C + -20 + eN*20
	bs = e + br
	ku = *(*int32)(unsafe.Add(a, uint32(bs)))
	if ku != w {
		goto cl
	}
	eP = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	if eP == base.I32_trunc_sat_f64_u(s) {
		D = br
		goto h
	}
	c9 = int64(*(*uint8)(unsafe.Add(a, uint32(bs)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = base.F64_convert_i32_s(eP)
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = c9
	iw = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ix
	kv = Fn2629(m, b+496, b+480)
	a = m.M
	if kv != 0 {
		D = br
		goto h
	}
cl:
	V = (eO + 1) & eK
	kw = *(*int32)(unsafe.Add(a, _consts[3]))
	eQ = kw + eI
	if eJ < 32769 {
		goto cm
	}
	eR = 2
	kx = *(*int32)(unsafe.Add(a, uint32(eQ+int32(uint32(V)>>(uint(eR)%32))*20+V<<(uint(eR)%32)&12)))
	bt = kx
cn:
	if bt != 0 {
		eN = bt
		eO = V
		goto ck
	}
	goto b
S:
	kl = Fn2525(m, ae)
	a = m.M
	at = kl
	goto R
ca:
	ae = base.F64_convert_i32_s(int32(10) << (uint(as) % 32))
	goto cb
co:
	eH = au + 1
	*(*uint16)(unsafe.Add(a, uint32(eG))) = uint16(eH)
	bo = eH
	goto ch
T:
	eC = T + 1
	goto cf
cg:
	eG = bn + T>>3*20 + T<<1&14
	ko = int32(*(*uint16)(unsafe.Add(a, uint32(eG))))
	if ko == 0 {
		goto co
	}
	goto T
ci:
	kt = int32(*(*uint16)(unsafe.Add(a, uint32(eL+U>>3*20+U<<1&14))))
	bq = kt
	goto cj
cm:
	ky = int32(*(*uint16)(unsafe.Add(a, uint32(eQ+V>>3*20+V<<1&14))))
	bt = ky
	goto cn
b3:
	if ap == 1 {
		goto b
	}
	eV = *(*int32)(unsafe.Add(a, _consts[73]))
	eW = ap * 24
	eX = eV + eW
	eY = e + eX
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(eY)+6)))
	if 11 < uint32(aw) {
		goto cp
	}
	if aw == 0 {
		goto b
	}
	kE = *(*int32)(unsafe.Add(a, uint32(eY)+8))
	bu = e + kE + 8
	bv = 0
cq:
	kF = *(*int32)(unsafe.Add(a, uint32(bu)))
	if kF == w {
		goto cr
	}
	eZ = bv + 1
	if aw != eZ {
		bu = bu + 12
		bv = eZ
		goto cq
	}
	goto b
U:
	kH = *(*int32)(unsafe.Add(a, uint32(e+e2+eW)+8))
	e3 = e + kH + e1*12
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	if e4 == base.I32_trunc_sat_f64_u(s) {
		goto f
	}
	da = int64(*(*uint8)(unsafe.Add(a, uint32(e3+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = base.F64_convert_i32_s(e4)
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = da
	iy = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = iz
	kI = Fn2629(m, b+544, b+528)
	a = m.M
	if kI == 0 {
		goto b
	}
	goto f
cr:
	e1 = bv + 1
	e2 = eV
	goto U
cp:
	e0 = Fn1618(m, eX, aw, w)
	a = m.M
	if e0 == 0 {
		goto b
	}
	kG = *(*int32)(unsafe.Add(a, _consts[73]))
	e1 = e0
	e2 = kG
	goto U
bZ:
	e5 = -2147483648
	goto b0
b1:
	e6 = 0
	goto b2
ao:
	iI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = iN
	Fn1549(m, b+2144, b+192, b+176, b+160, v)
	a = m.M
	kK = m.ExcPending
	if kK != 0 {
		goto a
	}
	goto ap
ar:
	e8 = bx
	goto as
r:
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = base.F64_convert_i32_u(aJ)
	bX = base.F64_convert_i32_s(d)
	if -1 < d {
		aK = d
		goto cs
	}
	if base.F64_gt(bX, float64(0)) != 0 {
		goto ct
	}
	fZ = 0
cu:
	aK = fZ
cs:
	if 2147483646 < uint32(aK) {
		goto V
	}
	if base.F64_ne(bX, base.F64_convert_i32_u(aK)) != 0 {
		goto V
	}
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = i8
	Fn2613(m, aJ, aK, b+208)
	a = m.M
	goto d
j:
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = i2
	lr = *(*int32)(unsafe.Add(a, _consts[73]))
	lN = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	fW = f + base.I32_trunc_sat_f64_u(lN)
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(fW)+6)))
	if bU != 0 {
		goto cv
	}
	fX = fW + 12
cw:
	ls = *(*int32)(unsafe.Add(a, uint32(fX)))
	if bU != 0 {
		goto cx
	}
	fY = 20
cy:
	lt = int32(*(*uint8)(unsafe.Add(a, uint32(f+ls+(ad+-1)*fY+16))))
	if lt&2 == 0 {
		goto ad
	}
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = i6
	Fn1168(m, b+2144, b+304, b+288)
	a = m.M
	lu = m.ExcPending
	if lu != 0 {
		goto a
	}
	lO = *(*float64)(unsafe.Add(a, uint32(l1)))
	aJ = base.I32_trunc_sat_f64_u(lO)
	goto r
W:
	if base.F64_lt(H, float64(0)) != 0 {
		goto cz
	}
	fU = 2147483647
cA:
	if base.F64_ne(H, H) != 0 {
		goto cB
	}
	bR = fU
cC:
	if bR != 0 {
		ad = bR
		goto j
	}
	goto c
ae:
	if base.I32_wrap_i64(q) != 5 {
		goto cD
	}
	fJ = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	if fJ == 0 {
		goto c
	}
	lc = 0
	ld = *(*int32)(unsafe.Add(a, _consts[73]))
	le = *(*int32)(unsafe.Add(a, uint32(f+ld+aA*24)+8))
	aG = le + f + 17
	bO = lc
cE:
	lf = *(*int32)(unsafe.Add(a, uint32(aG+-5)))
	if lf != base.I32_trunc_sat_f64_u(t) {
		goto cF
	}
	lg = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if lg&255 == 5 {
		goto cG
	}
cF:
	fK = bO + 1
	if fJ != fK {
		aG = aG + 12
		bO = fK
		goto cE
	}
	goto c
g:
	if F == 0 {
		goto c
	}
	lb = *(*int32)(unsafe.Add(a, uint32(E)+12))
	H = base.F64_add(base.F64_div(base.F64_convert_i32_s(F-lb), float64(20)), float64(1))
	if base.F64_gt(H, float64(-2.147483649e+09)) == 0 {
		goto W
	}
	if base.F64_lt(H, float64(2.147483648e+09)) == 0 {
		goto W
	}
	fI = base.I32_trunc_sat_f64_s(H)
	if fI != 0 {
		ad = fI
		goto j
	}
	goto c
af:
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(E)+4)))
	if fq&8 != 0 {
		goto cH
	}
	if bE < 1 {
		goto c
	}
	aa = Z
cI:
	bF = f + aa
	kX = *(*int32)(unsafe.Add(a, uint32(bF)))
	if kX != x {
		goto cJ
	}
	fr = *(*int32)(unsafe.Add(a, uint32(bF+4)))
	if fr == base.I32_trunc_sat_f64_u(t) {
		F = aa
		goto g
	}
	db = int64(*(*uint8)(unsafe.Add(a, uint32(bF+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = base.F64_convert_i32_s(fr)
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = db
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = iR
	kY = Fn2629(m, b+336, b+320)
	a = m.M
	if kY != 0 {
		F = aa
		goto g
	}
cJ:
	fs = aa + 20
	if fs < fk {
		aa = fs
		goto cI
	}
	goto c
ag:
	fn = fl
	goto ah
cH:
	if fq&32 == 0 {
		goto cK
	}
	iS = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = iT
	ft = b + 2144
	kZ = 0
	fu = *(*int32)(unsafe.Add(a, _consts[3]))
	lK = *(*float64)(unsafe.Add(a, uint32(b+384)))
	aC = fu + base.I32_trunc_sat_f64_u(lK)
	k0 = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	bG = fu + k0
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(bG)+19)))
	aD = bH & 31
	fv = *(*int32)(unsafe.Add(a, uint32(aC)))
	fw = int32(1) << (uint(bH) % 32)
	if fw < 16 {
		aE = kZ
		goto X
	}
	if 15 < uint32(aD) {
		goto cL
	}
	af = base.F64_convert_i32_u(int32(5) << (uint(aD) % 32))
cM:
	if base.F64_gt(af, float64(-2.147483649e+09)) == 0 {
		goto Y
	}
	if base.F64_lt(af, float64(2.147483648e+09)) == 0 {
		goto Y
	}
	aE = base.I32_trunc_sat_f64_s(af)
X:
	bI = int32(int64(bG) + int64(int32(20)<<(uint(bH)%32)))
	if aE == 0 {
		goto cN
	}
	base.MemoryFill(m, bI, int32(0), aE)
cN:
	if fv < 1 {
		goto cO
	}
	aF = 0
cP:
	k2 = *(*int32)(unsafe.Add(a, uint32(bG+aF*20)))
	fx = k2
cQ:
	ab = fx & int32(int64(int32(2)<<(uint(aD)%32))+int64(int32(-1)))
	if fw < 32769 {
		goto cR
	}
	fy = 2
	fz = bI + int32(uint32(ab)>>(uint(fy)%32))*20 + ab<<(uint(fy)%32)&12
	k3 = *(*int32)(unsafe.Add(a, uint32(fz)))
	if k3 != 0 {
		goto Z
	}
	fA = aF + 1
	*(*int32)(unsafe.Add(a, uint32(fz))) = fA
	bJ = fA
cS:
	if bJ != fv {
		aF = bJ
		goto cP
	}
cO:
	dc = 0
	*(*int64)(unsafe.Add(a, uint32(ft))) = dc
	*(*int64)(unsafe.Add(a, uint32(ft)+8)) = dc
	k5 = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+4)))
	k6 = k5 & 223
	*(*uint8)(unsafe.Add(a, uint32(aC)+4)) = uint8(k6)
cK:
	fD = f + Z
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(fD)+19)))
	fE = int32(int64(fD) + int64(int32(20)<<(uint(bK)%32)))
	fF = x
cT:
	ac = fF & int32(int64(int32(2)<<(uint(bK)%32))+int64(int32(-1)))
	if int32(1)<<(uint(bK)%32) < 32769 {
		goto cU
	}
	fG = 2
	k7 = *(*int32)(unsafe.Add(a, uint32(fE+int32(uint32(ac)>>(uint(fG)%32))*20+ac<<(uint(fG)%32)&12)))
	bL = k7
cV:
	if bL == 0 {
		goto c
	}
	bM = Z + -20 + bL*20
	bN = f + bM
	k9 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if k9 != x {
		goto cW
	}
	fH = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	if fH == base.I32_trunc_sat_f64_u(t) {
		F = bM
		goto g
	}
	dd = int64(*(*uint8)(unsafe.Add(a, uint32(bN)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = base.F64_convert_i32_s(fH)
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = dd
	iU = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = iV
	la = Fn2629(m, b+368, b+352)
	a = m.M
	if la != 0 {
		F = bM
		goto g
	}
cW:
	fF = ac + 1
	goto cT
Y:
	k1 = Fn2525(m, af)
	a = m.M
	aE = k1
	goto X
cL:
	af = base.F64_convert_i32_s(int32(10) << (uint(aD) % 32))
	goto cM
cX:
	fC = aF + 1
	*(*uint16)(unsafe.Add(a, uint32(fB))) = uint16(fC)
	bJ = fC
	goto cS
Z:
	fx = ab + 1
	goto cQ
cR:
	fB = bI + ab>>3*20 + ab<<1&14
	k4 = int32(*(*uint16)(unsafe.Add(a, uint32(fB))))
	if k4 == 0 {
		goto cX
	}
	goto Z
cU:
	k8 = int32(*(*uint16)(unsafe.Add(a, uint32(fE+ac>>3*20+ac<<1&14))))
	bL = k8
	goto cV
cG:
	ad = bO + 1
	goto j
cD:
	if aA == 1 {
		goto c
	}
	fL = *(*int32)(unsafe.Add(a, _consts[73]))
	fM = aA * 24
	fN = fL + fM
	fO = f + fN
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(fO)+6)))
	if 11 < uint32(aH) {
		goto cY
	}
	if aH == 0 {
		goto c
	}
	lh = *(*int32)(unsafe.Add(a, uint32(fO)+8))
	bP = f + lh + 8
	bQ = 0
cZ:
	li = *(*int32)(unsafe.Add(a, uint32(bP)))
	if li == x {
		goto c0
	}
	fP = bQ + 1
	if aH != fP {
		bP = bP + 12
		bQ = fP
		goto cZ
	}
	goto c
aa:
	lk = *(*int32)(unsafe.Add(a, uint32(f+fR+fM)+8))
	fS = f + lk + aI*12
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	if fT == base.I32_trunc_sat_f64_u(t) {
		ad = aI
		goto j
	}
	de = int64(*(*uint8)(unsafe.Add(a, uint32(fS+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = base.F64_convert_i32_s(fT)
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = de
	iW = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = iX
	ll = Fn2629(m, b+416, b+400)
	a = m.M
	if ll != 0 {
		ad = aI
		goto j
	}
	goto c
c0:
	aI = bQ + 1
	fR = fL
	goto aa
cY:
	fQ = Fn1618(m, fN, aH, x)
	a = m.M
	if fQ == 0 {
		goto c
	}
	lj = *(*int32)(unsafe.Add(a, _consts[73]))
	aI = fQ
	fR = lj
	goto aa
cz:
	fU = -2147483648
	goto cA
cB:
	bR = 0
	goto cC
cv:
	fX = f + lr + bU*24 + 8
	goto cw
cx:
	fY = 12
	goto cy
ct:
	fZ = -1
	goto cu
V:
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = bX
	df = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = df
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ja
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = df
	jb = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = jd
	Fn1159(m, b+2048, b+256, b+240, b+224)
	a = m.M
	lv = m.ExcPending
	if lv != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn1193(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var D, bb, cy, cz, g6, g7, g8, T, g9, ha, hb, hc, cA, cB, hd, he int64
	var hf, hg, hh, hi, hj, hk, bc, hl, bd, cC, cD, hm, hn, ho, U, hp int64
	var hq, hr, hs, cE, ht, hu, hv, cF, hw, hx, hy, hz, hA, hB, hC, hD int64
	var hE, hF, hG, hH, hI, hJ, hK, hL, hM, cG, cH, hN, hO, hP, hQ, hR int64
	var hS, cI, hT, hU, be, bf, cJ, cK, hV, hW, hX, V, hY, hZ, h0, h1 int64
	var h2, h3, bg, h4, cL, cM, cN, h5, h6, cO, h7, h8, cP, cQ, h9, ia int64
	var au, bh, t, cR, ib, ic, cS, cT, cU, cV, id, ie, ig, ih, ii, h int64
	var ij, ik, cW, il, im, in, io, cX, cY, ip, iq, cZ, ir, is, it, c0 int64
	var c1, iu, iv, iw, ix, iy, iz, iA, iB, iC, iD, iE, iF, iG, c2, iH int64
	var iI, c3, bi, iJ, iK, c4, iL, iM, iN, iO, iP, iQ, iR, c5, c6, c7 int64
	var c8, c9, bj, iS, iT, iU, iV, j, da, iW, iX, iY, iZ, db, dc, i0 int64
	var i1, dd, i2, i3, de, i4, i5, i6, i7, i8, df, i9, ja, jb, dg, jc int64
	var jd, je, jf, jg, jh, ji, bk, jj, jk, jl, jm, jn, dh, di, jo, jp int64
	var av, jq, jr, js, jt, ju, jv, jw, jx, jy, jz, dj, jA, jB, jC, jD int64
	var jE, jF, jG, jH, jI, bl, W, jJ, jK, jL, jM, jN, jO, jP, jQ, jR int64
	var jS, jT, jU, jV, dk, dl, u, dm, jW, jX, jY, jZ, dn, do, j0, j1 int64
	var dp, j2, j3, dq, j4, j5, j6, j7, j8, dr, j9, ka, bm, kb, kc, kd int64
	var ke, kf, kg, kh, ki, kj, kk, kl, km, bn, kn, bo, ko, kp, kq, kr int64
	var ds, ks, kt, ku, kv, kw, kx, ky, kz, kA, kB, dt, kC, kD, du, kE int64
	var kF, kG, kH, kI, kJ, kK, kL, kM, kN, kO, kP, bp, kQ, kR, kS, kT int64
	var kU, b, v, kV, dv, kW, kX, kY, dw, kZ, k0, dx, k1, dy, aw, k2 int32
	var k3, k4, dz, k5, k6, k7, dA, dB, dC, k8, ax, k9, dD, la, bq, dE int32
	var dF, br, lb, lc, ld, le, lf, bs, dG, lg, dH, dI, dJ, dK, lh, X int32
	var E, bt, bu, dL, F, ay, dM, dN, dO, dP, bv, Y, dQ, bw, dR, dS int32
	var dT, dU, az, bx, Z, dV, dW, dX, by, bz, dY, dZ, d0, d1, d2, bA int32
	var aA, d3, d4, li, d5, aB, bB, lj, d6, C, d7, d8, aa, aC, lk, ll int32
	var i, r, w, p, lm, n, G, aD, ln, bC, ab, d9, ea, eb, ec, aE int32
	var ed, lo, lp, ee, ef, ac, bD, lq, eg, lr, eh, ei, ls, ej, aF, lt int32
	var bE, bF, aG, ek, el, lu, aH, bG, aI, lv, em, ad, en, eo, lw, ep int32
	var eq, lx, er, bH, ly, lz, es, bI, et, eu, ae, ev, lA, lB, bJ, bK int32
	var bL, lC, ew, lD, H, lE, ex, ey, ez, lF, lG, aJ, eA, lH, lI, eB int32
	var eC, eD, eE, eF, eG, aK, lJ, bM, bN, lK, eH, eI, lL, eJ, eK, lM int32
	var eL, eM, eN, lN, o, lO, x, aL, lP, lQ, bO, lR, lS, lT, lU, bP int32
	var lV, lW, lX, lY, eO, k, eP, eQ, eR, eS, eT, lZ, eU, eV, l4, eW int32
	var af, I, l5, y, eX, eY, l6, aM, aN, l7, eZ, l8, bQ, e0, e1, l9 int32
	var ma, e2, mb, e3, e4, mc, md, me, e5, e6, mf, bR, mg, mh, mi, bS int32
	var mj, mk, e7, ml, mm, c, z, s, g, J, aO, mn, bT, ag, e8, e9 int32
	var fa, fb, aP, fc, mo, mp, fd, fe, ah, bU, mq, ff, mr, fg, fh, ms int32
	var fi, aQ, mt, bV, bW, aR, fj, fk, mu, aS, bX, aT, mv, fl, ai, fm int32
	var fn, mw, fo, fp, mx, fq, bY, my, mz, fr, bZ, fs, ft, aj, fu, mA int32
	var mB, b0, b1, b2, mC, fv, mD, K, mE, fw, mF, mG, mH, aU, b3, mI int32
	var mJ, fx, fy, fz, fA, fB, aV, mK, b4, b5, mL, fC, fD, mM, aW, fE int32
	var mN, fF, fG, mO, fH, fI, b6, fJ, mP, mQ, mR, mS, fK, mT, fL, mU int32
	var mV, mW, mX, fM, mY, mZ, fN, fO, m0, aX, m1, fP, b7, fQ, m2, ak int32
	var fR, fS, fT, m3, m4, fU, fV, m5, fW, m6, m7, L, fX, fY, e, b8 int32
	var N, aY, m8, b9, al, fZ, aZ, f0, m9, na, f1, f2, am, ca, nb, f3 int32
	var nc, f4, f5, nd, f6, a0, ne, cb, cc, a1, f7, f8, nf, a2, cd, a3 int32
	var ng, f9, an, ga, gb, nh, gc, gd, ni, ge, ce, nj, nk, gf, cf, gg int32
	var gh, ao, gi, nl, nm, cg, ch, ci, nn, gj, no, O, np, gk, nq, nr int32
	var ns, a4, cj, nt, nu, gl, gm, gn, gp, gq, a5, nv, ck, cl, nw, gr int32
	var gs, nx, a6, gt, ny, gu, gv, nz, gw, gx, cm, gy, nA, nB, nC, gz int32
	var nD, gA, nE, nF, gB, gC, cn, ap, nG, gD, co, gE, nH, gF, gG, gH int32
	var nI, nJ, gI, gJ, nK, gK, nL, nM, nN, nO, nP, nQ, nR, nS, aq, cp int32
	var q, gL, gM, nT, gN, gO, gP, nU, nV, gQ, nW, gR, gS, nX, nY, nZ int32
	var gT, gU, n0, cq, n1, n2, n3, cr, n4, n5, gV, n6, n7 int32
	var cs, n8, a7, ct, n9, a8, P, oa, ob, l, cu, cv, oc, a9, gW, od float64
	var oe, cw, gX, A, of, f, og, ar, Q, oh, oi, oj, ok, ol, om, on float64
	var oo, B, op, gY, d, oq, as, R, or, os, ot, gZ, ou, ov, ow, g0 float64
	var ox, g1, cx, oy, at, S, oz, g2, oA, oB, g3, g4, oC, ba, oD, g5 float64
	_ = lO
	D = 0
	kU = m.G0
	b = kU - 1712
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = D
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if v != 33 {
		goto ax
	}
	cs = *(*float64)(unsafe.Add(a, uint32(l2)))
	bb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(bb) != 7 {
		a7 = cs
		T = bb
		goto z
	}
	if base.I32_trunc_sat_f64_u(cs) == 0 {
		a7 = cs
		T = bb
		goto z
	}
	cy = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = cy
	cz = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = cz
	g6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g7
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cy
	Fn1160(m, b+1680, b+96, b+80)
	a = m.M
	kV = m.ExcPending
	if kV != 0 {
		goto a
	}
	n8 = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	a7 = n8
	T = g8
z:
	dv = base.I32_wrap_i64(T)
	if dv != 5 {
		goto ay
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = T
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = a7
A:
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = cB
	hd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = he
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cA
	hf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = hi
	Fn1165(m, b+1696, b+48, b+32, b+16, b)
	a = m.M
	kX = m.ExcPending
	if kX != 0 {
		goto a
	}
	hj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hk
b:
	m.G0 = b + 1712
	return
ax:
	bc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = bc
	hl = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = hl
	if base.I32_wrap_i64(bc) == 7 {
		be = bc
		goto B
	}
	if 11 < uint32(v+-80) {
		goto az
	}
	ct = *(*float64)(unsafe.Add(a, uint32(l2)))
	bd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(bd) != 7 {
		a8 = ct
		U = bd
		goto C
	}
	if base.I32_trunc_sat_f64_u(ct) == 0 {
		a8 = ct
		U = bd
		goto C
	}
	cC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = cC
	cD = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = cD
	hm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = hn
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = cC
	Fn1160(m, b+1680, b+1488, b+1472)
	a = m.M
	kY = m.ExcPending
	if kY != 0 {
		goto a
	}
	n9 = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	ho = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	a8 = n9
	U = ho
C:
	dw = base.I32_wrap_i64(U)
	if dw != 5 {
		goto aA
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = U
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = a8
D:
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = cE
	ht = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(l2))) = ht
	if cE&4294967167 != 67 {
		goto e
	}
	hu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = hv
	Fn1638(m, b+1696, b+1440)
	a = m.M
	k0 = m.ExcPending
	if k0 != 0 {
		goto a
	}
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	if base.I32_wrap_i64(cF) != 1 {
		goto e
	}
	P = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = cF
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = P
	dx = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if dx == 72 {
		goto aB
	}
	if dx != 0 {
		goto aC
	}
	Fn2536(m, 42, 42128)
	a = m.M
	k1 = m.ExcPending
	if k1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
ay:
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = T
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = a7
	if dv&-129 == 67 {
		g9 = *(*int64)(unsafe.Add(a, uint32(b)+1704))
		*(*int64)(unsafe.Add(a, uint32(b)+1688)) = g9
		ha = *(*int64)(unsafe.Add(a, uint32(b)+1696))
		*(*int64)(unsafe.Add(a, uint32(b)+1680)) = ha
		goto A
	}
	hb = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hc
	Fn1015(m, b+1680, b+64)
	a = m.M
	kW = m.ExcPending
	if kW != 0 {
		goto a
	}
	goto A
B:
	cu = *(*float64)(unsafe.Add(a, uint32(b)+1616))
	ax = base.I32_trunc_sat_f64_u(cu)
	if ax == 0 {
		goto aD
	}
	cv = *(*float64)(unsafe.Add(a, uint32(l2)))
	bf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(bf) != 7 {
		a9 = cv
		V = bf
		goto E
	}
	if base.I32_trunc_sat_f64_u(cv) == 0 {
		a9 = cv
		V = bf
		goto E
	}
	cJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = cJ
	cK = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = cK
	hV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = hW
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = cJ
	Fn1160(m, b+1680, b+1296, b+1280)
	a = m.M
	k9 = m.ExcPending
	if k9 != 0 {
		goto a
	}
	oc = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	hX = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	a9 = oc
	V = hX
E:
	dD = base.I32_wrap_i64(V)
	if dD != 5 {
		goto aE
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = V
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = a9
F:
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(l2))) = h3
	if v != 36 {
		goto aF
	}
	bg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	gW = *(*float64)(unsafe.Add(a, uint32(l2)))
	bq = *(*int32)(unsafe.Add(a, _consts[3]))
	od = *(*float64)(unsafe.Add(a, uint32(l1)))
	dE = base.I32_trunc_sat_f64_u(od)
	dF = *(*int32)(unsafe.Add(a, uint32(bq+dE)))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = bg
	h4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = h4
	br = Fn1116(m, b+1248)
	a = m.M
	lb = m.ExcPending
	if lb != 0 {
		goto a
	}
	if br == -1 {
		goto aG
	}
	if br < dF {
		goto aH
	}
	cL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = cL
r:
	lf = *(*int32)(unsafe.Add(a, uint32(b)+1592))
	if lf != 0 {
		goto aI
	}
	oe = *(*float64)(unsafe.Add(a, uint32(b)+1584))
	if base.I32_trunc_sat_f64_u(oe) == 0 {
		goto aJ
	}
aI:
	h9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ia
	goto b
e:
	hR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = hS
	Fn1162(m, b+1616, b+1424)
	a = m.M
	k8 = m.ExcPending
	if k8 != 0 {
		goto a
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	if base.I32_wrap_i64(cI) == 7 {
		be = cI
		goto B
	}
	hT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hU
	goto b
az:
	if v != 9 {
		goto e
	}
	k4 = *(*int32)(unsafe.Add(a, _consts[3]))
	ob = *(*float64)(unsafe.Add(a, uint32(l1)))
	dz = k4 + base.I32_trunc_sat_f64_u(ob)
	k5 = int32(*(*uint8)(unsafe.Add(a, uint32(dz)+20)))
	if k5 != 0 {
		goto e
	}
	hM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if hM&4294967167 != 67 {
		goto e
	}
	cG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = cG
	cH = 4643774165772402688
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = cH
	hN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = hO
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = cG
	k6 = Fn2629(m, b+1520, b+1504)
	a = m.M
	if k6 == 0 {
		goto e
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k7 != 1 {
		goto e
	}
	l = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_ne(l, base.F64_trunc(l)) != 0 {
		goto e
	}
	if base.F64_gt(l, float64(2.147483647e+09)) != 0 {
		goto e
	}
	if base.F64_lt(l, float64(-2.147483648e+09)) != 0 {
		goto e
	}
	if base.F64_ne(l, float64(0)) != 0 {
		goto aK
	}
	if base.F64_lt(base.F64_div(float64(1), l), float64(0)) != 0 {
		goto e
	}
aK:
	if base.F64_gt(l, float64(-2.147483649e+09)) == 0 {
		goto G
	}
	if base.F64_lt(l, float64(2.147483648e+09)) == 0 {
		goto G
	}
	dC = base.I32_trunc_sat_f64_s(l)
aL:
	*(*int32)(unsafe.Add(a, uint32(dz)+8)) = dC
	hP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hQ
	goto b
aA:
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = U
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = a8
	if dw&-129 == 67 {
		hp = *(*int64)(unsafe.Add(a, uint32(b)+1704))
		*(*int64)(unsafe.Add(a, uint32(b)+1688)) = hp
		hq = *(*int64)(unsafe.Add(a, uint32(b)+1696))
		*(*int64)(unsafe.Add(a, uint32(b)+1680)) = hq
		goto D
	}
	hr = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = hs
	Fn1015(m, b+1680, b+1456)
	a = m.M
	kZ = m.ExcPending
	if kZ != 0 {
		goto a
	}
	goto D
s:
	hK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hL
	goto b
aC:
	hE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = hJ
	Fn1159(m, b+1696, b+1344, b+1328, b+1312)
	a = m.M
	k3 = m.ExcPending
	if k3 != 0 {
		goto a
	}
	goto s
aB:
	oa = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_gt(P, float64(-1)) == 0 {
		goto H
	}
	if base.F64_lt(P, float64(4.294967296e+09)) == 0 {
		goto H
	}
	aw = base.I32_trunc_sat_f64_u(P)
aM:
	if 2147483646 < uint32(aw) {
		goto I
	}
	if base.F64_ne(P, base.F64_convert_i32_u(aw)) != 0 {
		goto I
	}
	hw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = hx
	Fn2613(m, base.I32_trunc_sat_f64_u(oa), aw, b+1360)
	a = m.M
	goto s
H:
	if base.F64_gt(P, float64(0)) != 0 {
		goto aN
	}
	dy = 0
aO:
	aw = dy
	goto aM
aN:
	dy = -1
	goto aO
I:
	hy = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = hD
	Fn1159(m, b+1696, b+1408, b+1392, b+1376)
	a = m.M
	k2 = m.ExcPending
	if k2 != 0 {
		goto a
	}
	goto s
G:
	if base.F64_lt(l, float64(0)) != 0 {
		goto aP
	}
	dA = 2147483647
aQ:
	if base.F64_ne(l, l) != 0 {
		goto aR
	}
	dB = dA
aS:
	dC = dB
	goto aL
aP:
	dA = -2147483648
	goto aQ
aR:
	dB = 0
	goto aS
h:
	g = *(*int32)(unsafe.Add(a, _consts[3]))
	J = g + ax
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(J)+6)))
	if aO != 0 {
		goto aT
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = be
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = cu
	mn = *(*int32)(unsafe.Add(a, uint32(J)))
	bT = mn * 20
	ag = *(*int32)(unsafe.Add(a, uint32(J)+12))
	e8 = bT + ag
	if s == 0 {
		goto aU
	}
	if bT < 1 {
		goto d
	}
	e9 = base.I32_trunc_sat_f64_u(d)
	fa = 2147483647
	if uint32(e9) < uint32(fa) {
		goto aV
	}
	fb = fa
aW:
	aP = ag
aX:
	fc = g + aP
	mo = *(*int32)(unsafe.Add(a, uint32(fc+4)))
	if mo != fb {
		goto aY
	}
	mp = int32(*(*uint8)(unsafe.Add(a, uint32(fc+18))))
	if mp&255 == 5 {
		K = aP
		goto k
	}
aY:
	fd = aP + 20
	if fd < e8 {
		aP = fd
		goto aX
	}
d:
	if v != 7 {
		goto aZ
	}
	de = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = de
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = i4
	fJ = base.I32_wrap_i64(de)
	if fJ == 7 {
		goto J
	}
	if fJ != 33 {
		goto a0
	}
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = i6
	Fn1164(m, b+1680, b+624)
	a = m.M
	mP = m.ExcPending
	if mP != 0 {
		goto a
	}
K:
	ja = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = jb
a1:
	jl = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = jl
	jm = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = jm
	if c == 212292208 {
		goto a2
	}
	jn = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	bl = jn
a3:
	if bl == 0 {
		goto j
	}
	W = bl
L:
	g0 = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	if W != 7 {
		goto a4
	}
	if base.I32_trunc_sat_f64_u(g0) == 0 {
		goto j
	}
a4:
	fW = base.I32_wrap_i64(W)
	if fW == 7 {
		dk = W
		g1 = g0
		goto M
	}
	if fW != 33 {
		goto a5
	}
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = jK
	jL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = jN
	jO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = jP
	jQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = jQ
	Fn1165(m, b+1696, b+528, b+512, b+496, b+480)
	a = m.M
	m6 = m.ExcPending
	if m6 != 0 {
		goto a
	}
	jR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jR
	jS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = jS
	goto b
l:
	ij = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ik
	p = Fn1116(m, b+1088)
	a = m.M
	lm = m.ExcPending
	if lm != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[3]))
	G = n + ax
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(G)+6)))
	if aD != 0 {
		goto a6
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = be
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = cu
	ln = *(*int32)(unsafe.Add(a, uint32(G)))
	bC = ln * 20
	ab = *(*int32)(unsafe.Add(a, uint32(G)+12))
	d9 = bC + ab
	if w == 0 {
		goto a7
	}
	if bC < 1 {
		goto p
	}
	ea = base.I32_trunc_sat_f64_u(f)
	eb = 2147483647
	if uint32(ea) < uint32(eb) {
		goto a8
	}
	ec = eb
a9:
	aE = ab
ba:
	ed = n + aE
	lo = *(*int32)(unsafe.Add(a, uint32(ed+4)))
	if lo != ec {
		goto bb
	}
	lp = int32(*(*uint8)(unsafe.Add(a, uint32(ed+18))))
	if lp&255 == 5 {
		H = aE
		goto m
	}
bb:
	ee = aE + 20
	if ee < d9 {
		aE = ee
		goto ba
	}
p:
	o = 0
f:
	if p == -1 {
		d = f
		j = h
		c = i
		z = r
		s = w
		goto h
	}
	if o != 0 {
		d = f
		j = h
		c = i
		z = r
		s = w
		goto h
	}
	lO = 0
	x = *(*int32)(unsafe.Add(a, _consts[3]))
	oh = *(*float64)(unsafe.Add(a, uint32(l1)))
	aL = base.I32_trunc_sat_f64_u(oh)
	lP = *(*int32)(unsafe.Add(a, _consts[74]))
	if lP != 0 {
		goto bc
	}
	lQ = int32(*(*uint8)(unsafe.Add(a, uint32(x+ax)+5)))
	if lQ&255 == 0 {
		goto t
	}
bc:
	bO = x + aL
	lR = *(*int32)(unsafe.Add(a, uint32(bO)))
	if uint32(lR) <= uint32(p) {
		goto N
	}
	lS = *(*int32)(unsafe.Add(a, uint32(bO)+8))
	if uint32(lS) <= uint32(p) {
		goto N
	}
	lT = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	it = *(*int64)(unsafe.Add(a, uint32(x+lT+p<<3)))
	if it != 0 {
		goto t
	}
N:
	c0 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = c0
	c1 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = c1
	iu = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	iz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = iz
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = iy
	Fn1306(m, b+1696, b+960, b+944, i, b+928, b+912)
	a = m.M
	lU = m.ExcPending
	if lU != 0 {
		goto a
	}
	oi = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	if base.F64_eq(oi, float64(0)) != 0 {
		goto t
	}
	iA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = iB
	goto b
O:
	bu = base.I32_trunc_sat_f64_u(A)
	dL = 2147483647
	if uint32(bu) < uint32(dL) {
		goto bd
	}
	F = dL
be:
	ay = *(*int32)(unsafe.Add(a, uint32(X+bu)))
	if bt != 67 {
		goto bf
	}
	dM = 1
	dN = ay << (uint(dM) % 32)
	if dM <= dN {
		goto bg
	}
	C = 374761393
n:
	d7 = (int32(uint32(C)>>15) ^ C) * -2048144777
	d8 = (int32(uint32(d7)>>13) ^ d7) * -1028477379
	aa = int32(uint32(d8)>>16) ^ d8
	if v == 72 {
		goto bh
	}
	d = A
	j = t
	c = aa
	z = E
	s = 0
	goto h
aD:
	Fn2536(m, 42, 6296)
	a = m.M
	lh = m.ExcPending
	if lh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = V
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = a9
	if dD&-129 == 67 {
		hY = *(*int64)(unsafe.Add(a, uint32(b)+1704))
		*(*int64)(unsafe.Add(a, uint32(b)+1688)) = hY
		hZ = *(*int64)(unsafe.Add(a, uint32(b)+1696))
		*(*int64)(unsafe.Add(a, uint32(b)+1680)) = hZ
		goto F
	}
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = h1
	Fn1015(m, b+1680, b+1264)
	a = m.M
	la = m.ExcPending
	if la != 0 {
		goto a
	}
	goto F
bi:
	dJ = 0
	dK = 1
	if v == 72 {
		f = cw
		h = au
		i = dJ
		r = bs
		w = dK
		goto l
	}
	d = cw
	j = au
	c = dJ
	z = bs
	s = dK
	goto h
aJ:
	dH = l2 + 8
	gX = *(*float64)(unsafe.Add(a, uint32(l2)))
	bh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dI = base.I32_wrap_i64(bh)
	if dI != 5 {
		A = gX
		t = bh
		X = bq
		E = dH
		bt = dI
		goto O
	}
	d = gX
	j = bh
	c = 0
	z = dH
	s = 1
	goto h
aF:
	bs = l2 + 8
	cw = *(*float64)(unsafe.Add(a, uint32(l2)))
	au = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dG = base.I32_wrap_i64(au)
	if dG == 5 {
		goto bi
	}
	lg = *(*int32)(unsafe.Add(a, _consts[3]))
	A = cw
	t = au
	X = lg
	E = bs
	bt = dG
	goto O
aG:
	if base.I32_wrap_i64(bg) != 195 {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = bg
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = gW
	ld = *(*int32)(unsafe.Add(a, uint32(bq+base.I32_trunc_sat_f64_u(gW))))
	if ld != 6 {
		goto u
	}
	cO = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = cO
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = h8
	cP = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = cO
	le = Fn2629(m, b+1200, b+1184)
	a = m.M
	if le == 0 {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = base.F64_convert_i32_s(dF)
	goto r
aH:
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_u(dE)
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = base.F64_convert_i32_s(br)
	cM = 67
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = cM
	cN = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = cN
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = h6
	Fn1119(m, b+1584, b+1232, b+1216)
	a = m.M
	lc = m.ExcPending
	if lc != 0 {
		goto a
	}
	goto r
u:
	cQ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = cQ
	goto r
bd:
	F = bu
	goto be
bf:
	bA = F + ay
	if ay < 4 {
		aB = F
		bB = 374761393
		goto bj
	}
	aA = F
	d3 = 374761393
bk:
	d4 = aA + 4
	li = *(*int32)(unsafe.Add(a, uint32(X+4+aA)))
	d5 = base.I32_rotl(li*-1028477379+d3, int32(17)) * 668265263
	if aA+8 <= bA {
		aA = d4
		d3 = d5
		goto bk
	}
	aB = d4
	bB = d5
bj:
	if bA == aB {
		C = bB
		goto n
	}
	lj = *(*int32)(unsafe.Add(a, uint32(X+aB)+4))
	d6 = -1
	C = base.I32_rotl(lj&int32(int64(d6<<(uint((bA-aB)<<3)%32))^int64(d6))*-1028477379+bB, int32(17)) * 668265263
	goto n
bg:
	dO = dN + F
	dP = 0
	bv = dP
	Y = F + 2
	dQ = dP
	bw = 374761393
bl:
	dR = int32(*(*uint16)(unsafe.Add(a, uint32(X+Y+2))))
	dS = int32(int64(dR&255<<(uint(bv)%32)) | int64(dQ))
	dT = bv + 8
	if dT != 32 {
		az = dT
		bx = dS
		Z = bw
		goto bm
	}
	dU = 0
	az = dU
	bx = dU
	Z = base.I32_rotl(dS*-1028477379+bw, int32(17)) * 668265263
bm:
	dV = int32(uint32(dR) >> 8)
	if dV == 0 {
		by = az
		bz = bx
		goto bn
	}
	dW = int32(int64(dV<<(uint(az)%32)) | int64(bx))
	dX = az + 8
	if dX == 32 {
		goto bo
	}
	by = dX
	bz = dW
bn:
	if dO <= Y {
		goto bp
	}
	d0 = by
	d1 = bz
	d2 = Z
bq:
	bv = d0
	Y = Y + 2
	dQ = d1
	bw = d2
	goto bl
bp:
	if by == 0 {
		C = Z
		goto n
	}
	C = base.I32_rotl(bz*-1028477379+Z, int32(17)) * 668265263
	goto n
bo:
	dY = base.I32_rotl(dW*-1028477379+Z, int32(17)) * 668265263
	dZ = 0
	if Y < dO {
		d0 = dZ
		d1 = dZ
		d2 = dY
		goto bq
	}
	C = dY
	goto n
bh:
	aC = 0
	if bt != 195 {
		f = A
		h = t
		i = aa
		r = E
		w = aC
		goto l
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = t
	if base.I32_wrap_i64(t) != 195 {
		f = A
		h = t
		i = aa
		r = E
		w = aC
		goto l
	}
	if ay != 6 {
		f = A
		h = t
		i = aa
		r = E
		w = aC
		goto l
	}
	cR = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = cR
	ib = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ic
	cS = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = cR
	lk = Fn2629(m, b+1168, b+1152)
	a = m.M
	if lk == 0 {
		f = A
		h = t
		i = aa
		r = E
		w = aC
		goto l
	}
	of = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(of))
	cT = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = cT
	cU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = cU
	cV = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = cT
	id = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ig = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = ig
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ie
	Fn1117(m, b+1696, b+1136, b+1120, b+1104)
	a = m.M
	ll = m.ExcPending
	if ll != 0 {
		goto a
	}
	ih = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ii
	goto b
a6:
	if w == 0 {
		goto br
	}
	ez = int32(*(*uint16)(unsafe.Add(a, uint32(G))))
	if ez != 0 {
		goto bs
	}
	o = 0
	goto f
m:
	if H != 0 {
		goto bt
	}
	o = 0
	goto f
a7:
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(G)+4)))
	if ef&8 != 0 {
		goto bu
	}
	if bC < 1 {
		goto p
	}
	ac = ab
bv:
	bD = n + ac
	lq = *(*int32)(unsafe.Add(a, uint32(bD)))
	if lq != i {
		goto bw
	}
	eg = *(*int32)(unsafe.Add(a, uint32(bD+4)))
	if eg == base.I32_trunc_sat_f64_u(f) {
		H = ac
		goto m
	}
	cW = int64(*(*uint8)(unsafe.Add(a, uint32(bD+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_s(eg)
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = cW
	il = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = il
	im = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = im
	lr = Fn2629(m, b+992, b+976)
	a = m.M
	if lr != 0 {
		H = ac
		goto m
	}
bw:
	eh = ac + 20
	if eh < d9 {
		ac = eh
		goto bv
	}
	goto p
a8:
	ec = ea
	goto a9
bu:
	if ef&32 == 0 {
		goto bx
	}
	in = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = in
	io = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = io
	ei = b + 1696
	ls = 0
	ej = *(*int32)(unsafe.Add(a, _consts[3]))
	og = *(*float64)(unsafe.Add(a, uint32(b+1040)))
	aF = ej + base.I32_trunc_sat_f64_u(og)
	lt = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	bE = ej + lt
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(bE)+19)))
	aG = bF & 31
	ek = *(*int32)(unsafe.Add(a, uint32(aF)))
	el = int32(1) << (uint(bF) % 32)
	if el < 16 {
		aH = ls
		goto P
	}
	if 15 < uint32(aG) {
		goto by
	}
	ar = base.F64_convert_i32_u(int32(5) << (uint(aG) % 32))
bz:
	if base.F64_gt(ar, float64(-2.147483649e+09)) == 0 {
		goto Q
	}
	if base.F64_lt(ar, float64(2.147483648e+09)) == 0 {
		goto Q
	}
	aH = base.I32_trunc_sat_f64_s(ar)
P:
	bG = int32(int64(bE) + int64(int32(20)<<(uint(bF)%32)))
	if aH == 0 {
		goto bA
	}
	base.MemoryFill(m, bG, int32(0), aH)
bA:
	if ek < 1 {
		goto bB
	}
	aI = 0
bC:
	lv = *(*int32)(unsafe.Add(a, uint32(bE+aI*20)))
	em = lv
bD:
	ad = em & int32(int64(int32(2)<<(uint(aG)%32))+int64(int32(-1)))
	if el < 32769 {
		goto bE
	}
	en = 2
	eo = bG + int32(uint32(ad)>>(uint(en)%32))*20 + ad<<(uint(en)%32)&12
	lw = *(*int32)(unsafe.Add(a, uint32(eo)))
	if lw != 0 {
		goto R
	}
	ep = aI + 1
	*(*int32)(unsafe.Add(a, uint32(eo))) = ep
	bH = ep
bF:
	if bH != ek {
		aI = bH
		goto bC
	}
bB:
	cX = 0
	*(*int64)(unsafe.Add(a, uint32(ei))) = cX
	*(*int64)(unsafe.Add(a, uint32(ei)+8)) = cX
	ly = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+4)))
	lz = ly & 223
	*(*uint8)(unsafe.Add(a, uint32(aF)+4)) = uint8(lz)
bx:
	es = n + ab
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(es)+19)))
	et = int32(int64(es) + int64(int32(20)<<(uint(bI)%32)))
	eu = i
bG:
	ae = eu & int32(int64(int32(2)<<(uint(bI)%32))+int64(int32(-1)))
	if int32(1)<<(uint(bI)%32) < 32769 {
		goto bH
	}
	ev = 2
	lA = *(*int32)(unsafe.Add(a, uint32(et+int32(uint32(ae)>>(uint(ev)%32))*20+ae<<(uint(ev)%32)&12)))
	bJ = lA
bI:
	if bJ == 0 {
		goto p
	}
	bK = ab + -20 + bJ*20
	bL = n + bK
	lC = *(*int32)(unsafe.Add(a, uint32(bL)))
	if lC != i {
		goto bJ
	}
	ew = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	if ew == base.I32_trunc_sat_f64_u(f) {
		H = bK
		goto m
	}
	cY = int64(*(*uint8)(unsafe.Add(a, uint32(bL)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_s(ew)
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = cY
	ip = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = iq
	lD = Fn2629(m, b+1024, b+1008)
	a = m.M
	if lD != 0 {
		H = bK
		goto m
	}
bJ:
	eu = ae + 1
	goto bG
Q:
	lu = Fn2525(m, ar)
	a = m.M
	aH = lu
	goto P
by:
	ar = base.F64_convert_i32_s(int32(10) << (uint(aG) % 32))
	goto bz
bK:
	er = aI + 1
	*(*uint16)(unsafe.Add(a, uint32(eq))) = uint16(er)
	bH = er
	goto bF
R:
	em = ad + 1
	goto bD
bE:
	eq = bG + ad>>3*20 + ad<<1&14
	lx = int32(*(*uint16)(unsafe.Add(a, uint32(eq))))
	if lx == 0 {
		goto bK
	}
	goto R
bH:
	lB = int32(*(*uint16)(unsafe.Add(a, uint32(et+ae>>3*20+ae<<1&14))))
	bJ = lB
	goto bI
bt:
	lE = *(*int32)(unsafe.Add(a, uint32(G)+12))
	Q = base.F64_add(base.F64_div(base.F64_convert_i32_s(H-lE), float64(20)), float64(1))
	if base.F64_gt(Q, float64(-2.147483649e+09)) == 0 {
		goto bL
	}
	if base.F64_lt(Q, float64(2.147483648e+09)) != 0 {
		o = base.I32_trunc_sat_f64_s(Q)
		goto f
	}
bL:
	if base.F64_lt(Q, float64(0)) != 0 {
		goto bM
	}
	ex = 2147483647
bN:
	if base.F64_ne(Q, Q) != 0 {
		goto bO
	}
	ey = ex
bP:
	o = ey
	goto f
bM:
	ex = -2147483648
	goto bN
bO:
	ey = 0
	goto bP
br:
	if aD != 1 {
		goto bQ
	}
	o = 0
	goto f
bs:
	lF = *(*int32)(unsafe.Add(a, _consts[73]))
	lG = *(*int32)(unsafe.Add(a, uint32(n+lF+aD*24)+8))
	aJ = lG + n + 17
	eA = ez
bR:
	lH = *(*int32)(unsafe.Add(a, uint32(aJ+-5)))
	if lH != base.I32_trunc_sat_f64_u(f) {
		goto bS
	}
	lI = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if lI&255 == 5 {
		goto bT
	}
bS:
	eB = eA + -1
	if eB != 0 {
		aJ = aJ + 12
		eA = eB
		goto bR
	}
	o = 0
	goto f
bT:
	d = f
	j = h
	c = i
	z = r
	s = 1
	goto h
bQ:
	eC = 0
	eD = *(*int32)(unsafe.Add(a, _consts[73]))
	eE = aD * 24
	eF = eD + eE
	eG = n + eF
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(eG)+6)))
	if 11 < uint32(aK) {
		goto bU
	}
	if aK == 0 {
		o = eC
		goto f
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(eG)+8))
	bM = n + lJ + 8
	bN = 0
bV:
	lK = *(*int32)(unsafe.Add(a, uint32(bM)))
	if lK == i {
		goto bW
	}
	eH = bN + 1
	if aK != eH {
		bM = bM + 12
		bN = eH
		goto bV
	}
	o = 0
	goto f
S:
	lM = *(*int32)(unsafe.Add(a, uint32(n+eK+eE)+8))
	eL = n + lM + eJ*12
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	if eM != base.I32_trunc_sat_f64_u(f) {
		goto bX
	}
	d = f
	j = h
	c = i
	z = r
	s = 0
	goto h
bW:
	eJ = bN + 1
	eK = eD
	goto S
bU:
	eI = Fn1618(m, eF, aK, i)
	a = m.M
	if eI == 0 {
		o = eC
		goto f
	}
	lL = *(*int32)(unsafe.Add(a, _consts[73]))
	eJ = eI
	eK = lL
	goto S
bX:
	cZ = int64(*(*uint8)(unsafe.Add(a, uint32(eL+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_s(eM)
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = cZ
	ir = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = is
	eN = 0
	lN = Fn2629(m, b+1072, b+1056)
	a = m.M
	if lN == eN {
		o = eN
		goto f
	}
	d = f
	j = h
	c = i
	z = r
	s = 0
	goto h
t:
	bP = x + aL
	lV = *(*int32)(unsafe.Add(a, uint32(bP)))
	if uint32(lV) <= uint32(p) {
		goto T
	}
	lW = *(*int32)(unsafe.Add(a, uint32(bP)+8))
	if uint32(lW) <= uint32(p) {
		goto T
	}
	lX = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	iC = *(*int64)(unsafe.Add(a, uint32(x+lX+p<<3)))
	if iC != 0 {
		goto bY
	}
T:
	iD = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = iE
	Fn1285(m, b+1696, b+896)
	a = m.M
	lY = m.ExcPending
	if lY != 0 {
		goto a
	}
	oj = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	if base.F64_eq(oj, float64(0)) == 0 {
		iF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = iF
		iG = *(*int64)(unsafe.Add(a, uint32(l3)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = iG
		goto b
	}
bY:
	eO = 2147483647
	if uint32(aL) < uint32(eO) {
		goto bZ
	}
	k = eO
b0:
	eP = p + 1
	eQ = Fn2612(m, k, eP)
	a = m.M
	eR = 2147483647
	if uint32(eQ) < uint32(eR) {
		goto b1
	}
	eS = eR
b2:
	eT = x + k
	lZ = *(*int32)(unsafe.Add(a, uint32(eT)))
	if p < lZ {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(eT))) = eP
b3:
	eU = eS + p<<3
	c2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	eV = base.I32_wrap_i64(c2)
	if eV != 1 {
		goto v
	}
	if c2 == 1 {
		eW = l3
		goto b4
	}
	iH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = iI
	Fn1034(m, b+1696, b+880)
	a = m.M
	l4 = m.ExcPending
	if l4 != 0 {
		goto a
	}
	eW = b + 1696
b4:
	c3 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = c3
	bi = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = bi
	ok = *(*float64)(unsafe.Add(a, uint32(eW)))
	iJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = iK
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bi
	af = b + 864
	I = b + 848
	l5 = m.G0
	y = l5 - 32
	m.G0 = y
	c4 = *(*int64)(unsafe.Add(a, uint32(af)+8))
	if c4 != bi {
		goto b5
	}
	iL = *(*int64)(unsafe.Add(a, uint32(I)+8))
	ol = *(*float64)(unsafe.Add(a, uint32(af)))
	om = *(*float64)(unsafe.Add(a, uint32(I)))
	aM = base.B2i32(iL == 1) & base.F64_eq(ol, om)
w:
	m.G0 = y + 32
	if base.F64_ne(base.F64_div(float64(1), ok), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto v
	}
	if aM == 0 {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(x+eU))) = -2243003720663040
U:
	iU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = iV
	goto b
bZ:
	k = aL
	goto b0
b1:
	eS = eQ
	goto b2
v:
	iQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = iR
	aN = b + 832
	c5 = *(*int64)(unsafe.Add(a, uint32(aN)+8))
	c6 = c5 + -1
	if 3 < uint64(c6) {
		goto V
	}
	switch base.I32_wrap_i64(c6) {
	default:
	case 1, 2:
		goto V
	case 3:
		goto b6
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(aN)))
	if 18444492273895866367 < uint64(c7) {
		goto b7
	}
	c8 = c7
b8:
	bj = c8
W:
	*(*int64)(unsafe.Add(a, uint32(x+eU))) = bj
	if uint32(eV) < 3 {
		goto U
	}
	l9 = 72
	if k == 0 {
		goto i
	}
	ma = 0
	e2 = *(*int32)(unsafe.Add(a, _consts[52]))
	if e2 == ma {
		goto i
	}
	if uint32(k) < uint32(e2) {
		goto b9
	}
	mb = *(*int32)(unsafe.Add(a, _consts[53]))
	e3 = int32(uint32(k) >> 5)
	e4 = mb + e3&134217472 + e3&224
	iS = *(*int64)(unsafe.Add(a, uint32(e4)))
	iT = *(*int64)(unsafe.Add(a, uint32(e4)+16))
	if iS&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(k)>>4)))%64))&(iT^-1) == 0 {
		goto ca
	}
b9:
	mc = *(*int32)(unsafe.Add(a, _consts[54]))
	md = 1
	*(*uint8)(unsafe.Add(a, uint32(mc+int32(uint32(k)>>9)))) = uint8(md)
ca:
	me = *(*int32)(unsafe.Add(a, _consts[18]))
	e5 = me + int32(uint32(k)>>4)
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(e5))))
	if e6 == 72 {
		goto i
	}
	if e6 == 246 {
		goto i
	}
	mf = *(*int32)(unsafe.Add(a, _consts[75]))
	bR = int32(uint32(k) >> 13)
	mg = int32(*(*uint8)(unsafe.Add(a, uint32(mf+bR))))
	switch mg + -1 {
	case 0:
		goto cb
	case 1:
		goto cc
	default:
	}
i:
	goto U
b5:
	eX = *(*int32)(unsafe.Add(a, uint32(I)+8))
	eY = base.I32_wrap_i64(c4)
	if eY&-129 != 67 {
		goto cd
	}
	if eX&-129 == 67 {
		iM = *(*int64)(unsafe.Add(a, uint32(af)+8))
		*(*int64)(unsafe.Add(a, uint32(y)+24)) = iM
		iN = *(*int64)(unsafe.Add(a, uint32(af)))
		*(*int64)(unsafe.Add(a, uint32(y)+16)) = iN
		iO = *(*int64)(unsafe.Add(a, uint32(I)))
		*(*int64)(unsafe.Add(a, uint32(y))) = iO
		iP = *(*int64)(unsafe.Add(a, uint32(I)+8))
		*(*int64)(unsafe.Add(a, uint32(y)+8)) = iP
		l6 = Fn2629(m, y+16, y)
		a = m.M
		aM = l6
		goto w
	}
cd:
	if eY != eX {
		aM = 0
		goto w
	}
	on = *(*float64)(unsafe.Add(a, uint32(af)))
	oo = *(*float64)(unsafe.Add(a, uint32(I)))
	aM = base.B2i32(base.I32_trunc_sat_f64_u(on) == base.I32_trunc_sat_f64_u(oo))
	goto w
X:
	bj = c5<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(gY)) | -2251799813685248
	goto W
V:
	op = *(*float64)(unsafe.Add(a, uint32(aN)))
	gY = op
	goto X
b6:
	B = *(*float64)(unsafe.Add(a, uint32(aN)))
	if base.F64_ge(B, float64(0)) == 0 {
		goto ce
	}
	if base.F64_lt(B, float64(4.294967296e+09)) != 0 {
		gY = B
		goto X
	}
ce:
	if base.F64_ge(B, float64(2.251799813685248e+15)) == 0 {
		goto Y
	}
	if base.F64_lt(B, float64(2.251804108652544e+15)) == 0 {
		goto Y
	}
	e1 = base.I32_trunc_sat_f64_u(base.F64_add(B, float64(-2.251799813685248e+15)))
cf:
	bj = base.I64_extend_i32_u(e1) | -2212217395085312
	goto W
b7:
	c8 = 9221120237041090560
	goto b8
Y:
	l7 = 0
	eZ = Fn2516(m, l7, 4)
	a = m.M
	l8 = *(*int32)(unsafe.Add(a, _consts[3]))
	bQ = eZ + l8
	c9 = base.I64_trunc_sat_f64_u(base.F64_abs(B))
	*(*int64)(unsafe.Add(a, uint32(bQ)+8)) = c9
	*(*int32)(unsafe.Add(a, uint32(bQ))) = base.F64_lt(B, float64(0))
	if uint64(c9) < 4294967296 {
		goto cg
	}
	e0 = 2
ch:
	*(*int32)(unsafe.Add(a, uint32(bQ)+4)) = e0
	e1 = eZ
	goto cf
cg:
	e0 = 1
	goto ch
Z:
	*(*uint8)(unsafe.Add(a, uint32(e5))) = uint8(l9)
	goto i
cc:
	if k&8191 != 0 {
		goto i
	}
	goto Z
cb:
	mh = 0
	mi = *(*int32)(unsafe.Add(a, _consts[76]))
	bS = mi + bR*12
	mj = int32(*(*uint8)(unsafe.Add(a, uint32(bS)+2)))
	if mj&8 == mh {
		e7 = bR
		goto ci
	}
	mk = *(*int32)(unsafe.Add(a, uint32(bS)+8))
	e7 = mk
ci:
	ml = int32(*(*uint16)(unsafe.Add(a, uint32(bS))))
	mm = base.I32_rem_u_s(k-e7<<13, ml)
	if mm == 0 {
		goto Z
	}
	goto i
aa:
	kO = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = kO
	kP = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = kP
	cp = *(*int32)(unsafe.Add(a, _consts[3]))
	oD = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	q = base.I32_trunc_sat_f64_u(oD)
	gL = cp + q
	gM = *(*int32)(unsafe.Add(a, uint32(gL)+12))
	bp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	g5 = *(*float64)(unsafe.Add(a, uint32(l3)))
	nT = int32(*(*uint16)(unsafe.Add(a, uint32(gL)+6)))
	if nT != 0 {
		goto cj
	}
	gN = cp + gM + aq*20
	*(*uint8)(unsafe.Add(a, uint32(gN)+17)) = uint8(bp)
	*(*float64)(unsafe.Add(a, uint32(gN)+8)) = g5
ck:
	if uint32(base.I32_wrap_i64(bp)) < 3 {
		goto g
	}
	nU = 7
	if q == 0 {
		goto g
	}
	nV = 0
	gQ = *(*int32)(unsafe.Add(a, _consts[52]))
	if gQ == nV {
		goto g
	}
	if uint32(q) < uint32(gQ) {
		goto cl
	}
	nW = *(*int32)(unsafe.Add(a, _consts[53]))
	gR = int32(uint32(q) >> 5)
	gS = nW + gR&134217472 + gR&224
	kQ = *(*int64)(unsafe.Add(a, uint32(gS)))
	kR = *(*int64)(unsafe.Add(a, uint32(gS)+16))
	if kQ&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(q)>>4)))%64))&(kR^-1) == 0 {
		goto cm
	}
cl:
	nX = *(*int32)(unsafe.Add(a, _consts[54]))
	nY = 1
	*(*uint8)(unsafe.Add(a, uint32(nX+int32(uint32(q)>>9)))) = uint8(nY)
cm:
	nZ = *(*int32)(unsafe.Add(a, _consts[18]))
	gT = nZ + int32(uint32(q)>>4)
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(gT))))
	if gU == 7 {
		goto g
	}
	if gU == 246 {
		goto g
	}
	n0 = *(*int32)(unsafe.Add(a, _consts[75]))
	cq = int32(uint32(q) >> 13)
	n1 = int32(*(*uint8)(unsafe.Add(a, uint32(n0+cq))))
	switch n1 + -1 {
	case 0:
		goto cn
	case 1:
		goto co
	default:
	}
g:
	kS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kS
	kT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kT
	goto b
j:
	kB = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = kB
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = dt
	gK = base.I32_wrap_i64(dt)
	if gK == 7 {
		goto ab
	}
	if gK != 33 {
		goto cp
	}
	kC = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = kC
	kD = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = kD
	Fn1278(m, b+1696, b+176)
	a = m.M
	nL = m.ExcPending
	if nL != 0 {
		goto a
	}
	du = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	if 1 < uint64(du+-1) {
		goto cq
	}
	g3 = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	g4 = float64(0)
	ba = base.F64_convert_i32_u(base.F64_gt(g3, g4) | base.F64_lt(g3, g4) ^ 1)
x:
	if base.F64_eq(ba, float64(0)) != 0 {
		goto ac
	}
	kI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kI
	kJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kJ
	goto b
q:
	jw = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = jx
	m1 = *(*int32)(unsafe.Add(a, _consts[73]))
	ov = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	fP = g + base.I32_trunc_sat_f64_u(ov)
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(fP)+6)))
	if b7 != 0 {
		goto cr
	}
	fQ = fP + 12
cs:
	m2 = *(*int32)(unsafe.Add(a, uint32(fQ)))
	ak = aX + -1
	if b7 != 0 {
		goto ct
	}
	fR = 20
cu:
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(g+m2+ak*fR+16))))
	if fS&1 == 0 {
		goto cv
	}
	ow = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	fT = g + base.I32_trunc_sat_f64_u(ow)
	m3 = *(*int32)(unsafe.Add(a, uint32(fT)+12))
	m4 = int32(*(*uint16)(unsafe.Add(a, uint32(fT)+6)))
	if m4 != 0 {
		goto cw
	}
	fU = ak*20 + 8
cx:
	fV = *(*int32)(unsafe.Add(a, uint32(g+fU+m3)+4))
	if fV != 0 {
		goto cy
	}
	jy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jy
	jz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = jz
	goto b
cz:
	aX = b3 + 1
	goto q
ad:
	if b6 != 0 {
		aX = b6
		goto q
	}
	goto d
ae:
	if base.F64_lt(R, float64(0)) != 0 {
		goto cA
	}
	fH = 2147483647
cB:
	if base.F64_ne(R, R) != 0 {
		goto cC
	}
	fI = fH
cD:
	b6 = fI
	goto ad
aT:
	if s == 0 {
		goto cE
	}
	fw = int32(*(*uint16)(unsafe.Add(a, uint32(J))))
	if fw == 0 {
		goto d
	}
	mF = 0
	mG = *(*int32)(unsafe.Add(a, _consts[73]))
	mH = *(*int32)(unsafe.Add(a, uint32(g+mG+aO*24)+8))
	aU = mH + g + 17
	b3 = mF
cF:
	mI = *(*int32)(unsafe.Add(a, uint32(aU+-5)))
	if mI != base.I32_trunc_sat_f64_u(d) {
		goto cG
	}
	mJ = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	if mJ&255 == 5 {
		goto cz
	}
cG:
	fx = b3 + 1
	if fw != fx {
		aU = aU + 12
		b3 = fx
		goto cF
	}
	goto d
k:
	if K == 0 {
		goto d
	}
	mE = *(*int32)(unsafe.Add(a, uint32(J)+12))
	R = base.F64_add(base.F64_div(base.F64_convert_i32_s(K-mE), float64(20)), float64(1))
	if base.F64_gt(R, float64(-2.147483649e+09)) == 0 {
		goto ae
	}
	if base.F64_lt(R, float64(2.147483648e+09)) == 0 {
		goto ae
	}
	b6 = base.I32_trunc_sat_f64_s(R)
	goto ad
aU:
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(J)+4)))
	if fe&8 != 0 {
		goto cH
	}
	if bT < 1 {
		goto d
	}
	ah = ag
cI:
	bU = g + ah
	mq = *(*int32)(unsafe.Add(a, uint32(bU)))
	if mq != c {
		goto cJ
	}
	ff = *(*int32)(unsafe.Add(a, uint32(bU+4)))
	if ff == base.I32_trunc_sat_f64_u(d) {
		K = ah
		goto k
	}
	da = int64(*(*uint8)(unsafe.Add(a, uint32(bU+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_s(ff)
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = da
	iW = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = iX
	mr = Fn2629(m, b+736, b+720)
	a = m.M
	if mr != 0 {
		K = ah
		goto k
	}
cJ:
	fg = ah + 20
	if fg < e8 {
		ah = fg
		goto cI
	}
	goto d
aV:
	fb = e9
	goto aW
cH:
	if fe&32 == 0 {
		goto cK
	}
	iY = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = iZ
	fh = b + 1696
	ms = 0
	fi = *(*int32)(unsafe.Add(a, _consts[3]))
	oq = *(*float64)(unsafe.Add(a, uint32(b+784)))
	aQ = fi + base.I32_trunc_sat_f64_u(oq)
	mt = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	bV = fi + mt
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(bV)+19)))
	aR = bW & 31
	fj = *(*int32)(unsafe.Add(a, uint32(aQ)))
	fk = int32(1) << (uint(bW) % 32)
	if fk < 16 {
		aS = ms
		goto af
	}
	if 15 < uint32(aR) {
		goto cL
	}
	as = base.F64_convert_i32_u(int32(5) << (uint(aR) % 32))
cM:
	if base.F64_gt(as, float64(-2.147483649e+09)) == 0 {
		goto ag
	}
	if base.F64_lt(as, float64(2.147483648e+09)) == 0 {
		goto ag
	}
	aS = base.I32_trunc_sat_f64_s(as)
af:
	bX = int32(int64(bV) + int64(int32(20)<<(uint(bW)%32)))
	if aS == 0 {
		goto cN
	}
	base.MemoryFill(m, bX, int32(0), aS)
cN:
	if fj < 1 {
		goto cO
	}
	aT = 0
cP:
	mv = *(*int32)(unsafe.Add(a, uint32(bV+aT*20)))
	fl = mv
cQ:
	ai = fl & int32(int64(int32(2)<<(uint(aR)%32))+int64(int32(-1)))
	if fk < 32769 {
		goto cR
	}
	fm = 2
	fn = bX + int32(uint32(ai)>>(uint(fm)%32))*20 + ai<<(uint(fm)%32)&12
	mw = *(*int32)(unsafe.Add(a, uint32(fn)))
	if mw != 0 {
		goto ah
	}
	fo = aT + 1
	*(*int32)(unsafe.Add(a, uint32(fn))) = fo
	bY = fo
cS:
	if bY != fj {
		aT = bY
		goto cP
	}
cO:
	db = 0
	*(*int64)(unsafe.Add(a, uint32(fh))) = db
	*(*int64)(unsafe.Add(a, uint32(fh)+8)) = db
	my = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+4)))
	mz = my & 223
	*(*uint8)(unsafe.Add(a, uint32(aQ)+4)) = uint8(mz)
cK:
	fr = g + ag
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(fr)+19)))
	fs = int32(int64(fr) + int64(int32(20)<<(uint(bZ)%32)))
	ft = c
cT:
	aj = ft & int32(int64(int32(2)<<(uint(bZ)%32))+int64(int32(-1)))
	if int32(1)<<(uint(bZ)%32) < 32769 {
		goto cU
	}
	fu = 2
	mA = *(*int32)(unsafe.Add(a, uint32(fs+int32(uint32(aj)>>(uint(fu)%32))*20+aj<<(uint(fu)%32)&12)))
	b0 = mA
cV:
	if b0 == 0 {
		goto d
	}
	b1 = ag + -20 + b0*20
	b2 = g + b1
	mC = *(*int32)(unsafe.Add(a, uint32(b2)))
	if mC != c {
		goto cW
	}
	fv = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	if fv == base.I32_trunc_sat_f64_u(d) {
		K = b1
		goto k
	}
	dc = int64(*(*uint8)(unsafe.Add(a, uint32(b2)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_s(fv)
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = dc
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = i1
	mD = Fn2629(m, b+768, b+752)
	a = m.M
	if mD != 0 {
		K = b1
		goto k
	}
cW:
	ft = aj + 1
	goto cT
ag:
	mu = Fn2525(m, as)
	a = m.M
	aS = mu
	goto af
cL:
	as = base.F64_convert_i32_s(int32(10) << (uint(aR) % 32))
	goto cM
cX:
	fq = aT + 1
	*(*uint16)(unsafe.Add(a, uint32(fp))) = uint16(fq)
	bY = fq
	goto cS
ah:
	fl = ai + 1
	goto cQ
cR:
	fp = bX + ai>>3*20 + ai<<1&14
	mx = int32(*(*uint16)(unsafe.Add(a, uint32(fp))))
	if mx == 0 {
		goto cX
	}
	goto ah
cU:
	mB = int32(*(*uint16)(unsafe.Add(a, uint32(fs+aj>>3*20+aj<<1&14))))
	b0 = mB
	goto cV
cE:
	if aO == 1 {
		goto d
	}
	fy = *(*int32)(unsafe.Add(a, _consts[73]))
	fz = aO * 24
	fA = fy + fz
	fB = g + fA
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(fB)+6)))
	if 11 < uint32(aV) {
		goto cY
	}
	if aV == 0 {
		goto d
	}
	mK = *(*int32)(unsafe.Add(a, uint32(fB)+8))
	b4 = g + mK + 8
	b5 = 0
cZ:
	mL = *(*int32)(unsafe.Add(a, uint32(b4)))
	if mL == c {
		goto c0
	}
	fC = b5 + 1
	if aV != fC {
		b4 = b4 + 12
		b5 = fC
		goto cZ
	}
	goto d
ai:
	mN = *(*int32)(unsafe.Add(a, uint32(g+fE+fz)+8))
	fF = g + mN + aW*12
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	if fG == base.I32_trunc_sat_f64_u(d) {
		aX = aW
		goto q
	}
	dd = int64(*(*uint8)(unsafe.Add(a, uint32(fF+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_s(fG)
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = dd
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = i3
	mO = Fn2629(m, b+816, b+800)
	a = m.M
	if mO == 0 {
		goto d
	}
	aX = aW
	goto q
c0:
	aW = b5 + 1
	fE = fy
	goto ai
cY:
	fD = Fn1618(m, fA, aV, c)
	a = m.M
	if fD == 0 {
		goto d
	}
	mM = *(*int32)(unsafe.Add(a, _consts[73]))
	aW = fD
	fE = mM
	goto ai
cA:
	fH = -2147483648
	goto cB
cC:
	fI = 0
	goto cD
aZ:
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = dg
	jc = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = jc
	fL = base.I32_wrap_i64(dg)
	if fL == 7 {
		goto aj
	}
	if fL != 33 {
		goto c1
	}
	jd = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = jd
	je = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = je
	Fn1164(m, b+1680, b+656)
	a = m.M
	mU = m.ExcPending
	if mU != 0 {
		goto a
	}
	jf = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	os = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	bk = jf
	gZ = os
c2:
	if base.I32_wrap_i64(bk) == 0 {
		goto ak
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = bk
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = gZ
c3:
	jj = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = jk
	goto a1
J:
	mS = *(*int32)(unsafe.Add(a, _consts[3]))
	or = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	fK = mS + base.I32_trunc_sat_f64_u(or)
	i9 = int64(*(*uint8)(unsafe.Add(a, uint32(fK)+5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = i9
	mT = *(*int32)(unsafe.Add(a, uint32(fK)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = base.F64_convert_i32_s(mT)
	goto K
a0:
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = i8
	Fn1162(m, b+1696, b+608)
	a = m.M
	mQ = m.ExcPending
	if mQ != 0 {
		goto a
	}
	mR = *(*int32)(unsafe.Add(a, uint32(b)+1704))
	if mR == 7 {
		goto J
	}
	df = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = df
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = df
	goto K
ak:
	Fn1445(m, b+1696, v)
	a = m.M
	mZ = m.ExcPending
	if mZ != 0 {
		goto a
	}
	goto c3
aj:
	mX = *(*int32)(unsafe.Add(a, _consts[3]))
	ot = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	fM = mX + base.I32_trunc_sat_f64_u(ot)
	ji = int64(*(*uint8)(unsafe.Add(a, uint32(fM)+5)))
	mY = *(*int32)(unsafe.Add(a, uint32(fM)+8))
	bk = ji
	gZ = base.F64_convert_i32_s(mY)
	goto c2
c1:
	jg = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = jh
	Fn1162(m, b+1696, b+640)
	a = m.M
	mV = m.ExcPending
	if mV != 0 {
		goto a
	}
	mW = *(*int32)(unsafe.Add(a, uint32(b)+1704))
	if mW != 7 {
		goto ak
	}
	goto aj
a2:
	dh = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = dh
	di = 4645040803167600640
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = di
	jo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = jp
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = dh
	fN = Fn2629(m, b+592, b+576)
	a = m.M
	av = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	if base.I32_wrap_i64(av) != 7 {
		goto c4
	}
	ou = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	if base.I32_trunc_sat_f64_u(ou) == 0 {
		W = av
		goto L
	}
	if fN == 0 {
		W = av
		goto L
	}
c5:
	fO = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if fO < 6 {
		goto al
	}
	if fO&-129 == 67 {
		goto al
	}
	jq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = jr
	js = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = jt
	Fn1166(m, b+1696, b+560, b+544)
	a = m.M
	m0 = m.ExcPending
	if m0 != 0 {
		goto a
	}
al:
	ju = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = jv
	goto b
c4:
	if fN == 0 {
		bl = av
		goto a3
	}
	goto c5
cv:
	if fS&8 != 0 {
		aq = ak
		goto aa
	}
	jH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jH
	jI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = jI
	goto b
cr:
	fQ = g + m1 + b7*24 + 8
	goto cs
ct:
	fR = 12
	goto cu
cw:
	fU = ak<<3 + ak&-8 + 8
	goto cx
cy:
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = base.F64_convert_i32_u(fV)
	dj = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = dj
	jA = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = jA
	jB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = jC
	jD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = jD
	jE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = jE
	Fn1715(m, b+1696, b+704, b+688, b+672)
	a = m.M
	m5 = m.ExcPending
	if m5 != 0 {
		goto a
	}
	jF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = jG
	goto b
M:
	L = base.I32_trunc_sat_f64_u(d)
	fX = 2147483647
	if uint32(L) < uint32(fX) {
		goto c6
	}
	fY = fX
c7:
	e = *(*int32)(unsafe.Add(a, _consts[3]))
	dl = dk
	cx = g1
c8:
	b8 = base.I32_trunc_sat_f64_u(cx)
	if b8 == 0 {
		goto c
	}
	u = *(*int64)(unsafe.Add(a, uint32(z)))
	N = e + b8
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(N)+6)))
	if aY != 0 {
		goto c9
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = dl
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = cx
	m8 = *(*int32)(unsafe.Add(a, uint32(N)))
	b9 = m8 * 20
	al = *(*int32)(unsafe.Add(a, uint32(N)+12))
	fZ = b9 + al
	if base.I32_wrap_i64(u) != 5 {
		goto da
	}
	if b9 < 1 {
		goto c
	}
	aZ = al
db:
	f0 = e + aZ
	m9 = *(*int32)(unsafe.Add(a, uint32(f0+4)))
	if m9 != fY {
		goto dc
	}
	na = int32(*(*uint8)(unsafe.Add(a, uint32(f0+18))))
	if na&255 == 5 {
		O = aZ
		goto o
	}
dc:
	f1 = aZ + 20
	if f1 < fZ {
		aZ = f1
		goto db
	}
c:
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = dq
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = j4
	gy = base.I32_wrap_i64(dq)
	if gy == 7 {
		goto am
	}
	if gy != 33 {
		goto dd
	}
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = j5
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = j6
	Fn1164(m, b+1680, b+288)
	a = m.M
	nA = m.ExcPending
	if nA != 0 {
		goto a
	}
an:
	ka = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = ka
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = bm
	gA = base.I32_wrap_i64(bm)
	if gA == 7 {
		bo = bm
		goto ao
	}
	if gA != 33 {
		goto de
	}
	kb = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = kb
	kc = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = kc
	kd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = kd
	ke = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = kf
	kg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = kg
	kh = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = kh
	ki = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ki
	Fn1165(m, b+1696, b+256, b+240, b+224, b+208)
	a = m.M
	nE = m.ExcPending
	if nE != 0 {
		goto a
	}
	kj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kj
	kk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kk
	goto b
a5:
	jT = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = jT
	jU = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = jU
	Fn1162(m, b+1600, b+464)
	a = m.M
	m7 = m.ExcPending
	if m7 != 0 {
		goto a
	}
	jV = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	ox = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	dk = jV
	g1 = ox
	goto M
c6:
	fY = L
	goto c7
ap:
	ko = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = ko
	kp = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = kp
	nG = *(*int32)(unsafe.Add(a, _consts[73]))
	oA = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	gD = e + base.I32_trunc_sat_f64_u(oA)
	co = int32(*(*uint16)(unsafe.Add(a, uint32(gD)+6)))
	if co != 0 {
		goto df
	}
	gE = gD + 12
dg:
	nH = *(*int32)(unsafe.Add(a, uint32(gE)))
	if co != 0 {
		goto dh
	}
	gF = 20
di:
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(e+nH+ap*gF+16))))
	if gG&1 == 0 {
		goto dj
	}
	oB = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	gH = e + base.I32_trunc_sat_f64_u(oB)
	nI = *(*int32)(unsafe.Add(a, uint32(gH)+12))
	nJ = int32(*(*uint16)(unsafe.Add(a, uint32(gH)+6)))
	if nJ != 0 {
		goto dk
	}
	gI = ap*20 + 8
dl:
	gJ = *(*int32)(unsafe.Add(a, uint32(e+gI+nI)+4))
	if gJ != 0 {
		goto dm
	}
	kq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kq
	kr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kr
	goto b
y:
	ap = cn + -1
	goto ap
aq:
	if cm != 0 {
		cn = cm
		goto y
	}
	goto c
ar:
	if base.F64_lt(S, float64(0)) != 0 {
		goto dn
	}
	gw = 2147483647
do:
	if base.F64_ne(S, S) != 0 {
		goto dp
	}
	gx = gw
dq:
	cm = gx
	goto aq
c9:
	if base.I32_wrap_i64(u) != 5 {
		goto dr
	}
	gk = int32(*(*uint16)(unsafe.Add(a, uint32(N))))
	if gk == 0 {
		goto c
	}
	nq = 0
	nr = *(*int32)(unsafe.Add(a, _consts[73]))
	ns = *(*int32)(unsafe.Add(a, uint32(e+nr+aY*24)+8))
	a4 = e + 17 + ns
	cj = nq
ds:
	nt = *(*int32)(unsafe.Add(a, uint32(a4+-5)))
	if nt != L {
		goto dt
	}
	nu = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	if nu&255 == 5 {
		ap = cj
		goto ap
	}
dt:
	gl = cj + 1
	if gk != gl {
		a4 = a4 + 12
		cj = gl
		goto ds
	}
	goto c
o:
	if O == 0 {
		goto c
	}
	np = *(*int32)(unsafe.Add(a, uint32(N)+12))
	S = base.F64_add(base.F64_div(base.F64_convert_i32_s(O-np), float64(20)), float64(1))
	if base.F64_gt(S, float64(-2.147483649e+09)) == 0 {
		goto ar
	}
	if base.F64_lt(S, float64(2.147483648e+09)) == 0 {
		goto ar
	}
	cm = base.I32_trunc_sat_f64_s(S)
	goto aq
da:
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(N)+4)))
	if f2&8 != 0 {
		goto du
	}
	if b9 < 1 {
		goto c
	}
	am = al
dv:
	ca = e + am
	nb = *(*int32)(unsafe.Add(a, uint32(ca)))
	if nb != c {
		goto dw
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(ca+4)))
	if f3 == L {
		O = am
		goto o
	}
	dm = int64(*(*uint8)(unsafe.Add(a, uint32(ca+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_s(f3)
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = dm
	jW = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = jW
	jX = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = jX
	nc = Fn2629(m, b+368, b+352)
	a = m.M
	if nc != 0 {
		O = am
		goto o
	}
dw:
	f4 = am + 20
	if f4 < fZ {
		am = f4
		goto dv
	}
	goto c
du:
	if f2&32 == 0 {
		goto dx
	}
	jY = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = jY
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = jZ
	f5 = b + 1696
	nd = 0
	f6 = *(*int32)(unsafe.Add(a, _consts[3]))
	oy = *(*float64)(unsafe.Add(a, uint32(b+416)))
	a0 = f6 + base.I32_trunc_sat_f64_u(oy)
	ne = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	cb = f6 + ne
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(cb)+19)))
	a1 = cc & 31
	f7 = *(*int32)(unsafe.Add(a, uint32(a0)))
	f8 = int32(1) << (uint(cc) % 32)
	if f8 < 16 {
		a2 = nd
		goto as
	}
	if 15 < uint32(a1) {
		goto dy
	}
	at = base.F64_convert_i32_u(int32(5) << (uint(a1) % 32))
dz:
	if base.F64_gt(at, float64(-2.147483649e+09)) == 0 {
		goto at
	}
	if base.F64_lt(at, float64(2.147483648e+09)) == 0 {
		goto at
	}
	a2 = base.I32_trunc_sat_f64_s(at)
as:
	cd = int32(int64(cb) + int64(int32(20)<<(uint(cc)%32)))
	if a2 == 0 {
		goto dA
	}
	base.MemoryFill(m, cd, int32(0), a2)
dA:
	if f7 < 1 {
		goto dB
	}
	a3 = 0
dC:
	ng = *(*int32)(unsafe.Add(a, uint32(cb+a3*20)))
	f9 = ng
dD:
	an = f9 & int32(int64(int32(2)<<(uint(a1)%32))+int64(int32(-1)))
	if f8 < 32769 {
		goto dE
	}
	ga = 2
	gb = cd + int32(uint32(an)>>(uint(ga)%32))*20 + an<<(uint(ga)%32)&12
	nh = *(*int32)(unsafe.Add(a, uint32(gb)))
	if nh != 0 {
		goto au
	}
	gc = a3 + 1
	*(*int32)(unsafe.Add(a, uint32(gb))) = gc
	ce = gc
dF:
	if ce != f7 {
		a3 = ce
		goto dC
	}
dB:
	dn = 0
	*(*int64)(unsafe.Add(a, uint32(f5))) = dn
	*(*int64)(unsafe.Add(a, uint32(f5)+8)) = dn
	nj = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+4)))
	nk = nj & 223
	*(*uint8)(unsafe.Add(a, uint32(a0)+4)) = uint8(nk)
dx:
	gf = e + al
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(gf)+19)))
	gg = int32(int64(gf) + int64(int32(20)<<(uint(cf)%32)))
	gh = c
dG:
	ao = gh & int32(int64(int32(2)<<(uint(cf)%32))+int64(int32(-1)))
	if int32(1)<<(uint(cf)%32) < 32769 {
		goto dH
	}
	gi = 2
	nl = *(*int32)(unsafe.Add(a, uint32(gg+int32(uint32(ao)>>(uint(gi)%32))*20+ao<<(uint(gi)%32)&12)))
	cg = nl
dI:
	if cg == 0 {
		goto c
	}
	ch = al + -20 + cg*20
	ci = e + ch
	nn = *(*int32)(unsafe.Add(a, uint32(ci)))
	if nn != c {
		goto dJ
	}
	gj = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	if gj == L {
		O = ch
		goto o
	}
	do = int64(*(*uint8)(unsafe.Add(a, uint32(ci)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_s(gj)
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = do
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = j0
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = j1
	no = Fn2629(m, b+400, b+384)
	a = m.M
	if no != 0 {
		O = ch
		goto o
	}
dJ:
	gh = ao + 1
	goto dG
at:
	nf = Fn2525(m, at)
	a = m.M
	a2 = nf
	goto as
dy:
	at = base.F64_convert_i32_s(int32(10) << (uint(a1) % 32))
	goto dz
dK:
	ge = a3 + 1
	*(*uint16)(unsafe.Add(a, uint32(gd))) = uint16(ge)
	ce = ge
	goto dF
au:
	f9 = an + 1
	goto dD
dE:
	gd = cd + an>>3*20 + an<<1&14
	ni = int32(*(*uint16)(unsafe.Add(a, uint32(gd))))
	if ni == 0 {
		goto dK
	}
	goto au
dH:
	nm = int32(*(*uint16)(unsafe.Add(a, uint32(gg+ao>>3*20+ao<<1&14))))
	cg = nm
	goto dI
dr:
	if aY == 1 {
		goto c
	}
	gm = *(*int32)(unsafe.Add(a, _consts[73]))
	gn = aY * 24
	gp = gm + gn
	gq = e + gp
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(gq)+6)))
	if 11 < uint32(a5) {
		goto dL
	}
	if a5 == 0 {
		goto c
	}
	nv = *(*int32)(unsafe.Add(a, uint32(gq)+8))
	ck = e + nv + 8
	cl = 0
dM:
	nw = *(*int32)(unsafe.Add(a, uint32(ck)))
	if nw == c {
		goto dN
	}
	gr = cl + 1
	if a5 != gr {
		ck = ck + 12
		cl = gr
		goto dM
	}
	goto c
av:
	ny = *(*int32)(unsafe.Add(a, uint32(e+gt+gn)+8))
	gu = e + ny + a6*12
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	if gv == L {
		cn = a6
		goto y
	}
	dp = int64(*(*uint8)(unsafe.Add(a, uint32(gu+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_s(gv)
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = dp
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = j2
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = j3
	nz = Fn2629(m, b+448, b+432)
	a = m.M
	if nz == 0 {
		goto c
	}
	cn = a6
	goto y
dN:
	a6 = cl + 1
	gt = gm
	goto av
dL:
	gs = Fn1618(m, gp, a5, c)
	a = m.M
	if gs == 0 {
		goto c
	}
	nx = *(*int32)(unsafe.Add(a, _consts[73]))
	a6 = gs
	gt = nx
	goto av
dn:
	gw = -2147483648
	goto do
dp:
	gx = 0
	goto dq
am:
	oz = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	gz = e + base.I32_trunc_sat_f64_u(oz)
	j9 = int64(*(*uint8)(unsafe.Add(a, uint32(gz)+5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = j9
	nD = *(*int32)(unsafe.Add(a, uint32(gz)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = base.F64_convert_i32_s(nD)
	goto an
dd:
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = j7
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = j8
	Fn1162(m, b+1696, b+272)
	a = m.M
	nB = m.ExcPending
	if nB != 0 {
		goto a
	}
	nC = *(*int32)(unsafe.Add(a, uint32(b)+1704))
	if nC == 7 {
		goto am
	}
	dr = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = dr
	goto an
ao:
	g2 = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	gB = base.I32_trunc_sat_f64_u(g2)
	if gB == b8 {
		goto j
	}
	gC = 0
	if base.B2i32(bo == 7)&base.B2i32(gB == gC) == gC {
		dl = bo
		cx = g2
		goto c8
	}
	goto j
de:
	kl = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = kl
	km = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = km
	Fn1162(m, b+1696, b+192)
	a = m.M
	nF = m.ExcPending
	if nF != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = bn
	kn = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = kn
	if bn == 0 {
		goto j
	}
	bo = bn
	goto ao
dj:
	if gG&8 != 0 {
		goto j
	}
	kz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kz
	kA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kA
	goto b
df:
	gE = e + nG + co*24 + 8
	goto dg
dh:
	gF = 12
	goto di
dk:
	gI = ap<<3 + ap&-8 + 8
	goto dl
dm:
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = base.F64_convert_i32_u(gJ)
	ds = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ds
	ks = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ks
	kt = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = kt
	ku = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ku
	kv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = kv
	kw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = kw
	Fn1715(m, b+1696, b+336, b+320, b+304)
	a = m.M
	nK = m.ExcPending
	if nK != 0 {
		goto a
	}
	kx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kx
	ky = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ky
	goto b
ac:
	kK = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = kK
	kL = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = kL
	kM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = kM
	kN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = kN
	nR = Fn1547(m, b+128, b+112, c, 14)
	a = m.M
	nS = m.ExcPending
	if nS != 0 {
		goto a
	}
	aq = nR
	goto aa
ab:
	nP = *(*int32)(unsafe.Add(a, _consts[3]))
	oC = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	nQ = int32(*(*uint8)(unsafe.Add(a, uint32(nP+base.I32_trunc_sat_f64_u(oC))+4)))
	ba = base.F64_convert_i32_u(nQ & 1)
	goto x
cp:
	kG = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = kG
	kH = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = kH
	Fn1162(m, b+1680, b+144)
	a = m.M
	nN = m.ExcPending
	if nN != 0 {
		goto a
	}
	nO = *(*int32)(unsafe.Add(a, uint32(b)+1688))
	if nO != 7 {
		goto ac
	}
	goto ab
cq:
	if base.B2i32(du == 0) != 0 {
		ba = base.F64_convert_i32_u(int32(1))
		goto x
	}
	kE = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = kE
	kF = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = kF
	nM = Fn2522(m, b+160)
	a = m.M
	ba = base.F64_convert_i32_u(base.B2i32(nM == 0))
	goto x
cj:
	gO = cp + gM
	gP = aq << 3
	*(*float64)(unsafe.Add(a, uint32(gO+gP+aq&-8+8))) = g5
	*(*uint8)(unsafe.Add(a, uint32(gO+aq+gP&-64))) = uint8(bp)
	goto ck
aw:
	*(*uint8)(unsafe.Add(a, uint32(gT))) = uint8(nU)
	goto g
co:
	if q&8191 != 0 {
		goto g
	}
	goto aw
cn:
	n2 = 0
	n3 = *(*int32)(unsafe.Add(a, _consts[76]))
	cr = n3 + cq*12
	n4 = int32(*(*uint8)(unsafe.Add(a, uint32(cr)+2)))
	if n4&8 == n2 {
		gV = cq
		goto dO
	}
	n5 = *(*int32)(unsafe.Add(a, uint32(cr)+8))
	gV = n5
dO:
	n6 = int32(*(*uint16)(unsafe.Add(a, uint32(cr))))
	n7 = base.I32_rem_u_s(q-gV<<13, n6)
	if n7 == 0 {
		goto aw
	}
	goto g
	goto g
}
func Fn1222(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, wR, wS, b, c, aB, fr, d, wT, bI, jf, wU, wV, jg, fs, wW int32
	var jh, t, wX, ji, dB, ft, aC, wY, wZ, w0, w1, w2, w3, w4, bJ, jj int32
	var fu, w5, jk, jl, w6, w7, w8, jm, jn, jo, jp, fv, w9, jq, u, xa int32
	var jr, dC, fw, aD, xb, xc, xd, xe, xf, xg, xh, bK, js, fx, xi, jt int32
	var ju, xj, xk, xl, xm, jv, xn, xo, jw, fy, xp, jx, v, xq, jy, dD int32
	var fz, aE, xr, xs, xt, xu, xv, xw, xx, bL, jz, fA, xy, jA, jB, xz int32
	var xA, xB, xC, jC, jD, jE, fB, xD, jF, w, xE, jG, dE, fC, aF, xF int32
	var xG, xH, xI, xJ, xK, xL, bM, jH, fD, xM, jI, jJ, xN, xO, jK, jL int32
	var xP, xQ, jM, fE, xR, jN, x, xS, jO, dF, fF, aG, xT, xU, xV, xW int32
	var xX, xY, xZ, bN, jP, fG, x0, jQ, jR, x1, x2, x3, x4, jS, jT, jU int32
	var fH, x5, jV, y, x6, jW, dG, fI, aH, x7, x8, x9, ya, yb, yc, yd int32
	var bO, jX, fJ, ye, jY, jZ, yf, yg, yh, yi, fK, dH, dI, j0, yj, yk int32
	var j1, fL, yl, j2, z, ym, j3, dJ, fM, aI, yn, yo, yp, yq, yr, ys int32
	var yt, bP, j4, fN, yu, j5, j6, yv, yw, yx, yy, yz, dK, j7, fO, j8 int32
	var yA, yB, j9, ka, yC, kb, kc, yD, yE, yF, kd, fP, ke, yG, yH, yI int32
	var kf, yJ, yK, yL, kg, fQ, kh, ki, yM, kj, yN, yO, yP, kk, fR, kl int32
	var km, yQ, dL, kn, yR, ko, yS, yT, kp, fS, yU, kq, A, yV, kr, dM int32
	var fT, aJ, yW, yX, yY, yZ, y0, y1, y2, bQ, ks, fU, y3, kt, ku, y4 int32
	var y5, y6, y7, kv, fV, kw, kx, fW, y8, ky, B, y9, kz, dN, fX, aK int32
	var za, zb, zc, zd, ze, zf, zg, bR, kA, fY, zh, kB, kC, zi, zj, dO int32
	var zk, dP, kD, kE, kF, kG, zl, bS, kH, kI, kJ, kK, zm, kL, zn, kM int32
	var fZ, zo, kN, f0, kO, zp, zq, kP, f1, zr, kQ, C, zs, kR, dQ, f2 int32
	var aL, zt, zu, zv, zw, zx, zy, zz, bT, kS, f3, zA, kT, kU, zB, zC int32
	var zD, zE, zF, kV, zG, zH, kW, f4, zI, kX, D, zJ, kY, dR, f5, aM int32
	var zK, zL, zM, zN, zO, zP, zQ, bU, kZ, f6, zR, k0, k1, zS, zT, zU int32
	var zV, zW, k2, k3, k4, k5, k6, zX, zY, k7, f7, zZ, k8, E, z0, k9 int32
	var dS, f8, aN, z1, z2, z3, z4, z5, z6, z7, bV, la, f9, z8, lb, lc int32
	var z9, Aa, Ab, Ac, dT, Ad, ld, le, aO, ga, Ae, Af, Ag, lf, Ah, lg int32
	var Ai, Aj, lh, Ak, li, gb, Al, lj, F, Am, lk, dU, gc, aP, An, Ao int32
	var Ap, Aq, Ar, As, At, bW, ll, gd, Au, lm, ln, Av, Aw, Ax, lo, Ay int32
	var Az, aQ, ge, lp, lq, lr, ls, AA, AB, lt, gf, AC, lu, G, AD, lv int32
	var dV, gg, aR, AE, AF, AG, AH, AI, AJ, AK, bX, lw, gh, AL, lx, ly int32
	var AM, AN, lz, AO, bY, lA, aS, AP, AQ, AR, lB, AS, lC, lD, lE, lF int32
	var AT, AU, lG, gi, AV, lH, H, AW, lI, dW, gj, aT, AX, AY, AZ, A0 int32
	var A1, A2, A3, bZ, lJ, gk, A4, lK, lL, A5, A6, lM, lN, A7, lO, gl int32
	var A8, A9, lP, Ba, Bb, lQ, gm, Bc, lR, I, Bd, lS, dX, gn, aU, Be int32
	var Bf, Bg, Bh, Bi, Bj, Bk, b0, lT, gp, Bl, lU, lV, Bm, Bn, Bo, lW int32
	var Bp, lX, lY, lZ, gq, Bq, l3, J, Br, l4, dY, gr, aV, Bs, Bt, Bu int32
	var Bv, Bw, Bx, By, b1, l5, gs, Bz, l6, l7, BA, BB, l8, l9, ma, BC int32
	var BD, mb, gt, BE, mc, K, BF, md, dZ, gu, aW, BG, BH, BI, BJ, BK int32
	var BL, BM, b2, me, gv, BN, mf, mg, BO, BP, BQ, BR, mh, mi, mj, gw int32
	var BS, mk, L, BT, ml, d0, gx, aX, BU, BV, BW, BX, BY, BZ, B0, b3 int32
	var mm, gy, B1, mn, mo, B2, B3, mp, mq, B4, mr, gz, B5, ms, N, B6 int32
	var mt, d1, gA, aY, B7, B8, B9, Ca, Cb, Cc, Cd, b4, mu, gB, Ce, mv int32
	var mw, Cf, Cg, Ch, Ci, mx, Cj, my, Ck, Cl, mz, gC, Cm, mA, O, Cn int32
	var mB, d2, gD, aZ, Co, Cp, Cq, Cr, Cs, Ct, Cu, b5, mC, gE, Cv, mD int32
	var mE, Cw, Cx, Cy, Cz, mF, mG, mH, gF, CA, mI, P, CB, mJ, d3, gG int32
	var a0, CC, CD, CE, CF, CG, CH, CI, b6, mK, gH, CJ, mL, mM, CK, CL int32
	var mN, mO, CM, mP, gI, CN, mQ, Q, CO, mR, d4, gJ, a1, CP, CQ, CR int32
	var CS, CT, CU, CV, b7, mS, gK, CW, mT, mU, CX, CY, CZ, mV, C0, C1 int32
	var mW, C2, mX, C3, mY, mZ, d5, m0, C4, C5, m1, gL, C6, m2, R, C7 int32
	var m3, d6, gM, a2, C8, C9, Da, Db, Dc, Dd, De, b8, m4, gN, Df, m5 int32
	var m6, Dg, Dh, Di, Dj, m7, m8, m9, gO, Dk, na, S, Dl, nb, d7, gP int32
	var a3, Dm, Dn, Do, Dp, Dq, Dr, Ds, b9, nc, gQ, Dt, nd, ne, Du, Dv int32
	var Dw, nf, Dx, ng, nh, ni, gR, Dy, nj, T, Dz, nk, d8, gS, a4, DA int32
	var DB, DC, DD, DE, DF, DG, ca, nl, gT, DH, nm, nn, DI, DJ, DK, gU int32
	var no, DL, np, d9, nq, DM, nr, gV, DN, ns, U, DO, nt, ea, gW, a5 int32
	var DP, DQ, DR, DS, DT, DU, DV, cb, nu, gX, DW, nv, nw, DX, DY, DZ int32
	var D0, nx, D1, ny, D2, D3, nz, gY, D4, nA, V, D5, nB, eb, gZ, a6 int32
	var D6, D7, D8, D9, Ea, Eb, Ec, cc, nC, g0, Ed, nD, nE, Ee, Ef, Eg int32
	var Eh, Ei, nF, nG, ec, Ej, Ek, El, Em, nH, En, nI, nJ, cd, ed, nK int32
	var ee, g1, nL, g2, Eo, nM, Ep, nN, nO, ef, nP, Eq, Er, nQ, g3, Es int32
	var nR, W, Et, nS, eg, g4, a7, Eu, Ev, Ew, Ex, Ey, Ez, EA, ce, nT int32
	var g5, EB, nU, nV, EC, ED, EE, EF, g6, nW, nX, g7, EG, nY, X, EH int32
	var nZ, eh, g8, a8, EI, EJ, EK, EL, EM, EN, EO, cf, n0, g9, EP, n1 int32
	var n2, EQ, ER, ES, ET, n3, n4, ei, n5, EU, n6, ha, EV, n7, Y, EW int32
	var n8, ej, hb, a9, EX, EY, EZ, E0, E1, E2, E3, cg, n9, hc, E4, oa int32
	var ob, E5, E6, E7, E8, E9, oc, Fa, Fb, od, hd, Fc, oe, Z, Fd, of int32
	var ek, he, ba, Fe, Ff, Fg, Fh, Fi, Fj, Fk, ch, og, hf, Fl, oh, oi int32
	var Fm, Fn, Fo, Fp, Fq, oj, el, ok, Fr, ol, hg, Fs, om, aa, Ft, on int32
	var em, hh, bb, Fu, Fv, Fw, Fx, Fy, Fz, FA, ci, oo, hi, FB, op, oq int32
	var FC, FD, FE, FF, or, os, en, FG, FH, FI, ot, ou, FJ, ov, ow, eo int32
	var FK, FL, FM, ox, hj, FN, oy, oz, oA, hk, cj, oB, oC, ep, eq, hl int32
	var hm, oD, hn, ck, oE, oF, er, FO, FP, FQ, ho, oG, oH, oI, oJ, oK int32
	var oL, oM, FR, oN, oO, FS, es, hp, bc, oP, FT, FU, oQ, ab, et, k int32
	var o, hq, oR, eu, FV, FW, oS, FX, oT, oU, FY, FZ, oV, ev, oW, F0 int32
	var F1, F2, oX, hr, oY, F3, F4, F5, oZ, F6, F7, o0, hs, o1, F8, F9 int32
	var Ga, o2, Gb, Gc, o3, ht, o4, o5, Gd, o6, o7, o8, o9, Ge, Gf, pa int32
	var hu, pb, pc, Gg, pd, Gh, Gi, pe, hv, pf, pg, Gj, ph, pi, Gk, Gl int32
	var Gm, pj, hw, pk, Gn, Go, Gp, pl, Gq, pm, Gr, Gs, Gt, pn, hx, po int32
	var Gu, Gv, Gw, pp, Gx, Gy, Gz, pq, hy, pr, GA, GB, GC, ps, GD, GE int32
	var GF, pt, hz, pu, GG, GH, GI, ew, pv, GJ, GK, pw, hA, GL, px, ac int32
	var GM, py, ex, hB, bd, GN, GO, GP, GQ, GR, GS, GT, cl, pz, hC, GU int32
	var pA, pB, GV, GW, GX, pC, pD, pE, hD, GY, pF, ad, GZ, pG, ey, hE int32
	var be, G1, G2, G3, G4, G5, G6, G7, cm, pH, hF, G8, pI, pJ, G9, Ha int32
	var pK, pL, pM, pN, pO, Hb, Hc, pP, hG, Hd, pQ, ae, He, pR, ez, hH int32
	var bf, Hf, Hg, Hh, Hi, Hj, Hk, Hl, cn, pS, hI, Hm, pT, pU, Hn, Ho int32
	var pV, hJ, pW, Hp, Hq, Hr, pX, hK, pY, pZ, Hs, Ht, p0, hL, hM, p1 int32
	var Hu, p2, Hv, Hw, p3, hN, Hx, p4, af, Hy, p5, eA, hO, bg, Hz, HA int32
	var HB, HC, HD, HE, HF, co, p6, hP, HG, p7, p8, HH, HI, eB, HJ, eC int32
	var p9, qa, qb, qc, HK, cp, qd, qe, qf, qg, HL, qh, HM, qi, hQ, HN int32
	var qj, hR, HO, eD, qk, HP, ql, qm, l, eE, HQ, eF, q, eG, HR, qn int32
	var HS, HT, HU, qo, qp, hS, hT, qq, eH, qr, HV, qs, hU, qt, HW, qu int32
	var qv, hV, qw, qx, qy, HX, HY, qz, qA, qB, bh, r, qC, HZ, H0, H1 int32
	var qD, hW, qE, H2, H3, H4, qF, H5, H6, H7, qG, hX, qH, H8, H9, Ia int32
	var qI, Ib, Ic, qJ, e, Id, hY, qK, qL, Ie, If, Ig, qM, Ih, Ii, qN int32
	var f, Ij, hZ, qO, qP, Ik, Il, Im, qQ, In, Io, h0, Ip, qR, h1, Iq int32
	var Ir, Is, qS, It, Iu, Iv, qT, h2, qU, Iw, Ix, Iy, qV, qW, Iz, IA int32
	var qX, h3, qY, qZ, IB, q0, IC, ID, IE, q1, h4, q2, q3, IF, IG, IH int32
	var II, h5, IJ, eI, p, IK, q4, IL, q5, q6, ag, q7, IM, IN, q8, h6 int32
	var IO, q9, ah, IP, ra, eJ, h7, bi, IQ, IR, IS, IT, IU, IV, IW, cq int32
	var rb, h8, IX, rc, rd, IY, IZ, I0, I1, re, rf, rg, h9, I2, rh, ai int32
	var I3, ri, eK, ia, bj, I4, I5, I6, I7, I8, I9, Ja, cr, rj, ib, Jb int32
	var rk, rl, Jc, Jd, rm, rn, ro, eL, Je, Jf, Jg, rp, Jh, Ji, rq, ic int32
	var Jj, rr, aj, Jk, rs, eM, id, bk, Jl, Jm, Jn, Jo, Jp, Jq, Jr, cs int32
	var rt, ie, Js, ru, rv, Jt, Ju, Jv, Jw, rw, rx, ry, ig, Jx, rz, ak int32
	var Jy, rA, eN, ih, bl, Jz, JA, JB, JC, JD, JE, JF, ct, rB, ii, JG int32
	var rC, rD, JH, JI, rE, rF, JJ, rG, ij, JK, rH, al, JL, rI, eO, ik int32
	var bm, JM, JN, JO, JP, JQ, JR, JS, cu, rJ, il, JT, rK, rL, JU, JV int32
	var JW, rM, JX, rN, rO, rP, im, JY, rQ, am, JZ, rR, eP, in, bn, J0 int32
	var J1, J2, J3, J4, J5, J6, cv, rS, io, J7, rT, rU, J8, J9, rV, rW int32
	var rX, rY, rZ, r0, r1, Ka, Kb, r2, ip, Kc, r3, an, Kd, r4, eQ, iq int32
	var bo, Ke, Kf, Kg, Kh, Ki, Kj, Kk, cw, r5, ir, Kl, r6, r7, Km, Kn int32
	var r8, r9, eR, sa, Ko, sb, is, Kp, sc, ao, Kq, sd, eS, it, bp, Kr int32
	var Ks, Kt, Ku, Kv, Kw, Kx, cx, se, iu, Ky, sf, sg, Kz, KA, KB, KC int32
	var KD, sh, KE, KF, KG, si, iv, sj, KH, KI, KJ, sk, KK, KL, sl, iw int32
	var sm, sn, KM, so, KN, KO, KP, sp, ix, sq, KQ, KR, KS, sr, KT, KU int32
	var ss, g, KV, iy, st, su, KW, KX, KY, sv, KZ, K0, K1, sw, iz, sx int32
	var K2, K3, K4, sy, K5, K6, sz, iA, sA, sB, K7, sC, K8, K9, sD, h int32
	var La, iB, sE, sF, Lb, Lc, Ld, sG, Le, Lf, sH, iC, Lg, sI, ap, Lh int32
	var sJ, eT, iD, bq, Li, Lj, Lk, Ll, Lm, Ln, Lo, cy, sK, iE, Lp, sL int32
	var sM, Lq, Lr, Ls, Lt, sN, sO, sP, iF, Lu, sQ, aq, Lv, sR, eU, iG int32
	var br, Lw, Lx, Ly, Lz, LA, LB, LC, cz, sS, iH, LD, sT, sU, LE, LF int32
	var sV, sW, sX, LG, sY, iI, LH, sZ, ar, LI, s0, eV, iJ, bs, LJ, LK int32
	var LL, LM, LN, LO, LP, cA, s1, iK, LQ, s2, s3, LR, LS, s4, LT, LU int32
	var s5, LV, LW, s6, iL, LX, s7, as, LY, s8, eW, iM, bt, LZ, L0, L4 int32
	var Ma, Mb, Mc, Md, cB, s9, iN, Me, ta, tb, Mf, Mg, Mh, Mi, tc, td int32
	var te, iO, Mj, tf, at, Mk, tg, eX, iP, bu, Ml, Mm, Mn, Mo, Mp, Mq int32
	var Mr, cC, th, iQ, Ms, ti, tj, Mt, Mu, tk, tl, Mv, tm, iR, Mw, tn int32
	var au, Mx, to, eY, iS, bv, My, Mz, MA, MB, MC, MD, ME, cD, tp, iT int32
	var MF, tq, tr, MG, MH, MI, MJ, ts, tt, tu, iU, MK, tv, av, ML, tw int32
	var eZ, iV, bw, MM, MN, MO, MP, MQ, MR, MS, cE, tx, iW, MT, ty, tz int32
	var MU, MV, tA, tB, tC, MW, tD, iX, MX, tE, aw, MY, tF, e0, iY, bx int32
	var MZ, M0, M1, M2, M3, M4, M5, cF, tG, iZ, M6, tH, tI, M7, M8, tJ int32
	var tK, tL, M9, tM, e1, tN, Na, tO, i0, Nb, tP, ax, Nc, tQ, e2, i1 int32
	var by, Nd, Ne, Nf, Ng, Nh, Ni, Nj, cG, tR, i2, Nk, tS, tT, Nl, Nm int32
	var Nn, No, tU, Np, Nq, Nr, tV, i3, tW, Ns, Nt, Nu, tX, Nv, Nw, tY int32
	var i4, tZ, t0, Nx, t1, t2, Ny, Nz, t3, i, NA, i5, t4, t5, NB, NC int32
	var ND, t6, t7, e3, NE, NF, NG, NH, NI int32
	var s, t8, t9, ua, ub, uc, ud, ue, uf, ug, uh, ui, uj, e4, uk, ul int64
	var e5, NJ, NK, um, bz, un, NL, NM, NN, uo, up, bA, uq, NO, NP, NQ int64
	var ur, us, ut, uu, uv, uw, ux, uy, uz, uA, uB, uC, uD, uE, e6, NR int64
	var NS, uF, uG, uH, NT, e7, NU, NV, NW, NX, uI, uJ, uK, uL, uM, uN int64
	var e8, NY, NZ, uO, uP, e9, N0, N1, uQ, uR, N2, fa, N3, N4, N5, N6 int64
	var uS, N7, fb, N8, N9, Oa, Ob, uT, uU, uV, uW, uX, uY, uZ, u0, u1 int64
	var u2, u3, u4, u5, u6, fc, u7, u8, u9, va, fd, Oc, Od, vb, fe, Oe int64
	var Of, vc, vd, ve, vf, vg, vh, vi, vj, vk, vl, Og, ff, Oh, Oi, Oj int64
	var Ok, vm, vn, vo, vp, vq, fg, Ol, Om, vr, vs, vt, vu, fh, On, Oo int64
	var vv, vw, vx, fi, Op, Oq, vy, vz, vA, vB, vC, vD, vE, vF, vG, fj int64
	var Or, Os, vH, vI, vJ, fk, Ot, Ou, vK, vL, Ov, fl, Ow, Ox, Oy, Oz int64
	var vM, vN, vO int64
	var OA, cH, vP, OB, cI, vQ, OC, cJ, vR, OD, cK, vS, OE, cL, vT, OF float64
	var cM, vU, OG, cN, vV, OH, OI, OJ, OK, OL, OM, ON, OO, cO, vW, OP float64
	var cP, vX, OQ, OR, i6, OS, vY, vZ, cQ, v0, OT, cR, v1, OU, v2, bB float64
	var cS, v3, OV, OW, i7, i8, OX, bC, OY, cT, v4, OZ, i9, cU, v5, O0 float64
	var fm, ja, O1, n, cV, v6, O2, v7, cW, v8, O3, cX, v9, O4, cY, wa float64
	var O5, cZ, wb, O6, c0, wc, O7, O8, c1, wd, O9, c2, we, Pa, c3, wf float64
	var Pb, Pc, bD, c4, wg, Pd, c5, wh, Pe, c6, wi, Pf, Pg, fn, c7, wj float64
	var Ph, Pi, c8, wk, Pj, Pk, Pl, bE, Pm, wl, Pn, Po, bF, c9, wm, Pp float64
	var da, wn, Pq, Pr, fo, db, wo, Ps, dc, wp, Pt, Pu, dd, wq, Pv, Pw float64
	var Px, fp, Py, Pz, PA, PB, PC, PD, PE, PF, ay, PG, PH, PI, PJ, PK float64
	var PL, PM, de, wr, PN, df, ws, PO, az, dg, wt, PP, PQ, PR, PS, PT float64
	var dh, wu, PU, PV, jb, PW, wv, ww, PX, bG, PY, PZ, P0, di, P1, P2 float64
	var P3, P4, P5, P6, P7, P8, P9, Qa, Qb, dj, wx, jc, fq, Qc, bH, dk float64
	var wy, Qd, dl, wz, Qe, Qf, jd, dm, wA, Qg, dn, wB, Qh, do, wC, Qi float64
	var dp, wD, Qj, wE, wF, aA, dq, wG, Qk, Ql, dr, wH, Qm, Qn, Qo, Qp float64
	var Qq, Qr, Qs, Qt, Qu, Qv, ds, wI, Qw, dt, wJ, Qx, du, wK, Qy, dv float64
	var wL, Qz, dw, wM, QA, dx, wN, QB, dy, wO, QC, dz, wP, QD, QE, dA float64
	var wQ, QF, QG, QH, QI, QJ, QK, je float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = wR, wU, w6, w7, xj, xk, xn, xz, xA, xN, xO, xP, x1, x2, yf, yg
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = yj, yv, yw, yE, yJ, yN, yS, y4, y5, zi, zj, zp, zB, zC, zG, zS
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = zT, zX, z9, Aa, Ai, Av, Aw, Ay, AA, AM, AT, A5, A6, Ba, Bm, Bn
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Bp, BA, BB, BC, BO, BP, B2, B3, Cf, Cg, Ck, Cw, Cx, CK, CL, CX
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = CY, C4, Dg, Dh, Du, Dv, DI, DJ, DX, D2, Ee, Ef, Eq, EC, ED, EQ
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ER, E5, Fa, Fm, Fn, FC, F1, F6, Gb, Ge, Gh, Gl, Gs, Gy, GE, GJ
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = GV, GW, G9, Ha, Hb, Hn, Hp, Ht, Hv, HH, HI, HQ, H0, H5, In, Iu
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Iz, ID, II, IJ, IM, IY, IZ, Jc, Jd, Jh, Jt, Ju, JH, JI, JU, JV
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = J8, J9, Ka, Km, Kn, Kz, KF, KK, KN, K0, K5, Le, Lq, Lr, LE, LF
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = LR, LS, LV, Mf, Mg, Mt, Mu, MG, MH, MU, MV, M7, M8, M9, Nl, Nq
	_ = Nv
	j = l2
	wR = 0
	s = 0
	wS = m.G0
	b = wS - 864
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = s
	c = *(*int32)(unsafe.Add(a, _consts[3]))
	aB = c + l1*24
	OA = *(*float64)(unsafe.Add(a, _consts[77]))
	fr = base.I32_trunc_sat_f64_u(OA)
	d = aB + fr
	wT = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch wT {
	case 0:
		goto a
	case 1:
		goto cy
	case 2:
		goto cz
	case 3:
		goto cA
	case 4:
		goto cB
	case 5:
		goto cC
	case 6:
		goto cD
	case 7:
		goto cE
	case 8:
		goto cF
	case 9:
		goto cG
	default:
	}
	FS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	es = *(*int32)(unsafe.Add(a, uint32(d)+12))
	hp = c + es*24
	bc = hp + fr
	oP = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	switch oP + -1 {
	case 0:
		goto cH
	case 1:
		goto cI
	case 2:
		ab = oP
		goto i
	default:
	}
	ab = 0
i:
	et = FS & 1
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	o = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ab == 0 {
		goto h
	}
	if et == 0 {
		goto h
	}
	if 65534 < k {
		goto h
	}
	if 65534 < o {
		goto h
	}
	if ab != 2 {
		goto cJ
	}
	hq = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	oR = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	switch oR + -1 {
	case 0:
		goto cK
	case 1:
		goto cL
	default:
	}
e:
	pl = 0
	PJ = *(*float64)(unsafe.Add(a, _consts[78]))
	Gq = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(PJ)+(oR+hq)<<3+-4)))
	if 255 < Gq {
		goto cM
	}
	pm = b + 848
	Gr = 8
	Gs = 0
	Gt = m.G0
	pn = 16
	hx = Gt - pn
	m.G0 = hx
	po = 1
	Fn1042(m, hx, po)
	a = m.M
	Gu = *(*int32)(unsafe.Add(a, _consts[3]))
	PK = *(*float64)(unsafe.Add(a, _consts[79]))
	Gv = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*uint8)(unsafe.Add(a, uint32(Gu+base.I32_trunc_sat_f64_u(PK)+Gv))) = uint8(Gr)
	uZ = 0
	*(*int64)(unsafe.Add(a, uint32(pm))) = uZ
	*(*int64)(unsafe.Add(a, uint32(pm)+8)) = uZ
	Gw = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = Gw + po
	m.G0 = hx + pn
	ew = pl
j:
	pv = b + 848
	GJ = 0
	GK = *(*int32)(unsafe.Add(a, _consts[80]))
	pw = GK + 1
	hA = *(*int32)(unsafe.Add(a, _consts[81]))
	if pw <= hA {
		goto cN
	}
	if hA != 0 {
		goto cO
	}
	de = float64(4096)
cP:
	if base.F64_gt(de, float64(-2.147483649e+09)) == 0 {
		goto ao
	}
	if base.F64_lt(de, float64(2.147483648e+09)) == 0 {
		goto ao
	}
	px = base.I32_trunc_sat_f64_s(de)
cQ:
	ac = px
cR:
	if ac < pw {
		ac = ac << 1
		goto cR
	}
	if uint32(ac) < 8193 {
		goto cS
	}
	GM = Fn2538(m, ac, 0)
	a = m.M
	cl = GM
k:
	pz = 2147483647
	if uint32(cl) < uint32(pz) {
		goto cT
	}
	hC = pz
cU:
	wr = *(*float64)(unsafe.Add(a, _consts[79]))
	if base.F64_eq(wr, float64(0)) != 0 {
		goto ap
	}
	GU = 0
	pA = *(*int32)(unsafe.Add(a, _consts[80]))
	if pA == GU {
		goto ap
	}
	pB = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryCopy(m, pB+hC, pB+base.I32_trunc_sat_f64_u(wr), pA)
ap:
	*(*int64)(unsafe.Add(a, _consts[82])) = 195
	GV = 0
	*(*float64)(unsafe.Add(a, _consts[79])) = base.F64_convert_i32_u(hC)
	*(*int32)(unsafe.Add(a, _consts[81])) = ac
cN:
	u2 = 0
	*(*int64)(unsafe.Add(a, uint32(pv)+8)) = u2
	*(*int64)(unsafe.Add(a, uint32(pv))) = u2
	GW = 0
	PN = *(*float64)(unsafe.Add(a, _consts[79]))
	GX = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(PN)+GX))) = uint8(j)
	pC = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = pC + 1
	pD = b + 848
	pE = pC + 3
	hD = *(*int32)(unsafe.Add(a, _consts[81]))
	if pE <= hD {
		goto cV
	}
	if hD != 0 {
		goto cW
	}
	df = float64(4096)
cX:
	if base.F64_gt(df, float64(-2.147483649e+09)) == 0 {
		goto aq
	}
	if base.F64_lt(df, float64(2.147483648e+09)) == 0 {
		goto aq
	}
	pF = base.I32_trunc_sat_f64_s(df)
cY:
	ad = pF
cZ:
	if ad < pE {
		ad = ad << 1
		goto cZ
	}
	if uint32(ad) < 8193 {
		goto c0
	}
	GZ = Fn2538(m, ad, 0)
	a = m.M
	cm = GZ
l:
	pH = 2147483647
	if uint32(cm) < uint32(pH) {
		goto c1
	}
	hF = pH
c2:
	ws = *(*float64)(unsafe.Add(a, _consts[79]))
	if base.F64_eq(ws, float64(0)) != 0 {
		goto ar
	}
	G8 = 0
	pI = *(*int32)(unsafe.Add(a, _consts[80]))
	if pI == G8 {
		goto ar
	}
	pJ = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryCopy(m, pJ+hF, pJ+base.I32_trunc_sat_f64_u(ws), pI)
ar:
	*(*int64)(unsafe.Add(a, _consts[82])) = 195
	G9 = 0
	*(*float64)(unsafe.Add(a, _consts[79])) = base.F64_convert_i32_u(hF)
	*(*int32)(unsafe.Add(a, _consts[81])) = ad
cV:
	u3 = 0
	*(*int64)(unsafe.Add(a, uint32(pD)+8)) = u3
	*(*int64)(unsafe.Add(a, uint32(pD))) = u3
	Ha = 0
	pK = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = pK + 2
	PO = *(*float64)(unsafe.Add(a, _consts[79]))
	*(*uint16)(unsafe.Add(a, uint32(pK+(c+base.I32_trunc_sat_f64_u(PO))))) = uint16(o)
	if k == -1 {
		goto c3
	}
	az = base.F64_convert_i32_s(k)
c4:
	if base.F64_gt(az, float64(-2.147483649e+09)) == 0 {
		goto as
	}
	if base.F64_lt(az, float64(2.147483648e+09)) == 0 {
		goto as
	}
	pN = base.I32_trunc_sat_f64_s(az)
c5:
	pO = b + 848
	Hb = 0
	Hc = *(*int32)(unsafe.Add(a, _consts[80]))
	pP = Hc + 2
	hG = *(*int32)(unsafe.Add(a, _consts[81]))
	if pP <= hG {
		goto c6
	}
	if hG != 0 {
		goto c7
	}
	dg = float64(4096)
c8:
	if base.F64_gt(dg, float64(-2.147483649e+09)) == 0 {
		goto at
	}
	if base.F64_lt(dg, float64(2.147483648e+09)) == 0 {
		goto at
	}
	pQ = base.I32_trunc_sat_f64_s(dg)
c9:
	ae = pQ
da:
	if ae < pP {
		ae = ae << 1
		goto da
	}
	if uint32(ae) < 8193 {
		goto db
	}
	He = Fn2538(m, ae, 0)
	a = m.M
	cn = He
m:
	pS = 2147483647
	if uint32(cn) < uint32(pS) {
		goto dc
	}
	hI = pS
dd:
	wt = *(*float64)(unsafe.Add(a, _consts[79]))
	if base.F64_eq(wt, float64(0)) != 0 {
		goto au
	}
	Hm = 0
	pT = *(*int32)(unsafe.Add(a, _consts[80]))
	if pT == Hm {
		goto au
	}
	pU = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryCopy(m, pU+hI, pU+base.I32_trunc_sat_f64_u(wt), pT)
au:
	*(*int64)(unsafe.Add(a, _consts[82])) = 195
	Hn = 0
	*(*float64)(unsafe.Add(a, _consts[79])) = base.F64_convert_i32_u(hI)
	*(*int32)(unsafe.Add(a, _consts[81])) = ae
c6:
	u4 = 0
	*(*int64)(unsafe.Add(a, uint32(pO)+8)) = u4
	*(*int64)(unsafe.Add(a, uint32(pO))) = u4
	Ho = 0
	pV = *(*int32)(unsafe.Add(a, _consts[80]))
	hJ = pV + 2
	*(*int32)(unsafe.Add(a, _consts[80])) = hJ
	PP = *(*float64)(unsafe.Add(a, _consts[79]))
	*(*uint16)(unsafe.Add(a, uint32(pV+(c+base.I32_trunc_sat_f64_u(PP))))) = uint16(pN)
	if ew == Ho {
		goto de
	}
	pW = b + 848
	Hp = 0
	PQ = *(*float64)(unsafe.Add(a, _consts[77]))
	Hq = *(*int32)(unsafe.Add(a, uint32(hp+base.I32_trunc_sat_f64_u(PQ))+4))
	Hr = m.G0
	pX = 16
	hK = Hr - pX
	m.G0 = hK
	pY = 2
	Fn1042(m, hK, pY)
	a = m.M
	u5 = 0
	*(*int64)(unsafe.Add(a, uint32(pW))) = u5
	*(*int64)(unsafe.Add(a, uint32(pW)+8)) = u5
	pZ = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = pZ + pY
	Hs = *(*int32)(unsafe.Add(a, _consts[3]))
	PR = *(*float64)(unsafe.Add(a, _consts[79]))
	*(*uint16)(unsafe.Add(a, uint32(pZ+(Hs+base.I32_trunc_sat_f64_u(PR))))) = uint16(Hq)
	m.G0 = hK + pX
a:
	vM = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = vM
	*(*int64)(unsafe.Add(a, uint32(l0))) = vM
	m.G0 = b + 864
	return
av:
	vN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = vN
	vO = 4673918376559509504
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = vO
	*(*int64)(unsafe.Add(a, uint32(b))) = vO
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = vN
	Fn1207(m, b, b)
	a = m.M
	NI = m.ExcPending
	if NI != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
df:
	Fn1222(m, b+848, hn, j)
	a = m.M
	NH = m.ExcPending
	if NH != 0 {
		goto b
	}
	goto a
cG:
	if j != 0 {
		goto dg
	}
	ox = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ox == -1 {
		goto a
	}
	hj = ox
dh:
	Fn1222(m, b+848, hj, 0)
	a = m.M
	FN = m.ExcPending
	if FN != 0 {
		goto b
	}
	Pz = *(*float64)(unsafe.Add(a, _consts[77]))
	oy = *(*int32)(unsafe.Add(a, uint32(c+hj*24+base.I32_trunc_sat_f64_u(Pz))+16))
	if oy != -1 {
		hj = oy
		goto dh
	}
	goto a
cF:
	Em = 0
	Pl = *(*float64)(unsafe.Add(a, _consts[83]))
	uI = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = uI
	uJ = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = uJ
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = uJ
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = uI
	nH = base.I32_trunc_sat_f64_u(Pl)
	Fn2621(m, b+848, nH, b+656)
	a = m.M
	En = *(*int32)(unsafe.Add(a, uint32(c+nH)))
	bE = base.F64_add(base.F64_convert_i32_u(En), float64(-1))
	if base.F64_gt(bE, float64(-2.147483649e+09)) == Em {
		goto aw
	}
	if base.F64_lt(bE, float64(2.147483648e+09)) == 0 {
		goto aw
	}
	cd = base.I32_trunc_sat_f64_s(bE)
di:
	Pm = *(*float64)(unsafe.Add(a, _consts[77]))
	ed = *(*int32)(unsafe.Add(a, uint32(aB+base.I32_trunc_sat_f64_u(Pm))+12))
	if ed != -1 {
		goto dj
	}
	fp = base.F64_convert_i32_s(cd)
dk:
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 72
	Py = *(*float64)(unsafe.Add(a, _consts[83]))
	ov = base.I32_trunc_sat_f64_u(Py)
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(ov)
	if -1 < cd {
		eo = cd
		goto dl
	}
	if base.F64_gt(fp, float64(0)) != 0 {
		goto dm
	}
	ow = 0
dn:
	eo = ow
dl:
	if 2147483646 < uint32(eo) {
		goto ax
	}
	if base.F64_ne(fp, base.F64_convert_i32_u(eo)) != 0 {
		goto ax
	}
	FK = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_s(FK)
	uS = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = uS
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = uS
	N7 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = N7
	Fn2613(m, ov, eo, b+448)
	a = m.M
	goto a
cE:
	mW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	C2 = 0
	Pc = *(*float64)(unsafe.Add(a, _consts[83]))
	uA = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = uA
	uB = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = uB
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = uB
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = uA
	mX = base.I32_trunc_sat_f64_u(Pc)
	Fn2621(m, b+848, mX, b+432)
	a = m.M
	C3 = *(*int32)(unsafe.Add(a, uint32(c+mX)))
	bD = base.F64_add(base.F64_convert_i32_u(C3), float64(-1))
	if base.F64_gt(bD, float64(-2.147483649e+09)) == C2 {
		goto ay
	}
	if base.F64_lt(bD, float64(2.147483648e+09)) == 0 {
		goto ay
	}
	d5 = base.I32_trunc_sat_f64_s(bD)
do:
	m0 = b + 848
	C4 = 0
	C5 = *(*int32)(unsafe.Add(a, _consts[80]))
	m1 = C5 + 1
	gL = *(*int32)(unsafe.Add(a, _consts[81]))
	if m1 <= gL {
		goto dp
	}
	if gL != 0 {
		goto dq
	}
	c4 = float64(4096)
dr:
	if base.F64_gt(c4, float64(-2.147483649e+09)) == 0 {
		goto az
	}
	if base.F64_lt(c4, float64(2.147483648e+09)) == 0 {
		goto az
	}
	m2 = base.I32_trunc_sat_f64_s(c4)
ds:
	R = m2
dt:
	if R < m1 {
		R = R << 1
		goto dt
	}
	if uint32(R) < 8193 {
		goto du
	}
	C7 = Fn2538(m, R, 0)
	a = m.M
	b8 = C7
n:
	m4 = 2147483647
	if uint32(b8) < uint32(m4) {
		goto dv
	}
	gN = m4
dw:
	wg = *(*float64)(unsafe.Add(a, _consts[79]))
	if base.F64_eq(wg, float64(0)) != 0 {
		goto aA
	}
	Df = 0
	m5 = *(*int32)(unsafe.Add(a, _consts[80]))
	if m5 == Df {
		goto aA
	}
	m6 = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryCopy(m, m6+gN, m6+base.I32_trunc_sat_f64_u(wg), m5)
aA:
	*(*int64)(unsafe.Add(a, _consts[82])) = 195
	Dg = 0
	*(*float64)(unsafe.Add(a, _consts[79])) = base.F64_convert_i32_u(gN)
	*(*int32)(unsafe.Add(a, _consts[81])) = R
dp:
	uC = 0
	*(*int64)(unsafe.Add(a, uint32(m0)+8)) = uC
	*(*int64)(unsafe.Add(a, uint32(m0))) = uC
	Dh = 0
	Pd = *(*float64)(unsafe.Add(a, _consts[79]))
	Di = *(*int32)(unsafe.Add(a, _consts[80]))
	Dj = 26
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Pd)+Di))) = uint8(Dj)
	m7 = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = m7 + 1
	m8 = b + 848
	m9 = m7 + 2
	gO = *(*int32)(unsafe.Add(a, _consts[81]))
	if m9 <= gO {
		goto dx
	}
	if gO != 0 {
		goto dy
	}
	c5 = float64(4096)
dz:
	if base.F64_gt(c5, float64(-2.147483649e+09)) == 0 {
		goto aB
	}
	if base.F64_lt(c5, float64(2.147483648e+09)) == 0 {
		goto aB
	}
	na = base.I32_trunc_sat_f64_s(c5)
dA:
	S = na
dB:
	if S < m9 {
		S = S << 1
		goto dB
	}
	if uint32(S) < 8193 {
		goto dC
	}
	Dl = Fn2538(m, S, 0)
	a = m.M
	b9 = Dl
o:
	nc = 2147483647
	if uint32(b9) < uint32(nc) {
		goto dD
	}
	gQ = nc
dE:
	wh = *(*float64)(unsafe.Add(a, _consts[79]))
	if base.F64_eq(wh, float64(0)) != 0 {
		goto aC
	}
	Dt = 0
	nd = *(*int32)(unsafe.Add(a, _consts[80]))
	if nd == Dt {
		goto aC
	}
	ne = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryCopy(m, ne+gQ, ne+base.I32_trunc_sat_f64_u(wh), nd)
aC:
	*(*int64)(unsafe.Add(a, _consts[82])) = 195
	Du = 0
	*(*float64)(unsafe.Add(a, _consts[79])) = base.F64_convert_i32_u(gQ)
	*(*int32)(unsafe.Add(a, _consts[81])) = S
dx:
	uD = 0
	*(*int64)(unsafe.Add(a, uint32(m8)+8)) = uD
	*(*int64)(unsafe.Add(a, uint32(m8))) = uD
	Dv = 0
	Pe = *(*float64)(unsafe.Add(a, _consts[79]))
	Dw = *(*int32)(unsafe.Add(a, _consts[80]))
	nf = 1
	Dx = mW & nf
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Pe)+Dw))) = uint8(Dx)
	ng = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = ng + nf
	nh = b + 848
	ni = ng + 2
	gR = *(*int32)(unsafe.Add(a, _consts[81]))
	if ni <= gR {
		goto dF
	}
	if gR != 0 {
		goto dG
	}
	c6 = float64(4096)
dH:
	if base.F64_gt(c6, float64(-2.147483649e+09)) == 0 {
		goto aD
	}
	if base.F64_lt(c6, float64(2.147483648e+09)) == 0 {
		goto aD
	}
	nj = base.I32_trunc_sat_f64_s(c6)
dI:
	T = nj
dJ:
	if T < ni {
		T = T << 1
		goto dJ
	}
	if uint32(T) < 8193 {
		goto dK
	}
	Dz = Fn2538(m, T, 0)
	a = m.M
	ca = Dz
p:
	nl = 2147483647
	if uint32(ca) < uint32(nl) {
		goto dL
	}
	gT = nl
dM:
	wi = *(*float64)(unsafe.Add(a, _consts[79]))
	if base.F64_eq(wi, float64(0)) != 0 {
		goto aE
	}
	DH = 0
	nm = *(*int32)(unsafe.Add(a, _consts[80]))
	if nm == DH {
		goto aE
	}
	nn = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryCopy(m, nn+gT, nn+base.I32_trunc_sat_f64_u(wi), nm)
aE:
	*(*int64)(unsafe.Add(a, _consts[82])) = 195
	DI = 0
	*(*float64)(unsafe.Add(a, _consts[79])) = base.F64_convert_i32_u(gT)
	*(*int32)(unsafe.Add(a, _consts[81])) = T
dF:
	uE = 0
	*(*int64)(unsafe.Add(a, uint32(nh)+8)) = uE
	*(*int64)(unsafe.Add(a, uint32(nh))) = uE
	DJ = 0
	Pf = *(*float64)(unsafe.Add(a, _consts[79]))
	DK = *(*int32)(unsafe.Add(a, _consts[80]))
	gU = 1
	no = int32(uint32(mW)>>(uint(gU)%32)) & gU
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Pf)+DK))) = uint8(no)
	DL = *(*int32)(unsafe.Add(a, _consts[80]))
	np = DL + gU
	*(*int32)(unsafe.Add(a, _consts[80])) = np
	Pg = *(*float64)(unsafe.Add(a, _consts[84]))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_s(np)
	e6 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = e6
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = e6
	NR = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = NR
	d9 = b + 848
	nq = base.I32_trunc_sat_f64_u(Pg)
	Fn2621(m, d9, nq, b+416)
	a = m.M
	fn = base.F64_convert_i32_s(d5)
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = fn
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = e6
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = e6
	NS = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = NS
	Fn2621(m, d9, nq, b+400)
	a = m.M
	DM = *(*int32)(unsafe.Add(a, _consts[80]))
	nr = DM + 4
	gV = *(*int32)(unsafe.Add(a, _consts[81]))
	if nr <= gV {
		goto dN
	}
	if gV != 0 {
		goto dO
	}
	c7 = float64(4096)
dP:
	if base.F64_gt(c7, float64(-2.147483649e+09)) == 0 {
		goto aF
	}
	if base.F64_lt(c7, float64(2.147483648e+09)) == 0 {
		goto aF
	}
	ns = base.I32_trunc_sat_f64_s(c7)
dQ:
	U = ns
dR:
	if U < nr {
		U = U << 1
		goto dR
	}
	if uint32(U) < 8193 {
		goto dS
	}
	DO = Fn2538(m, U, 0)
	a = m.M
	cb = DO
q:
	nu = 2147483647
	if uint32(cb) < uint32(nu) {
		goto dT
	}
	gX = nu
dU:
	wj = *(*float64)(unsafe.Add(a, _consts[79]))
	if base.F64_eq(wj, float64(0)) != 0 {
		goto aG
	}
	DW = 0
	nv = *(*int32)(unsafe.Add(a, _consts[80]))
	if nv == DW {
		goto aG
	}
	nw = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryCopy(m, nw+gX, nw+base.I32_trunc_sat_f64_u(wj), nv)
aG:
	*(*int64)(unsafe.Add(a, _consts[82])) = 195
	DX = 0
	*(*float64)(unsafe.Add(a, _consts[79])) = base.F64_convert_i32_u(gX)
	*(*int32)(unsafe.Add(a, _consts[81])) = U
dN:
	uF = 0
	*(*int64)(unsafe.Add(a, uint32(d9)+8)) = uF
	*(*int64)(unsafe.Add(a, uint32(d9))) = uF
	DY = 0
	Ph = *(*float64)(unsafe.Add(a, _consts[79]))
	DZ = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Ph)+DZ))) = DY
	D0 = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = D0 + 4
	Pi = *(*float64)(unsafe.Add(a, _consts[77]))
	nx = *(*int32)(unsafe.Add(a, uint32(aB+base.I32_trunc_sat_f64_u(Pi))+12))
	if nx == -1 {
		goto dV
	}
	Fn1222(m, b+848, nx, no)
	a = m.M
	D1 = m.ExcPending
	if D1 != 0 {
		goto b
	}
dV:
	ny = b + 848
	D2 = 0
	D3 = *(*int32)(unsafe.Add(a, _consts[80]))
	nz = D3 + 1
	gY = *(*int32)(unsafe.Add(a, _consts[81]))
	if nz <= gY {
		goto dW
	}
	if gY != 0 {
		goto dX
	}
	c8 = float64(4096)
dY:
	if base.F64_gt(c8, float64(-2.147483649e+09)) == 0 {
		goto aH
	}
	if base.F64_lt(c8, float64(2.147483648e+09)) == 0 {
		goto aH
	}
	nA = base.I32_trunc_sat_f64_s(c8)
dZ:
	V = nA
d0:
	if V < nz {
		V = V << 1
		goto d0
	}
	if uint32(V) < 8193 {
		goto d1
	}
	D5 = Fn2538(m, V, 0)
	a = m.M
	cc = D5
r:
	nC = 2147483647
	if uint32(cc) < uint32(nC) {
		goto d2
	}
	g0 = nC
d3:
	wk = *(*float64)(unsafe.Add(a, _consts[79]))
	if base.F64_eq(wk, float64(0)) != 0 {
		goto aI
	}
	Ed = 0
	nD = *(*int32)(unsafe.Add(a, _consts[80]))
	if nD == Ed {
		goto aI
	}
	nE = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryCopy(m, nE+g0, nE+base.I32_trunc_sat_f64_u(wk), nD)
aI:
	*(*int64)(unsafe.Add(a, _consts[82])) = 195
	Ee = 0
	*(*float64)(unsafe.Add(a, _consts[79])) = base.F64_convert_i32_u(g0)
	*(*int32)(unsafe.Add(a, _consts[81])) = V
dW:
	uG = 0
	*(*int64)(unsafe.Add(a, uint32(ny)+8)) = uG
	*(*int64)(unsafe.Add(a, uint32(ny))) = uG
	Ef = 0
	Pj = *(*float64)(unsafe.Add(a, _consts[79]))
	Eg = *(*int32)(unsafe.Add(a, _consts[80]))
	Eh = 27
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Pj)+Eg))) = uint8(Eh)
	Ei = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = Ei + 1
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 72
	Pk = *(*float64)(unsafe.Add(a, _consts[83]))
	nF = base.I32_trunc_sat_f64_u(Pk)
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(nF)
	if -1 < d5 {
		ec = d5
		goto d4
	}
	if base.F64_gt(fn, float64(0)) != 0 {
		goto d5
	}
	nG = 0
d6:
	ec = nG
d4:
	if 2147483646 < uint32(ec) {
		goto aJ
	}
	if base.F64_ne(fn, base.F64_convert_i32_u(ec)) != 0 {
		goto aJ
	}
	Ej = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_s(Ej)
	uH = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = uH
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = uH
	NT = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = NT
	Fn2613(m, nF, ec, b+336)
	a = m.M
	goto a
cD:
	l9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ma = b + 848
	BC = 0
	BD = *(*int32)(unsafe.Add(a, _consts[80]))
	mb = BD + 1
	gt = *(*int32)(unsafe.Add(a, _consts[81]))
	if mb <= gt {
		goto d7
	}
	if gt != 0 {
		goto d8
	}
	cY = float64(4096)
d9:
	if base.F64_gt(cY, float64(-2.147483649e+09)) == 0 {
		goto aK
	}
	if base.F64_lt(cY, float64(2.147483648e+09)) == 0 {
		goto aK
	}
	mc = base.I32_trunc_sat_f64_s(cY)
ea:
	K = mc
eb:
	if K < mb {
		K = K << 1
		goto eb
	}
	if uint32(K) < 8193 {
		goto ec
	}
	BF = Fn2538(m, K, 0)
	a = m.M
	b2 = BF
s:
	me = 2147483647
	if uint32(b2) < uint32(me) {
		goto ed
	}
	gv = me
ee:
	wa = *(*float64)(unsafe.Add(a, _consts[79]))
	if base.F64_eq(wa, float64(0)) != 0 {
		goto aL
	}
	BN = 0
	mf = *(*int32)(unsafe.Add(a, _consts[80]))
	if mf == BN {
		goto aL
	}
	mg = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryCopy(m, mg+gv, mg+base.I32_trunc_sat_f64_u(wa), mf)
aL:
	*(*int64)(unsafe.Add(a, _consts[82])) = 195
	BO = 0
	*(*float64)(unsafe.Add(a, _consts[79])) = base.F64_convert_i32_u(gv)
	*(*int32)(unsafe.Add(a, _consts[81])) = K
d7:
	uu = 0
	*(*int64)(unsafe.Add(a, uint32(ma)+8)) = uu
	*(*int64)(unsafe.Add(a, uint32(ma))) = uu
	BP = 0
	O5 = *(*float64)(unsafe.Add(a, _consts[79]))
	BQ = *(*int32)(unsafe.Add(a, _consts[80]))
	BR = 18
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(O5)+BQ))) = uint8(BR)
	mh = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = mh + 1
	mi = b + 848
	mj = mh + 3
	gw = *(*int32)(unsafe.Add(a, _consts[81]))
	if mj <= gw {
		goto ef
	}
	if gw != 0 {
		goto eg
	}
	cZ = float64(4096)
eh:
	if base.F64_gt(cZ, float64(-2.147483649e+09)) == 0 {
		goto aM
	}
	if base.F64_lt(cZ, float64(2.147483648e+09)) == 0 {
		goto aM
	}
	mk = base.I32_trunc_sat_f64_s(cZ)
ei:
	L = mk
ej:
	if L < mj {
		L = L << 1
		goto ej
	}
	if uint32(L) < 8193 {
		goto ek
	}
	BT = Fn2538(m, L, 0)
	a = m.M
	b3 = BT
t:
	mm = 2147483647
	if uint32(b3) < uint32(mm) {
		goto el
	}
	gy = mm
em:
	wb = *(*float64)(unsafe.Add(a, _consts[79]))
	if base.F64_eq(wb, float64(0)) != 0 {
		goto aN
	}
	B1 = 0
	mn = *(*int32)(unsafe.Add(a, _consts[80]))
	if mn == B1 {
		goto aN
	}
	mo = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryCopy(m, mo+gy, mo+base.I32_trunc_sat_f64_u(wb), mn)
aN:
	*(*int64)(unsafe.Add(a, _consts[82])) = 195
	B2 = 0
	*(*float64)(unsafe.Add(a, _consts[79])) = base.F64_convert_i32_u(gy)
	*(*int32)(unsafe.Add(a, _consts[81])) = L
ef:
	uv = 0
	*(*int64)(unsafe.Add(a, uint32(mi)+8)) = uv
	*(*int64)(unsafe.Add(a, uint32(mi))) = uv
	B3 = 0
	mp = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = mp + 2
	O6 = *(*float64)(unsafe.Add(a, _consts[79]))
	*(*uint16)(unsafe.Add(a, uint32(mp+(c+base.I32_trunc_sat_f64_u(O6))))) = uint16(l9)
	mq = b + 848
	B4 = *(*int32)(unsafe.Add(a, _consts[80]))
	mr = B4 + 1
	gz = *(*int32)(unsafe.Add(a, _consts[81]))
	if mr <= gz {
		goto en
	}
	if gz != 0 {
		goto eo
	}
	c0 = float64(4096)
ep:
	if base.F64_gt(c0, float64(-2.147483649e+09)) == 0 {
		goto aO
	}
	if base.F64_lt(c0, float64(2.147483648e+09)) == 0 {
		goto aO
	}
	ms = base.I32_trunc_sat_f64_s(c0)
eq:
	N = ms
er:
	if N < mr {
		N = N << 1
		goto er
	}
	if uint32(N) < 8193 {
		goto es
	}
	B6 = Fn2538(m, N, 0)
	a = m.M
	b4 = B6
u:
	mu = 2147483647
	if uint32(b4) < uint32(mu) {
		goto et
	}
	gB = mu
eu:
	wc = *(*float64)(unsafe.Add(a, _consts[79]))
	if base.F64_eq(wc, float64(0)) != 0 {
		goto aP
	}
	Ce = 0
	mv = *(*int32)(unsafe.Add(a, _consts[80]))
	if mv == Ce {
		goto aP
	}
	mw = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryCopy(m, mw+gB, mw+base.I32_trunc_sat_f64_u(wc), mv)
aP:
	*(*int64)(unsafe.Add(a, _consts[82])) = 195
	Cf = 0
	*(*float64)(unsafe.Add(a, _consts[79])) = base.F64_convert_i32_u(gB)
	*(*int32)(unsafe.Add(a, _consts[81])) = N
en:
	uw = 0
	*(*int64)(unsafe.Add(a, uint32(mq)+8)) = uw
	*(*int64)(unsafe.Add(a, uint32(mq))) = uw
	Cg = 0
	O7 = *(*float64)(unsafe.Add(a, _consts[79]))
	Ch = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(O7)+Ch))) = uint8(j)
	Ci = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = Ci + 1
	O8 = *(*float64)(unsafe.Add(a, _consts[77]))
	mx = *(*int32)(unsafe.Add(a, uint32(aB+base.I32_trunc_sat_f64_u(O8))+12))
	if mx == -1 {
		goto ev
	}
	Fn1222(m, b+848, mx, j)
	a = m.M
	Cj = m.ExcPending
	if Cj != 0 {
		goto b
	}
ev:
	my = b + 848
	Ck = 0
	Cl = *(*int32)(unsafe.Add(a, _consts[80]))
	mz = Cl + 1
	gC = *(*int32)(unsafe.Add(a, _consts[81]))
	if mz <= gC {
		goto ew
	}
	if gC != 0 {
		goto ex
	}
	c1 = float64(4096)
ey:
	if base.F64_gt(c1, float64(-2.147483649e+09)) == 0 {
		goto aQ
	}
	if base.F64_lt(c1, float64(2.147483648e+09)) == 0 {
		goto aQ
	}
	mA = base.I32_trunc_sat_f64_s(c1)
ez:
	O = mA
eA:
	if O < mz {
		O = O << 1
		goto eA
	}
	if uint32(O) < 8193 {
		goto eB
	}
	Cn = Fn2538(m, O, 0)
	a = m.M
	b5 = Cn
v:
	mC = 2147483647
	if uint32(b5) < uint32(mC) {
		goto eC
	}
	gE = mC
eD:
	wd = *(*float64)(unsafe.Add(a, _consts[79]))
	if base.F64_eq(wd, float64(0)) != 0 {
		goto aR
	}
	Cv = 0
	mD = *(*int32)(unsafe.Add(a, _consts[80]))
	if mD == Cv {
		goto aR
	}
	mE = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryCopy(m, mE+gE, mE+base.I32_trunc_sat_f64_u(wd), mD)
aR:
	*(*int64)(unsafe.Add(a, _consts[82])) = 195
	Cw = 0
	*(*float64)(unsafe.Add(a, _consts[79])) = base.F64_convert_i32_u(gE)
	*(*int32)(unsafe.Add(a, _consts[81])) = O
ew:
	ux = 0
	*(*int64)(unsafe.Add(a, uint32(my)+8)) = ux
	*(*int64)(unsafe.Add(a, uint32(my))) = ux
	Cx = 0
	O9 = *(*float64)(unsafe.Add(a, _consts[79]))
	Cy = *(*int32)(unsafe.Add(a, _consts[80]))
	Cz = 18
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(O9)+Cy))) = uint8(Cz)
	mF = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = mF + 1
	mG = b + 848
	mH = mF + 3
	gF = *(*int32)(unsafe.Add(a, _consts[81]))
	if mH <= gF {
		goto eE
	}
	if gF != 0 {
		goto eF
	}
	c2 = float64(4096)
eG:
	if base.F64_gt(c2, float64(-2.147483649e+09)) == 0 {
		goto aS
	}
	if base.F64_lt(c2, float64(2.147483648e+09)) == 0 {
		goto aS
	}
	mI = base.I32_trunc_sat_f64_s(c2)
eH:
	P = mI
eI:
	if P < mH {
		P = P << 1
		goto eI
	}
	if uint32(P) < 8193 {
		goto eJ
	}
	CB = Fn2538(m, P, 0)
	a = m.M
	b6 = CB
w:
	mK = 2147483647
	if uint32(b6) < uint32(mK) {
		goto eK
	}
	gH = mK
eL:
	we = *(*float64)(unsafe.Add(a, _consts[79]))
	if base.F64_eq(we, float64(0)) != 0 {
		goto aT
	}
	CJ = 0
	mL = *(*int32)(unsafe.Add(a, _consts[80]))
	if mL == CJ {
		goto aT
	}
	mM = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryCopy(m, mM+gH, mM+base.I32_trunc_sat_f64_u(we), mL)
aT:
	*(*int64)(unsafe.Add(a, _consts[82])) = 195
	CK = 0
	*(*float64)(unsafe.Add(a, _consts[79])) = base.F64_convert_i32_u(gH)
	*(*int32)(unsafe.Add(a, _consts[81])) = P
eE:
	uy = 0
	*(*int64)(unsafe.Add(a, uint32(mG)+8)) = uy
	*(*int64)(unsafe.Add(a, uint32(mG))) = uy
	CL = 0
	mN = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = mN + 2
	Pa = *(*float64)(unsafe.Add(a, _consts[79]))
	*(*uint16)(unsafe.Add(a, uint32(mN+(c+base.I32_trunc_sat_f64_u(Pa))))) = uint16(l9)
	mO = b + 848
	CM = *(*int32)(unsafe.Add(a, _consts[80]))
	mP = CM + 1
	gI = *(*int32)(unsafe.Add(a, _consts[81]))
	if mP <= gI {
		goto eM
	}
	if gI != 0 {
		goto eN
	}
	c3 = float64(4096)
eO:
	if base.F64_gt(c3, float64(-2.147483649e+09)) == 0 {
		goto aU
	}
	if base.F64_lt(c3, float64(2.147483648e+09)) == 0 {
		goto aU
	}
	mQ = base.I32_trunc_sat_f64_s(c3)
eP:
	Q = mQ
eQ:
	if Q < mP {
		Q = Q << 1
		goto eQ
	}
	if uint32(Q) < 8193 {
		goto eR
	}
	CO = Fn2538(m, Q, 0)
	a = m.M
	b7 = CO
x:
	mS = 2147483647
	if uint32(b7) < uint32(mS) {
		goto eS
	}
	gK = mS
eT:
	wf = *(*float64)(unsafe.Add(a, _consts[79]))
	if base.F64_eq(wf, float64(0)) != 0 {
		goto aV
	}
	CW = 0
	mT = *(*int32)(unsafe.Add(a, _consts[80]))
	if mT == CW {
		goto aV
	}
	mU = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryCopy(m, mU+gK, mU+base.I32_trunc_sat_f64_u(wf), mT)
aV:
	*(*int64)(unsafe.Add(a, _consts[82])) = 195
	CX = 0
	*(*float64)(unsafe.Add(a, _consts[79])) = base.F64_convert_i32_u(gK)
	*(*int32)(unsafe.Add(a, _consts[81])) = Q
eM:
	uz = 0
	*(*int64)(unsafe.Add(a, uint32(mO)+8)) = uz
	*(*int64)(unsafe.Add(a, uint32(mO))) = uz
	CY = 0
	Pb = *(*float64)(unsafe.Add(a, _consts[79]))
	CZ = *(*int32)(unsafe.Add(a, _consts[80]))
	mV = 1
	C0 = mV - j
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Pb)+CZ))) = uint8(C0)
	C1 = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = C1 + mV
	goto a
cC:
	dT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Ad = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if Ad != 1 {
		goto eU
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 72
	OW = *(*float64)(unsafe.Add(a, _consts[85]))
	ld = base.I32_trunc_sat_f64_u(OW)
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(ld)
	i7 = base.F64_convert_i32_s(dT)
	if -1 < dT {
		aO = dT
		goto eV
	}
	if base.F64_gt(i7, float64(0)) != 0 {
		goto eW
	}
	le = 0
eX:
	aO = le
eV:
	if 2147483646 < uint32(aO) {
		goto aW
	}
	if base.F64_ne(i7, base.F64_convert_i32_u(aO)) != 0 {
		goto aW
	}
	i8 = float64(0)
	ga = c + ld
	Ae = *(*int32)(unsafe.Add(a, uint32(ga)))
	if uint32(Ae) <= uint32(aO) {
		bC = i8
		goto f
	}
	Af = *(*int32)(unsafe.Add(a, uint32(ga)+8))
	if uint32(Af) <= uint32(aO) {
		bC = i8
		goto f
	}
	Ag = *(*int32)(unsafe.Add(a, uint32(ga)+4))
	bz = *(*int64)(unsafe.Add(a, uint32(c+Ag+aO<<3)))
	if bz == 0 {
		bC = i8
		goto f
	}
	if 18444492273895866367 < uint64(bz) {
		goto eY
	}
	bC = base.F64_reinterpret_i64(bz)
f:
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 72
	lg = base.I32_trunc_sat_f64_u(bC)
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_u(lg)
	Ai = 0
	OY = *(*float64)(unsafe.Add(a, _consts[77]))
	Aj = *(*int32)(unsafe.Add(a, uint32(aB+base.I32_trunc_sat_f64_u(OY))+8))
	lh = b + 848
	Ak = *(*int32)(unsafe.Add(a, _consts[80]))
	li = Ak + 1
	gb = *(*int32)(unsafe.Add(a, _consts[81]))
	if li <= gb {
		goto eZ
	}
	if gb != 0 {
		goto e0
	}
	cT = float64(4096)
e1:
	if base.F64_gt(cT, float64(-2.147483649e+09)) == 0 {
		goto aX
	}
	if base.F64_lt(cT, float64(2.147483648e+09)) == 0 {
		goto aX
	}
	lj = base.I32_trunc_sat_f64_s(cT)
e2:
	F = lj
e3:
	if F < li {
		F = F << 1
		goto e3
	}
	if uint32(F) < 8193 {
		goto e4
	}
	Am = Fn2538(m, F, 0)
	a = m.M
	bW = Am
y:
	ll = 2147483647
	if uint32(bW) < uint32(ll) {
		goto e5
	}
	gd = ll
e6:
	v4 = *(*float64)(unsafe.Add(a, _consts[79]))
	if base.F64_eq(v4, float64(0)) != 0 {
		goto aY
	}
	Au = 0
	lm = *(*int32)(unsafe.Add(a, _consts[80]))
	if lm == Au {
		goto aY
	}
	ln = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryCopy(m, ln+gd, ln+base.I32_trunc_sat_f64_u(v4), lm)
aY:
	*(*int64)(unsafe.Add(a, _consts[82])) = 195
	Av = 0
	*(*float64)(unsafe.Add(a, _consts[79])) = base.F64_convert_i32_u(gd)
	*(*int32)(unsafe.Add(a, _consts[81])) = F
eZ:
	uo = 0
	*(*int64)(unsafe.Add(a, uint32(lh)+8)) = uo
	*(*int64)(unsafe.Add(a, uint32(lh))) = uo
	Aw = 0
	OZ = *(*float64)(unsafe.Add(a, _consts[79]))
	Ax = *(*int32)(unsafe.Add(a, _consts[80]))
	if Aj != 0 {
		goto e7
	}
	lo = 21
e8:
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(OZ)+Ax))) = uint8(lo)
	Ay = 0
	Az = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = Az + 1
	aQ = c + lg
	ge = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if -1 < ge {
		lr = ge
		goto e9
	}
	i9 = base.F64_convert_i32_u(ge)
	if base.F64_lt(i9, float64(0)) != 0 {
		goto fa
	}
	lp = 2147483647
fb:
	if base.F64_ne(i9, i9) != 0 {
		goto fc
	}
	lq = lp
fd:
	lr = lq
e9:
	ls = b + 848
	AA = 0
	AB = *(*int32)(unsafe.Add(a, _consts[80]))
	lt = AB + 2
	gf = *(*int32)(unsafe.Add(a, _consts[81]))
	if lt <= gf {
		goto fe
	}
	if gf != 0 {
		goto ff
	}
	cU = float64(4096)
fg:
	if base.F64_gt(cU, float64(-2.147483649e+09)) == 0 {
		goto aZ
	}
	if base.F64_lt(cU, float64(2.147483648e+09)) == 0 {
		goto aZ
	}
	lu = base.I32_trunc_sat_f64_s(cU)
fh:
	G = lu
fi:
	if G < lt {
		G = G << 1
		goto fi
	}
	if uint32(G) < 8193 {
		goto fj
	}
	AD = Fn2538(m, G, 0)
	a = m.M
	bX = AD
z:
	lw = 2147483647
	if uint32(bX) < uint32(lw) {
		goto fk
	}
	gh = lw
fl:
	v5 = *(*float64)(unsafe.Add(a, _consts[79]))
	if base.F64_eq(v5, float64(0)) != 0 {
		goto a0
	}
	AL = 0
	lx = *(*int32)(unsafe.Add(a, _consts[80]))
	if lx == AL {
		goto a0
	}
	ly = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryCopy(m, ly+gh, ly+base.I32_trunc_sat_f64_u(v5), lx)
a0:
	*(*int64)(unsafe.Add(a, _consts[82])) = 195
	AM = 0
	*(*float64)(unsafe.Add(a, _consts[79])) = base.F64_convert_i32_u(gh)
	*(*int32)(unsafe.Add(a, _consts[81])) = G
fe:
	up = 0
	*(*int64)(unsafe.Add(a, uint32(ls)+8)) = up
	*(*int64)(unsafe.Add(a, uint32(ls))) = up
	AN = 0
	lz = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = lz + 2
	O0 = *(*float64)(unsafe.Add(a, _consts[79]))
	*(*uint16)(unsafe.Add(a, uint32(lz+(c+base.I32_trunc_sat_f64_u(O0))))) = uint16(lr)
	AO = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if AO == AN {
		goto a
	}
	bY = 0
	fm = float64(0)
fm:
	if -1 < bY {
		aS = bY
		goto fn
	}
	if base.F64_gt(fm, float64(0)) != 0 {
		goto fo
	}
	lA = 0
fp:
	aS = lA
fn:
	if 2147483646 < uint32(aS) {
		goto a1
	}
	if base.F64_ne(fm, base.F64_convert_i32_u(aS)) != 0 {
		goto a1
	}
	ja = float64(0)
	AP = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if uint32(AP) <= uint32(aS) {
		n = ja
		goto g
	}
	AQ = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	if uint32(AQ) <= uint32(aS) {
		n = ja
		goto g
	}
	AR = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	bA = *(*int64)(unsafe.Add(a, uint32(c+AR+aS<<3)))
	if bA == 0 {
		n = ja
		goto g
	}
	if 18444492273895866367 < uint64(bA) {
		goto fq
	}
	n = base.F64_reinterpret_i64(bA)
g:
	if base.F64_gt(n, float64(-2.147483649e+09)) == 0 {
		goto a2
	}
	if base.F64_lt(n, float64(2.147483648e+09)) == 0 {
		goto a2
	}
	lE = base.I32_trunc_sat_f64_s(n)
fr:
	lF = b + 848
	AT = 0
	AU = *(*int32)(unsafe.Add(a, _consts[80]))
	lG = AU + 2
	gi = *(*int32)(unsafe.Add(a, _consts[81]))
	if lG <= gi {
		goto fs
	}
	if gi != 0 {
		goto ft
	}
	cV = float64(4096)
fu:
	if base.F64_gt(cV, float64(-2.147483649e+09)) == 0 {
		goto a3
	}
	if base.F64_lt(cV, float64(2.147483648e+09)) == 0 {
		goto a3
	}
	lH = base.I32_trunc_sat_f64_s(cV)
fv:
	H = lH
fw:
	if H < lG {
		H = H << 1
		goto fw
	}
	if uint32(H) < 8193 {
		goto fx
	}
	AW = Fn2538(m, H, 0)
	a = m.M
	bZ = AW
A:
	lJ = 2147483647
	if uint32(bZ) < uint32(lJ) {
		goto fy
	}
	gk = lJ
fz:
	v6 = *(*float64)(unsafe.Add(a, _consts[79]))
	if base.F64_eq(v6, float64(0)) != 0 {
		goto a4
	}
	A4 = 0
	lK = *(*int32)(unsafe.Add(a, _consts[80]))
	if lK == A4 {
		goto a4
	}
	lL = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryCopy(m, lL+gk, lL+base.I32_trunc_sat_f64_u(v6), lK)
a4:
	*(*int64)(unsafe.Add(a, _consts[82])) = 195
	A5 = 0
	*(*float64)(unsafe.Add(a, _consts[79])) = base.F64_convert_i32_u(gk)
	*(*int32)(unsafe.Add(a, _consts[81])) = H
fs:
	ur = 0
	*(*int64)(unsafe.Add(a, uint32(lF)+8)) = ur
	*(*int64)(unsafe.Add(a, uint32(lF))) = ur
	A6 = 0
	lM = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = lM + 2
	O2 = *(*float64)(unsafe.Add(a, _consts[79]))
	lN = 1
	A7 = lE + lN
	*(*uint16)(unsafe.Add(a, uint32(lM+(c+base.I32_trunc_sat_f64_u(O2))))) = uint16(A7)
	lO = bY + lN
	if lO < bY {
		goto fA
	}
	gl = lO
fB:
	v7 = base.F64_convert_i32_s(gl)
	A8 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if base.F64_lt(v7, base.F64_convert_i32_u(A8)) != 0 {
		bY = gl
		fm = v7
		goto fm
	}
	goto a
cB:
	k2 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if k2&16 != 0 {
		goto fC
	}
	v2 = float64(22)
fD:
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = v2
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(k2 & 3)
	e5 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = e5
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = e5
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e5
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e5
	NJ = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = NJ
	NK = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = NK
	Fn2639(m, b+848, b+256, b+240)
	a = m.M
	bB = *(*float64)(unsafe.Add(a, uint32(b)+848))
	if base.F64_gt(bB, float64(-2.147483649e+09)) == 0 {
		goto a5
	}
	if base.F64_lt(bB, float64(2.147483648e+09)) == 0 {
		goto a5
	}
	k5 = base.I32_trunc_sat_f64_s(bB)
fE:
	k6 = b + 848
	zX = 0
	zY = *(*int32)(unsafe.Add(a, _consts[80]))
	k7 = zY + 1
	f7 = *(*int32)(unsafe.Add(a, _consts[81]))
	if k7 <= f7 {
		goto fF
	}
	if f7 != 0 {
		goto fG
	}
	cS = float64(4096)
fH:
	if base.F64_gt(cS, float64(-2.147483649e+09)) == 0 {
		goto a6
	}
	if base.F64_lt(cS, float64(2.147483648e+09)) == 0 {
		goto a6
	}
	k8 = base.I32_trunc_sat_f64_s(cS)
fI:
	E = k8
fJ:
	if E < k7 {
		E = E << 1
		goto fJ
	}
	if uint32(E) < 8193 {
		goto fK
	}
	z0 = Fn2538(m, E, 0)
	a = m.M
	bV = z0
B:
	la = 2147483647
	if uint32(bV) < uint32(la) {
		goto fL
	}
	f9 = la
fM:
	v3 = *(*float64)(unsafe.Add(a, _consts[79]))
	if base.F64_eq(v3, float64(0)) != 0 {
		goto a7
	}
	z8 = 0
	lb = *(*int32)(unsafe.Add(a, _consts[80]))
	if lb == z8 {
		goto a7
	}
	lc = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryCopy(m, lc+f9, lc+base.I32_trunc_sat_f64_u(v3), lb)
a7:
	*(*int64)(unsafe.Add(a, _consts[82])) = 195
	z9 = 0
	*(*float64)(unsafe.Add(a, _consts[79])) = base.F64_convert_i32_u(f9)
	*(*int32)(unsafe.Add(a, _consts[81])) = E
fF:
	um = 0
	*(*int64)(unsafe.Add(a, uint32(k6)+8)) = um
	*(*int64)(unsafe.Add(a, uint32(k6))) = um
	Aa = 0
	OV = *(*float64)(unsafe.Add(a, _consts[79]))
	Ab = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(OV)+Ab))) = uint8(k5)
	Ac = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = Ac + 1
	goto a
cA:
	kV = b + 848
	zG = 0
	zH = *(*int32)(unsafe.Add(a, _consts[80]))
	kW = zH + 1
	f4 = *(*int32)(unsafe.Add(a, _consts[81]))
	if kW <= f4 {
		goto fN
	}
	if f4 != 0 {
		goto fO
	}
	cR = float64(4096)
fP:
	if base.F64_gt(cR, float64(-2.147483649e+09)) == 0 {
		goto a8
	}
	if base.F64_lt(cR, float64(2.147483648e+09)) == 0 {
		goto a8
	}
	kX = base.I32_trunc_sat_f64_s(cR)
fQ:
	D = kX
fR:
	if D < kW {
		D = D << 1
		goto fR
	}
	if uint32(D) < 8193 {
		goto fS
	}
	zJ = Fn2538(m, D, 0)
	a = m.M
	bU = zJ
C:
	kZ = 2147483647
	if uint32(bU) < uint32(kZ) {
		goto fT
	}
	f6 = kZ
fU:
	v1 = *(*float64)(unsafe.Add(a, _consts[79]))
	if base.F64_eq(v1, float64(0)) != 0 {
		goto a9
	}
	zR = 0
	k0 = *(*int32)(unsafe.Add(a, _consts[80]))
	if k0 == zR {
		goto a9
	}
	k1 = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryCopy(m, k1+f6, k1+base.I32_trunc_sat_f64_u(v1), k0)
a9:
	*(*int64)(unsafe.Add(a, _consts[82])) = 195
	zS = 0
	*(*float64)(unsafe.Add(a, _consts[79])) = base.F64_convert_i32_u(f6)
	*(*int32)(unsafe.Add(a, _consts[81])) = D
fN:
	ul = 0
	*(*int64)(unsafe.Add(a, uint32(kV)+8)) = ul
	*(*int64)(unsafe.Add(a, uint32(kV))) = ul
	zT = 0
	OU = *(*float64)(unsafe.Add(a, _consts[79]))
	zU = *(*int32)(unsafe.Add(a, _consts[80]))
	zV = 6
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(OU)+zU))) = uint8(zV)
	zW = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = zW + 1
	goto a
cz:
	dH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch dI {
	case 0:
		goto fV
	default:
	case 2:
		goto fW
	}
	OO = *(*float64)(unsafe.Add(a, _consts[78]))
	dL = base.I32_trunc_sat_f64_u(OO)
D:
	kn = dI + dH
	yR = *(*int32)(unsafe.Add(a, uint32(c+dL+kn<<3+-4)))
	if 255 < yR {
		goto fX
	}
	ko = b + 848
	yS = 0
	yT = *(*int32)(unsafe.Add(a, _consts[80]))
	kp = yT + 1
	fS = *(*int32)(unsafe.Add(a, _consts[81]))
	if kp <= fS {
		goto fY
	}
	if fS != 0 {
		goto fZ
	}
	cO = float64(4096)
f0:
	if base.F64_gt(cO, float64(-2.147483649e+09)) == 0 {
		goto ba
	}
	if base.F64_lt(cO, float64(2.147483648e+09)) == 0 {
		goto ba
	}
	kq = base.I32_trunc_sat_f64_s(cO)
f1:
	A = kq
f2:
	if A < kp {
		A = A << 1
		goto f2
	}
	if uint32(A) < 8193 {
		goto f3
	}
	yV = Fn2538(m, A, 0)
	a = m.M
	bQ = yV
E:
	ks = 2147483647
	if uint32(bQ) < uint32(ks) {
		goto f4
	}
	fU = ks
f5:
	vW = *(*float64)(unsafe.Add(a, _consts[79]))
	if base.F64_eq(vW, float64(0)) != 0 {
		goto bb
	}
	y3 = 0
	kt = *(*int32)(unsafe.Add(a, _consts[80]))
	if kt == y3 {
		goto bb
	}
	ku = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryCopy(m, ku+fU, ku+base.I32_trunc_sat_f64_u(vW), kt)
bb:
	*(*int64)(unsafe.Add(a, _consts[82])) = 195
	y4 = 0
	*(*float64)(unsafe.Add(a, _consts[79])) = base.F64_convert_i32_u(fU)
	*(*int32)(unsafe.Add(a, _consts[81])) = A
fY:
	ui = 0
	*(*int64)(unsafe.Add(a, uint32(ko)+8)) = ui
	*(*int64)(unsafe.Add(a, uint32(ko))) = ui
	y5 = 0
	OP = *(*float64)(unsafe.Add(a, _consts[79]))
	y6 = *(*int32)(unsafe.Add(a, _consts[80]))
	y7 = 4
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(OP)+y6))) = uint8(y7)
	kv = *(*int32)(unsafe.Add(a, _consts[80]))
	fV = kv + 1
	*(*int32)(unsafe.Add(a, _consts[80])) = fV
	kw = b + 848
	kx = kv + 33
	fW = *(*int32)(unsafe.Add(a, _consts[81]))
	if kx <= fW {
		goto f6
	}
	if fW != 0 {
		goto f7
	}
	cP = float64(4096)
f8:
	if base.F64_gt(cP, float64(-2.147483649e+09)) == 0 {
		goto bc
	}
	if base.F64_lt(cP, float64(2.147483648e+09)) == 0 {
		goto bc
	}
	ky = base.I32_trunc_sat_f64_s(cP)
f9:
	B = ky
ga:
	if B < kx {
		B = B << 1
		goto ga
	}
	if uint32(B) < 8193 {
		goto gb
	}
	y9 = Fn2538(m, B, 0)
	a = m.M
	bR = y9
F:
	kA = 2147483647
	if uint32(bR) < uint32(kA) {
		goto gc
	}
	fY = kA
gd:
	vX = *(*float64)(unsafe.Add(a, _consts[79]))
	if base.F64_eq(vX, float64(0)) != 0 {
		goto bd
	}
	zh = 0
	kB = *(*int32)(unsafe.Add(a, _consts[80]))
	if kB == zh {
		goto bd
	}
	kC = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryCopy(m, kC+fY, kC+base.I32_trunc_sat_f64_u(vX), kB)
bd:
	*(*int64)(unsafe.Add(a, _consts[82])) = 195
	zi = 0
	*(*float64)(unsafe.Add(a, _consts[79])) = base.F64_convert_i32_u(fY)
	*(*int32)(unsafe.Add(a, _consts[81])) = B
f6:
	uj = 0
	*(*int64)(unsafe.Add(a, uint32(kw)+8)) = uj
	*(*int64)(unsafe.Add(a, uint32(kw))) = uj
	zj = 0
	OQ = *(*float64)(unsafe.Add(a, _consts[79]))
	dO = c + base.I32_trunc_sat_f64_u(OQ) + fV
	e4 = 0
	*(*int64)(unsafe.Add(a, uint32(dO)+24)) = e4
	*(*int64)(unsafe.Add(a, uint32(dO)+16)) = e4
	*(*int64)(unsafe.Add(a, uint32(dO)+8)) = e4
	*(*int64)(unsafe.Add(a, uint32(dO))) = e4
	zk = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = zk + 32
	if dI < 1 {
		goto a
	}
	OR = *(*float64)(unsafe.Add(a, _consts[78]))
	dP = dH
	i6 = OR
ge:
	kD = base.I32_trunc_sat_f64_u(i6)
	kE = dP << 3
	kF = *(*int32)(unsafe.Add(a, uint32(c+kD+kE)))
	kG = c + kE
	zl = *(*int32)(unsafe.Add(a, uint32(kG+kD)+4))
	if zl < kF {
		vZ = i6
		goto gf
	}
	bS = kF
gg:
	OS = *(*float64)(unsafe.Add(a, _consts[79]))
	kH = bS>>3 + fV + base.I32_trunc_sat_f64_u(OS)
	kI = 2147483647
	if uint32(kH) < uint32(kI) {
		goto gh
	}
	kJ = kI
gi:
	kK = c + kJ
	zm = int32(*(*uint8)(unsafe.Add(a, uint32(kK))))
	kL = 1
	zn = int32(int64(zm) | int64(kL<<(uint(bS&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(kK))) = uint8(zn)
	kM = bS + kL
	if kM < bS {
		goto gj
	}
	fZ = kM
gk:
	vY = *(*float64)(unsafe.Add(a, _consts[78]))
	zo = *(*int32)(unsafe.Add(a, uint32(kG+base.I32_trunc_sat_f64_u(vY))+4))
	if fZ <= zo {
		bS = fZ
		goto gg
	}
	vZ = vY
gf:
	kN = dP + 1
	if kN < dP {
		goto gl
	}
	f0 = kN
gm:
	if f0 < kn {
		dP = f0
		i6 = vZ
		goto ge
	}
	goto a
cy:
	bI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if 255 < bI {
		goto gn
	}
	jf = b + 848
	wU = 0
	wV = *(*int32)(unsafe.Add(a, _consts[80]))
	jg = wV + 1
	fs = *(*int32)(unsafe.Add(a, _consts[81]))
	if jg <= fs {
		goto gp
	}
	if fs != 0 {
		goto gq
	}
	cH = float64(4096)
gr:
	if base.F64_gt(cH, float64(-2.147483649e+09)) == 0 {
		goto be
	}
	if base.F64_lt(cH, float64(2.147483648e+09)) == 0 {
		goto be
	}
	jh = base.I32_trunc_sat_f64_s(cH)
gs:
	t = jh
gt:
	if t < jg {
		t = t << 1
		goto gt
	}
	if uint32(t) < 8193 {
		goto gu
	}
	wX = Fn2538(m, t, 0)
	a = m.M
	bJ = wX
G:
	jj = 2147483647
	if uint32(bJ) < uint32(jj) {
		goto gv
	}
	fu = jj
gw:
	vP = *(*float64)(unsafe.Add(a, _consts[79]))
	if base.F64_eq(vP, float64(0)) != 0 {
		goto bf
	}
	w5 = 0
	jk = *(*int32)(unsafe.Add(a, _consts[80]))
	if jk == w5 {
		goto bf
	}
	jl = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryCopy(m, jl+fu, jl+base.I32_trunc_sat_f64_u(vP), jk)
bf:
	*(*int64)(unsafe.Add(a, _consts[82])) = 195
	w6 = 0
	*(*float64)(unsafe.Add(a, _consts[79])) = base.F64_convert_i32_u(fu)
	*(*int32)(unsafe.Add(a, _consts[81])) = t
gp:
	t8 = 0
	*(*int64)(unsafe.Add(a, uint32(jf)+8)) = t8
	*(*int64)(unsafe.Add(a, uint32(jf))) = t8
	w7 = 0
	OB = *(*float64)(unsafe.Add(a, _consts[79]))
	w8 = *(*int32)(unsafe.Add(a, _consts[80]))
	jm = 1
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(OB)+w8))) = uint8(jm)
	jn = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = jn + jm
	jo = b + 848
	jp = jn + 2
	fv = *(*int32)(unsafe.Add(a, _consts[81]))
	if jp <= fv {
		goto gx
	}
	if fv != 0 {
		goto gy
	}
	cI = float64(4096)
gz:
	if base.F64_gt(cI, float64(-2.147483649e+09)) == 0 {
		goto bg
	}
	if base.F64_lt(cI, float64(2.147483648e+09)) == 0 {
		goto bg
	}
	jq = base.I32_trunc_sat_f64_s(cI)
gA:
	u = jq
gB:
	if u < jp {
		u = u << 1
		goto gB
	}
	if uint32(u) < 8193 {
		goto gC
	}
	xa = Fn2538(m, u, 0)
	a = m.M
	bK = xa
H:
	js = 2147483647
	if uint32(bK) < uint32(js) {
		goto gD
	}
	fx = js
gE:
	vQ = *(*float64)(unsafe.Add(a, _consts[79]))
	if base.F64_eq(vQ, float64(0)) != 0 {
		goto bh
	}
	xi = 0
	jt = *(*int32)(unsafe.Add(a, _consts[80]))
	if jt == xi {
		goto bh
	}
	ju = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryCopy(m, ju+fx, ju+base.I32_trunc_sat_f64_u(vQ), jt)
bh:
	*(*int64)(unsafe.Add(a, _consts[82])) = 195
	xj = 0
	*(*float64)(unsafe.Add(a, _consts[79])) = base.F64_convert_i32_u(fx)
	*(*int32)(unsafe.Add(a, _consts[81])) = u
gx:
	t9 = 0
	*(*int64)(unsafe.Add(a, uint32(jo)+8)) = t9
	*(*int64)(unsafe.Add(a, uint32(jo))) = t9
	xk = 0
	OC = *(*float64)(unsafe.Add(a, _consts[79]))
	xl = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(OC)+xl))) = uint8(bI)
	xm = *(*int32)(unsafe.Add(a, _consts[80]))
	fK = xm + 1
bi:
	*(*int32)(unsafe.Add(a, _consts[80])) = fK
	goto a
gn:
	if 65535 < uint32(bI) {
		goto gF
	}
	jv = b + 848
	xn = 0
	xo = *(*int32)(unsafe.Add(a, _consts[80]))
	jw = xo + 1
	fy = *(*int32)(unsafe.Add(a, _consts[81]))
	if jw <= fy {
		goto gG
	}
	if fy != 0 {
		goto gH
	}
	cJ = float64(4096)
gI:
	if base.F64_gt(cJ, float64(-2.147483649e+09)) == 0 {
		goto bj
	}
	if base.F64_lt(cJ, float64(2.147483648e+09)) == 0 {
		goto bj
	}
	jx = base.I32_trunc_sat_f64_s(cJ)
gJ:
	v = jx
gK:
	if v < jw {
		v = v << 1
		goto gK
	}
	if uint32(v) < 8193 {
		goto gL
	}
	xq = Fn2538(m, v, 0)
	a = m.M
	bL = xq
I:
	jz = 2147483647
	if uint32(bL) < uint32(jz) {
		goto gM
	}
	fA = jz
gN:
	vR = *(*float64)(unsafe.Add(a, _consts[79]))
	if base.F64_eq(vR, float64(0)) != 0 {
		goto bk
	}
	xy = 0
	jA = *(*int32)(unsafe.Add(a, _consts[80]))
	if jA == xy {
		goto bk
	}
	jB = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryCopy(m, jB+fA, jB+base.I32_trunc_sat_f64_u(vR), jA)
bk:
	*(*int64)(unsafe.Add(a, _consts[82])) = 195
	xz = 0
	*(*float64)(unsafe.Add(a, _consts[79])) = base.F64_convert_i32_u(fA)
	*(*int32)(unsafe.Add(a, _consts[81])) = v
gG:
	ua = 0
	*(*int64)(unsafe.Add(a, uint32(jv)+8)) = ua
	*(*int64)(unsafe.Add(a, uint32(jv))) = ua
	xA = 0
	OD = *(*float64)(unsafe.Add(a, _consts[79]))
	xB = *(*int32)(unsafe.Add(a, _consts[80]))
	xC = 2
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(OD)+xB))) = uint8(xC)
	jC = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = jC + 1
	jD = b + 848
	jE = jC + 3
	fB = *(*int32)(unsafe.Add(a, _consts[81]))
	if jE <= fB {
		goto gO
	}
	if fB != 0 {
		goto gP
	}
	cK = float64(4096)
gQ:
	if base.F64_gt(cK, float64(-2.147483649e+09)) == 0 {
		goto bl
	}
	if base.F64_lt(cK, float64(2.147483648e+09)) == 0 {
		goto bl
	}
	jF = base.I32_trunc_sat_f64_s(cK)
gR:
	w = jF
gS:
	if w < jE {
		w = w << 1
		goto gS
	}
	if uint32(w) < 8193 {
		goto gT
	}
	xE = Fn2538(m, w, 0)
	a = m.M
	bM = xE
J:
	jH = 2147483647
	if uint32(bM) < uint32(jH) {
		goto gU
	}
	fD = jH
gV:
	vS = *(*float64)(unsafe.Add(a, _consts[79]))
	if base.F64_eq(vS, float64(0)) != 0 {
		goto bm
	}
	xM = 0
	jI = *(*int32)(unsafe.Add(a, _consts[80]))
	if jI == xM {
		goto bm
	}
	jJ = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryCopy(m, jJ+fD, jJ+base.I32_trunc_sat_f64_u(vS), jI)
bm:
	*(*int64)(unsafe.Add(a, _consts[82])) = 195
	xN = 0
	*(*float64)(unsafe.Add(a, _consts[79])) = base.F64_convert_i32_u(fD)
	*(*int32)(unsafe.Add(a, _consts[81])) = w
gO:
	ub = 0
	*(*int64)(unsafe.Add(a, uint32(jD)+8)) = ub
	*(*int64)(unsafe.Add(a, uint32(jD))) = ub
	xO = 0
	OE = *(*float64)(unsafe.Add(a, _consts[79]))
	jK = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*uint16)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(OE)+jK))) = uint16(bI)
	fK = jK + 2
	goto bi
be:
	wW = Fn2525(m, cH)
	a = m.M
	jh = wW
	goto gs
gq:
	cH = base.F64_convert_i32_s(fs)
	goto gr
gu:
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(t+7)>>3))+uint32(_consts[86]))))
	dB = int32(*(*uint16)(unsafe.Add(a, uint32(ji<<1)+uint32(_consts[15]))))
	ft = ji * 12
	aC = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[16])))
	wY = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[17])))
	if uint32(wY) <= uint32(aC) {
		goto gW
	}
	*(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[16]))) = aC + dB
	wZ = 0
	w0 = *(*int32)(unsafe.Add(a, _consts[18]))
	w1 = 254
	*(*uint8)(unsafe.Add(a, uint32(w0+int32(uint32(aC)>>4)))) = uint8(w1)
	if dB == wZ {
		bJ = aC
		goto G
	}
	w2 = 0
	w3 = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryFill(m, w3+aC, w2, dB)
	bJ = aC
	goto G
gW:
	w4 = Fn2538(m, dB, 0)
	a = m.M
	bJ = w4
	goto G
gv:
	fu = bJ
	goto gw
bg:
	w9 = Fn2525(m, cI)
	a = m.M
	jq = w9
	goto gA
gy:
	cI = base.F64_convert_i32_s(fv)
	goto gz
gC:
	jr = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(u+7)>>3))+uint32(_consts[86]))))
	dC = int32(*(*uint16)(unsafe.Add(a, uint32(jr<<1)+uint32(_consts[15]))))
	fw = jr * 12
	aD = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[16])))
	xb = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[17])))
	if uint32(xb) <= uint32(aD) {
		goto gX
	}
	*(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[16]))) = aD + dC
	xc = 0
	xd = *(*int32)(unsafe.Add(a, _consts[18]))
	xe = 254
	*(*uint8)(unsafe.Add(a, uint32(xd+int32(uint32(aD)>>4)))) = uint8(xe)
	if dC == xc {
		bK = aD
		goto H
	}
	xf = 0
	xg = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryFill(m, xg+aD, xf, dC)
	bK = aD
	goto H
gX:
	xh = Fn2538(m, dC, 0)
	a = m.M
	bK = xh
	goto H
gD:
	fx = bK
	goto gE
gF:
	jL = b + 848
	xP = 0
	xQ = *(*int32)(unsafe.Add(a, _consts[80]))
	jM = xQ + 1
	fE = *(*int32)(unsafe.Add(a, _consts[81]))
	if jM <= fE {
		goto gY
	}
	if fE != 0 {
		goto gZ
	}
	cL = float64(4096)
g0:
	if base.F64_gt(cL, float64(-2.147483649e+09)) == 0 {
		goto bn
	}
	if base.F64_lt(cL, float64(2.147483648e+09)) == 0 {
		goto bn
	}
	jN = base.I32_trunc_sat_f64_s(cL)
g1:
	x = jN
g2:
	if x < jM {
		x = x << 1
		goto g2
	}
	if uint32(x) < 8193 {
		goto g3
	}
	xS = Fn2538(m, x, 0)
	a = m.M
	bN = xS
K:
	jP = 2147483647
	if uint32(bN) < uint32(jP) {
		goto g4
	}
	fG = jP
g5:
	vT = *(*float64)(unsafe.Add(a, _consts[79]))
	if base.F64_eq(vT, float64(0)) != 0 {
		goto bo
	}
	x0 = 0
	jQ = *(*int32)(unsafe.Add(a, _consts[80]))
	if jQ == x0 {
		goto bo
	}
	jR = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryCopy(m, jR+fG, jR+base.I32_trunc_sat_f64_u(vT), jQ)
bo:
	*(*int64)(unsafe.Add(a, _consts[82])) = 195
	x1 = 0
	*(*float64)(unsafe.Add(a, _consts[79])) = base.F64_convert_i32_u(fG)
	*(*int32)(unsafe.Add(a, _consts[81])) = x
gY:
	uc = 0
	*(*int64)(unsafe.Add(a, uint32(jL)+8)) = uc
	*(*int64)(unsafe.Add(a, uint32(jL))) = uc
	x2 = 0
	OF = *(*float64)(unsafe.Add(a, _consts[79]))
	x3 = *(*int32)(unsafe.Add(a, _consts[80]))
	x4 = 29
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(OF)+x3))) = uint8(x4)
	jS = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = jS + 1
	jT = b + 848
	jU = jS + 5
	fH = *(*int32)(unsafe.Add(a, _consts[81]))
	if jU <= fH {
		goto g6
	}
	if fH != 0 {
		goto g7
	}
	cM = float64(4096)
g8:
	if base.F64_gt(cM, float64(-2.147483649e+09)) == 0 {
		goto bp
	}
	if base.F64_lt(cM, float64(2.147483648e+09)) == 0 {
		goto bp
	}
	jV = base.I32_trunc_sat_f64_s(cM)
g9:
	y = jV
ha:
	if y < jU {
		y = y << 1
		goto ha
	}
	if uint32(y) < 8193 {
		goto hb
	}
	x6 = Fn2538(m, y, 0)
	a = m.M
	bO = x6
L:
	jX = 2147483647
	if uint32(bO) < uint32(jX) {
		goto hc
	}
	fJ = jX
hd:
	vU = *(*float64)(unsafe.Add(a, _consts[79]))
	if base.F64_eq(vU, float64(0)) != 0 {
		goto bq
	}
	ye = 0
	jY = *(*int32)(unsafe.Add(a, _consts[80]))
	if jY == ye {
		goto bq
	}
	jZ = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryCopy(m, jZ+fJ, jZ+base.I32_trunc_sat_f64_u(vU), jY)
bq:
	*(*int64)(unsafe.Add(a, _consts[82])) = 195
	yf = 0
	*(*float64)(unsafe.Add(a, _consts[79])) = base.F64_convert_i32_u(fJ)
	*(*int32)(unsafe.Add(a, _consts[81])) = y
g6:
	ud = 0
	*(*int64)(unsafe.Add(a, uint32(jT)+8)) = ud
	*(*int64)(unsafe.Add(a, uint32(jT))) = ud
	yg = 0
	OG = *(*float64)(unsafe.Add(a, _consts[79]))
	yh = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(OG)+yh))) = bI
	yi = *(*int32)(unsafe.Add(a, _consts[80]))
	fK = yi + 4
	goto bi
bj:
	xp = Fn2525(m, cJ)
	a = m.M
	jx = xp
	goto gJ
gH:
	cJ = base.F64_convert_i32_s(fy)
	goto gI
gL:
	jy = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(v+7)>>3))+uint32(_consts[86]))))
	dD = int32(*(*uint16)(unsafe.Add(a, uint32(jy<<1)+uint32(_consts[15]))))
	fz = jy * 12
	aE = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[16])))
	xr = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[17])))
	if uint32(xr) <= uint32(aE) {
		goto he
	}
	*(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[16]))) = aE + dD
	xs = 0
	xt = *(*int32)(unsafe.Add(a, _consts[18]))
	xu = 254
	*(*uint8)(unsafe.Add(a, uint32(xt+int32(uint32(aE)>>4)))) = uint8(xu)
	if dD == xs {
		bL = aE
		goto I
	}
	xv = 0
	xw = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryFill(m, xw+aE, xv, dD)
	bL = aE
	goto I
he:
	xx = Fn2538(m, dD, 0)
	a = m.M
	bL = xx
	goto I
gM:
	fA = bL
	goto gN
bl:
	xD = Fn2525(m, cK)
	a = m.M
	jF = xD
	goto gR
gP:
	cK = base.F64_convert_i32_s(fB)
	goto gQ
gT:
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(w+7)>>3))+uint32(_consts[86]))))
	dE = int32(*(*uint16)(unsafe.Add(a, uint32(jG<<1)+uint32(_consts[15]))))
	fC = jG * 12
	aF = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[16])))
	xF = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[17])))
	if uint32(xF) <= uint32(aF) {
		goto hf
	}
	*(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[16]))) = aF + dE
	xG = 0
	xH = *(*int32)(unsafe.Add(a, _consts[18]))
	xI = 254
	*(*uint8)(unsafe.Add(a, uint32(xH+int32(uint32(aF)>>4)))) = uint8(xI)
	if dE == xG {
		bM = aF
		goto J
	}
	xJ = 0
	xK = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryFill(m, xK+aF, xJ, dE)
	bM = aF
	goto J
hf:
	xL = Fn2538(m, dE, 0)
	a = m.M
	bM = xL
	goto J
gU:
	fD = bM
	goto gV
bn:
	xR = Fn2525(m, cL)
	a = m.M
	jN = xR
	goto g1
gZ:
	cL = base.F64_convert_i32_s(fE)
	goto g0
g3:
	jO = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(x+7)>>3))+uint32(_consts[86]))))
	dF = int32(*(*uint16)(unsafe.Add(a, uint32(jO<<1)+uint32(_consts[15]))))
	fF = jO * 12
	aG = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[16])))
	xT = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[17])))
	if uint32(xT) <= uint32(aG) {
		goto hg
	}
	*(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[16]))) = aG + dF
	xU = 0
	xV = *(*int32)(unsafe.Add(a, _consts[18]))
	xW = 254
	*(*uint8)(unsafe.Add(a, uint32(xV+int32(uint32(aG)>>4)))) = uint8(xW)
	if dF == xU {
		bN = aG
		goto K
	}
	xX = 0
	xY = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryFill(m, xY+aG, xX, dF)
	bN = aG
	goto K
hg:
	xZ = Fn2538(m, dF, 0)
	a = m.M
	bN = xZ
	goto K
g4:
	fG = bN
	goto g5
bp:
	x5 = Fn2525(m, cM)
	a = m.M
	jV = x5
	goto g9
g7:
	cM = base.F64_convert_i32_s(fH)
	goto g8
hb:
	jW = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(y+7)>>3))+uint32(_consts[86]))))
	dG = int32(*(*uint16)(unsafe.Add(a, uint32(jW<<1)+uint32(_consts[15]))))
	fI = jW * 12
	aH = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[16])))
	x7 = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[17])))
	if uint32(x7) <= uint32(aH) {
		goto hh
	}
	*(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[16]))) = aH + dG
	x8 = 0
	x9 = *(*int32)(unsafe.Add(a, _consts[18]))
	ya = 254
	*(*uint8)(unsafe.Add(a, uint32(x9+int32(uint32(aH)>>4)))) = uint8(ya)
	if dG == x8 {
		bO = aH
		goto L
	}
	yb = 0
	yc = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryFill(m, yc+aH, yb, dG)
	bO = aH
	goto L
hh:
	yd = Fn2538(m, dG, 0)
	a = m.M
	bO = yd
	goto L
hc:
	fJ = bO
	goto hd
fW:
	OI = *(*float64)(unsafe.Add(a, _consts[78]))
	dK = base.I32_trunc_sat_f64_u(OI)
	j7 = c + dK
	fO = dH << 3
	j8 = j7 + fO
	yA = *(*int32)(unsafe.Add(a, uint32(j8)))
	yB = *(*int32)(unsafe.Add(a, uint32(j8)+4))
	if yA != yB {
		dL = dK
		goto D
	}
	j9 = fO + 8
	ka = j7 + j9
	yC = *(*int32)(unsafe.Add(a, uint32(ka)))
	kb = *(*int32)(unsafe.Add(a, uint32(ka)+4))
	if yC != kb {
		dL = dK
		goto D
	}
	if 55295 < kb {
		dL = dK
		goto D
	}
	kc = b + 848
	yD = 3
	yE = 0
	yF = m.G0
	kd = 16
	fP = yF - kd
	m.G0 = fP
	ke = 1
	Fn1042(m, fP, ke)
	a = m.M
	yG = *(*int32)(unsafe.Add(a, _consts[3]))
	OJ = *(*float64)(unsafe.Add(a, _consts[79]))
	yH = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*uint8)(unsafe.Add(a, uint32(yG+base.I32_trunc_sat_f64_u(OJ)+yH))) = uint8(yD)
	uf = 0
	*(*int64)(unsafe.Add(a, uint32(kc))) = uf
	*(*int64)(unsafe.Add(a, uint32(kc)+8)) = uf
	yI = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = yI + ke
	m.G0 = fP + kd
	kf = b + 848
	yJ = 0
	OK = *(*float64)(unsafe.Add(a, _consts[78]))
	yK = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(OK)+fO)))
	yL = m.G0
	kg = 16
	fQ = yL - kg
	m.G0 = fQ
	kh = 2
	Fn1042(m, fQ, kh)
	a = m.M
	ug = 0
	*(*int64)(unsafe.Add(a, uint32(kf))) = ug
	*(*int64)(unsafe.Add(a, uint32(kf)+8)) = ug
	ki = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = ki + kh
	yM = *(*int32)(unsafe.Add(a, _consts[3]))
	OL = *(*float64)(unsafe.Add(a, _consts[79]))
	*(*uint16)(unsafe.Add(a, uint32(ki+(yM+base.I32_trunc_sat_f64_u(OL))))) = uint16(yK)
	m.G0 = fQ + kg
	kj = b + 848
	yN = 0
	OM = *(*float64)(unsafe.Add(a, _consts[78]))
	yO = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(OM)+j9)))
	yP = m.G0
	kk = 16
	fR = yP - kk
	m.G0 = fR
	kl = 2
	Fn1042(m, fR, kl)
	a = m.M
	uh = 0
	*(*int64)(unsafe.Add(a, uint32(kj))) = uh
	*(*int64)(unsafe.Add(a, uint32(kj)+8)) = uh
	km = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = km + kl
	yQ = *(*int32)(unsafe.Add(a, _consts[3]))
	ON = *(*float64)(unsafe.Add(a, _consts[79]))
	*(*uint16)(unsafe.Add(a, uint32(km+(yQ+base.I32_trunc_sat_f64_u(ON))))) = uint16(yO)
	m.G0 = fR + kk
	goto a
fV:
	j0 = b + 848
	yj = 0
	yk = *(*int32)(unsafe.Add(a, _consts[80]))
	j1 = yk + 1
	fL = *(*int32)(unsafe.Add(a, _consts[81]))
	if j1 <= fL {
		goto hi
	}
	if fL != 0 {
		goto hj
	}
	cN = float64(4096)
hk:
	if base.F64_gt(cN, float64(-2.147483649e+09)) == 0 {
		goto br
	}
	if base.F64_lt(cN, float64(2.147483648e+09)) == 0 {
		goto br
	}
	j2 = base.I32_trunc_sat_f64_s(cN)
hl:
	z = j2
hm:
	if z < j1 {
		z = z << 1
		goto hm
	}
	if uint32(z) < 8193 {
		goto hn
	}
	ym = Fn2538(m, z, 0)
	a = m.M
	bP = ym
M:
	j4 = 2147483647
	if uint32(bP) < uint32(j4) {
		goto ho
	}
	fN = j4
hp:
	vV = *(*float64)(unsafe.Add(a, _consts[79]))
	if base.F64_eq(vV, float64(0)) != 0 {
		goto bs
	}
	yu = 0
	j5 = *(*int32)(unsafe.Add(a, _consts[80]))
	if j5 == yu {
		goto bs
	}
	j6 = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryCopy(m, j6+fN, j6+base.I32_trunc_sat_f64_u(vV), j5)
bs:
	*(*int64)(unsafe.Add(a, _consts[82])) = 195
	yv = 0
	*(*float64)(unsafe.Add(a, _consts[79])) = base.F64_convert_i32_u(fN)
	*(*int32)(unsafe.Add(a, _consts[81])) = z
hi:
	ue = 0
	*(*int64)(unsafe.Add(a, uint32(j0)+8)) = ue
	*(*int64)(unsafe.Add(a, uint32(j0))) = ue
	yw = 0
	OH = *(*float64)(unsafe.Add(a, _consts[79]))
	yx = *(*int32)(unsafe.Add(a, _consts[80]))
	yy = 28
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(OH)+yx))) = uint8(yy)
	yz = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = yz + 1
	goto a
br:
	yl = Fn2525(m, cN)
	a = m.M
	j2 = yl
	goto hl
hj:
	cN = base.F64_convert_i32_s(fL)
	goto hk
hn:
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(z+7)>>3))+uint32(_consts[86]))))
	dJ = int32(*(*uint16)(unsafe.Add(a, uint32(j3<<1)+uint32(_consts[15]))))
	fM = j3 * 12
	aI = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[16])))
	yn = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[17])))
	if uint32(yn) <= uint32(aI) {
		goto hq
	}
	*(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[16]))) = aI + dJ
	yo = 0
	yp = *(*int32)(unsafe.Add(a, _consts[18]))
	yq = 254
	*(*uint8)(unsafe.Add(a, uint32(yp+int32(uint32(aI)>>4)))) = uint8(yq)
	if dJ == yo {
		bP = aI
		goto M
	}
	yr = 0
	ys = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryFill(m, ys+aI, yr, dJ)
	bP = aI
	goto M
hq:
	yt = Fn2538(m, dJ, 0)
	a = m.M
	bP = yt
	goto M
ho:
	fN = bP
	goto hp
fX:
	kO = b + 848
	zp = 0
	zq = *(*int32)(unsafe.Add(a, _consts[80]))
	kP = zq + 1
	f1 = *(*int32)(unsafe.Add(a, _consts[81]))
	if kP <= f1 {
		goto hr
	}
	if f1 != 0 {
		goto hs
	}
	cQ = float64(4096)
ht:
	if base.F64_gt(cQ, float64(-2.147483649e+09)) == 0 {
		goto bt
	}
	if base.F64_lt(cQ, float64(2.147483648e+09)) == 0 {
		goto bt
	}
	kQ = base.I32_trunc_sat_f64_s(cQ)
hu:
	C = kQ
hv:
	if C < kP {
		C = C << 1
		goto hv
	}
	if uint32(C) < 8193 {
		goto hw
	}
	zs = Fn2538(m, C, 0)
	a = m.M
	bT = zs
N:
	kS = 2147483647
	if uint32(bT) < uint32(kS) {
		goto hx
	}
	f3 = kS
hy:
	v0 = *(*float64)(unsafe.Add(a, _consts[79]))
	if base.F64_eq(v0, float64(0)) != 0 {
		goto bu
	}
	zA = 0
	kT = *(*int32)(unsafe.Add(a, _consts[80]))
	if kT == zA {
		goto bu
	}
	kU = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryCopy(m, kU+f3, kU+base.I32_trunc_sat_f64_u(v0), kT)
bu:
	*(*int64)(unsafe.Add(a, _consts[82])) = 195
	zB = 0
	*(*float64)(unsafe.Add(a, _consts[79])) = base.F64_convert_i32_u(f3)
	*(*int32)(unsafe.Add(a, _consts[81])) = C
hr:
	uk = 0
	*(*int64)(unsafe.Add(a, uint32(kO)+8)) = uk
	*(*int64)(unsafe.Add(a, uint32(kO))) = uk
	zC = 0
	OT = *(*float64)(unsafe.Add(a, _consts[79]))
	zD = *(*int32)(unsafe.Add(a, _consts[80]))
	zE = 5
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(OT)+zD))) = uint8(zE)
	zF = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = zF + 1
	Fn1221(m, b+848, dH, dI)
	a = m.M
	goto a
ba:
	yU = Fn2525(m, cO)
	a = m.M
	kq = yU
	goto f1
fZ:
	cO = base.F64_convert_i32_s(fS)
	goto f0
f3:
	kr = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(A+7)>>3))+uint32(_consts[86]))))
	dM = int32(*(*uint16)(unsafe.Add(a, uint32(kr<<1)+uint32(_consts[15]))))
	fT = kr * 12
	aJ = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[16])))
	yW = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[17])))
	if uint32(yW) <= uint32(aJ) {
		goto hz
	}
	*(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[16]))) = aJ + dM
	yX = 0
	yY = *(*int32)(unsafe.Add(a, _consts[18]))
	yZ = 254
	*(*uint8)(unsafe.Add(a, uint32(yY+int32(uint32(aJ)>>4)))) = uint8(yZ)
	if dM == yX {
		bQ = aJ
		goto E
	}
	y0 = 0
	y1 = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryFill(m, y1+aJ, y0, dM)
	bQ = aJ
	goto E
hz:
	y2 = Fn2538(m, dM, 0)
	a = m.M
	bQ = y2
	goto E
f4:
	fU = bQ
	goto f5
bc:
	y8 = Fn2525(m, cP)
	a = m.M
	ky = y8
	goto f9
f7:
	cP = base.F64_convert_i32_s(fW)
	goto f8
gb:
	kz = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(B+7)>>3))+uint32(_consts[86]))))
	dN = int32(*(*uint16)(unsafe.Add(a, uint32(kz<<1)+uint32(_consts[15]))))
	fX = kz * 12
	aK = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[16])))
	za = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[17])))
	if uint32(za) <= uint32(aK) {
		goto hA
	}
	*(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[16]))) = aK + dN
	zb = 0
	zc = *(*int32)(unsafe.Add(a, _consts[18]))
	zd = 254
	*(*uint8)(unsafe.Add(a, uint32(zc+int32(uint32(aK)>>4)))) = uint8(zd)
	if dN == zb {
		bR = aK
		goto F
	}
	ze = 0
	zf = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryFill(m, zf+aK, ze, dN)
	bR = aK
	goto F
hA:
	zg = Fn2538(m, dN, 0)
	a = m.M
	bR = zg
	goto F
gc:
	fY = bR
	goto gd
gh:
	kJ = kH
	goto gi
gj:
	fZ = 2147483647
	goto gk
gl:
	f0 = 2147483647
	goto gm
bt:
	zr = Fn2525(m, cQ)
	a = m.M
	kQ = zr
	goto hu
hs:
	cQ = base.F64_convert_i32_s(f1)
	goto ht
hw:
	kR = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(C+7)>>3))+uint32(_consts[86]))))
	dQ = int32(*(*uint16)(unsafe.Add(a, uint32(kR<<1)+uint32(_consts[15]))))
	f2 = kR * 12
	aL = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[16])))
	zt = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[17])))
	if uint32(zt) <= uint32(aL) {
		goto hB
	}
	*(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[16]))) = aL + dQ
	zu = 0
	zv = *(*int32)(unsafe.Add(a, _consts[18]))
	zw = 254
	*(*uint8)(unsafe.Add(a, uint32(zv+int32(uint32(aL)>>4)))) = uint8(zw)
	if dQ == zu {
		bT = aL
		goto N
	}
	zx = 0
	zy = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryFill(m, zy+aL, zx, dQ)
	bT = aL
	goto N
hB:
	zz = Fn2538(m, dQ, 0)
	a = m.M
	bT = zz
	goto N
hx:
	f3 = bT
	goto hy
a8:
	zI = Fn2525(m, cR)
	a = m.M
	kX = zI
	goto fQ
fO:
	cR = base.F64_convert_i32_s(f4)
	goto fP
fS:
	kY = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(D+7)>>3))+uint32(_consts[86]))))
	dR = int32(*(*uint16)(unsafe.Add(a, uint32(kY<<1)+uint32(_consts[15]))))
	f5 = kY * 12
	aM = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[16])))
	zK = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[17])))
	if uint32(zK) <= uint32(aM) {
		goto hC
	}
	*(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[16]))) = aM + dR
	zL = 0
	zM = *(*int32)(unsafe.Add(a, _consts[18]))
	zN = 254
	*(*uint8)(unsafe.Add(a, uint32(zM+int32(uint32(aM)>>4)))) = uint8(zN)
	if dR == zL {
		bU = aM
		goto C
	}
	zO = 0
	zP = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryFill(m, zP+aM, zO, dR)
	bU = aM
	goto C
hC:
	zQ = Fn2538(m, dR, 0)
	a = m.M
	bU = zQ
	goto C
fT:
	f6 = bU
	goto fU
fC:
	v2 = float64(34)
	goto fD
a5:
	if base.F64_lt(bB, float64(0)) != 0 {
		goto hD
	}
	k3 = 2147483647
hE:
	if base.F64_ne(bB, bB) != 0 {
		goto hF
	}
	k4 = k3
hG:
	k5 = k4
	goto fE
hD:
	k3 = -2147483648
	goto hE
hF:
	k4 = 0
	goto hG
a6:
	zZ = Fn2525(m, cS)
	a = m.M
	k8 = zZ
	goto fI
fG:
	cS = base.F64_convert_i32_s(f7)
	goto fH
fK:
	k9 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(E+7)>>3))+uint32(_consts[86]))))
	dS = int32(*(*uint16)(unsafe.Add(a, uint32(k9<<1)+uint32(_consts[15]))))
	f8 = k9 * 12
	aN = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[16])))
	z1 = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[17])))
	if uint32(z1) <= uint32(aN) {
		goto hH
	}
	*(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[16]))) = aN + dS
	z2 = 0
	z3 = *(*int32)(unsafe.Add(a, _consts[18]))
	z4 = 254
	*(*uint8)(unsafe.Add(a, uint32(z3+int32(uint32(aN)>>4)))) = uint8(z4)
	if dS == z2 {
		bV = aN
		goto B
	}
	z5 = 0
	z6 = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryFill(m, z6+aN, z5, dS)
	bV = aN
	goto B
hH:
	z7 = Fn2538(m, dS, 0)
	a = m.M
	bV = z7
	goto B
fL:
	f9 = bV
	goto fM
eU:
	A9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	lP = b + 848
	Ba = 0
	Bb = *(*int32)(unsafe.Add(a, _consts[80]))
	lQ = Bb + 1
	gm = *(*int32)(unsafe.Add(a, _consts[81]))
	if lQ <= gm {
		goto hI
	}
	if gm != 0 {
		goto hJ
	}
	cW = float64(4096)
hK:
	if base.F64_gt(cW, float64(-2.147483649e+09)) == 0 {
		goto bv
	}
	if base.F64_lt(cW, float64(2.147483648e+09)) == 0 {
		goto bv
	}
	lR = base.I32_trunc_sat_f64_s(cW)
hL:
	I = lR
hM:
	if I < lQ {
		I = I << 1
		goto hM
	}
	if uint32(I) < 8193 {
		goto hN
	}
	Bd = Fn2538(m, I, 0)
	a = m.M
	b0 = Bd
O:
	lT = 2147483647
	if uint32(b0) < uint32(lT) {
		goto hO
	}
	gp = lT
hP:
	v8 = *(*float64)(unsafe.Add(a, _consts[79]))
	if base.F64_eq(v8, float64(0)) != 0 {
		goto bw
	}
	Bl = 0
	lU = *(*int32)(unsafe.Add(a, _consts[80]))
	if lU == Bl {
		goto bw
	}
	lV = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryCopy(m, lV+gp, lV+base.I32_trunc_sat_f64_u(v8), lU)
bw:
	*(*int64)(unsafe.Add(a, _consts[82])) = 195
	Bm = 0
	*(*float64)(unsafe.Add(a, _consts[79])) = base.F64_convert_i32_u(gp)
	*(*int32)(unsafe.Add(a, _consts[81])) = I
hI:
	us = 0
	*(*int64)(unsafe.Add(a, uint32(lP)+8)) = us
	*(*int64)(unsafe.Add(a, uint32(lP))) = us
	Bn = 0
	O3 = *(*float64)(unsafe.Add(a, _consts[79]))
	Bo = *(*int32)(unsafe.Add(a, _consts[80]))
	if A9 != 0 {
		goto hQ
	}
	lW = 20
hR:
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(O3)+Bo))) = uint8(lW)
	Bp = 0
	lX = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = lX + 1
	lY = b + 848
	lZ = lX + 3
	gq = *(*int32)(unsafe.Add(a, _consts[81]))
	if lZ <= gq {
		goto hS
	}
	if gq != 0 {
		goto hT
	}
	cX = float64(4096)
hU:
	if base.F64_gt(cX, float64(-2.147483649e+09)) == 0 {
		goto bx
	}
	if base.F64_lt(cX, float64(2.147483648e+09)) == 0 {
		goto bx
	}
	l3 = base.I32_trunc_sat_f64_s(cX)
hV:
	J = l3
hW:
	if J < lZ {
		J = J << 1
		goto hW
	}
	if uint32(J) < 8193 {
		goto hX
	}
	Br = Fn2538(m, J, 0)
	a = m.M
	b1 = Br
P:
	l5 = 2147483647
	if uint32(b1) < uint32(l5) {
		goto hY
	}
	gs = l5
hZ:
	v9 = *(*float64)(unsafe.Add(a, _consts[79]))
	if base.F64_eq(v9, float64(0)) != 0 {
		goto by
	}
	Bz = 0
	l6 = *(*int32)(unsafe.Add(a, _consts[80]))
	if l6 == Bz {
		goto by
	}
	l7 = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryCopy(m, l7+gs, l7+base.I32_trunc_sat_f64_u(v9), l6)
by:
	*(*int64)(unsafe.Add(a, _consts[82])) = 195
	BA = 0
	*(*float64)(unsafe.Add(a, _consts[79])) = base.F64_convert_i32_u(gs)
	*(*int32)(unsafe.Add(a, _consts[81])) = J
hS:
	ut = 0
	*(*int64)(unsafe.Add(a, uint32(lY)+8)) = ut
	*(*int64)(unsafe.Add(a, uint32(lY))) = ut
	BB = 0
	l8 = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = l8 + 2
	O4 = *(*float64)(unsafe.Add(a, _consts[79]))
	*(*uint16)(unsafe.Add(a, uint32(l8+(c+base.I32_trunc_sat_f64_u(O4))))) = uint16(dT)
	goto a
eW:
	le = -1
	goto eX
bz:
	OX = *(*float64)(unsafe.Add(a, uint32(b)+848))
	bC = OX
	goto f
aW:
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = i7
	un = 1
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = un
	NL = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = NL
	NM = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = NM
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = un
	NN = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = NN
	Fn1154(m, b+848, b+320, b+304)
	a = m.M
	Ah = m.ExcPending
	if Ah != 0 {
		goto b
	}
	goto bz
eY:
	if bz&4398046511104 != 0 {
		lf = b + 848
		*(*int64)(unsafe.Add(a, uint32(lf)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(lf))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bz)), float64(2.251799813685248e+15))
		goto bz
	}
	bC = base.F64_convert_i32_u(base.I32_wrap_i64(bz))
	goto f
b:
	return
aX:
	Al = Fn2525(m, cT)
	a = m.M
	lj = Al
	goto e2
e0:
	cT = base.F64_convert_i32_s(gb)
	goto e1
e4:
	lk = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(F+7)>>3))+uint32(_consts[86]))))
	dU = int32(*(*uint16)(unsafe.Add(a, uint32(lk<<1)+uint32(_consts[15]))))
	gc = lk * 12
	aP = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[16])))
	An = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[17])))
	if uint32(An) <= uint32(aP) {
		goto h0
	}
	*(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[16]))) = aP + dU
	Ao = 0
	Ap = *(*int32)(unsafe.Add(a, _consts[18]))
	Aq = 254
	*(*uint8)(unsafe.Add(a, uint32(Ap+int32(uint32(aP)>>4)))) = uint8(Aq)
	if dU == Ao {
		bW = aP
		goto y
	}
	Ar = 0
	As = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryFill(m, As+aP, Ar, dU)
	bW = aP
	goto y
h0:
	At = Fn2538(m, dU, 0)
	a = m.M
	bW = At
	goto y
e5:
	gd = bW
	goto e6
e7:
	lo = 39
	goto e8
fa:
	lp = -2147483648
	goto fb
fc:
	lq = 0
	goto fd
aZ:
	AC = Fn2525(m, cU)
	a = m.M
	lu = AC
	goto fh
ff:
	cU = base.F64_convert_i32_s(gf)
	goto fg
fj:
	lv = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(G+7)>>3))+uint32(_consts[86]))))
	dV = int32(*(*uint16)(unsafe.Add(a, uint32(lv<<1)+uint32(_consts[15]))))
	gg = lv * 12
	aR = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[16])))
	AE = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[17])))
	if uint32(AE) <= uint32(aR) {
		goto h1
	}
	*(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[16]))) = aR + dV
	AF = 0
	AG = *(*int32)(unsafe.Add(a, _consts[18]))
	AH = 254
	*(*uint8)(unsafe.Add(a, uint32(AG+int32(uint32(aR)>>4)))) = uint8(AH)
	if dV == AF {
		bX = aR
		goto z
	}
	AI = 0
	AJ = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryFill(m, AJ+aR, AI, dV)
	bX = aR
	goto z
h1:
	AK = Fn2538(m, dV, 0)
	a = m.M
	bX = AK
	goto z
fk:
	gh = bX
	goto fl
fo:
	lA = -1
	goto fp
bA:
	O1 = *(*float64)(unsafe.Add(a, uint32(b)+848))
	n = O1
	goto g
a1:
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = fm
	uq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = uq
	NO = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = NO
	NP = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = NP
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = uq
	NQ = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = NQ
	Fn1154(m, b+848, b+288, b+272)
	a = m.M
	AS = m.ExcPending
	if AS != 0 {
		goto b
	}
	goto bA
fq:
	if bA&4398046511104 != 0 {
		lB = b + 848
		*(*int64)(unsafe.Add(a, uint32(lB)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(lB))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(bA)), float64(2.251799813685248e+15))
		goto bA
	}
	n = base.F64_convert_i32_u(base.I32_wrap_i64(bA))
	goto g
a2:
	if base.F64_lt(n, float64(0)) != 0 {
		goto h2
	}
	lC = 2147483647
h3:
	if base.F64_ne(n, n) != 0 {
		goto h4
	}
	lD = lC
h5:
	lE = lD
	goto fr
h2:
	lC = -2147483648
	goto h3
h4:
	lD = 0
	goto h5
a3:
	AV = Fn2525(m, cV)
	a = m.M
	lH = AV
	goto fv
ft:
	cV = base.F64_convert_i32_s(gi)
	goto fu
fx:
	lI = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(H+7)>>3))+uint32(_consts[86]))))
	dW = int32(*(*uint16)(unsafe.Add(a, uint32(lI<<1)+uint32(_consts[15]))))
	gj = lI * 12
	aT = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[16])))
	AX = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[17])))
	if uint32(AX) <= uint32(aT) {
		goto h6
	}
	*(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[16]))) = aT + dW
	AY = 0
	AZ = *(*int32)(unsafe.Add(a, _consts[18]))
	A0 = 254
	*(*uint8)(unsafe.Add(a, uint32(AZ+int32(uint32(aT)>>4)))) = uint8(A0)
	if dW == AY {
		bZ = aT
		goto A
	}
	A1 = 0
	A2 = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryFill(m, A2+aT, A1, dW)
	bZ = aT
	goto A
h6:
	A3 = Fn2538(m, dW, 0)
	a = m.M
	bZ = A3
	goto A
fy:
	gk = bZ
	goto fz
fA:
	gl = 2147483647
	goto fB
bv:
	Bc = Fn2525(m, cW)
	a = m.M
	lR = Bc
	goto hL
hJ:
	cW = base.F64_convert_i32_s(gm)
	goto hK
hN:
	lS = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(I+7)>>3))+uint32(_consts[86]))))
	dX = int32(*(*uint16)(unsafe.Add(a, uint32(lS<<1)+uint32(_consts[15]))))
	gn = lS * 12
	aU = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[16])))
	Be = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[17])))
	if uint32(Be) <= uint32(aU) {
		goto h7
	}
	*(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[16]))) = aU + dX
	Bf = 0
	Bg = *(*int32)(unsafe.Add(a, _consts[18]))
	Bh = 254
	*(*uint8)(unsafe.Add(a, uint32(Bg+int32(uint32(aU)>>4)))) = uint8(Bh)
	if dX == Bf {
		b0 = aU
		goto O
	}
	Bi = 0
	Bj = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryFill(m, Bj+aU, Bi, dX)
	b0 = aU
	goto O
h7:
	Bk = Fn2538(m, dX, 0)
	a = m.M
	b0 = Bk
	goto O
hO:
	gp = b0
	goto hP
hQ:
	lW = 38
	goto hR
bx:
	Bq = Fn2525(m, cX)
	a = m.M
	l3 = Bq
	goto hV
hT:
	cX = base.F64_convert_i32_s(gq)
	goto hU
hX:
	l4 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(J+7)>>3))+uint32(_consts[86]))))
	dY = int32(*(*uint16)(unsafe.Add(a, uint32(l4<<1)+uint32(_consts[15]))))
	gr = l4 * 12
	aV = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[16])))
	Bs = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[17])))
	if uint32(Bs) <= uint32(aV) {
		goto h8
	}
	*(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[16]))) = aV + dY
	Bt = 0
	Bu = *(*int32)(unsafe.Add(a, _consts[18]))
	Bv = 254
	*(*uint8)(unsafe.Add(a, uint32(Bu+int32(uint32(aV)>>4)))) = uint8(Bv)
	if dY == Bt {
		b1 = aV
		goto P
	}
	Bw = 0
	Bx = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryFill(m, Bx+aV, Bw, dY)
	b1 = aV
	goto P
h8:
	By = Fn2538(m, dY, 0)
	a = m.M
	b1 = By
	goto P
hY:
	gs = b1
	goto hZ
aK:
	BE = Fn2525(m, cY)
	a = m.M
	mc = BE
	goto ea
d8:
	cY = base.F64_convert_i32_s(gt)
	goto d9
ec:
	md = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(K+7)>>3))+uint32(_consts[86]))))
	dZ = int32(*(*uint16)(unsafe.Add(a, uint32(md<<1)+uint32(_consts[15]))))
	gu = md * 12
	aW = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[16])))
	BG = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[17])))
	if uint32(BG) <= uint32(aW) {
		goto h9
	}
	*(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[16]))) = aW + dZ
	BH = 0
	BI = *(*int32)(unsafe.Add(a, _consts[18]))
	BJ = 254
	*(*uint8)(unsafe.Add(a, uint32(BI+int32(uint32(aW)>>4)))) = uint8(BJ)
	if dZ == BH {
		b2 = aW
		goto s
	}
	BK = 0
	BL = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryFill(m, BL+aW, BK, dZ)
	b2 = aW
	goto s
h9:
	BM = Fn2538(m, dZ, 0)
	a = m.M
	b2 = BM
	goto s
ed:
	gv = b2
	goto ee
aM:
	BS = Fn2525(m, cZ)
	a = m.M
	mk = BS
	goto ei
eg:
	cZ = base.F64_convert_i32_s(gw)
	goto eh
ek:
	ml = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(L+7)>>3))+uint32(_consts[86]))))
	d0 = int32(*(*uint16)(unsafe.Add(a, uint32(ml<<1)+uint32(_consts[15]))))
	gx = ml * 12
	aX = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[16])))
	BU = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[17])))
	if uint32(BU) <= uint32(aX) {
		goto ia
	}
	*(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[16]))) = aX + d0
	BV = 0
	BW = *(*int32)(unsafe.Add(a, _consts[18]))
	BX = 254
	*(*uint8)(unsafe.Add(a, uint32(BW+int32(uint32(aX)>>4)))) = uint8(BX)
	if d0 == BV {
		b3 = aX
		goto t
	}
	BY = 0
	BZ = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryFill(m, BZ+aX, BY, d0)
	b3 = aX
	goto t
ia:
	B0 = Fn2538(m, d0, 0)
	a = m.M
	b3 = B0
	goto t
el:
	gy = b3
	goto em
aO:
	B5 = Fn2525(m, c0)
	a = m.M
	ms = B5
	goto eq
eo:
	c0 = base.F64_convert_i32_s(gz)
	goto ep
es:
	mt = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(N+7)>>3))+uint32(_consts[86]))))
	d1 = int32(*(*uint16)(unsafe.Add(a, uint32(mt<<1)+uint32(_consts[15]))))
	gA = mt * 12
	aY = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[16])))
	B7 = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[17])))
	if uint32(B7) <= uint32(aY) {
		goto ib
	}
	*(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[16]))) = aY + d1
	B8 = 0
	B9 = *(*int32)(unsafe.Add(a, _consts[18]))
	Ca = 254
	*(*uint8)(unsafe.Add(a, uint32(B9+int32(uint32(aY)>>4)))) = uint8(Ca)
	if d1 == B8 {
		b4 = aY
		goto u
	}
	Cb = 0
	Cc = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryFill(m, Cc+aY, Cb, d1)
	b4 = aY
	goto u
ib:
	Cd = Fn2538(m, d1, 0)
	a = m.M
	b4 = Cd
	goto u
et:
	gB = b4
	goto eu
aQ:
	Cm = Fn2525(m, c1)
	a = m.M
	mA = Cm
	goto ez
ex:
	c1 = base.F64_convert_i32_s(gC)
	goto ey
eB:
	mB = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(O+7)>>3))+uint32(_consts[86]))))
	d2 = int32(*(*uint16)(unsafe.Add(a, uint32(mB<<1)+uint32(_consts[15]))))
	gD = mB * 12
	aZ = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[16])))
	Co = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[17])))
	if uint32(Co) <= uint32(aZ) {
		goto ic
	}
	*(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[16]))) = aZ + d2
	Cp = 0
	Cq = *(*int32)(unsafe.Add(a, _consts[18]))
	Cr = 254
	*(*uint8)(unsafe.Add(a, uint32(Cq+int32(uint32(aZ)>>4)))) = uint8(Cr)
	if d2 == Cp {
		b5 = aZ
		goto v
	}
	Cs = 0
	Ct = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryFill(m, Ct+aZ, Cs, d2)
	b5 = aZ
	goto v
ic:
	Cu = Fn2538(m, d2, 0)
	a = m.M
	b5 = Cu
	goto v
eC:
	gE = b5
	goto eD
aS:
	CA = Fn2525(m, c2)
	a = m.M
	mI = CA
	goto eH
eF:
	c2 = base.F64_convert_i32_s(gF)
	goto eG
eJ:
	mJ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(P+7)>>3))+uint32(_consts[86]))))
	d3 = int32(*(*uint16)(unsafe.Add(a, uint32(mJ<<1)+uint32(_consts[15]))))
	gG = mJ * 12
	a0 = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[16])))
	CC = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[17])))
	if uint32(CC) <= uint32(a0) {
		goto id
	}
	*(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[16]))) = a0 + d3
	CD = 0
	CE = *(*int32)(unsafe.Add(a, _consts[18]))
	CF = 254
	*(*uint8)(unsafe.Add(a, uint32(CE+int32(uint32(a0)>>4)))) = uint8(CF)
	if d3 == CD {
		b6 = a0
		goto w
	}
	CG = 0
	CH = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryFill(m, CH+a0, CG, d3)
	b6 = a0
	goto w
id:
	CI = Fn2538(m, d3, 0)
	a = m.M
	b6 = CI
	goto w
eK:
	gH = b6
	goto eL
aU:
	CN = Fn2525(m, c3)
	a = m.M
	mQ = CN
	goto eP
eN:
	c3 = base.F64_convert_i32_s(gI)
	goto eO
eR:
	mR = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Q+7)>>3))+uint32(_consts[86]))))
	d4 = int32(*(*uint16)(unsafe.Add(a, uint32(mR<<1)+uint32(_consts[15]))))
	gJ = mR * 12
	a1 = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[16])))
	CP = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[17])))
	if uint32(CP) <= uint32(a1) {
		goto ie
	}
	*(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[16]))) = a1 + d4
	CQ = 0
	CR = *(*int32)(unsafe.Add(a, _consts[18]))
	CS = 254
	*(*uint8)(unsafe.Add(a, uint32(CR+int32(uint32(a1)>>4)))) = uint8(CS)
	if d4 == CQ {
		b7 = a1
		goto x
	}
	CT = 0
	CU = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryFill(m, CU+a1, CT, d4)
	b7 = a1
	goto x
ie:
	CV = Fn2538(m, d4, 0)
	a = m.M
	b7 = CV
	goto x
eS:
	gK = b7
	goto eT
ay:
	if base.F64_lt(bD, float64(0)) != 0 {
		goto ig
	}
	mY = 2147483647
ih:
	if base.F64_ne(bD, bD) != 0 {
		goto ii
	}
	mZ = mY
ij:
	d5 = mZ
	goto do
ig:
	mY = -2147483648
	goto ih
ii:
	mZ = 0
	goto ij
az:
	C6 = Fn2525(m, c4)
	a = m.M
	m2 = C6
	goto ds
dq:
	c4 = base.F64_convert_i32_s(gL)
	goto dr
du:
	m3 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(R+7)>>3))+uint32(_consts[86]))))
	d6 = int32(*(*uint16)(unsafe.Add(a, uint32(m3<<1)+uint32(_consts[15]))))
	gM = m3 * 12
	a2 = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[16])))
	C8 = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[17])))
	if uint32(C8) <= uint32(a2) {
		goto ik
	}
	*(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[16]))) = a2 + d6
	C9 = 0
	Da = *(*int32)(unsafe.Add(a, _consts[18]))
	Db = 254
	*(*uint8)(unsafe.Add(a, uint32(Da+int32(uint32(a2)>>4)))) = uint8(Db)
	if d6 == C9 {
		b8 = a2
		goto n
	}
	Dc = 0
	Dd = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryFill(m, Dd+a2, Dc, d6)
	b8 = a2
	goto n
ik:
	De = Fn2538(m, d6, 0)
	a = m.M
	b8 = De
	goto n
dv:
	gN = b8
	goto dw
aB:
	Dk = Fn2525(m, c5)
	a = m.M
	na = Dk
	goto dA
dy:
	c5 = base.F64_convert_i32_s(gO)
	goto dz
dC:
	nb = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(S+7)>>3))+uint32(_consts[86]))))
	d7 = int32(*(*uint16)(unsafe.Add(a, uint32(nb<<1)+uint32(_consts[15]))))
	gP = nb * 12
	a3 = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[16])))
	Dm = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[17])))
	if uint32(Dm) <= uint32(a3) {
		goto il
	}
	*(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[16]))) = a3 + d7
	Dn = 0
	Do = *(*int32)(unsafe.Add(a, _consts[18]))
	Dp = 254
	*(*uint8)(unsafe.Add(a, uint32(Do+int32(uint32(a3)>>4)))) = uint8(Dp)
	if d7 == Dn {
		b9 = a3
		goto o
	}
	Dq = 0
	Dr = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryFill(m, Dr+a3, Dq, d7)
	b9 = a3
	goto o
il:
	Ds = Fn2538(m, d7, 0)
	a = m.M
	b9 = Ds
	goto o
dD:
	gQ = b9
	goto dE
aD:
	Dy = Fn2525(m, c6)
	a = m.M
	nj = Dy
	goto dI
dG:
	c6 = base.F64_convert_i32_s(gR)
	goto dH
dK:
	nk = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(T+7)>>3))+uint32(_consts[86]))))
	d8 = int32(*(*uint16)(unsafe.Add(a, uint32(nk<<1)+uint32(_consts[15]))))
	gS = nk * 12
	a4 = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[16])))
	DA = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[17])))
	if uint32(DA) <= uint32(a4) {
		goto im
	}
	*(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[16]))) = a4 + d8
	DB = 0
	DC = *(*int32)(unsafe.Add(a, _consts[18]))
	DD = 254
	*(*uint8)(unsafe.Add(a, uint32(DC+int32(uint32(a4)>>4)))) = uint8(DD)
	if d8 == DB {
		ca = a4
		goto p
	}
	DE = 0
	DF = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryFill(m, DF+a4, DE, d8)
	ca = a4
	goto p
im:
	DG = Fn2538(m, d8, 0)
	a = m.M
	ca = DG
	goto p
dL:
	gT = ca
	goto dM
aF:
	DN = Fn2525(m, c7)
	a = m.M
	ns = DN
	goto dQ
dO:
	c7 = base.F64_convert_i32_s(gV)
	goto dP
dS:
	nt = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(U+7)>>3))+uint32(_consts[86]))))
	ea = int32(*(*uint16)(unsafe.Add(a, uint32(nt<<1)+uint32(_consts[15]))))
	gW = nt * 12
	a5 = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[16])))
	DP = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[17])))
	if uint32(DP) <= uint32(a5) {
		goto in
	}
	*(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[16]))) = a5 + ea
	DQ = 0
	DR = *(*int32)(unsafe.Add(a, _consts[18]))
	DS = 254
	*(*uint8)(unsafe.Add(a, uint32(DR+int32(uint32(a5)>>4)))) = uint8(DS)
	if ea == DQ {
		cb = a5
		goto q
	}
	DT = 0
	DU = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryFill(m, DU+a5, DT, ea)
	cb = a5
	goto q
in:
	DV = Fn2538(m, ea, 0)
	a = m.M
	cb = DV
	goto q
dT:
	gX = cb
	goto dU
aH:
	D4 = Fn2525(m, c8)
	a = m.M
	nA = D4
	goto dZ
dX:
	c8 = base.F64_convert_i32_s(gY)
	goto dY
d1:
	nB = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(V+7)>>3))+uint32(_consts[86]))))
	eb = int32(*(*uint16)(unsafe.Add(a, uint32(nB<<1)+uint32(_consts[15]))))
	gZ = nB * 12
	a6 = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[16])))
	D6 = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[17])))
	if uint32(D6) <= uint32(a6) {
		goto io
	}
	*(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[16]))) = a6 + eb
	D7 = 0
	D8 = *(*int32)(unsafe.Add(a, _consts[18]))
	D9 = 254
	*(*uint8)(unsafe.Add(a, uint32(D8+int32(uint32(a6)>>4)))) = uint8(D9)
	if eb == D7 {
		cc = a6
		goto r
	}
	Ea = 0
	Eb = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryFill(m, Eb+a6, Ea, eb)
	cc = a6
	goto r
io:
	Ec = Fn2538(m, eb, 0)
	a = m.M
	cc = Ec
	goto r
d2:
	g0 = cc
	goto d3
d5:
	nG = -1
	goto d6
aJ:
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = fn
	Ek = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_s(Ek)
	e7 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = e7
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = e7
	NU = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = NU
	NV = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = NV
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = e7
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = e7
	NW = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = NW
	NX = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = NX
	Fn1159(m, b+816, b+384, b+368, b+352)
	a = m.M
	El = m.ExcPending
	if El != 0 {
		goto b
	}
	goto a
aw:
	if base.F64_lt(bE, float64(0)) != 0 {
		goto ip
	}
	nI = 2147483647
iq:
	if base.F64_ne(bE, bE) != 0 {
		goto ir
	}
	nJ = nI
is:
	cd = nJ
	goto di
ip:
	nI = -2147483648
	goto iq
ir:
	nJ = 0
	goto is
dj:
	wl = base.F64_convert_i32_s(cd)
	Pn = *(*float64)(unsafe.Add(a, _consts[77]))
	nK = *(*int32)(unsafe.Add(a, uint32(c+ed*24+base.I32_trunc_sat_f64_u(Pn))+16))
	if nK != -1 {
		goto it
	}
	ou = ed
iu:
	Fn1222(m, b+848, ou, j)
	a = m.M
	FJ = m.ExcPending
	if FJ != 0 {
		goto b
	}
	fp = wl
	goto dk
it:
	g1 = nK
	g2 = ed
	ee = g1
	nL = g2
iv:
	Eo = 0
	Po = *(*float64)(unsafe.Add(a, _consts[83]))
	uK = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = uK
	uL = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = uL
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = uL
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = uK
	nM = base.I32_trunc_sat_f64_u(Po)
	Fn2621(m, b+848, nM, b+640)
	a = m.M
	Ep = *(*int32)(unsafe.Add(a, uint32(c+nM)))
	bF = base.F64_add(base.F64_convert_i32_u(Ep), float64(-1))
	if base.F64_gt(bF, float64(-2.147483649e+09)) == Eo {
		goto bB
	}
	if base.F64_lt(bF, float64(2.147483648e+09)) == 0 {
		goto bB
	}
	ef = base.I32_trunc_sat_f64_s(bF)
iw:
	nP = b + 848
	Eq = 0
	Er = *(*int32)(unsafe.Add(a, _consts[80]))
	nQ = Er + 1
	g3 = *(*int32)(unsafe.Add(a, _consts[81]))
	if nQ <= g3 {
		goto ix
	}
	if g3 != 0 {
		goto iy
	}
	c9 = float64(4096)
iz:
	if base.F64_gt(c9, float64(-2.147483649e+09)) == 0 {
		goto bC
	}
	if base.F64_lt(c9, float64(2.147483648e+09)) == 0 {
		goto bC
	}
	nR = base.I32_trunc_sat_f64_s(c9)
iA:
	W = nR
iB:
	if W < nQ {
		W = W << 1
		goto iB
	}
	if uint32(W) < 8193 {
		goto iC
	}
	Et = Fn2538(m, W, 0)
	a = m.M
	ce = Et
Q:
	nT = 2147483647
	if uint32(ce) < uint32(nT) {
		goto iD
	}
	g5 = nT
iE:
	wm = *(*float64)(unsafe.Add(a, _consts[79]))
	if base.F64_eq(wm, float64(0)) != 0 {
		goto bD
	}
	EB = 0
	nU = *(*int32)(unsafe.Add(a, _consts[80]))
	if nU == EB {
		goto bD
	}
	nV = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryCopy(m, nV+g5, nV+base.I32_trunc_sat_f64_u(wm), nU)
bD:
	*(*int64)(unsafe.Add(a, _consts[82])) = 195
	EC = 0
	*(*float64)(unsafe.Add(a, _consts[79])) = base.F64_convert_i32_u(g5)
	*(*int32)(unsafe.Add(a, _consts[81])) = W
ix:
	uM = 0
	*(*int64)(unsafe.Add(a, uint32(nP)+8)) = uM
	*(*int64)(unsafe.Add(a, uint32(nP))) = uM
	ED = 0
	Pp = *(*float64)(unsafe.Add(a, _consts[79]))
	EE = *(*int32)(unsafe.Add(a, _consts[80]))
	EF = 11
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Pp)+EE))) = uint8(EF)
	g6 = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = g6 + 1
	nW = b + 848
	nX = g6 + 5
	g7 = *(*int32)(unsafe.Add(a, _consts[81]))
	if nX <= g7 {
		goto iF
	}
	if g7 != 0 {
		goto iG
	}
	da = float64(4096)
iH:
	if base.F64_gt(da, float64(-2.147483649e+09)) == 0 {
		goto bE
	}
	if base.F64_lt(da, float64(2.147483648e+09)) == 0 {
		goto bE
	}
	nY = base.I32_trunc_sat_f64_s(da)
iI:
	X = nY
iJ:
	if X < nX {
		X = X << 1
		goto iJ
	}
	if uint32(X) < 8193 {
		goto iK
	}
	EH = Fn2538(m, X, 0)
	a = m.M
	cf = EH
R:
	n0 = 2147483647
	if uint32(cf) < uint32(n0) {
		goto iL
	}
	g9 = n0
iM:
	wn = *(*float64)(unsafe.Add(a, _consts[79]))
	if base.F64_eq(wn, float64(0)) != 0 {
		goto bF
	}
	EP = 0
	n1 = *(*int32)(unsafe.Add(a, _consts[80]))
	if n1 == EP {
		goto bF
	}
	n2 = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryCopy(m, n2+g9, n2+base.I32_trunc_sat_f64_u(wn), n1)
bF:
	*(*int64)(unsafe.Add(a, _consts[82])) = 195
	EQ = 0
	*(*float64)(unsafe.Add(a, _consts[79])) = base.F64_convert_i32_u(g9)
	*(*int32)(unsafe.Add(a, _consts[81])) = X
iF:
	uN = 0
	*(*int64)(unsafe.Add(a, uint32(nW)+8)) = uN
	*(*int64)(unsafe.Add(a, uint32(nW))) = uN
	ER = 0
	Pq = *(*float64)(unsafe.Add(a, _consts[79]))
	ES = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Pq)+ES))) = g6 + 9
	ET = *(*int32)(unsafe.Add(a, _consts[80]))
	n3 = 4
	n4 = ET + n3
	*(*int32)(unsafe.Add(a, _consts[80])) = n4
	Pr = *(*float64)(unsafe.Add(a, _consts[84]))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_s(n4)
	e8 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = e8
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = e8
	NY = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = NY
	ei = b + 848
	n5 = base.I32_trunc_sat_f64_u(Pr)
	Fn2621(m, ei, n5, b+624)
	a = m.M
	fo = base.F64_convert_i32_s(ef)
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = fo
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = e8
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = e8
	NZ = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = NZ
	Fn2621(m, ei, n5, b+608)
	a = m.M
	EU = *(*int32)(unsafe.Add(a, _consts[80]))
	n6 = EU + n3
	ha = *(*int32)(unsafe.Add(a, _consts[81]))
	if n6 <= ha {
		goto iN
	}
	if ha != 0 {
		goto iO
	}
	db = float64(4096)
iP:
	if base.F64_gt(db, float64(-2.147483649e+09)) == 0 {
		goto bG
	}
	if base.F64_lt(db, float64(2.147483648e+09)) == 0 {
		goto bG
	}
	n7 = base.I32_trunc_sat_f64_s(db)
iQ:
	Y = n7
iR:
	if Y < n6 {
		Y = Y << 1
		goto iR
	}
	if uint32(Y) < 8193 {
		goto iS
	}
	EW = Fn2538(m, Y, 0)
	a = m.M
	cg = EW
S:
	n9 = 2147483647
	if uint32(cg) < uint32(n9) {
		goto iT
	}
	hc = n9
iU:
	wo = *(*float64)(unsafe.Add(a, _consts[79]))
	if base.F64_eq(wo, float64(0)) != 0 {
		goto bH
	}
	E4 = 0
	oa = *(*int32)(unsafe.Add(a, _consts[80]))
	if oa == E4 {
		goto bH
	}
	ob = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryCopy(m, ob+hc, ob+base.I32_trunc_sat_f64_u(wo), oa)
bH:
	*(*int64)(unsafe.Add(a, _consts[82])) = 195
	E5 = 0
	*(*float64)(unsafe.Add(a, _consts[79])) = base.F64_convert_i32_u(hc)
	*(*int32)(unsafe.Add(a, _consts[81])) = Y
iN:
	uO = 0
	*(*int64)(unsafe.Add(a, uint32(ei)+8)) = uO
	*(*int64)(unsafe.Add(a, uint32(ei))) = uO
	E6 = 0
	Ps = *(*float64)(unsafe.Add(a, _consts[79]))
	E7 = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Ps)+E7))) = E6
	E8 = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = E8 + 4
	Fn1222(m, b+848, nL, j)
	a = m.M
	E9 = m.ExcPending
	if E9 != 0 {
		goto b
	}
	oc = b + 848
	Fa = 0
	Fb = *(*int32)(unsafe.Add(a, _consts[80]))
	od = Fb + 1
	hd = *(*int32)(unsafe.Add(a, _consts[81]))
	if od <= hd {
		goto iV
	}
	if hd != 0 {
		goto iW
	}
	dc = float64(4096)
iX:
	if base.F64_gt(dc, float64(-2.147483649e+09)) == 0 {
		goto bI
	}
	if base.F64_lt(dc, float64(2.147483648e+09)) == 0 {
		goto bI
	}
	oe = base.I32_trunc_sat_f64_s(dc)
iY:
	Z = oe
iZ:
	if Z < od {
		Z = Z << 1
		goto iZ
	}
	if uint32(Z) < 8193 {
		goto i0
	}
	Fd = Fn2538(m, Z, 0)
	a = m.M
	ch = Fd
T:
	og = 2147483647
	if uint32(ch) < uint32(og) {
		goto i1
	}
	hf = og
i2:
	wp = *(*float64)(unsafe.Add(a, _consts[79]))
	if base.F64_eq(wp, float64(0)) != 0 {
		goto bJ
	}
	Fl = 0
	oh = *(*int32)(unsafe.Add(a, _consts[80]))
	if oh == Fl {
		goto bJ
	}
	oi = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryCopy(m, oi+hf, oi+base.I32_trunc_sat_f64_u(wp), oh)
bJ:
	*(*int64)(unsafe.Add(a, _consts[82])) = 195
	Fm = 0
	*(*float64)(unsafe.Add(a, _consts[79])) = base.F64_convert_i32_u(hf)
	*(*int32)(unsafe.Add(a, _consts[81])) = Z
iV:
	uP = 0
	*(*int64)(unsafe.Add(a, uint32(oc)+8)) = uP
	*(*int64)(unsafe.Add(a, uint32(oc))) = uP
	Fn = 0
	Pt = *(*float64)(unsafe.Add(a, _consts[79]))
	Fo = *(*int32)(unsafe.Add(a, _consts[80]))
	Fp = 12
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Pt)+Fo))) = uint8(Fp)
	Fq = *(*int32)(unsafe.Add(a, _consts[80]))
	oj = Fq + 1
	*(*int32)(unsafe.Add(a, _consts[80])) = oj
	Pu = *(*float64)(unsafe.Add(a, _consts[84]))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_s(oj)
	e9 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = e9
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = e9
	N0 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = N0
	el = b + 848
	ok = base.I32_trunc_sat_f64_u(Pu)
	Fn2621(m, el, ok, b+592)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = wl
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = e9
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = e9
	N1 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = N1
	Fn2621(m, el, ok, b+576)
	a = m.M
	Fr = *(*int32)(unsafe.Add(a, _consts[80]))
	ol = Fr + 4
	hg = *(*int32)(unsafe.Add(a, _consts[81]))
	if ol <= hg {
		goto i3
	}
	if hg != 0 {
		goto i4
	}
	dd = float64(4096)
i5:
	if base.F64_gt(dd, float64(-2.147483649e+09)) == 0 {
		goto bK
	}
	if base.F64_lt(dd, float64(2.147483648e+09)) == 0 {
		goto bK
	}
	om = base.I32_trunc_sat_f64_s(dd)
i6:
	aa = om
i7:
	if aa < ol {
		aa = aa << 1
		goto i7
	}
	if uint32(aa) < 8193 {
		goto i8
	}
	Ft = Fn2538(m, aa, 0)
	a = m.M
	ci = Ft
U:
	oo = 2147483647
	if uint32(ci) < uint32(oo) {
		goto i9
	}
	hi = oo
ja:
	wq = *(*float64)(unsafe.Add(a, _consts[79]))
	if base.F64_eq(wq, float64(0)) != 0 {
		goto bL
	}
	FB = 0
	op = *(*int32)(unsafe.Add(a, _consts[80]))
	if op == FB {
		goto bL
	}
	oq = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryCopy(m, oq+hi, oq+base.I32_trunc_sat_f64_u(wq), op)
bL:
	*(*int64)(unsafe.Add(a, _consts[82])) = 195
	FC = 0
	*(*float64)(unsafe.Add(a, _consts[79])) = base.F64_convert_i32_u(hi)
	*(*int32)(unsafe.Add(a, _consts[81])) = aa
i3:
	uQ = 0
	*(*int64)(unsafe.Add(a, uint32(el)+8)) = uQ
	*(*int64)(unsafe.Add(a, uint32(el))) = uQ
	FD = 0
	Pv = *(*float64)(unsafe.Add(a, _consts[79]))
	FE = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Pv)+FE))) = FD
	FF = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = FF + 4
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 72
	Pw = *(*float64)(unsafe.Add(a, _consts[83]))
	or = base.I32_trunc_sat_f64_u(Pw)
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(or)
	if -1 < ef {
		en = ef
		goto jb
	}
	if base.F64_gt(fo, float64(0)) != 0 {
		goto jc
	}
	os = 0
jd:
	en = os
jb:
	if 2147483646 < uint32(en) {
		goto bM
	}
	if base.F64_ne(fo, base.F64_convert_i32_u(en)) != 0 {
		goto bM
	}
	FG = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_s(FG)
	uR = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = uR
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = uR
	N2 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = N2
	Fn2613(m, or, en, b+512)
	a = m.M
je:
	Px = *(*float64)(unsafe.Add(a, _consts[77]))
	ot = *(*int32)(unsafe.Add(a, uint32(c+ee*24+base.I32_trunc_sat_f64_u(Px))+16))
	if ot != -1 {
		g1 = ot
		g2 = ee
		ee = g1
		nL = g2
		goto iv
	}
	ou = ee
	goto iu
bB:
	if base.F64_lt(bF, float64(0)) != 0 {
		goto jf
	}
	nN = 2147483647
jg:
	if base.F64_ne(bF, bF) != 0 {
		goto jh
	}
	nO = nN
ji:
	ef = nO
	goto iw
jf:
	nN = -2147483648
	goto jg
jh:
	nO = 0
	goto ji
bC:
	Es = Fn2525(m, c9)
	a = m.M
	nR = Es
	goto iA
iy:
	c9 = base.F64_convert_i32_s(g3)
	goto iz
iC:
	nS = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(W+7)>>3))+uint32(_consts[86]))))
	eg = int32(*(*uint16)(unsafe.Add(a, uint32(nS<<1)+uint32(_consts[15]))))
	g4 = nS * 12
	a7 = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[16])))
	Eu = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[17])))
	if uint32(Eu) <= uint32(a7) {
		goto jj
	}
	*(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[16]))) = a7 + eg
	Ev = 0
	Ew = *(*int32)(unsafe.Add(a, _consts[18]))
	Ex = 254
	*(*uint8)(unsafe.Add(a, uint32(Ew+int32(uint32(a7)>>4)))) = uint8(Ex)
	if eg == Ev {
		ce = a7
		goto Q
	}
	Ey = 0
	Ez = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryFill(m, Ez+a7, Ey, eg)
	ce = a7
	goto Q
jj:
	EA = Fn2538(m, eg, 0)
	a = m.M
	ce = EA
	goto Q
iD:
	g5 = ce
	goto iE
bE:
	EG = Fn2525(m, da)
	a = m.M
	nY = EG
	goto iI
iG:
	da = base.F64_convert_i32_s(g7)
	goto iH
iK:
	nZ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(X+7)>>3))+uint32(_consts[86]))))
	eh = int32(*(*uint16)(unsafe.Add(a, uint32(nZ<<1)+uint32(_consts[15]))))
	g8 = nZ * 12
	a8 = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[16])))
	EI = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[17])))
	if uint32(EI) <= uint32(a8) {
		goto jk
	}
	*(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[16]))) = a8 + eh
	EJ = 0
	EK = *(*int32)(unsafe.Add(a, _consts[18]))
	EL = 254
	*(*uint8)(unsafe.Add(a, uint32(EK+int32(uint32(a8)>>4)))) = uint8(EL)
	if eh == EJ {
		cf = a8
		goto R
	}
	EM = 0
	EN = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryFill(m, EN+a8, EM, eh)
	cf = a8
	goto R
jk:
	EO = Fn2538(m, eh, 0)
	a = m.M
	cf = EO
	goto R
iL:
	g9 = cf
	goto iM
bG:
	EV = Fn2525(m, db)
	a = m.M
	n7 = EV
	goto iQ
iO:
	db = base.F64_convert_i32_s(ha)
	goto iP
iS:
	n8 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Y+7)>>3))+uint32(_consts[86]))))
	ej = int32(*(*uint16)(unsafe.Add(a, uint32(n8<<1)+uint32(_consts[15]))))
	hb = n8 * 12
	a9 = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[16])))
	EX = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[17])))
	if uint32(EX) <= uint32(a9) {
		goto jl
	}
	*(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[16]))) = a9 + ej
	EY = 0
	EZ = *(*int32)(unsafe.Add(a, _consts[18]))
	E0 = 254
	*(*uint8)(unsafe.Add(a, uint32(EZ+int32(uint32(a9)>>4)))) = uint8(E0)
	if ej == EY {
		cg = a9
		goto S
	}
	E1 = 0
	E2 = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryFill(m, E2+a9, E1, ej)
	cg = a9
	goto S
jl:
	E3 = Fn2538(m, ej, 0)
	a = m.M
	cg = E3
	goto S
iT:
	hc = cg
	goto iU
bI:
	Fc = Fn2525(m, dc)
	a = m.M
	oe = Fc
	goto iY
iW:
	dc = base.F64_convert_i32_s(hd)
	goto iX
i0:
	of = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Z+7)>>3))+uint32(_consts[86]))))
	ek = int32(*(*uint16)(unsafe.Add(a, uint32(of<<1)+uint32(_consts[15]))))
	he = of * 12
	ba = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[16])))
	Fe = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[17])))
	if uint32(Fe) <= uint32(ba) {
		goto jm
	}
	*(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[16]))) = ba + ek
	Ff = 0
	Fg = *(*int32)(unsafe.Add(a, _consts[18]))
	Fh = 254
	*(*uint8)(unsafe.Add(a, uint32(Fg+int32(uint32(ba)>>4)))) = uint8(Fh)
	if ek == Ff {
		ch = ba
		goto T
	}
	Fi = 0
	Fj = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryFill(m, Fj+ba, Fi, ek)
	ch = ba
	goto T
jm:
	Fk = Fn2538(m, ek, 0)
	a = m.M
	ch = Fk
	goto T
i1:
	hf = ch
	goto i2
bK:
	Fs = Fn2525(m, dd)
	a = m.M
	om = Fs
	goto i6
i4:
	dd = base.F64_convert_i32_s(hg)
	goto i5
i8:
	on = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aa+7)>>3))+uint32(_consts[86]))))
	em = int32(*(*uint16)(unsafe.Add(a, uint32(on<<1)+uint32(_consts[15]))))
	hh = on * 12
	bb = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[16])))
	Fu = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[17])))
	if uint32(Fu) <= uint32(bb) {
		goto jn
	}
	*(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[16]))) = bb + em
	Fv = 0
	Fw = *(*int32)(unsafe.Add(a, _consts[18]))
	Fx = 254
	*(*uint8)(unsafe.Add(a, uint32(Fw+int32(uint32(bb)>>4)))) = uint8(Fx)
	if em == Fv {
		ci = bb
		goto U
	}
	Fy = 0
	Fz = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryFill(m, Fz+bb, Fy, em)
	ci = bb
	goto U
jn:
	FA = Fn2538(m, em, 0)
	a = m.M
	ci = FA
	goto U
i9:
	hi = ci
	goto ja
jc:
	os = -1
	goto jd
bM:
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = fo
	FH = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_s(FH)
	fa = 1
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = fa
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = fa
	N3 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = N3
	N4 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = N4
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = fa
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = fa
	N5 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = N5
	N6 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = N6
	Fn1159(m, b+832, b+560, b+544, b+528)
	a = m.M
	FI = m.ExcPending
	if FI != 0 {
		goto b
	}
	goto je
dm:
	ow = -1
	goto dn
ax:
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = fp
	FL = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_s(FL)
	fb = 1
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = fb
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = fb
	N8 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = N8
	N9 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = N9
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = fb
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = fb
	Oa = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = Oa
	Ob = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = Ob
	Fn1159(m, b+816, b+496, b+480, b+464)
	a = m.M
	FM = m.ExcPending
	if FM != 0 {
		goto b
	}
	goto a
dg:
	oz = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if oz == -1 {
		goto a
	}
	oA = oz
	hk = -1
jo:
	cj = hk + 1
	oB = *(*int32)(unsafe.Add(a, uint32(c+fr+oA*24)+16))
	if oB != -1 {
		oA = oB
		hk = cj
		goto jo
	}
	oC = 0
	ep = hk + 2
	eq = oC
	hl = cj
	hm = cj
jp:
	PA = *(*float64)(unsafe.Add(a, _consts[77]))
	oD = base.I32_trunc_sat_f64_u(PA)
	hn = *(*int32)(unsafe.Add(a, uint32(aB+oD)+12))
	if uint32(ep) < 2 {
		goto df
	}
	ck = c + oD
	if 4294967292 < uint32(oC-cj+eq) {
		oH = hn
		goto jq
	}
	oE = hn
	oF = hm & -4
jr:
	er = 24
	FO = *(*int32)(unsafe.Add(a, uint32(ck+oE*er)+16))
	FP = *(*int32)(unsafe.Add(a, uint32(ck+FO*er)+16))
	FQ = *(*int32)(unsafe.Add(a, uint32(ck+FP*er)+16))
	ho = *(*int32)(unsafe.Add(a, uint32(ck+FQ*er)+16))
	oG = oF + -4
	if oG != 0 {
		oE = ho
		oF = oG
		goto jr
	}
	if (cj-eq)&3 == 0 {
		oM = ho
		goto js
	}
	oH = ho
jq:
	oI = oH
	oJ = hl & 3
jt:
	oK = *(*int32)(unsafe.Add(a, uint32(ck+oI*24)+16))
	oL = oJ + -1
	if oL != 0 {
		oI = oK
		oJ = oL
		goto jt
	}
	oM = oK
js:
	Fn1222(m, b+848, oM, j)
	a = m.M
	FR = m.ExcPending
	if FR != 0 {
		goto b
	}
	oN = -1
	oO = 1
	if oO < ep {
		ep = ep + oN
		eq = eq + oO
		hl = hl + 3
		hm = hm + oN
		goto jp
	}
	goto a
cI:
	FU = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	if FU != 0 {
		goto ju
	}
	oQ = 0
jv:
	ab = oQ
	goto i
cH:
	FT = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	ab = base.B2i32(FT < 65536)
	goto i
ju:
	oQ = 2
	goto jv
h:
	HO = 0
	PX = *(*float64)(unsafe.Add(a, _consts[83]))
	eD = *(*int32)(unsafe.Add(a, uint32(bc)+20))
	u7 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = u7
	u8 = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = u8
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = u8
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = u7
	qk = base.I32_trunc_sat_f64_u(PX)
	Fn2621(m, b+848, qk, b+224)
	a = m.M
	HP = *(*int32)(unsafe.Add(a, uint32(c+qk)))
	bG = base.F64_add(base.F64_convert_i32_u(HP), float64(-1))
	if base.F64_gt(bG, float64(-2.147483649e+09)) == HO {
		goto bN
	}
	if base.F64_lt(bG, float64(2.147483648e+09)) == 0 {
		goto bN
	}
	l = base.I32_trunc_sat_f64_s(bG)
jw:
	eE = int32(uint32(eD) >> 16)
	if k != 1 {
		goto jx
	}
	if o != 0 {
		goto bO
	}
	HQ = 0
	eF = *(*int32)(unsafe.Add(a, _consts[3]))
	PY = *(*float64)(unsafe.Add(a, _consts[77]))
	q = eF + es*24 + base.I32_trunc_sat_f64_u(PY)
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	switch eG + -1 {
	case 0:
		goto jy
	case 1:
		goto jz
	case 2:
		bh = 1
		goto d
	default:
	}
	if eG&251 != 0 {
		goto jA
	}
	r = 0
c:
	if r == 0 {
		goto jB
	}
	qC = b + 848
	HZ = 11
	H0 = 0
	H1 = m.G0
	qD = 16
	hW = H1 - qD
	m.G0 = hW
	qE = 1
	Fn1042(m, hW, qE)
	a = m.M
	H2 = *(*int32)(unsafe.Add(a, _consts[3]))
	P2 = *(*float64)(unsafe.Add(a, _consts[79]))
	H3 = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*uint8)(unsafe.Add(a, uint32(H2+base.I32_trunc_sat_f64_u(P2)+H3))) = uint8(HZ)
	u9 = 0
	*(*int64)(unsafe.Add(a, uint32(qC))) = u9
	*(*int64)(unsafe.Add(a, uint32(qC)+8)) = u9
	H4 = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = H4 + qE
	m.G0 = hW + qD
	if et == 0 {
		goto jC
	}
	qF = b + 848
	H5 = 0
	H6 = *(*int32)(unsafe.Add(a, _consts[80]))
	H7 = m.G0
	qG = 16
	hX = H7 - qG
	m.G0 = hX
	qH = 4
	Fn1042(m, hX, qH)
	a = m.M
	H8 = *(*int32)(unsafe.Add(a, _consts[3]))
	P3 = *(*float64)(unsafe.Add(a, _consts[79]))
	H9 = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, uint32(H8+base.I32_trunc_sat_f64_u(P3)+H9))) = H6 + 8
	va = 0
	*(*int64)(unsafe.Add(a, uint32(qF))) = va
	*(*int64)(unsafe.Add(a, uint32(qF)+8)) = va
	Ia = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = Ia + qH
	m.G0 = hX + qG
	qI = b + 848
	Ib = 0
	Ic = m.G0
	qJ = 64
	e = Ic - qJ
	m.G0 = e
	P4 = *(*float64)(unsafe.Add(a, _consts[84]))
	Id = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = base.F64_convert_i32_s(Id)
	fd = 1
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = fd
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = fd
	Oc = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = Oc
	hY = e + 48
	qK = base.I32_trunc_sat_f64_u(P4)
	Fn2621(m, hY, qK, e+16)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = base.F64_convert_i32_s(l)
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = fd
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = fd
	Od = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e))) = Od
	Fn2621(m, hY, qK, e)
	a = m.M
	qL = 4
	Fn1042(m, hY, qL)
	a = m.M
	Ie = *(*int32)(unsafe.Add(a, _consts[3]))
	P5 = *(*float64)(unsafe.Add(a, _consts[79]))
	If = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, uint32(Ie+base.I32_trunc_sat_f64_u(P5)+If))) = Ib
	vb = 0
	*(*int64)(unsafe.Add(a, uint32(qI))) = vb
	*(*int64)(unsafe.Add(a, uint32(qI)+8)) = vb
	Ig = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = Ig + qL
	m.G0 = e + qJ
bO:
	if eE != 0 {
		qS = b + 848
		It = 19
		Iu = 0
		Iv = m.G0
		qT = 16
		h2 = Iv - qT
		m.G0 = h2
		qU = 1
		Fn1042(m, h2, qU)
		a = m.M
		Iw = *(*int32)(unsafe.Add(a, _consts[3]))
		P9 = *(*float64)(unsafe.Add(a, _consts[79]))
		Ix = *(*int32)(unsafe.Add(a, _consts[80]))
		*(*uint8)(unsafe.Add(a, uint32(Iw+base.I32_trunc_sat_f64_u(P9)+Ix))) = uint8(It)
		ve = 0
		*(*int64)(unsafe.Add(a, uint32(qS))) = ve
		*(*int64)(unsafe.Add(a, uint32(qS)+8)) = ve
		Iy = *(*int32)(unsafe.Add(a, _consts[80]))
		*(*int32)(unsafe.Add(a, _consts[80])) = Iy + qU
		m.G0 = h2 + qT
		qV = b + 848
		qW = eD & 65535
		Iz = 0
		IA = m.G0
		qX = 16
		h3 = IA - qX
		m.G0 = h3
		qY = 2
		Fn1042(m, h3, qY)
		a = m.M
		vf = 0
		*(*int64)(unsafe.Add(a, uint32(qV))) = vf
		*(*int64)(unsafe.Add(a, uint32(qV)+8)) = vf
		qZ = *(*int32)(unsafe.Add(a, _consts[80]))
		*(*int32)(unsafe.Add(a, _consts[80])) = qZ + qY
		IB = *(*int32)(unsafe.Add(a, _consts[3]))
		Qa = *(*float64)(unsafe.Add(a, _consts[79]))
		*(*uint16)(unsafe.Add(a, uint32(qZ+(IB+base.I32_trunc_sat_f64_u(Qa))))) = uint16(qW)
		m.G0 = h3 + qX
		q0 = b + 848
		IC = qW + eE
		ID = 0
		IE = m.G0
		q1 = 16
		h4 = IE - q1
		m.G0 = h4
		q2 = 2
		Fn1042(m, h4, q2)
		a = m.M
		vg = 0
		*(*int64)(unsafe.Add(a, uint32(q0))) = vg
		*(*int64)(unsafe.Add(a, uint32(q0)+8)) = vg
		q3 = *(*int32)(unsafe.Add(a, _consts[80]))
		*(*int32)(unsafe.Add(a, _consts[80])) = q3 + q2
		IF = *(*int32)(unsafe.Add(a, _consts[3]))
		Qb = *(*float64)(unsafe.Add(a, _consts[79]))
		*(*uint16)(unsafe.Add(a, uint32(q3+(IF+base.I32_trunc_sat_f64_u(Qb))))) = uint16(IC)
		m.G0 = h4 + q1
	}
	Fn1222(m, b+848, es, j)
	a = m.M
	IG = m.ExcPending
	if IG != 0 {
		goto b
	}
	Fn1449(m, b+848, l)
	a = m.M
	IH = m.ExcPending
	if IH != 0 {
		goto b
	}
	goto a
jD:
	ps = b + 848
	GD = 10
	GE = 0
	GF = m.G0
	pt = 16
	hz = GF - pt
	m.G0 = hz
	pu = 1
	Fn1042(m, hz, pu)
	a = m.M
	GG = *(*int32)(unsafe.Add(a, _consts[3]))
	PM = *(*float64)(unsafe.Add(a, _consts[79]))
	GH = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*uint8)(unsafe.Add(a, uint32(GG+base.I32_trunc_sat_f64_u(PM)+GH))) = uint8(GD)
	u1 = 0
	*(*int64)(unsafe.Add(a, uint32(ps))) = u1
	*(*int64)(unsafe.Add(a, uint32(ps)+8)) = u1
	GI = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = GI + pu
	m.G0 = hz + pt
	ew = 0
	goto j
cJ:
	ph = 1
	if ab != ph {
		goto jD
	}
	pi = b + 848
	Gk = 7
	Gl = 0
	Gm = m.G0
	pj = 16
	hw = Gm - pj
	m.G0 = hw
	pk = 1
	Fn1042(m, hw, pk)
	a = m.M
	Gn = *(*int32)(unsafe.Add(a, _consts[3]))
	PI = *(*float64)(unsafe.Add(a, _consts[79]))
	Go = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*uint8)(unsafe.Add(a, uint32(Gn+base.I32_trunc_sat_f64_u(PI)+Go))) = uint8(Gk)
	uY = 0
	*(*int64)(unsafe.Add(a, uint32(pi))) = uY
	*(*int64)(unsafe.Add(a, uint32(pi)+8)) = uY
	Gp = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = Gp + pk
	m.G0 = hw + pj
	ew = ph
	goto j
bP:
	if ev == -1 {
		goto e
	}
	if 65535 < ev {
		goto e
	}
	oW = b + 848
	F0 = 32
	F1 = 0
	F2 = m.G0
	oX = 16
	hr = F2 - oX
	m.G0 = hr
	oY = 1
	Fn1042(m, hr, oY)
	a = m.M
	F3 = *(*int32)(unsafe.Add(a, _consts[3]))
	PD = *(*float64)(unsafe.Add(a, _consts[79]))
	F4 = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*uint8)(unsafe.Add(a, uint32(F3+base.I32_trunc_sat_f64_u(PD)+F4))) = uint8(F0)
	uT = 0
	*(*int64)(unsafe.Add(a, uint32(oW))) = uT
	*(*int64)(unsafe.Add(a, uint32(oW)+8)) = uT
	F5 = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = F5 + oY
	m.G0 = hr + oX
	oZ = b + 848
	F6 = 0
	F7 = m.G0
	o0 = 16
	hs = F7 - o0
	m.G0 = hs
	o1 = 1
	Fn1042(m, hs, o1)
	a = m.M
	F8 = *(*int32)(unsafe.Add(a, _consts[3]))
	PE = *(*float64)(unsafe.Add(a, _consts[79]))
	F9 = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*uint8)(unsafe.Add(a, uint32(F8+base.I32_trunc_sat_f64_u(PE)+F9))) = uint8(j)
	uU = 0
	*(*int64)(unsafe.Add(a, uint32(oZ))) = uU
	*(*int64)(unsafe.Add(a, uint32(oZ)+8)) = uU
	Ga = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = Ga + o1
	m.G0 = hs + o0
	o2 = b + 848
	Gb = 0
	Gc = m.G0
	o3 = 16
	ht = Gc - o3
	m.G0 = ht
	o4 = 2
	Fn1042(m, ht, o4)
	a = m.M
	uV = 0
	*(*int64)(unsafe.Add(a, uint32(o2))) = uV
	*(*int64)(unsafe.Add(a, uint32(o2)+8)) = uV
	o5 = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = o5 + o4
	Gd = *(*int32)(unsafe.Add(a, _consts[3]))
	PF = *(*float64)(unsafe.Add(a, _consts[79]))
	*(*uint16)(unsafe.Add(a, uint32(o5+(Gd+base.I32_trunc_sat_f64_u(PF))))) = uint16(o)
	m.G0 = ht + o3
	if k == -1 {
		goto jE
	}
	ay = base.F64_convert_i32_s(k)
jF:
	if base.F64_gt(ay, float64(-2.147483649e+09)) == 0 {
		goto bQ
	}
	if base.F64_lt(ay, float64(2.147483648e+09)) == 0 {
		goto bQ
	}
	o8 = base.I32_trunc_sat_f64_s(ay)
jG:
	o9 = b + 848
	Ge = 0
	Gf = m.G0
	pa = 16
	hu = Gf - pa
	m.G0 = hu
	pb = 2
	Fn1042(m, hu, pb)
	a = m.M
	uW = 0
	*(*int64)(unsafe.Add(a, uint32(o9))) = uW
	*(*int64)(unsafe.Add(a, uint32(o9)+8)) = uW
	pc = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = pc + pb
	Gg = *(*int32)(unsafe.Add(a, _consts[3]))
	PG = *(*float64)(unsafe.Add(a, _consts[79]))
	*(*uint16)(unsafe.Add(a, uint32(pc+(Gg+base.I32_trunc_sat_f64_u(PG))))) = uint16(o8)
	m.G0 = hu + pa
	pd = b + 848
	Gh = 0
	Gi = m.G0
	pe = 16
	hv = Gi - pe
	m.G0 = hv
	pf = 2
	Fn1042(m, hv, pf)
	a = m.M
	uX = 0
	*(*int64)(unsafe.Add(a, uint32(pd))) = uX
	*(*int64)(unsafe.Add(a, uint32(pd)+8)) = uX
	pg = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = pg + pf
	Gj = *(*int32)(unsafe.Add(a, _consts[3]))
	PH = *(*float64)(unsafe.Add(a, _consts[79]))
	*(*uint16)(unsafe.Add(a, uint32(pg+(Gj+base.I32_trunc_sat_f64_u(PH))))) = uint16(ev)
	m.G0 = hv + pe
	goto a
cK:
	PC = *(*float64)(unsafe.Add(a, _consts[78]))
	oU = c + base.I32_trunc_sat_f64_u(PC) + hq<<3
	FY = *(*int32)(unsafe.Add(a, uint32(oU)))
	if FY != 1 {
		goto e
	}
	FZ = *(*int32)(unsafe.Add(a, uint32(oU)+4))
	if FZ < 1114111 {
		goto jH
	}
	oV = 0
jI:
	ev = oV
	goto bP
cL:
	PB = *(*float64)(unsafe.Add(a, _consts[78]))
	eu = c + base.I32_trunc_sat_f64_u(PB) + hq<<3
	FV = *(*int32)(unsafe.Add(a, uint32(eu)))
	if FV != 0 {
		goto e
	}
	FW = *(*int32)(unsafe.Add(a, uint32(eu+12)))
	if FW < 1114111 {
		goto e
	}
	oS = *(*int32)(unsafe.Add(a, uint32(eu)+4))
	FX = *(*int32)(unsafe.Add(a, uint32(eu+8)))
	if FX-oS == 2 {
		goto jJ
	}
	oT = -1
jK:
	ev = oT
	goto bP
jJ:
	oT = oS + 1
	goto jK
jH:
	oV = -1
	goto jI
bQ:
	if base.F64_lt(ay, float64(0)) != 0 {
		goto jL
	}
	o6 = 2147483647
jM:
	if base.F64_ne(ay, ay) != 0 {
		goto jN
	}
	o7 = o6
jO:
	o8 = o7
	goto jG
jE:
	ay = float64(65535)
	goto jF
jL:
	o6 = -2147483648
	goto jM
jN:
	o7 = 0
	goto jO
cM:
	pp = b + 848
	Gx = 9
	Gy = 0
	Gz = m.G0
	pq = 16
	hy = Gz - pq
	m.G0 = hy
	pr = 1
	Fn1042(m, hy, pr)
	a = m.M
	GA = *(*int32)(unsafe.Add(a, _consts[3]))
	PL = *(*float64)(unsafe.Add(a, _consts[79]))
	GB = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*uint8)(unsafe.Add(a, uint32(GA+base.I32_trunc_sat_f64_u(PL)+GB))) = uint8(Gx)
	u0 = 0
	*(*int64)(unsafe.Add(a, uint32(pp))) = u0
	*(*int64)(unsafe.Add(a, uint32(pp)+8)) = u0
	GC = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = GC + pr
	m.G0 = hy + pq
	ew = pl
	goto j
ao:
	GL = Fn2525(m, de)
	a = m.M
	px = GL
	goto cQ
cO:
	de = base.F64_convert_i32_s(hA)
	goto cP
cS:
	py = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ac+7)>>3))+uint32(_consts[86]))))
	ex = int32(*(*uint16)(unsafe.Add(a, uint32(py<<1)+uint32(_consts[15]))))
	hB = py * 12
	bd = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[16])))
	GN = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[17])))
	if uint32(GN) <= uint32(bd) {
		goto jP
	}
	*(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[16]))) = bd + ex
	GO = 0
	GP = *(*int32)(unsafe.Add(a, _consts[18]))
	GQ = 254
	*(*uint8)(unsafe.Add(a, uint32(GP+int32(uint32(bd)>>4)))) = uint8(GQ)
	if ex == GO {
		cl = bd
		goto k
	}
	GR = 0
	GS = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryFill(m, GS+bd, GR, ex)
	cl = bd
	goto k
jP:
	GT = Fn2538(m, ex, 0)
	a = m.M
	cl = GT
	goto k
cT:
	hC = cl
	goto cU
aq:
	GY = Fn2525(m, df)
	a = m.M
	pF = GY
	goto cY
cW:
	df = base.F64_convert_i32_s(hD)
	goto cX
c0:
	pG = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ad+7)>>3))+uint32(_consts[86]))))
	ey = int32(*(*uint16)(unsafe.Add(a, uint32(pG<<1)+uint32(_consts[15]))))
	hE = pG * 12
	be = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[16])))
	G1 = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[17])))
	if uint32(G1) <= uint32(be) {
		goto jQ
	}
	*(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[16]))) = be + ey
	G2 = 0
	G3 = *(*int32)(unsafe.Add(a, _consts[18]))
	G4 = 254
	*(*uint8)(unsafe.Add(a, uint32(G3+int32(uint32(be)>>4)))) = uint8(G4)
	if ey == G2 {
		cm = be
		goto l
	}
	G5 = 0
	G6 = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryFill(m, G6+be, G5, ey)
	cm = be
	goto l
jQ:
	G7 = Fn2538(m, ey, 0)
	a = m.M
	cm = G7
	goto l
c1:
	hF = cm
	goto c2
as:
	if base.F64_lt(az, float64(0)) != 0 {
		goto jR
	}
	pL = 2147483647
jS:
	if base.F64_ne(az, az) != 0 {
		goto jT
	}
	pM = pL
jU:
	pN = pM
	goto c5
c3:
	az = float64(65535)
	goto c4
jR:
	pL = -2147483648
	goto jS
jT:
	pM = 0
	goto jU
at:
	Hd = Fn2525(m, dg)
	a = m.M
	pQ = Hd
	goto c9
c7:
	dg = base.F64_convert_i32_s(hG)
	goto c8
db:
	pR = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ae+7)>>3))+uint32(_consts[86]))))
	ez = int32(*(*uint16)(unsafe.Add(a, uint32(pR<<1)+uint32(_consts[15]))))
	hH = pR * 12
	bf = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[16])))
	Hf = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[17])))
	if uint32(Hf) <= uint32(bf) {
		goto jV
	}
	*(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[16]))) = bf + ez
	Hg = 0
	Hh = *(*int32)(unsafe.Add(a, _consts[18]))
	Hi = 254
	*(*uint8)(unsafe.Add(a, uint32(Hh+int32(uint32(bf)>>4)))) = uint8(Hi)
	if ez == Hg {
		cn = bf
		goto m
	}
	Hj = 0
	Hk = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryFill(m, Hk+bf, Hj, ez)
	cn = bf
	goto m
jV:
	Hl = Fn2538(m, ez, 0)
	a = m.M
	cn = Hl
	goto m
dc:
	hI = cn
	goto dd
de:
	if ab != 2 {
		goto a
	}
	Ht = 0
	PS = *(*float64)(unsafe.Add(a, _consts[78]))
	PT = *(*float64)(unsafe.Add(a, _consts[77]))
	p0 = hp + base.I32_trunc_sat_f64_u(PT)
	hL = *(*int32)(unsafe.Add(a, uint32(p0)+8))
	hM = *(*int32)(unsafe.Add(a, uint32(p0)+4))
	p1 = hL + hM
	Hu = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(PS)+p1<<3+-4)))
	if 255 < Hu {
		goto jW
	}
	p2 = b + 848
	Hv = 0
	Hw = *(*int32)(unsafe.Add(a, _consts[80]))
	p3 = Hw + 32
	hN = *(*int32)(unsafe.Add(a, _consts[81]))
	if p3 <= hN {
		goto jX
	}
	if hN != 0 {
		goto jY
	}
	dh = float64(4096)
jZ:
	if base.F64_gt(dh, float64(-2.147483649e+09)) == 0 {
		goto bR
	}
	if base.F64_lt(dh, float64(2.147483648e+09)) == 0 {
		goto bR
	}
	p4 = base.I32_trunc_sat_f64_s(dh)
j0:
	af = p4
j1:
	if af < p3 {
		af = af << 1
		goto j1
	}
	if uint32(af) < 8193 {
		goto j2
	}
	Hy = Fn2538(m, af, 0)
	a = m.M
	co = Hy
V:
	p6 = 2147483647
	if uint32(co) < uint32(p6) {
		goto j3
	}
	hP = p6
j4:
	wu = *(*float64)(unsafe.Add(a, _consts[79]))
	if base.F64_eq(wu, float64(0)) != 0 {
		goto bS
	}
	HG = 0
	p7 = *(*int32)(unsafe.Add(a, _consts[80]))
	if p7 == HG {
		goto bS
	}
	p8 = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryCopy(m, p8+hP, p8+base.I32_trunc_sat_f64_u(wu), p7)
bS:
	*(*int64)(unsafe.Add(a, _consts[82])) = 195
	HH = 0
	*(*float64)(unsafe.Add(a, _consts[79])) = base.F64_convert_i32_u(hP)
	*(*int32)(unsafe.Add(a, _consts[81])) = af
jX:
	u6 = 0
	*(*int64)(unsafe.Add(a, uint32(p2)+8)) = u6
	*(*int64)(unsafe.Add(a, uint32(p2))) = u6
	HI = 0
	PU = *(*float64)(unsafe.Add(a, _consts[79]))
	eB = c + base.I32_trunc_sat_f64_u(PU) + hJ
	fc = 0
	*(*int64)(unsafe.Add(a, uint32(eB)+24)) = fc
	*(*int64)(unsafe.Add(a, uint32(eB)+16)) = fc
	*(*int64)(unsafe.Add(a, uint32(eB)+8)) = fc
	*(*int64)(unsafe.Add(a, uint32(eB))) = fc
	HJ = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = HJ + 32
	if hL < 1 {
		goto a
	}
	PV = *(*float64)(unsafe.Add(a, _consts[78]))
	eC = hM
	jb = PV
j5:
	p9 = base.I32_trunc_sat_f64_u(jb)
	qa = eC << 3
	qb = *(*int32)(unsafe.Add(a, uint32(c+p9+qa)))
	qc = c + qa
	HK = *(*int32)(unsafe.Add(a, uint32(qc+p9)+4))
	if HK < qb {
		ww = jb
		goto j6
	}
	cp = qb
j7:
	PW = *(*float64)(unsafe.Add(a, _consts[79]))
	qd = cp>>3 + hJ + base.I32_trunc_sat_f64_u(PW)
	qe = 2147483647
	if uint32(qd) < uint32(qe) {
		goto j8
	}
	qf = qe
j9:
	qg = c + qf
	HL = int32(*(*uint8)(unsafe.Add(a, uint32(qg))))
	qh = 1
	HM = int32(int64(HL) | int64(qh<<(uint(cp&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(qg))) = uint8(HM)
	qi = cp + qh
	if qi < cp {
		goto ka
	}
	hQ = qi
kb:
	wv = *(*float64)(unsafe.Add(a, _consts[78]))
	HN = *(*int32)(unsafe.Add(a, uint32(qc+base.I32_trunc_sat_f64_u(wv))+4))
	if hQ <= HN {
		cp = hQ
		goto j7
	}
	ww = wv
j6:
	qj = eC + 1
	if qj < eC {
		goto kc
	}
	hR = qj
kd:
	if hR < p1 {
		eC = hR
		jb = ww
		goto j5
	}
	goto a
jW:
	Fn1221(m, b+848, hM, hL)
	a = m.M
	goto a
bR:
	Hx = Fn2525(m, dh)
	a = m.M
	p4 = Hx
	goto j0
jY:
	dh = base.F64_convert_i32_s(hN)
	goto jZ
j2:
	p5 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(af+7)>>3))+uint32(_consts[86]))))
	eA = int32(*(*uint16)(unsafe.Add(a, uint32(p5<<1)+uint32(_consts[15]))))
	hO = p5 * 12
	bg = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[16])))
	Hz = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[17])))
	if uint32(Hz) <= uint32(bg) {
		goto ke
	}
	*(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[16]))) = bg + eA
	HA = 0
	HB = *(*int32)(unsafe.Add(a, _consts[18]))
	HC = 254
	*(*uint8)(unsafe.Add(a, uint32(HB+int32(uint32(bg)>>4)))) = uint8(HC)
	if eA == HA {
		co = bg
		goto V
	}
	HD = 0
	HE = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryFill(m, HE+bg, HD, eA)
	co = bg
	goto V
ke:
	HF = Fn2538(m, eA, 0)
	a = m.M
	co = HF
	goto V
j3:
	hP = co
	goto j4
j8:
	qf = qd
	goto j9
ka:
	hQ = 2147483647
	goto kb
kc:
	hR = 2147483647
	goto kd
bN:
	if base.F64_lt(bG, float64(0)) != 0 {
		goto kf
	}
	ql = 2147483647
kg:
	if base.F64_ne(bG, bG) != 0 {
		goto kh
	}
	qm = ql
ki:
	l = qm
	goto jw
kf:
	ql = -2147483648
	goto kg
kh:
	qm = 0
	goto ki
W:
	IK = 0
	Qc = *(*float64)(unsafe.Add(a, _consts[83]))
	vh = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = vh
	vi = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = vi
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = vi
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = vh
	q4 = base.I32_trunc_sat_f64_u(Qc)
	Fn2621(m, b+848, q4, b+208)
	a = m.M
	IL = *(*int32)(unsafe.Add(a, uint32(c+q4)))
	bH = base.F64_add(base.F64_convert_i32_u(IL), float64(-1))
	if base.F64_gt(bH, float64(-2.147483649e+09)) == IK {
		goto bT
	}
	if base.F64_lt(bH, float64(2.147483648e+09)) == 0 {
		goto bT
	}
	ag = base.I32_trunc_sat_f64_s(bH)
kj:
	if base.F64_eq(fq, float64(0)) != 0 {
		goto kk
	}
	q7 = b + 848
	IM = 0
	IN = *(*int32)(unsafe.Add(a, _consts[80]))
	q8 = IN + 1
	h6 = *(*int32)(unsafe.Add(a, _consts[81]))
	if q8 <= h6 {
		goto kl
	}
	if h6 != 0 {
		goto km
	}
	dk = float64(4096)
kn:
	if base.F64_gt(dk, float64(-2.147483649e+09)) == 0 {
		goto bU
	}
	if base.F64_lt(dk, float64(2.147483648e+09)) == 0 {
		goto bU
	}
	q9 = base.I32_trunc_sat_f64_s(dk)
ko:
	ah = q9
kp:
	if ah < q8 {
		ah = ah << 1
		goto kp
	}
	if uint32(ah) < 8193 {
		goto kq
	}
	IP = Fn2538(m, ah, 0)
	a = m.M
	cq = IP
X:
	rb = 2147483647
	if uint32(cq) < uint32(rb) {
		goto kr
	}
	h8 = rb
ks:
	wy = *(*float64)(unsafe.Add(a, _consts[79]))
	if base.F64_eq(wy, float64(0)) != 0 {
		goto bV
	}
	IX = 0
	rc = *(*int32)(unsafe.Add(a, _consts[80]))
	if rc == IX {
		goto bV
	}
	rd = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryCopy(m, rd+h8, rd+base.I32_trunc_sat_f64_u(wy), rc)
bV:
	*(*int64)(unsafe.Add(a, _consts[82])) = 195
	IY = 0
	*(*float64)(unsafe.Add(a, _consts[79])) = base.F64_convert_i32_u(h8)
	*(*int32)(unsafe.Add(a, _consts[81])) = ah
kl:
	vj = 0
	*(*int64)(unsafe.Add(a, uint32(q7)+8)) = vj
	*(*int64)(unsafe.Add(a, uint32(q7))) = vj
	IZ = 0
	Qd = *(*float64)(unsafe.Add(a, _consts[79]))
	I0 = *(*int32)(unsafe.Add(a, _consts[80]))
	I1 = 15
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Qd)+I0))) = uint8(I1)
	re = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = re + 1
	rf = b + 848
	rg = re + 3
	h9 = *(*int32)(unsafe.Add(a, _consts[81]))
	if rg <= h9 {
		goto kt
	}
	if h9 != 0 {
		goto ku
	}
	dl = float64(4096)
kv:
	if base.F64_gt(dl, float64(-2.147483649e+09)) == 0 {
		goto bW
	}
	if base.F64_lt(dl, float64(2.147483648e+09)) == 0 {
		goto bW
	}
	rh = base.I32_trunc_sat_f64_s(dl)
kw:
	ai = rh
kx:
	if ai < rg {
		ai = ai << 1
		goto kx
	}
	if uint32(ai) < 8193 {
		goto ky
	}
	I3 = Fn2538(m, ai, 0)
	a = m.M
	cr = I3
Y:
	rj = 2147483647
	if uint32(cr) < uint32(rj) {
		goto kz
	}
	ib = rj
kA:
	wz = *(*float64)(unsafe.Add(a, _consts[79]))
	if base.F64_eq(wz, float64(0)) != 0 {
		goto bX
	}
	Jb = 0
	rk = *(*int32)(unsafe.Add(a, _consts[80]))
	if rk == Jb {
		goto bX
	}
	rl = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryCopy(m, rl+ib, rl+base.I32_trunc_sat_f64_u(wz), rk)
bX:
	*(*int64)(unsafe.Add(a, _consts[82])) = 195
	Jc = 0
	*(*float64)(unsafe.Add(a, _consts[79])) = base.F64_convert_i32_u(ib)
	*(*int32)(unsafe.Add(a, _consts[81])) = ai
kt:
	vk = 0
	*(*int64)(unsafe.Add(a, uint32(rf)+8)) = vk
	*(*int64)(unsafe.Add(a, uint32(rf))) = vk
	Jd = 0
	rm = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = rm + 2
	Qe = *(*float64)(unsafe.Add(a, _consts[79]))
	*(*uint16)(unsafe.Add(a, uint32(rm+(c+base.I32_trunc_sat_f64_u(Qe))))) = uint16(p)
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 72
	Qf = *(*float64)(unsafe.Add(a, _consts[83]))
	rn = base.I32_trunc_sat_f64_u(Qf)
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(rn)
	jd = base.F64_convert_i32_s(ag)
	if -1 < ag {
		eL = ag
		goto kB
	}
	if base.F64_gt(jd, float64(0)) != 0 {
		goto kC
	}
	ro = 0
kD:
	eL = ro
kB:
	if 2147483646 < uint32(eL) {
		goto bY
	}
	if base.F64_ne(jd, base.F64_convert_i32_u(eL)) != 0 {
		goto bY
	}
	Je = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_s(Je)
	vl = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = vl
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = vl
	Og = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Og
	Fn2613(m, rn, eL, b+144)
	a = m.M
kE:
	rp = b + 848
	Jh = 0
	Ji = *(*int32)(unsafe.Add(a, _consts[80]))
	rq = Ji + 1
	ic = *(*int32)(unsafe.Add(a, _consts[81]))
	if rq <= ic {
		goto kF
	}
	if ic != 0 {
		goto kG
	}
	dm = float64(4096)
kH:
	if base.F64_gt(dm, float64(-2.147483649e+09)) == 0 {
		goto bZ
	}
	if base.F64_lt(dm, float64(2.147483648e+09)) == 0 {
		goto bZ
	}
	rr = base.I32_trunc_sat_f64_s(dm)
kI:
	aj = rr
kJ:
	if aj < rq {
		aj = aj << 1
		goto kJ
	}
	if uint32(aj) < 8193 {
		goto kK
	}
	Jk = Fn2538(m, aj, 0)
	a = m.M
	cs = Jk
Z:
	rt = 2147483647
	if uint32(cs) < uint32(rt) {
		goto kL
	}
	ie = rt
kM:
	wA = *(*float64)(unsafe.Add(a, _consts[79]))
	if base.F64_eq(wA, float64(0)) != 0 {
		goto b0
	}
	Js = 0
	ru = *(*int32)(unsafe.Add(a, _consts[80]))
	if ru == Js {
		goto b0
	}
	rv = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryCopy(m, rv+ie, rv+base.I32_trunc_sat_f64_u(wA), ru)
b0:
	*(*int64)(unsafe.Add(a, _consts[82])) = 195
	Jt = 0
	*(*float64)(unsafe.Add(a, _consts[79])) = base.F64_convert_i32_u(ie)
	*(*int32)(unsafe.Add(a, _consts[81])) = aj
kF:
	vm = 0
	*(*int64)(unsafe.Add(a, uint32(rp)+8)) = vm
	*(*int64)(unsafe.Add(a, uint32(rp))) = vm
	Ju = 0
	Qg = *(*float64)(unsafe.Add(a, _consts[79]))
	Jv = *(*int32)(unsafe.Add(a, _consts[80]))
	Jw = 16
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Qg)+Jv))) = uint8(Jw)
	rw = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = rw + 1
	rx = b + 848
	ry = rw + 3
	ig = *(*int32)(unsafe.Add(a, _consts[81]))
	if ry <= ig {
		goto kN
	}
	if ig != 0 {
		goto kO
	}
	dn = float64(4096)
kP:
	if base.F64_gt(dn, float64(-2.147483649e+09)) == 0 {
		goto b1
	}
	if base.F64_lt(dn, float64(2.147483648e+09)) == 0 {
		goto b1
	}
	rz = base.I32_trunc_sat_f64_s(dn)
kQ:
	ak = rz
kR:
	if ak < ry {
		ak = ak << 1
		goto kR
	}
	if uint32(ak) < 8193 {
		goto kS
	}
	Jy = Fn2538(m, ak, 0)
	a = m.M
	ct = Jy
aa:
	rB = 2147483647
	if uint32(ct) < uint32(rB) {
		goto kT
	}
	ii = rB
kU:
	wB = *(*float64)(unsafe.Add(a, _consts[79]))
	if base.F64_eq(wB, float64(0)) != 0 {
		goto b2
	}
	JG = 0
	rC = *(*int32)(unsafe.Add(a, _consts[80]))
	if rC == JG {
		goto b2
	}
	rD = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryCopy(m, rD+ii, rD+base.I32_trunc_sat_f64_u(wB), rC)
b2:
	*(*int64)(unsafe.Add(a, _consts[82])) = 195
	JH = 0
	*(*float64)(unsafe.Add(a, _consts[79])) = base.F64_convert_i32_u(ii)
	*(*int32)(unsafe.Add(a, _consts[81])) = ak
kN:
	vn = 0
	*(*int64)(unsafe.Add(a, uint32(rx)+8)) = vn
	*(*int64)(unsafe.Add(a, uint32(rx))) = vn
	JI = 0
	rE = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = rE + 2
	Qh = *(*float64)(unsafe.Add(a, _consts[79]))
	*(*uint16)(unsafe.Add(a, uint32(rE+(c+base.I32_trunc_sat_f64_u(Qh))))) = uint16(p)
	rF = b + 848
	JJ = *(*int32)(unsafe.Add(a, _consts[80]))
	rG = JJ + 1
	ij = *(*int32)(unsafe.Add(a, _consts[81]))
	if rG <= ij {
		goto kV
	}
	if ij != 0 {
		goto kW
	}
	do = float64(4096)
kX:
	if base.F64_gt(do, float64(-2.147483649e+09)) == 0 {
		goto b3
	}
	if base.F64_lt(do, float64(2.147483648e+09)) == 0 {
		goto b3
	}
	rH = base.I32_trunc_sat_f64_s(do)
kY:
	al = rH
kZ:
	if al < rG {
		al = al << 1
		goto kZ
	}
	if uint32(al) < 8193 {
		goto k0
	}
	JL = Fn2538(m, al, 0)
	a = m.M
	cu = JL
ab:
	rJ = 2147483647
	if uint32(cu) < uint32(rJ) {
		goto k1
	}
	il = rJ
k2:
	wC = *(*float64)(unsafe.Add(a, _consts[79]))
	if base.F64_eq(wC, float64(0)) != 0 {
		goto b4
	}
	JT = 0
	rK = *(*int32)(unsafe.Add(a, _consts[80]))
	if rK == JT {
		goto b4
	}
	rL = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryCopy(m, rL+il, rL+base.I32_trunc_sat_f64_u(wC), rK)
b4:
	*(*int64)(unsafe.Add(a, _consts[82])) = 195
	JU = 0
	*(*float64)(unsafe.Add(a, _consts[79])) = base.F64_convert_i32_u(il)
	*(*int32)(unsafe.Add(a, _consts[81])) = al
kV:
	vo = 0
	*(*int64)(unsafe.Add(a, uint32(rF)+8)) = vo
	*(*int64)(unsafe.Add(a, uint32(rF))) = vo
	JV = 0
	Qi = *(*float64)(unsafe.Add(a, _consts[79]))
	JW = *(*int32)(unsafe.Add(a, _consts[80]))
	rM = 1
	JX = et ^ rM
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Qi)+JW))) = uint8(JX)
	rN = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = rN + rM
	rO = b + 848
	rP = rN + 3
	im = *(*int32)(unsafe.Add(a, _consts[81]))
	if rP <= im {
		goto k3
	}
	if im != 0 {
		goto k4
	}
	dp = float64(4096)
k5:
	if base.F64_gt(dp, float64(-2.147483649e+09)) == 0 {
		goto b5
	}
	if base.F64_lt(dp, float64(2.147483648e+09)) == 0 {
		goto b5
	}
	rQ = base.I32_trunc_sat_f64_s(dp)
k6:
	am = rQ
k7:
	if am < rP {
		am = am << 1
		goto k7
	}
	if uint32(am) < 8193 {
		goto k8
	}
	JZ = Fn2538(m, am, 0)
	a = m.M
	cv = JZ
ac:
	rS = 2147483647
	if uint32(cv) < uint32(rS) {
		goto k9
	}
	io = rS
la:
	wD = *(*float64)(unsafe.Add(a, _consts[79]))
	if base.F64_eq(wD, float64(0)) != 0 {
		goto b6
	}
	J7 = 0
	rT = *(*int32)(unsafe.Add(a, _consts[80]))
	if rT == J7 {
		goto b6
	}
	rU = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryCopy(m, rU+io, rU+base.I32_trunc_sat_f64_u(wD), rT)
b6:
	*(*int64)(unsafe.Add(a, _consts[82])) = 195
	J8 = 0
	*(*float64)(unsafe.Add(a, _consts[79])) = base.F64_convert_i32_u(io)
	*(*int32)(unsafe.Add(a, _consts[81])) = am
k3:
	vp = 0
	*(*int64)(unsafe.Add(a, uint32(rO)+8)) = vp
	*(*int64)(unsafe.Add(a, uint32(rO))) = vp
	J9 = 0
	rV = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = rV + 2
	Qj = *(*float64)(unsafe.Add(a, _consts[79]))
	rW = 65534
	if o < rW {
		goto lb
	}
	rX = rW
lc:
	*(*uint16)(unsafe.Add(a, uint32(rV+(c+base.I32_trunc_sat_f64_u(Qj))))) = uint16(rX)
	wE = float64(65535)
	if 65534 < k {
		goto ld
	}
	wF = base.F64_convert_i32_s(k)
le:
	if k == -1 {
		goto lf
	}
	aA = wF
lg:
	if base.F64_gt(aA, float64(-2.147483649e+09)) == 0 {
		goto b7
	}
	if base.F64_lt(aA, float64(2.147483648e+09)) == 0 {
		goto b7
	}
	r0 = base.I32_trunc_sat_f64_s(aA)
lh:
	r1 = b + 848
	Ka = 0
	Kb = *(*int32)(unsafe.Add(a, _consts[80]))
	r2 = Kb + 2
	ip = *(*int32)(unsafe.Add(a, _consts[81]))
	if r2 <= ip {
		goto li
	}
	if ip != 0 {
		goto lj
	}
	dq = float64(4096)
lk:
	if base.F64_gt(dq, float64(-2.147483649e+09)) == 0 {
		goto b8
	}
	if base.F64_lt(dq, float64(2.147483648e+09)) == 0 {
		goto b8
	}
	r3 = base.I32_trunc_sat_f64_s(dq)
ll:
	an = r3
lm:
	if an < r2 {
		an = an << 1
		goto lm
	}
	if uint32(an) < 8193 {
		goto ln
	}
	Kd = Fn2538(m, an, 0)
	a = m.M
	cw = Kd
ad:
	r5 = 2147483647
	if uint32(cw) < uint32(r5) {
		goto lo
	}
	ir = r5
lp:
	wG = *(*float64)(unsafe.Add(a, _consts[79]))
	if base.F64_eq(wG, float64(0)) != 0 {
		goto b9
	}
	Kl = 0
	r6 = *(*int32)(unsafe.Add(a, _consts[80]))
	if r6 == Kl {
		goto b9
	}
	r7 = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryCopy(m, r7+ir, r7+base.I32_trunc_sat_f64_u(wG), r6)
b9:
	*(*int64)(unsafe.Add(a, _consts[82])) = 195
	Km = 0
	*(*float64)(unsafe.Add(a, _consts[79])) = base.F64_convert_i32_u(ir)
	*(*int32)(unsafe.Add(a, _consts[81])) = an
li:
	vq = 0
	*(*int64)(unsafe.Add(a, uint32(r1)+8)) = vq
	*(*int64)(unsafe.Add(a, uint32(r1))) = vq
	Kn = 0
	Qk = *(*float64)(unsafe.Add(a, _consts[79]))
	r8 = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*uint16)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Qk)+r8))) = uint16(r0)
	r9 = r8 + 2
	*(*int32)(unsafe.Add(a, _consts[80])) = r9
	Ql = *(*float64)(unsafe.Add(a, _consts[84]))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_s(r9)
	fg = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = fg
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fg
	Ol = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Ol
	eR = b + 848
	sa = base.I32_trunc_sat_f64_u(Ql)
	Fn2621(m, eR, sa, b+128)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_s(l)
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = fg
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fg
	Om = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Om
	Fn2621(m, eR, sa, b+112)
	a = m.M
	Ko = *(*int32)(unsafe.Add(a, _consts[80]))
	sb = Ko + 4
	is = *(*int32)(unsafe.Add(a, _consts[81]))
	if sb <= is {
		goto lq
	}
	if is != 0 {
		goto lr
	}
	dr = float64(4096)
ls:
	if base.F64_gt(dr, float64(-2.147483649e+09)) == 0 {
		goto ca
	}
	if base.F64_lt(dr, float64(2.147483648e+09)) == 0 {
		goto ca
	}
	sc = base.I32_trunc_sat_f64_s(dr)
lt:
	ao = sc
lu:
	if ao < sb {
		ao = ao << 1
		goto lu
	}
	if uint32(ao) < 8193 {
		goto lv
	}
	Kq = Fn2538(m, ao, 0)
	a = m.M
	cx = Kq
ae:
	se = 2147483647
	if uint32(cx) < uint32(se) {
		goto lw
	}
	iu = se
lx:
	wH = *(*float64)(unsafe.Add(a, _consts[79]))
	if base.F64_eq(wH, float64(0)) != 0 {
		goto cb
	}
	Ky = 0
	sf = *(*int32)(unsafe.Add(a, _consts[80]))
	if sf == Ky {
		goto cb
	}
	sg = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryCopy(m, sg+iu, sg+base.I32_trunc_sat_f64_u(wH), sf)
cb:
	*(*int64)(unsafe.Add(a, _consts[82])) = 195
	Kz = 0
	*(*float64)(unsafe.Add(a, _consts[79])) = base.F64_convert_i32_u(iu)
	*(*int32)(unsafe.Add(a, _consts[81])) = ao
lq:
	vr = 0
	*(*int64)(unsafe.Add(a, uint32(eR)+8)) = vr
	*(*int64)(unsafe.Add(a, uint32(eR))) = vr
	KA = 0
	Qm = *(*float64)(unsafe.Add(a, _consts[79]))
	KB = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Qm)+KB))) = KA
	KC = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = KC + 4
cc:
	if eE == 0 {
		goto ly
	}
	sG = b + 848
	Le = 0
	Lf = *(*int32)(unsafe.Add(a, _consts[80]))
	sH = Lf + 1
	iC = *(*int32)(unsafe.Add(a, _consts[81]))
	if sH <= iC {
		goto lz
	}
	if iC != 0 {
		goto lA
	}
	ds = float64(4096)
lB:
	if base.F64_gt(ds, float64(-2.147483649e+09)) == 0 {
		goto cd
	}
	if base.F64_lt(ds, float64(2.147483648e+09)) == 0 {
		goto cd
	}
	sI = base.I32_trunc_sat_f64_s(ds)
lC:
	ap = sI
lD:
	if ap < sH {
		ap = ap << 1
		goto lD
	}
	if uint32(ap) < 8193 {
		goto lE
	}
	Lh = Fn2538(m, ap, 0)
	a = m.M
	cy = Lh
af:
	sK = 2147483647
	if uint32(cy) < uint32(sK) {
		goto lF
	}
	iE = sK
lG:
	wI = *(*float64)(unsafe.Add(a, _consts[79]))
	if base.F64_eq(wI, float64(0)) != 0 {
		goto ce
	}
	Lp = 0
	sL = *(*int32)(unsafe.Add(a, _consts[80]))
	if sL == Lp {
		goto ce
	}
	sM = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryCopy(m, sM+iE, sM+base.I32_trunc_sat_f64_u(wI), sL)
ce:
	*(*int64)(unsafe.Add(a, _consts[82])) = 195
	Lq = 0
	*(*float64)(unsafe.Add(a, _consts[79])) = base.F64_convert_i32_u(iE)
	*(*int32)(unsafe.Add(a, _consts[81])) = ap
lz:
	vz = 0
	*(*int64)(unsafe.Add(a, uint32(sG)+8)) = vz
	*(*int64)(unsafe.Add(a, uint32(sG))) = vz
	Lr = 0
	Qw = *(*float64)(unsafe.Add(a, _consts[79]))
	Ls = *(*int32)(unsafe.Add(a, _consts[80]))
	Lt = 19
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Qw)+Ls))) = uint8(Lt)
	sN = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = sN + 1
	sO = b + 848
	sP = sN + 3
	iF = *(*int32)(unsafe.Add(a, _consts[81]))
	if sP <= iF {
		goto lH
	}
	if iF != 0 {
		goto lI
	}
	dt = float64(4096)
lJ:
	if base.F64_gt(dt, float64(-2.147483649e+09)) == 0 {
		goto cf
	}
	if base.F64_lt(dt, float64(2.147483648e+09)) == 0 {
		goto cf
	}
	sQ = base.I32_trunc_sat_f64_s(dt)
lK:
	aq = sQ
lL:
	if aq < sP {
		aq = aq << 1
		goto lL
	}
	if uint32(aq) < 8193 {
		goto lM
	}
	Lv = Fn2538(m, aq, 0)
	a = m.M
	cz = Lv
ag:
	sS = 2147483647
	if uint32(cz) < uint32(sS) {
		goto lN
	}
	iH = sS
lO:
	wJ = *(*float64)(unsafe.Add(a, _consts[79]))
	if base.F64_eq(wJ, float64(0)) != 0 {
		goto cg
	}
	LD = 0
	sT = *(*int32)(unsafe.Add(a, _consts[80]))
	if sT == LD {
		goto cg
	}
	sU = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryCopy(m, sU+iH, sU+base.I32_trunc_sat_f64_u(wJ), sT)
cg:
	*(*int64)(unsafe.Add(a, _consts[82])) = 195
	LE = 0
	*(*float64)(unsafe.Add(a, _consts[79])) = base.F64_convert_i32_u(iH)
	*(*int32)(unsafe.Add(a, _consts[81])) = aq
lH:
	vA = 0
	*(*int64)(unsafe.Add(a, uint32(sO)+8)) = vA
	*(*int64)(unsafe.Add(a, uint32(sO))) = vA
	LF = 0
	sV = *(*int32)(unsafe.Add(a, _consts[80]))
	sW = 2
	*(*int32)(unsafe.Add(a, _consts[80])) = sV + sW
	Qx = *(*float64)(unsafe.Add(a, _consts[79]))
	*(*uint16)(unsafe.Add(a, uint32(sV+(c+base.I32_trunc_sat_f64_u(Qx))))) = uint16(eD)
	sX = b + 848
	LG = *(*int32)(unsafe.Add(a, _consts[80]))
	sY = LG + sW
	iI = *(*int32)(unsafe.Add(a, _consts[81]))
	if sY <= iI {
		goto lP
	}
	if iI != 0 {
		goto lQ
	}
	du = float64(4096)
lR:
	if base.F64_gt(du, float64(-2.147483649e+09)) == 0 {
		goto ch
	}
	if base.F64_lt(du, float64(2.147483648e+09)) == 0 {
		goto ch
	}
	sZ = base.I32_trunc_sat_f64_s(du)
lS:
	ar = sZ
lT:
	if ar < sY {
		ar = ar << 1
		goto lT
	}
	if uint32(ar) < 8193 {
		goto lU
	}
	LI = Fn2538(m, ar, 0)
	a = m.M
	cA = LI
ah:
	s1 = 2147483647
	if uint32(cA) < uint32(s1) {
		goto lV
	}
	iK = s1
lW:
	wK = *(*float64)(unsafe.Add(a, _consts[79]))
	if base.F64_eq(wK, float64(0)) != 0 {
		goto ci
	}
	LQ = 0
	s2 = *(*int32)(unsafe.Add(a, _consts[80]))
	if s2 == LQ {
		goto ci
	}
	s3 = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryCopy(m, s3+iK, s3+base.I32_trunc_sat_f64_u(wK), s2)
ci:
	*(*int64)(unsafe.Add(a, _consts[82])) = 195
	LR = 0
	*(*float64)(unsafe.Add(a, _consts[79])) = base.F64_convert_i32_u(iK)
	*(*int32)(unsafe.Add(a, _consts[81])) = ar
lP:
	vB = 0
	*(*int64)(unsafe.Add(a, uint32(sX)+8)) = vB
	*(*int64)(unsafe.Add(a, uint32(sX))) = vB
	LS = 0
	s4 = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = s4 + 2
	Qy = *(*float64)(unsafe.Add(a, _consts[79]))
	LT = eE + eD
	*(*uint16)(unsafe.Add(a, uint32(s4+(c+base.I32_trunc_sat_f64_u(Qy))))) = uint16(LT)
ly:
	Fn1222(m, b+848, es, j)
	a = m.M
	LU = m.ExcPending
	if LU != 0 {
		goto b
	}
	if base.F64_eq(fq, float64(0)) != 0 {
		goto lX
	}
	s5 = b + 848
	LV = 0
	LW = *(*int32)(unsafe.Add(a, _consts[80]))
	s6 = LW + 1
	iL = *(*int32)(unsafe.Add(a, _consts[81]))
	if s6 <= iL {
		goto lY
	}
	if iL != 0 {
		goto lZ
	}
	dv = float64(4096)
l0:
	if base.F64_gt(dv, float64(-2.147483649e+09)) == 0 {
		goto cj
	}
	if base.F64_lt(dv, float64(2.147483648e+09)) == 0 {
		goto cj
	}
	s7 = base.I32_trunc_sat_f64_s(dv)
l1:
	as = s7
l2:
	if as < s6 {
		as = as << 1
		goto l2
	}
	if uint32(as) < 8193 {
		goto l3
	}
	LY = Fn2538(m, as, 0)
	a = m.M
	cB = LY
ai:
	s9 = 2147483647
	if uint32(cB) < uint32(s9) {
		goto l4
	}
	iN = s9
l5:
	wL = *(*float64)(unsafe.Add(a, _consts[79]))
	if base.F64_eq(wL, float64(0)) != 0 {
		goto ck
	}
	Me = 0
	ta = *(*int32)(unsafe.Add(a, _consts[80]))
	if ta == Me {
		goto ck
	}
	tb = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryCopy(m, tb+iN, tb+base.I32_trunc_sat_f64_u(wL), ta)
ck:
	*(*int64)(unsafe.Add(a, _consts[82])) = 195
	Mf = 0
	*(*float64)(unsafe.Add(a, _consts[79])) = base.F64_convert_i32_u(iN)
	*(*int32)(unsafe.Add(a, _consts[81])) = as
lY:
	vC = 0
	*(*int64)(unsafe.Add(a, uint32(s5)+8)) = vC
	*(*int64)(unsafe.Add(a, uint32(s5))) = vC
	Mg = 0
	Qz = *(*float64)(unsafe.Add(a, _consts[79]))
	Mh = *(*int32)(unsafe.Add(a, _consts[80]))
	Mi = 17
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Qz)+Mh))) = uint8(Mi)
	tc = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = tc + 1
	td = b + 848
	te = tc + 3
	iO = *(*int32)(unsafe.Add(a, _consts[81]))
	if te <= iO {
		goto l6
	}
	if iO != 0 {
		goto l7
	}
	dw = float64(4096)
l8:
	if base.F64_gt(dw, float64(-2.147483649e+09)) == 0 {
		goto cl
	}
	if base.F64_lt(dw, float64(2.147483648e+09)) == 0 {
		goto cl
	}
	tf = base.I32_trunc_sat_f64_s(dw)
l9:
	at = tf
ma:
	if at < te {
		at = at << 1
		goto ma
	}
	if uint32(at) < 8193 {
		goto mb
	}
	Mk = Fn2538(m, at, 0)
	a = m.M
	cC = Mk
aj:
	th = 2147483647
	if uint32(cC) < uint32(th) {
		goto mc
	}
	iQ = th
md:
	wM = *(*float64)(unsafe.Add(a, _consts[79]))
	if base.F64_eq(wM, float64(0)) != 0 {
		goto cm
	}
	Ms = 0
	ti = *(*int32)(unsafe.Add(a, _consts[80]))
	if ti == Ms {
		goto cm
	}
	tj = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryCopy(m, tj+iQ, tj+base.I32_trunc_sat_f64_u(wM), ti)
cm:
	*(*int64)(unsafe.Add(a, _consts[82])) = 195
	Mt = 0
	*(*float64)(unsafe.Add(a, _consts[79])) = base.F64_convert_i32_u(iQ)
	*(*int32)(unsafe.Add(a, _consts[81])) = at
l6:
	vD = 0
	*(*int64)(unsafe.Add(a, uint32(td)+8)) = vD
	*(*int64)(unsafe.Add(a, uint32(td))) = vD
	Mu = 0
	tk = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = tk + 2
	QA = *(*float64)(unsafe.Add(a, _consts[79]))
	*(*uint16)(unsafe.Add(a, uint32(tk+(c+base.I32_trunc_sat_f64_u(QA))))) = uint16(p)
	tl = b + 848
	Mv = *(*int32)(unsafe.Add(a, _consts[80]))
	tm = Mv + 1
	iR = *(*int32)(unsafe.Add(a, _consts[81]))
	if tm <= iR {
		goto me
	}
	if iR != 0 {
		goto mf
	}
	dx = float64(4096)
mg:
	if base.F64_gt(dx, float64(-2.147483649e+09)) == 0 {
		goto cn
	}
	if base.F64_lt(dx, float64(2.147483648e+09)) == 0 {
		goto cn
	}
	tn = base.I32_trunc_sat_f64_s(dx)
mh:
	au = tn
mi:
	if au < tm {
		au = au << 1
		goto mi
	}
	if uint32(au) < 8193 {
		goto mj
	}
	Mx = Fn2538(m, au, 0)
	a = m.M
	cD = Mx
ak:
	tp = 2147483647
	if uint32(cD) < uint32(tp) {
		goto mk
	}
	iT = tp
ml:
	wN = *(*float64)(unsafe.Add(a, _consts[79]))
	if base.F64_eq(wN, float64(0)) != 0 {
		goto co
	}
	MF = 0
	tq = *(*int32)(unsafe.Add(a, _consts[80]))
	if tq == MF {
		goto co
	}
	tr = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryCopy(m, tr+iT, tr+base.I32_trunc_sat_f64_u(wN), tq)
co:
	*(*int64)(unsafe.Add(a, _consts[82])) = 195
	MG = 0
	*(*float64)(unsafe.Add(a, _consts[79])) = base.F64_convert_i32_u(iT)
	*(*int32)(unsafe.Add(a, _consts[81])) = au
me:
	vE = 0
	*(*int64)(unsafe.Add(a, uint32(tl)+8)) = vE
	*(*int64)(unsafe.Add(a, uint32(tl))) = vE
	MH = 0
	QB = *(*float64)(unsafe.Add(a, _consts[79]))
	MI = *(*int32)(unsafe.Add(a, _consts[80]))
	MJ = 30
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(QB)+MI))) = uint8(MJ)
	ts = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = ts + 1
	tt = b + 848
	tu = ts + 3
	iU = *(*int32)(unsafe.Add(a, _consts[81]))
	if tu <= iU {
		goto mm
	}
	if iU != 0 {
		goto mn
	}
	dy = float64(4096)
mo:
	if base.F64_gt(dy, float64(-2.147483649e+09)) == 0 {
		goto cp
	}
	if base.F64_lt(dy, float64(2.147483648e+09)) == 0 {
		goto cp
	}
	tv = base.I32_trunc_sat_f64_s(dy)
mp:
	av = tv
mq:
	if av < tu {
		av = av << 1
		goto mq
	}
	if uint32(av) < 8193 {
		goto mr
	}
	ML = Fn2538(m, av, 0)
	a = m.M
	cE = ML
al:
	tx = 2147483647
	if uint32(cE) < uint32(tx) {
		goto ms
	}
	iW = tx
mt:
	wO = *(*float64)(unsafe.Add(a, _consts[79]))
	if base.F64_eq(wO, float64(0)) != 0 {
		goto cq
	}
	MT = 0
	ty = *(*int32)(unsafe.Add(a, _consts[80]))
	if ty == MT {
		goto cq
	}
	tz = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryCopy(m, tz+iW, tz+base.I32_trunc_sat_f64_u(wO), ty)
cq:
	*(*int64)(unsafe.Add(a, _consts[82])) = 195
	MU = 0
	*(*float64)(unsafe.Add(a, _consts[79])) = base.F64_convert_i32_u(iW)
	*(*int32)(unsafe.Add(a, _consts[81])) = av
mm:
	vF = 0
	*(*int64)(unsafe.Add(a, uint32(tt)+8)) = vF
	*(*int64)(unsafe.Add(a, uint32(tt))) = vF
	MV = 0
	tA = *(*int32)(unsafe.Add(a, _consts[80]))
	tB = 2
	*(*int32)(unsafe.Add(a, _consts[80])) = tA + tB
	QC = *(*float64)(unsafe.Add(a, _consts[79]))
	*(*uint16)(unsafe.Add(a, uint32(tA+(c+base.I32_trunc_sat_f64_u(QC))))) = uint16(p)
	tC = b + 848
	MW = *(*int32)(unsafe.Add(a, _consts[80]))
	tD = MW + tB
	iX = *(*int32)(unsafe.Add(a, _consts[81]))
	if tD <= iX {
		goto mu
	}
	if iX != 0 {
		goto mv
	}
	dz = float64(4096)
mw:
	if base.F64_gt(dz, float64(-2.147483649e+09)) == 0 {
		goto cr
	}
	if base.F64_lt(dz, float64(2.147483648e+09)) == 0 {
		goto cr
	}
	tE = base.I32_trunc_sat_f64_s(dz)
mx:
	aw = tE
my:
	if aw < tD {
		aw = aw << 1
		goto my
	}
	if uint32(aw) < 8193 {
		goto mz
	}
	MY = Fn2538(m, aw, 0)
	a = m.M
	cF = MY
am:
	tG = 2147483647
	if uint32(cF) < uint32(tG) {
		goto mA
	}
	iZ = tG
mB:
	wP = *(*float64)(unsafe.Add(a, _consts[79]))
	if base.F64_eq(wP, float64(0)) != 0 {
		goto cs
	}
	M6 = 0
	tH = *(*int32)(unsafe.Add(a, _consts[80]))
	if tH == M6 {
		goto cs
	}
	tI = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryCopy(m, tI+iZ, tI+base.I32_trunc_sat_f64_u(wP), tH)
cs:
	*(*int64)(unsafe.Add(a, _consts[82])) = 195
	M7 = 0
	*(*float64)(unsafe.Add(a, _consts[79])) = base.F64_convert_i32_u(iZ)
	*(*int32)(unsafe.Add(a, _consts[81])) = aw
mu:
	vG = 0
	*(*int64)(unsafe.Add(a, uint32(tC)+8)) = vG
	*(*int64)(unsafe.Add(a, uint32(tC))) = vG
	M8 = 0
	QD = *(*float64)(unsafe.Add(a, _consts[79]))
	tJ = *(*int32)(unsafe.Add(a, _consts[80]))
	tK = 65534
	if o < tK {
		goto mC
	}
	tL = tK
mD:
	*(*uint16)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(QD)+tJ))) = uint16(tL)
	M9 = 0
	tM = tJ + 2
	*(*int32)(unsafe.Add(a, _consts[80])) = tM
	QE = *(*float64)(unsafe.Add(a, _consts[84]))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_s(tM)
	fj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = fj
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fj
	Or = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Or
	e1 = b + 848
	tN = base.I32_trunc_sat_f64_u(QE)
	Fn2621(m, e1, tN, b+96)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_s(ag)
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = fj
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fj
	Os = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Os
	Fn2621(m, e1, tN, b+80)
	a = m.M
	Na = *(*int32)(unsafe.Add(a, _consts[80]))
	tO = Na + 4
	i0 = *(*int32)(unsafe.Add(a, _consts[81]))
	if tO <= i0 {
		goto mE
	}
	if i0 != 0 {
		goto mF
	}
	dA = float64(4096)
mG:
	if base.F64_gt(dA, float64(-2.147483649e+09)) == 0 {
		goto ct
	}
	if base.F64_lt(dA, float64(2.147483648e+09)) == 0 {
		goto ct
	}
	tP = base.I32_trunc_sat_f64_s(dA)
mH:
	ax = tP
mI:
	if ax < tO {
		ax = ax << 1
		goto mI
	}
	if uint32(ax) < 8193 {
		goto mJ
	}
	Nc = Fn2538(m, ax, 0)
	a = m.M
	cG = Nc
an:
	tR = 2147483647
	if uint32(cG) < uint32(tR) {
		goto mK
	}
	i2 = tR
mL:
	wQ = *(*float64)(unsafe.Add(a, _consts[79]))
	if base.F64_eq(wQ, float64(0)) != 0 {
		goto cu
	}
	Nk = 0
	tS = *(*int32)(unsafe.Add(a, _consts[80]))
	if tS == Nk {
		goto cu
	}
	tT = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryCopy(m, tT+i2, tT+base.I32_trunc_sat_f64_u(wQ), tS)
cu:
	*(*int64)(unsafe.Add(a, _consts[82])) = 195
	Nl = 0
	*(*float64)(unsafe.Add(a, _consts[79])) = base.F64_convert_i32_u(i2)
	*(*int32)(unsafe.Add(a, _consts[81])) = ax
mE:
	vH = 0
	*(*int64)(unsafe.Add(a, uint32(e1)+8)) = vH
	*(*int64)(unsafe.Add(a, uint32(e1))) = vH
	Nm = 0
	QF = *(*float64)(unsafe.Add(a, _consts[79]))
	Nn = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(QF)+Nn))) = Nm
	No = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = No + 4
mM:
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 72
	QK = *(*float64)(unsafe.Add(a, _consts[83]))
	t6 = base.I32_trunc_sat_f64_u(QK)
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(t6)
	je = base.F64_convert_i32_s(l)
	if -1 < l {
		e3 = l
		goto mN
	}
	if base.F64_gt(je, float64(0)) != 0 {
		goto mO
	}
	t7 = 0
mP:
	e3 = t7
mN:
	if 2147483646 < uint32(e3) {
		goto cv
	}
	if base.F64_ne(je, base.F64_convert_i32_u(e3)) != 0 {
		goto cv
	}
	NE = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_s(NE)
	vL = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = vL
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = vL
	Ov = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Ov
	Fn2613(m, t6, e3, b+16)
	a = m.M
	goto a
jx:
	IJ = 0
	eI = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, _consts[87])) = eI + 1
	if 65535 < eI {
		goto av
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 2
	if 0 < o {
		goto mQ
	}
	dj = float64(0)
mR:
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = dj
	wx = float64(0)
	if base.F64_gt(dj, wx)|base.F64_lt(dj, wx) != 0 {
		p = eI
		fq = dj
		goto W
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 2
	if k != -1 {
		goto mS
	}
	jc = float64(0)
mT:
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = jc
	p = eI
	fq = jc
	goto W
jB:
	II = 0
	h5 = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, _consts[87])) = h5 + 1
	if h5 < 65536 {
		p = h5
		fq = float64(0)
		goto W
	}
	goto av
d:
	r = bh
	goto c
jz:
	HS = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if HS != 0 {
		goto mU
	}
	r = 65535
	goto c
jy:
	HR = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if 65535 < HR {
		goto mV
	}
	qn = 1
mW:
	r = qn
	goto c
mV:
	qn = 2
	goto mW
mU:
	PZ = *(*float64)(unsafe.Add(a, _consts[78]))
	HT = *(*int32)(unsafe.Add(a, uint32(q)+4))
	HU = *(*int32)(unsafe.Add(a, uint32(eF+base.I32_trunc_sat_f64_u(PZ)+HT<<3)))
	if 65535 < HU {
		goto mX
	}
	qo = 1
mY:
	r = qo
	goto c
mX:
	qo = 2
	goto mY
jA:
	if eG&253 == 5 {
		r = 0
		goto c
	}
	switch eG + -6 {
	case 0, 3:
		goto mZ
	default:
		bh = 0
		goto d
	case 2:
		goto m0
	case 4:
	}
	qx = 0
	qy = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if qy == qx {
		bh = qx
		goto d
	}
	HX = *(*int32)(unsafe.Add(a, uint32(q)+12))
	HY = Fn1223(m, HX)
	a = m.M
	qz = HY * qy
	qA = 65535
	if qz < qA {
		goto m1
	}
	qB = qA
m2:
	bh = qB
	goto d
mZ:
	qs = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if qs == -1 {
		bh = 0
		goto d
	}
	hU = qs
	qt = 0
m3:
	HW = Fn1223(m, hU)
	a = m.M
	qu = HW + qt
	qv = 65535
	if qu < qv {
		goto m4
	}
	hV = qv
m5:
	P1 = *(*float64)(unsafe.Add(a, _consts[77]))
	qw = *(*int32)(unsafe.Add(a, uint32(eF+hU*24+base.I32_trunc_sat_f64_u(P1))+16))
	if qw != -1 {
		hU = qw
		qt = hV
		goto m3
	}
	bh = hV
	goto d
m0:
	qp = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if qp == -1 {
		goto cw
	}
	hS = qp
	hT = 65535
m6:
	qq = Fn1223(m, hS)
	a = m.M
	if qq < hT {
		goto m7
	}
	eH = hT
m8:
	P0 = *(*float64)(unsafe.Add(a, _consts[77]))
	qr = *(*int32)(unsafe.Add(a, uint32(eF+hS*24+base.I32_trunc_sat_f64_u(P0))+16))
	if qr != -1 {
		hS = qr
		hT = eH
		goto m6
	}
	if eH == 65535 {
		goto cw
	}
	di = base.F64_convert_i32_s(eH)
m9:
	if base.F64_gt(di, float64(-2.147483649e+09)) == 0 {
		goto cx
	}
	if base.F64_lt(di, float64(2.147483648e+09)) == 0 {
		goto cx
	}
	r = base.I32_trunc_sat_f64_s(di)
	goto c
cw:
	di = float64(0)
	goto m9
m7:
	eH = qq
	goto m8
cx:
	HV = Fn2525(m, di)
	a = m.M
	r = HV
	goto c
m4:
	hV = qu
	goto m5
m1:
	qB = qz
	goto m2
jC:
	qM = b + 848
	Ih = 0
	Ii = m.G0
	qN = 64
	f = Ii - qN
	m.G0 = f
	P6 = *(*float64)(unsafe.Add(a, _consts[84]))
	Ij = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = base.F64_convert_i32_s(Ij)
	fe = 1
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = fe
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = fe
	Oe = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = Oe
	hZ = f + 48
	qO = base.I32_trunc_sat_f64_u(P6)
	Fn2621(m, hZ, qO, f+16)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = base.F64_convert_i32_s(l)
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = fe
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = fe
	Of = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(f))) = Of
	Fn2621(m, hZ, qO, f)
	a = m.M
	qP = 4
	Fn1042(m, hZ, qP)
	a = m.M
	Ik = *(*int32)(unsafe.Add(a, _consts[3]))
	P7 = *(*float64)(unsafe.Add(a, _consts[79]))
	Il = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, uint32(Ik+base.I32_trunc_sat_f64_u(P7)+Il))) = Ih
	vc = 0
	*(*int64)(unsafe.Add(a, uint32(qM))) = vc
	*(*int64)(unsafe.Add(a, uint32(qM)+8)) = vc
	Im = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = Im + qP
	m.G0 = f + qN
	qQ = b + 848
	In = 0
	Io = *(*int32)(unsafe.Add(a, _consts[80]))
	h0 = 4
	Ip = m.G0
	qR = 16
	h1 = Ip - qR
	m.G0 = h1
	Fn1042(m, h1, h0)
	a = m.M
	Iq = *(*int32)(unsafe.Add(a, _consts[3]))
	P8 = *(*float64)(unsafe.Add(a, _consts[79]))
	Ir = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, uint32(Iq+base.I32_trunc_sat_f64_u(P8)+Ir))) = Io + h0
	vd = 0
	*(*int64)(unsafe.Add(a, uint32(qQ))) = vd
	*(*int64)(unsafe.Add(a, uint32(qQ)+8)) = vd
	Is = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = Is + h0
	m.G0 = h1 + qR
	goto bO
mQ:
	dj = float64(1)
	goto mR
mS:
	jc = float64(1)
	goto mT
bT:
	if base.F64_lt(bH, float64(0)) != 0 {
		goto na
	}
	q5 = 2147483647
nb:
	if base.F64_ne(bH, bH) != 0 {
		goto nc
	}
	q6 = q5
nd:
	ag = q6
	goto kj
na:
	q5 = -2147483648
	goto nb
nc:
	q6 = 0
	goto nd
kk:
	Fn1449(m, b+784, ag)
	a = m.M
	KD = m.ExcPending
	if KD != 0 {
		goto b
	}
	if et == 0 {
		goto ne
	}
	sh = b + 848
	KE = 13
	KF = 0
	KG = m.G0
	si = 16
	iv = KG - si
	m.G0 = iv
	sj = 1
	Fn1042(m, iv, sj)
	a = m.M
	KH = *(*int32)(unsafe.Add(a, _consts[3]))
	Qn = *(*float64)(unsafe.Add(a, _consts[79]))
	KI = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*uint8)(unsafe.Add(a, uint32(KH+base.I32_trunc_sat_f64_u(Qn)+KI))) = uint8(KE)
	vs = 0
	*(*int64)(unsafe.Add(a, uint32(sh))) = vs
	*(*int64)(unsafe.Add(a, uint32(sh)+8)) = vs
	KJ = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = KJ + sj
	m.G0 = iv + si
	sk = b + 848
	KK = 0
	KL = m.G0
	sl = 16
	iw = KL - sl
	m.G0 = iw
	sm = 2
	Fn1042(m, iw, sm)
	a = m.M
	vt = 0
	*(*int64)(unsafe.Add(a, uint32(sk))) = vt
	*(*int64)(unsafe.Add(a, uint32(sk)+8)) = vt
	sn = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = sn + sm
	KM = *(*int32)(unsafe.Add(a, _consts[3]))
	Qo = *(*float64)(unsafe.Add(a, _consts[79]))
	*(*uint16)(unsafe.Add(a, uint32(sn+(KM+base.I32_trunc_sat_f64_u(Qo))))) = uint16(p)
	m.G0 = iw + sl
	so = b + 848
	KN = 0
	KO = *(*int32)(unsafe.Add(a, _consts[80]))
	KP = m.G0
	sp = 16
	ix = KP - sp
	m.G0 = ix
	sq = 4
	Fn1042(m, ix, sq)
	a = m.M
	KQ = *(*int32)(unsafe.Add(a, _consts[3]))
	Qp = *(*float64)(unsafe.Add(a, _consts[79]))
	KR = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, uint32(KQ+base.I32_trunc_sat_f64_u(Qp)+KR))) = KO + 8
	vu = 0
	*(*int64)(unsafe.Add(a, uint32(so))) = vu
	*(*int64)(unsafe.Add(a, uint32(so)+8)) = vu
	KS = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = KS + sq
	m.G0 = ix + sp
	sr = b + 848
	KT = 0
	KU = m.G0
	ss = 64
	g = KU - ss
	m.G0 = g
	Qq = *(*float64)(unsafe.Add(a, _consts[84]))
	KV = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = base.F64_convert_i32_s(KV)
	fh = 1
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = fh
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = fh
	On = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = On
	iy = g + 48
	st = base.I32_trunc_sat_f64_u(Qq)
	Fn2621(m, iy, st, g+16)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = base.F64_convert_i32_s(l)
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = fh
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = fh
	Oo = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(g))) = Oo
	Fn2621(m, iy, st, g)
	a = m.M
	su = 4
	Fn1042(m, iy, su)
	a = m.M
	KW = *(*int32)(unsafe.Add(a, _consts[3]))
	Qr = *(*float64)(unsafe.Add(a, _consts[79]))
	KX = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, uint32(KW+base.I32_trunc_sat_f64_u(Qr)+KX))) = KT
	vv = 0
	*(*int64)(unsafe.Add(a, uint32(sr))) = vv
	*(*int64)(unsafe.Add(a, uint32(sr)+8)) = vv
	KY = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = KY + su
	m.G0 = g + ss
	goto cc
bU:
	IO = Fn2525(m, dk)
	a = m.M
	q9 = IO
	goto ko
km:
	dk = base.F64_convert_i32_s(h6)
	goto kn
kq:
	ra = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ah+7)>>3))+uint32(_consts[86]))))
	eJ = int32(*(*uint16)(unsafe.Add(a, uint32(ra<<1)+uint32(_consts[15]))))
	h7 = ra * 12
	bi = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[16])))
	IQ = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[17])))
	if uint32(IQ) <= uint32(bi) {
		goto nf
	}
	*(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[16]))) = bi + eJ
	IR = 0
	IS = *(*int32)(unsafe.Add(a, _consts[18]))
	IT = 254
	*(*uint8)(unsafe.Add(a, uint32(IS+int32(uint32(bi)>>4)))) = uint8(IT)
	if eJ == IR {
		cq = bi
		goto X
	}
	IU = 0
	IV = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryFill(m, IV+bi, IU, eJ)
	cq = bi
	goto X
nf:
	IW = Fn2538(m, eJ, 0)
	a = m.M
	cq = IW
	goto X
kr:
	h8 = cq
	goto ks
bW:
	I2 = Fn2525(m, dl)
	a = m.M
	rh = I2
	goto kw
ku:
	dl = base.F64_convert_i32_s(h9)
	goto kv
ky:
	ri = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ai+7)>>3))+uint32(_consts[86]))))
	eK = int32(*(*uint16)(unsafe.Add(a, uint32(ri<<1)+uint32(_consts[15]))))
	ia = ri * 12
	bj = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[16])))
	I4 = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[17])))
	if uint32(I4) <= uint32(bj) {
		goto ng
	}
	*(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[16]))) = bj + eK
	I5 = 0
	I6 = *(*int32)(unsafe.Add(a, _consts[18]))
	I7 = 254
	*(*uint8)(unsafe.Add(a, uint32(I6+int32(uint32(bj)>>4)))) = uint8(I7)
	if eK == I5 {
		cr = bj
		goto Y
	}
	I8 = 0
	I9 = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryFill(m, I9+bj, I8, eK)
	cr = bj
	goto Y
ng:
	Ja = Fn2538(m, eK, 0)
	a = m.M
	cr = Ja
	goto Y
kz:
	ib = cr
	goto kA
kC:
	ro = -1
	goto kD
bY:
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = jd
	Jf = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_s(Jf)
	ff = 1
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ff
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ff
	Oh = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Oh
	Oi = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Oi
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ff
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ff
	Oj = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Oj
	Ok = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Ok
	Fn1159(m, b+832, b+192, b+176, b+160)
	a = m.M
	Jg = m.ExcPending
	if Jg != 0 {
		goto b
	}
	goto kE
bZ:
	Jj = Fn2525(m, dm)
	a = m.M
	rr = Jj
	goto kI
kG:
	dm = base.F64_convert_i32_s(ic)
	goto kH
kK:
	rs = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aj+7)>>3))+uint32(_consts[86]))))
	eM = int32(*(*uint16)(unsafe.Add(a, uint32(rs<<1)+uint32(_consts[15]))))
	id = rs * 12
	bk = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[16])))
	Jl = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[17])))
	if uint32(Jl) <= uint32(bk) {
		goto nh
	}
	*(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[16]))) = bk + eM
	Jm = 0
	Jn = *(*int32)(unsafe.Add(a, _consts[18]))
	Jo = 254
	*(*uint8)(unsafe.Add(a, uint32(Jn+int32(uint32(bk)>>4)))) = uint8(Jo)
	if eM == Jm {
		cs = bk
		goto Z
	}
	Jp = 0
	Jq = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryFill(m, Jq+bk, Jp, eM)
	cs = bk
	goto Z
nh:
	Jr = Fn2538(m, eM, 0)
	a = m.M
	cs = Jr
	goto Z
kL:
	ie = cs
	goto kM
b1:
	Jx = Fn2525(m, dn)
	a = m.M
	rz = Jx
	goto kQ
kO:
	dn = base.F64_convert_i32_s(ig)
	goto kP
kS:
	rA = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ak+7)>>3))+uint32(_consts[86]))))
	eN = int32(*(*uint16)(unsafe.Add(a, uint32(rA<<1)+uint32(_consts[15]))))
	ih = rA * 12
	bl = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[16])))
	Jz = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[17])))
	if uint32(Jz) <= uint32(bl) {
		goto ni
	}
	*(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[16]))) = bl + eN
	JA = 0
	JB = *(*int32)(unsafe.Add(a, _consts[18]))
	JC = 254
	*(*uint8)(unsafe.Add(a, uint32(JB+int32(uint32(bl)>>4)))) = uint8(JC)
	if eN == JA {
		ct = bl
		goto aa
	}
	JD = 0
	JE = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryFill(m, JE+bl, JD, eN)
	ct = bl
	goto aa
ni:
	JF = Fn2538(m, eN, 0)
	a = m.M
	ct = JF
	goto aa
kT:
	ii = ct
	goto kU
b3:
	JK = Fn2525(m, do)
	a = m.M
	rH = JK
	goto kY
kW:
	do = base.F64_convert_i32_s(ij)
	goto kX
k0:
	rI = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(al+7)>>3))+uint32(_consts[86]))))
	eO = int32(*(*uint16)(unsafe.Add(a, uint32(rI<<1)+uint32(_consts[15]))))
	ik = rI * 12
	bm = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[16])))
	JM = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[17])))
	if uint32(JM) <= uint32(bm) {
		goto nj
	}
	*(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[16]))) = bm + eO
	JN = 0
	JO = *(*int32)(unsafe.Add(a, _consts[18]))
	JP = 254
	*(*uint8)(unsafe.Add(a, uint32(JO+int32(uint32(bm)>>4)))) = uint8(JP)
	if eO == JN {
		cu = bm
		goto ab
	}
	JQ = 0
	JR = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryFill(m, JR+bm, JQ, eO)
	cu = bm
	goto ab
nj:
	JS = Fn2538(m, eO, 0)
	a = m.M
	cu = JS
	goto ab
k1:
	il = cu
	goto k2
b5:
	JY = Fn2525(m, dp)
	a = m.M
	rQ = JY
	goto k6
k4:
	dp = base.F64_convert_i32_s(im)
	goto k5
k8:
	rR = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(am+7)>>3))+uint32(_consts[86]))))
	eP = int32(*(*uint16)(unsafe.Add(a, uint32(rR<<1)+uint32(_consts[15]))))
	in = rR * 12
	bn = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[16])))
	J0 = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[17])))
	if uint32(J0) <= uint32(bn) {
		goto nk
	}
	*(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[16]))) = bn + eP
	J1 = 0
	J2 = *(*int32)(unsafe.Add(a, _consts[18]))
	J3 = 254
	*(*uint8)(unsafe.Add(a, uint32(J2+int32(uint32(bn)>>4)))) = uint8(J3)
	if eP == J1 {
		cv = bn
		goto ac
	}
	J4 = 0
	J5 = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryFill(m, J5+bn, J4, eP)
	cv = bn
	goto ac
nk:
	J6 = Fn2538(m, eP, 0)
	a = m.M
	cv = J6
	goto ac
k9:
	io = cv
	goto la
lb:
	rX = o
	goto lc
b7:
	if base.F64_lt(aA, float64(0)) != 0 {
		goto nl
	}
	rY = 2147483647
nm:
	if base.F64_ne(aA, aA) != 0 {
		goto nn
	}
	rZ = rY
no:
	r0 = rZ
	goto lh
ld:
	wF = wE
	goto le
lf:
	aA = wE
	goto lg
nl:
	rY = -2147483648
	goto nm
nn:
	rZ = 0
	goto no
b8:
	Kc = Fn2525(m, dq)
	a = m.M
	r3 = Kc
	goto ll
lj:
	dq = base.F64_convert_i32_s(ip)
	goto lk
ln:
	r4 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(an+7)>>3))+uint32(_consts[86]))))
	eQ = int32(*(*uint16)(unsafe.Add(a, uint32(r4<<1)+uint32(_consts[15]))))
	iq = r4 * 12
	bo = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[16])))
	Ke = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[17])))
	if uint32(Ke) <= uint32(bo) {
		goto np
	}
	*(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[16]))) = bo + eQ
	Kf = 0
	Kg = *(*int32)(unsafe.Add(a, _consts[18]))
	Kh = 254
	*(*uint8)(unsafe.Add(a, uint32(Kg+int32(uint32(bo)>>4)))) = uint8(Kh)
	if eQ == Kf {
		cw = bo
		goto ad
	}
	Ki = 0
	Kj = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryFill(m, Kj+bo, Ki, eQ)
	cw = bo
	goto ad
np:
	Kk = Fn2538(m, eQ, 0)
	a = m.M
	cw = Kk
	goto ad
lo:
	ir = cw
	goto lp
ca:
	Kp = Fn2525(m, dr)
	a = m.M
	sc = Kp
	goto lt
lr:
	dr = base.F64_convert_i32_s(is)
	goto ls
lv:
	sd = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ao+7)>>3))+uint32(_consts[86]))))
	eS = int32(*(*uint16)(unsafe.Add(a, uint32(sd<<1)+uint32(_consts[15]))))
	it = sd * 12
	bp = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[16])))
	Kr = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[17])))
	if uint32(Kr) <= uint32(bp) {
		goto nq
	}
	*(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[16]))) = bp + eS
	Ks = 0
	Kt = *(*int32)(unsafe.Add(a, _consts[18]))
	Ku = 254
	*(*uint8)(unsafe.Add(a, uint32(Kt+int32(uint32(bp)>>4)))) = uint8(Ku)
	if eS == Ks {
		cx = bp
		goto ae
	}
	Kv = 0
	Kw = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryFill(m, Kw+bp, Kv, eS)
	cx = bp
	goto ae
nq:
	Kx = Fn2538(m, eS, 0)
	a = m.M
	cx = Kx
	goto ae
lw:
	iu = cx
	goto lx
ne:
	sv = b + 848
	KZ = 31
	K0 = 0
	K1 = m.G0
	sw = 16
	iz = K1 - sw
	m.G0 = iz
	sx = 1
	Fn1042(m, iz, sx)
	a = m.M
	K2 = *(*int32)(unsafe.Add(a, _consts[3]))
	Qs = *(*float64)(unsafe.Add(a, _consts[79]))
	K3 = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*uint8)(unsafe.Add(a, uint32(K2+base.I32_trunc_sat_f64_u(Qs)+K3))) = uint8(KZ)
	vw = 0
	*(*int64)(unsafe.Add(a, uint32(sv))) = vw
	*(*int64)(unsafe.Add(a, uint32(sv)+8)) = vw
	K4 = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = K4 + sx
	m.G0 = iz + sw
	sy = b + 848
	K5 = 0
	K6 = m.G0
	sz = 16
	iA = K6 - sz
	m.G0 = iA
	sA = 2
	Fn1042(m, iA, sA)
	a = m.M
	vx = 0
	*(*int64)(unsafe.Add(a, uint32(sy))) = vx
	*(*int64)(unsafe.Add(a, uint32(sy)+8)) = vx
	sB = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = sB + sA
	K7 = *(*int32)(unsafe.Add(a, _consts[3]))
	Qt = *(*float64)(unsafe.Add(a, _consts[79]))
	*(*uint16)(unsafe.Add(a, uint32(sB+(K7+base.I32_trunc_sat_f64_u(Qt))))) = uint16(p)
	m.G0 = iA + sz
	sC = b + 848
	K8 = 0
	K9 = m.G0
	sD = 64
	h = K9 - sD
	m.G0 = h
	Qu = *(*float64)(unsafe.Add(a, _consts[84]))
	La = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = base.F64_convert_i32_s(La)
	fi = 1
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = fi
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = fi
	Op = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = Op
	iB = h + 48
	sE = base.I32_trunc_sat_f64_u(Qu)
	Fn2621(m, iB, sE, h+16)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = base.F64_convert_i32_s(l)
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = fi
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = fi
	Oq = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(h))) = Oq
	Fn2621(m, iB, sE, h)
	a = m.M
	sF = 4
	Fn1042(m, iB, sF)
	a = m.M
	Lb = *(*int32)(unsafe.Add(a, _consts[3]))
	Qv = *(*float64)(unsafe.Add(a, _consts[79]))
	Lc = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, uint32(Lb+base.I32_trunc_sat_f64_u(Qv)+Lc))) = K8
	vy = 0
	*(*int64)(unsafe.Add(a, uint32(sC))) = vy
	*(*int64)(unsafe.Add(a, uint32(sC)+8)) = vy
	Ld = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = Ld + sF
	m.G0 = h + sD
	goto cc
cd:
	Lg = Fn2525(m, ds)
	a = m.M
	sI = Lg
	goto lC
lA:
	ds = base.F64_convert_i32_s(iC)
	goto lB
lE:
	sJ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ap+7)>>3))+uint32(_consts[86]))))
	eT = int32(*(*uint16)(unsafe.Add(a, uint32(sJ<<1)+uint32(_consts[15]))))
	iD = sJ * 12
	bq = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[16])))
	Li = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[17])))
	if uint32(Li) <= uint32(bq) {
		goto nr
	}
	*(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[16]))) = bq + eT
	Lj = 0
	Lk = *(*int32)(unsafe.Add(a, _consts[18]))
	Ll = 254
	*(*uint8)(unsafe.Add(a, uint32(Lk+int32(uint32(bq)>>4)))) = uint8(Ll)
	if eT == Lj {
		cy = bq
		goto af
	}
	Lm = 0
	Ln = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryFill(m, Ln+bq, Lm, eT)
	cy = bq
	goto af
nr:
	Lo = Fn2538(m, eT, 0)
	a = m.M
	cy = Lo
	goto af
lF:
	iE = cy
	goto lG
cf:
	Lu = Fn2525(m, dt)
	a = m.M
	sQ = Lu
	goto lK
lI:
	dt = base.F64_convert_i32_s(iF)
	goto lJ
lM:
	sR = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aq+7)>>3))+uint32(_consts[86]))))
	eU = int32(*(*uint16)(unsafe.Add(a, uint32(sR<<1)+uint32(_consts[15]))))
	iG = sR * 12
	br = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[16])))
	Lw = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[17])))
	if uint32(Lw) <= uint32(br) {
		goto ns
	}
	*(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[16]))) = br + eU
	Lx = 0
	Ly = *(*int32)(unsafe.Add(a, _consts[18]))
	Lz = 254
	*(*uint8)(unsafe.Add(a, uint32(Ly+int32(uint32(br)>>4)))) = uint8(Lz)
	if eU == Lx {
		cz = br
		goto ag
	}
	LA = 0
	LB = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryFill(m, LB+br, LA, eU)
	cz = br
	goto ag
ns:
	LC = Fn2538(m, eU, 0)
	a = m.M
	cz = LC
	goto ag
lN:
	iH = cz
	goto lO
ch:
	LH = Fn2525(m, du)
	a = m.M
	sZ = LH
	goto lS
lQ:
	du = base.F64_convert_i32_s(iI)
	goto lR
lU:
	s0 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ar+7)>>3))+uint32(_consts[86]))))
	eV = int32(*(*uint16)(unsafe.Add(a, uint32(s0<<1)+uint32(_consts[15]))))
	iJ = s0 * 12
	bs = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[16])))
	LJ = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[17])))
	if uint32(LJ) <= uint32(bs) {
		goto nt
	}
	*(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[16]))) = bs + eV
	LK = 0
	LL = *(*int32)(unsafe.Add(a, _consts[18]))
	LM = 254
	*(*uint8)(unsafe.Add(a, uint32(LL+int32(uint32(bs)>>4)))) = uint8(LM)
	if eV == LK {
		cA = bs
		goto ah
	}
	LN = 0
	LO = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryFill(m, LO+bs, LN, eV)
	cA = bs
	goto ah
nt:
	LP = Fn2538(m, eV, 0)
	a = m.M
	cA = LP
	goto ah
lV:
	iK = cA
	goto lW
lX:
	tU = b + 848
	Np = 14
	Nq = 0
	Nr = m.G0
	tV = 16
	i3 = Nr - tV
	m.G0 = i3
	tW = 1
	Fn1042(m, i3, tW)
	a = m.M
	Ns = *(*int32)(unsafe.Add(a, _consts[3]))
	QG = *(*float64)(unsafe.Add(a, _consts[79]))
	Nt = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*uint8)(unsafe.Add(a, uint32(Ns+base.I32_trunc_sat_f64_u(QG)+Nt))) = uint8(Np)
	vI = 0
	*(*int64)(unsafe.Add(a, uint32(tU))) = vI
	*(*int64)(unsafe.Add(a, uint32(tU)+8)) = vI
	Nu = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = Nu + tW
	m.G0 = i3 + tV
	tX = b + 848
	Nv = 0
	Nw = m.G0
	tY = 16
	i4 = Nw - tY
	m.G0 = i4
	tZ = 2
	Fn1042(m, i4, tZ)
	a = m.M
	vJ = 0
	*(*int64)(unsafe.Add(a, uint32(tX))) = vJ
	*(*int64)(unsafe.Add(a, uint32(tX)+8)) = vJ
	t0 = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = t0 + tZ
	Nx = *(*int32)(unsafe.Add(a, _consts[3]))
	QH = *(*float64)(unsafe.Add(a, _consts[79]))
	*(*uint16)(unsafe.Add(a, uint32(t0+(Nx+base.I32_trunc_sat_f64_u(QH))))) = uint16(p)
	m.G0 = i4 + tY
	t1 = b + 848
	if k == 1 {
		goto nu
	}
	t2 = ag
nv:
	Ny = 0
	Nz = m.G0
	t3 = 64
	i = Nz - t3
	m.G0 = i
	QI = *(*float64)(unsafe.Add(a, _consts[84]))
	NA = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = base.F64_convert_i32_s(NA)
	fk = 1
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = fk
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = fk
	Ot = *(*int64)(unsafe.Add(a, uint32(i)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = Ot
	i5 = i + 48
	t4 = base.I32_trunc_sat_f64_u(QI)
	Fn2621(m, i5, t4, i+16)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = base.F64_convert_i32_s(t2)
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = fk
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = fk
	Ou = *(*int64)(unsafe.Add(a, uint32(i)+32))
	*(*int64)(unsafe.Add(a, uint32(i))) = Ou
	Fn2621(m, i5, t4, i)
	a = m.M
	t5 = 4
	Fn1042(m, i5, t5)
	a = m.M
	NB = *(*int32)(unsafe.Add(a, _consts[3]))
	QJ = *(*float64)(unsafe.Add(a, _consts[79]))
	NC = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, uint32(NB+base.I32_trunc_sat_f64_u(QJ)+NC))) = Ny
	vK = 0
	*(*int64)(unsafe.Add(a, uint32(t1))) = vK
	*(*int64)(unsafe.Add(a, uint32(t1)+8)) = vK
	ND = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = ND + t5
	m.G0 = i + t3
	goto mM
cj:
	LX = Fn2525(m, dv)
	a = m.M
	s7 = LX
	goto l1
lZ:
	dv = base.F64_convert_i32_s(iL)
	goto l0
l3:
	s8 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(as+7)>>3))+uint32(_consts[86]))))
	eW = int32(*(*uint16)(unsafe.Add(a, uint32(s8<<1)+uint32(_consts[15]))))
	iM = s8 * 12
	bt = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[16])))
	LZ = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[17])))
	if uint32(LZ) <= uint32(bt) {
		goto nw
	}
	*(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[16]))) = bt + eW
	L0 = 0
	L4 = *(*int32)(unsafe.Add(a, _consts[18]))
	Ma = 254
	*(*uint8)(unsafe.Add(a, uint32(L4+int32(uint32(bt)>>4)))) = uint8(Ma)
	if eW == L0 {
		cB = bt
		goto ai
	}
	Mb = 0
	Mc = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryFill(m, Mc+bt, Mb, eW)
	cB = bt
	goto ai
nw:
	Md = Fn2538(m, eW, 0)
	a = m.M
	cB = Md
	goto ai
l4:
	iN = cB
	goto l5
cl:
	Mj = Fn2525(m, dw)
	a = m.M
	tf = Mj
	goto l9
l7:
	dw = base.F64_convert_i32_s(iO)
	goto l8
mb:
	tg = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(at+7)>>3))+uint32(_consts[86]))))
	eX = int32(*(*uint16)(unsafe.Add(a, uint32(tg<<1)+uint32(_consts[15]))))
	iP = tg * 12
	bu = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[16])))
	Ml = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[17])))
	if uint32(Ml) <= uint32(bu) {
		goto nx
	}
	*(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[16]))) = bu + eX
	Mm = 0
	Mn = *(*int32)(unsafe.Add(a, _consts[18]))
	Mo = 254
	*(*uint8)(unsafe.Add(a, uint32(Mn+int32(uint32(bu)>>4)))) = uint8(Mo)
	if eX == Mm {
		cC = bu
		goto aj
	}
	Mp = 0
	Mq = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryFill(m, Mq+bu, Mp, eX)
	cC = bu
	goto aj
nx:
	Mr = Fn2538(m, eX, 0)
	a = m.M
	cC = Mr
	goto aj
mc:
	iQ = cC
	goto md
cn:
	Mw = Fn2525(m, dx)
	a = m.M
	tn = Mw
	goto mh
mf:
	dx = base.F64_convert_i32_s(iR)
	goto mg
mj:
	to = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(au+7)>>3))+uint32(_consts[86]))))
	eY = int32(*(*uint16)(unsafe.Add(a, uint32(to<<1)+uint32(_consts[15]))))
	iS = to * 12
	bv = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[16])))
	My = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[17])))
	if uint32(My) <= uint32(bv) {
		goto ny
	}
	*(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[16]))) = bv + eY
	Mz = 0
	MA = *(*int32)(unsafe.Add(a, _consts[18]))
	MB = 254
	*(*uint8)(unsafe.Add(a, uint32(MA+int32(uint32(bv)>>4)))) = uint8(MB)
	if eY == Mz {
		cD = bv
		goto ak
	}
	MC = 0
	MD = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryFill(m, MD+bv, MC, eY)
	cD = bv
	goto ak
ny:
	ME = Fn2538(m, eY, 0)
	a = m.M
	cD = ME
	goto ak
mk:
	iT = cD
	goto ml
cp:
	MK = Fn2525(m, dy)
	a = m.M
	tv = MK
	goto mp
mn:
	dy = base.F64_convert_i32_s(iU)
	goto mo
mr:
	tw = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(av+7)>>3))+uint32(_consts[86]))))
	eZ = int32(*(*uint16)(unsafe.Add(a, uint32(tw<<1)+uint32(_consts[15]))))
	iV = tw * 12
	bw = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[16])))
	MM = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[17])))
	if uint32(MM) <= uint32(bw) {
		goto nz
	}
	*(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[16]))) = bw + eZ
	MN = 0
	MO = *(*int32)(unsafe.Add(a, _consts[18]))
	MP = 254
	*(*uint8)(unsafe.Add(a, uint32(MO+int32(uint32(bw)>>4)))) = uint8(MP)
	if eZ == MN {
		cE = bw
		goto al
	}
	MQ = 0
	MR = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryFill(m, MR+bw, MQ, eZ)
	cE = bw
	goto al
nz:
	MS = Fn2538(m, eZ, 0)
	a = m.M
	cE = MS
	goto al
ms:
	iW = cE
	goto mt
cr:
	MX = Fn2525(m, dz)
	a = m.M
	tE = MX
	goto mx
mv:
	dz = base.F64_convert_i32_s(iX)
	goto mw
mz:
	tF = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aw+7)>>3))+uint32(_consts[86]))))
	e0 = int32(*(*uint16)(unsafe.Add(a, uint32(tF<<1)+uint32(_consts[15]))))
	iY = tF * 12
	bx = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[16])))
	MZ = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[17])))
	if uint32(MZ) <= uint32(bx) {
		goto nA
	}
	*(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[16]))) = bx + e0
	M0 = 0
	M1 = *(*int32)(unsafe.Add(a, _consts[18]))
	M2 = 254
	*(*uint8)(unsafe.Add(a, uint32(M1+int32(uint32(bx)>>4)))) = uint8(M2)
	if e0 == M0 {
		cF = bx
		goto am
	}
	M3 = 0
	M4 = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryFill(m, M4+bx, M3, e0)
	cF = bx
	goto am
nA:
	M5 = Fn2538(m, e0, 0)
	a = m.M
	cF = M5
	goto am
mA:
	iZ = cF
	goto mB
mC:
	tL = o
	goto mD
ct:
	Nb = Fn2525(m, dA)
	a = m.M
	tP = Nb
	goto mH
mF:
	dA = base.F64_convert_i32_s(i0)
	goto mG
mJ:
	tQ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ax+7)>>3))+uint32(_consts[86]))))
	e2 = int32(*(*uint16)(unsafe.Add(a, uint32(tQ<<1)+uint32(_consts[15]))))
	i1 = tQ * 12
	by = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[16])))
	Nd = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[17])))
	if uint32(Nd) <= uint32(by) {
		goto nB
	}
	*(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[16]))) = by + e2
	Ne = 0
	Nf = *(*int32)(unsafe.Add(a, _consts[18]))
	Ng = 254
	*(*uint8)(unsafe.Add(a, uint32(Nf+int32(uint32(by)>>4)))) = uint8(Ng)
	if e2 == Ne {
		cG = by
		goto an
	}
	Nh = 0
	Ni = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryFill(m, Ni+by, Nh, e2)
	cG = by
	goto an
nB:
	Nj = Fn2538(m, e2, 0)
	a = m.M
	cG = Nj
	goto an
mK:
	i2 = cG
	goto mL
nu:
	t2 = l
	goto nv
mO:
	t7 = -1
	goto mP
cv:
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = je
	NF = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_s(NF)
	fl = 1
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = fl
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = fl
	Ow = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Ow
	Ox = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Ox
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fl
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fl
	Oy = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Oy
	Oz = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Oz
	Fn1159(m, b+832, b+64, b+48, b+32)
	a = m.M
	NG = m.ExcPending
	if NG != 0 {
		goto b
	}
	goto a
	goto a
}
