package p38

import (
	base "github.com/rin2yh/go-react-wasm2go/internal/enginedev/base"
	_ "github.com/rin2yh/go-react-wasm2go/internal/enginedev/p37"
	"unsafe"
)

func Fn228(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var cV, b, cW, cX, cY, cZ, c0, c1, c2, an, ao, ap, g, aq, ar, L int32
	var c3, c4, as, at, au, av, aw, h, ax, N, c5, c6, c7, c8, c9, da int32
	var db, q, dc, dd, ay, az, aA, de, aB, aC, aD, df, aE, dg, aF, v int32
	var dh, di, aG, aH, dj, dk, dl, dm, aI, aJ, aK, dn, aL, c, aM, aN int32
	var do, dp, dq, dr, w, aO, ds, x, dt, du, aP, aQ, dv, y, r, dw int32
	var aR, z, A, aS, dx, dy, dz, aT, dA, dB, dC, dD, dE, aU, aV, dF int32
	var dG, dH, aW, aX, aY, dI, aZ, a0, dJ, a1, a2, dK, dL, dM, dN, dO int32
	var B, a3, dP, dQ, dR, dS, a4, a5, a6, O, P, dT, dU, dV, dW, dX int32
	var a7, a8, a9, Q, C, dY, dZ, d0, s, D, ba, d1, d2, d3, d4, d5 int32
	var d6, d7, bb, bc, bd, R, E, d8, d9, ea, t, F, be, eb, ec, ed int32
	var ee, ef, eg, eh, ei, ej, bf, ek, el, em, en, eo int32
	var e, ep, eq, er, es, et, eu, bg, bh, ev, ew, bi, bj, ex, ey, S int64
	var bk, ez, eA, bl, G, bm, eB, eC, eD, eE, eF, i, eG, eH, eI, eJ int64
	var eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, bn, bo, eW, bp int64
	var eX, eY, eZ, e0, e1, H, e2, e3, e4, e5, e6, e7, e8, e9, T, fa int64
	var fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq int64
	var fr, fs, ft, fu, fv, fw, fx, fy, fz, fA, fB, bq, br, fC, fD, bs int64
	var fE, fF, fG, bt, fH, fI, fJ, fK, fL, bu, U, fM, fN, fO, bv, fP int64
	var fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ, bw, f0, f1, bx, f2, f3 int64
	var f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, by, bz, bA, bB, bC, ge int64
	var gf, gg, gh, bD, bE, gi, gj, gk, gl, bF, bG, gm, gn, gp, gq, gr int64
	var gs, bH, gt, gu, gv, bI, bJ, gw, gx, gy, gz, bK, bL, gA, gB, bM int64
	var bN, gC, gD, gE, gF, gG, gH, bO, gI, gJ, gK, bP, gL, gM, gN, gO int64
	var gP, gQ, gR, gS, V, gT, bQ, gU, gV, gW, gX, bR, gY, bS, gZ, bT int64
	var g0, g1, g2, g3, g4, g5, g6, bU, g7, g8, g9, ha, hb, hc, bV, hd int64
	var he, hf, bW, hg, hh, hi, bX, bY, hj, hk, hl, hm, bZ, hn, ho, b0 int64
	var hp, hq, b1, b2, W, X, b3, b4, hr, hs, ht, hu, hv, hw, b5, b6 int64
	var b7, b8, b9, ca, hx, hy, hz, hA, hB, hC, hD, hE, cb, cc, cd, hF int64
	var hG, hH, hI, hJ, hK, hL, ce, hM, hN, hO, cf, hP, cg, hQ, hR, hS int64
	var hT, hU, hV, hW, hX, hY, hZ, h0, ch, h1, h2, h3, h4, h5, h6, h7 int64
	var h8, h9, ia, ib, ic, id, ie, ig, ih, ci, I, ii, ij, ik, il, im int64
	var in, io, ip, iq, ir, is, it, iu, iv, iw, ix, iy, iz, iA, iB, iC int64
	var iD, iE, cj, ck, iF, iG, iH, iI, cl, cm, iJ, iK int64
	var k, cn, Y, co, d, iL, iM, f, cp, Z, cq, iN, aa, l, cr, ab float64
	var cs, n, ct, ac, cu, iO, iP, cv, cw, o, cx, ad, cy, ae, iQ, cz float64
	var iR, af, cA, ag, cB, cC, cD, cE, ah, J, iS, K, ai, iT, iU, cF float64
	var iV, j, cG, aj, cH, cI, cJ, p, cK, ak, cL, cM, u, cN, al, cO float64
	var cP, cQ, iW, iX, iY, am, cR, iZ, i0, i1, i2, i3, cS, cT, i4, i5 float64
	var i6, i7, i8, i9, ja, cU float64
	_ = dc
	cV = m.G0
	b = cV - 4576
	m.G0 = b
	if 33030144 <= uint32(b+2496) {
		goto t
	}
	cW = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(cW-(b+2496)) < 131073 {
		goto t
	}
	Fn1427(m, b+2496)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
t:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = e
	ep = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = eq
	Fn3806(m, b+2464, b+1904, 148288, 1168568)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	er = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = es
	et = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = eu
	Fn3806(m, b+4560, b+1888, 148312, 1168640)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = bg
	ev = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = ew
	Fn3806(m, b+4560, b+1872, 148360, 1168712)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = bi
	ex = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = ey
	Fn3806(m, b+4560, b+1856, 141608, 1168784)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = S
	bk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = S
	if S == 1 {
		an = b + 2416
		goto I
	}
	ez = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = eA
	Fn1523(m, b+4560, b+1840)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	an = b + 4560
I:
	k = *(*float64)(unsafe.Add(a, uint32(an)))
	if base.F64_lt(base.F64_abs(k), float64(9.223372036854776e+18)) == 0 {
		goto J
	}
	ap = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(k))
K:
	d = base.F64_convert_i32_u(l1)
	g = *(*int32)(unsafe.Add(a, _consts[3]))
	aq = ap & -62914561
	if aq < 1 {
		goto u
	}
	ar = g + l1
	L = aq
L:
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = base.F64_convert_i32_u(L)
	bl = int64(*(*uint8)(unsafe.Add(a, uint32(ar)+1088)))
	iL = *(*float64)(unsafe.Add(a, uint32(ar)+1080))
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = iL
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = G
	bm = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = bm
	eB = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = eC
	Fn2464(m, b+2400, b+1824, b+1808, b+1792)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	eD = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	if eD == 1 {
		as = b + 2400
		goto M
	}
	eE = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = eF
	Fn1523(m, b+4560, b+1776)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	as = b + 4560
M:
	iM = *(*float64)(unsafe.Add(a, uint32(as)))
	f = base.F64_sub(float64(31), iM)
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto N
	}
	au = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
O:
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = f
	av = *(*int32)(unsafe.Add(a, uint32(b)+2440))
	if av != 72 {
		goto P
	}
	if base.F64_gt(f, float64(-1)) == 0 {
		goto v
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto v
	}
	h = base.I32_trunc_sat_f64_u(f)
Q:
	if 2147483646 < uint32(h) {
		goto w
	}
	if base.F64_ne(f, base.F64_convert_i32_u(h)) != 0 {
		goto w
	}
	iN = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	ax = base.I32_trunc_sat_f64_u(iN)
	N = g + ax
	c5 = *(*int32)(unsafe.Add(a, uint32(N)))
	if uint32(c5) <= uint32(h) {
		goto j
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if uint32(c6) <= uint32(h) {
		goto j
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	i = *(*int64)(unsafe.Add(a, uint32(g+c7+h<<3)))
	if i == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(i) {
		goto R
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = i
k:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = bo
	eW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = eW
	if base.I32_wrap_i64(bo) != 0 {
		goto S
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = base.F64_convert_i32_u(ax)
	bp = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = bp
	eX = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = eX
	Fn2157(m, b+4560, b+1664, h)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	eY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = eZ
S:
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = e1
l:
	q = int32(1) << (uint(au) % 32)
	aa = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	H = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	dc = base.B2i32(H != 1)
	if H != 1 {
		goto x
	}
	if base.F64_ne(aa, float64(-1)) != 0 {
		goto x
	}
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	if e2 == 1 {
		ay = b + 2480
		goto T
	}
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = e4
	Fn1523(m, b+4560, b+1648)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	ay = b + 4560
T:
	l = *(*float64)(unsafe.Add(a, uint32(ay)))
	if base.F64_lt(base.F64_abs(l), float64(9.223372036854776e+18)) == 0 {
		goto U
	}
	aA = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l))
V:
	if aA&q == 0 {
		goto W
	}
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	if e5 == 1 {
		aB = b + 2448
		goto X
	}
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = e7
	Fn1523(m, b+4560, b+1632)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	aB = b + 4560
X:
	n = *(*float64)(unsafe.Add(a, uint32(aB)))
	if base.F64_lt(base.F64_abs(n), float64(9.223372036854776e+18)) == 0 {
		goto Y
	}
	aD = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(n))
Z:
	if aD&q == 0 {
		goto d
	}
W:
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = base.F64_convert_i32_s(q)
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = e9
	T = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = T
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = T
	fa = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = fc
	Fn1095(m, b+4560, b+1616, b+1600)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	fd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = fe
	aE = *(*int32)(unsafe.Add(a, uint32(b)+2472))
	if aE == 72 {
		goto aa
	}
	if aE != 0 {
		goto ab
	}
	Fn3694(m, 42, 85048)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
J:
	if 9218868437227405311 < base.I64_reinterpret_f64(k)&9223372036854775807 {
		ao = 0
		goto ac
	}
	cn = float64(4.294967296e+09)
	Y = base.F64_copysign(base.F64_sub(k, base.F64_mul(base.F64_trunc(base.F64_mul(k, float64(2.3283064365386963e-10))), cn)), k)
	if base.F64_lt(Y, float64(0)) != 0 {
		goto ad
	}
	co = Y
ae:
	ao = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(co))
ac:
	ap = ao
	goto K
ad:
	co = base.F64_add(Y, cn)
	goto ae
y:
	fV = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = fY
	Fn3806(m, b+4560, b+1328, 148464, 1169504)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = fZ
	bw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = 2
	iR = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	af = base.F64_convert_i32_u(base.B2i32(base.I32_wrap_i64(bw) != 7) | base.B2i32(base.I32_trunc_sat_f64_u(iR) != 0))
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = af
	cA = float64(0)
	if base.F64_gt(af, cA)|base.F64_lt(af, cA) != 0 {
		goto af
	}
	f0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = f1
	Fn3806(m, b+2352, b+1312, 148488, 1169576)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = 37
	ag = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[4])))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[5]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = base.I64_extend_i32_u(w)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ag
	cB = *(*float64)(unsafe.Add(a, uint32(b)+2352))
	bx = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	if bx != 1 {
		goto ag
	}
	x = base.B2i32(w != 1) | base.F64_ne(cB, ag)
m:
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = base.F64_convert_i32_u(x)
af:
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = gb
	Fn1094(m, b+2480, l1, b+1264, b+1248, b+1232)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	gc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = gd
	Fn3806(m, b+4560, b+1216, 148512, 1169648)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = by
	cC = *(*float64)(unsafe.Add(a, uint32(b)+2480))
	bA = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	if bA != 1 {
		goto ah
	}
	if base.F64_eq(cC, float64(0)) != 0 {
		goto c
	}
ah:
	cD = *(*float64)(unsafe.Add(a, uint32(l2)))
	bB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	cE = *(*float64)(unsafe.Add(a, uint32(l3)))
	bC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bC != 1 {
		goto ai
	}
	if bB != 1 {
		goto b
	}
	if base.F64_eq(cD, cE) != 0 {
		goto n
	}
b:
	gr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = gs
	Fn3806(m, b+4560, b+1104, 148464, 1169720)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = bH
	gt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = gt
	if base.I32_wrap_i64(bH) != 7 {
		goto c
	}
	iT = *(*float64)(unsafe.Add(a, uint32(b)+2464))
	if base.I32_trunc_sat_f64_u(iT) == 0 {
		goto aj
	}
c:
	dz = *(*int32)(unsafe.Add(a, uint32(b)+2456))
	if dz == 7 {
		goto ak
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = 4607182418800017408
al:
	gu = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = gv
	Fn229(m, b+2464, l1, b+1088)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
am:
	dB = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if dB == 0 {
		goto an
	}
	bI = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = bI
	bJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = bJ
	gw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	gx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = gx
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = gw
	Fn1559(m, b+4560, b+1072, 148512, b+1056, 1169792, 1)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	gy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = gz
	bK = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = bK
	bL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = bL
	gA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	gB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = gB
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = gA
	Fn1559(m, b+4560, b+1040, 148528, b+1024, 1169864, 1)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = bN
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bM
	*(*int64)(unsafe.Add(a, uint32(l0))) = bN
o:
	m.G0 = b + 4576
	return
e:
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = 0
	goto y
ao:
	Fn3694(m, 42, 85048)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	bu = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = bu
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = d
	c = g + l1
	U = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[6]))))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = U
	ae = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[1])))
	*(*float64)(unsafe.Add(a, uint32(l3))) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = bu
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = d
	fM = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[7]))))
	iQ = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[8])))
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = iQ
	fN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = fO
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = fM
	cz = *(*float64)(unsafe.Add(a, uint32(l2)))
	bv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bv != 1 {
		goto ap
	}
	if U != 1 {
		goto e
	}
	if base.F64_ne(cz, ae) != 0 {
		goto e
	}
z:
	fT = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = fU
	goto y
N:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		at = 0
		goto aq
	}
	cp = float64(4.294967296e+09)
	Z = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), cp)), f)
	if base.F64_lt(Z, float64(0)) != 0 {
		goto ar
	}
	cq = Z
as:
	at = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cq))
aq:
	au = at
	goto O
ar:
	cq = base.F64_add(Z, cp)
	goto as
j:
	bn = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = bn
	goto k
P:
	if av&-129 != 67 {
		goto at
	}
	eK = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = eN
	Fn1679(m, b+4560, b+1728, b+1712)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	eO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = eP
	goto l
v:
	if base.F64_gt(f, float64(0)) != 0 {
		goto au
	}
	aw = 0
av:
	h = aw
	goto Q
au:
	aw = -1
	goto av
w:
	eG = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = eJ
	Fn2471(m, b+2416, b+1696, b+1680)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	goto l
R:
	if i&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto k
at:
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = eT
	Fn2471(m, b+4560, b+1760, b+1744)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	eU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = eV
	goto l
d:
	aL = L & int32(int64(q)^int64(int32(-1)))
	if aL != 0 {
		L = aL
		goto L
	}
	goto u
x:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = H
	if H != 1 {
		goto A
	}
	fx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if fx != 1 {
		goto A
	}
	iP = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = 2
	aG = base.F64_le(aa, iP)
	if aG != 0 {
		goto aw
	}
	cv = float64(0)
ax:
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = cv
	if aG != 0 {
		goto B
	}
	goto d
U:
	if 9218868437227405311 < base.I64_reinterpret_f64(l)&9223372036854775807 {
		az = 0
		goto ay
	}
	cr = float64(4.294967296e+09)
	ab = base.F64_copysign(base.F64_sub(l, base.F64_mul(base.F64_trunc(base.F64_mul(l, float64(2.3283064365386963e-10))), cr)), l)
	if base.F64_lt(ab, float64(0)) != 0 {
		goto az
	}
	cs = ab
aA:
	az = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cs))
ay:
	aA = az
	goto V
az:
	cs = base.F64_add(ab, cr)
	goto aA
Y:
	if 9218868437227405311 < base.I64_reinterpret_f64(n)&9223372036854775807 {
		aC = 0
		goto aB
	}
	ct = float64(4.294967296e+09)
	ac = base.F64_copysign(base.F64_sub(n, base.F64_mul(base.F64_trunc(base.F64_mul(n, float64(2.3283064365386963e-10))), ct)), n)
	if base.F64_lt(ac, float64(0)) != 0 {
		goto aC
	}
	cu = ac
aD:
	aC = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cu))
aB:
	aD = aC
	goto Z
aC:
	cu = base.F64_add(ac, ct)
	goto aD
ab:
	fr = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = fw
	Fn1764(m, b+2384, b+1520, b+1504, b+1488)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	goto d
aa:
	iO = *(*float64)(unsafe.Add(a, uint32(b)+2464))
	if base.F64_gt(f, float64(-1)) == 0 {
		goto C
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto C
	}
	v = base.I32_trunc_sat_f64_u(f)
aE:
	if 2147483646 < uint32(v) {
		goto D
	}
	if base.F64_ne(f, base.F64_convert_i32_u(v)) != 0 {
		goto D
	}
	ff = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = fg
	Fn3771(m, base.I32_trunc_sat_f64_u(iO), v, b+1536)
	a = m.M
	fh = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = fi
aF:
	fp = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = fq
	goto d
C:
	if base.F64_gt(f, float64(0)) != 0 {
		goto aG
	}
	aF = 0
aH:
	v = aF
	goto aE
aG:
	aF = -1
	goto aH
D:
	fj = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = fo
	Fn1764(m, b+2368, b+1584, b+1568, b+1552)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	goto aF
B:
	dk = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if dk == 0 {
		goto ao
	}
	bq = 4684340647279198208
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = bq
	br = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = br
	fC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = fD
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = br
	Fn1777(m, b+4560, b+1440, b+1424, 917785176)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = bs
	fE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = fE
	if bs == 1 {
		aI = b + 2368
		goto aI
	}
	fF = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = fG
	Fn1523(m, b+4544, b+1408)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	aI = b + 4544
aI:
	o = *(*float64)(unsafe.Add(a, uint32(aI)))
	if base.F64_lt(base.F64_abs(o), float64(9.223372036854776e+18)) == 0 {
		goto aJ
	}
	aK = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(o))
aK:
	bt = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = bt
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = base.F64_convert_i32_s(int32(int64(aK) | int64(q)))
	fH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = fJ
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = bt
	Fn1559(m, b+4560, b+1392, 148448, b+1376, 1169000, 1)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	fK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = fL
	goto d
A:
	fy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = fB
	aH = Fn3800(m, b+1472, b+1456)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = 2
	if aH < 1 {
		goto aL
	}
	cw = float64(0)
aM:
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = cw
	if 0 < aH {
		goto d
	}
	goto B
aw:
	cv = float64(1)
	goto ax
aL:
	cw = float64(1)
	goto aM
aJ:
	if 9218868437227405311 < base.I64_reinterpret_f64(o)&9223372036854775807 {
		aJ = 0
		goto aN
	}
	cx = float64(4.294967296e+09)
	ad = base.F64_copysign(base.F64_sub(o, base.F64_mul(base.F64_trunc(base.F64_mul(o, float64(2.3283064365386963e-10))), cx)), o)
	if base.F64_lt(ad, float64(0)) != 0 {
		goto aO
	}
	cy = ad
aP:
	aJ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cy))
aN:
	aK = aJ
	goto aK
aO:
	cy = base.F64_add(ad, cx)
	goto aP
ap:
	aM = base.I32_wrap_i64(U)
	aN = base.I32_wrap_i64(bv)
	if aN&-129 != 67 {
		goto aQ
	}
	if aM&127 == 67 {
		goto aR
	}
aQ:
	if aN != aM {
		goto e
	}
	if base.I32_trunc_sat_f64_u(cz) == base.I32_trunc_sat_f64_u(ae) {
		goto z
	}
	goto e
aR:
	fP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = fS
	do = Fn3787(m, b+1360, b+1344)
	a = m.M
	if do == 0 {
		goto e
	}
	goto z
ag:
	aO = base.I32_wrap_i64(bx)
	if aO&-129 != 67 {
		goto aS
	}
	if w&127 == 67 {
		f2 = *(*int64)(unsafe.Add(a, uint32(b)+2360))
		*(*int64)(unsafe.Add(a, uint32(b)+1304)) = f2
		f3 = *(*int64)(unsafe.Add(a, uint32(b)+2352))
		*(*int64)(unsafe.Add(a, uint32(b)+1296)) = f3
		f4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
		*(*int64)(unsafe.Add(a, uint32(b)+1280)) = f4
		f5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
		*(*int64)(unsafe.Add(a, uint32(b)+1288)) = f5
		ds = Fn3787(m, b+1296, b+1280)
		a = m.M
		x = base.B2i32(ds == 0)
		goto m
	}
aS:
	if aO != w {
		x = 1
		goto m
	}
	x = base.B2i32(base.I32_trunc_sat_f64_u(cB) != base.I32_trunc_sat_f64_u(ag))
	goto m
aT:
	Fn3694(m, 42, 85048)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ej = *(*int32)(unsafe.Add(a, uint32(b)+2456))
	if ej == 7 {
		goto aU
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = 4607182418800017408
aV:
	iD = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = iE
	Fn229(m, b+4560, l1, b+944)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
aW:
	el = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if el == 0 {
		goto aT
	}
	cj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = cj
	ck = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = ck
	iF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	iG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = iG
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = iF
	Fn1559(m, b+4560, b+928, 148528, b+912, 1355264, 1)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	iH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = iI
	cl = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = cl
	cm = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = cm
	iJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	iK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = iK
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = iJ
	Fn1559(m, b+4560, b+896, 148512, b+880, 1355336, 1)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4611686018427387904
	goto o
q:
	hm = int64(*(*uint8)(unsafe.Add(a, uint32(c+O))))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = hm
	i2 = *(*float64)(unsafe.Add(a, uint32(c+P)))
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = i2
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = d
	bZ = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[9]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = bZ
	i3 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[10])))
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = i3
	if bZ != 6 {
		goto aX
	}
	hn = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ho
	Fn1927(m, b+2048, b+496)
	a = m.M
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	if 1 < uint64(b0+-1) {
		goto aY
	}
	cS = *(*float64)(unsafe.Add(a, uint32(b)+2048))
	cT = float64(0)
	if base.F64_gt(cS, cT)|base.F64_lt(cS, cT) == 1 {
		goto E
	}
F:
	a7 = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	a8 = 72
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(a7<<1)+uint32(_consts[12]))))
	Q = a7 * 12
	C = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[13])))
	dY = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[14])))
	if uint32(dY) <= uint32(C) {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[13]))) = C + a9
	dZ = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*uint8)(unsafe.Add(a, uint32(dZ+int32(uint32(C)>>4)))) = uint8(a8)
	s = C
a0:
	D = g + s
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = s + 16
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(D))) = ba
	hD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = hE
	Fn3768(m, s, ba, b+384)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D))) = 1
	cb = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = cb
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = base.F64_convert_i32_u(s)
	cc = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = cc
	cd = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cd
	hF = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = hG
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cb
	hH = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = hH
	Fn1776(m, b+4560, b+368, b+352, b+336)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	hI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = hJ
a1:
	hK = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = hL
a2:
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = d
	ce = int64(*(*uint8)(unsafe.Add(a, uint32(c)+912)))
	i4 = *(*float64)(unsafe.Add(a, uint32(c)+904))
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = i4
	hM = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = hN
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ce
	hO = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = hO
	Fn3806(m, b+4560, b+320, 85768, 1354904)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = cf
	hP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = hP
	if base.I32_wrap_i64(cf) != 7 {
		goto a3
	}
	i5 = *(*float64)(unsafe.Add(a, uint32(b)+2400))
	if base.I32_trunc_sat_f64_u(i5) == 0 {
		goto a4
	}
a3:
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = d
	cg = int64(*(*uint8)(unsafe.Add(a, uint32(c)+912)))
	i6 = *(*float64)(unsafe.Add(a, uint32(c)+904))
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = i6
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cg
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = hQ
	Fn3806(m, b+2336, b+304, 85768, 1354976)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+2344))
	if d4 != 72 {
		goto a5
	}
	i7 = *(*float64)(unsafe.Add(a, uint32(b)+2336))
	d5 = *(*int32)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f64_u(i7))+12))
	if d5 == 0 {
		goto a6
	}
	hR = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = hS
	Fn3806(m, b+2272, b+224, 88560, 1355048)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	hT = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = hY
	Fn2464(m, b+2288, b+208, b+192, b+176)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
a7:
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = h5
a8:
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = d
	ih = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[16]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = ih
	i8 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[17])))
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = i8
a9:
	ip = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = iq
	ef = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ef == 0 {
		goto ba
	}
	ir = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = is
	it = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = iu
	Fn1559(m, b+4560, b+48, 148528, b+32, 1355120, 1)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	iv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b))) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = iA
	Fn1559(m, b+4560, b+16, 148512, b, 1355192, 1)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	iB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = iC
	goto o
bb:
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = d
	O = 9664
	P = 9656
	goto q
h:
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = d
	O = 10016
	P = 10008
	goto q
f:
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = 37
	iZ = *(*float64)(unsafe.Add(a, uint32(c)+1144))
	*(*float64)(unsafe.Add(a, uint32(b)+2096)) = iZ
	bV = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1152)))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = bV
	hd = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = he
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bV
	hf = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = hf
	dR = Fn3804(m, b+672, b+656)
	a = m.M
	if dR != 0 {
		goto h
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = 37
	i0 = *(*float64)(unsafe.Add(a, uint32(c)+1160))
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = i0
	bW = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1168)))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = bW
	hg = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = hh
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bW
	hi = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = hi
	dS = Fn3804(m, b+640, b+624)
	a = m.M
	if dS != 0 {
		goto bb
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = d
	bX = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = bX
	i1 = *(*float64)(unsafe.Add(a, uint32(c)+1176))
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = i1
	bY = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1184)))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = bY
	hj = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = hk
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bY
	hl = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = hl
	a4 = Fn3804(m, b+608, b+592)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = bX
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = d
	if a4 != 0 {
		goto bc
	}
	a5 = 9664
bd:
	if a4 != 0 {
		goto be
	}
	a6 = 9656
bf:
	O = a5
	P = a6
	goto q
G:
	hb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hc
	goto o
an:
	Fn3694(m, 42, 85048)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	if bA == 1 {
		j = cC
		goto bg
	}
	gC = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = gD
	Fn1523(m, b+4560, b+1008)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	iV = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	j = iV
bg:
	if base.F64_lt(base.F64_abs(j), float64(9.223372036854776e+18)) == 0 {
		goto bh
	}
	aV = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(j))
bi:
	if aV&3 == 0 {
		goto r
	}
	gE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = gH
	Fn224(m, b+4560, b+992, b+976)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	if 1 < uint64(bO+-1) {
		goto bj
	}
	cI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	cJ = float64(0)
	if base.F64_gt(cI, cJ)|base.F64_lt(cI, cJ) == 1 {
		goto r
	}
	goto p
n:
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = d
	bD = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = bD
	ah = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[18])))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[19]))))
	J = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[20])))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[21]))))
	bE = base.I64_extend_i32_u(r)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = bE
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = base.I64_extend_i32_u(y) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ah
	if r != 1 {
		goto bk
	}
	if y&255 != 1 {
		goto i
	}
	if base.F64_ne(J, ah) != 0 {
		goto i
	}
	goto c
ai:
	aP = base.I32_wrap_i64(bB)
	aQ = base.I32_wrap_i64(bC)
	if aQ&-129 != 67 {
		goto bl
	}
	if aP&-129 == 67 {
		goto bm
	}
bl:
	if aQ != aP {
		goto b
	}
	if base.I32_trunc_sat_f64_u(cD) == base.I32_trunc_sat_f64_u(cE) {
		goto n
	}
	goto b
bm:
	ge = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = gh
	dv = Fn3787(m, b+1200, b+1184)
	a = m.M
	if dv == 0 {
		goto b
	}
	goto n
H:
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = d
	bG = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = bG
	ai = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[24])))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[25]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = bF
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = base.I64_extend_i32_u(A) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ai
	if z&255 != 1 {
		goto bn
	}
	if A&255 != 1 {
		goto b
	}
	if base.F64_ne(K, ai) != 0 {
		goto b
	}
	goto c
i:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[21]))))
	iS = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[20])))
	bF = base.I64_extend_i32_u(aR) & 255
	z = aR
	K = iS
	goto H
bk:
	if r&127 != 67 {
		goto bo
	}
	if y&127 == 67 {
		goto bp
	}
bo:
	if r != y&255 {
		bF = bE
		z = r
		K = J
		goto H
	}
	if base.I32_trunc_sat_f64_u(J) != base.I32_trunc_sat_f64_u(ah) {
		goto i
	}
	goto c
bp:
	gi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = gl
	dw = Fn3787(m, b+1168, b+1152)
	a = m.M
	if dw != 0 {
		goto c
	}
	goto i
bn:
	if z&127 != 67 {
		goto bq
	}
	if A&127 == 67 {
		goto br
	}
bq:
	aS = 255
	if z&aS != A&aS {
		goto b
	}
	if base.I32_trunc_sat_f64_u(K) != base.I32_trunc_sat_f64_u(ai) {
		goto b
	}
	goto c
br:
	gm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = gq
	dx = Fn3787(m, b+1136, b+1120)
	a = m.M
	if dx != 0 {
		goto c
	}
	goto b
ak:
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = 2
	iU = *(*float64)(unsafe.Add(a, uint32(b)+2448))
	aT = base.I32_trunc_sat_f64_u(iU)
	if aT != 0 {
		goto bs
	}
	cF = float64(0)
bt:
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = cF
	if aT == 0 {
		goto am
	}
	goto al
bs:
	cF = float64(1)
	goto bt
bh:
	if 9218868437227405311 < base.I64_reinterpret_f64(j)&9223372036854775807 {
		aU = 0
		goto bu
	}
	cG = float64(4.294967296e+09)
	aj = base.F64_copysign(base.F64_sub(j, base.F64_mul(base.F64_trunc(base.F64_mul(j, float64(2.3283064365386963e-10))), cG)), j)
	if base.F64_lt(aj, float64(0)) != 0 {
		goto bv
	}
	cH = aj
bw:
	aU = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cH))
bu:
	aV = aU
	goto bi
bv:
	cH = base.F64_add(aj, cG)
	goto bw
r:
	gK = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = gK
	bP = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = bP
	if bP == 1 {
		aW = b + 2464
		goto bx
	}
	gL = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = gM
	Fn1523(m, b+4560, b+864)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	aW = b + 4560
bx:
	p = *(*float64)(unsafe.Add(a, uint32(aW)))
	if base.F64_lt(base.F64_abs(p), float64(9.223372036854776e+18)) == 0 {
		goto by
	}
	aY = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(p))
bz:
	gN = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = gO
	Fn1523(m, b+4544, b+848)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	cM = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	u = base.F64_neg(cM)
	if base.F64_lt(base.F64_abs(cM), float64(9.223372036854776e+18)) == 0 {
		goto bA
	}
	a0 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(u))
bB:
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l3))) = base.F64_convert_i32_s(a0 & aY)
	gP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = gS
	Fn3806(m, b+4560, b+832, 148528, 1170152)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = V
	gT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = gT
	cP = *(*float64)(unsafe.Add(a, uint32(l3)))
	cQ = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	bQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if bQ != 1 {
		goto bC
	}
	if V != 1 {
		goto g
	}
	if base.F64_eq(cP, cQ) != 0 {
		goto s
	}
g:
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = g4
	Fn229(m, b+4560, l1, b+736)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = g6
	Fn1279(m, b+2320, l1, b+720)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = 37
	am = *(*float64)(unsafe.Add(a, uint32(c)+1128))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1136)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = base.I64_extend_i32_u(B)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = am
	cR = *(*float64)(unsafe.Add(a, uint32(b)+2320))
	bU = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	if bU != 1 {
		goto bD
	}
	if B != 1 {
		goto f
	}
	if base.F64_ne(cR, am) != 0 {
		goto f
	}
	goto h
bj:
	if bO == 0 {
		goto p
	}
	gI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = gJ
	dG = Fn3680(m, b+960)
	a = m.M
	if dG == 0 {
		goto p
	}
	goto r
by:
	if 9218868437227405311 < base.I64_reinterpret_f64(p)&9223372036854775807 {
		aX = 0
		goto bE
	}
	cK = float64(4.294967296e+09)
	ak = base.F64_copysign(base.F64_sub(p, base.F64_mul(base.F64_trunc(base.F64_mul(p, float64(2.3283064365386963e-10))), cK)), p)
	if base.F64_lt(ak, float64(0)) != 0 {
		goto bF
	}
	cL = ak
bG:
	aX = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cL))
bE:
	aY = aX
	goto bz
bF:
	cL = base.F64_add(ak, cK)
	goto bG
bA:
	if 9218868437227405311 < base.I64_reinterpret_f64(u)&9223372036854775807 {
		aZ = 0
		goto bH
	}
	cN = float64(4.294967296e+09)
	al = base.F64_copysign(base.F64_sub(u, base.F64_mul(base.F64_trunc(base.F64_mul(u, float64(2.3283064365386963e-10))), cN)), u)
	if base.F64_lt(al, float64(0)) != 0 {
		goto bI
	}
	cO = al
bJ:
	aZ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cO))
bH:
	a0 = aZ
	goto bB
bI:
	cO = base.F64_add(al, cN)
	goto bJ
s:
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = d
	bR = int64(*(*uint8)(unsafe.Add(a, uint32(c)+912)))
	iW = *(*float64)(unsafe.Add(a, uint32(c)+904))
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = iW
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bR
	gY = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = gY
	Fn3806(m, b+4560, b+784, 85768, 1170224)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = bS
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = gZ
	if base.I32_wrap_i64(bS) != 7 {
		goto bK
	}
	iX = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	if base.I32_trunc_sat_f64_u(iX) == 0 {
		goto G
	}
bK:
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = 37
	iY = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[17])))
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = iY
	bT = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[16]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = bT
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = g1
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bT
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = g2
	dM = Fn3804(m, b+768, b+752)
	a = m.M
	if dM != 0 {
		goto G
	}
	goto g
bC:
	a1 = base.I32_wrap_i64(V)
	a2 = base.I32_wrap_i64(bQ)
	if a2&-129 != 67 {
		goto bL
	}
	if a1&-129 == 67 {
		goto bM
	}
bL:
	if a2 != a1 {
		goto g
	}
	if base.I32_trunc_sat_f64_u(cP) == base.I32_trunc_sat_f64_u(cQ) {
		goto s
	}
	goto g
bM:
	gU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = gX
	dK = Fn3787(m, b+816, b+800)
	a = m.M
	if dK == 0 {
		goto g
	}
	goto s
bD:
	a3 = base.I32_wrap_i64(bU)
	if a3&-129 != 67 {
		goto bN
	}
	if B&127 == 67 {
		goto bO
	}
bN:
	if a3 != B {
		goto f
	}
	if base.I32_trunc_sat_f64_u(cR) == base.I32_trunc_sat_f64_u(am) {
		goto h
	}
	goto f
bO:
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ha
	dP = Fn3787(m, b+704, b+688)
	a = m.M
	if dP == 0 {
		goto f
	}
	goto h
bc:
	a5 = 10032
	goto bd
be:
	a6 = 10024
	goto bf
aX:
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = b5
	Fn3806(m, b+2304, b+576, 86128, 1687544)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = b8
	b9 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = b9
	ca = 0
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = b7
	hx = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = hA
	Fn2469(m, b+4560, b+560, b+544, b+528, b+512)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	hB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = hC
	goto a2
E:
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = b1
	Fn3806(m, b+4560, b+464, 86128, 1354832)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = W
	b3 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = b3
	b4 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = W
	hr = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = hs
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = b3
	ht = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = hu
	Fn2469(m, b+4560, b+448, b+432, b+416, b+400)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	hv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = hw
	goto a1
aY:
	if b0 == 0 {
		goto F
	}
	hp = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = hq
	dT = Fn3680(m, b+480)
	a = m.M
	if dT == 0 {
		goto F
	}
	goto E
aZ:
	d0 = Fn3696(m, a9, a8)
	a = m.M
	s = d0
	goto a0
a4:
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = d
	ci = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[26]))))
	i9 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[27])))
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = i9
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = ci
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = I
	ii = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = il
	im = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = im
	Fn2469(m, b+4560, b+112, b+96, b+80, b+64)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	in = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = in
	io = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = io
	goto a9
a5:
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = h7
	Fn3806(m, b+2256, b+288, 88560, 1687616)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = id
	Fn2464(m, b+4560, b+272, b+256, b+240)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	ie = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = ig
	goto a8
a6:
	bb = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	bc = 72
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(bb<<1)+uint32(_consts[12]))))
	R = bb * 12
	E = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[13])))
	d8 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[14])))
	if uint32(d8) <= uint32(E) {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[13]))) = E + bd
	d9 = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*uint8)(unsafe.Add(a, uint32(d9+int32(uint32(E)>>4)))) = uint8(bc)
	t = E
bQ:
	F = g + t
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = t + 16
	be = 0
	*(*int32)(unsafe.Add(a, uint32(F))) = be
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = h0
	Fn3768(m, t, be, b+160)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = base.F64_convert_i32_u(t)
	ch = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ch
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = h3
	Fn1774(m, b+2288, b+144, b+128)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	goto a7
bP:
	ea = Fn3696(m, bd, bc)
	a = m.M
	t = ea
	goto bQ
ba:
	Fn3694(m, 42, 85048)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = 2
	ja = *(*float64)(unsafe.Add(a, uint32(b)+2448))
	bf = base.I32_trunc_sat_f64_u(ja)
	if bf != 0 {
		goto bR
	}
	cU = float64(0)
bS:
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = cU
	if bf == 0 {
		goto aW
	}
	goto aV
bR:
	cU = float64(1)
	goto bS
}
func Fn352(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aa, b, ab, ac, g, d, ad, ae, j, af, ag, ah, ai, aj, ak, al int32
	var am, an, ao, k, ap, aq, ar, as, l, f, o, at, au, av, aw, ax int32
	var ay, az, aA, aB, aC, aD, aE, aF, aG, aH, p, e, aI, aJ, q, aK int32
	var aL, aM, aN int32
	var c, r, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, s, aZ, a0 int64
	var a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, n, bd, be, bf int64
	var t, u, bg, bh, bi, v, w, bj, bk, x, bl, bm, y, z, bn, bo int64
	var bp, bq, br, bs, bt, bu, h, A, bv, bw, bx, by, B, bz, bA, bB int64
	var bC, i, bD, bE, bF, bG, bH, C, bI, bJ, bK, D, bL, bM, bN, bO int64
	var bP, bQ, bR, bS, E, F, bT, bU, bV, bW, bX, bY, G, H, I, bZ int64
	var b0, b1, J, K, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd int64
	var ce, cf, cg, L, ch, ci, cj, N, O, ck, cl, cm, cn, co, cp, P int64
	var cq, cr, Q, R, S, T, U, V, cs, W, X, ct, cu, cv, cw, Y float64
	var Z, cx, cy, cz float64
	aa = m.G0
	b = aa - 5328
	m.G0 = b
	if 33030144 <= uint32(b+1184) {
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ab-(b+1184)) < 131073 {
		goto g
	}
	Fn1427(m, b+1184)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
g:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = c
	g = *(*int32)(unsafe.Add(a, _consts[3]))
	d = g + l1
	r = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[28]))))
	cq = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[29])))
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = r
	aO = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aO
	Fn3806(m, b+1136, b+832, 96416, 1448072)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aW
	Fn2469(m, b+3280, b+816, b+800, b+784, b+768)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = base.F64_convert_i32_u(l1)
	cr = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[30])))
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = cr
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[31]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = base.I64_extend_i32_u(j) & 255
	if 1 < uint32((j+-1)&255) {
		goto n
	}
	Q = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	R = float64(0)
	if base.F64_gt(Q, R)|base.F64_lt(Q, R) == 1 {
		goto h
	}
b:
	aN = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aN == 0 {
		goto o
	}
	co = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cp
p:
	m.G0 = b + 5328
	return
a:
	return
h:
	s = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(s+-1) {
		goto q
	}
	S = *(*float64)(unsafe.Add(a, uint32(l4)))
	T = float64(0)
	if base.F64_gt(S, T)|base.F64_lt(S, T) == 1 {
		goto i
	}
	goto b
n:
	if j&255 == 0 {
		goto b
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aY
	af = Fn3680(m, b+752)
	a = m.M
	if af == 0 {
		goto b
	}
	goto h
i:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = a2
	Fn328(m, b+1168, l1, b+720)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = a4
	Fn3806(m, b+1152, b+704, 198784, 1448144)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = a8
	Fn343(m, b+1088, l1, b+688)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bc
	Fn2481(m, b+1072, b+672, b+656)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = n
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = bd
	if 1 < uint64(n+-1) {
		goto r
	}
	U = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	V = float64(0)
	if base.F64_gt(U, V)|base.F64_lt(U, V) != 1 {
		goto c
	}
	goto b
q:
	if s == 0 {
		goto b
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = a0
	ag = Fn3680(m, b+736)
	a = m.M
	if ag == 0 {
		goto b
	}
	goto i
c:
	t = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = t
	Fn3806(m, b+3280, b+624, 170760, 1448216)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bh
	cs = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	if 33030144 <= uint32(b+3280) {
		goto j
	}
	an = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(an-(b+3280)) < 131073 {
		goto j
	}
	Fn1427(m, b+3280)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
j:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = v
	k = base.I32_wrap_i64(bi)
	if k < 6 {
		goto d
	}
	if base.B2i32(k == 7)&base.B2i32(base.I32_trunc_sat_f64_u(cs) == 0) != 0 {
		goto d
	}
	if k|128 == 195 {
		goto d
	}
	w = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = w
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bk
	x = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = w
	Fn1765(m, b+3264, b+608, b+592)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
s:
	y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = y
	z = 4685124599069802496
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = y
	bn = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bo
	Fn1710(m, b+1056, b+576, b+560)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bu
	Fn2464(m, b+3280, b+544, b+528, b+512)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = h
	A = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = h
	if 1 < uint64(h+-1) {
		goto t
	}
	W = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	X = float64(0)
	if base.F64_gt(W, X)|base.F64_lt(W, X) != 1 {
		goto e
	}
k:
	cy = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	p = 4
	Fn1511(m, b+1024, p)
	a = m.M
	cz = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	e = g + base.I32_trunc_sat_f64_u(cz)
	aI = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(aI)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(cg)
	aJ = 1793
	*(*uint16)(unsafe.Add(a, uint32(e)+18)) = uint16(aJ)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = cy
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4681542939942322176
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = 0
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(p)
	q = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[32])))
	if q != 0 {
		goto u
	}
	aK = Fn3774(m, 198872)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(aK)
	L = 72
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = L
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cj
	Fn2020(m, b+3280, b+64, 1077128, b+48)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
v:
	N = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = O
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cn
	*(*int64)(unsafe.Add(a, uint32(b))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = N
	Fn2484(m, b+3280, b+32, b+16, b)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto b
r:
	if n == 0 {
		goto c
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bf
	al = Fn3680(m, b+640)
	a = m.M
	if al != 0 {
		goto b
	}
	goto c
d:
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = bm
	goto s
e:
	bx = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bx
	ct = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = ct
	cu = *(*float64)(unsafe.Add(a, uint32(l4)))
	by = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	l = 2
	Fn1511(m, b+1008, l)
	a = m.M
	cv = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	f = g + base.I32_trunc_sat_f64_u(cv)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(by)
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(l)
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = 4607182418800017408
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = cu
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(l)
	o = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[33])))
	if o != 0 {
		goto w
	}
	at = Fn3774(m, 198840)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_u(at)
	B = 72
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = B
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bB
	Fn2020(m, b+3280, b+480, 1077056, b+464)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
x:
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bC
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = i
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = i
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bH
	Fn2469(m, l4, b+448, b+432, b+416, b+400)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	cw = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[34])))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = cw
	C = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[35]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = C
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bK
	Fn2481(m, l5, b+384, b+368)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(D+-1) {
		goto y
	}
	Y = *(*float64)(unsafe.Add(a, uint32(l5)))
	Z = float64(0)
	if base.F64_gt(Y, Z)|base.F64_lt(Y, Z) == 1 {
		goto l
	}
f:
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bS
	Fn3806(m, b+960, b+304, 91008, 1448288)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	E = 4681542939942322176
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = E
	F = 195
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = F
	bT = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bW
	Fn2464(m, b+3280, b+288, b+272, b+256)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = bY
	if 33030144 <= uint32(b+3280) {
		goto m
	}
	aB = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aB-(b+3280)) < 131073 {
		goto m
	}
	Fn1427(m, b+3280)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
m:
	cx = *(*float64)(unsafe.Add(a, uint32(d)+1304))
	*(*float64)(unsafe.Add(a, uint32(b)+3264)) = cx
	G = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = G
	H = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = H
	I = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1312)))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = I
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = H
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = b1
	Fn2466(m, b+3232, b+240, b+224, b+208)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	J = 4684388750912913408
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = J
	K = 195
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = K
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = b5
	Fn55(m, b+3280, l1, b+192, b+176, b+160)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = b7
	Fn3806(m, b+944, b+144, 148928, 1448360)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = b9
	Fn3806(m, b+928, b+128, 162680, 1448432)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cf
	Fn2464(m, b+1040, b+112, b+96, b+80)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto k
t:
	if h == 0 {
		goto e
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bw
	as = Fn3680(m, b+496)
	a = m.M
	if as != 0 {
		goto k
	}
	goto e
w:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(o)
	goto x
l:
	bN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bQ
	Fn347(m, b+976, b+336, b+320)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto f
y:
	if D == 0 {
		goto f
	}
	bL = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bM
	ax = Fn3680(m, b+352)
	a = m.M
	if ax == 0 {
		goto f
	}
	goto l
u:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(q)
	goto v
o:
	P = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(l0))) = P
	goto p
}
func Fn470(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ch, b, ci, cj, ck, r, cl, cm, cn, n, e, co, cp, cq, cr, cs int32
	var ct, cu, cv, cw, cx, cy, s, d, cz, cA, cB, cC, cD, cE, cF, cG int32
	var cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW int32
	var cX, cY, S, T, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, g, c9 int32
	var o, t, da, db, dc, dd, de, df, dg, U, dh, V, di, dj, dk, dl int32
	var W, k, u, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, X, dx int32
	var dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK int32
	var c, Y, Z, dL, dM, dN, dO, aa, ab, dP, dQ, ac, dR, dS, dT, dU int64
	var dV, v, ad, ae, af, dW, dX, dY, dZ, w, d0, d1, d2, ag, d3, d4 int64
	var d5, x, d6, d7, d8, ah, ai, aj, d9, ea, eb, ec, ed, ak, ee, ef int64
	var eg, eh, ei, al, am, an, ej, ek, el, em, en, ao, ap, eo, ep, eq int64
	var er, es, et, eu, ev, ew, ex, aq, ey, ez, ar, eA, eB, as, at, au int64
	var av, eC, eD, eE, eF, eG, eH, aw, ax, eI, eJ, eK, eL, eM, eN, eO int64
	var eP, eQ, eR, eS, eT, eU, eV, eW, eX, ay, eY, eZ, y, az, aA, aB int64
	var e0, e1, e2, e3, l, e4, e5, aC, e6, e7, e8, e9, h, fa, fb, aD int64
	var aE, aF, fc, fd, fe, ff, fg, aG, aH, aI, aJ, fh, fi, fj, fk, fl int64
	var fm, fn, fo, aK, aL, fp, fq, fr, fs, ft, fu, fv, fw, aM, fx, fy int64
	var aN, fz, fA, fB, fC, fD, fE, fF, fG, aO, fH, fI, aP, fJ, fK, aQ int64
	var aR, z, A, fL, fM, fN, fO, aS, aT, B, C, fP, fQ, fR, fS, fT int64
	var fU, fV, fW, fX, fY, fZ, aU, aV, f0, f1, D, aW, E, F, f2, f3 int64
	var f4, f5, G, f6, f7, f8, aX, f9, ga, gb, gc, gd, ge, i, gf, gg int64
	var aY, aZ, a0, gh, gi, gj, gk, gl, a1, a2, a3, a4, gm, gn, a5, a6 int64
	var a7, gp, gq, gr, a8, a9, ba, bb, gs, gt, gu, gv, gw, gx, gy, gz int64
	var gA, gB, H, bc, gC, gD, gE, gF, gG, gH, I, J, bd, be, bf, gI int64
	var gJ, gK, gL, gM, gN, gO, gP, gQ, K, gR, gS, gT, gU, L, gV, gW int64
	var gX, gY, gZ, N, O, bg, bh, bi, g0, g1, g2, g3, g4, g5, g6, bj int64
	var bk, P, Q, g7, g8, g9, ha, hb, hc, bl, bm, bn, bo, hd, he, hf int64
	var hg, hh, hi, bp, bq, hj, hk, br, bs, hl, hm, hn, ho, hp, hq, hr int64
	var hs, bt, bu, ht, hu, hv, hw, hx, hy, bv, bw, hz, hA, bx, hB, hC int64
	var hD, by, hE, hF, hG, hH, hI, hJ, hK, hL, hM, hN, hO, hP, hQ, hR int64
	var hS, hT, bz, bA, hU, hV, hW, hX, hY, hZ, bB, bC, h0, h1, bD, bE int64
	var bF, bG, h2, h3, h4, h5, h6, h7, h8, h9, ia, ib, bH, bI, ic, id int64
	var bJ, bK, ie, ig, ih, ii, bL int64
	var ij, ik, R, il, bM, bN, im, bO, bP, in, io, ip, f, iq, bQ, bR float64
	var bS, bT, ir, j, bU, is, it, p, bV, bW, iu, iv, iw, ix, bX, bY float64
	var iy, bZ, b0, b1, b2, iz, b3, b4, iA, iB, q, b5, b6, iC, iD, b7 float64
	var iE, b8, iF, b9, ca, iG, cb, cc, iH, cd, ce, iI, iJ, iK, cf, cg float64
	ch = m.G0
	b = ch - 5280
	m.G0 = b
	if 33030144 <= uint32(b+3216) {
		goto s
	}
	ci = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ci-(b+3216)) < 131073 {
		goto s
	}
	Fn1427(m, b+3216)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
s:
	c = 0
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
	Y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = Y
	Z = 4684443176738488320
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = Z
	dL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = dM
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = Z
	Fn2472(m, b+2912, b+2496, b+2480)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	dN = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	ij = *(*float64)(unsafe.Add(a, uint32(b)+2912))
	r = base.B2i32(dN == 1) & base.F64_eq(ij, float64(0))
	if r != 1 {
		goto I
	}
	dO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	P = dO
J:
	if P == 0 {
		goto e
	}
	Q = P
K:
	iJ = *(*float64)(unsafe.Add(a, uint32(l4)))
	W = base.I32_trunc_sat_f64_u(iJ)
	if Q != 7 {
		goto L
	}
	if W == 0 {
		goto e
	}
L:
	k = base.I32_wrap_i64(Q)
	if k == 2 {
		goto e
	}
	g7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = g8
	u = 0
	dm = Fn3786(m, b+624, u, u)
	a = m.M
	if dm == u {
		goto M
	}
e:
	if r == 0 {
		goto N
	}
	g9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hc
	Fn3806(m, b+3184, b+64, 151440, 1183328)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = bm
	bn = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = bn
	bo = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bm
	hd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	hg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = hg
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = hf
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bn
	Fn2469(m, b+5264, b+48, b+32, b+16, b)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
b:
	bL = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bL
	*(*int64)(unsafe.Add(a, uint32(l0))) = bL
	m.G0 = b + 5280
	return
a:
	return
f:
	h6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = ib
	bH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = bH
	bI = 4684461868436160512
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = bI
	ic = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	id = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = id
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ic
	Fn1710(m, b+5264, b+320, b+304)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = bK
	ie = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ii
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bJ
	Fn2466(m, b+3200, b+288, b+272, b+256)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	goto b
O:
	Fn3694(m, 42, 85048)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	Fn3694(m, 42, 85048)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	if r == 0 {
		goto Q
	}
	hp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = hs
	Fn3806(m, b+3184, b+240, 151440, 1183472)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bu
	ht = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = hy
	Fn2469(m, b+5264, b+224, b+208, b+192, b+176)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	goto b
I:
	aa = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = aa
	ab = 4684445100883836928
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = ab
	dP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = dQ
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = aa
	Fn2472(m, b+2880, b+2464, b+2448)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = -4616189618054758400
	ac = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = ac
	dR = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	if dR != ac {
		goto R
	}
	ik = *(*float64)(unsafe.Add(a, uint32(b)+2880))
	if base.F64_gt(ik, float64(-1)) != 0 {
		goto t
	}
S:
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = 37
	f = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+3200)) = f
	s = *(*int32)(unsafe.Add(a, _consts[3]))
	d = s + l1
	aq = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1888)))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = aq
	iq = *(*float64)(unsafe.Add(a, uint32(d)+1880))
	*(*float64)(unsafe.Add(a, uint32(b)+3184)) = iq
	if aq != 9 {
		goto T
	}
	ey = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = ez
	Fn1927(m, b+2800, b+2336)
	a = m.M
	ar = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	if 1 < uint64(ar+-1) {
		goto U
	}
	bQ = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	bR = float64(0)
	if base.F64_gt(bQ, bR)|base.F64_lt(bQ, bR) == 1 {
		goto u
	}
v:
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = eT
	Fn1999(m, b+5264, b+2240, b+2224)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	eU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = eV
V:
	eW = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = eX
W:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	if 1 < uint64(ay+-1) {
		goto X
	}
	bS = *(*float64)(unsafe.Add(a, uint32(b)+3168))
	bT = float64(0)
	if base.F64_gt(bS, bT)|base.F64_lt(bS, bT) == 1 {
		goto w
	}
x:
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = f
	aO = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1904)))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = aO
	ix = *(*float64)(unsafe.Add(a, uint32(d)+1896))
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = ix
	if aO != 9 {
		goto Y
	}
	fH = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = fI
	Fn1927(m, b+2720, b+1728)
	a = m.M
	aP = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	if 1 < uint64(aP+-1) {
		goto Z
	}
	bX = *(*float64)(unsafe.Add(a, uint32(b)+2720))
	bY = float64(0)
	if base.F64_gt(bX, bY)|base.F64_lt(bX, bY) == 1 {
		goto y
	}
z:
	fV = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = fY
	Fn1999(m, b+5264, b+1632, b+1616)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
aa:
	iy = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = fZ
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = iy
ab:
	aU = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	if 1 < uint64(aU+-1) {
		goto ac
	}
	bZ = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	b0 = float64(0)
	S = base.F64_gt(bZ, b0) | base.F64_lt(bZ, b0)
	if S != 0 {
		goto A
	}
	if S != 0 {
		goto ad
	}
	b1 = float64(1)
ae:
	i = 2
	q = b1
g:
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = i
	if 1 < uint64(i+-1) {
		goto af
	}
	b5 = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	b6 = float64(0)
	if base.F64_gt(b5, b6)|base.F64_lt(b5, b6) != 1 {
		goto h
	}
B:
	gA = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = gB
	g = s
d:
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = 2
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	bc = H & 4294967295
	if bc == 1 {
		goto ag
	}
	b7 = float64(0)
ah:
	*(*float64)(unsafe.Add(a, uint32(b)+3200)) = b7
	if bc != 1 {
		P = H
		goto J
	}
	gC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = gD
	Fn2013(m, b+5264, b+896)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	iE = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	if base.F64_eq(iE, float64(0)) != 0 {
		goto ai
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = 37
	b8 = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+3168)) = b8
	o = g + l1
	t = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1936)))
	iF = *(*float64)(unsafe.Add(a, uint32(o)+1928))
	*(*float64)(unsafe.Add(a, uint32(b)+3152)) = iF
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = base.I64_extend_i32_u(t) & 255
	if 1 < uint32((t+-1)&255) {
		goto aj
	}
	b9 = *(*float64)(unsafe.Add(a, uint32(b)+3152))
	ca = float64(0)
	if base.F64_gt(b9, ca)|base.F64_lt(b9, ca) != 1 {
		goto i
	}
c:
	bj = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = bj
	Q = H
	goto K
t:
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = 37
	R = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+3200)) = R
	n = *(*int32)(unsafe.Add(a, _consts[3]))
	e = n + l1
	v = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1856)))
	il = *(*float64)(unsafe.Add(a, uint32(e)+1848))
	*(*float64)(unsafe.Add(a, uint32(b)+3184)) = il
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = v
	ad = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = ad
	Fn3806(m, b+3136, b+1248, 84000, 1674728)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = af
	dW = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = dZ
	Fn2464(m, b+3168, b+1232, b+1216, b+1200)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = w
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = d0
	if 1 < uint64(w+-1) {
		goto ak
	}
	bM = *(*float64)(unsafe.Add(a, uint32(b)+3168))
	bN = float64(0)
	if base.F64_gt(bM, bN)|base.F64_lt(bM, bN) == 1 {
		goto C
	}
j:
	x = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = x
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = d6
	if 1 < uint64(x+-1) {
		goto al
	}
	bO = *(*float64)(unsafe.Add(a, uint32(b)+3152))
	bP = float64(0)
	if base.F64_gt(bO, bP)|base.F64_lt(bO, bP) != 1 {
		goto k
	}
	g = n
	goto d
R:
	dS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = dV
	cm = Fn3800(m, b+2432, b+2416)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if cm != -1 {
		goto S
	}
	goto t
C:
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = R
	ag = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1856)))
	im = *(*float64)(unsafe.Add(a, uint32(e)+1848))
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = im
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ag
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = d5
	Fn2471(m, b+3152, b+1168, b+1152)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	goto j
ak:
	if w == 0 {
		goto j
	}
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = d2
	cq = Fn3680(m, b+1184)
	a = m.M
	if cq == 0 {
		goto j
	}
	goto C
k:
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = R
	ah = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1856)))
	in = *(*float64)(unsafe.Add(a, uint32(e)+1848))
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = in
	ai = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = ai
	aj = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ah
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	eb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = eb
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ea
	Fn2466(m, b+5264, b+1120, b+1104, b+1088)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	ec = *(*int64)(unsafe.Add(a, _consts[38]))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ec
	ed = *(*int64)(unsafe.Add(a, _consts[39]))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ed
	Fn3806(m, b+5264, b+1072, 84560, 1182464)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	io = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = io
	ak = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ak
	ee = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ee
	Fn3806(m, b+3072, b+1056, 84576, 1182536)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	ef = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = ei
	al = 4684447299907092480
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = al
	am = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = am
	an = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1872)))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = an
	ip = *(*float64)(unsafe.Add(a, uint32(e)+1864))
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = ip
	ej = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = el
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = an
	Fn2486(m, b+3008, b+1040, b+1024, b+1008)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	em = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = en
	Fn469(m, b+2992, l1, b+992)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	ao = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = ao
	ap = 4684445375761743872
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ao
	eo = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = er
	es = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = es
	et = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ev
	Fn3633(m, b+5264, b+976, b+960, b+944, b+928, b+912)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	ew = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = ex
	g = n
	goto d
al:
	if x == 0 {
		goto k
	}
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = d8
	cs = Fn3680(m, b+1136)
	a = m.M
	if cs != 0 {
		g = n
		goto d
	}
	goto k
T:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = aw
	Fn3806(m, b+3040, b+2400, 135328, 1674800)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	eI = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = eN
	Fn2464(m, b+5264, b+2384, b+2368, b+2352)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	eO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = eP
	goto W
u:
	as = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = as
	Fn3806(m, b+3120, b+2304, 135328, 1182608)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = au
	eC = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = eF
	Fn2464(m, b+5264, b+2288, b+2272, b+2256)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	eG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = eH
	goto V
U:
	if ar == 0 {
		goto v
	}
	eA = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = eB
	cz = Fn3680(m, b+2320)
	a = m.M
	if cz == 0 {
		goto v
	}
	goto u
w:
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = f
	y = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1856)))
	ir = *(*float64)(unsafe.Add(a, uint32(d)+1848))
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = ir
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = y
	az = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = az
	Fn3806(m, b+5264, b+2192, 84000, 1674872)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = aA
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = e3
	Fn2464(m, b+3104, b+2176, b+2160, b+2144)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	j = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	l = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = l
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = j
	if 1 < uint64(l+-1) {
		goto am
	}
	bU = float64(0)
	if base.F64_gt(j, bU)|base.F64_lt(j, bU) == 1 {
		goto D
	}
	h = l
	p = j
l:
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = h
	if 1 < uint64(h+-1) {
		goto an
	}
	bV = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	bW = float64(0)
	if base.F64_gt(bV, bW)|base.F64_lt(bV, bW) != 1 {
		goto m
	}
E:
	fF = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = fG
	g = s
	goto d
X:
	if ay == 0 {
		goto x
	}
	eY = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = eZ
	cF = Fn3680(m, b+2208)
	a = m.M
	if cF == 0 {
		goto x
	}
	goto w
D:
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = f
	aC = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1856)))
	is = *(*float64)(unsafe.Add(a, uint32(d)+1848))
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = is
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = aC
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = e8
	Fn2471(m, b+5264, b+2112, b+2096)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	it = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	h = e9
	p = it
	goto l
am:
	if l == 0 {
		h = 0
		p = j
		goto l
	}
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = e5
	cI = Fn3680(m, b+2128)
	a = m.M
	if cI == 0 {
		h = l
		p = j
		goto l
	}
	goto D
m:
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = f
	aD = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1856)))
	iu = *(*float64)(unsafe.Add(a, uint32(d)+1848))
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = iu
	aE = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = aE
	aF = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = aD
	fc = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	fe = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = fe
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = fd
	Fn2466(m, b+5264, b+2064, b+2048, b+2032)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	ff = *(*int64)(unsafe.Add(a, _consts[38]))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = ff
	fg = *(*int64)(unsafe.Add(a, _consts[39]))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = fg
	Fn3806(m, b+5264, b+2016, 84560, 1182680)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = aG
	Fn3806(m, b+3024, b+2000, 84576, 1182752)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	aI = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = aI
	aJ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = aJ
	fh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = fm
	Fn2500(m, b+2976, b+1984, b+1968)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	fn = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = fo
	Fn2479(m, b+2960, b+1952)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	aK = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = aK
	aL = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = aL
	fp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = fq
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = aK
	Fn2470(m, b+2944, b+1936, b+1920)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	fr = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	if fr != 1 {
		goto F
	}
	fs = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	if fs != 1 {
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = 1
	iv = *(*float64)(unsafe.Add(a, uint32(b)+2960))
	iw = *(*float64)(unsafe.Add(a, uint32(b)+2944))
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = base.F64_add(iv, iw)
ao:
	aM = 4684447574784999424
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = aM
	fx = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = fy
	aN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = aM
	fz = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = fA
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = aN
	fB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = fE
	Fn3633(m, b+3088, b+1872, b+1856, b+1840, b+1824, b+1808)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	goto E
an:
	if h == 0 {
		goto m
	}
	fa = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = fb
	cK = Fn3680(m, b+2080)
	a = m.M
	if cK != 0 {
		goto E
	}
	goto m
F:
	ft = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = fw
	Fn1974(m, b+2928, b+1904, b+1888)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	goto ao
Y:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = aS
	Fn3806(m, b+5264, b+1792, 135328, 1674944)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = B
	fP = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = fQ
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = B
	fR = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = fS
	Fn2464(m, b+5264, b+1776, b+1760, b+1744)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	fT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = fU
	goto ab
y:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = aQ
	Fn3806(m, b+5264, b+1696, 135328, 1182824)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = z
	fL = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = fM
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = z
	fN = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = fO
	Fn2464(m, b+5264, b+1680, b+1664, b+1648)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	goto aa
Z:
	if aP == 0 {
		goto z
	}
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = fK
	cT = Fn3680(m, b+1712)
	a = m.M
	if cT == 0 {
		goto z
	}
	goto y
A:
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = f
	D = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1920)))
	iz = *(*float64)(unsafe.Add(a, uint32(d)+1912))
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = iz
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = D
	aW = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = aW
	Fn3806(m, b+5264, b+1584, 84000, 1675016)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = F
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = f3
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = E
	f4 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = f5
	Fn2464(m, b+3056, b+1568, b+1552, b+1536)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = G
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = f6
	if 1 < uint64(G+-1) {
		goto ap
	}
	b3 = *(*float64)(unsafe.Add(a, uint32(b)+3056))
	b4 = float64(0)
	if base.F64_gt(b3, b4)|base.F64_lt(b3, b4) == 1 {
		goto G
	}
n:
	ge = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	iB = *(*float64)(unsafe.Add(a, uint32(b)+3040))
	i = ge
	q = iB
	goto g
ac:
	aV = 2
	if base.B2i32(aU == 0) == 0 {
		goto aq
	}
	i = aV
	q = float64(1)
	goto g
ad:
	b1 = float64(0)
	goto ae
aq:
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = f1
	T = Fn3680(m, b+1600)
	a = m.M
	if T != 0 {
		goto A
	}
	if T != 0 {
		goto ar
	}
	b2 = float64(1)
as:
	i = aV
	q = b2
	goto g
ar:
	b2 = float64(0)
	goto as
G:
	aX = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1920)))
	iA = *(*float64)(unsafe.Add(a, uint32(d)+1912))
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = iA
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = aX
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = gb
	Fn2471(m, b+5264, b+1504, b+1488)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	gc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = gd
	goto n
ap:
	if G == 0 {
		goto n
	}
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = f8
	c1 = Fn3680(m, b+1520)
	a = m.M
	if c1 == 0 {
		goto n
	}
	goto G
h:
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = f
	aY = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1920)))
	iC = *(*float64)(unsafe.Add(a, uint32(d)+1912))
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = iC
	aZ = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = aZ
	a0 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = aY
	gh = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	gj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = gj
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = gi
	Fn2466(m, b+5264, b+1456, b+1440, b+1424)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	gk = *(*int64)(unsafe.Add(a, _consts[38]))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = gk
	gl = *(*int64)(unsafe.Add(a, _consts[39]))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = gl
	Fn3806(m, b+5264, b+1408, 84560, 1182896)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = a1
	Fn3806(m, b+5264, b+1392, 84576, 1182968)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = a4
	gm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = gn
	a5 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1904)))
	iD = *(*float64)(unsafe.Add(a, uint32(d)+1896))
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = iD
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = a5
	a6 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = a6
	a7 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = a7
	gp = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = gr
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = a6
	Fn2486(m, b+5264, b+1376, b+1360, b+1344)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = a9
	ba = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ba
	bb = 4684450048686161920
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = bb
	gs = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = gx
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = a9
	Fn3633(m, b+5264, b+1328, b+1312, b+1296, b+1280, b+1264)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	gy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = gz
	goto B
af:
	if i == 0 {
		goto h
	}
	gf = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = gg
	c3 = Fn3680(m, b+1472)
	a = m.M
	if c3 != 0 {
		goto B
	}
	goto h
ag:
	b7 = float64(1)
	goto ah
ai:
	gP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = gQ
	Fn2012(m, b+5264, b+880)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = K
	gR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = gR
	if 1 < uint64(K+-1) {
		goto at
	}
	cb = *(*float64)(unsafe.Add(a, uint32(b)+3168))
	cc = float64(0)
	if base.F64_gt(cb, cc)|base.F64_lt(cb, cc) != 1 {
		goto o
	}
H:
	L = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = L
	gV = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = gV
	if 1 < uint64(L+-1) {
		goto au
	}
	cd = *(*float64)(unsafe.Add(a, uint32(b)+3168))
	ce = float64(0)
	if base.F64_gt(cd, ce)|base.F64_lt(cd, ce) != 1 {
		goto p
	}
	goto c
i:
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = b8
	db = 2
	*(*uint8)(unsafe.Add(a, uint32(o)+1936)) = uint8(db)
	*(*int64)(unsafe.Add(a, uint32(o)+1928)) = 4607182418800017408
	gG = *(*int64)(unsafe.Add(a, _consts[38]))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = gG
	gH = *(*int64)(unsafe.Add(a, _consts[39]))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = gH
	Fn3806(m, b+5264, b+720, 84560, 1183040)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = I
	Fn3806(m, b+5264, b+704, 84576, 1183112)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	iG = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = iG
	bd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = bd
	be = 4684452797465231360
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = be
	bf = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bd
	gI = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = gM
	Fn2469(m, b+5264, b+688, b+672, b+656, b+640)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	gN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = gO
	goto c
aj:
	if t&255 == 0 {
		goto i
	}
	gE = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = gF
	da = Fn3680(m, b+736)
	a = m.M
	if da != 0 {
		goto c
	}
	goto i
o:
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3152)) = base.F64_convert_i32_u(l1)
	U = g + l1
	gU = int64(*(*uint8)(unsafe.Add(a, uint32(U)+1952)))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = gU
	iH = *(*float64)(unsafe.Add(a, uint32(U)+1944))
	*(*float64)(unsafe.Add(a, uint32(b)+3168)) = iH
	goto H
at:
	if K == 0 {
		goto o
	}
	gS = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = gT
	dg = Fn3680(m, b+864)
	a = m.M
	if dg != 0 {
		goto H
	}
	goto o
p:
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = base.F64_convert_i32_u(l1)
	V = g + l1
	di = 2
	*(*uint8)(unsafe.Add(a, uint32(V)+1952)) = uint8(di)
	*(*int64)(unsafe.Add(a, uint32(V)+1944)) = 4607182418800017408
	gY = *(*int64)(unsafe.Add(a, _consts[38]))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = gY
	gZ = *(*int64)(unsafe.Add(a, _consts[39]))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = gZ
	Fn3806(m, b+5264, b+832, 84560, 1183184)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = N
	Fn3806(m, b+5264, b+816, 84576, 1183256)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	iI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = iI
	bg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = bg
	bh = 4684454996488486912
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = bh
	bi = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bg
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = g4
	Fn2469(m, b+5264, b+800, b+784, b+768, b+752)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = g6
	goto c
au:
	if L == 0 {
		goto p
	}
	gW = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = gX
	dh = Fn3680(m, b+848)
	a = m.M
	if dh != 0 {
		goto c
	}
	goto p
N:
	hh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = hi
	dp = Fn3786(m, b+160, 151456, 5)
	a = m.M
	if dp == 0 {
		goto av
	}
	dq = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if dq == 0 {
		goto P
	}
	bp = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = bp
	bq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = bq
	hj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = hk
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bp
	Fn1559(m, b+3184, b+144, 151472, b+128, 1183400, 1)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	goto b
av:
	br = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = br
	bs = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = bs
	hl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ho
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = br
	Fn2466(m, b+3200, b+112, b+96, b+80)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	goto b
Q:
	if k != 1 {
		goto q
	}
	bv = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = bv
	bw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bv
	hz = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = hA
	dv = Fn3804(m, b+608, b+592)
	a = m.M
	if dv != 0 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3200)) = base.F64_convert_i32_u(l1)
	dw = *(*int32)(unsafe.Add(a, _consts[3]))
	X = dw + l1
	bx = int64(*(*uint8)(unsafe.Add(a, uint32(X)+1968)))
	iK = *(*float64)(unsafe.Add(a, uint32(X)+1960))
	*(*float64)(unsafe.Add(a, uint32(b)+3184)) = iK
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bx
	hB = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = hD
	Fn2483(m, b+2560, b+576, b+560)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	if 1 < uint64(by+-1) {
		goto aw
	}
	cf = *(*float64)(unsafe.Add(a, uint32(b)+2560))
	cg = float64(0)
	if base.F64_gt(cf, cg)|base.F64_lt(cf, cg) != 1 {
		goto f
	}
q:
	hG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = hH
	dz = Fn3786(m, b+528, 151456, 5)
	a = m.M
	if dz == 0 {
		goto ax
	}
	dA = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if dA == 0 {
		goto O
	}
	hI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = hL
	Fn1559(m, b+5264, b+512, 151472, b+496, 1183544, 1)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	goto b
aw:
	if by == 0 {
		goto f
	}
	hE = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = hF
	dy = Fn3680(m, b+544)
	a = m.M
	if dy == 0 {
		goto f
	}
	goto q
ax:
	hM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = hP
	Fn450(m, b+5264, b, b+480, b+464)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	hQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = hT
	if k < 6 {
		goto r
	}
	if base.B2i32(W == 0)&base.B2i32(k == 7) != 0 {
		goto r
	}
	if k|128 == 195 {
		goto r
	}
	bz = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = bz
	bA = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = bA
	hU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	hV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = hV
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = hU
	Fn1765(m, b+5264, b+448, b+432)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	hW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = hX
ay:
	bB = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = bB
	bC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bC
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = h1
	Fn1710(m, b+5264, b+416, b+400)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bD
	Fn2493(m, b+5264, b+384)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = bG
	h2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = h5
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bF
	Fn2466(m, b+3184, b+368, b+352, b+336)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	goto b
r:
	hY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = hZ
	goto ay
}
func Fn481(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var cA, b, cB, cC, U, at, au, cD, cE, cF, av, h, z, aw, E, cG int32
	var cH, cI, cJ, cK, cL, F, cM, ax, cN, cO, cP, cQ, cR, cS, ay, V int32
	var az, G, W, cT, X, g, aA, Y, j, k, Z, cU, cV, cW, cX, cY int32
	var cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, w, db, f, aB int32
	var aC, dc, aa, dd, aD, aE, aF, t, aG, ab, de, df, dg, dh, di, dj int32
	var dk, aH, dl, aI, dm, dn, do, dp, dq, ac, dr, H, ds, dt, du, dv int32
	var dw, dx, dy, dz, ad, dA, dB, dC, dD, dE, dF, dG, l, dH, dI, dJ int32
	var dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ int32
	var d0, ae, d1, d2, d3, af, d4, d5, d6, n, d7, d8, d9, ea, eb, ec int32
	var ed, ee, ef, eg, eh, ei, ej, ek, el, em, en, ag, eo, ep, eq, er int32
	var es, o, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG int32
	var eH, eI, aJ, p, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU int32
	var eV, eW, eX, eY, eZ, e0, e1, q, e2, e3, e4, e5, e6, e7, e8, e9 int32
	var fa, fb, fc, fd, fe, ff, fg, fh, aK, aL, fi, r, fj, fk, fl, fm int32
	var fn, fo, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, fA, s, fB int32
	var fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO, fP, fQ, aM int32
	var aN, fR, I, fS, fT, fU, fV, fW, ah, fX, aO, fY, fZ, f0, f1, f2 int32
	var f3 int32
	var c, J, f4, f5, f6, f7, f8, f9, aP, aQ, aR, aS, aT, aU, ga, gb int64
	var aV, aW, gc, aX, aY, gd, ge, gf, gg, d, u, aZ, a0, gh, gi, gj int64
	var gk, gl, gm, a1, gn, gp, gq, gr, gs, gt, gu, gv, a2, a3, gw, gx int64
	var gy, gz, a4, gA, gB, gC, gD, A, a5, gE, gF, gG, gH, v, gI, gJ int64
	var gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX, gY, gZ int64
	var g0, a6, a7, g1, a8, g2, g3, g4, g5, g6, g7, i, ai, g8, g9, ha int64
	var hb, hc, aj, hd, he, hf, a9, hg, hh, ba, hi, hj, hk, hl, hm, hn int64
	var ho, hp, hq, hr, hs, bb, ht, hu, bc, bd, hv, hw, hx, be, hy, hz int64
	var hA, hB, hC, hD, hE, hF, bf, bg, bh, hG, hH, hI, bi, bj, bk, bl int64
	var bm, bn, bo, hJ, hK, hL, hM, hN, hO, hP, bp, hQ, hR, bq, hS, hT int64
	var br, hU, hV, bs, bt, hW, hX, bu, hY, hZ, bv, bw, h0, h1, h2, h3 int64
	var h4, h5, bx, h6, h7, h8, h9, ia, ak, ib, ic, id, ie, by, ig, ih int64
	var ii, ij, K, L, ik, il, bz, bA, bB, im, in, io, bC, bD, bE, bF int64
	var bG, bH, bI, ip, bJ, iq, ir, is, it, iu, iv, bK, iw, bL, bM, ix int64
	var iy, iz, iA, iB, iC, bN, bO, iD, iE, bP, iF, iG, iH, iI, iJ, bQ int64
	var iK, bR, bS, iL, iM, iN, iO, iP, iQ, bT, bU, iR, iS, al, iT, iU int64
	var iV, iW, iX, iY, iZ, i0, i1, i2, i3, i4, i5, i6, N, i7, i8, bV int64
	var i9, ja, bW, bX, jb, jc, bY, jd, je, bZ, b0, jf, jg, jh, ji, jj int64
	var jk, b1, jl, jm, jn, jo, jp, am, jq, jr, js, jt, ju, jv, jw, jx int64
	var jy, jz, O, jA, P, e, b2, Q, jB, jC, jD, jE, jF, jG, jH, jI int64
	var an, ao, b3, b4, jJ, jK, x, b5, b6, jL, jM, jN, jO, jP, jQ, jR int64
	var jS, jT, R, b7, jU, jV, jW, jX, jY, jZ, b8, j0, j1, j2, b9, j3 int64
	var j4, j5, j6, j7, j8, j9, ka, kb, ap, kc, kd, ke, kf, kg, kh, ki int64
	var kj, kk, kl, km, ca int64
	var kn, cb, ko, kp, B, cc, cd, ce, cf, kq, kr, ks, cg, kt, C, ku float64
	var D, ch, ci, cj, ck, cl, cm, kv, kw, kx, ky, kz, cn, co, kA, kB float64
	var kC, kD, kE, kF, kG, kH, kI, cp, S, aq, kJ, kK, kL, kM, kN, kO float64
	var kP, kQ, kR, cq, kS, kT, kU, kV, kW, cr, ar, cs, ct, cu, y, cv float64
	var T, cw, as, cx, kX, kY, cy, cz float64
	_, _, _ = cI, cP, ds
	cA = m.G0
	b = cA - 4848
	m.G0 = b
	if 33030144 <= uint32(b+2784) {
		goto C
	}
	cB = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(cB-(b+2784)) < 131073 {
		goto C
	}
	Fn1427(m, b+2784)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
C:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = c
	J = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if J == c {
		goto k
	}
	if J != 7 {
		goto ac
	}
	kn = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(kn) == 0 {
		goto k
	}
ac:
	U = base.I32_wrap_i64(J)
	if U != 33 {
		goto ad
	}
	f4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = f5
	Fn1896(m, b+2336, b+1936)
	a = m.M
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = f7
	at = Fn3786(m, b+1920, 26712, 6)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = 2
	if at != 0 {
		goto ae
	}
	cb = float64(1)
af:
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = cb
	if at == 0 {
		goto D
	}
k:
	aV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = aV
	aW = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = aV
	gc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = gc
	aX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = aX
	av = 0
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	aY = aX & 4294967295
	if aY != 7 {
		F = av
		goto l
	}
	ko = *(*float64)(unsafe.Add(a, uint32(b)+2768))
	z = base.I32_trunc_sat_f64_u(ko)
	aw = h + z
	E = int32(*(*uint16)(unsafe.Add(a, uint32(aw)+6)))
	if E == 0 {
		F = z
		goto l
	}
	gd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = ge
	cG = Fn1796(m, b+1824)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	if cG != 0 {
		F = z
		goto l
	}
	cI = 0
	cJ = *(*int32)(unsafe.Add(a, _consts[3]))
	cK = *(*int32)(unsafe.Add(a, _consts[40]))
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(cJ+cK+E*24)+22)))
	if cL == 0 {
		goto ag
	}
	F = z
l:
	gf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = gg
	Fn1594(m, b+2752, b+1808)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	kp = *(*float64)(unsafe.Add(a, uint32(b)+2752))
	ax = base.I32_trunc_sat_f64_u(kp)
	cN = *(*int32)(unsafe.Add(a, uint32(h+ax)))
	ay = av
	V = F
	az = ax
	G = 65536
	W = cN
ah:
	cT = *(*int32)(unsafe.Add(a, _consts[41]))
	if W != 0 {
		goto ai
	}
	b2 = 195
	ar = float64(0)
aj:
	p = base.I32_trunc_sat_f64_u(ar)
	eJ = *(*int32)(unsafe.Add(a, _consts[42]))
	if eJ != p {
		goto ak
	}
	eK = 0
	*(*int32)(unsafe.Add(a, _consts[43])) = eK
ak:
	eL = *(*int32)(unsafe.Add(a, _consts[44]))
	if eL != p {
		goto al
	}
	eM = 0
	*(*int32)(unsafe.Add(a, _consts[45])) = eM
al:
	eN = *(*int32)(unsafe.Add(a, _consts[46]))
	if eN != p {
		goto am
	}
	eO = 0
	*(*int32)(unsafe.Add(a, _consts[47])) = eO
am:
	eP = *(*int32)(unsafe.Add(a, _consts[48]))
	if eP != p {
		goto an
	}
	eQ = 0
	*(*int32)(unsafe.Add(a, _consts[49])) = eQ
an:
	eR = *(*int32)(unsafe.Add(a, _consts[50]))
	if eR != p {
		goto ao
	}
	eS = 0
	*(*int32)(unsafe.Add(a, _consts[51])) = eS
ao:
	eT = *(*int32)(unsafe.Add(a, _consts[52]))
	if eT != p {
		goto ap
	}
	eU = 0
	*(*int32)(unsafe.Add(a, _consts[53])) = eU
ap:
	eV = *(*int32)(unsafe.Add(a, _consts[54]))
	if eV != p {
		goto aq
	}
	eW = 0
	*(*int32)(unsafe.Add(a, _consts[55])) = eW
aq:
	eX = *(*int32)(unsafe.Add(a, _consts[56]))
	if eX != p {
		goto ar
	}
	eY = 0
	*(*int32)(unsafe.Add(a, _consts[57])) = eY
ar:
	Q = b2
	cs = ar
as:
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = Q
	if 1 < uint64(Q+-1) {
		goto at
	}
	ct = *(*float64)(unsafe.Add(a, uint32(b)+2768))
	cu = float64(0)
	if base.F64_gt(ct, cu)|base.F64_lt(ct, cu) != 1 {
		goto m
	}
E:
	jD = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = jD
	jE = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = jG
	jH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = jH
	jI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = jI
	Fn3806(m, b+4832, b+304, 157944, 1647728)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = ao
	b3 = 4681541840430694400
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = b3
	b4 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = an
	jJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	jK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = jK
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = jJ
	Fn2464(m, l3, b+288, b+272, b+256)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+2704))
	x = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	b5 = x & -129
	if b5 != 67 {
		goto F
	}
	q = base.I32_trunc_sat_f64_u(y)
	e2 = *(*int32)(unsafe.Add(a, _consts[42]))
	if e2 != q {
		goto au
	}
	e3 = 0
	*(*int32)(unsafe.Add(a, _consts[43])) = e3
au:
	e4 = *(*int32)(unsafe.Add(a, _consts[44]))
	if e4 != q {
		goto av
	}
	e5 = 0
	*(*int32)(unsafe.Add(a, _consts[45])) = e5
av:
	e6 = *(*int32)(unsafe.Add(a, _consts[46]))
	if e6 != q {
		goto aw
	}
	e7 = 0
	*(*int32)(unsafe.Add(a, _consts[47])) = e7
aw:
	e8 = *(*int32)(unsafe.Add(a, _consts[48]))
	if e8 != q {
		goto ax
	}
	e9 = 0
	*(*int32)(unsafe.Add(a, _consts[49])) = e9
ax:
	fa = *(*int32)(unsafe.Add(a, _consts[50]))
	if fa != q {
		goto ay
	}
	fb = 0
	*(*int32)(unsafe.Add(a, _consts[51])) = fb
ay:
	fc = *(*int32)(unsafe.Add(a, _consts[52]))
	if fc != q {
		goto az
	}
	fd = 0
	*(*int32)(unsafe.Add(a, _consts[53])) = fd
az:
	fe = *(*int32)(unsafe.Add(a, _consts[54]))
	if fe != q {
		goto aA
	}
	ff = 0
	*(*int32)(unsafe.Add(a, _consts[55])) = ff
aA:
	fg = *(*int32)(unsafe.Add(a, _consts[56]))
	if fg != q {
		goto F
	}
	fh = 0
	*(*int32)(unsafe.Add(a, _consts[57])) = fh
F:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = x
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = y
	cv = *(*float64)(unsafe.Add(a, uint32(l3)))
	b6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if b6 != 1 {
		goto aB
	}
	if x != 1 {
		goto e
	}
	if base.F64_ne(cv, y) != 0 {
		goto e
	}
d:
	ca = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ca
	*(*int64)(unsafe.Add(a, uint32(l0))) = ca
	m.G0 = b + 4848
	return
a:
	return
aC:
	Fn3694(m, 42, 85048)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	f8 = *(*int64)(unsafe.Add(a, _consts[39]))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = f8
	f9 = *(*int64)(unsafe.Add(a, _consts[38]))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = f9
	Fn3806(m, b+2768, b+1904, 84560, 1647584)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = aP
	Fn3806(m, b+2736, b+1888, 84576, 1647656)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	aR = 4684428333331513344
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = aR
	aS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = aT
	ga = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = gb
	Fn2464(m, b+4832, b+1872, b+1856, b+1840)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	goto d
ad:
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = 2
	au = base.B2i32(uint32(U&-5) < 3) | base.B2i32(U&-129 == 67)
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = base.F64_convert_i32_u(au)
	if au == 0 {
		goto k
	}
	goto D
ae:
	cb = float64(0)
	goto af
ag:
	cO = int32(*(*uint16)(unsafe.Add(a, uint32(aw))))
	cP = 0
	cQ = *(*int32)(unsafe.Add(a, _consts[3]))
	cR = *(*int32)(unsafe.Add(a, _consts[40]))
	cS = *(*int32)(unsafe.Add(a, uint32(cQ+cR+E*24)+8))
	ay = cS + 8
	V = z
	az = 0
	G = E
	W = cO
	goto ah
ai:
	X = h + az
	g = h + l1
	aA = h + V
	B = base.F64_convert_i32_u(l1)
	Y = base.I32_wrap_i64(J)
	j = ay + h + 9
	k = 0
	d = 195
	Z = h
aD:
	if G != 65536 {
		goto aE
	}
	cU = *(*int32)(unsafe.Add(a, uint32(X)))
	if uint32(cU) <= uint32(k) {
		goto n
	}
	cV = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if uint32(cV) <= uint32(k) {
		goto n
	}
	cW = *(*int32)(unsafe.Add(a, uint32(X)+4))
	u = *(*int64)(unsafe.Add(a, uint32(Z+cW)))
	if u == 0 {
		goto n
	}
	if 18444492273895866367 < uint64(u) {
		goto aF
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = u
o:
	gh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = gi
aG:
	cZ = int32(*(*uint16)(unsafe.Add(a, uint32(aA)+6)))
	if G == cZ {
		goto f
	}
	if aY != 7 {
		goto aH
	}
	c0 = *(*int32)(unsafe.Add(a, _consts[41]))
	if c0 == cT {
		goto f
	}
aH:
	gj = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = gm
	Fn1877(m, b+2304, b+1792, b+1776)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	if 1 < uint64(a1+-1) {
		goto aI
	}
	cc = *(*float64)(unsafe.Add(a, uint32(b)+2304))
	cd = float64(0)
	if base.F64_gt(cc, cd)|base.F64_lt(cc, cd) == 1 {
		goto f
	}
	e = d
b:
	aJ = k + 1
	if W != aJ {
		j = j + 12
		k = aJ
		d = e
		Z = Z + 8
		goto aD
	}
	cr = *(*float64)(unsafe.Add(a, uint32(b)+2704))
	if e&-129 != 67 {
		Q = e
		cs = cr
		goto as
	}
	b2 = e
	ar = cr
	goto aj
n:
	a0 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = a0
	goto o
aE:
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(j+-1))))
	if cX&4 == 0 {
		e = d
		goto b
	}
	aZ = int64(*(*uint8)(unsafe.Add(a, uint32(j))))
	if aZ == 5 {
		e = d
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = aZ
	cY = *(*int32)(unsafe.Add(a, uint32(j+-5)))
	*(*float64)(unsafe.Add(a, uint32(b)+2736)) = base.F64_convert_i32_u(cY)
	goto aG
aF:
	if u&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(u)), float64(2.251799813685248e+15))
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = int64(uint64(u)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = base.F64_convert_i32_u(base.I32_wrap_i64(u))
	goto o
f:
	gq = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = gv
	Fn3806(m, b+2624, b+1744, 84000, 1698416)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = a3
	gw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	gx = *(*int64)(unsafe.Add(a, uint32(l3)))
	gy = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = gz
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = gx
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = gw
	Fn2464(m, b+2720, b+1728, b+1712, b+1696)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	if 1 < uint64(a4+-1) {
		goto aJ
	}
	ce = *(*float64)(unsafe.Add(a, uint32(b)+2720))
	cf = float64(0)
	if base.F64_gt(ce, cf)|base.F64_lt(ce, cf) == 1 {
		goto G
	}
	e = d
	goto b
aI:
	if a1 == 0 {
		e = d
		goto b
	}
	gn = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = gp
	c2 = Fn3680(m, b+1760)
	a = m.M
	if c2 == 0 {
		e = d
		goto b
	}
	goto f
G:
	if Y == 72 {
		goto aK
	}
	if Y != 7 {
		goto aL
	}
	kq = *(*float64)(unsafe.Add(a, uint32(l3)))
	if V != base.I32_trunc_sat_f64_u(kq) {
		goto c
	}
	c6 = int32(*(*uint16)(unsafe.Add(a, uint32(aA)+6)))
	if G != c6 {
		goto c
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(j+-5)))
	kr = *(*float64)(unsafe.Add(a, uint32(b)+2672))
	if c7 != base.I32_trunc_sat_f64_u(kr) {
		goto c
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+2680))
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if c8 != c9 {
		goto c
	}
	da = int32(*(*uint8)(unsafe.Add(a, uint32(j+-1))))
	if da&1 != 0 {
		goto c
	}
	gC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = gD
	w = b + 2640
	db = m.G0
	f = db - 48
	m.G0 = f
	aB = *(*int32)(unsafe.Add(a, _consts[3]))
	ks = *(*float64)(unsafe.Add(a, uint32(b+1616)))
	aC = aB + base.I32_trunc_sat_f64_u(ks)
	dc = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	aa = aB + dc
	dd = int32(*(*uint16)(unsafe.Add(a, uint32(aC)+6)))
	if dd != 0 {
		goto aM
	}
	aD = aa + k*20
	cg = *(*float64)(unsafe.Add(a, uint32(aD)+8))
	A = int64(*(*uint8)(unsafe.Add(a, uint32(aD)+17)))
	if A != 58 {
		goto aN
	}
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = A
	*(*float64)(unsafe.Add(a, uint32(f)+16)) = cg
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = A
	a5 = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = a5
	*(*int64)(unsafe.Add(a, uint32(f))) = a5
	Fn3784(m, f+32, f)
	a = m.M
	gE = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(w))) = gF
H:
	m.G0 = f + 48
aO:
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = g7
	i = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = i
	D = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	if i != 0 {
		goto aP
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = 0
I:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = ai
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = g8
	if 1 < uint64(ai+-1) {
		goto aQ
	}
	ci = *(*float64)(unsafe.Add(a, uint32(b)+2640))
	cj = float64(0)
	if base.F64_gt(ci, cj)|base.F64_lt(ci, cj) == 1 {
		goto J
	}
p:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = aj
	hd = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = hd
	if 1 < uint64(aj+-1) {
		goto aR
	}
	cl = *(*float64)(unsafe.Add(a, uint32(b)+2624))
	cm = float64(0)
	if base.F64_gt(cl, cm)|base.F64_lt(cl, cm) == 1 {
		goto K
	}
	e = d
	goto b
aJ:
	if a4 == 0 {
		e = d
		goto b
	}
	gA = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = gB
	c5 = Fn3680(m, b+1680)
	a = m.M
	if c5 == 0 {
		e = d
		goto b
	}
	goto G
g:
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = g6
	goto aO
h:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = a7
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = g1
	if base.I32_wrap_i64(a7) != 0 {
		goto aS
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = base.F64_convert_i32_u(aG)
	a8 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = a8
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = g2
	Fn2157(m, b+2608, b+1632, t)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
aS:
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = g4
	goto g
q:
	a6 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = a6
	goto h
c:
	gV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = gY
	Fn2471(m, b+4832, b+1600, b+1584)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = g0
	goto g
aL:
	if Y&-129 != 67 {
		goto c
	}
	gO = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	if gO != 1 {
		goto c
	}
	gP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = gS
	Fn1679(m, b+4832, b+1568, b+1552)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	gT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = gU
	goto g
aK:
	gH = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	if gH != 1 {
		goto c
	}
	C = *(*float64)(unsafe.Add(a, uint32(b)+2672))
	if base.F64_gt(C, float64(-1)) == 0 {
		goto L
	}
	if base.F64_lt(C, float64(4.294967296e+09)) == 0 {
		goto L
	}
	t = base.I32_trunc_sat_f64_u(C)
aT:
	if 2147483646 < uint32(t) {
		goto M
	}
	if base.F64_ne(C, base.F64_convert_i32_u(t)) != 0 {
		goto M
	}
	ku = *(*float64)(unsafe.Add(a, uint32(l3)))
	aG = base.I32_trunc_sat_f64_u(ku)
	ab = h + aG
	de = *(*int32)(unsafe.Add(a, uint32(ab)))
	if uint32(de) <= uint32(t) {
		goto q
	}
	df = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if uint32(df) <= uint32(t) {
		goto q
	}
	dg = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	v = *(*int64)(unsafe.Add(a, uint32(h+dg+t<<3)))
	if v == 0 {
		goto q
	}
	if 18444492273895866367 < uint64(v) {
		goto aU
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = v
	goto h
aM:
	aE = k << 3
	gG = int64(*(*uint8)(unsafe.Add(a, uint32(aa+k+aE&-64))))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = gG
	kt = *(*float64)(unsafe.Add(a, uint32(aa+aE+k&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(w))) = kt
	goto H
aN:
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = A
	*(*float64)(unsafe.Add(a, uint32(w))) = cg
	goto H
L:
	if base.F64_gt(C, float64(0)) != 0 {
		goto aV
	}
	aF = 0
aW:
	t = aF
	goto aT
aV:
	aF = -1
	goto aW
M:
	gI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = gL
	Fn2471(m, b+4832, b+1664, b+1648)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	gM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = gN
	goto g
aU:
	if v&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(v)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = int64(uint64(v)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = base.F64_convert_i32_u(base.I32_wrap_i64(v))
	goto h
aP:
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = 2
	aH = base.B2i32(i != 7) | base.B2i32(base.I32_trunc_sat_f64_u(D) != 0)
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = base.F64_convert_i32_u(aH)
	if aH != 1 {
		goto I
	}
	if base.I32_wrap_i64(i) != 2 {
		goto aX
	}
	ch = float64(0)
aY:
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = ch
	goto I
aX:
	ch = float64(1)
	goto aY
J:
	hb = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = hc
	aI = 0
	dm = Fn3786(m, b+1520, aI, aI)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = 2
	if dm != 0 {
		goto aZ
	}
	ck = float64(1)
a0:
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = ck
	goto p
aQ:
	if ai == 0 {
		goto p
	}
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = ha
	dl = Fn3680(m, b+1536)
	a = m.M
	if dl == 0 {
		goto p
	}
	goto J
aZ:
	ck = float64(0)
	goto a0
K:
	a9 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = a9
	hg = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = hh
	ba = 4684443176738488320
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = a9
	Fn2472(m, b+2272, b+1488, b+1472)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	hi = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	if hi != 1 {
		goto N
	}
	kv = *(*float64)(unsafe.Add(a, uint32(b)+2272))
	if base.F64_ne(kv, float64(0)) != 0 {
		goto N
	}
	hj = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = hm
	Fn450(m, b+4832, b, b+1456, b+1440)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	hn = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	if hn != 1 {
		goto O
	}
	ho = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	if ho != 1 {
		goto O
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = 1
	kw = *(*float64)(unsafe.Add(a, uint32(b)+2688))
	kx = *(*float64)(unsafe.Add(a, uint32(b)+2672))
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = base.F64_add(kw, kx)
r:
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = i8
a1:
	bV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = bV
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = ja
	bW = 4680776580337762304
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = bV
	Fn1710(m, b+2560, b+1360, b+1344)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	ag = base.I32_wrap_i64(i)
	if ag < 6 {
		goto s
	}
	if base.B2i32(base.I32_trunc_sat_f64_u(D) == 0)&base.B2i32(ag == 7) != 0 {
		goto s
	}
	if ag|128 == 195 {
		goto s
	}
	bX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = bX
	jb = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = jc
	bY = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = bX
	Fn1765(m, b+2544, b+1328, b+1312)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
a2:
	bZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = bZ
	b0 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = bZ
	jf = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = jg
	Fn1710(m, b+2528, b+1296, b+1280)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	jh = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = ji
	Fn2493(m, b+2512, b+1264)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	jj = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	if jj != 1 {
		goto P
	}
	jk = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	if jk != 1 {
		goto P
	}
	b1 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = b1
	kS = *(*float64)(unsafe.Add(a, uint32(b)+2560))
	kT = *(*float64)(unsafe.Add(a, uint32(b)+2512))
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = base.F64_add(kS, kT)
	am = b1
a3:
	if d&4294967167 != 67 {
		goto a4
	}
	if am&4294967167 != 67 {
		goto t
	}
	jq = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = jr
	js = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = jt
	Fn3780(m, b+2480, b+1184, b+1168)
	a = m.M
Q:
	O = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = O
	jA = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = jA
	if O&-129 != 67 {
		P = O
		goto u
	}
	kW = *(*float64)(unsafe.Add(a, uint32(b)+2704))
	o = base.I32_trunc_sat_f64_u(kW)
	et = *(*int32)(unsafe.Add(a, _consts[42]))
	if et != o {
		goto a5
	}
	eu = 0
	*(*int32)(unsafe.Add(a, _consts[43])) = eu
a5:
	ev = *(*int32)(unsafe.Add(a, _consts[44]))
	if ev != o {
		goto a6
	}
	ew = 0
	*(*int32)(unsafe.Add(a, _consts[45])) = ew
a6:
	ex = *(*int32)(unsafe.Add(a, _consts[46]))
	if ex != o {
		goto a7
	}
	ey = 0
	*(*int32)(unsafe.Add(a, _consts[47])) = ey
a7:
	ez = *(*int32)(unsafe.Add(a, _consts[48]))
	if ez != o {
		goto a8
	}
	eA = 0
	*(*int32)(unsafe.Add(a, _consts[49])) = eA
a8:
	eB = *(*int32)(unsafe.Add(a, _consts[50]))
	if eB != o {
		goto a9
	}
	eC = 0
	*(*int32)(unsafe.Add(a, _consts[51])) = eC
a9:
	eD = *(*int32)(unsafe.Add(a, _consts[52]))
	if eD != o {
		goto ba
	}
	eE = 0
	*(*int32)(unsafe.Add(a, _consts[53])) = eE
ba:
	eF = *(*int32)(unsafe.Add(a, _consts[54]))
	if eF != o {
		goto bb
	}
	eG = 0
	*(*int32)(unsafe.Add(a, _consts[55])) = eG
bb:
	eH = *(*int32)(unsafe.Add(a, _consts[56]))
	if eH != o {
		goto bc
	}
	eI = 0
	*(*int32)(unsafe.Add(a, _consts[57])) = eI
bc:
	P = O
u:
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = 4687072109040500736
	e = P
	goto b
aR:
	if aj == 0 {
		e = d
		goto b
	}
	he = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = hf
	dn = Fn3680(m, b+1504)
	a = m.M
	if dn == 0 {
		e = d
		goto b
	}
	goto K
N:
	H = base.I32_wrap_i64(i)
	if H != 1 {
		goto i
	}
	ds = base.B2i32(i != 1)
	if i != 1 {
		goto bd
	}
	if base.F64_eq(D, float64(0)) != 0 {
		goto i
	}
bd:
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = B
	bd = int64(*(*uint8)(unsafe.Add(a, uint32(g)+1968)))
	kz = *(*float64)(unsafe.Add(a, uint32(g)+1960))
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = kz
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bd
	hv = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = hx
	Fn2483(m, b+2176, b+1152, b+1136)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	if 1 < uint64(be+-1) {
		goto be
	}
	cn = *(*float64)(unsafe.Add(a, uint32(b)+2176))
	co = float64(0)
	if base.F64_gt(cn, co)|base.F64_lt(cn, co) == 1 {
		goto i
	}
R:
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = 37
	ik = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = il
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = B
	bz = int64(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[60]))))
	kJ = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[61])))
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = kJ
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = bz
	bA = 4687071559284686848
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = bA
	bB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = bB
	im = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = im
	in = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = in
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bB
	io = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = io
	Fn2486(m, b+4832, b+688, b+672, b+656)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bC
	Fn2480(m, b+4832, b+640)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = B
	bG = int64(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[62]))))
	kK = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[63])))
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = kK
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = bG
	bH = 4687071834162593792
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = bH
	bI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bI
	ip = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ip
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bH
	Fn2486(m, b+4832, b+624, b+608, b+592)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = bJ
	iq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	if ir != 1 {
		goto S
	}
	if bJ != 1 {
		goto S
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = 1
	kL = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	kM = *(*float64)(unsafe.Add(a, uint32(b)+2464))
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = base.F64_add(kL, kM)
v:
	iB = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = iC
bf:
	bN = 4680776580337762304
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = bN
	bO = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = bO
	iD = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = iE
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bO
	Fn1710(m, b+4832, b+512, b+496)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = bP
	iF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = iF
	if bP != 1 {
		goto T
	}
	if i != 1 {
		goto T
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = 1
	kO = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = base.F64_add(kO, D)
w:
	iP = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = iQ
bg:
	bT = 4684461868436160512
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = bT
	bU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = bU
	iR = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = iS
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bU
	Fn1710(m, b+4832, b+416, b+400)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = al
	iT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = iT
	if d&4294967167 != 67 {
		goto bh
	}
	if al&4294967167 != 67 {
		goto x
	}
	iU = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = iX
	Fn3780(m, b+4832, b+352, b+336)
	a = m.M
	iY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = iZ
U:
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = i6
	N = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = N
	cq = *(*float64)(unsafe.Add(a, uint32(b)+2704))
	if N&-129 != 67 {
		goto V
	}
	n = base.I32_trunc_sat_f64_u(cq)
	d7 = *(*int32)(unsafe.Add(a, _consts[42]))
	if d7 != n {
		goto bi
	}
	d8 = 0
	*(*int32)(unsafe.Add(a, _consts[43])) = d8
bi:
	d9 = *(*int32)(unsafe.Add(a, _consts[44]))
	if d9 != n {
		goto bj
	}
	ea = 0
	*(*int32)(unsafe.Add(a, _consts[45])) = ea
bj:
	eb = *(*int32)(unsafe.Add(a, _consts[46]))
	if eb != n {
		goto bk
	}
	ec = 0
	*(*int32)(unsafe.Add(a, _consts[47])) = ec
bk:
	ed = *(*int32)(unsafe.Add(a, _consts[48]))
	if ed != n {
		goto bl
	}
	ee = 0
	*(*int32)(unsafe.Add(a, _consts[49])) = ee
bl:
	ef = *(*int32)(unsafe.Add(a, _consts[50]))
	if ef != n {
		goto bm
	}
	eg = 0
	*(*int32)(unsafe.Add(a, _consts[51])) = eg
bm:
	eh = *(*int32)(unsafe.Add(a, _consts[52]))
	if eh != n {
		goto bn
	}
	ei = 0
	*(*int32)(unsafe.Add(a, _consts[53])) = ei
bn:
	ej = *(*int32)(unsafe.Add(a, _consts[54]))
	if ej != n {
		goto bo
	}
	ek = 0
	*(*int32)(unsafe.Add(a, _consts[55])) = ek
bo:
	el = *(*int32)(unsafe.Add(a, _consts[56]))
	if el != n {
		goto V
	}
	em = 0
	*(*int32)(unsafe.Add(a, _consts[57])) = em
V:
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = N
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = cq
	P = N
	goto u
O:
	hp = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = hs
	Fn1974(m, b+2592, b+1424, b+1408)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+2600))
	if ac < 6 {
		goto r
	}
	ky = *(*float64)(unsafe.Add(a, uint32(b)+2592))
	if base.B2i32(ac == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ky) == 0) != 0 {
		goto r
	}
	if ac|128 == 195 {
		goto r
	}
	bb = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = bb
	ht = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = hu
	bc = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = bb
	Fn1765(m, b+2576, b+1392, b+1376)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	goto a1
i:
	hA = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = hD
	Fn450(m, b+4832, b, b+1104, b+1088)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = B
	hE = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = hF
	bf = int64(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[60]))))
	kA = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[61])))
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = kA
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = bf
	bg = 4687071559284686848
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = bg
	bh = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = bh
	hG = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = hH
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bf
	hI = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = hI
	Fn2486(m, b+4832, b+1072, b+1056, b+1040)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bi
	Fn2480(m, b+4832, b+1024)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = B
	bm = int64(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[62]))))
	kB = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[63])))
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = kB
	bn = 4687071834162593792
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = bn
	bo = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bo
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = hJ
	Fn2486(m, b+2464, b+1008, b+992, b+976)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	hK = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	if hK != 1 {
		goto W
	}
	hL = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	if hL != 1 {
		goto W
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = 1
	kC = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	kD = *(*float64)(unsafe.Add(a, uint32(b)+2464))
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = base.F64_add(kC, kD)
y:
	hS = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = hT
bp:
	br = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = br
	hU = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = hV
	bs = 4680776580337762304
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = br
	Fn1710(m, b+2416, b+896, b+880)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	if H < 6 {
		goto z
	}
	if base.B2i32(H == 7)&base.B2i32(base.I32_trunc_sat_f64_u(D) == 0) != 0 {
		goto z
	}
	if H|128 == 195 {
		goto z
	}
	bt = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = bt
	hW = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = hX
	bu = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bt
	Fn1765(m, b+2400, b+864, b+848)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
bq:
	bv = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = bv
	bw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bv
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = h1
	Fn1710(m, b+2384, b+832, b+816)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = h3
	Fn2493(m, b+2368, b+800)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	if h4 != 1 {
		goto X
	}
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	if h5 != 1 {
		goto X
	}
	bx = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = bx
	kF = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	kG = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = base.F64_add(kF, kG)
	ak = bx
br:
	if d&4294967167 != 67 {
		goto bs
	}
	if ak&4294967167 != 67 {
		goto A
	}
	ib = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ie
	Fn3780(m, b+4832, b+720, b+704)
	a = m.M
bt:
	K = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	S = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*float64)(unsafe.Add(a, uint32(b)+2704)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = K
	if K&-129 != 67 {
		L = K
		aq = S
		goto Y
	}
	l = base.I32_trunc_sat_f64_u(S)
	dH = *(*int32)(unsafe.Add(a, _consts[42]))
	if dH != l {
		goto bu
	}
	dI = 0
	*(*int32)(unsafe.Add(a, _consts[43])) = dI
bu:
	dJ = *(*int32)(unsafe.Add(a, _consts[44]))
	if dJ != l {
		goto bv
	}
	dK = 0
	*(*int32)(unsafe.Add(a, _consts[45])) = dK
bv:
	dL = *(*int32)(unsafe.Add(a, _consts[46]))
	if dL != l {
		goto bw
	}
	dM = 0
	*(*int32)(unsafe.Add(a, _consts[47])) = dM
bw:
	dN = *(*int32)(unsafe.Add(a, _consts[48]))
	if dN != l {
		goto bx
	}
	dO = 0
	*(*int32)(unsafe.Add(a, _consts[49])) = dO
bx:
	dP = *(*int32)(unsafe.Add(a, _consts[50]))
	if dP != l {
		goto by
	}
	dQ = 0
	*(*int32)(unsafe.Add(a, _consts[51])) = dQ
by:
	dR = *(*int32)(unsafe.Add(a, _consts[52]))
	if dR != l {
		goto bz
	}
	dS = 0
	*(*int32)(unsafe.Add(a, _consts[53])) = dS
bz:
	dT = *(*int32)(unsafe.Add(a, _consts[54]))
	if dT != l {
		goto bA
	}
	dU = 0
	*(*int32)(unsafe.Add(a, _consts[55])) = dU
bA:
	dV = *(*int32)(unsafe.Add(a, _consts[56]))
	if dV != l {
		goto bB
	}
	dW = 0
	*(*int32)(unsafe.Add(a, _consts[57])) = dW
bB:
	L = K
	aq = S
Y:
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = L
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = aq
	P = L
	goto u
be:
	if be == 0 {
		goto R
	}
	hy = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = hz
	du = Fn3680(m, b+1120)
	a = m.M
	if du == 0 {
		goto R
	}
	goto i
W:
	hM = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = hP
	Fn1974(m, b+2448, b+960, b+944)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+2456))
	if ad < 6 {
		goto y
	}
	kE = *(*float64)(unsafe.Add(a, uint32(b)+2448))
	if base.B2i32(ad == 7)&base.B2i32(base.I32_trunc_sat_f64_u(kE) == 0) != 0 {
		goto y
	}
	if ad|128 == 195 {
		goto y
	}
	bp = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = bp
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = hR
	bq = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bp
	Fn1765(m, b+2432, b+928, b+912)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	goto bp
z:
	hY = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = hZ
	goto bq
X:
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = h9
	Fn1974(m, b+2352, b+784, b+768)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	ia = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	ak = ia
	goto br
A:
	ig = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ij
	Fn1593(m, b+4832, b+752, b+736)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	goto bt
bs:
	if d != 1 {
		goto A
	}
	if ak != 1 {
		goto A
	}
	by = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = by
	kH = *(*float64)(unsafe.Add(a, uint32(b)+2704))
	kI = *(*float64)(unsafe.Add(a, uint32(b)+2352))
	cp = base.F64_add(kH, kI)
	*(*float64)(unsafe.Add(a, uint32(b)+2704)) = cp
	L = by
	aq = cp
	goto Y
S:
	is = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = is
	it = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = iv
	Fn1974(m, b+4832, b+576, b+560)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = bK
	iw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = iw
	ae = base.I32_wrap_i64(bK)
	if ae < 6 {
		goto v
	}
	kN = *(*float64)(unsafe.Add(a, uint32(b)+2448))
	if base.B2i32(ae == 7)&base.B2i32(base.I32_trunc_sat_f64_u(kN) == 0) != 0 {
		goto v
	}
	if ae|128 == 195 {
		goto v
	}
	bL = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = bL
	bM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = bM
	ix = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = iy
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bM
	Fn1765(m, b+4832, b+544, b+528)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	iz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = iA
	goto bf
T:
	iG = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = iJ
	Fn1974(m, b+4832, b+480, b+464)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = bQ
	iK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = iK
	af = base.I32_wrap_i64(bQ)
	if af < 6 {
		goto w
	}
	kP = *(*float64)(unsafe.Add(a, uint32(b)+2400))
	if base.B2i32(af == 7)&base.B2i32(base.I32_trunc_sat_f64_u(kP) == 0) != 0 {
		goto w
	}
	if af|128 == 195 {
		goto w
	}
	bR = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = bR
	bS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = bS
	iL = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = iM
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bS
	Fn1765(m, b+4832, b+448, b+432)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	iN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = iO
	goto bg
x:
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = i3
	Fn1593(m, b+4832, b+384, b+368)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = i5
	goto U
bh:
	if d != 1 {
		goto x
	}
	if al != 1 {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = 1
	kQ = *(*float64)(unsafe.Add(a, uint32(b)+2704))
	kR = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = base.F64_add(kQ, kR)
	goto U
s:
	jd = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = jd
	je = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = je
	goto a2
P:
	jl = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = jl
	jm = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = jo
	Fn1974(m, b+2496, b+1248, b+1232)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	jp = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	am = jp
	goto a3
t:
	ju = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = jv
	jw = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = jx
	Fn1593(m, b+4832, b+1216, b+1200)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	jy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = jy
	jz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = jz
	goto Q
a4:
	if d != 1 {
		goto t
	}
	if am != 1 {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = 1
	kU = *(*float64)(unsafe.Add(a, uint32(b)+2704))
	kV = *(*float64)(unsafe.Add(a, uint32(b)+2496))
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = base.F64_add(kU, kV)
	goto Q
m:
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = 0
	goto E
at:
	if Q == 0 {
		goto m
	}
	jB = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = jC
	eZ = Fn3680(m, b+320)
	a = m.M
	if eZ != 0 {
		goto E
	}
	goto m
e:
	if b5 != 67 {
		goto Z
	}
	r = base.I32_trunc_sat_f64_u(y)
	fj = *(*int32)(unsafe.Add(a, _consts[42]))
	if fj != r {
		goto bC
	}
	fk = 0
	*(*int32)(unsafe.Add(a, _consts[43])) = fk
bC:
	fl = *(*int32)(unsafe.Add(a, _consts[44]))
	if fl != r {
		goto bD
	}
	fm = 0
	*(*int32)(unsafe.Add(a, _consts[45])) = fm
bD:
	fn = *(*int32)(unsafe.Add(a, _consts[46]))
	if fn != r {
		goto bE
	}
	fo = 0
	*(*int32)(unsafe.Add(a, _consts[47])) = fo
bE:
	fp = *(*int32)(unsafe.Add(a, _consts[48]))
	if fp != r {
		goto bF
	}
	fq = 0
	*(*int32)(unsafe.Add(a, _consts[49])) = fq
bF:
	fr = *(*int32)(unsafe.Add(a, _consts[50]))
	if fr != r {
		goto bG
	}
	fs = 0
	*(*int32)(unsafe.Add(a, _consts[51])) = fs
bG:
	ft = *(*int32)(unsafe.Add(a, _consts[52]))
	if ft != r {
		goto bH
	}
	fu = 0
	*(*int32)(unsafe.Add(a, _consts[53])) = fu
bH:
	fv = *(*int32)(unsafe.Add(a, _consts[54]))
	if fv != r {
		goto bI
	}
	fw = 0
	*(*int32)(unsafe.Add(a, _consts[55])) = fw
bI:
	fx = *(*int32)(unsafe.Add(a, _consts[56]))
	if fx != r {
		goto Z
	}
	fy = 0
	*(*int32)(unsafe.Add(a, _consts[57])) = fy
Z:
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = x
	jP = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = jP
	Fn480(m, b+2704, l1, b+208)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	jQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = jR
	Fn480(m, b+4832, l1, b+192)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	jS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = jS
	jT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(l3))) = jT
	T = *(*float64)(unsafe.Add(a, uint32(b)+2704))
	R = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	if R&-129 != 67 {
		goto aa
	}
	s = base.I32_trunc_sat_f64_u(T)
	fB = *(*int32)(unsafe.Add(a, _consts[42]))
	if fB != s {
		goto bJ
	}
	fC = 0
	*(*int32)(unsafe.Add(a, _consts[43])) = fC
bJ:
	fD = *(*int32)(unsafe.Add(a, _consts[44]))
	if fD != s {
		goto bK
	}
	fE = 0
	*(*int32)(unsafe.Add(a, _consts[45])) = fE
bK:
	fF = *(*int32)(unsafe.Add(a, _consts[46]))
	if fF != s {
		goto bL
	}
	fG = 0
	*(*int32)(unsafe.Add(a, _consts[47])) = fG
bL:
	fH = *(*int32)(unsafe.Add(a, _consts[48]))
	if fH != s {
		goto bM
	}
	fI = 0
	*(*int32)(unsafe.Add(a, _consts[49])) = fI
bM:
	fJ = *(*int32)(unsafe.Add(a, _consts[50]))
	if fJ != s {
		goto bN
	}
	fK = 0
	*(*int32)(unsafe.Add(a, _consts[51])) = fK
bN:
	fL = *(*int32)(unsafe.Add(a, _consts[52]))
	if fL != s {
		goto bO
	}
	fM = 0
	*(*int32)(unsafe.Add(a, _consts[53])) = fM
bO:
	fN = *(*int32)(unsafe.Add(a, _consts[54]))
	if fN != s {
		goto bP
	}
	fO = 0
	*(*int32)(unsafe.Add(a, _consts[55])) = fO
bP:
	fP = *(*int32)(unsafe.Add(a, _consts[56]))
	if fP != s {
		goto aa
	}
	fQ = 0
	*(*int32)(unsafe.Add(a, _consts[57])) = fQ
aa:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = R
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = T
	cw = *(*float64)(unsafe.Add(a, uint32(l3)))
	b7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if b7 != 1 {
		goto bQ
	}
	I = base.B2i32(R == 1) & base.F64_eq(cw, T)
B:
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = 2
	as = base.F64_convert_i32_s(I)
	*(*float64)(unsafe.Add(a, uint32(b)+2736)) = as
	cx = float64(0)
	if base.F64_gt(as, cx)|base.F64_lt(as, cx) != 0 {
		goto bR
	}
	fS = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if fS != 72 {
		goto bS
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = 1
	fT = *(*int32)(unsafe.Add(a, _consts[3]))
	kX = *(*float64)(unsafe.Add(a, uint32(l3)))
	fU = *(*int32)(unsafe.Add(a, uint32(fT+base.I32_trunc_sat_f64_u(kX))))
	*(*float64)(unsafe.Add(a, uint32(b)+2720)) = base.F64_convert_i32_u(fU)
	ah = b + 2720
ab:
	b9 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = b9
	kY = *(*float64)(unsafe.Add(a, uint32(ah)))
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = base.F64_add(kY, float64(-1))
	j3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = j3
	j4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j4
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = j5
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b9
	Fn2471(m, b+1952, b+112, b+96)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j6
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = j7
	aO = Fn3786(m, b+80, 227944, 1)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = base.F64_convert_i32_s(aO)
	if aO == 0 {
		goto bT
	}
	j8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j8
	j9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = j9
	Fn477(m, b+2624, b+64)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
bT:
	ka = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = kb
bR:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = ap
	kc = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = kc
	if 1 < uint64(ap+-1) {
		goto bU
	}
	cy = *(*float64)(unsafe.Add(a, uint32(b)+2736))
	cz = float64(0)
	if base.F64_gt(cy, cz)|base.F64_lt(cy, cz) != 1 {
		goto j
	}
	goto d
aB:
	aK = base.I32_wrap_i64(b6)
	aL = base.I32_wrap_i64(x)
	if aL&-129 != 67 {
		goto bV
	}
	if aK&-129 == 67 {
		goto bW
	}
bV:
	if aK != aL {
		goto e
	}
	if base.I32_trunc_sat_f64_u(cv) != base.I32_trunc_sat_f64_u(y) {
		goto e
	}
	goto d
bW:
	jL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = jN
	jO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = jO
	fi = Fn3787(m, b+240, b+224)
	a = m.M
	if fi != 0 {
		goto d
	}
	goto e
bQ:
	aM = base.I32_wrap_i64(b7)
	aN = base.I32_wrap_i64(R)
	if aN&-129 != 67 {
		goto bX
	}
	if aM&-129 == 67 {
		jU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+184)) = jU
		jV = *(*int64)(unsafe.Add(a, uint32(l3)))
		*(*int64)(unsafe.Add(a, uint32(b)+176)) = jV
		jW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
		*(*int64)(unsafe.Add(a, uint32(b)+160)) = jW
		jX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
		*(*int64)(unsafe.Add(a, uint32(b)+168)) = jX
		fR = Fn3787(m, b+176, b+160)
		a = m.M
		I = fR
		goto B
	}
bX:
	if aM != aN {
		I = 0
		goto B
	}
	I = base.B2i32(base.I32_trunc_sat_f64_u(cw) == base.I32_trunc_sat_f64_u(T))
	goto B
bS:
	jY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = jY
	jZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = jZ
	Fn2465(m, b+4832, b+144)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = b8
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = j0
	if b8 == 1 {
		ah = b + 2720
		goto ab
	}
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = j1
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = j2
	Fn1523(m, b+4832, b+128)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	ah = b + 4832
	goto ab
j:
	kf = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = kf
	kg = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = kg
	kh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = kh
	ki = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ki
	Fn474(m, b+2624, b, b+32)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(b)+2648))
	if f1 == 0 {
		goto aC
	}
	kj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = kj
	kk = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = kk
	kl = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b))) = kl
	km = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = km
	Fn1559(m, b+4832, b+16, 99032, b, 1647800, 1)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	goto d
bU:
	if ap == 0 {
		goto j
	}
	kd = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = kd
	ke = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ke
	fZ = Fn3680(m, b+48)
	a = m.M
	if fZ != 0 {
		goto d
	}
	goto j
	goto j
}
func Fn488(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var bi, en, b, bj, ay, bk, eo, ep, eq, ap, bl, er, es, bm, bn, et int32
	var eu, bo, az, aA, W, bp, ev, ew, bq, ex, br, ey, bs, bt, g, bu int32
	var ez, eA, eB, eC, eD, eE, eF, eG, eH, bv, eI, aB, bw, bx, eJ, by int32
	var eK, aC, bz, bA, eL, bB, eM, aD, bC, bD, eN, bE, eO, aE, bF, bG int32
	var eP, bH, eQ, aF, bI, bJ, eR, eS, eT, bK, eU, aG, bL, bM, eV, bN int32
	var eW, aH, bO, bP, eX, bQ, eY, aI, bR, bS, eZ, bT, e0, aJ, bU, bV int32
	var e1, bW, e2, aK, bX, bY, e3, e4, e5, bZ, b0, b1, aL, aq, e6, e7 int32
	var e8, w, ar, b2, e9, fa, fb, b3, fc, aM, b4, b5, fd, b6, fe, aN int32
	var b7, b8, ff, b9, fg, aO, ca, cb, fh, cc, fi, aP, cd, ce, fj, cf int32
	var fk, aQ, cg, ch, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, ci, cj int32
	var aR, ck, cl, fv, aS, fw, fx int32
	var u, h, d, k, o, r, e, i, l, p, s, c, f, j, n, q int64
	var t, fy, fz, fA, fB, fC, as, fD, fE, fF, fG, cm, cn, fH, fI, co int64
	var fJ, fK, fL, fM, cp, cq, cr, cs, ct, cu, cv, N, aT, cw, cx, cy int64
	var cz, cA, cB, Q, aU, cC, cD, cE, cF, cG, cH, T, aV, cI, cJ, cK int64
	var cL, cM, cN, X, aW, cO, cP, cQ, cR, cS, cT, at, aX, fN, fO, fP int64
	var fQ, fR, fS, fT, fU, cU, cV, cW, cX, cY, cZ, c0, O, aY, c1, c2 int64
	var c3, c4, c5, c6, R, aZ, c7, c8, c9, da, db, dc, U, a0, dd, de int64
	var df, dg, dh, di, Y, a1, dj, dk, dl, dm, dn, do, au, a2, fV, fW int64
	var fX, fY, fZ, f0, dp, dq, f1, f2, f3, f4, f5, f6, f7, f8, f9, ga int64
	var dr, ds, dt, gb, gc, gd, du, dv, dw, dx, dy, ge, gf, a3, a4, a5 int64
	var a6, a7, a8, a9, ba, bb, bc, gg, gh, gi, gj, gk, gl, gm, gn, gp int64
	var av, dz, dA, dB, dC, dD, dE, P, bd, dF, dG, dH, dI, dJ, dK, S int64
	var be, dL, dM, dN, dO, dP, dQ, V, bf, dR, dS, dT, dU, dV, dW, Z int64
	var bg, dX, dY, dZ, d0, d1, d2, aw, bh, gq, gr, gs, gt, gu, gv, gw int64
	var d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, gx int64
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, gy int64
	var gz, gA, gB, v, ei, ej, gC, gD, gE, gF, gG, gH, gI, gJ, gK, gL int64
	var gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV int64
	var gW, gX, ax, ek, el, em, x, y, z, A, B, C, D, E, F, G float64
	var gY, H, I, J, K, L, gZ, g0 float64
	_, _, _, _ = eu, ev, e4, fm
	bi = 0
	u = 0
	en = m.G0
	b = en - 3376
	m.G0 = b
	bj = -1
	h = u
	d = u
	k = u
	o = u
	r = u
	e = u
	i = u
	l = u
	p = u
	s = u
	c = u
	f = u
	j = u
	n = u
	q = u
	ay = bi
	bk = bi
af:
	if bj == 1 {
		g = ay
		bu = bk
		goto s
	}
	if 33030144 <= uint32(b+1184) {
		goto t
	}
	eo = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(eo-(b+1184)) < 131073 {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = ay
	Fn1427(m, b+1184)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
t:
	eq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1148)) = eq
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+1160)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = 37
	ap = *(*int32)(unsafe.Add(a, _consts[3]))
	bl = ap + l1
	gW = *(*float64)(unsafe.Add(a, uint32(bl)+920))
	fy = int64(*(*uint8)(unsafe.Add(a, uint32(bl)+928)))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = fy
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = gW
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = ap
	fz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = fA
	Fn489(m, b+1000, l1, b+568)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	es = 0
	bm = *(*int32)(unsafe.Add(a, _consts[64]))
	bn = bm + 1
	*(*int32)(unsafe.Add(a, _consts[64])) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+1148)) = es
	et = *(*int32)(unsafe.Add(a, _consts[65]))
	if bm < et {
		br = bn
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = ap
	eu = 0
	bo = *(*int32)(unsafe.Add(a, _consts[64]))
	az = *(*int32)(unsafe.Add(a, _consts[65]))
	if bo <= az {
		bp = az
		goto ag
	}
	aA = az
ah:
	if aA != 0 {
		goto ai
	}
	W = 8
aj:
	if W < bo {
		aA = W
		goto ah
	}
	*(*int32)(unsafe.Add(a, _consts[65])) = W
	bp = W
ag:
	ev = 0
	ew = *(*int32)(unsafe.Add(a, _consts[66]))
	bq = Fn1423(m, ew, bp*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[66])) = bq
	if bq != 0 {
		goto ak
	}
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	gU = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gV
	m.G0 = b + 3376
	return
a:
	fu = int32(m.ExcTag)
	gE = int64(m.ExcVals[0])
	m.ExcPending = 0
	if fu == 0 {
		goto am
	}
	m.ExcPending = 1
an:
	return
s:
	if bu != 0 {
		goto ao
	}
	ez = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ez != 7 {
		goto ap
	}
	gX = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(gX) == 0 {
		goto b
	}
ap:
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = g
	fB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = fC
	Fn3806(m, b+984, b+552, 88496, 1159064)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	ax = *(*float64)(unsafe.Add(a, uint32(b)+984))
	*(*float64)(unsafe.Add(a, uint32(b)+1160)) = ax
	as = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = as
	*(*float64)(unsafe.Add(a, uint32(b)+3232)) = ax
	if 1 < uint64(as+-1) {
		goto aq
	}
	ek = float64(0)
	if base.F64_gt(ax, ek)|base.F64_lt(ax, ek) == 1 {
		goto w
	}
b:
	gn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = gp
	av = 0
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = av
	H = *(*float64)(unsafe.Add(a, uint32(l4)))
	dz = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	dA = dz + -1
	if 3 < uint64(dA) {
		goto c
	}
	switch base.I32_wrap_i64(dA) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto ar
	}
	dB = base.I64_reinterpret_f64(H)
	if 18444492273895866367 < uint64(dB) {
		goto as
	}
	dC = dB
at:
	P = r
	bd = dC
x:
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bd
	I = *(*float64)(unsafe.Add(a, uint32(l5)))
	dF = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	dG = dF + -1
	if 3 < uint64(dG) {
		goto d
	}
	switch base.I32_wrap_i64(dG) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto au
	}
	dH = base.I64_reinterpret_f64(I)
	if 18444492273895866367 < uint64(dH) {
		goto av
	}
	dI = dH
aw:
	S = o
	be = dI
y:
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = be
	J = *(*float64)(unsafe.Add(a, uint32(l6)))
	dL = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	dM = dL + -1
	if 3 < uint64(dM) {
		goto e
	}
	switch base.I32_wrap_i64(dM) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto ax
	}
	dN = base.I64_reinterpret_f64(J)
	if 18444492273895866367 < uint64(dN) {
		goto ay
	}
	dO = dN
az:
	V = k
	bf = dO
z:
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bf
	K = *(*float64)(unsafe.Add(a, uint32(l7)))
	dR = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	dS = dR + -1
	if 3 < uint64(dS) {
		goto f
	}
	switch base.I32_wrap_i64(dS) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto aA
	}
	dT = base.I64_reinterpret_f64(K)
	if 18444492273895866367 < uint64(dT) {
		goto aB
	}
	dU = dT
aC:
	Z = h
	bg = dU
A:
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bg
	L = *(*float64)(unsafe.Add(a, uint32(l8)))
	dX = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	dY = dX + -1
	if 3 < uint64(dY) {
		goto g
	}
	switch base.I32_wrap_i64(dY) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto aD
	}
	dZ = base.I64_reinterpret_f64(L)
	if 18444492273895866367 < uint64(dZ) {
		goto aE
	}
	d0 = dZ
aF:
	aw = d
	bh = d0
B:
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = g
	gq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gv
	Fn2513(m, b+776, b+152, b+136, b+120, 5, b+704)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	gZ = *(*float64)(unsafe.Add(a, uint32(b)+776))
	*(*float64)(unsafe.Add(a, uint32(b)+1160)) = gZ
	gw = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = gw
	d3 = Z
	d4 = aw
	d5 = V
	d6 = S
	d7 = P
	d8 = e
	d9 = i
	ea = l
	eb = p
	ec = s
	ed = c
	ee = f
	ef = j
	eg = n
	eh = q
aG:
	fm = 0
	fn = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, _consts[64])) = fn + -1
	g0 = *(*float64)(unsafe.Add(a, uint32(b)+1160))
	*(*float64)(unsafe.Add(a, uint32(b)+1128)) = g0
	gx = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = gx
	*(*int32)(unsafe.Add(a, uint32(b)+1148)) = 2
	aa = d3
	ab = d4
	ac = d5
	ad = d6
	ae = d7
	af = d8
	ag = d9
	ah = ea
	ai = eb
	aj = ec
	ak = ed
	al = ee
	am = ef
	an = eg
	ao = eh
aH:
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = g
	gy = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gz
	Fn489(m, b+672, l1, b+104)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	fp = *(*int32)(unsafe.Add(a, uint32(b)+1148))
	if fp != 1 {
		goto aI
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = g
	gA = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gB
	Fn3692(m, b+8)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	goto v
u:
	ey = *(*int32)(unsafe.Add(a, _consts[66]))
	bs = ey + br*164 + -164
	bt = b + 588
	if bt == 0 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(bs))) = bt
	g = ap
	bu = 0
	goto s
ak:
	ex = *(*int32)(unsafe.Add(a, _consts[64]))
	br = ex
	goto u
ai:
	W = aA << 1
	goto aj
aJ:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = g
	gg = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = gl
	Fn2464(m, b+792, b+200, b+184, b+168)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	gY = *(*float64)(unsafe.Add(a, uint32(b)+792))
	*(*float64)(unsafe.Add(a, uint32(b)+1160)) = gY
	gm = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = gm
	d3 = h
	d4 = d
	d5 = k
	d6 = o
	d7 = r
	d8 = a3
	d9 = a4
	ea = a5
	eb = a6
	ec = a7
	ed = a8
	ee = a9
	ef = ba
	eg = bb
	eh = bc
	goto aG
D:
	ge = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = gf
	a3 = e
	a4 = i
	a5 = l
	a6 = p
	a7 = s
	a8 = du
	a9 = dv
	ba = dw
	bb = dx
	bc = dy
	goto C
h:
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = g
	bZ = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	b0 = 72
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(bZ<<1)+uint32(_consts[12]))))
	aL = bZ * 12
	aq = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[13])))
	e6 = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[14])))
	if uint32(e6) <= uint32(aq) {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[13]))) = aq + b1
	e7 = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*uint8)(unsafe.Add(a, uint32(e7+int32(uint32(aq)>>4)))) = uint8(b0)
	w = aq
aL:
	ar = g + w
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = w + 16
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(ar))) = b2
	*(*int64)(unsafe.Add(a, uint32(ar)+8)) = 5
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = q
	f1 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = f2
	Fn3768(m, w, b2, b+328)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = g
	f3 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = f4
	Fn3768(m, w, 1, b+312)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = g
	f5 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = f6
	Fn3768(m, w, 2, b+296)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = g
	f7 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = f8
	Fn3768(m, w, 3, b+280)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = g
	f9 = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ga
	Fn3768(m, w, 4, b+264)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar))) = 5
	dr = 7
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = dr
	ds = 0
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ds
	dt = 72
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = dt
	*(*float64)(unsafe.Add(a, uint32(b)+872)) = base.F64_convert_i32_u(w)
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = g
	gb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = gc
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dr
	gd = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = gd
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dt
	Fn1776(m, b+1048, b+248, b+232, b+216)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	du = c
	dv = f
	dw = j
	dx = n
	dy = q
	goto D
ao:
	e4 = 0
	e5 = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, _consts[64])) = e5 + -1
	dp = *(*int64)(unsafe.Add(a, _consts[68]))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dp
	dq = *(*int64)(unsafe.Add(a, _consts[69]))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = dq
	*(*int32)(unsafe.Add(a, uint32(b)+1148)) = 1
	aa = h
	ab = d
	ac = k
	ad = o
	ae = r
	af = e
	ag = i
	ah = l
	ai = p
	aj = s
	ak = c
	al = f
	am = j
	an = n
	ao = q
	goto aH
w:
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = g
	fF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = fG
	Fn3806(m, b+1112, b+520, 88496, 1159136)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cn
	Fn3806(m, b+1080, b+504, 145608, 1159208)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	eE = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if eE != 6 {
		goto aM
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = g
	fH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = fI
	Fn1927(m, b+968, b+424)
	a = m.M
	co = *(*int64)(unsafe.Add(a, uint32(b)+976))
	if 1 < uint64(co+-1) {
		goto aN
	}
	el = *(*float64)(unsafe.Add(a, uint32(b)+968))
	em = float64(0)
	if base.F64_gt(el, em)|base.F64_lt(el, em) == 1 {
		goto E
	}
	goto h
aq:
	if as == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = g
	fD = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = fE
	eB = Fn3680(m, b+536)
	a = m.M
	if eB == 0 {
		goto b
	}
	goto w
aM:
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = g
	fT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = fU
	Fn3806(m, b+1016, b+488, 86128, 1672712)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	cU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = -2190227162529792
	C = *(*float64)(unsafe.Add(a, uint32(l4)))
	cV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	cW = cV + -1
	if 3 < uint64(cW) {
		goto i
	}
	switch base.I32_wrap_i64(cW) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto aO
	}
	cX = base.I64_reinterpret_f64(C)
	if 18444492273895866367 < uint64(cX) {
		goto aP
	}
	cY = cX
aQ:
	O = s
	aY = cY
F:
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aY
	D = *(*float64)(unsafe.Add(a, uint32(l5)))
	c1 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	c2 = c1 + -1
	if 3 < uint64(c2) {
		goto j
	}
	switch base.I32_wrap_i64(c2) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto aR
	}
	c3 = base.I64_reinterpret_f64(D)
	if 18444492273895866367 < uint64(c3) {
		goto aS
	}
	c4 = c3
aT:
	R = p
	aZ = c4
G:
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aZ
	E = *(*float64)(unsafe.Add(a, uint32(l6)))
	c7 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	c8 = c7 + -1
	if 3 < uint64(c8) {
		goto k
	}
	switch base.I32_wrap_i64(c8) {
	default:
	case 1, 2:
		goto k
	case 3:
		goto aU
	}
	c9 = base.I64_reinterpret_f64(E)
	if 18444492273895866367 < uint64(c9) {
		goto aV
	}
	da = c9
aW:
	U = l
	a0 = da
H:
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = a0
	F = *(*float64)(unsafe.Add(a, uint32(l7)))
	dd = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	de = dd + -1
	if 3 < uint64(de) {
		goto l
	}
	switch base.I32_wrap_i64(de) {
	default:
	case 1, 2:
		goto l
	case 3:
		goto aX
	}
	df = base.I64_reinterpret_f64(F)
	if 18444492273895866367 < uint64(df) {
		goto aY
	}
	dg = df
aZ:
	Y = i
	a1 = dg
I:
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = a1
	G = *(*float64)(unsafe.Add(a, uint32(l8)))
	dj = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	dk = dj + -1
	if 3 < uint64(dk) {
		goto m
	}
	switch base.I32_wrap_i64(dk) {
	default:
	case 1, 2:
		goto m
	case 3:
		goto a0
	}
	dl = base.I64_reinterpret_f64(G)
	if 18444492273895866367 < uint64(dl) {
		goto a1
	}
	dm = dl
a2:
	au = e
	a2 = dm
J:
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = g
	fV = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	fY = *(*int64)(unsafe.Add(a, uint32(l3)))
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = f0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = fY
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = fX
	Fn2513(m, b+1064, b+472, b+456, b+440, 6, b+808)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	a3 = au
	a4 = Y
	a5 = U
	a6 = R
	a7 = O
	a8 = c
	a9 = f
	ba = j
	bb = n
	bc = q
	goto C
E:
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = g
	fL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = fM
	Fn3806(m, b+1032, b+392, 86128, 1159280)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	cp = 0
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = -2190227162529792
	x = *(*float64)(unsafe.Add(a, uint32(l4)))
	cq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	cr = cq + -1
	if 3 < uint64(cr) {
		goto n
	}
	switch base.I32_wrap_i64(cr) {
	default:
	case 1, 2:
		goto n
	case 3:
		goto a3
	}
	cs = base.I64_reinterpret_f64(x)
	if 18444492273895866367 < uint64(cs) {
		goto a4
	}
	ct = cs
a5:
	N = q
	aT = ct
K:
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = aT
	y = *(*float64)(unsafe.Add(a, uint32(l5)))
	cw = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	cx = cw + -1
	if 3 < uint64(cx) {
		goto o
	}
	switch base.I32_wrap_i64(cx) {
	default:
	case 1, 2:
		goto o
	case 3:
		goto a6
	}
	cy = base.I64_reinterpret_f64(y)
	if 18444492273895866367 < uint64(cy) {
		goto a7
	}
	cz = cy
a8:
	Q = n
	aU = cz
L:
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aU
	z = *(*float64)(unsafe.Add(a, uint32(l6)))
	cC = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	cD = cC + -1
	if 3 < uint64(cD) {
		goto p
	}
	switch base.I32_wrap_i64(cD) {
	default:
	case 1, 2:
		goto p
	case 3:
		goto a9
	}
	cE = base.I64_reinterpret_f64(z)
	if 18444492273895866367 < uint64(cE) {
		goto ba
	}
	cF = cE
bb:
	T = j
	aV = cF
M:
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = aV
	A = *(*float64)(unsafe.Add(a, uint32(l7)))
	cI = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	cJ = cI + -1
	if 3 < uint64(cJ) {
		goto q
	}
	switch base.I32_wrap_i64(cJ) {
	default:
	case 1, 2:
		goto q
	case 3:
		goto bc
	}
	cK = base.I64_reinterpret_f64(A)
	if 18444492273895866367 < uint64(cK) {
		goto bd
	}
	cL = cK
be:
	X = f
	aW = cL
N:
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aW
	B = *(*float64)(unsafe.Add(a, uint32(l8)))
	cO = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	cP = cO + -1
	if 3 < uint64(cP) {
		goto r
	}
	switch base.I32_wrap_i64(cP) {
	default:
	case 1, 2:
		goto r
	case 3:
		goto bf
	}
	cQ = base.I64_reinterpret_f64(B)
	if 18444492273895866367 < uint64(cQ) {
		goto bg
	}
	cR = cQ
bh:
	at = c
	aX = cR
O:
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = g
	fN = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	fQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	fR = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = fS
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = fQ
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = fP
	Fn2513(m, b+1048, b+376, b+360, b+344, 6, b+904)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	du = at
	dv = X
	dw = T
	dx = Q
	dy = N
	goto D
aN:
	if co == 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = g
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = fK
	eF = Fn3680(m, b+408)
	a = m.M
	if eF == 0 {
		goto h
	}
	goto E
n:
	N = q
	aT = cq<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(x)) | -2251799813685248
	goto K
a3:
	if base.F64_ge(x, float64(0)) == 0 {
		goto bi
	}
	if base.F64_lt(x, float64(4.294967296e+09)) != 0 {
		goto n
	}
bi:
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = g
	if base.F64_ge(x, float64(2.251799813685248e+15)) == 0 {
		goto P
	}
	if base.F64_lt(x, float64(2.251804108652544e+15)) == 0 {
		goto P
	}
	bx = base.I32_trunc_sat_f64_u(base.F64_add(x, float64(-2.251799813685248e+15)))
bj:
	cv = base.I64_extend_i32_u(bx) | -2212217395085312
	N = cv
	aT = cv
	goto K
a4:
	ct = 9221120237041090560
	goto a5
P:
	eH = 0
	bv = Fn3674(m, eH, 4)
	a = m.M
	eI = *(*int32)(unsafe.Add(a, _consts[3]))
	aB = bv + eI
	cu = base.I64_trunc_sat_f64_u(base.F64_abs(x))
	*(*int64)(unsafe.Add(a, uint32(aB)+8)) = cu
	*(*int32)(unsafe.Add(a, uint32(aB))) = base.F64_lt(x, float64(0))
	if uint64(cu) < 4294967296 {
		goto bk
	}
	bw = 2
bl:
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = bw
	bx = bv
	goto bj
bk:
	bw = 1
	goto bl
o:
	Q = n
	aU = cw<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(y)) | -2251799813685248
	goto L
a6:
	if base.F64_ge(y, float64(0)) == 0 {
		goto bm
	}
	if base.F64_lt(y, float64(4.294967296e+09)) != 0 {
		goto o
	}
bm:
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = g
	if base.F64_ge(y, float64(2.251799813685248e+15)) == 0 {
		goto Q
	}
	if base.F64_lt(y, float64(2.251804108652544e+15)) == 0 {
		goto Q
	}
	bA = base.I32_trunc_sat_f64_u(base.F64_add(y, float64(-2.251799813685248e+15)))
bn:
	cB = base.I64_extend_i32_u(bA) | -2212217395085312
	Q = cB
	aU = cB
	goto L
a7:
	cz = 9221120237041090560
	goto a8
Q:
	eJ = 0
	by = Fn3674(m, eJ, 4)
	a = m.M
	eK = *(*int32)(unsafe.Add(a, _consts[3]))
	aC = by + eK
	cA = base.I64_trunc_sat_f64_u(base.F64_abs(y))
	*(*int64)(unsafe.Add(a, uint32(aC)+8)) = cA
	*(*int32)(unsafe.Add(a, uint32(aC))) = base.F64_lt(y, float64(0))
	if uint64(cA) < 4294967296 {
		goto bo
	}
	bz = 2
bp:
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = bz
	bA = by
	goto bn
bo:
	bz = 1
	goto bp
p:
	T = j
	aV = cC<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(z)) | -2251799813685248
	goto M
a9:
	if base.F64_ge(z, float64(0)) == 0 {
		goto bq
	}
	if base.F64_lt(z, float64(4.294967296e+09)) != 0 {
		goto p
	}
bq:
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = g
	if base.F64_ge(z, float64(2.251799813685248e+15)) == 0 {
		goto R
	}
	if base.F64_lt(z, float64(2.251804108652544e+15)) == 0 {
		goto R
	}
	bD = base.I32_trunc_sat_f64_u(base.F64_add(z, float64(-2.251799813685248e+15)))
br:
	cH = base.I64_extend_i32_u(bD) | -2212217395085312
	T = cH
	aV = cH
	goto M
ba:
	cF = 9221120237041090560
	goto bb
R:
	eL = 0
	bB = Fn3674(m, eL, 4)
	a = m.M
	eM = *(*int32)(unsafe.Add(a, _consts[3]))
	aD = bB + eM
	cG = base.I64_trunc_sat_f64_u(base.F64_abs(z))
	*(*int64)(unsafe.Add(a, uint32(aD)+8)) = cG
	*(*int32)(unsafe.Add(a, uint32(aD))) = base.F64_lt(z, float64(0))
	if uint64(cG) < 4294967296 {
		goto bs
	}
	bC = 2
bt:
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = bC
	bD = bB
	goto br
bs:
	bC = 1
	goto bt
q:
	X = f
	aW = cI<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(A)) | -2251799813685248
	goto N
bc:
	if base.F64_ge(A, float64(0)) == 0 {
		goto bu
	}
	if base.F64_lt(A, float64(4.294967296e+09)) != 0 {
		goto q
	}
bu:
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = g
	if base.F64_ge(A, float64(2.251799813685248e+15)) == 0 {
		goto S
	}
	if base.F64_lt(A, float64(2.251804108652544e+15)) == 0 {
		goto S
	}
	bG = base.I32_trunc_sat_f64_u(base.F64_add(A, float64(-2.251799813685248e+15)))
bv:
	cN = base.I64_extend_i32_u(bG) | -2212217395085312
	X = cN
	aW = cN
	goto N
bd:
	cL = 9221120237041090560
	goto be
S:
	eN = 0
	bE = Fn3674(m, eN, 4)
	a = m.M
	eO = *(*int32)(unsafe.Add(a, _consts[3]))
	aE = bE + eO
	cM = base.I64_trunc_sat_f64_u(base.F64_abs(A))
	*(*int64)(unsafe.Add(a, uint32(aE)+8)) = cM
	*(*int32)(unsafe.Add(a, uint32(aE))) = base.F64_lt(A, float64(0))
	if uint64(cM) < 4294967296 {
		goto bw
	}
	bF = 2
bx:
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = bF
	bG = bE
	goto bv
bw:
	bF = 1
	goto bx
r:
	at = c
	aX = cO<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(B)) | -2251799813685248
	goto O
bf:
	if base.F64_ge(B, float64(0)) == 0 {
		goto by
	}
	if base.F64_lt(B, float64(4.294967296e+09)) != 0 {
		goto r
	}
by:
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = g
	if base.F64_ge(B, float64(2.251799813685248e+15)) == 0 {
		goto T
	}
	if base.F64_lt(B, float64(2.251804108652544e+15)) == 0 {
		goto T
	}
	bJ = base.I32_trunc_sat_f64_u(base.F64_add(B, float64(-2.251799813685248e+15)))
bz:
	cT = base.I64_extend_i32_u(bJ) | -2212217395085312
	at = cT
	aX = cT
	goto O
bg:
	cR = 9221120237041090560
	goto bh
T:
	eP = 0
	bH = Fn3674(m, eP, 4)
	a = m.M
	eQ = *(*int32)(unsafe.Add(a, _consts[3]))
	aF = bH + eQ
	cS = base.I64_trunc_sat_f64_u(base.F64_abs(B))
	*(*int64)(unsafe.Add(a, uint32(aF)+8)) = cS
	*(*int32)(unsafe.Add(a, uint32(aF))) = base.F64_lt(B, float64(0))
	if uint64(cS) < 4294967296 {
		goto bA
	}
	bI = 2
bB:
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = bI
	bJ = bH
	goto bz
bA:
	bI = 1
	goto bB
i:
	O = s
	aY = cV<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(C)) | -2251799813685248
	goto F
aO:
	if base.F64_ge(C, float64(0)) == 0 {
		goto bC
	}
	if base.F64_lt(C, float64(4.294967296e+09)) != 0 {
		goto i
	}
bC:
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = g
	if base.F64_ge(C, float64(2.251799813685248e+15)) == 0 {
		goto U
	}
	if base.F64_lt(C, float64(2.251804108652544e+15)) == 0 {
		goto U
	}
	bM = base.I32_trunc_sat_f64_u(base.F64_add(C, float64(-2.251799813685248e+15)))
bD:
	c0 = base.I64_extend_i32_u(bM) | -2212217395085312
	O = c0
	aY = c0
	goto F
aP:
	cY = 9221120237041090560
	goto aQ
U:
	eT = 0
	bK = Fn3674(m, eT, 4)
	a = m.M
	eU = *(*int32)(unsafe.Add(a, _consts[3]))
	aG = bK + eU
	cZ = base.I64_trunc_sat_f64_u(base.F64_abs(C))
	*(*int64)(unsafe.Add(a, uint32(aG)+8)) = cZ
	*(*int32)(unsafe.Add(a, uint32(aG))) = base.F64_lt(C, float64(0))
	if uint64(cZ) < 4294967296 {
		goto bE
	}
	bL = 2
bF:
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = bL
	bM = bK
	goto bD
bE:
	bL = 1
	goto bF
j:
	R = p
	aZ = c1<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(D)) | -2251799813685248
	goto G
aR:
	if base.F64_ge(D, float64(0)) == 0 {
		goto bG
	}
	if base.F64_lt(D, float64(4.294967296e+09)) != 0 {
		goto j
	}
bG:
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = g
	if base.F64_ge(D, float64(2.251799813685248e+15)) == 0 {
		goto V
	}
	if base.F64_lt(D, float64(2.251804108652544e+15)) == 0 {
		goto V
	}
	bP = base.I32_trunc_sat_f64_u(base.F64_add(D, float64(-2.251799813685248e+15)))
bH:
	c6 = base.I64_extend_i32_u(bP) | -2212217395085312
	R = c6
	aZ = c6
	goto G
aS:
	c4 = 9221120237041090560
	goto aT
V:
	eV = 0
	bN = Fn3674(m, eV, 4)
	a = m.M
	eW = *(*int32)(unsafe.Add(a, _consts[3]))
	aH = bN + eW
	c5 = base.I64_trunc_sat_f64_u(base.F64_abs(D))
	*(*int64)(unsafe.Add(a, uint32(aH)+8)) = c5
	*(*int32)(unsafe.Add(a, uint32(aH))) = base.F64_lt(D, float64(0))
	if uint64(c5) < 4294967296 {
		goto bI
	}
	bO = 2
bJ:
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = bO
	bP = bN
	goto bH
bI:
	bO = 1
	goto bJ
k:
	U = l
	a0 = c7<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(E)) | -2251799813685248
	goto H
aU:
	if base.F64_ge(E, float64(0)) == 0 {
		goto bK
	}
	if base.F64_lt(E, float64(4.294967296e+09)) != 0 {
		goto k
	}
bK:
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = g
	if base.F64_ge(E, float64(2.251799813685248e+15)) == 0 {
		goto W
	}
	if base.F64_lt(E, float64(2.251804108652544e+15)) == 0 {
		goto W
	}
	bS = base.I32_trunc_sat_f64_u(base.F64_add(E, float64(-2.251799813685248e+15)))
bL:
	dc = base.I64_extend_i32_u(bS) | -2212217395085312
	U = dc
	a0 = dc
	goto H
aV:
	da = 9221120237041090560
	goto aW
W:
	eX = 0
	bQ = Fn3674(m, eX, 4)
	a = m.M
	eY = *(*int32)(unsafe.Add(a, _consts[3]))
	aI = bQ + eY
	db = base.I64_trunc_sat_f64_u(base.F64_abs(E))
	*(*int64)(unsafe.Add(a, uint32(aI)+8)) = db
	*(*int32)(unsafe.Add(a, uint32(aI))) = base.F64_lt(E, float64(0))
	if uint64(db) < 4294967296 {
		goto bM
	}
	bR = 2
bN:
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = bR
	bS = bQ
	goto bL
bM:
	bR = 1
	goto bN
l:
	Y = i
	a1 = dd<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(F)) | -2251799813685248
	goto I
aX:
	if base.F64_ge(F, float64(0)) == 0 {
		goto bO
	}
	if base.F64_lt(F, float64(4.294967296e+09)) != 0 {
		goto l
	}
bO:
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = g
	if base.F64_ge(F, float64(2.251799813685248e+15)) == 0 {
		goto X
	}
	if base.F64_lt(F, float64(2.251804108652544e+15)) == 0 {
		goto X
	}
	bV = base.I32_trunc_sat_f64_u(base.F64_add(F, float64(-2.251799813685248e+15)))
bP:
	di = base.I64_extend_i32_u(bV) | -2212217395085312
	Y = di
	a1 = di
	goto I
aY:
	dg = 9221120237041090560
	goto aZ
X:
	eZ = 0
	bT = Fn3674(m, eZ, 4)
	a = m.M
	e0 = *(*int32)(unsafe.Add(a, _consts[3]))
	aJ = bT + e0
	dh = base.I64_trunc_sat_f64_u(base.F64_abs(F))
	*(*int64)(unsafe.Add(a, uint32(aJ)+8)) = dh
	*(*int32)(unsafe.Add(a, uint32(aJ))) = base.F64_lt(F, float64(0))
	if uint64(dh) < 4294967296 {
		goto bQ
	}
	bU = 2
bR:
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = bU
	bV = bT
	goto bP
bQ:
	bU = 1
	goto bR
m:
	au = e
	a2 = dj<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(G)) | -2251799813685248
	goto J
a0:
	if base.F64_ge(G, float64(0)) == 0 {
		goto bS
	}
	if base.F64_lt(G, float64(4.294967296e+09)) != 0 {
		goto m
	}
bS:
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = g
	if base.F64_ge(G, float64(2.251799813685248e+15)) == 0 {
		goto Y
	}
	if base.F64_lt(G, float64(2.251804108652544e+15)) == 0 {
		goto Y
	}
	bY = base.I32_trunc_sat_f64_u(base.F64_add(G, float64(-2.251799813685248e+15)))
bT:
	do = base.I64_extend_i32_u(bY) | -2212217395085312
	au = do
	a2 = do
	goto J
a1:
	dm = 9221120237041090560
	goto a2
Y:
	e1 = 0
	bW = Fn3674(m, e1, 4)
	a = m.M
	e2 = *(*int32)(unsafe.Add(a, _consts[3]))
	aK = bW + e2
	dn = base.I64_trunc_sat_f64_u(base.F64_abs(G))
	*(*int64)(unsafe.Add(a, uint32(aK)+8)) = dn
	*(*int32)(unsafe.Add(a, uint32(aK))) = base.F64_lt(G, float64(0))
	if uint64(dn) < 4294967296 {
		goto bU
	}
	bX = 2
bV:
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = bX
	bY = bW
	goto bT
bU:
	bX = 1
	goto bV
aK:
	e8 = Fn3696(m, b1, b0)
	a = m.M
	w = e8
	goto aL
c:
	P = r
	bd = dz<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(H)) | -2251799813685248
	goto x
ar:
	if base.F64_ge(H, float64(0)) == 0 {
		goto bW
	}
	if base.F64_lt(H, float64(4.294967296e+09)) != 0 {
		goto c
	}
bW:
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = g
	if base.F64_ge(H, float64(2.251799813685248e+15)) == 0 {
		goto Z
	}
	if base.F64_lt(H, float64(2.251804108652544e+15)) == 0 {
		goto Z
	}
	b5 = base.I32_trunc_sat_f64_u(base.F64_add(H, float64(-2.251799813685248e+15)))
bX:
	dE = base.I64_extend_i32_u(b5) | -2212217395085312
	P = dE
	bd = dE
	goto x
as:
	dC = 9221120237041090560
	goto at
Z:
	fb = 0
	b3 = Fn3674(m, fb, 4)
	a = m.M
	fc = *(*int32)(unsafe.Add(a, _consts[3]))
	aM = b3 + fc
	dD = base.I64_trunc_sat_f64_u(base.F64_abs(H))
	*(*int64)(unsafe.Add(a, uint32(aM)+8)) = dD
	*(*int32)(unsafe.Add(a, uint32(aM))) = base.F64_lt(H, float64(0))
	if uint64(dD) < 4294967296 {
		goto bY
	}
	b4 = 2
bZ:
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = b4
	b5 = b3
	goto bX
bY:
	b4 = 1
	goto bZ
d:
	S = o
	be = dF<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(I)) | -2251799813685248
	goto y
au:
	if base.F64_ge(I, float64(0)) == 0 {
		goto b0
	}
	if base.F64_lt(I, float64(4.294967296e+09)) != 0 {
		goto d
	}
b0:
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = g
	if base.F64_ge(I, float64(2.251799813685248e+15)) == 0 {
		goto aa
	}
	if base.F64_lt(I, float64(2.251804108652544e+15)) == 0 {
		goto aa
	}
	b8 = base.I32_trunc_sat_f64_u(base.F64_add(I, float64(-2.251799813685248e+15)))
b1:
	dK = base.I64_extend_i32_u(b8) | -2212217395085312
	S = dK
	be = dK
	goto y
av:
	dI = 9221120237041090560
	goto aw
aa:
	fd = 0
	b6 = Fn3674(m, fd, 4)
	a = m.M
	fe = *(*int32)(unsafe.Add(a, _consts[3]))
	aN = b6 + fe
	dJ = base.I64_trunc_sat_f64_u(base.F64_abs(I))
	*(*int64)(unsafe.Add(a, uint32(aN)+8)) = dJ
	*(*int32)(unsafe.Add(a, uint32(aN))) = base.F64_lt(I, float64(0))
	if uint64(dJ) < 4294967296 {
		goto b2
	}
	b7 = 2
b3:
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = b7
	b8 = b6
	goto b1
b2:
	b7 = 1
	goto b3
e:
	V = k
	bf = dL<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(J)) | -2251799813685248
	goto z
ax:
	if base.F64_ge(J, float64(0)) == 0 {
		goto b4
	}
	if base.F64_lt(J, float64(4.294967296e+09)) != 0 {
		goto e
	}
b4:
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = g
	if base.F64_ge(J, float64(2.251799813685248e+15)) == 0 {
		goto ab
	}
	if base.F64_lt(J, float64(2.251804108652544e+15)) == 0 {
		goto ab
	}
	cb = base.I32_trunc_sat_f64_u(base.F64_add(J, float64(-2.251799813685248e+15)))
b5:
	dQ = base.I64_extend_i32_u(cb) | -2212217395085312
	V = dQ
	bf = dQ
	goto z
ay:
	dO = 9221120237041090560
	goto az
ab:
	ff = 0
	b9 = Fn3674(m, ff, 4)
	a = m.M
	fg = *(*int32)(unsafe.Add(a, _consts[3]))
	aO = b9 + fg
	dP = base.I64_trunc_sat_f64_u(base.F64_abs(J))
	*(*int64)(unsafe.Add(a, uint32(aO)+8)) = dP
	*(*int32)(unsafe.Add(a, uint32(aO))) = base.F64_lt(J, float64(0))
	if uint64(dP) < 4294967296 {
		goto b6
	}
	ca = 2
b7:
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = ca
	cb = b9
	goto b5
b6:
	ca = 1
	goto b7
f:
	Z = h
	bg = dR<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(K)) | -2251799813685248
	goto A
aA:
	if base.F64_ge(K, float64(0)) == 0 {
		goto b8
	}
	if base.F64_lt(K, float64(4.294967296e+09)) != 0 {
		goto f
	}
b8:
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = g
	if base.F64_ge(K, float64(2.251799813685248e+15)) == 0 {
		goto ac
	}
	if base.F64_lt(K, float64(2.251804108652544e+15)) == 0 {
		goto ac
	}
	ce = base.I32_trunc_sat_f64_u(base.F64_add(K, float64(-2.251799813685248e+15)))
b9:
	dW = base.I64_extend_i32_u(ce) | -2212217395085312
	Z = dW
	bg = dW
	goto A
aB:
	dU = 9221120237041090560
	goto aC
ac:
	fh = 0
	cc = Fn3674(m, fh, 4)
	a = m.M
	fi = *(*int32)(unsafe.Add(a, _consts[3]))
	aP = cc + fi
	dV = base.I64_trunc_sat_f64_u(base.F64_abs(K))
	*(*int64)(unsafe.Add(a, uint32(aP)+8)) = dV
	*(*int32)(unsafe.Add(a, uint32(aP))) = base.F64_lt(K, float64(0))
	if uint64(dV) < 4294967296 {
		goto ca
	}
	cd = 2
cb:
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = cd
	ce = cc
	goto b9
ca:
	cd = 1
	goto cb
g:
	aw = d
	bh = dX<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(L)) | -2251799813685248
	goto B
aD:
	if base.F64_ge(L, float64(0)) == 0 {
		goto cc
	}
	if base.F64_lt(L, float64(4.294967296e+09)) != 0 {
		goto g
	}
cc:
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = g
	if base.F64_ge(L, float64(2.251799813685248e+15)) == 0 {
		goto ad
	}
	if base.F64_lt(L, float64(2.251804108652544e+15)) == 0 {
		goto ad
	}
	ch = base.I32_trunc_sat_f64_u(base.F64_add(L, float64(-2.251799813685248e+15)))
cd:
	d2 = base.I64_extend_i32_u(ch) | -2212217395085312
	aw = d2
	bh = d2
	goto B
aE:
	d0 = 9221120237041090560
	goto aF
ad:
	fj = 0
	cf = Fn3674(m, fj, 4)
	a = m.M
	fk = *(*int32)(unsafe.Add(a, _consts[3]))
	aQ = cf + fk
	d1 = base.I64_trunc_sat_f64_u(base.F64_abs(L))
	*(*int64)(unsafe.Add(a, uint32(aQ)+8)) = d1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = base.F64_lt(L, float64(0))
	if uint64(d1) < 4294967296 {
		goto ce
	}
	cg = 2
cf:
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = cg
	ch = cf
	goto cd
ce:
	cg = 1
	goto cf
aI:
	fr = *(*int32)(unsafe.Add(a, uint32(b)+1148))
	if fr == 2 {
		goto al
	}
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = v
	ei = 195
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ei
	ej = 4684243340500140032
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ej
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ej
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ei
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = v
	Fn1509(m, b+656, b+88, b+72, b+56, b+40)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+3372)) = g
	gC = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gD
	Fn3692(m, b+24)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	goto v
am:
	ci = int32(gE)
	m.G0 = b
	cj = *(*int32)(unsafe.Add(a, uint32(ci+4)))
	aR = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = b + 588
	cl = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	if cl == 0 {
		goto ae
	}
	if ck == 0 {
		goto ae
	}
	fv = *(*int32)(unsafe.Add(a, uint32(aR)))
	if fv == ck {
		goto cg
	}
	aS = 0
ch:
	if aS != 0 {
		fw = *(*int32)(unsafe.Add(a, uint32(b)+3372))
		gF = *(*int64)(unsafe.Add(a, uint32(b)+3360))
		gG = *(*int64)(unsafe.Add(a, uint32(b)+3352))
		gH = *(*int64)(unsafe.Add(a, uint32(b)+3344))
		gI = *(*int64)(unsafe.Add(a, uint32(b)+3336))
		gJ = *(*int64)(unsafe.Add(a, uint32(b)+3328))
		gK = *(*int64)(unsafe.Add(a, uint32(b)+3320))
		gL = *(*int64)(unsafe.Add(a, uint32(b)+3312))
		gM = *(*int64)(unsafe.Add(a, uint32(b)+3304))
		gN = *(*int64)(unsafe.Add(a, uint32(b)+3296))
		gO = *(*int64)(unsafe.Add(a, uint32(b)+3288))
		gP = *(*int64)(unsafe.Add(a, uint32(b)+3280))
		gQ = *(*int64)(unsafe.Add(a, uint32(b)+3272))
		gR = *(*int64)(unsafe.Add(a, uint32(b)+3264))
		gS = *(*int64)(unsafe.Add(a, uint32(b)+3256))
		gT = *(*int64)(unsafe.Add(a, uint32(b)+3248))
		bj = aS
		h = gS
		d = gT
		k = gR
		o = gQ
		r = gP
		e = gO
		i = gN
		l = gM
		p = gL
		s = gK
		c = gJ
		f = gI
		j = gH
		n = gG
		q = gF
		ay = fw
		bk = cj
		goto af
	}
	Fn21(m, aR, cj)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	base.Wasm_trap_unreachable()
	for {
	}
cg:
	aS = cl
	goto ch
}
func Fn575(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ci, b, cj, ck, cl, cm, cn, co, E, cp, cq, cr, cs, F, af, d int32
	var ag, ah, G, w, ct, cu, cv, cw, q, cx, ai, x, aj, H, ak, r int32
	var al, y, cy, cz, cA, cB, cC, cD, z, cE, cF, cG, cH, cI, cJ, cK int32
	var am, I, A, J, cL, an, K, ao, j, k, L, cM, cN, cO, ap, cP int32
	var cQ, cR, cS, cT, cU, cV, cW, cX, cY, N, cZ, c0, c1, c2, c3, p int32
	var c4, e, aq, ar, c5, O, c6, as, at, au, l, av, P, c7, c8, c9 int32
	var aw, da, db, dc, dd, de, df, dg, Q, h, dh, di, dj, dk, R, dl int32
	var dm, dn, do, dp, ax, dq, dr, ds, S, dt, du, dv, dw, dx, dy, dz int32
	var dA, dB, ay, az, T, B, dC, dD, dE, s, C, aA, dF, aB, dG, U int32
	var dH, dI, dJ, V, dK, i, dL, dM, dN, W, dO, dP, dQ, dR, X, dS int32
	var dT, dU, Y, dV, dW, dX, dY, Z, dZ, d0, d1, d2, aa, d3, d4, d5 int32
	var ab, d6, d7, d8, d9, ea, ac, eb, ec, ed int32
	var c, t, aC, ee, ef, eg, eh, ei, D, ej, ek, el, em, en, aD, eo int64
	var aE, ep, eq, er, es, n, aF, aG, et, eu, ev, ew, ex, ey, aH, ez int64
	var eA, eB, eC, eD, eE, eF, eG, aI, aJ, eH, eI, eJ, eK, aK, eL, eM int64
	var eN, eO, eP, eQ, u, aL, eR, eS, eT, eU, o, eV, eW, eX, eY, eZ int64
	var e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, aM, aN int64
	var fe, aO, ff, fg, fh, fi, fj, fk, fl, fm, fn, aP, fo, fp, fq, fr int64
	var fs, ft, fu, fv, aQ, fw, fx, fy, fz, fA, fB, fC, fD, fE, ad, fF int64
	var fG, aR, fH, fI, fJ, fK, fL, fM, fN, aS, aT, fO, fP, aU, fQ, fR int64
	var fS, aV, aW, aX, aY, aZ, fT, fU, a0, fV, fW, a1, fX, fY, a2, fZ int64
	var f0, f1, f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, a3, a4, gc, gd int64
	var ge, gf, gg, gh, a5, a6, gi, gj, a7, gk, gl, gm, gn, gp, gq, gr int64
	var gs, gt, a8, gu, gv, gw, gx, gy, gz, gA, a9, ba, gB, gC, gD, gE int64
	var gF, gG, bb, bc, gH, gI, bd, gJ, gK, gL, gM, gN, be, gO, bf, bg int64
	var gP, gQ, gR, gS, bh, bi, gT, gU, gV, gW, gX, gY, bj, bk, gZ, g0 int64
	var bl, g1, g2, g3, g4, g5, bm, g6, bn, bo, g7, g8, g9, ha, bp, bq int64
	var hb, hc, hd, he, hf, hg, br, bs, hh, hi, bt, hj, hk, hl, hm, hn int64
	var bu, ho, bv, bw, hp, hq, hr, hs, ht, hu, bx, by, hv, hw, bz, hx int64
	var hy, hz, hA, hB, bA, hC, bB, bC, hD, hE, hF, hG, hH, hI, bD, bE int64
	var hJ, hK, hL, hM, bF, bG, hN, hO, hP, hQ, hR, hS, bH, bI, hT, hU int64
	var bJ, hV, bK, hW, hX, bL, hY, hZ, bM, h0, h1, bN, h2, h3, h4, h5 int64
	var h6, h7, h8, h9, ia, ib, bO, ic, id, bP, ie, ig, bQ, ih, ii, bR int64
	var ij, ik, il, im, in, bS, io, ip, bT, iq, ir, bU, bV, is, it, iu int64
	var iv, iw, ix, bW, bX, iy, iz, iA, iB, bY, bZ, iC, iD, b0, iE, iF int64
	var iG, iH, iI, iJ, b1, iK, b2, b3, iL, iM, iN, iO, iP, iQ, b4, b5 int64
	var iR, iS, iT, iU, iV, iW, iX, iY, b6, b7, iZ, i0, i1, i2 int64
	var i3, i4, ae, i5, i6, i7, b8, b9, ca, f, cb, cc, cd, ce, i8, i9 float64
	var ja, cf, jb, v, jc, jd, je, cg, jf, jg, jh, ji, jj, jk, jl, jm float64
	var jn, jo, jp, jq, jr, js, g, ch, jt, ju, jv, jw, jx, jy, jz, jA float64
	var jB, jC, jD, jE, jF, jG, jH, jI, jJ, jK, jL, jM, jN, jO, jP, jQ float64
	var jR, jS float64
	_, _, _ = cA, cH, dh
	ci = m.G0
	b = ci - 4880
	m.G0 = b
	if 33030144 <= uint32(b+2832) {
		goto y
	}
	cj = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(cj-(b+2832)) < 131073 {
		goto y
	}
	Fn1427(m, b+2832)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
y:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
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
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = c
	t = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	aC = t & 4294967295
	if aC != 72 {
		goto S
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	cl = *(*int32)(unsafe.Add(a, _consts[3]))
	i3 = *(*float64)(unsafe.Add(a, uint32(l4)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl+base.I32_trunc_sat_f64_u(i3))))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(cm)
	E = l0
z:
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = 1
	i4 = *(*float64)(unsafe.Add(a, uint32(E)))
	ae = base.F64_sub(float64(120), i4)
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = ae
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(D) != 72 {
		goto T
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = 1
	cp = *(*int32)(unsafe.Add(a, _consts[3]))
	i5 = *(*float64)(unsafe.Add(a, uint32(l2)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp+base.I32_trunc_sat_f64_u(i5))))
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = base.F64_convert_i32_u(cq)
	F = b + 2800
A:
	i6 = *(*float64)(unsafe.Add(a, uint32(F)))
	af = 0
	d = *(*int32)(unsafe.Add(a, _consts[3]))
	ag = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(ag<<1)+uint32(_consts[12]))))
	G = ag * 12
	w = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[13])))
	ct = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[14])))
	if uint32(ct) <= uint32(w) {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[13]))) = w + ah
	cu = *(*int32)(unsafe.Add(a, _consts[15]))
	cv = 72
	*(*uint8)(unsafe.Add(a, uint32(cu+int32(uint32(w)>>4)))) = uint8(cv)
	q = w
V:
	cx = 0
	ai = *(*int32)(unsafe.Add(a, _consts[3]))
	x = ai + q
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = cx
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = 4
	aj = q + 16
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(x))) = af
	base.MemoryFill(m, ai+aj, int32(0), int32(32))
	H = d + q
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(H))) = ak
	aD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aD
	eo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eo
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = base.F64_convert_i32_u(q)
	aE = aD & 4294967295
	if aE != 7 {
		z = ak
		goto g
	}
	i7 = *(*float64)(unsafe.Add(a, uint32(l0)))
	r = base.I32_trunc_sat_f64_u(i7)
	al = d + r
	y = int32(*(*uint16)(unsafe.Add(a, uint32(al)+6)))
	if y == 0 {
		z = r
		goto g
	}
	ep = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = eq
	cy = Fn1796(m, b+1856)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	if cy != 0 {
		z = r
		goto g
	}
	cA = 0
	cB = *(*int32)(unsafe.Add(a, _consts[3]))
	cC = *(*int32)(unsafe.Add(a, _consts[40]))
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(cB+cC+y*24)+22)))
	if cD == 0 {
		goto W
	}
	z = r
g:
	er = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = er
	es = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = es
	Fn1594(m, b+2816, b+1840)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	b8 = *(*float64)(unsafe.Add(a, uint32(b)+2816))
	cF = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(b8))))
	am = af
	I = z
	A = 65536
	b9 = b8
	J = cF
X:
	ca = base.F64_sub(ae, i6)
	cL = *(*int32)(unsafe.Add(a, _consts[41]))
	if J == 0 {
		ch = ca
		goto Y
	}
	an = d + I
	K = d + base.I32_trunc_sat_f64_u(b9)
	ao = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	j = am + d + 9
	f = ca
	k = 0
	L = d
Z:
	if A != 65536 {
		goto aa
	}
	cM = *(*int32)(unsafe.Add(a, uint32(K)))
	if uint32(cM) <= uint32(k) {
		goto h
	}
	cN = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if uint32(cN) <= uint32(k) {
		goto h
	}
	cO = *(*int32)(unsafe.Add(a, uint32(K)+4))
	n = *(*int64)(unsafe.Add(a, uint32(L+cO)))
	if n == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(n) {
		goto ab
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = n
i:
	et = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = eu
ac:
	cR = int32(*(*uint16)(unsafe.Add(a, uint32(an)+6)))
	if A == cR {
		goto d
	}
	if aE != 7 {
		goto ad
	}
	cS = *(*int32)(unsafe.Add(a, _consts[41]))
	if cS == cL {
		goto d
	}
ad:
	ev = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = ey
	Fn1877(m, b+2448, b+1824, b+1808)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	if 1 < uint64(aH+-1) {
		goto ae
	}
	cb = *(*float64)(unsafe.Add(a, uint32(b)+2448))
	cc = float64(0)
	if base.F64_gt(cb, cc)|base.F64_lt(cb, cc) == 1 {
		goto d
	}
	g = f
b:
	aB = k + 1
	if J != aB {
		j = j + 12
		f = g
		k = aB
		L = L + 8
		goto Z
	}
	ch = g
Y:
	dG = *(*int32)(unsafe.Add(a, uint32(H)))
	if dG != 0 {
		goto af
	}
	U = base.I32_wrap_i64(t)
	if U < 6 {
		goto j
	}
	jt = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.B2i32(U == 7)&base.B2i32(base.I32_trunc_sat_f64_u(jt) == 0) != 0 {
		goto j
	}
	if U|128 == 195 {
		goto j
	}
	a9 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = a9
	ba = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = ba
	gB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	gC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gC
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = gB
	Fn1765(m, b+2464, b+144, b+128)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	gD = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = gE
ag:
	bb = 4680688619407540224
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = bb
	bc = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = bc
	gH = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gI
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bc
	Fn1710(m, b+2464, b+112, b+96)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = bd
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = gJ
	if bd != 1 {
		goto B
	}
	if D != 1 {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = 1
	ju = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	jv = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = base.F64_add(ju, jv)
k:
	iX = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = iY
ah:
	b6 = 4684400295785005056
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = b6
	b7 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = b7
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i0
	*(*int64)(unsafe.Add(a, uint32(b))) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b7
	Fn1710(m, b+2464, b+16, b)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(l0))) = i2
ai:
	m.G0 = b + 4880
	return
a:
	return
S:
	ee = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = ef
	Fn2465(m, l0, b+1920)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	eg = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if eg == 1 {
		E = l0
		goto z
	}
	eh = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = ei
	Fn1523(m, b+2464, b+1904)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	E = b + 2464
	goto z
T:
	ej = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = ek
	Fn2465(m, b+2800, b+1888)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	el = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	if el == 1 {
		F = b + 2800
		goto A
	}
	em = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = en
	Fn1523(m, b+2464, b+1872)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	F = b + 2464
	goto A
U:
	cw = Fn3696(m, ah, 72)
	a = m.M
	q = cw
	goto V
W:
	cG = int32(*(*uint16)(unsafe.Add(a, uint32(al))))
	cH = 0
	cI = *(*int32)(unsafe.Add(a, _consts[3]))
	cJ = *(*int32)(unsafe.Add(a, _consts[40]))
	cK = *(*int32)(unsafe.Add(a, uint32(cI+cJ+y*24)+8))
	am = cK + 8
	I = r
	A = y
	b9 = ae
	J = cG
	goto X
h:
	aG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = aG
	goto i
aa:
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(j+-1))))
	if cP&4 == 0 {
		g = f
		goto b
	}
	aF = int64(*(*uint8)(unsafe.Add(a, uint32(j))))
	if aF == 5 {
		g = f
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = aF
	cQ = *(*int32)(unsafe.Add(a, uint32(j+-5)))
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = base.F64_convert_i32_u(cQ)
	goto ac
ab:
	if n&4398046511104 != 0 {
		ap = b + 2464
		*(*int64)(unsafe.Add(a, uint32(ap)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ap))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto i
d:
	eB = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = eG
	Fn3806(m, b+2704, b+1776, 84000, 1673720)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = aJ
	eH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	eI = *(*int64)(unsafe.Add(a, uint32(l3)))
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = eK
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = eI
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = eH
	Fn2464(m, b+2752, b+1760, b+1744, b+1728)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	if 1 < uint64(aK+-1) {
		goto aj
	}
	cd = *(*float64)(unsafe.Add(a, uint32(b)+2752))
	ce = float64(0)
	if base.F64_gt(cd, ce)|base.F64_lt(cd, ce) == 1 {
		goto C
	}
	g = f
	goto b
ae:
	if aH == 0 {
		g = f
		goto b
	}
	ez = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = eA
	cU = Fn3680(m, b+1792)
	a = m.M
	if cU == 0 {
		g = f
		goto b
	}
	goto d
C:
	eN = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = eO
	cY = Fn3786(m, b+1696, 90728, 8)
	a = m.M
	if cY != 0 {
		g = f
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if N == 72 {
		goto ak
	}
	if N != 7 {
		goto al
	}
	i8 = *(*float64)(unsafe.Add(a, uint32(l3)))
	if I != base.I32_trunc_sat_f64_u(i8) {
		goto c
	}
	cZ = int32(*(*uint16)(unsafe.Add(a, uint32(an)+6)))
	if A != cZ {
		goto c
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(j+-5)))
	i9 = *(*float64)(unsafe.Add(a, uint32(b)+2768))
	if c0 != base.I32_trunc_sat_f64_u(i9) {
		goto c
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+2776))
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if c1 != c2 {
		goto c
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(j+-1))))
	if c3&1 != 0 {
		goto c
	}
	eP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = eQ
	p = b + 2720
	c4 = m.G0
	e = c4 - 48
	m.G0 = e
	aq = *(*int32)(unsafe.Add(a, _consts[3]))
	ja = *(*float64)(unsafe.Add(a, uint32(b+1632)))
	ar = aq + base.I32_trunc_sat_f64_u(ja)
	c5 = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	O = aq + c5
	c6 = int32(*(*uint16)(unsafe.Add(a, uint32(ar)+6)))
	if c6 != 0 {
		goto am
	}
	as = O + k*20
	cf = *(*float64)(unsafe.Add(a, uint32(as)+8))
	u = int64(*(*uint8)(unsafe.Add(a, uint32(as)+17)))
	if u != 58 {
		goto an
	}
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = u
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = cf
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = u
	aL = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = aL
	*(*int64)(unsafe.Add(a, uint32(e))) = aL
	Fn3784(m, e+32, e)
	a = m.M
	eR = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(p))) = eS
D:
	m.G0 = e + 48
ao:
	fk = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = fl
	if aC != 72 {
		goto ap
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = 1
	jd = *(*float64)(unsafe.Add(a, uint32(l4)))
	de = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(jd))))
	*(*float64)(unsafe.Add(a, uint32(b)+2688)) = base.F64_convert_i32_u(de)
	Q = b + 2688
E:
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = 1
	je = *(*float64)(unsafe.Add(a, uint32(Q)))
	cg = base.F64_sub(float64(120), je)
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = cg
	h = *(*int32)(unsafe.Add(a, uint32(b)+2776))
	dh = base.B2i32(h != 72)
	if h != 72 {
		goto aq
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = 1
	jf = *(*float64)(unsafe.Add(a, uint32(b)+2768))
	di = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(jf))))
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = base.F64_convert_i32_u(di)
	R = b + 2656
F:
	jg = *(*float64)(unsafe.Add(a, uint32(R)))
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = base.F64_add(base.F64_sub(cg, jg), float64(-1))
	aQ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = aQ
	fw = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = fx
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = aQ
	fy = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = fy
	Fn574(m, b+2736, l1, b+1488, b+1472)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	if h != 72 {
		goto ar
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = 1
	jh = *(*float64)(unsafe.Add(a, uint32(b)+2768))
	dm = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(jh))))
	*(*float64)(unsafe.Add(a, uint32(b)+2720)) = base.F64_convert_i32_u(dm)
as:
	fD = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = fE
	ad = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	if base.I32_wrap_i64(ad) != 72 {
		goto at
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = 1
	ji = *(*float64)(unsafe.Add(a, uint32(b)+2736))
	do = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(ji))))
	*(*float64)(unsafe.Add(a, uint32(b)+2688)) = base.F64_convert_i32_u(do)
	ax = 1
au:
	fI = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	if fI != 1 {
		goto G
	}
	if ax == 0 {
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = 1
	jj = *(*float64)(unsafe.Add(a, uint32(b)+2704))
	jk = *(*float64)(unsafe.Add(a, uint32(b)+2688))
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = base.F64_add(jj, jk)
av:
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = 1
	jl = *(*float64)(unsafe.Add(a, uint32(b)+2672))
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = base.F64_add(jl, float64(2))
	S = b + 2656
H:
	jm = *(*float64)(unsafe.Add(a, uint32(S)))
	dt = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if dt == 0 {
		goto aw
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = aV
	Fn3806(m, b+2464, b+1344, 88560, 1179296)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = aX
	if h < 6 {
		goto l
	}
	jn = *(*float64)(unsafe.Add(a, uint32(b)+2768))
	if base.B2i32(h == 7)&base.B2i32(base.I32_trunc_sat_f64_u(jn) == 0) != 0 {
		goto l
	}
	if h|128 == 195 {
		goto l
	}
	aZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = aZ
	fT = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = fU
	a0 = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = aZ
	Fn1765(m, b+2640, b+1328, b+1312)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
ax:
	a1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = a1
	fX = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = fY
	a2 = 4680776030581948416
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = a1
	Fn1710(m, b+2624, b+1296, b+1280)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	if ad != 1 {
		goto I
	}
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	if fZ != 1 {
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = 1
	jo = *(*float64)(unsafe.Add(a, uint32(b)+2624))
	jp = *(*float64)(unsafe.Add(a, uint32(b)+2736))
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = base.F64_add(jo, jp)
ay:
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = f9
	Fn2464(m, b+2464, b+1232, b+1216, b+1200)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	ga = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = gb
az:
	gz = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = gA
	g = base.F64_sub(f, jm)
	goto b
aj:
	if aK == 0 {
		g = f
		goto b
	}
	eL = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = eM
	cX = Fn3680(m, b+1712)
	a = m.M
	if cX == 0 {
		g = f
		goto b
	}
	goto C
e:
	fi = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = fj
	goto ao
f:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = aN
	fe = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = fe
	if base.I32_wrap_i64(aN) != 0 {
		goto aA
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = base.F64_convert_i32_u(av)
	aO = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = aO
	ff = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = ff
	Fn2157(m, b+2688, b+1648, l)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
aA:
	fg = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = fh
	goto e
m:
	aM = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = aM
	goto f
c:
	e8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = fb
	Fn2471(m, b+2464, b+1616, b+1600)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	fc = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = fd
	goto e
al:
	if N&-129 != 67 {
		goto c
	}
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	if e1 != 1 {
		goto c
	}
	e2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = e5
	Fn1679(m, b+2464, b+1584, b+1568)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = e7
	goto e
ak:
	eU = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	if eU != 1 {
		goto c
	}
	v = *(*float64)(unsafe.Add(a, uint32(b)+2768))
	if base.F64_gt(v, float64(-1)) == 0 {
		goto J
	}
	if base.F64_lt(v, float64(4.294967296e+09)) == 0 {
		goto J
	}
	l = base.I32_trunc_sat_f64_u(v)
aB:
	if 2147483646 < uint32(l) {
		goto K
	}
	if base.F64_ne(v, base.F64_convert_i32_u(l)) != 0 {
		goto K
	}
	jc = *(*float64)(unsafe.Add(a, uint32(l3)))
	av = base.I32_trunc_sat_f64_u(jc)
	P = d + av
	c7 = *(*int32)(unsafe.Add(a, uint32(P)))
	if uint32(c7) <= uint32(l) {
		goto m
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if uint32(c8) <= uint32(l) {
		goto m
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	o = *(*int64)(unsafe.Add(a, uint32(d+c9+l<<3)))
	if o == 0 {
		goto m
	}
	if 18444492273895866367 < uint64(o) {
		goto aC
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = o
	goto f
am:
	at = k << 3
	eT = int64(*(*uint8)(unsafe.Add(a, uint32(O+k+at&-64))))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = eT
	jb = *(*float64)(unsafe.Add(a, uint32(O+at+k&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(p))) = jb
	goto D
an:
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = u
	*(*float64)(unsafe.Add(a, uint32(p))) = cf
	goto D
J:
	if base.F64_gt(v, float64(0)) != 0 {
		goto aD
	}
	au = 0
aE:
	l = au
	goto aB
aD:
	au = -1
	goto aE
K:
	eV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = eY
	Fn2471(m, b+2464, b+1680, b+1664)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = e0
	goto e
aC:
	if o&4398046511104 != 0 {
		aw = b + 2464
		*(*int64)(unsafe.Add(a, uint32(aw)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aw))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto f
ap:
	fm = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = fn
	Fn2465(m, b+2464, b+1552)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = aP
	fo = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = fo
	if aP == 1 {
		Q = b + 2688
		goto E
	}
	fp = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = fq
	Fn1523(m, b+2464, b+1536)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	Q = b + 2464
	goto E
aq:
	fr = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = fs
	Fn2465(m, b+2656, b+1520)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	ft = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	if ft == 1 {
		R = b + 2656
		goto F
	}
	fu = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = fv
	Fn1523(m, b+2464, b+1504)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	R = b + 2464
	goto F
ar:
	fz = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = fA
	Fn2465(m, b+2464, b+1456)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	fB = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = fC
	goto as
at:
	fF = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = fG
	Fn2465(m, b+2464, b+1440)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = aR
	fH = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = fH
	ax = base.B2i32(aR == 1)
	goto au
aF:
	aS = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = aS
	aT = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = aT
	fO = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = fP
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = aT
	Fn1974(m, b+2464, b+1392, b+1376)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = aU
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = fQ
	if aU == 1 {
		S = b + 2656
		goto H
	}
	fR = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = fS
	Fn1523(m, b+2464, b+1360)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	S = b + 2464
	goto H
G:
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = fM
	Fn1974(m, b+2672, b+1424, b+1408)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	fN = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	if fN != 1 {
		goto aF
	}
	goto av
aw:
	if h < 6 {
		goto n
	}
	jq = *(*float64)(unsafe.Add(a, uint32(b)+2768))
	if base.B2i32(h == 7)&base.B2i32(base.I32_trunc_sat_f64_u(jq) == 0) != 0 {
		goto n
	}
	if h|128 == 195 {
		goto n
	}
	a3 = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = a3
	a4 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = a4
	gc = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = gd
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = a4
	Fn1765(m, b+2464, b+1184, b+1168)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	ge = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = gf
aG:
	a5 = 4680776030581948416
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = a5
	a6 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = a6
	gi = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = gj
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = a6
	Fn1710(m, b+2464, b+1152, b+1136)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = a7
	gk = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = gk
	if ad != 1 {
		goto L
	}
	if a7 != 1 {
		goto L
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = 1
	jr = *(*float64)(unsafe.Add(a, uint32(b)+2672))
	js = *(*float64)(unsafe.Add(a, uint32(b)+2736))
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = base.F64_add(jr, js)
aH:
	ay = 72
	az = int32(*(*uint16)(unsafe.Add(a, uint32(ao<<1)+uint32(_consts[12]))))
	T = ao * 12
	B = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[13])))
	dC = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[14])))
	if uint32(dC) <= uint32(B) {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[13]))) = B + az
	dD = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*uint8)(unsafe.Add(a, uint32(dD+int32(uint32(B)>>4)))) = uint8(ay)
	s = B
aJ:
	C = d + s
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = s + 16
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(C))) = aA
	gs = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = gt
	Fn3768(m, s, aA, b+1088)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = base.F64_convert_i32_u(s)
	a8 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = a8
	gu = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = gw
	Fn1774(m, b+2464, b+1072, b+1056)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	gx = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = gy
	goto az
l:
	fV = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = fW
	goto ax
I:
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = f3
	Fn1974(m, b+2608, b+1264, b+1248)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	goto ay
n:
	gg = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = gh
	goto aG
L:
	gl = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = gp
	Fn1974(m, b+2464, b+1120, b+1104)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	gq = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = gr
	goto aH
aI:
	dE = Fn3696(m, az, ay)
	a = m.M
	s = dE
	goto aJ
af:
	i = base.I32_wrap_i64(t)
	if base.F64_gt(ch, float64(0)) == 0 {
		goto aK
	}
	if i < 6 {
		goto o
	}
	jx = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.B2i32(i == 7)&base.B2i32(base.I32_trunc_sat_f64_u(jx) == 0) != 0 {
		goto o
	}
	if i|128 == 195 {
		goto o
	}
	bh = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = bh
	bi = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = bi
	gT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	gU = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = gU
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = gT
	Fn1765(m, b+2464, b+432, b+416)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	gV = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = gW
aL:
	bj = 4680688619407540224
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = bj
	bk = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = bk
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = g0
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bk
	Fn1710(m, b+2464, b+400, b+384)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = bl
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = g1
	if bl != 1 {
		goto M
	}
	if D != 1 {
		goto M
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = 1
	jy = *(*float64)(unsafe.Add(a, uint32(b)+2752))
	jz = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(b)+2720)) = base.F64_add(jy, jz)
p:
	iw = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = ix
aM:
	bW = 4677078372977737728
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = bW
	bX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = bX
	iy = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = iz
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bX
	Fn1710(m, b+2464, b+304, b+288)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	iA = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = iB
	bY = 4677078372977737728
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = bY
	bZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bZ
	iC = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = iD
	Fn1660(m, b+2464, b+272, b+256)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = b0
	iE = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	if iF != 1 {
		goto N
	}
	if b0 != 1 {
		goto N
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = 1
	jQ = *(*float64)(unsafe.Add(a, uint32(b)+2688))
	jR = *(*float64)(unsafe.Add(a, uint32(b)+2672))
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = base.F64_add(jQ, jR)
q:
	iP = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = iQ
aN:
	b4 = 4684400295785005056
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = b4
	b5 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = b5
	iR = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = iS
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = b5
	Fn1710(m, b+2464, b+176, b+160)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	iT = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = iU
aO:
	iV = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(l0))) = iW
	goto ai
j:
	gF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = gG
	goto ag
B:
	gK = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gN
	Fn1974(m, b+2464, b+80, b+64)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = be
	gO = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = gO
	V = base.I32_wrap_i64(be)
	if V < 6 {
		goto k
	}
	jw = *(*float64)(unsafe.Add(a, uint32(b)+2752))
	if base.B2i32(V == 7)&base.B2i32(base.I32_trunc_sat_f64_u(jw) == 0) != 0 {
		goto k
	}
	if V|128 == 195 {
		goto k
	}
	bf = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = bf
	bg = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = bg
	gP = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gQ
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bg
	Fn1765(m, b+2464, b+48, b+32)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	gR = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = gS
	goto ah
aK:
	if i < 6 {
		goto r
	}
	jB = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.B2i32(i == 7)&base.B2i32(base.I32_trunc_sat_f64_u(jB) == 0) != 0 {
		goto r
	}
	if i|128 == 195 {
		goto r
	}
	bp = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = bp
	bq = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = bq
	hb = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	hc = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = hc
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = hb
	Fn1765(m, b+2464, b+1040, b+1024)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	hd = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = he
aP:
	br = 4680688619407540224
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = br
	bs = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = bs
	hh = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = hi
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bs
	Fn1710(m, b+2464, b+1008, b+992)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = bt
	hj = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = hj
	if bt != 1 {
		goto O
	}
	if D != 1 {
		goto O
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = 1
	jC = *(*float64)(unsafe.Add(a, uint32(b)+2752))
	jD = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(b)+2720)) = base.F64_add(jC, jD)
s:
	ht = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = hu
aQ:
	bx = 4684238942453628928
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = bx
	by = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = by
	hv = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = hw
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = by
	Fn1710(m, b+2464, b+912, b+896)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = bz
	hx = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = hx
	if t != 1 {
		goto P
	}
	if bz != 1 {
		goto P
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = 1
	jF = *(*float64)(unsafe.Add(a, uint32(b)+2688))
	jG = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = base.F64_add(jF, jG)
t:
	hH = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = hI
aR:
	bD = 4684399746029191168
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = bD
	bE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = bE
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = hK
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bE
	Fn1710(m, b+2464, b+816, b+800)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	hL = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = hM
	if i < 6 {
		goto u
	}
	jI = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.B2i32(i == 7)&base.B2i32(base.I32_trunc_sat_f64_u(jI) == 0) != 0 {
		goto u
	}
	if i|128 == 195 {
		goto u
	}
	bF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = bF
	bG = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = bG
	hN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	hO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = hO
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = hN
	Fn1765(m, b+2464, b+784, b+768)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	hP = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = hQ
aS:
	bH = 4684238942453628928
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = bH
	bI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bI
	hT = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = hU
	Fn1710(m, b+2464, b+752, b+736)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = bJ
	hV = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = hV
	Z = base.I32_wrap_i64(bJ)
	if Z < 6 {
		goto v
	}
	jJ = *(*float64)(unsafe.Add(a, uint32(b)+2608))
	if base.B2i32(Z == 7)&base.B2i32(base.I32_trunc_sat_f64_u(jJ) == 0) != 0 {
		goto v
	}
	if Z|128 == 195 {
		goto v
	}
	bK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = bK
	hW = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = hX
	bL = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bK
	Fn1765(m, b+2592, b+720, b+704)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
aT:
	bM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = bM
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = h1
	bN = 4684399746029191168
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bM
	Fn1710(m, b+2576, b+688, b+672)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = h5
	Fn1660(m, b+2560, b+656, b+640)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	if h6 != 1 {
		goto Q
	}
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	if h7 != 1 {
		goto Q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = 1
	jK = *(*float64)(unsafe.Add(a, uint32(b)+2640))
	jL = *(*float64)(unsafe.Add(a, uint32(b)+2560))
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = base.F64_add(jK, jL)
w:
	ie = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = ig
aU:
	bQ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = bQ
	ih = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ii
	bR = 4684238942453628928
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bQ
	Fn1710(m, b+2512, b+560, b+544)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	ij = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	if ij != 1 {
		goto R
	}
	if t != 1 {
		goto R
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = 1
	jN = *(*float64)(unsafe.Add(a, uint32(b)+2512))
	jO = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = base.F64_add(jN, jO)
x:
	iq = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = ir
aV:
	bU = 4684400295785005056
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = bU
	bV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = bV
	is = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = is
	it = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = it
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bV
	Fn1710(m, b+2464, b+464, b+448)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	iu = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = iv
	goto aO
o:
	gX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = gY
	goto aL
M:
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = g5
	Fn1974(m, b+2464, b+368, b+352)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = bm
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = g6
	W = base.I32_wrap_i64(bm)
	if W < 6 {
		goto p
	}
	jA = *(*float64)(unsafe.Add(a, uint32(b)+2720))
	if base.B2i32(W == 7)&base.B2i32(base.I32_trunc_sat_f64_u(jA) == 0) != 0 {
		goto p
	}
	if W|128 == 195 {
		goto p
	}
	bn = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = bn
	bo = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = bo
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = g8
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bo
	Fn1765(m, b+2464, b+336, b+320)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = ha
	goto aM
r:
	hf = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = hg
	goto aP
O:
	hk = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = hn
	Fn1974(m, b+2464, b+976, b+960)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = bu
	ho = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = ho
	X = base.I32_wrap_i64(bu)
	if X < 6 {
		goto s
	}
	jE = *(*float64)(unsafe.Add(a, uint32(b)+2720))
	if base.B2i32(X == 7)&base.B2i32(base.I32_trunc_sat_f64_u(jE) == 0) != 0 {
		goto s
	}
	if X|128 == 195 {
		goto s
	}
	bv = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = bv
	bw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = bw
	hp = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = hq
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bw
	Fn1765(m, b+2464, b+944, b+928)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	hr = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = hs
	goto aQ
P:
	hy = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = hB
	Fn1974(m, b+2464, b+880, b+864)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = bA
	hC = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = hC
	Y = base.I32_wrap_i64(bA)
	if Y < 6 {
		goto t
	}
	jH = *(*float64)(unsafe.Add(a, uint32(b)+2672))
	if base.B2i32(Y == 7)&base.B2i32(base.I32_trunc_sat_f64_u(jH) == 0) != 0 {
		goto t
	}
	if Y|128 == 195 {
		goto t
	}
	bB = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = bB
	bC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = bC
	hD = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = hE
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bC
	Fn1765(m, b+2464, b+848, b+832)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	hF = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = hG
	goto aR
u:
	hR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = hS
	goto aS
v:
	hY = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = hZ
	goto aT
Q:
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ib
	Fn1974(m, b+2544, b+624, b+608)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+2552))
	if aa < 6 {
		goto w
	}
	jM = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	if base.B2i32(aa == 7)&base.B2i32(base.I32_trunc_sat_f64_u(jM) == 0) != 0 {
		goto w
	}
	if aa|128 == 195 {
		goto w
	}
	bO = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = bO
	ic = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = id
	bP = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bO
	Fn1765(m, b+2528, b+592, b+576)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	goto aU
R:
	ik = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = il
	im = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = im
	in = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = in
	Fn1974(m, b+2496, b+528, b+512)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+2504))
	if ab < 6 {
		goto x
	}
	jP = *(*float64)(unsafe.Add(a, uint32(b)+2496))
	if base.B2i32(ab == 7)&base.B2i32(base.I32_trunc_sat_f64_u(jP) == 0) != 0 {
		goto x
	}
	if ab|128 == 195 {
		goto x
	}
	bS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = bS
	io = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ip
	bT = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bS
	Fn1765(m, b+2480, b+496, b+480)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	goto aV
N:
	iG = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = iJ
	Fn1974(m, b+2464, b+240, b+224)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = b1
	iK = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = iK
	ac = base.I32_wrap_i64(b1)
	if ac < 6 {
		goto q
	}
	jS = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	if base.B2i32(ac == 7)&base.B2i32(base.I32_trunc_sat_f64_u(jS) == 0) != 0 {
		goto q
	}
	if ac|128 == 195 {
		goto q
	}
	b2 = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = b2
	b3 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = b3
	iL = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = iM
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = b3
	Fn1765(m, b+2464, b+208, b+192)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	iN = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = iO
	goto aN
}
func Fn1733(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	OA = *(*float64)(unsafe.Add(a, _consts[71]))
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
	PJ = *(*float64)(unsafe.Add(a, _consts[72]))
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
	Fn1598(m, hx, po)
	a = m.M
	Gu = *(*int32)(unsafe.Add(a, _consts[3]))
	PK = *(*float64)(unsafe.Add(a, _consts[73]))
	Gv = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*uint8)(unsafe.Add(a, uint32(Gu+base.I32_trunc_sat_f64_u(PK)+Gv))) = uint8(Gr)
	uZ = 0
	*(*int64)(unsafe.Add(a, uint32(pm))) = uZ
	*(*int64)(unsafe.Add(a, uint32(pm)+8)) = uZ
	Gw = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = Gw + po
	m.G0 = hx + pn
	ew = pl
j:
	pv = b + 848
	GJ = 0
	GK = *(*int32)(unsafe.Add(a, _consts[74]))
	pw = GK + 1
	hA = *(*int32)(unsafe.Add(a, _consts[75]))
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
	GM = Fn3696(m, ac, 0)
	a = m.M
	cl = GM
k:
	pz = 2147483647
	if uint32(cl) < uint32(pz) {
		goto cT
	}
	hC = pz
cU:
	wr = *(*float64)(unsafe.Add(a, _consts[73]))
	if base.F64_eq(wr, float64(0)) != 0 {
		goto ap
	}
	GU = 0
	pA = *(*int32)(unsafe.Add(a, _consts[74]))
	if pA == GU {
		goto ap
	}
	pB = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryCopy(m, pB+hC, pB+base.I32_trunc_sat_f64_u(wr), pA)
ap:
	*(*int64)(unsafe.Add(a, _consts[76])) = 195
	GV = 0
	*(*float64)(unsafe.Add(a, _consts[73])) = base.F64_convert_i32_u(hC)
	*(*int32)(unsafe.Add(a, _consts[75])) = ac
cN:
	u2 = 0
	*(*int64)(unsafe.Add(a, uint32(pv)+8)) = u2
	*(*int64)(unsafe.Add(a, uint32(pv))) = u2
	GW = 0
	PN = *(*float64)(unsafe.Add(a, _consts[73]))
	GX = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(PN)+GX))) = uint8(j)
	pC = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = pC + 1
	pD = b + 848
	pE = pC + 3
	hD = *(*int32)(unsafe.Add(a, _consts[75]))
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
	GZ = Fn3696(m, ad, 0)
	a = m.M
	cm = GZ
l:
	pH = 2147483647
	if uint32(cm) < uint32(pH) {
		goto c1
	}
	hF = pH
c2:
	ws = *(*float64)(unsafe.Add(a, _consts[73]))
	if base.F64_eq(ws, float64(0)) != 0 {
		goto ar
	}
	G8 = 0
	pI = *(*int32)(unsafe.Add(a, _consts[74]))
	if pI == G8 {
		goto ar
	}
	pJ = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryCopy(m, pJ+hF, pJ+base.I32_trunc_sat_f64_u(ws), pI)
ar:
	*(*int64)(unsafe.Add(a, _consts[76])) = 195
	G9 = 0
	*(*float64)(unsafe.Add(a, _consts[73])) = base.F64_convert_i32_u(hF)
	*(*int32)(unsafe.Add(a, _consts[75])) = ad
cV:
	u3 = 0
	*(*int64)(unsafe.Add(a, uint32(pD)+8)) = u3
	*(*int64)(unsafe.Add(a, uint32(pD))) = u3
	Ha = 0
	pK = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = pK + 2
	PO = *(*float64)(unsafe.Add(a, _consts[73]))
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
	Hc = *(*int32)(unsafe.Add(a, _consts[74]))
	pP = Hc + 2
	hG = *(*int32)(unsafe.Add(a, _consts[75]))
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
	He = Fn3696(m, ae, 0)
	a = m.M
	cn = He
m:
	pS = 2147483647
	if uint32(cn) < uint32(pS) {
		goto dc
	}
	hI = pS
dd:
	wt = *(*float64)(unsafe.Add(a, _consts[73]))
	if base.F64_eq(wt, float64(0)) != 0 {
		goto au
	}
	Hm = 0
	pT = *(*int32)(unsafe.Add(a, _consts[74]))
	if pT == Hm {
		goto au
	}
	pU = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryCopy(m, pU+hI, pU+base.I32_trunc_sat_f64_u(wt), pT)
au:
	*(*int64)(unsafe.Add(a, _consts[76])) = 195
	Hn = 0
	*(*float64)(unsafe.Add(a, _consts[73])) = base.F64_convert_i32_u(hI)
	*(*int32)(unsafe.Add(a, _consts[75])) = ae
c6:
	u4 = 0
	*(*int64)(unsafe.Add(a, uint32(pO)+8)) = u4
	*(*int64)(unsafe.Add(a, uint32(pO))) = u4
	Ho = 0
	pV = *(*int32)(unsafe.Add(a, _consts[74]))
	hJ = pV + 2
	*(*int32)(unsafe.Add(a, _consts[74])) = hJ
	PP = *(*float64)(unsafe.Add(a, _consts[73]))
	*(*uint16)(unsafe.Add(a, uint32(pV+(c+base.I32_trunc_sat_f64_u(PP))))) = uint16(pN)
	if ew == Ho {
		goto de
	}
	pW = b + 848
	Hp = 0
	PQ = *(*float64)(unsafe.Add(a, _consts[71]))
	Hq = *(*int32)(unsafe.Add(a, uint32(hp+base.I32_trunc_sat_f64_u(PQ))+4))
	Hr = m.G0
	pX = 16
	hK = Hr - pX
	m.G0 = hK
	pY = 2
	Fn1598(m, hK, pY)
	a = m.M
	u5 = 0
	*(*int64)(unsafe.Add(a, uint32(pW))) = u5
	*(*int64)(unsafe.Add(a, uint32(pW)+8)) = u5
	pZ = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = pZ + pY
	Hs = *(*int32)(unsafe.Add(a, _consts[3]))
	PR = *(*float64)(unsafe.Add(a, _consts[73]))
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
	vO = 4676509925466177536
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = vO
	*(*int64)(unsafe.Add(a, uint32(b))) = vO
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = vN
	Fn1718(m, b, b)
	a = m.M
	NI = m.ExcPending
	if NI != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
df:
	Fn1733(m, b+848, hn, j)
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
	Fn1733(m, b+848, hj, 0)
	a = m.M
	FN = m.ExcPending
	if FN != 0 {
		goto b
	}
	Pz = *(*float64)(unsafe.Add(a, _consts[71]))
	oy = *(*int32)(unsafe.Add(a, uint32(c+hj*24+base.I32_trunc_sat_f64_u(Pz))+16))
	if oy != -1 {
		hj = oy
		goto dh
	}
	goto a
cF:
	Em = 0
	Pl = *(*float64)(unsafe.Add(a, _consts[77]))
	uI = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = uI
	uJ = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = uJ
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = uJ
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = uI
	nH = base.I32_trunc_sat_f64_u(Pl)
	Fn3779(m, b+848, nH, b+656)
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
	Pm = *(*float64)(unsafe.Add(a, _consts[71]))
	ed = *(*int32)(unsafe.Add(a, uint32(aB+base.I32_trunc_sat_f64_u(Pm))+12))
	if ed != -1 {
		goto dj
	}
	fp = base.F64_convert_i32_s(cd)
dk:
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 72
	Py = *(*float64)(unsafe.Add(a, _consts[77]))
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
	FK = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_s(FK)
	uS = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = uS
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = uS
	N7 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = N7
	Fn3771(m, ov, eo, b+448)
	a = m.M
	goto a
cE:
	mW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	C2 = 0
	Pc = *(*float64)(unsafe.Add(a, _consts[77]))
	uA = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = uA
	uB = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = uB
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = uB
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = uA
	mX = base.I32_trunc_sat_f64_u(Pc)
	Fn3779(m, b+848, mX, b+432)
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
	C5 = *(*int32)(unsafe.Add(a, _consts[74]))
	m1 = C5 + 1
	gL = *(*int32)(unsafe.Add(a, _consts[75]))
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
	C7 = Fn3696(m, R, 0)
	a = m.M
	b8 = C7
n:
	m4 = 2147483647
	if uint32(b8) < uint32(m4) {
		goto dv
	}
	gN = m4
dw:
	wg = *(*float64)(unsafe.Add(a, _consts[73]))
	if base.F64_eq(wg, float64(0)) != 0 {
		goto aA
	}
	Df = 0
	m5 = *(*int32)(unsafe.Add(a, _consts[74]))
	if m5 == Df {
		goto aA
	}
	m6 = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryCopy(m, m6+gN, m6+base.I32_trunc_sat_f64_u(wg), m5)
aA:
	*(*int64)(unsafe.Add(a, _consts[76])) = 195
	Dg = 0
	*(*float64)(unsafe.Add(a, _consts[73])) = base.F64_convert_i32_u(gN)
	*(*int32)(unsafe.Add(a, _consts[75])) = R
dp:
	uC = 0
	*(*int64)(unsafe.Add(a, uint32(m0)+8)) = uC
	*(*int64)(unsafe.Add(a, uint32(m0))) = uC
	Dh = 0
	Pd = *(*float64)(unsafe.Add(a, _consts[73]))
	Di = *(*int32)(unsafe.Add(a, _consts[74]))
	Dj = 26
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Pd)+Di))) = uint8(Dj)
	m7 = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = m7 + 1
	m8 = b + 848
	m9 = m7 + 2
	gO = *(*int32)(unsafe.Add(a, _consts[75]))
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
	Dl = Fn3696(m, S, 0)
	a = m.M
	b9 = Dl
o:
	nc = 2147483647
	if uint32(b9) < uint32(nc) {
		goto dD
	}
	gQ = nc
dE:
	wh = *(*float64)(unsafe.Add(a, _consts[73]))
	if base.F64_eq(wh, float64(0)) != 0 {
		goto aC
	}
	Dt = 0
	nd = *(*int32)(unsafe.Add(a, _consts[74]))
	if nd == Dt {
		goto aC
	}
	ne = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryCopy(m, ne+gQ, ne+base.I32_trunc_sat_f64_u(wh), nd)
aC:
	*(*int64)(unsafe.Add(a, _consts[76])) = 195
	Du = 0
	*(*float64)(unsafe.Add(a, _consts[73])) = base.F64_convert_i32_u(gQ)
	*(*int32)(unsafe.Add(a, _consts[75])) = S
dx:
	uD = 0
	*(*int64)(unsafe.Add(a, uint32(m8)+8)) = uD
	*(*int64)(unsafe.Add(a, uint32(m8))) = uD
	Dv = 0
	Pe = *(*float64)(unsafe.Add(a, _consts[73]))
	Dw = *(*int32)(unsafe.Add(a, _consts[74]))
	nf = 1
	Dx = mW & nf
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Pe)+Dw))) = uint8(Dx)
	ng = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = ng + nf
	nh = b + 848
	ni = ng + 2
	gR = *(*int32)(unsafe.Add(a, _consts[75]))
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
	Dz = Fn3696(m, T, 0)
	a = m.M
	ca = Dz
p:
	nl = 2147483647
	if uint32(ca) < uint32(nl) {
		goto dL
	}
	gT = nl
dM:
	wi = *(*float64)(unsafe.Add(a, _consts[73]))
	if base.F64_eq(wi, float64(0)) != 0 {
		goto aE
	}
	DH = 0
	nm = *(*int32)(unsafe.Add(a, _consts[74]))
	if nm == DH {
		goto aE
	}
	nn = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryCopy(m, nn+gT, nn+base.I32_trunc_sat_f64_u(wi), nm)
aE:
	*(*int64)(unsafe.Add(a, _consts[76])) = 195
	DI = 0
	*(*float64)(unsafe.Add(a, _consts[73])) = base.F64_convert_i32_u(gT)
	*(*int32)(unsafe.Add(a, _consts[75])) = T
dF:
	uE = 0
	*(*int64)(unsafe.Add(a, uint32(nh)+8)) = uE
	*(*int64)(unsafe.Add(a, uint32(nh))) = uE
	DJ = 0
	Pf = *(*float64)(unsafe.Add(a, _consts[73]))
	DK = *(*int32)(unsafe.Add(a, _consts[74]))
	gU = 1
	no = int32(uint32(mW)>>(uint(gU)%32)) & gU
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Pf)+DK))) = uint8(no)
	DL = *(*int32)(unsafe.Add(a, _consts[74]))
	np = DL + gU
	*(*int32)(unsafe.Add(a, _consts[74])) = np
	Pg = *(*float64)(unsafe.Add(a, _consts[78]))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_s(np)
	e6 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = e6
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = e6
	NR = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = NR
	d9 = b + 848
	nq = base.I32_trunc_sat_f64_u(Pg)
	Fn3779(m, d9, nq, b+416)
	a = m.M
	fn = base.F64_convert_i32_s(d5)
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = fn
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = e6
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = e6
	NS = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = NS
	Fn3779(m, d9, nq, b+400)
	a = m.M
	DM = *(*int32)(unsafe.Add(a, _consts[74]))
	nr = DM + 4
	gV = *(*int32)(unsafe.Add(a, _consts[75]))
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
	DO = Fn3696(m, U, 0)
	a = m.M
	cb = DO
q:
	nu = 2147483647
	if uint32(cb) < uint32(nu) {
		goto dT
	}
	gX = nu
dU:
	wj = *(*float64)(unsafe.Add(a, _consts[73]))
	if base.F64_eq(wj, float64(0)) != 0 {
		goto aG
	}
	DW = 0
	nv = *(*int32)(unsafe.Add(a, _consts[74]))
	if nv == DW {
		goto aG
	}
	nw = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryCopy(m, nw+gX, nw+base.I32_trunc_sat_f64_u(wj), nv)
aG:
	*(*int64)(unsafe.Add(a, _consts[76])) = 195
	DX = 0
	*(*float64)(unsafe.Add(a, _consts[73])) = base.F64_convert_i32_u(gX)
	*(*int32)(unsafe.Add(a, _consts[75])) = U
dN:
	uF = 0
	*(*int64)(unsafe.Add(a, uint32(d9)+8)) = uF
	*(*int64)(unsafe.Add(a, uint32(d9))) = uF
	DY = 0
	Ph = *(*float64)(unsafe.Add(a, _consts[73]))
	DZ = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Ph)+DZ))) = DY
	D0 = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = D0 + 4
	Pi = *(*float64)(unsafe.Add(a, _consts[71]))
	nx = *(*int32)(unsafe.Add(a, uint32(aB+base.I32_trunc_sat_f64_u(Pi))+12))
	if nx == -1 {
		goto dV
	}
	Fn1733(m, b+848, nx, no)
	a = m.M
	D1 = m.ExcPending
	if D1 != 0 {
		goto b
	}
dV:
	ny = b + 848
	D2 = 0
	D3 = *(*int32)(unsafe.Add(a, _consts[74]))
	nz = D3 + 1
	gY = *(*int32)(unsafe.Add(a, _consts[75]))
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
	D5 = Fn3696(m, V, 0)
	a = m.M
	cc = D5
r:
	nC = 2147483647
	if uint32(cc) < uint32(nC) {
		goto d2
	}
	g0 = nC
d3:
	wk = *(*float64)(unsafe.Add(a, _consts[73]))
	if base.F64_eq(wk, float64(0)) != 0 {
		goto aI
	}
	Ed = 0
	nD = *(*int32)(unsafe.Add(a, _consts[74]))
	if nD == Ed {
		goto aI
	}
	nE = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryCopy(m, nE+g0, nE+base.I32_trunc_sat_f64_u(wk), nD)
aI:
	*(*int64)(unsafe.Add(a, _consts[76])) = 195
	Ee = 0
	*(*float64)(unsafe.Add(a, _consts[73])) = base.F64_convert_i32_u(g0)
	*(*int32)(unsafe.Add(a, _consts[75])) = V
dW:
	uG = 0
	*(*int64)(unsafe.Add(a, uint32(ny)+8)) = uG
	*(*int64)(unsafe.Add(a, uint32(ny))) = uG
	Ef = 0
	Pj = *(*float64)(unsafe.Add(a, _consts[73]))
	Eg = *(*int32)(unsafe.Add(a, _consts[74]))
	Eh = 27
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Pj)+Eg))) = uint8(Eh)
	Ei = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = Ei + 1
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 72
	Pk = *(*float64)(unsafe.Add(a, _consts[77]))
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
	Ej = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_s(Ej)
	uH = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = uH
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = uH
	NT = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = NT
	Fn3771(m, nF, ec, b+336)
	a = m.M
	goto a
cD:
	l9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ma = b + 848
	BC = 0
	BD = *(*int32)(unsafe.Add(a, _consts[74]))
	mb = BD + 1
	gt = *(*int32)(unsafe.Add(a, _consts[75]))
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
	BF = Fn3696(m, K, 0)
	a = m.M
	b2 = BF
s:
	me = 2147483647
	if uint32(b2) < uint32(me) {
		goto ed
	}
	gv = me
ee:
	wa = *(*float64)(unsafe.Add(a, _consts[73]))
	if base.F64_eq(wa, float64(0)) != 0 {
		goto aL
	}
	BN = 0
	mf = *(*int32)(unsafe.Add(a, _consts[74]))
	if mf == BN {
		goto aL
	}
	mg = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryCopy(m, mg+gv, mg+base.I32_trunc_sat_f64_u(wa), mf)
aL:
	*(*int64)(unsafe.Add(a, _consts[76])) = 195
	BO = 0
	*(*float64)(unsafe.Add(a, _consts[73])) = base.F64_convert_i32_u(gv)
	*(*int32)(unsafe.Add(a, _consts[75])) = K
d7:
	uu = 0
	*(*int64)(unsafe.Add(a, uint32(ma)+8)) = uu
	*(*int64)(unsafe.Add(a, uint32(ma))) = uu
	BP = 0
	O5 = *(*float64)(unsafe.Add(a, _consts[73]))
	BQ = *(*int32)(unsafe.Add(a, _consts[74]))
	BR = 18
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(O5)+BQ))) = uint8(BR)
	mh = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = mh + 1
	mi = b + 848
	mj = mh + 3
	gw = *(*int32)(unsafe.Add(a, _consts[75]))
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
	BT = Fn3696(m, L, 0)
	a = m.M
	b3 = BT
t:
	mm = 2147483647
	if uint32(b3) < uint32(mm) {
		goto el
	}
	gy = mm
em:
	wb = *(*float64)(unsafe.Add(a, _consts[73]))
	if base.F64_eq(wb, float64(0)) != 0 {
		goto aN
	}
	B1 = 0
	mn = *(*int32)(unsafe.Add(a, _consts[74]))
	if mn == B1 {
		goto aN
	}
	mo = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryCopy(m, mo+gy, mo+base.I32_trunc_sat_f64_u(wb), mn)
aN:
	*(*int64)(unsafe.Add(a, _consts[76])) = 195
	B2 = 0
	*(*float64)(unsafe.Add(a, _consts[73])) = base.F64_convert_i32_u(gy)
	*(*int32)(unsafe.Add(a, _consts[75])) = L
ef:
	uv = 0
	*(*int64)(unsafe.Add(a, uint32(mi)+8)) = uv
	*(*int64)(unsafe.Add(a, uint32(mi))) = uv
	B3 = 0
	mp = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = mp + 2
	O6 = *(*float64)(unsafe.Add(a, _consts[73]))
	*(*uint16)(unsafe.Add(a, uint32(mp+(c+base.I32_trunc_sat_f64_u(O6))))) = uint16(l9)
	mq = b + 848
	B4 = *(*int32)(unsafe.Add(a, _consts[74]))
	mr = B4 + 1
	gz = *(*int32)(unsafe.Add(a, _consts[75]))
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
	B6 = Fn3696(m, N, 0)
	a = m.M
	b4 = B6
u:
	mu = 2147483647
	if uint32(b4) < uint32(mu) {
		goto et
	}
	gB = mu
eu:
	wc = *(*float64)(unsafe.Add(a, _consts[73]))
	if base.F64_eq(wc, float64(0)) != 0 {
		goto aP
	}
	Ce = 0
	mv = *(*int32)(unsafe.Add(a, _consts[74]))
	if mv == Ce {
		goto aP
	}
	mw = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryCopy(m, mw+gB, mw+base.I32_trunc_sat_f64_u(wc), mv)
aP:
	*(*int64)(unsafe.Add(a, _consts[76])) = 195
	Cf = 0
	*(*float64)(unsafe.Add(a, _consts[73])) = base.F64_convert_i32_u(gB)
	*(*int32)(unsafe.Add(a, _consts[75])) = N
en:
	uw = 0
	*(*int64)(unsafe.Add(a, uint32(mq)+8)) = uw
	*(*int64)(unsafe.Add(a, uint32(mq))) = uw
	Cg = 0
	O7 = *(*float64)(unsafe.Add(a, _consts[73]))
	Ch = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(O7)+Ch))) = uint8(j)
	Ci = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = Ci + 1
	O8 = *(*float64)(unsafe.Add(a, _consts[71]))
	mx = *(*int32)(unsafe.Add(a, uint32(aB+base.I32_trunc_sat_f64_u(O8))+12))
	if mx == -1 {
		goto ev
	}
	Fn1733(m, b+848, mx, j)
	a = m.M
	Cj = m.ExcPending
	if Cj != 0 {
		goto b
	}
ev:
	my = b + 848
	Ck = 0
	Cl = *(*int32)(unsafe.Add(a, _consts[74]))
	mz = Cl + 1
	gC = *(*int32)(unsafe.Add(a, _consts[75]))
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
	Cn = Fn3696(m, O, 0)
	a = m.M
	b5 = Cn
v:
	mC = 2147483647
	if uint32(b5) < uint32(mC) {
		goto eC
	}
	gE = mC
eD:
	wd = *(*float64)(unsafe.Add(a, _consts[73]))
	if base.F64_eq(wd, float64(0)) != 0 {
		goto aR
	}
	Cv = 0
	mD = *(*int32)(unsafe.Add(a, _consts[74]))
	if mD == Cv {
		goto aR
	}
	mE = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryCopy(m, mE+gE, mE+base.I32_trunc_sat_f64_u(wd), mD)
aR:
	*(*int64)(unsafe.Add(a, _consts[76])) = 195
	Cw = 0
	*(*float64)(unsafe.Add(a, _consts[73])) = base.F64_convert_i32_u(gE)
	*(*int32)(unsafe.Add(a, _consts[75])) = O
ew:
	ux = 0
	*(*int64)(unsafe.Add(a, uint32(my)+8)) = ux
	*(*int64)(unsafe.Add(a, uint32(my))) = ux
	Cx = 0
	O9 = *(*float64)(unsafe.Add(a, _consts[73]))
	Cy = *(*int32)(unsafe.Add(a, _consts[74]))
	Cz = 18
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(O9)+Cy))) = uint8(Cz)
	mF = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = mF + 1
	mG = b + 848
	mH = mF + 3
	gF = *(*int32)(unsafe.Add(a, _consts[75]))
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
	CB = Fn3696(m, P, 0)
	a = m.M
	b6 = CB
w:
	mK = 2147483647
	if uint32(b6) < uint32(mK) {
		goto eK
	}
	gH = mK
eL:
	we = *(*float64)(unsafe.Add(a, _consts[73]))
	if base.F64_eq(we, float64(0)) != 0 {
		goto aT
	}
	CJ = 0
	mL = *(*int32)(unsafe.Add(a, _consts[74]))
	if mL == CJ {
		goto aT
	}
	mM = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryCopy(m, mM+gH, mM+base.I32_trunc_sat_f64_u(we), mL)
aT:
	*(*int64)(unsafe.Add(a, _consts[76])) = 195
	CK = 0
	*(*float64)(unsafe.Add(a, _consts[73])) = base.F64_convert_i32_u(gH)
	*(*int32)(unsafe.Add(a, _consts[75])) = P
eE:
	uy = 0
	*(*int64)(unsafe.Add(a, uint32(mG)+8)) = uy
	*(*int64)(unsafe.Add(a, uint32(mG))) = uy
	CL = 0
	mN = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = mN + 2
	Pa = *(*float64)(unsafe.Add(a, _consts[73]))
	*(*uint16)(unsafe.Add(a, uint32(mN+(c+base.I32_trunc_sat_f64_u(Pa))))) = uint16(l9)
	mO = b + 848
	CM = *(*int32)(unsafe.Add(a, _consts[74]))
	mP = CM + 1
	gI = *(*int32)(unsafe.Add(a, _consts[75]))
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
	CO = Fn3696(m, Q, 0)
	a = m.M
	b7 = CO
x:
	mS = 2147483647
	if uint32(b7) < uint32(mS) {
		goto eS
	}
	gK = mS
eT:
	wf = *(*float64)(unsafe.Add(a, _consts[73]))
	if base.F64_eq(wf, float64(0)) != 0 {
		goto aV
	}
	CW = 0
	mT = *(*int32)(unsafe.Add(a, _consts[74]))
	if mT == CW {
		goto aV
	}
	mU = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryCopy(m, mU+gK, mU+base.I32_trunc_sat_f64_u(wf), mT)
aV:
	*(*int64)(unsafe.Add(a, _consts[76])) = 195
	CX = 0
	*(*float64)(unsafe.Add(a, _consts[73])) = base.F64_convert_i32_u(gK)
	*(*int32)(unsafe.Add(a, _consts[75])) = Q
eM:
	uz = 0
	*(*int64)(unsafe.Add(a, uint32(mO)+8)) = uz
	*(*int64)(unsafe.Add(a, uint32(mO))) = uz
	CY = 0
	Pb = *(*float64)(unsafe.Add(a, _consts[73]))
	CZ = *(*int32)(unsafe.Add(a, _consts[74]))
	mV = 1
	C0 = mV - j
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Pb)+CZ))) = uint8(C0)
	C1 = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = C1 + mV
	goto a
cC:
	dT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Ad = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if Ad != 1 {
		goto eU
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 72
	OW = *(*float64)(unsafe.Add(a, _consts[79]))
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
	OY = *(*float64)(unsafe.Add(a, _consts[71]))
	Aj = *(*int32)(unsafe.Add(a, uint32(aB+base.I32_trunc_sat_f64_u(OY))+8))
	lh = b + 848
	Ak = *(*int32)(unsafe.Add(a, _consts[74]))
	li = Ak + 1
	gb = *(*int32)(unsafe.Add(a, _consts[75]))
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
	Am = Fn3696(m, F, 0)
	a = m.M
	bW = Am
y:
	ll = 2147483647
	if uint32(bW) < uint32(ll) {
		goto e5
	}
	gd = ll
e6:
	v4 = *(*float64)(unsafe.Add(a, _consts[73]))
	if base.F64_eq(v4, float64(0)) != 0 {
		goto aY
	}
	Au = 0
	lm = *(*int32)(unsafe.Add(a, _consts[74]))
	if lm == Au {
		goto aY
	}
	ln = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryCopy(m, ln+gd, ln+base.I32_trunc_sat_f64_u(v4), lm)
aY:
	*(*int64)(unsafe.Add(a, _consts[76])) = 195
	Av = 0
	*(*float64)(unsafe.Add(a, _consts[73])) = base.F64_convert_i32_u(gd)
	*(*int32)(unsafe.Add(a, _consts[75])) = F
eZ:
	uo = 0
	*(*int64)(unsafe.Add(a, uint32(lh)+8)) = uo
	*(*int64)(unsafe.Add(a, uint32(lh))) = uo
	Aw = 0
	OZ = *(*float64)(unsafe.Add(a, _consts[73]))
	Ax = *(*int32)(unsafe.Add(a, _consts[74]))
	if Aj != 0 {
		goto e7
	}
	lo = 21
e8:
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(OZ)+Ax))) = uint8(lo)
	Ay = 0
	Az = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = Az + 1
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
	AB = *(*int32)(unsafe.Add(a, _consts[74]))
	lt = AB + 2
	gf = *(*int32)(unsafe.Add(a, _consts[75]))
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
	AD = Fn3696(m, G, 0)
	a = m.M
	bX = AD
z:
	lw = 2147483647
	if uint32(bX) < uint32(lw) {
		goto fk
	}
	gh = lw
fl:
	v5 = *(*float64)(unsafe.Add(a, _consts[73]))
	if base.F64_eq(v5, float64(0)) != 0 {
		goto a0
	}
	AL = 0
	lx = *(*int32)(unsafe.Add(a, _consts[74]))
	if lx == AL {
		goto a0
	}
	ly = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryCopy(m, ly+gh, ly+base.I32_trunc_sat_f64_u(v5), lx)
a0:
	*(*int64)(unsafe.Add(a, _consts[76])) = 195
	AM = 0
	*(*float64)(unsafe.Add(a, _consts[73])) = base.F64_convert_i32_u(gh)
	*(*int32)(unsafe.Add(a, _consts[75])) = G
fe:
	up = 0
	*(*int64)(unsafe.Add(a, uint32(ls)+8)) = up
	*(*int64)(unsafe.Add(a, uint32(ls))) = up
	AN = 0
	lz = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = lz + 2
	O0 = *(*float64)(unsafe.Add(a, _consts[73]))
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
	AU = *(*int32)(unsafe.Add(a, _consts[74]))
	lG = AU + 2
	gi = *(*int32)(unsafe.Add(a, _consts[75]))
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
	AW = Fn3696(m, H, 0)
	a = m.M
	bZ = AW
A:
	lJ = 2147483647
	if uint32(bZ) < uint32(lJ) {
		goto fy
	}
	gk = lJ
fz:
	v6 = *(*float64)(unsafe.Add(a, _consts[73]))
	if base.F64_eq(v6, float64(0)) != 0 {
		goto a4
	}
	A4 = 0
	lK = *(*int32)(unsafe.Add(a, _consts[74]))
	if lK == A4 {
		goto a4
	}
	lL = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryCopy(m, lL+gk, lL+base.I32_trunc_sat_f64_u(v6), lK)
a4:
	*(*int64)(unsafe.Add(a, _consts[76])) = 195
	A5 = 0
	*(*float64)(unsafe.Add(a, _consts[73])) = base.F64_convert_i32_u(gk)
	*(*int32)(unsafe.Add(a, _consts[75])) = H
fs:
	ur = 0
	*(*int64)(unsafe.Add(a, uint32(lF)+8)) = ur
	*(*int64)(unsafe.Add(a, uint32(lF))) = ur
	A6 = 0
	lM = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = lM + 2
	O2 = *(*float64)(unsafe.Add(a, _consts[73]))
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
	Fn3798(m, b+848, b+256, b+240)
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
	zY = *(*int32)(unsafe.Add(a, _consts[74]))
	k7 = zY + 1
	f7 = *(*int32)(unsafe.Add(a, _consts[75]))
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
	z0 = Fn3696(m, E, 0)
	a = m.M
	bV = z0
B:
	la = 2147483647
	if uint32(bV) < uint32(la) {
		goto fL
	}
	f9 = la
fM:
	v3 = *(*float64)(unsafe.Add(a, _consts[73]))
	if base.F64_eq(v3, float64(0)) != 0 {
		goto a7
	}
	z8 = 0
	lb = *(*int32)(unsafe.Add(a, _consts[74]))
	if lb == z8 {
		goto a7
	}
	lc = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryCopy(m, lc+f9, lc+base.I32_trunc_sat_f64_u(v3), lb)
a7:
	*(*int64)(unsafe.Add(a, _consts[76])) = 195
	z9 = 0
	*(*float64)(unsafe.Add(a, _consts[73])) = base.F64_convert_i32_u(f9)
	*(*int32)(unsafe.Add(a, _consts[75])) = E
fF:
	um = 0
	*(*int64)(unsafe.Add(a, uint32(k6)+8)) = um
	*(*int64)(unsafe.Add(a, uint32(k6))) = um
	Aa = 0
	OV = *(*float64)(unsafe.Add(a, _consts[73]))
	Ab = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(OV)+Ab))) = uint8(k5)
	Ac = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = Ac + 1
	goto a
cA:
	kV = b + 848
	zG = 0
	zH = *(*int32)(unsafe.Add(a, _consts[74]))
	kW = zH + 1
	f4 = *(*int32)(unsafe.Add(a, _consts[75]))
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
	zJ = Fn3696(m, D, 0)
	a = m.M
	bU = zJ
C:
	kZ = 2147483647
	if uint32(bU) < uint32(kZ) {
		goto fT
	}
	f6 = kZ
fU:
	v1 = *(*float64)(unsafe.Add(a, _consts[73]))
	if base.F64_eq(v1, float64(0)) != 0 {
		goto a9
	}
	zR = 0
	k0 = *(*int32)(unsafe.Add(a, _consts[74]))
	if k0 == zR {
		goto a9
	}
	k1 = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryCopy(m, k1+f6, k1+base.I32_trunc_sat_f64_u(v1), k0)
a9:
	*(*int64)(unsafe.Add(a, _consts[76])) = 195
	zS = 0
	*(*float64)(unsafe.Add(a, _consts[73])) = base.F64_convert_i32_u(f6)
	*(*int32)(unsafe.Add(a, _consts[75])) = D
fN:
	ul = 0
	*(*int64)(unsafe.Add(a, uint32(kV)+8)) = ul
	*(*int64)(unsafe.Add(a, uint32(kV))) = ul
	zT = 0
	OU = *(*float64)(unsafe.Add(a, _consts[73]))
	zU = *(*int32)(unsafe.Add(a, _consts[74]))
	zV = 6
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(OU)+zU))) = uint8(zV)
	zW = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = zW + 1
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
	OO = *(*float64)(unsafe.Add(a, _consts[72]))
	dL = base.I32_trunc_sat_f64_u(OO)
D:
	kn = dI + dH
	yR = *(*int32)(unsafe.Add(a, uint32(c+dL+kn<<3+-4)))
	if 255 < yR {
		goto fX
	}
	ko = b + 848
	yS = 0
	yT = *(*int32)(unsafe.Add(a, _consts[74]))
	kp = yT + 1
	fS = *(*int32)(unsafe.Add(a, _consts[75]))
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
	yV = Fn3696(m, A, 0)
	a = m.M
	bQ = yV
E:
	ks = 2147483647
	if uint32(bQ) < uint32(ks) {
		goto f4
	}
	fU = ks
f5:
	vW = *(*float64)(unsafe.Add(a, _consts[73]))
	if base.F64_eq(vW, float64(0)) != 0 {
		goto bb
	}
	y3 = 0
	kt = *(*int32)(unsafe.Add(a, _consts[74]))
	if kt == y3 {
		goto bb
	}
	ku = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryCopy(m, ku+fU, ku+base.I32_trunc_sat_f64_u(vW), kt)
bb:
	*(*int64)(unsafe.Add(a, _consts[76])) = 195
	y4 = 0
	*(*float64)(unsafe.Add(a, _consts[73])) = base.F64_convert_i32_u(fU)
	*(*int32)(unsafe.Add(a, _consts[75])) = A
fY:
	ui = 0
	*(*int64)(unsafe.Add(a, uint32(ko)+8)) = ui
	*(*int64)(unsafe.Add(a, uint32(ko))) = ui
	y5 = 0
	OP = *(*float64)(unsafe.Add(a, _consts[73]))
	y6 = *(*int32)(unsafe.Add(a, _consts[74]))
	y7 = 4
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(OP)+y6))) = uint8(y7)
	kv = *(*int32)(unsafe.Add(a, _consts[74]))
	fV = kv + 1
	*(*int32)(unsafe.Add(a, _consts[74])) = fV
	kw = b + 848
	kx = kv + 33
	fW = *(*int32)(unsafe.Add(a, _consts[75]))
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
	y9 = Fn3696(m, B, 0)
	a = m.M
	bR = y9
F:
	kA = 2147483647
	if uint32(bR) < uint32(kA) {
		goto gc
	}
	fY = kA
gd:
	vX = *(*float64)(unsafe.Add(a, _consts[73]))
	if base.F64_eq(vX, float64(0)) != 0 {
		goto bd
	}
	zh = 0
	kB = *(*int32)(unsafe.Add(a, _consts[74]))
	if kB == zh {
		goto bd
	}
	kC = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryCopy(m, kC+fY, kC+base.I32_trunc_sat_f64_u(vX), kB)
bd:
	*(*int64)(unsafe.Add(a, _consts[76])) = 195
	zi = 0
	*(*float64)(unsafe.Add(a, _consts[73])) = base.F64_convert_i32_u(fY)
	*(*int32)(unsafe.Add(a, _consts[75])) = B
f6:
	uj = 0
	*(*int64)(unsafe.Add(a, uint32(kw)+8)) = uj
	*(*int64)(unsafe.Add(a, uint32(kw))) = uj
	zj = 0
	OQ = *(*float64)(unsafe.Add(a, _consts[73]))
	dO = c + base.I32_trunc_sat_f64_u(OQ) + fV
	e4 = 0
	*(*int64)(unsafe.Add(a, uint32(dO)+24)) = e4
	*(*int64)(unsafe.Add(a, uint32(dO)+16)) = e4
	*(*int64)(unsafe.Add(a, uint32(dO)+8)) = e4
	*(*int64)(unsafe.Add(a, uint32(dO))) = e4
	zk = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = zk + 32
	if dI < 1 {
		goto a
	}
	OR = *(*float64)(unsafe.Add(a, _consts[72]))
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
	OS = *(*float64)(unsafe.Add(a, _consts[73]))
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
	vY = *(*float64)(unsafe.Add(a, _consts[72]))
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
	wV = *(*int32)(unsafe.Add(a, _consts[74]))
	jg = wV + 1
	fs = *(*int32)(unsafe.Add(a, _consts[75]))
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
	wX = Fn3696(m, t, 0)
	a = m.M
	bJ = wX
G:
	jj = 2147483647
	if uint32(bJ) < uint32(jj) {
		goto gv
	}
	fu = jj
gw:
	vP = *(*float64)(unsafe.Add(a, _consts[73]))
	if base.F64_eq(vP, float64(0)) != 0 {
		goto bf
	}
	w5 = 0
	jk = *(*int32)(unsafe.Add(a, _consts[74]))
	if jk == w5 {
		goto bf
	}
	jl = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryCopy(m, jl+fu, jl+base.I32_trunc_sat_f64_u(vP), jk)
bf:
	*(*int64)(unsafe.Add(a, _consts[76])) = 195
	w6 = 0
	*(*float64)(unsafe.Add(a, _consts[73])) = base.F64_convert_i32_u(fu)
	*(*int32)(unsafe.Add(a, _consts[75])) = t
gp:
	t8 = 0
	*(*int64)(unsafe.Add(a, uint32(jf)+8)) = t8
	*(*int64)(unsafe.Add(a, uint32(jf))) = t8
	w7 = 0
	OB = *(*float64)(unsafe.Add(a, _consts[73]))
	w8 = *(*int32)(unsafe.Add(a, _consts[74]))
	jm = 1
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(OB)+w8))) = uint8(jm)
	jn = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = jn + jm
	jo = b + 848
	jp = jn + 2
	fv = *(*int32)(unsafe.Add(a, _consts[75]))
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
	xa = Fn3696(m, u, 0)
	a = m.M
	bK = xa
H:
	js = 2147483647
	if uint32(bK) < uint32(js) {
		goto gD
	}
	fx = js
gE:
	vQ = *(*float64)(unsafe.Add(a, _consts[73]))
	if base.F64_eq(vQ, float64(0)) != 0 {
		goto bh
	}
	xi = 0
	jt = *(*int32)(unsafe.Add(a, _consts[74]))
	if jt == xi {
		goto bh
	}
	ju = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryCopy(m, ju+fx, ju+base.I32_trunc_sat_f64_u(vQ), jt)
bh:
	*(*int64)(unsafe.Add(a, _consts[76])) = 195
	xj = 0
	*(*float64)(unsafe.Add(a, _consts[73])) = base.F64_convert_i32_u(fx)
	*(*int32)(unsafe.Add(a, _consts[75])) = u
gx:
	t9 = 0
	*(*int64)(unsafe.Add(a, uint32(jo)+8)) = t9
	*(*int64)(unsafe.Add(a, uint32(jo))) = t9
	xk = 0
	OC = *(*float64)(unsafe.Add(a, _consts[73]))
	xl = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(OC)+xl))) = uint8(bI)
	xm = *(*int32)(unsafe.Add(a, _consts[74]))
	fK = xm + 1
bi:
	*(*int32)(unsafe.Add(a, _consts[74])) = fK
	goto a
gn:
	if 65535 < uint32(bI) {
		goto gF
	}
	jv = b + 848
	xn = 0
	xo = *(*int32)(unsafe.Add(a, _consts[74]))
	jw = xo + 1
	fy = *(*int32)(unsafe.Add(a, _consts[75]))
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
	xq = Fn3696(m, v, 0)
	a = m.M
	bL = xq
I:
	jz = 2147483647
	if uint32(bL) < uint32(jz) {
		goto gM
	}
	fA = jz
gN:
	vR = *(*float64)(unsafe.Add(a, _consts[73]))
	if base.F64_eq(vR, float64(0)) != 0 {
		goto bk
	}
	xy = 0
	jA = *(*int32)(unsafe.Add(a, _consts[74]))
	if jA == xy {
		goto bk
	}
	jB = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryCopy(m, jB+fA, jB+base.I32_trunc_sat_f64_u(vR), jA)
bk:
	*(*int64)(unsafe.Add(a, _consts[76])) = 195
	xz = 0
	*(*float64)(unsafe.Add(a, _consts[73])) = base.F64_convert_i32_u(fA)
	*(*int32)(unsafe.Add(a, _consts[75])) = v
gG:
	ua = 0
	*(*int64)(unsafe.Add(a, uint32(jv)+8)) = ua
	*(*int64)(unsafe.Add(a, uint32(jv))) = ua
	xA = 0
	OD = *(*float64)(unsafe.Add(a, _consts[73]))
	xB = *(*int32)(unsafe.Add(a, _consts[74]))
	xC = 2
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(OD)+xB))) = uint8(xC)
	jC = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = jC + 1
	jD = b + 848
	jE = jC + 3
	fB = *(*int32)(unsafe.Add(a, _consts[75]))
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
	xE = Fn3696(m, w, 0)
	a = m.M
	bM = xE
J:
	jH = 2147483647
	if uint32(bM) < uint32(jH) {
		goto gU
	}
	fD = jH
gV:
	vS = *(*float64)(unsafe.Add(a, _consts[73]))
	if base.F64_eq(vS, float64(0)) != 0 {
		goto bm
	}
	xM = 0
	jI = *(*int32)(unsafe.Add(a, _consts[74]))
	if jI == xM {
		goto bm
	}
	jJ = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryCopy(m, jJ+fD, jJ+base.I32_trunc_sat_f64_u(vS), jI)
bm:
	*(*int64)(unsafe.Add(a, _consts[76])) = 195
	xN = 0
	*(*float64)(unsafe.Add(a, _consts[73])) = base.F64_convert_i32_u(fD)
	*(*int32)(unsafe.Add(a, _consts[75])) = w
gO:
	ub = 0
	*(*int64)(unsafe.Add(a, uint32(jD)+8)) = ub
	*(*int64)(unsafe.Add(a, uint32(jD))) = ub
	xO = 0
	OE = *(*float64)(unsafe.Add(a, _consts[73]))
	jK = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*uint16)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(OE)+jK))) = uint16(bI)
	fK = jK + 2
	goto bi
be:
	wW = Fn3683(m, cH)
	a = m.M
	jh = wW
	goto gs
gq:
	cH = base.F64_convert_i32_s(fs)
	goto gr
gu:
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(t+7)>>3))+uint32(_consts[80]))))
	dB = int32(*(*uint16)(unsafe.Add(a, uint32(ji<<1)+uint32(_consts[12]))))
	ft = ji * 12
	aC = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[13])))
	wY = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[14])))
	if uint32(wY) <= uint32(aC) {
		goto gW
	}
	*(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[13]))) = aC + dB
	wZ = 0
	w0 = *(*int32)(unsafe.Add(a, _consts[15]))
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
	w4 = Fn3696(m, dB, 0)
	a = m.M
	bJ = w4
	goto G
gv:
	fu = bJ
	goto gw
bg:
	w9 = Fn3683(m, cI)
	a = m.M
	jq = w9
	goto gA
gy:
	cI = base.F64_convert_i32_s(fv)
	goto gz
gC:
	jr = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(u+7)>>3))+uint32(_consts[80]))))
	dC = int32(*(*uint16)(unsafe.Add(a, uint32(jr<<1)+uint32(_consts[12]))))
	fw = jr * 12
	aD = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[13])))
	xb = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[14])))
	if uint32(xb) <= uint32(aD) {
		goto gX
	}
	*(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[13]))) = aD + dC
	xc = 0
	xd = *(*int32)(unsafe.Add(a, _consts[15]))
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
	xh = Fn3696(m, dC, 0)
	a = m.M
	bK = xh
	goto H
gD:
	fx = bK
	goto gE
gF:
	jL = b + 848
	xP = 0
	xQ = *(*int32)(unsafe.Add(a, _consts[74]))
	jM = xQ + 1
	fE = *(*int32)(unsafe.Add(a, _consts[75]))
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
	xS = Fn3696(m, x, 0)
	a = m.M
	bN = xS
K:
	jP = 2147483647
	if uint32(bN) < uint32(jP) {
		goto g4
	}
	fG = jP
g5:
	vT = *(*float64)(unsafe.Add(a, _consts[73]))
	if base.F64_eq(vT, float64(0)) != 0 {
		goto bo
	}
	x0 = 0
	jQ = *(*int32)(unsafe.Add(a, _consts[74]))
	if jQ == x0 {
		goto bo
	}
	jR = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryCopy(m, jR+fG, jR+base.I32_trunc_sat_f64_u(vT), jQ)
bo:
	*(*int64)(unsafe.Add(a, _consts[76])) = 195
	x1 = 0
	*(*float64)(unsafe.Add(a, _consts[73])) = base.F64_convert_i32_u(fG)
	*(*int32)(unsafe.Add(a, _consts[75])) = x
gY:
	uc = 0
	*(*int64)(unsafe.Add(a, uint32(jL)+8)) = uc
	*(*int64)(unsafe.Add(a, uint32(jL))) = uc
	x2 = 0
	OF = *(*float64)(unsafe.Add(a, _consts[73]))
	x3 = *(*int32)(unsafe.Add(a, _consts[74]))
	x4 = 29
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(OF)+x3))) = uint8(x4)
	jS = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = jS + 1
	jT = b + 848
	jU = jS + 5
	fH = *(*int32)(unsafe.Add(a, _consts[75]))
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
	x6 = Fn3696(m, y, 0)
	a = m.M
	bO = x6
L:
	jX = 2147483647
	if uint32(bO) < uint32(jX) {
		goto hc
	}
	fJ = jX
hd:
	vU = *(*float64)(unsafe.Add(a, _consts[73]))
	if base.F64_eq(vU, float64(0)) != 0 {
		goto bq
	}
	ye = 0
	jY = *(*int32)(unsafe.Add(a, _consts[74]))
	if jY == ye {
		goto bq
	}
	jZ = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryCopy(m, jZ+fJ, jZ+base.I32_trunc_sat_f64_u(vU), jY)
bq:
	*(*int64)(unsafe.Add(a, _consts[76])) = 195
	yf = 0
	*(*float64)(unsafe.Add(a, _consts[73])) = base.F64_convert_i32_u(fJ)
	*(*int32)(unsafe.Add(a, _consts[75])) = y
g6:
	ud = 0
	*(*int64)(unsafe.Add(a, uint32(jT)+8)) = ud
	*(*int64)(unsafe.Add(a, uint32(jT))) = ud
	yg = 0
	OG = *(*float64)(unsafe.Add(a, _consts[73]))
	yh = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(OG)+yh))) = bI
	yi = *(*int32)(unsafe.Add(a, _consts[74]))
	fK = yi + 4
	goto bi
bj:
	xp = Fn3683(m, cJ)
	a = m.M
	jx = xp
	goto gJ
gH:
	cJ = base.F64_convert_i32_s(fy)
	goto gI
gL:
	jy = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(v+7)>>3))+uint32(_consts[80]))))
	dD = int32(*(*uint16)(unsafe.Add(a, uint32(jy<<1)+uint32(_consts[12]))))
	fz = jy * 12
	aE = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[13])))
	xr = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[14])))
	if uint32(xr) <= uint32(aE) {
		goto he
	}
	*(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[13]))) = aE + dD
	xs = 0
	xt = *(*int32)(unsafe.Add(a, _consts[15]))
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
	xx = Fn3696(m, dD, 0)
	a = m.M
	bL = xx
	goto I
gM:
	fA = bL
	goto gN
bl:
	xD = Fn3683(m, cK)
	a = m.M
	jF = xD
	goto gR
gP:
	cK = base.F64_convert_i32_s(fB)
	goto gQ
gT:
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(w+7)>>3))+uint32(_consts[80]))))
	dE = int32(*(*uint16)(unsafe.Add(a, uint32(jG<<1)+uint32(_consts[12]))))
	fC = jG * 12
	aF = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[13])))
	xF = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[14])))
	if uint32(xF) <= uint32(aF) {
		goto hf
	}
	*(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[13]))) = aF + dE
	xG = 0
	xH = *(*int32)(unsafe.Add(a, _consts[15]))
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
	xL = Fn3696(m, dE, 0)
	a = m.M
	bM = xL
	goto J
gU:
	fD = bM
	goto gV
bn:
	xR = Fn3683(m, cL)
	a = m.M
	jN = xR
	goto g1
gZ:
	cL = base.F64_convert_i32_s(fE)
	goto g0
g3:
	jO = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(x+7)>>3))+uint32(_consts[80]))))
	dF = int32(*(*uint16)(unsafe.Add(a, uint32(jO<<1)+uint32(_consts[12]))))
	fF = jO * 12
	aG = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[13])))
	xT = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[14])))
	if uint32(xT) <= uint32(aG) {
		goto hg
	}
	*(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[13]))) = aG + dF
	xU = 0
	xV = *(*int32)(unsafe.Add(a, _consts[15]))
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
	xZ = Fn3696(m, dF, 0)
	a = m.M
	bN = xZ
	goto K
g4:
	fG = bN
	goto g5
bp:
	x5 = Fn3683(m, cM)
	a = m.M
	jV = x5
	goto g9
g7:
	cM = base.F64_convert_i32_s(fH)
	goto g8
hb:
	jW = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(y+7)>>3))+uint32(_consts[80]))))
	dG = int32(*(*uint16)(unsafe.Add(a, uint32(jW<<1)+uint32(_consts[12]))))
	fI = jW * 12
	aH = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[13])))
	x7 = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[14])))
	if uint32(x7) <= uint32(aH) {
		goto hh
	}
	*(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[13]))) = aH + dG
	x8 = 0
	x9 = *(*int32)(unsafe.Add(a, _consts[15]))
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
	yd = Fn3696(m, dG, 0)
	a = m.M
	bO = yd
	goto L
hc:
	fJ = bO
	goto hd
fW:
	OI = *(*float64)(unsafe.Add(a, _consts[72]))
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
	Fn1598(m, fP, ke)
	a = m.M
	yG = *(*int32)(unsafe.Add(a, _consts[3]))
	OJ = *(*float64)(unsafe.Add(a, _consts[73]))
	yH = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*uint8)(unsafe.Add(a, uint32(yG+base.I32_trunc_sat_f64_u(OJ)+yH))) = uint8(yD)
	uf = 0
	*(*int64)(unsafe.Add(a, uint32(kc))) = uf
	*(*int64)(unsafe.Add(a, uint32(kc)+8)) = uf
	yI = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = yI + ke
	m.G0 = fP + kd
	kf = b + 848
	yJ = 0
	OK = *(*float64)(unsafe.Add(a, _consts[72]))
	yK = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(OK)+fO)))
	yL = m.G0
	kg = 16
	fQ = yL - kg
	m.G0 = fQ
	kh = 2
	Fn1598(m, fQ, kh)
	a = m.M
	ug = 0
	*(*int64)(unsafe.Add(a, uint32(kf))) = ug
	*(*int64)(unsafe.Add(a, uint32(kf)+8)) = ug
	ki = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = ki + kh
	yM = *(*int32)(unsafe.Add(a, _consts[3]))
	OL = *(*float64)(unsafe.Add(a, _consts[73]))
	*(*uint16)(unsafe.Add(a, uint32(ki+(yM+base.I32_trunc_sat_f64_u(OL))))) = uint16(yK)
	m.G0 = fQ + kg
	kj = b + 848
	yN = 0
	OM = *(*float64)(unsafe.Add(a, _consts[72]))
	yO = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(OM)+j9)))
	yP = m.G0
	kk = 16
	fR = yP - kk
	m.G0 = fR
	kl = 2
	Fn1598(m, fR, kl)
	a = m.M
	uh = 0
	*(*int64)(unsafe.Add(a, uint32(kj))) = uh
	*(*int64)(unsafe.Add(a, uint32(kj)+8)) = uh
	km = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = km + kl
	yQ = *(*int32)(unsafe.Add(a, _consts[3]))
	ON = *(*float64)(unsafe.Add(a, _consts[73]))
	*(*uint16)(unsafe.Add(a, uint32(km+(yQ+base.I32_trunc_sat_f64_u(ON))))) = uint16(yO)
	m.G0 = fR + kk
	goto a
fV:
	j0 = b + 848
	yj = 0
	yk = *(*int32)(unsafe.Add(a, _consts[74]))
	j1 = yk + 1
	fL = *(*int32)(unsafe.Add(a, _consts[75]))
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
	ym = Fn3696(m, z, 0)
	a = m.M
	bP = ym
M:
	j4 = 2147483647
	if uint32(bP) < uint32(j4) {
		goto ho
	}
	fN = j4
hp:
	vV = *(*float64)(unsafe.Add(a, _consts[73]))
	if base.F64_eq(vV, float64(0)) != 0 {
		goto bs
	}
	yu = 0
	j5 = *(*int32)(unsafe.Add(a, _consts[74]))
	if j5 == yu {
		goto bs
	}
	j6 = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryCopy(m, j6+fN, j6+base.I32_trunc_sat_f64_u(vV), j5)
bs:
	*(*int64)(unsafe.Add(a, _consts[76])) = 195
	yv = 0
	*(*float64)(unsafe.Add(a, _consts[73])) = base.F64_convert_i32_u(fN)
	*(*int32)(unsafe.Add(a, _consts[75])) = z
hi:
	ue = 0
	*(*int64)(unsafe.Add(a, uint32(j0)+8)) = ue
	*(*int64)(unsafe.Add(a, uint32(j0))) = ue
	yw = 0
	OH = *(*float64)(unsafe.Add(a, _consts[73]))
	yx = *(*int32)(unsafe.Add(a, _consts[74]))
	yy = 28
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(OH)+yx))) = uint8(yy)
	yz = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = yz + 1
	goto a
br:
	yl = Fn3683(m, cN)
	a = m.M
	j2 = yl
	goto hl
hj:
	cN = base.F64_convert_i32_s(fL)
	goto hk
hn:
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(z+7)>>3))+uint32(_consts[80]))))
	dJ = int32(*(*uint16)(unsafe.Add(a, uint32(j3<<1)+uint32(_consts[12]))))
	fM = j3 * 12
	aI = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[13])))
	yn = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[14])))
	if uint32(yn) <= uint32(aI) {
		goto hq
	}
	*(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[13]))) = aI + dJ
	yo = 0
	yp = *(*int32)(unsafe.Add(a, _consts[15]))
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
	yt = Fn3696(m, dJ, 0)
	a = m.M
	bP = yt
	goto M
ho:
	fN = bP
	goto hp
fX:
	kO = b + 848
	zp = 0
	zq = *(*int32)(unsafe.Add(a, _consts[74]))
	kP = zq + 1
	f1 = *(*int32)(unsafe.Add(a, _consts[75]))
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
	zs = Fn3696(m, C, 0)
	a = m.M
	bT = zs
N:
	kS = 2147483647
	if uint32(bT) < uint32(kS) {
		goto hx
	}
	f3 = kS
hy:
	v0 = *(*float64)(unsafe.Add(a, _consts[73]))
	if base.F64_eq(v0, float64(0)) != 0 {
		goto bu
	}
	zA = 0
	kT = *(*int32)(unsafe.Add(a, _consts[74]))
	if kT == zA {
		goto bu
	}
	kU = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryCopy(m, kU+f3, kU+base.I32_trunc_sat_f64_u(v0), kT)
bu:
	*(*int64)(unsafe.Add(a, _consts[76])) = 195
	zB = 0
	*(*float64)(unsafe.Add(a, _consts[73])) = base.F64_convert_i32_u(f3)
	*(*int32)(unsafe.Add(a, _consts[75])) = C
hr:
	uk = 0
	*(*int64)(unsafe.Add(a, uint32(kO)+8)) = uk
	*(*int64)(unsafe.Add(a, uint32(kO))) = uk
	zC = 0
	OT = *(*float64)(unsafe.Add(a, _consts[73]))
	zD = *(*int32)(unsafe.Add(a, _consts[74]))
	zE = 5
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(OT)+zD))) = uint8(zE)
	zF = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = zF + 1
	Fn1732(m, b+848, dH, dI)
	a = m.M
	goto a
ba:
	yU = Fn3683(m, cO)
	a = m.M
	kq = yU
	goto f1
fZ:
	cO = base.F64_convert_i32_s(fS)
	goto f0
f3:
	kr = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(A+7)>>3))+uint32(_consts[80]))))
	dM = int32(*(*uint16)(unsafe.Add(a, uint32(kr<<1)+uint32(_consts[12]))))
	fT = kr * 12
	aJ = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[13])))
	yW = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[14])))
	if uint32(yW) <= uint32(aJ) {
		goto hz
	}
	*(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[13]))) = aJ + dM
	yX = 0
	yY = *(*int32)(unsafe.Add(a, _consts[15]))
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
	y2 = Fn3696(m, dM, 0)
	a = m.M
	bQ = y2
	goto E
f4:
	fU = bQ
	goto f5
bc:
	y8 = Fn3683(m, cP)
	a = m.M
	ky = y8
	goto f9
f7:
	cP = base.F64_convert_i32_s(fW)
	goto f8
gb:
	kz = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(B+7)>>3))+uint32(_consts[80]))))
	dN = int32(*(*uint16)(unsafe.Add(a, uint32(kz<<1)+uint32(_consts[12]))))
	fX = kz * 12
	aK = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[13])))
	za = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[14])))
	if uint32(za) <= uint32(aK) {
		goto hA
	}
	*(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[13]))) = aK + dN
	zb = 0
	zc = *(*int32)(unsafe.Add(a, _consts[15]))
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
	zg = Fn3696(m, dN, 0)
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
	zr = Fn3683(m, cQ)
	a = m.M
	kQ = zr
	goto hu
hs:
	cQ = base.F64_convert_i32_s(f1)
	goto ht
hw:
	kR = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(C+7)>>3))+uint32(_consts[80]))))
	dQ = int32(*(*uint16)(unsafe.Add(a, uint32(kR<<1)+uint32(_consts[12]))))
	f2 = kR * 12
	aL = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[13])))
	zt = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[14])))
	if uint32(zt) <= uint32(aL) {
		goto hB
	}
	*(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[13]))) = aL + dQ
	zu = 0
	zv = *(*int32)(unsafe.Add(a, _consts[15]))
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
	zz = Fn3696(m, dQ, 0)
	a = m.M
	bT = zz
	goto N
hx:
	f3 = bT
	goto hy
a8:
	zI = Fn3683(m, cR)
	a = m.M
	kX = zI
	goto fQ
fO:
	cR = base.F64_convert_i32_s(f4)
	goto fP
fS:
	kY = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(D+7)>>3))+uint32(_consts[80]))))
	dR = int32(*(*uint16)(unsafe.Add(a, uint32(kY<<1)+uint32(_consts[12]))))
	f5 = kY * 12
	aM = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[13])))
	zK = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[14])))
	if uint32(zK) <= uint32(aM) {
		goto hC
	}
	*(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[13]))) = aM + dR
	zL = 0
	zM = *(*int32)(unsafe.Add(a, _consts[15]))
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
	zQ = Fn3696(m, dR, 0)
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
	zZ = Fn3683(m, cS)
	a = m.M
	k8 = zZ
	goto fI
fG:
	cS = base.F64_convert_i32_s(f7)
	goto fH
fK:
	k9 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(E+7)>>3))+uint32(_consts[80]))))
	dS = int32(*(*uint16)(unsafe.Add(a, uint32(k9<<1)+uint32(_consts[12]))))
	f8 = k9 * 12
	aN = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[13])))
	z1 = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[14])))
	if uint32(z1) <= uint32(aN) {
		goto hH
	}
	*(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[13]))) = aN + dS
	z2 = 0
	z3 = *(*int32)(unsafe.Add(a, _consts[15]))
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
	z7 = Fn3696(m, dS, 0)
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
	Bb = *(*int32)(unsafe.Add(a, _consts[74]))
	lQ = Bb + 1
	gm = *(*int32)(unsafe.Add(a, _consts[75]))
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
	Bd = Fn3696(m, I, 0)
	a = m.M
	b0 = Bd
O:
	lT = 2147483647
	if uint32(b0) < uint32(lT) {
		goto hO
	}
	gp = lT
hP:
	v8 = *(*float64)(unsafe.Add(a, _consts[73]))
	if base.F64_eq(v8, float64(0)) != 0 {
		goto bw
	}
	Bl = 0
	lU = *(*int32)(unsafe.Add(a, _consts[74]))
	if lU == Bl {
		goto bw
	}
	lV = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryCopy(m, lV+gp, lV+base.I32_trunc_sat_f64_u(v8), lU)
bw:
	*(*int64)(unsafe.Add(a, _consts[76])) = 195
	Bm = 0
	*(*float64)(unsafe.Add(a, _consts[73])) = base.F64_convert_i32_u(gp)
	*(*int32)(unsafe.Add(a, _consts[75])) = I
hI:
	us = 0
	*(*int64)(unsafe.Add(a, uint32(lP)+8)) = us
	*(*int64)(unsafe.Add(a, uint32(lP))) = us
	Bn = 0
	O3 = *(*float64)(unsafe.Add(a, _consts[73]))
	Bo = *(*int32)(unsafe.Add(a, _consts[74]))
	if A9 != 0 {
		goto hQ
	}
	lW = 20
hR:
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(O3)+Bo))) = uint8(lW)
	Bp = 0
	lX = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = lX + 1
	lY = b + 848
	lZ = lX + 3
	gq = *(*int32)(unsafe.Add(a, _consts[75]))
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
	Br = Fn3696(m, J, 0)
	a = m.M
	b1 = Br
P:
	l5 = 2147483647
	if uint32(b1) < uint32(l5) {
		goto hY
	}
	gs = l5
hZ:
	v9 = *(*float64)(unsafe.Add(a, _consts[73]))
	if base.F64_eq(v9, float64(0)) != 0 {
		goto by
	}
	Bz = 0
	l6 = *(*int32)(unsafe.Add(a, _consts[74]))
	if l6 == Bz {
		goto by
	}
	l7 = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryCopy(m, l7+gs, l7+base.I32_trunc_sat_f64_u(v9), l6)
by:
	*(*int64)(unsafe.Add(a, _consts[76])) = 195
	BA = 0
	*(*float64)(unsafe.Add(a, _consts[73])) = base.F64_convert_i32_u(gs)
	*(*int32)(unsafe.Add(a, _consts[75])) = J
hS:
	ut = 0
	*(*int64)(unsafe.Add(a, uint32(lY)+8)) = ut
	*(*int64)(unsafe.Add(a, uint32(lY))) = ut
	BB = 0
	l8 = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = l8 + 2
	O4 = *(*float64)(unsafe.Add(a, _consts[73]))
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
	Fn1759(m, b+848, b+320, b+304)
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
	Al = Fn3683(m, cT)
	a = m.M
	lj = Al
	goto e2
e0:
	cT = base.F64_convert_i32_s(gb)
	goto e1
e4:
	lk = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(F+7)>>3))+uint32(_consts[80]))))
	dU = int32(*(*uint16)(unsafe.Add(a, uint32(lk<<1)+uint32(_consts[12]))))
	gc = lk * 12
	aP = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[13])))
	An = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[14])))
	if uint32(An) <= uint32(aP) {
		goto h0
	}
	*(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[13]))) = aP + dU
	Ao = 0
	Ap = *(*int32)(unsafe.Add(a, _consts[15]))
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
	At = Fn3696(m, dU, 0)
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
	AC = Fn3683(m, cU)
	a = m.M
	lu = AC
	goto fh
ff:
	cU = base.F64_convert_i32_s(gf)
	goto fg
fj:
	lv = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(G+7)>>3))+uint32(_consts[80]))))
	dV = int32(*(*uint16)(unsafe.Add(a, uint32(lv<<1)+uint32(_consts[12]))))
	gg = lv * 12
	aR = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[13])))
	AE = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[14])))
	if uint32(AE) <= uint32(aR) {
		goto h1
	}
	*(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[13]))) = aR + dV
	AF = 0
	AG = *(*int32)(unsafe.Add(a, _consts[15]))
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
	AK = Fn3696(m, dV, 0)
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
	Fn1759(m, b+848, b+288, b+272)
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
	AV = Fn3683(m, cV)
	a = m.M
	lH = AV
	goto fv
ft:
	cV = base.F64_convert_i32_s(gi)
	goto fu
fx:
	lI = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(H+7)>>3))+uint32(_consts[80]))))
	dW = int32(*(*uint16)(unsafe.Add(a, uint32(lI<<1)+uint32(_consts[12]))))
	gj = lI * 12
	aT = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[13])))
	AX = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[14])))
	if uint32(AX) <= uint32(aT) {
		goto h6
	}
	*(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[13]))) = aT + dW
	AY = 0
	AZ = *(*int32)(unsafe.Add(a, _consts[15]))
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
	A3 = Fn3696(m, dW, 0)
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
	Bc = Fn3683(m, cW)
	a = m.M
	lR = Bc
	goto hL
hJ:
	cW = base.F64_convert_i32_s(gm)
	goto hK
hN:
	lS = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(I+7)>>3))+uint32(_consts[80]))))
	dX = int32(*(*uint16)(unsafe.Add(a, uint32(lS<<1)+uint32(_consts[12]))))
	gn = lS * 12
	aU = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[13])))
	Be = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[14])))
	if uint32(Be) <= uint32(aU) {
		goto h7
	}
	*(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[13]))) = aU + dX
	Bf = 0
	Bg = *(*int32)(unsafe.Add(a, _consts[15]))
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
	Bk = Fn3696(m, dX, 0)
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
	Bq = Fn3683(m, cX)
	a = m.M
	l3 = Bq
	goto hV
hT:
	cX = base.F64_convert_i32_s(gq)
	goto hU
hX:
	l4 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(J+7)>>3))+uint32(_consts[80]))))
	dY = int32(*(*uint16)(unsafe.Add(a, uint32(l4<<1)+uint32(_consts[12]))))
	gr = l4 * 12
	aV = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[13])))
	Bs = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[14])))
	if uint32(Bs) <= uint32(aV) {
		goto h8
	}
	*(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[13]))) = aV + dY
	Bt = 0
	Bu = *(*int32)(unsafe.Add(a, _consts[15]))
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
	By = Fn3696(m, dY, 0)
	a = m.M
	b1 = By
	goto P
hY:
	gs = b1
	goto hZ
aK:
	BE = Fn3683(m, cY)
	a = m.M
	mc = BE
	goto ea
d8:
	cY = base.F64_convert_i32_s(gt)
	goto d9
ec:
	md = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(K+7)>>3))+uint32(_consts[80]))))
	dZ = int32(*(*uint16)(unsafe.Add(a, uint32(md<<1)+uint32(_consts[12]))))
	gu = md * 12
	aW = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[13])))
	BG = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[14])))
	if uint32(BG) <= uint32(aW) {
		goto h9
	}
	*(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[13]))) = aW + dZ
	BH = 0
	BI = *(*int32)(unsafe.Add(a, _consts[15]))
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
	BM = Fn3696(m, dZ, 0)
	a = m.M
	b2 = BM
	goto s
ed:
	gv = b2
	goto ee
aM:
	BS = Fn3683(m, cZ)
	a = m.M
	mk = BS
	goto ei
eg:
	cZ = base.F64_convert_i32_s(gw)
	goto eh
ek:
	ml = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(L+7)>>3))+uint32(_consts[80]))))
	d0 = int32(*(*uint16)(unsafe.Add(a, uint32(ml<<1)+uint32(_consts[12]))))
	gx = ml * 12
	aX = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[13])))
	BU = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[14])))
	if uint32(BU) <= uint32(aX) {
		goto ia
	}
	*(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[13]))) = aX + d0
	BV = 0
	BW = *(*int32)(unsafe.Add(a, _consts[15]))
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
	B0 = Fn3696(m, d0, 0)
	a = m.M
	b3 = B0
	goto t
el:
	gy = b3
	goto em
aO:
	B5 = Fn3683(m, c0)
	a = m.M
	ms = B5
	goto eq
eo:
	c0 = base.F64_convert_i32_s(gz)
	goto ep
es:
	mt = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(N+7)>>3))+uint32(_consts[80]))))
	d1 = int32(*(*uint16)(unsafe.Add(a, uint32(mt<<1)+uint32(_consts[12]))))
	gA = mt * 12
	aY = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[13])))
	B7 = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[14])))
	if uint32(B7) <= uint32(aY) {
		goto ib
	}
	*(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[13]))) = aY + d1
	B8 = 0
	B9 = *(*int32)(unsafe.Add(a, _consts[15]))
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
	Cd = Fn3696(m, d1, 0)
	a = m.M
	b4 = Cd
	goto u
et:
	gB = b4
	goto eu
aQ:
	Cm = Fn3683(m, c1)
	a = m.M
	mA = Cm
	goto ez
ex:
	c1 = base.F64_convert_i32_s(gC)
	goto ey
eB:
	mB = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(O+7)>>3))+uint32(_consts[80]))))
	d2 = int32(*(*uint16)(unsafe.Add(a, uint32(mB<<1)+uint32(_consts[12]))))
	gD = mB * 12
	aZ = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[13])))
	Co = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[14])))
	if uint32(Co) <= uint32(aZ) {
		goto ic
	}
	*(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[13]))) = aZ + d2
	Cp = 0
	Cq = *(*int32)(unsafe.Add(a, _consts[15]))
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
	Cu = Fn3696(m, d2, 0)
	a = m.M
	b5 = Cu
	goto v
eC:
	gE = b5
	goto eD
aS:
	CA = Fn3683(m, c2)
	a = m.M
	mI = CA
	goto eH
eF:
	c2 = base.F64_convert_i32_s(gF)
	goto eG
eJ:
	mJ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(P+7)>>3))+uint32(_consts[80]))))
	d3 = int32(*(*uint16)(unsafe.Add(a, uint32(mJ<<1)+uint32(_consts[12]))))
	gG = mJ * 12
	a0 = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[13])))
	CC = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[14])))
	if uint32(CC) <= uint32(a0) {
		goto id
	}
	*(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[13]))) = a0 + d3
	CD = 0
	CE = *(*int32)(unsafe.Add(a, _consts[15]))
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
	CI = Fn3696(m, d3, 0)
	a = m.M
	b6 = CI
	goto w
eK:
	gH = b6
	goto eL
aU:
	CN = Fn3683(m, c3)
	a = m.M
	mQ = CN
	goto eP
eN:
	c3 = base.F64_convert_i32_s(gI)
	goto eO
eR:
	mR = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Q+7)>>3))+uint32(_consts[80]))))
	d4 = int32(*(*uint16)(unsafe.Add(a, uint32(mR<<1)+uint32(_consts[12]))))
	gJ = mR * 12
	a1 = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[13])))
	CP = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[14])))
	if uint32(CP) <= uint32(a1) {
		goto ie
	}
	*(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[13]))) = a1 + d4
	CQ = 0
	CR = *(*int32)(unsafe.Add(a, _consts[15]))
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
	CV = Fn3696(m, d4, 0)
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
	C6 = Fn3683(m, c4)
	a = m.M
	m2 = C6
	goto ds
dq:
	c4 = base.F64_convert_i32_s(gL)
	goto dr
du:
	m3 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(R+7)>>3))+uint32(_consts[80]))))
	d6 = int32(*(*uint16)(unsafe.Add(a, uint32(m3<<1)+uint32(_consts[12]))))
	gM = m3 * 12
	a2 = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[13])))
	C8 = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[14])))
	if uint32(C8) <= uint32(a2) {
		goto ik
	}
	*(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[13]))) = a2 + d6
	C9 = 0
	Da = *(*int32)(unsafe.Add(a, _consts[15]))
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
	De = Fn3696(m, d6, 0)
	a = m.M
	b8 = De
	goto n
dv:
	gN = b8
	goto dw
aB:
	Dk = Fn3683(m, c5)
	a = m.M
	na = Dk
	goto dA
dy:
	c5 = base.F64_convert_i32_s(gO)
	goto dz
dC:
	nb = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(S+7)>>3))+uint32(_consts[80]))))
	d7 = int32(*(*uint16)(unsafe.Add(a, uint32(nb<<1)+uint32(_consts[12]))))
	gP = nb * 12
	a3 = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[13])))
	Dm = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[14])))
	if uint32(Dm) <= uint32(a3) {
		goto il
	}
	*(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[13]))) = a3 + d7
	Dn = 0
	Do = *(*int32)(unsafe.Add(a, _consts[15]))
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
	Ds = Fn3696(m, d7, 0)
	a = m.M
	b9 = Ds
	goto o
dD:
	gQ = b9
	goto dE
aD:
	Dy = Fn3683(m, c6)
	a = m.M
	nj = Dy
	goto dI
dG:
	c6 = base.F64_convert_i32_s(gR)
	goto dH
dK:
	nk = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(T+7)>>3))+uint32(_consts[80]))))
	d8 = int32(*(*uint16)(unsafe.Add(a, uint32(nk<<1)+uint32(_consts[12]))))
	gS = nk * 12
	a4 = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[13])))
	DA = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[14])))
	if uint32(DA) <= uint32(a4) {
		goto im
	}
	*(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[13]))) = a4 + d8
	DB = 0
	DC = *(*int32)(unsafe.Add(a, _consts[15]))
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
	DG = Fn3696(m, d8, 0)
	a = m.M
	ca = DG
	goto p
dL:
	gT = ca
	goto dM
aF:
	DN = Fn3683(m, c7)
	a = m.M
	ns = DN
	goto dQ
dO:
	c7 = base.F64_convert_i32_s(gV)
	goto dP
dS:
	nt = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(U+7)>>3))+uint32(_consts[80]))))
	ea = int32(*(*uint16)(unsafe.Add(a, uint32(nt<<1)+uint32(_consts[12]))))
	gW = nt * 12
	a5 = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[13])))
	DP = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[14])))
	if uint32(DP) <= uint32(a5) {
		goto in
	}
	*(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[13]))) = a5 + ea
	DQ = 0
	DR = *(*int32)(unsafe.Add(a, _consts[15]))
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
	DV = Fn3696(m, ea, 0)
	a = m.M
	cb = DV
	goto q
dT:
	gX = cb
	goto dU
aH:
	D4 = Fn3683(m, c8)
	a = m.M
	nA = D4
	goto dZ
dX:
	c8 = base.F64_convert_i32_s(gY)
	goto dY
d1:
	nB = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(V+7)>>3))+uint32(_consts[80]))))
	eb = int32(*(*uint16)(unsafe.Add(a, uint32(nB<<1)+uint32(_consts[12]))))
	gZ = nB * 12
	a6 = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[13])))
	D6 = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[14])))
	if uint32(D6) <= uint32(a6) {
		goto io
	}
	*(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[13]))) = a6 + eb
	D7 = 0
	D8 = *(*int32)(unsafe.Add(a, _consts[15]))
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
	Ec = Fn3696(m, eb, 0)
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
	Ek = *(*int32)(unsafe.Add(a, _consts[74]))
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
	Fn1764(m, b+816, b+384, b+368, b+352)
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
	Pn = *(*float64)(unsafe.Add(a, _consts[71]))
	nK = *(*int32)(unsafe.Add(a, uint32(c+ed*24+base.I32_trunc_sat_f64_u(Pn))+16))
	if nK != -1 {
		goto it
	}
	ou = ed
iu:
	Fn1733(m, b+848, ou, j)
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
	Po = *(*float64)(unsafe.Add(a, _consts[77]))
	uK = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = uK
	uL = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = uL
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = uL
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = uK
	nM = base.I32_trunc_sat_f64_u(Po)
	Fn3779(m, b+848, nM, b+640)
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
	Er = *(*int32)(unsafe.Add(a, _consts[74]))
	nQ = Er + 1
	g3 = *(*int32)(unsafe.Add(a, _consts[75]))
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
	Et = Fn3696(m, W, 0)
	a = m.M
	ce = Et
Q:
	nT = 2147483647
	if uint32(ce) < uint32(nT) {
		goto iD
	}
	g5 = nT
iE:
	wm = *(*float64)(unsafe.Add(a, _consts[73]))
	if base.F64_eq(wm, float64(0)) != 0 {
		goto bD
	}
	EB = 0
	nU = *(*int32)(unsafe.Add(a, _consts[74]))
	if nU == EB {
		goto bD
	}
	nV = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryCopy(m, nV+g5, nV+base.I32_trunc_sat_f64_u(wm), nU)
bD:
	*(*int64)(unsafe.Add(a, _consts[76])) = 195
	EC = 0
	*(*float64)(unsafe.Add(a, _consts[73])) = base.F64_convert_i32_u(g5)
	*(*int32)(unsafe.Add(a, _consts[75])) = W
ix:
	uM = 0
	*(*int64)(unsafe.Add(a, uint32(nP)+8)) = uM
	*(*int64)(unsafe.Add(a, uint32(nP))) = uM
	ED = 0
	Pp = *(*float64)(unsafe.Add(a, _consts[73]))
	EE = *(*int32)(unsafe.Add(a, _consts[74]))
	EF = 11
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Pp)+EE))) = uint8(EF)
	g6 = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = g6 + 1
	nW = b + 848
	nX = g6 + 5
	g7 = *(*int32)(unsafe.Add(a, _consts[75]))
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
	EH = Fn3696(m, X, 0)
	a = m.M
	cf = EH
R:
	n0 = 2147483647
	if uint32(cf) < uint32(n0) {
		goto iL
	}
	g9 = n0
iM:
	wn = *(*float64)(unsafe.Add(a, _consts[73]))
	if base.F64_eq(wn, float64(0)) != 0 {
		goto bF
	}
	EP = 0
	n1 = *(*int32)(unsafe.Add(a, _consts[74]))
	if n1 == EP {
		goto bF
	}
	n2 = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryCopy(m, n2+g9, n2+base.I32_trunc_sat_f64_u(wn), n1)
bF:
	*(*int64)(unsafe.Add(a, _consts[76])) = 195
	EQ = 0
	*(*float64)(unsafe.Add(a, _consts[73])) = base.F64_convert_i32_u(g9)
	*(*int32)(unsafe.Add(a, _consts[75])) = X
iF:
	uN = 0
	*(*int64)(unsafe.Add(a, uint32(nW)+8)) = uN
	*(*int64)(unsafe.Add(a, uint32(nW))) = uN
	ER = 0
	Pq = *(*float64)(unsafe.Add(a, _consts[73]))
	ES = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Pq)+ES))) = g6 + 9
	ET = *(*int32)(unsafe.Add(a, _consts[74]))
	n3 = 4
	n4 = ET + n3
	*(*int32)(unsafe.Add(a, _consts[74])) = n4
	Pr = *(*float64)(unsafe.Add(a, _consts[78]))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_s(n4)
	e8 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = e8
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = e8
	NY = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = NY
	ei = b + 848
	n5 = base.I32_trunc_sat_f64_u(Pr)
	Fn3779(m, ei, n5, b+624)
	a = m.M
	fo = base.F64_convert_i32_s(ef)
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = fo
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = e8
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = e8
	NZ = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = NZ
	Fn3779(m, ei, n5, b+608)
	a = m.M
	EU = *(*int32)(unsafe.Add(a, _consts[74]))
	n6 = EU + n3
	ha = *(*int32)(unsafe.Add(a, _consts[75]))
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
	EW = Fn3696(m, Y, 0)
	a = m.M
	cg = EW
S:
	n9 = 2147483647
	if uint32(cg) < uint32(n9) {
		goto iT
	}
	hc = n9
iU:
	wo = *(*float64)(unsafe.Add(a, _consts[73]))
	if base.F64_eq(wo, float64(0)) != 0 {
		goto bH
	}
	E4 = 0
	oa = *(*int32)(unsafe.Add(a, _consts[74]))
	if oa == E4 {
		goto bH
	}
	ob = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryCopy(m, ob+hc, ob+base.I32_trunc_sat_f64_u(wo), oa)
bH:
	*(*int64)(unsafe.Add(a, _consts[76])) = 195
	E5 = 0
	*(*float64)(unsafe.Add(a, _consts[73])) = base.F64_convert_i32_u(hc)
	*(*int32)(unsafe.Add(a, _consts[75])) = Y
iN:
	uO = 0
	*(*int64)(unsafe.Add(a, uint32(ei)+8)) = uO
	*(*int64)(unsafe.Add(a, uint32(ei))) = uO
	E6 = 0
	Ps = *(*float64)(unsafe.Add(a, _consts[73]))
	E7 = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Ps)+E7))) = E6
	E8 = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = E8 + 4
	Fn1733(m, b+848, nL, j)
	a = m.M
	E9 = m.ExcPending
	if E9 != 0 {
		goto b
	}
	oc = b + 848
	Fa = 0
	Fb = *(*int32)(unsafe.Add(a, _consts[74]))
	od = Fb + 1
	hd = *(*int32)(unsafe.Add(a, _consts[75]))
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
	Fd = Fn3696(m, Z, 0)
	a = m.M
	ch = Fd
T:
	og = 2147483647
	if uint32(ch) < uint32(og) {
		goto i1
	}
	hf = og
i2:
	wp = *(*float64)(unsafe.Add(a, _consts[73]))
	if base.F64_eq(wp, float64(0)) != 0 {
		goto bJ
	}
	Fl = 0
	oh = *(*int32)(unsafe.Add(a, _consts[74]))
	if oh == Fl {
		goto bJ
	}
	oi = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryCopy(m, oi+hf, oi+base.I32_trunc_sat_f64_u(wp), oh)
bJ:
	*(*int64)(unsafe.Add(a, _consts[76])) = 195
	Fm = 0
	*(*float64)(unsafe.Add(a, _consts[73])) = base.F64_convert_i32_u(hf)
	*(*int32)(unsafe.Add(a, _consts[75])) = Z
iV:
	uP = 0
	*(*int64)(unsafe.Add(a, uint32(oc)+8)) = uP
	*(*int64)(unsafe.Add(a, uint32(oc))) = uP
	Fn = 0
	Pt = *(*float64)(unsafe.Add(a, _consts[73]))
	Fo = *(*int32)(unsafe.Add(a, _consts[74]))
	Fp = 12
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Pt)+Fo))) = uint8(Fp)
	Fq = *(*int32)(unsafe.Add(a, _consts[74]))
	oj = Fq + 1
	*(*int32)(unsafe.Add(a, _consts[74])) = oj
	Pu = *(*float64)(unsafe.Add(a, _consts[78]))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_s(oj)
	e9 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = e9
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = e9
	N0 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = N0
	el = b + 848
	ok = base.I32_trunc_sat_f64_u(Pu)
	Fn3779(m, el, ok, b+592)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = wl
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = e9
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = e9
	N1 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = N1
	Fn3779(m, el, ok, b+576)
	a = m.M
	Fr = *(*int32)(unsafe.Add(a, _consts[74]))
	ol = Fr + 4
	hg = *(*int32)(unsafe.Add(a, _consts[75]))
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
	Ft = Fn3696(m, aa, 0)
	a = m.M
	ci = Ft
U:
	oo = 2147483647
	if uint32(ci) < uint32(oo) {
		goto i9
	}
	hi = oo
ja:
	wq = *(*float64)(unsafe.Add(a, _consts[73]))
	if base.F64_eq(wq, float64(0)) != 0 {
		goto bL
	}
	FB = 0
	op = *(*int32)(unsafe.Add(a, _consts[74]))
	if op == FB {
		goto bL
	}
	oq = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryCopy(m, oq+hi, oq+base.I32_trunc_sat_f64_u(wq), op)
bL:
	*(*int64)(unsafe.Add(a, _consts[76])) = 195
	FC = 0
	*(*float64)(unsafe.Add(a, _consts[73])) = base.F64_convert_i32_u(hi)
	*(*int32)(unsafe.Add(a, _consts[75])) = aa
i3:
	uQ = 0
	*(*int64)(unsafe.Add(a, uint32(el)+8)) = uQ
	*(*int64)(unsafe.Add(a, uint32(el))) = uQ
	FD = 0
	Pv = *(*float64)(unsafe.Add(a, _consts[73]))
	FE = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Pv)+FE))) = FD
	FF = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = FF + 4
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 72
	Pw = *(*float64)(unsafe.Add(a, _consts[77]))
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
	FG = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_s(FG)
	uR = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = uR
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = uR
	N2 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = N2
	Fn3771(m, or, en, b+512)
	a = m.M
je:
	Px = *(*float64)(unsafe.Add(a, _consts[71]))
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
	Es = Fn3683(m, c9)
	a = m.M
	nR = Es
	goto iA
iy:
	c9 = base.F64_convert_i32_s(g3)
	goto iz
iC:
	nS = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(W+7)>>3))+uint32(_consts[80]))))
	eg = int32(*(*uint16)(unsafe.Add(a, uint32(nS<<1)+uint32(_consts[12]))))
	g4 = nS * 12
	a7 = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[13])))
	Eu = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[14])))
	if uint32(Eu) <= uint32(a7) {
		goto jj
	}
	*(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[13]))) = a7 + eg
	Ev = 0
	Ew = *(*int32)(unsafe.Add(a, _consts[15]))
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
	EA = Fn3696(m, eg, 0)
	a = m.M
	ce = EA
	goto Q
iD:
	g5 = ce
	goto iE
bE:
	EG = Fn3683(m, da)
	a = m.M
	nY = EG
	goto iI
iG:
	da = base.F64_convert_i32_s(g7)
	goto iH
iK:
	nZ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(X+7)>>3))+uint32(_consts[80]))))
	eh = int32(*(*uint16)(unsafe.Add(a, uint32(nZ<<1)+uint32(_consts[12]))))
	g8 = nZ * 12
	a8 = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[13])))
	EI = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[14])))
	if uint32(EI) <= uint32(a8) {
		goto jk
	}
	*(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[13]))) = a8 + eh
	EJ = 0
	EK = *(*int32)(unsafe.Add(a, _consts[15]))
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
	EO = Fn3696(m, eh, 0)
	a = m.M
	cf = EO
	goto R
iL:
	g9 = cf
	goto iM
bG:
	EV = Fn3683(m, db)
	a = m.M
	n7 = EV
	goto iQ
iO:
	db = base.F64_convert_i32_s(ha)
	goto iP
iS:
	n8 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Y+7)>>3))+uint32(_consts[80]))))
	ej = int32(*(*uint16)(unsafe.Add(a, uint32(n8<<1)+uint32(_consts[12]))))
	hb = n8 * 12
	a9 = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[13])))
	EX = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[14])))
	if uint32(EX) <= uint32(a9) {
		goto jl
	}
	*(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[13]))) = a9 + ej
	EY = 0
	EZ = *(*int32)(unsafe.Add(a, _consts[15]))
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
	E3 = Fn3696(m, ej, 0)
	a = m.M
	cg = E3
	goto S
iT:
	hc = cg
	goto iU
bI:
	Fc = Fn3683(m, dc)
	a = m.M
	oe = Fc
	goto iY
iW:
	dc = base.F64_convert_i32_s(hd)
	goto iX
i0:
	of = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Z+7)>>3))+uint32(_consts[80]))))
	ek = int32(*(*uint16)(unsafe.Add(a, uint32(of<<1)+uint32(_consts[12]))))
	he = of * 12
	ba = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[13])))
	Fe = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[14])))
	if uint32(Fe) <= uint32(ba) {
		goto jm
	}
	*(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[13]))) = ba + ek
	Ff = 0
	Fg = *(*int32)(unsafe.Add(a, _consts[15]))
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
	Fk = Fn3696(m, ek, 0)
	a = m.M
	ch = Fk
	goto T
i1:
	hf = ch
	goto i2
bK:
	Fs = Fn3683(m, dd)
	a = m.M
	om = Fs
	goto i6
i4:
	dd = base.F64_convert_i32_s(hg)
	goto i5
i8:
	on = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aa+7)>>3))+uint32(_consts[80]))))
	em = int32(*(*uint16)(unsafe.Add(a, uint32(on<<1)+uint32(_consts[12]))))
	hh = on * 12
	bb = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[13])))
	Fu = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[14])))
	if uint32(Fu) <= uint32(bb) {
		goto jn
	}
	*(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[13]))) = bb + em
	Fv = 0
	Fw = *(*int32)(unsafe.Add(a, _consts[15]))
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
	FA = Fn3696(m, em, 0)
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
	FH = *(*int32)(unsafe.Add(a, _consts[74]))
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
	Fn1764(m, b+832, b+560, b+544, b+528)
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
	FL = *(*int32)(unsafe.Add(a, _consts[74]))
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
	Fn1764(m, b+816, b+496, b+480, b+464)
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
	PA = *(*float64)(unsafe.Add(a, _consts[71]))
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
	Fn1733(m, b+848, oM, j)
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
	PX = *(*float64)(unsafe.Add(a, _consts[77]))
	eD = *(*int32)(unsafe.Add(a, uint32(bc)+20))
	u7 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = u7
	u8 = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = u8
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = u8
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = u7
	qk = base.I32_trunc_sat_f64_u(PX)
	Fn3779(m, b+848, qk, b+224)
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
	PY = *(*float64)(unsafe.Add(a, _consts[71]))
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
	Fn1598(m, hW, qE)
	a = m.M
	H2 = *(*int32)(unsafe.Add(a, _consts[3]))
	P2 = *(*float64)(unsafe.Add(a, _consts[73]))
	H3 = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*uint8)(unsafe.Add(a, uint32(H2+base.I32_trunc_sat_f64_u(P2)+H3))) = uint8(HZ)
	u9 = 0
	*(*int64)(unsafe.Add(a, uint32(qC))) = u9
	*(*int64)(unsafe.Add(a, uint32(qC)+8)) = u9
	H4 = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = H4 + qE
	m.G0 = hW + qD
	if et == 0 {
		goto jC
	}
	qF = b + 848
	H5 = 0
	H6 = *(*int32)(unsafe.Add(a, _consts[74]))
	H7 = m.G0
	qG = 16
	hX = H7 - qG
	m.G0 = hX
	qH = 4
	Fn1598(m, hX, qH)
	a = m.M
	H8 = *(*int32)(unsafe.Add(a, _consts[3]))
	P3 = *(*float64)(unsafe.Add(a, _consts[73]))
	H9 = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, uint32(H8+base.I32_trunc_sat_f64_u(P3)+H9))) = H6 + 8
	va = 0
	*(*int64)(unsafe.Add(a, uint32(qF))) = va
	*(*int64)(unsafe.Add(a, uint32(qF)+8)) = va
	Ia = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = Ia + qH
	m.G0 = hX + qG
	qI = b + 848
	Ib = 0
	Ic = m.G0
	qJ = 64
	e = Ic - qJ
	m.G0 = e
	P4 = *(*float64)(unsafe.Add(a, _consts[78]))
	Id = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = base.F64_convert_i32_s(Id)
	fd = 1
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = fd
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = fd
	Oc = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = Oc
	hY = e + 48
	qK = base.I32_trunc_sat_f64_u(P4)
	Fn3779(m, hY, qK, e+16)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = base.F64_convert_i32_s(l)
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = fd
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = fd
	Od = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e))) = Od
	Fn3779(m, hY, qK, e)
	a = m.M
	qL = 4
	Fn1598(m, hY, qL)
	a = m.M
	Ie = *(*int32)(unsafe.Add(a, _consts[3]))
	P5 = *(*float64)(unsafe.Add(a, _consts[73]))
	If = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, uint32(Ie+base.I32_trunc_sat_f64_u(P5)+If))) = Ib
	vb = 0
	*(*int64)(unsafe.Add(a, uint32(qI))) = vb
	*(*int64)(unsafe.Add(a, uint32(qI)+8)) = vb
	Ig = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = Ig + qL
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
		Fn1598(m, h2, qU)
		a = m.M
		Iw = *(*int32)(unsafe.Add(a, _consts[3]))
		P9 = *(*float64)(unsafe.Add(a, _consts[73]))
		Ix = *(*int32)(unsafe.Add(a, _consts[74]))
		*(*uint8)(unsafe.Add(a, uint32(Iw+base.I32_trunc_sat_f64_u(P9)+Ix))) = uint8(It)
		ve = 0
		*(*int64)(unsafe.Add(a, uint32(qS))) = ve
		*(*int64)(unsafe.Add(a, uint32(qS)+8)) = ve
		Iy = *(*int32)(unsafe.Add(a, _consts[74]))
		*(*int32)(unsafe.Add(a, _consts[74])) = Iy + qU
		m.G0 = h2 + qT
		qV = b + 848
		qW = eD & 65535
		Iz = 0
		IA = m.G0
		qX = 16
		h3 = IA - qX
		m.G0 = h3
		qY = 2
		Fn1598(m, h3, qY)
		a = m.M
		vf = 0
		*(*int64)(unsafe.Add(a, uint32(qV))) = vf
		*(*int64)(unsafe.Add(a, uint32(qV)+8)) = vf
		qZ = *(*int32)(unsafe.Add(a, _consts[74]))
		*(*int32)(unsafe.Add(a, _consts[74])) = qZ + qY
		IB = *(*int32)(unsafe.Add(a, _consts[3]))
		Qa = *(*float64)(unsafe.Add(a, _consts[73]))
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
		Fn1598(m, h4, q2)
		a = m.M
		vg = 0
		*(*int64)(unsafe.Add(a, uint32(q0))) = vg
		*(*int64)(unsafe.Add(a, uint32(q0)+8)) = vg
		q3 = *(*int32)(unsafe.Add(a, _consts[74]))
		*(*int32)(unsafe.Add(a, _consts[74])) = q3 + q2
		IF = *(*int32)(unsafe.Add(a, _consts[3]))
		Qb = *(*float64)(unsafe.Add(a, _consts[73]))
		*(*uint16)(unsafe.Add(a, uint32(q3+(IF+base.I32_trunc_sat_f64_u(Qb))))) = uint16(IC)
		m.G0 = h4 + q1
	}
	Fn1733(m, b+848, es, j)
	a = m.M
	IG = m.ExcPending
	if IG != 0 {
		goto b
	}
	Fn2163(m, b+848, l)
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
	Fn1598(m, hz, pu)
	a = m.M
	GG = *(*int32)(unsafe.Add(a, _consts[3]))
	PM = *(*float64)(unsafe.Add(a, _consts[73]))
	GH = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*uint8)(unsafe.Add(a, uint32(GG+base.I32_trunc_sat_f64_u(PM)+GH))) = uint8(GD)
	u1 = 0
	*(*int64)(unsafe.Add(a, uint32(ps))) = u1
	*(*int64)(unsafe.Add(a, uint32(ps)+8)) = u1
	GI = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = GI + pu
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
	Fn1598(m, hw, pk)
	a = m.M
	Gn = *(*int32)(unsafe.Add(a, _consts[3]))
	PI = *(*float64)(unsafe.Add(a, _consts[73]))
	Go = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*uint8)(unsafe.Add(a, uint32(Gn+base.I32_trunc_sat_f64_u(PI)+Go))) = uint8(Gk)
	uY = 0
	*(*int64)(unsafe.Add(a, uint32(pi))) = uY
	*(*int64)(unsafe.Add(a, uint32(pi)+8)) = uY
	Gp = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = Gp + pk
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
	Fn1598(m, hr, oY)
	a = m.M
	F3 = *(*int32)(unsafe.Add(a, _consts[3]))
	PD = *(*float64)(unsafe.Add(a, _consts[73]))
	F4 = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*uint8)(unsafe.Add(a, uint32(F3+base.I32_trunc_sat_f64_u(PD)+F4))) = uint8(F0)
	uT = 0
	*(*int64)(unsafe.Add(a, uint32(oW))) = uT
	*(*int64)(unsafe.Add(a, uint32(oW)+8)) = uT
	F5 = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = F5 + oY
	m.G0 = hr + oX
	oZ = b + 848
	F6 = 0
	F7 = m.G0
	o0 = 16
	hs = F7 - o0
	m.G0 = hs
	o1 = 1
	Fn1598(m, hs, o1)
	a = m.M
	F8 = *(*int32)(unsafe.Add(a, _consts[3]))
	PE = *(*float64)(unsafe.Add(a, _consts[73]))
	F9 = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*uint8)(unsafe.Add(a, uint32(F8+base.I32_trunc_sat_f64_u(PE)+F9))) = uint8(j)
	uU = 0
	*(*int64)(unsafe.Add(a, uint32(oZ))) = uU
	*(*int64)(unsafe.Add(a, uint32(oZ)+8)) = uU
	Ga = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = Ga + o1
	m.G0 = hs + o0
	o2 = b + 848
	Gb = 0
	Gc = m.G0
	o3 = 16
	ht = Gc - o3
	m.G0 = ht
	o4 = 2
	Fn1598(m, ht, o4)
	a = m.M
	uV = 0
	*(*int64)(unsafe.Add(a, uint32(o2))) = uV
	*(*int64)(unsafe.Add(a, uint32(o2)+8)) = uV
	o5 = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = o5 + o4
	Gd = *(*int32)(unsafe.Add(a, _consts[3]))
	PF = *(*float64)(unsafe.Add(a, _consts[73]))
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
	Fn1598(m, hu, pb)
	a = m.M
	uW = 0
	*(*int64)(unsafe.Add(a, uint32(o9))) = uW
	*(*int64)(unsafe.Add(a, uint32(o9)+8)) = uW
	pc = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = pc + pb
	Gg = *(*int32)(unsafe.Add(a, _consts[3]))
	PG = *(*float64)(unsafe.Add(a, _consts[73]))
	*(*uint16)(unsafe.Add(a, uint32(pc+(Gg+base.I32_trunc_sat_f64_u(PG))))) = uint16(o8)
	m.G0 = hu + pa
	pd = b + 848
	Gh = 0
	Gi = m.G0
	pe = 16
	hv = Gi - pe
	m.G0 = hv
	pf = 2
	Fn1598(m, hv, pf)
	a = m.M
	uX = 0
	*(*int64)(unsafe.Add(a, uint32(pd))) = uX
	*(*int64)(unsafe.Add(a, uint32(pd)+8)) = uX
	pg = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = pg + pf
	Gj = *(*int32)(unsafe.Add(a, _consts[3]))
	PH = *(*float64)(unsafe.Add(a, _consts[73]))
	*(*uint16)(unsafe.Add(a, uint32(pg+(Gj+base.I32_trunc_sat_f64_u(PH))))) = uint16(ev)
	m.G0 = hv + pe
	goto a
cK:
	PC = *(*float64)(unsafe.Add(a, _consts[72]))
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
	PB = *(*float64)(unsafe.Add(a, _consts[72]))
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
	Fn1598(m, hy, pr)
	a = m.M
	GA = *(*int32)(unsafe.Add(a, _consts[3]))
	PL = *(*float64)(unsafe.Add(a, _consts[73]))
	GB = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*uint8)(unsafe.Add(a, uint32(GA+base.I32_trunc_sat_f64_u(PL)+GB))) = uint8(Gx)
	u0 = 0
	*(*int64)(unsafe.Add(a, uint32(pp))) = u0
	*(*int64)(unsafe.Add(a, uint32(pp)+8)) = u0
	GC = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = GC + pr
	m.G0 = hy + pq
	ew = pl
	goto j
ao:
	GL = Fn3683(m, de)
	a = m.M
	px = GL
	goto cQ
cO:
	de = base.F64_convert_i32_s(hA)
	goto cP
cS:
	py = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ac+7)>>3))+uint32(_consts[80]))))
	ex = int32(*(*uint16)(unsafe.Add(a, uint32(py<<1)+uint32(_consts[12]))))
	hB = py * 12
	bd = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[13])))
	GN = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[14])))
	if uint32(GN) <= uint32(bd) {
		goto jP
	}
	*(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[13]))) = bd + ex
	GO = 0
	GP = *(*int32)(unsafe.Add(a, _consts[15]))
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
	GT = Fn3696(m, ex, 0)
	a = m.M
	cl = GT
	goto k
cT:
	hC = cl
	goto cU
aq:
	GY = Fn3683(m, df)
	a = m.M
	pF = GY
	goto cY
cW:
	df = base.F64_convert_i32_s(hD)
	goto cX
c0:
	pG = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ad+7)>>3))+uint32(_consts[80]))))
	ey = int32(*(*uint16)(unsafe.Add(a, uint32(pG<<1)+uint32(_consts[12]))))
	hE = pG * 12
	be = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[13])))
	G1 = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[14])))
	if uint32(G1) <= uint32(be) {
		goto jQ
	}
	*(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[13]))) = be + ey
	G2 = 0
	G3 = *(*int32)(unsafe.Add(a, _consts[15]))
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
	G7 = Fn3696(m, ey, 0)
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
	Hd = Fn3683(m, dg)
	a = m.M
	pQ = Hd
	goto c9
c7:
	dg = base.F64_convert_i32_s(hG)
	goto c8
db:
	pR = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ae+7)>>3))+uint32(_consts[80]))))
	ez = int32(*(*uint16)(unsafe.Add(a, uint32(pR<<1)+uint32(_consts[12]))))
	hH = pR * 12
	bf = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[13])))
	Hf = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[14])))
	if uint32(Hf) <= uint32(bf) {
		goto jV
	}
	*(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[13]))) = bf + ez
	Hg = 0
	Hh = *(*int32)(unsafe.Add(a, _consts[15]))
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
	Hl = Fn3696(m, ez, 0)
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
	PS = *(*float64)(unsafe.Add(a, _consts[72]))
	PT = *(*float64)(unsafe.Add(a, _consts[71]))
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
	Hw = *(*int32)(unsafe.Add(a, _consts[74]))
	p3 = Hw + 32
	hN = *(*int32)(unsafe.Add(a, _consts[75]))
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
	Hy = Fn3696(m, af, 0)
	a = m.M
	co = Hy
V:
	p6 = 2147483647
	if uint32(co) < uint32(p6) {
		goto j3
	}
	hP = p6
j4:
	wu = *(*float64)(unsafe.Add(a, _consts[73]))
	if base.F64_eq(wu, float64(0)) != 0 {
		goto bS
	}
	HG = 0
	p7 = *(*int32)(unsafe.Add(a, _consts[74]))
	if p7 == HG {
		goto bS
	}
	p8 = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryCopy(m, p8+hP, p8+base.I32_trunc_sat_f64_u(wu), p7)
bS:
	*(*int64)(unsafe.Add(a, _consts[76])) = 195
	HH = 0
	*(*float64)(unsafe.Add(a, _consts[73])) = base.F64_convert_i32_u(hP)
	*(*int32)(unsafe.Add(a, _consts[75])) = af
jX:
	u6 = 0
	*(*int64)(unsafe.Add(a, uint32(p2)+8)) = u6
	*(*int64)(unsafe.Add(a, uint32(p2))) = u6
	HI = 0
	PU = *(*float64)(unsafe.Add(a, _consts[73]))
	eB = c + base.I32_trunc_sat_f64_u(PU) + hJ
	fc = 0
	*(*int64)(unsafe.Add(a, uint32(eB)+24)) = fc
	*(*int64)(unsafe.Add(a, uint32(eB)+16)) = fc
	*(*int64)(unsafe.Add(a, uint32(eB)+8)) = fc
	*(*int64)(unsafe.Add(a, uint32(eB))) = fc
	HJ = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = HJ + 32
	if hL < 1 {
		goto a
	}
	PV = *(*float64)(unsafe.Add(a, _consts[72]))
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
	PW = *(*float64)(unsafe.Add(a, _consts[73]))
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
	wv = *(*float64)(unsafe.Add(a, _consts[72]))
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
	Fn1732(m, b+848, hM, hL)
	a = m.M
	goto a
bR:
	Hx = Fn3683(m, dh)
	a = m.M
	p4 = Hx
	goto j0
jY:
	dh = base.F64_convert_i32_s(hN)
	goto jZ
j2:
	p5 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(af+7)>>3))+uint32(_consts[80]))))
	eA = int32(*(*uint16)(unsafe.Add(a, uint32(p5<<1)+uint32(_consts[12]))))
	hO = p5 * 12
	bg = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[13])))
	Hz = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[14])))
	if uint32(Hz) <= uint32(bg) {
		goto ke
	}
	*(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[13]))) = bg + eA
	HA = 0
	HB = *(*int32)(unsafe.Add(a, _consts[15]))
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
	HF = Fn3696(m, eA, 0)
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
	Qc = *(*float64)(unsafe.Add(a, _consts[77]))
	vh = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = vh
	vi = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = vi
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = vi
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = vh
	q4 = base.I32_trunc_sat_f64_u(Qc)
	Fn3779(m, b+848, q4, b+208)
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
	IN = *(*int32)(unsafe.Add(a, _consts[74]))
	q8 = IN + 1
	h6 = *(*int32)(unsafe.Add(a, _consts[75]))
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
	IP = Fn3696(m, ah, 0)
	a = m.M
	cq = IP
X:
	rb = 2147483647
	if uint32(cq) < uint32(rb) {
		goto kr
	}
	h8 = rb
ks:
	wy = *(*float64)(unsafe.Add(a, _consts[73]))
	if base.F64_eq(wy, float64(0)) != 0 {
		goto bV
	}
	IX = 0
	rc = *(*int32)(unsafe.Add(a, _consts[74]))
	if rc == IX {
		goto bV
	}
	rd = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryCopy(m, rd+h8, rd+base.I32_trunc_sat_f64_u(wy), rc)
bV:
	*(*int64)(unsafe.Add(a, _consts[76])) = 195
	IY = 0
	*(*float64)(unsafe.Add(a, _consts[73])) = base.F64_convert_i32_u(h8)
	*(*int32)(unsafe.Add(a, _consts[75])) = ah
kl:
	vj = 0
	*(*int64)(unsafe.Add(a, uint32(q7)+8)) = vj
	*(*int64)(unsafe.Add(a, uint32(q7))) = vj
	IZ = 0
	Qd = *(*float64)(unsafe.Add(a, _consts[73]))
	I0 = *(*int32)(unsafe.Add(a, _consts[74]))
	I1 = 15
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Qd)+I0))) = uint8(I1)
	re = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = re + 1
	rf = b + 848
	rg = re + 3
	h9 = *(*int32)(unsafe.Add(a, _consts[75]))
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
	I3 = Fn3696(m, ai, 0)
	a = m.M
	cr = I3
Y:
	rj = 2147483647
	if uint32(cr) < uint32(rj) {
		goto kz
	}
	ib = rj
kA:
	wz = *(*float64)(unsafe.Add(a, _consts[73]))
	if base.F64_eq(wz, float64(0)) != 0 {
		goto bX
	}
	Jb = 0
	rk = *(*int32)(unsafe.Add(a, _consts[74]))
	if rk == Jb {
		goto bX
	}
	rl = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryCopy(m, rl+ib, rl+base.I32_trunc_sat_f64_u(wz), rk)
bX:
	*(*int64)(unsafe.Add(a, _consts[76])) = 195
	Jc = 0
	*(*float64)(unsafe.Add(a, _consts[73])) = base.F64_convert_i32_u(ib)
	*(*int32)(unsafe.Add(a, _consts[75])) = ai
kt:
	vk = 0
	*(*int64)(unsafe.Add(a, uint32(rf)+8)) = vk
	*(*int64)(unsafe.Add(a, uint32(rf))) = vk
	Jd = 0
	rm = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = rm + 2
	Qe = *(*float64)(unsafe.Add(a, _consts[73]))
	*(*uint16)(unsafe.Add(a, uint32(rm+(c+base.I32_trunc_sat_f64_u(Qe))))) = uint16(p)
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 72
	Qf = *(*float64)(unsafe.Add(a, _consts[77]))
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
	Je = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_s(Je)
	vl = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = vl
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = vl
	Og = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Og
	Fn3771(m, rn, eL, b+144)
	a = m.M
kE:
	rp = b + 848
	Jh = 0
	Ji = *(*int32)(unsafe.Add(a, _consts[74]))
	rq = Ji + 1
	ic = *(*int32)(unsafe.Add(a, _consts[75]))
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
	Jk = Fn3696(m, aj, 0)
	a = m.M
	cs = Jk
Z:
	rt = 2147483647
	if uint32(cs) < uint32(rt) {
		goto kL
	}
	ie = rt
kM:
	wA = *(*float64)(unsafe.Add(a, _consts[73]))
	if base.F64_eq(wA, float64(0)) != 0 {
		goto b0
	}
	Js = 0
	ru = *(*int32)(unsafe.Add(a, _consts[74]))
	if ru == Js {
		goto b0
	}
	rv = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryCopy(m, rv+ie, rv+base.I32_trunc_sat_f64_u(wA), ru)
b0:
	*(*int64)(unsafe.Add(a, _consts[76])) = 195
	Jt = 0
	*(*float64)(unsafe.Add(a, _consts[73])) = base.F64_convert_i32_u(ie)
	*(*int32)(unsafe.Add(a, _consts[75])) = aj
kF:
	vm = 0
	*(*int64)(unsafe.Add(a, uint32(rp)+8)) = vm
	*(*int64)(unsafe.Add(a, uint32(rp))) = vm
	Ju = 0
	Qg = *(*float64)(unsafe.Add(a, _consts[73]))
	Jv = *(*int32)(unsafe.Add(a, _consts[74]))
	Jw = 16
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Qg)+Jv))) = uint8(Jw)
	rw = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = rw + 1
	rx = b + 848
	ry = rw + 3
	ig = *(*int32)(unsafe.Add(a, _consts[75]))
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
	Jy = Fn3696(m, ak, 0)
	a = m.M
	ct = Jy
aa:
	rB = 2147483647
	if uint32(ct) < uint32(rB) {
		goto kT
	}
	ii = rB
kU:
	wB = *(*float64)(unsafe.Add(a, _consts[73]))
	if base.F64_eq(wB, float64(0)) != 0 {
		goto b2
	}
	JG = 0
	rC = *(*int32)(unsafe.Add(a, _consts[74]))
	if rC == JG {
		goto b2
	}
	rD = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryCopy(m, rD+ii, rD+base.I32_trunc_sat_f64_u(wB), rC)
b2:
	*(*int64)(unsafe.Add(a, _consts[76])) = 195
	JH = 0
	*(*float64)(unsafe.Add(a, _consts[73])) = base.F64_convert_i32_u(ii)
	*(*int32)(unsafe.Add(a, _consts[75])) = ak
kN:
	vn = 0
	*(*int64)(unsafe.Add(a, uint32(rx)+8)) = vn
	*(*int64)(unsafe.Add(a, uint32(rx))) = vn
	JI = 0
	rE = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = rE + 2
	Qh = *(*float64)(unsafe.Add(a, _consts[73]))
	*(*uint16)(unsafe.Add(a, uint32(rE+(c+base.I32_trunc_sat_f64_u(Qh))))) = uint16(p)
	rF = b + 848
	JJ = *(*int32)(unsafe.Add(a, _consts[74]))
	rG = JJ + 1
	ij = *(*int32)(unsafe.Add(a, _consts[75]))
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
	JL = Fn3696(m, al, 0)
	a = m.M
	cu = JL
ab:
	rJ = 2147483647
	if uint32(cu) < uint32(rJ) {
		goto k1
	}
	il = rJ
k2:
	wC = *(*float64)(unsafe.Add(a, _consts[73]))
	if base.F64_eq(wC, float64(0)) != 0 {
		goto b4
	}
	JT = 0
	rK = *(*int32)(unsafe.Add(a, _consts[74]))
	if rK == JT {
		goto b4
	}
	rL = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryCopy(m, rL+il, rL+base.I32_trunc_sat_f64_u(wC), rK)
b4:
	*(*int64)(unsafe.Add(a, _consts[76])) = 195
	JU = 0
	*(*float64)(unsafe.Add(a, _consts[73])) = base.F64_convert_i32_u(il)
	*(*int32)(unsafe.Add(a, _consts[75])) = al
kV:
	vo = 0
	*(*int64)(unsafe.Add(a, uint32(rF)+8)) = vo
	*(*int64)(unsafe.Add(a, uint32(rF))) = vo
	JV = 0
	Qi = *(*float64)(unsafe.Add(a, _consts[73]))
	JW = *(*int32)(unsafe.Add(a, _consts[74]))
	rM = 1
	JX = et ^ rM
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Qi)+JW))) = uint8(JX)
	rN = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = rN + rM
	rO = b + 848
	rP = rN + 3
	im = *(*int32)(unsafe.Add(a, _consts[75]))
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
	JZ = Fn3696(m, am, 0)
	a = m.M
	cv = JZ
ac:
	rS = 2147483647
	if uint32(cv) < uint32(rS) {
		goto k9
	}
	io = rS
la:
	wD = *(*float64)(unsafe.Add(a, _consts[73]))
	if base.F64_eq(wD, float64(0)) != 0 {
		goto b6
	}
	J7 = 0
	rT = *(*int32)(unsafe.Add(a, _consts[74]))
	if rT == J7 {
		goto b6
	}
	rU = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryCopy(m, rU+io, rU+base.I32_trunc_sat_f64_u(wD), rT)
b6:
	*(*int64)(unsafe.Add(a, _consts[76])) = 195
	J8 = 0
	*(*float64)(unsafe.Add(a, _consts[73])) = base.F64_convert_i32_u(io)
	*(*int32)(unsafe.Add(a, _consts[75])) = am
k3:
	vp = 0
	*(*int64)(unsafe.Add(a, uint32(rO)+8)) = vp
	*(*int64)(unsafe.Add(a, uint32(rO))) = vp
	J9 = 0
	rV = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = rV + 2
	Qj = *(*float64)(unsafe.Add(a, _consts[73]))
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
	Kb = *(*int32)(unsafe.Add(a, _consts[74]))
	r2 = Kb + 2
	ip = *(*int32)(unsafe.Add(a, _consts[75]))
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
	Kd = Fn3696(m, an, 0)
	a = m.M
	cw = Kd
ad:
	r5 = 2147483647
	if uint32(cw) < uint32(r5) {
		goto lo
	}
	ir = r5
lp:
	wG = *(*float64)(unsafe.Add(a, _consts[73]))
	if base.F64_eq(wG, float64(0)) != 0 {
		goto b9
	}
	Kl = 0
	r6 = *(*int32)(unsafe.Add(a, _consts[74]))
	if r6 == Kl {
		goto b9
	}
	r7 = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryCopy(m, r7+ir, r7+base.I32_trunc_sat_f64_u(wG), r6)
b9:
	*(*int64)(unsafe.Add(a, _consts[76])) = 195
	Km = 0
	*(*float64)(unsafe.Add(a, _consts[73])) = base.F64_convert_i32_u(ir)
	*(*int32)(unsafe.Add(a, _consts[75])) = an
li:
	vq = 0
	*(*int64)(unsafe.Add(a, uint32(r1)+8)) = vq
	*(*int64)(unsafe.Add(a, uint32(r1))) = vq
	Kn = 0
	Qk = *(*float64)(unsafe.Add(a, _consts[73]))
	r8 = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*uint16)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Qk)+r8))) = uint16(r0)
	r9 = r8 + 2
	*(*int32)(unsafe.Add(a, _consts[74])) = r9
	Ql = *(*float64)(unsafe.Add(a, _consts[78]))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_s(r9)
	fg = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = fg
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fg
	Ol = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Ol
	eR = b + 848
	sa = base.I32_trunc_sat_f64_u(Ql)
	Fn3779(m, eR, sa, b+128)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_s(l)
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = fg
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fg
	Om = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Om
	Fn3779(m, eR, sa, b+112)
	a = m.M
	Ko = *(*int32)(unsafe.Add(a, _consts[74]))
	sb = Ko + 4
	is = *(*int32)(unsafe.Add(a, _consts[75]))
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
	Kq = Fn3696(m, ao, 0)
	a = m.M
	cx = Kq
ae:
	se = 2147483647
	if uint32(cx) < uint32(se) {
		goto lw
	}
	iu = se
lx:
	wH = *(*float64)(unsafe.Add(a, _consts[73]))
	if base.F64_eq(wH, float64(0)) != 0 {
		goto cb
	}
	Ky = 0
	sf = *(*int32)(unsafe.Add(a, _consts[74]))
	if sf == Ky {
		goto cb
	}
	sg = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryCopy(m, sg+iu, sg+base.I32_trunc_sat_f64_u(wH), sf)
cb:
	*(*int64)(unsafe.Add(a, _consts[76])) = 195
	Kz = 0
	*(*float64)(unsafe.Add(a, _consts[73])) = base.F64_convert_i32_u(iu)
	*(*int32)(unsafe.Add(a, _consts[75])) = ao
lq:
	vr = 0
	*(*int64)(unsafe.Add(a, uint32(eR)+8)) = vr
	*(*int64)(unsafe.Add(a, uint32(eR))) = vr
	KA = 0
	Qm = *(*float64)(unsafe.Add(a, _consts[73]))
	KB = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Qm)+KB))) = KA
	KC = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = KC + 4
cc:
	if eE == 0 {
		goto ly
	}
	sG = b + 848
	Le = 0
	Lf = *(*int32)(unsafe.Add(a, _consts[74]))
	sH = Lf + 1
	iC = *(*int32)(unsafe.Add(a, _consts[75]))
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
	Lh = Fn3696(m, ap, 0)
	a = m.M
	cy = Lh
af:
	sK = 2147483647
	if uint32(cy) < uint32(sK) {
		goto lF
	}
	iE = sK
lG:
	wI = *(*float64)(unsafe.Add(a, _consts[73]))
	if base.F64_eq(wI, float64(0)) != 0 {
		goto ce
	}
	Lp = 0
	sL = *(*int32)(unsafe.Add(a, _consts[74]))
	if sL == Lp {
		goto ce
	}
	sM = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryCopy(m, sM+iE, sM+base.I32_trunc_sat_f64_u(wI), sL)
ce:
	*(*int64)(unsafe.Add(a, _consts[76])) = 195
	Lq = 0
	*(*float64)(unsafe.Add(a, _consts[73])) = base.F64_convert_i32_u(iE)
	*(*int32)(unsafe.Add(a, _consts[75])) = ap
lz:
	vz = 0
	*(*int64)(unsafe.Add(a, uint32(sG)+8)) = vz
	*(*int64)(unsafe.Add(a, uint32(sG))) = vz
	Lr = 0
	Qw = *(*float64)(unsafe.Add(a, _consts[73]))
	Ls = *(*int32)(unsafe.Add(a, _consts[74]))
	Lt = 19
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Qw)+Ls))) = uint8(Lt)
	sN = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = sN + 1
	sO = b + 848
	sP = sN + 3
	iF = *(*int32)(unsafe.Add(a, _consts[75]))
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
	Lv = Fn3696(m, aq, 0)
	a = m.M
	cz = Lv
ag:
	sS = 2147483647
	if uint32(cz) < uint32(sS) {
		goto lN
	}
	iH = sS
lO:
	wJ = *(*float64)(unsafe.Add(a, _consts[73]))
	if base.F64_eq(wJ, float64(0)) != 0 {
		goto cg
	}
	LD = 0
	sT = *(*int32)(unsafe.Add(a, _consts[74]))
	if sT == LD {
		goto cg
	}
	sU = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryCopy(m, sU+iH, sU+base.I32_trunc_sat_f64_u(wJ), sT)
cg:
	*(*int64)(unsafe.Add(a, _consts[76])) = 195
	LE = 0
	*(*float64)(unsafe.Add(a, _consts[73])) = base.F64_convert_i32_u(iH)
	*(*int32)(unsafe.Add(a, _consts[75])) = aq
lH:
	vA = 0
	*(*int64)(unsafe.Add(a, uint32(sO)+8)) = vA
	*(*int64)(unsafe.Add(a, uint32(sO))) = vA
	LF = 0
	sV = *(*int32)(unsafe.Add(a, _consts[74]))
	sW = 2
	*(*int32)(unsafe.Add(a, _consts[74])) = sV + sW
	Qx = *(*float64)(unsafe.Add(a, _consts[73]))
	*(*uint16)(unsafe.Add(a, uint32(sV+(c+base.I32_trunc_sat_f64_u(Qx))))) = uint16(eD)
	sX = b + 848
	LG = *(*int32)(unsafe.Add(a, _consts[74]))
	sY = LG + sW
	iI = *(*int32)(unsafe.Add(a, _consts[75]))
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
	LI = Fn3696(m, ar, 0)
	a = m.M
	cA = LI
ah:
	s1 = 2147483647
	if uint32(cA) < uint32(s1) {
		goto lV
	}
	iK = s1
lW:
	wK = *(*float64)(unsafe.Add(a, _consts[73]))
	if base.F64_eq(wK, float64(0)) != 0 {
		goto ci
	}
	LQ = 0
	s2 = *(*int32)(unsafe.Add(a, _consts[74]))
	if s2 == LQ {
		goto ci
	}
	s3 = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryCopy(m, s3+iK, s3+base.I32_trunc_sat_f64_u(wK), s2)
ci:
	*(*int64)(unsafe.Add(a, _consts[76])) = 195
	LR = 0
	*(*float64)(unsafe.Add(a, _consts[73])) = base.F64_convert_i32_u(iK)
	*(*int32)(unsafe.Add(a, _consts[75])) = ar
lP:
	vB = 0
	*(*int64)(unsafe.Add(a, uint32(sX)+8)) = vB
	*(*int64)(unsafe.Add(a, uint32(sX))) = vB
	LS = 0
	s4 = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = s4 + 2
	Qy = *(*float64)(unsafe.Add(a, _consts[73]))
	LT = eE + eD
	*(*uint16)(unsafe.Add(a, uint32(s4+(c+base.I32_trunc_sat_f64_u(Qy))))) = uint16(LT)
ly:
	Fn1733(m, b+848, es, j)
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
	LW = *(*int32)(unsafe.Add(a, _consts[74]))
	s6 = LW + 1
	iL = *(*int32)(unsafe.Add(a, _consts[75]))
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
	LY = Fn3696(m, as, 0)
	a = m.M
	cB = LY
ai:
	s9 = 2147483647
	if uint32(cB) < uint32(s9) {
		goto l4
	}
	iN = s9
l5:
	wL = *(*float64)(unsafe.Add(a, _consts[73]))
	if base.F64_eq(wL, float64(0)) != 0 {
		goto ck
	}
	Me = 0
	ta = *(*int32)(unsafe.Add(a, _consts[74]))
	if ta == Me {
		goto ck
	}
	tb = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryCopy(m, tb+iN, tb+base.I32_trunc_sat_f64_u(wL), ta)
ck:
	*(*int64)(unsafe.Add(a, _consts[76])) = 195
	Mf = 0
	*(*float64)(unsafe.Add(a, _consts[73])) = base.F64_convert_i32_u(iN)
	*(*int32)(unsafe.Add(a, _consts[75])) = as
lY:
	vC = 0
	*(*int64)(unsafe.Add(a, uint32(s5)+8)) = vC
	*(*int64)(unsafe.Add(a, uint32(s5))) = vC
	Mg = 0
	Qz = *(*float64)(unsafe.Add(a, _consts[73]))
	Mh = *(*int32)(unsafe.Add(a, _consts[74]))
	Mi = 17
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(Qz)+Mh))) = uint8(Mi)
	tc = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = tc + 1
	td = b + 848
	te = tc + 3
	iO = *(*int32)(unsafe.Add(a, _consts[75]))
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
	Mk = Fn3696(m, at, 0)
	a = m.M
	cC = Mk
aj:
	th = 2147483647
	if uint32(cC) < uint32(th) {
		goto mc
	}
	iQ = th
md:
	wM = *(*float64)(unsafe.Add(a, _consts[73]))
	if base.F64_eq(wM, float64(0)) != 0 {
		goto cm
	}
	Ms = 0
	ti = *(*int32)(unsafe.Add(a, _consts[74]))
	if ti == Ms {
		goto cm
	}
	tj = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryCopy(m, tj+iQ, tj+base.I32_trunc_sat_f64_u(wM), ti)
cm:
	*(*int64)(unsafe.Add(a, _consts[76])) = 195
	Mt = 0
	*(*float64)(unsafe.Add(a, _consts[73])) = base.F64_convert_i32_u(iQ)
	*(*int32)(unsafe.Add(a, _consts[75])) = at
l6:
	vD = 0
	*(*int64)(unsafe.Add(a, uint32(td)+8)) = vD
	*(*int64)(unsafe.Add(a, uint32(td))) = vD
	Mu = 0
	tk = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = tk + 2
	QA = *(*float64)(unsafe.Add(a, _consts[73]))
	*(*uint16)(unsafe.Add(a, uint32(tk+(c+base.I32_trunc_sat_f64_u(QA))))) = uint16(p)
	tl = b + 848
	Mv = *(*int32)(unsafe.Add(a, _consts[74]))
	tm = Mv + 1
	iR = *(*int32)(unsafe.Add(a, _consts[75]))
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
	Mx = Fn3696(m, au, 0)
	a = m.M
	cD = Mx
ak:
	tp = 2147483647
	if uint32(cD) < uint32(tp) {
		goto mk
	}
	iT = tp
ml:
	wN = *(*float64)(unsafe.Add(a, _consts[73]))
	if base.F64_eq(wN, float64(0)) != 0 {
		goto co
	}
	MF = 0
	tq = *(*int32)(unsafe.Add(a, _consts[74]))
	if tq == MF {
		goto co
	}
	tr = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryCopy(m, tr+iT, tr+base.I32_trunc_sat_f64_u(wN), tq)
co:
	*(*int64)(unsafe.Add(a, _consts[76])) = 195
	MG = 0
	*(*float64)(unsafe.Add(a, _consts[73])) = base.F64_convert_i32_u(iT)
	*(*int32)(unsafe.Add(a, _consts[75])) = au
me:
	vE = 0
	*(*int64)(unsafe.Add(a, uint32(tl)+8)) = vE
	*(*int64)(unsafe.Add(a, uint32(tl))) = vE
	MH = 0
	QB = *(*float64)(unsafe.Add(a, _consts[73]))
	MI = *(*int32)(unsafe.Add(a, _consts[74]))
	MJ = 30
	*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(QB)+MI))) = uint8(MJ)
	ts = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = ts + 1
	tt = b + 848
	tu = ts + 3
	iU = *(*int32)(unsafe.Add(a, _consts[75]))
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
	ML = Fn3696(m, av, 0)
	a = m.M
	cE = ML
al:
	tx = 2147483647
	if uint32(cE) < uint32(tx) {
		goto ms
	}
	iW = tx
mt:
	wO = *(*float64)(unsafe.Add(a, _consts[73]))
	if base.F64_eq(wO, float64(0)) != 0 {
		goto cq
	}
	MT = 0
	ty = *(*int32)(unsafe.Add(a, _consts[74]))
	if ty == MT {
		goto cq
	}
	tz = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryCopy(m, tz+iW, tz+base.I32_trunc_sat_f64_u(wO), ty)
cq:
	*(*int64)(unsafe.Add(a, _consts[76])) = 195
	MU = 0
	*(*float64)(unsafe.Add(a, _consts[73])) = base.F64_convert_i32_u(iW)
	*(*int32)(unsafe.Add(a, _consts[75])) = av
mm:
	vF = 0
	*(*int64)(unsafe.Add(a, uint32(tt)+8)) = vF
	*(*int64)(unsafe.Add(a, uint32(tt))) = vF
	MV = 0
	tA = *(*int32)(unsafe.Add(a, _consts[74]))
	tB = 2
	*(*int32)(unsafe.Add(a, _consts[74])) = tA + tB
	QC = *(*float64)(unsafe.Add(a, _consts[73]))
	*(*uint16)(unsafe.Add(a, uint32(tA+(c+base.I32_trunc_sat_f64_u(QC))))) = uint16(p)
	tC = b + 848
	MW = *(*int32)(unsafe.Add(a, _consts[74]))
	tD = MW + tB
	iX = *(*int32)(unsafe.Add(a, _consts[75]))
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
	MY = Fn3696(m, aw, 0)
	a = m.M
	cF = MY
am:
	tG = 2147483647
	if uint32(cF) < uint32(tG) {
		goto mA
	}
	iZ = tG
mB:
	wP = *(*float64)(unsafe.Add(a, _consts[73]))
	if base.F64_eq(wP, float64(0)) != 0 {
		goto cs
	}
	M6 = 0
	tH = *(*int32)(unsafe.Add(a, _consts[74]))
	if tH == M6 {
		goto cs
	}
	tI = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryCopy(m, tI+iZ, tI+base.I32_trunc_sat_f64_u(wP), tH)
cs:
	*(*int64)(unsafe.Add(a, _consts[76])) = 195
	M7 = 0
	*(*float64)(unsafe.Add(a, _consts[73])) = base.F64_convert_i32_u(iZ)
	*(*int32)(unsafe.Add(a, _consts[75])) = aw
mu:
	vG = 0
	*(*int64)(unsafe.Add(a, uint32(tC)+8)) = vG
	*(*int64)(unsafe.Add(a, uint32(tC))) = vG
	M8 = 0
	QD = *(*float64)(unsafe.Add(a, _consts[73]))
	tJ = *(*int32)(unsafe.Add(a, _consts[74]))
	tK = 65534
	if o < tK {
		goto mC
	}
	tL = tK
mD:
	*(*uint16)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(QD)+tJ))) = uint16(tL)
	M9 = 0
	tM = tJ + 2
	*(*int32)(unsafe.Add(a, _consts[74])) = tM
	QE = *(*float64)(unsafe.Add(a, _consts[78]))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_s(tM)
	fj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = fj
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fj
	Or = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Or
	e1 = b + 848
	tN = base.I32_trunc_sat_f64_u(QE)
	Fn3779(m, e1, tN, b+96)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_s(ag)
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = fj
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fj
	Os = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Os
	Fn3779(m, e1, tN, b+80)
	a = m.M
	Na = *(*int32)(unsafe.Add(a, _consts[74]))
	tO = Na + 4
	i0 = *(*int32)(unsafe.Add(a, _consts[75]))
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
	Nc = Fn3696(m, ax, 0)
	a = m.M
	cG = Nc
an:
	tR = 2147483647
	if uint32(cG) < uint32(tR) {
		goto mK
	}
	i2 = tR
mL:
	wQ = *(*float64)(unsafe.Add(a, _consts[73]))
	if base.F64_eq(wQ, float64(0)) != 0 {
		goto cu
	}
	Nk = 0
	tS = *(*int32)(unsafe.Add(a, _consts[74]))
	if tS == Nk {
		goto cu
	}
	tT = *(*int32)(unsafe.Add(a, _consts[3]))
	base.MemoryCopy(m, tT+i2, tT+base.I32_trunc_sat_f64_u(wQ), tS)
cu:
	*(*int64)(unsafe.Add(a, _consts[76])) = 195
	Nl = 0
	*(*float64)(unsafe.Add(a, _consts[73])) = base.F64_convert_i32_u(i2)
	*(*int32)(unsafe.Add(a, _consts[75])) = ax
mE:
	vH = 0
	*(*int64)(unsafe.Add(a, uint32(e1)+8)) = vH
	*(*int64)(unsafe.Add(a, uint32(e1))) = vH
	Nm = 0
	QF = *(*float64)(unsafe.Add(a, _consts[73]))
	Nn = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(QF)+Nn))) = Nm
	No = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = No + 4
mM:
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 72
	QK = *(*float64)(unsafe.Add(a, _consts[77]))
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
	NE = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_s(NE)
	vL = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = vL
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = vL
	Ov = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Ov
	Fn3771(m, t6, e3, b+16)
	a = m.M
	goto a
jx:
	IJ = 0
	eI = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, _consts[81])) = eI + 1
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
	h5 = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, _consts[81])) = h5 + 1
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
	PZ = *(*float64)(unsafe.Add(a, _consts[72]))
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
	HY = Fn1734(m, HX)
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
	HW = Fn1734(m, hU)
	a = m.M
	qu = HW + qt
	qv = 65535
	if qu < qv {
		goto m4
	}
	hV = qv
m5:
	P1 = *(*float64)(unsafe.Add(a, _consts[71]))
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
	qq = Fn1734(m, hS)
	a = m.M
	if qq < hT {
		goto m7
	}
	eH = hT
m8:
	P0 = *(*float64)(unsafe.Add(a, _consts[71]))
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
	HV = Fn3683(m, di)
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
	P6 = *(*float64)(unsafe.Add(a, _consts[78]))
	Ij = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = base.F64_convert_i32_s(Ij)
	fe = 1
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = fe
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = fe
	Oe = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = Oe
	hZ = f + 48
	qO = base.I32_trunc_sat_f64_u(P6)
	Fn3779(m, hZ, qO, f+16)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = base.F64_convert_i32_s(l)
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = fe
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = fe
	Of = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(f))) = Of
	Fn3779(m, hZ, qO, f)
	a = m.M
	qP = 4
	Fn1598(m, hZ, qP)
	a = m.M
	Ik = *(*int32)(unsafe.Add(a, _consts[3]))
	P7 = *(*float64)(unsafe.Add(a, _consts[73]))
	Il = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, uint32(Ik+base.I32_trunc_sat_f64_u(P7)+Il))) = Ih
	vc = 0
	*(*int64)(unsafe.Add(a, uint32(qM))) = vc
	*(*int64)(unsafe.Add(a, uint32(qM)+8)) = vc
	Im = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = Im + qP
	m.G0 = f + qN
	qQ = b + 848
	In = 0
	Io = *(*int32)(unsafe.Add(a, _consts[74]))
	h0 = 4
	Ip = m.G0
	qR = 16
	h1 = Ip - qR
	m.G0 = h1
	Fn1598(m, h1, h0)
	a = m.M
	Iq = *(*int32)(unsafe.Add(a, _consts[3]))
	P8 = *(*float64)(unsafe.Add(a, _consts[73]))
	Ir = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, uint32(Iq+base.I32_trunc_sat_f64_u(P8)+Ir))) = Io + h0
	vd = 0
	*(*int64)(unsafe.Add(a, uint32(qQ))) = vd
	*(*int64)(unsafe.Add(a, uint32(qQ)+8)) = vd
	Is = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = Is + h0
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
	Fn2163(m, b+784, ag)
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
	Fn1598(m, iv, sj)
	a = m.M
	KH = *(*int32)(unsafe.Add(a, _consts[3]))
	Qn = *(*float64)(unsafe.Add(a, _consts[73]))
	KI = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*uint8)(unsafe.Add(a, uint32(KH+base.I32_trunc_sat_f64_u(Qn)+KI))) = uint8(KE)
	vs = 0
	*(*int64)(unsafe.Add(a, uint32(sh))) = vs
	*(*int64)(unsafe.Add(a, uint32(sh)+8)) = vs
	KJ = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = KJ + sj
	m.G0 = iv + si
	sk = b + 848
	KK = 0
	KL = m.G0
	sl = 16
	iw = KL - sl
	m.G0 = iw
	sm = 2
	Fn1598(m, iw, sm)
	a = m.M
	vt = 0
	*(*int64)(unsafe.Add(a, uint32(sk))) = vt
	*(*int64)(unsafe.Add(a, uint32(sk)+8)) = vt
	sn = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = sn + sm
	KM = *(*int32)(unsafe.Add(a, _consts[3]))
	Qo = *(*float64)(unsafe.Add(a, _consts[73]))
	*(*uint16)(unsafe.Add(a, uint32(sn+(KM+base.I32_trunc_sat_f64_u(Qo))))) = uint16(p)
	m.G0 = iw + sl
	so = b + 848
	KN = 0
	KO = *(*int32)(unsafe.Add(a, _consts[74]))
	KP = m.G0
	sp = 16
	ix = KP - sp
	m.G0 = ix
	sq = 4
	Fn1598(m, ix, sq)
	a = m.M
	KQ = *(*int32)(unsafe.Add(a, _consts[3]))
	Qp = *(*float64)(unsafe.Add(a, _consts[73]))
	KR = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, uint32(KQ+base.I32_trunc_sat_f64_u(Qp)+KR))) = KO + 8
	vu = 0
	*(*int64)(unsafe.Add(a, uint32(so))) = vu
	*(*int64)(unsafe.Add(a, uint32(so)+8)) = vu
	KS = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = KS + sq
	m.G0 = ix + sp
	sr = b + 848
	KT = 0
	KU = m.G0
	ss = 64
	g = KU - ss
	m.G0 = g
	Qq = *(*float64)(unsafe.Add(a, _consts[78]))
	KV = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = base.F64_convert_i32_s(KV)
	fh = 1
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = fh
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = fh
	On = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = On
	iy = g + 48
	st = base.I32_trunc_sat_f64_u(Qq)
	Fn3779(m, iy, st, g+16)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = base.F64_convert_i32_s(l)
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = fh
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = fh
	Oo = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(g))) = Oo
	Fn3779(m, iy, st, g)
	a = m.M
	su = 4
	Fn1598(m, iy, su)
	a = m.M
	KW = *(*int32)(unsafe.Add(a, _consts[3]))
	Qr = *(*float64)(unsafe.Add(a, _consts[73]))
	KX = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, uint32(KW+base.I32_trunc_sat_f64_u(Qr)+KX))) = KT
	vv = 0
	*(*int64)(unsafe.Add(a, uint32(sr))) = vv
	*(*int64)(unsafe.Add(a, uint32(sr)+8)) = vv
	KY = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = KY + su
	m.G0 = g + ss
	goto cc
bU:
	IO = Fn3683(m, dk)
	a = m.M
	q9 = IO
	goto ko
km:
	dk = base.F64_convert_i32_s(h6)
	goto kn
kq:
	ra = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ah+7)>>3))+uint32(_consts[80]))))
	eJ = int32(*(*uint16)(unsafe.Add(a, uint32(ra<<1)+uint32(_consts[12]))))
	h7 = ra * 12
	bi = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[13])))
	IQ = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[14])))
	if uint32(IQ) <= uint32(bi) {
		goto nf
	}
	*(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[13]))) = bi + eJ
	IR = 0
	IS = *(*int32)(unsafe.Add(a, _consts[15]))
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
	IW = Fn3696(m, eJ, 0)
	a = m.M
	cq = IW
	goto X
kr:
	h8 = cq
	goto ks
bW:
	I2 = Fn3683(m, dl)
	a = m.M
	rh = I2
	goto kw
ku:
	dl = base.F64_convert_i32_s(h9)
	goto kv
ky:
	ri = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ai+7)>>3))+uint32(_consts[80]))))
	eK = int32(*(*uint16)(unsafe.Add(a, uint32(ri<<1)+uint32(_consts[12]))))
	ia = ri * 12
	bj = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[13])))
	I4 = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[14])))
	if uint32(I4) <= uint32(bj) {
		goto ng
	}
	*(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[13]))) = bj + eK
	I5 = 0
	I6 = *(*int32)(unsafe.Add(a, _consts[15]))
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
	Ja = Fn3696(m, eK, 0)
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
	Jf = *(*int32)(unsafe.Add(a, _consts[74]))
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
	Fn1764(m, b+832, b+192, b+176, b+160)
	a = m.M
	Jg = m.ExcPending
	if Jg != 0 {
		goto b
	}
	goto kE
bZ:
	Jj = Fn3683(m, dm)
	a = m.M
	rr = Jj
	goto kI
kG:
	dm = base.F64_convert_i32_s(ic)
	goto kH
kK:
	rs = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aj+7)>>3))+uint32(_consts[80]))))
	eM = int32(*(*uint16)(unsafe.Add(a, uint32(rs<<1)+uint32(_consts[12]))))
	id = rs * 12
	bk = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[13])))
	Jl = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[14])))
	if uint32(Jl) <= uint32(bk) {
		goto nh
	}
	*(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[13]))) = bk + eM
	Jm = 0
	Jn = *(*int32)(unsafe.Add(a, _consts[15]))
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
	Jr = Fn3696(m, eM, 0)
	a = m.M
	cs = Jr
	goto Z
kL:
	ie = cs
	goto kM
b1:
	Jx = Fn3683(m, dn)
	a = m.M
	rz = Jx
	goto kQ
kO:
	dn = base.F64_convert_i32_s(ig)
	goto kP
kS:
	rA = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ak+7)>>3))+uint32(_consts[80]))))
	eN = int32(*(*uint16)(unsafe.Add(a, uint32(rA<<1)+uint32(_consts[12]))))
	ih = rA * 12
	bl = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[13])))
	Jz = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[14])))
	if uint32(Jz) <= uint32(bl) {
		goto ni
	}
	*(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[13]))) = bl + eN
	JA = 0
	JB = *(*int32)(unsafe.Add(a, _consts[15]))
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
	JF = Fn3696(m, eN, 0)
	a = m.M
	ct = JF
	goto aa
kT:
	ii = ct
	goto kU
b3:
	JK = Fn3683(m, do)
	a = m.M
	rH = JK
	goto kY
kW:
	do = base.F64_convert_i32_s(ij)
	goto kX
k0:
	rI = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(al+7)>>3))+uint32(_consts[80]))))
	eO = int32(*(*uint16)(unsafe.Add(a, uint32(rI<<1)+uint32(_consts[12]))))
	ik = rI * 12
	bm = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[13])))
	JM = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[14])))
	if uint32(JM) <= uint32(bm) {
		goto nj
	}
	*(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[13]))) = bm + eO
	JN = 0
	JO = *(*int32)(unsafe.Add(a, _consts[15]))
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
	JS = Fn3696(m, eO, 0)
	a = m.M
	cu = JS
	goto ab
k1:
	il = cu
	goto k2
b5:
	JY = Fn3683(m, dp)
	a = m.M
	rQ = JY
	goto k6
k4:
	dp = base.F64_convert_i32_s(im)
	goto k5
k8:
	rR = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(am+7)>>3))+uint32(_consts[80]))))
	eP = int32(*(*uint16)(unsafe.Add(a, uint32(rR<<1)+uint32(_consts[12]))))
	in = rR * 12
	bn = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[13])))
	J0 = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[14])))
	if uint32(J0) <= uint32(bn) {
		goto nk
	}
	*(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[13]))) = bn + eP
	J1 = 0
	J2 = *(*int32)(unsafe.Add(a, _consts[15]))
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
	J6 = Fn3696(m, eP, 0)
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
	Kc = Fn3683(m, dq)
	a = m.M
	r3 = Kc
	goto ll
lj:
	dq = base.F64_convert_i32_s(ip)
	goto lk
ln:
	r4 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(an+7)>>3))+uint32(_consts[80]))))
	eQ = int32(*(*uint16)(unsafe.Add(a, uint32(r4<<1)+uint32(_consts[12]))))
	iq = r4 * 12
	bo = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[13])))
	Ke = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[14])))
	if uint32(Ke) <= uint32(bo) {
		goto np
	}
	*(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[13]))) = bo + eQ
	Kf = 0
	Kg = *(*int32)(unsafe.Add(a, _consts[15]))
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
	Kk = Fn3696(m, eQ, 0)
	a = m.M
	cw = Kk
	goto ad
lo:
	ir = cw
	goto lp
ca:
	Kp = Fn3683(m, dr)
	a = m.M
	sc = Kp
	goto lt
lr:
	dr = base.F64_convert_i32_s(is)
	goto ls
lv:
	sd = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ao+7)>>3))+uint32(_consts[80]))))
	eS = int32(*(*uint16)(unsafe.Add(a, uint32(sd<<1)+uint32(_consts[12]))))
	it = sd * 12
	bp = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[13])))
	Kr = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[14])))
	if uint32(Kr) <= uint32(bp) {
		goto nq
	}
	*(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[13]))) = bp + eS
	Ks = 0
	Kt = *(*int32)(unsafe.Add(a, _consts[15]))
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
	Kx = Fn3696(m, eS, 0)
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
	Fn1598(m, iz, sx)
	a = m.M
	K2 = *(*int32)(unsafe.Add(a, _consts[3]))
	Qs = *(*float64)(unsafe.Add(a, _consts[73]))
	K3 = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*uint8)(unsafe.Add(a, uint32(K2+base.I32_trunc_sat_f64_u(Qs)+K3))) = uint8(KZ)
	vw = 0
	*(*int64)(unsafe.Add(a, uint32(sv))) = vw
	*(*int64)(unsafe.Add(a, uint32(sv)+8)) = vw
	K4 = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = K4 + sx
	m.G0 = iz + sw
	sy = b + 848
	K5 = 0
	K6 = m.G0
	sz = 16
	iA = K6 - sz
	m.G0 = iA
	sA = 2
	Fn1598(m, iA, sA)
	a = m.M
	vx = 0
	*(*int64)(unsafe.Add(a, uint32(sy))) = vx
	*(*int64)(unsafe.Add(a, uint32(sy)+8)) = vx
	sB = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = sB + sA
	K7 = *(*int32)(unsafe.Add(a, _consts[3]))
	Qt = *(*float64)(unsafe.Add(a, _consts[73]))
	*(*uint16)(unsafe.Add(a, uint32(sB+(K7+base.I32_trunc_sat_f64_u(Qt))))) = uint16(p)
	m.G0 = iA + sz
	sC = b + 848
	K8 = 0
	K9 = m.G0
	sD = 64
	h = K9 - sD
	m.G0 = h
	Qu = *(*float64)(unsafe.Add(a, _consts[78]))
	La = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = base.F64_convert_i32_s(La)
	fi = 1
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = fi
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = fi
	Op = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = Op
	iB = h + 48
	sE = base.I32_trunc_sat_f64_u(Qu)
	Fn3779(m, iB, sE, h+16)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = base.F64_convert_i32_s(l)
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = fi
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = fi
	Oq = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(h))) = Oq
	Fn3779(m, iB, sE, h)
	a = m.M
	sF = 4
	Fn1598(m, iB, sF)
	a = m.M
	Lb = *(*int32)(unsafe.Add(a, _consts[3]))
	Qv = *(*float64)(unsafe.Add(a, _consts[73]))
	Lc = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, uint32(Lb+base.I32_trunc_sat_f64_u(Qv)+Lc))) = K8
	vy = 0
	*(*int64)(unsafe.Add(a, uint32(sC))) = vy
	*(*int64)(unsafe.Add(a, uint32(sC)+8)) = vy
	Ld = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = Ld + sF
	m.G0 = h + sD
	goto cc
cd:
	Lg = Fn3683(m, ds)
	a = m.M
	sI = Lg
	goto lC
lA:
	ds = base.F64_convert_i32_s(iC)
	goto lB
lE:
	sJ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ap+7)>>3))+uint32(_consts[80]))))
	eT = int32(*(*uint16)(unsafe.Add(a, uint32(sJ<<1)+uint32(_consts[12]))))
	iD = sJ * 12
	bq = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[13])))
	Li = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[14])))
	if uint32(Li) <= uint32(bq) {
		goto nr
	}
	*(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[13]))) = bq + eT
	Lj = 0
	Lk = *(*int32)(unsafe.Add(a, _consts[15]))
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
	Lo = Fn3696(m, eT, 0)
	a = m.M
	cy = Lo
	goto af
lF:
	iE = cy
	goto lG
cf:
	Lu = Fn3683(m, dt)
	a = m.M
	sQ = Lu
	goto lK
lI:
	dt = base.F64_convert_i32_s(iF)
	goto lJ
lM:
	sR = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aq+7)>>3))+uint32(_consts[80]))))
	eU = int32(*(*uint16)(unsafe.Add(a, uint32(sR<<1)+uint32(_consts[12]))))
	iG = sR * 12
	br = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[13])))
	Lw = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[14])))
	if uint32(Lw) <= uint32(br) {
		goto ns
	}
	*(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[13]))) = br + eU
	Lx = 0
	Ly = *(*int32)(unsafe.Add(a, _consts[15]))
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
	LC = Fn3696(m, eU, 0)
	a = m.M
	cz = LC
	goto ag
lN:
	iH = cz
	goto lO
ch:
	LH = Fn3683(m, du)
	a = m.M
	sZ = LH
	goto lS
lQ:
	du = base.F64_convert_i32_s(iI)
	goto lR
lU:
	s0 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ar+7)>>3))+uint32(_consts[80]))))
	eV = int32(*(*uint16)(unsafe.Add(a, uint32(s0<<1)+uint32(_consts[12]))))
	iJ = s0 * 12
	bs = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[13])))
	LJ = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[14])))
	if uint32(LJ) <= uint32(bs) {
		goto nt
	}
	*(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[13]))) = bs + eV
	LK = 0
	LL = *(*int32)(unsafe.Add(a, _consts[15]))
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
	LP = Fn3696(m, eV, 0)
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
	Fn1598(m, i3, tW)
	a = m.M
	Ns = *(*int32)(unsafe.Add(a, _consts[3]))
	QG = *(*float64)(unsafe.Add(a, _consts[73]))
	Nt = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*uint8)(unsafe.Add(a, uint32(Ns+base.I32_trunc_sat_f64_u(QG)+Nt))) = uint8(Np)
	vI = 0
	*(*int64)(unsafe.Add(a, uint32(tU))) = vI
	*(*int64)(unsafe.Add(a, uint32(tU)+8)) = vI
	Nu = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = Nu + tW
	m.G0 = i3 + tV
	tX = b + 848
	Nv = 0
	Nw = m.G0
	tY = 16
	i4 = Nw - tY
	m.G0 = i4
	tZ = 2
	Fn1598(m, i4, tZ)
	a = m.M
	vJ = 0
	*(*int64)(unsafe.Add(a, uint32(tX))) = vJ
	*(*int64)(unsafe.Add(a, uint32(tX)+8)) = vJ
	t0 = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = t0 + tZ
	Nx = *(*int32)(unsafe.Add(a, _consts[3]))
	QH = *(*float64)(unsafe.Add(a, _consts[73]))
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
	QI = *(*float64)(unsafe.Add(a, _consts[78]))
	NA = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = base.F64_convert_i32_s(NA)
	fk = 1
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = fk
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = fk
	Ot = *(*int64)(unsafe.Add(a, uint32(i)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = Ot
	i5 = i + 48
	t4 = base.I32_trunc_sat_f64_u(QI)
	Fn3779(m, i5, t4, i+16)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = base.F64_convert_i32_s(t2)
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = fk
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = fk
	Ou = *(*int64)(unsafe.Add(a, uint32(i)+32))
	*(*int64)(unsafe.Add(a, uint32(i))) = Ou
	Fn3779(m, i5, t4, i)
	a = m.M
	t5 = 4
	Fn1598(m, i5, t5)
	a = m.M
	NB = *(*int32)(unsafe.Add(a, _consts[3]))
	QJ = *(*float64)(unsafe.Add(a, _consts[73]))
	NC = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, uint32(NB+base.I32_trunc_sat_f64_u(QJ)+NC))) = Ny
	vK = 0
	*(*int64)(unsafe.Add(a, uint32(t1))) = vK
	*(*int64)(unsafe.Add(a, uint32(t1)+8)) = vK
	ND = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = ND + t5
	m.G0 = i + t3
	goto mM
cj:
	LX = Fn3683(m, dv)
	a = m.M
	s7 = LX
	goto l1
lZ:
	dv = base.F64_convert_i32_s(iL)
	goto l0
l3:
	s8 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(as+7)>>3))+uint32(_consts[80]))))
	eW = int32(*(*uint16)(unsafe.Add(a, uint32(s8<<1)+uint32(_consts[12]))))
	iM = s8 * 12
	bt = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[13])))
	LZ = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[14])))
	if uint32(LZ) <= uint32(bt) {
		goto nw
	}
	*(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[13]))) = bt + eW
	L0 = 0
	L4 = *(*int32)(unsafe.Add(a, _consts[15]))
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
	Md = Fn3696(m, eW, 0)
	a = m.M
	cB = Md
	goto ai
l4:
	iN = cB
	goto l5
cl:
	Mj = Fn3683(m, dw)
	a = m.M
	tf = Mj
	goto l9
l7:
	dw = base.F64_convert_i32_s(iO)
	goto l8
mb:
	tg = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(at+7)>>3))+uint32(_consts[80]))))
	eX = int32(*(*uint16)(unsafe.Add(a, uint32(tg<<1)+uint32(_consts[12]))))
	iP = tg * 12
	bu = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[13])))
	Ml = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[14])))
	if uint32(Ml) <= uint32(bu) {
		goto nx
	}
	*(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[13]))) = bu + eX
	Mm = 0
	Mn = *(*int32)(unsafe.Add(a, _consts[15]))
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
	Mr = Fn3696(m, eX, 0)
	a = m.M
	cC = Mr
	goto aj
mc:
	iQ = cC
	goto md
cn:
	Mw = Fn3683(m, dx)
	a = m.M
	tn = Mw
	goto mh
mf:
	dx = base.F64_convert_i32_s(iR)
	goto mg
mj:
	to = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(au+7)>>3))+uint32(_consts[80]))))
	eY = int32(*(*uint16)(unsafe.Add(a, uint32(to<<1)+uint32(_consts[12]))))
	iS = to * 12
	bv = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[13])))
	My = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[14])))
	if uint32(My) <= uint32(bv) {
		goto ny
	}
	*(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[13]))) = bv + eY
	Mz = 0
	MA = *(*int32)(unsafe.Add(a, _consts[15]))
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
	ME = Fn3696(m, eY, 0)
	a = m.M
	cD = ME
	goto ak
mk:
	iT = cD
	goto ml
cp:
	MK = Fn3683(m, dy)
	a = m.M
	tv = MK
	goto mp
mn:
	dy = base.F64_convert_i32_s(iU)
	goto mo
mr:
	tw = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(av+7)>>3))+uint32(_consts[80]))))
	eZ = int32(*(*uint16)(unsafe.Add(a, uint32(tw<<1)+uint32(_consts[12]))))
	iV = tw * 12
	bw = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[13])))
	MM = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[14])))
	if uint32(MM) <= uint32(bw) {
		goto nz
	}
	*(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[13]))) = bw + eZ
	MN = 0
	MO = *(*int32)(unsafe.Add(a, _consts[15]))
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
	MS = Fn3696(m, eZ, 0)
	a = m.M
	cE = MS
	goto al
ms:
	iW = cE
	goto mt
cr:
	MX = Fn3683(m, dz)
	a = m.M
	tE = MX
	goto mx
mv:
	dz = base.F64_convert_i32_s(iX)
	goto mw
mz:
	tF = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aw+7)>>3))+uint32(_consts[80]))))
	e0 = int32(*(*uint16)(unsafe.Add(a, uint32(tF<<1)+uint32(_consts[12]))))
	iY = tF * 12
	bx = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[13])))
	MZ = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[14])))
	if uint32(MZ) <= uint32(bx) {
		goto nA
	}
	*(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[13]))) = bx + e0
	M0 = 0
	M1 = *(*int32)(unsafe.Add(a, _consts[15]))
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
	M5 = Fn3696(m, e0, 0)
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
	Nb = Fn3683(m, dA)
	a = m.M
	tP = Nb
	goto mH
mF:
	dA = base.F64_convert_i32_s(i0)
	goto mG
mJ:
	tQ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ax+7)>>3))+uint32(_consts[80]))))
	e2 = int32(*(*uint16)(unsafe.Add(a, uint32(tQ<<1)+uint32(_consts[12]))))
	i1 = tQ * 12
	by = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[13])))
	Nd = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[14])))
	if uint32(Nd) <= uint32(by) {
		goto nB
	}
	*(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[13]))) = by + e2
	Ne = 0
	Nf = *(*int32)(unsafe.Add(a, _consts[15]))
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
	Nj = Fn3696(m, e2, 0)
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
	NF = *(*int32)(unsafe.Add(a, _consts[74]))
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
	Fn1764(m, b+832, b+64, b+48, b+32)
	a = m.M
	NG = m.ExcPending
	if NG != 0 {
		goto b
	}
	goto a
	goto a
}
